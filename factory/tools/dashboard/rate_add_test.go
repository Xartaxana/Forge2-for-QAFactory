// card: C4-6

package dashboard

import (
	"bytes"
	"factory/tools/local"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRateAdd(t *testing.T) {
	good := []string{"--model", "claude-x", "--in", "1.5", "--out", "7", "--currency", "EUR", "--tariff-date", "2026-12-01", "--source", "my invoice"}
	with := func(kv ...string) []string { return append(append([]string{}, good...), kv...) }
	const want = `- {"model": "claude-x", "in": 1.5, "out": 7, "currency": "EUR", "tariff_date": "2026-12-01", "source": "my invoice", "basis": "project"}` + "\n"
	cases := []struct {
		name string
		env  map[string]string
		args []string
		line string // the file after the call; "" = nothing written
		err  string
	}{
		{name: "valid row, measure/rates.yaml form plus basis project", args: good, line: want},
		{name: "free ticket alone is no launch", env: map[string]string{"FACTORY_STORY": "QA-1"}, args: good, line: want},
		{name: "launch env refused with the door", env: map[string]string{"FACTORY_KIND": ""}, args: good, err: "run it in your terminal"},
		{name: "bad date names the field", args: append(append([]string{}, good[:6]...), "--currency", "EUR", "--tariff-date", "2026-6-1", "--source", "s"), err: "tariff_date"},
		{name: "rate mask names the flag", args: with("--cache-read", ".5"), err: "--cache-read"},
		{name: "prompt_over not positive", args: with("--prompt-over", "0"), err: "--prompt-over"},
		{name: "empty argument", args: with("--speed", ""), err: "--speed needs a value"},
		{name: "flag given twice", args: with("--in", "2"), err: "--in is given twice"},
		{name: "no source", args: good[:len(good)-2], err: "--source is needed"},
		{name: "quotes, spaces, non-ASCII stay text", args: []string{"--model", `m"é ü`, "--currency", "ЕВР", "--tariff-date", "2026-12-01", "--source", "s"},
			line: `- {"model": "m\"é ü", "currency": "ЕВР", "tariff_date": "2026-12-01", "source": "s", "basis": "project"}` + "\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := t.TempDir()
			if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
				t.Skip("no git:", string(out))
			}
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			if _, set := c.env["FACTORY_KIND"]; !set {
				t.Setenv("FACTORY_KIND", "") // restored after the test; an inherited launch env must not decide the row
				if err := os.Unsetenv("FACTORY_KIND"); err != nil {
					t.Fatal(err)
				}
			}
			s := local.Store{Work: filepath.Join(repo, ".light-factory")}
			if err := os.Mkdir(s.Work, 0o700); err != nil {
				t.Fatal(err)
			}
			err := Run(s, append([]string{"rate", "add"}, c.args...), &bytes.Buffer{})
			got, rerr := os.ReadFile(filepath.Join(s.Work, "dashboard", "rates.yaml"))
			if rerr != nil && c.line != "" {
				t.Fatal(rerr)
			}
			if (err == nil) != (c.err == "") || err != nil && !strings.Contains(err.Error(), c.err) || string(got) != c.line {
				t.Fatalf("err %v, file %q; want err %q, file %q", err, got, c.err, c.line)
			}
			if c.err != "" {
				if _, e := os.Stat(filepath.Join(s.Work, "dashboard")); e == nil {
					t.Fatal("a refusal left the folder")
				}
				return
			}
			if ig, e := os.ReadFile(filepath.Join(s.Work, "dashboard", ".gitignore")); e != nil || string(ig) != "*\n" {
				t.Fatalf(".gitignore %q", ig)
			}
			if st, e := exec.Command("git", "-C", repo, "status", "--porcelain").Output(); e != nil || len(st) != 0 {
				t.Fatalf("project repo not clean: %s", st)
			}
			if l := Load("absent", filepath.Join(s.Work, "dashboard", "rates.yaml")); len(l.Notes) != 0 {
				t.Fatalf("her file does not read back: %v", l.Notes)
			}
			if err := Run(s, append([]string{"rate", "add"}, c.args...), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "never edited") {
				t.Fatalf("same row twice: %v", err)
			}
		})
	}
	if err := Run(local.Store{}, []string{"nope"}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "rate add") {
		t.Fatalf("unknown verb: %v", err)
	}
}
