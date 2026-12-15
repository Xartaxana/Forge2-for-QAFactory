// card: C3-2, C4-14

package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/install"
)

type usageErr struct{}

func (usageErr) Error() string { return "bad use" }
func (usageErr) ExitCode() int { return 2 }

// expected from: refusals keep their door (RULES Refusals and doors); g4 finding 12 exit 2 for usage.
func TestReport(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code int
		out  string
	}{{nil, 0, ""}, {errors.New("token abc"), 1, "token ###\n"}, {usageErr{}, 2, "bad use\n"}} {
		var b bytes.Buffer
		if got := report(&b, tc.err, func(s string) string { return strings.ReplaceAll(s, "abc", "###") }); got != tc.code || b.String() != tc.out {
			t.Errorf("%v: exit %d out %q", tc.err, got, b.String())
		}
	}
	if report(failedWriter{}, errors.New("x"), nil) != 1 {
		t.Error("a failed writer must keep the exit code")
	}
}

// installed makes a project holding the real package, the way an operator does.
func installed(t *testing.T) (string, string) {
	t.Helper()
	for _, k := range []string{"FACTORY_KIND", "FACTORY_STAGE", "FACTORY_GROUP", "FACTORY_AGENT", "FACTORY_ATTEMPT", "FACTORY_STORY"} {
		t.Setenv(k, "")
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src := t.TempDir()
	if err = os.CopyFS(filepath.Join(src, "data"), os.DirFS("../../data")); err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Join(src, "bin", "t"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(src, "START.md"), []byte("start"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(src, "bin", "t", "factory"), []byte("binary"), 0o600); err != nil {
		t.Fatal(err)
	}
	var digest bytes.Buffer
	if err = install.Run(src, versionLine(), []string{"--digest"}, &digest); err != nil {
		t.Fatal(err)
	}
	sum := strings.TrimSpace(digest.String())
	if err = install.Run(src, versionLine(), []string{"--project", project, "--trust-sha256", sum}, io.Discard); err != nil {
		t.Fatal(err)
	}
	t.Chdir(project)
	t.Setenv("FACTORY_TRUST_SHA256", sum)
	return project, filepath.Join(project, ".light-factory", "factory")
}

func TestApprovedStoreAndPrepare(t *testing.T) {
	project, pkg := installed(t)
	if _, err := approvedStore(pkg); err == nil || !strings.Contains(err.Error(), "FACTORY_SAFE_COPY") {
		t.Fatalf("no approved copy must name the variable: %v", err)
	}
	t.Setenv("FACTORY_SAFE_COPY", project)
	s, err := approvedStore(pkg)
	if err != nil || s.Redact == nil {
		t.Fatalf("approved store: %v", err)
	}
	t.Setenv("FACTORY_ATTEMPT", "")
	if _, err = approvedStore(pkg); err == nil || !strings.Contains(err.Error(), "FACTORY_ATTEMPT") {
		t.Fatalf("launch field: %v", err)
	}
	if err = os.Unsetenv("FACTORY_ATTEMPT"); err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, false, io.Discard); err == nil || !strings.Contains(err.Error(), "host_adapter probe") {
		t.Fatalf("no probe must name its door: %v", err)
	}
	// the profile id is data: the first profile file of the installed package.
	profiles, err := filepath.Glob(filepath.Join(pkg, "data", "hosts", "*.yaml"))
	if err != nil || len(profiles) == 0 {
		t.Fatalf("the installed package holds no host profile: %v", err)
	}
	sort.Strings(profiles)
	id := strings.TrimSuffix(filepath.Base(profiles[0]), ".yaml")
	if err = hostadapter.Run(s, []string{"probe", "--profile", id}, io.Discard); err != nil {
		t.Fatal(err)
	}
	var warn bytes.Buffer
	if err = prepare(&s, false, &warn); err != nil || warn.Len() != 0 {
		t.Fatalf("without records: %v %q", err, warn.String())
	}
	if err = prepare(&s, true, &warn); err != nil || warn.Len() != 0 {
		t.Fatalf("records: %v %q", err, warn.String())
	}
	// g2 finding 1: a knowledge file nobody can read warns and the journal goes on.
	if err = os.WriteFile(filepath.Join(s.Work, "knowledge.yaml"), []byte("version: 1\nevents: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err = prepare(&s, true, &warn); err != nil || !strings.HasPrefix(warn.String(), "project knowledge: unavailable -- ") || s.Prefix != "" {
		t.Fatalf("broken knowledge: %v %q", err, warn.String())
	}
	if _, err = approvedStore(pkg); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if code := run(pkg, []string{"knowledge", "list"}, &out); code != 1 {
		t.Fatalf("knowledge itself keeps its refusal: exit %d %q", code, out.String())
	}
}

// g4 finding 12: bad words give usage on stderr, exit 2, outside any project.
func TestUsageBeforeStore(t *testing.T) {
	t.Chdir(t.TempDir())
	var errs bytes.Buffer
	stderr = &errs
	t.Cleanup(func() { stderr = os.Stderr })
	for _, args := range [][]string{{"journal"}, {"journal", "bogus"}, {"knowledge", "applicable", "x"}, {"knowledge", "list", "a", "b"},
		{"host_adapter", "list", "x"}, {"host_adapter", "probe", "a", "b", "c"}, {"install"}, {"install", "bogus"}} {
		errs.Reset()
		var out bytes.Buffer
		if code := run("../..", args, &out); code != 2 || out.Len() != 0 || !strings.HasPrefix(errs.String(), "usage: factory "+args[0]) {
			t.Errorf("%v: exit %d out %q err %q", args, code, out.String(), errs.String())
		}
	}
	// at the edge: the largest accepted shapes still reach the store.
	for _, args := range [][]string{{"journal", "tickets"}, {"knowledge", "list", "--all"}, {"host_adapter", "probe", "--profile", "x"}} {
		var out bytes.Buffer
		errs.Reset()
		if code := run("../..", args, &out); code != 1 || !strings.Contains(out.String(), "no root") || errs.Len() != 0 {
			t.Errorf("%v: exit %d out %q err %q", args, code, out.String(), errs.String())
		}
	}
}
