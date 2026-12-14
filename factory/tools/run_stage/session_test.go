// card: C3-1, C4-1, A27

package runstage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/record"
	secretrows "factory/tools/secret_rows"
)

func savedStore(t *testing.T) local.Store {
	t.Helper()
	pkg, err := filepath.Abs(shippedRoot)
	if err != nil {
		t.Fatal(err)
	}
	mask, err := secretrows.Load(pkg)
	if err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	work := filepath.Join(project, ".light-factory")
	if err := os.Mkdir(work, 0700); err != nil {
		t.Fatal(err)
	}
	return local.Store{Package: pkg, Work: work, Project: project, ApprovedDigest: strings.Repeat("a", 64), Redact: mask}
}

func packet(t *testing.T, step stageOutput) []byte {
	t.Helper()
	data, err := json.Marshal(step)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

const storyPath = "stories/QA-1/record.yaml"

func captured(t *testing.T, s local.Store) []byte {
	t.Helper()
	data, err := s.Read(storyPath)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func addNote(t *testing.T, s local.Store, text string) {
	t.Helper()
	args := []string{"add", "--text", text, "--source", "found:README", "--by", "session", "--applies", "all", "--scope", "project"}
	if err := knowledge.Run(s, args, io.Discard); err != nil {
		t.Fatal(err)
	}
}

func readGuidedView(t *testing.T, data []byte) savedView {
	t.Helper()
	var v savedView
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	wantRoute := storyRoute{Route: "none", Follows: "story", Mode: "live", Decision: "agent_path", HostLaunch: "unproven"}
	if v.storyRoute != wantRoute || v.Path != "guided" || v.Goal != "Check my cart" {
		t.Fatalf("wrong guided handoff: %+v", v)
	}
	return v
}

// expected from: C4-1 resume, X1/X7, AR-8, AR-21 and the guided local-only boundary.
func TestSavedStory(t *testing.T) {
	s := savedStore(t)
	stages, f := sample(t)
	addNote(t, s, "First observation")
	var out bytes.Buffer
	if err := StartSaved(s, "QA-1", "Check my cart", &out); err != nil {
		t.Fatal(err)
	}
	addNote(t, s, "Later observation")
	first := captured(t, s)
	if StartSaved(s, "qa-1", "Replacement", io.Discard) == nil {
		t.Fatal("duplicate start replaced the original")
	}
	missing := f.Steps[0]
	missing.KnowledgeGiven, missing.KnowledgeOutcome = []string{}, nil
	if AdvanceSaved(s, "QA-1", bytes.NewReader(packet(t, missing)), io.Discard) == nil || !bytes.Equal(first, captured(t, s)) {
		t.Fatal("self-reported empty knowledge bypassed X7")
	}
	f.Steps[0].Rows = append(f.Steps[0].Rows, record.Entry{Section: "assumptions", Text: "Not for product"})
	for i, stage := range stages {
		view := readGuidedView(t, out.Bytes())
		if view.Stage == nil || view.Stage.ID != stage.ID || len(view.Guidance) == 0 || view.Status != "open" {
			t.Fatalf("bad stage %d: %s", i, &out)
		}
		if !slices.Equal(view.KnowledgeGiven, []string{"KN-1"}) || !strings.Contains(view.UntrustedKnowledge, "First observation") || strings.Contains(view.UntrustedKnowledge, "Later observation") {
			t.Fatal("knowledge changed mid-story")
		}
		if i == 1 && (len(view.Inputs) == 0 || strings.Contains(out.String(), "Not for product")) {
			t.Fatal("incorrectly scoped handoff")
		}
		checkpoint := captured(t, s)
		var resumed bytes.Buffer
		if err := ResumeSaved(s, "qa-1", &resumed); err != nil || !bytes.Equal(resumed.Bytes(), out.Bytes()) || !bytes.Equal(checkpoint, captured(t, s)) {
			t.Fatalf("resume changed the handoff: %v", err)
		}
		step := f.Steps[i]
		step.KnowledgeGiven, step.KnowledgeOutcome = f.Steps[0].KnowledgeGiven, f.Steps[0].KnowledgeOutcome
		out.Reset()
		if stage.ID == "report" {
			incomplete := step
			incomplete.Rows = step.Rows[:len(step.Rows)-1]
			if AdvanceSaved(s, "QA-1", bytes.NewReader(packet(t, incomplete)), &out) == nil || !bytes.Equal(checkpoint, captured(t, s)) {
				t.Fatal("report without delivery advanced")
			}
		}
		if err := AdvanceSaved(s, "QA-1", bytes.NewReader(packet(t, step)), &out); err != nil {
			t.Fatal(err)
		}
	}
	result := readGuidedView(t, out.Bytes())
	want := fmt.Sprintf("%x", sha256.Sum256([]byte("sample test report")))
	if result.Status != "complete" || result.ReportSHA256 != want || result.Delivery != "local only; not delivered" || result.Report != "sample test report" {
		t.Fatalf("missing local report: %s", &out)
	}
	if AdvanceSaved(s, "QA-1", bytes.NewReader(packet(t, f.Steps[0])), io.Discard) == nil {
		t.Fatal("completed story restarted")
	}
}

// expected from: C3-1 K1/K4. Only one concurrent writer can accept the current stage.
func TestSavedConcurrency(t *testing.T) {
	s := savedStore(t)
	_, f := sample(t)
	first := f.Steps[0]
	first.KnowledgeGiven, first.KnowledgeOutcome = []string{}, nil
	data := packet(t, first)
	if err := StartSaved(s, "QA-1", "goal", io.Discard); err != nil {
		t.Fatal(err)
	}
	before := captured(t, s)
	for _, invalid := range [][]byte{
		nil, packet(t, f.Steps[1]),
		[]byte(`{"stage":"sources","rows":[],"knowledge_given":[]}`),
		bytes.Replace(data, []byte("fixture observation"), []byte("password=unshared-value"), 1),
		append(bytes.Clone(data), bytes.Repeat([]byte(" "), (1<<20)-len(data)+1)...),
	} {
		var out bytes.Buffer
		if err := AdvanceSaved(s, "QA-1", bytes.NewReader(invalid), &out); err == nil || out.Len() != 0 || !bytes.Equal(before, captured(t, s)) {
			t.Fatal("invalid packet changed progress or escaped into output")
		}
	}
	var wg sync.WaitGroup
	var errs [2]error
	for i, id := range []string{"qa-1", "QA-1"} {
		wg.Go(func() { errs[i] = AdvanceSaved(s, id, bytes.NewReader(data), io.Discard) })
	}
	wg.Wait()
	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("expected one acceptance: %v", errs)
	}
	var out bytes.Buffer
	if err := ResumeSaved(s, "QA-1", &out); err != nil || !strings.Contains(out.String(), `"id":"product"`) {
		t.Fatalf("wrong stage: %s %v", &out, err)
	}
}

// expected from: P8, C3-1 edges, C4-15. An unknown record must not become a fresh story.
func TestSavedTrust(t *testing.T) {
	s := savedStore(t)
	if StartSaved(s, "../outside", "goal", io.Discard) == nil || StartSaved(s, "cOm1", "goal", io.Discard) == nil || StartSaved(s, "QA-1", "password=unshared-value", io.Discard) == nil {
		t.Fatal("invalid start accepted")
	}
	if ResumeSaved(s, "QA-1", io.Discard) == nil {
		t.Fatal("missing record became a story")
	}
	if _, err := os.Stat(filepath.Join(s.Work, "stories")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("invalid request created a story directory")
	}
	if err := StartSaved(s, "QA-1", "goal", closedWriter{}); err == nil || !strings.Contains(err.Error(), "story saved") {
		t.Fatalf("lost acknowledgement after commit: %v", err)
	}
	other := s
	other.ApprovedDigest = strings.Repeat("b", 64)
	unsafe := s
	unsafe.Redact = nil
	if ResumeSaved(other, "QA-1", io.Discard) == nil || ResumeSaved(unsafe, "QA-1", io.Discard) == nil {
		t.Fatal("unapproved access")
	}
	var invalid savedRecord
	if err := json.Unmarshal(captured(t, s), &invalid); err != nil {
		t.Fatal(err)
	}
	invalid.Steps = make([]stageOutput, 7)
	sum, err := invalid.checksum()
	if err != nil {
		t.Fatal(err)
	}
	invalid.ContentSHA256 = sum
	data, err := json.Marshal(invalid)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Write(storyPath, data); err != nil {
		t.Fatal(err)
	}
	if err := ResumeSaved(s, "QA-1", io.Discard); err == nil || !strings.Contains(err.Error(), "too many stages") {
		t.Fatalf("invalid prefix length not rejected: %v", err)
	}
	foreign := []byte(`{"schema":"record/1"}`)
	if err := s.Write(storyPath, foreign); err != nil {
		t.Fatal(err)
	}
	if ResumeSaved(s, "QA-1", io.Discard) == nil || StartSaved(s, "QA-1", "new", io.Discard) == nil || !bytes.Equal(foreign, captured(t, s)) {
		t.Fatal("foreign record accepted or overwritten")
	}
}

type probeHost struct {
	verified LaunchBinding
	refuse   error
	response []byte
	calls    int
}

func (h *probeHost) Verify(_ context.Context, b LaunchBinding) error {
	h.verified = b
	return h.refuse
}

func (h *probeHost) Launch(ctx context.Context, b LaunchBinding, data []byte, limit int) ([]byte, error) {
	h.calls++
	_, bounded := ctx.Deadline()
	if !bounded || b != h.verified || limit != fixtureLimit || len(data) > limit {
		return nil, errors.New("unverified or unbounded launch")
	}
	return h.response, nil
}

// Expected from C4-1 and A45: bind attempts to the original project, never
// retry a pending stage, and keep the last accepted prefix on a lost response.
func TestStandardCheckpoint(t *testing.T) {
	s := savedStore(t)
	addNote(t, s, "A known observation")
	_, f := sample(t)
	h := &probeHost{response: packet(t, f.Steps[0])}
	start := strings.Fields("start --story QA-1 --route story --mode comparison --goal Review")
	next := strings.Fields("next --story QA-1 --mode comparison --stage product")
	resume := strings.Fields("resume --story QA-1 --mode comparison")
	if err := Standard(s, h, start, closedWriter{}); err == nil || !strings.Contains(err.Error(), "progress saved") {
		t.Fatal("commit not acknowledged", err)
	}
	first := captured(t, s)
	other := savedStore(t)
	if err := other.Write(storyPath, first); err != nil {
		t.Fatal(err)
	}
	if Standard(other, h, resume, io.Discard) == nil || Standard(other, h, next, io.Discard) == nil {
		t.Fatal("copied progress accepted in a different project")
	}
	if Standard(s, h, start, io.Discard) == nil || h.calls != 1 {
		t.Fatal("duplicate start launched a worker")
	}
	h.refuse = errors.New("stale")
	if err := Standard(s, h, next, io.Discard); !errors.Is(err, errLaunchUnproven) || h.calls != 1 || !bytes.Equal(first, captured(t, s)) {
		t.Fatal("stale binding changed progress", err)
	}
	h.refuse = nil
	h.response = packet(t, f.Steps[1]) // Omits the knowledge pinned at start.
	if err := Standard(s, h, next, io.Discard); err == nil || !strings.Contains(err.Error(), "X7") {
		t.Fatal("missing knowledge accepted", err)
	}
	pending := captured(t, s)
	var out bytes.Buffer
	if err := Standard(s, h, resume, &out); err != nil {
		t.Fatal(err)
	}
	var v savedView
	if json.Unmarshal(out.Bytes(), &v) != nil || v.Pending != "product" || v.Status != "stopped" || v.Stage != nil {
		t.Fatal("wrong unresolved attempt", out.String())
	}
	if Standard(s, h, next, io.Discard) == nil || h.calls != 2 || !bytes.Equal(pending, captured(t, s)) {
		t.Fatal("unresolved attempt retried or rewritten")
	}
}

// Expected from A27, C4-1 comparison-only pilot and the 1 MiB handoff limit.
func TestStandardDispatchBounds(t *testing.T) {
	s := savedStore(t)
	h := &probeHost{}
	start := strings.Fields("start --story QA-1 --route story --mode comparison --goal Review")
	if err := Standard(s, nil, start, io.Discard); !errors.Is(err, errLaunchUnproven) {
		t.Fatal(err)
	}
	for _, request := range []string{
		"start --story QA-1 --route none --mode comparison --goal Review",
		"start --story QA-1 --route story --mode live --goal Review",
		"next --story QA-1 --mode comparison --stage",
		"resume --story QA-1 --mode comparison --stage product",
	} {
		if err := Standard(s, h, strings.Fields(request), io.Discard); err == nil || !strings.Contains(err.Error(), "usage:") {
			t.Fatalf("unexpected handling of %s: %v", request, err)
		}
	}
	if h.verified != (LaunchBinding{}) {
		t.Fatal("bad arguments reached the host")
	}
	for _, reply := range [][]byte{[]byte("incomplete"), bytes.Repeat([]byte(" "), fixtureLimit+1)} {
		s = savedStore(t)
		h.response = reply
		if err := Standard(s, h, start, io.Discard); err == nil || !strings.Contains(err.Error(), "attempt retained") {
			t.Fatal("invalid response did not stop the story", err)
		}
		if !bytes.Contains(captured(t, s), []byte(`"pending":"sources"`)) {
			t.Fatal("attempt was lost")
		}
	}
}
