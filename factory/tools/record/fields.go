// card: L-698CWD

package record

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/rows"
)

// outside are the fields that may name a path out of the project: a project keeps its autotests in another
// repository, or the person names another folder. A bug's file is not one: save.json names it, and T4 opens it here.
var outside = []string{"tests.files", "cases.path", "delivery.path"}

func (d Story) mayWrite(section string, w Writer) error {
	def, ok := d.table.Sections[section]
	switch {
	case !ok:
		return fmt.Errorf("section %q is unknown; known: %s", section, strings.Join(slices.Sorted(maps.Keys(d.table.Sections)), ", "))
	case !slices.Contains(def.Steps, w.Step):
		return fmt.Errorf("section %s is written at %s, not %s; say it in a findings row", section, strings.Join(def.Steps, ", "), w.Step)
	}
	return nil
}

// judge puts the changed fields into row and returns the first thing wrong with it.
func (d Story) judge(s local.Store, w Writer, row *Item, changed map[string]any) error {
	if err := d.mayWrite(row.section, w); err != nil {
		return err
	}
	if row.None != "" {
		if len(changed)+len(row.Fields) > 0 {
			return errors.New("give fields or none, not both; in place of a none row add a data row, it takes the none away")
		}
		if err := said(s, row.None); err != nil {
			return fmt.Errorf("none: %w", err)
		}
		return nil
	}
	if row.Fields == nil {
		row.Fields = map[string]any{}
	}
	def, was := d.table.Sections[row.section], row.Fields["mode"]
	for _, name := range slices.Sorted(maps.Keys(changed)) {
		if err := d.put(s, w, row, name, changed[name]); err != nil {
			return err
		}
	}
	if err := cmp.Or(needs(def, row), reasoned(was, *row, changed), d.tied(*row, changed)); err != nil {
		return err
	}
	if row.section == "runs" && changed["output"] != nil {
		if err := d.measure(s, row); err != nil {
			return fmt.Errorf("output: %w", err)
		}
	}
	return d.proof(*row)
}

// put sets one changed field of row; nil removes it.
func (d Story) put(s local.Store, w Writer, row *Item, name string, v any) error {
	def := d.table.Sections[row.section]
	field, ok := def.Fields[name]
	switch {
	case !ok:
		return fmt.Errorf("%s: not a field of %s; known: %s", name, row.section, strings.Join(slices.Sorted(maps.Keys(def.Fields)), ", "))
	case field.Writer == "tool":
		return fmt.Errorf("%s: code measures it; leave it out", name)
	case field.Steps != nil && !slices.Contains(field.Steps, w.Step):
		return fmt.Errorf("%s: written at %s only; leave it out", name, strings.Join(field.Steps, ", "))
	case v == nil:
		delete(row.Fields, name)
		return nil
	}
	value, err := d.value(s, row.section+"."+name, field, v)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	row.Fields[name] = value
	return nil
}

// needs: a row holds every field of one of the section's alternatives.
func needs(def rows.Section, row *Item) error {
	var alternatives []string
	for _, fields := range def.Needs {
		if !slices.ContainsFunc(fields, func(name string) bool { return row.Fields[name] == nil }) {
			return nil
		}
		alternatives = append(alternatives, strings.Join(fields, "+"))
	}
	return fmt.Errorf("needs %s; or none and why", strings.Join(alternatives, ", or "))
}

// reasoned: a changed mode is asked for its reason; the old one would stand under the new way.
func reasoned(was any, row Item, changed map[string]any) error {
	if row.section == "checks" && changed["mode"] != nil && row.Fields["mode"] != was && row.Fields["mode_why"] != nil && changed["mode_why"] == nil {
		return errors.New("mode_why: mode changed; write mode_why beside it, the reason for this mode")
	}
	return nil
}

