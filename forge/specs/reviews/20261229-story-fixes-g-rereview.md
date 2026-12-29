fit_with_fixes

# Re-review of the G patch (t-11582CWD, 29.12.2026)

Commit 5c7f9b000 over 30111eee7, in `C:/QAFactory/forge2-wt/t-11578CWD` (only read; clean after). Nothing blocks the merge. Five small fixes, H1 to H5, all before merge.

## Verdict lines

- G1, a bug named in another defect's id: fit_with_fixes -- fixed; H2 (a hint was lost)
- G2, wrong values: fit_with_fixes -- fixed; H3 (wrong values at several places lost their rule)
- G3, an account that was given: fit_with_fixes -- fixed; H4 (the last sentence now argues with the new one)
- G4, one reader of live rows: fit_with_fixes -- fixed; H1 (one form of `ended` is answered otherwise), H5 (its border has no test)
- `story_report` step 5, `defects[].id`: fit -- reads one way; agrees with "every live bug of the record"
- Q5 tests: fit_with_fixes -- H5; the new row of TestStoryAsks repeats no other
- Q6 duplication: fit -- `reading` and `Since` share `LiveFrom`; none found besides: grep `.Live(` and `.Ended` over `factory/tools`, `factory/cmd`
- Q7 code quality: fit -- none found: the changed functions are short and flat
- Q8 hygiene: fit -- no CR in the three files checked
- Q9 ratchets: fit -- CI on this very commit is green
- Q10, Q11, Q12, otherwise: fit -- no new reader, judgment or name; the case no text names is H1
- class completeness: walked: `n` from 0 to two past the end; `ended` absent, null, empty, full, half, foreign, mixed, a text; none rows; other sections; id and file of a defect right, wrong, absent, joined, a tracker's key

## Question 1. The live readers

The old code and the new ran side by side on 12 random records (made by Add, Revise, Stale), at every border, with five forms of `ended`: 1770 calls of `Since`, no difference. `reading` lost no findings row that holds fields, and added none.

Why it holds:

- **A replaced row is never an ended one: true.** `Ended` is set in two places. `Stale` asks `own`, which refuses a replaced row; `cascade` walks `Live`. `replace` asks `own` too, which refuses an ended row. A record changed by hand does not load. In the run: 51 ended rows, none of them replaced.
- **None rows and other sections.** The old `reading` held them, the new one does not. No caller can tell: both ask only for `closes` and `about`; a none row holds no fields (`judge`), and `story_check`, the only step with `back`, writes in `findings` alone. `closes` is a field of `findings` only.
- **A mark past the end.** `mark` cuts it to the length; `LiveFrom` gives nothing there, where the old slice would have failed.

**H1. A list with one wrong value: the new code is silent where the old one spoke. Does not block.** `free/back.go::since`. `strs` gives `ok` false for a list with one value that is no text. Input: `"ended": ["CHK-9", 5]`, CHK-2 ended since. Old: `checks, ended: CHK-2 (not needed)`. New: nothing, so the reader of the repair is not told that a check went. The same for `[null]`. Our writer makes no such list; the edge was in the dispatch, and the mend is one condition. The last line of `since` becomes:

```go
	return strings.Join(d.Since(mark(row, d), ended, kept || ended != nil), "\n")
```

This is the old condition exactly: a list that is empty, or one that holds anything.

## Question 2. `listed`

**H2. A right id with a wrong file: the only line left names the wrong door. Does not block.** `free/story_gate.go::askSixResults`, the last line. Input: BUG-1 in `full.log`, one defect `{"id": "BUG-1", "file": "other.log"}`. Before the patch two lines came, and `BUG-1 (full.log) is not in defects` showed the right file. Now only: `'t' (other.log) is in defects of save.json and has no row of its own in bugs: add it with factory record add (...), or take it out of defects`. The first door makes a second row of the same bug, the second loses it. It is no dead end, but a false hint. The end of that text, `or take it out of defects when a row there already says it`, becomes:

> `or take it out of defects when a row there already says it; where its id names a row of bugs with another file, give it that file`

The old text stays whole in front, so the test row that quotes it stays green.

Passed and not a finding:

- A defect with an id and no `file` passes this ask, but the form gate of save.json refuses it (`defectProblems`).
- **A tracker project called BUG can hide a bug, narrowly.** BUG-1 in `a.md`, BUG-2 in `b.md`, one defect of `a.md` whose tracker key is also `BUG-2`. The gate refuses once, for BUG-1; the author writes `BUG-1, BUG-2` (row and key), and the row BUG-2 passes unsaid. The old code refused it. It needs three things at once: that project name, a key as low as a row's number, and a bug left out. Code cannot tell this from an honest join, so no change is asked.

