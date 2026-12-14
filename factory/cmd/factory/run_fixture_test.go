// card: C4-4, L-337JGZ

package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// Expected from PR 101 review item 7 and C4-4. The installed factory must
// reject the example command and keep unverified project checks open.
func TestInstalledBasketControls(t *testing.T) {
	root, _ := fixture(t)
	invoke(t, root, 0, "story", "start", "--story", basketStory, "--route", "none", "--follows", "story", "--mode", "live")
	packet := localBasketPackets(t)
	for _, stage := range []string{"sources", "product", "plan"} {
		advanceBasket(t, root, stage, packet(stage))
	}
	args := []string{"run_fixture", "--story", basketStory, "--obligation", "CHK-1.1"}
	before := invoke(t, root, 0, "record", "load", "--story", basketStory)
	if usage := invoke(t, root, 2, args...); strings.Contains(usage, "run_fixture") {
		t.Fatal("installed factory advertised a synthetic control", usage)
	}
	if before != invoke(t, root, 0, "record", "load", "--story", basketStory) {
		t.Fatal("fixture changed the story")
	}
	assertFixtureReport(t, root)
	drafts := packet("tests")
	for _, row := range drafts {
		if row.Section == "cases" {
			row.Fields["path"] = "stories/" + basketStory + "/facts/basket-receipt.json"
		}
	}
	refusal := invokeJSON(t, root, 1, map[string]any{"rows": drafts}, "story", "advance", "--story", basketStory, "--stage", "tests")
	if !strings.Contains(refusal, "path") {
		t.Fatal("fixture receipt was not reserved", refusal)
	}
}

func assertFixtureReport(t *testing.T, root string) {
	t.Helper()
	var got struct {
		reportView
		Fixture json.RawMessage `json:"local_fixture_run"`
	}
	body := readDraftReceipt(t, root, basketStory, "test_report")
	digest := readLocalFacts(t, root, basketStory, "test_report", &got)
	assertMatchingFacts(t, body, digest)
	if got.Fixture != nil || strings.Contains(body, "Bundled basket fixture") || strings.Contains(body, "Seeded defect control") {
		t.Fatal("synthetic controls leaked into the project report", body)
	}
	if strings.Contains(body, "CHK-1.1") {
		t.Fatal("draft exposed an internal identifier")
	}
	if len(got.Trace) != 2 || got.Trace[0].Outcome != "could not verify" || len(got.ReportedFailures) != 0 {
		t.Fatal("fixture receipt was counted as a project outcome", got.reportView)
	}
}
