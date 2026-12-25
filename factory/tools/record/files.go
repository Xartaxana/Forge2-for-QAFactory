// card: C3-1, A27
package record

import (
	"cmp"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
	"factory/tools/paths"
)

// fileStore opens a project path for the factory: a store on the file's own folder, so a project folder named factory
// or a file run#1.txt is that folder and that file. False: no file of this project can be named so.
func fileStore(s local.Store, value string) (local.Store, string, bool) {
	parts, ok := spelled(value)
	if !ok {
		return local.Store{}, "", false
	}
	name := parts[len(parts)-1]
	root, rootErr := paths.Canon(s.Project)
	folder, err := paths.Resolve(filepath.Join(s.Project, filepath.Join(parts[:len(parts)-1]...)))
	if rootErr != nil || err != nil {
		return local.Store{}, "", false
	}
	if _, inside, err := paths.Rel(root, folder); err != nil || !inside {
		return local.Store{}, "", false
	}
	// the store never opens a first name factory: it stands one folder higher for such a file
	if local.PackageName(name) {
		base := filepath.Base(folder)
		if local.PackageName(base) {
			return local.Store{}, "", false
		}
		folder, name = filepath.Dir(folder), base+"/"+name
	}
	return local.Store{Work: folder}, name, true
}

// spelled judges a path by its spelling alone, opening nothing: its parts, or false.
func spelled(value string) ([]string, bool) {
	// absolute in either system's sense, whatever the machine that wrote the row
	if filepath.IsAbs(value) || strings.HasPrefix(value, "/") || strings.HasPrefix(value, `\`) {
		return nil, false
	}
	parts := strings.Split(filepath.ToSlash(value), "/")
	name := parts[len(parts)-1]
	return parts, name != "" && name != "." && !slices.ContainsFunc(parts, unopenable)
}

// slashed reads a stored backslash as a separator, so a row written on one system is the same path on every other.
func slashed(value string) string { return strings.ReplaceAll(value, `\`, "/") }

// sameFile says whether two spellings open one file of the project. A path that cannot be opened is no other path's file.
func sameFile(s local.Store, a, b string) bool {
	one, first, ok := fileStore(s, slashed(a))
	other, second, found := fileStore(s, slashed(b))
	if !ok || !found {
		return false
	}
	rel, inside, err := paths.Rel(filepath.Join(one.Work, first), filepath.Join(other.Work, second))
	return err == nil && inside && rel == "."
}

// unopenable is a part no system opens as written: `..`, a trailing dot or space, a device name, a stream or a drive.
func unopenable(part string) bool {
	return part != "." && (local.Component(part) != nil || strings.Contains(part, ":"))
}

// Code measures a case file, a launch's output and a capture: a content witness, not an outward receipt.
func needsDigest(row Item) bool {
	return row.Empty == "" && (row.Section == "cases" || fileKey(row.Section) != "")
}

func fileShape(row Item) error {
	if row.Empty == "" && row.Section == "cases" && row.Text("path") == "" {
		return errors.New("name the case file by its path from the project's root")
	}
	return nil
}

// attachDigest is what only a write does with a row's files: it measures the one the row names, or looks a quote up
// in its launch's output.
func (v validation) attachDigest(row *Item) error {
	if row.Section == "results" && row.Text("quote") != "" && row.Text("run") != "" {
		return quoteStands(v.s, row.Text("quote"), v.seen.byID[row.Text("run")])
	}
	if err := fileShape(*row); err != nil || !needsDigest(*row) {
		return err
	}
	row.Fields = maps.Clone(row.Fields)
	if key := fileKey(row.Section); key != "" {
		return v.measureOutput(row.Fields, key, row.Text(key))
	}
	store, name, ok := fileStore(v.s, row.Text("path"))
	if !ok {
		return errors.New("name one file inside the project")
	}
	content, err := store.ReadBounded(name, storyLimit)
	if err != nil {
		return errors.New("save the file inside the project (at most 8 MiB), then add")
	}
	row.Fields["sha256"] = Digest(content)
	return nil
}

// measureOutput adds the digest and size, and keeps one file from standing for two contents.
func (v validation) measureOutput(fields map[string]any, key, file string) error {
	sum, size, err := measure(v.s, file)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: no file at %s; save the output under %s/evidence/ and name that file; copy there a file kept outside", key, file, v.folder())
	}
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	for _, row := range v.doc.Rows {
		kept := row.Text("sha256")
		if kept != "" && kept != sum && v.seen.ref(row.ID, "*", true) && v.sameName(row.Text(cmp.Or(fileKey(row.Section), "path")), file) {
			return fmt.Errorf("%s keeps this file; save this launch's output in a file of its own; if %s's own output was overwritten, withdraw %s with factory record stale", row.ID, row.ID, row.ID)
		}
	}
	fields["sha256"], fields["bytes"] = sum, size
	return nil
}

func checkDigest(row Item) error {
	if err := fileShape(row); err != nil || !needsDigest(row) {
		return err
	}
	if bytes, err := hex.DecodeString(row.Text("sha256")); err != nil || len(bytes) != 32 {
		return errors.New("expected a stored file sha256")
	}
	if _, err := strconv.ParseUint(row.Text("bytes"), 10, 64); err != nil && fileKey(row.Section) != "" {
		return errors.New("expected a stored file bytes")
	}
	return nil
}
