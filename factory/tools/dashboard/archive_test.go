// card: L-638IMT (task t-10944IMT; spec 20261224-dashboard-archive)

package dashboard

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"factory/tools/local"
	"factory/tools/testpkg"
)

func rid(n int) string { return fmt.Sprintf("r-%08d", n) }

// closedWorld is a project of the requests 1..n, each closed at its own second of December; extra are journal lines.
func closedWorld(t *testing.T, n int, ticket func(int) string, extra ...string) local.Store {
	t.Helper()
	var j []string
	for i := 1; i <= n; i++ {
		j = append(j, start(fmt.Sprintf("10:00:%02d", i), "C", rid(i), ticket(i), "named"))
	}
	s := inProject(t, world(t, append(j, extra...), nil))
	for i := 1; i <= n; i++ {
		stageRecord(t, s, rid(i), at(fmt.Sprintf("11:00:%02d", i), "done", ""))
	}
	return s
}

func own(i int) string { return fmt.Sprintf("QA-%d", i) }

// gone is the request numbers the Archive tab of a fresh page lists, ascending.
func gone(t *testing.T, s local.Store) string {
	t.Helper()
	var out []string
	for _, m := range regexp.MustCompile(`r-0*(\d+)</span>`).FindAllStringSubmatch(section(t, buildPage(t, s), "archive"), -1) {
		out = append(out, m[1])
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

// Expected from spec section 1: five latest of each group stay (tested the product, the rest); an open one stays; a readable
// record with no done row stays though the journal has an end; a torn one is closed by that end alone, its done row not; of one time the later stays.
func TestArchiveRules(t *testing.T) {
	s := closedWorld(t, 15, own, end("09:00:00", "C", rid(14), "e-00000001"), end("09:00:00", "C", rid(15), "e-00000002"))
	stageRecord(t, s, rid(2), at("11:00:01", "stopped", "")) // the time of request 1
	for i := 7; i <= 12; i++ {
		testWrite(t, filepath.Join(s.Work, "free", rid(i), "plan.json"), `{"tests_product":true}`)
	}
	stageRecord(t, s, rid(13), at("08:00:00", "done", ""), "{") // what followed done is unknown
	stageRecord(t, s, rid(14), at("08:00:00", "running", ""))
	stageRecord(t, s, rid(15), "{")
	if got := gone(t, s); got != "1 15 7" {
		t.Errorf("archived %q, want 1 15 7", got)
	}
}

// Expected from section 4 and finding A1: a ticket's fifth and sixth closed requests are sent away and nothing comes back; only
// what the rules would not say is kept; a word taken back leaves no entry.
func TestArchiveWords(t *testing.T) {
	s := closedWorld(t, 7, func(i int) string {
		if i == 2 || i == 3 {
			return "QA-9"
		}
		return own(i)
	})
	file := filepath.Join(s.Work, folder, "archive.json")
	steps := []struct {
		args       []string
		gone, kept string
	}{
		{[]string{"archive", "QA-9"}, "1 2 3", `{"r-00000003":"archive"}`},
		{[]string{"archive", "QA-9"}, "1 2 3", `{"r-00000003":"archive"}`},
		{[]string{"show", rid(1)}, "2 3", `{"r-00000001":"show","r-00000003":"archive"}`},
		{[]string{"show", "QA-9"}, "", `{"r-00000001":"show","r-00000002":"show"}`},
	}
	for _, x := range steps {
		if err := Run(s, x.args, io.Discard); err != nil {
			t.Fatal(x.args, err)
		}
		kept, err := os.ReadFile(file)
		if got := gone(t, s); err != nil || got != x.gone || strings.Join(strings.Fields(string(kept)), "") != x.kept {
			t.Errorf("%v: archived %q, kept %s", x.args, got, kept)
		}
	}
	if html := buildPage(t, s); !strings.Contains(html, "The archive is empty") || !strings.Contains(html, "factory dashboard archive &lt;id&gt;") {
		t.Error("an empty archive says neither that nor how to move a request")
	}
}

// Expected from section 4: an unknown id is exit 2 and writes nothing; a damaged file is passed over with a warning first and
// is not written over; an unknown key or word is named; a failed build says the choice is kept.
func TestArchiveRefusals(t *testing.T) {
	s := closedWorld(t, 2, own)
	file := filepath.Join(s.Work, folder, "archive.json")
	err := Run(s, []string{"archive", rid(1), "nope"}, io.Discard)
	var coded interface{ ExitCode() int }
	if _, miss := os.Stat(file); !errors.As(err, &coded) || coded.ExitCode() != 2 || !strings.Contains(err.Error(), `"nope"`) || !errors.Is(miss, os.ErrNotExist) {
		t.Errorf("unknown id: %v, file %v", err, miss)
	}
	for _, arg := range []string{"../x", ""} {
		if err = Run(s, []string{"show", rid(1), arg}, io.Discard); !errors.As(err, &coded) || coded.ExitCode() != 2 || !strings.Contains(err.Error(), fmt.Sprintf("%q:", arg)) {
			t.Errorf("refused id %q: %v", arg, err)
		}
	}
	testpkg.Must(t, place(s))
	testWrite(t, file, "[")
	warnings := section(t, buildPage(t, s), "warnings")
	err = Run(s, []string{"archive", rid(1)}, io.Discard)
	if b := testpkg.Ok(os.ReadFile(file))(t); err == nil || !strings.Contains(err.Error(), "archive.json") || string(b) != "[" || !strings.Contains(warnings, "<tbody>\n<tr><td>archive.json cannot be used") {
		t.Errorf("damaged: %v, %q, %s", err, b, warnings)
	}
	testWrite(t, file, `{"r-99999999":"archive","r-00000001":"hide"}`)
	if html := buildPage(t, s); !strings.Contains(html, "passed over, not known: r-00000001: hide, r-99999999: archive") {
		t.Error("the unknown key and word are not named")
	}
	old := buildHTML
	t.Cleanup(func() { buildHTML = old })
	buildHTML = func(local.Store, time.Time) ([]byte, map[string]costWeek, error) {
		return nil, nil, errors.New("no room")
	}
	err = Run(s, []string{"archive", rid(2)}, io.Discard)
	if b := testpkg.Ok(os.ReadFile(file))(t); err == nil || !strings.Contains(err.Error(), "the choice is kept") || !strings.Contains(string(b), rid(2)) {
		t.Errorf("failed build: %v, %s", err, b)
	}
}

// Expected from section 4, Order, and finding A2: no lock is held over a build; a word given while one runs is on the page
// that stays.
func TestArchiveDuringBuild(t *testing.T) {
	s := closedWorld(t, 2, own)
	old, builds := buildHTML, 0
	t.Cleanup(func() { buildHTML = old })
	buildHTML = func(s local.Store, now time.Time) ([]byte, map[string]costWeek, error) {
		html, _, err := old(s, now)
		if builds++; builds == 1 || builds == 3 { // the second word lands in the second build
			err = errors.Join(err, Run(s, []string{"archive", rid((builds + 1) / 2)}, io.Discard))
		}
		return html, map[string]costWeek{fmt.Sprint("build ", builds): {}}, err
	}
	if err := page(s, built, io.Discard); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(s.Work, folder, "index.html"))
	if err != nil || builds != 5 || !strings.Contains(string(b), "2 requests are in the archive") {
		t.Errorf("builds %d: %v, the page was built from an older map", builds, err)
	}
	// weeks.json is written with a page that is placed, never by a build that is thrown away: builds 1 and 3 were
	if got := string(testpkg.Ok(os.ReadFile(filepath.Join(s.Work, folder, "weeks.json")))(t)); strings.Contains(got, "build 1") || strings.Contains(got, "build 3\"") || !strings.Contains(got, "build 5") {
		t.Errorf("weeks of builds thrown away: %s", got)
	}
}

// untrended is a view without its trends, which read the archive too (spec 20261224-dashboard-trends, section 1).
func untrended(view string) string {
	return regexp.MustCompile(`(?s)<figure class="trends">.*?</figure>`).ReplaceAllString(view, "")
}

// Expected from section 2: the page with an archived request is the page of the project without it, but for the archive's own
// words: its lost session, its session's work and the work under no request before the earliest shown start are not counted.
func TestArchiveCut(t *testing.T) {
	for _, host := range []string{"", "another"} { // in a harness nobody knows each profile says its word
		old := []string{start("09:00:00", "B", rid(1), "QA-1", "named"), start("09:00:01", "gone", rid(3), "QA-1", "named"), end("09:00:30", "B", rid(1), "e-00000001")}
		kept := []string{start("10:00:00", "A", rid(2), "QA-1", "named"), end("10:00:30", "A", rid(2), "e-00000002")}
		edge := []string{human("09:30:00"), model("early", "09:30:01", ""), human("09:59:00"), human("10:05:00"), model("late", "10:05:01", "")}
		files := map[string][]string{"A.jsonl": append(edge, model("a", "10:00:02", "")), "B.jsonl": {human("09:00:00"), model("b", "09:00:02", "")}}
		with := ratedWorld(t, slices.Concat(old, kept), files)
		stageRecord(t, with, rid(1), at("09:00:30", "done", ""))
		stageRecord(t, with, rid(3), "{") // its warning goes with it
		testWrite(t, filepath.Join(with.Work, folder, "archive.json"), `{"r-00000001":"archive","r-00000003":"archive"}`)
		if host != "" { // else the one the world sets
			t.Setenv("FACTORY_HOST_PROFILE", host)
		}
		a := buildPage(t, with) // before the next world moves the home folder
		without := ratedWorld(t, kept, map[string][]string{"A.jsonl": {human("09:59:00"), human("10:05:00"), model("late", "10:05:01", ""), model("a", "10:00:02", "")}})
		if host != "" {
			t.Setenv("FACTORY_HOST_PROFILE", host)
		}
		b := buildPage(t, without)
		for _, word := range []string{" (part in the archive)", " since 2026-12-19", `<p class="note">Archived requests are counted here.</p>`} {
			if !strings.Contains(a, word) {
				t.Errorf("the page lacks %q", word)
			}
			a = strings.ReplaceAll(a, word, "")
		}
		for _, id := range []string{"summary", "by_request", "by_ticket", "by_model", "by_day", "token_composition", "top_tools", "human_wait", "warnings", "testing", "factory"} {
			if x, y := untrended(section(t, a, id)), untrended(section(t, b, id)); x != y {
				t.Errorf("host %s: %s differs:\n%s\nwithout:\n%s", host, id, x, y)
			}
		}
	}
}

// Expected from section 2: "Not closed" first, then the months of closing newest first, the first block open, no date last.
func TestArchiveList(t *testing.T) {
	s := closedWorld(t, 4, own)
	stageRecord(t, s, rid(1), `{"kind":"done","at":"2026-11-03T10:00:00Z"}`)
	stageRecord(t, s, rid(3), `{"kind":"done"}`)
	stageRecord(t, s, rid(4), at("10:00:00", "running", ""))
	for i := 1; i <= 4; i++ {
		if err := Run(s, []string{"archive", rid(i)}, io.Discard); err != nil {
			t.Fatal(err)
		}
	}
	html := section(t, buildPage(t, s), "archive")
	got := regexp.MustCompile(`<details class="lvl"( open)?><summary>[^<]*`).FindAllString(html, -1)
	want := `<details class="lvl" open><summary>Not closed: 1|<details class="lvl"><summary>December 2026: 1|<details class="lvl"><summary>November 2026: 1|<details class="lvl"><summary>Date unknown`
	if strings.Join(got, "|") != want || !strings.Contains(html, "<td>3 Nov</td>") {
		t.Errorf("blocks %q\n%s", got, html)
	}
}

// Expected from section 2 and findings F2, N1, N3, R2 and R3: a session's line stays, though it started an archived request
// only, while a row of "no ticket" is its, or while a file of it was not read whole, not told from another, or has a record with no time.
func TestArchiveLaterChat(t *testing.T) {
	untimed := strings.Replace(human("10:05:00"), `"timestamp"`, `"when"`, 1)
	for _, c := range []struct {
		files map[string][]string
		line  string
		in    []string
	}{
		{map[string][]string{"B.jsonl": {human("10:05:00"), model("late", "10:05:01", "")}, "B/subagents/agent-x.jsonl": {model("x", "10:05:02", "")}}, "B: child: unmeasured: unknown: no meta", []string{"warnings", "by_ticket"}},
		{map[string][]string{"B.jsonl": {human("10:05:00"), "{", human("10:15:00")}}, "B: incomplete: 1 unread lines", []string{"warnings", "human_wait", "by_ticket"}},
		{map[string][]string{"B.jsonl": {"{"}}, "B: incomplete: 1 unread lines", []string{"warnings", "human_wait", "by_ticket"}},
		{map[string][]string{"B.jsonl": {model("b", "09:00:02", "")}, "../q/B.jsonl": {human("10:05:00")}}, "B: ambiguous: 2", []string{"warnings", "human_wait", "by_ticket"}},
		{map[string][]string{"B.jsonl": {model("b", "09:00:02", ""), untimed}}, "1 records with no time", []string{"human_wait"}},
	} {
		c.files["A.jsonl"] = []string{model("a", "10:00:02", "")}
		s := ratedWorld(t, []string{start("09:00:00", "B", rid(1), "QA-1", "named"), start("10:00:00", "A", rid(2), "QA-2", "named"), end("09:00:30", "B", rid(1), "e-00000001")},
			c.files)
		testWrite(t, filepath.Join(s.Work, folder, "archive.json"), `{"r-00000001":"archive"}`)
		html := buildPage(t, s)
		for _, id := range c.in {
			if got := section(t, html, id); !strings.Contains(got, c.line) {
				t.Errorf("%s: %s %s", c.line, id, got)
			}
		}
	}
}

// Expected from section 4, Edges and finding F7: the line names what else moved; a request named to be shown is shown.
func TestArchiveMoved(t *testing.T) {
	for args, want := range map[string]string{
		rid(1):                rid(1) + "; also in the archive now: " + rid(2) + "; built",
		rid(2) + " " + rid(1): rid(2) + ", " + rid(1) + "; built",
	} {
		s := closedWorld(t, 6, own)
		testpkg.Must(t, Run(s, []string{"show", rid(1)}, io.Discard))
		stageRecord(t, s, rid(1), at("12:00:00", "done", "")) // it went on and closed again
		var out strings.Builder
		testpkg.Must(t, Run(s, append([]string{"show"}, strings.Fields(args)...), &out))
		if got := gone(t, s); !strings.Contains(out.String(), "shown: "+want) || (got == "") != (strings.Contains(args, " ")) {
			t.Errorf("%s: %q, archived %q", args, out.String(), got)
		}
	}
}

// Expected from section 4, Edges: with an unreadable journal the tab shows that note, not "the archive is empty".
func TestArchiveNoJournal(t *testing.T) {
	s := closedWorld(t, 1, own)
	file := filepath.Join(s.Work, "requests", "journal.jsonl")
	testpkg.Must(t, os.Remove(file))
	testpkg.Must(t, os.Mkdir(file, 0o700))
	if got := section(t, buildPage(t, s), "archive"); strings.Contains(got, "The archive is empty") || !strings.Contains(got, "journal unreadable") {
		t.Errorf("archive tab %s", got)
	}
}
