// card: L-589NRG

package free

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"factory/tools/local"
	"factory/tools/opened"
	"factory/tools/rows"
)

// The lines of the part_why_ceiling row; the first three are also whose word a ceiling is.
const (
	ceilingDefault = iota
	ceilingProject
	ceilingRequest
	ceilingAtMost  = 9
	ceilingSkipped = 10
	ceilingUnread  = 11
	ceilingLines   = 14
)

const (
	// ceilingsFile is the person's words for the project, one JSON object a line, in the work root.
	ceilingsFile = "ceilings.jsonl"
	// ceilingKind marks a word, in that file and among the rows of a request.
	ceilingKind = "ceiling"
)

// held is one ceiling as it holds now: Max is the word that decides, whose says whose it is.
type held struct {
	rows.Ceiling
	whose int
}

// ceilingTable reads the package's ceilings.
func ceilingTable(s local.Store) (table []rows.Ceiling, err error) {
	r, err := os.OpenRoot(s.Package)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	return rows.Ceilings(r)
}

// isCeiling says the package has a ceiling of this name.
func isCeiling(table []rows.Ceiling, name string) bool {
	return slices.ContainsFunc(table, func(c rows.Ceiling) bool { return c.Name == name })
}

// words is the one reader of the person's words: the last word for a name decides, `default` takes the name's word back. A row
// that names no ceiling of the package, or holds no number and not `default`, holds nothing and is counted.
func words(rs []Row, table []rows.Ceiling) (said map[string]int, skipped int) {
	said = map[string]int{}
	for _, r := range rs {
		name := str(r["name"])
		n, ok := rows.CeilingNumber(r["max"])
		switch {
		case !isCeiling(table, name) || !ok && r["max"] != "default":
			skipped++
		case ok:
			said[name] = n
		default:
			delete(said, name)
		}
	}
	return said, skipped
}

// projectWords are the lines of the project's file that are words; skipped counts the other lines.
func projectWords(s local.Store) (out []Row, skipped int, err error) {
	skipped, err = opened.Lines(s, ceilingsFile, func(line []byte) bool {
		var r Row
		if json.Unmarshal(line, &r) != nil || kindOf(r) != ceilingKind {
			return false
		}
		out = append(out, r)
		return true
	})
	return out, skipped, err
}

// ceilings joins the package's numbers with the person's words: the request's, else the project's, else the package's. An
// empty rec means no request. A word that cannot be read never lowers or lifts anything; each place with one gives a note.
func ceilings(s local.Store, items []rows.Assignment, rec Record, rs []Row) (list []held, notes []string, err error) {
	table, err := ceilingTable(s)
	if err != nil {
		return nil, nil, err
	}
	text, err := linesRow(items, "part_why_ceiling", ceilingLines)
	if err != nil {
		return nil, nil, err
	}
	m := &maker{}
	note := func(line int, slots map[string]string) { notes = append(notes, m.fill(text.Lines[line], slots)) }
	skippedNote := func(n int, place string) {
		if n > 0 {
			note(ceilingSkipped, map[string]string{"n": strconv.Itoa(n), "place": place})
		}
	}
	const projectPlace = ".light-factory/" + ceilingsFile
	lines, unusable, readErr := projectWords(s)
	if readErr != nil {
		note(ceilingUnread, map[string]string{"place": projectPlace, "why": local.Cause(readErr)})
	}
	project, bad := words(lines, table)
	skippedNote(unusable+bad, projectPlace)
	request, bad := words(kindRows(rs, ceilingKind), table)
	skippedNote(bad, rec.Rel+"/"+rowsFile)
	for _, c := range table {
		h := held{c, ceilingDefault}
		if n, ok := project[c.Name]; ok {
			h.Max, h.whose = n, ceilingProject
		}
		if n, ok := request[c.Name]; ok {
			h.Max, h.whose = n, ceilingRequest
		}
		list = append(list, h)
	}
	return list, notes, m.err
}

// amount shows a ceiling's number: seconds as a duration, a count as digits.
func amount(unit string, n int) string {
	if unit == "seconds" {
		return (time.Duration(n) * time.Second).String()
	}
	return strconv.Itoa(n)
}

// ceilingWord is the row `--set <name>=<n|default>` asks to write; both checks run before anything is written.
func ceilingWord(table []rows.Ceiling, set string) (Row, error) {
	name, value, _ := strings.Cut(set, "=")
	if !isCeiling(table, name) {
		names := make([]string, len(table))
		for i, c := range table {
			names[i] = c.Name
		}
		return nil, fmt.Errorf("free: no ceiling is named %q; the names: %s", name, strings.Join(names, ", "))
	}
	row := Row{"kind": ceilingKind, "name": name, "max": value}
	if value == "default" {
		return row, nil
	}
	n, err := strconv.ParseUint(value, 10, 64) // digits alone: no sign, no space
	number, ok := rows.CeilingNumber(float64(n))
	if err != nil || !ok {
		return nil, fmt.Errorf("free: a ceiling is a whole number from 1 to %d, or the word default", rows.CeilingMax)
	}
	row["max"] = number
	return row, nil
}

// keepForRequest writes the word into the request's record and reads the record back.
func keepForRequest(s local.Store, task string, row Row) (Record, []Row, error) {
	rec, err := lookup(s, task)
	if err != nil {
		return rec, nil, err
	}
	rs, err := readRows(s, rec)
	if err != nil {
		return rec, nil, err
	}
	if err = refuseRunnerLed(s, rec, rs); err != nil {
		return rec, nil, err
	}
	if err = appendRow(s, rec, row); err != nil {
		return rec, nil, err
	}
	rs, err = readRows(s, rec)
	return rec, rs, err
}

// keepForProject appends the word to the project's file.
func keepForProject(s local.Store, row Row) error {
	row["at"] = time.Now().UTC().Format(time.RFC3339)
	line, err := json.Marshal(row)
	if err != nil {
		return err
	}
	return s.Locked(ceilingsFile, func() error { return s.Append(ceilingsFile, append(line, '\n')) })
}

// ceilingSet is `free ceiling`: it keeps the person's word, then says the ceiling that now holds and what could not be read.
func ceilingSet(s local.Store, a map[string]string, out io.Writer) error {
	table, err := ceilingTable(s)
	if err != nil {
		return err
	}
	row, err := ceilingWord(table, a["set"])
	if err != nil {
		return err
	}
	items, err := rows.ReadAssignments(s.Package)
	if err != nil {
		return err
	}
	var rec Record
	var rs []Row
	if a["task"] == "" {
		err = keepForProject(s, row)
	} else {
		rec, rs, err = keepForRequest(s, a["task"], row)
	}
	if err != nil {
		return err
	}
	list, notes, err := ceilings(s, items, rec, rs)
	if err != nil {
		return err
	}
	text, err := linesRow(items, "part_why_ceiling", ceilingLines)
	if err != nil {
		return err
	}
	h := list[slices.IndexFunc(list, func(h held) bool { return h.Name == row["name"] })]
	m := &maker{}
	line := m.fill(text.Lines[ceilingAtMost], map[string]string{"label": h.Label, "max": amount(h.Unit, h.Max), "whose": text.Lines[h.whose]})
	if m.err != nil {
		return m.err
	}
	_, err = fmt.Fprintln(out, strings.Join(append([]string{line}, notes...), "\n"))
	return err
}
