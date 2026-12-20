// card: L-467LOQ (node NP)

package hostadapter

import (
	"cmp"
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
	"time"

	"factory/tools/local"
	"factory/tools/paths"
)

const (
	grantFile = "launch-grant.json"
	toolsSlot = "%(tools)s"
)

// serverName is what a server of the person's config may be called: it is written into an argv entry.
var serverName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Record is launch-grant.json: the person's one answer (W-616LOQ). Authority is this file's
// alone; no receipt, record row or integrity check stands for it (C-11).
type Record struct {
	Answer        string   `json:"answer"`
	Tools         []string `json:"tools"`
	ToolConfig    string   `json:"tool_config"`
	ConfigSHA256  string   `json:"config_sha256"`
	Servers       []string `json:"servers"`
	Profile       string   `json:"profile"`
	ProfileSHA256 string   `json:"profile_sha256"`
	Source        string   `json:"source"`
	At            string   `json:"at"`
	// FileSHA256 is the sha256 of the bytes just read, computed at each read and never a
	// field of the file: `claim` records it as grant_sha256 and the runner compares it (13.9).
	FileSHA256 string `json:"-"`
	Why        string `json:"-"` // set when no record stands: names what was wrong
	// read is set by readGrant alone: Granted trusts a Record only when it came off the person's
	// file, since a literal from outside the package would otherwise pass for a grant (NP F10).
	read bool
}

// readGrant reads the file once. ok is true for a record of this profile and sha256,
// whatever its answer (a recorded `none` asks no more until the sha changes).
func readGrant(s local.Store, p profile, hash string) (Record, bool) {
	no := func(why string) (Record, bool) { return Record{Why: grantFile + ": " + why}, false }
	data, err := s.ReadBounded(grantFile, maxFileLen)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return no("no grant recorded")
	case errors.Is(err, local.ErrReadLimit):
		return no("over 1 MiB")
	case err != nil:
		return no("cannot be read")
	case len(strings.TrimSpace(string(data))) == 0:
		return no("empty")
	}
	var g Record
	if err = local.DecodeJSON(data, &g); err != nil {
		return no("not a grant record")
	}
	if g.Profile != p.ID || g.ProfileSHA256 != hash || g.Source != "person" || g.Answer != "grant" && g.Answer != "none" {
		return no("not the person's answer for this profile as it is now")
	}
	sum := sha256.Sum256(data)
	g.FileSHA256, g.read = hex.EncodeToString(sum[:]), true
	return g, true
}

// Grant is the person's recorded answer for the active profile; false names why in Why.
func Grant(s local.Store) (Record, bool) {
	p, hash, err := active(s)
	if err != nil {
		return Record{Why: err.Error()}, false
	}
	return readGrant(s, p, hash)
}

// FreeTools and GrantText are the grant's two reads of data tables: the tool words of the free stages' launches, and
// the part_grant row's text. cmd/factory/project.go sets both to readers built on the rows package, the one reader of
// each table; rows imports this package, so this package cannot call it (L-478LOQ). An unset one is a package defect.
var (
	FreeTools func(pkg string) ([]string, error)
	GrantText func(pkg string) (string, error)
)

// grantAsk is the part_grant question text while argv is set and no answer is recorded for this profile; else "".
func grantAsk(s local.Store, p profile, hash string) (string, error) {
	if len(p.Launch.Argv) == 0 {
		return "", nil
	}
	if _, ok := readGrant(s, p, hash); ok {
		return "", nil
	}
	if GrantText == nil {
		return "", local.PackageDefect("host_adapter.GrantText has no reader: the executable sets it at start")
	}
	text, err := GrantText(s.Package)
	if err != nil {
		return "", err
	}
	// the consent text is the tool set grantCmd records, each tool in its profile's words (NP F1)
	tools, err := freeTools(s)
	if err != nil {
		return "", err
	}
	var says []string
	for _, t := range tools {
		// valid() gives every tool_argv row a says, so the bare word shows only a free tool the
		// profile has no row for, which Granted refuses at launch (NP F12)
		says = append(says, cmp.Or(p.Launch.ToolArgv[t].Says, t))
	}
	return expand(text, toolsSlot, strings.Join(says, "; "))[0], nil
}

