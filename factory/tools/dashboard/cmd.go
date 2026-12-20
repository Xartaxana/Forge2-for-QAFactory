// card: L-430PKP (task t-10656LOQ, node N4 PAGE of the dashboard free cut, C4-6)

package dashboard

import (
	"errors"
	"fmt"
	"io"
	"time"

	"factory/tools/local"
)

// Usage is the one form of the verb table: N3b, N5 and N6 add their rows here.
const Usage = "dashboard page [--end] | " + rateForm + " | " + serveForm

// CheckArgs is the parser of the arguments, run before any project opens.
func CheckArgs(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "page", len(args) == 2 && args[0] == "page" && args[1] == "--end":
		return nil
	case len(args) >= 2 && args[0] == "rate" && args[1] == "add":
		_, err := rateOpts(args[2:])
		return err
	case len(args) >= 1 && args[0] == "serve":
		_, err := servePort(args[1:])
		return err
	}
	return local.Usage("expected the verb page, rate add or serve", Usage)
}

// Run is the verb table. A person's command: main.go wraps it by operatorProject (no launch, no `InLaunch()` refusal of the
// detached end build that inherits FACTORY_STORY, draft-b R2).
func Run(s local.Store, args []string, out io.Writer) error {
	if err := CheckArgs(args); err != nil {
		return err
	}
	switch args[0] {
	case "rate":
		return RateAdd(s, args[2:], out)
	case "serve":
		return Serve(s, args[1:], out)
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
	_, err = fmt.Fprintln(out, "dashboard: built", shownPlace(s))
	return err
}

// placePage is the one build-and-place: the page lands by rename or not at all.
func placePage(s local.Store, now time.Time) error {
	if err := place(s); err != nil {
		return err
	}
	html, err := buildHTML(s, now)
	if err != nil {
		return err
	}
	return s.Write(folder+"/index.html", html)
}

// page builds the page into `<work_root>/dashboard/index.html` by rename; no other file is made. A folder it cannot write is
// `dashboard: not built: <why>` with the door, exit 1.
func page(s local.Store, now time.Time, out io.Writer) error {
	if err := placePage(s, now); err != nil {
		return fmt.Errorf("dashboard: not built: %s; free the folder or set `work_root`", s.RedactText(local.Cause(err)))
	}
	_, err := fmt.Fprintln(out, "dashboard: built", shownPlace(s))
	return err
}
