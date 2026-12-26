// card: L-379JGZ

// The second cleaning of a packed text (spec collect-skill 3.3): places and people, after clean. A wider mask is
// allowed, a leak is not.
package collect

import (
	"cmp"
	"fmt"
	"os"
	"os/user"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"factory/tools/local"
)

type person struct{ homes, names []string }

// whoami joins every source that answers: one that fails or is blank must not leave a name another source holds.
func whoami() person {
	var homes, names []string
	var full string
	if u, err := user.Current(); err == nil {
		homes, names, full = []string{u.HomeDir}, []string{u.Username}, u.Name
	}
	if home, err := os.UserHomeDir(); err == nil {
		homes = append(homes, home)
	}
	return identity(homes, append(names, os.Getenv("USER"), os.Getenv("LOGNAME"), os.Getenv("USERNAME")), full)
}

// identity drops blanks, repeats and volume roots; a home names its owner and DOMAIN\user names both.
func identity(homes, names []string, full string) (p person) {
	add := func(to *[]string, v string) {
		if v = strings.TrimSpace(v); v != "" && !slices.Contains(*to, v) {
			*to = append(*to, v)
		}
	}
	names = append(names, full)
	for _, w := range strings.Fields(full) { // a directory writes `Petrov, Ivan (QA)`
		names = append(names, strings.TrimFunc(w, unicode.IsPunct))
	}
	for _, h := range homes {
		if at := segments(h); at != nil {
			add(&p.homes, h)
			names = append(names, at[len(at)-1])
		}
	}
	for _, n := range names {
		for _, half := range strings.Split(n, `\`) {
			add(&p.names, half)
		}
	}
	return p
}

var driveRe = regexp.MustCompile(`^[A-Za-z]:$`)

// segments is a path cut at its separators, nil for a volume root: a rule for a root would hide every path.
func segments(path string) []string {
	at := strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' })
	if len(at) == 0 || len(at) == 1 && driveRe.MatchString(at[0]) {
		return nil
	}
	return at
}

const sep = `(?:[/\\]|%2f|%5c)+`

// spell is the pattern of a text in which each character may stand in its percent form, of either letter case, and a mark
// or a space as any other: a tool writes `anna.smith` as `anna-smith` in its folder names.
func spell(text string) string {
	var b strings.Builder
	space := false
	for _, r := range text {
		b.WriteString("(?:" + regexp.QuoteMeta(string(r)))
		for _, c := range []rune{r, unicode.ToLower(r), unicode.ToUpper(r)} {
			b.WriteString("|%" + strings.ReplaceAll(fmt.Sprintf("% x", string(c)), " ", "%"))
		}
		switch {
		case unicode.IsSpace(r): // a stored text may hold a line feed where the name held another space
			b.WriteString(`|[\p{P}\s]`)
		case unicode.IsPunct(r):
			b.WriteString(`|[\p{P} ]`)
		}
		b.WriteString(")")
		if space && unicode.IsSpace(r) { // word writes a run of spaces as one
			b.WriteString("?")
		}
		space = unicode.IsSpace(r)
	}
	return b.String()
}

type rule struct {
	re   *regexp.Regexp
	with string
}

// settle runs a rule's step until nothing changes: a match takes the character beside it, so one run passes over a
// neighbour.
func settle(v string, step func(string) string) string {
	for next := step(v); next != v; next = step(v) {
		v = next
	}
	return v
}

func (r rule) apply(v string) string { return r.re.ReplaceAllString(v, r.with) }

// upTo is the rest of a folder's name, spaces too, to a separator or a closing mark within 64 characters of the same line.
const upTo = `[^/\\\n]{0,63}?(` + sep + "|[\"`])"

// placeRule hides one folder in any separator and drive form. A name that goes on after it (`ann-marie`, `Anna Smith`) is
// another person's and goes with it; a letter or a digit right after it is another folder.
func placeRule(path, label string) (rule, bool) {
	at := segments(path)
	if at == nil {
		return rule{}, false
	}
	head := sep
	if driveRe.MatchString(at[0]) {
		letter := spell(at[0][:1])
		head, at = "(?:"+letter+spell(":")+"|"+sep+letter+")"+sep, at[1:]
	}
	for i := range at {
		at[i] = spell(at[i])
	}
	return rule{regexp.MustCompile("(?i)" + head + strings.Join(at, sep) + "(?:(" + sep + "|[\"`])|[^\\p{L}\\p{N}/\\\\\n]" + upTo +
		`|[^\p{L}\p{N}\s/\\][^\s/\\]*|(\s)|$)`), label + "${1}${2}${3}"}, true
}

// anyHome hides a home nobody told of, another person's too.
var anyHome = rule{regexp.MustCompile(`(?i)(?:[a-z](?::|%3a))?` + sep + "(?:" + spell("home") + "|" + spell("users") + ")" + sep +
	`(?:[^/\\\n]` + upTo + `|[^\s/\\]+)`), "<home>${1}"}

// pathOnly tells a name so short that it is hidden only in a path (R7); two characters of a script without spaces are not.
func pathOnly(name string) bool {
	n := utf8.RuneCountInString(name)
	return n < 2 || n == 2 && !strings.ContainsFunc(name, func(r rune) bool {
		return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Thai)
	})
}

// nameRule hides a name by its length in characters (R7): a short one only where it cannot be a common word's part.
func nameRule(name, label string) rule {
	before, after := "", ""
	if pathOnly(name) {
		before, after = `([/\\~]|%2f|%5c|%7e)`, `([^\p{L}\p{N}]|$)`
	} else if len(name) <= 4 && utf8.RuneCountInString(name) == len(name) { // %20 before a name is a border, though it ends in a digit
		before, after = `(^|%[0-9a-f]{2}|[^a-z0-9])`, `([^a-z0-9]|$)`
	}
	return rule{regexp.MustCompile("(?i)" + before + spell(name) + after), "${1}" + label + "${2}"}
}

var labelRe = regexp.MustCompile(`<secret>|\[masked\]|<project>|<home>|<user>`)

// outside applies a name rule between the labels only: a user called "user" must not mask its own label.
func outside(v string, r rule) string {
	var b strings.Builder
	at := 0
	for _, l := range labelRe.FindAllStringIndex(v, -1) {
		b.WriteString(r.apply(v[at:l[0]]) + v[l[0]:l[1]])
		at = l[1]
	}
	return b.String() + r.apply(v[at:])
}

// hider holds the rules of one pack; noName and shortName are what its print must tell the person.
type hider struct {
	s                 local.Store
	keep              []string
	places, names     []rule
	noName, shortName bool
}

// forms are a name as given and as our own steps leave it before a rule reads a text (3.3). For a name rule a left form
// that holds a label is not built: outside() never lets such a rule read a label, so it could only hide look-alike words.
func forms(s local.Store, name string, forName bool) []string {
	left := strings.TrimSpace(mask(s, local.Plain(name)))
	if left == "" || left == name || forName && labelRe.MatchString(left) {
		return []string{name}
	}
	return []string{name, left}
}

// newHider takes the factory's own words as keep: a user called like a gap must not rewrite that field.
func newHider(s local.Store, p person, keep []string) hider {
	h := hider{s: s, keep: keep, noName: len(p.names) == 0}
	placed := [][2]string{{s.Project, "<project>"}}
	for _, home := range p.homes {
		placed = append(placed, [2]string{home, "<home>"})
	}
	for _, at := range placed {
		for _, form := range forms(s, at[0], false) {
			if r, ok := placeRule(form, at[1]); ok {
				h.places = append(h.places, r)
			}
		}
	}
	h.places = append(h.places, anyHome)
	named := [][2]string{}
	for _, n := range p.names {
		h.shortName = h.shortName || pathOnly(n)
		for _, form := range forms(s, n, true) {
			named = append(named, [2]string{form, "<user>"})
		}
	}
	if at := segments(s.Project); at != nil {
		for _, form := range forms(s, at[len(at)-1], true) {
			named = append(named, [2]string{form, "<project>"})
		}
	}
	slices.SortStableFunc(named, func(a, b [2]string) int {
		return cmp.Compare(utf8.RuneCountInString(b[0]), utf8.RuneCountInString(a[0]))
	})
	for _, n := range named {
		h.names = append(h.names, nameRule(n[0], n[1]))
	}
	return h
}

// text is one string of a record as the pack may carry it; one that cannot be cleaned is hidden whole.
func (h hider) text(v string) string {
	if _, err := time.Parse(time.RFC3339, v); err == nil || slices.Contains(h.keep, v) {
		return v
	}
	v, err := clean(h.s, local.Plain(v))
	if err != nil {
		return local.Mask
	}
	for _, r := range h.places {
		v = settle(v, r.apply)
	}
	for _, r := range h.names {
		v = settle(v, func(v string) string { return outside(v, r) })
	}
	if h.s.Check(v) != nil {
		return local.Mask
	}
	return v
}
