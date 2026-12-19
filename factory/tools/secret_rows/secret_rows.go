// card: C4-11

// Package secretrows masks sensitive text using the installed package's secret table.
package secretrows

import (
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
const varRef = `(?:\$\{[A-Za-z_][A-Za-z0-9_]*\}|\$[A-Za-z_][A-Za-z0-9_]*|%[A-Za-z_][A-Za-z0-9_]*%|(?:os\.)?environ\[[^\]\r\n]+\]|(?:os\.)?getenv\([^)\r\n]*\))`

var (
	refValue  = regexp.MustCompile(`^["']?` + varRef + `["']?[\t ;,)]*$`)
	refHeader = regexp.MustCompile(`^(?:[A-Za-z][A-Za-z0-9._-]*[\t ]+)?["']?` + varRef + `["']?[\t ;,)]*$`)
)

// These cover the C4-10 extensions while the shipped table still serves the existing scanner.
var extensions = []rule{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY[A-Z ]*-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY[A-Z ]*-----|\z)`), 0, nil},
	// A header value is shaped: one token, a scheme word and one token, or k=v pairs. Prose is not (F7).
	{regexp.MustCompile(`(?im)^[\t ]*(?:` + headerNames + `)[\t ]*[:=][\t ]*(?:(?:[a-z][a-z0-9._-]*[\t ]+)?[^\s=][^\s]*[\t ]*\r?$|(?:[a-z][a-z0-9._-]*[\t ]+)?[^\s=;,]+=[^\r\n]*)`), 0, refHeader},
	{regexp.MustCompile(`(?i)"[^"\\]*(?:` + secretNames + `|` + headerNames + `)"\s*:\s*"((?:\\.|[^"\\])*)"`), 1, refValue},
	{regexp.MustCompile(`(?i)(?:` + secretNames + `)[\t ]*[:=][\t ]*(?:"(?:\\.|[^"\\\r\n])+"|'[^'\r\n]+'|[^\s"',;<>]{8,})`), 0, refValue},
	{regexp.MustCompile(`(?i)\bbearer[\t ]+[A-Za-z0-9._~+/=-]{20,}`), 0, nil},
	{regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^/\s@:]+:[^/\s@]+@`), 0, nil},
	{regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]*`), 0, nil},
	{regexp.MustCompile(`glpat-[A-Za-z0-9_-]{20,}|ASIA[0-9A-Z]{16}|\bsk-[A-Za-z0-9_-]{20,}|\bAIza[0-9A-Za-z_-]{35}`), 0, nil},
}

type table struct {
	Schema string        `json:"schema"`
	Rows   []tableRow    `json:"rows"`
	Decode *decodeLimits `json:"decode"`
}

// What is the row's note for a person; no reader uses it.
type tableRow struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
	What    string `json:"what"`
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
	if err != nil || value.Schema != "secret-patterns/1" || len(value.Rows) == 0 {
		return value, errors.New("secret-patterns.yaml: invalid table; restore the installed package")
	}
	return value, nil
}

func compileRows(rows []tableRow) ([]rule, error) {
	rules := slices.Clone(extensions)
	seen := make(map[string]bool)
	for i, row := range rows {
		compiled, valid := compileRow(row)
		if !valid || row.ID == "" || seen[row.ID] {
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
	case "path_glob":
		_, err := path.Match(row.Pattern, "")
		return rule{}, row.Pattern != "" && err == nil
	case "token_regex", "block_regex":
		compiled := textRule(row.Pattern)
		return compiled, compiled.pattern != nil
	default:
		return rule{}, false
	}
}

func textRule(pattern string) rule {
	compiled, err := regexp.Compile(pattern)
	if err != nil || compiled.MatchString("") {
		return rule{}
	}
	return rule{pattern: compiled, group: max(0, compiled.SubexpIndex("secret"))}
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
