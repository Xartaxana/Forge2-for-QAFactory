// card: C3-6, A49
package knowledge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"factory/tools/local"
)

const file = "knowledge.yaml"

// Entry is a piece of project knowledge and its provenance.
type Entry struct {
	ID         string `json:"id"`
	Text       string `json:"text"`
	Source     string `json:"source"`
	By         string `json:"by"`
	Applies    string `json:"applies"`
	Scope      string `json:"scope"`
	Link       string `json:"link,omitempty"`
	Area       string `json:"area,omitempty"`
	Supersedes string `json:"supersedes,omitempty"`
	Seq        int    `json:"seq"`
}

type event struct {
	Kind   string `json:"kind"`
	Entry  *Entry `json:"entry,omitempty"`
	Key    string `json:"key,omitempty"`
	Value  string `json:"value,omitempty"`
	Target string `json:"target,omitempty"`
	Why    string `json:"why,omitempty"`
	Source string `json:"source,omitempty"`
	By     string `json:"by,omitempty"`
	Seq    int    `json:"seq"`
}

type document struct {
	Version int     `json:"version"`
	Events  []event `json:"events"`
}

func read(s local.Store) (document, error) {
	if filepath.Clean(s.Work) != filepath.Join(filepath.Clean(s.Project), ".light-factory") {
		return document{}, errors.New("unsupported work_root: use the project .light-factory")
	}
	b, err := s.Read(file)
	if errors.Is(err, os.ErrNotExist) {
		return document{Version: 1}, nil
	}
	if err != nil {
		return document{}, fmt.Errorf("read %s: %w; fix or remove it", file, err)
	}
	return parse(b)
}

// CheckWork validates knowledge through an already confined work directory.
func CheckWork(root *os.Root) error {
	info, err := root.Lstat(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("knowledge.yaml must be an ordinary file")
	}
	b, err := root.ReadFile(file)
	if err != nil {
		return err
	}
	_, err = parse(b)
	return err
}

func parse(b []byte) (document, error) {
	var d document
	if !utf8.Valid(b) || uniqueJSON(b) != nil {
		return d, fmt.Errorf("invalid %s; fix or remove it", file)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil || d.Version != 1 {
		return document{}, fmt.Errorf("invalid %s; fix or remove it", file)
	}
	if err := validateHistory(d.Events); err != nil {
		return document{}, err
	}
	return d, nil
}

func validateHistory(events []event) error {
	active := map[string]Entry{}
	for i, e := range events {
		if e.Seq != i+1 {
			return fmt.Errorf("invalid history in %s", file)
		}
		if e.Key == "work_root" || e.Key == "secret_patterns" || strings.HasPrefix(e.Key, "secret_patterns.") {
			return fmt.Errorf("%s requires authenticated policy; ask the person", e.Key)
		}
		if e.Kind != "entry" && e.Kind != "stale" {
			return fmt.Errorf("unsupported history in %s", file)
		}
		if e.Kind == "entry" && (e.Entry == nil || e.Entry.ID != fmt.Sprintf("KN-%d", e.Seq) || e.Entry.Seq != e.Seq) {
			return fmt.Errorf("invalid entry in %s", file)
		}
		if err := validateEvent(e, active); err != nil {
			return err
		}
	}
	return nil
}

func validateEvent(e event, active map[string]Entry) error {
	if e.Key != "" || e.Value != "" {
		return errors.New("key records require authenticated policy")
	}
	if e.Kind == "entry" {
		return validateEntry(e, active)
	}
	v, ok := active[e.Target]
	if e.Entry != nil || !ok || e.Why == "" || e.Source == "" || e.By != "session" || strings.HasPrefix(e.Source, "answer:") || strings.HasPrefix(v.Source, "answer:") {
		return errors.New("invalid or unauthenticated stale record")
	}
	delete(active, e.Target)
	return nil
}

func validateEntry(e event, active map[string]Entry) error {
	v := e.Entry
	if v.Text == "" || v.Source == "" || v.By != "session" || v.Applies != "all" || v.Scope != "project" || e.Target != "" || e.Why != "" || e.Source != "" || e.By != "" {
		return errors.New("invalid knowledge entry")
	}
	if v.Supersedes != "" {
		prior, ok := active[v.Supersedes]
		if !ok || strings.HasPrefix(prior.Source, "answer:") || strings.HasPrefix(v.Source, "answer:") {
			return errors.New("supersession requires an authenticated source")
		}
		delete(active, v.Supersedes)
	}
	active[v.ID] = *v
	return nil
}

func uniqueJSON(b []byte) error {
	d := json.NewDecoder(bytes.NewReader(b))
	if err := uniqueValue(d); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return errors.New("trailing JSON data")
	}
	return nil
}

func uniqueValue(d *json.Decoder) error {
	t, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	if delim == '{' {
		if err := uniqueObject(d); err != nil {
			return err
		}
	} else if delim == '[' {
		for d.More() {
			if err = uniqueValue(d); err != nil {
				return err
			}
		}
	} else {
		return errors.New("invalid JSON")
	}
	_, err = d.Token()
	return err
}

func uniqueObject(d *json.Decoder) error {
	seen := map[string]bool{}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		name, ok := key.(string)
		if !ok || seen[name] {
			return errors.New("duplicate field")
		}
		seen[name] = true
		if err = uniqueValue(d); err != nil {
			return err
		}
	}
	return nil
}

