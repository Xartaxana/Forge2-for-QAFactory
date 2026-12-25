// card: C3-2, C4-14, A45
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"factory/tools/free"
	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	secretrows "factory/tools/secret_rows"
	"factory/tools/stop"
)

// report writes the refusal to stderr and returns the exit code: 2 for a shape
// refusal (ExitCode), 1 otherwise. A failed write keeps the code.
func report(err error, redact func(string) string) int {
	if err == nil {
		return 0
	}
	message := err.Error()
	if redact != nil {
		message = redact(message)
	}
	if _, writeErr := fmt.Fprintln(stderr, message); writeErr != nil {
		fmt.Fprintln(os.Stderr, "Cannot report command error:", writeErr)
	}
	var usageError interface{ ExitCode() int }
	if errors.As(err, &usageError) {
		return usageError.ExitCode()
	}
	return 1
}

func installPackage(root string, args []string, out io.Writer) int {
	// the look is at the folder the install goes to: it is usually run from the release folder, not from the project
	if to := install.Target(args); to != "" {
		if line, stands := stop.Standing(filepath.Join(to, paths.Marker)); stands {
			report(errors.New(line), nil) // said, not refused: a broken factory is repaired without lifting the stop
		}
	}
	return report(install.Run(root, versionLine(), args, out), nil) // an install reads no stored text, so its refusal holds none
}

// stopFactory has no redactor: the package that holds the secret table may be broken.
func stopFactory(_ string, args []string, out io.Writer) int {
	return report(stop.Run(args, out), nil)
}

// openStore is the one opener of the approved store.
// The package identity is the digest the install checked, read from the install receipt; openStore hashes nothing; only a
// start compares the files, in `project`.
func openStore(pkg string) (local.Store, error) {
	var s local.Store
	root, err := paths.Find(".")
	if err != nil {
		return s, err
	}
	s.Project, s.Work, s.Version = root.Project, root.Work, versionLine()
	s.WorkInfo, err = os.Lstat(s.Work)
	if err != nil {
		return s, err
	}
	s.Package, err = filepath.Abs(pkg)
	if err != nil {
		return s, err
	}
	if s.ApprovedDigest, err = install.Approved(s.Package, s.Work); err != nil {
		return s, err
	}
	s.Redact, err = secretrows.Load(s.Package)
	if err != nil {
		return s, err
	}
	return s, knowledge.JoinSecretPatterns(&s)
}

// prepare: a project knowledge file that cannot be read stops no command, but the person's own secret patterns are in it
// (JoinSecretPatterns then keeps the shipped ones alone), so every command but host_adapter says so.
func prepare(s *local.Store, records bool, warn io.Writer) error {
	if _, err := knowledge.SecretPatterns(*s); err != nil {
		if _, err = fmt.Fprint(warn, free.Unavailable(s.Redact(err.Error())+"; until your own secret patterns are recorded again only the shipped ones are masked, not your own")); err != nil {
			return err
		}
	}
	if !records {
		return nil
	}
	session, err := hostadapter.Session(*s)
	if err != nil {
		return err
	}
	s.Session = session
	return nil
}

type action func(local.Store, []string, io.Writer) error

func project(fn action, records bool) func(string, []string, io.Writer) int {
	return func(root string, args []string, out io.Writer) int {
		s, err := openStore(root)
		if s.ApprovedDigest != "" && startsRequest(args) {
			if changed := install.Unchanged(s.Package, s.ApprovedDigest); changed != nil {
				return report(changed, nil) // no redactor: its table is one of the files that may have changed
			}
		}
		if err == nil {
			err = prepare(&s, records, stderr)
		}
		if err == nil {
			err = fn(s, args, out)
		}
		return report(err, s.Redact)
	}
}

// startsRequest needs the first word alone: the command's own parser has accepted the arguments already (main.go::run), and
// `free` is the only store command with the verb `start`.
func startsRequest(args []string) bool {
	return len(args) > 0 && args[0] == "start"
}

func adapter(root string, args []string, out io.Writer) int {
	s, err := openStore(root)
	if err == nil {
		err = hostadapter.Run(s, args, out)
	}
	return report(err, s.Redact)
}
