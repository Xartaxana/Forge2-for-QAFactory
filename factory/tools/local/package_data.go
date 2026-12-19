// card: C3-3, A21

package local

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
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

// ErrNotRegular is what RegularFile wraps for a link, a directory or a special
// file, so a caller keeps its own refusal text and tells the class by errors.Is.
var ErrNotRegular = errors.New("expected a regular file")

// RegularFile is the one confined regular-file read (L-461PGG: four callers
// repeated Lstat, absent, regular and ReadFile). Absent is (nil, false, nil).
// limit > 0 reads at most limit bytes and returns ErrReadLimit for a larger
// file; 0 reads whole (a hash or another decoder needs the bytes: t-10321PGG N2).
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
	if limit > 0 {
		data, err = readLimited(r, name, limit)
	} else {
		data, err = r.ReadFile(name)
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func readLimited(r *os.Root, name string, limit int64) (data []byte, err error) {
	f, err := r.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	data, err = io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) > limit {
		return nil, ErrReadLimit
	}
	return data, err
}
