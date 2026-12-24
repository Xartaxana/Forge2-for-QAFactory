// card: C3-3

package local

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Expected from g2-F7: absent is (false, nil); a link, a directory, a
// repeated key and a wrong-case key are errors, never a silent default.
func TestPackageData(t *testing.T) {
	dir := t.TempDir()
	put := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("ok.json", `{"a":1}`)
	put("dup.json", `{"a":1,"a":2}`)
	put("case.json", `{"A":1}`)
	if err := os.Mkdir(filepath.Join(dir, "dir.json"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("ok.json", filepath.Join(dir, "link.json")); err != nil {
		t.Skip(err)
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	var v struct {
		A int `json:"a"`
	}
	if found, err := PackageData(r, "ok.json", &v); !found || err != nil || v.A != 1 {
		t.Fatal("valid file:", found, err, v)
	}
	if found, err := PackageData(r, "absent.json", &v); found || err != nil {
		t.Fatal("absent must be (false, nil):", found, err)
	}
	for _, name := range []string{"link.json", "dir.json", "dup.json", "case.json"} {
		if found, err := PackageData(r, name, &v); found || err == nil {
			t.Errorf("%s accepted: %v %v", name, found, err)
		}
	}
	// A name escaping the root fails Lstat on every platform; "ok.json/x" reads as absent on Windows.
	if _, err := PackageData(r, "../x.json", &v); err == nil || strings.Count(err.Error(), "../x.json") != 1 {
		t.Error("an Lstat failure names the file once (rereview5 F2b):", err)
	}
}

// RegularFile keeps absent as (nil, false, nil), tells a link and a directory by ErrNotRegular, and bounds a read.
func TestRegularFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "f"), []byte("12345"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "d"), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := r.Close(); err != nil {
			t.Error(err)
		}
	})
	if b, found, err := RegularFile(r, "f", 5); string(b) != "12345" || !found || err != nil {
		t.Error("at the limit:", b, found, err)
	}
	if _, _, err := RegularFile(r, "f", 4); !errors.Is(err, ErrReadLimit) {
		t.Error("over the limit:", err)
	}
	// expected from: t-10504LOQ F1: a limit at MaxInt64 refuses like ReadBounded, never a silent empty read.
	if b, found, err := RegularFile(r, "f", math.MaxInt64); len(b) != 0 || found || err == nil {
		t.Error("MaxInt64 limit:", b, found, err)
	}
	// expected from: t-10498LOQ R1: only 0 is no bound; a negative limit refuses like ReadBounded.
	if b, found, err := RegularFile(r, "f", -1); len(b) != 0 || found || err == nil {
		t.Error("negative limit:", b, found, err)
	}
	if b, found, err := RegularFile(r, "none", 0); b != nil || found || err != nil {
		t.Error("absent:", b, found, err)
	}
	if _, _, err := RegularFile(r, "d", 0); !errors.Is(err, ErrNotRegular) {
		t.Error("directory:", err)
	}
}

// Expected from: spec 20261223-review-fixes S1 item 1 and its edges: at the bound whole, one over refused naming the bound and the
// caller's advice; a folder, a missing and an empty file each one line, the path once.
func TestReadText(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"at": "12\r\n\n", "over": "123456", "empty": "", "blank": " \r\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ file, noun, text, refusal string }{
		{"at", "reply", "12\r\n\n", ""},
		{"over", "request", "", "the request file is over 5 bytes; cut it"},
		{"over", "reply", "", "the reply file is over 5 bytes; cut it"},
		{"empty", "words", "", "the words file is empty; write the words in it"},
		{"blank", "reply", "", "the reply file is empty"},
		{"none", "reply", "", "cannot be read: "},
		{".", "reply", "", "cannot be read: "},
	} {
		path := filepath.Join(dir, c.file)
		text, err := ReadText(path, 5, c.noun, "cut it")
		if text != c.text || (err == nil) != (c.refusal == "") || err != nil && !strings.Contains(err.Error(), c.refusal) {
			t.Errorf("%s: %q, %v", c.file, text, err)
		}
		if c.refusal == "cannot be read: " && err != nil && strings.Count(err.Error(), path) != 1 {
			t.Errorf("%s: the path once: %v", c.file, err)
		}
	}
}

// Expected from: the spec of 24.12.2026 (factory blocks), section 3b: a byte order mark is taken off once, here.
func TestReadTextByteOrderMark(t *testing.T) {
	path := filepath.Join(t.TempDir(), "w.md")
	if err := os.WriteFile(path, []byte(string(rune(0xFEFF))+"words"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadText(path, 100, "words", "shorten"); err != nil || got != "words" {
		t.Errorf("%q %v", got, err)
	}
}
