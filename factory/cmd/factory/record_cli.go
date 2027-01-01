// card: L-698CWD

// This file is `factory record`, the door to a story's record: it reads the flags, calls tools/record and prints.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"factory/tools/free"
	"factory/tools/local"
	story "factory/tools/record"
)

const recordUsage = "record add --task <id> --file <rows> | record revise --task <id> --file <rows> | record stale --task <id> --id <a,b> --reason <words> | record load --task <id> [--section <a,b> | --id <a,b> | --trace | --chain | --open]"

// recordVerbs: the flags (name -> takes a value), the needed ones, and the action, which returns what to print.
var recordVerbs = map[string]struct {
	flags map[string]bool
	need  []string
	run   func(local.Store, map[string]string) (string, error)
}{
	"add":    {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, fromFile(recordAdd)},
	"revise": {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, fromFile(recordRevise)},
	"stale":  {map[string]bool{"task": true, "id": true, "reason": true}, []string{"task", "id", "reason"}, recordStale},
	"load":   {map[string]bool{"task": true, "section": true, "id": true, "trace": false, "chain": false, "open": false}, []string{"task"}, recordLoad},
}

func parseRecord(args []string) (got map[string]string, err error) {
	got, err = local.Verb(args, "record", recordUsage, func(verb string) (map[string]bool, []string) {
		return recordVerbs[verb].flags, recordVerbs[verb].need
	})
	if err == nil && args[0] == "load" && len(got) > 2 { // --task and one more
		return nil, local.Usage("name one selection", recordUsage)
	}
	return got, err
}

func checkRecord(args []string) error { _, err := parseRecord(args); return err }

// recordReadOnly: load alone runs while the factory is stopped.
func recordReadOnly(args []string) bool { return len(args) > 0 && args[0] == "load" }

func runRecord(s local.Store, args []string, out io.Writer) error {
	got, err := parseRecord(args)
	if err != nil {
		return err
	}
	text, err := recordVerbs[args[0]].run(s, got)
	if err != nil || text == "" {
		return err
	}
	_, err = fmt.Fprintln(out, strings.TrimSuffix(text, "\n"))
	return err
}

// masked is stored text as it is printed: a secret pattern may be newer than the row. What either reading hides is hidden, the
// text as shown and the text as stored: a dropped character can join a secret to the word before it, or stand for its value.
func masked(s local.Store, text string) string {
	shown := local.ModelView(text)
	hides := func(reading string) []local.MaskSpan {
		return local.HiddenSpans(shown, s.RedactJoined(s.RedactText(reading)))
	}
	return local.Masked(shown, append(hides(shown), hides(local.ModelView(s.RedactText(text)))...))
}

// hide masks the texts of a row, one by one: over a printed line a pattern would take the words beside them, and a line has
// lost the characters a pattern may need.
func hide(s local.Store, row *story.Item) {
	for name, v := range row.Fields {
		if text, one := v.(string); one {
			row.Fields[name] = masked(s, text)
		}
		texts, _ := v.([]any)
		for i := range texts {
			texts[i] = masked(s, fmt.Sprint(texts[i]))
		}
	}
	row.None, row.Ended = masked(s, row.None), masked(s, row.Ended)
}

// fromFile is a write by the step in flight, never by a step the caller names, of the rows in --file.
func fromFile[T any](act func(local.Store, string, story.Writer, []T) (string, error)) func(local.Store, map[string]string) (string, error) {
	return func(s local.Store, got map[string]string) (string, error) {
		w, err := free.StepOf(s, got["task"])
		if err != nil {
			return "", err
		}
		text, err := local.ReadText(got["file"], 1<<20, "rows", "write it as two files")
		if err != nil {
			return "", err
		}
		var doc struct {
			Rows []T `json:"rows"`
		}
		if err = local.DecodeJSON([]byte(text), &doc); err == nil && len(doc.Rows) == 0 {
			err = errors.New("no rows in it; write one")
		}
		if err != nil {
			return "", fmt.Errorf(`the rows file %s must hold {"rows":[...]}: %w`, got["file"], err)
		}
		return act(s, got["task"], w, doc.Rows)
	}
}

