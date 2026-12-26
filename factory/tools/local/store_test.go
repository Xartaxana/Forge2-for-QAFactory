// card: C3-1, C4-15

package local

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Expected from C3-1, C4-15: exclusive creation and append under one lock.
// A failed change releases its own lock and leaves all other writers alone.
func TestChange(t *testing.T) {
	s := Store{Work: t.TempDir(), Wait: -time.Second}
	const name = "requests/test.jsonl"
	failure := errors.New("missing data")
	if err := s.Locked(name, func() error {
		if err := s.Locked(name, func() error { return nil }); !errors.Is(err, ErrBusy) {
			t.Fatal(err)
		}
		return failure
	}); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if err := s.Locked(name, func() error { return s.Append(name, []byte("first")) }); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(name, []byte("overwrite")); !errors.Is(err, os.ErrExist) {
		t.Fatal(err)
	}
	if err := s.Append(name, []byte("second")); err != nil {
		t.Fatal(err)
	}
	if data, err := s.Read(name); err != nil || string(data) != "first\nsecond" {
		t.Fatalf("history changed: %q %v", data, err)
	}
	if err := s.Write(name, []byte("new")); err != nil {
		t.Fatal(err)
	}
	if data, err := s.Read(name); err != nil || string(data) != "new" {
		t.Fatal(string(data), err)
	}
}

// Expected from t-10295PGG F2: a refused path names the offending part; a valid nested path is written.
func TestRefusalNamesPart(t *testing.T) {
	s := Store{Work: t.TempDir()}
	for _, tc := range []struct{ path, part string }{
		{"stories/PROJ-4./record.yaml", `"PROJ-4."`},
		{"stories/ok/CON.yaml", `"CON.yaml"`},
	} {
		if err := s.Write(tc.path, nil); err == nil || !strings.Contains(err.Error(), tc.part) {
			t.Errorf("%s: %v", tc.path, err)
		}
	}
	if err := s.Write("stories/ok/record.yaml", []byte("x")); err != nil {
		t.Error(err)
	}
}

func TestBoundaries(t *testing.T) {
	s := Store{Work: t.TempDir(), Redact: func(v string) string { return strings.ReplaceAll(v, "private", "<secret>") }}
	if s.Check("private") == nil || s.Check("\x00") == nil || s.Check("ok") != nil {
		t.Fatal("invalid text handling")
	}
	// Expected from: the third verdict's R1: the secret refusal is told by its name, the other refusals are not it.
	for text, secret := range map[string]bool{"private": true, "\x00": false, "\xff": false} {
		if err := s.Check(text); err == nil || errors.Is(err, ErrSecret) != secret {
			t.Errorf("%q: %v", text, err)
		}
	}
	for _, p := range []string{"", "..", "factory /file", "loose./x", "../escape", "a/../b", "x:y", "factory/bin/tool", "factory.previous/x", "x\\y"} {
		if err := s.Write(p, nil); err == nil {
			t.Fatal(p)
		}
	}
	if err := s.Create("file", nil); err != nil {
		t.Fatal(err)
	}
	if err := s.Write("file/child", nil); err == nil {
		t.Fatal("not a directory")
	}
	if _, err := s.Read("."); err == nil {
		t.Fatal("directory read")
	}
	if err := (Store{Work: filepath.Join(s.Work, "file")}).Create("x", nil); err == nil {
		t.Fatal("bad root")
	}
	if err := os.Symlink("file", filepath.Join(s.Work, "link")); err != nil {
		t.Skip(err)
	}
	if _, err := s.Read("link"); err == nil {
		t.Fatal("read through link")
	}
	if err := s.Write("link", nil); err == nil {
		t.Fatal("overwrote a link")
	}
}

func TestReplacedWork(t *testing.T) {
	s := Store{Work: t.TempDir()}
	original, err := os.Stat(s.Work)
	if err != nil {
		t.Fatal(err)
	}
	s.WorkInfo = original
	s.Work = t.TempDir()
	if err = s.Write("test", nil); err == nil {
		t.Fatal("different work root accepted")
	}
}

