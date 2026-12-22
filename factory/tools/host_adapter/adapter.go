// card: C4-5, C4-13, L-467LOQ (node NP)

// Package hostadapter manages host profiles and conservative probe receipts.
package hostadapter

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	"time"
	"unicode"

	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
)

// Usage is the command's form, read by cmd's table and every shape refusal.
const Usage = "host_adapter list | probe [--profile <id>] | register --print [--profile <id>] [--name <name>] | grant --answer grant|none [--tool-config <path>] [--replace]"

// CheckArgs refuses a mistyped argument list with no store, stdin or file. It
// is the one parser of the shape: Run calls it first (t-10294PGG I2). The
// no-profile form of probe and register reads the receipt, which stays in Run.
func CheckArgs(args []string) error {
	if len(args) == 0 {
		return usage("expected list, probe, register or grant")
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return usage(args[0] + " takes no arguments")
		}
	case "probe":
		return checkProfile(args[1:])
	case "grant":
		return checkGrant(args)
	case "register":
		return checkRegister(args)
	default:
		return usage("unknown host_adapter command")
	}
	return nil
}

// usage is every shape refusal of CheckArgs: the problem, then the command's form.
func usage(problem string) error { return local.Usage(problem, Usage) }

// checkGrant: offered tokens only, a free word never passes (P13); a tool config goes with `grant` alone.
func checkGrant(args []string) error {
	_, err := grantArgs(args)
	return err
}

// grantOpts is a checked `grant` command line.
type grantOpts struct {
	answer, toolConfig string
	replace            bool
}

// grantArgs is the one parser of `grant --answer <grant|none> [--tool-config <path>] [--replace]`, for checkGrant and
// grantCmd: no positional reads; `--tool-config` with `grant` only; `--replace` last only (F11 A, entry command spec N7).
func grantArgs(args []string) (o grantOpts, err error) {
	if len(args) < 3 || args[1] != "--answer" || args[2] != "grant" && args[2] != "none" {
		return o, usage("--answer takes grant or none")
	}
	o.answer = args[2]
	rest := args[3:]
	if len(rest) >= 2 && rest[0] == "--tool-config" && rest[1] != "" && o.answer == "grant" {
		o.toolConfig, rest = rest[1], rest[2:]
	}
	if len(rest) == 1 && rest[0] == "--replace" {
		o.replace, rest = true, nil
	}
	if len(rest) != 0 {
		return o, usage("expected --answer grant|none [--tool-config <path>] [--replace] (a tool config goes with grant; --replace last)")
	}
	return o, nil
}

func checkRegister(args []string) error {
	_, err := registerArgs(args[1:])
	return err
}

// registerOpts is what `register --print` was asked for.
type registerOpts struct{ profile, name string }

// registerArgs is the one parser of `register`'s flags, for CheckArgs and register: each flag at most once, a name
// matching validID, an absent name = the command_name of the index (entry command spec N2).
func registerArgs(args []string) (o registerOpts, err error) {
	if len(args) == 0 || args[0] != "--print" {
		return o, usage("expected --print")
	}
	for rest := args[1:]; len(rest) > 0; rest = rest[2:] {
		if len(rest) < 2 {
			return o, usage("expected --profile <id> [--name <name>]")
		}
		switch {
		case rest[0] == "--profile" && o.profile == "" && checkProfile(rest[:2]) == nil:
			o.profile = rest[1]
		case rest[0] == "--name" && o.name == "" && validID.MatchString(rest[1]):
			o.name = rest[1]
		default:
			return o, usage("expected --profile <id> [--name <name>], each once, an id of lowercase letters, digits and -")
		}
	}
	return o, nil
}

func checkProfile(args []string) error {
	if len(args) == 0 || len(args) == 2 && args[0] == "--profile" && validID.MatchString(args[1]) {
		return nil
	}
	return usage("expected --profile <id>")
}

// notShipped is a profile id with no shipped file; it still reads as os.ErrNotExist.
type notShipped struct{ id string }

func (e notShipped) Error() string {
	return "profile " + e.id + " is not shipped; factory host_adapter list names the shipped ones"
}
func (notShipped) Is(target error) bool { return target == os.ErrNotExist }

// The shipped data is digest-pinned: a bad file here is a bad release or a dev build (F4).
func hostFile(id string) string { return "data/hosts/" + id + ".yaml" }

