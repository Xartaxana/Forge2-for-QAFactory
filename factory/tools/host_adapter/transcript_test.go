// card: L-430PKP (task t-10571LOQ, node N1 of the dashboard free cut; fix round AR-27, AR-28)

package hostadapter

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/testpkg"
)

// shipped loads the real claude-code row: the table reads the shipped form, so a wrong key in the data fails here.
func shippedForm(t *testing.T) Form {
	t.Helper()
	p, err := load(local.Store{Package: "../.."}, "claude-code")
	if err != nil || p.Transcript.Form.Usage == "" {
		t.Fatalf("shipped claude-code row: %v %+v", err, p.Transcript)
	}
	return p.Transcript.Form
}

// rec is one assistant record with usage; mut edits the record, its message and its usage before it is written.
func rec(key string, mut func(m, msg, u map[string]any)) string {
	u := map[string]any{"input_tokens": 1, "output_tokens": 5, "cache_read_input_tokens": 7, "cache_creation_input_tokens": 9,
		"cache_creation":  map[string]any{"ephemeral_5m_input_tokens": 5, "ephemeral_1h_input_tokens": 4},
		"server_tool_use": map[string]any{"web_search_requests": 2}, "service_tier": "standard", "inference_geo": "global",
		"iterations": []any{map[string]any{"type": "message"}}, "speed": "standard"}
	msg := map[string]any{"model": "m", "content": []any{}, "usage": u}
	m := map[string]any{"type": "assistant", "requestId": key, "timestamp": "t-" + key, "message": msg}
	if mut != nil {
		mut(m, msg, u)
	}
	b, err := json.Marshal(m)
	testpkg.Must(testpkg.Panics, err)
	return string(b)
}

