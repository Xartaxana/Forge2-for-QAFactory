// card: C4-11

// Package secretrows masks sensitive text using the installed package's secret table.
package secretrows

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"factory/tools/local"
)

const marker = "<secret>"

const secretNames = `password|passwd|pwd|secret|client[_-]?secret|access[_-]?token|refresh[_-]?token|id[_-]?token|auth[_-]?token|api[_-]?key|access[_-]?key|secret[_-]?key|private[_-]?key|credentials?`
const headerNames = `authorization|proxy-authorization|cookie|set-cookie|x-api-key|x-auth-token`

type rule struct {
	pattern *regexp.Regexp
	group   int
	// ref, when set, spares a value that is only a variable reference (F7):
	// C4-5 K3's door names a needed value by its variable, and that form must pass.
	ref *regexp.Regexp
}

// A reference names where a value lives and holds no value: $X, ${X}, %X%, os.environ[...], getenv(...).
// The table's auth-header `ref` holds this same text as its core (AR-15, L-449PGG): TestRefFormsInTable fails
// when the two copies drift.
const varRef = `(?:\$\{[A-Za-z_][A-Za-z0-9_]*\}|\$[A-Za-z_][A-Za-z0-9_]*|%[A-Za-z_][A-Za-z0-9_]*%|(?:os\.)?environ\[[^\]\r\n]+\]|(?:os\.)?getenv\([^)\r\n]*\))`

var refValue = regexp.MustCompile(`^["']?` + varRef + `["']?[\t ;,)]*$`)

