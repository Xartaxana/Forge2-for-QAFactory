// card: L-430PKP (task t-10619LOQ, node N2 CAPTURE; the ONE world table)

package dashboard

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/testpkg"
)

// stamp is a time of the test day; every fixture time is spelled by its clock part.
func stamp(hms string) string { return "2026-12-19T" + hms + "Z" }

// model is one assistant record with usage in 1, out 2, cache_read 3, 5m write 4, 1h write 5 (so a row's tokens and price are
// hand counts); tool, when set, is a tool call the record makes.
func model(key, hms, tool string) string {
	content := []any{}
	if tool != "" {
		content = append(content, map[string]any{"type": "tool_use", "id": tool, "name": "Task", "input": map[string]any{}})
	}
	return line(map[string]any{"type": "assistant", "requestId": key, "timestamp": stamp(hms), "message": map[string]any{
		"model": "m1", "content": content, "usage": map[string]any{"input_tokens": 1, "output_tokens": 2, "cache_read_input_tokens": 3,
			"cache_creation_input_tokens": 9, "cache_creation": map[string]any{"ephemeral_5m_input_tokens": 4, "ephemeral_1h_input_tokens": 5},
			"service_tier": "standard", "inference_geo": "global", "iterations": []any{map[string]any{"type": "message"}}, "speed": "standard"}}})
}

// totalOnly is model with its write split dropped (only the total): both write kinds unknown. served is model with a server
// count that is not a number (a string, re-review t-10638LOQ N2).
func totalOnly(key, hms string) string {
	return strings.Replace(model(key, hms, ""), `"cache_creation":{"ephemeral_1h_input_tokens":5,"ephemeral_5m_input_tokens":4},`, "", 1)
}
func served(key, hms string) string {
	return strings.Replace(model(key, hms, ""), `"usage":{`, `"usage":{"server_tool_use":{"web_search_requests":"3"},`, 1)
}

// untime is a record with its timestamp removed (a record whose time is not known).
func untime(rec string) string {
	var m map[string]any
	if err := json.Unmarshal([]byte(rec), &m); err != nil {
		panic(err)
	}
	delete(m, "timestamp")
	return line(m)
}

func line(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func human(hms string) string {
	return line(map[string]any{"type": "user", "timestamp": stamp(hms), "message": map[string]any{"role": "user", "content": "x"}})
}

// call and answer are a command and its tool result, the records a printed id is searched in.
func call(id, cmd string) string {
	return line(map[string]any{"type": "assistant", "timestamp": stamp("00:00:00"), "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_use", "id": id, "name": "Bash", "input": map[string]any{"command": cmd}}}}})
}
func answer(id, text string) string {
	return line(map[string]any{"type": "user", "message": map[string]any{"content": []any{
		map[string]any{"type": "tool_result", "tool_use_id": id, "content": text}}}})
}

// ev is one journal event; the three shapes the world needs.
func start(hms, session, id, ticket, by string) string {
	return line(map[string]any{"kind": "free_start", "at": stamp(hms), "session": session, "request": id, "ticket": ticket, "ticket_by": by})
}
func refile(hms, session, id, ticket string) string {
	return line(map[string]any{"kind": "free_refile", "at": stamp(hms), "session": session, "request": id, "ticket": ticket})
}
func end(hms, session, id, endID string) string {
	return line(map[string]any{"kind": "path_end", "at": stamp(hms), "session": session, "request": id, "end": endID, "path_file": "p.md", "story": nil})
}

// at is one row of a request's stage record.
func at(hms, kind, name string) string {
	return line(map[string]any{"kind": kind, "stage": name, "at": stamp(hms)})
}

// stageRecord writes a request's stage record.
func stageRecord(t *testing.T, s local.Store, id string, rows ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(s.Work, "free", id), 0o700); err != nil {
		t.Fatal(err)
	}
	testWrite(t, filepath.Join(s.Work, "free", id, "stages.jsonl"), strings.Join(rows, "\n")+"\n")
}

