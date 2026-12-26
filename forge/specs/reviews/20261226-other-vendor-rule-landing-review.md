# Plan review: the other-vendor rule as it lands (L-681YTF), working tree over 3ce0b9a0

task t-11131YTF, critic. Reviewed: `.claude/skills/other-vendor/SKILL.md` (the page), the working-tree diff of `forge/COORDINATOR.md`, `forge/calibration.md`, `.claude/skills/idea-goal/SKILL.md` and the draft `forge/specs/20261226-cross-vendor-critic-rule-draft.md`.

## Verdict

- other-vendor rule landing: blocker -- two findings block, each closed by a few sentences on the page: F1 (the exemption frees every large piece now in flight) and F2 (from a Codex-hosted session the road reviews with the same vendor and reads as done). Forks F1 to F5 stand.
- failure_class: spec
- (1) replacement text carried, additions founded: fit_with_fixes -- every clause is on the page; two additions are wrong at source (F1, F3), one sentence is false in code (F7)
- (2) edges: blocker -- F1, F2; also F3 to F7; table below
- (3) owner's words: fit_with_fixes -- the three places are W-853YTF's and none is added; the ceiling is not stated as the Architect's, and W-798CWD is quoted by half (F4)
- (4) K22: fit_with_fixes -- it reads all three places, but passes on an endless record and on skipping always, and two of its inputs have no carrier (F6, F8)
- (5) cost of a mechanism: fit_with_fixes -- all answers are present, K22 is registered; F9
- (6) second home, contradictions: fit_with_fixes -- none with Acceptance, Critic gate or Parallel writers; idea-goal contradicts the page (F3) and cell 7 restates its rule (F9)
- each number has its carrier: fit_with_fixes -- all but the six (F4)
- siblings, axis 1: fit -- the page calls the launcher "a run record whose program and home paths are its own" and names the owed command; draft section 5 adds "second caller". No third road appears
- Q4 class completeness: fit_with_fixes -- see `class completeness`
- Q6 duplication: fit_with_fixes -- F9
- Q10 VARIETY: blocker -- the session's host is an unhandled value (F2)
- Q12 one road: fit -- a forge rule; no project, language or package mechanism is touched
- otherwise: blocker -- cases tried: a Codex-hosted Lead (F2); a piece in flight at landing (F1); an idea with a spec per phase (F3); a release of the last one's size (F4); a cloud Lead's piece and release (F5); a limit with no reported reset (F7)
- tests (Q5): n/a -- no code, no `test:` table
- DoD: fit -- ratchet exit 0, rules_coordinator 63,176 of 63,187; `refs: green`, also with the untracked page staged in a scratch clone

## Edges (question 2)

| edge | can the Lead act | finding |
|---|---|---|
| place 1 | unit and moment yes; where the step stands, no | F3 |
| place 2 | yes; the exemption breaks it | F1 |
| place 3 | yes; the size is not faced | F4 |
| no idea record | owed, yes; the moment "before the piece's record is closed" has no referent | F5 |
| nodes land one by one | yes | -- |
| over six sessions | half: what runs while she has not answered is not said | F4 |
| failed session, spent window | skip line yes; what it leaves in the exam home, no | F7 |
| cloud Lead | place 1 yes; places 2 and 3 do not say what waits | F5 |
| real finding on accepted work | yes: `defect_found` and a fix, as Acceptance says | -- |
| the given and the launch | yes, with three gaps | F6, F7 |
| the verdict's name, the marks | yes; a step of several sessions, no | F6 |

## Findings

**F1. Blocks. Page, Where it is owed, last sentence; draft section 8, "Work reviewed or closed before the page landed".** "Work whose spec was reviewed ... before this page landed owes nothing" frees the whole work, not the spec step alone.
- Input: the story flow. Its part specs were reviewed on 24.12.2026 (`20261224-story-flow-part-S2-review.md`, `-seams-review.md`) and its nodes are still on `w/story-flow`. By the sentence its piece owes nothing. K22 says "an idea's spec and its piece are two places" and would report it. This is the hole blocking finding F4 of the first review closed.
- Fix, R1.

**F2. Blocks. Page, the description and How one use goes, 2.** The road is always the Codex critic. Forge also runs with a Codex-hosted Lead: `.codex/config.toml` sets it to `gpt-6.2-sol`, `.codex/agents/critic.toml` binds the critic to the same model, and COORDINATOR (Tiers and roles) says to use the active host's bindings.
- Input: a piece whose critics ran in Codex. The step runs `gpt-6.2-sol` on what `gpt-6.2-sol` reviewed, a file `*-other-vendor-review.md` appears, K22 is satisfied, and no other vendor has read the work.
- Fix, R2. It needs no new launcher.

