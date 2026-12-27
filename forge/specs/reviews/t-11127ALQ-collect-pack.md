# Code review: `collect pack` (t-11127ALQ)

Reviewed: `git diff f1f423d1..34b388cd`. Probes ran on copies of `/home/user/wt/review-pack` (eebc9a1f, with the hide.go fixes merged). Every verdict proposes; acceptance is the Lead's.

## Verdict lines

- t-11127ALQ: blocker -- F1: the project's folder path and part of its name reach the pack through a finding's kind and a step's gap. The patch at the end closes it. `failure_class: spec` (the spec cuts a word in the writer and hides places only later, in the pack)
- question, size: fit_with_fixes -- pack.go 311 -> 274 nonblank lines by the patch, the rest is owed (Size)
- question, `take` at complexity 15: fit -- `go_checks.py cognitive`: 0 findings; the limit refuses only above 15. No split owed
- question, the pack's shape against `collect_rank.py`: fit -- three packs made by the real writers: `3 read, 0 skipped; projects: 3; records: 324`. 324 = 3 x (22 findings + 22 words + 20 paths + 22 doubts + 22 returns), nothing unread. `no_page at write-test: 3 of 3 projects`
- Q1 fit to the spec: blocker -- E13 fails (F1); E4 to E12 and E15 to E17 hold in probes
- Q2 silent points: fit -- all seven go the safe way (table below)
- Q3 seams: fit -- `Tracked` is one added function, exported signatures of collect unchanged
- Q4 class completeness: walked below
- Q5 tests: fit_with_fixes -- two of three mutants survived (F3)
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- the check "UTF-8 without NUL" stands three times: `collect.go::readInput`, `collect.go::words`, `pack.go::take` (F4). Otherwise none found: grepped `ReadDir(`, `exec.`, `ReadBounded`, `create(`; clone ratchet 0 findings
- Q7 CODE QUALITY: fit_with_fixes -- no function over 60 lines or 3 levels; hand-listed fields (F4)
- Q8 hygiene: fit -- 0 carriage returns in the diff
- Q9 ratchets: fit -- no row raised; cognitive, clone, staticcheck, errcheck, dead: 0 findings each; `universality.py` exit 0, no `new:` line. No CI run exists: GitHub does not know the commit
- Q10 architecture: fit_with_fixes -- AR-15, AR-4, AR-27 and W-848CWD are touched and kept, but the commit message names none (F5)
- VARIETY: fit -- an unknown git state, name, entry or word is said or kept; only `project.txt` in a wrong form refuses, with its door
- Q11 role's judgment in code: fit -- presence and shape only; whose words are tracked is not guessed, they are left out by ruling Q1
- Q12 one road: fit -- no language, project or harness branch
- factory node: fit -- `project differs:` and `free agent:` stand in spec 3.6 and hold; no harness is named, `pack` works with no open request
- otherwise: fit -- tried: unknown file, folder, kind, gap, action, stage and questions word; a named pipe and a folder as a record; git absent, a broken `.git`, a merge conflict; `collect` and `collect/pack` as a file. Each is kept, named or refused with its cause; no work is lost
- class completeness: axes and neighbours walked, see Seam and class notes

## Findings

**F1. Blocks. A path cut in half passes every mask** (`collect.go::word`, read by `pack.go::records`). The writer cleans secrets and addresses, then cuts a free word at 40 characters. The pack hides places afterwards and no longer knows the half.

| road | input | in the pack |
|---|---|---|
| installed binary, `collect finding --kind` | `slow in <project path>/src and more` | `slow in /tmp/claude-0/s/474663581534/scr` |
| `finding`, project folder `Wumble Shop` | `slow ` + the path with `%20` | `slow /tmp/TestZReal.../001/Wumble%` |
| `Path`, a step's `gap` | `gap ` + the path | `gap /tmp/TestZReal.../001/Wumble S` |

