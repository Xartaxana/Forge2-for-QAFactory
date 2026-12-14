// card: C3-1, A27

// Package record holds the story pilot's stage evidence in memory.
// The stage mover owns the allowed sections. Rows grant no permissions.
package record

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"factory/tools/local"
)

// Entry gives either the evidence or a reason for an explicit empty outcome.
type Entry struct {
	Section     string `json:"section"`
	Text        string `json:"text,omitempty"`
	EmptyReason string `json:"empty_reason,omitempty"`
}

// Row carries the stage and story-wide sequence assigned at commit.
type Row struct {
	Stage string `json:"stage"`
	Seq   int    `json:"seq"`
	Entry
}

// Record starts empty. It must not be copied after first use.
type Record struct {
	mu   sync.RWMutex
	rows []Row
}

// Commit appends the whole batch or reports the bad rows without consuming seq.
func (r *Record) Commit(stage string, entries []Entry) error {
	if !present(stage) {
		return errors.New("refused: name the stage")
	}
	if len(entries) == 0 {
		return errors.New("refused: nothing to add; provide evidence or an empty reason")
	}
	if err := checkBatch(entries); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, entry := range entries {
		r.rows = append(r.rows, Row{Stage: stage, Seq: len(r.rows) + 1, Entry: entry})
	}
	return nil
}

// Validate the text without changing its bytes. This package does not scan
// secrets. The offline caller takes synthetic data and does not print row text.
func present(s string) bool {
	return strings.TrimSpace(s) != "" && (local.Store{}).Check(s) == nil
}

func checkBatch(entries []Entry) error {
	empty := make(map[string]bool)
	var problems []error
	for i, e := range entries {
		wasEmpty, seen := empty[e.Section]
		hasText, isEmpty := e.Text != "", e.EmptyReason != ""
		var fix string
		switch {
		case !present(e.Section):
			fix = "name the section"
		case hasText == isEmpty:
			fix = "give either text or an empty reason, not both"
		case !present(cmp.Or(e.Text, e.EmptyReason)):
			fix = "provide nonblank UTF-8 text without NUL; name binary material by its file path"
		case seen && (wasEmpty || isEmpty):
			fix = "give the section's evidence or one empty reason"
		default:
			empty[e.Section] = isEmpty
			continue
		}
		problems = append(problems, fmt.Errorf("refused: row %d: %s", i+1, fix))
	}
	return errors.Join(problems...)
}

// Read returns a snapshot in commit order. Nil selects all sections; an
// explicit empty list selects none, as at the first stage.
func (r *Record) Read(sections []string) []Row {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []Row{}
	for _, row := range r.rows {
		if sections == nil || slices.Contains(sections, row.Section) {
			out = append(out, row)
		}
	}
	return out
}
