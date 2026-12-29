// card: L-430PKP (task t-10656LOQ, node N4 PAGE of the dashboard free cut, C4-6)

package dashboard

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"factory/tools/journal"
	"factory/tools/local"
)

// Usage is the one form of the verb table.
const Usage = "dashboard page [--end] | dashboard archive <id>... | dashboard show <id>..."

// CheckArgs is the parser of the arguments, run before any project opens.
func CheckArgs(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "page", len(args) == 2 && args[0] == "page" && args[1] == "--end":
		return nil
	case len(args) > 1 && (args[0] == wordArchive || args[0] == wordShow):
		return nil
	}
	return local.Usage("expected the verb page, archive or show", Usage)
}

// Run is the verb table.
func Run(s local.Store, args []string, out io.Writer) error {
	if err := CheckArgs(args); err != nil {
		return err
	}
	if args[0] != "page" {
		return move(s, args[0], args[1:], time.Now(), out)
	}
	if len(args) == 2 {
		return pageEnd(s, time.Now(), out)
	}
	return page(s, time.Now(), out)
}

// capUnit is the unit of end_build_cap_s; a test shortens it.
var capUnit = time.Second

// buildHTML is the page's build; a test replaces it with a slow one.
var buildHTML = Build

// pageEnd is the detached end build: page under end_build_cap_s. Over the cap or on an error the previous page stays (the page is
// only ever written by rename) and build-error.txt names why; the exit is 1 then, read by nobody (the start released the child).
func pageEnd(s local.Store, now time.Time, out io.Writer) error {
	c, err := loadConfig(s.Package)
	capS := c.Limits["end_build_cap_s"]
	if err == nil && capS <= 0 {
		err = errors.New("limit end_build_cap_s is missing or not positive")
	}
	if err != nil {
		return errors.Join(fmt.Errorf("dashboard: not built: %s", s.RedactText(local.Cause(err))), writeBuildError(s, "package data dashboard.yaml: "+local.Cause(err)))
	}
	old := buildError(s)
	if old != "" && !strings.Contains(old, weeksUnkept) { // F3: a build within the cap carries no old line, but the one of the weeks, which only an end build's own page can show
		if err = s.Write(folder+"/build-error.txt", nil); err != nil {
			return fmt.Errorf("dashboard: not built: %s", s.RedactText(local.Cause(err)))
		}
	}
	type placed struct{ unkept, err error }
	done := make(chan placed, 1)
	go func() {
		unkept, err := placePage(s, now)
		done <- placed{unkept, err}
	}()
	var unkept error
	select {
	case p := <-done:
		unkept, err = p.unkept, p.err
	case <-time.After(time.Duration(capS) * capUnit):
		err = fmt.Errorf("over the cap end_build_cap_s of %d s", capS)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("dashboard: not built: %s", s.RedactText(local.Cause(err))), writeBuildError(s, local.Cause(err)))
	}
	if unkept != nil { // nobody reads the output here: the pages show this line until an end build keeps its weeks
		line := "dashboard: an earlier end build placed its page; " + unkeptWords(s, unkept) + "\n"
		err = s.Write(folder+"/build-error.txt", []byte(line))
	} else if old != "" {
		err = s.Write(folder+"/build-error.txt", nil)
	}
	return errors.Join(err, sayBuilt(s, unkept, out))
}

// writeWeeks is the keeping of the weeks; a test replaces it with one that fails.
var writeWeeks = keepWeeks

const weeksUnkept = "weeks.json was not written"

func unkeptWords(s local.Store, unkept error) string {
	return weeksUnkept + ": " + s.RedactText(local.Cause(unkept))
}

// sayBuilt says a placed page.
func sayBuilt(s local.Store, unkept error, out io.Writer) error {
	_, err := fmt.Fprintln(out, "dashboard: built", ShownPlace(s))
	return errors.Join(err, sayUnkept(s, unkept, out))
}

// sayUnkept says a weeks.json that was not written, in words of its own; nil says nothing.
func sayUnkept(s local.Store, unkept error, out io.Writer) error {
	if unkept == nil {
		return nil
	}
	_, err := fmt.Fprintln(out, "dashboard:", unkeptWords(s, unkept))
	return err
}

// placePage is the one build-and-place: the page lands by rename or not at all. A word on a request given while a build ran
// has it built again, until the page and the words agree. No lock is held over a build, which may be ended at its cap.
// weeks.json follows the placed page; unkept is its fault, which costs no page.
func placePage(s local.Store, now time.Time) (unkept, err error) {
	if err := place(s); err != nil {
		return nil, err
	}
	words := func() string {
		data, err := s.ReadBounded(wordsFile, journal.MaxRecord)
		return fmt.Sprintf("%v\n%s", err, data)
	}
	for {
		used := words()
		html, weeks, err := buildHTML(s, now)
		if err != nil {
			return nil, err
		}
		changed := false
		err = s.Locked(wordsLock, func() error {
			if changed = words() != used; changed {
				return nil
			}
			if err := s.Write(folder+"/index.html", html); err != nil {
				return err
			}
			unkept = writeWeeks(s, weeks)
			return nil
		})
		if !changed || err != nil {
			return unkept, err
		}
	}
}

// page builds the page into `<work>/dashboard/index.html` by rename, beside it weeks.json with the finished weeks of Cost. A folder it cannot write is
// `dashboard: not built: <why>` with the door, exit 1.
func page(s local.Store, now time.Time, out io.Writer) error {
	unkept, err := placePage(s, now)
	if err != nil {
		return fmt.Errorf("dashboard: not built: %s; if the dashboard folder is in the way, free it", s.RedactText(local.Cause(err)))
	}
	return sayBuilt(s, unkept, out)
}
