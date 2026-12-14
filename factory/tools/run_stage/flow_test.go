// card: C4-1, A27

package runstage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"factory/tools/record"
	"factory/tools/rows"
)

const shippedRoot = "../.."

func sample(t *testing.T) ([]rows.Stage, fixture) {
	t.Helper()
	stages, err := rows.Load(shippedRoot)
	if err != nil {
		t.Fatal(err)
	}
	f := fixture{Kind: "synthetic"}
	for _, stage := range stages {
		output := stageOutput{Stage: stage.ID, KnowledgeGiven: []string{}}
		for _, section := range stage.Required {
			output.Rows = append(output.Rows, record.Entry{Section: section, Text: "fixture observation"})
		}
		if stage.ID == "report" {
			output.Rows = append(output.Rows, record.Entry{Section: "delivery", Text: "sample test report"})
		}
		f.Steps = append(f.Steps, output)
	}
	f.Steps[0].KnowledgeGiven = []string{"KN-1"}
	f.Steps[0].KnowledgeOutcome = []knowledgeOutcome{{ID: "KN-1", Outcome: "done"}}
	return stages, f
}

func runFixture(t *testing.T, f fixture) (string, error) {
	t.Helper()
	payload, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	err = Run(shippedRoot, []string{"replay"}, bytes.NewReader(payload), &b)
	return b.String(), err
}

// Expected from A27 K1: six stages, state carried between their scoped reads.
func TestReplayWalksShippedStory(t *testing.T) {
	stages, f := sample(t)
	want := []string{"sources", "product", "plan", "tests", "reds", "report"}
	i := 0
	got, err := walk(stages, func(h handoff) (stageOutput, error) {
		if h.stage.ID != want[i] {
			t.Fatalf("stage %d: %s", i, h.stage.ID)
		}
		if h.stage.ID != "report" {
			for _, row := range h.prior {
				if !slices.Contains(h.stage.Reads, row.Section) {
					t.Fatalf("unscoped read: %s", row.Section)
				}
			}
		} else if len(h.prior) == 0 {
			t.Fatal("report missing earlier observations")
		}
		i++
		return f.Steps[i-1], nil
	})
	if err != nil || len(got.Steps) != 6 || got.Steps[0].ReadRows != 0 || got.Steps[1].ReadRows == 0 {
		t.Fatalf("%+v %v", got, err)
	}
	out, err := runFixture(t, f)
	wantSHA := fmt.Sprintf("%x", sha256.Sum256([]byte("sample test report")))
	if err != nil || !strings.Contains(out, "unmeasured: no host launch") || !strings.Contains(out, wantSHA) || strings.Contains(out, "sample test report") {
		t.Fatalf("%s %v", out, err)
	}
}

// Expected from A27 K3 and X7: no missing required leaf or unresolved knowledge is passed.
func TestReplayStopsWithoutEvidence(t *testing.T) {
	for _, kind := range []string{"X1", "X7", "stage", "report"} {
		t.Run(kind, func(t *testing.T) {
			_, f := sample(t)
			switch kind {
			case "X1":
				f.Steps[0].Rows = nil
			case "X7":
				f.Steps[0].KnowledgeOutcome = nil
			case "stage":
				f.Steps[0], f.Steps[1] = f.Steps[1], f.Steps[0]
			case "report":
				last := &f.Steps[len(f.Steps)-1]
				last.Rows = last.Rows[:len(last.Rows)-1]
			}
			out, err := runFixture(t, f)
			if err == nil || !strings.Contains(err.Error(), kind) || out != "" {
				t.Fatalf("%s %v", out, err)
			}
		})
	}
}

// Expected from A27 K3: an explicit empty is not identical to missing data.
func TestExplicitEmptyAndOutsideLeaf(t *testing.T) {
	_, f := sample(t)
	first := &f.Steps[0].Rows[0]
	first.Text, first.EmptyReason = "", "not applicable to this synthetic case"
	if _, err := runFixture(t, f); err != nil {
		t.Fatal(err)
	}
	first.Section = "permissions"
	if _, err := runFixture(t, f); err == nil || !strings.Contains(err.Error(), "outside") {
		t.Fatal(err)
	}
}

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) { return 0, errors.New("output closed") }

// Expected from A27: no unproved host launch, and only local fixtures for this witness.
func TestPlanAndEntryBoundaries(t *testing.T) {
	var out bytes.Buffer
	if err := Run(shippedRoot, []string{"plan"}, nil, &out); err != nil || !strings.Contains(out.String(), reportCondition) {
		t.Fatalf("%s %v", out.String(), err)
	}
	if err := Run(shippedRoot, []string{"plan"}, nil, closedWriter{}); err == nil {
		t.Fatal("discarded write failure")
	}
	if err := Run("", []string{"start"}, nil, &out); err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Fatal(err)
	}
	if err := Run("", nil, nil, &out); err == nil {
		t.Fatal("accepted missing action")
	}
	_, nonFixture := sample(t)
	nonFixture.Kind = "host"
	if got, err := runFixture(t, nonFixture); err == nil || got != "" {
		t.Fatal("accepted non-fixture data")
	}
	if err := Run(shippedRoot, []string{"replay"}, strings.NewReader(`{"kind":"synthetic","steps":[]}`), &out); err == nil {
		t.Fatal("accepted incomplete route")
	}
}

// Expected from C4-1: the next step cannot skip unfinished evidence.
func TestNextUsesAcceptedPrefix(t *testing.T) {
	_, f := sample(t)
	var out bytes.Buffer
	if err := Run(shippedRoot, []string{"next"}, strings.NewReader(`{"kind":"synthetic","steps":[]}`), &out); err != nil || !strings.Contains(out.String(), "sources") {
		t.Fatal(out.String(), err)
	}
	six := f
	f.Steps = f.Steps[:1]
	payload, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	var read nextStage
	if err = Run(shippedRoot, []string{"next"}, bytes.NewReader(payload), &out); err != nil {
		t.Fatal(out.String(), err)
	}
	if err := json.Unmarshal(out.Bytes(), &read); err != nil || read.Stage.ID != "product" || len(read.Inputs) == 0 {
		t.Fatal(out.String(), err)
	}
	for _, row := range read.Inputs {
		if row.Stage != "sources" || row.Seq < 1 || !slices.Contains(read.Stage.Reads, row.Section) {
			t.Fatal(row)
		}
	}
	six.Steps = six.Steps[:len(six.Steps)-1]
	encoded, err := json.Marshal(six)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err = Run(shippedRoot, []string{"next"}, bytes.NewReader(encoded), &out); err != nil || !strings.Contains(out.String(), reportCondition) {
		t.Fatal(out.String(), err)
	}
	f.Steps[0].KnowledgeGiven = nil
	payload, err = json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	if err = Run(shippedRoot, []string{"next"}, bytes.NewReader(payload), &out); err == nil || !strings.Contains(err.Error(), "X7") {
		t.Fatal(err)
	}
}

// X7 needs a real question link. Replay packets have no trusted question IDs.
func TestUnboundQuestion(t *testing.T) {
	_, f := sample(t)
	for _, question := range []string{"not a question id", "Q-1"} {
		f.Steps[0].KnowledgeOutcome[0] = knowledgeOutcome{ID: "KN-1", Outcome: "asked", Question: question}
		if out, err := runFixture(t, f); err == nil || !strings.Contains(err.Error(), "X7") || out != "" {
			t.Fatal(question, out, err)
		}
	}
}
