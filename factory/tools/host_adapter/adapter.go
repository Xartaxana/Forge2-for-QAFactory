// card: C4-5, C4-13, L-467LOQ (node NP)

// Package hostadapter reads the shipped host profiles: the session id, the transcripts and the command's form.
package hostadapter

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"unicode"

	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
)

// Usage is the command's form, read by cmd's table and every shape refusal.
const Usage = "host_adapter list | register --print [--profile <id>] [--name <name>] [--command <name>]"

// CheckArgs refuses a mistyped argument list with no store, stdin or file. It
// is the one parser of the shape: Run calls it first (t-10294PGG I2).
func CheckArgs(args []string) error {
	if len(args) == 0 {
		return usage("expected list or register")
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return usage(args[0] + " takes no arguments")
		}
	case "register":
		_, err := registerArgs(args[1:])
		return err
	default:
		if line := gone[args[0]]; line != "" {
			return line
		}
		return usage("unknown host_adapter command")
	}
	return nil
}

// usage is every shape refusal of CheckArgs: the problem, then the command's form.
func usage(problem string) error { return local.Usage(problem, Usage) }

// removed is the refusal of a verb an earlier release had: one line naming what to do now, a shape refusal (exit 2).
type removed string

func (r removed) Error() string { return string(r) }
func (removed) ExitCode() int   { return 2 }

var gone = map[string]removed{
	"probe": "no profile is stored any more, so nothing is tested; print the setup: factory host_adapter register --print --profile <id>",
	"grant": "the factory starts no agent, so there is nothing to grant; go on with your request",
}

// registerOpts is what `register --print` was asked for.
type registerOpts struct{ profile, name, command string }

// registerArgs is the one parser of `register`'s flags, for CheckArgs and register: each flag at most once, a name
// matching validID, an absent name = the chosen command's own (entry command spec N2).
func registerArgs(args []string) (o registerOpts, err error) {
	if len(args) == 0 || args[0] != "--print" {
		return o, usage("expected --print")
	}
	got, rest := local.Options(args[1:], map[string]bool{"profile": true, "name": true, "command": true}, false)
	for _, id := range got {
		if !validID.MatchString(id) {
			rest = args
		}
	}
	if rest != nil {
		return o, usage("expected [--profile <id>] [--name <name>] [--command <name>], each once, an id of lowercase letters, digits and -")
	}
	return registerOpts{got["profile"], got["name"], got["command"]}, nil
}

// notShipped is a profile id with no shipped file; it still reads as os.ErrNotExist.
type notShipped struct{ id string }

func (e notShipped) Error() string {
	return "profile " + e.id + " is not shipped; factory host_adapter list names the shipped ones"
}
func (notShipped) Is(target error) bool { return target == os.ErrNotExist }

// A bad file here is a bad release, an edited copy or a dev build (F4): the install checks the digest, no later command does.
func hostFile(id string) string { return "data/hosts/" + id + ".yaml" }

