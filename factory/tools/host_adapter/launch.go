// card: L-467LOQ (node NL, NP)

package hostadapter

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"factory/tools/local"
)

// ErrCap is Call's answer to a process that outlived its cap and was killed.
var ErrCap = errors.New("the launch ran past its cap and was stopped")

// ErrHostLaunch is Call's answer to a process that could not start (part_why_launch names it).
var ErrHostLaunch = errors.New("the host could not be started")

// ErrNotGranted: a row asks for a tool the person's grant does not hold.
var ErrNotGranted = errors.New("tool not granted")

const (
	unknownCost  = "unknown"
	typeKey      = "type" // the one key every result line is read by; the profile's result.type holds the value
	sessionSlot  = "%(session)s"
	serverSlot   = "%(server)s"
	pathSlot     = "%(path)s"
	markerSlot   = "%(marker)s"
	maxFileLen   = 1 << 20 // every read of a person's or a host's file is bounded like the collect input
	maxCostLen   = 32      // NJ's validCost cap
	maxResultLen = 1 << 20 // a stream line over 1 MiB is skipped: a result line is small
)

// decimalCost is NJ's form of a cost: digits, one optional fraction, no sign or exponent.
var decimalCost = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

var subagentWords = []string{"yes", "no", "unknown"}

// ResultFields describes a host's result line, all of it data: Type is the value
// a result line carries under the one key "type"; the other four are field names.
type ResultFields struct {
	Type       string `json:"type"`
	Reply      string `json:"reply"`
	Session    string `json:"session"`
	Cost       string `json:"cost"`
	DurationMS string `json:"duration_ms"`
}

// ToolRow is one tool word's host argv and the sentence the grant question shows for it.
type ToolRow struct {
	Argv []string `json:"argv"`
	Says string   `json:"says"`
}

// Launch is a profile's `launch` object (E6). Tools, ToolConfig, Env, Dir and the
// fields below them are per-call: Granted and the caller set them on a copy, the profile file never carries them.
type Launch struct {
	Status            string             `json:"status"`
	Argv              []string           `json:"argv"`
	ResumeArgv        []string           `json:"resume_argv"`
	Result            ResultFields       `json:"result"`
	EnvDrop           []string           `json:"env_drop"`
	ToolsFlag         string             `json:"tools_flag"`
	ToolArgv          map[string]ToolRow `json:"tool_argv"`
	DenyArgv          []string           `json:"deny_argv"`
	ToolConfigArgv    []string           `json:"tool_config_argv"`
	ToolConfigServers string             `json:"tool_config_servers"`
	VersionArgv       []string           `json:"version_argv"`
	Hello             string             `json:"hello"`
	HelloWallS        int                `json:"hello_wall_s"`
	Tools             []string           `json:"-"`
	ToolConfig        string             `json:"-"`
	Env               []string           `json:"-"`
	Dir               string             `json:"-"`
	Dropped           []string           `json:"-"` // tools Granted left out, each with its reason
	extra             []string           // the argv Granted built
	granted           bool               // set by Granted alone: Command refuses a launch with no grant behind it (NP F5)
}

// expand is the one slot expander (NL re-review seam note): an argument holding
// the slot is written once per value, so %(session)s, %(path)s, %(marker)s and
// %(server)s all go through it; an argument without the slot passes as is.
func expand(arg, slot string, values ...string) []string {
	if !strings.Contains(arg, slot) {
		return []string{arg}
	}
	var out []string
	for _, v := range values {
		out = append(out, strings.ReplaceAll(arg, slot, v))
	}
	return out
}

// Result is what one Call read from the host's stream.
type Result struct {
	Reply, Session, Cost string
	DurationS            float64
}

func (l Launch) valid() error {
	// the grant question shows each tool's says: a row without one asks the person about a bare word (NP F12)
	for _, tool := range slices.Sorted(maps.Keys(l.ToolArgv)) {
		if l.ToolArgv[tool].Says == "" {
			return errors.New("launch.tool_argv." + tool + " must have a says")
		}
	}
	// A resume_argv with no slot would drop the session id without a word (N1).
	if len(l.ResumeArgv) > 0 && !slices.ContainsFunc(l.ResumeArgv, func(a string) bool { return strings.Contains(a, sessionSlot) }) {
		return errors.New("launch.resume_argv must hold a " + sessionSlot + " slot")
	}
	// A shipped profile never says `confirmed`: only the probe receipt on this machine does (W-616LOQ).
	if strings.HasPrefix(l.Status, "unknown: ") && len(l.Status) > len("unknown: ") {
		return nil
	}
	return errors.New("launch.status must be `unknown: <why>`; a launch is confirmed by the probe receipt alone")
}

