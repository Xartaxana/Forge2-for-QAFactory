// card: C4-5, C4-13, L-467LOQ (node NP)

// Package hostadapter manages host profiles and conservative probe receipts.
package hostadapter

import (
	"bytes"
	"cmp"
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
const Usage = "host_adapter list | probe [--profile <id>] | probe_state | register --print [--profile <id>] [--name <name>] | grant --answer grant|none [--tool-config <path>] [--replace]"

// CheckArgs refuses a mistyped argument list with no store, stdin or file. It
// is the one parser of the shape: Run calls it first (t-10294PGG I2). The
// no-profile form of probe and register reads the receipt, which stays in Run.
func CheckArgs(args []string) error {
	if len(args) == 0 {
		return usage("expected list, probe, probe_state, register or grant")
	}
	switch args[0] {
	case "list", "probe_state":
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

// registerOpts is what `register` was asked for: --write (refused later), or --print with its optional flags.
type registerOpts struct {
	write         bool
	profile, name string
}

// registerArgs is the one parser of `register`'s flags, for CheckArgs and register: each flag at most once, a name
// matching validID, an absent name = the command_name of the index (entry command spec N2).
func registerArgs(args []string) (o registerOpts, err error) {
	if len(args) == 0 || args[0] != "--print" && args[0] != "--write" {
		return o, usage("expected --print or --write")
	}
	if args[0] == "--write" {
		o.write = true
		return o, nil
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
	ID                string   `json:"id"`
	Origin            string   `json:"origin"`
	Names             []string `json:"names"`
	RegistrationPlace string   `json:"registration_place"`
	RegistrationForm  string   `json:"registration_form"`
	EntryPlace        string   `json:"entry_place"`
	SessionSource     string   `json:"session_source"`
	SessionIDFrom     string   `json:"session_id_from"`
	Launch            Launch   `json:"launch"`
	Subagents         string   `json:"subagents"`
	// Transcript is where the host keeps session transcripts and how a record reads (transcript.go); absent -> unknown.
	Transcript Transcript `json:"transcript"`
	// Command is how this host shows the factory's command; absent -> the index's command_default (axis 8).
	Command *pagescheck.CommandForm `json:"command"`
	// Hook is the form this host's hook command reads (hook.go); a string row is `unknown: <why>`, absent -> no hook (N1b-2).
	Hook Hook `json:"hook"`
}
type point struct {
	State string `json:"state"`
	Why   string `json:"why"`
	Floor string `json:"floor"`
}

// receipt holds what Checked and the probe readers (selected, state) read; probe writes nothing else.
type receipt struct {
	PackageDigest string `json:"package_digest"`
	Profile       string `json:"profile"`
	SHA256        string `json:"sha256"`
	Marker        string `json:"marker"`
	// Launch is the test launch's outcome on this machine; absent in a receipt made before NP.
	Launch *launchReceipt `json:"launch,omitempty"`
}

type launchReceipt struct {
	State          string `json:"state"` // confirmed | UNPROVEN
	Why            string `json:"why"`
	HarnessVersion string `json:"harness_version"`
	// Tokens are the test launch's counts by kind (plus the `usage_scope_launch` marker, which is no kind), absent when the result line gave none; the receipt holds no money (NM, W-658LOQ
	// option b). An old receipt's `cost` key is accepted (DecodeJSON refuses an unknown key) into OldCost, which nothing reads or writes.
	Tokens  map[string]int64 `json:"tokens,omitempty"`
	OldCost json.RawMessage  `json:"cost,omitempty"`
	Session string           `json:"session"`
}

// report is the probe_state answer, always built fresh and never read from disk.
type report struct {
	HarnessVersion string                      `json:"harness_version"`
	Registration   string                      `json:"registration"`
	Points         map[string]point            `json:"points"`
	Channels       map[string]map[string]point `json:"channels"`
	Bindings       map[string]string           `json:"bindings"`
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
	if p.ID != id || p.Origin != "shipped" || len(p.Names) == 0 || p.RegistrationPlace == "" || p.RegistrationForm == "" || p.EntryPlace == "" || p.SessionSource != "provided" {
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
	if err := p.Hook.check(); err != nil {
		return local.PackageDefect(hostFile(id) + ": " + err.Error())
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

// errBadSessionProfile is the one refusal of an invalid FACTORY_HOST_PROFILE, read by
// Session and Checked: no probe door works for it (F3 of t-10299PGG).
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

const markerText = "factory synthetic probe\n"

var markerName = regexp.MustCompile(`^probe/synthetic-[0-9a-f]{32}\.txt$`)

func synthetic(s local.Store) (string, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}
	name := "probe/synthetic-" + hex.EncodeToString(token[:]) + ".txt"
	if err := s.Create(name, []byte(markerText)); err != nil {
		return "", err
	}
	got, err := s.Read(name)
	if err != nil {
		return "", err
	}
	if string(got) != markerText {
		return "", errors.New("synthetic marker mismatch")
	}
	return name, nil
}

// sameHost refuses a receipt for another profile than the one the environment selects.
func sameHost(profile string) error {
	id, err := envProfile()
	if err != nil || id == "" || id == profile {
		return err
	}
	return withProbeDoor(errors.New("probe profile differs from the selected host"), "")
}

// Checked checks local receipt consistency, not host security or authenticity.
func Checked(s local.Store) error {
	_, err := checkedReceipt(s)
	return err
}

// checkedReceipt is Checked's one read of host-probe.json; Confirmed takes the receipt from it
// (a second reader of the same bytes could disagree with the check).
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
	if !markerName.MatchString(r.Marker) {
		return receipt{}, withProbeDoor(errors.New("local probe marker not recorded"), "")
	}
	hash, err := receiptProfile(s, r.Profile)
	if err != nil {
		return receipt{}, err
	}
	if hash != r.SHA256 || r.PackageDigest != s.ApprovedDigest {
		return receipt{}, withProbeDoor(errors.New("local probe profile or package changed"), "")
	}
	data, err = s.Read(r.Marker)
	if err != nil {
		return receipt{}, withProbeDoor(errors.New("local probe marker unavailable"), "")
	}
	if string(data) != markerText {
		return receipt{}, withProbeDoor(errors.New("local probe marker mismatch"), "")
	}
	return r, nil
}

var channels = []string{"native_read", "native_write", "shell", "children", "browser", "mcp", "hooks", "network", "model", "background_sends"}
var dimensions = []string{"launch", "prevention", "observation", "metering"}

func unprovenChannels(why string) map[string]map[string]point {
	result := make(map[string]map[string]point, len(channels))
	for _, channel := range channels {
		result[channel] = make(map[string]point, len(dimensions))
		for _, dimension := range dimensions {
			result[channel][dimension] = point{"UNPROVEN", why, "unavailable"}
		}
	}
	return result
}

func unknownBindings() map[string]string {
	result := map[string]string{}
	for _, name := range []string{"harness_version", "registration", "executable", "policy", "adapter", "channel_configuration"} {
		result[name] = "unknown: not independently verified"
	}
	return result
}

// probe writes the receipt; the returned text is what the person is shown after the status line
// (the grant question, or the test launch's line).
func probe(s local.Store, id string) (string, error) {
	p, hash, err := load(s, id)
	if err != nil {
		return "", err
	}
	marker, err := synthetic(s)
	if err != nil {
		return "", withProbeDoor(fmt.Errorf("synthetic probe unavailable: %w", err), "check that the work root is writable")
	}
	r := receipt{Profile: id, SHA256: hash, PackageDigest: s.ApprovedDigest, Marker: marker}
	var shown string
	r.Launch, shown, err = probeLaunch(s, p, hash)
	if err != nil {
		return "", err
	}
	return shown, s.Locked("host-probe", func() error {
		return writeJSON(s, "host-probe.json", r)
	})
}

// probeLaunch is the launch point: one hello launch through Launch.Call, only with the person's grant.
func probeLaunch(s local.Store, p profile, hash string) (*launchReceipt, string, error) {
	l := p.Launch
	no := func(why string) (*launchReceipt, string, error) {
		return &launchReceipt{State: "UNPROVEN", Why: why}, "launch: not confirmed: " + why + "\n", nil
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
	version := l.version()
	if version == "" || l.Hello == "" || l.HelloWallS <= 0 {
		return no("the profile gives no readable harness version or hello")
	}
	var token [8]byte
	if _, err := rand.Read(token[:]); err != nil {
		return nil, "", err
	}
	stamp, marker := hex.EncodeToString(token[:]), "probe-"+hex.EncodeToString(token[:])
	l.Dir = filepath.Join(s.Work, "probe", stamp)
	if err := os.Mkdir(l.Dir, 0o700); err != nil { // new and empty: Mkdir fails on any existing folder
		return nil, "", withProbeDoor(fmt.Errorf("test launch folder unavailable: %w", err), "check that the work root is writable")
	}
	// the hello launch is a granted copy too, so it carries deny_argv and Call cannot run a launch without a grant (NP F5)
	// no tools in the hello: the person's tool config (stored absolute or relative) is not passed either (NP F11)
	h := g
	h.ToolConfig = ""
	l, err := l.Granted(h, nil, nil)
	if err != nil {
		return no(err.Error())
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

func state(s local.Store) (report, error) {
	data, err := s.Read("host-probe.json")
	if errors.Is(err, os.ErrNotExist) {
		return report{}, withProbeDoor(errNoReceipt, "")
	}
	if err != nil {
		return report{}, unreadableReceipt(err)
	}
	var r receipt
	if err = local.DecodeJSON(data, &r); err != nil || !validID.MatchString(r.Profile) {
		return report{}, withProbeDoor(errBadReceipt, "")
	}
	hash, err := receiptProfile(s, r.Profile)
	if err != nil {
		return report{}, err
	}
	table, err := HookTable(s.Package)
	if err != nil {
		return report{}, local.PackageDefect(err.Error())
	}
	why := "safe isolated host probe unavailable"
	if hash != r.SHA256 {
		why = "profile changed"
	} else if r.PackageDigest != s.ApprovedDigest {
		why = "package changed"
	}
	// A local receipt confirms only that a launch works on this machine; it grants no authority: the right
	// to launch with tools is the person's grant alone (launch-grant.json; AR-5 stays the host condition).
	rep := report{Points: map[string]point{}, HarnessVersion: "unknown: not probed", Registration: "unknown: not inspected", Bindings: unknownBindings(), Channels: unprovenChannels(why)}
	for _, p := range table {
		rep.Points[p.ID] = point{"UNPROVEN", why, p.Floor}
	}
	return rep, nil
}

// Status describes the available evidence without implying host enforcement.
func Status(s local.Store) string {
	_, err := state(s)
	if errors.Is(err, errNoReceipt) || errors.Is(err, os.ErrNotExist) {
		return "host profile: absent; host protections unproven"
	}
	if err != nil {
		return "host profile: unreadable or invalid; host protections unproven"
	}
	return "host profile: loaded; host protections unproven"
}

// Proven is the typed host condition of the free context (AR-5): true only when a readable
// receipt leaves no point and no channel UNPROVEN. state writes UNPROVEN everywhere in this
// build, so true is unreachable by design; no caller reads a phrase of Status instead.
func Proven(s local.Store) bool {
	rep, err := state(s)
	if err != nil || len(rep.Points) == 0 {
		return false
	}
	for _, p := range rep.Points {
		if p.State == "UNPROVEN" {
			return false
		}
	}
	for _, dims := range rep.Channels {
		for _, p := range dims {
			if p.State == "UNPROVEN" {
				return false
			}
		}
	}
	return true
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
		line := fmt.Sprintf("%s (%s): %s; unproven\n", id, p.Origin, strings.Join(p.Names, ", "))
		if err = s.Check(line); err != nil {
			return err
		}
		if err = output(out, line); err != nil {
			return err
		}
	}
	return nil
}

// profileArg reads an already checked shape (CheckArgs). An explicit --profile id
// stays as given; a receipt's id this release lacks gets the probe door, as in
// Checked (G3 of t-10300PGG).
func profileArg(s local.Store, args []string) (string, error) {
	if len(args) > 0 {
		return args[1], nil
	}
	id, err := selected(s)
	if err != nil {
		return "", err
	}
	if id == "" {
		return "", errors.New("no active profile; use --profile <id>")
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
	if o.write {
		return errors.New("registration refused: verified person consent is unavailable; use --print")
	}
	var profileArgs []string
	if o.profile != "" {
		profileArgs = []string{"--profile", o.profile}
	}
	id, err := profileArg(s, profileArgs)
	if err != nil {
		return err
	}
	p, _, err := load(s, id)
	if err != nil {
		return err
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
	line := fmt.Sprintf("hooks: UNPROVEN; registration unavailable until independently proved; profile registration place: %s\nentry place: %s\n%s\n", p.RegistrationPlace, p.EntryPlace, entry)
	form := "host row"
	if p.Command == nil {
		form = "default: this host has no measured command form; the text goes to " + text.place + " and the call is plain words"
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
		return output(out, Status(s)+"\n"+shown)
	case "probe_state":
		r, err := state(s)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		return output(out, string(data)+"\n")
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

// HookPoint is one row of data/hook-points.yaml, the one source of a harness's points (axis 8).
type HookPoint struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Need      string `json:"need"`
	Failure   string `json:"on_hook_failure"`
	Required  *bool  `json:"required"`
	Floor     string `json:"floor"`
	DefaultOf string `json:"default_of,omitempty"`
}

const hookFile = "data/hook-points.yaml"

// HookTable reads and checks the shipped fallbacks, not the live controls. An
// unreadable or invalid table is an error naming the package file, never a code floor.
func HookTable(pkg string) (points []HookPoint, err error) {
	table, err := readHook(pkg)
	return table.Points, err
}

// Writer is one row of a dialect's writers: the commands (Cmd) whose operands are write
// positions. At is `all` operands (after Skip), `last`, the operand after a Flag (any spelling in
// the list), or `root` (the working tree, when an operand equals a word of one of Verbs). A row
// `all` may also name Flag: its values are positions beside the operands. When lists flag
// prefixes that must be present (`all` only), as does Skip. The first row that fits a command
// wins, so a flag row precedes `last`.
type Writer struct {
	Cmd   []string `json:"cmd"`
	At    string   `json:"at"`
	Flag  []string `json:"flag,omitempty"`
	When  []string `json:"when,omitempty"`
	Skip  int      `json:"skip,omitempty"`
	Verbs []string `json:"verbs,omitempty"`
}

// Dialect is one shell's row of `dialects` (axis 8): the whole of what the shell reader knows.
// Unknown says why the dialect has no rows; the reader then judges nothing and says so.
// Chdir words move the working directory; Prefixes are skipped before the command word; Comment
// opens a comment to the end of the line; EndOfOptions ends the options; ScriptFlags carry a
// script (so a Skip does not apply); Reads are redirects whose target is not written; Sinks are
// positions that write nothing.
type Dialect struct {
	Unknown      string   `json:"unknown,omitempty"`
	Quotes       []string `json:"quotes,omitempty"`
	Expanding    []string `json:"expanding_quotes,omitempty"`
	Escape       string   `json:"escape,omitempty"`
	Dynamic      string   `json:"dynamic,omitempty"`
	Separators   []string `json:"separators,omitempty"`
	Redirects    []string `json:"redirects,omitempty"`
	Heredoc      string   `json:"heredoc,omitempty"`
	FdDup        string   `json:"fd_dup,omitempty"`
	Chdir        []string `json:"chdir,omitempty"`
	Prefixes     []string `json:"prefixes,omitempty"`
	Comment      string   `json:"comment,omitempty"`
	EndOfOptions string   `json:"end_of_options,omitempty"`
	ScriptFlags  []string `json:"script_flags,omitempty"`
	Reads        []string `json:"reads,omitempty"`
	Sinks        []string `json:"sinks,omitempty"`
	Writers      []Writer `json:"writers,omitempty"`
}

// RuleSet is what the hook reads of hook-points.yaml besides the points.
type RuleSet struct {
	Dialects        map[string]Dialect
	PerformerWrites []string
	PersonOnly      PersonOnly
}

// PersonOnly is the program whose commands are the person's, and the (word, verb) pairs of them.
type PersonOnly struct {
	Program string       `json:"program"`
	Pairs   []PersonPair `json:"pairs"`
}

// PersonPair is one command word of the program and the verbs the agent never runs.
type PersonPair struct {
	Word  string   `json:"word"`
	Verbs []string `json:"verbs"`
}

// HookRules reads the same decode as HookTable; an absent or empty `dialects` is an error
// naming the file, because the hook cannot judge a shell without a row.
func HookRules(pkg string) (RuleSet, error) {
	table, err := readHook(pkg)
	if err == nil && len(table.Dialects) == 0 {
		err = errors.New(hookFile + ": no dialects")
	}
	if err == nil && !table.rulesValid() {
		err = errors.New(hookFile + ": performer_writes and person_only need rows")
	}
	return RuleSet{table.Dialects, table.PerformerWrites, table.PersonOnly}, err
}

// Ties says whether every exec row of the profile's hook object names a dialect the table has a row for: a name the table lacks
// would read as a shell that writes nothing, a silent allow (finding 8 of t-10758IMT). Only the `unknown:` row, which is a row,
// leaves a text unjudged. The profile's check cannot see the table, so the hook's world opener calls this at its open.
func (r RuleSet) Ties(h Hook) error {
	for _, t := range h.ToolKinds {
		if _, ok := r.Dialects[t.Dialect]; t.Kind == "exec" && !ok {
			return errors.New(hookFile + ": tool " + t.Name + " names the dialect " + t.Dialect + ", which the table has no row for")
		}
	}
	return nil
}

type hookData struct {
	Schema   string             `json:"schema"`
	Points   []HookPoint        `json:"points"`
	Dialects map[string]Dialect `json:"dialects"`
	// PerformerWrites are the work-root globs a performer's files may be written at; PersonOnly the commands that are the person's.
	PerformerWrites []string   `json:"performer_writes"`
	PersonOnly      PersonOnly `json:"person_only"`
}

// rulesValid is the shape of the two hook rows: no empty glob, word or verb, and at least one of each.
func (t hookData) rulesValid() bool {
	p := t.PersonOnly
	ok := len(t.PerformerWrites) > 0 && !slices.Contains(t.PerformerWrites, "") && p.Program != "" && len(p.Pairs) > 0
	for _, pair := range p.Pairs {
		ok = ok && pair.Word != "" && len(pair.Verbs) > 0 && !slices.Contains(pair.Verbs, "")
	}
	return ok
}

func readHook(pkg string) (table hookData, err error) {
	root, err := os.OpenRoot(pkg)
	if err != nil {
		return table, fmt.Errorf("%s: %w", hookFile, err)
	}
	defer func() {
		if closeErr := root.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	found, err := local.PackageData(root, hookFile, &table)
	if err == nil && !found {
		err = errors.New(hookFile + ": cannot be read")
	}
	if err == nil {
		err = table.shape()
	}
	if err != nil {
		return hookData{}, err
	}
	return table, nil
}

// shape is the table's own form: the schema, each point once and valid, each dialect valid (readHook's second half, split off so
// each stays under the cognitive bound of CI's go-cognitive).
func (t hookData) shape() error {
	if t.Schema != "hook-points/1" || len(t.Points) == 0 {
		return errors.New(hookFile + ": invalid or incomplete hook point table")
	}
	seen := map[string]bool{}
	for _, p := range t.Points {
		if seen[p.ID] || !p.valid() {
			return errors.New(hookFile + ": invalid or duplicate hook point")
		}
		seen[p.ID] = true
	}
	for name, d := range t.Dialects {
		if !d.valid() {
			return errors.New(hookFile + ": invalid dialect " + name)
		}
	}
	return nil
}

// valid is shape only. An empty string in a delimiter list would stand still in the reader.
func (d Dialect) valid() bool {
	if d.Unknown != "" {
		return len(d.Quotes) == 0 && len(d.Writers) == 0
	}
	lists := slices.Concat(d.Quotes, d.Expanding, d.Separators, d.Redirects, d.Reads, d.Chdir, d.Prefixes, d.ScriptFlags, d.Sinks)
	if len(d.Quotes) == 0 || len(d.Separators) == 0 || len(d.Writers) == 0 || slices.Contains(lists, "") {
		return false
	}
	return !slices.ContainsFunc(d.Writers, func(w Writer) bool { return !w.valid() })
}

// valid refuses a field the row's `at` would ignore: a data author's condition is never dropped.
func (w Writer) valid() bool {
	if !w.named() {
		return false
	}
	switch w.At {
	case "all":
		return len(w.Verbs) == 0
	case "last":
		return w.plain() && len(w.Flag) == 0
	case "flag":
		return w.plain() && len(w.Flag) > 0
	case "root":
		return w.rootShaped()
	}
	return false
}

// plain is a row with no skip, condition or verb.
func (w Writer) plain() bool { return w.Skip == 0 && len(w.When) == 0 && len(w.Verbs) == 0 }

// named is the part every row shares: commands, a skip, and no empty word in a list (split off Writer.valid, cyclomatic 21).
func (w Writer) named() bool {
	return len(w.Cmd) > 0 && !slices.Contains(w.Cmd, "") && w.Skip >= 0 && !slices.Contains(w.When, "") && !slices.Contains(w.Flag, "")
}

// rootShaped is the `root` row: verbs only, no skip, condition or flag.
func (w Writer) rootShaped() bool {
	return w.Skip == 0 && len(w.When) == 0 && len(w.Flag) == 0 && len(w.Verbs) > 0 &&
		!slices.ContainsFunc(w.Verbs, func(v string) bool { return strings.TrimSpace(v) == "" })
}

// valid is shape only, with no point id: a required point that must refuse
// fails closed (F-g), so only an optional observe point may fail open.
func (p HookPoint) valid() bool {
	if p.ID == "" || p.Required == nil || p.Floor == "" {
		return false
	}
	return (p.Kind == "hook" || p.Kind == "capability") && (p.Need == "observe" || p.Need == "refuse") &&
		(p.Failure == "closed" || p.Failure == "open" && !*p.Required && p.Need == "observe")
}

// HookTool is one row of the hook object's tool_kinds: the payload's tool name (a trailing `*` is a prefix), the name the
// host's init line lists it by (default Name), its kind (write, exec, spawn, read, web, refused) and the input keys read.
type HookTool struct {
	Name     string `json:"name"`
	InitName string `json:"init_name,omitempty"`
	Kind     string `json:"kind"`
	Path     string `json:"path,omitempty"`
	Text     string `json:"text,omitempty"`
	Dialect  string `json:"dialect,omitempty"`
}

// Hook is the profile's `hook` row: the payload's event, matcher and field names, the tools by kind, the verdict (exit codes
// the host reads) and what a subagent's calls inherit. A string row is `unknown: <why>` (no verified registration).
type Hook struct {
	Unknown string `json:"-"`
	Event   string `json:"event"`
	Matcher string `json:"matcher"`
	Fields  struct {
		Session string `json:"session"`
		Cwd     string `json:"cwd"`
		Tool    string `json:"tool"`
		Agent   string `json:"agent"`
		Input   string `json:"input"`
	} `json:"fields"`
	ToolKinds []HookTool `json:"tool_kinds"`
	Verdict   struct {
		Refuse, Allow struct {
			Exit   int  `json:"exit"`
			Stderr bool `json:"stderr"`
		}
	} `json:"verdict"`
	Inherits struct {
		Session string `json:"session"`
		Env     string `json:"env"`
	} `json:"inherits"`
}

func (h *Hook) UnmarshalJSON(data []byte) error {
	type plain Hook
	return strictObject(data, &h.Unknown, (*plain)(h))
}

// check is the row's shape; an absent row is no hook, and HookOf refuses it. The verdict is pinned to the two codes the hook
// writes (0 silent, 2 with stderr), so a profile cannot teach the hook another exit.
func (h Hook) check() error {
	if h.Unknown != "" || h.Event == "" && len(h.ToolKinds) == 0 {
		return checkUnknown("hook", h.Unknown)
	}
	if err := h.checkFields(); err != nil {
		return err
	}
	return h.checkTools()
}

// checkFields is the event, matcher, field names, inheritance and the pinned verdict (a helper of check: cyclomatic 18 before).
func (h Hook) checkFields() error {
	f := h.Fields
	if h.Event == "" || h.Matcher == "" || slices.Contains([]string{f.Session, f.Cwd, f.Tool, f.Agent, f.Input, h.Inherits.Env}, "") ||
		!slices.Contains(subagentWords, h.Inherits.Session) {
		return errors.New("hook: event, matcher, fields and inherits are required")
	}
	if v := h.Verdict; v.Refuse.Exit != 2 || !v.Refuse.Stderr || v.Allow.Exit != 0 || v.Allow.Stderr {
		return errors.New("hook: verdict must refuse with exit 2 and stderr, allow with exit 0 and none")
	}
	return nil
}

// checkTools is each tool row once, of a known kind with its keys.
func (h Hook) checkTools() error {
	names := map[string]bool{}
	for _, t := range h.ToolKinds {
		if t.Name == "" || names[t.Name] || !t.keyed() {
			return errors.New("hook: tool_kinds row " + t.Name + " is not a known kind with its keys, or repeats")
		}
		names[t.Name] = true
	}
	return nil
}

// keyed says whether the row's kind is known and carries the keys it reads.
func (t HookTool) keyed() bool {
	need := map[string]bool{"write": t.Path != "" && t.Text != "", "exec": t.Text != "" && t.Dialect != "", "spawn": true, "read": true, "web": true, "refused": true}
	return need[t.Kind]
}

// HookOf is the profile's hook row and the place the host reads its registration from; a profile with no row, or `unknown: ...`,
// is an error naming the file.
func HookOf(pkg, id string) (h Hook, place string, err error) {
	p, _, err := load(local.Store{Package: pkg}, id)
	if err == nil && (p.Hook.Unknown != "" || p.Hook.Event == "") {
		err = errors.New(hostFile(id) + ": no hook form (" + cmp.Or(p.Hook.Unknown, "no hook row") + ")")
	}
	return p.Hook, p.RegistrationPlace, err
}

// Call is one tool call as the profile's rows read it: Path is a write's file, Text what a write, exec or web call carries.
type Call struct {
	Session, Cwd, Name, Agent, Path, Text string
	Row                                   HookTool
}

// MaxEvent bounds the payload read (a larger one is no event).
const MaxEvent = 1 << 20

// Event is the one translator of a host payload to a Call, by the hook row's field names. A missing or mistyped field, a
// payload over MaxEvent or a relative cwd is an error; a tool with no row reads as kind refused; unknown keys are the host's.
func Event(h Hook, data []byte) (c Call, err error) {
	var top, input map[string]json.RawMessage
	if err = json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &top); err != nil || len(data) > MaxEvent {
		return c, errors.New("event: not one JSON object under 1 MiB")
	}
	f := h.Fields
	for _, r := range []struct {
		key  string
		into *string
	}{{f.Session, &c.Session}, {f.Cwd, &c.Cwd}, {f.Tool, &c.Name}} {
		if err = json.Unmarshal(top[r.key], r.into); err != nil || *r.into == "" {
			return c, errors.New("event: field " + r.key + " is missing or not text")
		}
	}
	if raw, ok := top[f.Agent]; ok && json.Unmarshal(raw, &c.Agent) != nil || !filepath.IsAbs(c.Cwd) || json.Unmarshal(top[f.Input], &input) != nil || input == nil {
		return c, errors.New("event: field " + f.Agent + ", " + f.Cwd + " (absolute) or " + f.Input + " (an object) is unreadable")
	}
	c.Row = h.row(c.Name)
	return c, c.read(input, top[f.Input])
}

// row is the tool's row, or a refused one for a name the profile does not know.
func (h Hook) row(name string) HookTool {
	for _, t := range h.ToolKinds {
		if prefix, star := strings.CutSuffix(t.Name, "*"); t.Name == name || star && strings.HasPrefix(name, prefix) {
			return t
		}
	}
	return HookTool{Name: name, Kind: "refused"}
}

// read takes the row's keys out of the input; a web row with no text key carries the whole input as its text.
func (c *Call) read(input map[string]json.RawMessage, whole json.RawMessage) error {
	for _, r := range []struct {
		key  string
		into *string
		need bool
	}{{c.Row.Path, &c.Path, true}, {c.Row.Text, &c.Text, c.Row.Kind == "exec"}} {
		raw, ok := input[r.key]
		if r.key == "" || !ok && !r.need {
			continue
		}
		if err := json.Unmarshal(raw, r.into); err != nil || r.need && *r.into == "" {
			return errors.New("event: input key " + r.key + " is missing or not text")
		}
	}
	if c.Row.Kind == "web" && c.Row.Text == "" {
		c.Text = string(whole)
	}
	return nil
}
