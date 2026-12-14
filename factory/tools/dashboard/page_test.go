// card: C4-6

package dashboard

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"factory/tools/local"
)

// Synthetic tariff: each million input or output tokens costs one dollar.
const fixtureRates = `{"rows":[{"model":"sample","basis":"list_price","source":"<script>PRIVATE</script>","tariff_date":"2026-01-01","currency":"USD","in":1,"out":1,"cache_read":1,"cache_write":1,"cache_write_1h":2}]}`

const pilot = `{"schema":"cost-pilot/1","ticket":"QA-7","runs":[
 {"arm":"free","run":"a","sessions":[{"id":"sa"}]},
 {"arm":"free+factory","run":"c","sessions":[{"id":"sc"}]},
 {"arm":"factory","run":"d","sessions":[{"id":"sd","stage":"tests"},{"id":"se","stage":"report"}]}
]}`

func line(session, request string, minute, out int) string {
	return fmt.Sprintf(`{"type":"assistant","sessionId":%q,"requestId":%q,"timestamp":"2026-12-13T10:%02d:00Z","message":{"model":"sample","content":"not for the page","usage":{"input_tokens":1000000,"output_tokens":%d,"cache_read_input_tokens":0,"cache_creation":{"ephemeral_5m_input_tokens":0,"ephemeral_1h_input_tokens":0},"server_tool_use":{"web_search_requests":0},"service_tier":"standard","inference_geo":"global","iterations":[{"type":"message"}]}}}`+"\n", session, request, minute, out)
}

func put(t *testing.T, s local.Store, name, body string) {
	t.Helper()
	if err := s.Write("dashboard/"+name, []byte(body)); err != nil {
		t.Fatal(err)
	}
}

func dashboardWorld(t *testing.T) local.Store {
	t.Helper()
	s := local.Store{Package: t.TempDir(), Work: t.TempDir(), Redact: func(v string) string { return strings.ReplaceAll(v, "PRIVATE", "masked") }}
	path := filepath.Join(s.Package, "data")
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "rates.yaml"), []byte(fixtureRates), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Run(s, []string{"page"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	put(t, s, "runs.json", pilot)
	put(t, s, "sa.jsonl", line("sa", "a1", 0, 0)+line("sa", "a2", 1, 0))
	put(t, s, "sc.jsonl", line("sc", "c1", 0, 0)+line("sc", "c2", 3, 0))
	put(t, s, "sd.jsonl", line("sd", "d1", 1, 0))
	put(t, s, "se.jsonl", line("se", "d1", 2, 1000000)+line("se", "d2", 3, 0))
	return s
}

func snapshotText(t *testing.T, s local.Store) string {
	t.Helper()
	var out bytes.Buffer
	if err := Run(s, []string{"page", "--input", "runs.json"}, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "USD") || strings.Contains(out.String(), "QA-7") {
		t.Fatal("data left the private folder")
	}
	data, err := s.Read("dashboard/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"<script>", "PRIVATE", "not for the page", "src=", "#ZgotmplZ"} {
		if bytes.Contains(data, []byte(bad)) {
			t.Fatal("unsafe or malformed snapshot", bad)
		}
	}
	return html.UnescapeString(string(data))
}

// Expected from N2 / N4: one retained charge per ID, active intervals
// [0,1] and [1,3] minutes, no guessed ownership or invented zero.
func TestCostImports(t *testing.T) {
	s := dashboardWorld(t)
	first := snapshotText(t, s)
	for _, want := range []string{"free+factory", "a / free", "d / tests", "d / report", "By agent session", "By model", "By day",
		"Token composition", "2026-01-01 · <script>masked</script>", "7.00 USD", "7000000", "3m0s", "Copied history: 1", "Second sum: not measured"} {
		if !strings.Contains(first, want) {
			t.Errorf("missing %q", want)
		}
	}
	// c1/a1 now share a key. Neither arm may claim that request, even as known spend.
	put(t, s, "sc.jsonl", line("sc", "a1", 0, 9000000)+line("sc", "c2", 3, 0))
	text := snapshotText(t, s)
	for _, want := range []string{"overlapping runs", "known part: 5.00 USD", "Partial usage", "known part: 1.00 USD"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q", want)
		}
	}
	put(t, s, "sc.jsonl", strings.Replace(line("sc", "c2", 3, 0), "sample", "no-rate", 1)+"broken\n")
	text = snapshotText(t, s)
	if !strings.Contains(text, "unread lines") || !strings.Contains(text, "no matching rate") || !strings.Contains(text, "known part: 5.00 USD") {
		t.Fatal("cost gap hidden")
	}
	if err := os.Remove(filepath.Join(s.Package, "data", "rates.yaml")); err != nil {
		t.Fatal(err)
	}
	if text = snapshotText(t, s); !strings.Contains(text, "No rate list") || strings.Contains(text, " USD") {
		t.Fatal("missing tariff")
	}
}

