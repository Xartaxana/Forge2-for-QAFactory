// card: C4-3

package free

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	storyrecord "factory/tools/record"
	secretrows "factory/tools/secret_rows"
	"factory/tools/testpkg"
)

// talk is a story request's two verbs of a question: ask (the text in a file of the folder) and said.
func talk(t *testing.T, r *runner, rec Record) (ask func(string, ...string) string, said func(string, string) string) {
	ask = func(text string, flags ...string) string {
		p := filepath.Join(rec.Dir, "evidence", "q.md")
		testpkg.Must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		testpkg.Must(t, os.WriteFile(p, []byte(text), 0o600))
		return testpkg.Ok(say(t, r.s, append([]string{"ask", "--task", rec.ID, "--blocks", "b", "--file", p}, flags...)...))(t)
	}
	said = func(n, words string) string {
		return testpkg.Ok(say(t, r.s, "said", "--task", rec.ID, "--question", n, "--file", wordsFile(t, words)))(t)
	}
	return ask, said
}

// recorded is the live rows of a section, each as its stage, group and the named fields.
func recorded(t *testing.T, r *runner, rec Record, section string, names ...string) (out []string) {
	t.Helper()
	for _, row := range testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t).Live(section) {
		parts := []string{row.Stage, row.Group}
		for _, name := range names {
			parts = append(parts, row.Text(name))
		}
		out = append(out, strings.Join(parts, "|"))
	}
	return out
}

