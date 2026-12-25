// card: C4-4, A9, A29
package record

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"factory/tools/local"
	"factory/tools/paths"
)

// fileKey is the field naming the kept file of a launch or a capture; empty for any other section.
func fileKey(section string) string {
	return map[string]string{"runs": "run", "evidence": "path"}[section]
}

// needed are the fields a row cannot go without, each with what it holds; build_from has its own rule.
var needed = map[string][][2]string{
	"runs": {
		{"command", `the command as run, or where it ran ("CI pipeline 812")`},
		{"run", "the file with this launch's output, a file of its own"},
		{"exit_said", "the exit as the executor saw it: 0, 1, none"},
		{"ended", "finished, timed out, cut; any other word is kept as said"},
		{"stand", "the project's name for the stand, or none: <what was tried, or why none is needed>"},
		{"build", "the build's own identifier, exactly as read, or unknown: <what was tried>"},
	},
	"evidence": {{"path", "the kept file"}, {"shows", "one sentence: what it shows"}},
}

// content reads a project file whole. No limit: an output is never cut, so it is held in memory while judged.
func content(s local.Store, value string) ([]byte, error) {
	store, name, ok := fileStore(s, slashed(value))
	if !ok {
		return nil, errors.New("name one file inside the project")
	}
	return store.Read(name)
}

func measure(s local.Store, value string) (sum, size string, err error) {
	data, err := content(s, value)
	if err != nil {
		return "", "", err
	}
	return Digest(data), strconv.Itoa(len(data)), nil
}

// folder is the request's folder as a refusal prints it.
func (v validation) folder() string {
	name, err := paths.WorkRel(v.s.Project, v.s.Work, "free/"+v.doc.Request)
	if err != nil {
		return "the request's folder"
	}
	return name
}

func (v validation) joined(file string) string {
	return filepath.Join(v.s.Project, filepath.FromSlash(slashed(file)))
}

// kept says whether the file lies inside the request's folder, by the spelling.
func (v validation) kept(file string) bool {
	rel, inside, err := paths.Rel(filepath.Join(v.s.Work, "free", v.doc.Request), v.joined(file))
	return err == nil && inside && rel != "."
}

// sameName compares two stored paths by spelling. Nothing is opened, so a load judges as the write did.
func (v validation) sameName(a, b string) bool {
	one, inside, first := paths.Rel(v.s.Project, v.joined(a))
	other, _, second := paths.Rel(v.s.Project, v.joined(b))
	return first == nil && second == nil && inside && paths.Same(one, other)
}

// proofShape is what a row's fields say together. It opens no file, so a lost one never makes the record unreadable.
func (v validation) proofShape(row Item) error {
	switch row.Section {
	case "runs", "evidence":
		return v.launchShape(row)
	case "results":
		return v.resultShape(row)
	}
	return nil
}

func (v validation) launchShape(row Item) error {
	key := fileKey(row.Section)
	if file := row.Text(key); file != "" && !v.kept(file) {
		return fmt.Errorf("%s: a run or a capture keeps a file of this request; copy it to %s/evidence/ and name the copy", key, v.folder())
	}
	for _, field := range needed[row.Section] {
		if row.Text(field[0]) == "" {
			return fmt.Errorf("%s is needed: %s", field[0], field[1])
		}
	}
	if stand, build := row.Text("stand"), row.Text("build"); stand != "" && build != "" {
		return placeShape(stand, build, row.Text("build_from"))
	}
	if row.Text("run") == "" {
		return errors.New("evidence needs run, or stand and build")
	}
	return nil
}

// untold reads "<word>: <what was tried>": whether the value opens with the word, and whether anything follows it.
func untold(value, word string) (is, said bool) {
	head, rest, _ := strings.Cut(value, ":")
	return strings.EqualFold(strings.TrimSpace(head), word), present(rest)
}

func placeShape(stand, build, from string) error {
	unknown, tried := untold(build, "unknown")
	none, why := untold(stand, "none")
	switch {
	case unknown && !tried:
		return errors.New("build: say what was tried: unknown: <what was tried>")
	case none && !why:
		return errors.New("stand: say why: none: <why none is needed, or what was tried>")
	case !unknown && from == "":
		return errors.New("build_from is needed: the command or place the build was read from; or write build as unknown: <what was tried>")
	}
	return nil
}

// An unknown result is never green: passed and failed stand on a kept output, the other two say why.
func (v validation) resultShape(row Item) error {
	switch result := row.Text("result"); result {
	case "":
		return errors.New("result is needed: passed, failed, not run or unknown")
	case "not run", "unknown":
		if row.Text("why") == "" {
			return fmt.Errorf("%s needs why: one sentence", result)
		}
	case "failed":
		if !slices.ContainsFunc(append(row.List("evidence"), row.Text("run")), v.shows) {
			return fmt.Errorf("failed needs a launch's output or a capture that is not empty; way out: save what you saw to a file under %s/evidence/ and name it", v.folder())
		}
	case "passed":
		return v.passedShape(row)
	}
	return nil
}

// shows says whether the named launch or capture kept anything.
func (v validation) shows(id string) bool {
	size := v.seen.byID[id].Text("bytes")
	return size != "" && size != "0"
}

// keepers are the launches recorded before the judged row that keep the capture's output: onFile by its file, byBytes
// the others with its bytes. Empty outputs are all alike, so they tie by file only.
func (v validation) keepers(capture Item) (onFile, byBytes []Item) {
	for _, row := range v.doc.Rows {
		switch {
		case row.Section != "runs" || v.seen.byID[row.ID].ID == "":
		case v.sameName(row.Text("run"), capture.Text("path")):
			onFile = append(onFile, row)
		case row.Text("bytes") != "0" && row.Text("sha256") == capture.Text("sha256"):
			byBytes = append(byBytes, row)
		}
	}
	return onFile, byBytes
}

