# Review: every choice has an otherwise (t-10952IMT)

Reviewed: `git diff fe442c6a..1b1500cb`, branch w/open-lists, 8 files, +37 -9. Requirement: W-776IMT to W-781IMT in `forge/owner-words.yaml`.

20261224-otherwise: blocker -- 3 blocking (F1, F2, F3), failure_class: spec (the rule's text; the code needs small fixes)

The direction is right. Each blocking fix is one or two sentences of text.

- 1 the real case: fit_with_fixes -- the brief would now be questioned; ways through remain (F4, F5)
- 2 the owner's words and other lines: blocker -- F1, F2, F3
- 3 cost and `none`: fit_with_fixes -- cheap; `none` is a small hole, `-> refused` a larger one (F4)
- 4 the code: fit_with_fixes -- F6, F7, F8
- 5 simpler: fit_with_fixes -- one judge in `check` instead of two (F6); the rest is already small
- tests: fit_with_fixes -- 1 of 3 mutants killed (F7)
- one road: fit -- no language, project or harness is named; one line for every node
- factory node: fit -- a rule text, nothing shipped changes; F2 names a factory text that must
- VARIETY: blocker -- F1: on an unknown at a gate two lines order different moves
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F6: the regex is a second reader of an owns path beside `rel_owns` (dispatch.py:111) and `related` (:299)
- CODE QUALITY: fit -- one function of 12 lines, nesting 1; the name is true
- ratchets: none read -- the branch is not on origin and has no PR, so no CI run exists
- class completeness: walked the forms of an owns path, the forms of an entry, `new` against `check`, the twin `unknowns`, the five role files, COORDINATOR, the Codex bindings, 10 other lines of RULES.md

## Findings

**F1. Blocks. At a gate, two rules cannot both be kept.** `factory/RULES.md:82`: a case not named is "carried on by the general way ... never refused". Against it:
- :101 (A gate does not decide on an unknown) orders for "an unknown word": ask, or "refuse with a door", "never a pass";
- :17 and :32: code with no move for a state "stops with one question to the person (`dead_end`)";
- :15: a person's free words "never pass a ban or a gate", while :82 lists "an answer of the person" among what is carried on;
- `.claude/agents/critic.md:43`: "a request stopped for it, blocks", so a critic must block what :17 orders.

Input: a stage boundary reads a check's outcome `in doubt`, a word it does not know. By :82 the builder lets it go on; by :101 that is a pass on an unknown. The exception "a safety limit" does not cover it.
Fix, :82, after "led by the agent": "At a gate, a ban, or a state the code has no move for, the general way is the road of their own lines (A gate does not decide on an unknown; `dead_end`; a refusal naming a door the role can take): the case is kept under its own name and handed to who can settle it, and it is never a pass." In critic.md:43: "or a request ended with no door for it, blocks".

**F2. Blocks. The rule's model example is not true of the package, and W-781IMT is not carried out.** :82 says the verdict's `not decided` "means all the rest". `factory/craft/report.md:40` gives it one narrow case: "no main part was checked". The words are chosen by "the first line that fits the record", and the last one, line 42, is "ready from the testing side: none of these". So the rest falls on **ready**, the worst place for it.
Input: every main part was checked, no bug, but something happened that no line foresaw (the stand was swapped for another build half way). No line fits, so the word is "ready". The owner said of `not decided`: "Это по сути всё остальное, так что ничего не должно потеряться".
Fix: report.md:40 "no main part was checked, or something in the record bears on the word and no line here covers it; say what it is and what would decide it"; :42 "none of these, and nothing in the record is left unexplained". Add report.md to `executed_in` of W-781IMT. `gates.go:680` needs no change: the project's word has its place in `why`.

**F3. Blocks. The rule gives back the fork of the workflow, which W-780IMT names first.** :82 covers "a fork of the workflow", then lets a set stay closed "when it is a switch of the factory's own (a command and its flags, a field's name, a mode)". The factory's forks ARE its modes. The live one is `route` (`gates.go:404`: "`route` must be one of answer, work, work_checked, onboard"), and section 3a of the blocks spec already closes "`route` and the modes" with this very reason. A designer can call any fork a mode, and nothing is asked further.
Fix: "a switch of the factory's own may keep a closed set of words, but it names the position that takes a situation none of the others fits (for `route`: the general one, led by the agent)". Then the word stays closed and the situation does not.

**F4. Fix before merge. The answer is asked for but nobody is made to read it.** The tool accepts `kinds of a finding -> refused, the agent picks again`, which is the original fault written in the right form. That is correct for code: meaning is a role's. But the role's side is weak: `critic.md:43` is the only one of these standing questions with no "own verdict line", so a critic that skips it leaves no trace.
Fix: critic.md:43 add "with its own verdict line `otherwise:`, naming the case tried at each choice".

**F5. Fix before merge. The builder is not told what the line is for.** `builder.md` has no word of it, while the designer and the critic got theirs. A builder adds choices that no plan names (the `gap` word dropped in `save.go` was such a one).
Fix, builder.md, beside line 36: "a choice you add or meet that the `otherwise:` line does not name is answered in the report the same way".

**F6. Fix before merge. The check misses forms, and `check` does not judge the line.** `forge/tools/dispatch.py:399-409` and `:203`. Run through the real command:

| Input | Now | Should be |
|---|---|---|
| builder, `--owns factory` (the folder; also absolute) | issued, exit 0 | refused |
| builder, `Factory/own.go` (one folder on Windows) | issued, exit 0 | refused |
| builder, a backticked relative path with a space | not asked | refused |
| builder, own path in a worktree folder named `factory`, or `forge/tests/fixtures/go_control/cmd/factory/` | asked | not asked |
| `check`, a factory builder's header with no `otherwise:` | ok | missing |
| `check`, a designer's or builder's `otherwise: none` | ok | needs a why |
| `kinds ->` (empty side), `none -> none` | accepted | refused |

Right today: relative, absolute, `./` and backslash paths; mixed forge and factory owns; critic and scout not asked; `none`, `none -- ` and `none - why` refused; one entry of several with no `->` refused. An entry that starts with `->` never arrives: argparse stops it, exit 2. A newline in an entry is caught only by luck, as `repeated: owns`; `form_problems` names the newline for other flags and not for this one or `unknowns`.
Of 873 past builder dispatches in the journals, 417 named factory paths, none in a missed form: a gap, not a daily loss.
Fix: judge the line once, in `check`, which `new` runs too: owns through `rel_owns`, then `related(rel, "factory")`, which already folds case, backticks and `(new)`; each side of `->` not empty. `form_problems` keeps only the newline test, for both flags.

**F7. Fix before merge. Two load-bearing places have no row.** Mutant `all(` -> `any(` (one good entry covers a bare one) survived; mutant taking `otherwise` out of the table in `problems` (the `check` of a written header) survived. Add two rows: designer with `["kinds -> kept", "areas"]`, want 2; a `check` of a header with the line removed. The slice `BASE[:-4] + BASE[-2:]` breaks silently when BASE grows: take the flag out by its name.

**F8. Fix before merge. Texts that say more or less than is so.**
- `forge/mechanisms.json:43` "work on the factory that says nothing ... is refused": only a designer's, or a builder's on `factory/`, and only for presence. Say so; the same "in part: presence" at the tool mark of RULES.md:82.
- `COORDINATOR.md:165`: "no `handoff:` a designer's with": a comma was lost.
- RULES.md:81 "the next rule holds": name it (Every choice has an otherwise); a line put between breaks it.
- Section 3a of the blocks spec cites the rule as "A list of words is open" and has a `lists:` line; neither name exists. It lies outside this diff; the Lead renames both in this round.

## Answers

1. **Would it have stopped the case?** Mostly yes, at three places. The Lead writing the brief must put `kinds -> ...` in words and sees the refusal text; the designer owes a table that names "the agents' own words", the exact hole of "no value of a project is read"; the critic tries a foreign case. Still through: `-> refused` accepted by all three (F4); the list called a mode (F3); a list nobody named, visible only if the critic walks the plan and not the line.
2. **Her words.** W-779IMT: covered. W-780IMT: the faults of the factory are named, the forks are named and then half released (F3). W-781IMT: quoted, not true of the package (F2). Wider than her words: only at gates (F1). No conflict with Open variety (:80), Closed variety (:81) or One road.
3. **Cost.** One line per choice, two to eight a node. The refusal text gives the form, the kinds of choice, the allowed outcome, and forbids the known bad reason; a weaker model can follow it. A filled example would help: `kinds of a finding -> kept in the agent's word, shown as other`. `none -- no project reads it` is refused in words and accepted by code; right, since code must not read wording, given F4.
4. **Code.** F6, F7. The test fails without the check: 4 of 8 rows red.
5. **Simpler.** One judge instead of two (F6). Folding the line into `project differs:` is shorter but would lose the case: that question was answered "no project shape is refused" while the list stood closed. Keep it apart.

## Spot-checks

- "no second wording of it" (commit message): holds; the four places point at the RULES line by name. Control: grep `every choice` finds 5 files.
- Codex bindings need no edit: `.codex/agents/*.toml` send the reader to `.claude/agents/<role>.md`.
- Other callers of `new` with a designer or a factory builder in tests or tools: none but the two test files; the same grep finds both.

## Probe

Tree: a clone at 1b1500cb in the scratchpad folder t-10952IMT-1; status clean before and after; control `test_dispatch_checks.py`: 37 passed in 14.06s. Runner `mutate_once.py --root`, test `::test_otherwise_line`:
1. ` + otherwise_problems(a)` removed: `outcome: killed` (4 failed, 4 passed)
2. `all("->" in x` -> `any(`: `outcome: survived` (8 passed)
3. `"otherwise": "designer"` -> `"nobody"`: `outcome: survived` (8 passed)

## Trail

Read: the whole diff; RULES.md:12-60 and 76-107; dispatch.py:111-118, 165-300, 371-409, 455-480, 962-972; critic.md, designer.md, builder.md (matching lines); COORDINATOR.md:156-168; report.md:28-50, 94; gates.go:396-425, 660-700; free-stages.yaml; the blocks spec but for its section 6; W-774IMT to W-781IMT; the head of the blocks spec's own review.
Run: the narrow test file; 31 inputs to `otherwise_problems`; 6 through `new` and 6 headers through `check` by a temporary test in the clone, removed; the journal count; `git ls-remote origin refs/heads/w/open-lists`: empty; `gh pr list --head w/open-lists`: `[]`.
Not done: the full `test_token_tools.py`, whose BASE this diff changes (CI's).
