// card: L-623IMT

package hostadapter

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

// The package check of a host description: a check of the factory's own tables is a test, no part of the shipped program
// (W-691IMT item 2). It left the program with the story flow's route loading, its one caller there.

// CheckProfile validates the package description only. It never consults the
// environment or attempts to start the host.
func CheckProfile(pkg, id string) error {
	p, err := load(local.Store{Package: pkg}, id)
	if err != nil {
		return err
	}
	return p.Transcript.check()
}

// checkUnknown is the one rule of a string row (the transcript row and its form): empty, or `unknown: ` and
// non-blank text naming what was tried; a bare `unknown:` would reach N2 as `not measured: ` with nothing tried (re-review t-10606LOQ R1).
func checkUnknown(row, s string) error {
	if tried, ok := strings.CutPrefix(s, "unknown: "); s != "" && (!ok || strings.TrimSpace(tried) == "") {
		return fmt.Errorf("%s: a string row must be `unknown: <tried>` with something tried", row)
	}
	return nil
}

// check is the row's shape beyond its keys (CheckProfile names the row): a string row is `unknown: <why>`, a place
// holds `{session}`, a kinds key is a usage kind. A typo in any of them would read as `unknown` in every request.
func (t Transcript) check() error {
	if err := checkUnknown("transcript", t.Unknown+t.Form.Unknown); err != nil {
		return err
	}
	if t.Unknown != "" {
		return nil // only a string row has no place; a string form still has one (R5)
	}
	if t.Place != "" && !strings.Contains(t.Place, "{session}") {
		return errors.New("transcript: place has no {session}")
	}
	for k := range t.Form.Kinds {
		if !slices.Contains(kindNames, k) {
			return fmt.Errorf("transcript: kinds key %q is not a usage kind", k)
		}
	}
	for _, k := range t.Form.InIncludes {
		if !slices.Contains(kindNames, k) {
			return fmt.Errorf("transcript: in_includes name %q is not a usage kind", k)
		}
	}
	if t.Children != "" && t.Root != "" {
		return errors.New("transcript: root beside children")
	}
	if t.Children != "" { // found reads the pattern with Glob, which reports a bad one only as an error nobody could name per request
		if _, err := filepath.Match(t.Children, ""); err != nil {
			return fmt.Errorf("transcript: children pattern: %w", err)
		}
	}
	return nil
}

// Expected from: story-code-out spec item "package checks": every shipped host description passes the check.
func TestShippedProfiles(t *testing.T) {
	files := testpkg.Ok(filepath.Glob("../../data/hosts/*.yaml"))(t)
	if len(files) == 0 {
		t.Fatal("no shipped host description")
	}
	for _, file := range files {
		info := testpkg.Ok(os.Lstat(file))(t)
		if err := CheckProfile("../..", strings.TrimSuffix(filepath.Base(file), ".yaml")); err != nil || !info.Mode().IsRegular() {
			t.Error(file, err)
		}
	}
}
