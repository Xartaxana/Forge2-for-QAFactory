// card: L-698CWD

// This file is `factory record`, the door to a story's record: it reads the flags, calls tools/record and prints.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"factory/tools/free"
	"factory/tools/local"
	story "factory/tools/record"
	"factory/tools/rows"
)

const recordUsage = "record add --task <id> --file <rows> | record revise --task <id> --file <rows> | record stale --task <id> --id <a,b> --reason <words> | record load --task <id> [--section <a,b> | --id <a,b> | --trace | --open]"

// A longer rows file is written as two.
const maxRowsFile = 1 << 20

// recordVerbs: the flags (name -> takes a value), the needed ones, and the action, which returns what to print.
var recordVerbs = map[string]struct {
	flags map[string]bool
	need  []string
	run   func(local.Store, map[string]string) (string, error)
}{
	"add":    {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, recordAdd},
	"revise": {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, recordRevise},
	"stale":  {map[string]bool{"task": true, "id": true, "reason": true}, []string{"task", "id", "reason"}, recordStale},
	"load":   {map[string]bool{"task": true, "section": true, "id": true, "trace": false, "open": false}, []string{"task"}, recordLoad},
}

func parseRecord(args []string) (verb string, got map[string]string, err error) {
	if len(args) == 0 {
		return "", nil, local.Usage("name a subcommand", recordUsage)
	}
	sub, ok := recordVerbs[args[0]]
	if !ok {
		return "", nil, local.Usage(fmt.Sprintf("%q is not a record subcommand", args[0]), recordUsage)
	}
	got, rest := local.Options(args[1:], sub.flags, false)
	if rest != nil {
		return "", nil, local.Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), recordUsage)
	}
	for _, need := range sub.need {
		if got[need] == "" {
			return "", nil, local.Usage("a required flag is missing: --"+need, recordUsage)
		}
	}
	selections := 0
	for _, name := range []string{"section", "id", "trace", "open"} {
		if got[name] != "" {
			selections++
		}
	}
	if selections > 1 {
		return "", nil, local.Usage("name one selection", recordUsage)
	}
	return args[0], got, nil
}

func checkRecord(args []string) error { _, _, err := parseRecord(args); return err }

// recordReadOnly: load alone runs while the factory is stopped.
func recordReadOnly(args []string) bool { return len(args) > 0 && args[0] == "load" }

// runRecord is the one print of the verb: stored text is masked on its way out, as a pattern may be newer than the row.
func runRecord(s local.Store, args []string, out io.Writer) error {
	verb, got, err := parseRecord(args)
	if err != nil {
		return err
	}
	text, err := recordVerbs[verb].run(s, got)
	if err != nil || text == "" {
		return err
	}
	_, err = fmt.Fprintln(out, s.RedactJoined(s.RedactText(text)))
	return err
}

// writing is what a write from a file needs: who writes now, and the file's rows.
func writing[T any](s local.Store, got map[string]string) (w story.Writer, batch []T, err error) {
	if w, err = free.StepOf(s, got["task"]); err != nil {
		return w, nil, err
	}
	text, err := local.ReadText(got["file"], maxRowsFile, "rows", "write it as two files")
	if err != nil {
		return w, nil, err
	}
	var doc struct {
		Rows []T `json:"rows"`
	}
	if err = local.DecodeJSON([]byte(text), &doc); err != nil {
		return w, nil, fmt.Errorf(`the rows file %s is no JSON of the form {"rows":[...]}: %w`, got["file"], err)
	}
	return w, doc.Rows, nil
}

func listed(arg string) []string {
	out := strings.Split(arg, ",")
	for i := range out {
		out[i] = strings.TrimSpace(out[i])
	}
	return out
}

func recordAdd(s local.Store, got map[string]string) (string, error) {
	w, batch, err := writing[story.Draft](s, got)
	if err != nil {
		return "", err
	}
	ids, err := story.Add(s, got["task"], w, batch)
	if err != nil {
		return "", err
	}
	return strings.Join(ids, " "), nil
}

