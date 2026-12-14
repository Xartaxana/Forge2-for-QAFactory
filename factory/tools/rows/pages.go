// card: C3-2, C2-1

package rows

import (
	"errors"
	"fmt"
	"os"
	"path"

	pagescheck "factory/tools/pages_check"
)

type craftFiles map[string]string

func readPages(root string) (craftFiles, error) {
	index, err := pagescheck.ReadIndex(root)
	if err != nil {
		return nil, fmt.Errorf("craft-pages.yaml (C2-1): %w", err)
	}
	if index.Schema != "craft-pages/1" || len(index.Pages) == 0 {
		return nil, errors.New("craft-pages.yaml (C2-1): missing page index")
	}
	files := make(craftFiles, len(index.Pages))
	for _, page := range index.Pages {
		name, ok := pagescheck.PagePath(page.File)
		if !ok || path.Base(name) != page.ID+".md" || files[page.ID] != "" {
			return nil, fmt.Errorf("craft-pages.yaml (C2-1): invalid or repeated page %q", page.ID)
		}
		files[page.ID] = name
	}
	return files, nil
}

func (files craftFiles) resolve(r *os.Root, id string) (string, error) {
	name, ok := files[id]
	if !ok {
		return "", fmt.Errorf("invalid craft pointer for %s; restore the trusted package", id)
	}
	info, err := r.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return "", fmt.Errorf("missing or unusable %s; restore the trusted package", name)
	}
	return name, nil
}

// CraftReferences preserves the stage's order. An index alone cannot
// establish that the package contains the referenced files.
func CraftReferences(root string, ids []string) (paths []string, err error) {
	files, err := readPages(root)
	if err != nil {
		return nil, err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	for _, id := range ids {
		name, err := files.resolve(r, id)
		if err != nil {
			return nil, err
		}
		paths = append(paths, name)
	}
	return paths, nil
}