// Expected from: part S2, N4's and N2's test lines; the dispatch's edges 1, 4, 8, 9 to 14.
func TestStoryBugQuestion(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	inMode(t, rec, "comparison")
	ask, said := talk(t, r, rec)
	seen := map[string]string{} // each step's last brief
	products := 0
	_, out := leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
		rs := testpkg.Ok(readRows(r.s, rec))(t)
		stage, _, _ := strings.Cut(step, "/")
		seen[step] = briefOf(t, rec, rs, stage, num(rs[lastKind(rs, "stage_start")], "group"))
		switch step {
		case "sources":
			ask("which plan?")
			if got := ask("is sk-SECRET1 meant to blink?", "--bug"); got != "recorded; go on, nothing waits for this\n" {
				t.Error("ask --bug:", got)
			}
		case "product":
			if products++; products == 1 {
				door := testpkg.Ok(r.doorText(rs, r.led[1], 0, 1, "b", false))(t)
				if !strings.Contains(door, "meant to blink?") || !strings.Contains(door, "nothing waits for this; go on") || !strings.Contains(door, "--question 2 ") ||
					strings.Contains(door, "which plan") || strings.Contains(door, "sk-SECRET1") {
					t.Error("the door:", door)
				}
				ask("a second thing?", "--bug")
				return nil // the factory's rows are no sign of work: the step is handed once more
			}
			if got := said("2", "flickers wrongly, sk-SECRET1"); !strings.Contains(got, "it goes into the next brief, or, when none follows, it is named at the end") {
				t.Error("said:", got)
			}
			return append(b, storyrecord.Draft{Section: "findings", Fields: map[string]any{"text": "blinks", "question": "Q-2"}})
		case "plan": // its brief has just delivered the first reply
			said("2", "no, it is meant")
		case "report":
			said("2", "a last word")
			said("3", "too late")
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if products != 2 || lastState(rs) != "done" || count(rs, "waiting") != 0 || count(rs, "carried") != 1 {
		t.Fatal(products, kinds(rs))
	}
	// each step's brief: the first reply, the second one, an open question
	for step, want := range map[string][3]bool{"plan": {true, false, false}, "tests/all": {true, true, false}, "reds": {}, "report": {false, false, true}} {
		has := func(words string) bool { return strings.Contains(seen[step], words) }
		if got := [3]bool{has("flickers wrongly, "), has("no, it is meant"), has("asked, not answered:\na second thing?")}; got != want {
			t.Error("a reply goes into the next brief alone, an open question into the last alone:", step, got)
		}
	}
	for _, line := range []string{"reply used: flickers wrongly, ", "reply used: no, it is meant\n", "their words, not taken in: a last word\n", "their words, not taken in: too late\n"} {
		if !strings.Contains(out, line) {
			t.Errorf("the end lacks %q: %s", line, out)
		}
	}
	testpkg.Must(t, mirror(r.s, rec)) // a second run adds nothing
	testpkg.Must(t, mirror(r.s, rec))
	got := recorded(t, r, rec, "questions", "n", "form", "answers", "reply", "why")
	want := []string{"sources||1|question|||", "sources||2|bug|||", "sources||||Q-1||nobody was asked: unattended", "product||3|bug|||",
		"product||||Q-2|flickers wrongly, ", "plan||||Q-2|no, it is meant|", "report||||Q-2|a last word|", "report||||Q-4|too late|"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if !strings.HasPrefix(got[i], want[i]) || strings.Contains(got[i], "sk-SECRET1") {
			t.Errorf("row %d: %s, want %s", i, got[i], want[i])
		}
	}
	if found := recorded(t, r, rec, "findings", "text"); !slices.Contains(found, "product||blinks") {
		t.Error("the finding on the question:", found)
	}
}

// Expected from: part S2, N4's test line on live mode; the dispatch's edges 11 and 13.
func TestStoryBugAnsweredLive(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	ask, said := talk(t, r, rec)
	steps, out := leadIt(t, r, rec, nil, "", func(_ string, b drafts, _ *string) drafts {
		ask("which plan?")
		ask("meant to blink?", "--bug")
		return b
	})
	if len(steps) != 1 || !strings.Contains(out, "which plan?") || !strings.Contains(out, "nothing waits for this; go on. Show them:\n2. meant to blink?") {
		t.Fatal("the wait:", steps, out)
	}
	if got := said("1", "the monthly one"); !strings.Contains(got, "continue: factory free next") {
		t.Error("an open bug question holds the wait:", got)
	}
	said("2", "yes, meant")
	said("2", "always") // one brief delivers both
	turns := 0
	leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
		if step == "sources" { // the answer turn writes nothing more
			turns++
			return nil
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	handed := slices.DeleteFunc(kindRows(rs, "stage_start"), func(row Row) bool { return row["bug_answer"] == nil })
	if turns != 1 || len(handed) != 1 || !holds(handed[0], "answer", 1) || !holds(handed[0], "bug_answer", 2) || holds(handed[0], "answer", 2) || lastState(rs) != "done" {
		t.Error("one answer turn, both numbers in its row:", turns, handed, kinds(rs))
	}
}

// Expected from: the dispatch's edges 5 and 9.
func TestAskBugRefused(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	plain, _ := begin(t, r.s)
	testpkg.Ok(say(t, r.s, "next", "--task", plain.ID))(t)
	for _, c := range []struct {
		rec   Record
		want  string
		flags []string
	}{
		{plain, "without --bug", []string{"--bug"}},
		{rec, "as two questions", []string{"--bug", "--ban", "write", "--glob", "tests/*"}},
	} {
		p := filepath.Join(c.rec.Dir, "q.md")
		testpkg.Must(t, os.WriteFile(p, []byte("q"), 0o600))
		_, err := say(t, r.s, append([]string{"ask", "--task", c.rec.ID, "--blocks", "b", "--file", p}, c.flags...)...)
		if err == nil || !strings.Contains(err.Error(), c.want) || isFile(c.rec.Dir, "questions/1.json") {
			t.Error(c.flags, err)
		}
	}
	testpkg.Ok(say(t, r.s, "ask", "--task", plain.ID, "--blocks", "b", "--file", filepath.Join(plain.Dir, "q.md")))(t)
	if isFile(plain.Dir, "record.yaml") {
		t.Error("a free request holds a record")
	}
	for mode, held := range map[string]int{"live": 0, "comparison": 0, "night": 1} {
		if open, _ := partition([]Q{{Stage: "x", Bug: true}}, []Row{{"kind": "start", "mode": mode}}, "x"); len(open) != held {
			t.Error("a bug question holds the stage in night alone:", mode, open)
		}
	}
}

// Expected from: part S2, N2's edges and its cut test; the dispatch's edges 2, 3, 6, 7, 17, 19.
func TestStoryMirrorCut(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	r.s.Wait = time.Millisecond
	ask, _ := talk(t, r, rec)
	lock := filepath.Join(r.s.Work, "free-"+rec.ID+"-record.lock")
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "stage_start", "stage": "tests", "group": 2, "group_name": "b", "returned": true, "brief": "b", "attempt": 1}))
	testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "gate_return", "stage": "tests", "group": 2}))
	testpkg.Must(t, os.WriteFile(lock, nil, 0o600))
	if got := ask("meant?", "--bug"); !strings.Contains(got, "the next factory free next adds them") || !isFile(rec.Dir, "questions/1.json") {
		t.Error("a busy record at ask:", got)
	}
	testpkg.Must(t, os.Remove(lock))
	testpkg.Must(t, mirror(r.s, rec))
	testpkg.Must(t, os.WriteFile(lock, nil, 0o600)) // nothing to mirror before the gate, so only the mirror after it needs the lock
	out, err := say(t, r.s, "next", "--task", rec.ID)
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	if err == nil || count(rs, "gate") != 1 || lastState(rs) == "dead_end" || strings.Contains(out, "the story's record") {
		t.Fatal("the mirror's error stops next before left, said once:", out, err, kinds(rs))
	}
	testpkg.Must(t, os.Remove(lock))
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	rs = testpkg.Ok(readRows(r.s, rec))(t)
	problems, _ := strs(rs[lastKind(rs, "gate")]["problems"])
	if lastState(rs) != "dead_end" || len(problems) == 0 || !strings.Contains(str(stateRow(rs)["why"]), problems[0]) {
		t.Fatal("no problem lost:", kinds(rs), problems, stateRow(rs))
	}
	exits := recorded(t, r, rec, "exits", "verdict", "returns", "rounds", "critic")
	if !slices.Equal(exits, []string{"tests|b|stopped|1|0|none"}) {
		t.Error("the exits row:", exits)
	}
	testpkg.Ok(say(t, r.s, "resume", "--task", rec.ID, "--choice", "retry"))(t)
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	rs = testpkg.Ok(readRows(r.s, rec))(t)
	if n := len(testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t).Rows); n != 2 || num(rs[lastKind(rs, "stage_start")], "seq") != n {
		t.Error("seq counts the mirror's rows:", n, rs[lastKind(rs, "stage_start")])
	}
}

