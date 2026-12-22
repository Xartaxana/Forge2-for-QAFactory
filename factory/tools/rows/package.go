// card: C3-2, A27

package rows

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/knowledge"
	pagescheck "factory/tools/pages_check"
	secretrows "factory/tools/secret_rows"
)

// The build-time join is with the package, not with a project's files.
// The loader needs the data files, never the source tree of their readers.
var bindings = []struct{ file, card string }{
	{"assignments.yaml", "C3-2"},
	{"craft-pages.yaml", "C2-1"},
	{"dashboard.yaml", "C4-6"},
	{"empty-outcomes.yaml", "C3-1"},
	{"free-stages.yaml", "W-608LOQ"},
	{"gate-rules.yaml", "C3-3"},
	{"knowledge-keys.yaml", "C3-6"},
	{"launches.yaml", "A1"},
	{"rates.yaml", "C4-6"},
	{"record-schema.yaml", "C3-1"},
	{"routes.yaml", "C3-2"},
	{"secret-patterns.yaml", "C4-11"},
	{"stages.yaml", "C3-2"},
}

func packageFiles(r *os.Root) error {
	for _, dir := range []string{"data", "data/hosts"} {
		if info, err := r.Lstat(dir); err != nil || !info.IsDir() {
			return fmt.Errorf("%s (C3-2): expected a package directory; restore the trusted package", dir)
		}
	}
	var broken []error
	for _, b := range bindings {
		info, err := r.Lstat("data/" + b.file)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			broken = append(broken, fmt.Errorf("%s (%s): expected a regular table; restore the trusted package", b.file, b.card))
		}
	}
	return errors.Join(broken...)
}

func (w *findings) walkOtherTables(root string) {
	if _, err := secretrows.Load(root); err != nil {
		w.miss("secret-patterns.yaml (C4-11): invalid secret table")
	}
}

func (w *findings) walkProfiles(r *os.Root, root string) {
	files, err := fs.Glob(r.FS(), "data/hosts/*.yaml")
	if err != nil || len(files) == 0 {
		w.miss("data/hosts (C4-5): missing shipped host descriptions")
	}
	for _, file := range files {
		info, err := r.Lstat(file)
		id := strings.TrimSuffix(path.Base(file), ".yaml")
		if err != nil || !info.Mode().IsRegular() || hostadapter.CheckProfile(root, id) != nil {
			w.miss("%s (C4-5): invalid host description", file)
		}
	}
}

// The installed story loader checks data, never the CI-only source joins.
func (w *findings) loadOtherData(r *os.Root, root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if _, err := pagescheck.ReadGateRules(abs); err != nil {
		return err
	}
	if _, _, err := knowledge.PackageReaders(abs); err != nil {
		return fmt.Errorf("knowledge-keys.yaml (C3-6): %w", err)
	}
	if _, err := ReadSchema(abs); err != nil {
		return err
	}
	w.walkProfiles(r, abs)
	w.walkOtherTables(abs)
	if len(w.Findings) != 0 {
		return errors.New(strings.Join(w.Findings, "; "))
	}
	return nil
}
