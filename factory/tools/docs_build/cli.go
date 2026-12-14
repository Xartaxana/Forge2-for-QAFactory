// card: C3-5, A27

package docsbuild

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"factory/tools/local"
	"factory/tools/paths"
	"factory/tools/record"
)

// Usage is also the executable registry entry.
const Usage = "docs_build facts --story <id> --doc understanding|test_plan|test_report or docs_build draft --story <id> --doc test_report"

// Run writes only the story-local working file. WithLive owns the lock during
// selection, projection and atomic replacement. Neither final report nor delivery
// state is written here. A missing or unreadable record is not an empty story.
func Run(s local.Store, args []string, out io.Writer) error {
	if local.InLaunch() || s.Redact == nil {
		return errors.New("use the approved operator session with secret masking")
	}
	id, doc := request(args)
	if id == "" {
		return errors.New("usage: factory " + Usage)
	}
	var receipt string
	err := record.WithLive(s, id, func(story record.Story) error {
		var err error
		receipt, err = saveSnapshot(s, story, doc, args[0] == "draft")
		return err
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, receipt)
	return err
}

// Only the registered document names may become path components.
func request(args []string) (id, doc string) {
	if len(args) != 5 || (args[0] != "facts" && args[0] != "draft") {
		return "", ""
	}
	switch {
	case args[1] == "--story" && args[3] == "--doc":
		id, doc = args[2], args[4]
	case args[1] == "--doc" && args[3] == "--story":
		doc, id = args[2], args[4]
	}
	if args[0] == "draft" && doc != "test_report" {
		return "", ""
	}
	switch doc {
	case "understanding", "test_plan", "test_report":
		return id, doc
	}
	return "", ""
}

func saveSnapshot(s local.Store, story record.Story, doc string, draft bool) (string, error) {
	dir := "stories/" + story.Story + "/"
	items := story.Live("")
	files := map[string]bool{}
	for i, row := range items {
		if row.Empty != "" {
			words := story.EmptyWords(row.Section, row.Empty)
			if words == "" {
				return "", errors.New("unknown empty outcome; check the record schema")
			}
			items[i].Empty = s.Redact(words)
		} else if doc == "test_report" && row.Section == "evidence" {
			files[row.ID] = hasEvidence(s, dir, row.Text("path"))
		}
	}
	var view any
	var f facts
	if doc == "test_report" {
		f = summarize(items, files, story.Sections(), story.LocalLateRequirements()...)
		f.Story, f.Seq = story.Story, story.Seq
		view = f
	} else {
		view = earlyFacts(story, items, doc)
	}
	data, err := json.MarshalIndent(view, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	name := dir + "facts/" + doc + ".yaml"
	if draft {
		name = dir + "facts/test_report.draft.md"
		data = renderDraft(f, sha256.Sum256(data))
	}
	if err = s.Check(string(data)); err != nil {
		return "", err
	}
	if err = s.Write(name, data); err != nil {
		return "", errors.New("cannot replace story facts; check the local facts folder")
	}
	return fmt.Sprintf("ok %s/%s %x", paths.Marker, name, sha256.Sum256(data)), nil
}

// A regular nonempty file is necessary, never sufficient for proof. Only
// inspect a bounded prefix in this story. No evidence content is retained.
func hasEvidence(s local.Store, dir, name string) bool {
	if !strings.HasPrefix(name, dir+"evidence/") || !fs.ValidPath(name) || s.Check(name) != nil {
		return false
	}
	b, err := s.ReadBounded(name, 1)
	return errors.Is(err, local.ErrReadLimit) || err == nil && len(b) == 1
}
