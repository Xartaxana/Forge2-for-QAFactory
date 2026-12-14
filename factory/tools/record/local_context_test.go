// card: C3-2, C4-1, A27
package record_test

import (
	"testing"

	"factory/tools/record"
)

// Expected from C3-2 and C3-1: an operator reading a snapshot while the
// writer advances must never receive the next stage with the old inputs.
func TestLocalStageSnapshot(t *testing.T) {
	s := work(t)
	if _, err := record.StartLocal(s, "Fix_1"); err != nil {
		t.Fatal(err)
	}
	before := load(t, s)
	var batch []record.Draft
	for _, name := range before.Required("sources") {
		batch = append(batch, record.Draft{Section: name, Empty: "no_" + name})
	}
	if _, err := record.AdvanceLocal(s, "Fix_1", "sources", batch, localCheck); err != nil {
		t.Fatal(err)
	}
	p, stages, err := before.LocalPrefix("sources")
	if err != nil || len(stages) != 1 || stages[0].ID != p.Next || p.Next != "sources" || before.Seq != 0 {
		t.Fatal("snapshot mixed with newer progress", p, err)
	}
	if _, _, err := load(t, s).LocalPrefix("sources"); err == nil {
		t.Fatal("newer snapshot accepted previous stage")
	}
}
