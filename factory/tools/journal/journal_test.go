// card: C4-6

package journal

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"factory/tools/local"
)

func store(t *testing.T) local.Store {
	t.Helper()
	return local.Store{Work: t.TempDir(), Session: "session-1", Prefix: "LOCAL"}
}
func mustStart(t *testing.T, s local.Store, ticket string) Request {
	t.Helper()
	r, err := Start(s, ticket)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func command(t *testing.T, s local.Store, args ...string) string {
	t.Helper()
	var b bytes.Buffer
	if err := Run(s, args, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestStartRefileAndPath(t *testing.T) {
	s := store(t)
	r := mustStart(t, s, "")
	if r.Ticket != "LOCAL-1" || r.TicketBy != "assigned" {
		t.Fatal(r)
	}
	command(t, s, "refile", "--request", r.ID, "--to", "PROJ-4", "--about", "login")
	got, err := ReadRequest(s, r.ID)
	if err != nil || got.Ticket != "PROJ-4" {
		t.Fatalf("%+v %v", got, err)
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
	end, err := PathEnd(s, "proj-4", "collect/paths/x.json")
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
	_, err = PathEnd(s, "", "p")
	if err != nil {
		t.Fatal(err)
	}
	events, err = read(s)
	if err != nil || events[len(events)-1].Request != "none" {
		t.Fatalf("%v %v", events, err)
	}
	command(t, s, "refile", "--request", r.ID, "--to", "LOCAL-12")
	if got = mustStart(t, s, ""); got.Ticket != "LOCAL-13" {
		t.Fatal(got)
	}
	tickets, err := OpenTickets(s)
	if err != nil || len(tickets) != 2 {
		t.Fatalf("%v %v", tickets, err)
	}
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

func TestConcurrentNumbersAndReservation(t *testing.T) {
	t.Parallel()
	s := store(t)
	if err := os.MkdirAll(filepath.Join(s.Work, "stories", "local-07"), 0700); err != nil {
		t.Fatal(err)
	}
	const count = 8
	results := make(chan Request, count)
	errs := make(chan error, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); r, err := Start(s, ""); results <- r; errs <- err }()
	}
	wg.Wait()
	close(results)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	for r := range results {
		if seen[r.Ticket] {
			t.Fatal(r)
		}
		seen[r.Ticket] = true
	}
	if len(seen) != count || !seen["LOCAL-8"] || !seen["LOCAL-15"] {
		t.Fatal(seen)
	}
	mustStart(t, s, "local-00018446744073709551616")
	if next := mustStart(t, s, ""); next.Ticket != "LOCAL-18446744073709551617" {
		t.Fatal(next.Ticket)
	}
	if _, err := Start(s, "a"+string([]byte{0xff})); err == nil || !strings.Contains(err.Error(), "0xff") {
		t.Fatal(err)
	}
}

func TestSessionAndValidation(t *testing.T) {
	s := store(t)
	first := mustStart(t, s, "X")
	second := mustStart(t, s, "Y")
	if first.ID == second.ID {
		t.Fatal("duplicate")
	}
	_, err := PathEnd(s, "", "x")
	if err != nil {
		t.Fatal(err)
	}
	events, err := read(s)
	if err != nil || events[len(events)-1].Request != second.ID {
		t.Fatal(events, err)
	}
	s.Session = ""
	r := mustStart(t, s, "")
	_, err = PathEnd(s, "", "x")
	if err != nil {
		t.Fatal(err)
	}
	events, err = read(s)
	if err != nil || events[len(events)-1].Request != "unknown: no session id" {
		t.Fatal(events, err)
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
	if _, err = ReadRequest(s, "missing"); err == nil {
		t.Fatal("missing request accepted")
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
	if _, err = PathEnd(s, "", "x"); err != nil {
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
	if _, err := PathEnd(s, "../x", "p"); err != nil {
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
	if _, err = PathEnd(s, "", "secret"); err == nil {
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

func TestMalformedLineNumbers(t *testing.T) {
	var bad []int
	lines := []byte("{\"kind\":\"free_start\"}\nwrong\n\n" + string([]byte{0xff}) + "\n{\"kind\":\"free_refile\"}\n{\"kind\":\"free_start\",\"session\":\"s\",\"Session\":\"t\"}\n")
	events := parseLines(lines, func(n int) { bad = append(bad, n) }, func(e event) bool { return e.Kind != "" })
	if len(events) != 2 || len(bad) != 4 || bad[0] != 2 || bad[1] != 3 || bad[2] != 4 || bad[3] != 6 {
		t.Fatalf("events=%v lines=%v", events, bad)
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
		if _, err := PathEnd(s, "", "path"); err == nil {
			t.Error("accepted invalid end session")
		}
		if _, err := refile(s, valid.ID, "X", "", true, false); err == nil {
			t.Error("accepted invalid filing session")
		}
	}
	s.Session = "s"
	if _, err := PathEnd(s, "", "path\n"); err == nil {
		t.Error("accepted control in path")
	}
	data, err := s.Read(journalPath)
	if err != nil || bytes.Count(data, []byte("\n")) != 1 {
		t.Fatal(err)
	}
}

func TestConcurrentRefileAndStart(t *testing.T) {
	t.Parallel()
	s := store(t)
	s.Wait = 5 * time.Second
	r := mustStart(t, s, "")
	const count = 10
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
			if seen[e.Ticket] {
				t.Fatal("duplicate", e.Ticket)
			}
			seen[e.Ticket] = true
		}
		if e.Kind == "free_refile" && e.Request == r.ID {
			last = e.Ticket
		}
	}
	current, err := ReadRequest(s, r.ID)
	if err != nil || len(seen) != count+1 || current.Ticket != last {
		t.Fatal(current, last, err)
	}
	next := mustStart(t, s, "")
	if seen[next.Ticket] {
		t.Fatal("reused", next.Ticket)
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
	r, err := ReadRequest(s, valid.ID)
	if err != nil || r.Ticket != "SAFE-1" {
		t.Fatal(r, err)
	}
	if _, err = ReadRequest(s, "fake\ninjected"); err == nil {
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
		if _, err := PathEnd(s, story, "collect/paths/check.json"); err != nil {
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
		got, err := ReadRequest(s, req.ID)
		if err != nil || got.Ticket != ticket || got.TicketBy != by {
			t.Errorf("expected %s (%s), got %+v %v", ticket, by, got, err)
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
	for _, id := range []string{"MISSING", "PROJ-4", "DETACHED", "PROJ-3"} {
		if err := os.MkdirAll(filepath.Join(s.Work, "stories", id), 0700); err != nil {
			t.Fatal(err)
		}
	}
	r := mustStart(t, s, "PROJ-4")
	command(t, s, "refile", "--request", r.ID, "--about", "safe words")
	s.TicketDetails = func(_ local.Store, id string) (string, string, error) {
		switch id {
		case "PROJ-3":
			return "recorded goal", "story", nil
		case "DETACHED":
			return "not filed", "none", nil
		default:
			return "corrupted", "", errors.New("bad record")
		}
	}
	got, err := OpenTickets(s)
	if err != nil || len(got) != 2 || got[0].ID != "PROJ-4" || got[0].About != "safe words" || got[1] != (Ticket{ID: "PROJ-3", Date: "unknown", About: "recorded goal"}) {
		t.Fatal(got, err)
	}
}
