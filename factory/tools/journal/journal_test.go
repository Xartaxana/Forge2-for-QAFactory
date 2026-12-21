// card: C4-6

package journal

import (
	"bytes"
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
	"time"
	"unicode/utf8"

	"factory/tools/local"
	"factory/tools/testpkg"
)

func store(t *testing.T) local.Store {
	t.Helper()
	return local.Store{Work: t.TempDir(), Session: "session-1", Prefix: "LOCAL"}
}
func command(t *testing.T, s local.Store, args ...string) string {
	t.Helper()
	var b bytes.Buffer
	if err := Run(s, args, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Expected from C4-6 K9 and K10: activity by UTC, filing by line order,
// words survive another start and a path end dates the ticket it closes.
func TestTicketHistory(t *testing.T) {
	s := store(t)
	const first = "r-ab123456"
	const second = "r-ab123457"
	words := strings.Repeat("x", 200)
	start := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	events := []event{
		{Kind: "free_start", At: start, Session: "a", Request: first, Ticket: "A", TicketBy: "named"},
		{Kind: "free_refile", At: start, Session: "b", Request: first, Ticket: "B", About: "login"},
		{Kind: "free_refile", At: start.AddDate(0, -1, 0), Session: "b", Request: first, Ticket: "A"},
		{Kind: "free_start", At: start, Session: "a", Request: second, Ticket: "A", TicketBy: "named"},
		{Kind: "free_start", At: start, Session: "b", Request: "r-ab123458", Ticket: "B", TicketBy: "named"},
		{Kind: "free_refile", At: start, Session: "b", Request: "r-ab123458", Ticket: "B", About: words},
		{Kind: "path_end", At: start.AddDate(0, 0, 2), Session: "a", Request: second, End: "e-ab123459", PathFile: "p"},
		{Kind: "free_start", At: start.AddDate(0, 0, 1), Session: "c", Request: "r-ab123460", Ticket: "C", TicketBy: "named"},
	}
	for _, e := range events {
		if err := appendEvent(s, e); err != nil {
			t.Fatal(err)
		}
	}
	got := command(t, s, "tickets")
	expected := "A 2026-03-03: login\nC 2026-03-02: no words recorded\nB 2026-03-01: " + words[:83] + "...\n"
	if got != expected {
		t.Errorf("want %q got %q", expected, got)
	}
	requests := command(t, s, "tickets", "--ticket", "a")
	if !strings.Contains(requests, first+" 2026-03-01T10:00:00Z ended login\n") || !strings.Contains(requests, second+" 2026-03-01T10:00:00Z ended") {
		t.Error(requests)
	}
	command(t, s, "refile", "--request", first, "--about", strings.Repeat("€", 65))
	line := strings.Split(command(t, s, "tickets"), "\n")[0]
	if !utf8.ValidString(line) || len(line) > 100 || !strings.HasSuffix(line, "...") {
		t.Fatal(line)
	}
}

// Expected from C4-6: a recorded start stays recorded when lock cleanup fails.
func TestRecordedStartSurvivesLockCleanup(t *testing.T) {
	s := store(t)
	err := locked(s, func() error {
		if err := s.Append(journalPath, []byte("recorded\n")); err != nil {
			return err
		}
		lock := filepath.Join(s.Work, "requests", "journal.lock")
		return os.Rename(lock, lock+".test")
	})
	b, readErr := s.Read(journalPath)
	if err != nil || readErr != nil || string(b) != "recorded\n" {
		t.Fatal(string(b), err, readErr)
	}
}

func TestMalformedLineNumbers(t *testing.T) {
	var bad []int
	lines := []byte("{\"kind\":\"free_start\"}\nwrong\n\n" + string([]byte{0xff}) + "\n{\"kind\":\"free_refile\"}\n{\"kind\":\"free_start\",\"session\":\"s\",\"Session\":\"t\"}\n")
	events := parseLines(lines, func(n int) { bad = append(bad, n) }, func(e event) bool { return e.Kind != "" })
	if len(events) != 2 || len(bad) != 4 || bad[0] != 2 || bad[1] != 3 || bad[2] != 4 || bad[3] != 6 {
		t.Fatalf("events=%v lines=%v", events, bad)
	}
}

func seed(t *testing.T, s local.Store, ticket string) string {
	t.Helper()
	const id = "r-ab123456"
	if err := appendEvent(s, event{Kind: "free_start", At: now(), Session: s.Session, Request: id, Ticket: ticket, TicketBy: "named"}); err != nil {
		t.Fatal(err)
	}
	return id
}

func refused(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("want refusal %q, got %v", want, err)
	}
}

// Expected from g2 finding 8: the store's component rule refuses a name the
// story folder could not be made for; finding 3 and 11 refusals at their edges.
func TestTicketNamesAndRefileEdges(t *testing.T) {
	for _, id := range []string{"PROJ-4.", "PROJ-4 ", "CON", "con.txt", "CON .x", "LPT1", "com9", "COM\u00b9", "LPT\u00b3", "com\u00b2.txt"} {
		if ValidTicket(id) == nil {
			t.Errorf("%q accepted", id)
		}
	}
	for _, id := range []string{"PROJ-4", "CONSOLE", "COM0", "CON-1", "a.b", strings.Repeat("n", 64)} {
		if err := ValidTicket(id); err != nil {
			t.Errorf("%q refused: %v", id, err)
		}
	}
	for _, id := range []string{"", strings.Repeat("n", 65), "..", "a/b", "a\xffb", "a\x01"} {
		if ValidTicket(id) == nil {
			t.Errorf("%q accepted", id)
		}
	}
	s := store(t)
	id := seed(t, s, "A")
	_, err := refile(s, id, "PROJ-4.", "", true, false)
	refused(t, err, "drop it")
	_, err = refile(s, id, "CON", "", true, false)
	refused(t, err, "rename it, for example CON-1")
	for _, about := range []string{"", "   ", "\t"} {
		_, err = refile(s, id, "", about, false, true)
		refused(t, err, "--about needs")
	}
	before, err := s.Read(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = refile(s, "r-ab999999", "B", "", true, false)
	refused(t, err, "request not found")
	refused(t, err, "factory journal tickets lists the tickets")
	if strings.Contains(err.Error(), "context --free") {
		t.Error("a door the person cannot use: " + err.Error())
	}
	for _, about := range []string{"x", strings.Repeat("x", 200)} {
		if _, err = refile(s, id, "", about, false, true); err != nil {
			t.Errorf("%d bytes refused: %v", len(about), err)
		}
	}
	_, err = refile(s, id, "", strings.Repeat("x", 201), false, true)
	refused(t, err, "at most 200")
	after, err := s.Read(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(after), string(before)) || strings.Count(string(after), "\n") != strings.Count(string(before), "\n")+2 {
		t.Fatal("refused refiles wrote events")
	}
	// Same ticket without words is a no-op; a case twin resolves to the held name.
	if r, err := refile(s, id, "a", "", true, false); err != nil || r.Ticket != "A" {
		t.Fatal(r, err)
	}
	// R1 of t-10299PGG: a case-folding file system holds one folder for Ab and aB, so the twins cannot exist there.
	t.Run("ambiguous ticket", func(t *testing.T) {
		if foldsCase(t) {
			t.Skip("this file system folds case: Ab and aB are one folder")
		}
		if err := os.MkdirAll(filepath.Join(s.Work, "stories", "Ab"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(s.Work, "stories", "aB"), 0o700); err != nil {
			t.Fatal(err)
		}
		_, err = refile(s, id, "AB", "", true, false)
		refused(t, err, "ambiguous ticket: Ab, aB")
		refused(t, err, "repeat with one of them, spelled exactly")
		if r, err := refile(s, id, "ab ", "", true, false); err == nil {
			t.Fatal(r)
		}
		if r, err := refile(s, id, "Ab", "", true, false); err != nil || r.Ticket != "Ab" {
			t.Fatal(r, err)
		}
	})
}

// foldsCase reports whether a folder made as Ab is found as aB.
func foldsCase(t *testing.T) bool {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "Ab"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := os.Stat(filepath.Join(dir, "aB"))
	return err == nil
}

// Expected from g2 finding 3: each launch field blocks filing; FACTORY_STORY names a free ticket and does not.
func TestRefileLaunchFields(t *testing.T) {
	s := store(t)
	id := seed(t, s, "A")
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "x")
			_, err := refile(s, id, "B", "", true, false)
			refused(t, err, "outside the launch")
		})
	}
	t.Setenv("FACTORY_STORY", "A")
	if _, err := refile(s, id, "B", "", true, false); err != nil {
		t.Fatal(err)
	}
}