func recordAdd(s local.Store, task string, w story.Writer, batch []story.Draft) (string, error) {
	ids, err := story.Add(s, task, w, batch)
	return strings.Join(ids, " "), err
}

func recordRevise(s local.Store, task string, w story.Writer, changes []story.Change) (text string, err error) {
	moved, err := story.Revise(s, task, w, changes)
	for _, m := range moved {
		text += m.New + " replaces " + m.Old + "; named by " + cmp.Or(strings.Join(m.NamedBy, " "), "nothing") + "\n"
	}
	return text, err
}

func listed(arg string) []string { return strings.Split(strings.ReplaceAll(arg, " ", ""), ",") }

func recordStale(s local.Store, got map[string]string) (string, error) {
	w, err := free.StepOf(s, got["task"])
	if err != nil {
		return "", err
	}
	ended, namedBy, err := story.Stale(s, got["task"], w, listed(got["id"]), got["reason"])
	line := "ended " + cmp.Or(strings.Join(ended, " "), "nothing: already ended")
	if len(namedBy) > 0 {
		line += "; still named by " + strings.Join(namedBy, " ")
	}
	return line, err
}

func recordLoad(s local.Store, got map[string]string) (string, error) {
	var b strings.Builder
	if got["open"] != "" {
		err := free.StoryOpen(s, got["task"], &b)
		return masked(s, b.String()), err
	}
	d, err := story.Load(s, got["task"])
	for i := range d.Rows {
		hide(s, &d.Rows[i])
	}
	switch {
	case err != nil:
		return "", err
	case got["trace"] != "":
		return masked(s, strings.Join(d.Trace(), "\n")), nil
	case got["chain"] != "":
		return masked(s, strings.Join(d.Chain(), "\n")), nil
	case len(got) == 1:
		return strings.Join(d.Filled(), "\n"), nil
	}
	chosen, err := chosenRows(d, got)
	if err != nil {
		return "", err
	}
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // the project's words are printed as written
	for _, row := range chosen {
		if err := enc.Encode(rowObject(d, row)); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

// chosenRows is the live rows of the sections named, or each row named by id, with the row that stands in its place now.
func chosenRows(d story.Story, got map[string]string) (out []story.Item, err error) {
	if got["section"] != "" {
		for _, name := range listed(got["section"]) {
			if _, known := d.Sections()[name]; !known {
				return nil, fmt.Errorf("section %q is unknown; known: %s", name, strings.Join(slices.Sorted(maps.Keys(d.Sections())), ", "))
			}
			out = append(out, d.Live(name)...)
		}
		return out, nil
	}
	for _, id := range listed(got["id"]) {
		now, ok := d.Current(id)
		if !ok {
			return nil, fmt.Errorf("%s: no such row; factory record load lists the ids", id)
		}
		for _, row := range d.Rows {
			if row.ID == id || row.ID == now.ID {
				out = append(out, row)
			}
		}
	}
	return out, nil
}

// rowObject is a row, its texts masked, as one JSON object. `ended` is a field of runs, so an ended row's reason is `row_ended`.
func rowObject(d story.Story, row story.Item) map[string]any {
	doc := map[string]any{"id": row.ID}
	maps.Copy(doc, row.Fields)
	if strings.HasPrefix(row.ID, d.Sections()["findings"].Prefix+"-") {
		doc["step"], doc["checker"] = row.Step, row.Checker
	}
	if now, _ := d.Current(row.ID); now.ID != row.ID {
		doc["replaced_by"] = now.ID
	}
	for key, v := range map[string]string{"none": row.None, "row_ended": row.Ended} {
		if v != "" {
			doc[key] = v
		}
	}
	return doc
}
