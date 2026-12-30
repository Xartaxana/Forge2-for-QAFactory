// card: L-379JGZ

// The pack verb (spec collect-skill 2 and 3.4): what the factory recorded in this project, cleaned, in one new file that
// the person sends. A record that cannot be read is named and the rest is packed.
package collect

import (
	"bytes"
	"cmp"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"factory/tools/changes"
	"factory/tools/journal"
	"factory/tools/local"
	pagescheck "factory/tools/pages_check"
	"factory/tools/paths"
	freerows "factory/tools/rows"
)

// packFile is the closed list of what a pack carries: a field of a record that is not here never leaves the project.
type packFile struct {
	Schema    string        `json:"schema"`
	About     string        `json:"about"`
	Version   string        `json:"factory_version"`
	Project   string        `json:"project"`
	MadeAt    string        `json:"made_at"`
	From      string        `json:"from"`
	To        string        `json:"to"`
	Questions string        `json:"questions"`
	LeftOut   int           `json:"left_out"`
	Findings  []packFinding `json:"findings"`
	Words     []packWords   `json:"words"`
	Paths     []packPath    `json:"paths"`
	Doubt     []packDoubt   `json:"doubt"`
	Return    []packReturn  `json:"return"`
	// Requests is absent when the free requests could not be counted: never an empty list then.
	Requests *[]RequestRow `json:"requests,omitempty"`
}

// RequestRow is one free request's numbers (spec collect-phase4 2.1): no text of the project in it.
type RequestRow struct {
	Request string      `json:"request"`
	Route   string      `json:"route"`
	Stages  []StageTime `json:"stages"`
	Returns int         `json:"returns"`
	Price   []Money     `json:"price"`
	Gaps    []string    `json:"gaps"`
}

// StageTime is one stage of a request: Open counts the hand-outs with no end, Seconds holds the ended ones.
type StageTime struct {
	Stage   string `json:"stage"`
	Handed  int    `json:"handed"`
	Seconds int64  `json:"seconds"`
	Open    int    `json:"open"`
}

// Money is the known part of a price in one currency, as decimal texts.
type Money struct {
	Currency string `json:"currency"`
	From     string `json:"from"`
	To       string `json:"to"`
}

// The words of what keeps a request's numbers from being whole.
const (
	GapNoRates          = "no_rates"
	GapRatesUncorrected = "rates_uncorrected"
	GapUnmeasured       = "unmeasured"
	GapPriceIncomplete  = "price_incomplete"
	GapRecordUnread     = "stage_record_unread"
	GapStageOpen        = "stage_open"
	GapJournalPartly    = "journal_partly_read"
)

// RequestGaps is the closed list of them.
var RequestGaps = []string{GapNoRates, GapRatesUncorrected, GapUnmeasured, GapPriceIncomplete, GapRecordUnread, GapStageOpen, GapJournalPartly}

// Requests counts the free requests; note is not empty when the rate correction could not be used. The program wires
// dashboard.Requests here, as dashboard imports collect. nil: no counter.
var Requests func(local.Store) (rows []RequestRow, note string, err error)

// wordRe, currencyRe and decimalRe are the forms a route or stage word, a currency and an amount may have at this boundary.
var (
	wordRe     = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	currencyRe = regexp.MustCompile(`^[A-Z]{3}$`)
	decimalRe  = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
)

type packFinding struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Version string `json:"factory_version"`
	At      string `json:"at"`
}

type packWords struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type packPath struct {
	Name    string `json:"name"`
	Steps   []Step `json:"steps"`
	Version string `json:"factory_version"`
	At      string `json:"at"`
}

type packDoubt struct {
	Name string `json:"name"`
	doubtRow
}

type packReturn struct {
	Name string `json:"name"`
	returnRow
}

const about = "What the light test factory recorded about itself in this project, for the factory's developers. Nothing has been sent. Before you send this file you may change any text between quotes, or delete whole rows."