// These cover the C4-10 extensions the table does not hold. The header, bearer and JWT rules moved to the
// table (L-449PGG); these five stay in code because, as table rows, the forge scanner would red prose and
// fixtures of the repository history that mention them (t-10490LOQ measured it over git log -p --all).
var extensions = []rule{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY[A-Z ]*-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY[A-Z ]*-----|\z)`), 0, nil},
	{regexp.MustCompile(`(?i)"[^"\\]*(?:` + secretNames + `|` + headerNames + `)"\s*:\s*"((?:\\.|[^"\\])*)"`), 1, refValue},
	{regexp.MustCompile(`(?i)(?:` + secretNames + `)[\t ]*[:=][\t ]*(?:"(?:\\.|[^"\\\r\n])+"|'[^'\r\n]+'|[^\s"',;<>]{8,})`), 0, refValue},
	{regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^/\s@:]+:[^/\s@]+@`), 0, nil},
	{regexp.MustCompile(`glpat-[A-Za-z0-9_-]{20,}|ASIA[0-9A-Z]{16}|\bsk-[A-Za-z0-9_-]{20,}|\bAIza[0-9A-Za-z_-]{35}`), 0, nil},
}

type table struct {
	Schema string        `json:"schema"`
	Rows   []tableRow    `json:"rows"`
	Decode *decodeLimits `json:"decode"`
}

// What is the row's note for a person: no redaction reads it, but an empty one is refused as the hook's reader (forge/hooks/secret_scan.py) refuses it.
type tableRow struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
	What    string `json:"what"`
	// Ref, when present, spares a match whose value is only a reference or a placeholder (secret-patterns/2). It stays
	// raw so that `"ref": null` is present, not absent: a *string read null as no ref, the hook refuses it (t-10490LOQ F2).
	Ref json.RawMessage `json:"ref"`
}

// ref is the row's ref text; JSON null decodes to "" and is refused as the empty ref is.
func (row tableRow) ref() (string, error) {
	var text string
	err := json.Unmarshal(row.Ref, &text)
	return text, err
}

type decodeLimits struct {
	Percent int `json:"percent_rounds"`
	Escapes int `json:"unescape_rounds"`
}

// Load reads the secret table in the absolute installed package directory.
func Load(pkg string) (func(string) string, error) {
	return LoadWithPatterns(pkg, nil)
}

// LoadWithPatterns adds project-approved RE2 text patterns to the installed table.
func LoadWithPatterns(pkg string, patterns []string) (func(string) string, error) {
	if !filepath.IsAbs(pkg) {
		return nil, errors.New("secret-patterns.yaml: an absolute package directory is required")
	}
	value, err := readTable(pkg)
	if err != nil {
		return nil, err
	}
	limits := decodeLimits{Percent: 3, Escapes: 8}
	if value.Decode != nil {
		limits = *value.Decode
	}
	if limits.Percent < 0 || limits.Percent > 3 || limits.Escapes < 0 || limits.Escapes > 8 {
		return nil, errors.New("secret-patterns.yaml: invalid decode limits; restore the installed package")
	}
	rules, err := compileRows(value.Rows)
	if err != nil {
		return nil, err
	}
	for i, pattern := range patterns {
		compiled := textRule(pattern)
		if compiled.pattern == nil {
			return nil, fmt.Errorf("secret_patterns: invalid project pattern %d; ask the project owner", i+1)
		}
		rules = append(rules, compiled)
	}
	return func(text string) string { return redact(text, rules, limits) }, nil
}

// readTable opens the package root and reads the schema-checked table; the root close error joins the result.
func readTable(pkg string) (value table, err error) {
	root, err := os.OpenRoot(pkg)
	if err != nil {
		return value, errors.New("secret-patterns.yaml: cannot read the file (" + local.Cause(err) + "); restore the installed package")
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	found, err := local.PackageData(root, "data/secret-patterns.yaml", &value)
	// PackageData returns a read failure as the *fs.PathError itself and bad JSON as plain text.
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return value, errors.New("secret-patterns.yaml: cannot read the file (" + local.Cause(err) + "); restore the installed package")
	}
	if err == nil && !found {
		return value, errors.New("secret-patterns.yaml: cannot read the file; restore the installed package")
	}
	if errors.Is(err, local.ErrNotRegular) {
		return value, errors.New("secret-patterns.yaml: must be an ordinary file, not a link or a folder; restore the installed package")
	}
	if err != nil || value.Schema != "secret-patterns/2" || len(value.Rows) == 0 {
		return value, errors.New("secret-patterns.yaml: invalid table; restore the installed package")
	}
	return value, nil
}

func compileRows(rows []tableRow) ([]rule, error) {
	rules := slices.Clone(extensions)
	seen := make(map[string]bool)
	for i, row := range rows {
		compiled, valid := compileRow(row)
		if !valid || row.ID == "" || row.What == "" || seen[row.ID] {
			return nil, fmt.Errorf("secret-patterns.yaml: invalid row %d; restore the installed package", i+1)
		}
		seen[row.ID] = true
		if compiled.pattern != nil {
			rules = append(rules, compiled)
		}
	}
	return rules, nil
}

func compileRow(row tableRow) (rule, bool) {
	switch row.Kind {
	// A file-name row masks no text, so it gives no rule here. Its reader is the forge's commit scan over this same table
	// (forge/hooks/secret_scan.py::scan); the factory checks only that the row is well formed.
	case "path_glob":
		_, err := path.Match(row.Pattern, "")
		return rule{}, row.Pattern != "" && err == nil && row.Ref == nil
	// block_regex is card C4-11's kind (part3b OB-2 delivers it) and is accepted here; the hook still refuses it
	// until the OB-2 switch moves it to this parser (t-10490LOQ F14). A ref on it stays refused, as in the hook.
	case "token_regex", "block_regex":
		compiled := textRule(row.Pattern)
		if row.Ref == nil {
			return compiled, compiled.pattern != nil
		}
		if row.Kind == "block_regex" {
			return rule{}, false
		}
		// The hook refuses an empty ref and a ref beside a `secret` group (its meaning of the value differs): one answer.
		ref, err := row.ref()
		if err == nil {
			compiled.ref, err = regexp.Compile(ref)
		}
		return compiled, compiled.pattern != nil && err == nil && ref != "" && compiled.group == 0
	default:
		return rule{}, false
	}
}

func textRule(pattern string) rule {
	compiled, err := compilePattern(pattern)
	if err != nil {
		return rule{}
	}
	return rule{pattern: compiled, group: max(0, compiled.SubexpIndex("secret"))}
}

// compilePattern is the one acceptance of a text pattern (L-450PGG): RE2 compiles and the empty text does not match.
func compilePattern(pattern string) (*regexp.Regexp, error) {
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("the pattern does not compile as RE2: %w", err)
	}
	if compiled.MatchString("") {
		return nil, errors.New("the pattern matches the empty text")
	}
	return compiled, nil
}

// Pattern reports why a project pattern would be refused by Load/LoadWithPatterns, so a writer can refuse it first (L-450PGG).
func Pattern(pattern string) error {
	_, err := compilePattern(pattern)
	return err
}

type span struct{ start, end int }

func matches(text string, rules []rule) []span {
	var hits []span
	for _, r := range rules {
		for _, match := range r.pattern.FindAllStringSubmatchIndex(text, -1) {
			start, end := match[2*r.group], match[2*r.group+1]
			if start >= 0 && start < end && text[start:end] != marker && !r.isRef(text, match[0], start, end) {
				hits = append(hits, span{start, end})
			}
		}
	}
	return hits
}

// isRef reports that the value is only a variable reference. A name-and-value
// match reads on to the line end: the value pattern stops at a quote inside os.environ["X"].
func (r rule) isRef(text string, from, start, end int) bool {
	if r.ref == nil {
		return false
	}
	value := text[start:end]
	if r.group == 0 {
		sep := strings.IndexAny(text[from:end], ":=")
		if sep < 0 {
			return false
		}
		stop := len(text)
		if i := strings.IndexByte(text[end:], '\n'); i >= 0 {
			stop = end + i
		}
		value = text[from+sep+1 : stop]
	}
	return r.ref.MatchString(strings.TrimSpace(value))
}

func redact(text string, rules []rule, limits decodeLimits) string {
	hits := matches(text, rules)
	offset := 0
	for line := range strings.SplitSeq(text, "\n") {
		hits = appendEncoded(hits, offset, line, rules, limits)
		offset += len(line) + 1
	}
	if len(hits) == 0 {
		return text
	}
	slices.SortFunc(hits, func(a, b span) int { return a.start - b.start })
	var out strings.Builder
	start, end := 0, 0
	for i, hit := range hits {
		if i == 0 || hit.start > end {
			out.WriteString(text[start:hit.start])
			out.WriteString(marker)
		}
		end = max(end, hit.end)
		start = end
	}
	out.WriteString(text[end:])
	return out.String()
}
