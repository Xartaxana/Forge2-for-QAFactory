// card: C3-2, C4-14, A45
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func invoke(t *testing.T, root string, want int, args ...string) string {
	t.Helper()
	var b bytes.Buffer
	if code := run(root, args, &b); code != want {
		t.Fatalf("%v: exit %d: %s", args, code, b.String())
	}
	return b.String()
}

func cleanCaller(t *testing.T) {
	t.Helper()
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_STORY", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_HOST_PROFILE", "FACTORY_SAFE_COPY", "FACTORY_TRUST_SHA256"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func fixture(t *testing.T) (string, string) {
	t.Helper()
	cleanCaller(t)
	src := t.TempDir()
	if err := os.CopyFS(filepath.Join(src, "data"), os.DirFS("../../data")); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(filepath.Join(src, "craft"), os.DirFS("../../craft")); err != nil {
		t.Fatal(err)
	}
	profiles, err := os.ReadDir(filepath.Join(src, "data", "hosts"))
	if err != nil || len(profiles) == 0 {
		t.Fatal("missing shipped profiles", err)
	}
	if err = os.MkdirAll(filepath.Join(src, "bin", "sample"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"START.md", "bin/sample/factory"} {
		if err = os.WriteFile(filepath.Join(src, filepath.FromSlash(name)), []byte("fixture"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	dest, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	digest := strings.TrimSpace(invoke(t, src, 0, "install", "--digest"))
	invoke(t, src, 0, "install", "--project", dest, "--trust-sha256", digest)
	t.Chdir(dest)
	root := filepath.Join(dest, ".light-factory", "factory")
	invoke(t, root, 1, "host_adapter", "list")
	t.Setenv("FACTORY_SAFE_COPY", dest)
	invoke(t, root, 1, "host_adapter", "list")
	t.Setenv("FACTORY_TRUST_SHA256", digest)
	invoke(t, root, 1, "context", "--free")
	invoke(t, root, 0, "host_adapter", "probe", "--profile", strings.TrimSuffix(profiles[0].Name(), ".yaml"))
	return root, digest
}

// Expected from C3-2 K20: one start, then the current ticket on reread.
func TestInstalledRequest(t *testing.T) {
	root, digest := fixture(t)
	invoke(t, root, 0, "knowledge", "add", "--text", "Use sample data", "--source", "found:README", "--by", "session", "--scope", "project", "--applies", "all")
	first := invoke(t, root, 0, "context", "--free")
	id := regexp.MustCompile("request (r-[a-f0-9]{8}) started").FindStringSubmatch(first)
	if len(id) != 2 || !strings.Contains(first, "Use sample data") || !strings.Contains(first, "LOCAL-1 (assigned)") || !strings.Contains(first, "UNPROVEN") {
		t.Fatalf("missing context: %s", first)
	}
	invoke(t, root, 0, "journal", "refile", "--request", id[1], "--to", "PROJ-7")
	again := invoke(t, root, 0, "context", "--free", "--request", id[1])
	if !strings.Contains(again, "PROJ-7") || !strings.Contains(again, id[1]+" reprinted") {
		t.Fatal(again)
	}
	checkStarts(t, 1)
	t.Setenv("FACTORY_TRUST_SHA256", strings.Repeat("0", 64))
	invoke(t, root, 1, "context", "--free")
	t.Setenv("FACTORY_TRUST_SHA256", digest)
	invoke(t, root, 2, "journal", "refile", "--request", id[1])
	for _, key := range []string{"FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_STORY"} {
		t.Setenv(key, "")
		invoke(t, root, 1, "context", "--free")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("FACTORY_KIND", "")
	invoke(t, root, 1, "install", "--digest")
	invoke(t, root, 1, "context", "--free")
	checkStarts(t, 1)
}

func checkStarts(t *testing.T, n int) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(".light-factory", "requests", "journal.jsonl"))
	if err != nil || strings.Count(string(b), "free_start") != n {
		t.Fatalf("starts: %s %v", b, err)
	}
}

// A45 and C4-1. Empty launch fields still identify a caller inside a stage.
func TestOperatorRejectsPartialLaunchBeforeLookup(t *testing.T) {
	cleanCaller(t)
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_STORY"} {
		for _, value := range []string{"", "attempt-X"} {
			t.Run(key+"-"+value, func(t *testing.T) {
				t.Setenv(key, value)
				for _, args := range [][]string{{"story", "start", "--story", "QA", "--route", "none", "--follows", "story", "--mode", "live"}, {"install", "--digest"}, {"host_adapter", "list"}} {
					got := invoke(t, "missing", 1, args...)
					if !strings.Contains(got, "launch") {
						t.Fatal(args, got)
					}
				}
				if key != "FACTORY_STORY" {
					got := invoke(t, "missing", 1, "context", "--free")
					if !strings.Contains(got, "launch") {
						t.Fatal(got)
					}
				}
			})
		}
	}
}
