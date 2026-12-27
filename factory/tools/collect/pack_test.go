// card: L-379JGZ

package collect

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	secretrows "factory/tools/secret_rows"
	"factory/tools/testpkg"
)

// packStore is the fixture with its project in a folder whose name a leak would show.
func packStore(t *testing.T) local.Store {
	t.Helper()
	s := fixture(t)
	s.Project = filepath.Join(s.Project, "Wumble Shop")
	s.Work = filepath.Join(s.Project, ".light-factory")
	testpkg.Must(t, os.MkdirAll(s.Work, 0o700))
	return s
}

// plant writes one file below collect/.
func plant(t *testing.T, s local.Store, name, text string) string {
	t.Helper()
	file := filepath.Join(s.Work, "collect", filepath.FromSlash(name))
	testpkg.Must(t, os.MkdirAll(filepath.Dir(file), 0o700))
	testpkg.Must(t, os.WriteFile(file, []byte(text), 0o600))
	return file
}

// packed runs one pack and returns it, its bytes, its file and the print.
func packed(t *testing.T, s local.Store, questions string, p person) (got packFile, raw, file, printed string) {
	t.Helper()
	before := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "pack", "*")))(t)
	var out strings.Builder
	testpkg.Must(t, pack(s, questions, p, &out))
	for _, name := range testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "collect", "pack", "*")))(t) {
		if !slices.Contains(before, name) {
			file = name
		}
	}
	b := testpkg.Ok(os.ReadFile(file))(t)
	testpkg.Must(t, json.Unmarshal(b, &got))
	return got, string(b), file, out.String()
}