// gathering is one pack being read: its file, and what the print must name.
type gathering struct {
	s                     local.Store
	h                     hider
	file                  packFile
	rel                   string // collect/, below the project
	tracked               []string
	stamps, theirs, lefts []string
	counted               []string // the print lines of the requests
}

func pack(s local.Store, questions string, p person, out io.Writer) error {
	rel, err := paths.WorkRel(s.Project, s.Work, "collect")
	if err != nil {
		return err
	}
	tracked, trackedErr := changes.Tracked(s.Project, rel) // the one git call, before any record is read
	entries, err := list(s, "")                            // a link in collect's own place could take no pack
	if err != nil {
		return err
	}
	g := &gathering{s: s, h: newHider(s, p, ownWords(s)), rel: rel, tracked: tracked}
	g.file = packFile{Schema: "collect-pack/1", About: about, Version: s.Version, MadeAt: time.Now().UTC().Format(time.RFC3339),
		Questions: cut(g.h.text(cmp.Or(questions, "not_said"))),
		Findings:  []packFinding{}, Words: []packWords{}, Paths: []packPath{}, Doubt: []packDoubt{}, Return: []packReturn{}}
	g.records()
	g.requests()
	for _, name := range entries {
		if !slices.Contains([]string{"findings", "words", "paths", "doubt", "return", "pack", "project.txt", "project.txt.lock", ".gitignore"}, name) {
			g.leave(g.shown(name), "unknown to the pack")
		}
	}
	g.file.LeftOut = len(g.lefts) + len(g.theirs)
	if len(g.stamps) > 0 {
		g.file.From, g.file.To = slices.Min(g.stamps), slices.Max(g.stamps)
	}
	// The number comes after every record is read: a pack refused before this point makes none.
	if g.file.Project, err = projectNumber(s); err != nil {
		return err
	}
	b, err := encode(g.file)
	if err != nil {
		return err
	}
	name, err := create(s, "pack", "-"+g.file.Project+".json", b)
	if err != nil {
		return err
	}
	return g.print(out, trackedErr, rel+strings.TrimPrefix(name, "collect"))
}

// ownWords are the values the second cleaning must keep, whatever the person is called.
func ownWords(s local.Store) []string {
	words := slices.Concat(kinds, gaps, RequestGaps, []string{"other", "unknown", s.Version, "answered", "declined", "not_asked", "not_said"})
	if table, err := freerows.FreeStagesIn(s.Package); err == nil {
		for _, row := range table {
			words = append(append(words, row.ID), row.RunsOn...)
		}
	}
	index, err := pagescheck.ReadIndex(s.Package)
	if err != nil {
		return words // the ids then go through the mask like any text, and the pack goes on
	}
	for _, a := range index.Actions {
		words = append(words, a.ID)
	}
	for _, page := range index.Pages {
		words = append(words, page.ID)
	}
	return words
}

// requests puts the section into the file and keeps its print lines; what cannot be counted leaves the section out.
func (g *gathering) requests() {
	rows, note, err := []RequestRow(nil), "", errors.New("no counter in this program")
	if Requests != nil {
		rows, note, err = Requests(g.s)
	}
	if err != nil {
		g.counted = []string{"Requests: not counted (" + g.shown(err.Error()) + ")."}
		return
	}
	list, partly, alien := []RequestRow{}, 0, 0
	for _, r := range rows {
		if !journal.ValidRequest(r.Request) {
			alien++
			continue
		}
		g.sift(&r)
		if len(r.Gaps) > 0 {
			partly++
		}
		list = append(list, r)
	}
	g.file.Requests = &list
	line := fmt.Sprintf("Requests: %d, with the route, stage times, returns and price of each", len(list))
	if partly > 0 {
		line += fmt.Sprintf("; %d of them not measured whole", partly)
	}
	if alien > 0 {
		line += fmt.Sprintf("; %d left out: an id the factory did not write", alien)
	}
	g.counted = []string{line + "."}
	if note != "" {
		g.counted = append(g.counted, "Prices use the package's rates alone: the rate correction file of the dashboard could not be read.")
	}
}

