// card: C4-6

package journal

import (
	"bytes"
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
