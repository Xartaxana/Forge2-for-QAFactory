// card: C4-15

// Package paths resolves the free command's project independently of its executable.
package paths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const Marker = ".light-factory"

type Root struct {
	Project, Work string
}

// Find walks from the physical working directory. A link is not a trusted
// project marker and must never redirect a write to an outer project.
func Find(start string) (Root, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return Root{}, err
	}
	first, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return Root{}, err
	}
	for dir := first; ; dir = filepath.Dir(dir) {
		work := filepath.Join(dir, Marker)
		info, err := os.Lstat(work)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return Root{}, errors.New("linked work root: use an ordinary project directory")
			}
			if info.IsDir() {
				return Root{dir, work}, nil
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return Root{}, err
		}
		if dir == filepath.Dir(dir) {
			return Root{}, fmt.Errorf("no root: walked %s .. %s; run inside the project or install with factory install --project <folder>", first, dir)
		}
	}
}
