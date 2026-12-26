// card: C3-2, A27

package free

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"

	"factory/tools/knowledge"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
)

// Request is the person's words and the id of the request they open.
type Request struct{ ID, Text string }

// Record is one request's folder `free/<id>/` under the store's work root.
// Rel is its place relative to the project root, slash form, which every brief
// and printed line names (B-11); Dir is the absolute folder.
type Record struct{ ID, Rel, Dir, name string }

// Open makes the record folder and writes its files, each once (A 4: one writer
// per file; Create refuses an existing one). Its names, and their refusals before
// any write, come from place (state.go), the builder `lookup` shares (F9 rest).
func Open(s local.Store, req Request) (Record, error) {
	// a request over the read bound would be made and then refused by every brief (F7).
	if len(req.Text) > maxRecord {
		return Record{}, fmt.Errorf("free: the request is %d bytes, over the %d a record file holds; shorten it or put the long text in a file of the project and name it", len(req.Text), maxRecord)
	}
	rec, err := place(s, req.ID)
	if err != nil {
		return Record{}, err
	}
	files, err := craftFiles(s, rec)
	if err != nil {
		return Record{}, err
	}
	files = append(files, [2]string{"request.md", req.Text}, [2]string{"checks/evidence/.keep", ""})
	// knowledge.md: every live row whole, once; none when the store has none or cannot be
	// read (the briefs then say "unavailable" with the door; acting is never hindered, F8).
	// The copy stays as taken here (part C QC8 (a), P-NB3 a): the pointer's count is read from this copy (brief.go knowledge),
	// so a row another request's saver or the person adds mid-request cannot make it differ from the file it points at (F9);
	// when the copy shows no rows (over the read bound, say) the count falls back to the live index (re-review N5).
	rows, err := knowledge.Rows(s)
	if err == nil && rows != "" {
		files = append(files, [2]string{"knowledge.md", rows + "\n"})
	}
	for _, f := range files {
		if err := s.Create(rec.name+"/"+f[0], []byte(f[1])); err != nil {
			return Record{}, fmt.Errorf("free: writing %s/%s: %w", rec.Rel, f[0], err)
		}
	}
	return rec, nil
}

// craftFiles are the record's copies of the craft pages and the index of actions and pages over them.
func craftFiles(s local.Store, rec Record) (files [][2]string, err error) {
	ix, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return nil, err
	}
	pkg, err := os.OpenRoot(s.Package)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, pkg.Close()) }()
	lines := append([]string{"# Actions a tester takes, and the craft pages for each", ""}, actionLines(ix)...)
	lines = append(lines, "", fmt.Sprintf("# Pages (`%s/pages/<id>.md`): what each gives", rec.Rel), "")
	for _, p := range ix.Pages {
		name, ok := pagescheck.PagePath(p.File)
		if !ok {
			return nil, fmt.Errorf("free: craft page %s names a file outside the package: %s", p.ID, p.File)
		}
		b, found, err := local.RegularFile(pkg, name, 0)
		if err != nil || !found {
			return nil, fmt.Errorf("free: craft page %s is unreadable; restore the trusted package (%v)", p.ID, err)
		}
		lines = append(lines, fmt.Sprintf("- %s: %s", p.ID, p.Title))
		if gives := pagescheck.OutcomeParagraph(string(b)); gives != "" {
			lines = append(lines, "  Gives: "+gives)
		}
		files = append(files, [2]string{"pages/" + p.ID + ".md", string(b)})
	}
	return append(files, [2]string{"index.md", strings.Join(lines, "\n") + "\n"}), nil
}

// fault is the one classifier of a failed record-file read (P-NB3 b; gates.go's readRecord and brief.go's copy check call it):
// the words a problem line or a brief says after the file's name, never the OS error's absolute path (B-11), and whether
// the file was only over the bound.
func fault(err error) (words string, big bool) {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "is missing", false
	case errors.Is(err, local.ErrReadLimit):
		return "is larger than 1 MiB", true
	}
	return "cannot be read (" + local.Cause(err) + ")", false
}

// rowSlack is what a row may take beyond the text it carries, under maxRecord (F8).
const rowSlack = 4096

// read is a record file through the one bounded read (never truncated); found
// is false when the file is absent.
func (r Record) read(s local.Store, name string) (text string, found bool, err error) {
	b, err := s.ReadBounded(r.name+"/"+name, maxRecord)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	return string(b), err == nil, err
}

// request is the person's words of the record; without them no brief is made.
func (r Record) request(s local.Store) (string, error) {
	text, found, err := r.read(s, "request.md")
	if err != nil || !found {
		return "", fmt.Errorf("brief: request.md of %s: %v", r.Rel, cmpErr(err, "is missing"))
	}
	return text, nil
}

// actionLines are the index's lines of each action with the pages read for it; a helper so craftFiles stays under the
// function bound (t-10393LOQ).
func actionLines(ix pagescheck.Index) (lines []string) {
	for _, a := range ix.Actions {
		var ids []string
		for _, p := range ix.Pages {
			if slices.Contains(p.ReadWhen, a.ID) {
				ids = append(ids, p.ID)
			}
		}
		lines = append(lines, fmt.Sprintf("- %s: %s. Pages: %s", a.ID, a.Text, cmp.Or(strings.Join(ids, ", "), "none")))
	}
	return lines
}
