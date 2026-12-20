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
var bindings = []struct{ file, card, reader string }{
	{"assignments.yaml", "C3-2", "rows"},
	{"craft-pages.yaml", "C2-1", "pages_check"},
	{"dashboard.yaml", "C4-6", "dashboard"},
	{"empty-outcomes.yaml", "C3-1", "rows"},
	{"free-stages.yaml", "W-608LOQ", "rows"},
	{"gate-rules.yaml", "C3-3", "pages_check"},
	{"hook-points.yaml", "C4-5", "host_adapter"},
	{"knowledge-keys.yaml", "C3-6", "knowledge"},
	{"launches.yaml", "A1", "rows"},
	{"rates.yaml", "C4-6", "dashboard"},
	{"record-schema.yaml", "C3-1", "rows"},
	{"routes.yaml", "C3-2", "rows"},
	{"secret-patterns.yaml", "C4-11", "secret_rows"},
	{"stages.yaml", "C3-2", "rows"},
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

func (w *WalkResult) walkPackage(r *os.Root, root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	registered := map[string]bool{}
	for _, b := range bindings {
		registered[b.file] = true
		if !readerFile(r, b.reader) {
			w.miss("%s (%s): no production Go reader file for %q", b.file, b.card, b.reader)
		}
	}
	files, err := fs.Glob(r.FS(), "data/*.yaml")
	if err != nil {
		return err
	}
	for _, file := range files {
		if !registered[path.Base(file)] {
			w.miss("%s: no registered package reader", file)
		}
	}
	w.walkProfiles(r, abs)
	w.walkOtherTables(r, abs)
	return nil
}

func (w *WalkResult) walkOtherTables(r *os.Root, root string) {
	if _, err := secretrows.Load(root); err != nil {
		w.miss("secret-patterns.yaml (C4-11): invalid secret table")
	}
	if _, err := hostadapter.HookTable(root); err != nil {
		w.miss("hook-points.yaml (C4-5): invalid hook table")
	}
}

func (w *WalkResult) walkProfiles(r *os.Root, root string) {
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
func (w *WalkResult) loadOtherData(r *os.Root, root string) error {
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
	w.walkOtherTables(r, abs)
	if len(w.Findings) != 0 {
		return errors.New(strings.Join(w.Findings, "; "))
	}
	return nil
}
