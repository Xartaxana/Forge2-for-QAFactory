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
	"factory/tools/paths"
)

// Usage is the command's form, printed with every refusal of a mistyped call.
const Usage = "collect path [--story <ticket>] | words"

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

// parseArgs is the one reading of the command line, shared by Run and cmd's check (g4-F12).
func parseArgs(args []string) (action, story string, ok bool) {
	if len(args) == 1 && (args[0] == "words" || args[0] == "path") {
		return args[0], "", true
	}
	if len(args) == 3 && args[0] == "path" && args[1] == "--story" && args[2] != "" {
		return "path", args[2], true
	}
	return "", "", false
}

// CheckArgs refuses any shape but the command's forms; it opens nothing.
func CheckArgs(args []string) error {
	if _, _, ok := parseArgs(args); !ok {
		return local.Usage("collect takes path [--story <ticket>] or words", Usage)
	}
	return nil
}

// Run reads one command's input from stdin and stores it under the work root.
func Run(s local.Store, args []string, out io.Writer) error {
	if err := CheckArgs(args); err != nil {
		return err
	}
	action, story, _ := parseArgs(args)
	if s.Redact == nil {
		return errors.New("secret redaction is unavailable")
	}
	if action == "words" {
		return words(s, os.Stdin, out)
	}
	return path(s, story, os.Stdin, out)
}

const maxInput = 1 << 20

func readInput(in io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(in, maxInput+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxInput {
		return nil, errors.New("input exceeds 1 MiB: send a shorter path or words")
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
	if len(redacted) > maxInput {
		return errors.New("the words with secrets removed exceed 1 MiB: send shorter words")
	}
	if !utf8.ValidString(redacted) || strings.ContainsRune(redacted, 0) {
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
	// The session's ticket is chosen before stdin is read: a conflict refuses with nothing read (g1-F11).
	story, err := local.SessionTicket(story)
	if err != nil {
		return err
	}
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
	if err = checkMetadata(s, story); err != nil {
		return err
	}
	resolved, err := storyForFile(s, story)
	if err != nil {
		return err
	}
	line := pathLine{Steps: input.Steps, Version: s.Version, At: now.Format(time.RFC3339Nano), Story: optional(resolved)}
	b, err := json.Marshal(line)
	if err != nil {
		return err
	}
	name, err := create(s, "paths", "json", append(b, '\n'))
	if err != nil {
		return err
	}
	pathFile, inside, err := paths.Rel(s.Project, filepath.Join(s.Work, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	if !inside {
		// Unreachable through approvedStore; fails closed (F-b, C1).
		return errors.New("the work root lies outside the project; reinstall with factory install")
	}
	return finish(s, story, pathFile, out)
}

// A free path is evidence even if its ticket cannot be read or resolved.
func storyForFile(s local.Store, story string) (string, error) {
	if story == "" {
		return "", nil
	}
	value, err := journal.ResolveTicket(s, story)
	if err != nil {
		// PathEnd resolves again under the journal lock and records the outcome.
		return "", nil
	}
	return value, s.Check(value)
}

func checkMetadata(s local.Store, story string) error {
	for _, value := range []string{s.Version, story} {
		if err := s.Check(value); err != nil {
			return err
		}
	}
	return nil
}

func finish(s local.Store, story, pathFile string, out io.Writer) error {
	end, err := journal.PathEnd(s, story, pathFile)
	if err != nil {
		// The reason is the journal's own text with its door; the path stays evidence (F-d, W-564PGG).
		if _, writeErr := fmt.Fprintf(os.Stderr, "path end not recorded -- %s; the path is kept: name %s in your last message\n", s.Redact(err.Error()), pathFile); writeErr != nil {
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
	// A pointer is an id, the index's file string, or a path: absolute, or relative to the project.
	candidate := filepath.FromSlash(value)
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(s.Project, candidate)
	}
	for _, p := range pages {
		if value == p.ID || value == p.File {
			return p.ID, nil
		}
		name, ok := pagescheck.PagePath(p.File)
		if !ok {
			continue
		}
		rel, same, err := paths.Rel(filepath.Join(s.Package, filepath.FromSlash(name)), candidate)
		if err != nil {
			return "", fmt.Errorf("page %q: %w", value, err)
		}
		if same && rel == "." {
			return p.ID, nil
		}
	}
	return "", fmt.Errorf("unknown page %q; use a page id or path of craft-pages.yaml", value)
}