type profile struct {
	ID            string   `json:"id"`
	Origin        string   `json:"origin"`
	Names         []string `json:"names"`
	EntryPlace    string   `json:"entry_place"`
	SessionSource string   `json:"session_source"`
	SessionIDFrom string   `json:"session_id_from"`
	// Transcript is where the host keeps session transcripts and how a record reads (transcript.go); absent -> unknown.
	Transcript Transcript `json:"transcript"`
	// Command is how this host shows the factory's command; absent -> the index's command_default (axis 8).
	Command *pagescheck.CommandForm `json:"command"`
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func load(s local.Store, id string) (profile, error) {
	if !validID.MatchString(id) {
		return profile{}, errors.New("invalid profile id")
	}
	data, err := readHost(s.Package, id)
	if errors.Is(err, os.ErrNotExist) {
		return profile{}, notShipped{id}
	}
	if err != nil {
		// The error already names the file or the package folder; adding the name again doubles it (rereview5 F2a).
		return profile{}, local.PackageDefect(err.Error())
	}
	var p profile
	if err = local.DecodeJSON(data, &p); err != nil {
		return p, local.PackageDefect(hostFile(id) + ": not a profile")
	}
	return p, p.check(id)
}

// check is a decoded profile's shape, its first defect named with its file.
func (p *profile) check(id string) error {
	if p.ID != id || p.Origin != "shipped" || len(p.Names) == 0 || p.EntryPlace == "" || p.SessionSource != "provided" {
		return local.PackageDefect(hostFile(id) + ": missing or invalid required field")
	}
	if name, env := strings.CutPrefix(p.SessionIDFrom, "env:"); env && !sessionName.MatchString(name) {
		return local.PackageDefect(hostFile(id) + ": invalid session_id_from")
	}
	if p.Command != nil {
		if why := commandFormProblem(*p.Command, p.EntryPlace); why != "" {
			return local.PackageDefect(hostFile(id) + ": command " + why)
		}
	}
	return nil
}

// Slots of a command form, each filled one at a time, so a slot nothing names stays a refusal.
const (
	nameSlot, aboutSlot, workSlot, requestSlot = "%(name)s", "%(about)s", "<work>", "<request>"
)

// commandFormProblem is the first shape defect of a command form, "" when none: the place relative with no `..`,
// head lines one line holding only the two slots, a call holding `<request>` (entry command spec 1.5).
func commandFormProblem(f pagescheck.CommandForm, entryPlace string) string {
	oneLine := func(v string) bool { return !strings.ContainsAny(v, "\r\n") }
	place := strings.ReplaceAll(f.Place, workSlot, "w")
	if f.Place == "" || !oneLine(f.Place) || strings.ContainsAny(place, "\\:") || strings.HasPrefix(place, "/") || slices.Contains(strings.Split(place, "/"), "..") {
		return "place must be a relative slash path with no .."
	}
	// The entry place holds the entry line, the command place holds the command text: one file cannot be both (E10);
	// cleaned, so ./E.md is E.md (re-review A finding 5); case-folded, since e.md is E.md on a case-insensitive file
	// system (re-review A2 finding 2).
	if strings.EqualFold(path.Clean(f.Place), path.Clean(entryPlace)) {
		return "place must differ from the entry place"
	}
	for _, line := range f.Head {
		if pagescheck.HeldMark(line) != "" {
			return "head lines must hold no block mark"
		}
		if !oneLine(line) || strings.Contains(strings.ReplaceAll(strings.ReplaceAll(line, nameSlot, ""), aboutSlot, ""), "%(") {
			return "head lines must be one line holding no slot but " + nameSlot + " and " + aboutSlot
		}
	}
	if !oneLine(f.Call) || !strings.Contains(f.Call, requestSlot) {
		return "call must be one line holding " + requestSlot
	}
	return ""
}

// readHost reads a profile through the package root: a link or a directory is refused (E4).
func readHost(pkg, id string) (data []byte, err error) {
	root, err := os.OpenRoot(pkg)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	name := hostFile(id)
	data, found, err := local.RegularFile(root, name, 0)
	if err == nil && !found {
		err = fmt.Errorf("%s: %w", name, os.ErrNotExist)
	}
	return data, err
}

// hostProfileVar is the person's own choice of profile, for one harness run inside another.
const hostProfileVar = "FACTORY_HOST_PROFILE"

var (
	errBadSessionProfile = errors.New(hostProfileVar + " is not a profile id; set it to one that factory host_adapter list prints")
	errNoProfile         = errors.New("no profile fits this session")
	errTwoProfiles       = errors.New("set " + hostProfileVar + " to the one this session runs in")
)

// active is the profile this session runs under, with nothing stored: the one hostProfileVar names, else the one
// shipped profile whose own session variable is set and not empty in this process.
func active(s local.Store) (profile, error) {
	if id := os.Getenv(hostProfileVar); id != "" {
		if !validID.MatchString(id) {
			return profile{}, errBadSessionProfile
		}
		return load(s, id)
	}
	all, err := shipped(s)
	if err != nil {
		return profile{}, err
	}
	var fits []profile
	var ids []string
	for _, p := range all {
		if name, env := strings.CutPrefix(p.SessionIDFrom, "env:"); env && os.Getenv(name) != "" {
			fits, ids = append(fits, p), append(ids, p.ID)
		}
	}
	switch len(fits) {
	case 0:
		return profile{}, errNoProfile
	case 1:
		return fits[0], nil
	}
	return profile{}, fmt.Errorf("the profiles %s fit this session; %w", strings.Join(ids, ", "), errTwoProfiles)
}

// Session is the harness's session id, "" when no profile fits. A value that is no session id is refused only under
// hostProfileVar: a profile found by its variable was set by nobody's choice, so no command may stop on it.
func Session(s local.Store) (string, error) {
	p, err := active(s)
	if errors.Is(err, errNoProfile) || errors.Is(err, errTwoProfiles) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	name, env := strings.CutPrefix(p.SessionIDFrom, "env:")
	if !env {
		return "", nil
	}
	value := os.Getenv(name)
	if len(value) > maxSessionID || strings.IndexFunc(value, unicode.IsControl) >= 0 || strings.HasPrefix(value, "printed:") || value == "unknown" {
		err = fmt.Errorf("the host's %s value is not a session id; run from the host session, or unset %s", name, hostProfileVar)
	} else {
		err = s.Check(value) // a person's own secret pattern may match a session id
	}
	if err == nil {
		return value, nil
	}
	if os.Getenv(hostProfileVar) == "" {
		return "", nil
	}
	return "", err
}

const maxSessionID = 256

var sessionName = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,127}$`)

func output(out io.Writer, text string) error { _, err := io.WriteString(out, text); return err }

func collectIDs(dir string, ids map[string]bool) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		// ReadDir's error already holds the absolute folder; the refusal keeps the relative name once (W1 of rereview6).
		return local.PackageDefect("data/hosts: cannot be listed (" + local.Cause(err) + ")")
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".yaml")
		if validID.MatchString(id) {
			ids[id] = true
		}
	}
	return nil
}

// shipped is every shipped profile, sorted by id.
func shipped(s local.Store) ([]profile, error) {
	ids := map[string]bool{}
	if err := collectIDs(filepath.Join(s.Package, "data", "hosts"), ids); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(ids))
	for id := range ids {
		names = append(names, id)
	}
	sort.Strings(names)
	var all []profile
	for _, id := range names {
		p, err := load(s, id)
		if err != nil {
			return nil, err
		}
		all = append(all, p)
	}
	return all, nil
}

func list(s local.Store, out io.Writer) error {
	all, err := shipped(s)
	if err != nil {
		return err
	}
	for _, p := range all {
		line := fmt.Sprintf("%s (%s): %s\n", p.ID, p.Origin, strings.Join(p.Names, ", "))
		if err = s.Check(line); err != nil {
			return err
		}
		if err = output(out, line); err != nil {
			return err
		}
	}
	return nil
}

func register(s local.Store, args []string, out io.Writer) error {
	o, err := registerArgs(args)
	if err != nil {
		return err
	}
	var found profile
	if o.profile != "" {
		found, err = load(s, o.profile)
	} else {
		found, err = active(s)
	}
	// No profile fits: a harness no row describes gets the default form (START.md, step 1).
	p, why := profile{EntryPlace: "the instructions file your harness reads at its start"}, "no profile fits this session; if factory host_adapter list names your harness, print this again with --profile <id>"
	if !errors.Is(err, errNoProfile) {
		if err != nil {
			return err
		}
		p, why = found, "this host has no measured command form"
	}
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return local.PackageDefect(err.Error())
	}
	command, err := chosenCommand(index.Common, o)
	if err != nil {
		return err
	}
	// (b1) of t-10294PGG: Verify already refuses a package outside the project (state.go), same act.
	rel, in, err := paths.Rel(s.Project, s.Package)
	if err != nil || !in {
		return errors.New("the package is outside the project; run the installed factory copy")
	}
	text, err := commandBlock(s, index.Common.CommandDefault, p, command, rel)
	if err != nil {
		return err
	}
	entry := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(command.Entry, "<package>", rel), "<call>", text.call), "<command place>", text.place)
	if err = s.Check(entry); err != nil {
		return err
	}
	line := fmt.Sprintf("entry place: %s\n%s\n", p.EntryPlace, entry)
	form := "host row"
	if p.Command == nil {
		form = "default: " + why + "; the text goes to " + text.place + " and the call is plain words"
	}
	line += "command place: " + text.place + "\ncommand call: " + text.call + "\ncommand form: " + form + "\n>>> command file\n" + text.block + "<<< command file\n"
	if err = s.Check(line); err != nil {
		return err
	}
	return output(out, line)
}

// chosenCommand is the command --command names, the first one without it, under the name --name gives.
func chosenCommand(c pagescheck.Common, o registerOpts) (pagescheck.Command, error) {
	command, found := c.Command(o.command)
	if !found {
		return command, fmt.Errorf("no command %s in this package; it has: %s", o.command, strings.Join(c.CommandNames(), ", "))
	}
	if command.Entry == "" {
		return command, local.PackageDefect("data/craft-pages.yaml: no entry line")
	}
	if o.name != "" {
		command.Name = o.name
	}
	return command, nil
}

type commandPrint struct{ place, call, block string }

// commandBlock fills the host's command form (or the index's default) and the command text: head lines, place and
// call one slot at a time, no form name known here; the text's slots are the project's
// own paths through paths.Rel and paths.WorkRel, the one resolver (entry command spec N2, R1).
func commandBlock(s local.Store, fallback pagescheck.CommandForm, p profile, command pagescheck.Command, pkgRel string) (commandPrint, error) {
	// A refusal of the form names the file the form came from, so the owner edits that file (re-review A2 finding 1:
	// a host's head was refused as craft-pages.yaml's command_default).
	form, carrier := fallback, "data/craft-pages.yaml: command_default "
	if p.Command != nil {
		form, carrier = *p.Command, hostFile(p.ID)+": command "
	}
	if !validID.MatchString(command.Name) || len(command.Text) == 0 {
		return commandPrint{}, local.PackageDefect("data/craft-pages.yaml: no command name or text")
	}
	if why := commandFormProblem(form, p.EntryPlace); why != "" {
		return commandPrint{}, local.PackageDefect(carrier + why)
	}
	work, err := paths.WorkRel(s.Project, s.Work, "")
	if err != nil {
		return commandPrint{}, err
	}
	request, err := paths.WorkRel(s.Project, s.Work, "request.md")
	if err != nil {
		return commandPrint{}, err
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	factory := path.Join(pkgRel, "bin", runtime.GOOS+"-"+runtime.GOARCH, "factory"+suffix)
	fill := func(v string) string {
		v = strings.ReplaceAll(v, workSlot, work)
		v = strings.ReplaceAll(v, nameSlot, command.Name)
		return strings.ReplaceAll(v, aboutSlot, command.About)
	}
	var block strings.Builder
	for _, line := range form.Head {
		// a slot can fill a mark the unfilled line does not hold: (light-factory %(about)s) (re-review A finding 5)
		line = fill(line)
		if pagescheck.HeldMark(line) != "" {
			return commandPrint{}, local.PackageDefect(carrier + "head lines must hold no block mark")
		}
		block.WriteString(line + "\n")
	}
	for _, line := range command.Text {
		line = strings.ReplaceAll(line, workSlot, work)
		line = strings.ReplaceAll(line, "<package>", pkgRel)
		line = strings.ReplaceAll(line, "<factory>", factory)
		line = strings.ReplaceAll(line, "<request file>", request)
		block.WriteString(strings.ReplaceAll(line, "<reply file>", paths.ReplyFile) + "\n")
	}
	block.WriteString("(light-factory command)\n")
	call := fill(form.Call)
	if !command.Request {
		call = strings.TrimRight(strings.ReplaceAll(call, requestSlot, ""), ": ")
	}
	return commandPrint{place: fill(form.Place), call: call, block: block.String()}, nil
}

// Run handles the profile commands without launching project code.
func Run(s local.Store, args []string, out io.Writer) error {
	if err := CheckArgs(args); err != nil {
		return err
	}
	// The inner errors are fixed lines that hold no profile text, so each keeps its own door.
	if args[0] == "list" {
		return list(s, out)
	}
	return register(s, args[1:], out) // CheckArgs has refused every other word
}
