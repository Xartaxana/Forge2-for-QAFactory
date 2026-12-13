// card: C4-11

// Package secretrows masks sensitive text using the installed package's secret table.
package secretrows

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const marker = "<secret>"

const secretNames = `password|passwd|pwd|secret|client[_-]?secret|access[_-]?token|refresh[_-]?token|id[_-]?token|auth[_-]?token|api[_-]?key|access[_-]?key|secret[_-]?key|private[_-]?key|credentials?`
const headerNames = `authorization|proxy-authorization|cookie|set-cookie|x-api-key|x-auth-token`

type rule struct {
	pattern *regexp.Regexp
	group   int
}

// These cover the C4-10 extensions while the shipped table still serves the existing scanner.
var extensions = []rule{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY[A-Z ]*-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY[A-Z ]*-----|\z)`), 0},
	{regexp.MustCompile(`(?im)^[\t ]*(?:` + headerNames + `)[\t ]*[:=][^\r\n]+`), 0},
	{regexp.MustCompile(`(?i)"[^"\\]*(?:` + secretNames + `|` + headerNames + `)"\s*:\s*"((?:\\.|[^"\\])*)"`), 1},
	{regexp.MustCompile(`(?i)(?:` + secretNames + `)[\t ]*[:=][\t ]*(?:"(?:\\.|[^"\\\r\n])+"|'[^'\r\n]+'|[^\s"',;<>]{8,})`), 0},
	{regexp.MustCompile(`(?i)\bbearer[\t ]+[A-Za-z0-9._~+/=-]{20,}`), 0},
	{regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^/\s@:]+:[^/\s@]+@`), 0},
	{regexp.MustCompile(`eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]*`), 0},
	{regexp.MustCompile(`glpat-[A-Za-z0-9_-]{20,}|ASIA[0-9A-Z]{16}|\bsk-[A-Za-z0-9_-]{20,}|\bAIza[0-9A-Za-z_-]{35}`), 0},
}

type table struct {
	Schema string
	Rows   []tableRow
	Decode *decodeLimits
}

type tableRow struct {
	ID      string
	Kind    string
	Pattern string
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
	data, err := os.ReadFile(filepath.Join(pkg, "data", "secret-patterns.yaml"))
	if err != nil {
		return nil, errors.New("secret-patterns.yaml: cannot read the file; restore the installed package")
	}
	var value table
	if err := json.Unmarshal(data, &value); err != nil || value.Schema != "secret-patterns/1" || len(value.Rows) == 0 {
		return nil, errors.New("secret-patterns.yaml: invalid table; restore the installed package")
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
	return rule{compiled, max(0, compiled.SubexpIndex("secret"))}
}

type span struct{ start, end int }

func matches(text string, rules []rule) []span {
	var hits []span
	for _, r := range rules {
		for _, match := range r.pattern.FindAllStringSubmatchIndex(text, -1) {
			start, end := match[2*r.group], match[2*r.group+1]
			if start >= 0 && start < end && text[start:end] != marker {
				hits = append(hits, span{start, end})
			}
		}
	}
	return hits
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