// active is the profile the caller's environment selects, else the probe receipt's, with its sha256.
func active(s local.Store) (profile, string, error) {
	id, err := envProfile()
	if err == nil && id == "" {
		id, err = selected(s)
	}
	if err != nil {
		return profile{}, "", err
	}
	if id == "" {
		return profile{}, "", errors.New("no active profile")
	}
	return load(s, id)
}

// Confirmed is the launch object only when argv is set, the receipt on this machine
// confirmed a test launch, profile, package and harness version are unchanged, and
// the person's grant answers `grant` for this profile; any other state is false with
// the reason and halts nothing. The receipt never stands for the grant (AR-5 stays the host condition).
func Confirmed(s local.Store) (Launch, bool, string) {
	no := func(why string) (Launch, bool, string) { return Launch{}, false, why }
	p, hash, err := active(s)
	if err != nil {
		return no(err.Error())
	}
	l := p.Launch
	if len(l.Argv) == 0 {
		return no("profile has no launch")
	}
	r, err := checkedReceipt(s)
	if err != nil {
		return no(err.Error())
	}
	g, ok := readGrant(s, p, hash)
	if !ok {
		return no(g.Why)
	}
	if g.Answer != "grant" {
		return no("the person chose no launch")
	}
	if r.Launch == nil || r.Launch.State != "confirmed" {
		return no("no confirmed test launch in the probe receipt")
	}
	if v := l.version(); v == "" || v != r.Launch.HarnessVersion {
		return no("harness version changed")
	}
	return l, true, ""
}

// Subagents is the profile's yes|no|unknown (ruling 9); any trouble reading it is unknown.
func Subagents(s local.Store) string {
	p, _, err := active(s)
	if err != nil {
		return "unknown"
	}
	return p.Subagents
}

// env is the process env less env_drop, then the per-call additions.
func (l Launch) env() []string {
	env := []string{} // never nil: nil lets exec pass the whole environment, dropped names too
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(l.EnvDrop, name) {
			env = append(env, kv)
		}
	}
	return append(env, l.Env...)
}

// version is the first line of version_argv's output, 1 KiB at most; "" when it cannot be read.
func (l Launch) version() string {
	if len(l.VersionArgv) == 0 {
		return ""
	}
	ctx, stop := context.WithTimeout(context.Background(), 20*time.Second)
	defer stop()
	cmd := exec.CommandContext(ctx, l.VersionArgv[0], l.VersionArgv[1:]...)
	cmd.Env = l.env()
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line[:min(len(line), 1024)])
}

// readCapped reads a person's or a host's file, 1 MiB at most.
func readCapped(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxFileLen+1))
	if err == nil && len(data) > maxFileLen {
		err = errors.New("over 1 MiB")
	}
	return data, err
}

// Granted returns a copy for one launch with the person's grant behind it (g read
// before this launch, N4a). Each row tool must be in g.Tools (ErrNotGranted) and have
// a tool_argv entry; a %(server)s entry is written once per server of g, and when the
// config at g.ToolConfig no longer hashes to g.ConfigSHA256 every such tool is dropped
// and the config is not passed (C-2). A relative config path is read from l.Dir.
func (l Launch) Granted(g Record, tools, env []string) (Launch, error) {
	if g.Answer != "grant" || !g.read {
		return Launch{}, errors.New("no grant from the person")
	}
	l.Tools, l.Env, l.ToolConfig, l.Dropped, l.granted = slices.Clone(tools), slices.Clone(env), g.ToolConfig, nil, true
	servers := g.Servers
	if g.ToolConfig != "" {
		path := g.ToolConfig
		if !filepath.IsAbs(path) {
			path = filepath.Join(l.Dir, path)
		}
		data, err := readCapped(path)
		if sum := sha256.Sum256(data); err != nil || hex.EncodeToString(sum[:]) != g.ConfigSHA256 {
			servers, l.ToolConfig = nil, ""
			l.Dropped = append(l.Dropped, "the browser config changed since the grant: its tools are left out")
		}
	}
	var group []string
	for _, tool := range tools {
		if !slices.Contains(g.Tools, tool) {
			return Launch{}, fmt.Errorf("%w: %s", ErrNotGranted, tool)
		}
		row, ok := l.ToolArgv[tool]
		if !ok {
			return Launch{}, fmt.Errorf("tool %s has no argv in the profile", tool)
		}
		var args []string
		for _, a := range row.Argv {
			args = append(args, expand(a, serverSlot, servers...)...)
		}
		if len(row.Argv) > 0 && len(args) == 0 {
			l.Dropped = append(l.Dropped, tool+": no server to name")
		}
		group = append(group, args...)
	}
	l.extra = nil
	if len(group) > 0 {
		l.extra = append(l.extra, l.ToolsFlag)
		l.extra = append(l.extra, group...)
	}
	l.extra = append(l.extra, l.DenyArgv...)
	if l.ToolConfig != "" {
		for _, a := range l.ToolConfigArgv {
			l.extra = append(l.extra, expand(a, pathSlot, l.ToolConfig)...)
		}
	}
	return l, nil
}

