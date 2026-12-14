// card: C4-5, C4-13

package hostadapter_test

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	hostadapter "factory/tools/host_adapter"
)

const sampleUsage = `{"type":"assistant","sessionId":"s-1","requestId":"q-1","timestamp":"2026-12-13T10:01:00+01:00","message":{"model":"m-1","content":"do-not-retain","usage":{"input_tokens":11,"output_tokens":2,"cache_read_input_tokens":3,"cache_creation_input_tokens":9,"cache_creation":{"ephemeral_5m_input_tokens":4,"ephemeral_1h_input_tokens":5},"service_tier":"standard","inference_geo":"global","iterations":[{"type":"message"}],"server_tool_use":{"web_search_requests":0}}}}` + "\n"

func changed(fields ...string) string {
	return strings.NewReplacer(fields...).Replace(sampleUsage)
}

func readImport(t *testing.T, data string) hostadapter.UsageSource {
	t.Helper()
	s, err := hostadapter.ReadUsage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprint(s), "do-not-retain") {
		t.Fatal("message content leaked into measurements")
	}
	return s
}

// expected from: dashboard N1 READ, DEDUPE and review F7. The input is
// synthetic; neither model text nor a fixture filename is a session ID.
func TestReadUsage(t *testing.T) {
	var data strings.Builder
	data.WriteString(sampleUsage)
	data.WriteString(changed(`"output_tokens":2`, `"output_tokens":7`))
	data.WriteString(changed(`"output_tokens":2`, `"output_tokens":7`, "m-1", "tie"))
	data.WriteString(changed("m-1", "<synthetic>"))
	data.WriteString(`{"type":"user","message":{"role":"user"}}` + "\n")
	data.WriteString(`{"type":"system","content":"do-not-retain"}` + "\n")
	data.WriteString(changed("requestId", "uuid", "q-1", "q-2", "m-1", "m-2", `"web_search_requests":0`, `"web_search_requests":2,"web_fetch_requests":1`))
	for i := 3; i <= 35; i++ {
		data.WriteString(changed("q-1", fmt.Sprintf("q-%d", i)))
	}
	s := readImport(t, data.String())
	if len(s.Requests) != 35 || s.Duplicates != 2 || s.Unread != 0 || s.Incomplete != "" {
		t.Fatalf("wrong accounting: %+v", s)
	}
	first := s.Requests[0]
	want := map[string]int64{"in": 11, "out": 7, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5, "cache_write_total": 9}
	if !maps.Equal(first.Counts, want) || first.Model != "m-1" || first.Speed != "standard" || first.Incomplete != "" {
		t.Fatalf("wrong retained request: %+v", first)
	}
	if first.SessionID != "s-1" || first.RequestID != "q-1" || !first.At.Equal(time.Date(2026, 12, 13, 9, 1, 0, 0, time.UTC)) {
		t.Fatalf("ungrounded attribution: %+v", first)
	}
	if second := s.Requests[1]; second.RequestID != "q-2" || second.Model != "m-2" || second.ServerToolCalls != 3 {
		t.Fatalf("bad fallback or model/tool counts: %+v", second)
	}
}