// sift keeps only the factory's own forms in a row, then cleans it. The id, the currencies and the amounts, checked by
// form, skip the hider: it would mask what spells a project's folder (a folder usd would merge its USD with another's EUR).
func (g *gathering) sift(r *RequestRow) {
	form := func(v *string) {
		if !wordRe.MatchString(*v) {
			*v = "other"
		}
	}
	form(&r.Route)
	for i := range r.Stages {
		form(&r.Stages[i].Stage)
	}
	for i, gap := range r.Gaps {
		if !slices.Contains(RequestGaps, gap) {
			r.Gaps[i] = "other"
		}
	}
	money := []Money{}
	for _, m := range r.Price {
		switch {
		case currencyRe.MatchString(m.Currency) && decimalRe.MatchString(m.From) && decimalRe.MatchString(m.To):
			money = append(money, m)
		case !slices.Contains(r.Gaps, GapPriceIncomplete):
			r.Gaps = append(r.Gaps, GapPriceIncomplete)
		}
	}
	id := r.Request
	r.Price = slices.Clone(money)
	g.clean(reflect.ValueOf(r).Elem())
	r.Request = id
	for i, m := range money {
		r.Price[i].Currency, r.Price[i].From, r.Price[i].To = m.Currency, m.From, m.To
	}
}

// records reads the five kinds; each row says what makes it a record the factory wrote.
func (g *gathering) records() {
	take(g, "findings", ".json", maxFinding, &g.file.Findings, func(r *packFinding, b []byte) bool { return json.Unmarshal(b, r) == nil && r.Text != "" })
	take(g, "words", "-request.txt", maxInput, &g.file.Words, func(r *packWords, b []byte) bool { r.Text = string(b); return true })
	take(g, "paths", ".json", maxFinding, &g.file.Paths, func(r *packPath, b []byte) bool { return json.Unmarshal(b, r) == nil && len(r.Steps) > 0 })
	take(g, "doubt", ".json", maxFinding, &g.file.Doubt, func(r *packDoubt, b []byte) bool { return json.Unmarshal(b, r) == nil && r.RequestMasked != "" })
	take(g, "return", ".json", maxFinding, &g.file.Return, func(r *packReturn, b []byte) bool {
		return json.Unmarshal(b, r) == nil && r.Stage != "" && len(r.Problems) > 0
	})
}

// take reads one kind's folder into its list; what it cannot take is named and stays where it is.
func take[T any](g *gathering, dir, tail string, limit int64, into *[]T, read func(row *T, b []byte) bool) {
	names, err := list(g.s, dir)
	if err != nil {
		g.leave(dir, g.shown(local.Cause(err)))
		return
	}
	form := regexp.MustCompile(`^[0-9]{8}T[0-9]{6}Z-[0-9]{1,9}` + regexp.QuoteMeta(tail) + `$`)
	for _, name := range names {
		if !form.MatchString(name) {
			g.leave(dir+"/"+g.shown(name), "not a record name")
			continue
		}
		// Words that git holds may be another person's (ruling Q1): only the sender's own leave.
		if dir == "words" && slices.Contains(g.tracked, g.rel+"/words/"+name) {
			g.theirs = append(g.theirs, g.shown(name))
			continue
		}
		b, err := g.s.ReadBounded("collect/"+dir+"/"+name, limit)
		if err == nil && !plain(string(b)) {
			err = errors.New("not UTF-8 text without NUL")
		}
		var row T
		if err == nil && !read(&row, b) {
			err = errors.New("not a record the factory wrote")
		}
		if err != nil {
			g.leave(dir+"/"+name, g.shown(local.Cause(err)))
			continue
		}
		fields := reflect.ValueOf(&row).Elem()
		g.clean(fields)
		fields.FieldByName("Name").SetString(name)
		*into = append(*into, row)
		stamp, _, _ := strings.Cut(name, "-")
		g.stamps = append(g.stamps, stamp)
	}
}

