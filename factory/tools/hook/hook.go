// card: L-343JGZ (node N1b-2)

// Package hook is the command a harness runs before each tool call (`factory hook --point <id> --profile <id>`). It reads the
// call's event from stdin, decides whether the call belongs to factory work (bind.go) and, on a bound call, refuses product
// writes, factory-state writes, person-only commands, a spawn under env and secrets in text, each with a door: a sentence that
// says what to do instead. It exits 0 (allow, silent) or 2 (refuse), never another code, and writes only to stderr. The tool
// kinds, field names, dialects and lists come from data rows; no harness, tool or shell name is in this code (axis 8).
package hook

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	hostadapter "factory/tools/host_adapter"
	"factory/tools/knowledge"
	"factory/tools/opened"
	"factory/tools/paths"
)

// The two exits a host reads.
const (
	Allow  = 0
	Refuse = 2
)

// Usage is the command's form, read by cmd's table.
const Usage = "hook --point outward_write|secrets --profile <id>"

// marker heads every stderr line the hook writes: the probe reads a refusal's text for it.
const marker = "light-factory refused: "

// Args is the parsed command line.
type Args struct{ Point, Profile string }

// usageError is a shape refusal: exit 2 like every refusal of the hook, with the marker.
type usageError struct{ text string }

func (e usageError) Error() string { return marker + e.text + "; use factory " + Usage }
func (usageError) ExitCode() int   { return Refuse }

// judges are the points this command serves, each its own judgment (the other hook rows are not served here).
var judges = map[string]func(*judgment, hostadapter.Call) string{
	"outward_write": (*judgment).outwardWrite,
	"secrets":       (*judgment).secrets,
}

// CheckArgs is the one parser of the command line: both flags once, each with a value, a served point.
func CheckArgs(args []string) error {
	_, err := ParseArgs(args)
	return err
}

// ParseArgs is the parse CheckArgs judges, read again by the row that runs.
func ParseArgs(args []string) (a Args, err error) {
	for i := 0; i < len(args); i += 2 {
		var into *string
		switch args[i] {
		case "--point":
			into = &a.Point
		case "--profile":
			into = &a.Profile
		}
		if into == nil || *into != "" || i+1 >= len(args) || args[i+1] == "" {
			return a, usageError{"expected --point and --profile once each, with a value"}
		}
		*into = args[i+1]
	}
	if judges[a.Point] == nil || a.Profile == "" {
		return a, usageError{"expected --point outward_write|secrets and --profile <id>"}
	}
	return a, nil
}

// Run is the hook: it returns Allow, or Refuse after writing its door to errw. Every unreadable input refuses, bound or not;
// a panic is recovered into the same refusal (fix 3: a harness reads any other code as an error that lets the call through).
func Run(pkg string, a Args, in io.Reader, errw io.Writer) (code int) {
	defer func() {
		if r := recover(); r != nil {
			code = refuse(errw, fmt.Sprintf("the factory's hook failed (%v): name the call in your answer; the operator reinstalls (START.md)", r))
		}
	}()
	if door := decide(pkg, a, in); door != "" {
		return refuse(errw, door)
	}
	return Allow
}

// refuse writes the door, every line headed by the marker, and returns Refuse whatever the write does.
func refuse(w io.Writer, door string) int {
	lines := strings.Split(strings.TrimSpace(door), "\n")
	if _, err := io.WriteString(w, marker+strings.Join(lines, "\n"+marker)+"\n"); err != nil {
		return Refuse // a closed stderr still refuses
	}
	return Refuse
}

// judgment is one bound call's context.
type judgment struct {
	world
	b   binding
	cwd string
}