// expected from: N1 edges and PRICE. Invalid counts are not billable zeros;
// an unsplit total is still available for the pricing range.
func TestUsageUnknowns(t *testing.T) {
	for _, row := range []struct {
		name, data string
		missing    []string
		problem    string
	}{
		{"missing hour", changed(`,"ephemeral_1h_input_tokens":5`, ""), []string{"cache_write_1h"}, ""},
		{"total only", changed(`"cache_creation":{"ephemeral_5m_input_tokens":4,"ephemeral_1h_input_tokens":5},`, ""), []string{"cache_write", "cache_write_1h"}, ""},
		{"invalid counts", changed(
			`"input_tokens":11`, `"input_tokens":10000000000000`,
			`"output_tokens":2`, `"output_tokens":-1`,
			`"cache_read_input_tokens":3`, `"cache_read_input_tokens":"3"`,
		), []string{"in", "out", "cache_read"}, "invalid in, invalid out, invalid cache_read"},
		{"invalid split with zero total", changed(
			`"cache_creation":{`, `"cache_creation":null,"other":{`,
			`"cache_creation_input_tokens":9`, `"cache_creation_input_tokens":0`,
		), []string{"cache_write", "cache_write_1h"}, "invalid cache_creation"},
		{"null hour", changed(`"ephemeral_1h_input_tokens":5`, `"ephemeral_1h_input_tokens":null`), []string{"cache_write_1h"}, "invalid cache_write_1h"},
		{"new kind", changed(`"input_tokens":11`, `"input_tokens":11,"reasoning_tokens":500000`), nil, "unknown usage field"},
		{"unknown dimension", changed(`"cache_creation":{`, `"cache_creation":{"do-not-retain":3,`), nil, "unknown usage field"},
		{"unknown iteration", changed(`"type":"message"`, `"type":"message","reasoning_tokens":15`), nil, "unknown iteration field"},
		{"priority", changed("standard", "priority"), nil, "service_tier=priority"},
		{"region", changed("global", "us"), nil, "inference_geo=us"},
		{"untrusted region", changed("global", "do-not-retain"), nil, "inference_geo=unknown"},
		{"iterations", changed(`[{"type":"message"}]`, `[{},{}]`), nil, "iterations=2"},
		{"unknown iterations", changed("iterations", "other"), nil, "iterations unknown"},
		{"wrong iteration", changed(`"type":"message"`, `"type":"other"`), nil, "iterations not a message"},
		{"unknown model", changed("m-1", "invalid name"), nil, "model unknown"},
		{"unknown tools", changed("server_tool_use", "other"), nil, "server_tool_use unknown"},
		{"invalid tools", changed("web_search_requests", "other"), nil, "server_tool_use unknown"},
		{"invalid speed", changed(`"input_tokens":11`, `"speed":null`), []string{"in"}, "speed unknown"},
		{"missing tier", changed("service_tier", "other"), nil, "service_tier=unknown"},
		{"split mismatch", changed(`"cache_creation_input_tokens":9`, `"cache_creation_input_tokens":10`), nil, "cache write mismatch"},
	} {
		t.Run(row.name, func(t *testing.T) {
			got := readImport(t, row.data)
			if len(got.Requests) != 1 {
				t.Fatal(got)
			}
			v := got.Requests[0]
			for _, name := range row.missing {
				if _, exists := v.Counts[name]; exists {
					t.Fatalf("%s was guessed", name)
				}
			}
			_, hasTotal := v.Counts["cache_write_total"]
			if !hasTotal || !strings.Contains(v.Incomplete, row.problem) || row.problem == "" && v.Incomplete != "" {
				t.Fatalf("missing total or issue: %+v", v)
			}
		})
	}
}

// expected from: N1 READ and AR-27. A partial write is not a request;
// an unread complete line taints the aggregate but not the next valid line.
func TestUsageBoundaries(t *testing.T) {
	if s := readImport(t, strings.TrimSuffix(sampleUsage, "\n")); len(s.Requests) != 0 || !strings.Contains(s.Incomplete, "unmeasured") {
		t.Fatal(s)
	}
	raw := strings.Repeat("x", 17<<20) + "\n" + string([]byte{0xff, 10}) + sampleUsage
	if s := readImport(t, raw); s.Unread != 2 || !strings.Contains(s.Incomplete, "2 unread lines") || len(s.Requests) != 1 {
		t.Fatalf("did not recover from unread records: %+v", s)
	}
	for _, line := range []string{
		"not-json\n", "{\n", "{} {}\n", changed("requestId", "other"), changed("sessionId", "other"),
		`{"type":"response.completed","usage":{"input_tokens":5}}` + "\n",
		`{"type":"response.completed","response":{"usage":{"input_tokens":5}}}` + "\n",
		`{"type":"system","message":{"usage":{"input_tokens":5},"usage":{}}}` + "\n",
		changed("assistant", "user"), changed(`"type":"assistant"`, `"type":"assistant","usage":{}`),
		changed("timestamp", "other"), changed("usage", "other"), changed(`"output_tokens":2`, `"output_tokens":3,"output_tokens":1`),
	} {
		if s := readImport(t, line); s.Unread != 1 || len(s.Requests) != 0 {
			t.Fatalf("expected one unread record: %+v", s)
		}
	}
	for _, source := range []io.Reader{
		strings.NewReader(sampleUsage + changed("s-1", "s-2")),
		io.MultiReader(strings.NewReader(sampleUsage), iotest.ErrReader(errors.New("do-not-retain"))),
	} {
		if s, err := hostadapter.ReadUsage(source); err == nil || strings.Contains(err.Error(), "do-not-retain") || len(s.Requests) != 0 {
			t.Fatalf("unsafe partial result: %+v %v", s, err)
		}
	}
}