**F3. Fix. Page, place 1; idea-goal cell 6.**
- "The step stands in the goal document, beside step 6 of idea-goal": step 6 is a row of the skill's table, not of a goal document; the template has no place for it; and the skill says "Steps 5-8 only READ the document". The replacement text had "in that spec". The move is not among section 8's changes.
- "its spec, once" does not fit an idea with a spec per phase. The team-factory plan says so of itself ("Спека каждой фазы пишется по этим результатам"). One Lead reviews the first, another each. R3 takes each; the count is the Architect's.
- Fix, R3.

**F4. Fix. Page, Budget.**
- Six sessions and "money, schema and core paths first" are the Architect's (draft section 8), but the page states them bare, next to "the windows are her subscription's", so they read as the owner's limit. The arithmetic (6 x 7 = 42 points) stands only in the draft.
- W-798CWD has two halves; "начиная с более дешёвых моделей" is not answered on the page. Section 8 answers it.
- Every release of the last one's size passes six: 1.2.0 to 1.3.0 is 1,183,066 bytes, the measured diff 58,297, so about 21 sessions at the measured size; six read about 30 %. Without a line on what happens then, place 3 of her word is either narrowed silently or stops at a question.
- Fix, R4.

**F5. Fix. Page, When it is not run, second bullet; place 2.** Only "an idea's fix round does not wait" is said. A cloud Lead at place 2 cannot tell whether the piece may close, nor at place 3 whether publication may go. A piece with no record has no "record" to close. Fix, R5.

**F6. Fix. Page, How one use goes, 1 and 3.**
- A step cut into parts gives several answers; one file or several is not said. K22 wants "the sessions spent", and no file is told to hold them.
- At places 2 and 3 `dispatch.py new` issues an id and writes a `prepare` line. Nothing says what closes it, so it stays PREPARED in `journal.py open`.
- Fix, R6.

**F7. Fix. Page, How one use goes, 2; When it is not run.**
- "no sandbox or approval flag" is false in code: `codex_arm.py::child_argv` passes `-s read-only`. The README has the same phrase.
- The adapter computes `dirty(tree)` before the child but judges it only in `prove`, after the run (exit 24). A file left uncommitted, or ignored, costs a whole session.
- After a limit whose reset Codex does not report, `paused.json` with reset `unknown` stays in the exam home and refuses every later session until the Lead removes it (`measure/runs/forge-roles/main-codex-terra-20261225/README.md`, Known behaviour). A failed review can so stop the next exam, with no word on this page.
- Fix, R7.

**F8. Fix. Calibration row K22.**
- An open `--for lead` record satisfies it at every reading, for ever.
- Skipping every place satisfies it; only the zero count after three readings hints at it.
- "specs or plans of more than four nodes that were closed": a spec file has no closed state, so the reader has no list to start from.
- Fix, R8.

**F9. Fix. Second homes and stale lines.**
- idea-goal cell 7 repeats the page's threshold and moment ("over four nodes", "after its last node"). Replacement: "one dispatch per builder; the step of `.claude/skills/other-vendor/SKILL.md` where that page owes one". COORDINATOR's line repeats the threshold too, but as the trigger every session needs: fit.
- The draft still opens "not a landed rule", "No critic has read version 2", and its section 5 says K22's text "is in section 3", where the older wording stands. Fix, R9.

## Replacement texts

R1, page, last sentence of Where it is owed:
> What passed its moment before this page landed owes nothing, place by place: a spec our plan critic had read, a piece already closed, a release already published. A piece still open owes its own step even when its spec was reviewed earlier.

Draft section 8, the same bullet: "A spec reviewed, a piece closed or a release published before the page landed owes nothing; a piece still open owes its own step."

R2, page, a new paragraph at the end of What it is not:
> The other vendor is counted from the critic that gave our verdict. The road below is for work our Claude critic reviewed. Where our critic ran in Codex, the Codex critic is no other vendor: the Lead leaves a work-list record `--for lead` naming the commit and the spec, and a Claude Code session dispatches its own critic on them; that verdict is saved and marked as steps 3 and 4 say. Work reviewed on both hosts goes to the vendor that read less of it.

R3, page, place 1:
> 1. An idea with a goal document: each spec drafted from it, once, at the commit our plan critic reads, so both verdicts enter one fix round (a spec written in parts is one spec). The step stands at the head of that spec, written by the Lead before the spec goes to the critics.

R4, page, Budget, replacing the sentences from "More than six sessions" to the end:
> The reading order and the ceiling are the Architect's, until the owner's word: more than six sessions for one step need her word (six are at most 42 points of one five-hour window at the measured 5 to 7; her Codex limits are small, W-798CWD, and the exam shares them). Until she answers, the six run and the step names the parts left unread; for a release they are named to her when her word to publish is asked. The last release's diff was about 20 times the measured one, so a release will usually meet this. One session at a time, the cheaper model first (W-798CWD): the cheaper one was measured, one real point a review, so the step starts at the bound model. None runs while an exam runs.