func decide(pkg string, a Args, in io.Reader) string {
	data, readErr := io.ReadAll(io.LimitReader(in, hostadapter.MaxEvent+1))
	w, err := open(pkg, a.Profile)
	var re readError
	if errors.As(err, &re) {
		return w.unreadable(re.what, re.err)
	}
	if readErr != nil {
		return w.unreadable("the call's event", readErr)
	}
	c, err := hostadapter.Event(w.hook, data)
	if err != nil {
		return w.unreadable("the call's event", err)
	}
	b, err := bind(w.s, c.Session)
	if err != nil {
		return w.unreadable("the request journal", err)
	}
	if b.kind == "" {
		return "" // not factory work: silent (P25)
	}
	return judges[a.Point](&judgment{w, b, c.Cwd}, c)
}

// outwardWrite judges what a call changes: a write's file, a shell text's literal positions, a person-only command, a spawn,
// a tool the profile has no kind for.
func (j *judgment) outwardWrite(c hostadapter.Call) string {
	switch c.Row.Kind {
	case "refused":
		return "use " + j.names("write", "exec") + ", or name the tool in your answer"
	case "spawn":
		if j.b.kind == "env" || j.hook.Inherits.Session != "yes" {
			return "do this work in this launch"
		}
	case "write":
		return j.path(c.Path)
	case "exec":
		return j.exec(c)
	}
	return ""
}

// names lists the tool names of the kinds, for a door.
func (j *judgment) names(kinds ...string) string {
	var out []string
	for _, t := range j.hook.ToolKinds {
		if slices.Contains(kinds, t.Kind) {
			out = append(out, t.Name)
		}
	}
	return strings.Join(out, " or ")
}

// exec: the person's commands first (a launch only), then each literal write position of the text in its dialect. A dialect
// the rows do not know leaves the positions unjudged, named by the probe (no real project there); one that cannot read the
// text (unbalanced quote) is unsure and refuses.
func (j *judgment) exec(c hostadapter.Call) string {
	d := j.rules.Dialects[c.Row.Dialect]
	if j.b.kind == "env" && j.personOnly(c.Text, d) {
		return "this command is the person's: name it in your answer"
	}
	if d.Unknown != "" || len(d.Writers) == 0 {
		return ""
	}
	positions, unjudged := Positions(d, c.Text, j.cwd, j.s.Project)
	if unjudged {
		return "this shell text cannot be read for what it writes: write the file with " + j.names("write") + ", or name the command in your answer"
	}
	for _, p := range positions {
		if door := j.path(p); door != "" {
			return door
		}
	}
	return ""
}

// personOnly: a command of the text, read by the shell reader's one split (heredoc bodies, comments and quoted operands are not
// commands), whose command word has the program as its base name and whose next words are a listed (word, verb) pair, so a path,
// `env` and its prefix words in front change nothing. A dialect with no reader rows leaves it unjudged, as it leaves positions.
func (j *judgment) personOnly(text string, d hostadapter.Dialect) bool {
	cmds, _ := Commands(d, text, j.cwd, j.s.Project)
	return slices.ContainsFunc(cmds, func(c []string) bool { return personal(j.rules.PersonOnly, c) })
}

// personal says whether one command's leading words are one of the person's (command word compared by its base name).
func personal(po hostadapter.PersonOnly, c []string) bool {
	base := Base(c[0])
	if len(c) < 3 || !paths.Same(base, po.Program) && !paths.Same(base, po.Program+".exe") {
		return false
	}
	return slices.ContainsFunc(po.Pairs, func(p hostadapter.PersonPair) bool { return p.Word == c[1] && slices.Contains(p.Verbs, c[2]) })
}

// path judges one write position: resolved (a `..` segment refused), then under the work root only on a performer glob
// (narrowed to the request on a session binding), elsewhere in the project only on an opened row, outside the project never.
func (j *judgment) path(p string) string {
	if !filepath.IsAbs(p) {
		p = j.cwd + "/" + p // never Join: it would clean a `..` away
	}
	abs, err := paths.Resolve(p)
	if err != nil {
		return j.refusal(err)
	}
	rel, in, err := paths.Rel(j.s.Project, abs)
	if err != nil || !in {
		return j.refusal(nil)
	}
	first, inner, _ := strings.Cut(rel, "/")
	switch {
	case paths.IsMarker(first):
		return j.workRoot(inner)
	case opened.Allows(j.s, rel, abs):
		return ""
	}
	return j.product()
}

