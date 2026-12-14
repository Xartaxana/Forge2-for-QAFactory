// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
)

// No env or packet value authenticates a tool writer. A controlled empty is
// explicitly the absence of an observation, never evidence or an answer.
func writerDoor(mode string, row Item) error {
	switch row.Section {
	case "passes", "permissions":
		if mode != "live" {
			return fmt.Errorf("%s rows are not written in mode %s; door: stop named in the report; the gate stays", row.Section, mode)
		}
		return errors.New("ask the person through the trusted question writer")
	case "critic_findings", "probes", "reason_verdicts":
		return errors.New("the critic writes probes and critic findings; record a finding instead")
	case "launches":
		return errors.New("a launch is recorded only by the code that starts it")
	case "outward_writes":
		return errors.New("only the protected executor records outward writes")
	case "questions", "runs", "evidence", "knowledge_writes", "exits":
		if row.Empty == "" {
			return errors.New("a tool writer is required; record a finding instead")
		}
	}
	return nil
}

// References may point to earlier rows in the same committed batch. History
// retains its references after the target is revised; new rows need live IDs.
type rowIndex struct {
	byID     map[string]Item
	replaced map[string]string
	count    map[string]int
}

func index(rows []Item) rowIndex {
	i := rowIndex{map[string]Item{}, map[string]string{}, map[string]int{}}
	for _, row := range rows {
		i.note(row)
	}
	return i
}

func (i rowIndex) note(row Item) {
	i.byID[row.ID] = row
	i.count[row.Section]++
	if row.Supersedes != "" {
		i.replaced[row.Supersedes] = row.ID
	}
}

func (i rowIndex) ref(id, section string, current bool) bool {
	row, ok := i.byID[id]
	if !ok || row.Empty != "" || section != "*" && row.Section != section {
		return false
	}
	return !current || row.State == "live" && i.replaced[id] == ""
}

type validation struct {
	s       local.Store
	doc     *Story
	seen    rowIndex
	current bool
}

func (v validation) about(value string) bool {
	prefix, suffix, tagged := strings.Cut(value, ":")
	if tagged {
		return slices.Contains([]string{"knowledge", "plan", "onboard"}, prefix) && present(suffix)
	}
	return v.doc.rules.stages[value].ID != "" || v.seen.ref(value, "*", v.current)
}

func (v validation) obligation(value string) bool {
	id, number, found := strings.Cut(value, ".")
	n, err := strconv.Atoi(number)
	if !found || err != nil || n <= 0 || strconv.Itoa(n) != number {
		return false
	}
	return v.seen.ref(id, "checks", v.current) && n <= len(v.seen.byID[id].List("then"))
}

// The local slice grants no repository roots. Keep paths in stored form under
// this story; the confined store rejects links and ambiguous components.
func (v validation) checkPath(value string) bool {
	relative, ok := strings.CutPrefix(value, "stories/"+v.doc.Story+"/")
	if !ok || !availablePath(relative) {
		return false
	}
	_, err := v.s.ReadBounded(value, 1)
	return err == nil || errors.Is(err, fs.ErrNotExist) || errors.Is(err, local.ErrReadLimit)
}

// A case or document must never alias the file this writer replaces or a
// generated view. Check even missing components on case-folding volumes.
func availablePath(relative string) bool {
	root, _, _ := strings.Cut(relative, "/")
	if strings.EqualFold(root, "record.yaml") || strings.EqualFold(root, "facts") {
		return false
	}
	for part := range strings.SplitSeq(relative, "/") {
		name, _, _ := strings.Cut(part, ".")
		if strings.TrimRight(part, " .") != part || deviceID.MatchString(name) {
			return false
		}
	}
	return true
}

func (v validation) scalar(def fieldDef, value string) bool {
	if !present(value) || v.s.Check(value) != nil {
		return false
	}
	if len(def.Enum) > 0 && !slices.Contains(def.Enum, value) {
		return false
	}
	kind, section, _ := strings.Cut(def.Type, ":")
	switch kind {
	case "text", "list":
		return true
	case "rung":
		words, ok := strings.CutPrefix(value, "other: ")
		return slices.Contains(v.doc.rules.Levels, value) || ok && present(words)
	case "ref", "refs":
		return v.seen.ref(value, section, v.current)
	case "about":
		return v.about(value)
	case "obligation":
		return v.obligation(value)
	case "path":
		return v.checkPath(value)
	}
	return false
}

func (v validation) field(row Item, key string, def fieldDef) error {
	values := []string{row.Text(key)}
	if def.Type == "list" || strings.HasPrefix(def.Type, "refs:") {
		values = row.List(key)
		if len(values) == 0 {
			return fmt.Errorf("%s: expected a nonempty list of %s", key, def.Type)
		}
	}
	for _, value := range values {
		if !v.scalar(def, value) {
			return fmt.Errorf("%s: expected %s; door: check record-schema.yaml and use existing references", key, def.Type)
		}
	}
	return nil
}

func (v validation) body(row Item) error {
	if err := writerDoor(v.doc.Mode, row); err != nil {
		return err
	}
	stage := v.doc.rules.stages[row.Stage]
	if !slices.Contains(stage.Required, row.Section) && !slices.Contains(stage.Optional, row.Section) {
		return errors.New("use a section this stage leaves in stages.yaml")
	}
	if row.Empty != "" {
		if len(row.Fields) != 0 || len(row.From) != 0 || !v.doc.EmptyAllowed(row.Section, row.Empty) {
			return errors.New("give one empty outcome from empty-outcomes.yaml without data")
		}
		return nil
	}
	if len(row.Fields) == 0 {
		return errors.New("provide fields or an explicit empty outcome")
	}
	if v.doc.IsLocalLateRequirement(row) {
		if row.Text("text") == "" || row.Text("source") == "" || row.Text("found_while") == "" {
			return fmt.Errorf("%s: supply text, source (a live source ID) and found_while for a late requirement", row.ID)
		}
		if v.seen.byID[row.Supersedes].Empty != "" {
			return errors.New("stale the empty outcome and use factory story local advance to record a new requirement")
		}
	}
	return v.checkContent(row)
}

func (v validation) checkContent(row Item) error {
	for _, ref := range row.From {
		if !v.seen.ref(ref, "*", v.current) {
			return errors.New("from: expected an earlier data row; name a live row id")
		}
	}
	def := v.doc.rules.Sections[row.Section]
	for _, key := range slices.Sorted(maps.Keys(row.Fields)) {
		field, ok := def.Fields[key]
		if !ok || v.current && key == "sha256" {
			return errors.New("unknown or writer-owned field; use record-schema.yaml")
		}
		if err := v.field(row, key, field); err != nil {
			return err
		}
	}
	return nil
}
