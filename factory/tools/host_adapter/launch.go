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

	"factory/tools/journal"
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

// envDropRow is one env_drop row: a variable name, or a name stem ending in one *.
var envDropRow = regexp.MustCompile(`^[A-Za-z0-9_]+\*?$`)

var subagentWords = []string{"yes", "no", "unknown"}

// ResultFields describes a host's result line, all of it data: Type is the value
// a result line carries under the one key "type"; the other four are field names.
type ResultFields struct {
	Type    string      `json:"type"`
	Reply   string      `json:"reply"`
	Session string      `json:"session"`
	Cost    string      `json:"cost"`
	Usage   ResultUsage `json:"usage"`
	// UsageScope is whose requests a resumed launch's usage counts: `launch` (its own, so the launches add), measured on one harness
	// version only (measure/runs/20261220-resume-usage). Absent or another word: the scope is unknown, never guessed (AR-27, AR-28).
	UsageScope string `json:"usage_scope"`
}

// scopeLaunch is the profile's word for a launch's own requests, and scopeKey the tokens key that carries it to the journal
// (journal.Tokens.ScopeLaunch): the one reader of the row is Launch.tokens, so no later reader knows a harness.
const (
	scopeLaunch = "launch"
	scopeKey    = "usage_scope_launch"
)

// ResultUsage is where the result line keeps each token kind (a dotted path per kind), or one `unknown: <tried>` string, as the
// transcript row is written; a row present holds paths or the string, never nothing (a profile that cannot read usage says so).
type ResultUsage struct {
	Unknown string
	Kinds   map[string]string
	Set     bool // the profile has a usage row (UnmarshalJSON ran)
}

// check: launches is a profile that reads result lines; a string row is `unknown: <tried>`, a row present is not empty, a kinds key is a token kind with a path.
func (u ResultUsage) check(launches bool) error {
	const row = "launch.result.usage"
	if err := checkUnknown(row, u.Unknown); err != nil || u.Unknown != "" {
		return err
	}
	if (u.Set || launches) && len(u.Kinds) == 0 { // a launch (result.type set) with no usage row is refused; a status-only profile has no result
		return errors.New(row + ": an empty row; name a path per token kind or write `unknown: <tried>`")
	}
	for kind, path := range u.Kinds {
		if !slices.Contains(journal.TokenKinds, kind) {
			return fmt.Errorf("%s: %q is not a token kind", row, kind)
		}
		if path == "" {
			return fmt.Errorf("%s: %q has an empty path", row, kind)
		}
	}
	return nil
}

func (u *ResultUsage) UnmarshalJSON(data []byte) error {
	u.Set = true
	return strictObject(data, &u.Unknown, &u.Kinds)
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
	Tokens               map[string]int64 // by journal.TokenKinds, from the result line whose cost is kept; a kind the line lacks or holds out of range is absent, never 0
}

