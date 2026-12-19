// card: C3-6, A49
package knowledge

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"factory/tools/local"
	"factory/tools/paths"
)

const file = "knowledge.yaml"

// maxStore bounds the store read, the same 1 MiB as every record and collect read (L-476LOQ: it had none).
const maxStore = 1 << 20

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
	Scope      string `json:"scope,omitempty"`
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
	// unresolved: seq -> why a person row is not her recorded answer; the row is left out of live() and printed (F3).
	unresolved map[int]string
	heads      map[[2]string]string // (key, where) -> id of the slot's last set row not since staled
}

const (
	ScopeProject = "project"
	scopeStand   = "stand:"
	scopeArea    = "area:"
	// MaxText is the longest text a stored row holds on every write road (Q4: a longer one is a paste, not a fact).
	MaxText = 2000
)

var errRequestOnly = errors.New("a fact for this request only is not stored: it stays in the request's record with her question and answer")

// ScopeForm accepts project, stand:<n> and area:<n>; a fact of this request alone is never stored (W-641LOQ).
func ScopeForm(w string) error {
	if r := strings.ToLower(strings.TrimSpace(w)); r == "request" || r == "this request" {
		return errRequestOnly
	}
	for _, prefix := range []string{scopeStand, scopeArea} {
		if n, ok := strings.CutPrefix(w, prefix); ok && n != "" && utf8.ValidString(n) && !strings.Contains(n, ":") && strings.IndexFunc(n, unicode.IsControl) < 0 {
			return nil
		}
	}
	if w == ScopeProject {
		return nil
	}
	return errors.New("scope is project, stand:<name> or area:<name>")
}

// where is the one place a row acts: the old area field reads as area:<a>, an absent scope as project.
func where(e Entry) string {
	switch {
	case e.Area != "":
		return scopeArea + e.Area
	case e.Scope == "":
		return ScopeProject
	}
	return e.Scope
}