// tied: each expected result of a check names the requirements it proves, so that code can say which of them a red one
// breaks. A check of one requirement may leave proves out. A changed then is asked for its proves again: an entry may have
// moved.
func (d Story) tied(row Item, changed map[string]any) error {
	then := row.List("then")
	if row.section != "checks" || len(then) == 0 {
		return nil
	}
	of := strings.Split(d.ids(row.List("requirements")), ",")
	proves := row.List("proves")
	_, again := changed["proves"]
	switch {
	case proves == nil && len(of) == 1:
		return nil
	case len(proves) != len(then):
		return fmt.Errorf("proves: %d entries for the %d of then; write one for each, the ids of %s it proves, a comma between two",
			len(proves), len(then), strings.Join(of, ", "))
	case changed["then"] != nil && !again:
		return errors.New("proves: then changed; write proves beside it, one entry for each of then in its new order")
	}
	proved := map[string]bool{}
	for k := range proves {
		for _, ref := range proven(row, k) {
			now, ok := d.Current(ref)
			if !ok || !slices.Contains(of, now.ID) {
				return fmt.Errorf("proves: %q is no requirement of this check; write ids of %s, a comma between two", ref, strings.Join(of, ", "))
			}
			proved[now.ID] = true
		}
	}
	for _, id := range of {
		if !proved[id] {
			return fmt.Errorf("proves: no expected result proves %s; name it in an entry, or take it out of requirements", id)
		}
	}
	return nil
}

// said refuses a text that says nothing or shows a secret.
func said(s local.Store, text string) error {
	if strings.TrimSpace(text) == "" {
		return errors.New("an empty text; say it, or leave the field out")
	}
	if s.Check(text) != nil {
		return errors.New("mask the secret value, then add again")
	}
	return nil
}

// value is v as the row keeps it, or what its type asks for. place is "section.field".
func (d Story) value(s local.Store, place string, field rows.Field, v any) (any, error) {
	if field.Type == "count" {
		return count(v)
	}
	kind, _, _ := strings.Cut(field.Type, ":")
	many := kind == "list" || kind == "refs" || kind == "expected" || kind == "files"
	texts := Item{Fields: map[string]any{"v": v}}.List("v")
	if _, one := v.(string); len(texts) == 0 || !many && !one {
		return nil, fmt.Errorf("expected %s", map[bool]string{false: "a text", true: "a text or a list of texts"}[many])
	}
	// A list inside the list is what JSON makes of several ids in one entry: say what to write, not "an empty text".
	if list, _ := v.([]any); slices.ContainsFunc(list, func(e any) bool { _, one := e.(string); return !one }) {
		return nil, fmt.Errorf("expected a list of texts, each entry one text; %s", field.Says)
	}
	for _, text := range texts {
		if err := d.text(s, place, field, text); err != nil {
			return nil, err
		}
	}
	if !many {
		return texts[0], nil
	}
	return texts, nil
}

// text judges one text of a field.
func (d Story) text(s local.Store, place string, field rows.Field, text string) error {
	if err := said(s, text); err != nil {
		return err
	}
	if field.OneOf != nil && !slices.Contains(field.OneOf, text) {
		return fmt.Errorf("use one of %s; your own word goes into why", strings.Join(field.OneOf, ", "))
	}
	kind, target, _ := strings.Cut(field.Type, ":")
	return d.one(s, place, kind, target, text)
}

func count(v any) (any, error) {
	n, ok := v.(float64) // a number of a rows file
	if !ok || n < 1 || n != math.Trunc(n) {
		return nil, errors.New("expected a whole number from 1")
	}
	return n, nil
}

// one judges one text of a reference or a path; any other type takes any text.
func (d Story) one(s local.Store, place, kind, target, text string) error {
	switch kind {
	case "ref", "refs":
		// Of the none rows only the one of requirements may be named: elsewhere it would stand as a proof of nothing.
		row, ok := d.Current(text)
		if !ok || row.Ended != "" || target != "*" && row.section != target || row.None != "" && row.section != "requirements" {
			return fmt.Errorf("%s is no live row this field takes (%s); name one (factory record load)", text, target)
		}
	case "expected":
		if _, ok := d.resolve(text); !ok {
			return fmt.Errorf("%s names no expected result of a live check; name one as CHK-n.k (factory record load)", text)
		}
	case "file", "files", "place":
		return atPlace(s, place, kind, text)
	}
	return nil
}

// atPlace judges a path: inside the project unless the field may leave it, and for a file a regular file there now. An empty
// one proves nothing; a run may print nothing, and a finding may speak of an empty file.
func atPlace(s local.Store, place, kind, text string) error {
	p, inside, ok := paths.Place(s.Project, text)
	if !ok || !inside && !slices.Contains(outside, place) {
		return fmt.Errorf("%s is outside the project or no path; copy it under the request's folder and name the copy", text)
	}
	if kind == "place" {
		return nil
	}
	info, err := os.Stat(p)
	switch {
	case err != nil || !info.Mode().IsRegular():
		return fmt.Errorf("%s is no file; save it there, then add again", text)
	case info.Size() == 0 && place != "runs.output" && place != "findings.files":
		return fmt.Errorf("%s is empty and shows nothing; leave it out, or name a file that shows it (of an empty file, a listing with its size)", text)
	}
	return nil
}