The same text in `text`, `action`, a doubt, a return or the words becomes `<project>`. The ranking prints the leaked path as a key of its own. Fix: `word` runs the second cleaning before it cuts, and only when it cuts. Known words, and free words of 40 characters or fewer, keep their bytes. A longer word changes only where it holds a place or a name, or an invisible character. This touches the writer, which the dispatch wanted unchanged; the pack cannot repair it, because the other half is gone.

Spec texts that go with it:
- 3.1, new item 7: `A free word longer than 40 characters (a kind, a gap) goes through h.text with the names of whoami() before it is cut: half of a path or of a name is known to no later cleaning.`
- 3.3, end of the "Known limits" sentence: `; a kind or a gap that an earlier version of the factory cut at 40 characters can end in half of a path or of a name.`

**F2. Fix before merge. One file in a merge conflict counts as three** (`changes.go::Tracked`). A finding committed on two branches, then merged: `Already in this project's repository: 3 files of .light-factory/collect`; one file stands there. Git lists each side. Fix: `slices.Compact` (the list is sorted). No test row owed.

**F3. Fix before merge. Two behaviours no test holds.**
- `len(r.Steps) > 0` -> `true` survived `TestPackLeavesOut`. The required fields of a path and a return have no row.
- `if len(f.Words) > 0` -> `if true` survived `TestTrackedRecords`: with no words packed, the print could still warn about other people's words.

The patch adds three rows, one condition, and the row for F1. On the reviewed code the F1 row is red: `"wumble" left: ... the wumble `. I did not run the two mutants again on the patched code (limit of three runs).

**F4. Fix before merge. The cuts** (Size). Besides the lines, `clean` then walks every string of a row, so a field added later cannot miss the cleaning. Today each field is listed by hand.

**F5. Fix at the fix round's commit.** Its message names the invariants: `Touches AR-4, AR-15, AR-27, W-848CWD.`

## Size

338 nonblank lines were added in code against 185 estimated. The patch gives 306.

| cut | lines saved |
|---|---|
| `records`: one line per kind, each naming only its required field; `record` goes; `clean` walks the row | 24 |
| `projectNumber`: read, make and judge in one place under the lock, one refusal | 9 |
| the pack's printed path from `rel`, which already came through `paths.WorkRel` | 4 |
| `plain` for the three copies, and the F1 fix, in collect.go | -5 |

Owed, not cut:
- The structs (47 lines) are the closed list of fields. `packFinding` repeats `Found` without `task`; embedding `Found` would put the ticket id within reach of the pack. `doubtRow` and `returnRow` are already reused.
- `print` (37 lines): each branch is a line of spec 3.4.
- `ownWords`, `encode`, `count`, `shown`, `leave`: one duty each, all used.

The estimate of 165 for pack.go counted neither.

Tests: no line cut. The weakest row is `"{"` in `TestPackLeavesOut`, the same class as `{"text":"cut`; it shares a line, so removing it saves none. Over main the branch holds 457 added test lines against 618 code lines; after the patch 464 against 586.

## Seam and class notes

Surface of F1: a text shortened before it is cleaned. Neighbours walked:
- `gap`: the same function, the same leak, closed by the same line.
- The `questions` word: `pack` cleans it first and cuts after. Right.
- Finding text, words, doubt, return, action: no cut in the writers. Searched `[]rune(` and `[:<n>` over collect, free, journal and local: the only hit is `collect.go::cut`.
- Mail addresses and secrets: `clean` runs before the cut. Right.

The silent points and own decisions:

| point | judged |
|---|---|
| `collect` a link or a file refuses | right: no pack could be written there |
| `1 file` | right |
| ignore and name lines before `File:` | right: the last two lines stay fixed |
| newline in a name becomes a space | right; CR and U+2028 too, ESC is dropped: no forged line in the probe |
| tracked words counted in `left_out`, named only on their own line | as edge E6 says |
| `project.txt` read under the lock | better than the spec: eight first packs at once gave one number |
| shared `cut()` | right |

## Spot-checks

