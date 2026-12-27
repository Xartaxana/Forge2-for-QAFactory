// card: L-698CWD

package free

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// Expected from: part A section 6 and A4's test lines: the findings with `send_back` go to the step `back` names, once; the
// steps after the check follow. C-F3: the reply to the open list goes to that step too, and then the last step alone.
func TestCheckReturn(t *testing.T) {
	t.Parallel()
	const back, gate, sum, last = "tale_build/0 p2/2 tale_more", "gate tale_build", "tale_sum/0 p1/1 tale_add", "tale_report/0 p1/1 tale_end"
	words := []string{"Back from the check:", ": redo the sum\n", ": redo the tax\n"}
	two := []rec{{"text": "a", "send_back": "redo the sum"}, {"text": "b", "send_back": "redo\nthe tax"}, {"text": "c"}}
	for name, c := range map[string]struct {
		sent []rec
		to   string // the row `back` names
		run  func(t *testing.T, s local.Store, rec Record, assignments string)
		want []string // the road past the check's gate
	}{
		"two go back once, a form return repeats them": {two, "tale_build", func(t *testing.T, s local.Store, rec Record, _ string) {
			_, brief := nextBrief(t, s, rec)
			holdsAll(t, brief, append(words, "`"+rec.Rel+"/pages/levels.md`"), "### Page levels", "FND-3")
			save := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))
			write(t, s, rec.Rel+"/save.json", "{}")
			_, brief = nextBrief(t, s, rec)
			holdsAll(t, brief, words)
			write(t, s, rec.Rel+"/save.json", save)
			_, brief = nextBrief(t, s, rec)
			holdsAll(t, brief, nil, words[0])
		}, []string{back, back, gate, sum}},
		"a cut before the hand-out, a step of one part": {two, "tale_gather", func(t *testing.T, s local.Store, rec Record, assignments string) {
			whole := testpkg.Ok(os.ReadFile(assignments))(t)
			testpkg.Must(t, os.WriteFile(assignments, []byte(strings.Replace(string(whole), "part_check_return", "gone", 1)), 0o600))
			refusedWith(t, s, []string{"no part_check_return row"}, "next", "--task", rec.ID)
			testpkg.Must(t, os.WriteFile(assignments, whole, 0o600))
			out, brief := nextBrief(t, s, rec)
			holdsAll(t, brief, words)
			holdsAll(t, out, []string{"Give this brief file to a subagent with a fresh context"})
		}, []string{"tale_gather/0 p1/1 tale_start"}},
		"nothing goes back": {two[2:], "tale_build", func(t *testing.T, s local.Store, rec Record, _ string) {
			nextBrief(t, s, rec)
		}, []string{sum}},
		"a reply to the open list": {two, "tale_build", func(t *testing.T, s local.Store, rec Record, _ string) {
			save := strings.TrimSuffix(strings.TrimSpace(string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))), "}")
			write(t, s, rec.Rel+"/save.json", save+`,"questions_open":["Which tax?"]}`)
			for range 4 {
				nextBrief(t, s, rec)
			}
			saidQ(t, s, rec, 1, "the local one")
			_, brief := nextBrief(t, s, rec)
			holdsAll(t, brief, []string{"I am tale_build", "the local one", "the tale's list"}, words[0])
			write(t, s, rec.Rel+"/save.json", save+`,"answers":[{"question":"1"}]}`)
			nextBrief(t, s, rec)
			nextBrief(t, s, rec)
		}, []string{back, gate, sum, "gate tale_sum", last, "waiting", back, gate, last, "gate tale_report", "done"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := flowWorld(t, strings.Replace(gather, `,"stop":["sources","requirements","assumptions"]`, "", 1))
			change := func(file, old, with string) string {
				path := filepath.Join(s.Package, "data", file+".yaml")
				testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(string(testpkg.Ok(os.ReadFile(path))(t)), old, with, 1)), 0o600))
				return path
			}
			change("free-stages", `"id":"tale_check",`, `"id":"tale_check","back":"`+c.to+`",`)
			change("free-stages", `{"id":"tale_report"`, `{"id":"tale_sum","label":"summing","runs_on":["tale"],"exit":"T4","core":[{"moment":"tale_add","pages":["stand"]}]},
{"id":"tale_report"`)
			assignments := change("assignments", `"rows": [`, `"rows": [{"kind":"performer","stage":"tale_sum","text":"I am tale_sum"},
{"kind":"part_check_return","stage":null,"text":"Back from the check:\n%(findings)s\n%(task)s %(task_id)s"},
{"kind":"part_answer_list","stage":"tale_build","text":"the tale's list %(task)s"},`)
			rec := told(t, s)
			for _, part := range [][]string{nil, {"--page", "1"}, nil, nil, {"--checker", "2", "--page", "1"}} {
				nextBrief(t, s, rec)
				if part != nil {
					testpkg.Ok(say(t, s, append([]string{"said", "--task", rec.ID, "--file", wordsFile(t, "did it")}, part...)...))(t)
				}
			}
			nextBrief(t, s, rec)
			for _, sent := range c.sent {
				tell(t, &runner{s: s, rec: rec}, checking, draft("findings", sent))
			}
			c.run(t, s, rec, assignments)
			rs := testpkg.Ok(readRows(s, rec))(t)
			got := road(rs)
			got = got[slices.Index(got, "tale_check/2 p2/2 tale_again")+2:]
			files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
			if n := count(rs, "check_return"); !slices.Equal(got, c.want) || n != btoi(len(c.sent) > 1) || len(files) != n+count(rs, "gate_return") {
				t.Error(got, n, files)
			}
		})
	}
}
