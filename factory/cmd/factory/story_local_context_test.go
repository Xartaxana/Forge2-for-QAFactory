// card: C3-2, A27

package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"factory/tools/record"
)

// Expected from C3-2 reads, edges and K15, A27 and local operator scope:
// only current references and short, untrusted text; no live waiver or launch.
func TestInstalledLocalStoryContext(t *testing.T) {
	root, digest := fixture(t)
	const id = basketStory
	args := []string{"story", "local", "context", "--story", id}
	invoke(t, root, 0, "story", "local", "start", "--story", id)
	if !strings.Contains(basketContext(t, root, "sources", "ready"), `"untrusted_goal":{"status":"unknown"`) {
		t.Fatal("missing goal presented as known")
	}
	for _, invalid := range [][]string{{"--stage", "report"}, {"--stage", ""}, {"--details"}, {"--launch"}} {
		invoke(t, root, 1, append(args, invalid...)...)
	}
	checkPausedStoryContext(t, root)
	packet := localBasketPackets(t)
	checkRevisedGoal(t, root, packet("sources"))

	advanceBasket(t, root, "product", packet("product"))
	if !strings.Contains(basketContext(t, root, "plan", "ready"), "FND-1") {
		t.Fatal("live finding missing")
	}
	advanceBasket(t, root, "plan", packet("plan"))
	raw := basketContext(t, root, "tests", "ready", "requirements", "expectations", "checks", "questions", "runs", "evidence", "assumptions")
	if !strings.Contains(raw, "Check revised total") || !strings.Contains(raw, "CHK-1") || strings.Contains(raw, "SRC-1") {
		t.Fatal("goal or declared inputs lost", raw)
	}
	advanceBasket(t, root, "tests", packet("tests"))
	basketContext(t, root, "reds", "ready", "requirements", "checks", "cases", "tests", "runs", "results", "evidence")
	advanceBasket(t, root, "reds", packet("reds"))
	raw = basketContext(t, root, "report", "ready")
	if !strings.Contains(raw, "BUG-1") || !strings.Contains(raw, "SRC-1") || !strings.Contains(raw, "RES-1") {
		t.Fatal("wildcard lost live inputs", raw)
	}
	advanceBasket(t, root, "report", packet("report"))
	invoke(t, root, 1, args...)
	invoke(t, root, 0, "record", "init", "--story", "OTHER", "--route", "story")
	invoke(t, root, 1, "story", "local", "context", "--story", "OTHER")
	checkWithdrawnInputs(t, root)
	t.Setenv("FACTORY_TRUST_SHA256", strings.Repeat("0", 64))
	invoke(t, root, 1, args...)
	t.Setenv("FACTORY_TRUST_SHA256", digest)
	t.Setenv("FACTORY_KIND", "")
	invoke(t, root, 1, args...)
}

func checkWithdrawnInputs(t *testing.T, root string) {
	t.Helper()
	invoke(t, root, 0, "record", "stale", "--story", basketStory, "--id", "FND-1", "--reason", "withdrawn")
	advanceBasket(t, root, "product", []record.Draft{})
	raw := basketContext(t, root, "plan", "ready")
	if strings.Contains(raw, "FND-1") || !strings.Contains(raw, `"section":"findings","status":"not recorded"`) {
		t.Fatal("stale finding presented as live or empty", raw)
	}
	invokeJSON(t, root, 0, json.RawMessage(`{"rows":[{"section":"understanding","fields":{"goal":"private competing goal"}}]}`),
		"record", "add", "--story", basketStory, "--stage", "sources")
	if !strings.Contains(basketContext(t, root, "sources", "ready"), `"untrusted_goal":{"status":"unknown"`) {
		t.Fatal("competing goals must stay unknown")
	}
}

func checkPausedStoryContext(t *testing.T, root string) {
	t.Helper()
	const id = basketStory
	question := invokeJSON(t, root, 0, map[string]string{"text": "private question"}, "record", "ask-local", "--story", id, "--stage", "sources")
	var qid string
	if err := json.Unmarshal([]byte(question), &qid); err != nil {
		t.Fatal(err)
	}
	invokeJSON(t, root, 0, map[string]string{"text": "private answer"}, "record", "answer-local", "--story", id, "--stage", "sources", "--id", qid)
	basketContext(t, root, "sources", "paused")
	invoke(t, root, 0, "record", "resume", "--story", id, "--stage", "sources")
}

func advanceBasket(t *testing.T, root, stage string, drafts []record.Draft) {
	t.Helper()
	invokeJSON(t, root, 0, map[string]any{"rows": drafts}, "story", "local", "advance", "--story", basketStory, "--stage", stage)
}

func checkRevisedGoal(t *testing.T, root string, sources []record.Draft) {
	t.Helper()
	short := strings.Repeat("x", 256)
	for _, row := range sources {
		if row.Section == "understanding" {
			row.Fields["goal"] = short
		}
	}
	advanceBasket(t, root, "sources", sources)
	raw := basketContext(t, root, "product", "ready", "sources", "understanding", "requirements", "questions")
	if !strings.Contains(raw, short) {
		t.Fatal("lost a short goal")
	}
	for _, revision := range []struct{ previous, text string }{{"UND-1", "private" + strings.Repeat("x", 250)}, {"UND-2", "Check revised total"}} {
		row := record.Draft{Section: "understanding", Fields: map[string]any{"goal": revision.text}}
		invokeJSON(t, root, 0, map[string]any{"rows": []record.Draft{row}}, "record", "revise", "--story", basketStory, "--stage", "sources", "--id", revision.previous)
		invoke(t, root, 1, "story", "local", "context", "--story", basketStory, "--stage", "product")
		advanceBasket(t, root, "sources", []record.Draft{})
		raw = basketContext(t, root, "product", "ready")
	}
	if strings.Contains(raw, "UND-1") || strings.Contains(raw, "UND-2") || !strings.Contains(raw, "Check revised total") ||
		!strings.Contains(raw, "Empty costs zero") || !strings.Contains(raw, "no open questions") {
		t.Fatal("goal, requirement or explicit empty missing", raw)
	}
}

func basketContext(t *testing.T, root, next, status string, want ...string) string {
	t.Helper()
	const id = basketStory
	args := []string{"story", "local", "context", "--story", id}
	load := []string{"record", "load", "--story", id}
	before := invoke(t, root, 0, load...)
	raw := invoke(t, root, 0, args...)
	var got struct {
		Story, Next, Status, X7 string
		Reads                   []struct{ Section string }
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil || got.Story != id ||
		got.Next != next || got.Status != status || got.X7 != "unknown" || got.Reads == nil {
		t.Fatal("bad local context", err, raw)
	}
	var names []string
	for _, read := range got.Reads {
		names = append(names, read.Section)
	}
	if want != nil && !slices.Equal(names, want) || next == "sources" && len(names) != 0 {
		t.Fatal("wrong reader scope", names)
	}
	for _, key := range []string{"X1 (exit; row_or_empty)", "X7 (exit; knowledge_outcome)", "craft/", "untrusted", "factory record load"} {
		if !strings.Contains(raw, key) {
			t.Fatal("missing", key, raw)
		}
	}
	for _, leak := range []string{"private", "factory ask", "The basket total is five", "empty got", basketCase, "Check zero and one item."} {
		if strings.Contains(raw, leak) {
			t.Fatal("leaked", leak, raw)
		}
	}
	if raw != invoke(t, root, 0, append(args, "--stage", next)...) || before != invoke(t, root, 0, load...) {
		t.Fatal("reread changed the context or story")
	}
	return raw
}
