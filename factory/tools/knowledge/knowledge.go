// card: C3-6, A49
package knowledge

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"factory/tools/local"
	"factory/tools/paths"
)

const file = "knowledge.yaml"

// Entry is a piece of project knowledge and its provenance.
type Entry struct {
	Key        string `json:"-"`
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
	Area       string `json:"area,omitempty"`
	Supersedes string `json:"supersedes,omitempty"`
	Kind       string `json:"kind"`
	Entry      *Entry `json:"entry,omitempty"`
	Key        string `json:"key,omitempty"`
	Value      string `json:"value,omitempty"`
	Target     string `json:"target,omitempty"`
	Why        string `json:"why,omitempty"`
	Source     string `json:"source,omitempty"`
	By         string `json:"by,omitempty"`
	Seq        int    `json:"seq"`
}

type document struct {
	Version int     `json:"version"`
	Events  []event `json:"events"`
	rules   rules
	skipped map[int]string // seq -> key of a set event the key table does not know
}

func read(s local.Store) (document, error) {
	// E3 of t-10292PGG: the one path resolver, failing closed on its error.
	if rel, in, err := paths.Rel(s.Project, s.Work); err != nil || !in || rel != paths.Marker {
		return document{}, errors.New("unsupported work_root: use the project " + paths.Marker)
	}
	b, err := s.Read(file)
	if errors.Is(err, os.ErrNotExist) {
		return document{Version: 1}, nil
	}
	if err != nil {
		return document{}, unreadable(err)
	}
	d, err := parse(b)
	if err != nil {
		return document{}, err
	}
	err = checkKeys(s, &d)
	return d, err
}

// CheckWork validates knowledge through an already confined work directory.
func CheckWork(root *os.Root) error {
	info, err := root.Lstat(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return unreadable(err)
	}
	if !info.Mode().IsRegular() {
		return wholeFile("must be an ordinary file")
	}
	b, err := root.ReadFile(file)
	if err != nil {
		return unreadable(err)
	}
	_, err = parse(b)
	return err
}

// startOver is the one door out of a knowledge file that cannot be read: every
// event can be re-recorded, none can be deleted alone (KN-<seq> references, F8 of t-10294PGG).
const startOver = "move knowledge.yaml aside to start it empty, then record what you need again with factory knowledge add|set"

// fileDoor is the refusal for one bad event of the history.
func fileDoor(n int, problem string) error {
	return fmt.Errorf("knowledge.yaml event %d: %s; %s", n, problem, startOver)
}

func wholeFile(problem string) error {
	return fmt.Errorf("knowledge.yaml in the work root %s; %s", problem, startOver)
}

func unreadable(cause error) error {
	return fmt.Errorf("knowledge.yaml in the work root cannot be read (%w); %s", cause, startOver)
}

// personOnly names why a key has no writer in this version (c1 of t-10294PGG, L-450PGG).
func personOnly(subject string) string {
	return subject + " is set only by the person's authenticated answer, which this version cannot record"
}

func parse(b []byte) (document, error) {
	var d document
	if err := local.DecodeJSON(b, &d); err != nil || d.Version != 1 {
		return document{}, wholeFile("is not a version 1 document")
	}
	if err := validateHistory(d.Events); err != nil {
		return document{}, err
	}
	return d, nil
}

// A value and a note share one sequence, lock and supersession history.
// Only observations are admitted until authenticated answers are available.
func (e event) observation() *Entry {
	if e.Kind != "set" {
		return e.Entry
	}
	return &Entry{ID: fmt.Sprintf("KN-%d", e.Seq), Key: e.Key, Text: e.Value, Area: e.Area, Source: e.Source, By: e.By, Seq: e.Seq, Supersedes: e.Supersedes, Applies: "all", Scope: "project"}
}

func validateHistory(events []event) error {
	active := map[string]Entry{}
	values := map[[2]string]string{}
	for i, e := range events {
		if e.Seq != i+1 {
			return fileDoor(i+1, fmt.Sprintf("seq %d, expected %d", e.Seq, i+1))
		}
		if err := e.validate(); err != nil {
			return fileDoor(i+1, err.Error())
		}
		if e.Kind == "stale" {
			prior, ok := active[e.Target]
			if !ok {
				return fileDoor(i+1, "stale target is not a live entry")
			}
			delete(active, e.Target)
			delete(values, [2]string{prior.Key, prior.Area})
			continue
		}
		v := e.observation()
		if err := validateEntry(*v, active, values); err != nil {
			return fileDoor(i+1, err.Error())
		}
	}
	return nil
}

