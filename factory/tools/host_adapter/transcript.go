// card: L-430PKP (task t-10571LOQ, node N1 of the dashboard free cut: transcript reader; C4-5, C4-9 READ)

package hostadapter

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/paths"
)

// maxTokens is the largest count read as a fact (journal.MaxTokens, the one copy here; price.py MAX_TOKENS); a bigger one is
// `unknown`, never clipped (AR-28).
const maxTokens = journal.MaxTokens

// maxFileLen bounds every read of a host's file, like the collect input.
const maxFileLen = 1 << 20

// defaultLineCap is the line cap when the profile names none (the spec value, 16 MiB); both readers use cap().
const defaultLineCap = 1 << 24

// Neutral is one {path, equals} pair of a record: in price_neutral the value (or, for a list, the one item type) that
// lets a request be priced as listed, any other value making it `incomplete: <field>=<value>`; in not_person and
// person_origin a value that tells a harness-written user record from a person's.
type Neutral struct {
	Path     string `json:"path"`
	Equals   string `json:"equals,omitempty"`
	ItemType string `json:"item_type,omitempty"`
}

// holds is true when v is present and reads as the pair's value (`true` for a boolean, the text for a string).
func (n Neutral) holds(v any) bool {
	return v != nil && fmt.Sprint(v) == n.Equals
}

// ToolForm names the content blocks a tool call leaves: the call (id, tool name, command text) and its result.
type ToolForm struct {
	Type    []string `json:"type"` // the block types of a call
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Result  string   `json:"result_type"`
	UseID   string   `json:"result_id"`
	Text    string   `json:"result_text"`
}

// Form is where a harness keeps each usage field inside one transcript record: dotted paths, one data row.
type Form struct {
	Unknown     string            `json:"-"` // `unknown: <tried>` when the profile writes the form as a string
	Key         []string          `json:"request_key"`
	At          string            `json:"at"`
	Type        string            `json:"type"`
	Human       string            `json:"human"`
	NotPerson   []Neutral         `json:"not_person"`    // a pair that matches makes a human-type record the harness's
	Origin      Neutral           `json:"person_origin"` // its path present with another value: the harness's
	Content     string            `json:"content"`
	Model       string            `json:"model"`
	Speed       string            `json:"speed"`
	Usage       string            `json:"usage"`
	Kinds       map[string]string `json:"kinds"`
	ServerTools string            `json:"server_tools"`
	Neutral     []Neutral         `json:"price_neutral"`
	SkipModels  []string          `json:"skip_models"` // absent reads as []: skipping nothing only leaves a row with no rate, which is already unmeasured (N2b 4)
	Tool        ToolForm          `json:"tool"`
	SpawnTools  []string          `json:"spawn_tools"` // tool names whose call starts a subagent: a call with no child file is a named gap (N2 F3); nil (no row) is not checked, [] spawns nothing
	LineCap     int64             `json:"line_cap_bytes"`
	InIncludes  []string          `json:"in_includes"` // the kinds the harness counts inside `in`, taken out of it; absent: none
	Unpriced    []Neutral         `json:"unpriced"`    // a record that holds a pair is a cost no usage record is known to carry; with the row, an absent server_tools is no gap
	PriceNote   string            `json:"price_note"`  // what the harness does not record and the price assumes, said on the page
}

// Transcript is the profile's `transcript` row: where the files are and how a record reads; or one `unknown: <why>`.
type Transcript struct {
	Unknown  string `json:"-"`
	Place    string `json:"place"`    // `{session}` is the id; `~/` is the user's home folder
	Children string `json:"children"` // `{stem}` is the main file's path without `.jsonl`
	// Root is the second way to children, never beside `children`: the dotted path of the root session's id in a file's first record.
	Root       string  `json:"root"`
	ChildDepth string  `json:"child_depth"` // the dotted path of the spawn depth in a child's first record
	Form       Form    `json:"form"`
	listed     Listing // the build's own, see candidates
}

