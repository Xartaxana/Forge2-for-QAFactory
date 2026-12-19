// card: C3-2, A27

package rows

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

type piece struct {
	Text, Part, Stage string
	Slots             map[string]string
}

type golden struct {
	Name, Kind, Stage, Want, Tail string
	Slots                         map[string][]piece
	Cut                           bool
	Rtrim                         map[string]string
}

// Expected from: the mock's own code run once over testdata/briefs/record (B-6, seam 4):
// git show fd35e9c:measure/free-path/road/stages.py (and eb9446b's for the chosen-mode cases, k<n> -> KN-<seq>),
// with .task -> %(task)s, golden.json written by a one-off script and not kept. Each case renders a row and must equal the mock's text;
// the free_plan cases are the mock's text with W-630LOQ's two edits (spec 20261217-plan-test-field); free_execute, free_check,
// free_final and the scope cases carry spec 20261217-whole-scope-look's edits (W-631LOQ, W-632LOQ), L-502LOQ's edit (spec 20261218-autotest-request), and L-504LOQ's edit (spec 20261218-visual-elements).
func TestGoldenBriefs(t *testing.T) {
	items, err := ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/briefs/golden.json")
	var cases []golden
	if err != nil || json.Unmarshal(raw, &cases) != nil || len(cases) == 0 {
		t.Fatal("golden.json", err)
	}
	render := func(kind, stage, text string, slots map[string]string) string {
		row, ok := FindAssignment(items, kind, stage)
		if ok && text == "" {
			text = row.Text
		}
		got, err := RenderBrief(text, slots)
		if !ok || err != nil {
			t.Fatalf("%s/%s: %v %v", kind, stage, ok, err)
		}
		return got
	}
	for _, c := range cases {
		slots := map[string]string{}
		for name, pieces := range c.Slots {
			value := ""
			for _, p := range pieces {
				value += p.Text
				if p.Part != "" {
					value += render(p.Part, p.Stage, "", p.Slots)
				}
			}
			slots[name] = strings.TrimRight(value, c.Rtrim[name])
		}
		row, _ := FindAssignment(items, c.Kind, c.Stage)
		text := row.Text
		if c.Cut {
			text, _, _ = strings.Cut(text, "\n")
		}
		if got := render(c.Kind, c.Stage, text, slots) + c.Tail; got != c.Want {
			t.Errorf("%s: not byte-equal to the mock\n got %q\nwant %q", c.Name, got, c.Want)
		}
	}
}

// Expected from: part B R1 (the id list, never a count), part C section 2 R1 (amend-rows.txt).
func TestPartRows(t *testing.T) {
	items, err := ReadAssignments("../..")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("testdata/briefs/amend-rows.txt")
	listed := strings.Fields(string(raw))
	if err != nil || len(listed) == 0 {
		t.Fatal(err)
	}
	fragments := []string{"part_exec_pages", "part_results_fallback", "part_earlier", "part_unmade", "part_said_header", "part_no_reply", "part_unchecked"}
	for _, id := range []string{"part_dead_end", "part_without", "part_why_died", "part_why_form", "part_why_launch", "part_why_lost", "part_why_retry",
		"part_runner_stopped", "part_led_continue", "part_next_led", "part_next_solo", "part_solo", "part_solo_no", "part_solo_unknown"} {
		if !slices.Contains(listed, id) {
			t.Errorf("%s is not in amend-rows.txt", id)
		}
	}
	have := map[string]bool{}
	for _, a := range items {
		have[a.Kind] = true
		if strings.HasPrefix(a.Kind, "part_") && !slices.Contains(fragments, a.Kind) && !slices.Contains(listed, a.Kind) {
			t.Errorf("%s is neither a fragment kind nor listed", a.Kind)
		}
	}
	for _, id := range slices.Concat(listed, fragments) {
		if !have[id] {
			t.Errorf("%s is no row", id)
		}
	}
	for _, why := range []string{"part_solo_no", "part_solo_unknown"} {
		w, _ := FindAssignment(items, why, "")
		solo, _ := FindAssignment(items, "part_solo", "")
		if _, err := RenderBrief(solo.Text, map[string]string{"why": w.Text}); err != nil {
			t.Errorf("part_solo with %s: %v", why, err)
		}
	}
}

// Expected from: the card's RenderBrief rows (unfilled, unused, empty, part_dead_end's six slots).
func TestRenderBriefRefusals(t *testing.T) {
	for _, c := range []struct {
		name, text string
		slots      map[string]string
		want, err  string
	}{
		{"unfilled", "a %(x)s b", map[string]string{}, "", "unfilled slots [x]"},
		{"unused", "a", map[string]string{"y": "1"}, "", "unused slots [y]"},
		{"empty", "a %(x)s b", map[string]string{"x": ""}, "a  b", ""},
	} {
		got, err := RenderBrief(c.text, c.slots)
		if c.err == "" && (err != nil || got != c.want) || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: %q %v", c.name, got, err)
		}
	}
	items, err := ReadAssignments("../..")
	row, ok := FindAssignment(items, "part_dead_end", "")
	if err != nil || !ok {
		t.Fatal(err)
	}
	slots := map[string]string{"step": "s", "why": "w", "without": "", "task": "t", "task_id": "i", "choices": "c"}
	if _, err := RenderBrief(row.Text, slots); err != nil {
		t.Errorf("part_dead_end: %v", err)
	}
}
