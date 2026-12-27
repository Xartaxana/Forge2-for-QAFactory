# Code review: story road, node N4, `factory record` (t-11240JHC)

Under review: `git diff fd606705a 429944698`, branch w/t-11239JHC. Line numbers are of 429944698, file `factory/cmd/factory/record_cli.go` unless named. "Run" means run on a copy; the worktree was not changed.

node N4: blocker -- F1, F2 and F3: `load` hides the last numbers given, damages an ordinary row with the shipped secret table, and never shows a replaced row
fit to the spec (Q1): blocker -- F1, F3; the other rows of the table hold, see Calls
silent points (Q2): fit_with_fixes -- F4 (`revise` with no rows); `row_ended` beside the runs' own `ended` is right
seams (Q3): fit -- one row in `commands()`, one row in the stop walk, one README line
class completeness: axes walked: ended, replaced, unknown, repeated and empty ids; whole section ended; each selection; no step; stop flag; rows file empty, BOM, two documents, unknown and repeated key, array, over the bound, outside the project, a folder; secrets by the shipped table and by a newer pattern; line ends inside a value; neighbours: `free.parse`, `Add`, `nextID`, `Line`, `Trace`, `StoryOpen`; nothing left over (Q4)
tests (Q5): fit_with_fixes -- F5: no row reads a finding (probe 1 survived); one row to cut
duplication and consistency (Q6): fit_with_fixes -- F6: `parseRecord` is a second `free.parse` (`tools/free/free.go:56-77`); the schema is read twice in one call
code quality (Q7): fit_with_fixes -- F6; no function over 60 lines or 3 levels, no dead branch
hygiene (Q8): fit -- LF, ASCII, gofmt clean
ratchets (Q9): fit -- no baseline or budget row in the diff; go-crap and go-dead are CI's
architecture (Q10): fit_with_fixes -- F7
VARIETY: fit -- an unknown section, id or verb is refused with the known names or the door; nothing is defaulted
judgment in code (Q11): fit -- none
one road (Q12): fit -- sections and prefixes come from the schema, the step from `free.StepOf`; the one name in code, `findings`, is a section the spec's table names
factory node: fit -- `project differs:` n/a, package-internal; `free agent:` no worse, a free request never calls it; no harness is named
otherwise: fit -- cases tried: a section no schema names, an id in small letters, a file of another form, a finding of a step with no checker (`checker` 0)
failure_class: capability
replacement texts: the patch and the spec sentences re-read, the patch run; not re-read: none

## Findings

**F1. Blocks. `filled`, line 194: the range ends at the last live row.** Part B: "the range runs to the last number given, ended rows too".
Input: CHK-1, CHK-2, RUN-1, RES-1, RES-2; then `stale --id RUN-1` and `stale --id CHK-2`; `load`.
Result, run: `checks 1 (CHK-1..CHK-1)`, and no line at all for `runs` and `results`. The critic's question 4 (part C, line 199) looks for "a number missing" and is told that `load` prints the last one given: CHK-2 is never missed.
Fix: count what was given, as `nextID` already does. In the patch: `Story.Filled`, one count for both; a section whose rows all ended prints `results 0 (RES-1..RES-2)`.

**F2. Blocks. `runRecord`, line 84: masking runs over the finished JSON, so a pattern takes the JSON beside a value.** No newer pattern is needed.
Input, the shipped table: a check with `then` = `the label reads Password:`, `the button is off`, `the hint names no rule`. `add` accepts it, each value alone holds no secret.
Result, run: `"then":["the label reads <secret>the button is off","the hint names no rule"]`. The line is no JSON, and two expected results are read as one.
With a newer pattern `tok=\S+` the end of the row goes too; with one anchored to a line's start (`(?m)^zkey: [0-9]+`) a whole row, id included, was printed as `<secret>`.
Fix: mask each text, then encode. In the patch: `masked` and `rowObject`. This also keeps a line end (U+0085) inside a value as a line end; line 256 made it a space.

