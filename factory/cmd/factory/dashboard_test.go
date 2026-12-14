// card: C4-6

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Expected from the Cost capture spec N4, F7 and the operator-only pilot.
func TestDashboardSnapshot(t *testing.T) {
	root, _ := fixture(t)
	work := filepath.Join(".light-factory", "dashboard")
	page := filepath.Join(work, "index.html")
	for _, key := range []string{"FACTORY_KIND", "FACTORY_STORY", "FACTORY_GROUP", "FACTORY_STAGE", "FACTORY_AGENT", "FACTORY_ATTEMPT"} {
		t.Setenv(key, "")
		invoke(t, root, 1, "dashboard", "page")
		if out := invoke(t, root, 1, "dashboard", "serve"); !strings.Contains(out, "terminal") {
			t.Fatal("launch refusal must name the operator terminal")
		}
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(page); !os.IsNotExist(err) {
		t.Fatal("a launched context wrote the page", err)
	}
	text := invoke(t, root, 0, "dashboard", "page")
	if !strings.Contains(text, "dashboard/index.html") || strings.Contains(text, "USD") {
		t.Fatal(text)
	}
	data, err := os.ReadFile(page)
	if err != nil || !strings.Contains(string(data), "unmeasured") || strings.Contains(string(data), "0.00 USD") {
		t.Fatal("absent data must stay unknown", err)
	}
	name := filepath.Join(work, "runs.json")
	if err := os.WriteFile(name, []byte(`{"schema":"cost-pilot/1","ticket":"QA-7","runs":[{"run":"r1","arm":"free","sessions":[{"id":"s1"}]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	invoke(t, root, 0, "dashboard", "page", "--input", "runs.json")
	data, err = os.ReadFile(page)
	if err != nil || !strings.Contains(string(data), "QA-7") || !strings.Contains(string(data), "missing export") {
		t.Fatal("missing export must be visible", err)
	}
	invoke(t, root, 1, "dashboard", "page", "--input", "../runs.json")
	if err := os.Remove(filepath.Join(work, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	invoke(t, root, 1, "dashboard", "page")
	if _, err := os.Stat(filepath.Join(work, ".gitignore")); !os.IsNotExist(err) {
		t.Fatal("must not replace a removed ignore", err)
	}
}
