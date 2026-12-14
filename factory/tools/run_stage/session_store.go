// card: C3-1, C4-1, A27

package runstage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/rows"
)

// Neither pilot format is record/1. The binding prevents a guided
// record from being read as standard or reused under another mode.
type storyBinding struct {
	Schema        string `json:"schema"`
	Story         string `json:"story"`
	PackageSHA256 string `json:"package_sha256"`
	ProjectSHA256 string `json:"project_sha256,omitempty"`
	storyRoute
}

type storyRoute struct {
	Route      string `json:"route"`
	Follows    string `json:"follows"`
	Mode       string `json:"mode"`
	Decision   string `json:"decision"`
	HostLaunch string `json:"host_launch"`
}

type storySession struct {
	store   local.Store
	path    string
	binding storyBinding
	stages  []rows.Stage
}

var storyID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
var deviceID = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])$`)

func checkAccess(s local.Store, id string) error {
	digest, err := hex.DecodeString(s.ApprovedDigest)
	if err != nil || len(digest) != sha256.Size || s.Redact == nil {
		return errors.New("use the approved package with its digest and secret filter")
	}
	if !storyID.MatchString(id) || deviceID.MatchString(id) {
		return errors.New("use a portable story ID: 1-64 letters, digits, hyphens or underscores; start with a letter or digit and avoid device names")
	}
	return s.Check(id)
}

func openStory(s local.Store, id string) (storySession, error) {
	var q storySession
	canonical, err := journal.ResolveTicket(s, id)
	if err != nil {
		return q, errors.New("cannot resolve story ID; check existing ticket spellings and the request journal")
	}
	stages, err := rows.Load(s.Package)
	if err != nil {
		return q, err
	}
	route := storyRoute{Route: "none", Follows: "story", Mode: "live", Decision: "agent_path", HostLaunch: "unproven"}
	pin := storyBinding{Schema: "story-guided/1", Story: canonical, PackageSHA256: s.ApprovedDigest, storyRoute: route}
	return storySession{s, "stories/" + canonical + "/record.yaml", pin, stages}, nil
}

type savedRecord struct {
	savedStory
	ContentSHA256 string `json:"content_sha256"`
}

const savedLimit = 8 << 20

// Detect accidental edits to the goal, knowledge snapshot or accepted
// packets. This checksum is not authentication; replay still checks each gate.
func (d savedStory) checksum() (string, error) {
	data, err := json.Marshal(d)
	return fmt.Sprintf("%x", sha256.Sum256(data)), err
}

func (q storySession) read() (savedStory, error) {
	var r savedRecord
	data, err := q.store.ReadBounded(q.path, savedLimit)
	if errors.Is(err, local.ErrReadLimit) {
		return savedStory{}, errors.New("record exceeds the story pilot limit of 8 MiB; restore the original record")
	}
	if err != nil {
		return savedStory{}, errors.New("cannot read the story; check the ID and restore its story record if missing")
	}
	if err := q.store.Check(string(data)); err != nil {
		return savedStory{}, err
	}
	if local.DecodeJSON(data, &r) != nil || r.storyBinding != q.binding || r.Steps == nil {
		return savedStory{}, errors.New("wrong record, mode or package; use the original story and its approved package")
	}
	sum, err := r.checksum()
	if err != nil || sum != r.ContentSHA256 {
		return savedStory{}, errors.New("story contents changed; restore the original story record")
	}
	return r.savedStory, nil
}

func (q storySession) save(d savedStory) error {
	sum, err := d.checksum()
	if err != nil {
		return err
	}
	data, err := json.Marshal(savedRecord{d, sum})
	if err != nil {
		return err
	}
	if len(data) > savedLimit {
		return errors.New("story record would exceed 8 MiB; use references for large material")
	}
	if err := q.store.Check(string(data)); err != nil {
		return err
	}
	return q.store.Write(q.path, data)
}

// All story paths share the existing lock name because they share the file.
func storyLock(id string) string { return "guided-" + strings.ToLower(id) }

type storyChange func(storySession) (savedStory, error)

// Lock before resolving the canonical spelling. A lock outside stories/
// cannot create a phantom story on a rejected first packet.
func changeStory(s local.Store, id string, out io.Writer, change storyChange) error {
	var result savedView
	var written bool
	err := s.Locked(storyLock(id), func() error {
		q, err := openStory(s, id)
		if err != nil {
			return err
		}
		d, err := change(q)
		if err != nil {
			return err
		}
		result, err = q.view(d)
		if err != nil {
			return err
		}
		err = q.save(d)
		written = err == nil
		return err
	})
	if !written {
		return err
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "story saved; could not clean up the lock")
	}
	if err := json.NewEncoder(out).Encode(result); err != nil {
		return fmt.Errorf("story saved; use factory story guide resume --story <id>: %w", err)
	}
	return nil
}