// launchOf is the launch a capture comes from: the one it names, else the latest one on its file, else the latest one
// with its bytes, so a linked folder or a copy hides no launch. Liveness is not asked: a load recomputes from, and a
// later withdrawal must leave the record readable.
func (v validation) launchOf(capture Item) Item {
	if id := capture.Text("run"); id != "" {
		return v.seen.byID[id]
	}
	onFile, byBytes := v.keepers(capture)
	for _, rows := range [][]Item{onFile, byBytes} {
		if len(rows) > 0 {
			return rows[len(rows)-1]
		}
	}
	return Item{}
}

// latestLive is the id of the last of these launches that is neither withdrawn nor replaced, or empty.
func (v validation) latestLive(rows []Item) string {
	for _, row := range slices.Backward(rows) {
		if v.seen.ref(row.ID, "runs", true) {
			return row.ID
		}
	}
	return ""
}

// misnamed refuses a capture that names one launch and keeps the output of another. Only a live launch accuses, any
// keeper clears, and no row revives, so a load accepts whatever the write did.
func (v validation) misnamed(capture Item) error {
	named, path := capture.Text("run"), capture.Text("path")
	if capture.Section != "evidence" || named == "" {
		return nil
	}
	onFile, byBytes := v.keepers(capture)
	if slices.ContainsFunc(slices.Concat(onFile, byBytes), func(row Item) bool { return row.ID == named }) {
		return nil
	}
	if owner := v.latestLive(onFile); owner != "" {
		return fmt.Errorf("run: %s is the output of %s, not of %s; name %s, or keep this capture in a file of its own", path, owner, named, owner)
	}
	if owner := v.latestLive(byBytes); owner != "" {
		return fmt.Errorf("run: %s has the same bytes as the output of %s, not of %s; name %s, or keep a capture that shows more than that output", path, owner, named, owner)
	}
	return nil
}

// A named run decides alone; without one a capture must show something and come from no launch or a finished one.
func (v validation) passedShape(row Item) error {
	if id := row.Text("run"); id != "" {
		run := v.seen.byID[id]
		if v.shows(id) && (run.Text("ended") == "finished" || present(row.Text("quote"))) {
			return nil
		}
		return refusedPass(run)
	}
	// every cited capture is judged, those after one that carries the pass too
	for _, id := range row.List("evidence") {
		if err := v.misnamed(v.seen.byID[id]); err != nil {
			return fmt.Errorf("evidence: %s: %w", id, err)
		}
	}
	return v.passedOnCaptures(row.List("evidence"))
}

// cutShort says the launch left output and did not finish.
func (v validation) cutShort(run Item) bool {
	return v.shows(run.ID) && run.Text("ended") != "finished"
}

// passedOnCaptures takes a pass on a capture that shows something and whose launch, if it has one, finished.
func (v validation) passedOnCaptures(cited []string) error {
	var reached, emptyRun Item
	empty := ""
	for _, id := range cited {
		run := v.launchOf(v.seen.byID[id])
		done := run.ID == "" || run.Text("ended") == "finished"
		if done && v.shows(id) {
			return nil
		}
		if done && empty == "" {
			empty, emptyRun = id, run
		}
		if reached.ID == "" || v.cutShort(run) {
			reached = run
		}
	}
	// a cut launch with output explains more than an empty file does
	if empty == "" || v.cutShort(reached) {
		return refusedPass(reached)
	}
	named := ""
	if v.shows(emptyRun.ID) {
		named = "name " + emptyRun.ID + " in run; or "
	}
	return fmt.Errorf("passed needs a capture that is not empty: %s has 0 bytes; way out: %ssave what you saw to a file under %s/evidence/ and name it", empty, named, v.folder())
}

// refusedPass words the refusal by the launch the pass reached, an empty row when it reached none.
func refusedPass(run Item) error {
	id, ended, size := run.ID, run.Text("ended"), run.Text("bytes")
	if id != "" && size != "0" && ended != "finished" {
		return fmt.Errorf("passed on %s needs run and quote: its ended is \"%s\", not finished; way out: name %s in run and put into quote the line of %s that shows this check passing; or correct its ended if the launch did finish; or launch the check again in a part that finishes; or write result unknown with why", id, ended, id, run.Text("run"))
	}
	named := ""
	if id != "" {
		named = fmt.Sprintf("; %s has ended \"%s\", %s bytes", id, ended, size)
	}
	return fmt.Errorf("passed needs a launch whose ended is finished and whose output is not empty, or a capture%s; way out: correct that row if the launch did finish; run again in parts that finish; a runner that is silent on success: run it with its verbose output; else write result unknown with why", named)
}

// quoteStands is the one look into a kept output: the file is still the measured one and holds the quoted text.
func quoteStands(s local.Store, quote string, run Item) error {
	file := run.Text("run")
	data, err := content(s, file)
	if err != nil || Digest(data) != run.Text("sha256") {
		return fmt.Errorf("quote: %s is no longer the output %s was measured on; put that output back, or withdraw %s with factory record stale and launch the check again; or write result unknown with why", file, run.ID, run.ID)
	}
	alike := strings.NewReplacer("\r\n", "\n", "\r", "\n")
	if !strings.Contains(alike.Replace(string(data)), alike.Replace(strings.TrimSpace(quote))) {
		return fmt.Errorf("quote: this text does not stand in %s; copy a part of one line as the file has it (a file that is not UTF-8: save a UTF-8 copy and name it with factory record revise); or launch the check again in a part that finishes; or write result unknown with why", file)
	}
	return nil
}
