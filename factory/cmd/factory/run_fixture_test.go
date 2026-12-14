// card: C4-4, L-337JGZ

package main

import (
	"encoding/json"
	"strings"
	"testing"

	runfixture "factory/tools/run_fixture"
)

// Expected from C4-4 local slice and the basket source: the unit price is
// five. No control can grant a project result or alter a checkpoint.
func TestInstalledBasketControls(t *testing.T) {
	root, digest := fixture(t)
	invoke(t, root, 0, "story", "local", "start", "--story", basketStory)
	packet := localBasketPackets(t)
	for _, stage := range []string{"sources", "product", "plan"} {
		advanceBasket(t, root, stage, packet(stage))
	}
	args := []string{"run_fixture", "--story", basketStory, "--obligation", "CHK-1.1"}
	before := invoke(t, root, 0, "record", "load", "--story", basketStory)
	raw := invoke(t, root, 0, args...)
	var got struct {
		Results []struct {
			Variant, Outcome string
			Empty, One       int
		}
	}
	if json.Unmarshal([]byte(raw), &got) != nil || len(got.Results) != 2 {
		t.Fatal("expected paired fixture controls", raw)
	}
	clean, seed := got.Results[0], got.Results[1]
	if clean.Variant != "clean" || clean.Outcome != "passed" || clean.Empty != 0 || clean.One != 5 ||
		seed.Variant != "seeded-minimum" || seed.Outcome != "failed" || seed.Empty != 5 || seed.One != 5 {
		t.Fatal("empty-basket discrepancy or adjacent control lost", raw)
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
	refusal := invokeJSON(t, root, 1, map[string]any{"rows": drafts}, "story", "local", "advance", "--story", basketStory, "--stage", "tests")
	if !strings.Contains(refusal, "path") {
		t.Fatal("fixture receipt was not reserved", refusal)
	}
	t.Setenv("FACTORY_TRUST_SHA256", strings.Repeat("0", 64))
	invoke(t, root, 1, args...)
	t.Setenv("FACTORY_TRUST_SHA256", digest)
	t.Setenv("FACTORY_AGENT", "")
	invoke(t, root, 1, args...)
}

func assertFixtureReport(t *testing.T, root string) {
	t.Helper()
	var got struct {
		reportView
		Fixture *runfixture.Observation `json:"local_fixture_run"`
	}
	body := readDraftReceipt(t, root, basketStory, "test_report")
	digest := readLocalFacts(t, root, basketStory, "test_report", &got)
	assertMatchingFacts(t, body, digest)
	for _, expected := range []string{"Associated with Check 1.1", "Clean control: passed", "Seeded defect control: failed", "not a test result on the project"} {
		if !strings.Contains(body, expected) {
			t.Fatal("missing", expected)
		}
	}
	if strings.Contains(body, "CHK-1.1") {
		t.Fatal("draft exposed an internal identifier")
	}
	if got.Fixture == nil || got.Fixture.Obligation != "CHK-1.1" || len(got.Fixture.Results) != 2 ||
		got.Fixture.Results[1].Outcome != "failed" {
		t.Fatal("report missing the paired fixture observation", got.Fixture)
	}
	if len(got.Trace) != 2 || got.Trace[0].Outcome != "could not verify" || len(got.ReportedFailures) != 0 {
		t.Fatal("fixture receipt was counted as a project outcome", got.reportView)
	}
}
