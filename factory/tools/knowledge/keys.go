// card: C3-6, A49
package knowledge

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"factory/tools/local"
)

// Only the installed package supplies defaults and supported fields.
// An observed value is inert text. It never authorizes or invokes a tool.
type keyRule struct {
	Key     string   `json:"key"`
	Default string   `json:"default"`
	Absent  string   `json:"absent_means"`
	Asked   string   `json:"asked_when"`
	Source  string   `json:"source_must_be"`
	Since   int      `json:"since"`
	Readers []string `json:"readers"`
	Fields  []string `json:"observed_fields"`
	// A value that starts with this prefix is a place and is checked as one (data, not a key-name branch).
	PlacePrefix string `json:"place_prefix"`
}

// keyTable is the file; Pending maps a reader absent from this tree to the
// card that brings it (the walk reports it NotBuilt, never as a finding).
type keyTable struct {
	Version int               `json:"version"`
	Keys    []keyRule         `json:"keys"`
	Pending map[string]string `json:"pending_readers"`
	// Guidance is printed after the knowledge fence by every printer of it (F-h): data, never a code string.
	Guidance []string `json:"guidance"`
}

type rules map[string]keyRule

func loadRules(s local.Store) (rules, error) {
	_, result, err := loadTable(s)
	return result, err
}

func loadTable(s local.Store) (raw keyTable, result rules, err error) {
	if s.Package == "" {
		return raw, nil, errors.New("missing package for knowledge defaults")
	}
	root, err := os.OpenRoot(s.Package)
	if err != nil {
		return raw, nil, keysDefect(err.Error())
	}
	defer func() { err = errors.Join(err, root.Close()) }()
	found, err := local.PackageData(root, "data/knowledge-keys.yaml", &raw)
	if err != nil {
		// A PackageData error already names the file (rereview5 F2b).
		return raw, nil, local.PackageDefect(err.Error())
	}
	if !found {
		return raw, nil, keysDefect("missing")
	}
	if raw.Version != 1 {
		return raw, nil, keysDefect("not a version 1 key table")
	}
	result = rules{}
	for _, row := range raw.Keys {
		if !row.valid() || result[row.Key].Key != "" {
			return raw, nil, keysDefect("invalid or duplicate key row")
		}
		result[row.Key] = row
	}
	if p := result["ticket_prefix"]; p.Source != "person" || len(p.Default) > 16 {
		return raw, nil, keysDefect("invalid ticket_prefix row")
	}
	for reader, card := range raw.Pending {
		if strings.TrimSpace(card) == "" || strings.TrimSpace(reader) == "" {
			return raw, nil, keysDefect("pending reader " + reader + " needs a card")
		}
	}
	return raw, result, raw.checkGuidance()
}

func (t keyTable) checkGuidance() error {
	for _, line := range t.Guidance {
		if strings.TrimSpace(line) == "" || strings.ContainsAny(line, "\r\n") {
			return keysDefect("a guidance line is blank or holds a line break")
		}
	}
	return nil
}

// keysDefect: the table is digest-pinned package data, so a bad one is a bad release (F4);
// it names the file, so it takes only a text that does not.
func keysDefect(problem string) error {
	return local.PackageDefect("data/knowledge-keys.yaml: " + problem)
}

func (r keyRule) valid() bool {
	if r.Key == "" || r.Default == "" || r.Absent == "" || r.Asked == "" || r.Since != 1 || len(r.Readers) == 0 {
		return false
	}
	return r.Source == "person" || r.Source == "any"
}

func (rs rules) lookup(name string) keyRule {
	key, _, _ := strings.Cut(name, ".")
	return rs[key]
}

// A wildcard spans one nonempty variant name, never a nested field.
func matchesField(pattern, field string) bool {
	prefix, suffix, wild := strings.Cut(pattern, "*")
	if !wild {
		return pattern == field
	}
	value, ok := strings.CutPrefix(field, prefix)
	if !ok {
		return false
	}
	value, ok = strings.CutSuffix(value, suffix)
	return ok && value != "" && !strings.Contains(value, ".") && strings.IndexFunc(value, unicode.IsControl) < 0
}

// placeValue: a value in the row's place form is a document place, which only the person changes.
func (r keyRule) placeValue(value string) bool {
	return r.PlacePrefix != "" && strings.HasPrefix(value, r.PlacePrefix)
}

// permits: byPerson waives only the person-source refusal and the place refusal, never the field and value rules (F11).
func (r keyRule) permits(name, value string, byPerson bool) bool {
	if !byPerson && (r.placeValue(value) || r.Source != "any") {
		return false
	}
	if len(r.Fields) == 0 {
		return name == r.Key
	}
	_, field, _ := strings.Cut(name, ".")
	for _, allowed := range r.Fields {
		if matchesField(allowed, field) {
			return true
		}
	}
	return false
}

// Answers reads the request record's question and her reply; free sets it (a binary without free leaves nil, and every
// person row is then skipped, F3). Knowledge cannot import free.
var Answers func(s local.Store, task string, n int) (AnsweredQuestion, error)

