// card: C3-2, C4-14, A45
package main

import (
	"errors"
	"fmt"
	"io"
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

var errLaunched = errors.New("run this command from your terminal outside a factory launch")

func report(out io.Writer, err error, redact func(string) string) int {
	if err == nil {
		return 0
	}
	message := err.Error()
	if redact != nil {
		message = redact(message)
	}
	if _, writeErr := fmt.Fprintln(out, message); writeErr != nil {
		fmt.Fprintln(os.Stderr, "Cannot report command error:", writeErr)
	}
	var usageError interface{ ExitCode() int }
	if errors.As(err, &usageError) {
		return usageError.ExitCode()
	}
	return 1
}

func installPackage(root string, args []string, out io.Writer) int {
	if local.InLaunch() {
		return report(out, errLaunched, nil)
	}
	return report(out, install.Run(root, versionLine(), args, out), nil)
}

// The operator supplies both references in a clean session outside the project.
// A local receipt alone cannot establish trust or prove host protection.
func approvedStore(pkg string) (local.Store, error) {
	var s local.Store
	if key := local.LaunchField(); key != "" {
		return s, fmt.Errorf("%s is present: use the assignment from the launch", key)
	}
	root, err := paths.Find(".")
	if err != nil {
		return s, err
	}
	approved := os.Getenv("FACTORY_SAFE_COPY")
	if !filepath.IsAbs(approved) || filepath.Clean(approved) != root.Project {
		return s, errors.New("host protection UNPROVEN: in a clean session set FACTORY_SAFE_COPY to the physical path of an approved sanitized copy only")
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
	s.ApprovedDigest = strings.ToLower(os.Getenv("FACTORY_TRUST_SHA256"))
	if err = install.Verify(s.Package, s.Work, s.ApprovedDigest); err != nil {
		return s, err
	}
	s.Redact, err = secretrows.Load(s.Package)
	return s, err
}

// A project knowledge file that cannot be read stops no journal command: the
// prefix is only context, and the knowledge command still refuses with its door.
func prepare(s *local.Store, records bool, warn io.Writer) error {
	if err := hostadapter.Checked(*s); err != nil {
		return fmt.Errorf("run factory host_adapter probe --profile <id> on the approved copy: %w", err)
	}
	unread := install.CheckWork(s.Work)
	if unread != nil && !records {
		return unread
	}
	if !records {
		return nil
	}
	session, err := hostadapter.Session(*s)
	if err != nil {
		return err
	}
	s.Session = session
	if unread == nil {
		s.Prefix, unread = knowledge.Prefix(*s)
	}
	if unread != nil {
		s.Prefix = ""
		if _, err = fmt.Fprintln(warn, "project knowledge: unavailable --", s.Redact(unread.Error())); err != nil {
			fmt.Fprintln(os.Stderr, "Cannot report knowledge state:", err)
		}
	}
	return nil
}

type action func(local.Store, []string, io.Writer) error

func project(fn action, records bool) func(string, []string, io.Writer) int {
	return func(root string, args []string, out io.Writer) int {
		s, err := approvedStore(root)
		if err == nil {
			err = prepare(&s, records, stderr)
		}
		if err == nil {
			err = fn(s, args, out)
		}
		return report(out, err, s.Redact)
	}
}

func adapter(root string, args []string, out io.Writer) int {
	if local.InLaunch() {
		return report(out, errLaunched, nil)
	}
	s, err := approvedStore(root)
	if err == nil {
		err = hostadapter.Run(s, args, out)
	}
	return report(out, err, s.Redact)
}