// Command builds the launch process: argv, then resume_argv with its %(session)s
// slot filled when resume is set, then what Granted built (tools, deny, config);
// env is the process env less env_drop, plus the per-call additions.
func (l Launch) Command(stdin io.Reader, resume string) (*exec.Cmd, error) {
	if len(l.Argv) == 0 {
		return nil, errors.New("the profile has no launch argv")
	}
	if !l.granted {
		return nil, errors.New("no grant from the person: build the launch with Granted")
	}
	args := slices.Clone(l.Argv)
	if resume != "" {
		if len(l.ResumeArgv) == 0 {
			return nil, errors.New("no resume: the profile has no resume_argv")
		}
		for _, a := range l.ResumeArgv {
			args = append(args, expand(a, sessionSlot, resume)...)
		}
	}
	args = append(args, l.extra...)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = stdin
	cmd.Env = l.env()
	return cmd, nil
}

// Cost reads the profile's cost field from one result line: a decimal or `unknown`.
func (l Launch) Cost(line map[string]any) string {
	if l.Result.Cost == "" {
		return unknownCost
	}
	switch v := line[l.Result.Cost].(type) {
	case float64:
		if v == 0 {
			return "0" // -0 prints a sign NJ's validCost refuses
		}
		if s := strconv.FormatFloat(v, 'f', -1, 64); v > 0 && !math.IsInf(v, 0) && len(s) <= maxCostLen {
			return s
		}
	case string:
		if len(v) <= maxCostLen && decimalCost.MatchString(v) {
			return v
		}
	}
	return unknownCost
}

// Call starts one launch with cwd l.Dir and kills it at cap (ErrCap). Reply is
// the first result line's, durations of all result lines are summed, cost is the
// largest (resumes report cumulative cost). No result line is an empty Result,
// not an error: the caller counts it as returned nothing. Only cap is enforced
// here; the rows' tokens and turns are not (B-17).
func (l Launch) Call(stdin io.Reader, resume string, cap time.Duration) (Result, error) {
	var res Result
	if l.Dir == "" {
		return res, errors.New("the launch has no working folder")
	}
	cmd, err := l.Command(stdin, resume)
	if err != nil {
		return res, err
	}
	cmd.Dir = l.Dir
	out, err := cmd.StdoutPipe()
	if err != nil {
		return res, err
	}
	if err = cmd.Start(); err != nil {
		return res, fmt.Errorf("%w: %v", ErrHostLaunch, err)
	}
	var capped atomic.Bool
	timer := time.AfterFunc(cap, func() {
		capped.Store(true)
		_ = cmd.Process.Kill()
		_ = out.Close() // a grandchild holding the pipe must not hold the read
	})
	defer timer.Stop()
	best, have, first := 0.0, false, true
	r := bufio.NewReaderSize(out, 64<<10)
	for line := readLine(r); line != nil; line = readLine(r) {
		var m map[string]any
		if json.Unmarshal(line, &m) != nil || m[typeKey] != l.Result.Type {
			continue
		}
		if first {
			res.Reply, _ = m[l.Result.Reply].(string)
			res.Session, _ = m[l.Result.Session].(string)
			first = false
		}
		if ms, ok := m[l.Result.DurationMS].(float64); ok {
			res.DurationS += ms / 1000
		}
		if c, err := strconv.ParseFloat(l.Cost(m), 64); err == nil && (!have || c > best) {
			best, have = c, true
		}
	}
	_ = cmd.Wait() // the exit status says nothing the result lines do not
	if capped.Load() {
		return Result{}, ErrCap
	}
	res.Cost = unknownCost
	if have {
		res.Cost = strconv.FormatFloat(best, 'f', -1, 64)
	}
	return res, nil
}

// readLine returns the next line, skipping any over maxResultLen; nil at the end.
func readLine(r *bufio.Reader) []byte {
	var line []byte
	over := false
	for {
		part, more, err := r.ReadLine()
		if err != nil {
			return nil
		}
		if len(line)+len(part) > maxResultLen {
			over = true
		} else if !over {
			line = append(line, part...)
		}
		if !more {
			if over {
				return []byte{}
			}
			return append([]byte{}, line...)
		}
	}
}
