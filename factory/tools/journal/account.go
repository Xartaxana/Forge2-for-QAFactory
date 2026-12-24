// card: L-608IMT (task t-10900IMT)

// The testers' account, the request's state and its first words, read one way by the free road and the dashboard (node N0): the dashboard
// cannot import free, which imports it.

package journal

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"unicode"

	"factory/tools/knowledge"
	"factory/tools/local"
)

// StateKinds are the stage-record rows that change what continues the request (13.4); every other kind is not a state row.
var StateKinds = []string{"running", "done", "dead_end", "stopped", "resumed", "waiting"}

// StateClosed is the one predicate of a closed request's state word.
func StateClosed(word string) bool { return word == "done" || word == "stopped" }

// firstChars bounds a request's first words.
const firstChars = 160

// FirstWords are the request's own first words, for the free road's list and the dashboard: line ends read as spaces, redacted first
// and cut after, so that a cut never leaves half a secret; "..." says it was cut. err is the bounded read's own.
func FirstWords(s local.Store, id string) (string, error) {
	b, err := s.ReadBounded("free/"+id+"/request.md", MaxRecord)
	if err != nil {
		return "", err
	}
	words := []rune(knowledge.Quoted(s, knowledge.OneLine(s, string(b))))
	if len(words) > firstChars {
		return string(words[:firstChars]) + "...", nil
	}
	return string(words), nil
}

// SameTarget is the one name match of T1, T2, T3, the end print: trimmed and case-folded, never a paraphrase.
func SameTarget(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// AccountEntries reads an account: ok when it is a list, a non-object element skipped; the one reader of T2, T3 and the end
// print.
func AccountEntries(v any) (out []map[string]any, ok bool) {
	l, ok := v.([]any)
	for _, e := range l {
		if m, _ := e.(map[string]any); m != nil {
			out = append(out, m)
		}
	}
	return out, ok
}

// Looked is an entry whose `looks` is a JSON number of 1 or more; a string, 0.5 or null is no look (the tester states the count, W-632LOQ).
func Looked(e map[string]any) bool { n, ok := e["looks"].(float64); return ok && n >= 1 }

// Question is what an entry of `questions_open` says: the last stage writes an object whose `text` is the question
// (L-625IMT); any other entry is itself. The chat's list and the page read it alike.
func Question(e any) any {
	m, _ := e.(map[string]any)
	if text, _ := m["text"].(string); strings.TrimSpace(text) != "" {
		return text
	}
	return e
}

// Steps are the places on a common scale of the scale's words that stand whole (letters and digits, case-folded) in s, in
// the scale's order; the page and the record's form check match alike.
func Steps(s string, scale []string) (at []int) {
	held := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, w := range scale {
		if slices.Contains(held, w) {
			at = append(at, i)
		}
	}
	return at
}

// Count is a recorded count: a whole number from 0 to 1e9, so that a sum of them stays exact; the gate and the page read it alike.
func Count(v any) (int64, bool) {
	n, ok := v.(float64)
	if !ok || n < 0 || n > 1e9 || n != math.Trunc(n) {
		return 0, false
	}
	return int64(n), true
}

// NamedBlock is the one reader of a checker file's fenced block: the JSON between the LAST line "```<name>" and the next "```" line
// (N3: `targets` and `learned`, in any order). found tells the block was opened; v is nil when it is unclosed or invalid.
func NamedBlock(md []byte, name string) (v any, found bool) {
	lines := strings.Split(string(md), "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "```"+name {
			start = i
		}
	}
	if start < 0 {
		return nil, false
	}
	end := slices.IndexFunc(lines[start+1:], func(l string) bool { return strings.TrimSpace(l) == "```" })
	if end < 0 {
		return nil, true
	}
	if json.Unmarshal([]byte(strings.Join(lines[start+1:start+1+end], "\n")), &v) != nil {
		return nil, true
	}
	return v, true
}
