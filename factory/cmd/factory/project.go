// card: C3-2, C4-14, A45
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"factory/tools/free"
	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/record"
	"factory/tools/rows"
	secretrows "factory/tools/secret_rows"
)

var errLaunched = errors.New("run this command from your terminal outside a factory launch")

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
	if local.InLaunch() {
		return report(errLaunched, nil)
	}
	return report(install.Run(root, versionLine(), args, out), installRedactor(root))
}

// installRedactor is the install report's redactor: the report may echo a stored key (CheckWork's refusal), so it runs the
// package table, then the table on the zero-width-free form (N6e, N1e). With no table to read it fails closed: the message is
// withheld and the load error named, never printed whole (re-review t-10632LOQ R1).
func installRedactor(root string) func(string) string {
	abs, err := filepath.Abs(root)
	var load func(string) string
	if err == nil {
		load, err = secretrows.Load(abs)
	}
	if err != nil {
		return func(string) string { return "install refused; reason withheld: " + err.Error() }
	}
	return func(m string) string { return local.Store{Redact: load}.RedactJoined(load(m)) }
}

// The operator supplies both references in a clean session outside the project.
// A local receipt alone cannot establish trust or prove host protection.
func approvedStore(pkg string) (local.Store, error) { return openStore(pkg, false) }

// openStore is the one opener of the approved store; `launched` skips only the launch-field refusal, for the one command a
// launched stage may run (launchedFree), and nothing else: every other check stands.
func openStore(pkg string, launched bool) (local.Store, error) {
	var s local.Store
	if key := local.LaunchField(); key != "" && !launched {
		return s, fmt.Errorf("%s is present: use the assignment from the launch", key)
	}
	root, err := paths.Find(".")
	if err != nil {
		return s, err
	}
	approved := os.Getenv("FACTORY_SAFE_COPY")
	// AR-4: the one path comparison; an error from it refuses, never reads as outside.
	rel, in, relErr := paths.Rel(root.Project, approved)
	if !filepath.IsAbs(approved) || relErr != nil || !in || rel != "." {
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
	if err != nil {
		return s, err
	}
	return s, projectPatterns(&s)
}

// projectPatterns adds the project's answered secret_patterns to the redactor (L-450PGG). The knowledge is read with the shipped
// redactor already set; one that cannot be read keeps the shipped table (prepare's rule), a pattern that does not compile refuses.
func projectPatterns(s *local.Store) error {
	patterns, err := knowledge.SecretPatterns(*s)
	if err != nil || len(patterns) == 0 {
		return nil
	}
	redact, err := secretrows.LoadWithPatterns(s.Package, patterns)
	if err != nil {
		// openStore also opens the knowledge command, so the refusal blocks the very command that edits a row: the door is the file.
		return fmt.Errorf("%w (this blocks every command, knowledge included: move knowledge.yaml aside to start it empty, then record the corrected pattern with factory knowledge set secret_patterns.<name> --value <RE2 pattern> --source answer:<request>/<n>)", err)
	}
	s.Redact = redact
	return nil
}

// A project knowledge file that cannot be read stops no journal command: the
// prefix is only context, and the knowledge command still refuses with its door.
func prepare(s *local.Store, records bool, warn io.Writer) error {
	// Checked names the probe door itself: one door, said once.
	if err := hostadapter.Checked(*s); err != nil {
		return err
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
	s.TicketDetails = record.TicketDetails
	if unread == nil {
		s.Prefix, unread = knowledge.Prefix(*s)
	}
	if unread != nil {
		// F-e: a broken project file leaves the package row's default; a failing default leaves "" and
		// the journal refuses an assigned start naming --story.
		var defErr error
		if s.Prefix, defErr = knowledge.DefaultPrefix(*s); defErr != nil {
			s.Prefix = ""
			unread = errors.Join(unread, defErr)
		}
		if _, err = fmt.Fprint(warn, free.Unavailable(s.Redact(unread.Error()))); err != nil {
			fmt.Fprintln(os.Stderr, "Cannot report knowledge state:", err)
		}
	}
	return nil
}

type action func(local.Store, []string, io.Writer) error

func project(fn action, records bool) func(string, []string, io.Writer) int {
	return storeAction(fn, records, false)
}

// storeAction is the one body of a command over the approved store; `launched` is the store opener's skip of the launch-field refusal.
func storeAction(fn action, records, launched bool) func(string, []string, io.Writer) int {
	return func(root string, args []string, out io.Writer) int {
		s, err := openStore(root, launched)
		if err == nil {
			err = prepare(&s, records, stderr)
		}
		if err == nil {
			err = fn(s, args, out)
		}
		return report(err, s.Redact)
	}
}

// launchedFree is `project` for `free`, with the one door through the launch boundary (QC9, ruling 10): a launched stage reaches
// the subcommand `ask` and no other; free.Ask itself holds it to its own stage. Every other free command keeps the launch refusal.
func launchedFree(fn action) func(string, []string, io.Writer) int {
	return func(root string, args []string, out io.Writer) int {
		return storeAction(fn, true, len(args) > 0 && args[0] == "ask")(root, args, out)
	}
}

// New local write/inspection commands are operator-only. An empty launch field is still present.
// A nonblank FACTORY_STORY is a free ticket, not a launch (F-f); an empty one is a marker.
func operatorProject(fn action) func(string, []string, io.Writer) int {
	return func(root string, args []string, out io.Writer) int {
		if ticket, set := local.FreeTicket(); local.LaunchField() != "" || set && ticket == "" {
			return report(errLaunched, nil)
		}
		return project(fn, false)(root, args, out)
	}
}

func adapter(root string, args []string, out io.Writer) int {
	if local.InLaunch() {
		return report(errLaunched, nil)
	}
	s, err := approvedStore(root)
	if err == nil {
		err = hostadapter.Run(s, args, out)
	}
	return report(err, s.Redact)
}

// host_adapter cannot call the rows package (rows imports it), so the grant's two table reads are set here, each on the
// rows package's one reader of its table (L-478LOQ); an unset one is a package defect in host_adapter.
func init() {
	hostadapter.FreeTools, hostadapter.GrantText = freeToolWords, grantText
}

// freeToolWords is the tool words of the launches.yaml rows of the free stages, in the order they first appear.
func freeToolWords(pkg string) (tools []string, err error) {
	root, err := os.OpenRoot(pkg)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	stages, err := rows.FreeStages(root)
	if err != nil {
		return nil, local.PackageDefect(err.Error())
	}
	launches, err := rows.ReadLaunches(pkg)
	if err != nil {
		return nil, local.PackageDefect(err.Error())
	}
	for _, l := range launches {
		if !slices.ContainsFunc(stages, func(f rows.FreeStage) bool { return f.ID == l.Stage }) {
			continue
		}
		for _, t := range l.Tools {
			if !slices.Contains(tools, t) {
				tools = append(tools, t)
			}
		}
	}
	return tools, nil
}

// grantText is the text of the part_grant row.
func grantText(pkg string) (string, error) {
	items, err := rows.ReadAssignments(pkg)
	if err != nil {
		return "", local.PackageDefect(err.Error())
	}
	row, found := rows.FindAssignment(items, "part_grant", "")
	if !found {
		return "", local.PackageDefect("data/assignments.yaml: no part_grant row")
	}
	return row.Text, nil
}
