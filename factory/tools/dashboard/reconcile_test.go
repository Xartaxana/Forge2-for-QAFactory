// card: t-10619LOQ (node N2 CAPTURE; reconciliation rows by Q2)

package dashboard

import "testing"

// TestReconcile: the second sum of a launched session, each verdict a named word (Q2, success 3b, P18). The launch's counts
// equal the fixture request's (in 1, out 2, cache_read 3, 5m 4, 1h 5) in S1; the others change one thing.
func TestReconcile(t *testing.T) {
	all := map[string]int{"in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 5}
	off := map[string]int{"in": 1, "out": 2, "cache_read": 3, "cache_write": 4, "cache_write_1h": 4}
	j := []string{
		stage("10:00:01", "S1", "r-00000001", "plan", all), stage("10:00:02", "S2", "r-00000002", "plan", off),
		stage("10:00:03", "S3", "r-00000003", "plan", nil),
		stage("10:00:04", "S4", "r-00000004", "plan", all), stage("10:00:05", "S4", "r-00000004", "build", all),
		stage("10:00:06", "S6", "r-00000006", "plan", all),
	}
	for _, id := range []string{"1", "2", "3", "4", "6"} {
		j = append([]string{start("09:59:00", "H", "r-0000000"+id, "QA-1", "named")}, j...)
	}
	files := map[string][]string{
		"S1.jsonl": {model("a", "10:00:00", "")}, "S2.jsonl": {model("b", "10:00:00", "")}, "S3.jsonl": {model("c", "10:00:00", "")},
		"S4.jsonl": {model("d", "10:00:00", "")}, "S6.jsonl": {model("e", "10:00:00", "tuA")}, "S6/subagents/x.jsonl": {model("f", "10:00:01", "")},
		"S6/subagents/x.meta.json": {`{"toolUseId":"tuA","spawnDepth":1}`},
	}
	s := world(t, j, files)
	verdicts := func(usage string) map[string]string {
		out := map[string]string{}
		for _, r := range Capture(s, rates(t), usage).Recon {
			out[r.Session] = r.Verdict
		}
		return out
	}
	rows := []struct{ name, usage, session, want string }{
		{"equal sums agree", "", "S1", "second sum: agree"},
		{"1h write differs: tokens and money from .. to ..", "", "S2", "second sum: differs: cache_write_1h from 4 to 5; money from USD 0.00005 to USD 0.000055"},
		{"no tokens on the event", "", "S3", "second sum: not measured"},
		{"one session named by two events", "", "S4", "second sum: not measured: resumed session"},
		{"profile usage source is the transcript", "transcript", "S1", "second sum: not independent"},
		{"profile usage unknown", "unknown: no result usage read (N8)", "S1", "second sum: not measured: no result usage read (N8)"},
		{"gap equal to the children's sum", "", "S6", "second sum: differs: in from 1 to 2, out from 2 to 4, cache_read from 3 to 6, cache_write from 4 to 8, cache_write_1h from 5 to 10; money from USD 0.000055 to USD 0.00011; the gap equals the children's sum"},
	}
	for _, r := range rows {
		if got := verdicts(r.usage)[r.session]; got != r.want {
			t.Errorf("%s: got %q want %q", r.name, got, r.want)
		}
	}
}