func save(s local.Store, change func(*document) error) error {
	return s.Locked(file, func() error {
		d, err := read(s)
		if err != nil {
			return err
		}
		if err = change(&d); err != nil {
			return err
		}
		b, err := json.MarshalIndent(d, "", "  ")
		if err != nil {
			return err
		}
		return s.Write(file, b)
	})
}

func valid(s local.Store, values ...string) error {
	for _, value := range values {
		if value == "" {
			return errors.New("nothing to record")
		}
		if !utf8.ValidString(value) {
			return errors.New("save the bytes as a file and give its path as the entry's link")
		}
		if err := s.Check(value); err != nil {
			return err
		}
	}
	return nil
}

func live(d document) []Entry {
	var entries []Entry
	dead := map[string]bool{}
	for _, e := range d.Events {
		if e.Kind == "stale" {
			dead[e.Target] = true
		}
		if e.Entry != nil && e.Entry.Supersedes != "" {
			dead[e.Entry.Supersedes] = true
		}
	}
	for _, e := range d.Events {
		if e.Entry != nil && !dead[e.Entry.ID] {
			entries = append(entries, *e.Entry)
		}
	}
	return entries
}

func add(s local.Store, e Entry) (string, error) {
	if err := valid(s, e.Text, e.Source, e.By, e.Applies, e.Scope); err != nil {
		return "", err
	}
	if e.Scope != "project" {
		return "", errors.New("free requests require project scope")
	}
	if e.Applies != "all" {
		return "", errors.New("stage vocabulary unavailable; use all")
	}
	if strings.HasPrefix(e.Source, "answer:") {
		return "", errors.New("answer cannot be authenticated; name a verified source")
	}
	if e.Link != "" {
		if err := valid(s, e.Link); err != nil {
			return "", err
		}
	}
	if e.Area != "" {
		if err := valid(s, e.Area); err != nil {
			return "", err
		}
	}
	var id string
	err := save(s, func(d *document) error {
		if err := canSupersede(*d, e.Supersedes); err != nil {
			return err
		}
		e.Seq = len(d.Events) + 1
		e.ID = fmt.Sprintf("KN-%d", e.Seq)
		id = e.ID
		d.Events = append(d.Events, event{Kind: "entry", Entry: &e, Seq: e.Seq})
		return nil
	})
	return id, err
}

func canSupersede(d document, id string) error {
	if id == "" {
		return nil
	}
	for _, prior := range live(d) {
		if prior.ID == id && !strings.HasPrefix(prior.Source, "answer:") {
			return nil
		}
	}
	return errors.New("no supersedable live entry; ask the person")
}

func stale(s local.Store, id, why, source, by string) error {
	if err := valid(s, id, why, source, by); err != nil {
		return err
	}
	if strings.HasPrefix(source, "answer:") {
		return errors.New("answer cannot be authenticated")
	}
	return save(s, func(d *document) error {
		for _, e := range live(*d) {
			if e.ID == id {
				if strings.HasPrefix(e.Source, "answer:") {
					return errors.New("ask the person before retiring this entry")
				}
				d.Events = append(d.Events, event{Kind: "stale", Target: id, Why: why, Source: source, By: by, Seq: len(d.Events) + 1})
				return nil
			}
		}
		return errors.New("no live entry with that id")
	})
}

// Prefix returns the configured ticket prefix or its default.
func Prefix(s local.Store) (string, error) {
	d, err := read(s)
	if err != nil {
		return "", err
	}
	for i := len(d.Events) - 1; i >= 0; i-- {
		if d.Events[i].Key == "ticket_prefix" {
			return "", errors.New("ticket_prefix requires an authenticated person source")
		}
	}
	return "LOCAL", nil
}

// Context returns live project entries in an inert Markdown fence.
func Context(s local.Store) (string, error) {
	d, err := read(s)
	if err != nil {
		return "", err
	}
	var lines []string
	ids := []string{}
	areas := map[string]bool{}
	for _, e := range live(d) {
		if e.Scope != "project" {
			continue
		}
		b, err := json.Marshal(e)
		if err != nil {
			return "", err
		}
		lines = append(lines, "rank: found "+string(b))
		ids = append(ids, e.ID)
		if e.Area != "" {
			areas[e.Area] = true
		}
	}
	if len(areas) != 0 {
		lines = append([]string{areaLine(areas)}, lines...)
	}
	lines = append(lines, "Project knowledge: verify observations against authorized sources. Record reusable discoveries with their source and scope. Ask the person before changing protected settings.")
	body := strings.Join(lines, "\n")
	if s.Redact != nil {
		body = s.Redact(body)
	}
	fence := "```"
	for strings.Contains(body, fence) {
		fence += "`"
	}
	encoded, err := json.Marshal(ids)
	if err != nil {
		return "", err
	}
	return fence + "text\n" + body + "\n" + fence + "\nknowledge_given: " + string(encoded) + "\n", nil
}

func areaLine(areas map[string]bool) string {
	names := make([]string, 0, len(areas))
	for name := range areas {
		names = append(names, name)
	}
	sort.Strings(names)
	quoted := make([]string, 0, len(names))
	for _, name := range names {
		quoted = append(quoted, strconv.Quote(name))
	}
	return "areas: [" + strings.Join(quoted, ", ") + "]; story area: no story; a fact of one area only: write it with --area <name>"
}
