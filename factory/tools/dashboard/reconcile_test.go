// card: L-430PKP (task t-10619LOQ, node N2 CAPTURE; reconciliation rows by Q2)

package dashboard

import (
	"strings"
	"testing"
)

// TestReconcile: the second sum of a launched session, each verdict a named word (Q2, success 3b, P18). The launch's counts
// equal the fixture request's (in 1, out 2, cache_read 3, 5m 4, 1h 5) in S1; the others change one thing.
func TestReconcile(t *testing.T) {
	all := map[string]int{"in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5}
	off := map[string]int{"in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 4}
	j := []string{
		stage("10:00:01", "S1", "r-00000001", "plan", all), stage("10:00:02", "S2", "r-00000002", "plan", off),
		stage("10:00:03", "S3", "r-00000003", "plan", nil),
		stage("10:00:04", "S4", "r-00000004", "plan", all), stage("10:00:05", "S4", "r-00000004", "build", all),
		stage("10:00:06", "S6", "r-00000006", "plan", all), stage("10:00:07", "S7", "r-00000007", "plan", all),
		stage("10:00:08", "S8", "r-00000008", "plan", all), stage("10:00:09", "S9", "r-00000009", "plan", all),
		stage("10:00:10", "S13", "r-0000000d", "plan", map[string]int{"in": 1, "out": 1, "cache_read": 1, "cache_write": 2, "cache_write_1h": 2}),
		stage("10:00:10", "S13", "r-0000000d", "build", map[string]int{"in": 0, "out": 1, "cache_read": 2, "cache_write": 2, "cache_write_1h": 3}),
		stage("10:00:10", "S15", "r-0000000f", "plan", map[string]int{"in": 1, "out": 1, "cache_read": 1, "cache_write": 2, "cache_write_1h": 2}),
		stage("10:00:10", "S15", "r-0000000f", "build", map[string]int{"in": 0, "out": 1, "cache_read": 2, "cache_write": 2, "cache_write_1h": 2}),
		stage("10:00:13", "S14", "r-0000000e", "plan", all), stage("10:00:14", "S14", "r-0000000e", "build", nil),
		stage("10:00:11", "S11", "r-0000000b", "plan", all), stage("10:00:12", "S12", "r-0000000c", "plan", off),
	}
	for _, id := range []string{"1", "2", "3", "4", "6", "7", "8", "9", "b", "c", "d", "e", "f"} {
		j = append([]string{start("09:59:00", "H", "r-0000000"+id, "QA-1", "named")}, j...)
	}
	// one part of the transcript unknown: a null usage, a write with no split (only the total), a line not read
	nullUsage := strings.Replace(model("h", "10:00:01", ""), `"usage":{`, `"usage":null,"x":{`, 1)
	files := map[string][]string{
		"S7.jsonl": {model("g", "10:00:00", ""), nullUsage}, "S8.jsonl": {totalOnly("t", "10:00:00")}, "S9.jsonl": {model("u", "10:00:00", ""), "{torn"},
		"S1.jsonl": {model("a", "10:00:00", "")}, "S2.jsonl": {model("b", "10:00:00", "")}, "S3.jsonl": {model("c", "10:00:00", "")},
		"S4.jsonl": {model("d", "10:00:00", "")}, "S6.jsonl": {model("e", "10:00:00", "tuA")}, "S6/subagents/x.jsonl": {model("f", "10:00:01", "")},
		"S6/subagents/x.meta.json": {`{"toolUseId":"tuA","spawnDepth":1}`},
		// N3: a person's line, no request; N2: a string server count
		"S11.jsonl": {human("10:00:00")}, "S12.jsonl": {served("s", "10:00:00")},
		"S13.jsonl": {model("w", "10:00:00", "")}, "S14.jsonl": {model("x", "10:00:00", "")}, "S15.jsonl": {model("y", "10:00:00", "")},
	}
	s := world(t, j, files)
	verdicts := func(usage string, rt []Rate) map[string]string {
		out := map[string]string{}
		for _, r := range Capture(s, rt, usage).Recon {
			out[r.Session] = r.Verdict
		}
		return out
	}
	rows := []struct {
		name, usage, session, want string
		bare                       bool
	}{
		{"equal sums agree", "", "S1", "agree", false},
		{"1h write differs: tokens and money from .. to ..", "", "S2", "differs: cache_write_1h from 4 to 5; money from USD 0.00005 to USD 0.000055", false},
		{"no rate row: money is unmeasured, the tokens still differ", "", "S2", "differs: cache_write_1h from 4 to 5; money from unmeasured to unmeasured", true},
		{"no tokens on the event", "", "S3", "not measured", false},
		// two launches of S4 each report the whole fixture count: their sum is twice the transcript's one request
		{"a resumed session: the launches' sum against one request differs", "", "S4", "differs: in from 2 to 1, out from 4 to 2, cache_read from 6 to 3, cache_write from 8 to 4, cache_write_1h from 10 to 5; money from USD 0.00011 to USD 0.000055", false},
		{"a resumed session whose launches sum to the transcript agrees", "", "S13", "agree", false},
		{"a resumed session off by one token in its sum differs", "", "S15", "differs: cache_write_1h from 4 to 5; money from USD 0.00005 to USD 0.000055", false},
		{"a resumed session with a launch with no counts", "", "S14", "not measured: launch 2 of 2 gave no counts", false},
		{"profile usage source is the transcript", "transcript", "S1", "not independent", false},
		{"profile usage unknown", "unknown: no result usage read (N8)", "S1", "not measured: no result usage read (N8)", false},
		{"a usage source nobody named is not independent", "result_line", "S1", "not measured: usage source result_line", false},
		{"gap equal to the children's sum", "", "S6", "differs: in from 1 to 2, out from 2 to 4, cache_read from 3 to 6, cache_write from 4 to 8, cache_write_1h from 5 to 10; money from USD 0.000055 to USD 0.00011; the gap equals the children's sum", false},
		{"a null usage request: its counts unknown, never agree", "", "S7", "not measured: in, out, cache_read, cache_write, cache_write_1h", false},
		{"a write with only the total: both write kinds unknown", "", "S8", "not measured: cache_write, cache_write_1h", false},
		{"a line not read may be a request", "", "S9", "not measured: unread lines: 1", false},
		{"no model read: money names it, never models mixed", "", "S11", "differs: in from 1 to 0, out from 2 to 0, cache_read from 3 to 0, cache_write from 4 to 0, cache_write_1h from 5 to 0; money unmeasured: no model", false},
		{"a server count that is not a number: money unmeasured, never priced as 0 uses", "", "S12", "differs: cache_write_1h from 4 to 5; money from unmeasured to unmeasured", false},
	}
	for _, r := range rows {
		rt := rates(t)
		if r.bare {
			rt = nil
		}
		if got := verdicts(r.usage, rt)[r.session]; got != r.want {
			t.Errorf("%s: got %q want %q", r.name, got, r.want)
		}
	}
}
