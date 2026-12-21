// card: L-343JGZ (node N2)

// Package opened is the record of the places a person opened for the factory's agents to write in her product repository: one
// row per answer she chose at the ban (`allow` or `keep_closed`), standing for its glob and its branch; the last one decides. `free said` is its one writer.
package opened

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"factory/tools/local"
	"factory/tools/paths"
)

// File is the store's name under the work root; Max the bytes read of it (a larger file opens nothing: fail closed).
const (
	File = "opened.jsonl"
	Max  = 1 << 20
)

// Row is one answer at the ban: the glob and branch she was shown, the question that asked and her option (`allow` opens the
// place, `keep_closed` closes it again).
type Row struct {
	Glob     string `json:"glob"`
	Branch   string `json:"branch"`
	Task     string `json:"task"`
	Question int    `json:"question"`
	Option   string `json:"option"`
	At       string `json:"at"`
}

// usable is the one judgement of a row's shape, for Add (refuse) and Read (skip): both options are rows.
func usable(r Row) bool {
	return r.Glob != "" && r.Branch != "" && (r.Option == "allow" || r.Option == "keep_closed") && r.Question >= 1
}

// Add appends one row; a row that Read would skip is refused here.
func Add(s local.Store, r Row) error {
	if !usable(r) {
		return errors.New("opened: a row holds a glob, a branch, a question number and the option allow or keep_closed")
	}
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.Locked(File, func() error { return s.Append(File, append(line, '\n')) })
}

// Read is the one reader of the store: the rows that stand, and how many lines were skipped (a torn last line, a wrong type,
// an unusable row: no glob, no branch, another option or a question number below 1). A BOM and CRLF are read as plain.
func Read(s local.Store) (rows []Row, skipped int, err error) {
	data, err := s.ReadBounded(File, Max)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	} else if err != nil {
		return nil, 0, err
	}
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\uFEFF"), "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		var r Row
		if json.Unmarshal([]byte(line), &r) != nil || !usable(r) {
			skipped++
			continue
		}
		rows = append(rows, r)
	}
	return rows, skipped, nil
}

// Standing is the places now open: for each glob and branch the last row decides (allow opens, keep_closed closes).
func Standing(rows []Row) []Row {
	var open []Row
	for _, r := range rows {
		open = slices.DeleteFunc(open, func(o Row) bool { return o.Glob == r.Glob && o.Branch == r.Branch })
		if r.Option == "allow" {
			open = append(open, r)
		}
	}
	return open
}

// Allows says whether an open place covers rel (slash form below the project root) for the file at abs: abs is rel below the
// project (one path, so the glob and the branch speak of the same file), the glob matches and the branch now checked out there
// is the place's. An unreadable store, an unknown branch and a renamed one open nothing.
func Allows(s local.Store, rel, abs string) bool {
	if r, in, err := paths.Rel(s.Project, abs); err != nil || !in || r != rel {
		return false
	}
	rows, _, err := Read(s)
	if err != nil {
		return false
	}
	here := Branch(filepath.Dir(abs))
	for _, r := range Standing(rows) {
		if here != Unknown && r.Branch == here && Match(r.Glob, rel) {
			return true
		}
	}
	return false
}
