# Second re-review: `collect pack`, rounds two and three (t-11127ALQ)

Reviewed: `git diff b676fb0d..8dfa66d3` and the statement of spec 3.3 only. Every verdict proposes; acceptance is the Lead's.

## Verdict lines

- t-11127ALQ: fit_with_fixes -- F6 is fixed, and no realistic name leaked in a form our own steps leave it. Nothing blocks. Two fixes: one test line (F7) and one addition to the known limits of 3.3 (F8). No product code needs to change
- F6: fixed in `hide.go::spell` (1b3a6f2e). The no-break space, U+3000, tab and run-of-spaces names all leaked on b676fb0d and do not now. No earlier finding is open
- the statement of 3.3: fit_with_fixes -- the list of steps is complete for the collect writers and the pack, but it treats the first cleaning as if it read a name alone. It reads the text around the name too (F8)
- the code against the statement: fit -- place and name rules are built from both forms; an empty or equal form is not built; a form with a label builds no name rule
- Q1 fit to the spec: fit_with_fixes -- F8 is the gap in the text; the code does what the text says
- Q2 silent points: fit -- not building a name rule from a form with a label is the safe choice: with it, `masked` in plain words was hidden (mutant 2)
- Q3 seams: fit -- one file, no signature changed
- Q4 class completeness: fit -- 33 names in 14 places each, see Spot-checks
- Q5 tests: fit_with_fixes -- F7; the other two mutants are killed
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: grep for `local.Plain(` and `TrimSpace(mask` in tools and cmd gives only `forms` and `text`, both in hide.go. The clone ratchet was not run
- Q7 CODE QUALITY: fit -- `gofmt -l` and `go vet` clean, staticcheck 0 findings; `forms` is 7 lines, `newHider` about 40
- Q8 hygiene: fit -- 0 carriage returns in the diff
- Q9 ratchets: fit -- the diff touches no ratchet row; CI result not seen
- Q10 architecture: fit -- AR-4 and AR-15 are named; the pack's fields are unchanged, so its reader `collect_rank.py` is not touched
- VARIETY: fit -- no new refusal, stop or question
- Q11 role's judgment in code: fit -- characters only
- Q12 one road: fit -- no language, project or harness branch; Persian, Thai and right-to-left names take the same road
- factory node: fit -- the answers of spec 3.6 are untouched by this diff
- otherwise: fit -- tried: a name that is only a zero-width character, a root plus one, a name that is a whole mail address, a name equal to a label's word. No rule hid every path or changed a label
- class completeness: axes walked: white space, line ends, zero-width, bidi, control characters, combining mark, joiner, length over 40, mail, secret, percent form, letter case, trim; for both a project and a home

## Findings

**F7. Does not block. The new "any white space" match has no test** (`hide.go::spell`, the `[\p{P}\s]` branch; row at `hide_test.go:66`). The mutant `[\p{P} ]` survives `TestPackHidesChangedForms`. It is not an equivalent mutant: a sentence wrapped in the middle of a name depends on this branch.

| input, project `/srv/Wumble Shop` | b676fb0d | 8dfa66d3 |
|---|---|---|
| `in /srv/Wumble<LF>Shop/a, Wumble<LF>Shop` | unchanged, leaks | `in <project>/a, <project>` |

Fix: the one-line patch at the end.

**F8. Does not block. Four forms belong in the known limits of 3.3** (the spec paragraph that begins "A regular expression with a consumed border"). For each, the path or a part of it stays in the pack:

| | input through `finding`, then packed | in the pack | why a limit |
|---|---|---|---|
| a | `password: <root>/Vexley/Plim Quan/k` | `<secret> Quan/k` | needs a key word right before the path. The key and the first word are hidden. Same on b676fb0d. The pack cannot repair it: the writer has already masked the text |
| b | folder `Plim quan@acme.io`, its path with `%20` | `<root>/Vexley/[masked]/a` | contrived: part of the name is a mail address and the path is in percent form |
| c | folder `plim.qu<U+200B>an@acme.io` | `<root>/Vexley/plim.qu[masked]/a.go` | contrived: a zero-width character inside a mail address. The writer cleans before `Plain`, and `forms` cleans only after it |
| d | folder with `e` and U+0301, the text with the single character U+00E9 | `<root>/Vexley/Plimé Quan/a.go` | a realistic name, on macOS for example, but the agent's spelling changed it, not a step of ours, so the invariant holds |

