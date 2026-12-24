# Re-review: every choice has an otherwise (t-10953IMT)

Reviewed: `git diff 1b1500cb..e920ca00`, branch w/open-lists, 8 files, +48 -29, against F1 to F8 of `20261224-otherwise-review.md`.

20261224-otherwise: blocker -- 1 blocking (N1), failure_class: spec (the text of F2's fix, which I proposed myself, leaves a hole)

- F1 to F8: 7 fixed, F2 in part
- `not decided` in report.md: blocker -- N1; N2 beside it
- the rule against the gate lines: fit -- RULES.md:82 now sends a gate, a ban and a state with no move to their own lines (:15, :17, :32, :101), "never a pass"; critic.md:43 agrees
- the other texts on the four words: fit -- listed under Spot-checks
- the code: fit_with_fixes -- N4
- tests: fit_with_fixes -- N5; killing power is judged by reading only (see Probe)
- one road: fit -- no language, project or harness is named; one judge for `new` and `check`
- factory node: fit_with_fixes -- the page is a default and the project's own form and criteria still win (report.md:44, :94); a free agent is not hindered but for N1; no harness is named. The commit does not write the `project differs:` and `free agent:` answers: put these in the pull request's text
- otherwise: fit_with_fixes -- cases tried: a record no line foresaw -> `not decided`, kept; a small unexplained thing -> no line (N1); a request none of the routes describes -> no position named (N3); an owns path in no known worktree -> refused by name
- VARIETY: fit -- the unknown is handed on, never passed
- DUPLICATION AND CONSISTENCY: fit -- the second reader of an owns path is gone, `rel_owns` and `related` are used; none other found: grep `otherwise` over forge/tools, forge/hooks, .claude
- CODE QUALITY: fit -- one function of 13 lines, nesting 1
- ratchets: none read -- the branch is not on origin and has no pull request, so no CI run exists; a draft pull request is owed before merge
- class completeness: walked every line of the delivery word with small, large and unforeseen things in the record; the project's criteria; 20 forms of an owns path; 24 forms of an entry; the texts that repeat the four words

## F1 to F8

| No | State | Where |
|---|---|---|
| F1 | fixed | RULES.md:82, "At a gate, a ban, or a state ..."; critic.md:43, "ended with no door for it" |
| F2 | in part | report.md:40, :42: the rest no longer falls on "ready", but see N1. Not fixed: `executed_in` of W-781IMT still names only RULES.md |
| F3 | fixed | RULES.md:82, "a switch of the factory's own (a route, a mode) names the position ..."; its first consumer owes it, N3 |
| F4 | fixed | critic.md:43, "Its own verdict line, `otherwise:`" |
| F5 | fixed | builder.md:37 |
| F6 | fixed | dispatch.py:199-210, :394; every row of its table now gives the wanted result |
| F7 | fixed | test_dispatch_checks.py:108 (`[KEPT, "areas"]`), :119-124 (`check`); BASE is cut by the flag's name (:113) |
| F8 | fixed | mechanisms.json:43; COORDINATOR.md:165; RULES.md:81 names the rule; section 3a of the blocks spec cites it by name and has `otherwise:` |

## Findings

**N1. Blocks. An ordinary clean record can now fit no line, and the nearest one is "not decided".** `factory/craft/report.md:40-43`.

Record: all main parts checked, one low bug, and one console warning nobody explained, which cannot be more than a low bug.
- :41 does not fit: it takes an unexplained failure only when it "could turn out to be a critical or major bug".
- :42 does not fit: "nothing in the record is left unexplained".
- :40 fits only if the warning "bears on the word". One tester says no and has no word. Another says yes, since it is what keeps "ready" away, and writes "not decided".

Before this diff the word was "ready". Almost every real run leaves a small thing unexplained, so this is the evasive verdict the owner did not ask for, and two testers with one record differ, against :38. The sample's own open question (at worst "a medium bug") is read the same two ways.

Two smaller faults of the same words: "no line here covers it" does not say whether :41 to :44 count as "here", though the reader stops at the first line that fits; and :43, which lists what does not move the word, does not name the small unexplained thing.

Fix, three edits:
- :40: "no main part was checked; or the record holds something that could make the word another one and that none of these four lines, nor the two points under them, speaks of: say what it is and what would decide it. A thing that can be no more than a medium bug is never the reason;"
- :42: back to "none of these." With :40 taking the rest, the addition is not needed.
- :43, after "each ordinary part not checked": "an observation nobody explained or an open question that can be no more than a medium bug,"

**N2. Fix before merge. The project's criteria can soften "not decided".** `report.md:44`: a criterion not known gives "once you finish the checks" "unless "not ready" already fits". Record: something unforeseen makes the word "not decided", and the project's item "coverage 80%" is not known. By :38 the first line that fits is "not decided"; by :44 it is "ready once you finish the checks", the softer one. The fault was there for "no main part was checked"; the wider :40 makes it commoner.
Fix: "unless "not ready" or "not decided" already fits".

**N3. Fix before the blocks spec is built. The rule's own example is not yet followed.** RULES.md:82 says a route names the position for what none of the others fits. The brief of the plan stage (`factory/data/assignments.yaml`, "The route") gives only "In doubt between two routes take the heavier": a doubt between two, not a request none describes. Section 3a of `20261224-factory-blocks-spec.md` keeps `route` closed for the old reason ("switches: the word chooses which stages run") and names no position. The spec is the Lead's and lies outside this diff.
Fix, in 3a and as one sentence of that brief: "A request none of the three describes is `work_checked`; `route_why` says what it is."

**N4. Fix before merge. Two forms get a refusal that does not say what is wrong.** `forge/tools/dispatch.py:205-210`.
- `None of the outcomes -> kept` is refused: `(?!none\b)` takes any choice whose name begins with the word. Fix: `(?!none\s*->)`; `none -> none` and bare `none` stay refused.
- In a header written by hand, `areas -> stored; named in the text` is cut at `; ` and refused, and the text does not name the separator. Through `new` the same entry passes, its `;` made a comma. Fix: add "entries are parted by `; `, so an entry holds none" to the refusal.

**N5. Fix before merge. Rows that ask the same twice.** `new` runs `check`, so four rows of `test_check_reads_the_otherwise_line` (test_dispatch_checks.py:120-121) repeat rows of `test_otherwise_line` (:107-109): the designer with no line, `factory/own.go` with no line, the critic, and `otherwise: none`. Cut the critic's first, then `none`, then the designer's. Keep the backticked path with a space, `x/factory/own.go`, the good line, and one missing line.

## Seam and class notes

- W-779IMT to W-781IMT, cited in RULES.md and dispatch.py, are not in `forge/owner-words.yaml` at e920ca00; they stand only in the uncommitted copy of the main checkout. They must land with the branch, with `factory/craft/report.md` added to W-781IMT.
- An owns path in a worktree that does not exist yet is not asked for `otherwise:`, but it never passes: `check` prints "owns path not inside the root or a linked worktree of it". `--worktree-base` is judged on the repo-relative form, so it is asked.

## Spot-checks

- Texts on the four words, all agreeing with the new meaning: questions-to-person.md:37 lists the words only; the last stage's brief sends the reader to "the lines of the delivery word" and has `why` for what decides it; report.md:94 never gives "not decided" the best word of a project's form; the sample's verdict is "not ready", untouched; gates.go:680 and :738 check the word and point at the page; dashboard/testing.go:231 shows the word and `why` as written, with no label of its own; RULES.md:44 "one rule that gives them". Control: the same grep finds the changed lines.
- No second copy of the old sentence: grep `no main part` over factory, .claude, forge/tests finds report.md:40 only.
- "judged once, in check" (commit message): holds.

## Probe

probe: none -- three calls of `mutate_once.py`, each `outcome: invalid`: I gave `--test` a file with no `::name`, and the runner refused before any mutant ran. The cap of three counts invalid ones, so I did not go on. By reading: with `all(` made `any(`, the row `[KEPT, "areas"]` would return 0 where 1 is wanted; with the judge no longer called from `problems`, the rows of both tests that want a refusal would fail. This is traced, not run.

## Trail

Tree: a clone at e920ca00 in the scratchpad folder t-10953IMT-1; status clean after the run. `python -B -m pytest forge/tests/test_dispatch_checks.py -q`: 51 passed in 8.89s.
Run: 20 owns paths and 24 entries through `otherwise_problems`; three written headers through `dispatch.py check`; `gh pr list --head w/open-lists --state all` and `git ls-remote origin refs/heads/w/open-lists`: both empty.
Owns asked: `factory`, `factory/`, `./`, `Factory/`, backslash, backticks with a space, `(new)` in and out of them, `.`, absolute in the root and in a linked worktree. Not asked: `factory2/x`, `forge/tests/fixtures/go_control/cmd/factory/a.go`, a path outside the repository.
Entries refused: empty, bare, `none`, `none -> none`, an empty side. Accepted though odd: `kinds -> none`, `kinds -> refused` (the critic's to judge), `kinds -> kept;areas` with no space after the `;`.
Read: the whole diff; dispatch.py:44-290, 385-510, 880-960; report.md:27-47, 90-160; RULES.md:12-60, 76-107; designer.md:19; gates.go:395-425, 665-720; testing.go:228-252; assignments.yaml (the last stage, the routes); questions-to-person.md:25-45; section 3a of the blocks spec; W-779IMT to W-781IMT; the second review of the verdict forms.
Not done: a valid mutant run; the CI sets.
