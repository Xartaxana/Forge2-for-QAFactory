// card: L-343JGZ (node N2)

// Package opened is the record of the places a person opened for the factory's agents to write in her product repository: one
// row per answer she chose at the ban (`allow` or `deny`), standing for its glob and its branch (or every branch); the last one decides. `free said` is its one writer.
package opened

import (
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"

	"factory/tools/local"
)

// File is the store's name under the work root; Max the bytes read of it (a larger file opens nothing: fail closed).
const (
	File = "opened.jsonl"
	Max  = 1 << 20
)

// Row is one answer at the ban: the glob and branch she was shown, the question that asked and her option (`allow` opens the
// place, `deny` closes it again).
type Row struct {
	Glob     string `json:"glob"`
	Branch   string `json:"branch"`
	Task     string `json:"task"`
	Question int    `json:"question"`
	Option   string `json:"option"`
	At       string `json:"at"`
}

// current is a row in today's words, for Add and Read alike: 1.0.0 wrote `keep_closed` for a refusal, and a row or an
// unanswered question of it still stands as one.
func current(r Row) Row {
	if r.Option == "keep_closed" {
		r.Option = "deny"
	}
	return r
}

// usable is the one judgement of a row's shape, for Add (refuse) and Read (skip): both options are rows.
func usable(r Row) bool {
	return r.Glob != "" && r.Branch != "" && (r.Option == "allow" || r.Option == "deny") && r.Question >= 1
}

// Add appends one row; a row that Read would skip is refused here.
func Add(s local.Store, r Row) error {
	r = current(r)
	if !usable(r) {
		return errors.New("opened: a row holds a glob, a branch, a question number and the option allow or deny")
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
	skipped, err = Lines(s, File, func(line []byte) bool {
		var r Row
		if json.Unmarshal(line, &r) != nil || !usable(current(r)) {
			return false
		}
		rows = append(rows, current(r))
		return true
	})
	return rows, skipped, err
}

// Lines is the one walk over a line store of the work root, at most Max bytes: take gets each line that is not blank and says
// whether it could use it, skipped counts those it could not. A missing file has no line. A BOM and CRLF are read as plain.
func Lines(s local.Store, name string, take func(line []byte) bool) (skipped int, err error) {
	data, err := s.ReadBounded(name, Max)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, nil
	} else if err != nil {
		return 0, err
	}
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\uFEFF"), "\n") {
		if line = strings.TrimSpace(line); line != "" && !take([]byte(line)) {
			skipped++
		}
	}
	return skipped, nil
}

// Allowed says whether her answers let rel change; Denied whether they close it. Of the standing rows that match it the last
// decides, so a later deny of a part closes that part of a wider allow, and a later wider allow opens it again.
func Allowed(standing []Row, rel string) bool { return decides(standing, rel) == "allow" }

// Denied: see Allowed.
func Denied(standing []Row, rel string) bool { return decides(standing, rel) == "deny" }

func decides(standing []Row, rel string) string {
	for _, r := range slices.Backward(standing) {
		if Match(r.Glob, rel) {
			return r.Option
		}
	}
	return ""
}

// Standing is what decides on branch now: per glob, the last row of that branch or of Any, both options kept, so her later
// deny closes a place opened everywhere. An unknown branch: no allow stands and every deny does that no later allow of its
// branch lifted (fail closed both ways).
func Standing(rows []Row, branch string) []Row {
	var last []Row
	for _, r := range rows {
		if branch != Unknown && r.Branch != branch && r.Branch != Any {
			continue
		}
		last = append(slices.DeleteFunc(last, func(o Row) bool {
			return o.Glob == r.Glob && (branch != Unknown || r.Branch == Any || r.Branch == o.Branch)
		}), r)
	}
	if branch == Unknown {
		last = slices.DeleteFunc(last, func(o Row) bool { return o.Option != "deny" })
	}
	return last
}