// shippedStory is a story at its first stage, under the shipped secret table.
func shippedStory(t *testing.T) (Record, *runner) {
	t.Helper()
	_, rec, r := story(t)
	shipped, known := testpkg.Ok(secretrows.Load(r.s.Package))(t), r.s.Redact
	r.s.Redact = func(x string) string { return shipped(known(x)) }
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	return rec, r
}

// Expected from: the last fix round's edges 1 and 2 (N1 of the re-review): two honest texts the record refuses side by side
// never stop `next`; the refused row holds the fixed sentence, and the words stay in the request's folder.
func TestStoryWordsSideBySide(t *testing.T) {
	t.Parallel()
	const cannot = "the record cannot hold these words; they stand in the "
	for _, c := range []struct{ stage, question, reply, problem, want string }{
		{"", "Should the mail link go to https://shop.example?", "qa@shop.example says yes", "", "sources||Should the mail link go to https://shop.example?|"},
		{"the page shows password: 'abc", "it's blinking. Meant?", "", "it's open", "sources||" + cannot + "folder questions/ of the request|"},
		{"", "Meant?", "", "wrong password:", "sources||Meant?|"}, // R2 of the third verdict: refused alone, it stands in the rows too
	} {
		rec, r := shippedStory(t)
		if c.stage != "" {
			testpkg.Ok(storyrecord.Add(r.s, rec.ID, "sources", "", drafts{{Section: "sources", Fields: map[string]any{"text": c.stage}}}))(t)
		}
		ask, said := talk(t, r, rec)
		ask(c.question, "--bug")
		want, file, words := []string{c.want}, "questions/1.json", c.question
		if c.reply != "" {
			said("1", c.reply)
			want, file, words = append(want, "sources|||"+cannot+"folder questions/ of the request"), "questions/1.answer.md", c.reply
		}
		for range 2 {
			if _, err := say(t, r.s, "next", "--task", rec.ID); err != nil {
				t.Errorf("%q stops next: %v", c.question, err)
			}
		}
		if got := recorded(t, r, rec, "questions", "text", "reply"); !slices.Equal(got, want) {
			t.Errorf("in the record: %q", got)
		}
		if kept := string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, file)))(t)); !strings.Contains(kept, words) {
			t.Error("not in the folder:", kept)
		}
		if c.problem == "" {
			continue
		}
		testpkg.Must(t, appendRow(r.s, rec, Row{"kind": "gate", "stage": "sources", "group": 0, "problems": []string{c.problem}}))
		testpkg.Must(t, mirror(r.s, rec))
		exits := testpkg.Ok(storyrecord.Load(r.s, rec.ID))(t).Live("exits")
		if got, _ := strs(exits[len(exits)-1].Fields["problems"]); !slices.Equal(got, []string{cannot + "rows of the request"}) {
			t.Errorf("the exits row: %q", got)
		}
	}
}