R5, page, place 2: "before the piece's record is closed" becomes "before the piece is closed (its record; with none, its spec or plan marked built)". When it is not run, second bullet, the end becomes:
> a local Lead runs it. Neither an idea's fix round nor a piece's close waits for it; a release does, since its moment is before publication.

R6, page, step 1, after "as for our critic":
> (the id it issues is journaled like our critic's: `dispatch` before the session, `return` after it, `accept` once the marks stand, each note naming `other-vendor`)

Step 3:
> 3. The verdict. One file a step, the parts one after another, `forge/specs/reviews/<date>-<slug>-other-vendor-review.md`; its first line names the model, the reviewed commit, the sessions spent and the parts not read (`none` when all were).

R7, page, step 2: "no sandbox or approval flag" becomes "the sandbox flag is the adapter's own `read-only`, nothing wider". Added at the end of step 2:
> Before the launch `git status --porcelain --ignored` prints nothing in the folder, and the out folder lies outside it: the adapter refuses an unclean tree only after the session is spent.

When it is not run, first bullet, added:
> After a limit look into the exam home: a `paused.json` whose reset is `unknown` refuses every later session, the exam's too, until the Lead removes it once the window has reset.

R8, K22, the weekly reading up to "are two places.":
> weekly reading: list the window's places: specs of ideas with a goal document that passed our plan critic; pieces of more than four nodes closed in the window, found from the work-list records closed in it (their `goal` and `doc` files) and from its accepts, grouped by the spec or plan they name; release notes files that gained their Published line. Each place needs its own `*-other-vendor-review.md`, its `other-vendor: skipped` line or a `--for lead` record; a record still open at the next reading is a finding, and so is a window of two or more places all skipped; an idea's spec and its piece are two places.

R9, draft, after the title:
> Landed as `.claude/skills/other-vendor/SKILL.md` and calibration row K22; those texts rule. Sections 1 to 7 are the plan as it stood before the decision in section 8.

replacement texts: R1, R2, R3, R4, R5, R6, R7, R8, R9 and the cell 7 text re-read; not re-read: none. R6's journal events were read in `journal.py`, not run.

## Seam and class notes

class completeness: surface = a duty placed at a moment, its road and its detector. Walked: three places by unit, moment, carrier, size, failure, hand-over and exemption; both hosts; every sentence of the first review's replacement text against the page; axis 1, the map's only axis.
- Additions of section 8 found sound: the task text at places 2 and 3, the four changes to it (they match the README), the home on a skill page (the lesson-placement order of Cost of a mechanism).
- Parallel writers: "none is held back" keeps Small merges. Acceptance: at places 2 and 3 the work is accepted already, so the border rule for a code fix round is not touched.
- The commit still owes `tier:` and the `axis 1:` line; `forge/mechanisms.json` asks no row for a skill page (ratchet exit 0 with the page staged).

## Spot-checks

1. Numbers on the page against the README: 8 real, 4 of 8 by the control, 12 of 13 blocking, 3 of 11 false or taste, 3 minutes, 5 to 7 points, under 1 weekly: agree.
2. `git diff f8127365 042f4969 | wc -c`: 58297. The release figure 1,183,066 is the first review's; the file count was re-run and agrees (111).
3. Negative "no other text names the page": grep `other-vendor` over `.claude .codex forge measure factory` gives the page, idea-goal, calibration, COORDINATOR, the draft and the first review; the same grep finds the known ones, so it works.
4. `child_argv` read whole: `"-s", "read-only"`; `session` and `prove` read for the order of the `dirty` check.
5. Exam home listed: no `paused.json` or `refused.json` now.

probe: none -- plan gate, no new behaviour

## Trail

- Read whole: the page, the four diffs, the draft, the first review, the README, `idea-goal` SKILL.md, `run_codex_critic.py`, `AGENTS.md`, `forge/siblings.md`. In part: COORDINATOR.md (Acceptance, Tiers and roles, Critic gate, Parallel writers, Cost of a mechanism, Release, Dispatch form), `codex_arm.py` (parse to feed, prove to main), `journal.py` (by grep), calibration rows 2, 8, K4, K22, `forge/budgets.json`, the phases of two plans of 26.12.2026.
- `words.py show` of W-842YTF, W-846YTF, W-853YTF, W-798CWD: read; the page's citations match except as F4 says.
- `python -B forge/tools/size_ratchet.py`: exit 0, `rules_coordinator: 63176 bytes (ceiling 63187)`. `python -B forge/tools/refs.py check`: exit 0, `refs: green`. Both repeated in a scratch clone with the five files staged: the same.
- One compound command was refused by the `foreign_write` hook (it could not read a path held in a variable) and ran nothing; it was repeated with the clone's path written out. The shared tree's git state was not changed.
- Not done: no Codex run, no exam, no pytest, as the dispatch orders. That Codex-hosted Leads have led work is read from the config and from journal 01a23d20 (handle `/root/codex_adapter`): estimate, not verified.