func read(s local.Store) (document, error) {
	// E3 of t-10292PGG: the one path resolver, failing closed on its error.
	if rel, in, err := paths.Rel(s.Project, s.Work); err != nil || !in || rel != paths.Marker {
		return document{}, errors.New("unsupported work_root: use the project " + paths.Marker)
	}
	b, err := s.ReadBounded(file, maxStore)
	if errors.Is(err, os.ErrNotExist) {
		return document{Version: 1}, nil
	}
	if errors.Is(err, local.ErrReadLimit) {
		return document{}, wholeFile("is larger than 1 MiB")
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

// personOnly names why a key has no session writer and the one door: her answer to a question asked with its key
// (c1 of t-10294PGG, L-450PGG; P13).
func personOnly(subject, key string) string {
	return subject + " is set only by her answer to a question asked with its key: " + askDoor(key)
}

// askDoor is the one door of a question that names a key (free.go requires --blocks and --file).
func askDoor(key string) string {
	return "factory free ask --task <id> --key " + inline(key) + " --options <JSON list> --blocks ... --file ..."
}

const errWorkRoot = "work_root cannot be set: the store lives in it; only .light-factory is supported"

// answerRe is the one form of an answer source (spec N1 3).
var answerRe = regexp.MustCompile(`^answer:([^/\s]+)/([1-9][0-9]*)$`)

func parse(b []byte) (document, error) {
	var d document
	if err := local.DecodeJSON(b, &d); err != nil || d.Version != 1 {
		return document{}, wholeFile("is not a version 1 document")
	}
	var err error
	if d.heads, err = validateHistory(d.Events); err != nil {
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
	return &Entry{ID: fmt.Sprintf("KN-%d", e.Seq), Key: e.Key, Text: e.Value, Area: e.Area, Source: e.Source, By: e.By, Seq: e.Seq, Supersedes: e.Supersedes, Applies: "all", Scope: e.Scope}
}

func validateHistory(events []event) (map[[2]string]string, error) {
	active := map[string]Entry{}
	values := map[[2]string]string{}
	for i, e := range events {
		if e.Seq != i+1 {
			return nil, fileDoor(i+1, fmt.Sprintf("seq %d, expected %d", e.Seq, i+1))
		}
		if err := e.validate(); err != nil {
			return nil, fileDoor(i+1, err.Error())
		}
		if e.Kind == "stale" {
			prior, ok := active[e.Target]
			if !ok {
				return nil, fileDoor(i+1, "stale target is not a live entry")
			}
			delete(active, e.Target)
			delete(values, [2]string{prior.Key, where(prior)})
			continue
		}
		if e.Kind == "onboarded" {
			continue // the marker holds no entry, so no entry check reads it (F9)
		}
		v := e.observation()
		if err := validateEntry(*v, active, values); err != nil {
			return nil, fileDoor(i+1, err.Error())
		}
	}
	return values, nil
}

func (e event) validate() error {
	if e.Kind == "onboarded" {
		return e.validateOnboarded()
	}
	if e.Key == "work_root" {
		return errors.New(errWorkRoot)
	}
	// her answer may set secret_patterns; a session never (fork F2).
	if (e.Key == "secret_patterns" || strings.HasPrefix(e.Key, "secret_patterns.")) && e.By != "person" {
		return errors.New(personOnly(e.Key, e.Key))
	}
	if e.Kind == "set" {
		return e.validateValue()
	}
	if e.Key != "" || e.Value != "" || e.Area != "" || e.Scope != "" || e.Supersedes != "" {
		return errors.New("unexpected key fields")
	}
	if e.Kind == "stale" {
		return e.validateStale()
	}
	return e.validateNote()
}

// validateStale is split out of validate to keep its cyclomatic complexity within the CI limit.
func (e event) validateStale() error {
	if e.Entry != nil || e.Why == "" || !sessionObservation(e.Source, e.By) {
		return errors.New("invalid stale row")
	}
	return nil
}

func (e event) validateOnboarded() error {
	if e.Source == "" || e.By != "factory" || e.Entry != nil {
		return errors.New("invalid onboarded row")
	}
	if e.Key != "" || e.Value != "" || e.Area != "" || e.Scope != "" || e.Supersedes != "" || e.Target != "" || e.Why != "" {
		return errors.New("invalid onboarded row")
	}
	return nil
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
	return by == "session" && source != ""
}

// personRow is a key row of her answer: only a `set` (a note has no key) with an answer source.
func personRow(v Entry) bool {
	return v.By == "person" && v.Key != "" && answerRe.MatchString(v.Source)
}

func validateEntry(v Entry, active map[string]Entry, values map[[2]string]string) error {
	w := where(v)
	if v.Text == "" || !(sessionObservation(v.Source, v.By) || personRow(v)) || v.Applies != "all" || v.Area == "" && ScopeForm(w) != nil {
		return errors.New("invalid knowledge entry")
	}
	if v.Key != "" {
		slot := [2]string{v.Key, w}
		if values[slot] != v.Supersedes {
			return errors.New("ambiguous value history")
		}
		values[slot] = v.ID
	}
	if v.Supersedes != "" {
		prior, ok := active[v.Supersedes]
		if !ok || prior.Key != v.Key || where(prior) != w {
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
		b, err := fits(d)
		if err != nil {
			return err
		}
		return s.Write(file, b)
	})
}

// fits is d as the bytes save writes, refused past the read bound; AnswerProblem runs it too, so ask holds the bound the write
// holds (spec r5 item 1, re-review 4 F1).
func fits(d document) ([]byte, error) {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, err
	}
	// A write past the read bound would brick the store: every later read refuses it (L-476LOQ, F3 of t-10383LOQ).
	if len(b) > maxStore {
		return nil, errors.New("knowledge.yaml would pass 1 MiB with this record, so nothing was written; " + startOver)
	}
	return b, nil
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

// ended is the ids a later row ends. An unresolved person row ends nothing itself (her earlier answer stays), but a
// row that supersedes it also ends what it superseded: the slot head is that row, so her new answer takes it as
// Supersedes and must still end her old one (r2 R1).
func ended(d document) map[string]bool {
	pass := map[string]string{}
	for _, e := range d.Events {
		if _, bad := d.unresolved[e.Seq]; bad {
			v := e.observation()
			pass[v.ID] = v.Supersedes
		}
	}
	dead := map[string]bool{}
	for _, e := range d.Events {
		_, skip := d.skipped[e.Seq]
		_, bad := d.unresolved[e.Seq]
		if skip || bad {
			continue
		}
		v := e.observation()
		target := e.Target
		if v != nil {
			target = v.Supersedes
		}
		for id := target; id != ""; id = pass[id] {
			dead[id] = true
		}
	}
	return dead
}

func live(d document) []Entry {
	var entries []Entry
	dead := ended(d)
	for _, e := range d.Events {
		_, skip := d.skipped[e.Seq]
		_, bad := d.unresolved[e.Seq]
		if v := e.observation(); v != nil && !skip && !bad && !dead[v.ID] {
			entries = append(entries, *v)
		}
	}
	return entries
}

// unresolvedLines is one line per person row that would otherwise be live (a superseded one prints nothing, r2 R2);
// key "" is every key, else the key and its fields.
func unresolvedLines(d document, key string) []string {
	dead := ended(d)
	var out []string
	for _, seq := range slices.Sorted(maps.Keys(d.unresolved)) {
		k := d.Events[seq-1].Key
		if dead[fmt.Sprintf("KN-%d", seq)] || key != "" && k != key && !strings.HasPrefix(k, key+".") {
			continue
		}
		out = append(out, fmt.Sprintf("KN-%d %s is not her recorded answer (%s), so it is left out (an earlier value of the slot, else the default, holds); ask her: %s", seq, inline(k), d.unresolved[seq], askDoor(k)))
	}
	return out
}

// answerCited is the one check of an answer source, for the CLI and the runner's saver alike: the question exists
// and has her reply (S12).
func answerCited(s local.Store, source string) error {
	m := answerRe.FindStringSubmatch(source)
	if m == nil {
		return errors.New("an answer source is answer:<task>/<n>")
	}
	if Answers == nil {
		return errors.New("answers cannot be checked in this build")
	}
	n, convErr := strconv.Atoi(m[2])
	if convErr != nil {
		n = 0 // an unparsable number stays the bad head it was: Answers refuses question 0
	}
	q, err := Answers(s, m[1], n)
	if err == nil && len(q.Replies) == 0 {
		err = errors.New("not answered yet")
	}
	if err != nil {
		return fmt.Errorf("question %d of request %s has no answer to cite (%v); cite it after her answer", n, m[1], err)
	}
	return nil
}

func validateNew(s local.Store, e Entry) error {
	if err := valid(s, "--text", e.Text, "--source", e.Source, "--by", e.By, "--applies", e.Applies, "--scope", e.Scope); err != nil {
		return err
	}
	if err := ScopeForm(e.Scope); err != nil {
		return err
	}
	switch {
	case e.Area != "":
		return errors.New("area is read for old rows only: write scope area:<name>")
	case len(e.Text) > MaxText:
		return fmt.Errorf("text is over %d bytes: a longer text is a paste, not a fact", MaxText)
	case e.Applies != "all":
		return errors.New("stage vocabulary unavailable; use all")
	case !sessionObservation(e.Source, e.By):
		return errors.New("a row is written by the session with a source; her answers come only through factory free said")
	}
	if strings.HasPrefix(e.Source, "answer:") {
		if err := answerCited(s, e.Source); err != nil {
			return err
		}
	}
	for _, value := range []string{e.Link, e.Key, e.Supersedes} {
		if value != "" {
			if err := valid(s, "", value); err != nil {
				return err
			}
		}
	}
	return nil
}

// exact is the live value of the exact slot, never the project fallback selectValues gives (F9).
func exact(d document, key, w string) (Entry, bool) {
	for _, e := range live(d) {
		if e.Key == key && where(e) == w {
			return e, true
		}
	}
	return Entry{}, false
}

// herAnswer refuses a session write over her answer (FACTORY 7: her answer > found practice).
func herAnswer(old Entry) error {
	if old.By != "person" {
		return nil
	}
	return fmt.Errorf("%s (%s) is her answer %s; found practice does not replace it; ask her again: %s", inline(old.Key), where(old), old.ID, askDoor(old.Key))
}

// underHer refuses a session write (stale, keyed add) whose slot head is a row of hers left out of live: the write would
// end her row for good, and a later build that reads her answer would find it gone (N1 of t-10462LOQ; spec N1 item 5).
// under is what stands below her row in the slot: the live row, else the default.
func underHer(d document, key, w, under string) error {
	var seq int
	if _, err := fmt.Sscanf(d.heads[[2]string{key, w}], "KN-%d", &seq); err != nil || d.unresolved[seq] == "" {
		return nil
	}
	return fmt.Errorf("%s (%s): KN-%d, a row of hers left out (%s), stands over %s; ask her: %s", inline(key), w, seq, d.unresolved[seq], under, askDoor(key))
}

// answerRule: an entry with an answer source is superseded only by another answer entry.
func answerRule(old Entry, source string) error {
	if strings.HasPrefix(old.Source, "answer:") && !strings.HasPrefix(source, "answer:") {
		return fmt.Errorf("%s cites her answer (%s); only a row that cites an answer replaces it; ask her: %s", old.ID, inline(old.Source), askDoor(old.Key))
	}
	return nil
}

// keyRefusal is the one classification of a session value on a known key, for set and add alike (N2 of t-10462LOQ):
// nil when the session may write it, else the refusal whose door fits (work_root, a place, a person key, a field).
func keyRefusal(row keyRule, key, text string) error {
	switch {
	case row.Key == "work_root":
		return errors.New(errWorkRoot)
	case row.permits(key, text, false):
		return nil
	case row.placeValue(text):
		// F1 of t-10306PGG: the person-only subject is the place, not the key; the move that works is the default place.
		return fmt.Errorf("%s; set %s --value %s keeps the default place; work goes on with the default: %s", personOnly("a place for "+row.Key+" ("+row.PlacePrefix+"<folder>)", row.Key), row.Key, row.Default, row.Absent)
	case row.Source == "person":
		return fmt.Errorf("%s; work goes on with the default: %s", personOnly(row.Key, row.Key), row.Absent)
	}
	// F1 of t-10299PGG: a key the session may set must not be called person-only.
	return notTaken(row, key)
}

func add(s local.Store, e Entry) (string, error) {
	if err := validateNew(s, e); err != nil {
		return "", err
	}
	if err := sessionKeyRefusal(s, e); err != nil {
		return "", err
	}
	err := save(s, func(d *document) error {
		if err := knownScope(*d, e.Scope); err != nil {
			return err
		}
		e.Seq = len(d.Events) + 1
		e.ID = fmt.Sprintf("KN-%d", e.Seq)
		row := event{Kind: "entry", Entry: &e, Seq: e.Seq}
		if e.Key != "" {
			var err error
			if row, err = keyedRow(*d, &e); err != nil {
				return err
			}
		} else if err := canSupersede(*d, e); err != nil {
			return err
		}
		d.Events = append(d.Events, row)
		return nil
	})
	return e.ID, err
}

// sessionKeyRefusal applies the key rule of a known key to an entry with a key.
func sessionKeyRefusal(s local.Store, e Entry) error {
	if e.Key == "" {
		return nil
	}
	rs, err := loadRules(s)
	if err != nil {
		return err
	}
	if row := rs.lookup(e.Key); row.Key != "" {
		return keyRefusal(row, e.Key, e.Text)
	}
	return nil
}

// keyedRow checks the history of a key and returns its set row; e.Supersedes is set from the head.
func keyedRow(d document, e *Entry) (event, error) {
	under := "the default"
	if old, ok := exact(d, e.Key, e.Scope); ok {
		if err := errors.Join(herAnswer(old), answerRule(old, e.Source)); err != nil {
			return event{}, err
		}
		under = old.ID
	}
	if err := underHer(d, e.Key, e.Scope, under); err != nil {
		return event{}, err
	}
	e.Supersedes = d.heads[[2]string{e.Key, e.Scope}]
	return event{Kind: "set", Key: e.Key, Value: e.Text, By: e.By, Source: e.Source, Scope: e.Scope, Seq: e.Seq, Supersedes: e.Supersedes}, nil
}

// Add is the exported door of add for a caller that is not the command line (the free runner's saver, NS).
func Add(s local.Store, e Entry) (string, error) { return add(s, e) }

// Texts is the text of every live row, for a saver that refuses a duplicate.
func Texts(s local.Store) ([]string, error) {
	d, err := read(s)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range live(d) {
		out = append(out, e.Text)
	}
	return out, nil
}

func canSupersede(d document, next Entry) error {
	id := next.Supersedes
	if id == "" {
		return nil
	}
	for _, prior := range live(d) {
		if prior.ID == id && prior.Key == next.Key && where(prior) == where(next) {
			return answerRule(prior, next.Source)
		}
	}
	return fmt.Errorf("no live entry %s with this key and scope to supersede; factory knowledge list names the live entries, or add without --supersedes", id)
}

func stale(s local.Store, id, why, source, by, scope string) error {
	if err := valid(s, "<id>", id, "--why", why, "--source", source, "--by", by); err != nil {
		return err
	}
	return save(s, func(d *document) error {
		e, err := staleTarget(*d, id, scope)
		if err != nil {
			return err
		}
		if err = herAnswer(e); err != nil {
			return err
		}
		if err = underHer(*d, e.Key, where(e), e.ID); err != nil {
			return err
		}
		d.Events = append(d.Events, event{Kind: "stale", Target: e.ID, Why: why, Source: source, By: by, Seq: len(d.Events) + 1})
		return nil
	})
}

// Answer is her recorded reply to a question asked with a key (spec N1 6).
type Answer struct {
	Key, Scope, Task string
	N                int
	Options          []string
	Reply            string
}

// CheckOptions is the one rule of an option list: 1..10 unique strings of 1..200 bytes, each one line with no padding, since
// her reply is matched trimmed and said back as one line (spec r5 item 2, re-review 4 F2, F3).
func CheckOptions(options []string) error {
	seen := map[string]bool{}
	for _, o := range options {
		if len(o) < 1 || len(o) > 200 || seen[o] {
			return errors.New("options are unique strings of 1 to 200 bytes")
		}
		if strings.ContainsAny(o, "\r\n") || strings.TrimSpace(o) != o {
			return errors.New("an option is one line of her exact words, with no space before or after it")
		}
		seen[o] = true
	}
	if len(options) < 1 || len(options) > 10 {
		return errors.New("options are 1 to 10 strings")
	}
	return nil
}

// SetAnswer is the one writer of a person key (P31): her reply must be one of the offered options, exactly, so free
// words never set a key (Contracts: code reads back only the offered tokens).
// It holds no check of its own: every check is herAppend's and save's fits, which AnswerProblem runs at ask (spec r5 item 1).
func SetAnswer(s local.Store, a Answer) (string, error) {
	id := ""
	err := save(s, func(d *document) (err error) {
		id, err = herAppend(s, a, d)
		return err
	})
	return id, err
}

// herAppend is herSet with the row placed in d: its seq, the slot head it supersedes, the append (spec r5 item 1).
func herAppend(s local.Store, a Answer, d *document) (string, error) {
	ev, err := herSet(s, a, *d)
	if err != nil {
		return "", err
	}
	ev.Seq = len(d.Events) + 1
	ev.Supersedes = d.heads[[2]string{ev.Key, ev.Scope}]
	d.Events = append(d.Events, ev)
	return fmt.Sprintf("KN-%d", ev.Seq), nil
}

// herSet builds her set event from a and checks it against d with every check of the write, in its order and with its texts. It
// is the one place that decides whether her answer is stored, for the write and for the question alike (spec r4: each review found
// one more refusal of the write that the gate at ask did not hold; the owner's question of 19.12.2026).
func herSet(s local.Store, a Answer, d document) (event, error) {
	v, w := strings.TrimSpace(a.Reply), cmp.Or(a.Scope, ScopeProject)
	ev := event{Kind: "set", Key: a.Key, Value: v, By: "person", Source: fmt.Sprintf("answer:%s/%d", a.Task, a.N), Scope: w}
	rs, err := loadRules(s)
	can := rs.answerSets(s, ev) // the one statement of what her answer can set, as KeyInfo and settable read it (re-review 2 R1)
	switch {
	case err != nil:
		return ev, err
	case !slices.Contains(a.Options, v):
		return ev, errors.New("her words name no offered option")
	case !answerRe.MatchString(ev.Source):
		return ev, errors.New("an answer source is answer:<task>/<n>")
	case errors.Is(can, errNotAnswerKey):
		return ev, fmt.Errorf("%s %w", inline(a.Key), can)
	}
	if err = errors.Join(CheckOptions(a.Options), ScopeForm(w), valid(s, "--value", v), can); err != nil {
		return ev, err
	}
	return ev, knownScope(d, w)
}

// AnswerProblem is why a question asked as a (its key, scope, options, task and number) could leave her answer unstored (nil when
// every offered option would be stored): the write itself, dry, once per option as her reply -- herAppend on a copy of the store,
// then fits -- so no check of the write lives outside them (spec r5 item 1: a list of checks missed the bound, re-review 4 F1).
// The first error is the write's own. An unreadable store is the StoreError of KeyInfo: her words still serve this request.
func AnswerProblem(s local.Store, a Answer) error {
	d, err := read(s)
	if err != nil {
		return storeError(err)
	}
	replies := a.Options
	if len(replies) == 0 {
		replies = []string{""} // nothing offered: her reply sets nothing, said as the write says it
	}
	for _, a.Reply = range replies {
		dry := d
		dry.Events = slices.Clone(d.Events) // herAppend appends; heads it only reads
		if _, err = herAppend(s, a, &dry); err == nil {
			_, err = fits(dry)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// stands are the live names of key stand.name and the <v> of every live stand.variants.<v>.<field>.
func stands(d document) []string {
	set := map[string]bool{}
	for _, e := range live(d) {
		if e.Key == "stand.name" {
			set[e.Text] = true
		}
		if rest, ok := strings.CutPrefix(e.Key, "stand.variants."); ok {
			set[strings.SplitN(rest, ".", 2)[0]] = true
		}
	}
	delete(set, "")
	return slices.Sorted(maps.Keys(set))
}

// areas are her answer to key areas (the single-area answer none is ignored) and the areas of old live rows.
func areas(d document) []string {
	set := map[string]bool{}
	for _, e := range live(d) {
		if e.Key == "areas" {
			for _, a := range strings.Split(e.Text, ",") {
				set[strings.TrimSpace(a)] = true
			}
		}
		set[e.Area] = true
	}
	delete(set, "")
	delete(set, "none")
	return slices.Sorted(maps.Keys(set))
}

// knownScope is the membership check of a write: an unknown stand or area is refused naming the known ones and the door.
func knownScope(d document, w string) error {
	kind, n, _ := strings.Cut(w, ":")
	var names []string
	var door string
	switch kind + ":" {
	case scopeStand:
		names, door = stands(d), "write the stand's name first: a key row {key: stand.name, value: "+n+", source, scope: project} in your closing file (operator CLI: factory knowledge set stand.name --value "+n+" --source <source>)"
	case scopeArea:
		names, door = areas(d), "ask her: "+askDoor("areas")
	default:
		return nil
	}
	if slices.Contains(names, n) {
		return nil
	}
	known := "none"
	if len(names) > 0 {
		known = strings.Join(names, ", ")
	}
	return ScopeUnknown{fmt.Sprintf("%s is not known (known: %s); %s", inline(w), known, door)}
}

// ScopeUnknown is knownScope's refusal, typed so `free ask` can add its own door after knownScope's (spec r4 item 3).
type ScopeUnknown struct{ Text string }

func (e ScopeUnknown) Error() string { return e.Text }

// Scopes names the stands and areas of this project, sorted (the saver's check).
func Scopes(s local.Store) ([]string, error) {
	d, err := read(s)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range areas(d) { // "area:" sorts before "stand:", so the two sorted lists need no third sort
		out = append(out, scopeArea+n)
	}
	for _, n := range stands(d) {
		out = append(out, scopeStand+n)
	}
	return out, nil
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
	scopes := map[string]bool{}
	for _, e := range live(d) {
		if w := where(e); w != ScopeProject {
			scopes[w] = true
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
	if len(scopes) != 0 {
		lines = append([]string{areaLine(scopes)}, lines...)
	}
	for _, seq := range slices.Sorted(maps.Keys(d.skipped)) {
		lines = append(lines, fmt.Sprintf("skipped: set event %d names key %s, which knowledge-keys.yaml does not list", seq, inline(d.skipped[seq])))
	}
	lines = append(lines, unresolvedLines(d, "")...)
	text, err := fenced(s, strings.Join(lines, "\n"), ids)
	return text, ids, err
}

// fenced is the one printer of the data fence, its guidance and the knowledge_given line.
func fenced(s local.Store, body string, ids []string) (string, error) {
	body = s.RedactText(body)
	fence := dataFence(body)
	encoded, err := json.Marshal(ids)
	if err != nil {
		return "", err
	}
	table, _, err := loadTable(local.Store{Package: s.Package})
	if err != nil {
		return "", err
	}
	guidance := strings.Join(append(table.Guidance, ""), "\n")
	return fence + "text\n" + body + "\n" + fence + "\n" + guidance + "knowledge_given: " + string(encoded) + "\n", nil
}

// INDEX_LINE_CHARS is the index line's row-text cut, as measured in the U3 series r51-r53 (W-615LOQ).
const INDEX_LINE_CHARS = 110

// rowText is a key row "<key>: <value>" or a note's text, prefixed "(<scope>) " when it is not the project's.
func rowText(e Entry) string {
	text := e.Text
	if e.Key != "" {
		text = e.Key + ": " + text
	}
	if w := where(e); w != ScopeProject {
		text = "(" + w + ") " + text
	}
	return text
}

// Index is one line per live row in store order, the planner's table of contents (NK, K11); "" for an empty store.
func Index(s local.Store) (string, error) {
	d, err := read(s)
	if err != nil {
		return "", err
	}
	return index(s, d), nil
}

var lineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")

func index(s local.Store, d document) string {
	var lines []string
	for _, e := range live(d) {
		// redact the whole row before cutting: a cut inside a secret leaves a prefix no pattern matches (verdict finding 5).
		t := s.RedactText(rowText(e))
		cut := t
		if r := []rune(t); len(r) > INDEX_LINE_CHARS {
			cut = string(r[:INDEX_LINE_CHARS]) + "..."
		}
		// one line per row: a note with a line break would give two lines and a wrong count (P-NB1).
		cut = lineBreaks.Replace(cut)
		lines = append(lines, fmt.Sprintf("- %s: %s (%d bytes)", e.ID, cut, len(t)))
	}
	return s.RedactText(strings.Join(append(lines, unresolvedLines(d, "")...), "\n"))
}

// Rows is the text of the record's knowledge.md: every live row whole, same order as Index; "" for an empty store.
func Rows(s local.Store) (string, error) {
	d, err := read(s)
	if err != nil {
		return "", err
	}
	return s.RedactText(wholeRows(live(d))), nil
}

func wholeRows(entries []Entry) string {
	var lines []string
	for _, e := range entries {
		lines = append(lines, "- "+e.ID+": "+rowText(e))
	}
	return strings.Join(lines, "\n")
}

// Selected is the rights rows (a live key whose key-table row says source_must_be: person) and the live rows named
// in ids, whole, in the data fence; an id that is not live is reported in unknown, not refused.
func Selected(s local.Store, ids []string) (text string, shown, unknown []string, err error) {
	d, err := read(s)
	if err != nil {
		return "", nil, nil, err
	}
	if len(live(d)) == 0 {
		text, shown, err = ContextWithIDs(s)
		return text, shown, ids, err
	}
	return selected(s, d, ids)
}

func selected(s local.Store, d document, ids []string) (string, []string, []string, error) {
	all := live(d)
	known := map[string]bool{}
	for _, e := range all {
		known[e.ID] = true
	}
	var unknown []string
	for _, id := range ids {
		if !known[id] {
			unknown = append(unknown, id)
		}
	}
	shown := []string{}
	var chosen []Entry
	for _, e := range all {
		if e.Key != "" && d.rules.lookup(e.Key).Source == "person" || slices.Contains(ids, e.ID) {
			chosen = append(chosen, e)
			shown = append(shown, e.ID)
		}
	}
	if len(chosen) == 0 {
		return "", shown, unknown, nil
	}
	text, err := fenced(s, wholeRows(chosen), shown)
	return text, shown, unknown, err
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
