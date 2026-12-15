// card: C4-6

package journal

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"factory/tools/local"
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
		if validTicket(id) == nil {
			t.Errorf("%q accepted", id)
		}
	}
	for _, id := range []string{"PROJ-4", "CONSOLE", "COM0", "CON-1", "a.b", strings.Repeat("n", 64)} {
		if err := validTicket(id); err != nil {
			t.Errorf("%q refused: %v", id, err)
		}
	}
	for _, id := range []string{"", strings.Repeat("n", 65), "..", "a/b", "a\xffb", "a\x01"} {
		if validTicket(id) == nil {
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
	for _, n := range []string{"A", "S1", "S2", "S3"} {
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
	s.TicketDetails = func(_ local.Store, n string) (string, string, error) {
		switch n {
		case "S1":
			return "goal one", "x", nil
		case "S2":
			return "", "none", nil
		case "S3":
			return "", "", os.ErrNotExist
		}
		return "filed goal", "x", nil
	}
	got := list()
	if !strings.Contains(got, "S1=goal one;") || !strings.Contains(got, "A=filed goal;") || strings.Contains(got, "S2") || strings.Contains(got, "S3") {
		t.Fatal(got)
	}
	s.TicketDetails = func(local.Store, string) (string, string, error) { return "", "x", os.ErrNotExist }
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
	var coded interface{ ExitCode() int }
	for _, args := range [][]string{{"tickets"}, {"tickets", "--ticket", "A"}, {"refile", "--request", "r-ab999999", "--to", "B", "--about", "w"}} {
		if err := CheckArgs(args); err != nil {
			t.Errorf("%q: %v", args, err)
		}
		// F8 of t-10299PGG: Run on a real store refuses these, if at all, by state, never exit 2.
		if err := Run(s, args, io.Discard); errors.As(err, &coded) {
			t.Errorf("%q: run %v", args, err)
		}
	}
	err := Run(s, []string{"refile", "--request", "r-ab999999", "--to", "B"}, io.Discard)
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
