// card: C3-2, C2-1

package rows

import (
	"errors"
	"fmt"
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
