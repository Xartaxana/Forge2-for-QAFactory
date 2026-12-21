// card: L-343JGZ (node N2)

package opened

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"factory/tools/paths"
)

// Cap is the entries the count walk visits before it stops (S20); First the matches shown.
const (
	Cap   = 10000
	First = 20
)

var digits = []rune("<n>")

// Match is the one matcher (also the hook's): glob and rel are slash paths below the project root, compared by segments;
// `**` as a whole segment is zero or more segments, `*` any run within one, `?` one rune, `<n>` one or more digits (the
// package's own rows only: Refuse bars it from her globs). Names compare by paths.Same, so a case-folding system folds.
func Match(glob, rel string) bool {
	g, n := strings.Split(glob, "/"), strings.Split(rel, "/")
	return rel != "" && solve(func(at func(i, j int) bool, i, j int) bool {
		switch {
		case i == len(g):
			return j == len(n)
		case g[i] == "**":
			return at(i+1, j) || j < len(n) && at(i, j+1)
		}
		return j < len(n) && inName([]rune(g[i]), []rune(n[j])) && at(i+1, j+1)
	})
}

func inName(p, n []rune) bool {
	return solve(func(at func(i, j int) bool, i, j int) bool {
		switch {
		case i == len(p):
			return j == len(n)
		case p[i] == '*':
			return at(i+1, j) || j < len(n) && at(i, j+1)
		case p[i] == '?':
			return j < len(n) && at(i+1, j+1)
		case slices.Equal(p[i:min(i+3, len(p))], digits):
			for k := j; k < len(n) && n[k] >= '0' && n[k] <= '9'; k++ {
				if at(i+3, k+1) {
					return true
				}
			}
			return false
		}
		return j < len(n) && paths.Same(string(p[i]), string(n[j])) && at(i+1, j+1)
	})
}

// solve runs a recursion over two positions and visits each pair once, so a glob of many wildcards stays polynomial; a pair
// seen again has already failed (a success unwinds at once).
func solve(step func(at func(i, j int) bool, i, j int) bool) bool {
	seen := map[[2]int]bool{}
	var at func(i, j int) bool
	at = func(i, j int) bool {
		if seen[[2]int{i, j}] {
			return false
		}
		seen[[2]int{i, j}] = true
		return step(at, i, j)
	}
	return at(0, 0)
}

// Refuse is the glob a person may be asked about: nothing the matcher does not read, no absolute path, no `..`, and at least
// one segment that names something. Each refusal ends in its door (F9 (a)).
func Refuse(glob string) error {
	if strings.ContainsAny(glob, "<[{\\") || slices.Contains(strings.Split(glob, "/"), "..") || strings.HasPrefix(glob, "/") || filepath.IsAbs(glob) || filepath.VolumeName(glob) != "" {
		return fmt.Errorf("the glob %q holds `<`, `[`, `{`, a backslash, `..` or an absolute path; name it with `*` and `**` below the project root", glob)
	}
	if !slices.ContainsFunc(strings.Split(glob, "/"), func(seg string) bool { return strings.TrimSpace(strings.Trim(seg, "*?")) != "" }) {
		return fmt.Errorf("the glob %q holds only wildcards; name the folder or file pattern of the tests", glob)
	}
	return nil
}

// Found is the count walk's result: the files that match, the first First of them, and whether the walk stopped at Cap.
type Found struct {
	N     int
	First []string
	More  bool
}

// Count walks root (links are entries, never followed; `.git` is skipped, its objects would spend the cap before the sources, and
// so is the work root, whose kept patches are the factory's files and not her product's)
// and stops at Cap entries. An unreadable folder is passed by; an unreadable root is the error.
func Count(root, glob string) (f Found, err error) {
	seen := 0
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		switch {
		case werr != nil && p == root:
			return werr
		case werr != nil || p == root:
			return nil
		case d.IsDir() && (paths.Same(d.Name(), ".git") || paths.IsMarker(d.Name())):
			return fs.SkipDir
		}
		if seen++; seen > Cap {
			f.More = true
			return fs.SkipAll
		}
		if rel, rerr := filepath.Rel(root, p); rerr == nil && !d.IsDir() && Match(glob, filepath.ToSlash(rel)) {
			f.N++
			if len(f.First) < First {
				f.First = append(f.First, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	return f, err
}