// Expected from C4-6: open tickets list filed requests and story folders; a story
// without a journal or goal shows unknown; a checked reader may hide or name it.
func TestOpenTicketsStories(t *testing.T) {
	s := store(t)
	seed(t, s, "A")
	for _, n := range []string{"A", "S1", "S3"} {
		if err := os.MkdirAll(filepath.Join(s.Work, "stories", n), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(s.Work, "stories", "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	list := func() string {
		got, err := OpenTickets(s)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, x := range got {
			b.WriteString(x.ID + "=" + x.About + ";")
		}
		return b.String()
	}
	if got := list(); !strings.Contains(got, "S1=unknown;") || !strings.Contains(got, "A=;") {
		t.Fatal(got)
	}
	s.TicketDetails = func(_ local.Store, n string) (string, error) {
		switch n {
		case "S1":
			return "goal one", nil
		case "S3":
			return "", os.ErrNotExist
		}
		return "filed goal", nil
	}
	got := list()
	if !strings.Contains(got, "S1=goal one;") || !strings.Contains(got, "A=filed goal;") || strings.Contains(got, "S3") {
		t.Fatal(got)
	}
	s.TicketDetails = func(local.Store, string) (string, error) { return "", os.ErrNotExist }
	if got := list(); !strings.Contains(got, "A=;") {
		t.Fatal(got)
	}
}

func TestStoriesNotADirectory(t *testing.T) {
	s := store(t)
	if err := os.WriteFile(filepath.Join(s.Work, "stories"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := OpenTickets(s)
	refused(t, err, "stories must be an ordinary directory")
	refused(t, err, "move the stories entry out of the work root")
}

// expected from: t-10294PGG I2 (AR-9, AR-2): one parser gates cmd and Run.
func TestCheckArgs(t *testing.T) {
	for _, args := range [][]string{nil, {"bogus"}, {"tickets", "--ticket"}, {"tickets", "x"}, {"tickets", "--ticket", "a", "--ticket", "b"},
		{"tickets", "--ticket", "a", "--to", "b"}, {"refile"}, {"refile", "--request", "r"}, {"refile", "--to", "T"}, {"refile", "--request", "r", "--to", "T", "--to", "U"},
		{"refile", "--request", "r", "--to", "T", "--about"}} {
		check, run := CheckArgs(args), Run(local.Store{}, args, nil)
		var coded interface{ ExitCode() int }
		if check == nil || run == nil || check.Error() != run.Error() || !errors.As(run, &coded) || coded.ExitCode() != 2 || !strings.Contains(check.Error(), "use factory journal") {
			t.Errorf("%q: check %v run %v", args, check, run)
		}
	}
	refused(t, CheckArgs([]string{"refile", "--to", "T"}), "name --request <id>")
	// the largest shapes pass; a state refusal keeps exit 1.
	s := store(t)
	for _, args := range [][]string{{"tickets"}, {"tickets", "--ticket", "A"}, {"refile", "--request", "r-ab999999", "--to", "B", "--about", "w"}} {
		if err := CheckArgs(args); err != nil {
			t.Errorf("%q: %v", args, err)
		}
	}
	err := Run(s, []string{"refile", "--request", "r-ab999999", "--to", "B"}, io.Discard)
	var coded interface{ ExitCode() int }
	refused(t, err, "request not found")
	if errors.As(err, &coded) {
		t.Error("a state refusal must not be exit 2")
	}
}

// expected from: t-10294PGG I8 (AR-9): the unwritable refusal keeps its sentinel and names the move.
func TestUnwritableNamesMove(t *testing.T) {
	s := store(t)
	id := seed(t, s, "A")
	if err := os.RemoveAll(filepath.Join(s.Work, "requests")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.Work, "requests"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := refile(s, id, "B", "", true, false)
	refused(t, err, "request journal unwritable")
	refused(t, err, "check that requests in the work root is a writable folder")
	if !errors.Is(err, ErrUnwritable) {
		t.Error("the sentinel is lost")
	}
}

func mustStart(t *testing.T, s local.Store, ticket string) Request {
	t.Helper()
	r, err := Start(s, ticket)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// reqOf reads a request as the listing does: the journal's valid events, folded.
func reqOf(t *testing.T, s local.Store, id string) (Request, bool) {
	t.Helper()
	events, err := read(s)
	if err != nil {
		t.Fatal(err)
	}
	return current(events, id)
}

// Expected from: review t-10387LOQ F5 and P-NS2: the closing form with no path file is the answer route's alone, so a
// forged path_end with an empty file and the request "none" is refused on read, while the real one is kept.
func TestForgedEmptyPathEndRefused(t *testing.T) {
	s := store(t)
	r := mustStart(t, s, "")
	for i, request := range []string{"none", r.ID} {
		b, err := json.Marshal(event{Kind: "path_end", At: now(), Session: "s", End: fmt.Sprintf("e-0000000%d", i), Request: request})
		if err != nil {
			t.Fatal(err)
		}
		if err = s.Append(journalPath, append(b, '\n')); err != nil {
			t.Fatal(err)
		}
	}
	events, err := read(s)
	if err != nil {
		t.Fatal(err)
	}
	var ends []string
	for _, e := range events {
		if e.Kind == "path_end" {
			ends = append(ends, e.Request)
		}
	}
	if len(ends) != 1 || ends[0] != r.ID {
		t.Errorf("path_end rows read: %v (want only %s)", ends, r.ID)
	}
}

func TestStartRefileAndPath(t *testing.T) {
	s := store(t)
	r := mustStart(t, s, "")
	if r.Ticket != "LOCAL-1" || r.TicketBy != "assigned" {
		t.Fatal(r)
	}
	command(t, s, "refile", "--request", r.ID, "--to", "PROJ-4", "--about", "login")
	if got, ok := reqOf(t, s, r.ID); !ok || got.Ticket != "PROJ-4" {
		t.Fatalf("%+v %v", got, ok)
	}
	before, err := s.Read(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	command(t, s, "refile", "--request", r.ID, "--to", "proj-4")
	after, err := s.Read(journalPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("no-op changed journal: %v", err)
	}
	end, err := PathEnd(s, "proj-4", "collect/paths/x.json", "")
	if err != nil || !strings.HasPrefix(end, "e-") {
		t.Fatalf("%s %v", end, err)
	}
	events, err := read(s)
	if err != nil {
		t.Fatal(err)
	}
	if events[len(events)-1].Request != r.ID {
		t.Fatal(events)
	}
	_, err = PathEnd(s, "", "p", "")
	if err != nil {
		t.Fatal(err)
	}
	events, err = read(s)
	if err != nil || events[len(events)-1].Request != "none" {
		t.Fatalf("%v %v", events, err)
	}
	command(t, s, "refile", "--request", r.ID, "--to", "LOCAL-12")
	if got := mustStart(t, s, ""); got.Ticket != "LOCAL-13" {
		t.Fatal(got)
	}
	tickets, err := OpenTickets(s)
	if err != nil || len(tickets) != 2 {
		t.Fatalf("%v %v", tickets, err)
	}
}

// One world: starts racing refiles over a store holding a story folder. Numbers are unique and none
// falls on the folder's reservation (local-07); the refiled request ends on its last refile.
func TestConcurrentNumbersAndReservation(t *testing.T) {
	t.Parallel()
	s := store(t)
	s.Wait = 5 * time.Second
	if err := os.MkdirAll(filepath.Join(s.Work, "stories", "local-07"), 0700); err != nil {
		t.Fatal(err)
	}
	r := mustStart(t, s, "")
	if r.Ticket != "LOCAL-8" {
		t.Fatal(r.Ticket)
	}
	const count = 8
	var wg sync.WaitGroup
	errs := make(chan error, count*2)
	for i := 0; i < count; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _, err := Start(s, ""); errs <- err }()
		go func(n int) {
			defer wg.Done()
			_, err := refile(s, r.ID, fmt.Sprintf("LOCAL-%d", 100+n), "", true, false)
			errs <- err
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	events, err := read(s)
	if err != nil || len(events) != 1+2*count {
		t.Fatal(len(events), err)
	}
	seen := map[string]bool{}
	last := ""
	for _, e := range events {
		if e.Kind == "free_start" {
			if seen[e.Ticket] || e.Ticket == "LOCAL-7" {
				t.Fatal("duplicate or reserved", e.Ticket)
			}
			seen[e.Ticket] = true
		}
		if e.Kind == "free_refile" && e.Request == r.ID {
			last = e.Ticket
		}
	}
	now, ok := reqOf(t, s, r.ID)
	if !ok || len(seen) != count+1 || now.Ticket != last {
		t.Fatal(now, last, ok)
	}
	mustStart(t, s, "local-00018446744073709551616")
	if next := mustStart(t, s, ""); next.Ticket != "LOCAL-18446744073709551617" {
		t.Fatal(next.Ticket)
	}
	if _, err := Start(s, "a"+string([]byte{0xff})); err == nil || !strings.Contains(err.Error(), "0xff") {
		t.Fatal(err)
	}
}

func journalText(t *testing.T, s local.Store) string {
	t.Helper()
	b, err := s.Read(journalPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(b)
}

// g2-F2: a held name at the 64-byte edge does not lock out assigned starts; no fitting number
// refuses with the door; an empty prefix refuses with the door (F-e). Journal bytes stay unchanged.
func TestTicketNumbersAtLimit(t *testing.T) {
	long := "LOCAL-" + strings.Repeat("9", 58)
	almost := "LOCAL-" + strings.Repeat("9", 57) + "8"
	folder := func(t *testing.T, s local.Store, names ...string) {
		for _, n := range names {
			if err := os.MkdirAll(filepath.Join(s.Work, "stories", n), 0700); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, c := range []struct {
		name  string
		setup func(*testing.T, local.Store)
		want  string
	}{
		{"named", func(t *testing.T, s local.Store) { mustStart(t, s, long) }, "LOCAL-1"},
		{"folder", func(t *testing.T, s local.Store) { folder(t, s, long) }, "LOCAL-1"},
		{"refile", func(t *testing.T, s local.Store) {
			r := mustStart(t, s, "A")
			if _, err := refile(s, r.ID, long, "", true, false); err != nil {
				t.Fatal(err)
			}
		}, "LOCAL-1"},
		{"almost", func(t *testing.T, s local.Store) { folder(t, s, almost) }, long},
		{"none fits", func(t *testing.T, s local.Store) { folder(t, s, almost, long) }, ""},
	} {
		s := store(t)
		c.setup(t, s)
		before := journalText(t, s)
		r, err := Start(s, "")
		if c.want == "" {
			after := journalText(t, s)
			if err == nil || !strings.Contains(err.Error(), "name a ticket with --story") || after != before {
				t.Errorf("%s: %v", c.name, err)
			}
		} else if err != nil || r.Ticket != c.want {
			t.Errorf("%s: %v %v", c.name, r.Ticket, err)
		}
	}
	s := store(t)
	_, err := Start(s, long+"9")
	refused(t, err, "at most 64 bytes")
	s.Prefix = ""
	before := journalText(t, s)
	_, err = Start(s, "")
	after := journalText(t, s)
	refused(t, err, "name a ticket with --story")
	if after != before {
		t.Fatal("empty prefix wrote")
	}
}

func TestSessionAndValidation(t *testing.T) {
	s := store(t)
	first := mustStart(t, s, "X")
	second := mustStart(t, s, "Y")
	if first.ID == second.ID {
		t.Fatal("duplicate")
	}
	_, err := PathEnd(s, "", "x", "")
	if err != nil {
		t.Fatal(err)
	}
	events, err := read(s)
	if err != nil || events[len(events)-1].Request != second.ID {
		t.Fatal(events, err)
	}
	s.Session = ""
	r := mustStart(t, s, "")
	_, err = PathEnd(s, "", "x", r.ID)
	if err != nil {
		t.Fatal(err)
	}
	events, err = read(s)
	if err != nil || events[len(events)-1].Request != "unknown: no session id" {
		t.Fatal(events, err)
	}
	// Re-review t-10387LOQ F11: a printed session ignores the caller's request id; the file form above writes the
	// printed row, and the closing form writes nothing and returns nil.
	before := testpkg.Ok(s.Read(journalPath))(t)
	end, err := PathEnd(s, "", "", r.ID)
	if after, rerr := s.Read(journalPath); rerr != nil || err != nil || end != "" || !bytes.Equal(before, after) {
		t.Fatal("printed closing form:", end, err)
	}
	var b bytes.Buffer
	if err = Run(s, []string{"tickets", "--ticket", r.Ticket}, &b); err != nil || !strings.Contains(b.String(), "unknown") {
		t.Fatal(b.String(), err)
	}
	for _, id := range []string{"../x", "a/b", strings.Repeat("a", 65), "a\n", string([]byte{0xff})} {
		if _, err = Start(s, id); err == nil {
			t.Fatalf("accepted %q", id)
		}
	}
	var usage interface{ ExitCode() int }
	if err = Run(s, []string{"refile", "--request", r.ID}, &b); !errors.As(err, &usage) || usage.ExitCode() != 2 {
		t.Fatal("missing options accepted")
	}
	if err = Run(s, []string{"refile", "--request", r.ID, "--about", strings.Repeat("a", 201)}, &b); err == nil {
		t.Fatal("long about accepted")
	}
	t.Setenv("FACTORY_KIND", "stage")
	if _, err = Start(s, ""); err == nil {
		t.Fatal("launch accepted")
	}
	if _, err = PathEnd(s, "", "x", ""); err != nil {
		t.Fatal(err)
	}
}

func TestBrokenLinesAndAmbiguousNames(t *testing.T) {
	s := store(t)
	// Keep the two spellings in different stores on case-insensitive filesystems.
	mustStart(t, s, "abc")
	if err := os.MkdirAll(filepath.Join(s.Work, "stories", "ABC"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := Start(s, "Abc"); err == nil {
		t.Fatal("ambiguity accepted")
	}
	if r := mustStart(t, s, "abc"); r.Ticket != "abc" {
		t.Fatal(r)
	}
	if err := s.Append(journalPath, []byte("broken\n")); err != nil {
		t.Fatal(err)
	}
	r := mustStart(t, s, "")
	if r.Ticket != "LOCAL-1" {
		t.Fatal(r)
	}
	b, err := s.Read(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range bytes.Split(b, []byte("\n")) {
		if len(line) == 0 || bytes.Equal(line, []byte("broken")) {
			continue
		}
		var e map[string]any
		if err = json.Unmarshal(line, &e); err != nil {
			t.Fatal(err)
		}
		if _, ok := e["money"]; ok {
			t.Fatal(e)
		}
	}
}

func TestBusyAndUnwritable(t *testing.T) {
	s := store(t)
	s.Wait = time.Millisecond
	err := s.Locked("requests/journal", func() error { _, err := Start(s, ""); return err })
	if !errors.Is(err, local.ErrBusy) {
		t.Fatalf("%v", err)
	}
}

func TestCommandsAndSafety(t *testing.T) {
	s := store(t)
	r := mustStart(t, s, "MY-1")
	var out bytes.Buffer
	if err := Run(s, []string{"tickets"}, &out); err != nil || !strings.Contains(out.String(), "MY-1") {
		t.Fatal(out.String(), err)
	}
	out.Reset()
	if err := Run(s, []string{"refile", "--request", r.ID, "--about", "details"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{nil, {"bad"}, {"tickets", "--bad", "x"}, {"tickets", "--ticket"}, {"tickets", "--ticket", "x", "--ticket", "y"}, {"refile", "--request", "missing", "--to", "X"}, {"refile", "--request", r.ID, "--to", "../x"}} {
		if err := Run(s, args, &out); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	if _, err := PathEnd(s, "../x", "p", ""); err != nil {
		t.Fatal(err)
	}
	ev, err := read(s)
	if err != nil || !strings.HasPrefix(*ev[len(ev)-1].Story, "refused:") {
		t.Fatal(ev, err)
	}
	s.Redact = func(v string) string { return strings.ReplaceAll(v, "secret", "***") }
	if _, err = Start(s, "secret"); err == nil {
		t.Fatal("secret ticket accepted")
	}
	if err = Run(s, []string{"refile", "--request", r.ID, "--about", "secret"}, &out); err == nil {
		t.Fatal("secret about accepted")
	}
	if _, err = PathEnd(s, "", "secret", ""); err == nil {
		t.Fatal("secret path accepted")
	}
}

func TestStoriesAndUnwritable(t *testing.T) {
	s := store(t)
	if err := os.MkdirAll(filepath.Join(s.Work, "stories", "ABC"), 0700); err != nil {
		t.Fatal(err)
	}
	tickets, err := OpenTickets(s)
	if err != nil || len(tickets) != 1 || tickets[0].About != "unknown" {
		t.Fatal(tickets, err)
	}
	if name, err := ResolveTicket(s, "abc"); err != nil || name != "ABC" {
		t.Fatal(name, err)
	}
	outside := t.TempDir()
	s2 := store(t)
	if err = os.Symlink(outside, filepath.Join(s2.Work, "stories")); err != nil {
		t.Fatal(err)
	}
	if _, err = Start(s2, ""); err == nil {
		t.Fatal("followed symlink")
	}
	s3 := store(t)
	s3.Work = filepath.Join(s3.Work, "missing")
	if _, err = Start(s3, ""); !errors.Is(err, ErrUnwritable) {
		t.Fatal(err)
	}
	s4 := store(t)
	s4.Prefix = strings.Repeat("a", 17)
	if _, err = Start(s4, ""); err == nil {
		t.Fatal("long prefix accepted")
	}
}

// Expected from C4-6 SESSION: no writer can create an unreadable event,
// reuse a printed session identity, or turn a missing session into a known one.
func TestInvalidWriterIdentity(t *testing.T) {
	s := store(t)
	valid := mustStart(t, s, "")
	for _, bad := range []string{"unknown", "printed:r-12345678", "a\nb", strings.Repeat("x", 257)} {
		s.Session = bad
		if _, err := Start(s, ""); err == nil {
			t.Errorf("accepted session %q", bad)
		}
		if _, err := PathEnd(s, "", "path", ""); err == nil {
			t.Error("accepted invalid end session")
		}
		if _, err := refile(s, valid.ID, "X", "", true, false); err == nil {
			t.Error("accepted invalid filing session")
		}
	}
	s.Session = "s"
	if _, err := PathEnd(s, "", "path\n", ""); err == nil {
		t.Error("accepted control in path")
	}
	data, err := s.Read(journalPath)
	if err != nil || bytes.Count(data, []byte("\n")) != 1 {
		t.Fatal(err)
	}
}

func TestUntrustedJournalCannotLeak(t *testing.T) {
	s := store(t)
	s.Redact = func(v string) string { return strings.ReplaceAll(v, "secret-token", "<secret>") }
	valid := mustStart(t, s, "SAFE-1")
	forged := []event{
		{Kind: "free_start", At: now(), Session: "s", Request: "r-00000001", Ticket: "secret-token", TicketBy: "named"},
		{Kind: "free_start", At: now(), Session: "s", Request: "r-00000002", Ticket: "x\ninjected", TicketBy: "named"},
		{Kind: "free_start", At: now(), Session: "s", Request: "fake\ninjected", Ticket: "BAD-1", TicketBy: "named"},
		{Kind: "free_refile", At: now(), Session: "s", Request: valid.ID, Ticket: "SAFE-1", About: "bad\x1b[31m"},
		{Kind: "free_refile", At: now(), Session: "s", Request: valid.ID, Ticket: "SAFE-1", About: "secret-token"},
		{Kind: "free_refile", At: now(), Session: "s", Request: valid.ID, Ticket: "secret-token"},
	}
	for _, e := range forged {
		b, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.Append(journalPath, append(b, '\n')); err != nil {
			t.Fatal(err)
		}
	}
	var err error
	if r, ok := reqOf(t, s, valid.ID); !ok || r.Ticket != "SAFE-1" {
		t.Fatal(r, ok)
	}
	if _, ok := reqOf(t, s, "fake\ninjected"); ok {
		t.Fatal("forged request accepted")
	}
	for _, args := range [][]string{{"tickets"}, {"tickets", "--ticket", "SAFE-1"}, {"refile", "--request", valid.ID, "--about", "safe"}} {
		var out bytes.Buffer
		if err = Run(s, args, &out); err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"secret-token", "injected", "\x1b"} {
			if strings.Contains(out.String(), bad) {
				t.Fatalf("leaked %q in %q", bad, out.String())
			}
		}
	}
	// Use a C1 control permitted in filenames even on Windows.
	const unsafeName = "bad\u0085name"
	if safeTicket(s, "bad\nname") {
		t.Fatal("accepted newline in ticket")
	}
	for _, name := range []string{"secret-token", unsafeName} {
		if err = os.MkdirAll(filepath.Join(s.Work, "stories", name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if err = Run(s, []string{"tickets"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret-token") || strings.Contains(out.String(), unsafeName) {
		t.Fatal(out.String())
	}
}

// Expected from C4-6 NUMBER RULE. A path can name a story without any
// associated free request, even in a session without an identity.
func TestPathEndReservesStory(t *testing.T) {
	s := store(t)
	s.Session = ""
	for _, story := range []string{"LOCAL-1", "local-007", "", "LOCAL-99/bad"} {
		if _, err := PathEnd(s, story, "collect/paths/check.json", ""); err != nil {
			t.Fatal(err)
		}
	}
	events, err := read(s)
	if err != nil || len(events) != 4 {
		t.Fatal(events, err)
	}
	names, err := held(s, events)
	if err != nil || strings.Join(names, ",") != "LOCAL-1,local-007" {
		t.Errorf("held %q: %v", names, err)
	}
	if got := mustStart(t, s, ""); got.Ticket != "LOCAL-8" {
		t.Errorf("wrong next ticket %s", got.Ticket)
	}
	if got := mustStart(t, s, "LOCAL-007"); got.Ticket != "local-007" {
		t.Errorf("lost story spelling %s", got.Ticket)
	}
}

// Expected from C3-2 K20 and C4-6 K10. A move resolves the assignment,
// while words alone leave its provenance unchanged.
func TestRefileProvenance(t *testing.T) {
	s := store(t)
	req := mustStart(t, s, "")
	readBack := func(ticket, by string) {
		t.Helper()
		got, ok := reqOf(t, s, req.ID)
		if !ok || got.Ticket != ticket || got.TicketBy != by {
			t.Errorf("expected %s (%s), got %+v %v", ticket, by, got, ok)
		}
	}
	command(t, s, "refile", "--request", req.ID, "--about", "login")
	readBack("LOCAL-1", "assigned")
	command(t, s, "refile", "--request", req.ID, "--to", "PROJ-4")
	readBack("PROJ-4", "named")
	command(t, s, "refile", "--request", req.ID, "--to", "local-1")
	readBack("LOCAL-1", "named")
}

// Expected from C4-6 K10. A missing or unreadable story alone cannot
// establish a task. A request still owns its ticket when the story is lost.
func TestTicketDetailsFallback(t *testing.T) {
	s := store(t)
	for _, id := range []string{"MISSING", "PROJ-4", "PROJ-3"} {
		if err := os.MkdirAll(filepath.Join(s.Work, "stories", id), 0700); err != nil {
			t.Fatal(err)
		}
	}
	r := mustStart(t, s, "PROJ-4")
	command(t, s, "refile", "--request", r.ID, "--about", "safe words")
	s.TicketDetails = func(_ local.Store, id string) (string, error) {
		switch id {
		case "PROJ-3":
			return "recorded goal", nil
		default:
			return "corrupted", errors.New("bad record")
		}
	}
	got, err := OpenTickets(s)
	if err != nil || len(got) != 2 || got[0].ID != "PROJ-4" || got[0].About != "safe words" || got[1] != (Ticket{ID: "PROJ-3", Date: "unknown", About: "recorded goal"}) {
		t.Fatal(got, err)
	}
}

// Expected from NM test (draft-b section 4, W-658LOQ option b): Spend sums tokens per kind: a resumed session's launches add per kind (measure/runs/20261220-resume-usage),
// separate sessions add, a kind a session lacks is unknown for the sum (never 0), a fresh session's launch with no counts is `unknown (k of n known)` and a resumed session's is per-kind `unknown`,
// a new line holds no `cost`, an OLD line's cost is read and never shown, a secret in stage is refused.
func TestStageSessionSpend(t *testing.T) {
	const req = "r-ab123456"
	n := func(v int64) *int64 { return &v }
	for _, c := range []struct {
		name, want string
		sessions   [][2]any // session id, *Tokens
	}{
		{"resumed, three launches add", "in 18, out unknown, cache_read unknown, cache_write unknown, cache_write_1h unknown", [][2]any{{"a", &Tokens{In: n(3), ScopeLaunch: n(1)}}, {"a", &Tokens{In: n(9), ScopeLaunch: n(1)}}, {"a", &Tokens{In: n(6), ScopeLaunch: n(1)}}}},
		// review t-10725LOQ F4: a launch whose profile did not say its usage is its own requests: no sum, never a guess
		{"resumed, a launch with no scope", "in unknown, out unknown, cache_read unknown, cache_write unknown, cache_write_1h unknown", [][2]any{{"a", &Tokens{In: n(3), ScopeLaunch: n(1)}}, {"a", &Tokens{In: n(9)}}}},
		{"two", "in 13, out unknown, cache_read unknown, cache_write unknown, cache_write_1h unknown", [][2]any{{"a", &Tokens{In: n(9)}}, {"b", &Tokens{In: n(4)}}}},
		{"all kinds", "in 1, out 2, cache_read 3, cache_write 4, cache_write_1h 0", [][2]any{{"a", &Tokens{In: n(1), Out: n(2), CacheRead: n(3), CacheWrite: n(4), CacheWrite1h: n(0)}}}},
		{"a kind one session lacks", "in 9, out unknown, cache_read unknown, cache_write unknown, cache_write_1h unknown", [][2]any{{"a", &Tokens{In: n(4), Out: n(2)}}, {"b", &Tokens{In: n(5)}}}},
		// review t-10670LOQ F1: one launch of a session lacking a kind makes that kind unknown for the session, never the other launch's figure
		{"resumed, a launch with no counts", "in unknown, out unknown, cache_read unknown, cache_write unknown, cache_write_1h unknown", [][2]any{{"a", &Tokens{In: n(5), Out: n(3), CacheRead: n(1), CacheWrite: n(1), CacheWrite1h: n(1)}}, {"a", (*Tokens)(nil)}}},
		{"resumed, a launch lacking only out", "in 14, out unknown, cache_read 2, cache_write 2, cache_write_1h 2", [][2]any{{"a", &Tokens{In: n(5), Out: n(3), CacheRead: n(1), CacheWrite: n(1), CacheWrite1h: n(1), ScopeLaunch: n(1)}}, {"a", &Tokens{In: n(9), CacheRead: n(1), CacheWrite: n(1), CacheWrite1h: n(1), ScopeLaunch: n(1)}}}},
		{"killed", "unknown (1 of 2 known)", [][2]any{{"a", &Tokens{In: n(9)}}, {"b", (*Tokens)(nil)}}},
		{"none", "unknown", nil},
	} {
		s := store(t)
		for _, x := range c.sessions {
			if err := StageSession(s, req, "plan", x[0].(string), 1.5, x[1].(*Tokens)); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := Spend(s, req); err != nil || got.String() != c.want {
			t.Fatalf("%s: %q %v", c.name, got, err)
		}
		if strings.Contains(journalText(t, s), "cost") {
			t.Fatalf("%s: a new line holds cost: %s", c.name, journalText(t, s))
		}
	}
	s := store(t)
	s.Redact = func(v string) string { return strings.ReplaceAll(v, "secret-token", "<secret>") }
	if err := StageSession(s, req, "secret-token", "a", 1, nil); err == nil {
		t.Fatal("secret in stage accepted")
	}
	// an old line with a cost: read, counted as a session with no counts, its cost never shown
	old := `{"kind":"stage_session","at":"2026-12-19T10:00:00Z","session":"old","request":"` + req + `","stage":"plan","cost":"0.5","duration_s":1}` + "\n"
	if err := s.Append(journalPath, []byte(old)); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(journalPath, []byte("not json\n")); err != nil { // a broken line is skipped, the rest still adds up
		t.Fatal(err)
	}
	if got, err := Spend(s, req); err != nil || got.String() != "unknown (0 of 1 known)" || strings.Contains(got.String(), "0.5") {
		t.Fatal(got, err)
	}
}

// Expected from: spec N3 test (6): Requests lists the filed requests, newest activity first.
func TestRequestsNewestFirst(t *testing.T) {
	s := store(t)
	a, b, c := mustStart(t, s, ""), mustStart(t, s, ""), mustStart(t, s, "")
	got, err := Requests(s)
	if want := []string{c.ID, b.ID, a.ID}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

// Expected from ruling R1 (Q7): start in session "a", end in "b" reads ended; an end naming no request closes nothing.
func TestPathEndClosesAcrossSessions(t *testing.T) {
	s := store(t)
	const id = "r-ab123456"
	at := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	for _, e := range []event{
		{Kind: "free_start", At: at, Session: "a", Request: id, Ticket: "A", TicketBy: "named"},
		{Kind: "path_end", At: at, Session: "b", Request: "none", End: "e-ab123459", PathFile: "p"},
	} {
		testpkg.Must(t, appendEvent(s, e))
	}
	if got := command(t, s, "tickets", "--ticket", "a"); !strings.Contains(got, id+" 2026-03-01T10:00:00Z open") {
		t.Errorf("an end naming no request closed it: %q", got)
	}
	testpkg.Must(t, appendEvent(s, event{Kind: "path_end", At: at, Session: "b", Request: id, End: "e-ab123460"}))
	if got := command(t, s, "tickets", "--ticket", "a"); !strings.Contains(got, id+" 2026-03-01T10:00:00Z ended") {
		t.Errorf("start in a, end in b: %q", got)
	}
}

// Expected from R2' (Q7, t-10561LOQ F1): only an end that carries a path file is a saver's own end.
func TestEndedWithFile(t *testing.T) {
	const id = "r-ab123456"
	at := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name string
		end  []event
		want bool
	}{
		{"no end", nil, false},
		{"an end with no file", []event{{Kind: "path_end", At: at, Session: "a", Request: id, End: "e-ab123460"}}, false},
		{"an end with a file", []event{{Kind: "path_end", At: at, Session: "a", Request: id, End: "e-ab123460", PathFile: "p"}}, true},
		{"a file for another request", []event{{Kind: "path_end", At: at, Session: "a", Request: "r-ab123457", End: "e-ab123460", PathFile: "p"}}, false},
	} {
		s := store(t)
		for _, e := range c.end {
			testpkg.Must(t, appendEvent(s, e))
		}
		if got, err := EndedWithFile(s, id); err != nil || got != c.want {
			t.Errorf("%s: %v, %v; want %v", c.name, got, err, c.want)
		}
	}
}

// Expected from: N2b test and red-before (draft-b section 4): a stage_session line holding `tokens` reads back per kind (on base it is
// skipped as an unknown field), a kind not given stays absent, a count past 10^12 skips the line, and Spend sums it.
func TestStageSessionTokens(t *testing.T) {
	const req = "r-ab123456"
	s := store(t)
	in, big := int64(5), int64(1_000_000_000_001)
	if err := StageSession(s, req, "plan", "a", 1, &Tokens{In: &in}); err != nil {
		t.Fatal(err)
	}
	if err := StageSession(s, req, "plan", "b", 1, &Tokens{Out: &big}); err == nil {
		t.Fatal("a count past 10^12 accepted")
	}
	if err := s.Append(journalPath, []byte(`{"kind":"stage_session","at":"2026-12-19T10:00:00Z","session":"session-1","request":"`+req+`","stage":"plan","cost":"0.5","tokens":{"out":-1}}`+"\n")); err != nil {
		t.Fatal(err)
	}
	if err := StageSession(s, req, "plan", "c", 1, &Tokens{}); err == nil { // F6: `tokens:{}` says nothing
		t.Fatal("an empty tokens object accepted")
	}
	one, zero := int64(1), int64(0) // R1: a scope marker is no count, and only 1 is a scope
	for _, bad := range []*Tokens{{ScopeLaunch: &one}, {In: &one, ScopeLaunch: &zero}} {
		if err := StageSession(s, req, "plan", "d", 1, bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
	events, err := read(s)
	if err != nil || len(events) != 1 || events[0].Tokens == nil || *events[0].Tokens.In != 5 || events[0].Tokens.Out != nil || events[0].Tokens.CacheRead != nil {
		t.Fatalf("%+v %v", events, err)
	}
	if got, err := Spend(s, req); err != nil || got.Sum["in"] != 5 || got.Sessions != 1 {
		t.Fatal(got, err)
	}
}

// Expected from draft-b N2: the reader hands out the journal's own projection: the last refile wins, a path_end naming no request is unmatched, and a broken line is a number, never printed.
func TestAccounting(t *testing.T) {
	s := store(t)
	if a, err := Accounting(s); err != nil || !a.Absent {
		t.Fatalf("no journal: %+v %v", a, err)
	}
	r := mustStart(t, s, "QA-1")
	command(t, s, "refile", "--request", r.ID, "--to", "QA-2")
	for _, c := range []string{"0.4", "1.5", "0.2"} { // old lines: the writer no longer takes a cost
		line := `{"kind":"stage_session","at":"2026-12-19T10:00:00Z","session":"child","request":"` + r.ID + `","stage":"plan","cost":"` + c + `","duration_s":1}` + "\n"
		if err := s.Append(journalPath, []byte(line)); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"p.md", "q.md"} { // the second names no open request: `none`
		if _, err := PathEnd(s, "", f, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Append(journalPath, []byte("{broken\n")); err != nil {
		t.Fatal(err)
	}
	a, err := Accounting(s)
	if err != nil || len(a.Requests) != 1 || a.Requests[0].Ticket != "QA-2" || len(a.Marks) != 3 || len(a.Stages) != 3 || !slices.Equal(a.Invalid, []int{8}) || len(a.Unmatched) != 1 || len(a.Ends) != 1 || a.Ends[r.ID].IsZero() {
		t.Fatalf("%+v %v", a, err)
	}
}

// Expected from the N1b-2 card (finding 16 of t-10758IMT): OpenRequest is the request open under a session, "none" once a path_end
// with its file closes it or for a session that never started one, "unknown: ..." for a printed session; a broken line is
// reported by number and skipped.
func TestOpenRequest(t *testing.T) {
	s := store(t)
	at := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	testpkg.Must(t, appendEvent(s, event{Kind: "free_start", At: at, Session: "a", Request: "r-ab123456", Ticket: "A", TicketBy: "named"}))
	testpkg.Must(t, s.Append(journalPath, []byte("{broken\n")))
	var broken []int
	for session, want := range map[string]string{"a": "r-ab123456", "b": "none", "printed:a": "unknown: no session id"} {
		if got, err := OpenRequest(s, session, func(n int) { broken = append(broken, n) }); err != nil || got != want {
			t.Errorf("session %s: %q %v, want %q", session, got, err, want)
		}
	}
	if len(broken) == 0 {
		t.Error("the broken line was not reported")
	}
	testpkg.Must(t, appendEvent(s, event{Kind: "path_end", At: at, Session: "a", Request: "r-ab123456", End: "e-ab123459", PathFile: "p"}))
	if got, err := OpenRequest(s, "a", func(int) {}); err != nil || got != "none" {
		t.Errorf("after the path_end: %q %v", got, err)
	}
}
