// card: C3-1, A27
package record_test

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"factory/tools/record"
)

func TestStageBatch(t *testing.T) {
	// expected from: C3-1 K1, K9 and edges; RULES Continuity between stages.
	var r record.Record
	good := []record.Entry{
		{Section: "requirements", Text: " Keep the original text. "},
		{Section: "questions", EmptyReason: "No open questions"},
		{Section: "requirements", Text: strings.Repeat("x", 70000)},
	}
	bad := append(slices.Clone(good),
		record.Entry{Section: "questions", Text: "A question"},
		record.Entry{Section: "requirements", EmptyReason: "None"},
		good[1],
		record.Entry{Section: "findings", Text: "Found", EmptyReason: "None"},
		record.Entry{Section: "sources", EmptyReason: "  "},
		record.Entry{Section: "understanding", Text: string([]byte{0xff})},
		record.Entry{Text: "No section"},
		record.Entry{Section: "assumptions"},
	)
	err := r.Commit("sources", bad)
	for i := len(good); i < len(bad); i++ {
		if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("row %d:", i+1)) {
			t.Fatalf("missing refusal for row %d: %v", i+1, err)
		}
	}
	if r.Commit(" ", good) == nil || r.Commit("sources", nil) == nil || len(r.Read(nil)) != 0 {
		t.Fatal("invalid batch accepted or partially written")
	}
	if err := r.Commit("sources", good); err != nil {
		t.Fatal(err)
	}
	want := []record.Row{{Stage: "sources", Seq: 1, Entry: good[0]}, {Stage: "sources", Seq: 3, Entry: good[2]}}
	good[0].Text = "changed"
	got := r.Read([]string{"requirements"})
	if !slices.Equal(got, want) {
		t.Fatalf("bad scoped read: %d rows", len(got))
	}
	got[0].Text = "changed"
	all := r.Read(nil)
	if len(all) != 3 || all[0] != want[0] || all[1].Entry != good[1] || len(r.Read([]string{})) != 0 {
		t.Fatal("read leaked or lost evidence")
	}
	if len(r.Read([]string{"questions"})) != 1 || len(r.Read([]string{"findings"})) != 0 {
		t.Fatal("explicit empty and absent sections must differ")
	}
}

func TestConcurrentBatches(t *testing.T) {
	// expected from: C3-1 K4 and add: one writer assigns each batch's seq under lock.
	var r record.Record
	var wg sync.WaitGroup
	for _, stage := range []string{"sources", "product"} {
		wg.Go(func() {
			if err := r.Commit(stage, []record.Entry{{Section: "sources", Text: "A"}, {Section: "sources", Text: "B"}}); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	rows := r.Read(nil)
	if len(rows) != 4 || rows[0].Stage == rows[2].Stage {
		t.Fatal("lost batch")
	}
	for i, row := range rows {
		if row.Seq != i+1 || row.Stage != rows[i/2*2].Stage {
			t.Fatalf("split or unordered batch: %v", rows)
		}
	}
}
