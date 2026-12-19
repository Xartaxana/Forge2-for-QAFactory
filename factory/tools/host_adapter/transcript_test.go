// card: t-10571LOQ (node N1 of the dashboard free cut)

package hostadapter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
)

// shipped loads the real claude-code row: the table reads the shipped form, so a wrong key in the data fails here.
func shipped(t *testing.T) Form {
	t.Helper()
	p, _, err := load(local.Store{Package: "../.."}, "claude-code")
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
	b, _ := json.Marshal(m)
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

func TestReadTranscript(t *testing.T) {
	form := shipped(t)
	many := []string{}
	for i := range 35 {
		many = append(many, rec(fmt.Sprint("k", i), nil))
	}
	big := `{"x":"` + strings.Repeat("a", 17<<20) + `"}`
	setU := func(k string, v any) func(m, msg, u map[string]any) {
		return func(m, msg, u map[string]any) { u[k] = v }
	}
	rows := []struct {
		name, tail, exp string
		lines           []string
		f               *Form
		got             func(r Read) string
	}{
		{"35 requests, 5m/1h split, server tools", "", "35 5 4 9 2 [] []", many, nil, func(r Read) string {
			q := r.Requests[34]
			return fmt.Sprint(len(r.Requests), q.Tokens["cache_write"], q.Tokens["cache_write_1h"], q.Tokens["cache_write_total"], q.Server["web_search_requests"], []string{q.Incomplete}, []string{r.Incomplete()})
		}},
		{"larger out wins, a tie keeps the earlier", "", "2 9 [t-b]", []string{rec("a", nil), rec("a", setU("output_tokens", 9)), rec("b", nil), rec("b", func(m, msg, u map[string]any) { m["timestamp"] = "later" })}, nil, func(r Read) string {
			return fmt.Sprint(len(r.Requests), r.Requests[0].Tokens["out"], []string{r.Requests[1].At})
		}},
		{"synthetic is no request", "", "0", []string{rec("a", func(m, msg, u map[string]any) { msg["model"] = "<synthetic>" })}, nil, func(r Read) string { return fmt.Sprint(len(r.Requests)) }},
		{"missing 1h is unknown, not 0", "", "unknown 5", []string{rec("a", func(m, msg, u map[string]any) {
			delete(u["cache_creation"].(map[string]any), "ephemeral_1h_input_tokens")
		})}, nil, func(r Read) string {
			return fmt.Sprint(r.Requests[0].Tokens["cache_write_1h"], r.Requests[0].Tokens["cache_write"])
		}},
		{"total only", "", "unknown unknown 9", []string{rec("a", func(m, msg, u map[string]any) { delete(u, "cache_creation") })}, nil, func(r Read) string {
			q := r.Requests[0].Tokens
			return fmt.Sprint(q["cache_write"], q["cache_write_1h"], q["cache_write_total"])
		}},
		{"tier", "", "incomplete: service_tier=priority", []string{rec("a", setU("service_tier", "priority"))}, nil, func(r Read) string { return r.Requests[0].Incomplete }},
		{"geo", "", "incomplete: inference_geo=us", []string{rec("a", setU("inference_geo", "us"))}, nil, func(r Read) string { return r.Requests[0].Incomplete }},
		{"iterations", "", "incomplete: iterations=[message compaction]", []string{rec("a", setU("iterations", []any{map[string]any{"type": "message"}, map[string]any{"type": "compaction"}}))}, nil, func(r Read) string { return r.Requests[0].Incomplete }},
		{"form unknown", "", "unmeasured: no usage form: unknown: none", []string{rec("a", nil)}, &Form{Unknown: "unknown: none"}, func(r Read) string { return r.Unmeasured }},
		{"10^13, negative, string", "", "unknown unknown unknown", []string{rec("a", setU("output_tokens", int64(10_000_000_000_000))), rec("b", setU("output_tokens", -1)), rec("c", setU("output_tokens", "5"))}, nil, func(r Read) string {
			return fmt.Sprint(r.Requests[0].Tokens["out"], r.Requests[1].Tokens["out"], r.Requests[2].Tokens["out"])
		}},
		{"torn last line", `{"requestId":"torn","mess`, "1 0", []string{rec("a", nil)}, nil, func(r Read) string { return fmt.Sprint(len(r.Requests), r.Unread) }},
		{"17 MB line and non-UTF-8 line", "", "2 2 [incomplete: 2 unread lines]", []string{rec("a", nil), big, "{\"x\":\"\xff\xfe\"}", rec("b", nil)}, nil, func(r Read) string {
			return fmt.Sprint(len(r.Requests), r.Unread, []string{r.Incomplete()})
		}},
	}
	for _, row := range rows {
		f := form
		if row.f != nil {
			f = *row.f
		}
		r, err := ReadTranscript(file(t, row.tail, row.lines...), f)
		if err != nil {
			t.Fatalf("%s: %v", row.name, err)
		}
		if got := row.got(r); got != row.exp {
			t.Errorf("%s: got %q, want %q", row.name, got, row.exp)
		}
	}
	r, err := ReadTranscript("testdata/transcripts/shape.jsonl", form)
	if err != nil || len(r.Requests) != 1 || r.Requests[0].Tokens["out"].N != 9 || fmt.Sprint(r.Requests[0].Tools) != "[Bash Read]" ||
		len(r.Humans) != 1 || r.ToolAt["tu2"] != "2026-12-19T10:00:02Z" {
		t.Errorf("fixture shape: %+v %v", r, err)
	}
}

// world is a home folder holding sessions s1 (with a depth-2 child), s2 and s3; Transcripts reads it by the shipped row.
func world(t *testing.T, files map[string][]string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("FACTORY_HOST_PROFILE", "claude-code")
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

func TestTranscripts(t *testing.T) {
	start := []string{call("c1", "factory free start x"), answer("c1", "request r-ab12 started")}
	echo := []string{call("c9", "cat notes"), answer("c9", "request r-ab12 started")}
	meta := `{"toolUseId":"tu7","spawnDepth":2,"agentType":"x"}`
	world(t, map[string][]string{
		"s1.jsonl": append([]string{call("tu7", "ls")}, start...), "s1/subagents/agent-a.jsonl": {rec("k", nil)}, "s1/subagents/agent-a.meta.json": {meta},
		"s2.jsonl": echo, "s3.jsonl": {call("c2", "factory collect path"), answer("c2", "path end e-0f9")}, "s4.jsonl": start,
	})
	cases := []struct{ session, why, main string }{
		{"s1", "", "s1.jsonl"},
		{"../x", "refused", ""},
		{"printed:r-ab12", "ambiguous: 2", ""}, // s1 and s4 both ran `factory free start`; s2 only echoed it
		{"printed:r-ffff", "session not found", ""},
		{"printed:e-0f9", "", "s3.jsonl"},
		{"printed:r-ab 12", "refused", ""},
		{"nope", "session not found", ""},
	}
	for _, c := range cases {
		got := Transcripts(local.Store{Package: "../.."}, c.session)
		if c.why == "" && got.Why != "" || !strings.HasPrefix(got.Why, c.why) || filepath.Base(got.Main) != filepath.Base(c.main) && got.Main != "" {
			t.Errorf("%s: why %q main %q, want %q %q", c.session, got.Why, got.Main, c.why, c.main)
		}
	}
	f := Transcripts(local.Store{Package: "../.."}, "s1")
	if len(f.Children) != 1 || f.Children[0].Depth != 2 || f.Children[0].ToolUseID != "tu7" {
		t.Fatalf("child: %+v", f.Children)
	}
	if r, _ := ReadTranscript(f.Main, f.Form); r.ToolAt["tu7"] != "T1" {
		t.Errorf("spawn tool call not found: %v", r.ToolAt)
	}
}

func TestTranscriptsOutsideAndAbsent(t *testing.T) {
	world(t, map[string][]string{"s1.jsonl": {rec("k", nil)}})
	home, _ := os.UserHomeDir()
	outside := filepath.Join(t.TempDir(), "o.jsonl")
	if err := os.WriteFile(outside, []byte(rec("k", nil)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(home, ".claude", "projects", "p", "link.jsonl")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	if got := Transcripts(local.Store{Package: "../.."}, "link"); !strings.HasPrefix(got.Why, "refused") {
		t.Errorf("a link out of the place: %+v", got)
	}
	// An older profile with no row loads and says so; codex says its own word.
	pkg := t.TempDir()
	data, _ := os.ReadFile("../../data/hosts/claude-code.yaml")
	var m map[string]any
	if json.Unmarshal(data, &m) != nil {
		t.Fatal("shipped profile is not JSON")
	}
	delete(m, "transcript")
	old, _ := json.Marshal(m)
	if err := os.MkdirAll(filepath.Join(pkg, "data", "hosts"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "data", "hosts", "claude-code.yaml"), old, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Transcripts(local.Store{Package: pkg}, "s1"); got.Why != "unknown: not in profile" {
		t.Errorf("row absent: %+v", got)
	}
	t.Setenv("FACTORY_HOST_PROFILE", "codex")
	if got := Transcripts(local.Store{Package: "../.."}, "s1"); got.Why != "unknown: no rollout read (N8)" {
		t.Errorf("codex: %+v", got)
	}
}
