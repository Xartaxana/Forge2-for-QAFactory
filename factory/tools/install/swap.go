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

type installed struct {
	currentHash, previousHash string
	witness                   witness
}

func inspect(work *os.Root) (installed, error) {
	var state installed
	var err error
	if state.currentHash, err = digestAt(work, current); err != nil {
		return state, err
	}
	if state.previousHash, err = digestAt(work, previous); err != nil {
		return state, err
	}
	state.witness, err = readWitness(work)
	return state, err
}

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
		if entry.Name() != "package" && entry.Name() != "receipt" {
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

func swap(work *os.Root, prior installed) (keepIncoming bool, err error) {
	if prior.currentHash == "" {
		return false, work.Rename(staged, current)
	}
	if prior.previousHash != "" {
		if err := work.RemoveAll(previous); err != nil {
			return false, err
		}
	}
	if err := work.Rename(current, previous); err != nil {
		return false, err
	}
	if err := work.Rename(staged, current); err != nil {
		undo := work.Rename(previous, current)
		if undo != nil {
			return true, fmt.Errorf("swap and recovery failed; %s and %s retained: %w", previous, incoming, errors.Join(err, undo))
		}
		return false, err
	}
	return false, nil
}

func install(work, source *os.Root, version, digest string, o options, project string, here bool) (status, error) {
	if err := knowledge.CheckWork(work); err != nil {
		return status{}, err
	}
	if err := prepare(work, o.repair); err != nil {
		return status{}, err
	}
	prior, err := inspect(work)
	if err != nil {
		return status{}, err
	}
	if prior.currentHash == digest && !o.repair {
		return unchanged(work, prior, here)
	}
	if here && prior.currentHash != digest {
		return status{}, errors.New("the running installed package changed; use an approved release copy")
	}
	return lockedInstall(work, source, version, digest, project, here, o.repair)
}

func unchanged(work *os.Root, prior installed, here bool) (status, error) {
	if prior.witness.Tree != prior.currentHash || prior.witness.Source == "" || prior.witness.At == "" {
		return status{}, errors.New("installation receipt does not match; retry approved install with --after-cut")
	}
	name := "unchanged"
	if here {
		name = "installed-here"
	}
	ignore, err := ignoreFile(work, "", false)
	return status{state: name, ignore: ignore}, err
}

func lockedInstall(work, source *os.Root, version, digest, project string, here, repair bool) (result status, err error) {
	if err := work.Mkdir(incoming, 0700); err != nil {
		return status{}, fmt.Errorf("acquire installation lock: %w", err)
	}
	keepIncoming := false
	defer func() {
		if !keepIncoming {
			err = errors.Join(err, work.RemoveAll(incoming))
		}
	}()
	prior, err := inspect(work)
	if err != nil {
		return status{}, err
	}
	if prior.currentHash == digest {
		return repairReceipt(work, prior, version, digest, here, repair)
	}
	if here {
		return status{}, errors.New("the installed package changed; rerun the approved release copy")
	}
	if prior.currentHash != "" {
		if err := checkStories(work); err != nil {
			return status{}, err
		}
	}
	if err := stageCopy(work, source, digest); err != nil {
		return status{}, err
	}
	keepIncoming, err = swap(work, prior)
	if err != nil {
		return status{}, fmt.Errorf("install swap: %w", err)
	}
	return recordInstall(work, prior, version, digest, project)
}

func repairReceipt(work *os.Root, prior installed, version, digest string, here, repair bool) (status, error) {
	result, err := unchanged(work, prior, here)
	if err == nil || !repair {
		return result, err
	}
	earlier := prior.witness.Previous
	if earlier == "" {
		earlier = "unknown"
	}
	if err := writeWitness(work, version, digest, earlier); err != nil {
		return status{}, fmt.Errorf("restore receipt: %w", err)
	}
	prior.witness, err = readWitness(work)
	if err != nil {
		return status{}, err
	}
	return unchanged(work, prior, here)
}

func recordInstall(work *os.Root, prior installed, version, digest, project string) (status, error) {
	result := status{state: "new", earlier: "none"}
	first := prior.currentHash == "" && prior.previousHash == "" && prior.witness.Tree == ""
	if !first {
		result.earlier = "unknown"
	}
	if prior.currentHash != "" {
		result.state = "replaced"
		if prior.currentHash == prior.witness.Tree && prior.witness.Source != "" {
			result.earlier = prior.witness.Source
		}
	}
	result.receiptError = writeWitness(work, version, digest, result.earlier)
	var err error
	result.ignore, err = ignoreFile(work, project, first)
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
