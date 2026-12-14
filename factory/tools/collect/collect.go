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
	if err = local.DecodeJSON(raw, &input); err != nil {
		return errors.New("invalid path: expected a single JSON object with steps")
	}
	if err = normalize(s, index, input.Steps); err != nil {
		return err
	}
	now := time.Now().UTC()
	if v := os.Getenv("FACTORY_STORY"); v != "" {
		story = v
	}
	if err = checkMetadata(s, story); err != nil {
		return err
	}
	resolved, err := storyForFile(s, story)
	if err != nil {
		return err
	}
	line := pathLine{Steps: input.Steps, Version: s.Version, At: now.Format(time.RFC3339Nano), Story: optional(resolved), Stage: optional(os.Getenv("FACTORY_STAGE")), Group: optional(os.Getenv("FACTORY_GROUP")), Kind: optional(os.Getenv("FACTORY_KIND"))}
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

// A free path is evidence even if its ticket cannot be read or resolved.
func storyForFile(s local.Store, story string) (string, error) {
	if story == "" {
		return "", nil
	}
	value, err := journal.ResolveTicket(s, story)
	if err != nil {
		if _, launched := os.LookupEnv("FACTORY_KIND"); launched {
			return "", err
		}
		// PathEnd resolves again under the journal lock and records the outcome.
		return "", nil
	}
	return value, s.Check(value)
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
		if steps[i].Read == nil {
			steps[i].Read = []string{}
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
	// Pointers are project-relative. Older callers also supply paths
	// relative to their working folder. Neither form opens a file.
	supplied := filepath.FromSlash(value)
	absolute, err := filepath.Abs(supplied)
	if err != nil {
		return "", err
	}
	projectPath := absolute
	if filepath.IsLocal(supplied) {
		projectPath = filepath.Join(s.Project, supplied)
	}
	for _, p := range pages {
		if value == p.ID || value == p.File {
			return p.ID, nil
		}
		name, ok := pagescheck.PagePath(p.File)
		installed := filepath.Join(s.Package, filepath.FromSlash(name))
		if ok && (installed == projectPath || installed == absolute) {
			return p.ID, nil
		}
	}
	return "", fmt.Errorf("unknown page %q; use a page id or path of craft-pages.yaml", value)
}
