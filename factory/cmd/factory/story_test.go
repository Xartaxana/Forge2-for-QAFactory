// card: C4-1, A27

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type guideView struct {
	Mode       string `json:"mode"`
	Path       string `json:"path"`
	Route      string `json:"route"`
	Follows    string `json:"follows"`
	Decision   string `json:"decision"`
	HostLaunch string `json:"host_launch"`
	Status     string `json:"status"`
	Stage      *struct {
		ID string `json:"id"`
	} `json:"stage"`
	Report       string `json:"report"`
	ReportSHA256 string `json:"report_sha256"`
}

func readGuide(t *testing.T, raw string) guideView {
	t.Helper()
	var v guideView
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatal(raw, err)
	}
	if v.Mode != "live" || v.Path != "guided" || v.Route != "none" || v.Follows != "story" || v.Decision != "agent_path" || v.HostLaunch != "unproven" {
		t.Fatal("guided result has the wrong launch binding", raw)
	}
	return v
}

func advanceGuide(t *testing.T, root string, want int, packet map[string]any) string {
	t.Helper()
	return invokeJSON(t, root, want, packet, "story", "guide", "advance", "--story", "QA-1")
}

func invokeJSON(t *testing.T, root string, want int, packet any, args ...string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "stage-*.json")
	if err != nil {
		t.Fatal(err)
	}
	previous := os.Stdin
	defer func() {
		os.Stdin = previous
		if err := f.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := json.NewEncoder(f).Encode(packet); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	os.Stdin = f
	return invoke(t, root, want, args...)
}

func guidePackets(t *testing.T) []map[string]any {
	t.Helper()
	b, err := os.ReadFile("../../../measure/runs/thin-pass/story-replay.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Steps []map[string]any `json:"steps"`
	}
	if err = json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for _, step := range f.Steps {
		step["knowledge_given"] = []string{"KN-1"}
		step["knowledge_outcome"] = []map[string]string{{"id": "KN-1", "outcome": "done"}}
	}
	return f.Steps
}

// Expected from C4-1 and A27: resume the same story, preserve a refused record,
// retain evidence across the stages, and finish with one local report.
func TestGuidedStoryInApprovedCopy(t *testing.T) {
	packets := guidePackets(t)
	root, digest := fixture(t)
	t.Setenv("FACTORY_TRUST_SHA256", strings.Repeat("0", 64))
	invoke(t, root, 1, "story", "guide", "start", "--story", "QA-BLOCKED", "--goal", "Not approved")
	if _, err := os.Stat(filepath.Join(".light-factory", "stories", "QA-BLOCKED")); !os.IsNotExist(err) {
		t.Fatal("unapproved story left a record", err)
	}
	t.Setenv("FACTORY_TRUST_SHA256", digest)
	invoke(t, root, 0, "knowledge", "add", "--text", "Use sample data", "--source", "found:README", "--by", "session", "--scope", "project", "--applies", "all")
	first := invoke(t, root, 0, "story", "guide", "start", "--story", "QA-1", "--goal", "Read the empty basket total")
	if v := readGuide(t, first); v.Stage == nil || v.Stage.ID != "sources" || !strings.Contains(first, "KN-1") {
		t.Fatal(first)
	}
	file := filepath.Join(".light-factory", "stories", "QA-1", "record.yaml")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	bad := map[string]any{"stage": "sources", "rows": packets[0]["rows"], "knowledge_given": []string{}}
	advanceGuide(t, root, 1, bad)
	after, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("refusal changed the saved story", err)
	}
	advanceGuide(t, root, 0, packets[0])
	resumed := invoke(t, root, 0, "story", "guide", "resume", "--story", "QA-1")
	if v := readGuide(t, resumed); v.Stage == nil || v.Stage.ID != "product" || !strings.Contains(resumed, "REQ-1") {
		t.Fatal(resumed)
	}
	advanceGuide(t, root, 1, packets[0])
	for _, packet := range packets[1:] {
		advanceGuide(t, root, 0, packet)
	}
	last := invoke(t, root, 0, "story", "guide", "resume", "--story", "QA-1")
	v := readGuide(t, last)
	want := guideReport(t, packets[len(packets)-1])
	if v.Status != "complete" || v.Stage != nil || v.Report != want || v.ReportSHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(want))) || !strings.Contains(last, "not delivered") {
		t.Fatal(last)
	}
	advanceGuide(t, root, 1, packets[len(packets)-1])
	invoke(t, root, 1, "story", "start", "--story", "QA-1")
	if _, err := os.Stat(filepath.Join(".light-factory", "requests", "journal.jsonl")); !os.IsNotExist(err) {
		t.Fatal("guide wrote to the free-request journal", err)
	}
}

func guideReport(t *testing.T, packet map[string]any) string {
	t.Helper()
	rows, ok := packet["rows"].([]any)
	if !ok {
		t.Fatal("expected fixture report rows")
	}
	for _, row := range rows {
		if r, ok := row.(map[string]any); ok && r["section"] == "delivery" {
			if text, ok := r["text"].(string); ok && text != "" {
				return text
			}
		}
	}
	t.Fatal("expected fixture report text")
	return ""
}