// refusal is the door of a path that could not be resolved: `..` (paths.Resolve's sentinel) is named, anything else is read as
// outside the project.
func (j *judgment) refusal(err error) string {
	if errors.Is(err, paths.ErrDotDot) {
		return "name the path without `..`"
	}
	return "write it under your request's `" + j.free("evidence/") + "`"
}

func (j *judgment) free(sub string) string {
	return paths.Marker + "/free/" + cmp.Or(j.b.request, "<task>") + "/" + sub
}

func (j *judgment) workRoot(rel string) string {
	for _, g := range j.globs() {
		if opened.Match(g, rel) {
			return ""
		}
	}
	return "the factory's files are written by its commands; write into your stage's files (" + strings.Join(j.rules.PerformerWrites, ", ") + "), name what is wrong in your answer"
}

// globs are the places a performer writes below the work root: the shipped rows (narrowed to the request on a session binding)
// and her own docs and evidence places.
func (j *judgment) globs() []string {
	out := slices.Clone(j.rules.PerformerWrites)
	if j.b.request != "" {
		for i, g := range out {
			out[i] = strings.Replace(g, "free/*/", "free/"+j.b.request+"/", 1)
		}
	}
	return append(out, j.places()...)
}

// places are her docs_place and evidence_place, read from the project's knowledge at each call: a folder below the work root
// joins as the place and everything below it; a place outside it joins nothing (an opened row only), as does an absent, empty,
// unreadable or `..` one (finding 6 of t-10758IMT).
func (j *judgment) places() (globs []string) {
	for _, key := range []string{"docs_place", "evidence_place"} {
		// knowledge.Value is the one reader of a key's project value: absent (not set) or unreadable joins nothing.
		place, set, _, err := knowledge.Value(j.s, key)
		if g := j.placeGlob(place); set && err == nil && g != "" {
			globs = append(globs, g)
		}
	}
	return globs
}

// placeGlob is the glob of one place below the work root, "" for anything else. The place is named by paths.Place (the one
// resolver of a place a record names: an absolute place inside the project joins as its project-relative form) and resolved by
// paths.Resolve (a `..` segment or a link out is no place), so no join or split of its own stands here (N3 of t-10758IMT).
func (j *judgment) placeGlob(place string) string {
	named, _, ok := paths.Place(j.s.Project, place)
	// paths.Place joins and cleans a relative place, so a `..` would be folded away there: the text is refused before (any `..`
	// in it, a name like `a..b` too, which only joins nothing).
	if !ok || strings.ContainsAny(place, "*?<") || strings.Contains(place, "..") {
		return ""
	}
	abs, err := paths.Resolve(named)
	if err != nil {
		return ""
	}
	rel, in, err := paths.Rel(j.s.Project, abs)
	first, inner, _ := strings.Cut(rel, "/")
	if err != nil || !in || !paths.IsMarker(first) || inner == "" {
		return ""
	}
	return inner + "/**"
}

func (j *judgment) product() string {
	door := "write a patch under `" + j.free("patches/") + "` and name it in your answer; a test that must live there: write the question to `" + j.free("evidence/") + "<name>.md` first, then run `factory free ask --task " + cmp.Or(j.b.request, "<id>") + " --ban write --glob <glob> --blocks <what> --file <that file>`"
	if j.b.kind == "session" {
		door += "\nor end the request (`factory free resume --task " + j.b.request + " --choice stop`) or work in a new chat session"
	}
	return door
}

// secrets judges the text a call carries through the store's one detector; the door never echoes a match.
func (j *judgment) secrets(c hostadapter.Call) string {
	if !slices.Contains([]string{"write", "exec", "web"}, c.Row.Kind) || j.s.Check(c.Text) == nil {
		return ""
	}
	return "write it again with each match replaced by `<secret>`; name a needed value by its variable"
}