// strictObject decodes a JSON object refusing a key the struct does not name, or reads a string into unknown.
func strictObject(data []byte, unknown *string, into any) error {
	if t := bytes.TrimSpace(data); len(t) > 0 && t[0] == '"' {
		return json.Unmarshal(t, unknown)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(into)
}

// checkUnknown is the one rule of a string row (the transcript row and its form): empty, or `unknown: ` and
// non-blank text naming what was tried; a bare `unknown:` would reach N2 as `not measured: ` with nothing tried (re-review t-10606LOQ R1).
func checkUnknown(row, s string) error {
	if tried, ok := strings.CutPrefix(s, "unknown: "); s != "" && (!ok || strings.TrimSpace(tried) == "") {
		return fmt.Errorf("%s: a string row must be `unknown: <tried>` with something tried", row)
	}
	return nil
}

func (f *Form) UnmarshalJSON(data []byte) error {
	type plain Form
	return strictObject(data, &f.Unknown, (*plain)(f))
}

func (t *Transcript) UnmarshalJSON(data []byte) error {
	type plain Transcript
	return strictObject(data, &t.Unknown, (*plain)(t))
}

// cap is the form's line cap, or the default.
func (f Form) cap() int64 {
	if f.LineCap <= 0 {
		return defaultLineCap
	}
	return f.LineCap
}

// check is the row's shape beyond its keys (CheckProfile names the row): a string row is `unknown: <why>`, a place
// holds `{session}`, a kinds key is a usage kind. A typo in any of them would read as `unknown` in every request.
func (t Transcript) check() error {
	if err := checkUnknown("transcript", t.Unknown+t.Form.Unknown); err != nil {
		return err
	}
	if t.Unknown != "" {
		return nil // only a string row has no place; a string form still has one (R5)
	}
	if t.Place != "" && !strings.Contains(t.Place, "{session}") {
		return errors.New("transcript: place has no {session}")
	}
	for k := range t.Form.Kinds {
		if !slices.Contains(kindNames, k) {
			return fmt.Errorf("transcript: kinds key %q is not a usage kind", k)
		}
	}
	for _, k := range t.Form.InIncludes {
		if !slices.Contains(kindNames, k) {
			return fmt.Errorf("transcript: in_includes name %q is not a usage kind", k)
		}
	}
	if t.Children != "" && t.Root != "" {
		return errors.New("transcript: root beside children")
	}
	if t.Children != "" { // found reads the pattern with Glob, which reports a bad one only as an error nobody could name per request
		if _, err := filepath.Match(t.Children, ""); err != nil {
			return fmt.Errorf("transcript: children pattern: %w", err)
		}
	}
	return nil
}

// Count is one token count: N means something only when OK; a missing, negative, huge or non-integer value is not OK.
type Count struct {
	N  int64
	OK bool
}

func count(v any) Count {
	n, ok := v.(json.Number)
	if !ok {
		return Count{}
	}
	i, err := strconv.ParseInt(n.String(), 10, 64)
	return Count{i, err == nil && i >= 0 && i <= maxTokens}
}

// kindNames are the usage kinds a request carries; a kind the form does not name is `unknown` for every request.
// They are the journal's token kinds plus the total, which only a transcript gives (a journal row does not).
var kindNames = append(slices.Clone(journal.TokenKinds), "cache_write_total")

// Request is one model request after dedupe by key.
type Request struct {
	Key, At, Model, Speed string
	End                   string           // the time text of the request's LAST record of the file (== At with one record): the model writes one answer over its records, so its active interval runs to here (L-555LOQ)
	Tokens                map[string]Count // by kindNames
	Server                map[string]Count // server-tool counts by tool, or the profile's path with a not-OK count when the field is null or not an object (never 0); nil when the record has no such field: unknown, never 0
	Tools                 []string         // tool names called in the request's records
	Incomplete            string           // `incomplete: <field>=<value>` or ""
	Gaps                  []string         // price gaps the profile or the record leaves: a profile row it does not name (N2b)
}

// Read is one file: its requests, the person's message times, each tool call's time, and what it could not read.
type Read struct {
	Requests   []Request
	Humans     []string
	ToolAt     map[string]string // tool call id -> its record's time (a child's spawn time, N2)
	Spawns     []string          // ids of the calls of a spawn tool, each owed a child file
	Unread     int
	Unmeasured string
}

// Incomplete is the word every sum over this file carries when a line was not read (it may be a usage record).
func (r Read) Incomplete() string {
	if r.Unread == 0 {
		return ""
	}
	return fmt.Sprintf("incomplete: %d unread lines", r.Unread)
}

// Absent is the one word of a profile row the profile does not name (N2b, S2 of review t-10654LOQ): a price or a split
// that rests on the row is not measured, never a silent default (AR-27, AR-28: an unknown is never 0 and never passes).
func Absent(row string) string { return "profile names no " + row }

// AbsentPerson lists the rows the person-or-harness split rests on that the profile does not name: type, human, content
// and tool.result_type decide who spoke, not_person and person_origin who wrote it. Without one the split is a guess (F2).
func (f Form) AbsentPerson() (rows []string) {
	for _, r := range []struct {
		name string
		gone bool
	}{
		{"type", f.Type == ""}, {"human", f.Human == ""}, {"content", f.Content == ""},
		{"tool.result_type", f.Tool.Result == ""}, {"not_person", f.NotPerson == nil && f.Origin.Path == ""},
	} {
		if r.gone {
			rows = append(rows, r.name)
		}
	}
	return rows
}

// get walks a dotted path through decoded JSON objects; absent and null both read nil.
func get(v any, path string) any {
	v, _ = lookup(v, path)
	return v
}

// lookup is get that also says whether the path is present: a null value is present (R3: null usage is no absence).
func lookup(v any, path string) (any, bool) {
	for _, part := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok || path == "" {
			return nil, false
		}
		if v, ok = m[part]; !ok {
			return nil, false
		}
	}
	return v, true
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// blocks is the content blocks of a record; a plain string content has none.
func blocks(v any) (out []map[string]any) {
	list, _ := v.([]any)
	for _, b := range list {
		if m, ok := b.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// callBlocks is the blocks a tool call or result is read from: a list's objects, or the content that is itself one object.
func callBlocks(v any) []map[string]any {
	if m, ok := v.(map[string]any); ok {
		return []map[string]any{m}
	}
	return blocks(v)
}

// textOf is a tool result's text: a string, or the text parts of a block list.
func textOf(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	var parts []string
	for _, b := range blocks(v) {
		parts = append(parts, str(b["text"]))
	}
	return strings.Join(parts, "\n")
}

// readCappedLine returns one line without its line end; over is true for a line whose content is past lineCap bytes (its bytes
// dropped as they pass, so a 17 MB line costs no memory). A last line with no newline comes with io.EOF and the caller decides:
// scan leaves it (it is being written).
func readCappedLine(r *bufio.Reader, lineCap int64) (line []byte, over bool, err error) {
	for {
		chunk, err := r.ReadSlice('\n')
		if !over {
			if int64(len(line)+len(chunk)) > lineCap+2 { // content past the cap even with a CRLF line end
				over, line = true, nil
			} else {
				line = append(line, chunk...)
			}
		}
		if err != bufio.ErrBufferFull {
			if line = bytes.TrimRight(line, "\r\n"); int64(len(line)) > lineCap {
				over, line = true, nil
			}
			return line, over, err
		}
	}
}

// scan gives fn each record of the file up to its last newline; a line over the cap, not UTF-8 or not a JSON object
// is skipped and counted. It reads the file once, 0 model tokens.
func scan(path string, lineCap int64, fn func(map[string]any)) (unread int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	r := bufio.NewReaderSize(f, 1<<20)
	for {
		line, over, err := readCappedLine(r, lineCap)
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			return unread, err
		}
		if len(line) == 0 && !over {
			continue
		}
		rec, ok := decodeRecord(line)
		if over || !ok {
			unread++
			continue
		}
		fn(rec)
	}
}

func decodeRecord(line []byte) (rec map[string]any, ok bool) {
	if !utf8.Valid(line) {
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	err := dec.Decode(&rec)
	return rec, err == nil && rec != nil
}

// ReadTranscript reads one transcript file by the profile's form. Usage is read only from the form's fields; a
// missing field is `unknown` for that request, never 0.
func ReadTranscript(path string, f Form) (Read, error) {
	if f.Unknown != "" || f.Usage == "" {
		return Read{Unmeasured: "unmeasured: no usage form: " + f.Unknown}, nil
	}
	st := &reading{form: f, index: map[string]int{}, read: Read{ToolAt: map[string]string{}}}
	var err error
	st.read.Unread, err = scan(path, f.cap(), st.add)
	st.read.Unread += st.keyless
	if n := len(st.reqs); n > 0 { // an unpriced record with no request after it belongs to the last one
		st.reqs[n-1].Incomplete = cmp.Or(st.reqs[n-1].Incomplete, st.unpriced)
	} else if st.unpriced != "" { // a cost with no request to carry it: the file's sums are incomplete
		st.read.Unread++
	}
	st.read.Requests = st.reqs
	return st.read, err
}

type reading struct {
	form    Form
	read    Read
	reqs    []Request
	index   map[string]int
	keyless int
	// held are the calls written outside a usage record, and unpriced the gap of an unpriced record: both wait for the next request.
	held     []heldCall
	unpriced string
}

type heldCall struct{ name, id string }

func (st *reading) add(rec map[string]any) {
	f := st.form
	at := str(get(rec, f.At))
	content := get(rec, f.Content)
	m, one := content.(map[string]any)
	id := str(m[f.Tool.ID])
	_, again := st.read.ToolAt[id] // written before: its request has it already
	tools, answered := st.tools(content, at)
	if str(get(rec, f.Type)) == f.Human && !answered && !f.marked(rec) {
		st.read.Humans = append(st.read.Humans, at)
	}
	u, present := lookup(rec, f.Usage)
	// A harness whose content is one object writes a call before the usage record of the same request (N1 3).
	if one && !present && len(tools) > 0 && (id == "" || !again) {
		st.held = append(st.held, heldCall{tools[0], id})
	}
	switch u.(type) {
	case nil:
		if present {
			st.request(rec, at, tools) // a null usage is a request whose sums are incomplete, never no request
		}
	case map[string]any:
		st.request(rec, at, tools)
	default:
		st.keyless++ // usage of another shape: its tokens would vanish, so the line counts as unread
	}
	st.note(rec) // after the request: the gap is the NEXT request's
}

// note keeps the first unpriced pair seen since the last request.
func (st *reading) note(rec map[string]any) {
	for _, n := range st.form.Unpriced {
		if v := get(rec, n.Path); st.unpriced == "" && n.holds(v) {
			st.unpriced = gap(n.Path, fmt.Sprint(v))
		}
	}
}

// take gives the request what waited for it: the calls, now at its time, and an unpriced gap unless it has its own.
func (st *reading) take(q *Request) {
	for _, c := range st.held {
		q.Tools = append(q.Tools, c.name)
		st.read.ToolAt[c.id] = cmp.Or(q.At, st.read.ToolAt[c.id])
	}
	q.Incomplete = cmp.Or(q.Incomplete, st.unpriced)
	st.held, st.unpriced = nil, ""
}

// gap is the word of one field that keeps a request from being priced as listed.
func gap(path, got string) string {
	return "incomplete: " + path[strings.LastIndex(path, ".")+1:] + "=" + got
}

// tools lists the tool names a record calls, notes each call's time, and says whether it holds a tool result. A harness may
// write a call again in a later record with no time: the time read first stays.
func (st *reading) tools(content any, at string) (names []string, answered bool) {
	f := st.form
	for _, b := range callBlocks(content) {
		switch typ := str(b["type"]); {
		case typ == f.Tool.Result:
			answered = true
		case slices.Contains(f.Tool.Type, typ):
			names = append(names, str(b[f.Tool.Name]))
			id := str(b[f.Tool.ID])
			if st.read.ToolAt[id] == "" {
				st.read.ToolAt[id] = at
			}
			if slices.Contains(f.SpawnTools, str(b[f.Tool.Name])) && !slices.Contains(st.read.Spawns, id) {
				st.read.Spawns = append(st.read.Spawns, id)
			}
		}
	}
	return names, answered
}

// marked is true when the harness wrote the user record, not a person: a not_person pair matches, or person_origin's
// path is present and neither its value nor an item of its list reads as `equals` (an unknown future kind reads as the
// harness's). A person's record often has no origin (ruling L-430PKP, measured), so no positive rule exists and a record with none is judged by not_person alone.
// The error goes both ways: a harness record read as a person's splits a turn and moves a request to `no ticket`; a
// person's record read as the harness's joins two turns under the earlier label; the sums are unchanged either way.
func (f Form) marked(rec map[string]any) bool {
	for _, n := range f.NotPerson {
		if n.holds(get(rec, n.Path)) {
			return true
		}
	}
	v, present := lookup(rec, f.Origin.Path)
	values, ok := v.([]any)
	if !ok {
		values = []any{v}
	}
	return present && !slices.ContainsFunc(values, f.Origin.holds)
}

func (st *reading) request(rec map[string]any, at string, tools []string) {
	f := st.form
	model := str(get(rec, f.Model))
	for _, skip := range f.SkipModels {
		if model == skip {
			return
		}
	}
	q := Request{At: at, End: at, Model: model, Speed: str(get(rec, f.Speed)), Tools: tools, Tokens: map[string]Count{}}
	for _, k := range f.Key {
		if q.Key = str(get(rec, k)); q.Key != "" {
			break
		}
	}
	if q.Key == "" {
		st.keyless++ // a usage record that cannot be deduplicated is an unread line
		return
	}
	for _, kind := range kindNames {
		q.Tokens[kind] = count(get(rec, f.Kinds[kind]))
	}
	if f.Kinds["cache_write_1h"] == "" { // a harness with one kind of write: what the total leaves, unknown when either is
		q.Tokens["cache_write_1h"] = without(q.Tokens, "cache_write_total", []string{"cache_write"})
	}
	if len(f.InIncludes) > 0 {
		q.Tokens["in"] = without(q.Tokens, "in", f.InIncludes)
	}
	// An absent profile row means the profile does not say: the price carries the gap (N2b); a present [] declares none.
	if f.ServerTools == "" && f.Unpriced == nil {
		q.Gaps = append(q.Gaps, Absent("server_tools"))
	}
	if f.Neutral == nil {
		q.Gaps = append(q.Gaps, Absent("price_neutral"))
	}
	q.Server = serverCounts(rec, f.ServerTools)
	q.Incomplete = incomplete(rec, f.Neutral)
	if get(rec, f.Usage) == nil {
		q.Incomplete = gap(f.Usage, "null")
	}
	st.take(&q)
	st.keep(q)
}

// without is the count of kind with the kinds it includes taken out: an unknown part or a negative rest is not a count,
// never clipped and never 0.
func without(tok map[string]Count, kind string, included []string) Count {
	out := tok[kind]
	for _, k := range included {
		out = Count{out.N - tok[k].N, out.OK && tok[k].OK}
	}
	if !out.OK || out.N < 0 {
		return Count{}
	}
	return out
}

// serverCounts reads the server-tool counts at path: nil when the record has no such field; a null, string, number or list
// where the counts belong is the path with a not-OK count, never 0 uses.
func serverCounts(rec map[string]any, path string) map[string]Count {
	switch m, present := lookup(rec, path); m.(type) {
	case nil:
		if present { // a null is present (R3), not an absent key: never 0 uses (N2b 5, review t-10654LOQ F1)
			return map[string]Count{path: {}} // not a number: serverUses is the one writer of the word (F4)
		}
		return nil
	case map[string]any:
		out := map[string]Count{}
		for name, v := range m.(map[string]any) {
			out[name] = count(v)
		}
		return out
	}
	return map[string]Count{path: {}} // a string, number or list where the counts belong: never 0 uses (N2b 5)
}

// incomplete is the first price-neutral field with another value; a missing field is another value (`missing`).
func incomplete(rec map[string]any, fields []Neutral) string {
	for _, n := range fields {
		v := get(rec, n.Path)
		got := fmt.Sprint(v)
		ok := n.holds(v)
		if n.ItemType != "" {
			var types []string
			for _, b := range blocks(v) {
				types = append(types, str(b["type"]))
			}
			got = "[" + strings.Join(types, " ") + "]"
			ok = len(types) == 1 && types[0] == n.ItemType
		}
		if v == nil {
			got = "missing"
		}
		if !ok {
			return gap(n.Path, got)
		}
	}
	return ""
}

// keep is DEDUPE inside one file: one request per key, the record with the largest `out` wins, a tie keeps the
// earlier record; the tool names of every record of the key are kept (one block per record in a transcript).
func (st *reading) keep(q Request) {
	i, seen := st.index[q.Key]
	if !seen {
		st.index[q.Key] = len(st.reqs)
		st.reqs = append(st.reqs, q)
		return
	}
	old := st.reqs[i]
	q.At, q.End = cmp.Or(q.At, old.At), cmp.Or(q.End, old.End) // a record written again with no time takes no time away
	if q.Tokens["out"].OK && (!old.Tokens["out"].OK || q.Tokens["out"].N > old.Tokens["out"].N) {
		q.Tools = append(old.Tools, q.Tools...)
		st.reqs[i] = q
	} else {
		st.reqs[i].Tools = append(old.Tools, q.Tools...)
	}
	st.reqs[i].End = q.End // whichever record wins the dedupe, End is the last record's time (L-555LOQ: the first-record time lost 176 s of a demo run)
}

// Child is one subagent file under a main transcript; Why names what its `.meta.json` could not give.
type Child struct {
	Path      string
	ToolUseID string // the parent's tool call that spawned it: ReadTranscript(parent).ToolAt gives the spawn time
	Depth     int    // spawnDepth: 1 a child of the main session, 2 a child of a child
	Why       string
}

// Nameless is a child that answers some spawn call, which one is not known: its meta cannot be read, or it was found by
// `root`, which names no call, at depth 1 or more.
func (c Child) Nameless() bool { return c.Why != "" || c.ToolUseID == "" && c.Depth >= 1 }

// Found is the answer of Transcripts: the files, or one named word in Why (never an empty list read as zero use).
type Found struct {
	Main     string
	Children []Child
	Form     Form
	Why      string
	Met      bool // with a Why: a file that may be the session's was met and could not be used; false when none was
}

var (
	sessionID = regexp.MustCompile(`^(printed:)?[A-Za-z0-9._-]{1,128}$`)
	printedID = regexp.MustCompile(`^r-[0-9a-f]{8}$`) // journal.validID: the prefix and exactly 8 hex
)

// printedCommand is the factory command (the words after its name) whose own tool result holds a printed id: an id
// echoed in any other result matches nothing (the id names a line, not a session).
var printedCommand = []string{"free", "start"}

// validSession splits the asked id; ok is false for a form that could reach outside the place or is no printed id.
func validSession(session string) (id string, printed, ok bool) {
	id, printed = strings.CutPrefix(session, "printed:")
	ok = sessionID.MatchString(session) && !strings.Contains(id, "..") && strings.Trim(id, ".") != "" && (!printed || printedID.MatchString(id))
	return id, printed, ok
}

// Transcripts finds the transcript files of one session: every shipped profile is asked, and the first that finds them
// answers, so a plain terminal and an old record are read too. When none does, the word of the profile this session
// runs under stands alone; with no such profile each profile's word is named. Every unknown reads a named word in Why.
func Transcripts(s local.Store, session string, listed Listing) Found {
	id, printed, ok := validSession(session)
	if !ok {
		return Found{Why: "refused: session id"}
	}
	all, err := shipped(s)
	if err != nil {
		return Found{Why: "unknown: no profile: " + err.Error()}
	}
	mine, err := active(s)
	if err != nil {
		mine = profile{} // no profile or an error reads as none: no shipped ID is empty, so every word is named
	}
	own, words, met := "", []string(nil), false
	for _, p := range all {
		t := p.Transcript
		t.listed = listed
		f := t.find(id, printed)
		if f.Why == "" {
			return f
		}
		words, met = append(words, p.ID+": "+f.Why), met || f.Met
		if p.ID == mine.ID {
			own = f.Why
		}
	}
	return Found{Why: cmp.Or(own, strings.Join(words, "; "), "unknown: no profile is shipped"), Met: met}
}

// find is one profile's row asked for a checked id: a profile id by `place`, a `printed:<id>` by the one file whose own
// command result holds it.
func (t Transcript) find(id string, printed bool) Found {
	switch {
	case t.Unknown != "":
		return Found{Why: t.Unknown}
	case t.Place == "":
		return Found{Why: "unknown: not in profile"}
	case !strings.Contains(t.Place, "{session}"):
		return Found{Why: "unknown: place has no {session}"}
	case printed && t.Root != "": // the search would read every session of the place whole
		return Found{Why: "unknown: printed ids are not searched"}
	}
	files, base, skipped, why := t.candidates(id, printed, nil)
	if why != "" {
		return Found{Why: why, Met: len(files) > 0}
	}
	if printed {
		var unread []string
		files, unread = printedFiles(files, t.Form, id)
		// A candidate not read whole may hold the id: with fewer than two hits the answer is unknown, never one guess.
		if not := append(unread, skipped...); len(files) < 2 && len(not) > 0 {
			return Found{Why: fmt.Sprintf("unknown: %d transcripts not read whole: %s", len(not), strings.Join(not, ", ")), Met: true}
		}
	}
	if why := notOne(files); why != "" {
		return Found{Why: why, Met: len(files) > 0}
	}
	if t.Root != "" {
		return t.rooted(files[0], id)
	}
	return t.found(files[0], base)
}

// notOne is the word of a search that did not end in one file.
func notOne(files []string) string {
	switch len(files) {
	case 0:
		return "session not found"
	case 1:
		return ""
	}
	return fmt.Sprintf("ambiguous: %d", len(files))
}

// rooted is found for a profile with `root`: a file whose first record names another root (a subagent's, asked by its
// own id) stands for that root's file; the children are the other files of the place that name the main one.
func (t Transcript) rooted(file, id string) Found {
	root, ok := t.rootOf(file)
	if !ok { // which files are its children is not known, so one unnamed child carries the word
		return Found{Main: file, Form: t.Form, Children: []Child{{Why: "unknown: no root id in the first record"}}}
	}
	if root != id {
		files, _, _, why := t.candidates(root, false, nil)
		if why = cmp.Or(why, notOne(files)); why != "" {
			return Found{Why: why, Met: true}
		}
		file = files[0]
	}
	return Found{Main: file, Form: t.Form, Children: t.kin(file, root)}
}

// rootOf is the root id of a file's first record; ok is false when the line cannot be read or holds no usable id.
func (t Transcript) rootOf(file string) (string, bool) {
	rec, ok := firstRecord(file, t.Form.cap())
	id := str(get(rec, t.Root))
	_, printed, valid := validSession(id)
	return id, ok && valid && !printed
}

// kin are the other files of the place whose first record names root, in name order; a file whose first line cannot be
// read, or that resolves outside the place, is skipped.
func (t Transcript) kin(main, root string) (out []Child) {
	files, _, _, _ := t.candidates(root, true, func(f string) bool { // the pattern and the home folder were just used for this session
		rec, ok := firstRecord(f, t.Form.cap())
		return ok && f != main && str(get(rec, t.Root)) == root
	})
	slices.SortFunc(files, func(a, b string) int { return cmp.Compare(filepath.Base(a), filepath.Base(b)) })
	for _, f := range files {
		rec, _ := firstRecord(f, t.Form.cap())
		depth := count(get(rec, t.ChildDepth))
		if !depth.OK {
			depth.N = 0
		}
		out = append(out, Child{Path: f, Depth: int(depth.N)})
	}
	return out
}

// firstRecord reads the first whole line of a file and nothing after it.
func firstRecord(path string, lineCap int64) (rec map[string]any, ok bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer func() { ok = f.Close() == nil && ok }()
	line, over, err := readCappedLine(bufio.NewReader(f), lineCap)
	if err != nil || over {
		return nil, false
	}
	return decodeRecord(line)
}

// candidates are the files the place matches (every session for a printed id), each proved inside the place's folder.
// A match outside is refused for an exact id; in a printed search it is skipped and named, the rest still searched.
func (t Transcript) candidates(id string, printed bool, keep func(string) bool) (files []string, base string, skipped []string, why string) {
	pattern := t.Place
	if rest, ok := strings.CutPrefix(pattern, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, "", nil, "unknown: no home folder"
		}
		pattern = filepath.Join(home, rest)
	}
	every := strings.ReplaceAll(pattern, "{session}", "*")
	if printed {
		pattern = every
	} else {
		pattern = strings.ReplaceAll(pattern, "{session}", id)
	}
	base = filepath.Dir(pattern)
	if i := strings.IndexAny(pattern, "*?["); i >= 0 {
		base = filepath.Dir(pattern[:i+1])
	}
	matches, err := t.listed.match(every, pattern)
	if err != nil {
		return nil, "", nil, "unknown: place is not a pattern"
	}
	for _, m := range matches {
		switch {
		case keep != nil && !keep(m):
		case inside(base, m):
			files = append(files, m)
		case printed:
			skipped = append(skipped, filepath.Base(m)+" resolves outside the place")
		default:
			return []string{m}, "", nil, "refused: " + filepath.Base(m) + " resolves outside the place"
		}
	}
	return files, base, skipped, ""
}

// Listing is what each place matched for any session: one build lists the folders once for all its sessions.
type Listing map[string][]string

// match is the files of `every` (the place with `*` for the session) that `one` matches; a nil Listing keeps nothing.
func (l Listing) match(every, one string) (out []string, err error) {
	all, ok := l[every]
	if !ok {
		if all, err = filepath.Glob(every); err != nil {
			return nil, err
		}
		if l != nil {
			l[every] = all
		}
	}
	for _, file := range all {
		hit, err := filepath.Match(one, file)
		if err != nil {
			return nil, err
		}
		if hit {
			out = append(out, file)
		}
	}
	return out, nil
}

// inside is true when path, once links are followed, is a regular file under base (a link out, `..`: refused).
func inside(base, path string) bool {
	real, err := paths.Canon(path)
	root, err2 := paths.Canon(base)
	if err != nil || err2 != nil {
		return false
	}
	_, in, err := paths.Rel(root, real)
	info, err3 := os.Stat(real)
	return err == nil && in && err3 == nil && info.Mode().IsRegular()
}

// printedFiles keeps the files where a tool result of the factory command that started the request says so;
// unread names the files that could not be read whole and hold no hit (they may hold it).
func printedFiles(files []string, f Form, id string) (found, unread []string) {
	for _, file := range files {
		hit, n, err := holdsPrinted(file, f, id)
		switch {
		case hit:
			found = append(found, file)
		case err != nil || n > 0:
			unread = append(unread, filepath.Base(file))
		}
	}
	return found, unread
}

// holdsPrinted reads one file for the line only the starting print of this id holds: a held start lists the ids of other
// requests (L-612IMT), and a bare id there would tie a second session to them. unread and err say what it could not read.
func holdsPrinted(file string, f Form, id string) (hit bool, unread int, err error) {
	line := "request " + id + " started"
	asked := map[string]bool{}
	unread, err = scan(file, f.cap(), func(rec map[string]any) {
		for _, b := range blocks(get(rec, f.Content)) {
			switch typ := str(b["type"]); {
			case slices.Contains(f.Tool.Type, typ):
				asked[str(b[f.Tool.ID])] = runs(str(get(b, f.Tool.Command)), printedCommand)
			case typ == f.Tool.Result:
				hit = hit || asked[str(b[f.Tool.UseID])] && strings.Contains(textOf(b[f.Tool.Text]), line)
			}
		}
	})
	return hit, unread, err
}

// runs is true when a word of the command line is the factory command (its base name, `.exe` or not) followed by words;
// quotes go before the base name (R4: a Windows path with a space is quoted).
func runs(command string, words []string) bool {
	args := strings.Fields(command)
	for i, a := range args {
		a = strings.Trim(a, `"'`)
		name := strings.TrimSuffix(strings.ToLower(a[strings.LastIndexAny(a, `/\`)+1:]), ".exe")
		if name == "factory" && slices.Equal(args[i+1:min(len(args), i+1+len(words))], words) {
			return true
		}
	}
	return false
}

// found is the main file with its children (`children` pattern), each child read through its `.meta.json`.
func (t Transcript) found(main, base string) Found {
	out := Found{Main: main, Form: t.Form}
	if t.Children == "" {
		return out
	}
	stem := strings.TrimSuffix(main, ".jsonl")
	kids, err := filepath.Glob(strings.ReplaceAll(t.Children, "{stem}", stem))
	if err != nil { // check refuses a bad pattern at load; with no main file named, the word is Found's own (never the main dropped beside it)
		return Found{Why: "unknown: children pattern: " + err.Error(), Met: true}
	}
	for _, k := range kids {
		c := Child{Path: k}
		if !inside(base, k) {
			c.Why = "refused: child resolves outside the place"
		} else {
			c.ToolUseID, c.Depth, c.Why = readMeta(strings.TrimSuffix(k, ".jsonl") + ".meta.json")
		}
		out.Children = append(out.Children, c)
	}
	return out
}

// readCapped reads a host's file, 1 MiB at most. Follows a link, which package local's readers refuse.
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

// readMeta reads a child's spawn link; a missing or unreadable meta is a named unknown, never depth 0.
func readMeta(path string) (toolUseID string, depth int, why string) {
	data, err := readCapped(path)
	if err != nil {
		return "", 0, "unknown: no meta"
	}
	var m struct {
		ToolUseID  string `json:"toolUseId"`
		SpawnDepth int    `json:"spawnDepth"`
	}
	if json.Unmarshal(data, &m) != nil || m.ToolUseID == "" || m.SpawnDepth < 1 {
		return "", 0, "unknown: meta has no spawn"
	}
	return m.ToolUseID, m.SpawnDepth, ""
}