## Question 3. The three sentences

**H3. Wrong values at several places have no rule now. Does not block.** `craft/automate.md`, "Lists are not multiplied". "Not a fault of this kind" does not say which kind. Input: one limit, entered at three places, one refusal owed by each ("A shared rule is tried once"). Before, a refusal was a fault, and one test walked the places. Now a wrong value is no fault, so the walk does not cover it, and three tests are as right as one: the very thing this bullet is against. Besides, "whatever each is to get" stands without the conditions of `test-code` ("the action is the same and its result is read the same way"; a run of its own when the start is used up). In place of the sentence "A wrong value entered is a value ... as the `test-code` page says.":

> Wrong values entered at one place are values, not different faults: the same steps with several values, or taken by several roles, are one test whatever each is to get, on the conditions the `test-code` page sets. One wrong value tried at several places is a fault like any other: one test walks them.

The critic's own line on that page ("a second test body for the same setup and action, also when only the role, or the value and what it is to give, differs") agrees with the patch and with this text. "Sold out" and "the cart holds the full stock" stay two tests: their setup differs.

**H4. Two neighbours on the role bullet argue. Does not block.** `craft/test-code.md`, role bullet, its last sentence. The new clause asks, for a given account, that every record shown is the member's own. That is an assert on a list which others on the stand may change, and the next sentence forbids any such assert. A reader who obeys the last sentence drops the check G3 brought. In place of "No row asserts a list or a count that others on the stand change.":

> No row asserts the whole content or the count of a list that others on the stand change.

"Holds this one", "does not hold that one" and "each is the member's own" stay allowed; "exactly these" and "five of them" do not.

## The test

**H5. The border of `LiveFrom` is not held by its own test. Does not block.** `record/record_test.go::TestSeenAndSince`. The mutant `<` to `<=` survives: the row at the border, TST-2, is replaced at once, so no live row stands exactly there. TST-3 is one place further. In the call, `Since(border, now.ended, now.ended != nil)` becomes:

```go
Since(border+1, now.ended, now.ended != nil)
```

with this comment above the loop: `// TST-3 stands exactly at border+1: the first row asked for is in`. Run: green; asked from `border+2`, which is what the mutant would do, it is red and TST-3 is missing. The wants do not change.

replacement texts: H1, H2, H3, H4, H5 re-read in place; not re-read: none. All were put into a clone together (the comment of H5 aside) and run green. Inputs traced: H1: absent, null, empty, texts, mixed, `[null]`, a text; H2: a wrong file, two defects of one file over one row; H3: several values at one place, one value at three, three roles; H4: a made account, a given one, the admin's row.

## Probe

`mutate_once.py --root` on a clean clone of 5c7f9b000; three runs, the cap; status empty after.

- `story.go::LiveFrom`, `<` to `<=`: TestSeenAndSince, `outcome: survived` (H5)
- `story.go::Since`, `kept &&` dropped: TestSeenAndSince, `outcome: killed`
- `back.go::reading`, the step not asked: TestCheckReturn, `outcome: killed`

## Trail

Read: the previous verdict; the patch (the same as the commit's own diff); `record/story.go` to `shown`, `edit.go`, `storage.go::Load`, `fields.go` to `tied`; `back.go` from line 22; `story_gate.go` in the parts of the asks; `gates.go::strs`, `defectProblems`; `paths.Place`; `automate` whole, `test-code` in part, role and account lines of `test-data`, `check-selection`, `test-design`; steps and fields of `record-schema.yaml`. Not opened: the other sentences of `story_report` against the rest of the road.

Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11582CWD-1`: `clean` (as reviewed), `diff` (the five fixes; `tools/record/old_test.go` and `tools/free/old_test.go` hold the comparisons, not for the commit).

```
as reviewed: TestCheckReturn, TestStoryAsks: ok free 73.156s; package record whole: ok 15.713s
TestOldAgainstNew: compared 1770, ended rows 51, ended and replaced 0; PASS
TestEndedForms, as reviewed: ["CHK-9", 5] -> ""      with H1: "checks, ended: CHK-2 (not needed)"
with H1 to H4: TestCheckReturn, TestStoryAsks, TestEndedForms: ok free 35.659s; ok rows 4.747s; ok pages_check 5.061s
with H5: TestSeenAndSince: ok record 1.724s
CI of 5c7f9b000: ci success (run 52538073761), factory release artifact success
```