type profile struct {
	ID            string   `json:"id"`
	Origin        string   `json:"origin"`
	Names         []string `json:"names"`
	EntryPlace    string   `json:"entry_place"`
	SessionSource string   `json:"session_source"`
	SessionIDFrom string   `json:"session_id_from"`
	Launch        Launch   `json:"launch"`
	Subagents     string   `json:"subagents"`
	// Transcript is where the host keeps session transcripts and how a record reads (transcript.go); absent -> unknown.
	Transcript Transcript `json:"transcript"`
	// Command is how this host shows the factory's command; absent -> the index's command_default (axis 8).
	Command *pagescheck.CommandForm `json:"command"`
}

// receipt holds what checkedReceipt and selected read; probe writes nothing else.
type receipt struct {
	PackageDigest string `json:"package_digest"`
	Profile       string `json:"profile"`
	SHA256        string `json:"sha256"`
	// Launch is the test launch's outcome on this machine.
	Launch *launchReceipt `json:"launch,omitempty"`
}

type launchReceipt struct {
	State          string `json:"state"` // confirmed | UNPROVEN
	Why            string `json:"why"`
	HarnessVersion string `json:"harness_version"`
	// Tokens are the test launch's counts by kind (plus the `usage_scope_launch` marker, which is no kind), absent when the result line gave none; the receipt holds no money (NM, W-658LOQ
	// option b). An old receipt's `cost` or `marker` key is refused by DecodeJSON with the probe door (D-87IMT, F10).
	Tokens  map[string]int64 `json:"tokens,omitempty"`
	Session string           `json:"session"`
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func load(s local.Store, id string) (profile, string, error) {
	if !validID.MatchString(id) {
		return profile{}, "", errors.New("invalid profile id")
	}
	data, err := readHost(s.Package, id)
	if errors.Is(err, os.ErrNotExist) {
		return profile{}, "", notShipped{id}
	}
	if err != nil {
		// The error already names the file or the package folder; adding the name again doubles it (rereview5 F2a).
		return profile{}, "", local.PackageDefect(err.Error())
	}
	var p profile
	if err = local.DecodeJSON(data, &p); err != nil {
		// A launch written as a string (the old form) is named, so the fix is one field (E6).
		var bad *json.UnmarshalTypeError
		if errors.As(err, &bad) && strings.HasPrefix(bad.Field, "launch") {
			return p, "", local.PackageDefect(hostFile(id) + ": launch must be an object")
		}
		return p, "", local.PackageDefect(hostFile(id) + ": not a profile")
	}
	if err = p.check(id); err != nil {
		return p, "", err
	}
	sum := sha256.Sum256(data)
	return p, hex.EncodeToString(sum[:]), nil
}

// check is a decoded profile's shape, its first defect named with its file; an absent subagents word
// becomes the default `unknown` (AR-1): a host that says nothing has not confirmed it.
func (p *profile) check(id string) error {
	if p.ID != id || p.Origin != "shipped" || len(p.Names) == 0 || p.EntryPlace == "" || p.SessionSource != "provided" {
		return local.PackageDefect(hostFile(id) + ": missing or invalid required field")
	}
	if err := p.Launch.valid(); err != nil {
		return local.PackageDefect(hostFile(id) + ": " + err.Error())
	}
	if p.Command != nil {
		if why := commandFormProblem(*p.Command, p.EntryPlace); why != "" {
			return local.PackageDefect(hostFile(id) + ": command " + why)
		}
	}
	if p.Subagents == "" {
		p.Subagents = "unknown"
	} else if !slices.Contains(subagentWords, p.Subagents) {
		return local.PackageDefect(hostFile(id) + ": subagents must be one of yes|no|unknown")
	}
	return nil
}

// Slots of a command form, each filled by expand one at a time (launch.go), so a slot nothing names stays a refusal.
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

// readHost reads a profile through the package root: a link or a directory is refused (E4),
// and the bytes are returned because the caller hashes them.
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

var errNoReceipt = errors.New("no probe receipt")
var errBadReceipt = errors.New("invalid probe receipt")

// withProbeDoor is the one door of a receipt refusal: the command that makes a
// receipt. move, when not empty, is what the person does first (t-10294PGG I5, F6).
func withProbeDoor(err error, move string) error {
	door := "run factory host_adapter probe --profile <id>"
	if move != "" {
		door = move + " and " + door
	}
	return fmt.Errorf("%w; %s", err, door)
}

// unreadableReceipt: host-probe.json exists but cannot be read.
func unreadableReceipt(cause error) error {
	return withProbeDoor(fmt.Errorf("host-probe.json in the work root cannot be read (%w)", cause), "move it out of the work root")
}

func selected(s local.Store) (string, error) {
	data, err := s.Read("host-probe.json")
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", unreadableReceipt(err)
	}
	var r receipt
	if err = local.DecodeJSON(data, &r); err != nil || !validID.MatchString(r.Profile) {
		return "", withProbeDoor(errBadReceipt, "")
	}
	return r.Profile, nil
}

