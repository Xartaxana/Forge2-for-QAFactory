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

	"factory/tools/dashboard"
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
	{"empty-outcomes.yaml", "C3-1", "record"},
	{"gate-rules.yaml", "C3-3", "pages_check"},
	{"hook-points.yaml", "C4-5", "host_adapter"},
	{"knowledge-keys.yaml", "C3-6", "knowledge"},
	{"launches.yaml", "A1", "rows"},
	{"rates.yaml", "C4-6", "dashboard"},
	{"record-schema.yaml", "C3-1", "record"},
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

func (w *WalkResult) walkPackage(r *os.Root, root string, deferred map[string]string) error {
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
	w.walkKnowledge(r, abs, deferred)
	w.walkProfiles(r, abs)
	w.walkOtherTables(r, abs)
	return nil
}

func (w *WalkResult) walkOtherTables(r *os.Root, root string) {
	if rates, err := dashboard.LoadRates(root); err != nil || len(rates) == 0 {
		w.miss("rates.yaml (C4-6): invalid or empty rate table")
	}
	if _, err := secretrows.Load(root); err != nil {
		w.miss("secret-patterns.yaml (C4-11): invalid secret table")
	}
	hooks, err := r.ReadFile("data/hook-points.yaml")
	if err != nil || hostadapter.CheckHookTable(hooks) != nil {
		w.miss("hook-points.yaml (C4-5): invalid hook table")
	}
	// The record writer owns the semantics of each section/kind pair.
	defs, err := table[EmptyOutcome](r, "empty-outcomes")
	if err != nil {
		w.miss("empty-outcomes.yaml (C3-1): unreadable or empty table")
	}
	for i, def := range defs {
		if !def.declared() {
			w.miss("empty-outcomes.yaml (C3-1): missing declaration at row %d", i+1)
		}
	}
}

// EmptyOutcome is shared with the record writer. A null element decodes
// to a zero struct, so strict field decoding alone is not sufficient.
type EmptyOutcome struct {
	Kind      string `json:"kind"`
	Section   string `json:"section"`
	Words     string `json:"words"`
	DefaultOf string `json:"default_of,omitempty"`
}

func (def EmptyOutcome) declared() bool {
	return strings.TrimSpace(def.Kind) != "" && strings.TrimSpace(def.Section) != "" && strings.TrimSpace(def.Words) != ""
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

// A27: do not infer missing built files from deliberately deferred readers.
func (w *WalkResult) walkKnowledge(r *os.Root, root string, deferred map[string]string) {
	for name, card := range deferred {
		w.NotBuilt = append(w.NotBuilt, fmt.Sprintf("knowledge-keys.yaml: %s (%s)", name, card))
	}
	readers, err := knowledge.PackageReaders(root)
	if err != nil {
		w.miss("knowledge-keys.yaml (C3-6): invalid knowledge table")
		return
	}
	for name := range readers {
		if deferred[name] == "" && !readerFile(r, name) {
			w.miss("knowledge-keys.yaml (C3-6): unknown reader %q", name)
		}
	}
}

// The installed story loader checks data, never the CI-only source joins.
func (w *WalkResult) loadOtherData(r *os.Root, root string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	rules, err := pagescheck.ReadGateRules(abs)
	if err != nil {
		return err
	}
	if !pagescheck.SupportedPilot(rules) {
		return errors.New("gate-rules.yaml (C3-3): restore the supported X1, X7 and W1 rules")
	}
	if _, err := knowledge.PackageReaders(abs); err != nil {
		return fmt.Errorf("knowledge-keys.yaml (C3-6): %w", err)
	}
	if _, err := readSchema(r); err != nil {
		return err
	}
	w.walkProfiles(r, abs)
	w.walkOtherTables(r, abs)
	if len(w.Findings) != 0 {
		return errors.New(strings.Join(w.Findings, "; "))
	}
	return nil
}
