// card: C4-1, A27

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
	"strings"
	"testing"

	runstage "factory/tools/run_stage"
)

// No project code or live host: the test binary is a fresh, stateless
// performer that consumes the actual handoff and yields one fixture packet.
func TestStandardStoryWorker(t *testing.T) {
	if os.Getenv("FORGE_TEST_STANDARD_WORKER") != "1" {
		return
	}
	var packet struct {
		View guideView      `json:"view"`
		Step map[string]any `json:"step"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&packet); err != nil {
		t.Fatal(err)
	}
	if packet.View.Stage == nil || packet.View.Stage.ID != packet.Step["stage"] {
		t.Fatal("wrong handoff")
	}
	if err := json.NewEncoder(os.Stdout).Encode(packet.Step); err != nil {
		t.Fatal(err)
	}
	os.Exit(0)
}

type fixtureHost struct {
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
	record, err := os.ReadFile(filepath.Join(".light-factory", "stories", b.Story, "record.yaml"))
	if err != nil || !bytes.Contains(record, []byte(`"pending":"`+b.Stage+`"`)) {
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
	if err := json.NewEncoder(&in).Encode(map[string]any{"view": json.RawMessage(prior), "step": h.packets[i]}); err != nil {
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
	return cmd.Output()
}

type brokenStoryOutput struct{}

func (brokenStoryOutput) Write([]byte) (int, error) { return 0, errors.New("stdout closed") }

func TestStandardStoryDispatch(t *testing.T) {
	packets := guidePackets(t)
	for _, failure := range []string{"none", "unproved", "lost reply", "wrong stage"} {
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
