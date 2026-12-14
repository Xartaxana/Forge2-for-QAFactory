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

const usage = "usage: factory docs_build facts --story <id> --doc test_report"

// Run writes only the story-local working file. WithLive owns the lock during
// selection, projection and atomic replacement. Neither report nor delivery
// state is written here. A missing or unreadable record is not an empty story.
func Run(s local.Store, args []string, out io.Writer) error {
	if local.InLaunch() || s.Redact == nil {
		return errors.New("use the approved operator session with secret masking")
	}
	id := storyID(args)
	if id == "" {
		return errors.New(usage)
	}
	var receipt string
	err := record.WithLive(s, id, func(story record.Story) error {
		var err error
		receipt, err = saveFacts(s, story)
		return err
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, receipt)
	return err
}

func storyID(args []string) string {
	if len(args) != 5 || args[0] != "facts" {
		return ""
	}
	if args[1] == "--story" && args[3] == "--doc" && args[4] == "test_report" {
		return args[2]
	}
	if args[1] == "--doc" && args[2] == "test_report" && args[3] == "--story" {
		return args[4]
	}
	return ""
}

func saveFacts(s local.Store, story record.Story) (string, error) {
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
		} else if row.Section == "evidence" {
			files[row.ID] = hasEvidence(s, dir, row.Text("path"))
		}
	}
	f := summarize(items, files, story.Sections())
	f.Story, f.Seq = story.Story, story.Seq
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	if err = s.Check(string(data)); err != nil {
		return "", err
	}
	name := dir + "facts/test_report.yaml"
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