// file writes the lines, each ended by a newline, then tail as is (a line still being written).
func file(t *testing.T, tail string, lines ...string) string {
	p := filepath.Join(t.TempDir(), "s.jsonl")
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"+tail), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// world is a home folder holding sessions s1 (with a depth-2 child), s2 and s3; Transcripts reads it by the shipped row.
func world(t *testing.T, files map[string][]string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	// no profile fits this session, whatever harness runs the tests (plan node B: the page works in a plain terminal)
	for _, k := range []string{"FACTORY_HOST_PROFILE", "CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID"} {
		t.Setenv(k, "")
	}
	for name, lines := range files {
		p := filepath.Join(home, ".claude", "projects", "p", name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// call and answer are a Bash call and its tool result, the two records a printed id is searched in.
func call(id, cmd string) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":"T1","message":{"content":[{"type":"tool_use","id":%q,"name":"Bash","input":{"command":%q}}]}}`, id, cmd)
}
func answer(id, text string) string {
	return fmt.Sprintf(`{"type":"user","message":{"content":[{"type":"tool_result","tool_use_id":%q,"content":%q}]}}`, id, text)
}

// add writes one more transcript into the world for one row and removes it when the row ends.
func add(t *testing.T, name string, lines ...string) {
	t.Helper()
	p := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p", name)
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { testpkg.Must(t, os.Remove(p)) })
}

// user is a user record; extra is raw JSON members added to it.
func user(at, extra string) string {
	return fmt.Sprintf(`{"type":"user","timestamp":%q,%s"message":{"role":"user","content":"x"}}`, at, extra)
}

// TestTranscript is the one table: each row is an input from outside (a transcript file, a session id, a profile row)
// and the one answer the reader gives; the world of sessions is built once and a row adds its own file to it.
// tests not written: "torn last line then taken after its newline" is the ordinary complete-line path (F6).
func TestTranscript(t *testing.T) {
	form := shippedForm(t)
	many := []string{}
	for i := range 35 {
		many = append(many, rec(fmt.Sprint("k", i), nil))
	}
	big := `{"x":"` + strings.Repeat("a", 17<<20) + `"}`
	setU := func(k string, v any) func(m, msg, u map[string]any) {
		return func(m, msg, u map[string]any) { u[k] = v }
	}
	// reads is a row that reads one file by the shipped form (or f) and prints what got says of it.
	reads := func(tail string, f *Form, got func(r Read) string, lines ...string) func(t *testing.T) string {
		return func(t *testing.T) string {
			ff := form
			if f != nil {
				ff = *f
			}
			r, err := ReadTranscript(file(t, tail, lines...), ff)
			if err != nil {
				t.Fatal(err)
			}
			return got(r)
		}
	}
	first := func(r Read) string { return r.Requests[0].Incomplete }
	humans := func(r Read) string { return fmt.Sprint(r.Humans, len(r.Requests)) }
	// none is the word when no profile finds the session and none fits this one: each profile's own.
	none := func(why string) string { return "claude-code: " + why + "; codex: unknown: no rollout read (N8)" }
	// finds is a row asking Transcripts for one session id: its Why, or its main file's name.
	finds := func(session string) func(t *testing.T) string {
		return func(t *testing.T) string {
			got := Transcripts(local.Store{Package: "../.."}, session)
			if got.Why != "" {
				return got.Why
			}
			return filepath.Base(got.Main)
		}
	}
	// withLink adds one link to a file outside the place, as a row's extra candidate.
	withLink := func(session string) func(t *testing.T) string {
		return func(t *testing.T) string {
			out := filepath.Join(t.TempDir(), "o.jsonl")
			if err := os.WriteFile(out, []byte(rec("k", nil)+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p", "link.jsonl")
			if err := os.Symlink(out, link); err != nil {
				t.Skip("no symlinks here:", err)
			}
			t.Cleanup(func() { testpkg.Must(t, os.Remove(link)) })
			return finds(session)(t)
		}
	}
	// poisoned adds a file with one non-UTF-8 line (and its start call), then asks for the session.
	poisoned := func(session string, lines ...string) func(t *testing.T) string {
		return func(t *testing.T) string {
			add(t, "bad.jsonl", append(lines, "{\"x\":\"\xff\"}")...)
			return finds(session)(t)
		}
	}
	start := []string{call("c1", "factory free start x"), answer("c1", "request r-ab12cd34 started")}
	world(t, map[string][]string{
		"s1.jsonl": append([]string{call("tu7", "ls")}, start...), "s1/subagents/agent-a.jsonl": {rec("k", nil)}, "s1/subagents/agent-a.meta.json": {`{"toolUseId":"tu7","spawnDepth":2,"agentType":"x"}`},
		"s2.jsonl": {call("c9", "cat notes"), answer("c9", "request r-ab12cd34 started")}, "s4.jsonl": start,
		"s5.jsonl": {call("c3", `C:/f/bin/windows-amd64/factory.exe free start x`), answer("c3", "request r-0000cccc started")},
		"s6.jsonl": {call("c4", "factory free start x"), answer("c4", "request r-1111aaaa2 started")},
		"s7.jsonl": {call("c5", "myfactory free start x"), answer("c5", "request r-2222bbbb started")},
		"s8.jsonl": {call("c6", `"C:/Program Files/f/factory.exe" free start x`), answer("c6", "request r-3333dddd started")},
		"s9.jsonl": {call("c7", `C:\f\factory.exe free start x`), answer("c7", "request r-5555ffff started")},
	})
	rows := []struct {
		name, exp string
		run       func(t *testing.T) string
	}{
		{"35 requests, 5m/1h split, server tools", "35 5 4 9 2 [] []", reads("", nil, func(r Read) string {
			q := r.Requests[34]
			return fmt.Sprint(len(r.Requests), q.Tokens["cache_write"], q.Tokens["cache_write_1h"], q.Tokens["cache_write_total"], q.Server["web_search_requests"], []string{q.Incomplete}, []string{r.Incomplete()})
		}, many...)},
		{"larger out wins, a tie keeps the earlier", "2 9 [t-b]", reads("", nil, func(r Read) string {
			return fmt.Sprint(len(r.Requests), r.Requests[0].Tokens["out"], []string{r.Requests[1].At})
		}, rec("a", nil), rec("a", setU("output_tokens", 9)), rec("b", nil), rec("b", func(m, msg, u map[string]any) { m["timestamp"] = "later" }))},
		// Expected from the card L-555LOQ: End is the last record's time whichever record wins the dedupe (the 2nd, out 9, wins: At x2); one record: End = At.
		{"End is the last record of the key", "[x2 x3 x4 x4]", reads("", nil, func(r Read) string {
			return fmt.Sprint([]string{r.Requests[0].At, r.Requests[0].End, r.Requests[1].At, r.Requests[1].End})
		}, rec("a", func(m, msg, u map[string]any) { m["timestamp"] = "x1" }), rec("a", func(m, msg, u map[string]any) { m["timestamp"] = "x2"; u["output_tokens"] = 9 }),
			rec("a", func(m, msg, u map[string]any) { m["timestamp"] = "x3" }), rec("b", func(m, msg, u map[string]any) { m["timestamp"] = "x4" }))},
		{"synthetic is no request", "0", reads("", nil, func(r Read) string { return fmt.Sprint(len(r.Requests)) }, rec("a", func(m, msg, u map[string]any) { msg["model"] = "<synthetic>" }))},
		{"missing 1h is unknown, not 0", "unknown 5", reads("", nil, func(r Read) string {
			return fmt.Sprint(r.Requests[0].Tokens["cache_write_1h"], r.Requests[0].Tokens["cache_write"])
		}, rec("a", func(m, msg, u map[string]any) {
			delete(u["cache_creation"].(map[string]any), "ephemeral_1h_input_tokens")
		}))},
		{"total only", "unknown unknown 9", reads("", nil, func(r Read) string {
			q := r.Requests[0].Tokens
			return fmt.Sprint(q["cache_write"], q["cache_write_1h"], q["cache_write_total"])
		}, rec("a", func(m, msg, u map[string]any) { delete(u, "cache_creation") }))},
		{"tier", "incomplete: service_tier=priority", reads("", nil, first, rec("a", setU("service_tier", "priority")))},
		{"geo", "incomplete: inference_geo=us", reads("", nil, first, rec("a", setU("inference_geo", "us")))},
		{"iterations", "incomplete: iterations=[message compaction]", reads("", nil, first, rec("a", setU("iterations", []any{map[string]any{"type": "message"}, map[string]any{"type": "compaction"}})))},
		{"form unknown", "unmeasured: no usage form: unknown: none", reads("", &Form{Unknown: "unknown: none"}, func(r Read) string { return r.Unmeasured }, rec("a", nil))},
		{"10^13, negative, string", "unknown unknown unknown", reads("", nil, func(r Read) string {
			return fmt.Sprint(r.Requests[0].Tokens["out"], r.Requests[1].Tokens["out"], r.Requests[2].Tokens["out"])
		}, rec("a", setU("output_tokens", int64(10_000_000_000_000))), rec("b", setU("output_tokens", -1)), rec("c", setU("output_tokens", "5")))},
		{"torn last line", "1 0", reads(`{"requestId":"torn","mess`, nil, func(r Read) string { return fmt.Sprint(len(r.Requests), r.Unread) }, rec("a", nil))},
		{"17 MB line and non-UTF-8 line", "2 2 [incomplete: 2 unread lines]", reads("", nil, func(r Read) string {
			return fmt.Sprint(len(r.Requests), r.Unread, []string{r.Incomplete()})
		}, rec("a", nil), big, "{\"x\":\"\xff\xfe\"}", rec("b", nil))},
		{"fixture shape", "1 9 [Bash Read] 1 [2026-12-19T10:00:02Z]", func(t *testing.T) string {
			r, err := ReadTranscript("testdata/transcripts/shape.jsonl", form)
			if err != nil || len(r.Requests) != 1 {
				t.Fatalf("%+v %v", r, err)
			}
			return fmt.Sprint(len(r.Requests), r.Requests[0].Tokens["out"].N, r.Requests[0].Tools, len(r.Humans), []string{r.ToolAt["tu2"]})
		}},
		// R1 (ruling L-430PKP): a person's message is a user record, no tool result, matching no not_person pair, and
		// with origin.kind either absent or human; any other kind, an unknown one included, is the harness's.
		{"isMeta is no person", "[t0] 2", reads("", nil, humans, user("t0", ""), rec("a", nil), user("t2", `"isMeta":true,`), rec("b", nil))},
		{"isCompactSummary is no person", "[t0] 1", reads("", nil, humans, user("t0", ""), user("t1", `"isCompactSummary":true,`), rec("a", nil))},
		{"isSidechain is no person", "[t0] 1", reads("", nil, humans, user("t0", ""), user("t1", `"isSidechain":true,`), rec("a", nil))},
		{"isMeta false is a person", "[t0 t1] 0", reads("", nil, humans, user("t0", ""), user("t1", `"isMeta":false,`))},
		{"task-notification mid-turn is no person", "[t0] 2", reads("", nil, humans, user("t0", ""), rec("a", nil), user("t2", `"origin":{"kind":"task-notification"},`), rec("b", nil))},
		{"unknown origin kind is no person", "[t0] 0", reads("", nil, humans, user("t0", ""), user("t1", `"origin":{"kind":"later-kind"},`))},
		{"no origin and origin human are persons", "[t0 t1] 0", reads("", nil, humans, user("t0", ""), user("t1", `"origin":{"kind":"human"},`))},
		// N2 F3: a call of the profile's spawn tool is listed, so a spawn with no child file can be named.
		{"spawn tool call is listed", "[tuA]", reads("", nil, func(r Read) string { return fmt.Sprint(r.Spawns) }, rec("a", func(m, msg, u map[string]any) {
			msg["content"] = []any{map[string]any{"type": "tool_use", "id": "tuA", "name": "Task"}, map[string]any{"type": "tool_use", "id": "tuB", "name": "Read"}}
		}))},
		// R3: a null usage is a request whose sums are incomplete, never no request.
		{"usage null", "1 unknown [incomplete: usage=null]", reads("", nil, func(r Read) string {
			if len(r.Requests) == 0 {
				return "0 requests"
			}
			return fmt.Sprint(len(r.Requests), r.Requests[0].Tokens["out"], []string{r.Requests[0].Incomplete})
		}, rec("a", func(m, msg, u map[string]any) { msg["usage"] = nil }))},
		// B3: a missing server_tool_use is unknown (nil), an empty one is a fact; usage of another shape is an unread line.
		{"server tools missing is nil", "true", reads("", nil, func(r Read) string { return fmt.Sprint(r.Requests[0].Server == nil) }, rec("a", func(m, msg, u map[string]any) { delete(u, "server_tool_use") }))},
		{"server tools empty is a fact", "false", reads("", nil, func(r Read) string { return fmt.Sprint(r.Requests[0].Server == nil) }, rec("a", setU("server_tool_use", map[string]any{})))},
		{"usage not an object", "0 [incomplete: 2 unread lines]", reads("", nil, func(r Read) string { return fmt.Sprint(len(r.Requests), []string{r.Incomplete()}) },
			rec("a", func(m, msg, u map[string]any) { msg["usage"] = "x" }), rec("b", func(m, msg, u map[string]any) { msg["usage"] = []any{} }))},
		// Transcripts: ids, children, places.
		{"profile id", "s1.jsonl", finds("s1")},
		{"..", "refused: session id", finds("../x")},
		{"printed id in the two files that started it", none("ambiguous: 2"), finds("printed:r-ab12cd34")},
		{"printed id nobody printed", none("session not found"), finds("printed:r-ffff0000")},
		{"printed id with a space", "refused: session id", finds("printed:r-ab 12")},
		{"unknown profile id", none("session not found"), finds("nope")},
		{"F1 windows .exe command", "s5.jsonl", finds("printed:r-0000cccc")},
		{"F1 prefix of an id is no id", "refused: session id", finds("printed:r-ab")},
		{"F1 id inside a longer token", none("session not found"), finds("printed:r-1111aaaa")},
		{"F1 other command name", none("session not found"), finds("printed:r-2222bbbb")},
		{"R4 quoted path with a space", "s8.jsonl", finds("printed:r-3333dddd")},
		{"R4 backslash path", "s9.jsonl", finds("printed:r-5555ffff")},
		// B1: a file not read whole may hold the id: unknown, never one guessed match.
		{"B1 one hit and a file not read", none("unknown: 1 transcripts not read whole: bad.jsonl"), poisoned("printed:r-0000cccc", call("c1", "ls"))},
		{"B1 no hit and a file not read", none("unknown: 1 transcripts not read whole: bad.jsonl"), poisoned("printed:r-ffff0000")},
		// F5: one link out is skipped and named, the rest are still searched; an exact id still refuses.
		{"F5 printed, one hit and a link", none("unknown: 1 transcripts not read whole: link.jsonl resolves outside the place"), withLink("printed:r-0000cccc")},
		{"F5 printed, two hits and a link", none("ambiguous: 2"), withLink("printed:r-ab12cd34")},
		{"link out of the place", none("refused: link.jsonl resolves outside the place"), withLink("link")},
		{"child at depth 2", "s1.jsonl", func(t *testing.T) string {
			f := Transcripts(local.Store{Package: "../.."}, "s1")
			r := testpkg.Ok(ReadTranscript(f.Main, f.Form))(t)
			if len(f.Children) != 1 || f.Children[0].Depth != 2 || f.Children[0].ToolUseID != "tu7" || r.ToolAt["tu7"] != "T1" {
				t.Fatalf("child: %+v %v", f.Children, r.ToolAt)
			}
			return filepath.Base(f.Main)
		}},
		{"row absent", none("unknown: not in profile"), func(t *testing.T) string {
			return Transcripts(local.Store{Package: testpkg.Profile(t, "claude-code", func(m map[string]any) { delete(m, "transcript") })}, "s1").Why
		}},
		{"the word of the profile this session runs under stands alone", "unknown: no rollout read (N8)", func(t *testing.T) string {
			t.Setenv("FACTORY_HOST_PROFILE", "codex")
			return Transcripts(local.Store{Package: "../.."}, "nope").Why
		}},
		// F4: CheckProfile names a row that would read as unknown in every request.
		{"F4 shipped row", "<nil>", func(t *testing.T) string { return fmt.Sprint(CheckProfile("../..", "claude-code")) }},
		{"F4 kinds typo", `transcript: kinds key "inn" is not a usage kind`, func(t *testing.T) string {
			return CheckProfile(testpkg.Profile(t, "claude-code", func(m map[string]any) {
				m["transcript"].(map[string]any)["form"].(map[string]any)["kinds"].(map[string]any)["inn"] = "x"
			}), "claude-code").Error()
		}},
		{"F4 place without {session}", "transcript: place has no {session}", func(t *testing.T) string {
			return CheckProfile(testpkg.Profile(t, "claude-code", func(m map[string]any) { m["transcript"].(map[string]any)["place"] = "~/x/*.jsonl" }), "claude-code").Error()
		}},
		{"R5 string form does not skip the place", "transcript: place has no {session}", func(t *testing.T) string {
			return fmt.Sprint(CheckProfile(testpkg.Profile(t, "claude-code", func(m map[string]any) {
				m["transcript"].(map[string]any)["place"] = "~/x/*.jsonl"
				m["transcript"].(map[string]any)["form"] = "unknown: x"
			}), "claude-code"))
		}},
		{"F4 children pattern", `transcript: children pattern: syntax error in pattern`, func(t *testing.T) string {
			return CheckProfile(testpkg.Profile(t, "claude-code", func(m map[string]any) { m["transcript"].(map[string]any)["children"] = "{stem}/[x" }), "claude-code").Error()
		}},
		{"F4 string row not unknown", "transcript: a string row must be `unknown: <tried>` with something tried", func(t *testing.T) string {
			return CheckProfile(testpkg.Profile(t, "claude-code", func(m map[string]any) { m["transcript"] = "none" }), "claude-code").Error()
		}},
		{"R1 nothing tried", "transcript: a string row must be `unknown: <tried>` with something tried", func(t *testing.T) string {
			return fmt.Sprint(CheckProfile(testpkg.Profile(t, "claude-code", func(m map[string]any) { m["transcript"] = "unknown: " }), "claude-code"))
		}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if got := row.run(t); got != row.exp {
				t.Errorf("got %q, want %q", got, row.exp)
			}
		})
	}
}

// Expected from: review t-10597LOQ F3: a line is over the cap when its content is, whatever its line end.
func TestReadCappedLineCap(t *testing.T) {
	for _, c := range []struct{ in, want string }{{"123456789\n", "123456789"}, {"1234567890\n", "1234567890"}, {"12345678901\n", ""}, {"1234567890\r\n", "1234567890"}, {"12345678901", ""}, {"123456789", "123456789"}} {
		line, over, err := readCappedLine(bufio.NewReaderSize(strings.NewReader(c.in), 16), 10)
		if err != nil && err != io.EOF || string(line) != c.want || over != (c.want == "") {
			t.Errorf("%q: %q over %v", c.in, line, over)
		}
	}
}

// Expected from: review t-10597LOQ F5: the journal's `tokens` names every kind of TokenKinds, which a transcript's
// usage is read by.
func TestTokenKinds(t *testing.T) {
	var got []string // from the tags, so a kind added to journal.Tokens alone goes red too
	for f := range reflect.TypeFor[journal.Tokens]().Fields() {
		if tag := strings.Split(f.Tag.Get("json"), ",")[0]; tag != "usage_scope_launch" { // the scope marker is no kind
			got = append(got, tag)
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(journal.TokenKinds))) {
		t.Errorf("journal tokens %v, kinds %v", got, journal.TokenKinds)
	}
}

// String prints a count for the tests that fmt.Sprint a request's Tokens: `unknown` for a not-OK count. It lives here, not in
// transcript.go, because no code of the binary prints a Count (go-dead, task t-10685LOQ).
func (c Count) String() string {
	if !c.OK {
		return "unknown"
	}
	return strconv.FormatInt(c.N, 10)
}
