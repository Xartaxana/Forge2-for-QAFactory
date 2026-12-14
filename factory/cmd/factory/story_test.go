// card: C4-1, A27

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func invokeJSON(t *testing.T, root string, want int, packet any, args ...string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stage-*.json")
	if err != nil {
		t.Fatal(err)
	}
	previous := os.Stdin
	defer func() {
		os.Stdin = previous
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := json.NewEncoder(f).Encode(packet); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	os.Stdin = f
	return invoke(t, root, want, args...)
}

// C3-1, C4-1: old entrances, unsupported modes and unverified launches
// must leave the sole typed record untouched, including before creation.
func TestOneStoryWriter(t *testing.T) {
	root, _ := fixture(t)
	file := filepath.Join(".light-factory", "stories", "QA-1", "record.yaml")
	refuse := func() {
		t.Helper()
		for _, line := range []string{
			"story guide start --story QA-1 --goal Check",
			"story local start --story QA-1",
			"record init --story QA-1 --route story",
			"record init --story QA-1 --route none --follows story --mode live",
			"story start --story QA-1 --route none --follows story --mode comparison",
			"story start --story QA-1 --route none --follows story --mode night",
			"story start --story QA-1 --route none --follows story --mode live --mode comparison",
			"story start --story QA-1 --route none --follows wrong --mode live",
			"story next --story QA-1 --mode comparison --stage sources",
			"story resume --story QA-1 --mode comparison",
		} {
			invoke(t, root, 1, strings.Fields(line)...)
		}
		for _, mode := range []string{"live", "comparison", "night"} {
			got := invoke(t, root, 1, "story", "start", "--story", "QA-1", "--route", "story", "--mode", mode)
			if !strings.Contains(got, "no_move: host_launch") {
				t.Fatal(got)
			}
		}
	}
	refuse()
	invoke(t, root, 0, "context", "--free", "--story", "QA-1")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("unexpected story file", err)
	}
	invoke(t, root, 0, "story", "start", "--story", "QA-1", "--route", "none", "--follows", "story", "--mode", "live")
	before, err := os.ReadFile(file)
	if err != nil || !bytes.Contains(before, []byte(`"schema":"record/1"`)) {
		t.Fatal("missing typed story", err)
	}
	refuse()
	invoke(t, root, 0, "record", "check", "--story", "QA-1")
	invoke(t, root, 0, "story", "resume", "--story", "QA-1")
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(before, after) {
		t.Fatal("checkpoint changed", err)
	}
}

// C4-1: follow the story without a verified launch, with the goal in
// understanding and the same sequence visible from a fresh session.
func TestAgentLedStoryInApprovedCopy(t *testing.T) {
	root, digest := fixture(t)
	const id = "QA-1"
	start := []string{"story", "start", "--story", id, "--route", "none", "--follows", "story", "--mode", "live"}
	t.Setenv("FACTORY_TRUST_SHA256", strings.Repeat("0", 64))
	invoke(t, root, 1, start...)
	t.Setenv("FACTORY_TRUST_SHA256", digest)
	invoke(t, root, 0, "knowledge", "add", "--text", "Use sample data", "--source", "found:README", "--by", "session", "--scope", "project", "--applies", "all")
	invoke(t, root, 0, start...)
	load := func() string { return invoke(t, root, 0, "record", "load", "--story", id) }
	before := load()
	for _, want := range []string{`"schema":"record/1"`, `"route":"none"`, `"follows":"story"`} {
		if !strings.Contains(before, want) {
			t.Fatal(want, before)
		}
	}
	invoke(t, root, 1, "story", "start", "--story", "qa-1", "--route", "none", "--follows", "story", "--mode", "live")
	advance := func(code int, batch any) {
		t.Helper()
		invokeJSON(t, root, code, batch, "story", "advance", "--story", id, "--stage", "sources")
	}
	advance(1, map[string]any{"rows": []string{}})
	advance(1, map[string]any{"stage": "sources", "rows": []any{}, "knowledge_given": []any{}})
	if load() != before {
		t.Fatal("rejected packet changed the story")
	}
	batch := json.RawMessage(`{"rows":[{"section":"sources","empty":"no_sources"},{"section":"understanding","fields":{"goal":"Check the catalog"}},{"section":"requirements","empty":"no_requirements"},{"section":"questions","empty":"no_questions"}]}`)
	advance(0, batch)
	after := load()
	advance(1, batch)
	ctx := invoke(t, root, 0, "story", "context", "--story", id)
	if !strings.Contains(ctx, "Use sample data") || !strings.Contains(ctx, "Check the catalog") {
		t.Fatal(ctx)
	}
	got := invoke(t, root, 0, "story", "resume", "--story", id)
	if !strings.Contains(got, `"next":"product"`) || !strings.Contains(got, `"x7":"unknown"`) || load() != after {
		t.Fatal(got)
	}
	if tickets := invoke(t, root, 0, "journal", "tickets"); !strings.Contains(tickets, "Check the catalog") {
		t.Fatal(tickets)
	}
}

// A47–A50 R7–R10, C4-1: a voluntary record can hold a real plan without
// a route, a second request or a fabricated gate decision.
func TestFreeRequestKeepsOptionalPlan(t *testing.T) {
	root, _ := fixture(t)
	const id = "PLAN-7"
	first := invoke(t, root, 0, "context", "--free", "--story", id)
	_, tail, ok := strings.Cut(first, "reread with --request ")
	if !ok {
		t.Fatal("missing request id")
	}
	request, _, _ := strings.Cut(tail, "\n")
	load := func() string { return invoke(t, root, 0, "record", "load", "--story", id) }
	invoke(t, root, 1, "record", "load", "--story", id)
	start := []string{"story", "start", "--story", id, "--route", "none", "--mode", "live"}
	invoke(t, root, 0, start...)
	add := func(stage, rows string) {
		t.Helper()
		invokeJSON(t, root, 0, json.RawMessage(rows), "record", "add", "--story", id, "--stage", stage)
	}
	add("sources", `{"rows":[
		{"section":"sources","fields":{"text":"The catalog must accept a blank search."}},
		{"section":"requirements","fields":{"source":"SRC-1","text":"Blank search lists everything."},"from":["SRC-1"]},
		{"section":"understanding","fields":{"goal":"Check blank search"}}
	]}`)
	add("plan", `{"rows":[
		{"section":"expectations","fields":{"requirement":"REQ-1","kind":"source"}},
		{"section":"checks","fields":{"requirement":"REQ-1","then":["All products returned","Check a filtered query next"]},"from":["EXP-1"]}
	]}`)
	before := load()
	for _, key := range []string{`"route":"none"`, "Check a filtered query next", "CHK-1"} {
		if !strings.Contains(before, key) {
			t.Fatal(before)
		}
	}
	if strings.Contains(before, `"follows"`) || strings.Contains(before, "local_checkpoints") {
		t.Fatal(before)
	}
	invoke(t, root, 0, "context", "--free", "--request", request)
	invoke(t, root, 1, start...)
	invoke(t, root, 1, "story", "resume", "--story", id)
	invoke(t, root, 1, "story", "start", "--story", id, "--route", "none", "--follows", "story", "--mode", "live")
	if after := load(); after != before {
		t.Fatal("reread or failed start changed the free plan")
	}
	checkStarts(t, 1)
}
