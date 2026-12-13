// card: C4-9

// Package collect stores authorized free-request paths and words locally.
package collect

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"factory/tools/journal"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
)

type step struct {
	Action string   `json:"action"`
	Read   []string `json:"read"`
	Gap    string   `json:"gap,omitempty"`
}

type pathLine struct {
	Steps   []step  `json:"steps"`
	Version string  `json:"factory_version"`
	At      string  `json:"at"`
	Story   *string `json:"story"`
	Stage   *string `json:"stage"`
	Group   *string `json:"group"`
	Kind    *string `json:"kind"`
}

// Run reads one command's input from stdin and stores it under the work root.
func Run(s local.Store, args []string, out io.Writer) error {
	if s.Redact == nil {
		return errors.New("secret redaction is unavailable")
	}
	if len(args) == 1 && args[0] == "words" {
		return words(s, os.Stdin, out)
	}
	if len(args) == 1 && args[0] == "path" {
		return path(s, "", os.Stdin, out)
	}
	if len(args) == 3 && args[0] == "path" && args[1] == "--story" && args[2] != "" {
		return path(s, args[2], os.Stdin, out)
	}
	return errors.New("usage: collect path [--story <id>] | collect words")
}

const maxInput = 1 << 20

func readInput(in io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(in, maxInput+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxInput {
		return nil, errors.New("input exceeds 1 MiB")
	}
	if !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return nil, errors.New("input must be UTF-8 without NUL")
	}
	return b, nil
}

func checkJSON(data []byte) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := jsonValue(dec, 0); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return errors.New("expected one JSON object")
	}
	return nil
}

func jsonValue(dec *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("JSON nesting too deep")
	}
	token, err := dec.Token()
	if err != nil {
		return err
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	if delim == '{' {
		return jsonObject(dec, depth+1)
	}
	if delim == '[' {
		return jsonArray(dec, depth+1)
	}
	return errors.New("unexpected JSON delimiter")
}