// AnsweredQuestion is a question with its key, its offered options and her replies in order.
type AnsweredQuestion struct {
	Key, Scope string
	Options    []string
	Replies    []string
}

// personProblem is why a person row is not her recorded answer ("" when it is): the request and its question exist,
// the key and scope are the question's, and its value is her last reply that is an offered option (r2 R2).
func personProblem(s local.Store, row keyRule, ev event, cache map[string]AnsweredQuestion) string {
	m := answerRe.FindStringSubmatch(ev.Source)
	n, err := strconv.Atoi(m[2])
	if err != nil { // go-errcheck: a number past int names no question, so the row is not her recorded answer
		return fmt.Sprintf("its question number %s cannot be read (%v)", m[2], err)
	}
	if !row.permits(ev.Key, ev.Value, true) {
		return "its value is not allowed for this key"
	}
	if Answers == nil {
		return "answers cannot be checked in this build"
	}
	q, ok := cache[ev.Source]
	if !ok {
		if q, err = Answers(s, m[1], n); err != nil {
			return err.Error()
		}
		cache[ev.Source] = q
	}
	if q.Scope == "" {
		q.Scope = ScopeProject
	}
	last := ""
	for _, r := range q.Replies {
		r = strings.TrimSpace(r)
		if slices.Contains(q.Options, r) {
			last = r
		}
	}
	switch {
	case q.Key != ev.Key:
		return "the question names another key"
	case q.Scope != where(*ev.observation()):
		return "the question names another scope"
	case last != ev.Value:
		return "her reply to the question is not this value"
	}
	return ""
}

func checkKeys(s local.Store, d *document) error {
	var rs rules
	cache := map[string]AnsweredQuestion{}
	for _, ev := range d.Events {
		if ev.Kind != "set" {
			continue
		}
		if rs == nil {
			var err error
			if rs, err = loadRules(s); err != nil {
				return err
			}
		}
		if err := checkSet(s, d, rs.lookup(ev.Key), ev, cache); err != nil {
			return err
		}
	}
	d.rules = rs
	return nil
}

// checkSet is checkKeys for one set event, split out for go-cognitive: a stray key and a person row that is not her answer
// are noted on d, a session row its key does not permit refuses the file.
func checkSet(s local.Store, d *document, row keyRule, ev event, cache map[string]AnsweredQuestion) error {
	switch {
	case row.Key == "":
		// One stray key must not take the whole file down (G2 finding 6): skip the event, say so in the context.
		d.skipped = noted(d.skipped, ev.Seq, ev.Key)
	case ev.By == "person":
		// A forged person row never bricks the store: it is skipped and printed (P13, F3).
		if why := personProblem(s, row, ev, cache); why != "" {
			d.unresolved = noted(d.unresolved, ev.Seq, why)
		}
	case !row.permits(ev.Key, ev.Value, false):
		return fileDoor(ev.Seq, fmt.Sprintf("key %s is protected or its value is not allowed", inline(ev.Key)))
	}
	return nil
}

// noted is m with seq -> text, made on first use.
func noted(m map[int]string, seq int, text string) map[int]string {
	if m == nil {
		m = map[int]string{}
	}
	m[seq] = text
	return m
}

// No story selects a project's common rows. A requested scope overrides the project's observation separately for
// each field.
func selectValues(d document, key, w string) map[string]Entry {
	result := map[string]Entry{}
	for _, e := range live(d) {
		if e.Key != key && !strings.HasPrefix(e.Key, key+".") {
			continue
		}
		if where(e) == w || where(e) == ScopeProject && where(result[e.Key]) == ScopeProject {
			result[e.Key] = e
		}
	}
	return result
}

func (e Entry) clause() string {
	origin := "source: " + inline(e.Source)
	if w := where(e); w != ScopeProject {
		origin += ", scope: " + inline(w)
	}
	return inline(e.Text) + " (" + origin + ")"
}

func inline(s string) string {
	if strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return fmt.Sprintf("%q", s)
	}
	return s
}

func renderValue(d document, row keyRule, key, w string) string {
	values := selectValues(d, key, w)
	if len(values) == 0 {
		return fmt.Sprintf("default: %s (absent_means: %s)", row.Default, row.Absent)
	}
	if entry, ok := values[key]; ok {
		return entry.clause()
	}
	var clauses []string
	for k, e := range values {
		clauses = append(clauses, inline(strings.TrimPrefix(k, key+"."))+": "+e.clause())
	}
	sort.Strings(clauses)
	return strings.Join(clauses, "; ")
}

func staleTarget(d document, id, scope string) (Entry, error) {
	w := scope
	if w == "" {
		w = ScopeProject
	}
	var levels []string
	for _, e := range live(d) {
		if e.ID == id && (scope == "" || where(e) == scope) {
			return e, nil
		}
		if e.Key != id {
			continue
		}
		if where(e) == w {
			return e, nil
		}
		levels = append(levels, fmt.Sprintf("%q", where(e)))
	}
	if len(levels) != 0 {
		return Entry{}, fmt.Errorf("no live value in this scope, available levels: %s", strings.Join(levels, ", "))
	}
	return Entry{}, fmt.Errorf("no live entry for %q", id)
}