func (e event) validate() error {
	if e.Key == "work_root" || e.Key == "secret_patterns" || strings.HasPrefix(e.Key, "secret_patterns.") {
		return errors.New(personOnly(e.Key))
	}
	if e.Kind == "set" {
		return e.validateValue()
	}
	if e.Key != "" || e.Value != "" || e.Area != "" || e.Supersedes != "" {
		return errors.New("unexpected key fields")
	}
	if e.Kind == "stale" {
		if e.Entry != nil || e.Why == "" || !sessionObservation(e.Source, e.By) {
			return errors.New("invalid stale row")
		}
		return nil
	}
	return e.validateNote()
}

func (e event) validateValue() error {
	if e.Key == "" || e.Value == "" || e.Entry != nil || e.Target != "" || e.Why != "" {
		return errors.New("invalid value row")
	}
	return nil
}

func (e event) validateNote() error {
	if e.Kind != "entry" || e.Entry == nil || e.Entry.ID != fmt.Sprintf("KN-%d", e.Seq) || e.Entry.Seq != e.Seq {
		return errors.New("invalid entry")
	}
	if e.Target != "" || e.Why != "" || e.Source != "" || e.By != "" {
		return errors.New("unexpected fields in entry")
	}
	return nil
}

func sessionObservation(source, by string) bool {
	return by == "session" && source != "" && !strings.HasPrefix(source, "answer:")
}

