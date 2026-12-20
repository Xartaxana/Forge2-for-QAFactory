// card: L-430PKP (task t-10703LOQ, node N6 END BUILD of the dashboard free cut, C4-9 m22, Q8 (a))

package dashboard

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"factory/tools/local"
)

// Start is the one start of the detached end build. It starts nothing until the executable's main wires StartEnd
// (cmd/factory/main.go): a test binary of any package that records a path end would otherwise start a copy of itself
// with these arguments, which runs its own tests or harness stub detached (CI run 50657912610, go-race).
var Start = noStart

func noStart(local.Store) error { return nil }

// EndBuild is called after a path end was recorded. In a launch env it does nothing: the launch env is LaunchField, never
// InLaunch(), whose FACTORY_STORY reading would skip a session that names its ticket and the runner that inherits it (draft-b R2).
// It prints nothing and returns nothing the caller waits on; a start error is written to build-error.txt, never to the caller.
func EndBuild(s local.Store) {
	if local.LaunchField() != "" {
		return
	}
	if err := Start(s); err != nil {
		if writeBuildError(s, "the end build could not be started: "+local.Cause(err)) != nil {
			return // the folder cannot be written: nothing is left to say it on, and the caller is never told
		}
	}
}

// executable is this executable's path; a test points it at a script, as a test binary started with these arguments would run its tests.
var executable = os.Executable

// StartEnd is the start idiom of free.go::spawn: this executable's `dashboard page --end`, cwd the project root, output to
// <work_root>/dashboard/build.log, released at once so the caller never waits.
func StartEnd(s local.Store) (err error) {
	exe, err := executable()
	if err != nil {
		return err
	}
	if err = place(s); err != nil {
		return err
	}
	log, err := OpenLog(filepath.Join(s.Work, folder), "build.log")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	cmd := exec.Command(exe, "dashboard", "page", "--end")
	cmd.Dir, cmd.Stdout, cmd.Stderr = s.Project, log, log
	if err = cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// OpenLog opens the child's log through os.Root and refuses a link or any irregular file in place of it: a path-opened append
// would follow a link out of the work root (review t-10704LOQ F4).
func OpenLog(dir, name string) (f *os.File, err error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	if fi, lerr := r.Lstat(name); lerr == nil && !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	return r.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
}

// writeBuildError keeps the previous page and names why this build gave none.
func writeBuildError(s local.Store, why string) error {
	if err := place(s); err != nil {
		return err
	}
	return s.Write(folder+"/build-error.txt", []byte(fmt.Sprintf("dashboard: end build failed: %s; the previous page is kept\n", s.RedactText(why))))
}
