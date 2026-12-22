// card: C2-1

// Package pagescheck reads the craft page index and the gate rules; the index's checks and the How checked renderer are
// its tests.
package pagescheck

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"factory/tools/local"
)

type Action struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}
type Page struct {
	ID             string   `json:"id"`
	File           string   `json:"file"`
	Title          string   `json:"title"`
	ReadWhen       []string `json:"read_when"`
	SeededSet      *string  `json:"seeded_set"`
	Statements     []string `json:"statements"`
	CriticCriteria []string `json:"critic_criteria"`
}
type NotCarried struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}
type Index struct {
	Schema     string       `json:"schema"`
	Common     Common       `json:"common"`
	Pages      []Page       `json:"pages"`
	Actions    []Action     `json:"actions"`
	NotCarried []NotCarried `json:"not_carried"`
}

// ReadIndex reads the JSON-formatted YAML index from the factory directory.
func ReadIndex(root string) (result Index, resultErr error) {
	var index Index
	r, err := os.OpenRoot(root)
	if err != nil {
		return index, err
	}
	defer func() {
		if closeErr := r.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	found, err := local.PackageData(r, "data/craft-pages.yaml", &index)
	if err == nil && !found {
		err = fmt.Errorf("data/craft-pages.yaml: %w", fs.ErrNotExist)
	}
	if err != nil {
		return index, err
	}
	return index, nil
}

// PagePath returns the path under the factory root for a valid page filename.
func PagePath(file string) (string, bool) {
	if !strings.HasPrefix(file, "factory/craft/") || path.Clean(file) != file {
		return "", false
	}
	p := strings.TrimPrefix(file, "factory/")
	name := strings.TrimSuffix(path.Base(p), ".md")
	if path.Dir(p) != "craft" || !strings.HasSuffix(p, ".md") || name == "" {
		return "", false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return "", false
		}
	}
	if name[0] == '-' || name[len(name)-1] == '-' {
		return "", false
	}
	return p, true
}

// CommandMarks are the lines register --print gives its block and the entry line; a command text line holding one
// would let arm.py read the block's edge inside the text (entry command spec 1.5).
var CommandMarks = []string{">>> command file", "<<< command file", "(light-factory command)", "(light-factory entry)"}

// HeldMark is the first of CommandMarks that s holds, "" when none: the one mark check the index and the host
// adapter both call (re-review A finding 2: three pasted loops).
func HeldMark(s string) string {
	for _, mark := range CommandMarks {
		if strings.Contains(s, mark) {
			return mark
		}
	}
	return ""
}