func (l Launch) valid() error {
	// the grant question shows each tool's says: a row without one asks the person about a bare word (NP F12)
	for _, tool := range slices.Sorted(maps.Keys(l.ToolArgv)) {
		if l.ToolArgv[tool].Says == "" {
			return errors.New("launch.tool_argv." + tool + " must have a says")
		}
	}
	// env_drop is a secret filter, so a row drops cannot read is refused, never kept: `A_*_KEY` would match no name
	// and pass the secret, `*` would drop PATH too (review L-489LOQ F1); a `*` is one trailing character after a stem.
	// A space or `=` from a hand edit matches no name either (review N2), so a row is letters, digits and _ only.
	for _, row := range l.EnvDrop {
		if !envDropRow.MatchString(row) {
			return fmt.Errorf("launch.env_drop row %q must be a variable name or a name stem ending in one *", row)
		}
	}
	if err := l.Result.Usage.check(l.Result.Type != ""); err != nil {
		return err
	}
	// A resume_argv with no slot would drop the session id without a word (N1).
	if len(l.ResumeArgv) > 0 && !slices.ContainsFunc(l.ResumeArgv, func(a string) bool { return strings.Contains(a, sessionSlot) }) {
		return errors.New("launch.resume_argv must hold a " + sessionSlot + " slot")
	}
	// A shipped profile never says `confirmed`: only the probe receipt on this machine does (W-616LOQ). The string-row rule
	// is checkUnknown's (re-review t-10606LOQ R1); status alone is never empty.
	if l.Status != "" && checkUnknown("launch.status", l.Status) == nil {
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

// ConfirmedOrTried is start's Confirmed: when it is false and the person's grant stands, the test launch is repeated once
// through probe, so a new package or harness version needs no operator's step (W-695IMT). The receipt that launch wrote is the
// memory that it was made. No grant, no launch; tried says a launch was asked for now, and no outcome of it is an error.
func ConfirmedOrTried(s local.Store) (ok, tried bool, why string) {
	if _, ok, why = Confirmed(s); ok {
		return true, false, ""
	}
	p, hash, err := active(s)
	if err != nil {
		return false, false, why
	}
	l := p.Launch
	// a profile with no hello launches nothing, so nothing may be said to have been repeated
	if g, _ := readGrant(s, p, hash); g.Answer != "grant" || len(l.Argv) == 0 || l.Hello == "" || l.HelloWallS <= 0 {
		return false, false, why
	}
	version := l.version()
	if version == "" {
		return false, false, why
	}
	if failed, done := failedTrial(s, hash, version); done {
		return false, false, failed
	}
	if _, err = probe(s, p.ID); err != nil {
		return false, true, err.Error()
	}
	_, ok, why = Confirmed(s)
	if failed, done := failedTrial(s, hash, version); done {
		why = failed
	}
	return ok, true, why
}

// failedTrial is the reason of a test launch already made, and not confirmed, for this package, profile bytes and harness version.
func failedTrial(s local.Store, hash, version string) (string, bool) {
	var r receipt
	data, err := s.Read("host-probe.json")
	if err != nil || local.DecodeJSON(data, &r) != nil || r.Launch == nil {
		return "", false
	}
	same := r.PackageDigest == s.ApprovedDigest && r.SHA256 == hash && r.Launch.HarnessVersion == version
	return r.Launch.Why, same && r.Launch.State != "confirmed"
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
		if !l.drops(name) {
			env = append(env, kv)
		}
	}
	return append(env, l.Env...)
}

// drops is env_drop's one test of a name: a row equal to it, or a row ending in * whose stem starts it.
// The stem form exists because a secret's variable name is never written out in the package (secret_scan
// row aws-secret-name flagged the shipped profile, t-10395LOQ).
func (l Launch) drops(name string) bool {
	return slices.ContainsFunc(l.EnvDrop, func(row string) bool {
		stem, isStem := strings.CutSuffix(row, "*")
		// case-folded on every OS: Windows env names are case-insensitive, and dropping more is the safe direction
		// (review L-489LOQ Windows note); a row is ASCII (envDropRow), so a byte prefix of name is compared
		return strings.EqualFold(name, row) || isStem && len(name) >= len(stem) && strings.EqualFold(name[:len(stem)], stem)
	})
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
// Not read through package local (M3): the file is at an absolute path outside any root. local.RegularFile refuses a link,
// which this follows, and words an absent file, a directory and the limit differently; Store.ReadBounded reads the work root only.
func readCapped(path string) (data []byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if closeErr := f.Close(); err == nil && closeErr != nil {
			err = closeErr
		}
	}()
	data, err = io.ReadAll(io.LimitReader(f, maxFileLen+1))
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
	if g.ToolConfig != "" && !l.configUnchanged(g) {
		servers, l.ToolConfig = nil, ""
		l.Dropped = append(l.Dropped, "the browser config changed since the grant: its tools are left out")
	}
	group, dropped, err := l.toolGroup(g, tools, servers)
	if err != nil {
		return Launch{}, err
	}
	l.Dropped = append(l.Dropped, dropped...)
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

// configUnchanged: the config at g.ToolConfig still hashes to g.ConfigSHA256 (C-2); a relative path is read from l.Dir.
func (l Launch) configUnchanged(g Record) bool {
	path := g.ToolConfig
	if !filepath.IsAbs(path) {
		path = filepath.Join(l.Dir, path)
	}
	data, err := readCapped(path)
	sum := sha256.Sum256(data)
	return err == nil && hex.EncodeToString(sum[:]) == g.ConfigSHA256
}

// toolGroup is the tools flag's group in row order: each tool granted in g, its argv with
// %(server)s written once per server; a tool whose argv names no server is dropped, named.
func (l Launch) toolGroup(g Record, tools, servers []string) (group, dropped []string, err error) {
	for _, tool := range tools {
		if !slices.Contains(g.Tools, tool) {
			return nil, nil, fmt.Errorf("%w: %s", ErrNotGranted, tool)
		}
		row, ok := l.ToolArgv[tool]
		if !ok {
			return nil, nil, fmt.Errorf("tool %s has no argv in the profile", tool)
		}
		var args []string
		for _, a := range row.Argv {
			args = append(args, expand(a, serverSlot, servers...)...)
		}
		if len(row.Argv) > 0 && len(args) == 0 {
			dropped = append(dropped, tool+": no server to name")
		}
		group = append(group, args...)
	}
	return group, dropped, nil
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

// ErrCancelled is Call's answer to a process killed because its caller's cancel channel closed (the person stopped the request).
var ErrCancelled = errors.New("the launch was stopped by its caller")

// Call starts one launch with cwd l.Dir and kills it at cap (ErrCap). Reply is
// the first result line's, DurationS is the launch's own wall time, cost is the
// largest (resumes report cumulative cost). No result line is an empty Result,
// not an error: the caller counts it as returned nothing. Only cap is enforced
// here; the rows' tokens and turns are not (B-17).
func (l Launch) Call(stdin io.Reader, resume string, cap time.Duration) (Result, error) {
	return l.CallCancel(stdin, resume, cap, nil)
}

// CallCancel is Call that also ends at a closed cancel channel (the free runner's stop); the hello caller uses Call and keeps its behaviour.
func (l Launch) CallCancel(stdin io.Reader, resume string, cap time.Duration, cancel <-chan struct{}) (Result, error) {
	if l.Dir == "" {
		return Result{}, errors.New("the launch has no working folder")
	}
	cmd, err := l.Command(stdin, resume)
	if err != nil {
		return Result{}, err
	}
	cmd.Dir = l.Dir
	out, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	t0 := time.Now() // the launch's wall time is read by the factory's own monotonic clock: a harness that reports none stored 0s, an unknown shown as zero (L-556LOQ)
	if err = cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("%w: %v", ErrHostLaunch, err)
	}
	var killed atomic.Bool
	var why error                  // the reason the kill road took, set before killed
	stopped := make(chan error, 1) // filled once, by whichever of the cap and the cancel killed first
	kill := func(reason error) {
		if killed.CompareAndSwap(false, true) {
			why = reason
			stopped <- stop(cmd.Process, out)
		}
	}
	timer := time.AfterFunc(cap, func() { kill(ErrCap) })
	defer timer.Stop()
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-cancel:
			kill(ErrCancelled)
		case <-done:
		}
	}()
	res := l.results(bufio.NewReaderSize(out, 64<<10))
	waited := cmd.Wait()
	res.DurationS = time.Since(t0).Seconds()
	if killed.Load() {
		// a killed launch still ran: its time is spent, so the caller gets it with the reason
		killedRes := Result{DurationS: res.DurationS}
		if err = <-stopped; err != nil {
			return killedRes, fmt.Errorf("%w; stopping it: %v", why, err)
		}
		return killedRes, why
	}
	// the exit status says nothing the result lines do not; any other Wait error is the input not delivered
	var exit *exec.ExitError
	if waited != nil && !errors.As(waited, &exit) {
		return Result{}, fmt.Errorf("the launch's input could not be written: %w", waited)
	}
	return res, nil
}

