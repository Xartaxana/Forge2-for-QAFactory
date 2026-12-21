// card: L-343JGZ (node N2)

package opened

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// None is a place with no repository; Unknown one whose branch cannot be read (it matches no row). Git refuses a colon in a ref
// name, so neither can be a branch; a person is shown the words of the ban_question row, never these.
const (
	None    = ":none"
	Unknown = ":unknown"
)

var commitID = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// Branch is the branch checked out at the nearest ancestor of dir holding a `.git` (F5 (a) of the hook draft): a folder gives
// its HEAD, a file (a worktree or a submodule) its `gitdir:` line and that folder's HEAD; a commit id stands for itself.
func Branch(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		g := filepath.Join(d, ".git")
		info, err := os.Lstat(g)
		switch {
		case err == nil:
			return headOf(g, info.IsDir())
		case !errors.Is(err, fs.ErrNotExist):
			return Unknown
		case d == filepath.Dir(d):
			return None
		}
	}
}

func headOf(g string, isDir bool) string {
	head := filepath.Join(g, "HEAD")
	if !isDir {
		line, ok := firstLine(g)
		p, found := strings.CutPrefix(line, "gitdir:")
		if !ok || !found {
			return Unknown
		}
		if p = filepath.FromSlash(strings.TrimSpace(p)); !filepath.IsAbs(p) {
			p = filepath.Join(filepath.Dir(g), p)
		}
		head = filepath.Join(p, "HEAD")
	}
	line, ok := firstLine(head)
	if b, found := strings.CutPrefix(line, "ref: refs/heads/"); ok && found && refName(b) {
		return b
	} else if ok && commitID.MatchString(line) {
		return line
	}
	return Unknown
}

// refName: a branch name git's ref format allows; the reftable stub .invalid and every refused form read as Unknown.
func refName(b string) bool {
	return b != "" && !strings.ContainsAny(b, ": ~^?*[\\") && !slices.ContainsFunc(strings.Split(b, "/"), func(c string) bool { return c == "" || strings.HasPrefix(c, ".") || strings.HasSuffix(c, ".lock") })
}

// firstLine is the first line of a small UTF-8 file (a git pointer is far under 4 KiB; a larger one is no pointer).
func firstLine(path string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "", false
	}
	defer func() { _ = f.Close() }() // read-only: a close error loses nothing
	b, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil || len(b) > 4096 || !utf8.Valid(b) {
		return "", false
	}
	line, _, _ := strings.Cut(strings.TrimPrefix(string(b), "\uFEFF"), "\n")
	return strings.TrimSpace(line), true
}