func recordRevise(s local.Store, got map[string]string) (string, error) {
	w, changes, err := writing[story.Change](s, got)
	if err != nil {
		return "", err
	}
	moved, err := story.Revise(s, got["task"], w, changes)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, m := range moved {
		line := m.New + " replaces " + m.Old
		if len(m.NamedBy) > 0 {
			line += "; named by " + strings.Join(m.NamedBy, " ")
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

func recordStale(s local.Store, got map[string]string) (string, error) {
	w, err := free.StepOf(s, got["task"])
	if err != nil {
		return "", err
	}
	ended, namedBy, err := story.Stale(s, got["task"], w, listed(got["id"]), got["reason"])
	if err != nil {
		return "", err
	}
	line := "ended " + cmp.Or(strings.Join(ended, " "), "nothing: already ended")
	if len(namedBy) > 0 {
		line += "; still named by " + strings.Join(namedBy, " ")
	}
	return line, nil
}

func recordLoad(s local.Store, got map[string]string) (string, error) {
	if got["open"] != "" {
		var b strings.Builder
		err := free.StoryOpen(s, got["task"], &b)
		return strings.TrimSuffix(b.String(), "\n"), err
	}
	d, err := story.Load(s, got["task"])
	if err != nil {
		return "", err
	}
	if got["trace"] != "" {
		return strings.Join(d.Trace(), "\n"), nil
	}
	schema, err := rows.ReadSchema(s.Package)
	if err != nil {
		return "", err
	}
	var lines []string
	switch {
	case got["id"] != "":
		lines, err = rowsByID(schema, d, listed(got["id"]))
	case got["section"] != "":
		lines, err = rowsOf(schema, d, listed(got["section"]))
	default:
		lines = filled(schema, d)
	}
	return strings.Join(lines, "\n"), err
}

// filled is a line per section that holds rows: how many are live, and from which id to which.
func filled(schema *rows.Schema, d story.Story) (out []string) {
	for _, name := range slices.Sorted(maps.Keys(schema.Sections)) {
		if live := d.Live(name); len(live) > 0 {
			out = append(out, fmt.Sprintf("%s %d (%s..%s)", name, len(live), live[0].ID, live[len(live)-1].ID))
		}
	}
	return out
}

func rowsOf(schema *rows.Schema, d story.Story, sections []string) (out []string, err error) {
	for _, name := range sections {
		if _, known := schema.Sections[name]; !known {
			return nil, fmt.Errorf("section %q is unknown; known: %s", name, strings.Join(slices.Sorted(maps.Keys(schema.Sections)), ", "))
		}
		for _, row := range d.Live(name) {
			line, err := rowLine(schema, row, "")
			if err != nil {
				return nil, err
			}
			out = append(out, line)
		}
	}
	return out, nil
}

// rowsByID prints what stands where each id stood, so a replaced id is never shown as if it held.
func rowsByID(schema *rows.Schema, d story.Story, ids []string) (out []string, err error) {
	for _, id := range ids {
		row, ok := d.Current(id)
		if !ok {
			return nil, fmt.Errorf("%s: no such row; factory record load lists the ids", id)
		}
		asked := ""
		if row.ID != id {
			asked = id
		}
		line, err := rowLine(schema, row, asked)
		if err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, nil
}

// rowLine is a row as one JSON object on one line. `ended` is a field of runs, so an ended row's reason is `row_ended`.
func rowLine(schema *rows.Schema, row story.Item, asked string) (string, error) {
	doc := map[string]any{}
	maps.Copy(doc, row.Fields)
	doc["id"] = row.ID
	if strings.HasPrefix(row.ID, schema.Sections["findings"].Prefix+"-") {
		doc["step"] = row.Step
		if row.Checker > 0 {
			doc["checker"] = row.Checker
		}
	}
	for key, v := range map[string]string{"none": row.None, "row_ended": row.Ended, "asked": asked} {
		if v != "" {
			doc[key] = v
		}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // the project's words are printed as written
	err := enc.Encode(doc)
	// the model view makes a line end of U+0085, which JSON leaves raw
	return strings.ReplaceAll(local.ModelView(strings.TrimSuffix(b.String(), "\n")), "\n", " "), err
}
