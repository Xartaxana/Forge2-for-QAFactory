# Code review: A39 N2 and N3 (t-11815ZAK)

Diff 5a555b9b..a7a1f1ae, branch w/t-11815ZAK, and the Lead's test cf9eb886. First code review of these nodes.

- N2: blocker -- failure_class: spec. The code does what 2a and 2b say. Two things block: the test case for H3 proves nothing (F1), and with a damaged `opened.jsonl` the person reads something false (F2). Not blocking: F3, F7
- N3: fit_with_fixes -- the spec's texts are in word for word; two sentences of `safety.md` claim too much (F4, F5)
- cf9eb886 (TestChangesOfOneRequest): fit_with_fixes -- right and needed, but too long for the branch's volume (F6)

Standing questions:

- Q1 fit to the spec: fit -- 2a to 2e and 3a to 3d as written; an unknown is asked about, never passed
- Q2 silent points: fit -- `sortChanges`, see answer 1
- Q3 seams: fit -- edits are local, nothing reordered
- Q4 class completeness: fit_with_fixes -- F2, F3, F7
- Q5 tests: blocker -- F1, F6
- Q6 duplication and consistency: fit -- none found: `opened.Read(`, `opened.Standing(`, `.Option ==`, `"deny"` grepped over `factory/tools`; `decides` is the one place that matches a path. `sortChanges` repeats two lines of `standing` because it needs the error and the count
- Q7 code quality: fit -- no new function over 60 lines or 3 nesting levels, no dead branch
- Q8 hygiene: fit -- `git diff --check` silent, no CR in the diff
- Q9 ratchets: fit -- no row added or raised in the diff
- Q10 architecture: fit -- P13 is named in the report, AR-2, AR-16, FR-6..10 and AR-29 in section 1 of the spec. `lineDenied` has its producer (N1's data line) and its reader (`changesShown`)
- VARIETY: fit -- an unknown branch, option word or store state is asked about; nothing stops a stage
- Q11 judgment in code: fit -- code reads the option field and the glob, no wording
- Q12 one road: fit -- one check for a free request and a story; no language, project or case in code
- factory node: fit -- `project differs:`, `free agent:` and "Outside a flow" stand in N2 and N3; plain text and git, so no harness is named
- otherwise: fit -- cases tried: an option word nobody knows (the line counts as damaged, all is asked); a branch that cannot be read; a store over its bound; a file with no path under the project (matches no place, asked); a file both kept and denied (stays kept)
- exclusions that stay: none added; the 16 `default:` lines of `universality.py` are older rows, the diff touches no data file
- volume: fit_with_fixes -- N2's +45 code lines hold (about 9 are the moved loop); tests exceed code once cf9eb886 joins (F6)

class completeness: the three calls of `changesShown` (all pass the standing rows); readers of `Standing` and `Allowed` (`changes.go`, `free.go::openedNote`, `run.go::acts` and `withAsk`; on an unknown branch they now name denies, which is right); every page with the exit-check sentence (README, START, free-request, story, safety, the question's text and stop line). Left over: F2, F3, F7.

## Findings

**F1. Blocks. The H3 test case passes without the H3 code.** `changes_test.go`, the constant `allow` in `TestOutputsAreNotAsked`. Its row has `"branch":"*"`, but "every branch" is `opened.Any`, which is `:any`. The row stands on no branch, so `closed/a.md` was never allowed and is asked about anyway. Removing `skipped > 0 ||` from `sortChanges` leaves the test green (probe 2). The code itself is right.

- old: `{"glob":"closed/**","branch":"*","option":"allow","question":1}`
- new: `{"glob":"closed/**","branch":":any","option":"allow","question":1}`

On a copy: green with the code, red without the condition (`allow before the cut: ... left` lacks `closed/a.md`).

**F2. Blocks. With a damaged or unreadable `opened.jsonl` the person reads something false.** This is the builder's snag, and it is real. Input: `outside/**` allowed, plan output `docs/`, one cut line in the store. The stop print says the list is "outside the places where you allowed changes and those the plan names for its results", then lists `outside/y.md` and `docs/d.md`. Status adds `outside/** on branch master: changes allowed`. Nothing says why, or that mending the file ends it. The dispatch's edge asks that what they read is true; the spec gave no text for it. Four texts, no new code line:

1. `assignments.yaml`, `changes_question`, `text`:
   - old: `or one in a place where you answered deny, is listed all the same), and the factory's folder`
   - new: `or one in a place where you answered deny, is listed all the same; while .light-factory/opened.jsonl, the file of your answers about places, cannot be read whole, files in both kinds of places are listed too), and the factory's folder`
2. The same row, the stop line:
   - old: `or one in a place where you answered deny, is listed all the same; a folder that is its own repository`
   - new: `or one in a place where you answered deny, is listed all the same; while .light-factory/opened.jsonl, the file of your answers about places, cannot be read whole, files in both kinds of places are listed too; a folder that is its own repository`
3. `free.go::openedNote`, two strings:
   - old: `%s is not read (%v); it allows no change\n`
   - new: `%s is not read (%v); it allows no change, and until it can be read a request's end asks about files in the places for results too\n`
   - old: `%s: %d unreadable line(s) ignored; they allow no change\n`
   - new: `%s: %d unreadable line(s) ignored; they allow no change, and one may hold a refusal: until you mend or delete them, a request's end asks about files in allowed places and in places for results too\n`
4. `docs/free-request.md`, Changed files:
   - old: `is still asked about). It undoes nothing.`
   - new: `is still asked about). While `.light-factory/opened.jsonl` cannot be read whole, it asks about files in allowed places and in the places for results too. It undoes nothing.`

**F3. Fix before merge, not blocking. `docs/story.md`, Where results go: the next sentence became false.** It says the check does not ask about files the record names as evidence or run output. `flow.go` puts those into the same `Outputs`, so one in a denied place is now asked about.

- old: `does not ask you about files in those places; a file deleted there, or one in a place where you answered `deny`, is still asked about. Nor does it ask about files the record names as evidence or as the output of a run.`
- new: `does not ask you about files in those places, nor about files the record names as evidence or as the output of a run; of all these, a deleted file, or one in a place where you answered `deny`, is still asked about.`

**F4. Fix before merge, not blocking. `docs/safety.md`: "has no such gap" holds only on the branch of the answer.** Run: `closed/**` denied on `master`, HEAD moved to `dev`: `closed/a.md` stands among the results, unasked. No page says how far a `deny` reaches.

- `docs/safety.md`, old: `has no such gap.` new: `has no such gap on the branch or branches the question named.`
- `docs/free-request.md`, Permission, old: `delete the matching lines of `.light-factory/opened.jsonl`. An answer given after` new: `delete the matching lines of `.light-factory/opened.jsonl`. A `deny` holds on the same branches as an `allow` would. An answer given after`

**F5. Fix before merge, not blocking. `docs/safety.md`: "not to ask again" leaves out the one case where the agent does ask.** `part_acts` has it ask once when the request itself asks for the act, and `docs/knowledge.md` says so.

- old: `not to do it and not to ask again.`
- new: `not to do it and not to ask again, unless a request itself asks for it.`

**F6. Fix before merge, not blocking. TestChangesOfOneRequest takes the branch over its test volume.** Added lines from main (`git diff --numstat`, `factory/*.go`): this branch 237 test, 258 code. With the 28 lines of cf9eb886 it is 265 test against 258 code; N4 adds no code. What the test checks beyond coverage (order, another request's end, an unreadable store) already goes through `status` in `save_test.go::TestLastingWordsWalk`. Delete the function, its comment and the `slices` import (its only use), and end `TestCommandEndsHerRowOnAnOpenAnswer` with:

```go
	told := "" // invariant D: what the answers of T1 wrote and ended, in the store's order; T2 is told nothing
	for _, c := range testpkg.Ok(Changes(s, "T1"))(t) {
		told += c.ID + "|" + c.Ended + ";"
	}
	if told != "KN-1|;KN-2|;KN-3|;|denied.prod: prod;|stops.story_sources: lifted;|never push;" || len(testpkg.Ok(Changes(s, "T2"))(t)) != 0 {
		t.Errorf("told to T1: %q", told)
	}
```

Run on a copy: green, `Changes` covered 94.7% in its own package. The branch is then at 244 test lines.

**F7. Fix before merge, not blocking. A neighbour comment is now false.** `opened/branch.go`, the comment of `None`, on `Unknown`. Old: `(it matches no row)`. New: `(no allow stands on it, a deny does)`.

## Answers to the four questions

1. `sortChanges`: same behaviour as 2b. The store is read a moment later than before, after `changes.Since`, which changes no result. Five parameters is the fewest without hiding an error: `work` comes from a call that can fail, and that failure must reach `exitChanges`.
2. The snag: yes, the person reads something false. Fix: F2.
3. TestChangesOfOneRequest: right (values follow from invariant D, not from a run) and needed (CI run 53017753647: `Changes crap 132 > 20, covered 0/19`; run 53018383815 with the test: success). Shorten it by F6.
4. The pages: each new sentence was read against the code, N1 included. False or too wide: F2 item 4, F3, F4, F5. The rest holds.

## Tests

The builder's check would have shown the failure for a denied plan output, for a cut store and for an oversized one: its red line on the old code has `closed/a.md` among the results. It would not have shown it for an allow before a cut deny (F1). Row 2 was first red only as `undefined: Denied`, which is no red; the builder's second run, on a copy with a wrong lift rule, is a real one. Expected values come from the spec. No row to cut in N2's own tests; no test left out for budget.

Probes, by `mutate_once.py --root /home/user/wt/t-11815ZAK`; control green, `git status --porcelain` empty before and after:

1. `sortChanges`, `skipped == 0` dropped from the results case, TestOutputsAreNotAsked -- outcome: killed
2. `sortChanges`, `skipped > 0 ||` dropped from the asked case, TestOutputsAreNotAsked -- outcome: survived (F1)
3. `Standing`, `r.Branch == Any` dropped, TestStore -- outcome: killed

## Spot-checks

Run by a scratch test through `exitChanges`, `changesShown` and `status`:

| Case | Result |
|---|---|
| no deny row | lists as before |
| deny of a planned place | asked, marked |
| deleted file in a denied place | both markers |
| later narrower allow inside the deny | that part is a result again |
| later wider allow | nothing asked |
| denied place outside the plan | asked, marked |
| kept file in a denied place | not asked again, not among the results |
| unknown branch | denies stand, allows do not |
| damaged line | no result passes, allowed places asked, the kept file stays kept |

- Report claim "staticcheck 0": re-run in the main checkout only, `staticcheck: 0 findings`; for this branch it is the builder's line.
- `similar:` and `friction:` of the report agree with the diff.

replacement texts: F1 to F7 re-read; not re-read: none. All were applied to copies, each old text found once. After F1 and F2 items 1 to 3: `free`, `rows`, `opened`, `pages_check`, `cmd/factory` green. After the page texts and F7: `opened`, `pages_check`, `cmd/factory` green. F6: `knowledge` green. The F1 kill was run on the copy by hand, since the three runner mutants were spent.

Not judged: CI of this branch (none has run on it; the `ties` row is unread), Windows, a live run of a model over these texts.

## Trail

- Read: the spec's four files except N4 (its owns, code and test lines only); the report; the whole diff and cf9eb886; `changes.go` and `opened.go` whole; parts of `free.go`, `run.go`, `ask.go`, `flow.go`, `knowledge.go`, `branch.go`; the `part_*`, `ban_question` and `changes_question` rows; the changed pages; `TestLastingWordsWalk`, `TestCommandEndsHerRowOnAnOpenAnswer`.
- Control: `go test -count=1 -run 'TestOutputsAreNotAsked|TestStore' ./tools/free ./tools/opened` -> `ok factory/tools/free 0.138s`, `ok factory/tools/opened 0.022s`.
- Copies: scratchpad `t-11815ZAK-3/c` and `t-11815ZAK-3/d`.
