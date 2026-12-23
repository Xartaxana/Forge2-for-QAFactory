// card: C4-6

package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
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
	return local.Store{Work: t.TempDir(), Session: "session-1"}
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
// folder could not be made for; finding 3 and 11 refusals at their edges.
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
	end, err := PathEnd(s, "proj-4", "collect/paths/x.json", r.ID)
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
	// Review t-10789IMT finding 8: the caller names the request; no open one is looked up for an empty id.
	if _, err = PathEnd(s, "", "p", ""); err == nil {
		t.Fatal("empty request accepted")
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
	s.Wait = time.Minute // sixteen writers on one lock: a loaded machine outlasts the default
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
			if err == nil || !strings.Contains(err.Error(), "name a ticket with --ticket") || after != before {
				t.Errorf("%s: %v", c.name, err)
			}
		} else if err != nil || r.Ticket != c.want {
			t.Errorf("%s: %v %v", c.name, r.Ticket, err)
		}
	}
	s := store(t)
	_, err := Start(s, long+"9")
	refused(t, err, "at most 64 bytes")
}

func TestSessionAndValidation(t *testing.T) {
	s := store(t)
	first := mustStart(t, s, "X")
	second := mustStart(t, s, "Y")
	if first.ID == second.ID {
		t.Fatal("duplicate")
	}
	s.Session = ""
	r := mustStart(t, s, "")
	_, err := PathEnd(s, "", "x", r.ID)
	if err != nil {
		t.Fatal(err)
	}
	events, err := read(s)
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
	if _, err := PathEnd(s, "../x", "p", r.ID); err != nil {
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
	if _, err = PathEnd(s, "", "secret", r.ID); err == nil {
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
		if _, err := PathEnd(s, "", "path", valid.ID); err == nil {
			t.Error("accepted invalid end session")
		}
		if _, err := refile(s, valid.ID, "X", "", true, false); err == nil {
			t.Error("accepted invalid filing session")
		}
	}
	s.Session = "s"
	if _, err := PathEnd(s, "", "path\n", valid.ID); err == nil {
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
		if _, err := PathEnd(s, story, "collect/paths/check.json", "r-00000000"); err != nil {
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

// Expected from: spec N3 test (6): Requests lists the filed requests, newest activity first.
func TestRequestsNewestFirst(t *testing.T) {
	s := store(t)
	a, b, c := mustStart(t, s, ""), mustStart(t, s, ""), mustStart(t, s, "")
	got, err := Requests(s)
	if want := []Request{c, b, a}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

// Expected from: cut-requests spec 4.1, 4.2 and 4.6 tests 3 and 4, and the Lead's ruling of the fix round (no words are
// kept): the person's term is recorded, the last one holds, a refused one writes nothing, and a bad line is skipped.
func TestRemind(t *testing.T) {
	s := store(t)
	days := func(want int) {
		t.Helper()
		if got, err := RemindDays(s); err != nil || got != want {
			t.Errorf("days %d, %v; want %d", got, err, want)
		}
	}
	days(7)
	for term, want := range map[string]int{"1": 1, "14": 14, "3650": 3650, "never": 0} {
		if got := command(t, s, "remind", "--days", term); !strings.HasPrefix(got, "reminders of unfinished requests: ") {
			t.Error(got)
		}
		days(want)
	}
	command(t, s, "remind", "--days", "14")
	command(t, s, "remind", "--days", "14")
	days(14)
	before := journalText(t, s)
	for _, term := range []string{"0", "-1", "1.5", "x", "3651", "07", "+5", ""} {
		refused(t, Run(s, []string{"remind", "--days", term}, io.Discard), "from 1 to 3650, or never")
	}
	refused(t, CheckArgs([]string{"remind", "--days", "2", "--days", "3"}), "use each option once")
	if got := journalText(t, s); got != before {
		t.Errorf("the journal: %s", got)
	}
	head := `{"kind":"remind","at":"2026-03-01T10:00:00Z","session":"a",`
	s = store(t)
	mustStart(t, s, "A")
	for _, rest := range []string{`"remind":""}`, `"remind":null}`, `"remind":2}`, `"remind":"9999"}`,
		`"remind":"2","remind":"3"}`, `"remind":"2","extra":1}`, `"remind":"2","ticket":"A"}`} {
		testpkg.Must(t, s.Append(journalPath, []byte(head+rest+"\n")))
	}
	days(7)
	if got := command(t, s, "tickets"); !strings.HasPrefix(got, "A ") {
		t.Error(got)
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

// Expected from draft-b N2: the reader hands out the journal's own projection: the last refile wins, a path_end naming no request is unmatched, and a broken line is a number, never printed.
func TestAccounting(t *testing.T) {
	s := store(t)
	if a, err := Accounting(s); err != nil || !a.Absent {
		t.Fatalf("no journal: %+v %v", a, err)
	}
	r := mustStart(t, s, "QA-1")
	command(t, s, "refile", "--request", r.ID, "--to", "QA-2")
	// spec 20261223 item 4: a 1.0.0 launch line, with or without counts, is skipped and never counted as invalid
	for _, c := range []string{`"cost":"0.4","duration_s":1`, `"tokens":{"in":1}`, `"unheard_of":1`} {
		line := `{"kind":"stage_session","at":"2026-12-19T10:00:00Z","session":"child","request":"` + r.ID + `","stage":"plan",` + c + `}` + "\n"
		if err := s.Append(journalPath, []byte(line)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := PathEnd(s, "", "p.md", r.ID); err != nil {
		t.Fatal(err)
	}
	// An old journal's end that names no request (`none`) is still read, as unmatched.
	old := `{"kind":"path_end","at":"2026-12-19T10:00:00Z","session":"child","request":"none","end":"e-00000009","path_file":"q.md","story":null}` + "\n"
	if err := s.Append(journalPath, []byte(old)); err != nil {
		t.Fatal(err)
	}
	if err := s.Append(journalPath, []byte("{broken\n")); err != nil {
		t.Fatal(err)
	}
	a, err := Accounting(s)
	if err != nil || len(a.Requests) != 1 || a.Requests[0].Ticket != "QA-2" || len(a.Marks) != 3 || !slices.Equal(a.Invalid, []int{8}) || len(a.Unmatched) != 1 || len(a.Ends) != 1 || a.Ends[r.ID].IsZero() {
		t.Fatalf("%+v %v", a, err)
	}
}

// Expected from fix round 1 of forge/specs/20261223-page-on-one-road.md, ruling F8 (the one parser and bound of a request's
// record), and the re-review t-10839IMT N1: the rows before a bad line are kept beside its number.
func TestStageRows(t *testing.T) {
	const id = "r-00000001"
	row := `{"kind":"gate"}` + "\n"
	for _, c := range []struct {
		name, text string
		rows, bad  int
		fails      bool
	}{
		{"two rows and a blank line", row + "\n" + row, 2, 0, false},
		{"empty", "", 0, 0, false},
		{"torn after a row", row + `{"kind":`, 1, 2, false},
		{"null is no object", "null\n" + row, 0, 1, false},
		{"at the bound", row + strings.Repeat(" ", MaxRecord-len(row)), 1, 0, false},
		{"one over the bound", row + strings.Repeat(" ", MaxRecord-len(row)+1), 0, 0, true},
	} {
		s := store(t)
		file := filepath.Join(s.Work, "free", id, RowsFile)
		testpkg.Must(t, os.MkdirAll(filepath.Dir(file), 0o700))
		testpkg.Must(t, os.WriteFile(file, []byte(c.text), 0o600))
		rows, bad, err := StageRows(s, id)
		if len(rows) != c.rows || bad != c.bad || (err != nil) != c.fails {
			t.Errorf("%s: %d rows, bad %d, %v", c.name, len(rows), bad, err)
		}
	}
	if _, _, err := StageRows(store(t), id); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("no record: %v", err)
	}
}

// Expected from: spec 20261223-continuing-chat-money item 1 and Edges. A word is session, sign (+ start, = goes on, . end), request.
func TestGoOn(t *testing.T) {
	signs := map[byte]event{'+': {Kind: "free_start", Ticket: "A", TicketBy: "named"}, '=': {Kind: "free_on"}, '.': {Kind: "path_end", PathFile: "p"}}
	for _, c := range []struct {
		before, chat, ask string
		want              int
	}{
		{"a+1", "b", "1", 1}, {"a+1", "a", "1", 0}, {"a+1 b=1", "b", "1", 0}, {"a+1 b=1", "c", "1", 1}, // another chat; its own; said already; two at once
		{"a+1 a+2", "a", "1", 1}, {"a+1 a+2 a.2", "a", "1", 1}, // back from another request; after an end
		{"a+1", "", "1", 0}, {"a+1 a.1", "b", "1", 0}, {"a+1", "b", "2", 0}, // no session id; ended; not held
	} {
		s := store(t)
		for i, w := range strings.Fields(c.before) {
			e := signs[w[1]]
			e.At, e.Session, e.Request = time.Date(2026, 3, 1+i, 10, 0, 0, 0, time.UTC), w[:1], "r-ab00000"+w[2:]
			if e.Kind == "path_end" {
				e.End = "e-ab000000"
			}
			testpkg.Must(t, appendEvent(s, e))
		}
		listed := command(t, s, "tickets") + command(t, s, "tickets", "--ticket", "A")
		s.Session = c.chat
		testpkg.Must(t, GoOn(s, "r-ab00000"+c.ask))
		testpkg.Must(t, GoOn(s, "r-ab00000"+c.ask)) // every later command: still one line
		a := testpkg.Ok(Accounting(s))(t)
		same := command(t, s, "tickets")+command(t, s, "tickets", "--ticket", "A") == listed
		if got := len(a.Marks) - len(strings.Fields(c.before)); got != c.want || len(a.Invalid) > 0 || !same {
			t.Errorf("%+v: wrote %d, invalid %v, listing same %v", c, got, a.Invalid, same)
		}
	}
	if appendEvent(store(t), event{Kind: "free_on", At: now(), Session: "b", Request: "r-ab000001", Ticket: "A"}) == nil {
		t.Error("a free_on with a ticket accepted")
	}
	// review t-10910IMT F5: every `next` calls GoOn, so it says nothing of a broken line.
	s, was := store(t), os.Stderr
	heard := testpkg.Ok(os.Create(filepath.Join(t.TempDir(), "stderr")))(t)
	testpkg.Must(t, s.Append(journalPath, []byte("broken\n")))
	os.Stderr = heard
	err := GoOn(s, "r-ab000001")
	os.Stderr = was
	testpkg.Must(t, errors.Join(err, heard.Close()))
	if said := testpkg.Ok(os.ReadFile(heard.Name()))(t); len(said) > 0 {
		t.Errorf("said: %q", said)
	}
}
