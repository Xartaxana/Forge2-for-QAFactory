// card: L-698CWD

package record

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"

	"factory/tools/journal"
	"factory/tools/local"
	"factory/tools/rows"
)

// An oversize record is refused whole, never parsed by a prefix.
const limit = 8 << 20

func file(id string) string { return "free/" + id + "/record.yaml" }

// locked is one request's lock, outside its folder, so two writers stand in line.
func locked(s local.Store, id string, act func() error) error {
	if err := journal.ValidTicket(id); err != nil {
		return err
	}
	return s.Locked("free-"+id+"-record", act)
}

// Init makes the empty record of one request.
func Init(s local.Store, id string) error {
	return locked(s, id, func() error {
		if _, err := s.ReadBounded(file(id), 1); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s exists or cannot be read; go on with it, or move it away", file(id))
		}
		return write(s, Story{Schema: "story-record/1", Request: id, Rows: []Item{}})
	})
}

// encode is the file's bytes: the digest is that of the same text with its own value empty.
func encode(d Story) ([]byte, error) {
	d.SHA256 = ""
	body, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	d.SHA256 = fmt.Sprintf("%x", sha256.Sum256(body))
	return json.Marshal(d)
}

// Load checks the digest and whose record it is, nothing else: rows were judged when written, and a project's files move.
func Load(s local.Store, id string) (Story, error) {
	var d Story
	if err := journal.ValidTicket(id); err != nil {
		return d, err
	}
	table, err := rows.ReadSchema(s.Package)
	if err != nil {
		return d, err
	}
	data, err := s.ReadBounded(file(id), limit)
	if err != nil {
		return d, fmt.Errorf("cannot read %s; restore it: %w", file(id), err)
	}
	decoded := local.DecodeJSON(data, &d)
	if again, err := encode(d); decoded != nil || err != nil || !bytes.Equal(again, data) || d.Request != id {
		return Story{}, errors.New("record.yaml was changed outside factory record; restore it")
	}
	d.table, d.at, d.next = table, map[string]int{}, map[string]string{}
	for i := range d.Rows {
		d.index(i)
	}
	return d, nil
}

func write(s local.Store, d Story) error {
	data, err := encode(d)
	if err != nil {
		return err
	}
	if len(data) > limit {
		return errors.New("record.yaml would pass 8 MiB; put long text in a file of its own and name the file")
	}
	return s.Write(file(d.Request), data)
}

// edit is the one change of a record: load, fn, one rename, under the lock. A lock that fails after the rename says that the
// rows stand: a repeated add would write them twice.
func edit(s local.Store, id string, fn func(*Story) error) error {
	saved := false
	err := locked(s, id, func() error {
		d, err := Load(s, id)
		if err != nil {
			return err
		}
		if err = fn(&d); err != nil {
			return err
		}
		err = write(s, d)
		saved = err == nil
		return err
	})
	if saved && err != nil {
		return fmt.Errorf("saved; do not write it again, read the ids with factory record load: %w", err)
	}
	return err
}
