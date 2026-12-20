// card: L-430PKP (task t-10656LOQ, node N4 PAGE of the dashboard free cut, C4-6)

package dashboard

import (
	"fmt"
	"io"
	"path/filepath"
	"time"

	"factory/tools/local"
)

// Usage is the one form of the verb table: N3b, N5 and N6 add their rows here.
const Usage = "dashboard page | " + rateForm + " | " + serveForm

// CheckArgs is the parser of the arguments, run before any project opens.
func CheckArgs(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "page":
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
	return page(s, time.Now(), out)
}

// page builds the page into `<work_root>/dashboard/index.html` by rename; no other file is made. A folder it cannot write is
// `dashboard: not built: <why>` with the door, exit 1.
func page(s local.Store, now time.Time, out io.Writer) error {
	err := place(s)
	var html []byte
	if err == nil {
		html, err = Build(s, now)
	}
	if err == nil {
		err = s.Write(folder+"/index.html", html)
	}
	if err != nil {
		return fmt.Errorf("dashboard: not built: %s; free the folder or set `work_root`", s.RedactText(local.Cause(err)))
	}
	where := filepath.Join(s.Work, folder, "index.html")
	if rel, relErr := filepath.Rel(s.Project, where); relErr == nil {
		where = rel
	}
	_, err = fmt.Fprintln(out, "dashboard: built", filepath.ToSlash(where))
	return err
}
