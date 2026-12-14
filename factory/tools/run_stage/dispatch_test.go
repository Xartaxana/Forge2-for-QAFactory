// card: C4-1, A27

package runstage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"factory/tools/record"
	"factory/tools/rows"
)

// A fresh test process gets only this handoff and a synthetic reply.
type fixtureHandoff struct {
	Stage rows.Stage
	Prior []record.Row
	Reply stageOutput
	Fault string
}

func TestStandardStoryWorker(t *testing.T) {
	if os.Getenv("FORGE_TEST_STANDARD_WORKER") != "1" {
		return
	}
	var packet fixtureHandoff
	if err := json.NewDecoder(os.Stdin).Decode(&packet); err != nil {
		t.Fatal(err)
	}
	for _, row := range packet.Prior {
		if !slices.Equal(packet.Stage.Reads, []string{"*"}) && !slices.Contains(packet.Stage.Reads, row.Section) {
			t.Fatal("out-of-scope input", row.Section)
		}
	}
	if packet.Stage.ID == "report" && len(packet.Prior) == 0 {
		t.Fatal("missing report input")
	}
	if packet.Fault == "wrong stage" {
		packet.Reply.Stage = "report"
	}
	if err := json.NewEncoder(os.Stdout).Encode(packet.Reply); err != nil {
		t.Fatal(err)
	}
	if packet.Fault == "failed process" {
		os.Exit(7) // Even well-formed output cannot rescue a failed process.
	}
	os.Exit(0)
}

// Expected from C4-1 and A27. Stop at the first failed handoff. A
// successful offline rehearsal has a report hash but no measured result.
func TestStandardStoryDispatch(t *testing.T) {
	stages, f := sample(t)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, fault := range []string{"none", "wrong stage", "failed process"} {
		t.Run(fault, func(t *testing.T) {
			calls := 0
			got, err := walk(stages, func(h handoff) (stageOutput, error) {
				packet := fixtureHandoff{Stage: h.stage, Prior: h.prior, Reply: f.Steps[calls]}
				if calls == 0 {
					packet.Fault = fault
				}
				calls++
				data, err := json.Marshal(packet)
				if err != nil {
					t.Fatal(err)
				}
				cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestStandardStoryWorker$")
				cmd.Stdin = bytes.NewReader(data)
				cmd.Env = []string{"FORGE_TEST_STANDARD_WORKER=1"}
				cmd.Dir = t.TempDir()
				out, err := cmd.Output()
				if err != nil {
					return stageOutput{}, err
				}
				var result stageOutput
				err = json.Unmarshal(out, &result)
				return result, err
			})
			if fault == "none" {
				want := fmt.Sprintf("%x", sha256.Sum256([]byte("sample test report")))
				if err != nil || calls != 6 || len(got.Steps) != 6 || got.FixtureReportSHA256 != want || got.Status != "unmeasured: no host launch" {
					t.Fatal(got, calls, err)
				}
				return
			}
			if err == nil || calls != 1 || got.Status != "" || got.FixtureReportSHA256 != "" || len(got.Steps) != 0 {
				t.Fatal("failed handoff produced progress", got, calls, err)
			}
			if fault == "wrong stage" && !strings.Contains(err.Error(), "stage output does not match") {
				t.Fatal(err)
			}
			var exit *exec.ExitError
			if fault == "failed process" && (!errors.As(err, &exit) || exit.ExitCode() != 7) {
				t.Fatal(err)
			}
		})
	}
}