// stop kills a launch at its cap and closes its stdout, since a grandchild holding the pipe must not hold
// the read; a process that already ended or a pipe Wait already closed is no failure to stop.
func stop(p *os.Process, out io.Closer) error {
	err := p.Kill()
	if errors.Is(err, os.ErrProcessDone) {
		err = nil
	}
	if closeErr := out.Close(); !errors.Is(closeErr, os.ErrClosed) {
		err = errors.Join(err, closeErr)
	}
	return err
}

// results reads the result lines: Reply and Session are the first one's (the launch's wall time is set by CallCancel),
// cost is the largest (resumes report cumulative cost) with that same line's token counts, `unknown` when no line carries one.
func (l Launch) results(r *bufio.Reader) Result {
	var res Result
	best, have, first := 0.0, false, true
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
		if c, err := strconv.ParseFloat(l.Cost(m), 64); err == nil && (!have || c > best) {
			// tokens ride the cost line: a line with usage but no parsable cost gives none (absent, never guessed); the counts are the kept cost's own line: a line with no usage leaves no counts, never another line's (AR-28).
			// Measured on one harness version only (measure/runs/20261220-resume-usage): a resumed launch's usage is its own requests, not a running total, while its cost is the session's running total; so the cost kept is the largest and the counts are that line's counts (two result lines in one launch were not in the measurement; taking that line's counts as the launch's is `estimate, not verified`), and readers add the launches' counts only where the profile's usage_scope says `launch`.
			best, have, res.Tokens = c, true, l.tokens(line)
		}
	}
	res.Cost = unknownCost
	if have {
		res.Cost = strconv.FormatFloat(best, 'f', -1, 64)
	}
	return res
}

// tokens reads the profile's usage paths from one result line; nil when the profile names none or the line holds none in range.
func (l Launch) tokens(line []byte) map[string]int64 {
	rec, ok := decodeRecord(line)
	if !ok {
		return nil
	}
	var out map[string]int64
	for kind, path := range l.Result.Usage.Kinds {
		if c := count(get(rec, path)); c.OK {
			if out == nil {
				out = map[string]int64{}
			}
			out[kind] = c.N
		}
	}
	if out != nil && l.Result.UsageScope == scopeLaunch {
		out[scopeKey] = 1
	}
	return out
}

// readLine returns the next result line on the one capped reader (readCappedLine): an over-cap line is an empty one, skipped
// by the caller, and a last line with no newline is taken (a host that exits after its result line); nil at the end.
func readLine(r *bufio.Reader) []byte {
	line, over, err := readCappedLine(r, maxResultLen)
	if err != nil && (err != io.EOF || len(line) == 0 && !over) {
		return nil
	}
	if over {
		return []byte{}
	}
	return line
}
