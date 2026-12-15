// card: C3-3, A21

package local

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// PackageData is the one reader of a package data file (g2-F7: four copies
// of this read existed). Absent is (false, nil) and the caller owning a
// required file turns it into its own missing-file error; a link, a
// directory or bad JSON is an error. A read failure wraps the *fs.PathError.
func PackageData(r *os.Root, name string, into any) (found bool, err error) {
	info, err := r.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s: expected a regular file", name)
	}
	data, err := r.ReadFile(name)
	if err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	if err := DecodeJSON(data, into); err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return true, nil
}
