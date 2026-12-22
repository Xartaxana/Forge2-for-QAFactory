// card: C4-14
package install

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"factory/tools/knowledge"
)

func checkStories(work *os.Root) error {
	info, err := node(work, "stories")
	if info == nil || err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("stories must be a real directory")
	}
	entries, err := fs.ReadDir(work.FS(), "stories")
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("replacement held: existing stories need the verified header and answer reader; to install now, move %s/stories aside, install, then move it back", marker)
	}
	return nil
}

func prepare(work *os.Root, repair bool) error {
	info, err := node(work, incoming)
	if err != nil || info == nil {
		return err
	}
	if !repair || !info.IsDir() {
		return fmt.Errorf("%s exists; after confirming no installer is active, rerun with --after-cut", incoming)
	}
	entries, err := fs.ReadDir(work.FS(), incoming)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() != "package" && entry.Name() != "old" && entry.Name() != "receipt" {
			return errors.New("incoming directory contains unrelated files; move it aside manually")
		}
	}
	return work.RemoveAll(incoming)
}

func stageCopy(work, source *os.Root, digest string) (err error) {
	if err := work.Mkdir(staged, 0755); err != nil {
		return err
	}
	stage, err := work.OpenRoot(staged)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, stage.Close()) }()
	copied, err := tree(source, stage)
	if err != nil {
		return err
	}
	got, err := tree(stage, nil)
	if err != nil {
		return err
	}
	if copied != digest || got != digest {
		return errors.New("package changed during copy; retry from the approved release")
	}
	return nil
}

// swap puts the staged copy in place; the old one waits in the lock folder and leaves with it at success (GQ1: nothing reads a kept copy).
func swap(work *os.Root, had bool) (keepIncoming bool, err error) {
	if !had {
		return false, work.Rename(staged, current)
	}
	// The receipt is already gone (G1): where the old copy still stands, the refusal names the rerun (AR-9).
	const rerun = "the old receipt is removed; rerun the install: %w"
	if err := work.Rename(current, oldCopy); err != nil {
		return false, fmt.Errorf(rerun, err)
	}
	if err := work.Rename(staged, current); err != nil {
		if undo := work.Rename(oldCopy, current); undo != nil {
			// G6: both doors, the move by hand or the reinstall, which deletes the old copy.
			return true, fmt.Errorf("swap and recovery failed; move %s/%s back to %s/%s by hand, or reinstall from your release copy with --after-cut (this deletes it): %w",
				marker, oldCopy, marker, current, errors.Join(err, undo))
		}
		return false, fmt.Errorf(rerun, err)
	}
	return false, nil
}

func install(work, source *os.Root, digest string, o options, project string) (status, error) {
	if err := knowledge.CheckWork(work); err != nil {
		return status{}, err
	}
	if err := prepare(work, o.repair); err != nil {
		return status{}, err
	}
	return lockedInstall(work, source, digest, project)
}

// holdStories is G2: stories are held whenever the receipt does not name this digest (no valid receipt included), whatever stands
// in the folder; a rerun of the installed release with its receipt in place is never held.
func holdStories(work *os.Root, digest string) error {
	if tree, err := receiptTree(work); err == nil && tree == digest {
		return nil
	}
	return checkStories(work)
}

func lockedInstall(work, source *os.Root, digest, project string) (result status, err error) {
	if err := work.Mkdir(incoming, 0700); err != nil {
		return status{}, fmt.Errorf("acquire installation lock: %w", err)
	}
	keepIncoming := false
	defer func() {
		if !keepIncoming {
			err = errors.Join(err, work.RemoveAll(incoming))
		}
	}()
	info, err := node(work, current)
	if err != nil {
		return status{}, err
	}
	if info != nil && !info.IsDir() {
		return status{}, fmt.Errorf("%s is not a package directory; move it aside", current)
	}
	had := info != nil
	if err := holdStories(work, digest); err != nil {
		return status{}, err
	}
	if err := stageCopy(work, source, digest); err != nil {
		return status{}, err
	}
	// G1: from here a cut or a failure leaves no receipt, so the store refuses with the install door instead of running the new copy
	// under the old identity.
	if err := work.Remove(receipt); err != nil && !errors.Is(err, os.ErrNotExist) {
		return status{}, fmt.Errorf("remove the old receipt: %w", err)
	}
	keepIncoming, err = swap(work, had)
	if err != nil {
		return status{}, fmt.Errorf("install swap: %w", err)
	}
	if err := writeWitness(work, digest); err != nil {
		return status{}, fmt.Errorf("receipt not written (the new copy stands; rerun the install): %w", err)
	}
	result.state = "new"
	if had {
		result.state = "replaced"
	}
	result.ignore, err = ignoreFile(work, project, !had)
	return result, err
}

func ignoreFile(work *os.Root, project string, first bool) (string, error) {
	const name = ".gitignore"
	info, err := work.Lstat(name)
	if err == nil && info != nil {
		return "kept", nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if !first || !hasGit(project) {
		return "absent", nil
	}
	return createIgnore(work, name)
}

func hasGit(project string) bool {
	for dir := project; ; dir = filepath.Dir(dir) {
		info, err := os.Lstat(filepath.Join(dir, ".git"))
		if err == nil {
			return info.IsDir() || info.Mode().IsRegular()
		}
		if filepath.Dir(dir) == dir {
			return false
		}
	}
}

func createIgnore(work *os.Root, name string) (state string, err error) {
	f, err := work.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		return "kept", nil
	}
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	_, err = f.WriteString("/factory/\n/factory.*/\n/install.json*\n")
	return "created", err
}
