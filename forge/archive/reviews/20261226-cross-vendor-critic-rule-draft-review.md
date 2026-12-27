# Plan review: rule draft "a critic of another vendor" (L-681YTF) at 65402514

task t-11128VTL, critic. Reviewed: `forge/specs/20261226-cross-vendor-critic-rule-draft.md` (the draft), against `measure/runs/20261226-cross-vendor-critic/README.md` (the README), W-842YTF, W-846YTF, W-853YTF and `forge/COORDINATOR.md`. Section names are used in place of line numbers where the line may move.

## Verdict

- rule draft: blocker -- four findings block (F1 the control's count and the "one class" claim do not hold at source; F2 "large piece" is narrowed against W-853YTF; F3 two of the three places cannot be carried out as written; F4 the detector passes on a skipped step). The direction (a second vendor adds real points, one on a money path) holds, and fork F1 (a) can stay.
- failure_class: recon
- (1) README marks sampled: fit_with_fixes -- S-C4 `real` holds; S-P6 `false` holds; the control table's "no" for S-P2a does not (F1)
- (2) section 1 against the tables: blocker -- F1; also F5
- (3) rule text followable, places match W-853YTF: blocker -- F2, F3; also F6, F7
- (4) detector reads its own failure: blocker -- F4
- numbers with a carrier: fit_with_fixes -- all are in the README, two are paired or chosen misleadingly (F5, F8)
- one sample never read as a rate: fit -- section 1 last bullet and section 7 say so
- Cost of a mechanism: fit_with_fixes -- every heading is present; detector F4, cost F8
- conflict with Acceptance or Critic gate: fit_with_fixes -- none with their bullets once F7 (c) is in; the conflict is with Parallel writers (F3)
- forks: fit_with_fixes -- F1, F3, F5 are real; F2's recommendation is contradicted (F2 below); F4's is contradicted by the rule's skip clause (F7)
- Q4 class completeness: fit_with_fixes -- see `class completeness`
- Q6 duplication: fit_with_fixes -- F9
- Q10 VARIETY: fit_with_fixes -- a failed session has no road (F7)
- Q12 one road: fit -- a forge rule; no project, language or package mechanism is touched
- otherwise: fit_with_fixes -- cases tried: a large piece with no idea record (excluded, F2); an idea landing node by node (F3); a diff too big for one session (F3); a session that errors (F7); a cloud Lead (F7); a real finding on work already accepted (F7)
- tests (Q5): n/a -- no code, no `test:` table

## Findings

**F1. Blocks. Draft section 1, third and fourth bullets; fork F1; README control table, row S-P2a.** The control found four of the eight, not three, and the class is not the other vendor's alone.
- The control plan review, "The questions asked", second bullet, says: "A versionless `claude-opus` or `claude-opus-latest` would pass as exact; none was seen in the data." That is S-P2a, marked "no" in the README. It was named as a residue, with no fix asked and without the foreign-prefix shape (`other-opus-1`).
- Four remain that only Codex named: S-C4, S-P7, S-P2b, S-C3. S-P7 (a test fake with the wrong default) is a test-fidelity gap, not unplanned input.
- Our own passes also named unplanned input: first pass F5 (a judge row with no fingerprint raises TypeError); control plan 4 (a foreign id beside the right one) and 6; control code F1 (b) (`--model Opus` with an endpoints row).
- So "one class only the other vendor found" is contradicted by the same files. The rule text ("the class it is there for") and section 5 `protects` ("shares the builder's blind spots") rest on it.
- Also not said: the control ran on claude-opus-5-6, the first pass on 5-5; and "its own blocking finding" should be "one of three" (the control repeated F2 and F3, not F1).
- Fix, replacing bullets three and four:
  > - The control named 4 of those 8 (one of them, an id with no version, only as a residue with no fix asked), missed one of our first pass's three blocking findings, and named about nine further points (not reread at source). It ran on claude-opus-5-6, the first pass on claude-opus-5-5. So a second pass of the same vendor also adds.
  > - Four points only the other vendor named: a folder resumed twice (the money path), a doubled key, a display word compared as data, a fake that hides the real branch. Our passes named other cases of unplanned input, so this is no class of the other vendor's own; one sample cannot say whether a third pass of ours would have found the four.
- Fork F1 (a), reason: "(recommended: four real points neither of our two passes named, the reproduced defect among them, at a price counted in minutes)".
- Section 5, `protects`: "a defect that our own critic's passes miss reaching main or a release."
- README: row S-P2a, S-C1 becomes "named as a residue, no fix asked (plan, The questions asked)"; "three of those eight" becomes four; "five of the eight" becomes four.

**F2. Blocks. Draft section 3, the paragraph on "a large piece"; fork F2 (a).** W-853YTF names three things: «большие куски, идеи или релизы». The draft makes the large piece "the work of one `idea` record" and adds that work without such a record is not one, so the first of her three has no case of its own.
- Input: a spec of ten nodes filed as `task` or `build` records -> no review owed. Input: L-30 (`idea`, done: converge transcript usage readers) -> owed as a large piece.
- Measured in `forge/worklist.yaml`: 30 `idea` records, 2 with a `goal` field, 12 done, none of those with one. The kind does not measure size.
- Fix: the unit is a spec or plan cut into more than four nodes, the count at which Critic gate already opens a second topic; an "idea" is one with a goal document. This is near F2 (b), without its converged branch. The Architect decides.

**F3. Blocks. Draft section 3, rule text, the second and third places.**
- (a) "before it lands in main (the whole diff of the idea's nodes on the converged branch)" collides with Parallel writers, Small merges: a card "accepted -> its PR into main, never piled up for days" (W-471HOU). Followed as written, a Lead either piles nodes up or never meets the moment. Fix: review once, after the last node, over the nodes' paths; nothing is held back.
- (b) A release does not fit one session of the measured kind. `git diff --shortstat e6d07598 a111278d -- factory` (1.2.0 to 1.3.0 records): 111 files, 10,915 insertions; 1,183,066 bytes, against 230 inserted lines measured. The adapter ends a session at 1800 s. The text says "the package diff" with no road for that. Fix: parts by area, named in the plan, an unread part named.
- (c) "its goal document or the spec drafted from it" leaves the choice open; `idea-goal` step 6 puts our critic on the spec only, so "beside our plan critic" fits the spec alone.

**F4. Blocks. Draft section 5, detector.** It looks for "a verdict file" per closed `idea` record.
- An idea owes two reviews (spec, piece). Spec reviewed, piece forgotten -> one file exists -> no leak reported.
- A large piece with no idea record is never read.
- No file name is fixed. Two files with `cross-vendor` in their names already stand under `forge/specs/reviews/`, and both are OUR critic's.
- A verdict saved and never reread passes too, though the rereading is the rule's main duty.
- Fix: calibration row K22 (K21 is the last today), under Replacement texts.

**F5. Fix, not blocking. Draft section 1, "12 findings called blocking, 2 by the Lead's reading".** Different sets: 12 counts all Sol findings, shared ones included; the README's 2 is "two of the eleven" Codex-only. Sol plan 7 (test volume) is among the 12 and our first pass also blocked on it (F3). Replacement: "Its severity labels run high: it called 12 of its 13 findings blocking; of the eleven points only it made, the Lead's reading at source would block on two."

**F6. Fix, not blocking. Rule text, "Its task names the class it is there for".** The measured sessions got our critic's dispatch text with no class named (README, How the Codex critic was run). The clause changes the measured setup and, after F1, has no ground; it may also narrow the reading. Replacement: "Its task is our critic's dispatch text."

**F7. Fix, not blocking. Rule text, for a Lead who has only that bullet.**
- (a) `codex_arm.py` alone does not launch a review: it needs the program, the home, a committed tree with `task.md`. The launcher is a run record, and section 4 says the command is owed. The bullet must say so.
- (b) The skip has two legal reasons. A session that errors, or returns no verdict, has none.
- (c) "a real one enters the fix round" has no road when the work is already accepted: that is a `defect_found` line (Acceptance). And the verdict must be said not to count as the critic input calibration check 2 looks for.
- (d) Fork F4 (a) gives the step to the local Lead, yet the skip clause lets every cloud Lead skip ("not signed in on any machine the Lead reaches"). Recommend F4 (b).
- (e) A release has no "plan"; its file is `forge/specs/<date>-<version>-release-notes.md`.

**F8. Fix, not blocking. Fork F1 (b) and section 5 cost.** "1.2 million a review" is the second pass only; the README's first pass took 5.2 and 4.2 million. Write "1.2 to 5.2 million tokens a review, mostly cached". The cost line should add that a large piece or a release takes several sessions (F3), and that they share the exam's home and windows, so they can pause an exam.

**F9. Fix, not blocking. Section 5, axis 1, "no second Codex road is added".** `run_codex_critic.py` is a second caller of the adapter with its own copies of the program and home paths. Say: "axis 1: covered once the command of section 4 is built; until then the measurement's launcher is used as it stands."

## Replacement texts

Rule text (Critic gate, one bullet), replacing section 3's:

> A critic of another vendor (W-853YTF) is owed at three places and no others, each planned as a step with its budget. (1) An idea with a goal document: its spec, once, at the commit our plan critic reads, so both verdicts are fixed in one round. (2) A large piece, a spec or plan cut into more than four nodes, an idea's or not: once, after its last node is accepted and before the piece is closed, on the diff of its nodes' paths since the commit before its first node, with its spec; nodes land one by one as Parallel writers says, none is held back for this step. (3) A release: the package diff since the last published release, before publication. The step stands in that spec or plan, a release's in its release notes file. A diff too large for one session is cut by area; the step names the parts, and a part not read is named. Never a builder dispatch, a single node, a fix round or a re-review. It replaces nothing and is no critic input in the sense of Acceptance: our critic stays owed where Acceptance says. Its task is our critic's dispatch text. Its verdict is saved as `forge/specs/reviews/<date>-<slug>-other-vendor-review.md`, the first line naming the model and the reviewed commit. Its severity is not taken over: the Lead rereads each finding at its source and writes under the verdict one line per finding, `real`, `false` or `taste` with the check; a real one enters the fix round like a finding of our critic, and on work already accepted it is a `defect_found` line and a fix. A step not run leaves, where it stands, the line `other-vendor: skipped -- <reason>`, whatever the reason; for a failed session or a spent window it says what was tried. A Lead whose machine has no such harness leaves a work-list record `--for lead` naming the commit and the spec, not a skip; an idea's fix round does not wait for it. (tool: none yet, the launch by hand is section 4 of `forge/specs/20261226-cross-vendor-critic-rule-draft.md`; discipline; detector: calibration row K22)

Calibration row, the cells after `| K22 |`:

> none yet in forge 2; kept because forge/COORDINATOR.md Critic gate (a critic of another vendor at three places) relies on it | a planned review of another vendor never run, or its findings never reread | weekly reading: list the window's places: specs of ideas with a goal document that passed our plan critic; specs or plans of more than four nodes that were closed; release notes files that gained their Published line. Each place needs its own `*-other-vendor-review.md`, its `other-vendor: skipped` line or an open `--for lead` record; an idea's spec and its piece are two places. Each such verdict carries one mark line per finding; two `false` or `taste` marks are reread at source. The count of `real` findings our critic did not name is written; none over three readings goes to the Architect as a question whether the rule stays (tool: none yet)

Section 5 `detector:` becomes "calibration row K22, landed in the same commit as the rule". Section 3's paragraph on "a large piece" is removed, its meaning now standing in the bullet.

replacement texts: F1, F5, F6, F8, F9, rule text, K22 re-read; not re-read: none

## Seam and class notes

class completeness: surface = a duty placed at a moment and a detector that reads it. Walked: the three places, each with its unit, moment, carrier, size, failure and detector; the control table's eight rows, each searched in both control reviews (only S-P2a differs); axis 1 of `forge/siblings.md`, its only axis.
- Readers: the bullet is additive, no existing bullet changes. Calibration checks 2 and K4 read critic verdicts; F7 (c) keeps check 2 from counting this one.
- base 65402514 is origin/main: no (not an ancestor of the local origin/main; no fetch made).

## Spot-checks

1. S-C4, `real`: holds. At 042f4969 `resume_why` builds `judged` only from the cut folder's own `runs.jsonl` rows with arm `judge`; `judged_now` looks the judge parts up in `ex.prior`, all folders of the base. A folder with carried runs and no judge row gives an empty set, so no refusal, and `reusable` then drops the runs. `resume_why` is identical at HEAD (diff empty). The `defect_found` line stands in the journal. The stored probe was read, not re-run; it lays the second folder by hand, in the shape `reuse` and `record` write.
2. S-P6, `false`: holds. `EXAMS.md` at eaf574d1, Part B step 11, already says "edit `BASE`, `PARTS`, `BARE`, `SHA` on the copy", and plan part 7.2 makes `model` the exact id that ran. The Sol text is true only of a copy left unedited.
3. S-P2a, the behaviour: `family_of` run at 042f4969 gives `opus` for `claude-opus`, `claude-opus-`, `claude-opus-latest`, `other-opus-1`.
4. Rows counted by hand: Codex-only table 11 (8 real, 1 false, 2 taste), agrees; "only our critic" 8 of 12 and 5 of 5, agrees; Sol blocking 8 + 4 of 13, agrees; windows 0, 5, 12 % and 59, 60 %, agree with `price.json`.
5. Negative claim "S-C4, S-P7, S-P2b, S-C3 are in neither control review": both files read whole; the same reading found S-P1, S-P3, S-P4 and S-P2a.

probe: none -- plan gate, no new behaviour

## Trail

- Read: CLAUDE.md; .claude/agents/critic.md; the draft and README whole; plan-sol and code-sol `review.md`, their `price.json`, `run_codex_critic.py`, `probe_second_resume.py.txt`; the two first-pass and two control reviews; COORDINATOR.md Acceptance, Critic gate, Parallel writers, Cost of a mechanism, Release and its lines on ideas; `idea-goal` SKILL.md; calibration.md rows (2, 8, K4 whole, others by their heads); siblings.md; `codex_arm.py` head; `.codex/agents/critic.toml`; plan eaf574d1 parts 5 to 7; seeded.py at 042f4969 (`resume_why`, `resume_runs`, `judged_now`, `reusable`, `family_of`, `served_model`, `step_models`). Of Luna's reviews only the head of the plan one was read.
- `python -B forge/tools/words.py show W-842YTF | W-846YTF | W-853YTF`: the words quoted in the draft match.
- Count over `forge/worklist.yaml`: `idea: 30`; states with goal field: done/no 12, dropped/no 8, open/no 6, in_work/no 2, in_work/yes 1, open/yes 1.
- `git diff --shortstat e6d07598 a111278d -- factory`: `111 files changed, 10915 insertions(+), 1124 deletions(-)`; the same diff `| wc -c`: `1183066`.
- `ls forge/specs/reviews | grep -c cross-vendor`: 2; `other-vendor`: 0, before this file.
- Not done: no Codex run, no exam, no pytest, as the dispatch orders.
