// card: t-10571LOQ (node N1 of the dashboard free cut: transcript reader; C4-5, C4-9 READ)

package hostadapter

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"factory/tools/local"
)

// maxTokens is the largest count read as a fact (price.py MAX_TOKENS); a bigger one is `unknown`, never clipped (AR-28).
const maxTokens = 1_000_000_000_000

// Neutral is one price-neutral field of a usage record: the value (or, for a list, the one item type) that lets a
// request be priced as listed; any other value makes that request `incomplete: <field>=<value>`.
type Neutral struct {
	Path     string `json:"path"`
	Equals   string `json:"equals,omitempty"`
	ItemType string `json:"item_type,omitempty"`
}

// ToolForm names the content blocks a tool call leaves: the call (id, tool name, command text) and its result.
type ToolForm struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Command string `json:"command"`
	Result  string `json:"result_type"`
	UseID   string `json:"result_id"`
	Text    string `json:"result_text"`
}

// Form is where a harness keeps each usage field inside one transcript record: dotted paths, one data row.
type Form struct {
	Unknown     string            `json:"-"` // `unknown: <tried>` when the profile writes the form as a string
	Key         []string          `json:"request_key"`
	At          string            `json:"at"`
	Type        string            `json:"type"`
	Human       string            `json:"human"`
	Content     string            `json:"content"`
	Model       string            `json:"model"`
	Speed       string            `json:"speed"`
	Usage       string            `json:"usage"`
	Kinds       map[string]string `json:"kinds"`
	ServerTools string            `json:"server_tools"`
	Neutral     []Neutral         `json:"price_neutral"`
	SkipModels  []string          `json:"skip_models"`
	Tool        ToolForm          `json:"tool"`
	LineCap     int64             `json:"line_cap_bytes"`
}

