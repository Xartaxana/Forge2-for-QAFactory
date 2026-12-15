// card: C4-15

// Package paths resolves the free command's project independently of its executable.
package paths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
		found, err := markerAt(dir)
		if err != nil {
			return Root{}, err
		}
		if found {
			return Root{dir, filepath.Join(dir, Marker)}, nil
		}
		if dir == filepath.Dir(dir) {
			return Root{}, fmt.Errorf("no root: walked %s .. %s; run inside the project or install with factory install --project <folder>", first, dir)
		}
	}
}

func markerAt(dir string) (bool, error) {
	work := filepath.Join(dir, Marker)
	info, err := os.Lstat(work)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return false, errors.New("linked work root: use an ordinary project directory")
	}
	if info.IsDir() {
		return true, nil
	}
	// A Windows junction reports neither link nor directory (F10 of the
	// PR 101 review); skipping it would re-root to an outer project.
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is neither a directory nor a regular file: use an ordinary project directory, or move it aside", work)
	}
	return false, nil
}

// Canon is the one absolute, link-free form of an existing path.
func Canon(path string) (string, error) {
	full, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(full)
}

// Rel is the one comparison of two paths: the slash-separated path of target
// below root ("." for the root itself) and whether it lies inside. Names
// compare without case on Windows and macOS, whose file systems fold it. An
// error from making a path absolute is returned, never read as "outside":
// the caller refuses with it (C1 of the PR 101 fix round).
func Rel(root, target string) (string, bool, error) {
	return rel(root, target, runtime.GOOS == "windows" || runtime.GOOS == "darwin")
}

func rel(root, target string, fold bool) (string, bool, error) {
	r, err := segments(root)
	if err != nil {
		return "", false, err
	}
	t, err := segments(target)
	if err != nil {
		return "", false, err
	}
	if len(t) < len(r) {
		return "", false, nil
	}
	for i := range r {
		if r[i] != t[i] && !(fold && strings.EqualFold(r[i], t[i])) {
			return "", false, nil
		}
	}
	if len(t) == len(r) {
		return ".", true, nil
	}
	return strings.Join(t[len(r):], "/"), true, nil
}

func segments(path string) ([]string, error) {
	full, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	// A volume root ends in a separator, and its empty last segment would
	// never match a child's first (C1).
	return strings.Split(strings.TrimSuffix(filepath.ToSlash(full), "/"), "/"), nil
}
