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
	"time"
)

type witness struct {
	Source   string   `json:"source"`
	Tree     string   `json:"tree"`
	At       string   `json:"at"`
	Previous string   `json:"previous"`
	Answers  []string `json:"answers"`
}

type status struct {
	state, earlier, ignore string
	receiptError           error
}

func (s status) print(out io.Writer, version, project string) error {
	fmtText := fmt.Sprintf("install: %s %s at %s/%s\n", s.state, version, marker, current)
	if s.state == "replaced" {
		fmtText += fmt.Sprintf("previous: %s kept at %s/%s\n", s.earlier, marker, previous)
	} else if s.state == "new" && s.earlier == "none" {
		fmtText += "previous: none\n"
	}
	if s.receiptError != nil {
		fmtText += fmt.Sprintf("receipt: not written: %v\n", s.receiptError)
	}
	_, err := fmt.Fprintf(out, "%signore: %s\noperator, in this clean terminal, for %s (setup is not the chat's):\nfollow %s/%s/START.md\n",
		fmtText, s.ignore, project, marker, current)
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

func regular(root *os.Root, name string) ([]byte, error) {
	b, _, err := local.RegularFile(root, name, 0)
	if errors.Is(err, local.ErrNotRegular) {
		// node keeps its own refusal for a link or a special file.
		if _, nerr := node(root, name); nerr != nil {
			return nil, nerr
		}
		return nil, fmt.Errorf("%s must be a regular file", name)
	}
	return b, err
}

func digestAt(root *os.Root, name string) (digest string, err error) {
	info, err := node(root, name)
	if info == nil || err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a package directory; move it aside", name)
	}
	copyRoot, err := root.OpenRoot(name)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, copyRoot.Close()) }()
	digest, err = tree(copyRoot, nil)
	if err != nil {
		// A cut inside RemoveAll(previous) leaves a partial copy (F3 of the PR 101 review).
		return "", fmt.Errorf("%s is not a complete package; move %s/%s aside and rerun the approved install: %w", name, marker, name, err)
	}
	return digest, nil
}

func readWitness(root *os.Root) (w witness, err error) {
	b, err := regular(root, receipt)
	if err != nil || b == nil {
		return w, err
	}
	err = local.DecodeJSON(b, &w)
	return w, err
}

func writeWitness(work *os.Root, version, digest, prior string) error {
	data, err := json.Marshal(witness{version, digest, time.Now().UTC().Format(time.RFC3339Nano), prior, []string{}})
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

// Verify checks the installed tree against an independently approved digest
// and its installation receipt without reading project knowledge.
func Verify(pkg, work, approved string) (err error) {
	if !validDigest(approved) {
		return errors.New("an independently approved package SHA-256 digest is required")
	}
	work, err = paths.Canon(work)
	if err != nil {
		return err
	}
	parent, err := paths.Canon(filepath.Dir(pkg))
	if err != nil {
		return err
	}
	same, err := samePath(filepath.Join(parent, filepath.Base(pkg)), filepath.Join(work, current))
	if err != nil {
		return err
	}
	if !same {
		return errors.New("run the installed factory copy")
	}
	root, err := os.OpenRoot(work)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	return verify(root, approved)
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

func verify(root *os.Root, approved string) error {
	lock, err := node(root, incoming)
	if err != nil || lock != nil {
		return errors.Join(err, errors.New("installation incomplete; rerun the approved install after it stops"))
	}
	digest, err := digestAt(root, current)
	if err != nil {
		return err
	}
	if !strings.EqualFold(digest, approved) {
		return errors.New("installed package digest differs from the independently approved digest")
	}
	w, err := readWitness(root)
	if err != nil || w.Tree != digest || w.Source == "" || w.At == "" {
		return errors.Join(err, errors.New("the installed package does not match an installation receipt; rerun the approved install"))
	}
	return nil
}
