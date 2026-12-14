// card: C3-1, C4-15
// Package local confines the free-request writers to the chosen work directory.
package local

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

type Store struct {
	// Optional checked story reader for the open ticket list. The record
	// loader uses the journal's spelling resolver and cannot be imported by it.
	TicketDetails                                    func(Store, string) (goal, route string, err error)
	ApprovedDigest                                   string
	WorkInfo                                         os.FileInfo
	Package, Project, Work, Version, Session, Prefix string
	Redact                                           func(string) string
	Wait                                             time.Duration
}

var ErrBusy = errors.New("record busy: retry the operation")

// ErrReadLimit means a confined file exceeded the caller's read bound.
var ErrReadLimit = errors.New("work file exceeds read limit")

func (s Store) Check(value string) error {
	if !utf8.ValidString(value) || strings.ContainsRune(value, 0) {
		return errors.New("expected UTF-8 text without NUL")
	}
	if s.Redact != nil && s.Redact(value) != value {
		return errors.New("secret detected: mask the value before recording it")
	}
	return nil
}

// Validate each component without following links into another store or the package.
func validate(r *os.Root, name string) error {
	if !fs.ValidPath(name) || !filepath.IsLocal(name) || name == "." || strings.ContainsAny(name, "\\:") {
		return errors.New("expected a relative work file")
	}
	parts := strings.Split(name, "/")
	if strings.EqualFold(parts[0], "factory") || strings.HasPrefix(strings.ToLower(parts[0]), "factory.") {
		return errors.New("the installed package is read-only")
	}
	return ordinaryPath(r, parts)
}

func ordinaryPath(r *os.Root, parts []string) error {
	for i, part := range parts {
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return errors.New("ambiguous work path")
		}
		info, err := r.Lstat(filepath.FromSlash(strings.Join(parts[:i+1], "/")))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if i < len(parts)-1 && !info.IsDir() || i == len(parts)-1 && !info.Mode().IsRegular() {
			return errors.New("work path requires ordinary directories and a regular file")
		}
	}
	return nil
}

func (s Store) access(name string, write bool, fn func(*os.Root, string) error) (err error) {
	info, err := os.Lstat(s.Work)
	if err != nil {
		return err
	}
	if !info.IsDir() || s.WorkInfo != nil && !os.SameFile(info, s.WorkInfo) {
		return errors.New("work root is not an ordinary directory")
	}
	r, err := os.OpenRoot(s.Work)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	opened, err := r.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		return errors.New("work root changed while opening")
	}
	if err = validate(r, name); err != nil {
		return err
	}
	if write {
		if err = r.MkdirAll(filepath.FromSlash(path.Dir(name)), 0700); err != nil {
			return err
		}
	}
	return fn(r, filepath.FromSlash(name))
}

func (s Store) Read(name string) ([]byte, error) {
	var data []byte
	err := s.access(name, false, func(r *os.Root, p string) error {
		var err error
		data, err = r.ReadFile(p)
		return err
	})
	return data, err
}

// ReadBounded uses the same confined read door and never returns a truncated
// record. It reads at most limit+1 bytes from the file.
func (s Store) ReadBounded(name string, limit int64) (data []byte, err error) {
	if limit < 1 || limit == 1<<63-1 {
		return nil, errors.New("invalid work file read limit")
	}
	err = s.access(name, false, func(r *os.Root, p string) (closeErr error) {
		f, err := r.Open(p)
		if err != nil {
			return err
		}
		defer func() { closeErr = errors.Join(closeErr, f.Close()) }()
		data, err = io.ReadAll(io.LimitReader(f, limit+1))
		if err == nil && int64(len(data)) > limit {
			return ErrReadLimit
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return data, nil
}

func fresh(r *os.Root, p string, data []byte) error {
	f, err := r.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	if err = errors.Join(writeErr, f.Close()); err != nil {
		return errors.Join(err, r.Remove(p))
	}
	return nil
}

func (s Store) Create(name string, data []byte) error {
	return s.access(name, true, func(r *os.Root, p string) error { return fresh(r, p, data) })
}

func (s Store) Write(name string, data []byte) error {
	return s.access(name, true, func(r *os.Root, p string) error {
		tmp := p + "." + rand.Text() + ".tmp"
		if err := fresh(r, tmp, data); err != nil {
			return err
		}
		if err := r.Rename(tmp, p); err != nil {
			return errors.Join(err, r.Remove(tmp))
		}
		return nil
	})
}

// Caller holds the record lock. Replacing the complete log preserves the old
// bytes on failure and avoids writing through an existing hard link.
func (s Store) Append(name string, data []byte) error {
	prior, err := s.Read(name)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if len(prior) > 0 && prior[len(prior)-1] != '\n' {
		prior = append(prior, '\n')
	}
	return s.Write(name, append(prior, data...))
}

func (s Store) Locked(name string, change func() error) error {
	wait := s.Wait
	if wait == 0 {
		wait = 10 * time.Second
	}
	until := time.Now().Add(wait)
	return s.access(name+".lock", true, func(r *os.Root, p string) (err error) {
		owner := fmt.Appendf(nil, "%d %s\n", os.Getpid(), time.Now().UTC().Format(time.RFC3339Nano))
		for {
			err = fresh(r, p, owner)
			if !errors.Is(err, fs.ErrExist) {
				break
			}
			if time.Now().After(until) {
				return ErrBusy
			}
			time.Sleep(200 * time.Millisecond)
		}
		if err != nil {
			return err
		}
		defer func() { err = errors.Join(err, releaseLock(r, p)) }()
		return change()
	})
}

// Unpublish the shared name before deletion. On Windows a deleted name
// can remain unavailable to exclusive creates while other handles close.
// Only remove this owner's retired file, never a successor's live lock.
func releaseLock(r *os.Root, name string) error {
	retired := name + "." + rand.Text() + ".retired"
	if err := r.Rename(name, retired); err != nil {
		return err
	}
	return r.Remove(retired)
}
