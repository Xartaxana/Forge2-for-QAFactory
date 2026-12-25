// card: C3-3, A21

package local

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// PackageData is the one reader of a package data file (g2-F7: four copies
// of this read existed). Absent is (false, nil) and the caller owning a
// required file turns it into its own missing-file error; a link, a
// directory or bad JSON is an error. A read failure is the *fs.PathError as
// is: it already names the file (rereview5 F2b).
func PackageData(r *os.Root, name string, into any) (found bool, err error) {
	data, found, err := RegularFile(r, name, 0)
	if !found || err != nil {
		return false, err
	}
	if err := DecodeJSON(data, into); err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return true, nil
}

// ReadText is the one reader of a text file given by the person or the agent: the path as given, at most limit bytes, returned
// as they are but for a byte order mark, which PowerShell 5.1 writes and no caller wants. A shell redirection is not one way in every shell, so their words come from a file (outside review of 1.0.0).
// Each refusal is one line; noun is "request", "reply" or "words", shorten the advice over the limit.
func ReadText(path string, limit int64, noun, shorten string) (string, error) {
	b, err := readGiven(path, limit)
	text := strings.TrimPrefix(string(b), string(rune(0xFEFF)))
	switch {
	case err != nil:
		return "", fmt.Errorf("the %s file %s cannot be read: %s", noun, path, Cause(err))
	case int64(len(b)) > limit:
		return "", fmt.Errorf("the %s file is over %d bytes; %s", noun, limit, shorten)
	case strings.TrimSpace(text) == "":
		return "", fmt.Errorf("the %s file is empty; write the %s in it", noun, noun)
	}
	return text, nil
}

// readGiven reads at most limit + 1 bytes of the file at path, so the caller tells a longer one.
func readGiven(path string, limit int64) (b []byte, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	return io.ReadAll(io.LimitReader(f, limit+1))
}

// ErrNotRegular is what RegularFile wraps for a link, a directory or a special
// file, so a caller keeps its own refusal text and tells the class by errors.Is.
var ErrNotRegular = errors.New("expected a regular file")

// RegularFile is the one confined regular-file read (L-461PGG: four callers
// repeated Lstat, absent, regular and ReadFile). Absent is (nil, false, nil).
// limit != 0 reads at most limit bytes and returns ErrReadLimit for a larger
// file, a negative limit refusing like ReadBounded; 0 alone reads whole (a hash or another decoder needs the bytes: t-10321PGG N2).
func RegularFile(r *os.Root, name string, limit int64) (data []byte, found bool, err error) {
	info, err := r.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() {
		return nil, false, fmt.Errorf("%s: %w", name, ErrNotRegular)
	}
	if limit != 0 {
		data, err = readLimited(r, name, limit)
	} else {
		data, err = r.ReadFile(name)
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}
