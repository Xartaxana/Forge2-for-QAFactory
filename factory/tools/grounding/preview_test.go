// card: A8
package grounding_test

import (
	"fmt"
	"strings"
	"testing"

	"factory/tools/grounding"
	"factory/tools/local"
	"factory/tools/record"
)

// Expected from A8 K1-4 and the local text framing: take the first 12
// lowercase hex digits of SHA-256("lib/total.go" + NUL + "old" + NUL +
// "new") for H-, and of SHA-256("lib/total.go") for F-. No offsets.
const (
	story  = "sample"
	block  = `{"path":"lib/total.go","line":%d,"removed":"old","added":"new"}`
	link   = `{"ids":["H-a286801a7f1c"],"requirement":"REQ-1"}`
	omit   = `{"ids":["F-ed5324709757"],"out_of_scope":"supplied reason"}`
	change = `{"base":"before","source":"sample","complete":true,"hunks":[%s],"links":[%s]}`
)

func packet(links string) string { return fmt.Sprintf(change, fmt.Sprintf(block, 1), links) }

func add(t *testing.T, s local.Store, stage, section string, fields map[string]any) {
	t.Helper()
	if _, err := record.Add(s, story, stage, []record.Draft{{Section: section, Fields: fields}}); err != nil {
		t.Fatal(err)
	}
}

func setupPlan(t *testing.T) local.Store {
	t.Helper()
	s := local.Store{Package: "../..", Work: t.TempDir(), ApprovedDigest: strings.Repeat("a", 64),
		Redact: func(text string) string { return strings.ReplaceAll(text, "private-value", "masked") }}
	if err := record.Init(s, story, "story", "", "comparison"); err != nil {
		t.Fatal(err)
	}
	add(t, s, "sources", "requirements", map[string]any{"text": "empty total"})
	add(t, s, "sources", "requirements", map[string]any{"text": "item total"})
	add(t, s, "plan", "checks", map[string]any{"requirement": "REQ-1", "then": []string{"zero"}})
	add(t, s, "plan", "checks", map[string]any{"requirement": "REQ-2"})
	return s
}

func preview(t *testing.T, s local.Store, input, want string) grounding.Result {
	t.Helper()
	r, err := grounding.Preview(s, story, strings.NewReader(input))
	if err != nil || r.Mechanical != want || r.Gate != "unknown" || (r.ExitCode() == 1) != (want == "debt") {
		t.Fatalf("want %s, got %s: %v, %v", want, r.Mechanical, r.Findings, err)
	}
	return r
}

type failure struct{ name, input, want string }

func failures(atLimit string) []failure {
	one := fmt.Sprintf(block, 1)
	replace := func(from, to string) string { return strings.Replace(packet(omit), from, to, 1) }
	return []failure{
		{"wildcard", packet(`{"ids":["H-*"],"requirement":"REQ-1"}`), "debt"},
		{"unrelated check", packet(`{"ids":["F-ed5324709757"],"requirement":"REQ-2","checks":["CHK-1"]}`), "debt"},
		{"check without obligations", packet(`{"ids":["F-ed5324709757"],"requirement":"REQ-2","checks":["CHK-2"]}`), "debt"},
		{"explicit empty checks", packet(`{"ids":["F-ed5324709757"],"requirement":"REQ-1","checks":[]}`), "debt"},
		{"no check to infer", packet(`{"ids":["F-ed5324709757"],"requirement":"REQ-2"}`), "debt"},
		{"unknown requirement", packet(`{"ids":["F-ed5324709757"],"requirement":"REQ-3"}`), "debt"},
		{"blank reason", packet(`{"ids":["F-ed5324709757"],"out_of_scope":"  "}`), "debt"},
		{"mixed scope", packet(`{"ids":["F-ed5324709757"],"out_of_scope":"note","requirement":"REQ-1"}`), "debt"},
		{"no targets", packet(`{"ids":[],"out_of_scope":"note"}`), "debt"},
		{"file contradicts hunk", packet(link + "," + omit), "debt"},
		{"empty input", "", "unknown"},
		{"broken object", "{", "unknown"},
		{"missing fields", "{}", "unknown"},
		{"beyond limit", atLimit + " ", "unknown"},
		{"two packets", packet(omit) + packet(omit), "unknown"},
		{"null checks", packet(`{"ids":["F-ed5324709757"],"requirement":"REQ-1","checks":null}`), "unknown"},
		{"incomplete", replace("true", "false"), "unknown"},
		{"no hunks", replace(one, ""), "unknown"},
		{"same offset", replace(one, one+","+one), "unknown"},
		{"outside path", replace("lib/", "../"), "unknown"},
		{"unchanged", replace("old", "new"), "unknown"},
		{"unsafe edit", replace("old", "private-value"), "unknown"},
		{"unsafe reason", replace("reason", "private-value"), "unknown"},
		{"unsafe source", replace("sample", "private-value"), "unknown"},
		{"forged ID", replace(`"line":1`, `"line":1,"id":"forged"`), "unknown"},
		{"duplicate key", replace(`"line":1`, `"line":1,"line":2`), "unknown"},
		{"deep nesting", replace("true", strings.Repeat("[", 70)+strings.Repeat("]", 70)), "unknown"},
		{"bad UTF-8", replace("old", string([]byte{255})), "unknown"},
		{"unpaired surrogate", replace("old", `\ud800`), "unknown"},
		{"unpaired low surrogate", replace("new", `\udc00`), "unknown"},
		{"literal replacement character", replace("old", string(rune(0xfffd))), "unknown"},
		{"ambiguous path", replace("lib", `\ud801`), "unknown"},
		{"ambiguous label", replace("sample", `\ud800`), "unknown"},
	}
}