// resolve is where the expected result CHK-n.k stands now: it follows the check's replacements while what was done and
// what was expected at place k stay the same, so a link never proves a reworded result.
func (d Story) resolve(expected string) (string, bool) {
	id, place, _ := strings.Cut(expected, ".")
	k, err := strconv.Atoi(place)
	row, ok := d.row(id)
	if !ok || row.section != "checks" || err != nil || strconv.Itoa(k) != place || k < 1 || k > len(row.List("then")) {
		return "", false
	}
	for d.next[row.ID] != "" {
		now, _ := d.row(d.next[row.ID])
		if then := now.List("then"); now.Text("what") != row.Text("what") || k > len(then) || then[k-1] != row.List("then")[k-1] {
			return "", false
		}
		row = now
	}
	return row.ID + "." + place, row.Ended == ""
}

// measure keeps the digest and the size of a run's output, and refuses a file that holds another live run's output.
func (d Story) measure(s local.Store, row *Item) error {
	path, _, _ := paths.Place(s.Project, row.Text("output"))
	data, err := os.ReadFile(path)
	if err != nil {
		return errors.New(local.Cause(err))
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	row.Fields["sha256"], row.Fields["bytes"] = sum, float64(len(data))
	mine, err := os.Stat(path)
	if err != nil {
		return errors.New(local.Cause(err))
	}
	for _, other := range d.Live("runs") {
		held, _, _ := paths.Place(s.Project, other.Text("output"))
		if info, err := os.Stat(held); err == nil && other.ID != row.Replaces && other.Text("sha256") != sum && os.SameFile(mine, info) {
			return fmt.Errorf("%s keeps this file; save this output in a file of its own", other.ID)
		}
	}
	return nil
}

// proof is the one proof rule, of a results row; any other row holds.
func (d Story) proof(row Item) error {
	word := row.Text("result")
	switch {
	case row.section != "results" || row.None != "":
		return nil
	case word == "blocked" && row.Fields["blocked_by"] == nil:
		return errors.New("blocked_by: blocked needs it: name the failed expected result that stops the way")
	case word != "blocked" && row.Fields["blocked_by"] != nil:
		return fmt.Errorf("blocked_by: only blocked takes it, not %s; leave it out, or set it to null", word)
	case word == "not run" || word == "unknown":
		if row.Text("why") == "" {
			return fmt.Errorf("why: %s needs it in a line", word)
		}
		return nil
	}
	var shown []Item // the live evidence
	for _, id := range row.List("evidence") {
		if e, ok := d.Current(id); ok && e.Ended == "" {
			shown = append(shown, e)
		}
	}
	if row.Text("run") == "" {
		if len(shown) == 0 {
			return fmt.Errorf("%s needs run or evidence: name the run, or evidence files, or write unknown with why", word)
		}
		return nil
	}
	return d.onRun(word, row.Text("run"), shown)
}

// onRun judges a passed, failed or blocked result that names a run.
func (d Story) onRun(word, id string, shown []Item) error {
	run, _ := d.Current(id)
	switch {
	case run.Ended != "":
		return fmt.Errorf("%s on %s, which was ended: name a run that stands, or write unknown with why", word, run.ID)
	case run.Fields["bytes"] == float64(0):
		return fmt.Errorf("%s on %s, whose output is empty: run it again so that it prints, or leave run out and name evidence, or write unknown with why", word, run.ID)
	case word != "passed" || strings.EqualFold(run.Text("ended"), "finished"):
		return nil
	}
	if slices.ContainsFunc(shown, func(e Item) bool {
		of, ran := d.Current(e.Text("run"))
		return !ran || of.ID == run.ID
	}) {
		return nil
	}
	return fmt.Errorf("passed on %s, which ended %q: if it ran to its end, revise its ended to finished; else save the part that shows it as a file and name it in evidence, or run the check again so that it finishes, or write unknown with why", run.ID, run.Text("ended"))
}