func jsonObject(dec *json.Decoder, depth int) error {
	seen := map[string]bool{}
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := token.(string)
		if !ok || seen[key] {
			return errors.New("duplicate or invalid JSON key")
		}
		seen[key] = true
		if err = jsonValue(dec, depth); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

func jsonArray(dec *json.Decoder, depth int) error {
	for dec.More() {
		if err := jsonValue(dec, depth); err != nil {
			return err
		}
	}
	_, err := dec.Token()
	return err
}

func words(s local.Store, in io.Reader, out io.Writer) error {
	b, err := readInput(in)
	if err != nil {
		return err
	}
	redacted := s.Redact(string(b))
	if len(redacted) > maxInput || !utf8.ValidString(redacted) || strings.ContainsRune(redacted, 0) {
		return errors.New("invalid redacted words")
	}
	if err = s.Check(redacted); err != nil {
		return errors.New("redacted words still contain sensitive data")
	}
	if _, err = create(s, "words", "request.txt", []byte(redacted)); err != nil {
		return err
	}
	if redacted != string(b) {
		_, err = fmt.Fprintln(out, "A secret was removed from your words.")
	}
	return err
}

func path(s local.Store, story string, in io.Reader, out io.Writer) error {
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return err
	}
	var input struct {
		Steps []step `json:"steps"`
	}
	raw, err := readInput(in)
	if err != nil {
		return err
	}
	if err = checkJSON(raw); err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&input); err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	if err = normalize(s, index, input.Steps); err != nil {
		return err
	}
	now := time.Now().UTC()
	if v := os.Getenv("FACTORY_STORY"); v != "" {
		story = v
	}
	if story != "" {
		story, err = journal.ResolveTicket(s, story)
		if err != nil {
			return err
		}
	}
	line := pathLine{Steps: input.Steps, Version: s.Version, At: now.Format(time.RFC3339Nano), Story: optional(story), Stage: optional(os.Getenv("FACTORY_STAGE")), Group: optional(os.Getenv("FACTORY_GROUP")), Kind: optional(os.Getenv("FACTORY_KIND"))}
	if err = checkMetadata(s, story); err != nil {
		return err
	}
	b, err := json.Marshal(line)
	if err != nil {
		return err
	}
	name, err := create(s, "paths", "json", append(b, '\n'))
	if err != nil {
		return err
	}
	pathFile, err := filepath.Rel(s.Project, filepath.Join(s.Work, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	pathFile = filepath.ToSlash(pathFile)
	return finish(s, story, pathFile, out)
}

func checkMetadata(s local.Store, story string) error {
	for _, value := range []string{s.Version, story, os.Getenv("FACTORY_STAGE"), os.Getenv("FACTORY_GROUP"), os.Getenv("FACTORY_KIND")} {
		if err := s.Check(value); err != nil {
			return err
		}
	}
	return nil
}

func finish(s local.Store, story, pathFile string, out io.Writer) error {
	if _, launched := os.LookupEnv("FACTORY_KIND"); launched {
		_, err := fmt.Fprintln(out, pathFile)
		return err
	}
	end, err := journal.PathEnd(s, story, pathFile)
	if err != nil {
		reason := "unwritable"
		if errors.Is(err, local.ErrBusy) {
			reason = "busy"
		}
		if _, writeErr := fmt.Fprintf(os.Stderr, "path_end not recorded: %s\n", reason); writeErr != nil {
			return writeErr
		}
	} else if _, err = fmt.Fprintf(os.Stderr, "path end %s\n", end); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, pathFile)
	return err
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func create(s local.Store, dir, suffix string, b []byte) (string, error) {
	stamp := time.Now().UTC().Format("20060102T150405Z")
	for n := 1; ; n++ {
		name := fmt.Sprintf("collect/%s/%s-%d.%s", dir, stamp, n, suffix)
		if dir == "words" {
			name = fmt.Sprintf("collect/words/%s-%d-%s", stamp, n, suffix)
		}
		if err := s.Create(name, b); err != nil {
			if errors.Is(err, os.ErrExist) {
				continue
			}
			return "", err
		}
		return name, nil
	}
}

func normalize(s local.Store, index pagescheck.Index, steps []step) error {
	if len(steps) == 0 {
		return errors.New("name at least one step")
	}
	for i := range steps {
		if err := checkStep(s, steps[i]); err != nil {
			return err
		}
		action, err := resolveAction(s, index.Actions, steps[i].Action)
		if err != nil {
			return err
		}
		steps[i].Action = action
		if !validGap(steps[i].Gap) {
			return fmt.Errorf("invalid gap %q; use no_page, partial, not_found, file_missing, fact_missing, permission_missing or tool", steps[i].Gap)
		}
		for j, page := range steps[i].Read {
			id, err := resolvePage(s, index.Pages, page)
			if err != nil {
				return err
			}
			steps[i].Read[j] = id
		}
	}
	return nil
}

func checkStep(s local.Store, item step) error {
	values := append([]string{item.Action, item.Gap}, item.Read...)
	for _, value := range values {
		if err := s.Check(value); err != nil {
			return err
		}
	}
	return nil
}

func validGap(gap string) bool {
	switch gap {
	case "", "no_page", "partial", "not_found", "file_missing", "fact_missing", "permission_missing", "tool":
		return true
	}
	return false
}

func resolveAction(s local.Store, actions []pagescheck.Action, value string) (string, error) {
	for _, a := range actions {
		if value == a.ID || value == a.Text {
			return a.ID, nil
		}
	}
	if strings.HasPrefix(value, "other: ") && strings.TrimSpace(strings.TrimPrefix(value, "other: ")) != "" {
		if err := s.Check(value); err != nil {
			return "", err
		}
		return value, nil
	}
	return "", fmt.Errorf("unknown action %q; use an actions id or its text, or other: <words>", value)
}

func resolvePage(s local.Store, pages []pagescheck.Page, value string) (string, error) {
	absolute, err := filepath.Abs(filepath.FromSlash(value))
	if err != nil {
		return "", err
	}
	for _, p := range pages {
		if value == p.ID || value == p.File {
			return p.ID, nil
		}
		name, ok := pagescheck.PagePath(p.File)
		if ok && filepath.Clean(absolute) == filepath.Clean(filepath.Join(s.Package, filepath.FromSlash(name))) {
			return p.ID, nil
		}
	}
	return "", fmt.Errorf("unknown page %q; use a page id or path of craft-pages.yaml", value)
}