// clean puts every string of a row through the second cleaning, so a field added to a row cannot be forgotten; an absent
// list becomes an empty one.
func (g *gathering) clean(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		v.SetString(g.h.text(v.String()))
	case reflect.Struct:
		for i := range v.NumField() {
			g.clean(v.Field(i))
		}
	case reflect.Slice:
		if v.IsNil() {
			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
		}
		for i := range v.Len() {
			g.clean(v.Index(i))
		}
	}
}

// shown is a text from outside as the print may carry it, on one line: a file's name must not forge a line of its own.
func (g *gathering) shown(v string) string { return strings.ReplaceAll(g.h.text(v), "\n", " ") }

func (g *gathering) leave(name, reason string) {
	g.lefts = append(g.lefts, "Left out: collect/"+name+" ("+reason+")")
}

// projectNumber is the random number that tells two projects' packs apart. It is made once, under the lock, and a file
// in any other form is refused: a new number made silently would count one project twice.
func projectNumber(s local.Store) (number string, err error) {
	const name = "collect/project.txt"
	if err = ignore(s); err != nil {
		return "", err
	}
	err = s.Locked(name, func() error {
		b, err := s.ReadBounded(name, 64)
		if errors.Is(err, os.ErrNotExist) {
			number = strings.ToLower(rand.Text())
			return s.Create(name, []byte(number+"\n"))
		}
		if number = strings.TrimSpace(string(b)); err != nil || !numberRe.MatchString(number) {
			return errors.New(name + " holds no project number: delete that file and run factory collect pack again; a new number is made")
		}
		return nil
	})
	return number, err
}

var numberRe = regexp.MustCompile(`^[a-z2-7]{26}$`)

// encode is the pack's bytes: letters and <, >, & stay readable for the person who checks the file.
func encode(p packFile) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	err := enc.Encode(p)
	return b.Bytes(), err
}

func count(n int, one string) string {
	if n != 1 {
		one += "s"
	}
	return fmt.Sprintf("%d %s", n, one)
}

// print tells what the pack took and left, and what git already holds; an unknown is said as unknown.
func (g *gathering) print(out io.Writer, trackedErr error, written string) error {
	f := g.file
	lines := []string{"Packed: " + strings.Join([]string{count(len(f.Findings), "finding"), count(len(f.Words), "word"),
		count(len(f.Paths), "path"), count(len(f.Doubt), "doubt"), count(len(f.Return), "return")}, ", ") + "."}
	lines = append(lines, g.counted...)
	lines = append(lines, g.lefts[:min(len(g.lefts), 20)]...)
	if len(g.lefts) > 20 {
		lines = append(lines, fmt.Sprintf("Left out: and %d more", len(g.lefts)-20))
	}
	switch {
	case trackedErr != nil:
		line := "Could not check whether collect files are already in this project's repository (" + g.shown(trackedErr.Error()) + ")."
		if len(f.Words) > 0 {
			line += " If records of other people can reach this folder, some of the packed words may be theirs: read them."
		}
		lines = append(lines, line)
	case len(g.tracked) == 0:
		lines = append(lines, "No collect file is in this project's repository.")
	default:
		lines = append(lines, "Already in this project's repository: "+count(len(g.tracked), "file")+" of "+g.rel+
			". Nothing in the repository was changed; whether to take them out is the person's decision.")
	}
	if len(g.theirs) > 0 {
		lines = append(lines, "Of them words, left out of the file because they may be another person's: "+strings.Join(g.theirs, ", "))
	}
	if b, err := g.s.ReadBounded("collect/.gitignore", 64); err != nil || strings.TrimSpace(string(b)) != "*" {
		lines = append(lines, "The ignore file of "+g.rel+" is not the factory's own (`*`), so git may show these records: look before you commit.")
	}
	if g.h.noName {
		lines = append(lines, "Your user name could not be read, so it is not masked: look for it in the file.")
	}
	if g.h.shortName {
		lines = append(lines, "Your user name is too short to mask everywhere: look for it in the file.")
	}
	lines = append(lines, "File: "+written, "Nothing was sent: read the file, then send it yourself if you wish.")
	_, err := fmt.Fprintln(out, strings.Join(lines, "\n"))
	return err
}
