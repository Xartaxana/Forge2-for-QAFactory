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
	if err := read(r, name, &t); err != nil {
		return nil, err
	}
	if err := whole(name, t.Schema, len(t.Rows)); err != nil {
		return nil, err
	}
	return t.Rows, nil
}

// read decodes data/<name>.yaml whole into into; a key into does not hold is refused.
func read(r *os.Root, name string, into any) error {
	found, err := local.PackageData(r, "data/"+name+".yaml", into)
	if err != nil {
		return fmt.Errorf("%s.yaml (C3-2): %w", name, err)
	}
	if !found {
		return fmt.Errorf("%s.yaml (C3-2): %w", name, os.ErrNotExist)
	}
	return nil
}

// whole refuses a table of another schema or with no rows.
func whole(name, schema string, rows int) error {
	if schema != name+"/1" || rows == 0 {
		return fmt.Errorf("%s.yaml (C3-2): wrong schema or missing rows", name)
	}
	return nil
}

var identifier = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
