// card: C4-6

package dashboard

import (
	"bytes"
	"factory/tools/local"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestRateAdd(t *testing.T) {
	good := []string{"--model", "claude-x", "--in", "1.5", "--out", "7", "--cache-read", "0.5", "--cache-write", "2", "--currency", "EUR", "--tariff-date", "2026-12-01", "--source", "my invoice"}
	set := func(flag, v string) []string { // good with one flag's value replaced
		a := slices.Clone(good)
		a[slices.Index(a, "--"+flag)+1] = v
		return a
	}
	without := func(flag string) []string {
		i := slices.Index(good, "--"+flag)
		return slices.Delete(slices.Clone(good), i, i+2)
	}
	row := func(in, date string) string {
		return fmt.Sprintf(`- {"model": "claude-x", "in": %s, "out": 7, "cache_read": 0.5, "cache_write": 2, "currency": "EUR", "tariff_date": %q, "source": "my invoice", "basis": "project"}`+"\n", in, date)
	}
	want, next := row("1.5", "2026-12-01"), row("1.5", "2026-12-02")
	cases := []struct {
		name  string
		env   map[string]string
		args  []string
		prior string // her file before the call
		line  string // the file after a success; "" = a refusal that leaves prior
		err   string
		first bool // the first success row: the same row again is refused with the file byte-equal, a next-day row is not refused
	}{
		{name: "valid row on a fresh root, then the duplicate and the next day", args: good, line: want, first: true},
		{name: "free ticket alone is no launch", env: map[string]string{"FACTORY_STORY": "QA-1"}, args: good, line: want},
		{name: "quotes, spaces, non-ASCII stay text", args: []string{"--model", `m"é ü`, "--in", "1", "--out", "1", "--cache-read", "1", "--cache-write", "1", "--currency", "ЕВР", "--tariff-date", "2026-12-01", "--source", "s"},
			line: `- {"model": "m\"é ü", "in": 1, "out": 1, "cache_read": 1, "cache_write": 1, "currency": "ЕВР", "tariff_date": "2026-12-01", "source": "s", "basis": "project"}` + "\n"},
		{name: "--in 12 digits passes", args: set("in", "123456789012"), line: row("123456789012", "2026-12-01")},
		{name: "CRLF in her file reads", args: set("tariff-date", "2026-12-02"), prior: strings.TrimSuffix(want, "\n") + "\r\n", line: strings.TrimSuffix(want, "\n") + "\r\n" + next},
		{name: "launch env refused with the door", env: map[string]string{"FACTORY_KIND": ""}, args: good, err: "run it in your terminal"},
		{name: "--in 13 digits refused naming --in", args: set("in", "1234567890123"), err: "--in"},
		{name: "bad date names the field", args: set("tariff-date", "2026-6-1"), err: "tariff_date"},
		{name: "rate mask names the flag", args: set("cache-read", ".5"), err: "--cache-read"},
		{name: "prompt_over not positive", args: append(slices.Clone(good), "--prompt-over", "0"), err: "--prompt-over"},
		{name: "empty argument", args: append(slices.Clone(good), "--speed", ""), err: "--speed needs a value"},
		{name: "flag given twice", args: append(slices.Clone(good), "--in", "2"), err: "--in is given twice"},
		{name: "unknown flag", args: append(slices.Clone(good), "--bogus", "1"), err: "--bogus"},
		{name: "no source", args: without("source"), err: "--source is needed"},
		{name: "no in", args: without("in"), err: "--in is needed"},
		{name: "no out", args: without("out"), err: "--out is needed"},
		{name: "no cache-read", args: without("cache-read"), err: "--cache-read is needed"},
		{name: "no cache-write", args: without("cache-write"), err: "--cache-write is needed"},
		{name: "BOM line in her file names the line and the door", args: good, prior: "\ufeff" + want, err: "line 1"},
		{name: "the door of an unreadable file names the file", args: good, prior: "not a row\n", err: "fix or remove that line of"},
		{name: "duplicate in her file", args: good, prior: want, err: "never edited"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			if _, set := c.env["FACTORY_KIND"]; !set {
				t.Setenv("FACTORY_KIND", "") // restored after the test; an inherited launch env must not decide the row
				if err := os.Unsetenv("FACTORY_KIND"); err != nil {
					t.Fatal(err)
				}
			}
			repo := t.TempDir()
			if c.line != "" { // git only where a row is written: the repo must stay clean
				if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
					t.Skip("no git:", string(out))
				}
			}
			s := local.Store{Work: filepath.Join(repo, ".light-factory")}
			rates := filepath.Join(s.Work, "dashboard", "rates.yaml")
			if err := os.MkdirAll(s.Work, 0o700); err != nil {
				t.Fatal(err)
			}
			if c.prior != "" {
				if err := os.Mkdir(filepath.Dir(rates), 0o700); err != nil || os.WriteFile(rates, []byte(c.prior), 0o600) != nil {
					t.Fatal("prior file", err)
				}
			}
			err := Run(s, append([]string{"rate", "add"}, c.args...), &bytes.Buffer{})
			got, _ := os.ReadFile(rates)
			wantFile := cmpOr(c.line, c.prior)
			if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) || string(got) != wantFile {
				t.Fatalf("err %v, file %q; want err %q, file %q", err, got, c.err, wantFile)
			}
			if c.err != "" && c.prior == "" {
				if _, e := os.Stat(filepath.Join(s.Work, "dashboard")); e == nil {
					t.Fatal("a refusal left the folder")
				}
			}
			if c.line == "" {
				return
			}
			if ig, e := os.ReadFile(filepath.Join(s.Work, "dashboard", ".gitignore")); c.prior == "" && (e != nil || string(ig) != "*\n") {
				t.Fatalf(".gitignore %q", ig)
			}
			if st, e := exec.Command("git", "-C", repo, "status", "--porcelain").Output(); e != nil || c.prior == "" && len(st) != 0 { // a prior folder is the test's own, made without the ignore
				t.Fatalf("project repo not clean: %s", st)
			}
			if l := Load("absent", rates); len(l.Notes) != 0 {
				t.Fatalf("her file does not read back: %v", l.Notes)
			}
			if c.first {
				again(t, s, rates, c.args, set("tariff-date", "2026-12-02"), got)
			}
		})
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// again runs the same row (refused, the file byte-equal: review t-10633LOQ F4 probe M3) and then a next-day row (added, not refused by an OS message).
func again(t *testing.T, s local.Store, rates string, same, nextDay []string, before []byte) {
	t.Helper()
	if err := Run(s, append([]string{"rate", "add"}, same...), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "never edited") {
		t.Fatalf("same row twice: %v", err)
	}
	if got, _ := os.ReadFile(rates); !bytes.Equal(got, before) {
		t.Fatalf("a duplicate refusal changed the file: %q", got)
	}
	if err := Run(s, append([]string{"rate", "add"}, nextDay...), &bytes.Buffer{}); err != nil {
		t.Fatalf("second row: %v", err)
	}
	if got, _ := os.ReadFile(rates); strings.Count(string(got), "\n") != 2 {
		t.Fatalf("two rows expected: %q", got)
	}
}

func TestRateAddVerbTable(t *testing.T) {
	for _, args := range [][]string{{"nope"}, {"rate"}, {"rate", "del"}, {"rate", "add"}} {
		err := Run(local.Store{}, args, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "use factory dashboard") || CheckArgs(args) == nil {
			t.Errorf("%v: %v", args, err)
		}
	}
}
