// card: L-430PKP (task t-10656LOQ, node N4 PAGE of the dashboard free cut, C4-6)

package dashboard

import (
	"errors"
	"fmt"
	"io"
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
var buildHTML = build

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
	if buildError(s) != "" { // F3: a build within the cap carries no old line
		if err = s.Write(folder+"/build-error.txt", nil); err != nil {
			return fmt.Errorf("dashboard: not built: %s", s.RedactText(local.Cause(err)))
		}
	}
	done := make(chan error, 1)
	go func() { done <- placePage(s, now) }()
	select {
	case err = <-done:
	case <-time.After(time.Duration(capS) * capUnit):
		err = fmt.Errorf("over the cap end_build_cap_s of %d s", capS)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("dashboard: not built: %s", s.RedactText(local.Cause(err))), writeBuildError(s, local.Cause(err)))
	}
	_, err = fmt.Fprintln(out, "dashboard: built", ShownPlace(s))
	return err
}

// placePage is the one build-and-place: the page lands by rename or not at all. A word on a request given while a build ran
// has it built again, until the page and the words agree. No lock is held over a build, which may be ended at its cap.
func placePage(s local.Store, now time.Time) error {
	if err := place(s); err != nil {
		return err
	}
	words := func() string {
		data, err := s.ReadBounded(wordsFile, journal.MaxRecord)
		return fmt.Sprintf("%v\n%s", err, data)
	}
	for {
		used := words()
		html, err := buildHTML(s, now)
		if err != nil {
			return err
		}
		changed := false
		page, weeks := unframed(html)
		err = s.Locked(wordsLock, func() error {
			if changed = words() != used; changed {
				return nil
			}
			if err := keepWeeks(s, weeks); err != nil {
				return err
			}
			return s.Write(folder+"/index.html", page)
		})
		if !changed || err != nil {
			return err
		}
	}
}

// page builds the page into `<work>/dashboard/index.html` by rename, beside it weeks.json once a week of Cost is finished. A folder it cannot write is
// `dashboard: not built: <why>` with the door, exit 1.
func page(s local.Store, now time.Time, out io.Writer) error {
	if err := placePage(s, now); err != nil {
		return fmt.Errorf("dashboard: not built: %s; free the folder", s.RedactText(local.Cause(err)))
	}
	_, err := fmt.Fprintln(out, "dashboard: built", ShownPlace(s))
	return err
}
