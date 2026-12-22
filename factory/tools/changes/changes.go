// card: L-343JGZ (node N3)

// Package changes asks the project's git which files changed since a request began (D-87IMT, W-689IMT): the one place that runs git.
package changes

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"factory/tools/paths"
)

// Limit is one git call's time; a var so a test shortens it. maxOut bounds what is read of one call's output.
var Limit = time.Minute

const maxOut = 8 << 20

// Base is the repository when the request began: the commit and the content hash of each file already changed then (her work
// in progress). None says why no baseline could be taken (no git, a repository too large to record).
type Base struct {
	Commit string `json:"commit"`
	Dirty  []Dirt `json:"dirty"`
	None   string `json:"none"`
}

// Dirt is one changed file at the start; Path is relative to the repository's top.
type Dirt struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
}

// Change is a file changed since the baseline: Path relative to the top (git's own, the key), Rel below the project ("" outside it).
type Change struct{ Path, Hash, Rel string }

var commitID = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// Valid is the one judgement of a baseline read from its file: a reason, or a commit and a present dirty list (a null or absent
// list is a torn file, never a clean start); the commit goes on a git command line, so it is a hash and nothing else.
func (b Base) Valid() bool { return b.None != "" || b.Dirty != nil && commitID.MatchString(b.Commit) }

// capped keeps the first max bytes written and notes that more came.
type capped struct {
	b    []byte
	max  int
	over bool
}

func (c *capped) Write(p []byte) (int, error) {
	n := min(len(p), c.max-len(c.b))
	c.b, c.over = append(c.b, p[:n]...), c.over || n < len(p)
	return len(p), nil
}

// git runs one git call in dir. Every inherited GIT_ key is dropped (a hook's GIT_DIR, a GIT_LITERAL_PATHSPECS would read another
// repository or no path at all) and the two it needs are set; the fsmonitor is off (a repository config could name a command).
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-c", "core.fsmonitor=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(strings.ToUpper(e), "GIT_") }), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	out, errs := &capped{max: maxOut}, &capped{max: 512}
	cmd.Stdout, cmd.Stderr, cmd.WaitDelay = out, errs, time.Second
	if err := cmd.Start(); err != nil {
		return "", err
	}
	var late atomic.Bool
	timer := time.AfterFunc(Limit, func() {
		if late.Store(true); cmd.Process.Kill() != nil { // already gone: it was not late
			late.Store(false)
		}
	})
	err := cmd.Wait()
	timer.Stop()
	switch first, _, _ := strings.Cut(strings.TrimSpace(string(errs.b)), "\n"); {
	case late.Load():
		return "", errors.New("git did not answer in " + Limit.String())
	case out.over:
		return "", errors.New("git's answer is over its cap of 8 MiB")
	case err != nil:
		return "", errors.New("git: " + first)
	}
	return string(out.b), nil
}

// hash is a file's content hash, streamed; a missing file is "absent", a link is its target text (never followed), and anything
// that is not a regular file or cannot be read is "" (unknown: shown, never passed).
func hash(p string) string {
	fi, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "absent"
	case err != nil:
		return ""
	case fi.Mode()&fs.ModeSymlink != 0:
		target, err := os.Readlink(p)
		if err != nil {
			return ""
		}
		return "link:" + target
	case !fi.Mode().IsRegular():
		return ""
	}
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	if cerr := f.Close(); err != nil || cerr != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// list is the one candidate list of Take and Since: the repository's top, the commit (base, else HEAD, else the empty tree) and the
// paths now differing from it (tracked ones by diff: changed, added, deleted, a commit made since; untracked ones not ignored).
// Every call after the first runs at the top, so no path is relative to a subfolder.
func list(project, base string) (top, commit string, out []string, err error) {
	up, err := git(project, "rev-parse", "--show-cdup")
	if err != nil {
		return "", "", nil, err
	}
	top = filepath.Join(project, strings.TrimSpace(up))
	if commit = base; commit == "" {
		if commit, err = git(top, "rev-parse", "--verify", "-q", "HEAD"); err != nil {
			commit, err = git(top, "hash-object", "-t", "tree", "--stdin") // no commit yet: git's empty tree
		}
		commit = strings.TrimSpace(commit)
	}
	diff, derr := git(top, "diff", "--name-only", "--no-renames", "--no-relative", "--no-ext-diff", "--no-color", "-z", commit)
	untracked, uerr := git(top, "ls-files", "-o", "--exclude-standard", "-z")
	for _, p := range strings.Split(diff+untracked, "\x00") {
		if p != "" {
			out = append(out, p)
		}
	}
	return top, commit, out, errors.Join(err, derr, uerr)
}

// Take is the baseline of project; a failure is its None, never an error (the request starts anyway, said once).
func Take(project string) Base {
	top, commit, now, err := list(project, "")
	if err != nil {
		return Base{None: err.Error()}
	}
	b := Base{Commit: commit, Dirty: []Dirt{}}
	for _, p := range now {
		b.Dirty = append(b.Dirty, Dirt{p, hash(filepath.Join(top, filepath.FromSlash(p)))})
	}
	return b
}

// Since is the files that differ now from the baseline's commit, and every file of hers that was dirty then (so one that was
// reverted is seen); a dirty file still at its own non-empty hash is hers, untouched, and is left out.
func Since(project string, b Base) (out []Change, err error) {
	top, _, now, err := list(project, b.Commit)
	if err != nil {
		return nil, err
	}
	was := map[string]string{}
	for _, d := range b.Dirty {
		was[d.Path] = d.Hash
		now = append(now, d.Path)
	}
	slices.Sort(now)
	for _, p := range slices.Compact(now) {
		abs := filepath.Join(top, filepath.FromSlash(p))
		c := Change{Path: p, Hash: hash(abs)}
		if w, ok := was[p]; ok && w != "" && w == c.Hash {
			continue
		}
		if rel, in, rerr := paths.Rel(project, abs); in && rerr == nil {
			c.Rel = rel
		}
		out = append(out, c)
	}
	return out, nil
}