// Expected from: the third verdict's R1: a write of the record that fails for a reason of the disk is no refusal of the words, so
// the next `next` records them as written.
func TestStoryWordsFileFault(t *testing.T) {
	t.Parallel()
	const words = "honest words. Meant?"
	rec, r := shippedStory(t)
	file, redact, writes, down := filepath.Join(rec.Dir, "record.yaml"), r.s.Redact, 0, false
	r.s.Redact = func(x string) string { // the record is judged right before its write; a folder stands in its place until the next judgment
		switch {
		case down:
			testpkg.Must(t, os.Remove(file))
			testpkg.Must(t, os.Rename(file+".was", file))
			down = false
		case writes == 0 && strings.Contains(x, words) && strings.Contains(x, "content_sha256"):
			writes, down = 1, true
			testpkg.Must(t, os.Rename(file, file+".was"))
			testpkg.Must(t, os.Mkdir(file, 0o755))
		}
		return redact(x)
	}
	ask, _ := talk(t, r, rec)
	if got := ask(words, "--bug"); writes != 1 || !strings.Contains(got, "lacks rows of this request for now") {
		t.Error("a failed write at ask:", writes, got)
	}
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	// a reply with a byte that is not UTF-8: the brief and the record keep its words, the byte as U+FFFD
	testpkg.Must(t, os.WriteFile(filepath.Join(rec.Dir, "questions", "1.answer.md"), []byte("### reply 1\nyes\xff\n"), 0o600))
	testpkg.Must(t, mirror(r.s, rec))
	want := []string{"sources||" + words + "|", "sources|||yes\uFFFD"}
	got, brief := recorded(t, r, rec, "questions", "text", "reply"), testpkg.Ok(r.bugReplies(leadStage{}))(t)
	if !slices.Equal(got, want) || !strings.Contains(brief, "yes\uFFFD") {
		t.Errorf("in the record: %q, in the brief: %q", got, brief)
	}
}

// Expected from: the last fix round's edges 3 and 4 (N2, N3 of the re-review): no brief holds a token of a bug question or its
// reply, their other words stand there, and `status` says whether a brief has had the reply.
func TestStoryBugReplySecret(t *testing.T) {
	t.Parallel()
	const asked, replied = "zyxwvutsrqponmlkjihgfedc0987654321", "abcdefghijklmnopqrstuvwx1234567890"
	rec, r := shippedStory(t)
	ask, said := talk(t, r, rec)
	leadIt(t, r, rec, nil, "", func(step string, b drafts, _ *string) drafts {
		used, other := "reply used: ", "their words, not yet in a brief: "
		switch step {
		case "sources":
			ask("is it meant to show Authorization: Bearer "+asked, "--bug")
			said("1", "yes, as drawn. Authorization: Bearer "+replied)
			used, other = other, used
		case "product":
		default:
			return b
		}
		if status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t); !strings.Contains(status, used+"yes, as drawn. ") || strings.Contains(status, other) {
			t.Error("the label at", step, status)
		}
		return b
	})
	all := ""
	for _, row := range kindRows(testpkg.Ok(readRows(r.s, rec))(t), "stage_start") {
		all += string(testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t))
	}
	if strings.Contains(all, asked) || strings.Contains(all, replied) || strings.Count(all, "is it meant to show ") != 1 || strings.Count(all, "yes, as drawn. ") != 1 {
		t.Error("the briefs:", all)
	}
}

