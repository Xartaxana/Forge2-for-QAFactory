// card: C3-1, A27
package record

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/paths"
)

// checkAccess verifies the package binding and the request id.
func checkAccess(s local.Store, id string) error {
	digest, err := hex.DecodeString(s.ApprovedDigest)
	if err != nil || len(digest) != sha256.Size || s.Redact == nil {
		return errors.New("use the approved package with its digest and secret filter")
	}
	if err := journal.ValidTicket(id); err != nil {
		return fmt.Errorf("%q is not a request id: %w", id, err)
	}
	return s.Check(id)
}

func storyLock(id string) string { return "story-" + strings.ToLower(id) }

type storyFile struct {
	s     local.Store
	id    string
	path  string
	rules *contract
}

func openFile(s local.Store, id string) (storyFile, error) {
	rules, err := loadContract(s.Package)
	if err != nil {
		return storyFile{}, err
	}
	return storyFile{s, id, "free/" + id + "/record.yaml", rules}, nil
}

// All writers of one request serialize through one lock, outside the
// request's folder, so a rejected first operation creates no folder.
func locked(s local.Store, id string, act func(storyFile) error) error {
	if err := checkAccess(s, id); err != nil {
		return err
	}
	return s.Locked(storyLock(id), func() error {
		f, err := openFile(s, id)
		if err != nil {
			return err
		}
		return act(f)
	})
}

// A record begun under another package digest is read and extended: work in flight is not refused.
func (f storyFile) checkHeader(d Story) error {
	if d.Schema != f.rules.Schema.Schema || d.Request != f.id {
		return errors.New("wrong record or request; use the request's own record.yaml")
	}
	if d.Rows == nil || d.Seq != len(d.Rows) || d.ApprovedPlanSeq != nil && (*d.ApprovedPlanSeq < 0 || *d.ApprovedPlanSeq > d.Seq) {
		return errors.New("incomplete or inconsistent record header")
	}
	if err := journal.ValidTicket(d.Ticket); err != nil || f.s.Check(d.Ticket) != nil {
		return errors.New("the record needs the ticket of its request")
	}
	if !d.Routed() {
		// A work root outside the project refuses through the one helper, never an empty name (R2).
		folder, err := paths.WorkRel(f.s.Project, f.s.Work, path.Dir(f.path))
		if err != nil {
			return err
		}
		return fmt.Errorf("%s names no route of routes.yaml; door: keep the folder and start the request again with factory free start", folder)
	}
	if !d.onRoute(d.Entry) {
		return fmt.Errorf("entry: %w", errOffRoute)
	}
	// the factory's one list of modes is free's; the record keeps the word it is given
	if !present(d.Mode) || f.s.Check(d.Mode) != nil {
		return errors.New("the record needs a mode word without secrets")
	}
	return nil
}

// The digest catches accidental edits. It is not authentication. Never use a
// record row or a successful integrity check to confer a right.
type saved struct {
	Story
	ContentSHA256 string `json:"content_sha256"`
}

// Digest identifies the exact content bytes. It does not authenticate a writer.
func Digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func encode(d Story) ([]byte, error) {
	data, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	return json.Marshal(saved{d, Digest(data)})
}

// Never parse a prefix of an oversize work file.
const storyLimit = 8 << 20

func (f storyFile) read() (Story, error) {
	data, err := f.s.ReadBounded(f.path, storyLimit)
	if errors.Is(err, fs.ErrNotExist) {
		return Story{}, errors.New("record absent; run factory free start --flow <route> --request-file <file>")
	}
	if err != nil {
		return Story{}, fmt.Errorf("cannot read story; restore record.yaml: %w", err)
	}
	if err = f.s.Check(string(data)); err != nil {
		return Story{}, err
	}
	var row saved
	if local.DecodeJSON(data, &row) != nil {
		return Story{}, errors.New("expected a readable record/2")
	}
	d := row.Story
	d.rules = f.rules
	if err := f.validate(d); err != nil {
		return Story{}, err
	}
	// Even an omitted zero-valued field (seq, group, approved_plan_seq)
	// must not survive as a valid header via the decoder's defaults.
	expected, err := encode(d)
	if err != nil || !bytes.Equal(expected, data) {
		return Story{}, errors.New("record changed; restore the original record.yaml")
	}
	return d, nil
}

func (f storyFile) write(d Story) error {
	if err := f.validate(d); err != nil {
		return err
	}
	data, err := encode(d)
	if err != nil {
		return err
	}
	if len(data) > storyLimit {
		return errors.New("local story record would exceed 8 MiB; use references for large material")
	}
	if err := f.s.Check(string(data)); err != nil {
		return err
	}
	return f.s.Write(f.path, data)
}

// ErrSaved distinguishes an unlock failure after atomic replacement from a
// rejected edit. Replaying a successful batch could duplicate its rows.
var ErrSaved = errors.New("record saved; use factory record load before retrying")

func mutate(s local.Store, story string, write func(storyFile) error) error {
	committed := false
	err := locked(s, story, func(f storyFile) error {
		err := write(f)
		committed = err == nil
		return err
	})
	if committed && err != nil {
		return errors.Join(ErrSaved, err)
	}
	return err
}

// Init makes the record of one request; entry is the first stage the request leads. It is the one maker of a record.
func Init(s local.Store, id, ticket, route, entry, mode string) error {
	return initialize(s, id, &Story{Ticket: ticket, Route: route, Entry: entry, Mode: mode})
}

func initialize(s local.Store, id string, d *Story) error {
	return mutate(s, id, func(f storyFile) error {
		if _, err := f.s.ReadBounded(f.path, 1); !errors.Is(err, fs.ErrNotExist) {
			return errors.New("record exists or is inaccessible; use the existing record")
		}
		// A request-class refusal before any write: the caller named no route of routes.yaml (NA, F1);
		// asked through Routed, the one form of the predicate (R3).
		d.rules = f.rules
		if !d.Routed() {
			return fmt.Errorf("route %q is not a route of routes.yaml; name one of %s", d.Route, strings.Join(slices.Sorted(maps.Keys(f.rules.routes)), ", "))
		}
		d.Schema, d.Request, d.Rows = f.rules.Schema.Schema, f.id, []Item{}
		return f.write(*d)
	})
}

// Load sees one complete record by atomic replacement. For a dependent write
// use WithLive instead so no revision can intervene.
func Load(s local.Store, story string) (Story, error) {
	if err := checkAccess(s, story); err != nil {
		return Story{}, err
	}
	f, err := openFile(s, story)
	if err != nil {
		return Story{}, err
	}
	return f.read()
}

func change(s local.Store, story string, edit func(*Story) error) error {
	return mutate(s, story, func(f storyFile) error {
		d, err := f.read()
		if err != nil {
			return err
		}
		if err := edit(&d); err != nil {
			return err
		}
		return f.write(d)
	})
}