// errBadSessionProfile is the one refusal of an invalid FACTORY_HOST_PROFILE, returned by
// envProfile, so Session and Confirmed name it: no probe door works for it (F3 of t-10299PGG).
var errBadSessionProfile = errors.New("FACTORY_HOST_PROFILE is not a profile id; set it to one that factory host_adapter list prints")

// receiptProfile is load for a receipt's profile: a profile this release lacks has a
// door too, the probe that makes a receipt for a shipped one (F4 of t-10299PGG).
func receiptProfile(s local.Store, id string) (string, error) {
	_, hash, err := load(s, id)
	var gone notShipped
	if errors.As(err, &gone) {
		return "", withProbeDoor(err, "")
	}
	return hash, err
}

// envProfile is the one read of FACTORY_HOST_PROFILE, for Session and sameHost: empty
// selects none, an invalid id is refused (G4 of t-10300PGG).
func envProfile() (string, error) {
	id := os.Getenv("FACTORY_HOST_PROFILE")
	if id != "" && !validID.MatchString(id) {
		return "", errBadSessionProfile
	}
	return id, nil
}

// Session uses only the profile selected by the trusted caller's environment.
func Session(s local.Store) (string, error) {
	id, err := envProfile()
	if err != nil || id == "" {
		return "", err
	}
	return SessionForProfile(s, id)
}

// SessionForProfile accepts an independently authenticated profile selection.
// Only a shipped description may choose the single session variable it names.
func SessionForProfile(s local.Store, id string) (string, error) {
	p, _, err := load(s, id)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(p.SessionIDFrom, "env:") {
		return "", nil
	}
	name := strings.TrimPrefix(p.SessionIDFrom, "env:")
	if !sessionName.MatchString(name) {
		return "", local.PackageDefect(hostFile(id) + ": invalid session_id_from")
	}
	value := os.Getenv(name)
	if len(value) > maxSessionID || strings.IndexFunc(value, unicode.IsControl) >= 0 || strings.HasPrefix(value, "printed:") || value == "unknown" {
		return "", fmt.Errorf("the host's %s value is not a session id; run from the host session, or unset FACTORY_HOST_PROFILE", name)
	}
	if err := s.Check(value); err != nil {
		return "", err
	}
	return value, nil
}

const maxSessionID = 256

