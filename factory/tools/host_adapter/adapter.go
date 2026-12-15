// card: C4-5, C4-13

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
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"factory/tools/local"
)

type profile struct {
	ID                string   `json:"id"`
	Origin            string   `json:"origin"`
	Names             []string `json:"names"`
	RegistrationPlace string   `json:"registration_place"`
	RegistrationForm  string   `json:"registration_form"`
	EntryPlace        string   `json:"entry_place"`
	SessionSource     string   `json:"session_source"`
	SessionIDFrom     string   `json:"session_id_from"`
	Launch            string   `json:"launch"`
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
	Synthetic     string `json:"synthetic"`
}

// report is the probe_state answer, always built fresh and never read from disk.
type report struct {
	HarnessVersion string                      `json:"harness_version"`
	Registration   string                      `json:"registration"`
	Synthetic      string                      `json:"synthetic"`
	Points         map[string]point            `json:"points"`
	Channels       map[string]map[string]point `json:"channels"`
	Bindings       map[string]string           `json:"bindings"`
}

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
var floors = map[string]string{"outward_write": "X5", "secrets": "X5", "observe": "X3", "launch": "agent_path", "usage": "unmeasured", "restrict_tools": "independent_enforcement"}

func load(s local.Store, id string) (profile, string, error) {
	if !validID.MatchString(id) {
		return profile{}, "", errors.New("invalid profile id")
	}
	data, err := os.ReadFile(filepath.Join(s.Package, "data", "hosts", id+".yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return profile{}, "", fmt.Errorf("profile unavailable: %w", os.ErrNotExist)
	}
	if err != nil {
		return profile{}, "", errors.New("profile unavailable")
	}
	var p profile
	if err = local.DecodeJSON(data, &p); err != nil {
		return p, "", errors.New("invalid profile")
	}
	if p.ID != id || p.Origin != "shipped" || len(p.Names) == 0 || p.RegistrationPlace == "" || p.RegistrationForm == "" || p.EntryPlace == "" || p.SessionSource != "provided" || p.Launch == "" {
		return p, "", errors.New("invalid profile: missing or invalid required field")
	}
	sum := sha256.Sum256(data)
	return p, hex.EncodeToString(sum[:]), nil
}

var errNoReceipt = errors.New("no probe receipt; run probe --profile <id>")

func selected(s local.Store) (string, error) {
	data, err := s.Read("host-probe.json")
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var r receipt
	if err = local.DecodeJSON(data, &r); err != nil || !validID.MatchString(r.Profile) {
		return "", errors.New("invalid probe receipt; run probe --profile <id>")
	}
	return r.Profile, nil
}

// Session uses only the profile selected by the trusted caller's environment.
func Session(s local.Store) (string, error) {
	id := os.Getenv("FACTORY_HOST_PROFILE")
	if id == "" {
		return "", nil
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
		return "", errors.New("invalid session_id_from")
	}
	value := os.Getenv(name)
	if len(value) > maxSessionID || strings.IndexFunc(value, unicode.IsControl) >= 0 || strings.HasPrefix(value, "printed:") || value == "unknown" {
		return "", errors.New("invalid host session identifier")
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
const markerSummary = "local marker read back; no host capability proved"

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

// Checked checks local receipt consistency, not host security or authenticity.
func Checked(s local.Store) error {
	data, err := s.Read("host-probe.json")
	if errors.Is(err, os.ErrNotExist) {
		return errNoReceipt
	}
	if err != nil {
		return errors.New("local probe receipt unavailable")
	}
	var r receipt
	if err = local.DecodeJSON(data, &r); err != nil {
		return errors.New("invalid local probe receipt")
	}
	if id := os.Getenv("FACTORY_HOST_PROFILE"); id != "" && id != r.Profile {
		return errors.New("probe profile differs from the selected host")
	}
	if !markerName.MatchString(r.Marker) || r.Synthetic != markerSummary {
		return errors.New("local probe marker not recorded")
	}
	_, hash, err := load(s, r.Profile)
	if err != nil {
		return err
	}
	if hash != r.SHA256 || r.PackageDigest != s.ApprovedDigest {
		return errors.New("local probe profile or package changed")
	}
	data, err = s.Read(r.Marker)
	if err != nil {
		return errors.New("local probe marker unavailable")
	}
	if string(data) != markerText {
		return errors.New("local probe marker mismatch")
	}
	return nil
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

func probe(s local.Store, id string) error {
	_, hash, err := load(s, id)
	if err != nil {
		return err
	}
	marker, err := synthetic(s)
	if err != nil {
		return errors.New("synthetic probe unavailable")
	}
	r := receipt{Profile: id, SHA256: hash, PackageDigest: s.ApprovedDigest, Marker: marker, Synthetic: markerSummary}
	return s.Locked("host-probe", func() error {
		return writeJSON(s, "host-probe.json", r)
	})
}

func state(s local.Store) (report, error) {
	data, err := s.Read("host-probe.json")
	if errors.Is(err, os.ErrNotExist) {
		return report{}, errNoReceipt
	}
	if err != nil {
		return report{}, err
	}
	var r receipt
	if err = local.DecodeJSON(data, &r); err != nil || !validID.MatchString(r.Profile) {
		return report{}, errors.New("invalid probe receipt; run probe --profile <id>")
	}
	_, hash, err := load(s, r.Profile)
	if err != nil {
		return report{}, err
	}
	why := "safe isolated host probe unavailable"
	if hash != r.SHA256 {
		why = "profile changed"
	} else if r.PackageDigest != s.ApprovedDigest {
		why = "package changed"
	}
	// Local receipts are not an authenticated host proof and can never grant authority.
	rep := report{Points: map[string]point{}, HarnessVersion: "unknown: not probed", Registration: "unknown: not inspected", Synthetic: "unverified", Bindings: unknownBindings(), Channels: unprovenChannels(why)}
	for name, floor := range floors {
		rep.Points[name] = point{"UNPROVEN", why, floor}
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

func output(out io.Writer, text string) error { _, err := io.WriteString(out, text); return err }

func collectIDs(dir string, ids map[string]bool) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errors.New("profile list unavailable")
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

func profileArg(s local.Store, args []string) (string, error) {
	if len(args) == 0 {
		id, err := selected(s)
		if err != nil {
			return "", err
		}
		if id == "" {
			return "", errors.New("no active profile; use --profile <id>")
		}
		return id, nil
	}
	if len(args) == 2 && args[0] == "--profile" && validID.MatchString(args[1]) {
		return args[1], nil
	}
	return "", errors.New("expected --profile <id>")
}

func register(s local.Store, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected --print or --write")
	}
	if args[0] == "--write" {
		return errors.New("registration refused: verified person consent is unavailable; use --print")
	}
	if args[0] != "--print" {
		return errors.New("expected --print or --write")
	}
	id, err := profileArg(s, args[1:])
	if err != nil {
		return err
	}
	p, _, err := load(s, id)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(s.Package, "data", "craft-pages.yaml"))
	if err != nil {
		return err
	}
	// The page file carries more keys than this reader needs, so only the top level stays raw.
	var pages map[string]json.RawMessage
	var common struct {
		Entry string `json:"entry_line"`
	}
	if err = local.DecodeJSON(data, &pages); err != nil || json.Unmarshal(pages["common"], &common) != nil || common.Entry == "" {
		return errors.New("entry line unavailable")
	}
	rel, err := filepath.Rel(s.Project, s.Package)
	if err != nil {
		return errors.New("package path unavailable")
	}
	entry := strings.ReplaceAll(common.Entry, "<package>", filepath.ToSlash(rel))
	if err = s.Check(entry); err != nil {
		return err
	}
	line := fmt.Sprintf("hooks: UNPROVEN; registration unavailable until independently proved; profile registration place: %s\nentry place: %s\n%s\n", p.RegistrationPlace, p.EntryPlace, entry)
	if err = s.Check(line); err != nil {
		return err
	}
	return output(out, line)
}

// Run handles the free-path profile commands without launching project code.
func Run(s local.Store, args []string, out io.Writer) error {
	if len(args) >= 2 && args[0] == "register" && args[1] == "--write" {
		return errors.New("registration refused: verified person consent is unavailable; use --print")
	}
	// The inner errors are fixed lines that hold no profile text, so each keeps its own door.
	return runCommand(s, args, out)
}

func runCommand(s local.Store, args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected list, probe, probe_state or register")
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return errors.New("list takes no arguments")
		}
		return list(s, out)
	case "probe":
		id, err := profileArg(s, args[1:])
		if err != nil {
			return err
		}
		if err = probe(s, id); err != nil {
			return err
		}
		return output(out, Status(s)+"\n")
	case "probe_state":
		if len(args) != 1 {
			return errors.New("probe_state takes no arguments")
		}
		r, err := state(s)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			return err
		}
		return output(out, string(data)+"\n")
	case "register":
		return register(s, args[1:], out)
	default:
		return errors.New("unknown host_adapter command")
	}
}
