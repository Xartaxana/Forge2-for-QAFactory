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

	"factory/tools/dashboard"
	"factory/tools/journal"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
)

// Usage is the command's form, printed with every refusal of a mistyped call.
const Usage = "collect path [--story <ticket>] | words | doubt"

// Step is one path step; the runner builds Steps and calls Path, as `collect path` does (NC).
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

// parseArgs is the one reading of the command line, shared by Run and cmd's check (g4-F12).
func parseArgs(args []string) (action, story string, ok bool) {
	if len(args) == 1 && (args[0] == "words" || args[0] == "path" || args[0] == "doubt") {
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
		return local.Usage("collect takes path [--story <ticket>], words or doubt", Usage)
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
	if action == "doubt" {
		return doubt(s, os.Stdin, out)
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
	story, err := local.SessionTicket("--story", story)
	if err != nil {
		return err
	}
	var input struct {
		Steps []Step `json:"steps"`
	}
	raw, err := readInput(in)
	if err != nil {
		return err
	}
	if err = local.DecodeJSON(raw, &input); err != nil {
		return errors.New("invalid path: expected a single JSON object with steps")
	}
	pathFile, err := Path(s, story, input.Steps)
	if err != nil {
		return err
	}
	return finish(s, story, pathFile, out)
}

// Path normalizes the steps and writes the one path file; it returns the file's project-relative
// slash path. `collect path` and the free runner both call it: one writer per collect file.
func Path(s local.Store, story string, steps []Step) (string, error) {
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return "", err
	}
	if err = normalize(s, index, steps); err != nil {
		return "", err
	}
	now := time.Now().UTC()
	if err = checkMetadata(s, story); err != nil {
		return "", err
	}
	resolved, err := storyForFile(s, story)
	if err != nil {
		return "", err
	}
	line := pathLine{Steps: steps, Version: s.Version, At: now.Format(time.RFC3339Nano), Story: optional(resolved)}
	b, err := json.Marshal(line)
	if err != nil {
		return "", err
	}
	name, err := create(s, "paths", "json", append(b, '\n'))
	if err != nil {
		return "", err
	}
	return paths.WorkRel(s.Project, s.Work, name)
}

// emailRe is a backstop only: masking names and other personal data is the planner's work, said in
// its brief (W-593LOQ); a mail address the planner left in must not reach the collector.
var emailRe = regexp.MustCompile(`[\p{L}\p{N}._%+-]+@[\p{L}\p{N}-]+(\.[\p{L}\p{N}-]+)+`)

// \p{L} so an address with Cyrillic or other non-Latin letters is masked too (F6).

// doubtRow is the doubt's one shape: the CLI's input and the doubt file alike (review t-10383LOQ N1).
type doubtRow struct {
	Between       string `json:"between"`
	Why           string `json:"why"`
	RequestMasked string `json:"request_masked"`
}

// doubt keeps one unsure route for the builders: masked, redacted, one file (E9).
func doubt(s local.Store, in io.Reader, out io.Writer) error {
	raw, err := readInput(in)
	if err != nil {
		return err
	}
	var row doubtRow
	if err = local.DecodeJSON(raw, &row); err != nil {
		return errors.New("invalid doubt: expected one JSON object with between, why and request_masked")
	}
	file, err := Doubt(s, row.Between, row.Why, row.RequestMasked)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, file)
	return err
}

// Doubt masks and redacts the three texts again and writes the one doubt file; it returns the file's
// project-relative path. `collect doubt` and the free runner both call it: one writer per collect file,
// so the writer holds the required field itself and refuses what its CLI refuses (review t-10383LOQ N1).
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
	b, err := json.Marshal(row)
	if err != nil {
		return "", err
	}
	name, err := create(s, "doubt", "json", append(b, '\n'))
	if err != nil {
		return "", err
	}
	return paths.WorkRel(s.Project, s.Work, name)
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
	for _, v := range []string{stage, s.Version} {
		if err := s.Check(v); err != nil {
			return "", err
		}
	}
	for _, p := range problems {
		c, err := clean(s, p)
		if err != nil {
			return "", err
		}
		row.Problems = append(row.Problems, c)
	}
	b, err := json.Marshal(row)
	if err != nil {
		return "", err
	}
	name, err := create(s, "return", "json", append(b, '\n'))
	if err != nil {
		return "", err
	}
	return paths.WorkRel(s.Project, s.Work, name)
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
	end, err := journal.PathEnd(s, story, pathFile, "")
	if err != nil {
		// The reason is the journal's own text with its door; the path stays evidence (F-d, W-564PGG).
		if _, writeErr := fmt.Fprintf(os.Stderr, "path end not recorded -- %s; the path is kept: name %s in your last message\n", s.Redact(err.Error()), pathFile); writeErr != nil {
			return writeErr
		}
	} else {
		if end != "" {
			dashboard.EndBuild(s) // the detached page build; the caller's output below is the same with it on or off (N6)
		}
		if _, err = fmt.Fprintf(os.Stderr, "path end %s\n", end); err != nil {
			return err
		}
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

func normalize(s local.Store, index pagescheck.Index, steps []Step) error {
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

func checkStep(s local.Store, item Step) error {
	values := append([]string{item.Action, item.Gap}, item.Read...)
	for _, value := range values {
		if err := s.Check(value); err != nil {
			return err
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