// world makes a work root with the journal and a home holding the transcripts (path under .claude/projects/p -> lines).
func world(t *testing.T, journal []string, files map[string][]string) local.Store {
	t.Helper()
	home, work := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("FACTORY_HOST_PROFILE", "claude-code")
	put := func(p string, lines []string) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	put(filepath.Join(work, "requests", "journal.jsonl"), journal)
	for name, lines := range files {
		put(filepath.Join(home, ".claude", "projects", "p", name), lines)
	}
	s := local.Store{Work: work, Package: "../.."}
	for _, l := range journal { // every filed request has its record, as `free start` leaves one
		var e struct{ Kind, Request string }
		if json.Unmarshal([]byte(l), &e) == nil && e.Kind == "free_start" {
			stageRecord(t, s, e.Request, at("00:00:00", "start", ""))
		}
	}
	return s
}

func rates(t *testing.T) []Rate {
	t.Helper()
	r, err := ParseRates([]byte(`- {"model": "m1", "in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5, "currency": "USD", "tariff_date": "2026-12-01", "source": "s", "basis": "list_price"}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// bulk is n requests with keys prefix+i at a second each from 10:00:13 (P's, repeated by a resumed copy).
func bulk(prefix string, n int) []string {
	var out []string
	for i := range n {
		out = append(out, model(fmt.Sprintf("%s%02d", prefix, i), fmt.Sprintf("10:00:%02d", 13+i), ""))
	}
	return out
}

// TestCaptureWorld is the one table (draft-b N2): one world, rows read hand counts off one build. Expected figures are the hand
// counts of the fixtures above (each request out 2, price 0.000055), never the capture's own sums.
func TestCaptureWorld(t *testing.T) {
	start1 := []string{call("c1", "factory free start x"), answer("c1", "request r-0000a5a5 started")}
	j := []string{
		start("10:00:03", "C", "r-00000001", "QA-1", "named"), start("10:00:06", "P", "r-00000004", "QA-2", "named"),
		end("10:00:20", "C", "r-00000001", "e-00000001"), end("10:00:30", "P", "r-00000004", "e-00000004"),
		start("10:01:02", "C", "r-00000002", "QA-1", "named"), end("10:01:20", "C", "r-00000002", "e-00000002"),
		start("10:01:25", "C", "r-00000003", "LOCAL-1", "assigned"), end("10:01:30", "C", "r-00000003", "e-00000003"),
		refile("10:01:40", "C", "r-00000003", "QA-1"),
		start("10:02:01", "printed:r-0000a5a5", "r-0000a5a5", "QA-3", "assigned"), start("10:02:30", "printed:r-0000b6b6", "r-0000b6b6", "QA-3", "assigned"),
		start("10:03:01", "C2", "r-00000006", "QA-2", "named"),
	}
	caller := []string{human("10:00:00"), model("c1", "10:00:01", ""), model("c2", "10:00:04", ""), human("10:00:10"), model("c3", "10:00:11", ""),
		model("c4", "10:00:21", ""), human("10:01:00"), model("c5", "10:01:01", ""), model("c6", "10:01:03", "tuA"), model("c7", "10:01:10", ""),
		model("c8", "10:01:21", ""), model("c9", "10:01:26", "tuZ")}
	files := map[string][]string{
		"C.jsonl": caller, "C/subagents/agent-a.jsonl": {model("a1", "10:01:05", "tuB")}, "C/subagents/agent-b.jsonl": {model("b1", "10:01:07", "")},
		"C/subagents/agent-a.meta.json": {`{"toolUseId":"tuA","spawnDepth":1}`}, "C/subagents/agent-b.meta.json": {`{"toolUseId":"tuB","spawnDepth":2}`},
		"P.jsonl":    append([]string{model("p0", "09:59:50", ""), human("10:00:00"), model("p1", "10:00:05", ""), model("p2", "10:00:12", "")}, bulk("pk", 20)...),
		"pr.jsonl":   append(append(append([]string{human("10:02:00")}, start1...), model("pr1", "10:02:02", "")), call("c2", "factory free start y"), answer("c2", "request r-0000b6b6 started"), model("pr2", "10:02:40", "")),
		"echo.jsonl": {call("x", "cat notes"), answer("x", "request r-0000a5a5 started")},
		"C2.jsonl":   append(append([]string{human("10:03:00")}, bulk("pk", 20)...), model("n1", "10:03:02", "")),
	}
	s := world(t, j, files)
	got := Capture(s, rates(t))
	spans := map[string]*Span{}
	for _, sp := range got.Spans {
		spans[sp.Journal.ID] = sp
	}
	count := func(id string) (all, tail int) {
		for _, r := range spans[id].Rows {
			all++
			if r.Tail {
				tail++
			}
		}
		return
	}
	byTicket := func(ticket string) (ids []string) {
		for _, sp := range got.Spans {
			if sp.Journal.Ticket == ticket {
				ids = append(ids, sp.Journal.ID[9:])
			}
		}
		return
	}
	rows := []struct {
		name, want string
		got        func() string
	}{
		{"QA-1 holds R1 R2 R3; refile moved R3; P's record before its person is the one no ticket", "[1 2 3] [] 1", func() string {
			return fmt.Sprint(byTicket("QA-1"), byTicket("LOCAL-1"), len(got.NoTicket))
		}},
		{"R1: caller c1-c4, final reply is its tail", "4 1", func() string { a, t := count("r-00000001"); return fmt.Sprint(a, t) }},
		{"R2: c5-c8, child and nested child under it; c8 is its tail ended by R3's start", "6 1", func() string { a, t := count("r-00000002"); return fmt.Sprint(a, t) }},
		{"R3: c9 only, its price is the hand count", "1 0 0.000055", func() string {
			a, t := count("r-00000003")
			return fmt.Sprint(a, " ", t, " ", Money(spans["r-00000003"].Rows).Money["USD"][0].FloatString(6))
		}},
		{"P only on QA-2 (22 rows); R6's file repeats 20 keys: named, label unmoved", "22 [4 6] true", func() string {
			a, _ := count("r-00000004")
			return fmt.Sprint(a, " ", byTicket("QA-2"), " ", strings.Contains(strings.Join(got.Warnings, "|"), "C2: copied history: 20"))
		}},
		{"two printed starts of one file: one row each, end unknown", "1 1 end unknown: no session id", func() string {
			a, _ := count("r-0000a5a5")
			b, _ := count("r-0000b6b6")
			return fmt.Sprint(a, " ", b, " ", spans["r-0000a5a5"].End)
		}},
		{"a spawn with no child file is named on the request of its call (N5)", "r-00000003 child: unmeasured: file absent", func() string {
			for _, u := range got.Unmeasured {
				if u.Session == "C" {
					return u.Request + " " + u.Why
				}
			}
			return "absent"
		}},
		{"ended and open spans", "ended 2026-12-19T10:00:20Z open, until 2026-12-19T10:03:02Z", func() string { return spans["r-00000001"].End + " " + spans["r-00000006"].End }},
		{"(a) request rows + no ticket = by agent = by session = hand count 37", "37 37 37", func() string {
			rows := got.Rows()
			var ms []member
			for i := range rows {
				ms = append(ms, member{row: &rows[i]})
			}
			agent := rowKeys(func(r Row) []string { return []string{r.Agent} })
			return fmt.Sprint(len(rows), len(merged(groups(ms, agent)).rows), len(merged(groups(ms, sessionKeys)).rows))
		}},
		{"one request recounted by hand: R2 out tokens", "12 []", func() string {
			sum, unknown := SumTokens(spans["r-00000002"].Rows)
			return fmt.Sprint(sum["out"], unknown)
		}},
	}
	for _, r := range rows {
		if g := r.got(); g != r.want {
			t.Errorf("%s: got %q want %q", r.name, g, r.want)
		}
	}
	// A file grown between two builds: the second build holds each request to its last completed one, the open one `until` later.
	f := filepath.Join(os.Getenv("HOME"), ".claude", "projects", "p", "C2.jsonl")
	fh, err := os.OpenFile(f, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = fh.WriteString(model("n2", "10:03:10", "") + "\n" + `{"type":"assist`); err != nil { // the last line is still being written
		t.Fatal(err)
	}
	if err = fh.Close(); err != nil {
		t.Fatal(err)
	}
	again := Capture(s, rates(t))
	last := again.Spans[len(again.Spans)-1]
	if len(last.Rows) != 2 || last.End != "open, until 2026-12-19T10:03:10Z" {
		t.Errorf("grown file: %d rows, %q", len(last.Rows), last.End)
	}
}

// TestCaptureEdges: each row is one input from outside (a journal, a transcript, a profile) and the one named word the capture gives.
func TestCaptureEdges(t *testing.T) {
	noDate := line(map[string]any{"type": "assistant", "requestId": "nd", "message": map[string]any{"model": "m1", "usage": map[string]any{"input_tokens": 1}}})
	rows := []struct {
		name, want string
		got        func() string
	}{
		{"a broken journal line is named by number", "invalid journal lines [2] skipped: their figures are unmeasured", func() string {
			return Capture(world(t, []string{start("10:00:00", "C", "r-00000001", "QA-1", "named"), "{broken"}, nil), rates(t)).Journal[0]
		}},
		{"no request journal", "no request journal", func() string {
			world(t, nil, nil)
			return Capture(local.Store{Work: t.TempDir(), Package: "../.."}, rates(t)).Journal[0]
		}},
		{"a request with no date is unmeasured, not the newest tariff", "[no date]", func() string {
			j := []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}
			c := Capture(world(t, j, map[string][]string{"C.jsonl": {noDate}}), rates(t))
			return fmt.Sprint(Money(c.Rows()).Why)
		}},
		{"a server count that is not a number: the money is unmeasured, never 0 uses (N2)", "[server tool uses unknown: web_search_requests]", func() string {
			c := Capture(world(t, []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {served("s", "10:00:01")}}), rates(t))
			return fmt.Sprint(Money(c.Rows()).Why)
		}},
		{"a write with only the total: SumTokens names both write kinds (N4)", "[cache_write cache_write_1h]", func() string {
			c := Capture(world(t, []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {totalOnly("t", "10:00:01")}}), rates(t))
			_, unknown := SumTokens(c.Rows())
			return fmt.Sprint(unknown)
		}},
		{"a row's Prev is the latest record strictly before it; an id-less call bounds nothing and counts one untimed (1b TIME, F4)", "2026-12-19T10:00:00Z 2026-12-19T10:00:02Z  1", func() string {
			j := []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}
			a := Capture(world(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), model("c1", "10:00:02", ""), model("c2", "10:00:03", "")}}), rates(t)).Rows()
			b := Capture(world(t, j, map[string][]string{"C.jsonl": {call("", "x"), model("c1", "10:00:02", "")}}), rates(t))
			return fmt.Sprint(a[0].Prev, " ", a[1].Prev, " ", b.Rows()[0].Prev, " ", b.Untimed[b.Rows()[0].File])
		}},
		// Expected by hand from review t-10736LOQ F4: request a is written at :02 and :22, b at :30; a's last record is :22.
		{"an open request's until and the next request's Prev are the earlier request's last record (F4)", "open, until 2026-12-19T10:00:22Z 2026-12-19T10:00:22Z", func() string {
			j := []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}
			one := Capture(world(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), model("a", "10:00:02", ""), model("a", "10:00:22", "")}}), rates(t))
			two := Capture(world(t, j, map[string][]string{"C.jsonl": {human("10:00:00"), model("a", "10:00:02", ""), model("a", "10:00:22", ""), model("b", "10:00:30", "")}}), rates(t)).Rows()
			return one.Spans[0].End + " " + two[1].Prev
		}},
		{"a path_end naming no started request rides on Unmatched (N4)", "[none]", func() string {
			c := Capture(world(t, []string{end("10:00:00", "C", "none", "e-00000009")}, nil), rates(t))
			var ids []string
			for _, m := range c.Unmatched {
				ids = append(ids, m.Request)
			}
			return fmt.Sprint(ids)
		}},
		{"no spawn_tools row: the child cost is named on every session read; [] is the profile's word (N1)", "1 0", func() string {
			s := world(t, []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {model("c", "10:00:01", "tuZ")}})
			var out []string
			for _, empty := range []bool{false, true} {
				s.Package = testpkg.Profile(t, "claude-code", func(m map[string]any) {
					form := m["transcript"].(map[string]any)["form"].(map[string]any)
					delete(form, "spawn_tools")
					if empty {
						form["spawn_tools"] = []any{}
					}
				})
				n := 0
				for _, u := range Capture(s, rates(t)).Unmeasured {
					n += strings.Count(u.Why, "child cost: not measured: profile names no spawn_tools")
				}
				out = append(out, fmt.Sprint(n))
			}
			return strings.Join(out, " ")
		}},
		{"a child with no readable meta: a caller's absent row falls back to the whole (empty) request, one absent row less than spawns (F1)", `1 1 request ""`, func() string {
			j := []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}
			caller := []string{human("10:00:00"), model("c1", "10:00:01", "tuA"), model("c2", "10:00:02", "tuB")}
			s := world(t, j, map[string][]string{"C.jsonl": caller, "C/subagents/agent-a.jsonl": {model("a1", "10:00:03", "")}})
			absent, nameless, req := 0, 0, ""
			for _, u := range Capture(s, rates(t)).Unmeasured {
				switch {
				case u.Why == "child: unmeasured: file absent":
					absent++
					req = u.Request
				case strings.HasPrefix(u.Why, "child: unmeasured:") && u.Session == "C":
					nameless++
				}
			}
			return fmt.Sprintf("%d %d request %q", absent, nameless, req)
		}},
	}
	for _, r := range rows {
		if g := r.got(); g != r.want {
			t.Errorf("%s: got %q want %q", r.name, g, r.want)
		}
	}
}

