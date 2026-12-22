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
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"factory/tools/journal"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
)

// Usage is the command's form, printed with every refusal of a mistyped call.
const Usage = "collect words"

// Step is one path step; the runner builds Steps and calls Path (NC).
type Step struct {
	Action string   `json:"action"`
	Read   []string `json:"read"`
	Gap    string   `json:"gap,omitempty"`
}

type pathLine struct {
	Steps   []Step  `json:"steps"`
	Version string  `json:"factory_version"`
	At      string  `json:"at"`
	Story   *string `json:"story"`
	Stage   *string `json:"stage"`
	Group   *string `json:"group"`
	Kind    *string `json:"kind"`
}

// CheckArgs refuses any shape but the command's form; it opens nothing.
func CheckArgs(args []string) error {
	if len(args) != 1 || args[0] != "words" {
		return local.Usage("collect takes words", Usage)
	}
	return nil
}

// Run reads the words from stdin and stores them under the work root.
func Run(s local.Store, args []string, out io.Writer) error {
	if err := CheckArgs(args); err != nil {
		return err
	}
	if s.Redact == nil {
		return errors.New("secret redaction is unavailable")
	}
	return words(s, os.Stdin, out)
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

// Path normalizes the steps and writes the one path file; it returns the file's project-relative
// slash path. The free runner calls it: one writer per collect file.
func Path(s local.Store, story string, steps []Step) (string, error) {
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return "", err
	}
	if err = normalize(s, index, steps); err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if err = checkAll(s, s.Version, story); err != nil {
		return "", err
	}
	resolved, err := storyForFile(s, story)
	if err != nil {
		return "", err
	}
	line := pathLine{Steps: steps, Version: s.Version, At: now.Format(time.RFC3339Nano), Story: optional(resolved)}
	return writeRow(s, "paths", line)
}

// writeRow is the one tail of a collect file: the row as one JSON line, created, returned project-relative.
func writeRow(s local.Store, dir string, row any) (string, error) {
	b, err := json.Marshal(row)
	if err != nil {
		return "", err
	}
	name, err := create(s, dir, "json", append(b, '\n'))
	if err != nil {
		return "", err
	}
	return paths.WorkRel(s.Project, s.Work, name)
}

// checkAll refuses the first value that carries a secret; the order is the caller's.
func checkAll(s local.Store, values ...string) error {
	for _, v := range values {
		if err := s.Check(v); err != nil {
			return err
		}
	}
	return nil
}

// emailRe is a backstop only: masking names and other personal data is the planner's work, said in
// its brief (W-593LOQ); a mail address the planner left in must not reach the collector.
var emailRe = regexp.MustCompile(`[\p{L}\p{N}._%+-]+@[\p{L}\p{N}-]+(\.[\p{L}\p{N}-]+)+`)

// \p{L} so an address with Cyrillic or other non-Latin letters is masked too (F6).

// doubtRow is the doubt file's one shape.
type doubtRow struct {
	Between       string `json:"between"`
	Why           string `json:"why"`
	RequestMasked string `json:"request_masked"`
}

// Doubt masks and redacts the three texts again and writes the one doubt file; it returns the file's
// project-relative path. The free runner calls it; as the one writer of a doubt file it holds the required field itself (review t-10383LOQ N1).
func Doubt(s local.Store, between, why, requestMasked string) (string, error) {
	if strings.TrimSpace(requestMasked) == "" {
		return "", errors.New("doubt needs request_masked: the request with names and personal data masked")
	}
	row := doubtRow{between, why, requestMasked}
	for _, v := range []*string{&row.Between, &row.Why, &row.RequestMasked} {
		c, err := clean(s, *v)
		if err != nil {
			return "", err
		}
		*v = c
	}
	return writeRow(s, "doubt", row)
}

// clean is the one mask, redact and check step of a collect text (doubt and return): a new mask pattern reaches every writer.
func clean(s local.Store, v string) (string, error) {
	v = s.RedactText(emailRe.ReplaceAllString(v, "[masked]"))
	return v, s.Check(v)
}

type returnRow struct {
	Stage    string   `json:"stage"`
	Group    int      `json:"group"`
	Problems []string `json:"problems"`
	Version  string   `json:"factory_version"`
	At       string   `json:"at"`
}

// Return keeps the problem lines a gate sent back to the agent (W-675LOQ: run n7-20's return text was found only in
// transcripts); masked and redacted like a doubt, one file under collect/return, returned as a project-relative path.
// The free runner is its one caller; no CLI action reads or writes it.
func Return(s local.Store, stage string, group int, problems []string) (string, error) {
	if len(problems) == 0 {
		return "", errors.New("a return needs at least one problem line")
	}
	row := returnRow{Stage: stage, Group: group, Version: s.Version, At: time.Now().UTC().Format(time.RFC3339Nano)}
	if err := checkAll(s, stage, s.Version); err != nil {
		return "", err
	}
	for _, p := range problems {
		c, err := clean(s, p)
		if err != nil {
			return "", err
		}
		row.Problems = append(row.Problems, c)
	}
	return writeRow(s, "return", row)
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

func normalize(s local.Store, index pagescheck.Index, steps []Step) error {
	if len(steps) == 0 {
		return errors.New("name at least one step")
	}
	for i := range steps {
		if err := checkAll(s, append([]string{steps[i].Action, steps[i].Gap}, steps[i].Read...)...); err != nil {
			return err
		}
		action, err := resolveAction(s, index.Actions, steps[i].Action)
		if err != nil {
			return err
		}
		steps[i].Action = action
		if !ValidGap(steps[i].Gap) {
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

// ValidGap is the one closed gap set: "" and the seven gap words.
func ValidGap(gap string) bool {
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
