// card: C4-4, L-337JGZ

package runfixture_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	exitcheck "factory/tools/exit_check"
	"factory/tools/local"
	"factory/tools/record"
	runfixture "factory/tools/run_fixture"
)

const story = "BASKET"
const file = "stories/BASKET/facts/basket-receipt.json"

func basket(t *testing.T) local.Store {
	t.Helper()
	s := local.Store{Package: "../..", Work: t.TempDir(), ApprovedDigest: strings.Repeat("a", 64),
		Redact: func(text string) string { return text }}
	if _, err := record.StartLocal(s, story); err != nil {
		t.Fatal(err)
	}
	advance := func(stage string, rows ...record.Draft) {
		t.Helper()
		_, err := record.AdvanceLocal(s, story, stage, rows, func(d record.Story, id string) error {
			if result := exitcheck.Check(s.Package, id, d, nil); result.ExitCode() != 3 || len(result.Debts) != 0 {
				return fmt.Errorf("unexpected checkpoint: %v", result)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// Both chains have the same basket plan. Only SRC-1 supplies its oracle.
	advance("sources", record.Draft{Section: "sources", Fields: map[string]any{"text": "The basket total is five times the item count."}},
		record.Draft{Section: "sources", Fields: map[string]any{"text": "A different source."}},
		record.Draft{Section: "requirements", From: []string{"SRC-1"}, Fields: map[string]any{"source": "SRC-1", "text": "Empty costs zero; two cost ten."}},
		record.Draft{Section: "requirements", From: []string{"SRC-2"}, Fields: map[string]any{"source": "SRC-2", "text": "Empty costs zero; two cost ten."}},
		record.Draft{Section: "understanding", From: []string{"REQ-1", "REQ-2"}, Fields: map[string]any{"goal": "Check the total", "checking": []string{"REQ-1", "REQ-2"}}},
		record.Draft{Section: "questions", Empty: "no_questions"})
	advance("product", record.Draft{Section: "runs", Empty: "no_runs"}, record.Draft{Section: "evidence", Empty: "no_evidence"},
		record.Draft{Section: "findings", From: []string{"REQ-1"}, Fields: map[string]any{"text": "Synthetic only."}})
	advance("plan", record.Draft{Section: "expectations", Fields: map[string]any{"requirement": "REQ-1", "kind": "source"}},
		record.Draft{Section: "expectations", Fields: map[string]any{"requirement": "REQ-2", "kind": "source"}},
		record.Draft{Section: "checks", From: []string{"EXP-1"}, Fields: map[string]any{"requirement": "REQ-1", "then": []string{"zero", "ten"}}},
		record.Draft{Section: "checks", From: []string{"EXP-2"}, Fields: map[string]any{"requirement": "REQ-2", "then": []string{"zero", "ten"}}},
		record.Draft{Section: "diff_hunks", Empty: "no_diff_hunks"})
	return s
}

func current(t *testing.T, s local.Store) *runfixture.Observation {
	t.Helper()
	var got *runfixture.Observation
	if err := record.WithLive(s, story, func(d record.Story) error {
		got = runfixture.Current(s, d)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return got
}

// Expected from C4-4 and Identity and evidence: the exact control bytes
// must belong to this package, story and still-live planned obligation.
func TestPrivateBasketReceipt(t *testing.T) {
	s := basket(t)
	args := []string{"--story", story, "--obligation", "CHK-1.1"}
	if current(t, s) != nil {
		t.Fatal("missing receipt counted")
	}
	if err := runfixture.Run(s, args, io.Discard); err != nil {
		t.Fatal(err)
	}
	original, err := s.Read(file)
	got := current(t, s)
	if err != nil || got == nil || got.Bytes != len(original) || got.SHA256 != fmt.Sprintf("%x", sha256.Sum256(original)) {
		t.Fatal("missing or unbound observation", got, err)
	}
	assertBadFixtureRequests(t, s, args, original)
	results, err := json.Marshal(got.Results)
	if err != nil || !bytes.Contains(original, fmt.Appendf(nil, `"results_bytes":%d,"results_sha256":"%x"`, len(results), sha256.Sum256(results))) {
		t.Fatal("unbound results", err)
	}
	for _, altered := range [][]byte{
		bytes.Replace(original, []byte("failed"), []byte("passed"), 1),
		bytes.Replace(original, []byte("BASKET"), []byte("SECOND"), 1),
		bytes.Replace(original, []byte("basket-price/1"), []byte("basket-price/0"), 1),
		bytes.Replace(original, []byte(s.ApprovedDigest), bytes.Repeat([]byte("b"), 64), 1),
		append(bytes.Clone(original), ' '), bytes.Repeat(original, 10),
	} {
		if err := s.Write(file, altered); err != nil || current(t, s) != nil {
			t.Fatal("edited receipt counted", err)
		}
	}
	if err := s.Write(file, original); err != nil || current(t, s) == nil {
		t.Fatal("cannot restore original receipt", err)
	}
	if err := record.Pause(s, story, "tests", "hold"); err != nil || runfixture.Run(s, args, io.Discard) == nil || current(t, s) != nil {
		t.Fatal("ignored pause", err)
	}
	if err := record.Resume(s, story, "tests"); err != nil || current(t, s) == nil {
		t.Fatal("resume lost current receipt", err)
	}
	if err := record.Stale(s, story, []string{"CHK-1"}, "withdrawn"); err != nil || current(t, s) != nil || runfixture.Run(s, args, io.Discard) == nil {
		t.Fatal("stale check counted", err)
	}
}

func assertBadFixtureRequests(t *testing.T, s local.Store, args []string, original []byte) {
	t.Helper()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"extra-command", append(args, "--command", "other")},
		{"other-obligation", []string{"--story", story, "--obligation", "CHK-1.2"}},
		{"other-source", []string{"--story", story, "--obligation", "CHK-2.1"}},
		{"launch", args},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "launch" {
				t.Setenv("FACTORY_KIND", "")
			}
			var out bytes.Buffer
			if err := runfixture.Run(s, tc.args, &out); err == nil || out.Len() != 0 {
				t.Fatal("invalid request produced an observation", tc.args)
			}
			if after, err := s.Read(file); err != nil || !bytes.Equal(after, original) {
				t.Fatal("refusal changed the previous receipt", err)
			}
		})
	}
}