- Installed binary: built, installed into a scratch git project, two findings, words, two packs. Exit 0 both times, names `-1-` and `-2-`, one number; `git status --porcelain -uall` printed only `.light-factory/.gitignore`, which the install wrote. `collect pack x`: exit 2.
- E13: 22 forms through the five real writers and the shipped secret table: no planted value but F1's in the pack, none in the print. After the patch: 0 hits (6 before). The path writer refused the two forms holding a secret, as before this diff.
- E4, E6: tracked records packed, `ls-files -s` equal before and after, tracked words named and on disk. Also with the project below the repository's top.
- E5: no repository, broken `.git` (its home path shown as `<home>`), no git: the "could not check" line, exit 0.
- E8: empty folder gives five `[]`. E11: empty, short, byte order mark, capitals, two lines, a folder: refused with the door, text not printed. CRLF after a good number: taken.
- E15, E16: pipe, folder, link, and one byte over the limit left out by name; at the limit packed. 1 MiB of words takes about 3 s.
- One road to files: `pack.go` has no `os.` call but the error value, no `exec`, `http`, `net` or delete. It reads through `list` and `ReadBounded`, writes through `create`, `ignore`, `Locked` and `Create`, and calls git only by `changes.Tracked`. Control: the same search finds `os.Lstat` and `os.ReadDir` in collect.go.

probe: tool `mutate_once.py --root <scratch copy>`, clean tree, target pack.go:
1. `len(r.Steps) > 0` -> `true`, `TestPackLeavesOut`: survived
2. `if len(f.Words) > 0` -> `if true`, `TestTrackedRecords`: survived
3. UTF-8 check removed, `TestPackLeavesOut`: invalid (unused import), not a kill

replacement texts: patch F1 to F4 re-read, and run on: known word, long word with and without a place, a gap, each kind good and bad, a null `read`, absent, wrong and good `project.txt`, one and three index entries. Spec texts and commit line re-read. not re-read: none

Not checked: Windows at run time (only `GOOS=windows go vet` on the patched copy: clean); CI.

## Trail

Read whole: pack.go, pack_test.go, hide.go, changes.go, spec part A sections 1 to 3 and most of 6. In part: collect.go, store.go, collect_rank.py, main.go, project.go, factory/RULES.md (Universality), the plan (headings), the review of t-11124ALQ. Not read: spec part B, forge/TESTING.md, forge/FACTORY.md.

After the patch, from the copy's `factory/`:

```
ok  	factory/tools/collect	1.376s
ok  	factory/tools/changes	1.163s
ok  	factory/tools/local	0.013s
ok  	factory/tools/free	16.469s
ok  	factory/tools/dashboard	1.822s
ok  	factory/cmd/factory	0.611s
```

`go vet` and `gofmt -l` clean; cognitive and clone 0 findings. Both worktrees: `git status --porcelain` empty.

## The patch (F1 to F4)

`git apply --check` passes on 34b388cd and on eebc9a1f.