// Expected from C4-6: a reader of the previous lock must not block a
// new owner from creating the same name or change what that reader sees.
func TestReleaseWithOutstandingReader(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	const name = "journal.lock"
	if err = fresh(root, name, []byte("first")); err != nil {
		t.Fatal(err)
	}
	old, err := root.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := old.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err = releaseLock(root, name); err != nil {
		t.Fatal(err)
	}
	if err = fresh(root, name, []byte("next")); err != nil {
		t.Fatal(err)
	}
	var first [5]byte
	if _, err = old.ReadAt(first[:], 0); err != nil || string(first[:]) != "first" {
		t.Fatal(string(first[:]), err)
	}
	if data, err := root.ReadFile(name); err != nil || string(data) != "next" {
		t.Fatal(string(data), err)
	}
	if err = releaseLock(root, "missing"); err == nil {
		t.Fatal("missing lock ignored")
	}
}

// Expected from g1 F6 and the g3 seam: a crashed holder's lock stays, and the
// busy error names the file and the act. Expected from g1 F14: Factory/x refused.
func TestBusyNamesLockAndAct(t *testing.T) {
	s := Store{Work: t.TempDir(), Wait: -time.Second}
	lock := filepath.Join(s.Work, "requests", "j.lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, []byte("1 crashed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := s.Locked("requests/j", func() error { t.Fatal("ran under a held lock"); return nil })
	if !errors.Is(err, ErrBusy) || !strings.Contains(err.Error(), "delete "+lock) || !strings.Contains(err.Error(), "no factory command running?") {
		t.Fatal(err)
	}
	if err = os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err = s.Locked("requests/j", func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"Factory/x", "FACTORY/x", "x/CON", "aux.log", "x/lpt3", "new/x."} {
		if s.Write(p, nil) == nil {
			t.Error(p)
		}
	}
	for _, p := range []string{"Factories/x", "console", "com0"} {
		if err := s.Write(p, nil); err != nil {
			t.Error(p, err)
		}
	}
}

// Expected from go-crap on ReadBounded: the limit is inclusive, one byte
// over is ErrReadLimit and never a truncated record.
func TestReadBounded(t *testing.T) {
	s := Store{Work: t.TempDir()}
	if err := s.Create("note", []byte("12345")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadBounded("absent", 5); !errors.Is(err, fs.ErrNotExist) {
		t.Error("absent:", err)
	}
	if got, err := s.ReadBounded("note", 5); err != nil || string(got) != "12345" {
		t.Error("exactly the limit:", string(got), err)
	}
	if got, err := s.ReadBounded("note", 4); !errors.Is(err, ErrReadLimit) || got != nil {
		t.Error("limit+1:", string(got), err)
	}
}

// F8: one nil-safe redaction for every printer; a store with no redactor prints the text as it is.
func TestRedactText(t *testing.T) {
	if got := (Store{}).RedactText("a secret"); got != "a secret" {
		t.Fatalf("nil redactor: %q", got)
	}
	s := Store{Redact: func(string) string { return "masked" }}
	if got := s.RedactText("a secret"); got != "masked" {
		t.Fatalf("redactor: %q", got)
	}
}

// expected from: re-review t-10608LOQ Seam notes (N1c): the secret table judges the model view, not the raw bytes.
func TestCheckJudgesModelView(t *testing.T) {
	s := Store{Redact: func(v string) string {
		return regexp.MustCompile(`(?m)^Authorization: Bearer \S+|AKIA[0-9A-Z]{16}|(?i)\bbearer[\t ]+\S{20,}`).ReplaceAllString(v, "<secret>")
	}}
	key := "AKIA" + strings.Repeat("Q", 8) + "\u200e" + strings.Repeat("Q", 8)
	for name, v := range map[string]string{"split key": key, "LRM before bearer": "x\u200ebearer abcdefghijklmnopqrstuvwxyz0123", "RLI before bearer": "x\u2066bearer abcdefghijklmnopqrstuvwxyz0123",
		"ZWSP key": "AKIAQQQQQQQQ\u200bQQQQQQQQ", "WJ key": "AKIAQQQQQQQQ\u2060QQQQQQQQ", "BOM key": "AKIAQQQQQQQQ\ufeffQQQQQQQQ", "SHY key": "AKIAQQQQQQQQ\u00adQQQQQQQQ", "CR": "x\rAuthorization: Bearer abcdef0123456789XYZ",
		"LS": "x\u2028Authorization: Bearer abcdef0123456789XYZ", "VT": "x\vAuthorization: Bearer abcdef0123456789XYZ"} {
		if s.Check(v) == nil {
			t.Errorf("%s accepted", name)
		}
	}
	for _, ok := range []string{"left\u200eright and \u2067text", "\u0e2a\u0e27\u0e31\u0e2a\u0e14\u0e35\u200b\u0e04\u0e23\u0e31\u0e1a"} {
		if err := s.Check(ok); err != nil {
			t.Errorf("an innocent text refused: %q: %v", ok, err)
		}
	}
}

// expected from: the brief of mask doors, A1 item 4 (the four shapes of a value line) and the comment of bare; every row is
// written by hand. The values are built from parts so no literal in this file is key-shaped.
func TestValueLineShapes(t *testing.T) {
	long, lower := strings.Repeat("aB3", 8), strings.Repeat("ab", 12)
	for _, c := range []struct {
		name, v    string
		open, want bool
	}{
		{"a letter and a digit, 8 or more, after an open key", "hunter2p", true, true},
		{"7 characters", "hunter2", true, false},
		{"no digit, unquoted", "description", true, false},
		{"quoted, 16 or more", `"` + strings.Repeat("ab", 8) + `"`, true, true},
		{"quoted, 15", `"` + strings.Repeat("ab", 7) + `c"`, true, false},
		{"a dot after an open key", long + ".sig", true, false},
		{"19 characters after another word line", strings.Repeat("aB3", 6) + "a", false, false},
		{"20 characters with a dot after another word line", strings.Repeat("aB3", 6) + ".s", false, true},
		{"long, one case, no digit", lower, false, false},
		{"a scheme word and a long value", "Basic " + long, false, true},
		{"a scheme word and a value with a dot", "Basic " + long + ".sig", false, false},
		{"the first field begins with a digit", "1st " + long, false, false},
		{"an empty line", "", true, false},
		{"a closing comma with no quote: code", long + ",", true, false},
		{"a closing quote, then a comma", `"` + long + `",`, true, true},
		{"base64 padding", strings.Repeat("aB3+", 5) + "aB==", true, true},
		{"three padding signs", strings.Repeat("aB3+", 5) + "a===", true, false},
		{"padding on a length that is no multiple of 4", "aB3+aB3+a=", true, false},
		{"a name with its sign", "NAME1234=", true, false},
		{"a path", "/usr/local/lib64", true, false},
	} {
		if got := valueOwn(c.v, c.open) != ""; got != c.want {
			t.Errorf("%s: %q: value line %v, want %v", c.name, c.v, got, c.want)
		}
	}
}

// expected from: the rule in RedactJoined's comment (N1e); every expected string is written by hand. The key is built from parts so
// no literal in this file is key-shaped. The last three rows are runs the redactor only inserts (to <= from in shownAt).
func TestRedactJoined(t *testing.T) {
	key := "AKIA" + strings.Repeat("Q", 8) + "\u200b" + strings.Repeat("Q", 8)
	table := regexp.MustCompile(`AKIA[0-9A-Z]{16}`)
	mask := func(v string) string { return table.ReplaceAllString(v, "<secret>") }
	same := func(v string) string { return v }
	for _, c := range []struct {
		name   string
		redact func(string) string
		in     string
		want   string
	}{
		{"nil redactor", nil, key, key},
		{"no zero-width character", mask, "plain text", "plain text"},
		{"redactor changes nothing", same, "a\u200bb", "a\u200bb"},
		{"split key", mask, key, "<secret>"},
		{"zero-width outside the hit stays", mask, "\u200bhi " + key + " ok\u200b", "\u200bhi <secret> ok\u200b"},
		{"text around the hit byte-equal", mask, "before " + key + " after", "before <secret> after"},
		{"hit at the start", mask, key + " tail", "<secret> tail"},
		{"hit at the end", mask, "head " + key, "head <secret>"},
		{"empty string", mask, "", ""},
		{"insertion at the end", func(v string) string { return v + "!" }, "a\u200bb", "a\u200bb!"},
		{"insertion at the start", func(v string) string { return ">" + v }, "a\u200bb", ">a\u200bb"},
		{"insertion in the middle", func(string) string { return "a-b" }, "a\u200bb", "a\u200b-b"},
	} {
		if got := (Store{Redact: c.redact}).RedactJoined(c.in); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}
