// card: C3-1, A27
package record

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/rows"
)

// No env or packet value authenticates a tool writer. A controlled empty is
// explicitly the absence of an observation, never evidence or an answer. The
// sections only a tool writes are rows of record-schema.yaml (writer: tool).
// One rule at the write and at the load: a row with fields in such a section is
// the factory's, every other row, an empty marker included, is the performer's.
// A factory row has no from, so no cascade can withdraw it.
func (c *contract) writerDoor(row Item) error {
	tool := c.Sections[row.Section].Writer == "tool" && row.Empty == ""
	switch {
	case tool && row.By != factoryTool.by:
		return errors.New("a tool writer is required; record a finding instead")
	case !tool && row.By == factoryTool.by:
		return errors.New("a tool writes only rows with fields, in a section marked writer: tool")
	case tool && len(row.From) != 0:
		return errors.New("a tool's row takes no from; name other rows in its own fields")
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
		return slices.Contains(v.doc.rules.AboutTags, prefix) && present(suffix)
	}
	return v.doc.onRoute(value) || v.seen.ref(value, "*", v.current)
}

func (v validation) obligation(value string) bool {
	id, number, found := strings.Cut(value, ".")
	n, err := strconv.Atoi(number)
	if !found || err != nil || n <= 0 || strconv.Itoa(n) != number {
		return false
	}
	return v.seen.ref(id, "checks", v.current) && n <= len(v.seen.byID[id].List("then"))
}

// A path is a file the factory itself opens, anywhere under the project's root. A file not there yet is allowed.
// A load judges the spelling alone: the project's files move and vanish, and the record must stay readable.
func (v validation) checkPath(value string) bool {
	if !v.current {
		_, ok := spelled(slashed(value))
		return ok
	}
	store, name, ok := fileStore(v.s, value)
	if !ok || !v.availablePath(store, name) {
		return false
	}
	_, err := store.ReadBounded(name, 1)
	return err == nil || errors.Is(err, fs.ErrNotExist) || errors.Is(err, local.ErrReadLimit)
}

// No row may name the record this writer replaces, under any spelling the file system takes: the path judged is the path opened.
func (v validation) availablePath(store local.Store, name string) bool {
	folder, err := paths.Resolve(filepath.Join(v.s.Work, "free", v.doc.Request))
	if err != nil {
		return false
	}
	file := filepath.Join(store.Work, filepath.FromSlash(name))
	rel, inside, err := paths.Rel(folder, file)
	if err != nil || inside && strings.EqualFold(rel, "record.yaml") {
		return false
	}
	named, missing := os.Stat(file)
	record, absent := os.Stat(filepath.Join(folder, "record.yaml"))
	return missing != nil || absent != nil || !os.SameFile(named, record) // a short name or a hard link
}

func (v validation) scalar(def rows.Field, value string) bool {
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

func (v validation) field(row Item, key string, def rows.Field) error {
	values := []string{row.Text(key)}
	if def.Type == "list" || strings.HasPrefix(def.Type, "refs:") {
		values = row.List(key)
		if len(values) == 0 {
			return fmt.Errorf("%s: expected a nonempty list of %s", key, def.Type)
		}
	}
	for _, value := range values {
		if !v.scalar(def, value) {
			return v.refusal(row.Section, key, value, def)
		}
	}
	return nil
}

// refusal says why a value was not taken: a secret, a closed word and a path each have their own way out.
func (v validation) refusal(section, key, value string, def rows.Field) error {
	secret := utf8.ValidString(value) && !strings.ContainsRune(value, 0) && v.s.Check(value) != nil
	switch {
	case secret && key == "quote":
		return errors.New("quote: leave the secret value out; a part of the line is enough")
	case secret:
		return fmt.Errorf("%s: mask the secret value, then add again", key)
	case len(def.Enum) > 0 && !slices.Contains(def.Enum, value):
		why := ""
		if _, has := v.doc.rules.Sections[section].Fields["why"]; has {
			why = "; your own word goes into why"
		}
		return fmt.Errorf("%s: use one of %s%s", key, strings.Join(def.Enum, ", "), why)
	case def.Type == "path":
		return fmt.Errorf("%s: name one ordinary file inside the project by its path from the project's root; copy a file kept elsewhere to %s/evidence/, and of a folder keep its log or an archive", key, v.folder())
	}
	return fmt.Errorf("%s: expected %s; door: check record-schema.yaml and use existing references", key, def.Type)
}

func (v validation) body(row Item) error {
	if err := v.doc.rules.writerDoor(row); err != nil {
		return err
	}
	stage := v.doc.rules.stages[row.Stage]
	// a tool writes at any stage: a question or an exit happens where it happens
	anywhere := v.doc.rules.Sections[row.Section].Writer == "tool"
	if !anywhere && !slices.Contains(stage.Required, row.Section) && !slices.Contains(stage.Optional, row.Section) {
		return errors.New("use a section this stage leaves in stages.yaml")
	}
	grouped := stage.GroupsMax > 0
	if grouped != (row.Group != "") || grouped && (!present(row.Group) || v.s.Check(row.Group) != nil) {
		return errors.New("a row of a grouped stage needs its group, a word without secrets; a row of another stage takes none")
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
	return v.checkContent(row)
}

func (v validation) checkContent(row Item) error {
	def := v.doc.rules.Sections[row.Section]
	keys := slices.Sorted(maps.Keys(row.Fields))
	// a measured field a caller sent is refused before anything else it sent
	if v.current && slices.ContainsFunc(keys, func(key string) bool { return def.Fields[key].Writer == "tool" }) {
		return errors.New("sha256 and bytes are measured by code: leave them out")
	}
	for _, key := range keys {
		field, ok := def.Fields[key]
		if !ok {
			return errors.New("unknown or writer-owned field; use record-schema.yaml")
		}
		if err := v.field(row, key, field); err != nil {
			return err
		}
	}
	// after the fields: a link derived into from is refused under its field's name
	for _, ref := range row.From {
		if !v.seen.ref(ref, "*", v.current) {
			return v.deadLink(row, ref)
		}
	}
	return v.proofShape(row)
}

// deadLink words a link that is not live. A bare capture's tie puts into from a launch the caller never wrote.
func (v validation) deadLink(row Item, ref string) error {
	for _, id := range row.List("evidence") {
		if capture := v.seen.byID[id]; capture.Text("run") == "" && v.launchOf(capture).ID == ref {
			more := ""
			if !v.sameName(v.seen.byID[ref].Text("run"), capture.Text("path")) {
				// tied by the bytes alone: it may be no launch's output at all
				more = "; or, if no launch made it, save a new capture that shows more and name that file"
			}
			return fmt.Errorf("evidence: %s keeps the output of %s, which was withdrawn or replaced; name the live launch in %s's run with factory record revise, or launch the check again into a file of its own%s", id, ref, id, more)
		}
	}
	return errors.New("from: expected an earlier data row; name a live row id")
}
