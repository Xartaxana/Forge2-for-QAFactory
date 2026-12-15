// card: C4-14
package install

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

func node(root *os.Root, name string) (fs.FileInfo, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.IsDir() && !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: symbolic links and special files are refused", name)
	}
	return info, nil
}

func packageShape(root *os.Root) error {
	start, err := node(root, "START.md")
	if err != nil {
		return err
	}
	bin, err := node(root, "bin")
	if err != nil {
		return err
	}
	if start == nil || !start.Mode().IsRegular() || bin == nil || !bin.IsDir() {
		return errors.New("a package must contain START.md and bin/")
	}
	return nil
}

func fileDigest(root *os.Root, name string, into io.Writer) (digest string, err error) {
	f, err := root.Open(name)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s: expected a regular file", name)
	}
	h := sha256.New()
	if into == nil {
		into = h
	} else {
		into = io.MultiWriter(h, into)
	}
	if _, err := io.Copy(into, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func tree(root *os.Root, stage *os.Root) (string, error) {
	if err := packageShape(root); err != nil {
		return "", err
	}
	var rows []string
	err := fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		if name == ".git" && entry.IsDir() {
			return fs.SkipDir
		}
		row, err := treeEntry(root, stage, name)
		if row != "" {
			rows = append(rows, row)
		}
		return err
	})
	if err != nil {
		return "", err
	}
	sort.Strings(rows)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(rows, "")))), nil
}

func treeEntry(root, stage *os.Root, name string) (string, error) {
	if !utf8.ValidString(name) || strings.ContainsAny(name, "\\\r\n") {
		return "", fmt.Errorf("%q: unsupported package path", name)
	}
	info, err := node(root, name)
	if err != nil {
		return "", err
	}
	if info == nil {
		return "", fmt.Errorf("%s disappeared while reading the package", name)
	}
	if name == ".git" {
		return "", nil
	}
	if info.IsDir() {
		if stage != nil {
			return "", stage.Mkdir(name, 0755)
		}
		return "", nil
	}
	// The row carries no exec bit: Windows never reports one, so one release copy
	// would have two digests (F1 of the PR 101 review). bin/ files are made executable on copy.
	digest, err := copyDigest(root, stage, name)
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return fmt.Sprintf("%s %s\n", name, digest), nil
}

func copyDigest(root, stage *os.Root, name string) (digest string, err error) {
	if stage == nil {
		return fileDigest(root, name, nil)
	}
	mode := fs.FileMode(0644)
	if strings.HasPrefix(name, "bin/") {
		mode = 0755
	}
	out, err := stage.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	if err := out.Chmod(mode); err != nil {
		return "", err
	}
	return fileDigest(root, name, out)
}