// Expected from: spec collect-skill 3.5 edge E13 and success measure 3; the planted values are invented here.
func TestPackHidesPeopleAndPlaces(t *testing.T) {
	s := packStore(t)
	s.Redact = testpkg.Ok(secretrows.Load(testpkg.Ok(filepath.Abs("../.."))(t)))(t)
	zw, lrm := string(rune(0x200B)), string(rune(0x200E))
	project := filepath.ToSlash(s.Project)
	key := "ghp" + "_" + strings.Repeat("k7Qm", 9)
	head, tail := "Zq7"+"mk", "Rv9"+"xt"
	all := strings.Join([]string{
		project + "/a.go", strings.ReplaceAll(project, "/", `\`) + `\a`, strings.ReplaceAll(project, "/", `\\`),
		strings.ReplaceAll(project, " ", "%20"), strings.ToUpper(project), "the Wum" + zw + "ble Shop",
		"/home/qzelda/x", `\home\qzelda`, `C:\Users\Anna Smith\x`, `C:\\Users\\ANNA SMITH`, "/c/users/anna%20smith/x",
		"qz" + zw + "elda", "QZ" + lrm + "ELDA", "%71zelda", "Quinlan%20Zorb",
		"dora" + "@" + "acme.io", "dora" + "%40" + "acme.io",
		"postgres://app:" + head + "!" + tail + "@db.example.invalid/x", "key " + key,
	}, "\n")
	record := func(dir string, row any) {
		plant(t, s, dir+"/20261201T080000Z-1.json", string(testpkg.Ok(json.Marshal(row))(t)))
	}
	record("findings", Found{Kind: all, Text: all, Task: all, Version: all, At: all})
	record("paths", pathLine{Steps: []Step{{Action: all, Read: []string{all}, Gap: all}}, Version: all, At: all})
	record("doubt", doubtRow{all, all, all})
	record("return", returnRow{Stage: all, Problems: []string{all}, Version: all, At: all})
	plant(t, s, "words/20261201T080000Z-1-request.txt", all)
	plant(t, s, "qzelda.txt", "x")
	p := identity([]string{`C:\Users\Anna Smith`, "/home/qzelda"}, []string{"qzelda"}, "Quinlan Zorb")
	// The writer keeps 40 characters of a kind: a place must not be cut in half before the pack can know it.
	at := filepath.Join(t.TempDir(), "sentence")
	testpkg.Must(t, os.WriteFile(at, []byte("slow"), 0o600))
	testpkg.Must(t, finding(s, strings.Repeat("x", 28)+" the Wumble Shop is slow", "", at, io.Discard))
	got, raw, _, printed := packed(t, s, "ask qzelda", p)
	text := strings.ToLower(raw + printed)
	for _, planted := range []string{"wumble", "zelda", "quinlan", "zorb", "anna", "smith", "dora", "acme", head, tail, "k7qm"} {
		if at := strings.Index(text, strings.ToLower(planted)); at >= 0 {
			t.Errorf("%q left: %q", planted, text[max(at-60, 0):min(at+40, len(text))])
		}
	}
	// The control: the records were packed and cleaned, not dropped.
	for _, label := range []string{"<project>", "<home>", "<user>", "[masked]", "<secret>"} {
		if !strings.Contains(got.Words[0].Text, label) {
			t.Errorf("no %s in the words", label)
		}
	}
	if len(got.Findings)+len(got.Paths)+len(got.Doubt)+len(got.Return) != 5 || got.Questions != "ask <user>" || !strings.Contains(printed, "collect/<user>.txt") {
		t.Errorf("%+v\n%s", got, printed)
	}
}

// Expected from: spec collect-skill 3.4 (the print lines) and edges E4, E5, E6 (R2a, ruling Q1).
func TestTrackedRecords(t *testing.T) {
	s := packStore(t)
	git := gitIn(t, s.Project)
	finding := plant(t, s, "findings/20261201T080000Z-1.json", `{"text":"old finding"}`)
	theirs := plant(t, s, "words/20261201T080001Z-1-request.txt", "words of another")
	plant(t, s, "words/20261201T080002Z-1-request.txt", "my words")
	me := person{names: []string{"qzelda"}}
	has := func(printed string, lines ...string) {
		t.Helper()
		for _, line := range lines {
			if !strings.Contains(printed, line) {
				t.Errorf("no %q in\n%s", line, printed)
			}
		}
	}
	got, _, _, printed := packed(t, s, "", me)
	has(printed, "Could not check whether collect files are already in this project's repository (git: ",
		"). If records of other people can reach this folder, some of the packed words may be theirs: read them.\n")
	if strings.Contains(printed, "No collect file") || len(got.Words) != 2 {
		t.Error("an unknown was said as none, or words were dropped:", printed)
	}
	git("init", "-q")
	_, _, _, printed = packed(t, s, "", me)
	has(printed, "\nNo collect file is in this project's repository.\n")
	git("add", "-f", finding, theirs)
	git("commit", "-q", "-m", "earlier version")
	listed := git("ls-files", "-s")
	got, _, _, printed = packed(t, s, "", me)
	has(printed, "\nAlready in this project's repository: 2 files of .light-factory/collect. Nothing in the repository was changed; whether to take them out is the person's decision.\n",
		"\nOf them words, left out of the file because they may be another person's: 20261201T080001Z-1-request.txt\n")
	if len(got.Findings) != 1 || got.LeftOut != 1 || !reflect.DeepEqual(got.Words, []packWords{{"20261201T080002Z-1-request.txt", "my words"}}) {
		t.Errorf("%+v", got)
	}
	if git("ls-files", "-s") != listed || git("diff", "--cached") != "" || git("diff") != "" {
		t.Error("the repository changed")
	}
}

// Expected from: spec collect-skill 2 (the table of fields), 3.4 and edges E7, E8, E9, E11, E12, E17.
func TestPack(t *testing.T) {
	s := packStore(t)
	me := person{names: []string{"qzelda"}}
	got, raw, first, printed := packed(t, s, "", me)
	lines := strings.Split(strings.TrimSuffix(printed, "\n"), "\n")
	if lines[0] != "Packed: 0 findings, 0 words, 0 paths, 0 doubts, 0 returns." || lines[len(lines)-1] != "Nothing was sent: read the file, then send it yourself if you wish." ||
		lines[len(lines)-2] != "File: .light-factory/collect/pack/"+filepath.Base(first) || got.Questions != "not_said" || got.From+got.To != "" || got.LeftOut != 0 || strings.Contains(printed, "may be theirs") {
		t.Errorf("empty: %+v\n%s", got, printed)
	}
	for _, list := range []string{"findings", "words", "paths", "doubt", "return"} {
		if !strings.Contains(raw, `"`+list+`": []`) {
			t.Error("not an empty list:", list)
		}
	}
	number := got.Project
	if !numberRe.MatchString(number) || !strings.HasSuffix(first, "-1-"+number+".json") {
		t.Fatal("number", number, first)
	}
	at := "2026-12-01T08:00:00Z"
	plant(t, s, "findings/20261201T080000Z-1.json", `{"kind":"Odd kind","text":"a <b> & c","task":"QA-7","factory_version":"factory source test","at":"`+at+`"}`)
	plant(t, s, "findings/20261201T080000Z-2.json", `{"kind":"other","text":"second","at":"`+at+`"}`)
	plant(t, s, "words/20261201T080001Z-1-request.txt", "Too many questions.")
	plant(t, s, "paths/20261201T080002Z-1.json", `{"steps":[{"action":"write-test","read":["test-code"],"gap":"no_page"},{"action":"dance","gap":"odd gap"}],"at":"`+at+`","story":"QA-7"}`)
	plant(t, s, "doubt/20261201T080003Z-1.json", `{"between":"a / b","why":"w","request_masked":"r"}`)
	plant(t, s, "return/20261202T080000Z-1.json", `{"stage":"odd_stage","group":2,"problems":["p"],"at":"`+at+`"}`)
	got, raw, second, printed := packed(t, s, "declined", me)
	want := packFile{Schema: "collect-pack/1", About: about, Version: s.Version, Project: number, MadeAt: got.MadeAt,
		From: "20261201T080000Z", To: "20261202T080000Z", Questions: "declined",
		Findings: []packFinding{{"20261201T080000Z-1.json", "Odd kind", "a <b> & c", s.Version, at}, {"20261201T080000Z-2.json", "other", "second", "", at}},
		Words:    []packWords{{"20261201T080001Z-1-request.txt", "Too many questions."}},
		Paths: []packPath{{Name: "20261201T080002Z-1.json", At: at, Steps: []Step{
			{Action: "write-test", Read: []string{"test-code"}, Gap: "no_page"}, {Action: "dance", Read: []string{}, Gap: "odd gap"}}}},
		Doubt:  []packDoubt{{"20261201T080003Z-1.json", doubtRow{"a / b", "w", "r"}}},
		Return: []packReturn{{"20261202T080000Z-1.json", returnRow{Stage: "odd_stage", Group: 2, Problems: []string{"p"}, At: at}}},
	}
	if !reflect.DeepEqual(got, want) || !strings.Contains(raw, "a <b> & c") || !strings.Contains(printed, "Packed: 2 findings, 1 word, 1 path, 1 doubt, 1 return.\n") {
		t.Errorf("got %+v\n%s", got, printed)
	}
	if b := testpkg.Ok(os.ReadFile(first))(t); first == second || !strings.Contains(string(b), `"findings": []`) {
		t.Error("the first pack changed")
	}
	// The agent's own word is kept: spaces, quotes, letters outside ASCII, cut at 40.
	got, _, _, _ = packed(t, s, `my "own" θέση words that run past the forty limit`, me)
	if got.Questions != `my "own" θέση words that run past the fo` {
		t.Errorf("questions %q", got.Questions)
	}
	plant(t, s, ".gitignore", "# mine\n")
	for want, p := range map[string]person{"could not be read": {}, "too short to mask": {names: []string{"qz"}}} {
		_, _, _, printed = packed(t, s, "", p)
		if !strings.Contains(printed, want) || !strings.Contains(printed, "The ignore file of .light-factory/collect is not the factory's own (`*`)") {
			t.Errorf("no %q in\n%s", want, printed)
		}
	}
	for name, number := range map[string]string{"empty": "", "by hand": "qzelda-shop", "65 bytes": strings.Repeat("a", 65), "a link": "link"} {
		s := packStore(t)
		if number != "link" {
			plant(t, s, "project.txt", number)
		} else {
			testpkg.Must(t, os.MkdirAll(filepath.Join(s.Work, "collect"), 0o700))
			if err := os.Symlink(first, filepath.Join(s.Work, "collect", "project.txt")); err != nil {
				t.Log("no link on this system:", err)
				continue
			}
		}
		err := pack(s, "", me, io.Discard)
		if _, statErr := os.Stat(filepath.Join(s.Work, "collect", "pack")); err == nil || !strings.Contains(err.Error(), "holds no project number: delete that file") ||
			strings.Contains(err.Error(), "qzelda") || !os.IsNotExist(statErr) {
			t.Error(name, err, statErr)
		}
	}
	s = packStore(t)
	s.Redact = nil
	err := Run(s, []string{"pack"}, io.Discard)
	if _, statErr := os.Stat(filepath.Join(s.Work, "collect")); err == nil || !strings.Contains(err.Error(), "secret redaction is unavailable") || !os.IsNotExist(statErr) {
		t.Error("without the table:", err, statErr)
	}
}

// Expected from: spec collect-skill 3.5 edges E15, E16 and print rule "at most 20 Left out lines".
func TestPackLeavesOut(t *testing.T) {
	s := packStore(t)
	outside := filepath.Join(t.TempDir(), "good.json")
	testpkg.Must(t, os.WriteFile(outside, []byte(`{"text":"from outside"}`), 0o600))
	good := `{"text":"kept","task":"PROJ-7"}`
	plant(t, s, "findings/20261201T070000Z-1.json", good+strings.Repeat(" ", maxFinding-len(good)))
	plant(t, s, "words/20261201T070001Z-1-request.txt", strings.Repeat("x", maxInput))
	var left, files []string
	bad := func(name, text, line string) {
		files = append(files, plant(t, s, name, text))
		left = append(left, "Left out: collect/"+line+" (")
	}
	for i, text := range []string{"{", `{"text":"cut`, `{"text":5}`, `{}`, "{\"text\":\"\xff\"}", string(rune(0xFEFF)) + good, good + strings.Repeat(" ", maxFinding)} {
		name := "findings/20261201T08000" + string(rune('0'+i)) + "Z-1.json"
		bad(name, text, name)
	}
	bad("words/20261201T090000Z-1-request.txt", strings.Repeat("x", maxInput+1), "words/20261201T090000Z-1-request.txt")
	bad("paths/20261201T080000Z-1.json", `{"steps":[]}`, "paths/20261201T080000Z-1.json")
	bad("return/20261201T080000Z-1.json", `{"stage":"s","problems":[]}`, "return/20261201T080000Z-1.json")
	bad("return/20261201T080001Z-1.json", `{"problems":["p"]}`, "return/20261201T080001Z-1.json")
	bad("notes.md", "n", "notes.md")
	bad("words-before/old.txt", "o", "words-before")
	bad("findings/anna@acme.io.txt", "a", "findings/[masked]")
	bad("findings/..x", "d", "findings/..x")
	if runtime.GOOS != "windows" {
		bad(`findings/a\b`, "b", `findings/a\b`)
	}
	for link, to := range map[string]string{"findings/20261201T100000Z-1.json": outside, "doubt": filepath.Dir(outside)} {
		if err := os.Symlink(to, filepath.Join(s.Work, "collect", filepath.FromSlash(link))); err != nil {
			t.Log("no link on this system:", err)
			continue
		}
		files = append(files, filepath.Join(s.Work, "collect", filepath.FromSlash(link)))
		left = append(left, "Left out: collect/"+link+" (")
	}
	got, raw, _, printed := packed(t, s, "", person{names: []string{"qzelda"}})
	for _, line := range left {
		if !strings.Contains(printed, line) {
			t.Errorf("no %q in\n%s", line, printed)
		}
	}
	for _, file := range files {
		if _, err := os.Lstat(file); err != nil {
			t.Error("touched:", err)
		}
	}
	if got.LeftOut != len(left) || len(got.Findings) != 1 || len(got.Words) != 1 || len(got.Doubt) != 0 || strings.Contains(raw, "PROJ-7") || strings.Contains(raw, "from outside") {
		t.Errorf("left %d of %d, findings %d, words %d\n%s", got.LeftOut, len(left), len(got.Findings), len(got.Words), printed)
	}
	for i := len(left); i < 22; i++ {
		plant(t, s, "more"+string(rune('a'+i)), "m")
	}
	_, _, _, printed = packed(t, s, "", person{})
	if strings.Count(printed, "Left out: ") != 21 || !strings.Contains(printed, "\nLeft out: and 2 more\n") {
		t.Error(printed)
	}
}

// Expected from: spec collect-phase4 2.1 to 2.3, edges E2, E10, E12 (W-848CWD, W-561AMX); the planted values are invented here.
func TestPackRequests(t *testing.T) {
	defer func(old func(local.Store) ([]RequestRow, string, error)) { Requests = old }(Requests)
	me := person{names: []string{"qzelda"}}
	var s local.Store
	for _, folder := range []string{"work", "plan", "2026", "12345"} {
		s = fixture(t)
		s.Package, s.Project = "../..", filepath.Join(s.Project, folder)
		s.Work = filepath.Join(s.Project, ".light-factory")
		testpkg.Must(t, os.MkdirAll(s.Work, 0o700))
		Requests = func(local.Store) ([]RequestRow, string, error) {
			return []RequestRow{
				{Request: "r-12345abc", Route: "work_checked", Stages: []StageTime{{Stage: "free_plan"}, {Stage: "x/qzelda"}},
					Price: []Money{{"USD", "0.2026", "0.2026"}, {"EUR", "1e5", "2"}}, Gaps: []string{"the qzelda gap"}},
				{Request: "QA-7 secret"},
				{Request: "r-0000000b", Route: "qzelda"},
			}, "unread", nil
		}
		got, raw, _, printed := packed(t, s, "", me)
		want := []RequestRow{
			{"r-12345abc", "work_checked", []StageTime{{Stage: "free_plan"}, {Stage: "other"}}, 0, []Money{{"USD", "0.2026", "0.2026"}}, []string{"other", "price_incomplete"}},
			{"r-0000000b", "<user>", []StageTime{}, 0, []Money{}, []string{}}}
		text := strings.ToLower(raw + printed)
		if got.Requests == nil || !reflect.DeepEqual(*got.Requests, want) || strings.Contains(text, "qzelda") || strings.Contains(text, "qa-7") {
			t.Error(folder, raw)
		}
		if !strings.Contains(printed, "\nRequests: 2, with the route, stage times, returns and price of each; 1 of them not measured whole; 1 left out: an id the factory did not write.\n"+
			"Prices use the package's rates alone: the rate correction file of the dashboard could not be read.\n") || strings.Contains(printed, "0.2026") || strings.Contains(printed, "USD") {
			t.Error(folder, printed)
		}
	}
	for cause, counter := range map[string]func(local.Store) ([]RequestRow, string, error){"no counter in this program": nil,
		"cannot read <user>": func(local.Store) ([]RequestRow, string, error) { return nil, "", errors.New("cannot read qzelda") }} {
		Requests = counter
		if _, raw, _, printed := packed(t, s, "", me); strings.Contains(raw, `"requests"`) || !strings.Contains(printed, "\nRequests: not counted ("+cause+").\n") {
			t.Error(cause, printed)
		}
	}
	Requests = func(local.Store) ([]RequestRow, string, error) { return nil, "", nil }
	if _, raw, _, _ := packed(t, s, "", me); !strings.Contains(raw, `"requests": []`) {
		t.Error("a known none is not an empty list", raw)
	}
}

// Expected from: spec collect-skill section 2: the committed fixture is the shape the ranking reads.
func TestPackShape(t *testing.T) {
	want := testpkg.Ok(os.ReadFile(filepath.Join("testdata", "pack.json")))(t)
	dec := json.NewDecoder(bytes.NewReader(want))
	dec.DisallowUnknownFields()
	var p packFile
	testpkg.Must(t, dec.Decode(&p))
	if got := testpkg.Ok(encode(p))(t); !bytes.Equal(got, want) {
		t.Errorf("%s", got)
	}
}
