// card: A8
package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Expected from A8 K1-3 and AR-28: only the supplied change is compared.
// Naming it cannot close a gate; revising a check invalidates the old link.
func TestGroundingPreview(t *testing.T) {
	root, _ := fixture(t)
	const story = "LOCAL-DIFF"
	invoke(t, root, 0, "record", "init", "--story", story, "--route", "story")
	add := func(stage, input string) {
		t.Helper()
		invokeJSON(t, root, 0, json.RawMessage(input), "record", "add", "--story", story, "--stage", stage)
	}
	add("sources", `{"rows":[{"section":"requirements","fields":{"text":"empty total"}}]}`)
	add("plan", `{"rows":[{"section":"checks","fields":{"requirement":"REQ-1","then":["zero"]}}]}`)
	const packet = `{"base":"sample-before","source":"synthetic","complete":true,
		"hunks":[{"path":"lib/total.go","line":8,"removed":"old","added":"new"}],"links":[]}`
	const link = `[{"ids":["H-a286801a7f1c"],"requirement":"REQ-1","checks":["CHK-1"]}]`
	mapped := strings.Replace(packet, "[]", link, 1)
	args := []string{"grounding", "preview", "--story", story}
	check := func(raw string, code int, want ...string) {
		t.Helper()
		out := invokeJSON(t, root, code, json.RawMessage(raw), args...)
		if !json.Valid([]byte(out)) || !strings.Contains(out, `"gate":"unknown"`) {
			t.Fatal("expected a local JSON preview", out)
		}
		for _, field := range want {
			if !strings.Contains(out, field) {
				t.Fatal(field, out)
			}
		}
	}
	before := invoke(t, root, 0, "record", "load", "--story", story)
	invoke(t, root, 2, "grounding", "preview", "--story", story, "--base", "untrusted")
	if out := invokeJSON(t, root, 2, json.RawMessage(mapped), "grounding", "preview", "--story", "MISSING"); !strings.Contains(out, `"mechanical":"unknown"`) {
		t.Fatal(out)
	}
	check(packet, 1, "H-a286801a7f1c", "F-ed5324709757", `"state":"uncovered"`, `"mechanical":"debt"`)
	check(strings.Replace(mapped, ":8,", ":80,", 1), 2, `"state":"covered"`, `"mechanical":"mapped"`, "REQ-1", "CHK-1")
	check(strings.Replace(mapped, "new", "replacement", 1), 1, "unknown or stale", `"state":"uncovered"`)
	check(strings.Replace(mapped, "true", "false", 1), 2, `"mechanical":"unknown"`)
	if invoke(t, root, 0, "record", "load", "--story", story) != before {
		t.Fatal("preview edited the story")
	}
	invoke(t, root, 0, "record", "stale", "--story", story, "--id", "CHK-1", "--reason", "withdrawn")
	check(mapped, 1, `"state":"uncovered"`, "live check")
	t.Setenv("FACTORY_AGENT", "")
	if out := invokeJSON(t, root, 2, json.RawMessage(mapped), args...); !strings.Contains(out, "outside a factory launch") {
		t.Fatal(out)
	}
}