// PackageReaders returns each reader a key names or a pending mark lists,
// with the card that will bring it ("" when it is not pending), and the set
// of readers a key names. A schema field may name a reader no key does
// (grounding), so the table lists it in pending_readers; the named set lets
// the walk refuse a mark that no key and no field names any more. It does not
// open a project, read a knowledge value or grant any right.
func PackageReaders(pkg string) (readers map[string]string, named map[string]bool, err error) {
	table, defs, err := loadTable(local.Store{Package: pkg})
	if err != nil {
		return nil, nil, err
	}
	readers, named = map[string]string{}, map[string]bool{}
	for _, entry := range defs {
		for _, reader := range entry.Readers {
			readers[reader], named[reader] = table.Pending[reader], true
		}
	}
	maps.Copy(readers, table.Pending)
	return readers, named, nil
}

// errNotAnswerKey is answerSets' verdict on a name the table has no row for or its row does not permit; its callers put the
// name in front.
var errNotAnswerKey = errors.New("is not a key or value her answer can set")

// answerSets is the one statement of "her answer can set ev.Key" (re-review 2 R1: a second statement listed work_root and
// offered a re-ask that could never work): the row exists, permits the name from her, the store takes the name (re-review 3 F1:
// a masked or non-UTF-8 name passed the gate and failed the write) and her set event passes validate.
func (rs rules) answerSets(s local.Store, ev event) error {
	if row := rs.lookup(ev.Key); row.Key == "" || !row.permits(ev.Key, ev.Value, true) {
		return errNotAnswerKey
	}
	if err := valid(s, "--key", ev.Key); err != nil {
		return err
	}
	return ev.validate()
}

// answerSet is her set event of name before she answers: the value is a stand-in, since validate reads only that it is not
// empty and an offered option never is (CheckOptions), and permits reads no value of hers.
func answerSet(name string) event {
	return event{Kind: "set", Key: name, Value: "<option>", By: "person"}
}

// nameForm is a field pattern as a person reads it: `*` copied literally would store a variant named `*` (Q3 of t-10302PGG).
func nameForm(field string) string { return strings.ReplaceAll(field, "*", "<name>") }

// settable is every name her answer can set, sorted: each row's name and its fields in nameForm, kept when answerSets
// passes (a bare row name with fields is refused, re-review N2; work_root, re-review 2 R1).
func (rs rules) settable(s local.Store) []string {
	var out []string
	for _, r := range rs {
		for i, name := range append([]string{r.Key}, r.Fields...) {
			if i > 0 {
				name = r.Key + "." + nameForm(name)
			}
			if rs.answerSets(s, answerSet(name)) == nil {
				out = append(out, name)
			}
		}
	}
	slices.Sort(out)
	return out
}

// KeyState is what `free ask --key` and the answer turn need of a key in one slot: whether only her answer sets it, the live row
// of hers there (id, source and value; "" when none) and Problem, a reason her answer could not set it here ("" when none).
type KeyState struct {
	Person                  bool
	Answered, Source, Value string
	Problem                 string
}

// StoreError is KeyInfo's unreadable store: Why is the store's text up to its first "; ", since the door after it (move it
// aside) is the operator's, not a stage's (re-review N4). It is no problem of the key, so whether a key was set is unknown.
type StoreError struct{ Why string }

func (e StoreError) Error() string { return e.Why }

// storeError is a read failure of the store as a StoreError, for KeyInfo and AnswerProblem alike.
func storeError(err error) StoreError {
	why, _, _ := strings.Cut(err.Error(), "; ")
	return StoreError{Why: why}
}

// KeyInfo reads a key for a slot. A name the key table does not know is an error listing the table's keys (a launched stage
// cannot take the operator door). An unreadable store is a StoreError with Person still filled: the question is still asked
// (F4). An unknown stand or area is a Problem, a reason of the row (F3).
func KeyInfo(s local.Store, key, scope string) (KeyState, error) {
	rs, err := loadRules(s)
	if err != nil {
		return KeyState{}, err
	}
	// a refusal lists the keys her answer can set, the move left to the stage (RULES: Refusals and doors)
	if err = rs.answerSets(s, answerSet(key)); errors.Is(err, errNotAnswerKey) {
		return KeyState{}, fmt.Errorf("%s is not a key the factory knows; the keys are: %s", inline(key), strings.Join(rs.settable(s), ", "))
	} else if err != nil {
		return KeyState{}, fmt.Errorf("%w; the keys are: %s", err, strings.Join(rs.settable(s), ", "))
	}
	st := KeyState{Person: rs.lookup(key).Source == "person"}
	d, err := read(s)
	if err != nil {
		return st, storeError(err) // the Lead's N1(b) ruling: an error, never a Problem
	}
	if err = knownScope(d, scope); err != nil {
		st.Problem = fmt.Sprintf("%s is not known yet; her answer sets %s only once it is (%v)", scope, key, err)
	}
	for _, e := range live(d) {
		if e.Key == key && e.By == "person" && where(e) == scope {
			st.Answered, st.Source, st.Value = e.ID, e.Source, e.Text
		}
	}
	return st, nil
}