```diff
--- a/factory/tools/changes/changes.go
+++ b/factory/tools/changes/changes.go
@@ -76,7 +76,7 @@
 	if err != nil {
 		return nil, err
 	}
-	return strings.FieldsFunc(out, func(r rune) bool { return r == 0 }), nil
+	return slices.Compact(strings.FieldsFunc(out, func(r rune) bool { return r == 0 })), nil // a file in conflict is named once per side
 }
 
 // Absent is the hash of a file that is not there.
--- a/factory/tools/collect/collect.go
+++ b/factory/tools/collect/collect.go
@@ -95,12 +95,15 @@
 	if err != nil {
 		return nil, err
 	}
-	if !utf8.ValidString(text) || strings.ContainsRune(text, 0) {
+	if !plain(text) {
 		return nil, errors.New("input must be UTF-8 without NUL")
 	}
 	return []byte(text), nil
 }
 
+// plain is the one form of a text in collect/: UTF-8 without NUL.
+func plain(v string) bool { return utf8.ValidString(v) && !strings.ContainsRune(v, 0) }
+
 // kinds and gaps are the factory's own words for a finding's kind and a step's gap.
 var (
 	kinds = []string{"broken", "poor_result", "no_page", "missing"}
@@ -115,6 +118,9 @@
 		return low, nil
 	}
 	v, err := clean(s, v)
+	if cut(v) != v { // a path or a name cut in half would be known to no later cleaning
+		v = newHider(s, whoami(), nil).text(v)
+	}
 	return cut(v), err
 }
 
@@ -236,7 +242,7 @@
 	if len(redacted) > maxInput {
 		return errors.New("the words with secrets removed exceed 1 MiB: send shorter words")
 	}
-	if !utf8.ValidString(redacted) || strings.ContainsRune(redacted, 0) {
+	if !plain(redacted) {
 		return errors.New("invalid redacted words")
 	}
 	if err = s.Check(redacted); err != nil {
--- a/factory/tools/collect/pack.go
+++ b/factory/tools/collect/pack.go
@@ -13,11 +13,11 @@
 	"fmt"
 	"io"
 	"os"
+	"reflect"
 	"regexp"
 	"slices"
 	"strings"
 	"time"
-	"unicode/utf8"
 
 	"factory/tools/changes"
 	"factory/tools/local"
@@ -121,11 +121,7 @@
 	if err != nil {
 		return err
 	}
-	written, err := paths.WorkRel(s.Project, s.Work, name)
-	if err != nil {
-		return err
-	}
-	return g.print(out, trackedErr, written)
+	return g.print(out, trackedErr, rel+strings.TrimPrefix(name, "collect"))
 }
 
 // ownWords are the values the second cleaning must keep, whatever the person is called.
@@ -144,52 +140,19 @@
 	return words
 }
 
-// records reads the five kinds, each string of each through the second cleaning.
+// records reads the five kinds; each row says what makes it a record the factory wrote.
 func (g *gathering) records() {
-	take(g, "findings", ".json", maxFinding, &g.file.Findings, func(name string, b []byte) (packFinding, error) {
-		r, err := record(b, func(r packFinding) bool { return r.Text != "" })
-		r.Name = name
-		g.clean(&r.Kind, &r.Text, &r.Version, &r.At)
-		return r, err
-	})
-	take(g, "words", "-request.txt", maxInput, &g.file.Words, func(name string, b []byte) (packWords, error) {
-		return packWords{name, g.h.text(string(b))}, nil
-	})
-	take(g, "paths", ".json", maxFinding, &g.file.Paths, func(name string, b []byte) (packPath, error) {
-		r, err := record(b, func(r packPath) bool { return len(r.Steps) > 0 })
-		r.Name = name
-		g.clean(&r.Version, &r.At)
-		for i := range r.Steps {
-			step := &r.Steps[i]
-			g.clean(&step.Action, &step.Gap)
-			if step.Read == nil {
-				step.Read = []string{}
-			}
-			for j := range step.Read {
-				g.clean(&step.Read[j])
-			}
-		}
-		return r, err
-	})
-	take(g, "doubt", ".json", maxFinding, &g.file.Doubt, func(name string, b []byte) (packDoubt, error) {
-		r, err := record(b, func(r packDoubt) bool { return r.RequestMasked != "" })
-		r.Name = name
-		g.clean(&r.Between, &r.Why, &r.RequestMasked)
-		return r, err
-	})
-	take(g, "return", ".json", maxFinding, &g.file.Return, func(name string, b []byte) (packReturn, error) {
-		r, err := record(b, func(r packReturn) bool { return r.Stage != "" && len(r.Problems) > 0 })
-		r.Name = name
-		g.clean(&r.Stage, &r.Version, &r.At)
-		for i := range r.Problems {
-			g.clean(&r.Problems[i])
-		}
-		return r, err
+	take(g, "findings", ".json", maxFinding, &g.file.Findings, func(r *packFinding, b []byte) bool { return json.Unmarshal(b, r) == nil && r.Text != "" })
+	take(g, "words", "-request.txt", maxInput, &g.file.Words, func(r *packWords, b []byte) bool { r.Text = string(b); return true })
+	take(g, "paths", ".json", maxFinding, &g.file.Paths, func(r *packPath, b []byte) bool { return json.Unmarshal(b, r) == nil && len(r.Steps) > 0 })
+	take(g, "doubt", ".json", maxFinding, &g.file.Doubt, func(r *packDoubt, b []byte) bool { return json.Unmarshal(b, r) == nil && r.RequestMasked != "" })
+	take(g, "return", ".json", maxFinding, &g.file.Return, func(r *packReturn, b []byte) bool {
+		return json.Unmarshal(b, r) == nil && r.Stage != "" && len(r.Problems) > 0
 	})
 }
 
 // take reads one kind's folder into its list; what it cannot take is named and stays where it is.
-func take[T any](g *gathering, dir, tail string, limit int64, into *[]T, read func(name string, b []byte) (T, error)) {
+func take[T any](g *gathering, dir, tail string, limit int64, into *[]T, read func(row *T, b []byte) bool) {
 	names, err := list(g.s, dir)
 	if err != nil {
 		g.leave(dir, g.shown(local.Cause(err)))
@@ -207,35 +170,43 @@
 			continue
 		}
 		b, err := g.s.ReadBounded("collect/"+dir+"/"+name, limit)
-		if err == nil && (!utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0) {
+		if err == nil && !plain(string(b)) {
 			err = errors.New("not UTF-8 text without NUL")
 		}
 		var row T
-		if err == nil {
-			row, err = read(name, b)
+		if err == nil && !read(&row, b) {
+			err = errors.New("not a record the factory wrote")
 		}
 		if err != nil {
 			g.leave(dir+"/"+name, g.shown(local.Cause(err)))
 			continue
 		}
+		fields := reflect.ValueOf(&row).Elem()
+		g.clean(fields)
+		fields.FieldByName("Name").SetString(name)
 		*into = append(*into, row)
 		stamp, _, _ := strings.Cut(name, "-")
 		g.stamps = append(g.stamps, stamp)
 	}
 }
 
-// record is one JSON record that holds its required field; keys outside its struct are not carried.
-func record[T any](b []byte, holds func(T) bool) (T, error) {
-	var r T
-	if json.Unmarshal(b, &r) != nil || !holds(r) {
-		return r, errors.New("not a record the factory wrote")
-	}
-	return r, nil
-}
-
-func (g *gathering) clean(fields ...*string) {
-	for _, f := range fields {
-		*f = g.h.text(*f)
+// clean puts every string of a row through the second cleaning, so a field added to a row cannot be forgotten; an absent
+// list becomes an empty one.
+func (g *gathering) clean(v reflect.Value) {
+	switch v.Kind() {
+	case reflect.String:
+		v.SetString(g.h.text(v.String()))
+	case reflect.Struct:
+		for i := range v.NumField() {
+			g.clean(v.Field(i))
+		}
+	case reflect.Slice:
+		if v.IsNil() {
+			v.Set(reflect.MakeSlice(v.Type(), 0, 0))
+		}
+		for i := range v.Len() {
+			g.clean(v.Index(i))
+		}
 	}
 }
 
@@ -248,32 +219,23 @@
 
 // projectNumber is the random number that tells two projects' packs apart. It is made once, under the lock, and a file
 // in any other form is refused: a new number made silently would count one project twice.
-func projectNumber(s local.Store) (string, error) {
+func projectNumber(s local.Store) (number string, err error) {
 	const name = "collect/project.txt"
-	refused := errors.New(name + " holds no project number: delete that file and run factory collect pack again; a new number is made")
-	if err := ignore(s); err != nil {
+	if err = ignore(s); err != nil {
 		return "", err
 	}
-	var b []byte
-	err := s.Locked(name, func() (err error) {
-		b, err = s.ReadBounded(name, 64)
-		switch {
-		case errors.Is(err, os.ErrNotExist):
-			b = []byte(strings.ToLower(rand.Text()) + "\n")
-			return s.Create(name, b)
-		case err != nil:
-			return refused
+	err = s.Locked(name, func() error {
+		b, err := s.ReadBounded(name, 64)
+		if errors.Is(err, os.ErrNotExist) {
+			number = strings.ToLower(rand.Text())
+			return s.Create(name, []byte(number+"\n"))
+		}
+		if number = strings.TrimSpace(string(b)); err != nil || !numberRe.MatchString(number) {
+			return errors.New(name + " holds no project number: delete that file and run factory collect pack again; a new number is made")
 		}
 		return nil
 	})
-	if err != nil {
-		return "", err
-	}
-	number := strings.TrimSpace(string(b))
-	if !numberRe.MatchString(number) {
-		return "", refused
-	}
-	return number, nil
+	return number, err
 }
 
 var numberRe = regexp.MustCompile(`^[a-z2-7]{26}$`)
--- a/factory/tools/collect/pack_test.go
+++ b/factory/tools/collect/pack_test.go
@@ -81,6 +81,10 @@
 	plant(t, s, "words/20261201T080000Z-1-request.txt", all)
 	plant(t, s, "qzelda.txt", "x")
 	p := identity([]string{`C:\Users\Anna Smith`, "/home/qzelda"}, []string{"qzelda"}, "Quinlan Zorb")
+	// The writer keeps 40 characters of a kind: a place must not be cut in half before the pack can know it.
+	at := filepath.Join(t.TempDir(), "sentence")
+	testpkg.Must(t, os.WriteFile(at, []byte("slow"), 0o600))
+	testpkg.Must(t, finding(s, strings.Repeat("x", 28)+" the Wumble Shop is slow", "", at, io.Discard))
 	got, raw, _, printed := packed(t, s, "ask qzelda", p)
 	text := strings.ToLower(raw + printed)
 	for _, planted := range []string{"wumble", "zelda", "quinlan", "zorb", "anna", "smith", "dora", "acme", head, tail, "k7qm"} {
@@ -94,7 +98,7 @@
 			t.Errorf("no %s in the words", label)
 		}
 	}
-	if len(got.Findings)+len(got.Paths)+len(got.Doubt)+len(got.Return) != 4 || got.Questions != "ask <user>" || !strings.Contains(printed, "collect/<user>.txt") {
+	if len(got.Findings)+len(got.Paths)+len(got.Doubt)+len(got.Return) != 5 || got.Questions != "ask <user>" || !strings.Contains(printed, "collect/<user>.txt") {
 		t.Errorf("%+v\n%s", got, printed)
 	}
 }
@@ -162,7 +166,7 @@
 	got, raw, first, printed := packed(t, s, "", me)
 	lines := strings.Split(strings.TrimSuffix(printed, "\n"), "\n")
 	if lines[0] != "Packed: 0 findings, 0 words, 0 paths, 0 doubts, 0 returns." || lines[len(lines)-1] != "Nothing was sent: read the file, then send it yourself if you wish." ||
-		lines[len(lines)-2] != "File: .light-factory/collect/pack/"+filepath.Base(first) || got.Questions != "not_said" || got.From+got.To != "" || got.LeftOut != 0 {
+		lines[len(lines)-2] != "File: .light-factory/collect/pack/"+filepath.Base(first) || got.Questions != "not_said" || got.From+got.To != "" || got.LeftOut != 0 || strings.Contains(printed, "may be theirs") {
 		t.Errorf("empty: %+v\n%s", got, printed)
 	}
 	for _, list := range []string{"findings", "words", "paths", "doubt", "return"} {
@@ -252,6 +256,9 @@
 		bad(name, text, name)
 	}
 	bad("words/20261201T090000Z-1-request.txt", strings.Repeat("x", maxInput+1), "words/20261201T090000Z-1-request.txt")
+	bad("paths/20261201T080000Z-1.json", `{"steps":[]}`, "paths/20261201T080000Z-1.json")
+	bad("return/20261201T080000Z-1.json", `{"stage":"s","problems":[]}`, "return/20261201T080000Z-1.json")
+	bad("return/20261201T080001Z-1.json", `{"problems":["p"]}`, "return/20261201T080001Z-1.json")
 	bad("notes.md", "n", "notes.md")
 	bad("words-before/old.txt", "o", "words-before")
 	bad("findings/anna@acme.io.txt", "a", "findings/[masked]")
```
