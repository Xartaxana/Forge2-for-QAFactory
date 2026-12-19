// card: t-10656LOQ (node N4 PAGE of the dashboard free cut, C4-6)

package dashboard

import (
	"fmt"
	"io"
	"path/filepath"
	"time"

	"factory/tools/local"
)

// Usage is the one form of the verb table: N3b, N5 and N6 add their rows here.
const Usage = "dashboard page"

// CheckArgs is the parser of the arguments, run before any project opens.
func CheckArgs(args []string) error {
	if len(args) == 1 && args[0] == "page" {
		return nil
	}
	return local.Usage("expected the verb page", Usage)
}

// Run is the verb table. A person's command: main.go wraps it by operatorProject (no launch, no `InLaunch()` refusal of the
// detached end build that inherits FACTORY_STORY, draft-b R2).
func Run(s local.Store, args []string, out io.Writer) error {
	return page(s, time.Now(), out)
}

// page builds the page into `<work_root>/dashboard/index.html` by rename; no other file is made. A folder it cannot write is
// `dashboard: not built: <why>` with the door, exit 1.
func page(s local.Store, now time.Time, out io.Writer) error {
	c, err := loadConfig(s.Package)
	if err == nil {
		err = place(s, c)
	}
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
