// card: L-430PKP (task t-10703LOQ, node N6 END BUILD)

package dashboard

import (
	"errors"
	"factory/tools/local"
	"factory/tools/testpkg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Expected from: re-review t-10705LOQ C: a build-error.txt over its 4096-byte bound shows a short fixed line, and a good end build clears it.
func TestPageEndOverBound(t *testing.T) {
	s := pageWorld(t)
	testpkg.Must(t, place(s))
	file := filepath.Join(s.Work, folder, "build-error.txt")
	testWrite(t, file, strings.Repeat("x", 4097))
	index := filepath.Join(s.Work, folder, "index.html")
	if err := page(s, built, &strings.Builder{}); err != nil || !strings.Contains(string(testpkg.Ok(os.ReadFile(index))(t)), "is over 4096 bytes") {
		t.Errorf("the over-bound file shows no fixed line: %v", err)
	}
	if err := Run(s, []string{"page", "--end"}, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	if b := testpkg.Ok(os.ReadFile(file))(t); len(b) != 0 {
		t.Errorf("a good end build left the over-bound file: %d bytes", len(b))
	}
}

// Expected from: draft-b N6 test 1 and edges: over the cap the previous page stays, build-error.txt names the cap; within it the
// page is written; the arguments `page --end` are one parse.
func TestPageEnd(t *testing.T) {
	s := pageWorld(t)
	index := filepath.Join(s.Work, folder, "index.html")
	if err := page(s, built, &strings.Builder{}); err != nil {
		t.Fatal(err)
	}
	before := testpkg.Ok(os.ReadFile(index))(t)
	oldB, oldU := buildHTML, capUnit
	t.Cleanup(func() { buildHTML, capUnit = oldB, oldU })
	release, gone := make(chan struct{}), make(chan struct{})
	buildHTML = func(local.Store, time.Time) ([]byte, map[string]costWeek, error) { // blocks until the test lets it go: no late write, no race (F2)
		defer close(gone)
		<-release
		return nil, nil, errors.New("late")
	}
	capUnit = time.Millisecond // end_build_cap_s 60 -> 60 ms
	err := pageEnd(s, built, &strings.Builder{})
	b := testpkg.Ok(os.ReadFile(filepath.Join(s.Work, folder, "build-error.txt")))(t)
	after := testpkg.Ok(os.ReadFile(index))(t)
	if err == nil || !strings.Contains(string(b), "end_build_cap_s of 60 s") || string(after) != string(before) {
		t.Errorf("over the cap: %v, error file %q, page kept %v", err, b, string(after) == string(before))
	}
	close(release)
	<-gone
	buildHTML, capUnit = oldB, oldU
	var out strings.Builder
	if err = page(s, built, &out); err != nil || !strings.Contains(string(testpkg.Ok(os.ReadFile(index))(t)), "end build failed") {
		t.Errorf("a later page shows no build-error line: %v", err)
	}
	if err = Run(s, []string{"page", "--end"}, &strings.Builder{}); err != nil {
		t.Errorf("within the cap: %v", err)
	}
	if after = testpkg.Ok(os.ReadFile(index))(t); !strings.Contains(string(after), "Factory dashboard") || strings.Contains(string(after), "end build failed") {
		t.Error("the end build wrote no page, or kept the old line")
	}
	if err = page(s, built, &out); err != nil || strings.Contains(string(testpkg.Ok(os.ReadFile(index))(t)), "end build failed") {
		t.Errorf("a good end build did not clear the line: %v", err)
	}
	if CheckArgs([]string{"page", "--end", "--end"}) == nil || CheckArgs([]string{"page", ""}) == nil {
		t.Error("CheckArgs took a flag twice or an empty one")
	}
}

// TestRemovedVerbs: the verbs rate add and serve are gone (W-691IMT); each, and the empty and odd arguments, is a usage refusal naming
// the one verb left.
func TestRemovedVerbs(t *testing.T) {
	for _, args := range [][]string{{"rate", "add", "--model", "m"}, {"serve"}, {"serve", "--port", "0"}, {}, {""}, {"page", "page"}, {"pa ge"}, {"é"}, {"$(x)"}} {
		err := CheckArgs(args)
		if err == nil || !strings.Contains(err.Error(), "dashboard page [--end]") || strings.Contains(err.Error(), "serve [") {
			t.Errorf("%q: %v", args, err)
		}
	}
}
