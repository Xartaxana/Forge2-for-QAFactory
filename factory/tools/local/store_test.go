// card: C3-1, C4-15

package local

import (
	"errors"
	"os"
	"path/filepath"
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

func TestBoundaries(t *testing.T) {
	s := Store{Work: t.TempDir(), Redact: func(v string) string { return strings.ReplaceAll(v, "private", "<secret>") }}
	if s.Check("private") == nil || s.Check("\x00") == nil || s.Check("ok") != nil {
		t.Fatal("invalid text handling")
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

// Expected from the guided-record bound: keep an exact read, refuse an overrun,
// and preserve C4-15's normal work-root boundary.
func TestReadBounded(t *testing.T) {
	s := Store{Work: t.TempDir()}
	if err := s.Write("story.json", []byte("story")); err != nil {
		t.Fatal(err)
	}
	if data, err := s.ReadBounded("story.json", 5); err != nil || string(data) != "story" {
		t.Fatal(string(data), err)
	}
	if data, err := s.ReadBounded("story.json", 4); !errors.Is(err, ErrReadLimit) || data != nil {
		t.Fatal(data, err)
	}
	if _, err := s.ReadBounded("../story.json", 5); err == nil {
		t.Fatal("work boundary lost")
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