// GrantAsk is what every `free start` prints while no answer is recorded (C-10).
func GrantAsk(s local.Store) (string, error) {
	p, hash, err := active(s)
	if err != nil {
		return "", err
	}
	return grantAsk(s, p, hash)
}

// freeTools is the tool words of the free stages' launches, in the order they first appear, through FreeTools.
func freeTools(s local.Store) ([]string, error) {
	if FreeTools == nil {
		return nil, local.PackageDefect("host_adapter.FreeTools has no reader: the executable sets it at start")
	}
	return FreeTools(s.Package)
}

// grantCmd records the person's answer; args (with the word grant first) were shaped by CheckArgs.
func grantCmd(s local.Store, args []string, out io.Writer) error {
	o, err := grantArgs(args)
	if err != nil {
		return err
	}
	p, hash, err := active(s)
	if err != nil {
		return withProbeDoor(err, "")
	}
	if len(p.Launch.Argv) == 0 {
		return errors.New("profile has no launch: nothing to grant")
	}
	g := Record{Answer: o.answer, Tools: []string{}, Servers: []string{}, Profile: p.ID, ProfileSHA256: hash, Source: "person", At: time.Now().UTC().Format(time.RFC3339)}
	if g.Answer == "grant" {
		if g.Tools, err = freeTools(s); err != nil {
			return err
		}
	}
	if o.toolConfig != "" {
		if g.ToolConfig, g.ConfigSHA256, g.Servers, err = readToolConfig(s, p.Launch, o.toolConfig); err != nil {
			return err
		}
	}
	return s.Locked("launch-grant", func() error {
		// n7-7: a chat agent read "answer once" as its own and recorded `none` over the person's `grant`; code cannot
		// tell the two, so a standing answer is replaced only with --replace, a step the person takes (F11 A, P13).
		if standing, ok := readGrant(s, p, hash); ok && !o.replace {
			return standingRefusal(standing)
		}
		if err := writeJSON(s, grantFile, g); err != nil {
			return err
		}
		return output(out, "launch grant recorded: "+g.Answer+"\n")
	})
}

// standingRefusal names the answer that stands and the two doors, both the operator's (E7, E8).
func standingRefusal(g Record) error {
	grantDoor := "factory host_adapter grant --answer grant"
	if g.ToolConfig != "" {
		grantDoor += " --tool-config " + g.ToolConfig
	}
	return fmt.Errorf("a launch answer stands: %s, recorded %s; only the person changes it, in the operator's terminal: `%s --replace` or `factory host_adapter grant --answer none --replace`", g.Answer, g.At, grantDoor)
}

// readToolConfig reads the person's browser config: its stored path (relative to the project
// when inside it, as they wrote it otherwise), its sha256 and the server names under the profile's key.
func readToolConfig(s local.Store, l Launch, arg string) (path, sum string, servers []string, err error) {
	if l.ToolConfigServers == "" {
		return "", "", nil, errors.New("this profile takes no tool config")
	}
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", "", nil, err
	}
	data, err := readCapped(abs)
	if err != nil {
		return "", "", nil, fmt.Errorf("tool config %s: %w", arg, err)
	}
	var cfg map[string]json.RawMessage
	var named map[string]json.RawMessage
	if json.Unmarshal(data, &cfg) != nil || json.Unmarshal(cfg[l.ToolConfigServers], &named) != nil {
		return "", "", nil, fmt.Errorf("tool config %s: no %q object", arg, l.ToolConfigServers)
	}
	for name := range named {
		if !serverName.MatchString(name) {
			return "", "", nil, fmt.Errorf("tool config %s: server name %q is not letters, digits, - or _", arg, name)
		}
		servers = append(servers, name)
	}
	sort.Strings(servers)
	h := sha256.Sum256(data)
	path = abs
	if rel, in, relErr := paths.Rel(s.Project, abs); relErr == nil && in {
		path = rel
	}
	return path, hex.EncodeToString(h[:]), servers, nil
}