var sessionName = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,63}_(SESSION_ID|THREAD_ID)$`)

func writeJSON(s local.Store, name string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	if err = s.Check(string(data)); err != nil {
		return err
	}
	return s.Write(name, append(data, '\n'))
}

// sameHost refuses a receipt for another profile than the one the environment selects.
func sameHost(profile string) error {
	id, err := envProfile()
	if err != nil || id == "" || id == profile {
		return err
	}
	return withProbeDoor(errors.New("probe profile differs from the selected host"), "")
}

// checkedReceipt is the one read of host-probe.json for Confirmed: local consistency (profile, package digest), not host
// security or authenticity.
func checkedReceipt(s local.Store) (receipt, error) {
	data, err := s.Read("host-probe.json")
	if errors.Is(err, os.ErrNotExist) {
		return receipt{}, withProbeDoor(errNoReceipt, "")
	}
	if err != nil {
		return receipt{}, unreadableReceipt(err)
	}
	var r receipt
	if err = local.DecodeJSON(data, &r); err != nil || !validID.MatchString(r.Profile) {
		return receipt{}, withProbeDoor(errBadReceipt, "")
	}
	if err = sameHost(r.Profile); err != nil {
		return receipt{}, err
	}
	hash, err := receiptProfile(s, r.Profile)
	if err != nil {
		return receipt{}, err
	}
	if hash != r.SHA256 || r.PackageDigest != s.ApprovedDigest {
		return receipt{}, withProbeDoor(errors.New("local probe profile or package changed"), "")
	}
	return r, nil
}

// probe writes the receipt; the returned text is what the person is shown after the status line
// (the grant question, or the test launch's line).
func probe(s local.Store, id string) (string, error) {
	p, hash, err := load(s, id)
	if err != nil {
		return "", err
	}
	write := func(l *launchReceipt) error {
		if err := s.Locked("host-probe", func() error {
			return writeJSON(s, "host-probe.json", receipt{Profile: id, SHA256: hash, PackageDigest: s.ApprovedDigest, Launch: l})
		}); err != nil {
			return fmt.Errorf("host-probe.json in the work root cannot be written: %w", err)
		}
		return nil
	}
	// before the launch, so a killed or unwritable one is never paid for twice; a standing confirmation of this package and
	// version stays until the new result, for the request running on it
	begin := func(version string) error {
		if testedState(s, version) == "confirmed" {
			return nil
		}
		return write(&launchReceipt{State: "UNPROVEN", Why: "the test launch was started and did not finish", HarnessVersion: version})
	}
	l, shown, err := probeLaunch(s, p, hash, begin)
	if err != nil {
		return "", err
	}
	return shown, write(l)
}

// probeLaunch is the launch point: one hello launch through Launch.Call, only with the person's grant.
func probeLaunch(s local.Store, p profile, hash string, begin func(version string) error) (*launchReceipt, string, error) {
	l := p.Launch
	var version string // kept in a failed receipt too: ConfirmedOrTried reads it to launch once per version
	no := func(why string) (*launchReceipt, string, error) {
		return &launchReceipt{State: "UNPROVEN", Why: why, HarnessVersion: version}, "launch: not confirmed: " + why + "\n", nil
	}
	if len(l.Argv) == 0 {
		return no("profile has no launch")
	}
	g, ok := readGrant(s, p, hash)
	if !ok {
		ask, err := grantAsk(s, p, hash)
		if err != nil {
			return nil, "", err
		}
		r, shown, err := no("no grant from the person")
		return r, ask + shown, err
	}
	if g.Answer != "grant" {
		return no("the person chose no launch")
	}
	version = l.version()
	if version == "" || l.Hello == "" || l.HelloWallS <= 0 {
		return no("the profile gives no readable harness version or hello")
	}
	var token [8]byte
	_, _ = rand.Read(token[:]) // crypto/rand never returns an error
	stamp, marker := hex.EncodeToString(token[:]), "probe-"+hex.EncodeToString(token[:])
	l.Dir = filepath.Join(s.Work, "probe", stamp)
	// the probe/ folder was made by the synthetic marker's write until D-87IMT; now this launch makes it
	err := os.MkdirAll(filepath.Dir(l.Dir), 0o700)
	if err == nil {
		err = os.Mkdir(l.Dir, 0o700) // new and empty: Mkdir fails on any existing folder
	}
	if err != nil {
		return nil, "", withProbeDoor(fmt.Errorf("test launch folder unavailable: %w", err), "check that the work root is writable")
	}
	// the hello launch is a granted copy too, so it carries deny_argv and Call cannot run a launch without a grant (NP F5)
	// no tools in the hello: the person's tool config (stored absolute or relative) is not passed either (NP F11)
	h := g
	h.ToolConfig = ""
	l, err = l.Granted(h, nil, nil)
	if err != nil {
		return no(err.Error())
	}
	if err = begin(version); err != nil {
		return nil, "", err
	}
	res, err := l.Call(strings.NewReader(expand(l.Hello, markerSlot, marker)[0]), "", time.Duration(l.HelloWallS)*time.Second)
	if err != nil {
		return no("the test launch failed: " + err.Error())
	}
	if !strings.Contains(res.Reply, marker) || res.Session == "" {
		return no("the test launch did not answer with its marker and a session id")
	}
	return &launchReceipt{State: "confirmed", HarnessVersion: version, Tokens: res.Tokens, Session: res.Session},
		fmt.Sprintf("launch: confirmed; harness %s; test launch cost %s\n", version, res.Cost), nil
}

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

func list(s local.Store, out io.Writer) error {
	ids := map[string]bool{}
	if err := collectIDs(filepath.Join(s.Package, "data", "hosts"), ids); err != nil {
		return err
	}
	names := make([]string, 0, len(ids))
	for id := range ids {
		names = append(names, id)
	}
	sort.Strings(names)
	for _, id := range names {
		p, _, err := load(s, id)
		if err != nil {
			return err
		}
		line := fmt.Sprintf("%s (%s): %s\n", id, p.Origin, strings.Join(p.Names, ", "))
		if err = s.Check(line); err != nil {
			return err
		}
		if err = output(out, line); err != nil {
			return err
		}
	}
	return nil
}

var errNoProfile = errors.New("no active profile; use --profile <id>")

// profileArg reads an already checked shape (CheckArgs). An explicit --profile id
// stays as given; a receipt's id this release lacks gets the probe door, as in
// checkedReceipt (G3 of t-10300PGG).
func profileArg(s local.Store, args []string) (string, error) {
	if len(args) > 0 {
		return args[1], nil
	}
	id, err := selected(s)
	if err != nil {
		return "", err
	}
	if id == "" {
		return "", errNoProfile
	}
	if _, err = receiptProfile(s, id); err != nil {
		return "", err
	}
	return id, nil
}

func register(s local.Store, args []string, out io.Writer) error {
	o, err := registerArgs(args)
	if err != nil {
		return err
	}
	var profileArgs []string
	if o.profile != "" {
		profileArgs = []string{"--profile", o.profile}
	}
	// No profile chosen: a harness no row describes gets the default form (START.md, step 1).
	p, why := profile{EntryPlace: "the instructions file your harness reads at its start"}, "no profile is chosen; if factory host_adapter list names your harness, run factory host_adapter probe --profile <id> and print this again"
	if id, idErr := profileArg(s, profileArgs); !errors.Is(idErr, errNoProfile) {
		if idErr != nil {
			return idErr
		}
		if p, _, err = load(s, id); err != nil {
			return err
		}
		why = "this host has no measured command form"
	}
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return local.PackageDefect(err.Error())
	}
	if index.Common.EntryLine == "" {
		return local.PackageDefect("data/craft-pages.yaml: no entry line")
	}
	// (b1) of t-10294PGG: Verify already refuses a package outside the project (state.go), same act.
	rel, in, err := paths.Rel(s.Project, s.Package)
	if err != nil || !in {
		return errors.New("the package is outside the project; run the installed factory copy")
	}
	text, err := commandBlock(s, index.Common, p, o.name, rel)
	if err != nil {
		return err
	}
	entry := expand(expand(expand(index.Common.EntryLine, "<package>", rel)[0], "<call>", text.call)[0], "<command place>", text.place)[0]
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

type commandPrint struct{ place, call, block string }

// commandBlock fills the host's command form (or the index's default) and the command text: head lines, place and
// call by expand, one slot per call as grant.go does, no form name known here; the text's slots are the project's
// own paths through paths.Rel and paths.WorkRel, the one resolver (entry command spec N2, R1).
func commandBlock(s local.Store, c pagescheck.Common, p profile, name, pkgRel string) (commandPrint, error) {
	// A refusal of the form names the file the form came from, so the owner edits that file (re-review A2 finding 1:
	// a host's head was refused as craft-pages.yaml's command_default).
	form, carrier := c.CommandDefault, "data/craft-pages.yaml: command_default "
	if p.Command != nil {
		form, carrier = *p.Command, hostFile(p.ID)+": command "
	}
	if name == "" {
		name = c.CommandName
	}
	if !validID.MatchString(name) || len(c.CommandText) == 0 {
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
	reply, err := paths.WorkRel(s.Project, s.Work, "reply.md")
	if err != nil {
		return commandPrint{}, err
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	factory := path.Join(pkgRel, "bin", runtime.GOOS+"-"+runtime.GOARCH, "factory"+suffix)
	fill := func(v string) string {
		v = expand(v, workSlot, work)[0]
		v = expand(v, nameSlot, name)[0]
		return expand(v, aboutSlot, c.CommandAbout)[0]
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
	for _, line := range c.CommandText {
		line = expand(line, "<factory>", factory)[0]
		line = expand(line, "<request file>", request)[0]
		block.WriteString(expand(line, "<reply file>", reply)[0] + "\n")
	}
	block.WriteString("(light-factory command)\n")
	return commandPrint{place: fill(form.Place), call: fill(form.Call), block: block.String()}, nil
}

// Run handles the free-path profile commands without launching project code.
func Run(s local.Store, args []string, out io.Writer) error {
	if err := CheckArgs(args); err != nil {
		return err
	}
	// The inner errors are fixed lines that hold no profile text, so each keeps its own door.
	return runCommand(s, args, out)
}

func runCommand(s local.Store, args []string, out io.Writer) error {
	switch args[0] {
	case "list":
		return list(s, out)
	case "probe":
		id, err := profileArg(s, args[1:])
		if err != nil {
			return err
		}
		shown, err := probe(s, id)
		if err != nil {
			return err
		}
		return output(out, shown)
	case "grant":
		return grantCmd(s, args, out)
	default: // register: CheckArgs has refused every other word
		return register(s, args[1:], out)
	}
}

// CheckProfile validates the package description only. It never consults a
// receipt or attempts to start the host.
func CheckProfile(pkg, id string) error {
	p, _, err := load(local.Store{Package: pkg}, id)
	if err != nil {
		return err
	}
	return p.Transcript.check()
}
