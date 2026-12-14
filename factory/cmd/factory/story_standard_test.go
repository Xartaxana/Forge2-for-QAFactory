// card: C4-1, A27, C3-1, C3-3, C3-5, C4-3, C4-8

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	exitcheck "factory/tools/exit_check"
	"factory/tools/record"
	runstage "factory/tools/run_stage"
)

// No project code or live host: the test binary is a fresh, stateless
// performer that consumes the actual handoff and yields one fixture packet.
func TestStandardStoryWorker(t *testing.T) {
	if os.Getenv("FORGE_TEST_STANDARD_WORKER") != "1" {
		return
	}
	var packet struct {
		View struct {
			guideView
			Inputs []record.Row `json:"inputs"`
		} `json:"view"`
		Basket bool           `json:"basket"`
		Step   map[string]any `json:"step"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&packet); err != nil {
		t.Fatal(err)
	}
	if packet.View.Stage == nil || packet.View.Stage.ID != packet.Step["stage"] {
		t.Fatal("wrong handoff")
	}
	if packet.Basket {
		packet.Step["rows"] = basketPacket(t, packet.View.Stage.ID, packet.View.Inputs)
	}
	if err := json.NewEncoder(os.Stdout).Encode(packet.Step); err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}

type fixtureHost struct {
	basket               bool
	reply                []record.Entry
	wrongStage           bool
	t                    *testing.T
	root, digest         string
	verifyErr, launchErr error
	packets              []map[string]any
	started              []string
	counts               []int
}

func (h *fixtureHost) Verify(_ context.Context, b runstage.LaunchBinding) error {
	h.t.Helper()
	if b.Package != h.root || b.PackageSHA256 != h.digest || b.Story != "QA-1" ||
		b.Project != filepath.Dir(filepath.Dir(h.root)) || b.Mode != "comparison" || b.Stage == "" {
		h.t.Fatal("wrong verified binding", b)
	}
	return h.verifyErr
}

func (h *fixtureHost) Launch(ctx context.Context, b runstage.LaunchBinding, prior []byte, _ int) ([]byte, error) {
	h.t.Helper()
	var view struct {
		guideView
		Inputs []json.RawMessage `json:"inputs"`
	}
	if err := json.Unmarshal(prior, &view); err != nil || view.Path != "standard_pilot" || view.Stage == nil || view.Stage.ID != b.Stage {
		h.t.Fatal(string(prior), err)
	}
	persisted, err := os.ReadFile(filepath.Join(".light-factory", "stories", b.Story, "record.yaml"))
	if err != nil || !bytes.Contains(persisted, []byte(`"pending":"`+b.Stage+`"`)) {
		h.t.Fatal("no durable attempt before dispatch", err)
	}
	i := len(h.started)
	h.started = append(h.started, b.Stage)
	h.counts = append(h.counts, len(view.Inputs))
	if h.launchErr != nil {
		return nil, h.launchErr
	}
	if h.wrongStage {
		return json.Marshal(h.packets[1])
	}
	var in bytes.Buffer
	step := h.packets[i]
	if h.basket {
		step = map[string]any{"stage": b.Stage, "knowledge_given": step["knowledge_given"], "knowledge_outcome": step["knowledge_outcome"]}
	}
	if err := json.NewEncoder(&in).Encode(map[string]any{"view": json.RawMessage(prior), "step": step, "basket": h.basket}); err != nil {
		h.t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		h.t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestStandardStoryWorker$")
	cmd.Stdin = &in
	cmd.Env = []string{"FORGE_TEST_STANDARD_WORKER=1"}
	cmd.Dir = h.t.TempDir()
	reply, err := cmd.Output()
	if h.basket && err == nil {
		var response struct {
			Rows []record.Entry `json:"rows"`
		}
		if err := json.Unmarshal(reply, &response); err != nil {
			h.t.Fatal(err)
		}
		h.reply = response.Rows
	}
	return reply, err
}

type brokenStoryOutput struct{}

func (brokenStoryOutput) Write([]byte) (int, error) { return 0, errors.New("stdout closed") }

func TestStandardStoryDispatch(t *testing.T) {
	packets := guidePackets(t)
	for _, failure := range []string{"none", "unproved", "lost reply", "wrong stage", "basket"} {
		t.Run(failure, func(t *testing.T) {
			root, digest := fixture(t)
			invoke(t, root, 0, "knowledge", "add", "--text", "Use sample data", "--source", "found:README", "--by", "session", "--scope", "project", "--applies", "all")
			h := &fixtureHost{t: t, root: root, digest: digest, packets: packets}
			start := []string{"start", "--story", "QA-1", "--route", "story", "--mode", "comparison", "--goal", "Read the empty basket total"}
			next := func(stage string) []string {
				return []string{"next", "--story", "QA-1", "--mode", "comparison", "--stage", stage}
			}
			resume := []string{"resume", "--story", "QA-1", "--mode", "comparison"}
			record := filepath.Join(".light-factory", "stories", "QA-1", "record.yaml")
			call := func(want int, args []string) string {
				t.Helper()
				var b bytes.Buffer
				if got := storyWithHost(h, root, args, &b); got != want {
					t.Fatalf("%v: exit %d: %s", args, got, b.String())
				}
				return b.String()
			}
			// A real shipped profile plus its marker never authorizes launch.
			if got := invoke(t, root, 1, append([]string{"story"}, start...)...); !strings.Contains(got, "no_move: host_launch") {
				t.Fatal(got)
			}
			switch failure {
			case "unproved":
				h.verifyErr = errors.New("stale proof")
				if got := call(1, start); !strings.Contains(got, "no_move: host_launch") {
					t.Fatal(got)
				}
				if _, err := os.Stat(record); !os.IsNotExist(err) || len(h.started) != 0 {
					t.Fatal("unproved host created a record or launched", err)
				}
			case "lost reply", "wrong stage":
				if failure == "lost reply" {
					h.launchErr = errors.New("worker response unavailable")
				} else {
					h.wrongStage = true
				}
				got := call(1, start)
				if failure == "wrong stage" && !strings.Contains(got, "stage output does not match") {
					t.Fatal(got)
				}
				if got := call(0, resume); !strings.Contains(got, `"pending":"sources"`) || !strings.Contains(got, `"status":"stopped"`) {
					t.Fatal(got)
				}
				call(1, next("sources"))
				if len(h.started) != 1 {
					t.Fatal("unresolved launch retried", h.started)
				}
			case "basket":
				testBasketDispatch(t, h, root, start, resume, next, call)
			case "none":
				testAcceptedDispatch(t, h, root, start, resume, next, call)
			}
		})
	}
}

func testAcceptedDispatch(t *testing.T, h *fixtureHost, root string, start, resume []string, next func(string) []string, call func(int, []string) string) {
	t.Helper()
	call(0, start)
	h.verifyErr = errors.New("stale proof")
	call(1, next("product"))
	h.verifyErr = nil
	call(1, next("sources"))
	s, err := approvedStore(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := prepare(&s, true); err != nil {
		t.Fatal(err)
	}
	if err := runstage.Standard(s, h, next("product"), brokenStoryOutput{}); err == nil || !strings.Contains(err.Error(), "progress saved") {
		t.Fatal("lost output did not report saved progress", err)
	}
	call(1, next("product"))
	for _, packet := range h.packets[2:] {
		call(0, next(packet["stage"].(string)))
	}
	got := call(0, resume)
	call(1, next("report"))
	var complete guideView
	wantReport := guideReport(t, h.packets[len(h.packets)-1])
	if err := json.Unmarshal([]byte(got), &complete); err != nil || complete.Report != wantReport ||
		complete.ReportSHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(wantReport))) {
		t.Fatal(got, err)
	}
	if strings.Join(h.started, ",") != "sources,product,plan,tests,reds,report" ||
		!strings.Contains(got, `"status":"complete"`) || !strings.Contains(got, "not scored") ||
		!strings.Contains(got, "not delivered") ||
		h.counts[0] != 0 || h.counts[len(h.counts)-1] == 0 {
		t.Fatal(h.started, h.counts, got)
	}
	invoke(t, root, 1, "story", "guide", "resume", "--story", "QA-1")
}

// expected from: C4-1, C3-1, C3-3, C3-5, C4-3, C4-8. A basket incorrectly
// charges for one item at zero quantity; a second check remains unobserved.
// Only the test adapter speaks this convention: a pilot text row carries
// its performer draft as JSON. No worker writes to a story or supplies proof.
const basketStory = "QA-BASKET"
const basketCase = "stories/" + basketStory + "/basket.md"

func basketPacket(t *testing.T, stage string, prior []record.Row) []record.Entry {
	t.Helper()
	var rows []record.Entry
	add := func(section string, fields map[string]any, from ...string) {
		data, err := json.Marshal(record.Draft{Section: section, Fields: fields, From: from})
		if err != nil {
			t.Fatal(err)
		}
		rows = append(rows, record.Entry{Section: section, Text: string(data)})
	}
	empty := func(section string) {
		rows = append(rows, record.Entry{Section: section, EmptyReason: "no_" + section})
	}
	need := func(section string) record.Item {
		for _, row := range prior {
			if row.Section == section {
				return record.Item{Draft: basketDraft(t, row.Entry)}
			}
		}
		t.Fatal("missing handoff", stage, section)
		return record.Item{}
	}
	switch stage {
	case "sources":
		add("sources", map[string]any{"text": "The basket total is five times the item count."})
		add("requirements", map[string]any{"source": "SRC-1", "text": "Empty costs zero; two cost ten."}, "SRC-1")
		add("understanding", map[string]any{"goal": "Check the total", "checking": []string{"REQ-1"}}, "REQ-1")
		empty("questions")
	case "product":
		if need("requirements").Text("source") != "SRC-1" {
			t.Fatal("lost requirement source")
		}
		empty("runs")
		empty("evidence")
		add("findings", map[string]any{"text": "Only zero and one item are available in this fixture."}, "REQ-1")
	case "plan":
		if need("findings").Text("text") == "" || need("requirements").Text("text") == "" {
			t.Fatal("missing scope or oracle")
		}
		add("expectations", map[string]any{"requirement": "REQ-1", "kind": "source"})
		add("checks", map[string]any{"requirement": "REQ-1", "then": []string{"zero", "ten"}}, "EXP-1")
		empty("diff_hunks")
	case "tests":
		if !slices.Equal(need("checks").List("then"), []string{"zero", "ten"}) {
			t.Fatal("wrong expectations")
		}
		total := func(n int) int { return max(1, n) * 5 } // seeded wrong minimum
		if total(0) == 0 || total(1) != 5 {
			t.Fatal("seed not detected or failed positive control")
		}
		add("cases", map[string]any{"path": basketCase, "checks": []string{"CHK-1"}})
		add("tests", map[string]any{"text": "basket total", "checks": []string{"CHK-1"}}, "CHK-1")
		add("links", map[string]any{"obligation": "CHK-1.1", "test": "TST-1"}, "TST-1")
		empty("runs")
		empty("evidence")
		add("results", map[string]any{"obligation": "CHK-1.1", "status": "failed",
			"reason": fmt.Sprintf("empty got %d instead of 0; one got %d", total(0), total(1))}, "CHK-1", "TST-1")
	case "reds":
		result := need("results")
		if result.Text("status") != "failed" || result.Text("obligation") != "CHK-1.1" {
			t.Fatal("failure lost")
		}
		add("bugs", map[string]any{"text": "minimum charge", "fact": result.Text("reason")}, "RES-1")
		add("reds", map[string]any{"bug": "BUG-1", "cause": "product_bug"}, "BUG-1")
	case "report":
		if need("reds").Text("bug") != "BUG-1" || need("findings").Text("text") == "" {
			t.Fatal("missing failure analysis or unobserved scope")
		}
		add("results", map[string]any{"status": "blocked", "obligation": "CHK-1.2", "reason": need("findings").Text("text")}, "CHK-1", "FND-1")
		rows = append(rows, record.Entry{Section: "delivery", Text: "Synthetic only: " + need("bugs").Text("fact") + "; two could not be verified."})
	default:
		t.Fatal("unknown stage", stage)
	}
	return rows
}

func basketDraft(t *testing.T, row record.Entry) record.Draft {
	t.Helper()
	if row.EmptyReason != "" {
		return record.Draft{Section: row.Section, Empty: row.EmptyReason}
	}
	var d record.Draft
	if err := json.Unmarshal([]byte(row.Text), &d); err != nil || row.Section != d.Section {
		t.Fatal("wrong draft", row, err)
	}
	return d
}

func testBasketDispatch(t *testing.T, h *fixtureHost, root string, start, resume []string, next func(string) []string, call func(int, []string) string) {
	t.Helper()
	h.basket = true
	invoke(t, root, 0, "record", "init", "--story", basketStory, "--route", "none", "--follows", "story", "--mode", "live")
	if err := os.WriteFile(filepath.FromSlash(".light-factory/"+basketCase), []byte("Check zero and one item."), 0600); err != nil {
		t.Fatal(err)
	}
	for i, stage := range strings.Fields("sources product plan tests reds report") {
		args := next(stage)
		if i == 0 {
			args = start
		}
		call(0, args)
		if len(h.started) != i+1 || h.started[i] != stage {
			t.Fatal(h.started)
		}
		// Transfer only after acceptance. Separate operator ID, no proof or delivery.
		var drafts []record.Draft
		for _, row := range h.reply {
			if row.Section != "delivery" {
				drafts = append(drafts, basketDraft(t, row))
			}
		}
		invokeJSON(t, root, 0, map[string]any{"rows": drafts}, "record", "add", "--story", basketStory, "--stage", stage)
		basketOperator(t, root, stage)
		raw := invoke(t, root, 3, "exit_check", "--story", basketStory, "--stage", stage, "--when", "exit")
		var gate exitcheck.Result
		if err := json.Unmarshal([]byte(raw), &gate); err != nil || len(gate.Debts) != 0 ||
			len(gate.Unknowns) != 1 || gate.Unknowns[0].Rule != "X7" || gate.Verdict != "unknown" {
			t.Fatal(raw, err)
		}
	}
	var final guideView
	raw := call(0, resume)
	want := "Synthetic only: empty got 5 instead of 0; one got 5; two could not be verified."
	if err := json.Unmarshal([]byte(raw), &final); err != nil || final.Report != want ||
		final.ReportSHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(want))) || final.Status != "complete" ||
		!strings.Contains(raw, "not delivered") || len(h.started) != 6 {
		t.Fatal("wrong or replayed report", raw, err)
	}
	invoke(t, root, 1, "record", "load", "--story", "QA-1")
	invoke(t, root, 0, "record", "check", "--story", basketStory)
	f := reportSnapshot(t, root, basketStory)
	if f.Summary["could_not_verify"] != 2 || !slices.Equal(f.NotProven, []string{"CHK-1.1", "CHK-1.2"}) ||
		!slices.Equal(f.ReportedFailures, []string{"RES-1"}) || len(f.Trace) != 2 {
		t.Fatal("operator credited a synthetic run or lost a failure", f)
	}
	a, b := f.Trace[0], f.Trace[1]
	if a.Requirement != "REQ-1" || a.Obligation != "CHK-1.1" || a.Reason != "evidence not recorded" ||
		!slices.Equal(a.Tests, []string{"TST-1"}) || !slices.Equal(a.Results, []string{"RES-1"}) ||
		b.Requirement != "REQ-1" || b.Obligation != "CHK-1.2" || b.Reason != "blocked" ||
		len(b.Tests) != 0 || !slices.Equal(b.Results, []string{"RES-2"}) {
		t.Fatal("operator credited a synthetic run or lost a result", f)
	}
}

// Local notes, private author facts and a preview are operator actions, not
// stage-host permissions. Their outputs never feed back into the pilot.
func basketOperator(t *testing.T, root, stage string) {
	t.Helper()
	switch stage {
	case "sources":
		out := invokeJSON(t, root, 0, map[string]string{"text": "Which item count is unavailable?"}, "record", "ask-local", "--story", basketStory, "--stage", stage)
		var id string
		if err := json.Unmarshal([]byte(out), &id); err != nil || id == "" {
			t.Fatal("missing local question", err)
		}
		invokeJSON(t, root, 0, map[string]string{"text": "Two items are unavailable."}, "record", "answer-local", "--story", basketStory, "--stage", stage, "--id", id)
		invoke(t, root, 0, "record", "resume", "--story", basketStory, "--stage", stage)
		var f struct {
			Placement struct{ Checking []string }
			Notes     []struct{ ID, Status string } `json:"local_questions"`
		}
		readLocalFacts(t, root, basketStory, "understanding", &f)
		if !slices.Equal(f.Placement.Checking, []string{"REQ-1"}) || len(f.Notes) != 1 || f.Notes[0].ID != id || f.Notes[0].Status != "answered locally" {
			t.Fatal("missing scope or local answer", f)
		}
	case "plan":
		var f struct {
			Plan struct {
				Checks []struct {
					Check, Requirement string
					Obligations        []string
				}
			}
		}
		readLocalFacts(t, root, basketStory, "test_plan", &f)
		c := f.Plan.Checks
		if len(c) != 1 || c[0].Check != "CHK-1" || c[0].Requirement != "REQ-1" || !slices.Equal(c[0].Obligations, []string{"CHK-1.1", "CHK-1.2"}) {
			t.Fatal("missing obligations", f)
		}
	case "tests":
		proposal := json.RawMessage(`{"form":"[{id}]","tests":[{"test":"TST-1","before":"basket total","after":"[CASE-1] basket total"}]}`)
		out := invokeJSON(t, root, 2, proposal, "case_ids", "preview", "--story", basketStory)
		var link struct {
			Publication string
			Matched     int
		}
		if err := json.Unmarshal([]byte(out), &link); err != nil || link.Matched != 1 || link.Publication != "unknown" {
			t.Fatal("invalid local case preview", out, err)
		}
	}
}
