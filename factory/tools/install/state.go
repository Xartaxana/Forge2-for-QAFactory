// card: C4-14
package install

import (
	"encoding/json"
	"errors"
	"factory/tools/knowledge"
	"factory/tools/local"
	"factory/tools/paths"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// witness is the install receipt: the one key read, the tree the install checked.
type witness struct {
	Tree string `json:"tree"`
}

type status struct{ state, ignore string }

func (s status) print(out io.Writer, version, project string) error {
	_, err := fmt.Fprintf(out, "install: %s %s at %s/%s\nignore: %s\noperator, in this clean terminal, for %s (setup is not the chat's):\nfollow %s/%s/START.md\n",
		s.state, version, marker, current, s.ignore, project, marker, current)
	return err
}

func openWork(project string) (work *os.Root, err error) {
	root, err := os.OpenRoot(project)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	info, err := node(root, marker)
	if err != nil {
		return nil, err
	}
	if info == nil {
		if err := root.Mkdir(marker, 0755); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		info, err = node(root, marker)
	}
	if err != nil || info == nil || !info.IsDir() {
		return nil, errors.Join(err, errors.New(".light-factory must be a real project directory"))
	}
	work, err = root.OpenRoot(marker)
	if err != nil {
		return nil, err
	}
	opened, statErr := work.Stat(".")
	if statErr != nil || !os.SameFile(info, opened) {
		return nil, errors.Join(statErr, work.Close(), errors.New(".light-factory changed during installation"))
	}
	return work, nil
}

// receiptLimit bounds the receipt read: one key and a 64-digit tree fit far inside it.
const receiptLimit = 4096

func regular(root *os.Root, name string) ([]byte, error) {
	b, _, err := local.RegularFile(root, name, receiptLimit)
	if errors.Is(err, local.ErrNotRegular) {
		// node keeps its own refusal for a link or a special file.
		if _, nerr := node(root, name); nerr != nil {
			return nil, nerr
		}
		return nil, fmt.Errorf("%s must be a regular file", name)
	}
	return b, err
}

// receiptTree is the one reader of install.json: a regular file of at most receiptLimit bytes, one key `tree`, a lowercase
// 64-digit hex value. Every other state (absent, a link, oversize, empty, an unknown or doubled key, a null or wrong-typed or
// non-hex tree) is one refusal naming the install door (G4, G5 of the digest ruling).
func receiptTree(root *os.Root) (string, error) {
	b, err := regular(root, receipt)
	var w witness
	if err == nil {
		if b == nil {
			err = errors.New("absent")
		} else {
			err = local.DecodeJSON(b, &w)
		}
	}
	if err == nil && (!validDigest(w.Tree) || w.Tree != strings.ToLower(w.Tree)) {
		err = errors.New("tree is not a lowercase 64-digit hex digest")
	}
	if err != nil {
		return "", fmt.Errorf("no valid installation receipt in %s (%w); install with factory install --project <folder> --trust-sha256 <digest>", marker, err)
	}
	return w.Tree, nil
}

func writeWitness(work *os.Root, digest string) error {
	data, err := json.Marshal(witness{digest})
	if err != nil {
		return err
	}
	tmp := incoming + "/receipt"
	if err := writeExclusive(work, tmp, data); err != nil {
		return err
	}
	return work.Rename(tmp, receipt)
}

func writeExclusive(root *os.Root, name string, data []byte) (err error) {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	_, err = file.Write(data)
	return err
}

// Approved is the package identity of every store command: the tree the install checked, read from the receipt; nothing is
// hashed per command (W-691IMT item 1). The running package must stand where the install put it (G3: the place check hashes nothing).
func Approved(pkg, work string) (digest string, err error) {
	work, err = paths.Canon(work)
	if err != nil {
		return "", err
	}
	parent, err := paths.Canon(filepath.Dir(pkg))
	if err != nil {
		return "", err
	}
	same, err := samePath(filepath.Join(parent, filepath.Base(pkg)), filepath.Join(work, current))
	if err != nil {
		return "", err
	}
	if !same {
		return "", errors.New("run the installed factory copy")
	}
	root, err := os.OpenRoot(work)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return receiptTree(root)
}

// CheckWork validates project knowledge separately from package verification.
func CheckWork(work string) (err error) {
	root, err := os.OpenRoot(work)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return knowledge.CheckWork(root)
}