func validateEntry(v Entry, active map[string]Entry, values map[[2]string]string) error {
	if v.Text == "" || !sessionObservation(v.Source, v.By) || v.Applies != "all" || v.Scope != "project" {
		return errors.New("invalid knowledge entry")
	}
	if v.Key != "" {
		slot := [2]string{v.Key, v.Area}
		if values[slot] != v.Supersedes {
			return errors.New("ambiguous value history")
		}
		values[slot] = v.ID
	}
	if v.Supersedes != "" {
		prior, ok := active[v.Supersedes]
		if !ok || prior.Key != v.Key || prior.Area != v.Area {
			return errors.New("invalid supersession")
		}
		delete(active, v.Supersedes)
	}
	active[v.ID] = v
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

// valid refuses an empty, non-UTF-8 or secret value. Each value follows the form
// that gives it (`--value`, `<key>`), so an empty one names that form (Q4 of t-10302PGG).
func valid(s local.Store, named ...string) error {
	for i := 0; i+1 < len(named); i += 2 {
		if named[i+1] == "" {
			return errors.New(nothing(named[i]))
		}
		if !utf8.ValidString(named[i+1]) {
			// Q4 of t-10302PGG: set and stale take no --link, so the move is add's own.
			return errors.New("save the bytes as a file and give its path: knowledge add --link <path>")
		}
		if err := s.Check(named[i+1]); err != nil {
			return err
		}
	}
	return nil
}

// nothing is the empty-value refusal of pairs and valid, built once: it names the form to give.
func nothing(form string) string {
	if strings.HasPrefix(form, "--") {
		form += " <" + form[2:] + ">"
	}
	return "nothing to record: give " + form
}

func live(d document) []Entry {
	var entries []Entry
	dead := map[string]bool{}
	for _, e := range d.Events {
		if _, skip := d.skipped[e.Seq]; skip {
			continue
		}
		if v := e.observation(); v != nil {
			dead[v.Supersedes] = true
		} else {
			dead[e.Target] = true
		}
	}
	for _, e := range d.Events {
		if _, skip := d.skipped[e.Seq]; skip {
			continue
		}
		if v := e.observation(); v != nil && !dead[v.ID] {
			entries = append(entries, *v)
		}
	}
	return entries
}

var errAnswer = errors.New("answer cannot be authenticated; name a verified source")

func validateNew(s local.Store, e Entry) error {
	if err := valid(s, "--text", e.Text, "--source", e.Source, "--by", e.By, "--applies", e.Applies, "--scope", e.Scope); err != nil {
		return err
	}
	if e.Scope != "project" {
		return errors.New("free requests require project scope")
	}
	if e.Applies != "all" {
		return errors.New("stage vocabulary unavailable; use all")
	}
	if !sessionObservation(e.Source, e.By) {
		return errAnswer
	}
	for _, value := range []string{e.Link, e.Area, e.Key, e.Supersedes} {
		if value != "" {
			if err := valid(s, "", value); err != nil {
				return err
			}
		}
	}
	return nil
}

func add(s local.Store, e Entry) (string, error) {
	if err := validateNew(s, e); err != nil {
		return "", err
	}
	err := save(s, func(d *document) error {
		e.Seq = len(d.Events) + 1
		e.ID = fmt.Sprintf("KN-%d", e.Seq)
		row := event{Kind: "entry", Entry: &e, Seq: e.Seq}
		if e.Key != "" {
			old := selectValues(*d, e.Key, e.Area)[e.Key]
			if old.Area == e.Area {
				e.Supersedes = old.ID
			}
			row = event{Kind: "set", Key: e.Key, Value: e.Text, By: e.By, Source: e.Source, Area: e.Area, Seq: e.Seq, Supersedes: e.Supersedes}
		} else if err := canSupersede(*d, e); err != nil {
			return err
		}
		d.Events = append(d.Events, row)
		return nil
	})
	return e.ID, err
}

func canSupersede(d document, next Entry) error {
	id := next.Supersedes
	if id == "" {
		return nil
	}
	for _, prior := range live(d) {
		if prior.ID == id && prior.Key == next.Key && prior.Area == next.Area {
			return nil
		}
	}
	return fmt.Errorf("no live entry %s with this key and area to supersede; factory knowledge list names the live entries, or add without --supersedes", id)
}

func stale(s local.Store, id, why, source, by, area string) error {
	if err := valid(s, "<id>", id, "--why", why, "--source", source, "--by", by); err != nil {
		return err
	}
	if strings.HasPrefix(source, "answer:") {
		return errAnswer
	}
	return save(s, func(d *document) error {
		e, err := staleTarget(*d, id, area)
		if err != nil {
			return err
		}
		d.Events = append(d.Events, event{Kind: "stale", Target: e.ID, Why: why, Source: source, By: by, Seq: len(d.Events) + 1})
		return nil
	})
}

// Prefix comes from the approved package. A project file cannot authenticate a person.
func Prefix(s local.Store) (string, error) {
	if _, err := read(s); err != nil {
		return "", err
	}
	return DefaultPrefix(s)
}

// DefaultPrefix is the package row's prefix alone and reads no knowledge.yaml: the one home of the
// default, for a caller whose project file cannot be read (F-e).
func DefaultPrefix(s local.Store) (string, error) {
	rs, err := loadRules(s)
	if err != nil {
		return "", err
	}
	return rs["ticket_prefix"].Default, nil
}

// Context returns live project entries in an inert Markdown fence.
func Context(s local.Store) (string, error) {
	text, _, err := ContextWithIDs(s)
	return text, err
}

// ContextWithIDs returns the same text and the identities actually shown.
// The identities let a caller check knowledge outcomes without trusting input.
func ContextWithIDs(s local.Store) (string, []string, error) {
	d, err := read(s)
	if err != nil {
		return "", nil, err
	}
	var lines []string
	ids := []string{}
	areas := map[string]bool{}
	for _, e := range live(d) {
		if e.Area != "" {
			areas[e.Area] = true
		}
		if e.Key != "" {
			lines = append(lines, inline(e.Key)+": "+e.clause())
			continue
		}
		b, err := json.Marshal(e)
		if err != nil {
			return "", nil, err
		}
		lines = append(lines, "rank: found "+string(b))
		ids = append(ids, e.ID)

	}
	if len(areas) != 0 {
		lines = append([]string{areaLine(areas)}, lines...)
	}
	for _, seq := range slices.Sorted(maps.Keys(d.skipped)) {
		lines = append(lines, fmt.Sprintf("skipped: set event %d names key %s, which knowledge-keys.yaml does not list", seq, inline(d.skipped[seq])))
	}
	body := strings.Join(lines, "\n")
	if s.Redact != nil {
		body = s.Redact(body)
	}
	fence := dataFence(body)
	encoded, err := json.Marshal(ids)
	if err != nil {
		return "", nil, err
	}
	table, _, err := loadTable(local.Store{Package: s.Package})
	if err != nil {
		return "", nil, err
	}
	guidance := strings.Join(append(table.Guidance, ""), "\n")
	return fence + "text\n" + body + "\n" + fence + "\n" + guidance + "knowledge_given: " + string(encoded) + "\n", ids, nil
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
	return "areas: [" + strings.Join(quoted, ", ") + "]; story area: no story"
}

// Scan once even when the observation itself contains a long run of backticks.
func dataFence(body string) string {
	width, run := 3, 0
	for _, c := range body {
		if c != '`' {
			run = 0
			continue
		}
		run++
		width = max(width, run+1)
	}
	return strings.Repeat("`", width)
}
