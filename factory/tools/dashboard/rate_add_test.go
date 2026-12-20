// card: C4-6

package dashboard

import (
	"bytes"
	"cmp"
	"factory/tools/local"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// rateCase is one row of TestRateAdd.
type rateCase struct {
	name     string
	env      map[string]string
	args     []string
	prior    string   // her file before the call
	block    bool     // a plain file stands where the folder belongs
	ratesDir bool     // a folder stands where her rates file belongs: a read error, no line to fix
	line     string   // the file after a success; "" = a refusal that leaves prior
	err      string   // a part of the refusal; "" = success
	next     []string // after the first success row: this next-day row is added, not refused by an OS message
}

func TestRateAdd(t *testing.T) {
	good := []string{"--model", "m-x", "--in", "1.5", "--out", "7", "--cache-read", "0.5", "--cache-write", "2", "--currency", "EUR", "--tariff-date", "2026-12-01", "--source", "my invoice"}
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
		return fmt.Sprintf(`- {"model": "m-x", "in": %s, "out": 7, "cache_read": 0.5, "cache_write": 2, "currency": "EUR", "tariff_date": %q, "source": "my invoice", "basis": "project"}`+"\n", in, date)
	}
	want, next := row("1.5", "2026-12-01"), row("1.5", "2026-12-02")
	cy := string([]rune{0x415, 0x412, 0x420}) // a non-Latin currency, built from runes: factory/ files carry no Cyrillic (C1-2)
	cases := []rateCase{
		{name: "valid row on a fresh root, then the next day", args: good, line: want, next: set("tariff-date", "2026-12-02")},
		{name: "free ticket alone is no launch", env: map[string]string{"FACTORY_STORY": "QA-1"}, args: good, line: want},
		{name: "quotes, spaces, non-ASCII stay text", args: []string{"--model", `m"é ü`, "--in", "1", "--out", "1", "--cache-read", "1", "--cache-write", "1", "--currency", cy, "--tariff-date", "2026-12-01", "--source", "s"},
			line: `- {"model": "m\"é ü", "in": 1, "out": 1, "cache_read": 1, "cache_write": 1, "currency": "` + cy + `", "tariff_date": "2026-12-01", "source": "s", "basis": "project"}` + "\n"},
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
		{name: "no model", args: without("model"), err: "--model is needed"},
		{name: "no in", args: without("in"), err: "--in is needed"},
		{name: "no out", args: without("out"), err: "--out is needed"},
		{name: "no cache-read", args: without("cache-read"), err: "--cache-read is needed"},
		{name: "no cache-write", args: without("cache-write"), err: "--cache-write is needed"},
		{name: "no currency", args: without("currency"), err: "--currency is needed"},
		{name: "no tariff-date", args: without("tariff-date"), err: "--tariff-date is needed"},
		{name: "a folder where her rates file belongs names the file, no line", args: good, ratesDir: true, err: "cannot be read"},
		{name: "BOM line in her file names the line and the door", args: good, prior: "\ufeff" + want, err: "line 1"},
		{name: "the door of an unreadable file names the file", args: good, prior: "not a row\n", err: "fix or remove that line of"},
		{name: "a file where the folder belongs is refused naming the folder", args: good, block: true, err: "dashboard is a link or not a folder"},
		{name: "duplicate in her file", args: good, prior: want, err: "never edited"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { rateRow(t, c) })
	}
}

func rateRow(t *testing.T, c rateCase) {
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
	folder := filepath.Join(s.Work, "dashboard")
	rates := filepath.Join(folder, "rates.yaml")
	if err := os.MkdirAll(s.Work, 0o700); err != nil {
		t.Fatal(err)
	}
	if c.block {
		if err := os.WriteFile(folder, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if c.ratesDir {
		if err := os.MkdirAll(rates, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if c.prior != "" {
		if err := os.Mkdir(folder, 0o700); err != nil || os.WriteFile(rates, []byte(c.prior), 0o600) != nil {
			t.Fatal("prior file", err)
		}
	}
	err := Run(s, append([]string{"rate", "add"}, c.args...), &bytes.Buffer{})
	got, readErr := os.ReadFile(rates)
	if readErr != nil { // an absent file, or the folder of the ratesDir row, holds no row
		got = nil
	}
	wantFile := cmp.Or(c.line, c.prior)
	if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) || string(got) != wantFile {
		t.Fatalf("err %v, file %q; want err %q, file %q", err, got, c.err, wantFile)
	}
	if info, e := os.Lstat(folder); c.err != "" && c.prior == "" && !c.ratesDir && e == nil && info.IsDir() {
		t.Fatal("a refusal left the folder")
	}
	if c.line == "" {
		return
	}
	if ig, e := os.ReadFile(filepath.Join(folder, ".gitignore")); c.prior == "" && (e != nil || string(ig) != "*\n") {
		t.Fatalf(".gitignore %q", ig)
	}
	if st, e := exec.Command("git", "-C", repo, "status", "--porcelain").Output(); e != nil || c.prior == "" && len(st) != 0 { // a prior folder is the test's own, made without the ignore
		t.Fatalf("project repo not clean: %s", st)
	}
	if l := Load("absent", rates); len(l.Notes) != 0 {
		t.Fatalf("her file does not read back: %v", l.Notes)
	}
	if c.next != nil {
		if err := Run(s, append([]string{"rate", "add"}, c.next...), &bytes.Buffer{}); err != nil {
			t.Fatalf("second row: %v", err)
		}
		if got, err := os.ReadFile(rates); err != nil || strings.Count(string(got), "\n") != 2 {
			t.Fatalf("two rows expected: %q", got)
		}
	}
}

// TestRateAddVerbTable is the junction row: the verb table refuses a bare `rate add` with the form before any project is read.
func TestRateAddVerbTable(t *testing.T) {
	args := []string{"rate", "add"}
	if err := Run(local.Store{}, args, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "use factory dashboard") || CheckArgs(args) == nil {
		t.Errorf("%v: %v", args, err)
	}
	for _, a := range [][]string{{"rate"}, {"rate", "del"}, {"nope"}} { // a verb short of `rate add` is refused, never read past its end (t-10688LOQ A3)
		if CheckArgs(a) == nil {
			t.Errorf("%v accepted", a)
		}
	}
}