// Transcript is the profile's `transcript` row: where the files are and how a record reads; or one `unknown: <why>`.
type Transcript struct {
	Unknown  string `json:"-"`
	Place    string `json:"place"`    // `{session}` is the id; `~/` is the user's home folder
	Children string `json:"children"` // `{stem}` is the main file's path without `.jsonl`
	Form     Form   `json:"form"`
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

func (f *Form) UnmarshalJSON(data []byte) error {
	type plain Form
	return strictObject(data, &f.Unknown, (*plain)(f))
}

func (t *Transcript) UnmarshalJSON(data []byte) error {
	type plain Transcript
	return strictObject(data, &t.Unknown, (*plain)(t))
}

// Count is one token count: N means something only when OK; a missing, negative, huge or non-integer value is not OK.
type Count struct {
	N  int64
	OK bool
}

func (c Count) String() string {
	if !c.OK {
		return "unknown"
	}
	return strconv.FormatInt(c.N, 10)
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
var kindNames = []string{"in", "out", "cache_read", "cache_write", "cache_write_1h", "cache_write_total"}

// Request is one model request after dedupe by key.
type Request struct {
	Key, At, Model, Speed string
	Tokens                map[string]Count // by kindNames
	Server                map[string]Count // server-tool counts by tool
	Tools                 []string         // tool names called in the request's records
	Incomplete            string           // `incomplete: <field>=<value>` or ""
}

// Read is one file: its requests, the person's message times, each tool call's time, and what it could not read.
type Read struct {
	Requests   []Request
	Humans     []string
	ToolAt     map[string]string // tool call id -> its record's time (a child's spawn time, N2)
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

// get walks a dotted path through decoded JSON objects.
func get(v any, path string) any {
	for _, part := range strings.Split(path, ".") {
		m, ok := v.(map[string]any)
		if !ok || path == "" {
			return nil
		}
		v = m[part]
	}
	return v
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

// readCappedLine returns one line without its newline; over is true for a line past the cap (its bytes dropped as they
// pass, so a 17 MB line costs no memory). A last line with no newline is being written: it is never taken (EOF).
func readCappedLine(r *bufio.Reader, lineCap int64) (line []byte, over bool, err error) {
	for {
		chunk, err := r.ReadSlice('\n')
		if !over {
			if int64(len(line)+len(chunk)) > lineCap+1 {
				over, line = true, nil
			} else {
				line = append(line, chunk...)
			}
		}
		if err != bufio.ErrBufferFull {
			return bytes.TrimRight(line, "\r\n"), over, err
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
	defer f.Close()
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
	if f.LineCap <= 0 {
		f.LineCap = 1 << 24
	}
	var err error
	st.read.Unread, err = scan(path, f.LineCap, st.add)
	st.read.Unread += st.keyless
	st.read.Requests = st.reqs
	return st.read, err
}

type reading struct {
	form    Form
	read    Read
	reqs    []Request
	index   map[string]int
	keyless int
}

func (st *reading) add(rec map[string]any) {
	f := st.form
	at := str(get(rec, f.At))
	content := get(rec, f.Content)
	var tools []string
	human := str(get(rec, f.Type)) == f.Human
	for _, b := range blocks(content) {
		if str(b["type"]) == f.Tool.Result {
			human = false
		}
		if str(b["type"]) == f.Tool.Type {
			tools = append(tools, str(b[f.Tool.Name]))
			st.read.ToolAt[str(b[f.Tool.ID])] = at
		}
	}
	if human {
		st.read.Humans = append(st.read.Humans, at)
	}
	if _, ok := get(rec, f.Usage).(map[string]any); ok {
		st.request(rec, at, tools)
	}
}

func (st *reading) request(rec map[string]any, at string, tools []string) {
	f := st.form
	model := str(get(rec, f.Model))
	for _, skip := range f.SkipModels {
		if model == skip {
			return
		}
	}
	q := Request{At: at, Model: model, Speed: str(get(rec, f.Speed)), Tools: tools, Tokens: map[string]Count{}, Server: map[string]Count{}}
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
	if m, ok := get(rec, f.ServerTools).(map[string]any); ok {
		for name, v := range m {
			q.Server[name] = count(v)
		}
	}
	q.Incomplete = incomplete(rec, f.Neutral)
	st.keep(q)
}

// incomplete is the first price-neutral field with another value; a missing field is another value (`missing`).
func incomplete(rec map[string]any, fields []Neutral) string {
	for _, n := range fields {
		v := get(rec, n.Path)
		got := fmt.Sprint(v)
		ok := v != nil && got == n.Equals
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
			return "incomplete: " + n.Path[strings.LastIndex(n.Path, ".")+1:] + "=" + got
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
	if q.Tokens["out"].OK && (!old.Tokens["out"].OK || q.Tokens["out"].N > old.Tokens["out"].N) {
		q.Tools = append(old.Tools, q.Tools...)
		st.reqs[i] = q
		return
	}
	st.reqs[i].Tools = append(old.Tools, q.Tools...)
}

// Child is one subagent file under a main transcript; Why names what its `.meta.json` could not give.
type Child struct {
	Path      string
	ToolUseID string // the parent's tool call that spawned it: ReadTranscript(parent).ToolAt gives the spawn time
	Depth     int    // spawnDepth: 1 a child of the main session, 2 a child of a child
	Why       string
}

// Found is the answer of Transcripts: the files, or one named word in Why (never an empty list read as zero use).
type Found struct {
	Main     string
	Children []Child
	Form     Form
	Why      string
}

var (
	sessionID = regexp.MustCompile(`^(printed:)?[A-Za-z0-9._-]{1,128}$`)
	printedID = regexp.MustCompile(`^(r|e)-[0-9a-f]{1,64}$`)
)

// printedCommands is the factory command whose own tool result holds a printed id, by the id's prefix: an id echoed
// in any other result matches nothing (the id names a line, not a session).
var printedCommands = map[string]string{"r-": "factory free start", "e-": "factory collect path"}

// Transcripts finds the transcript files of one session by the active profile's row: a profile id by `place`, a
// `printed:<id>` by the one file whose own command result holds it. Every unknown reads a named word in Why.
func Transcripts(s local.Store, session string) Found {
	p, _, err := active(s)
	if err != nil {
		return Found{Why: "unknown: no active profile: " + err.Error()}
	}
	t := p.Transcript
	switch {
	case t.Unknown != "":
		return Found{Why: t.Unknown}
	case t.Place == "":
		return Found{Why: "unknown: not in profile"}
	case !strings.Contains(t.Place, "{session}"):
		return Found{Why: "unknown: place has no {session}"}
	}
	id, printed := strings.CutPrefix(session, "printed:")
	if !sessionID.MatchString(session) || strings.Contains(id, "..") || strings.Trim(id, ".") == "" || printed && !printedID.MatchString(id) {
		return Found{Why: "refused: session id"}
	}
	files, base, why := t.candidates(id, printed)
	if why != "" {
		return Found{Why: why}
	}
	if printed {
		files = printedFiles(files, t.Form, id)
	}
	switch len(files) {
	case 0:
		return Found{Why: "session not found"}
	case 1:
		return t.found(files[0], base)
	}
	return Found{Why: fmt.Sprintf("ambiguous: %d", len(files))}
}

// candidates are the files the place matches (every session for a printed id), each proved inside the place's folder.
func (t Transcript) candidates(id string, printed bool) (files []string, base, why string) {
	pattern := t.Place
	if printed {
		pattern = strings.ReplaceAll(pattern, "{session}", "*")
	} else {
		pattern = strings.ReplaceAll(pattern, "{session}", id)
	}
	if rest, ok := strings.CutPrefix(pattern, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, "", "unknown: no home folder"
		}
		pattern = filepath.Join(home, rest)
	}
	base = filepath.Dir(pattern)
	if i := strings.IndexAny(pattern, "*?["); i >= 0 {
		base = filepath.Dir(pattern[:i+1])
	}
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, "", "unknown: place is not a pattern"
	}
	for _, m := range matches {
		if !inside(base, m) {
			return nil, "", "refused: " + filepath.Base(m) + " resolves outside the place"
		}
		files = append(files, m)
	}
	return files, base, ""
}

// inside is true when path, once links are followed, is a regular file under base (a link out, `..`: refused).
func inside(base, path string) bool {
	real, err := filepath.EvalSymlinks(path)
	root, err2 := filepath.EvalSymlinks(base)
	if err != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(root, real)
	info, err3 := os.Stat(real)
	return err == nil && err3 == nil && info.Mode().IsRegular() && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// printedFiles keeps the files where a tool result of the factory command that writes this id's line holds the id.
func printedFiles(files []string, f Form, id string) (found []string) {
	command := printedCommands[id[:2]]
	for _, file := range files {
		asked, hit := map[string]bool{}, false
		_, _ = scan(file, max(f.LineCap, 1<<24), func(rec map[string]any) {
			for _, b := range blocks(get(rec, f.Content)) {
				switch str(b["type"]) {
				case f.Tool.Type:
					asked[str(b[f.Tool.ID])] = strings.Contains(str(get(b, f.Tool.Command)), command)
				case f.Tool.Result:
					hit = hit || asked[str(b[f.Tool.UseID])] && strings.Contains(textOf(b[f.Tool.Text]), id)
				}
			}
		})
		if hit {
			found = append(found, file)
		}
	}
	return found
}

// found is the main file with its children (`children` pattern), each child read through its `.meta.json`.
func (t Transcript) found(main, base string) Found {
	out := Found{Main: main, Form: t.Form}
	if t.Children == "" {
		return out
	}
	stem := strings.TrimSuffix(main, ".jsonl")
	kids, _ := filepath.Glob(strings.ReplaceAll(t.Children, "{stem}", stem))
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

// readMeta reads a child's spawn link; a missing or unreadable meta is a named unknown, never depth 0.
func readMeta(path string) (toolUseID string, depth int, why string) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, "unknown: no meta"
	}
	defer f.Close()
	var m struct {
		ToolUseID  string `json:"toolUseId"`
		SpawnDepth int    `json:"spawnDepth"`
	}
	if json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&m) != nil || m.ToolUseID == "" || m.SpawnDepth < 1 {
		return "", 0, "unknown: meta has no spawn"
	}
	return m.ToolUseID, m.SpawnDepth, ""
}