// Expected from: the fix round's edges 1 and 2 (F1, F2 of the step 3 review), on the shipped secret table: whatever a person
// or a stage writes, `next` goes on, the record holds one row of it, and no token stands raw in a row, a door or a brief's line.
func TestStoryWordsTheRecordHolds(t *testing.T) {
	t.Parallel()
	const token, cannot = "abcdefghijklmnopqrstuvwx1234567890", "the record cannot hold these words; they stand in the folder questions/ of the request"
	for text, want := range map[string]string{
		"it shows Bearer\n" + token:               "it shows <secret>",
		"password:\nhunter2secret\nmeant?":        "<secret>\nmeant?",
		"x-api-key:\n" + token:                    "x-<secret>",
		"the header is\nCookie: session=<token>":  cannot,
		"what is the password:":                   cannot, // the rows after it would read as its value
		"is password: 'abc right":                 cannot, // so would the next quote of any row
		"two" + string(rune(0)) + "\nplain lines": "two\nplain lines",
		string(rune(0)):                           cannot,
	} {
		rec, r := shippedStory(t)
		ask, said := talk(t, r, rec)
		ask(text, "--bug")
		door, err := say(t, r.s, "next", "--task", rec.ID)
		if err != nil {
			t.Errorf("%q stops next: %v", text, err)
			continue
		}
		last := testpkg.Ok(r.bugReplies(r.led[len(r.led)-1]))(t)
		said("1", text)
		testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
		if got := recorded(t, r, rec, "questions", "text", "reply"); !slices.Equal(got, []string{"sources||" + want + "|", "sources|||" + want}) {
			t.Errorf("%q in the record: %q", text, got)
		}
		status := testpkg.Ok(say(t, r.s, "status", "--task", rec.ID))(t)
		if all := door + last + status; !strings.Contains(door, "1. "+want) || !strings.Contains(last, want) || strings.Contains(all, token) || strings.Contains(all, "hunter2") {
			t.Errorf("%q printed: %s", text, all)
		}
	}
}

// Expected from: the fix round's edges 4 and 5 (F4, F5): parallel workers' questions stand once each; an option is one the
// question offered.
func TestStoryMirrorOnce(t *testing.T) {
	t.Parallel()
	_, rec, r := story(t)
	testpkg.Ok(say(t, r.s, "next", "--task", rec.ID))(t)
	ask, said := talk(t, r, rec)
	ask("may I?", "--ban", "write", "--glob", "tests/**")
	testpkg.Ok(say(t, r.s, "said", "--task", rec.ID, "--question", "1", "--option", "allow"))(t)
	ask("A or B?", "--bug")
	said("2", "option: B would be better")
	var calls sync.WaitGroup
	for range 8 {
		calls.Go(func() {
			if _, err := say(t, r.s, "ask", "--task", rec.ID, "--blocks", "b", "--bug", "--file", filepath.Join(rec.Dir, "evidence", "q.md")); err != nil {
				t.Error(err)
			}
		})
	}
	calls.Wait()
	got := recorded(t, r, rec, "questions", "n", "option", "reply")
	slices.Sort(got)
	want := []string{"sources|||allow|", "sources||||option: B would be better", "sources||1||", "sources||10||"}
	for n := 2; n < 10; n++ {
		want = append(want, "sources||"+strconv.Itoa(n)+"||")
	}
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}

// Expected from: the dispatch's edge 18; part S2 N2, the report's end.
func TestStoryMirrorRoute(t *testing.T) {
	t.Parallel()
	pkg, rec, r := story(t)
	findingsOnly(t, pkg)
	var before []string
	leadIt(t, r, rec, []string{"a", "b"}, "", func(step string, b drafts, _ *string) drafts {
		if step == "report" {
			before = recorded(t, r, rec, "")
		}
		if strings.HasPrefix(step, "tests/") {
			return drafts{{Section: "findings", Empty: "no_findings"}}
		}
		return b
	})
	rs := testpkg.Ok(readRows(r.s, rec))(t)
	after := recorded(t, r, rec, "")
	if lastState(rs) != "done" || count(rs, "gate_return") != 0 || len(after) != len(before)+1 {
		t.Fatal(kinds(rs), len(before), len(after))
	}
	want := []string{"sources||met|0", "product||met|0", "plan||met|0", "tests|a|met|0", "tests|b|met|0", "reds||met|0", "report||met|0"}
	if exits := recorded(t, r, rec, "exits", "verdict", "returns"); !slices.Equal(exits, want) {
		t.Error(exits)
	}
}
