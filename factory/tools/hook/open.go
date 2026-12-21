// card: L-343JGZ (node N1b-2)

package hook

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	secretrows "factory/tools/secret_rows"
)

// world is everything the hook reads, opened once. Unlike the approved-store opener of cmd/factory it never refuses on a
// launch field (the hook runs inside launches) and needs no approved copy: it only refuses, it writes nothing (RULES, a
// validator writes nothing).
type world struct {
	s     local.Store
	rules hostadapter.RuleSet
	hook  hostadapter.Hook
	place string // where the host reads its registration, for the unreadable-input door
}

// readError is an unreadable input: what could not be read and why. Every one exits 2, bound or not (a broken install stops
// every tool call, and its door names the person's way out).
type readError struct {
	what string
	err  error
}

func (e readError) Error() string { return e.what + ": " + e.err.Error() }

// open reads the package, the project it sits in (the event's cwd never chooses it), the rules, the profile row and the secret
// table. A dev build (package `.`) opens the hook's own cwd. The digest is verified when the operator's env holds one (E0 (3)).
func open(pkg, profile string) (w world, err error) {
	if w.s.Package, err = filepath.Abs(pkg); err != nil {
		return w, readError{"the package folder", err}
	}
	root, err := paths.Find(w.s.Package)
	if err == nil {
		w.s.Project, w.s.Work = root.Project, root.Work
		w.s.WorkInfo, err = os.Lstat(root.Work)
	}
	if err != nil {
		return w, readError{"the project and its work root", err}
	}
	if sum := os.Getenv("FACTORY_TRUST_SHA256"); sum != "" {
		if err = install.Verify(w.s.Package, w.s.Work, strings.ToLower(sum)); err != nil {
			return w, readError{"the package digest", err}
		}
	}
	if w.rules, err = hostadapter.HookRules(w.s.Package); err != nil {
		return w, readError{"the hook rules", err}
	}
	if w.hook, w.place, err = hostadapter.HookOf(w.s.Package, profile); err != nil {
		return w, readError{"the profile", err}
	}
	if err = redactor(&w.s); err != nil {
		return w, readError{"the secret table", err}
	}
	return w, nil
}

// redactor is the shipped table plus the project's answered patterns, as cmd/factory's openStore builds it (N1a): an
// unreadable knowledge file keeps the shipped table, a pattern that does not compile refuses. A nil table would let
// Store.Check pass every text, so it is an error here.
func redactor(s *local.Store) (err error) {
	if s.Redact, err = secretrows.Load(s.Package); err != nil {
		return err
	}
	patterns, readErr := knowledge.SecretPatterns(*s)
	if readErr != nil || len(patterns) == 0 {
		return nil
	}
	if s.Redact, err = secretrows.LoadWithPatterns(s.Package, patterns); err != nil {
		return err
	}
	if s.Redact == nil {
		return errors.New("no secret table")
	}
	return nil
}

// unreadable is the door of an input the hook cannot read: the person's way out is the registration, the operator's the install.
func (w world) unreadable(what string, err error) string {
	place := "the host's hook settings"
	if w.place != "" {
		place = w.place
	}
	text := strings.Join(strings.Fields(err.Error()), " ")
	return fmt.Sprintf("the factory's hook cannot read %s (%s): name it in your answer; the person removes the factory's entries (` hook --point `) from %s in her editor, or the operator reinstalls (START.md)", what, text, place)
}
