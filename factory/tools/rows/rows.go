// card: C3-2, A27

// Package rows reads the free request's data tables: its stages, its briefs and the slots of a brief.
package rows

import (
	"fmt"
	"os"
	"regexp"

	"factory/tools/local"
)

func table[T any](r *os.Root, name string) ([]T, error) {
	var t struct {
		Schema string `json:"schema"`
		Rows   []T    `json:"rows"`
	}
	found, err := local.PackageData(r, "data/"+name+".yaml", &t)
	if err != nil {
		return nil, fmt.Errorf("%s.yaml (C3-2): %w", name, err)
	}
	if !found {
		return nil, fmt.Errorf("%s.yaml (C3-2): %w", name, os.ErrNotExist)
	}
	if t.Schema != name+"/1" || len(t.Rows) == 0 {
		return nil, fmt.Errorf("%s.yaml (C3-2): wrong schema or missing rows", name)
	}
	return t.Rows, nil
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
