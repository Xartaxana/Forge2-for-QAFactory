// card: L-343JGZ (node N2)

// Package opened is the record of the places a person opened for the factory's agents to write in her product repository: one
// row per `allow` she chose at the ban, standing for its glob and its branch. `free said` is its one writer.
package opened

import (
	"encoding/json"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"factory/tools/local"
)

// File is the store's name under the work root; Max the bytes read of it (a larger file opens nothing: fail closed).
const (
	File = "opened.jsonl"
	Max  = 1 << 20
)

// Row is one opened place: the glob and branch she was shown, the question that asked and her option.
type Row struct {
	Glob     string `json:"glob"`
	Branch   string `json:"branch"`
	Task     string `json:"task"`
	Question int    `json:"question"`
	Option   string `json:"option"`
	At       string `json:"at"`
}

// Add appends one row. Only `allow` is a row (a `keep_closed` leaves the ban as it was), so another option is refused here too.
func Add(s local.Store, r Row) error {
	if r.Option != "allow" {
		return errors.New("opened: only the option allow opens a place")
	}
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.Locked(File, func() error { return s.Append(File, append(line, '\n')) })
}

// Read is the one reader of the store: the rows that stand, and how many lines were skipped (a torn last line, a wrong type,
// a row with no glob, no branch, another option or a question number below 1). A BOM and CRLF are read as plain.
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
		if json.Unmarshal([]byte(line), &r) != nil || r.Glob == "" || r.Branch == "" || r.Option != "allow" || r.Question < 1 {
			skipped++
			continue
		}
		rows = append(rows, r)
	}
	return rows, skipped, nil
}

// Allows says whether a row opens rel (slash form below the project root) for the file at abs: its glob matches and the
// branch now checked out there is the row's. An unreadable store, an unknown branch and a renamed one open nothing.
func Allows(s local.Store, rel, abs string) bool {
	rows, _, err := Read(s)
	if err != nil {
		return false
	}
	here := Branch(filepath.Dir(abs))
	for _, r := range rows {
		if here != Unknown && r.Branch == here && Match(r.Glob, rel) {
			return true
		}
	}
	return false
}
