// card: A8
package grounding

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"unicode"

	"factory/tools/local"
	"factory/tools/record"
)

type packet struct {
	Base     string   `json:"base"`
	Source   string   `json:"source"`
	Complete bool     `json:"complete"`
	Hunks    []change `json:"hunks"`
	Links    []link   `json:"links"`
}

type change struct {
	Path    string  `json:"path"`
	Line    int     `json:"line"`
	Removed *string `json:"removed"`
	Added   *string `json:"added"`
}

// A path is a label, never a file to open. Only the digest leaves this
// package for the supplied edits; context and offsets are not identity.
type hunk struct {
	ID     string `json:"id"`
	FileID string `json:"file_id"`
	Path   string `json:"path"`
	Line   int    `json:"line"`
	SHA256 string `json:"sha256"`
	State  string `json:"state"`
}

func sanitized(s local.Store, values ...string) bool {
	for _, v := range values {
		// JSON decoding collapses unpaired UTF-16 escapes to U+FFFD.
		// A literal replacement character is indistinguishable after decoding.
		if strings.ContainsRune(v, unicode.ReplacementChar) || s.Check(v) != nil {
			return false
		}
	}
	return true
}

func readPacket(s local.Store, in io.Reader) (packet, error) {
	const limit = 1 << 20
	var p packet
	b, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil || len(b) > limit || local.DecodeJSON(b, &p) != nil || p.Links == nil {
		return p, errors.New("supply one lossless sanitized UTF-8 JSON object up to 1 MiB with hunks and links (use [] to list IDs)")
	}
	if !p.Complete || len(p.Hunks) == 0 || strings.TrimSpace(p.Base) == "" || strings.TrimSpace(p.Source) == "" {
		return p, errors.New("change not compared: supply base, source and a complete nonempty text change")
	}
	if !sanitized(s, p.Source, p.Base) {
		return p, errors.New("supply base and source as lossless sanitized UTF-8 without U+FFFD")
	}
	for i, l := range p.Links {
		if !sanitized(s, l.Requirement, l.OutOfScope) || !sanitized(s, l.IDs...) || !sanitized(s, l.Checks...) {
			return p, fmt.Errorf("link %d: use lossless sanitized UTF-8 without U+FFFD", i+1)
		}
	}
	return p, nil
}

func (c change) valid(s local.Store) bool {
	return fs.ValidPath(c.Path) && c.Path != "." && strings.TrimSpace(c.Path) != "" &&
		!strings.ContainsAny(c.Path, "\\:") && strings.IndexFunc(c.Path, unicode.IsControl) < 0 &&
		c.Removed != nil && c.Added != nil && *c.Removed != *c.Added && sanitized(s, c.Path, *c.Removed, *c.Added)
}

func enumerate(s local.Store, changes []change) ([]hunk, error) {
	lines := map[string]int{}
	seen := map[string]string{}
	counts := map[string]int{}
	out := make([]hunk, len(changes))
	for i, c := range changes {
		if !c.valid(s) || c.Line <= lines[c.Path] {
			return nil, fmt.Errorf("hunk %d: supply a relative path, increasing positive line and different removed and added text; use lossless sanitized UTF-8 without U+FFFD", i+1)
		}
		lines[c.Path] = c.Line
		// Store.Check excludes NUL, so moving a byte between fields
		// cannot leave the same digest, even for an insertion or deletion.
		sum := record.Digest([]byte(c.Path + "\x00" + *c.Removed + "\x00" + *c.Added))
		file := "F-" + record.Digest([]byte(c.Path))[:12]
		id := "H-" + sum[:12]
		if seen[file] != "" && seen[file] != c.Path || seen[id] != "" && seen[id] != sum {
			return nil, fmt.Errorf("hunk %d: ambiguous short ID; review the change manually", i+1)
		}
		seen[file], seen[id] = c.Path, sum
		counts[id]++
		if counts[id] > 1 {
			id = fmt.Sprintf("%s#%d", id, counts[id])
		}
		out[i] = hunk{ID: id, FileID: file, Path: c.Path, Line: c.Line, SHA256: sum}
	}
	return out, nil
}