**F3. Blocks. `rowsByID`, line 220: a replaced row cannot be read.** Part B: "those rows".
Input: `load --id SRC-1` after SRC-3 replaced it. Result (the builder's own test row): SRC-3 alone, with `asked`.
The critic opens a missing number to see whether "what stands now still asks for as much". As much as what is not shown: a check with two expected results, revised to one, looks whole, and no other verb shows the old text.
Fix: the row asked, with `replaced_by`, then the row that stands there now. In the patch; `asked` goes. The builder's worry, a replaced row shown as if it held, is answered by the key.

**F4. Fix before merge. The builder's question: yes, refuse `revise` with no rows.** Run: `{"rows":[]}` and `{}` both print nothing and exit 0, so a performer who wrote the wrong form believes the correction stands. Where: at the reading of the rows file, once for `add` and `revise`. `Add`'s own refusal (`tools/record/edit.go:38-40`) then has no caller that reaches it and goes. In the patch.

**F5. Fix before merge. `record_cli_test.go`: `step` and `checker` of a finding are tested by nothing.** Probe 1: `doc["step"] = ""` survives. Add the row; cut lines 78-80 (`load` with no `--task`), the same refusal as the row above it (line 77). In the patch.

**F6. Fix before merge. Lines the package already has.** See Pieces.

**F7. Does not block.** The commit says "axes: not a mechanism" and names no invariant. Touched: AR-15 (one secret table, F2), AR-21 (findings whole, F5), AR-9 (refusals with doors). Name them in the fix commit.

## Calls: part B's table against the program (run)

| call | result |
|---|---|
| `add` | `SRC-1 REQ-1 CHK-1 ...`, the file's order: as asked |
| `revise` | `SRC-3 replaces SRC-1; named by REQ-1`: as asked; no rows: F4 |
| `stale` | `ended RUN-1 RES-1 RES-2`: as asked; an id twice ends once; an ended one: `ended nothing: already ended` |
| `load` | F1; an empty record prints nothing |
| `load --section` | as asked, but F2; a section named twice is printed twice, harmless |
| `load --id` | an ended `runs` row: its own `ended` and `row_ended`, right; an unknown id: refused with its name; replaced: F3 |
| `load --trace` with rows | `REQ-1 CHK-1.1 auto failed RES-1 LNK-1 TST-1 -`, after `stale` the line `was failed: CHK-1.1 RES-1`: as asked |
| `load --open` | the gate's lines, as asked |

| edge | result |
|---|---|
| no step in flight | writes and `--open`: refused, `continue: factory free next --task <id>`; other loads work |
| stop flag | every `load`, `--open` too, works and writes nothing (snapshot equal); writes refused with `factory stop --lift` |
| two documents, unknown key, repeated key, bare array | refused, the file named, nothing written |
| BOM; a file outside the project | read. Right: the file is only read, as `--request-file` is |
| over 1 MiB; a folder; no such file | refused, the way named for the first |
| two selections, a flag twice, a missing flag | exit 2 with the form |

## Pieces, least useful first

| piece | lines at the head | after the patch |
|---|---|---|
| second reading of the schema in `recordLoad` | 4 | 0, `Story.Sections` (2) |
| counting the selections, 56-64 | 8 | 1: `load` takes `--task` and one more |
| `asked` | 5 | 0, F3 |
| error returns after a store call whose error stops the print anyway | 9 | 0 |
| `listed` | 7 | 1 |
| `maxRowsFile` | 2 | 0, the number stands in the call beside its refusal |
| step and rows file read by two callers | 27 with both callers' checks | 22, `fromFile` |
| `parseRecord`, the copy of `free.parse` | 19 | 9 and `local.Verb` 24; `free.go` loses 14 |
| `if` around "named by" in `revise` | 5 | 1: `named by nothing` |
| `rowsOf`, `rowsByID`, `rowLine` | 57 | 50 and `masked` 4, F2 and F3 included |
| `filled` | 9 | 13 in `story.go`, shared with `nextID` |
| `Add`'s refusal of no rows | 3 | 0, F4 |

Nonblank code lines over fd606705a, `main.go`'s row included: 240 at the head (the file 239), 203 after the patch: `record_cli.go` 182, `options.go` +24, `free.go` -14, `edit.go` -3, `story.go` +13, `main.go` +1. Estimate 194. No edge of the spec is lost. The test file stays at 80 (estimate 60).
The branch: 2,247 + 203 = 2,450, and about 50 more is the tripwire itself; at the head it would be about 2,537. The patch leaves N4's owns in four files; `local.Verb` with the change of `free.go` closes the copy, not the count: without the two files the patch is as long (estimate).

## Sentences for part B, section 6

- `load`: "a line per section that was written, `checks 61 (CHK-1..CHK-64)`: how many are live, and the range to the last number given; all ended, `results 0 (RES-1..RES-9)`; never the whole record"
- `load --id`: "those rows, an ended one with its reason (`row_ended`), a replaced one with `replaced_by` and after it the row that stands there now"
- `revise`: after the example, "`named by nothing` when no live row names it; a file with no rows is refused, here and in `add`"

## Probes

All by `mutate_once.py --package cmd/factory --test TestRecordVerb`, clean clones, control green each time, status empty after.

1. Head: `doc["step"] = row.Step` -> `doc["step"] = ""`. `outcome: survived` (F5).
2. Head: `s.RedactJoined(s.RedactText(text))` -> `text`. `outcome: killed`, record_cli_test.go:70, "a secret is printed".
3. Patched: `row.ID == id || row.ID == now.ID` -> `row.ID == now.ID`. `outcome: killed`, record_cli_test.go:70, the replaced row missing.

## The patch

Over 429944698, `git apply` from the root. Run on it: gofmt and vet clean; `go test ./cmd/factory ./tools/record ./tools/local` ok; `./tools/free -run "Usage|Args|Parse|Verb|Gone|Story|Stop|CheckReturn"` ok; staticcheck 0 findings.

```diff
diff --git a/factory/cmd/factory/record_cli.go b/factory/cmd/factory/record_cli.go
index 6f437364e..97cd3f626 100644
--- a/factory/cmd/factory/record_cli.go
+++ b/factory/cmd/factory/record_cli.go
@@ -4,9 +4,9 @@
 package main
 
 import (
-	"bytes"
 	"cmp"
 	"encoding/json"
+	"errors"
 	"fmt"
 	"io"
 	"maps"
@@ -16,243 +16,185 @@ import (
 	"factory/tools/free"
 	"factory/tools/local"
 	story "factory/tools/record"
-	"factory/tools/rows"
 )
 
 const recordUsage = "record add --task <id> --file <rows> | record revise --task <id> --file <rows> | record stale --task <id> --id <a,b> --reason <words> | record load --task <id> [--section <a,b> | --id <a,b> | --trace | --open]"
 
-// A longer rows file is written as two.
-const maxRowsFile = 1 << 20
-
 // recordVerbs: the flags (name -> takes a value), the needed ones, and the action, which returns what to print.
 var recordVerbs = map[string]struct {
 	flags map[string]bool
 	need  []string
 	run   func(local.Store, map[string]string) (string, error)
 }{
-	"add":    {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, recordAdd},
-	"revise": {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, recordRevise},
+	"add":    {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, fromFile(recordAdd)},
+	"revise": {map[string]bool{"task": true, "file": true}, []string{"task", "file"}, fromFile(recordRevise)},
 	"stale":  {map[string]bool{"task": true, "id": true, "reason": true}, []string{"task", "id", "reason"}, recordStale},
 	"load":   {map[string]bool{"task": true, "section": true, "id": true, "trace": false, "open": false}, []string{"task"}, recordLoad},
 }
 
-func parseRecord(args []string) (verb string, got map[string]string, err error) {
-	if len(args) == 0 {
-		return "", nil, local.Usage("name a subcommand", recordUsage)
-	}
-	sub, ok := recordVerbs[args[0]]
-	if !ok {
-		return "", nil, local.Usage(fmt.Sprintf("%q is not a record subcommand", args[0]), recordUsage)
-	}
-	got, rest := local.Options(args[1:], sub.flags, false)
-	if rest != nil {
-		return "", nil, local.Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), recordUsage)
-	}
-	for _, need := range sub.need {
-		if got[need] == "" {
-			return "", nil, local.Usage("a required flag is missing: --"+need, recordUsage)
-		}
-	}
-	selections := 0
-	for _, name := range []string{"section", "id", "trace", "open"} {
-		if got[name] != "" {
-			selections++
-		}
-	}
-	if selections > 1 {
-		return "", nil, local.Usage("name one selection", recordUsage)
+func parseRecord(args []string) (got map[string]string, err error) {
+	got, err = local.Verb(args, "record", recordUsage, func(verb string) (map[string]bool, []string) {
+		return recordVerbs[verb].flags, recordVerbs[verb].need
+	})
+	if err == nil && args[0] == "load" && len(got) > 2 { // --task and one more
+		return nil, local.Usage("name one selection", recordUsage)
 	}
-	return args[0], got, nil
+	return got, err
 }
 
-func checkRecord(args []string) error { _, _, err := parseRecord(args); return err }
+func checkRecord(args []string) error { _, err := parseRecord(args); return err }
 
 // recordReadOnly: load alone runs while the factory is stopped.
 func recordReadOnly(args []string) bool { return len(args) > 0 && args[0] == "load" }
 
-// runRecord is the one print of the verb: stored text is masked on its way out, as a pattern may be newer than the row.
 func runRecord(s local.Store, args []string, out io.Writer) error {
-	verb, got, err := parseRecord(args)
+	got, err := parseRecord(args)
 	if err != nil {
 		return err
 	}
-	text, err := recordVerbs[verb].run(s, got)
+	text, err := recordVerbs[args[0]].run(s, got)
 	if err != nil || text == "" {
 		return err
 	}
-	_, err = fmt.Fprintln(out, s.RedactJoined(s.RedactText(text)))
+	_, err = fmt.Fprintln(out, strings.TrimSuffix(text, "\n"))
 	return err
 }
 
-// writing is what a write from a file needs: who writes now, and the file's rows.
-func writing[T any](s local.Store, got map[string]string) (w story.Writer, batch []T, err error) {
-	if w, err = free.StepOf(s, got["task"]); err != nil {
-		return w, nil, err
-	}
-	text, err := local.ReadText(got["file"], maxRowsFile, "rows", "write it as two files")
-	if err != nil {
-		return w, nil, err
-	}
-	var doc struct {
-		Rows []T `json:"rows"`
-	}
-	if err = local.DecodeJSON([]byte(text), &doc); err != nil {
-		return w, nil, fmt.Errorf(`the rows file %s is no JSON of the form {"rows":[...]}: %w`, got["file"], err)
-	}
-	return w, doc.Rows, nil
+// masked is stored text as it is printed: a secret pattern may be newer than the row.
+func masked(s local.Store, text string) string {
+	return s.RedactJoined(s.RedactText(local.ModelView(text)))
 }
 
-func listed(arg string) []string {
-	out := strings.Split(arg, ",")
-	for i := range out {
-		out[i] = strings.TrimSpace(out[i])
+// fromFile is a write by the step in flight, never by a step the caller names, of the rows in --file.
+func fromFile[T any](act func(local.Store, string, story.Writer, []T) (string, error)) func(local.Store, map[string]string) (string, error) {
+	return func(s local.Store, got map[string]string) (string, error) {
+		w, err := free.StepOf(s, got["task"])
+		if err != nil {
+			return "", err
+		}
+		text, err := local.ReadText(got["file"], 1<<20, "rows", "write it as two files")
+		if err != nil {
+			return "", err
+		}
+		var doc struct {
+			Rows []T `json:"rows"`
+		}
+		if err = local.DecodeJSON([]byte(text), &doc); err == nil && len(doc.Rows) == 0 {
+			err = errors.New("no rows in it; write one")
+		}
+		if err != nil {
+			return "", fmt.Errorf(`the rows file %s must hold {"rows":[...]}: %w`, got["file"], err)
+		}
+		return act(s, got["task"], w, doc.Rows)
 	}
-	return out
 }
 
-func recordAdd(s local.Store, got map[string]string) (string, error) {
-	w, batch, err := writing[story.Draft](s, got)
-	if err != nil {
-		return "", err
-	}
-	ids, err := story.Add(s, got["task"], w, batch)
-	if err != nil {
-		return "", err
-	}
-	return strings.Join(ids, " "), nil
+func recordAdd(s local.Store, task string, w story.Writer, batch []story.Draft) (string, error) {
+	ids, err := story.Add(s, task, w, batch)
+	return strings.Join(ids, " "), err
 }
 
-func recordRevise(s local.Store, got map[string]string) (string, error) {
-	w, changes, err := writing[story.Change](s, got)
-	if err != nil {
-		return "", err
-	}
-	moved, err := story.Revise(s, got["task"], w, changes)
-	if err != nil {
-		return "", err
-	}
-	var lines []string
+func recordRevise(s local.Store, task string, w story.Writer, changes []story.Change) (text string, err error) {
+	moved, err := story.Revise(s, task, w, changes)
 	for _, m := range moved {
-		line := m.New + " replaces " + m.Old
-		if len(m.NamedBy) > 0 {
-			line += "; named by " + strings.Join(m.NamedBy, " ")
-		}
-		lines = append(lines, line)
+		text += m.New + " replaces " + m.Old + "; named by " + cmp.Or(strings.Join(m.NamedBy, " "), "nothing") + "\n"
 	}
-	return strings.Join(lines, "\n"), nil
+	return text, err
 }
 
+func listed(arg string) []string { return strings.Split(strings.ReplaceAll(arg, " ", ""), ",") }
+
 func recordStale(s local.Store, got map[string]string) (string, error) {
 	w, err := free.StepOf(s, got["task"])
 	if err != nil {
 		return "", err
 	}
 	ended, namedBy, err := story.Stale(s, got["task"], w, listed(got["id"]), got["reason"])
-	if err != nil {
-		return "", err
-	}
 	line := "ended " + cmp.Or(strings.Join(ended, " "), "nothing: already ended")
 	if len(namedBy) > 0 {
 		line += "; still named by " + strings.Join(namedBy, " ")
 	}
-	return line, nil
+	return line, err
 }
 
 func recordLoad(s local.Store, got map[string]string) (string, error) {
+	var b strings.Builder
 	if got["open"] != "" {
-		var b strings.Builder
 		err := free.StoryOpen(s, got["task"], &b)
-		return strings.TrimSuffix(b.String(), "\n"), err
+		return masked(s, b.String()), err
 	}
 	d, err := story.Load(s, got["task"])
-	if err != nil {
+	switch {
+	case err != nil:
 		return "", err
+	case got["trace"] != "":
+		return masked(s, strings.Join(d.Trace(), "\n")), nil
+	case len(got) == 1:
+		return strings.Join(d.Filled(), "\n"), nil
 	}
-	if got["trace"] != "" {
-		return strings.Join(d.Trace(), "\n"), nil
-	}
-	schema, err := rows.ReadSchema(s.Package)
+	chosen, err := chosenRows(d, got)
 	if err != nil {
 		return "", err
 	}
-	var lines []string
-	switch {
-	case got["id"] != "":
-		lines, err = rowsByID(schema, d, listed(got["id"]))
-	case got["section"] != "":
-		lines, err = rowsOf(schema, d, listed(got["section"]))
-	default:
-		lines = filled(schema, d)
-	}
-	return strings.Join(lines, "\n"), err
-}
-
-// filled is a line per section that holds rows: how many are live, and from which id to which.
-func filled(schema *rows.Schema, d story.Story) (out []string) {
-	for _, name := range slices.Sorted(maps.Keys(schema.Sections)) {
-		if live := d.Live(name); len(live) > 0 {
-			out = append(out, fmt.Sprintf("%s %d (%s..%s)", name, len(live), live[0].ID, live[len(live)-1].ID))
+	enc := json.NewEncoder(&b)
+	enc.SetEscapeHTML(false) // the project's words are printed as written
+	for _, row := range chosen {
+		if err := enc.Encode(rowObject(s, d, row)); err != nil {
+			return "", err
 		}
 	}
-	return out
+	return b.String(), nil
 }
 
-func rowsOf(schema *rows.Schema, d story.Story, sections []string) (out []string, err error) {
-	for _, name := range sections {
-		if _, known := schema.Sections[name]; !known {
-			return nil, fmt.Errorf("section %q is unknown; known: %s", name, strings.Join(slices.Sorted(maps.Keys(schema.Sections)), ", "))
-		}
-		for _, row := range d.Live(name) {
-			line, err := rowLine(schema, row, "")
-			if err != nil {
-				return nil, err
+// chosenRows is the live rows of the sections named, or each row named by id, with the row that stands in its place now.
+func chosenRows(d story.Story, got map[string]string) (out []story.Item, err error) {
+	if got["section"] != "" {
+		for _, name := range listed(got["section"]) {
+			if _, known := d.Sections()[name]; !known {
+				return nil, fmt.Errorf("section %q is unknown; known: %s", name, strings.Join(slices.Sorted(maps.Keys(d.Sections())), ", "))
 			}
-			out = append(out, line)
+			out = append(out, d.Live(name)...)
 		}
+		return out, nil
 	}
-	return out, nil
-}
-
-// rowsByID prints what stands where each id stood, so a replaced id is never shown as if it held.
-func rowsByID(schema *rows.Schema, d story.Story, ids []string) (out []string, err error) {
-	for _, id := range ids {
-		row, ok := d.Current(id)
+	for _, id := range listed(got["id"]) {
+		now, ok := d.Current(id)
 		if !ok {
 			return nil, fmt.Errorf("%s: no such row; factory record load lists the ids", id)
 		}
-		asked := ""
-		if row.ID != id {
-			asked = id
-		}
-		line, err := rowLine(schema, row, asked)
-		if err != nil {
-			return nil, err
+		for _, row := range d.Rows {
+			if row.ID == id || row.ID == now.ID {
+				out = append(out, row)
+			}
 		}
-		out = append(out, line)
 	}
 	return out, nil
 }
 
-// rowLine is a row as one JSON object on one line. `ended` is a field of runs, so an ended row's reason is `row_ended`.
-func rowLine(schema *rows.Schema, row story.Item, asked string) (string, error) {
-	doc := map[string]any{}
-	maps.Copy(doc, row.Fields)
-	doc["id"] = row.ID
-	if strings.HasPrefix(row.ID, schema.Sections["findings"].Prefix+"-") {
-		doc["step"] = row.Step
-		if row.Checker > 0 {
-			doc["checker"] = row.Checker
+// rowObject is a row as one JSON object. Its texts are masked one by one: over the whole line a pattern would take the JSON
+// beside them. `ended` is a field of runs, so an ended row's reason is `row_ended`.
+func rowObject(s local.Store, d story.Story, row story.Item) map[string]any {
+	doc := map[string]any{"id": row.ID}
+	for name, v := range row.Fields {
+		if text, one := v.(string); one {
+			v = masked(s, text)
 		}
+		list, _ := v.([]any)
+		for i := range list {
+			list[i] = masked(s, fmt.Sprint(list[i]))
+		}
+		doc[name] = v
+	}
+	if strings.HasPrefix(row.ID, d.Sections()["findings"].Prefix+"-") {
+		doc["step"], doc["checker"] = row.Step, row.Checker
 	}
-	for key, v := range map[string]string{"none": row.None, "row_ended": row.Ended, "asked": asked} {
+	if now, _ := d.Current(row.ID); now.ID != row.ID {
+		doc["replaced_by"] = now.ID
+	}
+	for key, v := range map[string]string{"none": row.None, "row_ended": row.Ended} {
 		if v != "" {
-			doc[key] = v
+			doc[key] = masked(s, v)
 		}
 	}
-	var b bytes.Buffer
-	enc := json.NewEncoder(&b)
-	enc.SetEscapeHTML(false) // the project's words are printed as written
-	err := enc.Encode(doc)
-	// the model view makes a line end of U+0085, which JSON leaves raw
-	return strings.ReplaceAll(local.ModelView(strings.TrimSuffix(b.String(), "\n")), "\n", " "), err
+	return doc
 }
diff --git a/factory/cmd/factory/record_cli_test.go b/factory/cmd/factory/record_cli_test.go
index e44b7f710..c0a6a015c 100644
--- a/factory/cmd/factory/record_cli_test.go
+++ b/factory/cmd/factory/record_cli_test.go
@@ -44,7 +44,7 @@ func TestRecordVerb(t *testing.T) {
 			t.Errorf("%s %v: %q, want %q", verb, args, got, out)
 		}
 	}
-	good := file("good.json", `{"rows":[{"section":"sources","fields":{"what":"ticket <ZETAKEY>`+string(rune(0x202E))+`","where":"T-1","read":"api"}},
+	good := file("good.json", `{"rows":[{"section":"sources","fields":{"what":"label Password:`+string(rune(0x202E))+`","where":"ZETA-1","read":"api"}},
 		{"section":"requirements","fields":{"text":"a total","sources":"SRC-1"}},{"section":"sources","fields":{"what":"page","where":"P","read":"api"}}]}`)
 
 	call(0, "", "load")
@@ -55,28 +55,28 @@ func TestRecordVerb(t *testing.T) {
 		t.Errorf("open: %q", got)
 	}
 	call(1, "row 2: colour", "add", "--file", file("bad.json", `{"rows":[{"section":"sources","none":"."},{"section":"sources","fields":{"colour":"red"}}]}`))
+	call(1, "no rows in it", "revise", "--file", file("none.json", `{"rows":[]}`))
 	call(1, "file is empty", "add", "--file", file("empty.json", ""))
-	call(1, "no JSON", "add", "--file", file("text.json", "rows"))
+	call(1, "must hold", "add", "--file", file("text.json", "rows"))
 	call(0, "", "load")
 	call(0, "SRC-1 REQ-1 SRC-2\n", "add", "--file", good)
 	call(0, "requirements 1 (REQ-1..REQ-1)\nsources 2 (SRC-1..SRC-2)\n", "load")
 	call(0, "SRC-3 replaces SRC-1; named by REQ-1\n", "revise", "--file", file("change.json", `{"rows":[{"id":"SRC-1","fields":{"read":"page"}}]}`))
 	call(0, "ended SRC-3; still named by REQ-1\n", "stale", "--id", "SRC-3", "--reason", "not needed")
 	call(0, `{"id":"REQ-1","sources":["SRC-1"],"text":"a total"}`+"\n"+`{"id":"SRC-2","read":"api","what":"page","where":"P"}`+"\n", "load", "--section", "requirements,sources,cases")
-	ended := `{"asked":"SRC-1","id":"SRC-3","read":"page","row_ended":"not needed","what":"ticket <ZETAKEY>","where":"T-1"}` + "\n"
-	call(0, ended, "load", "--id", "SRC-1") // the control of the masked print below: the control character is gone, the word stands
-	edit(t, pkg, "secret-patterns", `"rows": [`, `"rows": [{"id":"zeta","kind":"token_regex","pattern":"ZETAKEY","what":"newer than the row"},`)
-	if got := invoke(t, pkg, 0, "record", "load", "--task", id, "--id", "SRC-3"); !strings.Contains(got, `"row_ended":"not needed"`) || strings.Contains(got, "ZETAKEY") {
-		t.Errorf("a secret is printed: %q", got)
-	}
+	call(0, "requirements 1 (REQ-1..REQ-1)\nsources 1 (SRC-1..SRC-3)\n", "load") // the last number given, an ended row's too
+	old := `{"id":"SRC-1","read":"api","replaced_by":"SRC-3","what":"label Password:","where":"ZETA-1"}` + "\n"
+	now := `{"id":"SRC-3","read":"page","row_ended":"not needed","what":"label Password:","where":"ZETA-1"}` + "\n"
+	call(0, old+now, "load", "--id", "SRC-1") // the control character is gone, the words beside "Password:" stand
+	edit(t, pkg, "secret-patterns", `"rows": [`, `"rows": [{"id":"zeta","kind":"token_regex","pattern":"ZETA[^ ]+","what":"newer than the row"},`)
+	call(0, strings.Replace(now, "ZETA-1", "<secret>", 1), "load", "--id", "SRC-3") // the value alone, never the JSON beside it
+	call(0, "FND-1\n", "add", "--file", file("found.json", `{"rows":[{"section":"findings","fields":{"text":"seen"}}]}`))
+	call(0, `{"checker":0,"id":"FND-1","step":"story_sources","text":"seen"}`+"\n", "load", "--section", "findings")
 	call(0, "", "load", "--trace")
 	call(1, `section "nosuch" is unknown; known: added_pages, `, "load", "--section", "nosuch")
 	call(1, "SRC-9: no such row", "load", "--id", "SRC-2,SRC-9")
 	call(2, "name one selection; use factory record add", "load", "--trace", "--open")
 	call(2, "a required flag is missing: --reason", "stale", "--id", "SRC-2")
-	if got := invoke(t, pkg, 2, "record", "load"); !strings.Contains(got, "a required flag is missing: --task") {
-		t.Errorf("no task: %q", got)
-	}
 	invoke(t, pkg, 0, "stop")
 	call(1, "factory stop --lift", "add", "--file", good)
 	call(0, "", "load", "--section", "cases")
diff --git a/factory/tools/free/free.go b/factory/tools/free/free.go
index b1adf44c5..b0668b067 100644
--- a/factory/tools/free/free.go
+++ b/factory/tools/free/free.go
@@ -52,38 +52,24 @@ const goneRunner goneError = "the factory no longer runs stages by itself; go on
 
 var gone = map[string]error{"run": goneRunner, "wait": goneRunner}
 
-// parse reads `<verb> --flag value ...`; unknown verbs and flags, repeats and missing values are shape refusals.
-func parse(args []string) (verb string, got map[string]string, err error) {
-	if len(args) == 0 {
-		return "", nil, local.Usage("name a subcommand", Usage)
-	}
-	if err := gone[args[0]]; err != nil {
-		return "", nil, err
-	}
-	sub, ok := subcommands[args[0]]
-	if !ok {
-		return "", nil, local.Usage(fmt.Sprintf("%q is not a free subcommand", args[0]), Usage)
-	}
-	got, rest := local.Options(args[1:], sub.flags, false)
-	if rest != nil {
-		return "", nil, local.Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), Usage)
-	}
-	for _, need := range sub.need {
-		if got[need] == "" {
-			return "", nil, local.Usage("a required flag is missing: --"+need, Usage)
-		}
-	}
-	return args[0], got, nil
+// parse is local.Verb; a verb that is gone names the one to use now.
+func parse(args []string) (map[string]string, error) {
+	if len(args) > 0 && gone[args[0]] != nil {
+		return nil, gone[args[0]]
+	}
+	return local.Verb(args, "free", Usage, func(verb string) (map[string]bool, []string) {
+		return subcommands[verb].flags, subcommands[verb].need
+	})
 }
 
-func CheckArgs(args []string) error { _, _, err := parse(args); return err }
+func CheckArgs(args []string) error { _, err := parse(args); return err }
 
 func Run(s local.Store, args []string, out io.Writer) error {
-	verb, got, err := parse(args)
+	got, err := parse(args)
 	if err != nil {
 		return err
 	}
-	return subcommands[verb].run(s, got, out)
+	return subcommands[args[0]].run(s, got, out)
 }
 
 // readRequestFile is the person's request: missing, empty and over the record read bound are refused.
diff --git a/factory/tools/local/options.go b/factory/tools/local/options.go
index 87f1c05b6..b8346cfdb 100644
--- a/factory/tools/local/options.go
+++ b/factory/tools/local/options.go
@@ -2,7 +2,10 @@
 
 package local
 
-import "strings"
+import (
+	"fmt"
+	"strings"
+)
 
 // Options reads `--name value` pairs and bare `--name` flags, each name of takes once (true: takes a value; bare reads "true").
 // rest starts at the first word it cannot take, for the caller to name why; emptyOK hands an empty value on to the caller.
@@ -23,3 +26,25 @@ func Options(args []string, takes map[string]bool, emptyOK bool) (got map[string
 	}
 	return got, nil
 }
+
+// Verb reads `<verb> --flag value ...` of one command by the verb's form: its flags (name -> takes a value; nil, no such verb)
+// and the needed ones. Unknown verbs and flags, repeats and missing values are shape refusals.
+func Verb(args []string, command, usage string, form func(verb string) (takes map[string]bool, need []string)) (map[string]string, error) {
+	if len(args) == 0 {
+		return nil, Usage("name a subcommand", usage)
+	}
+	takes, need := form(args[0])
+	if takes == nil {
+		return nil, Usage(fmt.Sprintf("%q is not a %s subcommand", args[0], command), usage)
+	}
+	got, rest := Options(args[1:], takes, false)
+	if rest != nil {
+		return nil, Usage(fmt.Sprintf("bad or missing value near %q", rest[0]), usage)
+	}
+	for _, name := range need {
+		if got[name] == "" {
+			return nil, Usage("a required flag is missing: --"+name, usage)
+		}
+	}
+	return got, nil
+}
diff --git a/factory/tools/record/edit.go b/factory/tools/record/edit.go
index 760e30ea8..9b7c14a44 100644
--- a/factory/tools/record/edit.go
+++ b/factory/tools/record/edit.go
@@ -35,9 +35,6 @@ type Moved struct {
 func Add(s local.Store, id string, w Writer, batch []Draft) ([]string, error) {
 	var ids []string
 	err := edit(s, id, func(d *Story) error {
-		if len(batch) == 0 {
-			return errors.New("no rows; write one, or a row with none and why")
-		}
 		var bad []error
 		for i, draft := range batch {
 			row := Item{ID: d.nextID(draft.Section), Step: w.Step, Checker: w.Checker, None: strings.TrimSpace(draft.None), section: draft.Section}
diff --git a/factory/tools/record/story.go b/factory/tools/record/story.go
index 3497e6a05..48b1dcd28 100644
--- a/factory/tools/record/story.go
+++ b/factory/tools/record/story.go
@@ -68,6 +68,9 @@ func (row Item) List(name string) []string {
 	return nil
 }
 
+// Sections is the schema's sections, by name.
+func (d Story) Sections() map[string]rows.Section { return d.table.Sections }
+
 func (d *Story) index(i int) {
 	row := &d.Rows[i]
 	prefix, _, _ := strings.Cut(row.ID, "-")
@@ -87,15 +90,28 @@ func (d *Story) add(row Item) {
 	d.index(len(d.Rows) - 1)
 }
 
-// nextID counts every row of the section, replaced and ended ones too, so no id is used again.
-func (d Story) nextID(section string) string {
-	prefix, n := d.table.Sections[section].Prefix, 1
+// given counts every row of the section, replaced and ended ones too, so no id is used again.
+func (d Story) given(section string) (n int) {
 	for _, row := range d.Rows {
-		if strings.HasPrefix(row.ID, prefix+"-") {
+		if row.section == section {
 			n++
 		}
 	}
-	return fmt.Sprintf("%s-%d", prefix, n)
+	return n
+}
+
+func (d Story) nextID(section string) string {
+	return fmt.Sprintf("%s-%d", d.table.Sections[section].Prefix, d.given(section)+1)
+}
+
+// Filled is a line per section with rows: how many are live, and the ids given, so that a number missing among them is seen.
+func (d Story) Filled() (out []string) {
+	for _, name := range slices.Sorted(maps.Keys(d.table.Sections)) {
+		if n, prefix := d.given(name), d.table.Sections[name].Prefix; n > 0 {
+			out = append(out, fmt.Sprintf("%s %d (%s-1..%s-%d)", name, len(d.Live(name)), prefix, prefix, n))
+		}
+	}
+	return out
 }
 
 func (d Story) row(id string) (Item, bool) {
```

## Trail

- Read: the diff whole; part B sections 4 to 11, 13 to 15; part C lines 66, 171, 194-199, 221, 316, 377; `tools/record/{story,storage,edit,fields,trace}.go`; `free.go:40-95`, `story_gate.go:285-345`; `local/{json,options,package_data,refusal,store}.go`; `cmd/factory/{main,project}.go`; `secret_rows.go:1-140`; the first review of A4 for the form.
- Two scratch tests on a clone, at the head and on the patch: one request with rows in ten sections (steps of the schema opened to one step), about 40 calls over its versions; one with the shipped tables unchanged, for F2.
- Who calls the store's writes: `grep -rn 'story\.Add\|story\.Revise\|story\.Stale' --include=*.go`: the verb's three calls (the control) and tests of `free`; no test writes an empty batch.
- Who has the two refusals of a verb: `grep -rn 'value near\|flag is missing' --include=*.go`: `record_cli.go` and `free.go` alone.
- The builder's layer (vet, cognitive, errcheck, staticcheck, clone) is taken from the dispatch. Not run: cognitive, errcheck, clone and CRAP on the patch.
- The whole `tools/free` suite was started by mistake after the patch; I stopped that process of mine (go.exe 8436) with no result.
- A first clone with `git checkout` in it was refused by the hook foreign_write; `git clone --branch` was used, nothing outside the scratch folder was touched.
