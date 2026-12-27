// card: L-698CWD

package free

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	story "factory/tools/record"
	"factory/tools/testpkg"
)

// backWorld is the flow world whose checking row sends findings back to the builder, told and walked until the critic's
// last part is out.
func backWorld(t *testing.T, findings ...story.Draft) (local.Store, Record) {
	t.Helper()
	s := flowWorld(t, strings.Replace(gather, `,"stop":["sources","requirements","assumptions"]`, "", 1))
	change := func(file, old, with string) {
		path := filepath.Join(s.Package, "data", file+".yaml")
		text := string(testpkg.Ok(os.ReadFile(path))(t))
		testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(text, old, with, 1)), 0o600))
	}
	change("free-stages", `"id":"tale_check",`, `"id":"tale_check","back":"tale_build",`)
	change("assignments", `"rows": [`, `"rows": [
{"kind":"part_check_return","stage":null,"text":"Back from the check:\n%(findings)s\n%(task)s %(task_id)s"},
{"kind":"part_answer_list","stage":"tale_build","text":"the tale's list %(task)s"},`)
	rec := told(t, s)
	for range 6 {
		out, _ := nextBrief(t, s, rec)
		for _, reply := range [][]string{{"--page", "1"}, {"--checker", "2", "--page", "1"}} {
			if strings.Contains(out, "said --task "+rec.ID+" "+strings.Join(reply, " ")+" ") {
				testpkg.Ok(say(t, s, append([]string{"said", "--task", rec.ID, "--file", wordsFile(t, "did it")}, reply...)...))(t)
			}
		}
	}
	tell(t, &runner{s: s, rec: rec}, story.Writer{Step: "story_check", Checker: 1}, findings...)
	return s, rec
}

// Expected from: part A section 6 and A4's test lines: the findings with `send_back` go to the step `back` names, once.
func TestCheckReturn(t *testing.T) {
	t.Parallel()
	finding := func(text, back string) story.Draft {
		f := map[string]any{"text": text}
		if back != "" {
			f["send_back"] = back
		}
		return draft("findings", f)
	}
	two := []story.Draft{finding("a", "redo the sum"), finding("b", "redo the tax"), finding("c", "")}
	words := []string{"Back from the check:", ": redo the sum", ": redo the tax"}
	// ends fails unless the road past the critic's gate is `want`, with one check_return row (none for no finding sent back)
	// and one collect file.
	ends := func(t *testing.T, s local.Store, rec Record, returns int, want ...string) {
		t.Helper()
		rs := testpkg.Ok(readRows(s, rec))(t)
		got := road(rs)
		at := slices.Index(got, "tale_check/2 p2/2 tale_again")
		files := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "return", "*.json")))(t)
		if !slices.Equal(got[at+2:], want) || count(rs, "check_return") != returns || returns == 1 && len(files) != 1 {
			t.Error(got[at+2:], count(rs, "check_return"), files)
		}
	}
	const back, gate, report = "tale_build/0 p2/2 tale_more", "gate tale_build", "tale_report/0 p1/1 tale_end"
	for name, c := range map[string]struct {
		findings []story.Draft
		run      func(*testing.T, local.Store, Record)
	}{
		"two go back once, a form return repeats them": {two, func(t *testing.T, s local.Store, rec Record) {
			out, brief := nextBrief(t, s, rec)
			holdsAll(t, brief, append(words, "`"+rec.Rel+"/pages/levels.md`"), "### Page levels", ": c")
			holdsAll(t, out, nil, "Before that")
			if rs := testpkg.Ok(readRows(s, rec))(t); rs[lastKind(rs, "stage_start")]["back"] != true {
				t.Error("no back:", rs[lastKind(rs, "stage_start")])
			}
			save := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))
			write(t, s, rec.Rel+"/save.json", "{}")
			_, brief = nextBrief(t, s, rec)
			holdsAll(t, brief, words)
			write(t, s, rec.Rel+"/save.json", save)
			_, brief = nextBrief(t, s, rec)
			holdsAll(t, brief, []string{"I am tale_report"}, "Back from the check:")
			nextBrief(t, s, rec)
			rs := testpkg.Ok(readRows(s, rec))(t)
			if got := road(rs); !slices.Equal(got[len(got)-6:], []string{back, back, gate, report, "gate tale_report", "done"}) || count(rs, "check_return") != 1 || count(rs, "gate_return") != 1 {
				t.Error(got)
			}
		}},
		"a cut before the hand-out": {two, func(t *testing.T, s local.Store, rec Record) {
			path := filepath.Join(s.Package, "data", "assignments.yaml")
			whole := testpkg.Ok(os.ReadFile(path))(t)
			testpkg.Must(t, os.WriteFile(path, []byte(strings.Replace(string(whole), "part_check_return", "gone", 1)), 0o600))
			refusedWith(t, s, []string{"no part_check_return row"}, "next", "--task", rec.ID)
			testpkg.Must(t, os.WriteFile(path, whole, 0o600))
			_, brief := nextBrief(t, s, rec)
			holdsAll(t, brief, words)
			ends(t, s, rec, 1, back)
		}},
		"nothing goes back": {[]story.Draft{finding("c", "")}, func(t *testing.T, s local.Store, rec Record) {
			nextBrief(t, s, rec)
			ends(t, s, rec, 0, report)
		}},
		// C-F3: the reply to the open list goes to the returned step, then the report again; the check is not run again
		"a reply to the open list": {two, func(t *testing.T, s local.Store, rec Record) {
			save := strings.TrimSuffix(strings.TrimSpace(string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, "save.json")))(t))), "}")
			write(t, s, rec.Rel+"/save.json", save+`,"questions_open":["Which tax?"]}`)
			for range 3 {
				nextBrief(t, s, rec)
			}
			saidQ(t, s, rec, 1, "the local one")
			_, brief := nextBrief(t, s, rec)
			holdsAll(t, brief, []string{"I am tale_build", "the local one", "the tale's list"}, "Back from the check:")
			write(t, s, rec.Rel+"/save.json", save+`,"answers":[{"question":"1"}]}`)
			nextBrief(t, s, rec)
			nextBrief(t, s, rec)
			ends(t, s, rec, 1, back, gate, report, "waiting", back, gate, report, "gate tale_report", "done")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, rec := backWorld(t, c.findings...)
			c.run(t, s, rec)
		})
	}
}