Row d is the one people will meet. The Go standard library has no table for it and the package has no outside dependency. If the Architect wants more than a limit, that is a separate node.

Text to add in 3.3, after "keeps its other part where the name stands alone, without its path":

> , or where its path is written in percent form; the first cleaning also reads the text around a name, so after a key word (`password: <path>`) it can hide a path only up to its first white space, and the rest of the path stays; a folder or user name with a zero-width character inside a mail address keeps the half before it, and its path stays; a name with an accented letter is not found where the text composes that letter in the other way (one character, or a letter and a mark)

## Spot-checks

- Differential run: 33 names as project and as home, 14 inputs each, through `finding` (text and kind), `words`, `Path` (gap), `Doubt` and `Return`, then packed with the real secret table. Pack bytes and print were searched for the name as given, its `Plain` form, its trimmed form and its parts. On 8dfa66d3 only three names left anything: two with a part that is a mail address (the known limit, and row b) and row c. On b676fb0d 23 of the same names leaked as a project; that is also the positive control.
- The names the dispatch asked for all came out clean: no-break space; combining mark, written as given; Persian with U+200C and a name with U+200D; a home with a zero-width character; a name of 52 characters in a kind; a name the cut would split.
- A cloud folder whose path holds a mail address (`GoogleDrive-<mail>/My Drive/Plim Quan`) is hidden, also with `%20`.
- Width: the form left of `/srv/<U+200B>` is `/srv/`, so other paths there become `<project>/...`. That is a wider mask, which 3.3 allows.
- A user name such as `a<U+200B>b` leaves two characters, and the print does not say the name is too short. No action: I know of no system that gives such a user name.
- Cost, one pack of 400 findings of about 700 characters, three runs each: b676fb0d 484 to 531 ms, now 501 to 536 ms. With a name that has two forms: 534 to 555 ms, now 567 to 640 ms. In proportion.

probe: `mutate_once.py --root <scratch clone>`, clean tree, control green:
1. `forms` returns only the name as given, `TestPackHidesChangedForms`: killed
2. the label condition in `forms` -> `false`, `TestHideNames`: killed
3. `[\p{P}\s]` -> `[\p{P} ]`, `TestPackHidesChangedForms`: survived (F7)

replacement texts: F7, F8 re-read; F7 was run: the package is green with it, and the wrapped name leaks on b676fb0d. No fourth mutant run was made, because of the limit of three. not re-read: none

Not checked: Windows and macOS at run time; CI; the clone and cognitive ratchets; the test volume of the whole branch; a folder name that is not valid UTF-8.

## Trail

Read: the fix diff, hide.go, pack.go and collect.go whole; `local.Plain`, `RedactText` and their helpers; `changes.git` and `Tracked`; the callers of `Path`, `Doubt` and `Return` in tools/free; spec 3.3; the first re-review. The problem texts of the gates were searched for `%q`, which would escape a wide space: no hit in gates.go. Of factory/RULES.md only the lines with "otherwise" were read.

In the worktree, 8dfa66d3, `git status --porcelain` empty before and after:

```
ok  	factory/tools/collect	1.305s
ok  	factory/tools/changes	0.612s
ok  	factory/tools/local	0.011s
ok  	factory/cmd/factory	0.493s
```

Probe files: `/tmp/claude-0/s/474663581534/scratchpad/t-11127ALQ-r3` (`probe_test.go`, `new.out`, `old.out`).

## The patch (F7)

`git apply --check` passes on 8dfa66d3.

```diff
diff --git a/factory/tools/collect/hide_test.go b/factory/tools/collect/hide_test.go
index 7ef2b883..884572a9 100644
--- a/factory/tools/collect/hide_test.go
+++ b/factory/tools/collect/hide_test.go
@@ -63,7 +63,7 @@ func TestHideNames(t *testing.T) {
 	}
 	// The writer of a kind joins white space of any sort and length into one space before the pack reads it.
 	spaced := newHider(local.Store{Project: "/srv/Wumble" + string(rune(0x3000)) + " Shop"}, person{}, nil)
-	if got := spaced.text("in /srv/Wumble Shop/a, Wumble Shop"); got != "in <project>/a, <project>" {
+	if got := spaced.text("in /srv/Wumble Shop/a, Wumble Shop, Wumble\nShop"); got != "in <project>/a, <project>, <project>" {
 		t.Errorf("a folder with other spaces: %q", got)
 	}
 	// A second form of a name is what our own cleaning leaves of it; one that is empty builds no rule (3.3).
```
