// card: C4-15

// Package paths resolves the free command's project independently of its executable.
package paths

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

const Marker = ".light-factory"

// ReplyFile is where the leading agent writes a reply before `free said`: in the factory's folder, so it is no changed file of the project.
const ReplyFile = Marker + "/reply.md"

// AskedFile is where the leading agent writes the words of a question that has no number, for `free said --asked`: the one other
// file of the factory's folder that an installed project's ignore file names as raw words on their way in, so no new name is
// left unignored in a project installed earlier; nothing reads it between two commands.
const AskedFile = Marker + "/request.md"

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
	first, err := resolveLinks(abs)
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
	return resolveLinks(full)
}

// maxLinkRounds bounds the rounds of resolveLinks, not the links of a chain: a round is a link replaced or a respelling by
// EvalSymlinks, so how many links fit depends on how the path is written (finding 14, re-review of t-10755IMT). It is no copy of
// the system's symlink bound; a path over it is refused, which fails closed.
const maxLinkRounds = 40

// resolveLinks is the one place a path's links are resolved (Canon and Resolve both call it). Since Go 1.23 EvalSymlinks leaves a
// Windows junction or mount point in place (and fails on a path that goes on below one, measured with Go 1.26), so a path under
// one read as inside a project while a write landed outside (finding 2 of the N2 code review t-10755IMT): while an existing
// component is a link (Lstat irregular and Readlink gives a target) it is replaced by its target (a relative one joined to the
// component's parent), and only a path with no such link goes to EvalSymlinks, whose result is looked at again.
func resolveLinks(p string) (string, error) {
	for range maxLinkRounds {
		if link, target := stillLink(p); link != "" {
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(link), target)
			}
			p = filepath.Join(target, p[len(link):])
			continue
		}
		real, err := filepath.EvalSymlinks(p)
		if err != nil || real == p {
			return real, err
		}
		p = real
	}
	return "", fmt.Errorf("too many links in %s", p)
}

// stillLink is the first component of an existing path, from the root down, that is a link EvalSymlinks left in place, and its target.
func stillLink(p string) (link, target string) {
	var chain []string
	for d := p; ; d = filepath.Dir(d) {
		chain = append(chain, d)
		if d == filepath.Dir(d) {
			break
		}
	}
	for _, d := range slices.Backward(chain) {
		if info, err := os.Lstat(d); err == nil && info.Mode()&fs.ModeIrregular != 0 {
			if t, err := os.Readlink(d); err == nil {
				return d, t
			}
		}
	}
	return "", ""
}

// errDotDot is Resolve's refusal of a `..` segment.
var errDotDot = errors.New(".. segment")

// Resolve is the absolute, link-free form of a path that may not exist yet: Canon of its deepest existing ancestor plus the
// rest. A path holding a `..` segment is refused before any link is read (a link before `..` makes the lexical and the physical
// parent differ), and so is a dangling link on the way (a write would create its target, outside what was resolved).
func Resolve(path string) (string, error) {
	if slices.Contains(strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' }), "..") {
		return "", fmt.Errorf("the path %q holds a %w; name it without", path, errDotDot)
	}
	full, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	rest := ""
	for dir := full; ; dir = filepath.Dir(dir) {
		real, err := resolveLinks(dir)
		if err == nil {
			return filepath.Join(real, rest), nil
		}
		if _, lerr := os.Lstat(dir); lerr == nil || !errors.Is(err, fs.ErrNotExist) || dir == filepath.Dir(dir) {
			return "", fmt.Errorf("the path %q cannot be resolved: %w", path, err)
		}
		rest = filepath.Join(filepath.Base(dir), rest)
	}
}

// Rel is the one comparison of two paths: the slash-separated path of target
// below root ("." for the root itself) and whether it lies inside. Names
// compare without case on Windows and macOS, whose file systems fold it. An
// error from making a path absolute is returned, never read as "outside":
// the caller refuses with it (C1 of the PR 101 fix round).
func Rel(root, target string) (string, bool, error) {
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
		if !Same(r[i], t[i]) {
			return "", false, nil
		}
	}
	if len(t) == len(r) {
		return ".", true, nil
	}
	return strings.Join(t[len(r):], "/"), true, nil
}

// folds says whether this system's file names compare without case (Windows and macOS): Rel's and IsMarker's one fold.
var folds = runtime.GOOS == "windows" || runtime.GOOS == "darwin"

// IsMarker says whether one path segment names the work root, compared as Rel compares names. A trailing dot or space is
// trimmed first, as Windows drops it from a name: `.LIGHT-FACTORY` and `.light-factory.` reach the same records there
// (F4 of the N4 code review t-10477LOQ).
func IsMarker(segment string) bool { return Same(strings.TrimRight(segment, ". "), Marker) }

// Same is the one comparison of two names on this system: equal, or equal without case where the file system folds it.
func Same(a, b string) bool { return a == b || folds && strings.EqualFold(a, b) }

var lineSuffix = regexp.MustCompile(`:[0-9]+$`)

// Place is the one resolver of a place a record names (F13 of the project-knowledge spec): the ref trimmed, cut at the
// first `#` and the first `::`, a trailing `:<digits>` dropped (a file:line), then joined to root unless absolute. ok is
// false when nothing is named; inside says whether the place lies below root. A caller decides whether outside is allowed.
func Place(root, ref string) (p string, inside, ok bool) {
	ref, _, _ = strings.Cut(strings.TrimSpace(ref), "#")
	ref, _, _ = strings.Cut(ref, "::")
	ref = strings.TrimSpace(lineSuffix.ReplaceAllString(strings.TrimSpace(ref), ""))
	if ref == "" {
		return "", false, false
	}
	p = filepath.FromSlash(ref)
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	_, in, err := Rel(root, p)
	return p, in && err == nil, true
}

// WorkRel is the one printed name of a file under the work root: name (slash
// form, relative to work) as Rel names it below project. A work root outside
// the project fails closed, never an empty or absolute name (F-b, C1; R2 of
// the t-10388LOQ re-review lifted it from collect so record shares it).
func WorkRel(project, work, name string) (string, error) {
	file, inside, err := Rel(project, filepath.Join(work, filepath.FromSlash(name)))
	if err != nil {
		return "", err
	}
	if !inside {
		// Unreachable through openStore, whose Work is Find's Project/.light-factory.
		return "", errors.New("the work root lies outside the project; reinstall with factory install")
	}
	return file, nil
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