// TestProfileRowAbsent: an absent profile row is named, never a silent default (N2b); an edit's nil deletes the row.
func TestProfileRowAbsent(t *testing.T) {
	m, h := model("s", "10:00:01", ""), human("10:00:00")
	for _, r := range []struct {
		name, rec, want string
		edit            map[string]any
	}{
		{"server_tools (1)", m, "[profile names no server_tools] []", map[string]any{"server_tools": nil}},
		{"price_neutral (2)", m, "[profile names no price_neutral] []", map[string]any{"price_neutral": nil}},
		{"not_person, person_origin (3)", h, "[] [{ C person split: not measured: profile names no not_person caller  false}]", map[string]any{"not_person": nil, "person_origin": nil}},
		{"price_neutral [] is the profile's word: no gap (F3)", m, "[] []", map[string]any{"price_neutral": []any{}}},
		{"not_person gone, person_origin kept: split by that one (F3)", h, "[] []", map[string]any{"not_person": nil}},
		{"human, content, type, tool gone: all four are named (F2)", h, "[] [{ C person split: not measured: profile names no type, profile names no human, profile names no content, profile names no tool.result_type caller  false}]", map[string]any{"human": nil, "content": nil, "type": nil, "tool": nil}},
		{"server_tool_use null is present, not absent (F1)", strings.Replace(m, `"usage":{`, `"usage":{"server_tool_use":null,`, 1), "[server tool uses unknown: message.usage.server_tool_use] []", nil},
		{"server_tool_use a string (5)", strings.Replace(m, `"usage":{`, `"usage":{"server_tool_use":"x",`, 1), "[server tool uses unknown: message.usage.server_tool_use] []", nil},
	} {
		s := world(t, []string{start("10:00:00", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {r.rec}})
		s.Package = testpkg.Profile(t, "claude-code", func(p map[string]any) {
			form := p["transcript"].(map[string]any)["form"].(map[string]any)
			for k, v := range r.edit {
				form[k] = v
				if v == nil {
					delete(form, k)
				}
			}
		})
		if c := Capture(s, rates(t)); fmt.Sprint(Money(c.Rows()).Why, c.Unmeasured) != r.want {
			t.Errorf("%s: got %v %v want %q", r.name, Money(c.Rows()).Why, c.Unmeasured, r.want)
		}
	}
}

// Expected from spec 20261223-page-on-one-road items 1-2 and its rulings, by hand: plan is handed at :10 and ends at :20, build
// at :30 ends by `waiting` at :40, plan is handed again at :50 and has no end. A record gone or not readable is named.
func TestStageWindows(t *testing.T) {
	s := world(t, nil, nil)
	stageRecord(t, s, "r-00000001", at("10:00:05", "start", ""), at("10:00:10", "stage_start", "plan"), at("10:00:20", "gate", "plan"),
		at("10:00:30", "stage_start", "build"), at("10:00:40", "waiting", "build"), at("10:00:45", "resumed", "build"), at("10:00:50", "stage_start", "plan"))
	stageRecord(t, s, "r-00000004", at("10:00:10", "stage_start", "plan"), at("10:00:20", "dead_end", "plan"), at("10:00:30", "stage_start", "plan"), at("10:00:40", "stopped", "plan"))
	if ws, _, err := windows(s, &Span{Journal: journal.Request{ID: "r-00000004"}}); err != nil || len(ws) != 2 || ws[0].To.IsZero() || ws[1].To.IsZero() {
		t.Errorf("a stop ends the window: %+v %v", ws, err)
	}
	ws, _, err := windows(s, &Span{Journal: journal.Request{ID: "r-00000001"}})
	if err != nil || len(ws) != 3 || !ws[2].To.IsZero() {
		t.Fatalf("%+v %v", ws, err)
	}
	for hms, want := range map[string]string{"10:00:09": "", "10:00:10": "plan", "10:00:19": "plan", "10:00:20": "", "10:00:25": "",
		"10:00:35": "build", "10:00:45": "", "10:00:55": "plan"} {
		if tm, _ := parse(stamp(hms)); stageAt(ws, tm) != want {
			t.Errorf("%s: %q, want %q", hms, stageAt(ws, tm), want)
		}
	}
	stageRecord(t, s, "r-00000002", at("10:00:10", "stage_session", "plan"), "{torn")
	if _, launched, err := windows(s, &Span{Journal: journal.Request{ID: "r-00000002"}}); err == nil || !launched {
		t.Errorf("a torn record of 1.0.0 still says it held launches: %v %v", launched, err)
	}
	stageRecord(t, s, "r-00000005", line(map[string]any{"kind": "gate"}))
	stageRecord(t, s, "r-00000006", at("10:00:10", "stage_start", ""))
	stageRecord(t, s, "r-00000007", at("10:05:00", "stage_start", "check"), at("10:01:00", "gate", "check"))
	for id, want := range map[string]string{"r-00000002": "line 2 is not a JSON object", "r-00000003": "free/r-00000003/stages.jsonl is missing",
		"r-00000005": "a gate row with no time or no stage", "r-00000006": "a stage_start row with no time or no stage", "r-00000007": "rows out of time order"} {
		if _, _, err := windows(s, &Span{Journal: journal.Request{ID: id}}); err == nil || err.Error() != want {
			t.Errorf("%s: %v, want %s", id, err, want)
		}
	}
}

// Expected from: spec 20261223-continuing-chat-money, Fact and Edges, by hand. A begins, B goes on (its subagent spawned before its
// `next`), C goes on and ends; D begins two requests and goes back to the first; E goes on and has no transcript.
func TestCaptureGoesOn(t *testing.T) {
	on := func(hms, session, id string) string {
		return line(map[string]any{"kind": "free_on", "at": stamp(hms), "session": session, "request": id})
	}
	s := world(t, []string{start("10:00:00", "A", "r-00000001", "QA-1", "named"), on("10:01:05", "B", "r-00000001"), on("10:02:01", "C", "r-00000001"),
		end("10:02:10", "C", "r-00000001", "e-00000001"), start("10:03:00", "D", "r-00000002", "QA-1", "named"),
		start("10:03:10", "D", "r-00000003", "QA-1", "named"), on("10:03:20", "D", "r-00000002"), on("10:03:30", "E", "r-00000002"),
		// review t-10910IMT F1: A and B work on after C ended the request; F6: a printed start stays "end unknown"
		start("10:04:00", "printed:r-00000004", "r-00000004", "QA-1", "assigned"), on("10:04:10", "F", "r-00000004")},
		map[string][]string{"A.jsonl": {model("a", "10:00:01", ""), human("10:05:00"), model("a9", "10:05:01", "")},
			"B.jsonl":                       {human("10:01:00"), model("b1", "10:01:01", "tuB"), model("b2", "10:01:06", ""), human("10:04:00"), model("b9", "10:04:01", "")},
			"B/subagents/agent-k.jsonl":     {model("k", "10:01:02", "")},
			"B/subagents/agent-k.meta.json": {`{"toolUseId":"tuB","spawnDepth":1}`},
			"C.jsonl":                       {human("10:02:00"), model("c1", "10:02:02", ""), model("c2", "10:02:11", "")},
			"D.jsonl":                       {model("d1", "10:03:01", ""), model("d2", "10:03:11", ""), model("d3", "10:03:21", "")}})
	stageRecord(t, s, "r-00000001", at("10:00:00", "stage_start", "free_plan"), at("10:01:00", "stage_start", "free_check"),
		at("10:02:00", "stage_start", "free_final"), at("10:02:30", "done", "free_final"))
	c := Capture(s, rates(t))
	var got []string
	for _, sp := range c.Spans {
		for _, r := range sp.Rows {
			got = append(got, r.Req.Key+" "+r.Stage)
		}
		got = append(got, "|")
	}
	for _, r := range c.NoTicket {
		got = append(got, r.Req.Key)
	}
	want := "a free_plan,b1 free_check,b2 free_check,k free_check,c1 free_final,c2 free_final,|,d1 ,d3 ,|,d2 ,|,|,a9,b9"
	lost := slices.ContainsFunc(c.Unmeasured, func(u Unmeasured) bool { return strings.HasPrefix(u.Why, "no model request found") })
	if strings.Join(got, ",") != want || lost || fmt.Sprint(c.Started["E"], c.Spans[1].End, ", ", c.Spans[3].End) != "[r-00000002]open, until 2026-12-19T10:03:30Z, end unknown: no session id" {
		t.Errorf("%q lost %v %v %s %s", got, lost, c.Started["E"], c.Spans[1].End, c.Spans[3].End)
	}
}

// Expected from the price spec of L-562IMT, N2 1-3, N1 6 and Edges (a forked child's copies; review C1, C12): a child found by
// `root` is labelled row by row, only a spawned one answers a spawn, and the price note stands once.
func TestCaptureRooted(t *testing.T) {
	s := world(t, []string{start("10:00:00", "s1", "r-0000000a", "A", "named"), start("10:01:00", "s1", "r-0000000b", "B", "named")}, nil)
	dir := ""
	for _, file := range testpkg.Ok(filepath.Glob("../../data/hosts/*.yaml"))(t) { // the folder of the one row with `root`
		var row struct{ Transcript struct{ Root, Place string } }
		if json.Unmarshal(testpkg.Ok(os.ReadFile(file))(t), &row) == nil && row.Transcript.Root != "" {
			dir = filepath.Join(os.Getenv("HOME"), strings.ReplaceAll(filepath.Dir(strings.TrimPrefix(row.Transcript.Place, "~/")), "*", "d"))
		}
	}
	testpkg.Must(t, os.MkdirAll(dir, 0o755))
	put := func(name, root, depth string, lines ...string) {
		first := `{"type":"session_meta","payload":{"session_id":"` + root + `","source":{"subagent":{"thread_spawn":{` + depth + `}}}}}`
		testWrite(t, filepath.Join(dir, "rollout-x-"+name+".jsonl"), strings.Join(append([]string{first}, lines...), "\n")+"\n")
	}
	used := func(id, hms string) string {
		return line(map[string]any{"timestamp": stamp(hms), "payload": map[string]any{"response_id": id, "model": "m1",
			"usage": map[string]any{"input_tokens": 1, "output_tokens": 2, "cached_input_tokens": 0, "cache_write_input_tokens": 0}}})
	}
	spawn := func(id string) string {
		return line(map[string]any{"timestamp": stamp("10:00:05"), "payload": map[string]any{"type": "function_call", "name": "spawn_agent", "call_id": id}})
	}
	put("s1", "s1", "", spawn("c1"), spawn("c2"), used("m", "10:00:10"))
	put("kid", "s1", `"depth":1`, used("k1", "10:00:20"), used("k2", "10:02:00"))
	put("rev", "s1", "", used("m", "10:00:10"), used("v", "10:00:30"), "{")
	put("void", "s1", "", "{")
	got := Capture(s, rates(t))
	var said []string
	for _, sp := range got.Spans {
		for _, r := range sp.Rows {
			said = append(said, sp.Journal.Ticket+" "+r.Req.Key)
		}
	}
	for _, u := range got.Unmeasured {
		if u.Stage == "" && u.Session != "" {
			said = append(said, u.Line())
		}
	}
	said = append(said, got.Warnings...)
	want := []string{"A m", "A k1", "A v", "B k2", "r-0000000a s1: child rollout-x-rev.jsonl: incomplete: 1 unread lines",
		"s1: child rollout-x-void.jsonl: incomplete: 1 unread lines", "s1: child: unmeasured: file absent", "s1: copied history: 1",
		"the service tier is not recorded: Standard rates are assumed"}
	slices.Sort(said)
	slices.Sort(want)
	if !slices.Equal(said, want) {
		t.Errorf("got %q, want %q", said, want)
	}
}