// Expected from C0-4's comparison plan and C4-6 N2/N4: mirror the
// three arms, but omit a repeat's export. The first story's resumed
// request still contributes once, using its larger final output.
func TestCostRepeats(t *testing.T) {
	s := dashboardWorld(t)
	put(t, s, "runs.json", strings.TrimSuffix(pilot, "]}")+`,
 {"arm":"factory","run":"d2","sessions":[{"id":"sflow","stage":"report"}]},
 {"arm":"free+factory","run":"c2","sessions":[{"id":"sgap"}]},
 {"arm":"free","run":"a2","sessions":[{"id":"sfree"}]}
]}`)
	put(t, s, "sflow.jsonl", line("sflow", "d3", 4, 0))
	put(t, s, "sfree.jsonl", line("sfree", "a3", 5, 0))
	text := snapshotText(t, s)
	if strings.Count(text, "2 runs listed") != 3 || !strings.Contains(text, "Copied history: 1") ||
		!strings.Contains(text, "incomplete: missing export; known part: 9.00 USD") ||
		!strings.Contains(text, `class="amount">incomplete: missing export; known part: 2.00 USD</div>`) {
		t.Fatal("expected six slots and a partial total with one resumed request")
	}
	for _, want := range []struct{ run, tokens, price string }{
		{"a / free", "2000000", "2.00 USD"}, {"c / free+factory", "2000000", "2.00 USD"},
		{"d / factory", "3000000", "3.00 USD"}, {"d2 / factory", "1000000", "1.00 USD"},
		{"c2 / free+factory", "unmeasured", "unmeasured: missing export"}, {"a2 / free", "1000000", "1.00 USD"},
	} {
		_, rest, found := strings.Cut(text, "<tr><td>"+want.run+"</td>")
		row, _, ended := strings.Cut(rest, "</tr>")
		if !found || !ended || !strings.Contains(row, `data-title="Tokens">`+want.tokens+"</td>") ||
			!strings.Contains(row, `data-title="List price">`+want.price+"</td>") {
			t.Errorf("%s: wrong token count or charge: %s", want.run, row)
		}
	}
}

// Invalid data never replaces the previous page. Initializing a second
// time must not undo the operator's decision to remove local protection.
func TestRefuseDashboard(t *testing.T) {
	s := dashboardWorld(t)
	original := snapshotText(t, s)
	for _, tc := range []struct{ name, body string }{
		{"runs.json", strings.Replace(pilot, `"sa"`, `"sc"`, 1)},
		{"runs.json", strings.Replace(pilot, `"free"`, `"factory-led"`, 1)},
		{"runs.json", strings.Replace(pilot, `"sa"`, `"../sa"`, 1)},
		{"runs.json", strings.Replace(pilot, `"id":"sa"`, `"id":"sa","stage":"tests"`, 1)},
		{"runs.json", strings.Replace(pilot, `"ticket"`, `"amount":10,"ticket"`, 1)},
		{"runs.json", strings.Replace(pilot, `[{"id":"sa"}]`, `[]`, 1)},
		{"sa.jsonl", line("sc", "other", 1, 0)},
		{".gitignore", " *\n"},
	} {
		put(t, s, "runs.json", pilot)
		put(t, s, "sa.jsonl", line("sa", "a1", 0, 0))
		put(t, s, tc.name, tc.body)
		if err := Run(s, []string{"page", "--input", "runs.json"}, io.Discard); err == nil {
			t.Fatal("expected refusal", tc.name)
		}
		b, err := s.Read("dashboard/index.html")
		if err != nil || html.UnescapeString(string(b)) != original {
			t.Fatal("replaced previous page", err)
		}
	}
}

// Expected from N1 and N3. An unsupported request or usage dimension
// prevents the aggregate from being presented as exact.
func TestCostUnknownUsage(t *testing.T) {
	s := dashboardWorld(t)
	valid := line("sa", "a1", 0, 0)
	for _, tc := range []struct{ extra, why string }{
		{strings.Replace(line("sa", "a2", 1, 0), `"usage":{`, `"usage":{"reasoning_tokens":500000,`, 1), "unknown usage field"},
		{`{"type":"response.completed","usage":{"input_tokens":500000}}` + "\n", "1 unread lines"},
	} {
		put(t, s, "sa.jsonl", valid+tc.extra)
		text := snapshotText(t, s)
		if !strings.Contains(text, "incomplete: "+tc.why+"; known part: 6.00 USD") || !strings.Contains(text, "Partial usage") {
			t.Errorf("unknown charges hidden for %s", tc.why)
		}
	}
}

// Expected from N3. A project correction is not a shipped list price.
// Exercise the same loader as a real page in addition to the pure tier test.
func TestShippedRateSource(t *testing.T) {
	s := dashboardWorld(t)
	if err := os.WriteFile(filepath.Join(s.Package, "data", "rates.yaml"), []byte(strings.Replace(fixtureRates, "list_price", "project", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	text := snapshotText(t, s)
	if !strings.Contains(text, "No rate list") || strings.Contains(text, " USD") {
		t.Fatal("project rate accepted as a shipped list price")
	}
}