func checkFileLink(t *testing.T, s local.Store) {
	t.Helper()
	many := make([]string, 3000)
	for i := range many {
		many[i] = fmt.Sprintf(block, i+1)
	}
	r := preview(t, s, fmt.Sprintf(change, strings.Join(many, ","), omit), "mapped")
	if len(r.Hunks) != 3000 || r.Hunks[1].ID != "H-a286801a7f1c#2" || r.Hunks[2999].ID != "H-a286801a7f1c#3000" {
		t.Fatal("equal hunks must keep every occurrence")
	}
	for _, h := range r.Hunks {
		if h.State != "out_of_scope" {
			t.Fatal("file ID missed hunk", h)
		}
	}
}

// Expected from A8 K1-4, K6 and AR-26/28/29: file IDs name all hunks,
// unknown inputs never pass, and a role alone judges the reason and impact.
func TestSuppliedChange(t *testing.T) {
	s := setupPlan(t)
	valid := packet(omit)
	atLimit := valid + strings.Repeat(" ", 1<<20-len(valid))
	preview(t, s, atLimit, "mapped")
	// A8: two lossless encodings of the same text must have one identity.
	pair := preview(t, s, strings.Replace(valid, "old", `\ud83d\ude00`, 1), "mapped")
	literal := preview(t, s, strings.Replace(valid, "old", string(rune(0x1f600)), 1), "mapped")
	if pair.Hunks[0].ID != literal.Hunks[0].ID {
		t.Fatal("valid supplementary character changed identity")
	}
	for _, tc := range failures(atLimit) {
		t.Run(tc.name, func(t *testing.T) {
			r := preview(t, s, tc.input, tc.want)
			if len(r.Findings) == 0 || strings.Contains(fmt.Sprint(r), "private-value") {
				t.Fatal("missing or unsafe finding", r)
			}
			if tc.want == "debt" && (len(r.Hunks) != 1 || r.Hunks[0].State != "uncovered") {
				t.Fatal("invalid link credited", r)
			}
			if tc.want == "unknown" && len(r.Hunks) != 0 {
				t.Fatal("partial comparison", r)
			}
		})
	}
	checkFileLink(t, s)
	if r := preview(t, s, packet(link), "mapped"); len(r.Links) != 1 || len(r.Links[0].Checks) != 1 || r.Links[0].Checks[0] != "CHK-1" {
		t.Fatal("missing unique live check", r)
	}
	add(t, s, "plan", "checks", map[string]any{"requirement": "REQ-1", "then": []string{"empty"}})
	preview(t, s, packet(link), "debt")
	if err := record.Stale(s, story, []string{"REQ-1"}, "withdrawn"); err != nil {
		t.Fatal(err)
	}
	preview(t, s, packet(link), "debt")
}
