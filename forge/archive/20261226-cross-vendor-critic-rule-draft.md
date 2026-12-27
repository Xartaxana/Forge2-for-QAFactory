# Draft of a rule: a critic of another vendor (L-681YTF)

Landed as `.claude/skills/other-vendor/SKILL.md` and calibration row K22; those texts rule. Sections 1 to 7 are the plan
as it stood before the decision in section 8.

A plan for the Architect, not a landed rule: a rule text is a mechanism and is not landed by the session that drafted it.
Asked by the owner's words W-842YTF and W-846YTF; shaped by her condition W-853YTF and by one measurement,
`measure/runs/20261226-cross-vendor-critic/README.md` (called "the measurement" below; every number here is from it).

Version 2. Version 1 (commit 65402514) got the verdict `blocker`, failure class recon, 4 blocking findings of 9, from the
plan critic t-11128VTL: `forge/specs/reviews/20261226-cross-vendor-critic-rule-draft-review.md`. All nine are applied
here by the Lead, the rule bullet and the calibration row in the critic's own replacement words. No critic has read
version 2; the final word is the Architect's.

## 1. What the measurement gives the rule

- One accepted plan and one accepted diff of one change (the exam's model families), each reviewed three times on the
  same given: our critic (the stored verdict), the critic role through Codex on gpt-6.2-sol with file tools only, and a
  blind second pass of our own critic as the control.
- Against our first pass the Codex critic made 11 findings of its own: 8 real, 1 false, 2 taste. One of the 8 is a
  defect on a money path that stands in main (a second `--resume` after the judge's version changed launches every
  carried run again), reproduced by a run; record L-687VTL.
- The control named 4 of those 8 (one of them, an id with no version, only as a residue with no fix asked), missed one
  of our first pass's three blocking findings, and named about nine further points (not reread at source). It ran on
  claude-opus-5-6, the first pass on claude-opus-5-5. So a second pass of the same vendor also adds.
- Four points only the other vendor named: a folder resumed twice (the money path), a doubled key, a display word
  compared as data, a fake that hides the real branch. Our passes named other cases of unplanned input, so this is no
  class of the other vendor's own; one sample cannot say whether a third pass of ours would have found the four.
- The other vendor did not replace ours: it missed the most serious finding of our plan review and all five of our code
  review (two of them need test runs its road does not have).
- Its severity labels run high: it called 12 of its 13 findings blocking; of the eleven points only it made, the Lead's
  reading at source would block on two.
- The cheapest model (gpt-6-luna) found one real point per review: not enough for a gate.
- Price of one review on Sol: about 3 minutes, 5 to 7 points of one five-hour Codex window, under 1 point of the weekly
  window, for a 36,000-byte plan or a 230-line diff. One sample of each kind: a direction, not a rate.

## 2. The owner's condition

W-853YTF: «критик другого производителя должен планироваться не на каждого билдера, а на большие куски, идеи или релизы.»
So the unit is never a builder dispatch, a node or a diff of a node. It is planned: it stands as a step of its own,
with its budget, where the large piece, the idea or the release is planned. Her three things are three places of the
rule, each with a case of its own.

## 3. The rule text proposed (forge/COORDINATOR.md, Critic gate; one bullet)

> A critic of another vendor (W-853YTF) is owed at three places and no others, each planned as a step with its budget.
> (1) An idea with a goal document: its spec, once, at the commit our plan critic reads, so both verdicts are fixed in
> one round. (2) A large piece, a spec or plan cut into more than four nodes, an idea's or not: once, after its last
> node is accepted and before the piece is closed, on the diff of its nodes' paths since the commit before its first
> node, with its spec; nodes land one by one as Parallel writers says, none is held back for this step. (3) A release:
> the package diff since the last published release, before publication. The step stands in that spec or plan, a
> release's in its release notes file. A diff too large for one session is cut by area; the step names the parts, and a
> part not read is named. Never a builder dispatch, a single node, a fix round or a re-review. It replaces nothing and
> is no critic input in the sense of Acceptance: our critic stays owed where Acceptance says. Its task is our critic's
> dispatch text. Its verdict is saved as `forge/specs/reviews/<date>-<slug>-other-vendor-review.md`, the first line
> naming the model and the reviewed commit. Its severity is not taken over: the Lead rereads each finding at its source
> and writes under the verdict one line per finding, `real`, `false` or `taste` with the check; a real one enters the
> fix round like a finding of our critic, and on work already accepted it is a `defect_found` line and a fix. A step
> not run leaves, where it stands, the line `other-vendor: skipped -- <reason>`, whatever the reason; for a failed
> session or a spent window it says what was tried. A Lead whose machine has no such harness leaves a work-list record
> `--for lead` naming the commit and the spec, not a skip; an idea's fix round does not wait for it. (tool: none yet,
> the launch by hand is section 4 of `forge/specs/20261226-cross-vendor-critic-rule-draft.md`; discipline; detector:
> calibration row K22)

Where the numbers in it come from: "more than four nodes" is the count at which Critic gate already opens a second
topic for our code critic ("up to 4 nodes; a fifth node opens a new topic"). The kind `idea` of the work list does not
measure size: of its 30 records 2 carry a goal field (count by the plan critic over `forge/worklist.yaml`), so an idea
is taken as one with a goal document. A release's file is `forge/specs/<date>-<version>-release-notes.md`.

The calibration row that lands in the same commit as the bullet (`forge/calibration.md`, after K21), the cells after
`| K22 |`:

> none yet in forge 2; kept because forge/COORDINATOR.md Critic gate (a critic of another vendor at three places) relies
> on it | a planned review of another vendor never run, or its findings never reread | weekly reading: list the window's
> places: specs of ideas with a goal document that passed our plan critic; specs or plans of more than four nodes that
> were closed; release notes files that gained their Published line. Each place needs its own
> `*-other-vendor-review.md`, its `other-vendor: skipped` line or an open `--for lead` record; an idea's spec and its
> piece are two places. Each such verdict carries one mark line per finding; two `false` or `taste` marks are reread at
> source. The count of `real` findings our critic did not name is written; none over three readings goes to the
> Architect as a question whether the rule stays (tool: none yet)

## 4. How one use goes (today's road, measured)

1. The Lead exports the reviewed commit into a scratch folder, adds `task.md` (our critic's dispatch text, as measured,
   with no class named; the diff and the outputs of the commands of the given attached as files, since the session has
   Read, Glob and Grep only) and commits the folder locally. By hand it took about ten minutes.
2. One session through `measure/tools/codex_arm.py` on the model the Codex host binds to the critic
   (`.codex/agents/critic.toml`), in the exam home: no sandbox or approval flag, AGENTS.md kept out, the home checked
   before and after. One session at a time (W-798CWD). The adapter alone does not launch a review: it needs the program,
   the home and the committed tree with `task.md`; the launch that puts them together is the measurement's
   `run_codex_critic.py`, a run record and not a tool.
3. A diff too large for one session (the adapter ends a session at 1800 s) is cut by area, one session a part. The
   measured diff was 230 inserted lines; the package diff of release 1.2.0 to 1.3.0 is 111 files, 10,915 insertions,
   1,183,066 bytes (`git diff --shortstat e6d07598 a111278d -- factory`, run by the plan critic), so a release is
   several sessions.
4. The verdict is saved under `forge/specs/reviews/` by the name the bullet fixes; the Lead's marks go under it.

Not built, and owed before the rule can be followed without hand work: one command that builds the tree and the task
text from a commit, a spec path and a dispatch text (a tool card of its own, with the adapter's version pin kept).

## 5. Cost of a mechanism

- protects: a defect that our own critic's passes miss reaching main or a release.
- the run where its absence hurt: t-11115JHC, accepted 26.12.2026 after two reviews of ours with the resume defect in
  it (`defect_found` line of 26.12.2026, record L-687VTL). No release has been hurt: for a release, `none -- prediction`.
- cost per use and who pays: the owner's Codex subscription, 5 to 7 points of a five-hour window and under 1 point of
  the weekly one per session of the measured size (the weekly window stood at 60 % on 26.12.2026); a large piece or a
  release takes several sessions (how many: estimate, not verified), and they share the exam's home and windows, so
  they can pause an exam; the Lead, the tree and task (about ten minutes by hand a session) and the reading of every
  finding at its source (3 of 11 were false or taste); wall time about 3 minutes a session; only on the owner's
  computer, where Codex is signed in.
- detector: calibration row K22, landed in the same commit as the rule (its text is in section 3).
- skip: nothing on the execution path stops a skip; on discipline, with the detector above. A code gate only on
  evidence of a leak.
- axes of `forge/siblings.md`: axis 1 (one road for one action): covered once the command of section 4 is built; until
  then the measurement's launcher is used as it stands (it is a second caller of the adapter with its own copies of the
  program and home paths).

## 6. Forks for the Architect

- F1. What the control shows: (a) the rule as written, the other vendor at three planned places (recommended: four real
  points neither of our two passes named, the reproduced defect among them, at a price counted in minutes); (b) (a)
  plus a planned second pass of our own critic at the same three places (the control named 4 real points of 8 and
  claimed nine more; its price is our own tokens, 1.2 to 5.2 million tokens a review, mostly cached); (c) no rule, the
  measurement kept as a record.
- F2. "A large piece": (a) a spec or plan cut into more than four nodes, an idea's or not (recommended, the plan
  critic's fix: the count Critic gate already uses, and a large piece with no `idea` record is covered); (b) the work
  of one `idea` record (version 1's choice; contradicted: the kind does not measure size, and it leaves the first of
  the owner's three things with no case of its own); (c) the Lead's judgment, named in the plan.
- F3. The tools of the other critic: (a) file tools only, as measured (recommended until measured otherwise); (b) a
  shell, which on this computer means the owner's own Codex home with her sandbox setting: her word, and a new
  measurement of what the shell adds (our critic's mutants were what the Codex session could not do).
- F4. Cloud Leads: Codex is signed in on the owner's computer only. (a) The step belongs to the local Lead that lands
  the piece (version 1's choice; contradicted: a skip reason "no harness here" would let every cloud Lead skip);
  (b) a Lead with no such harness leaves a work-list record `--for lead` naming the commit and the spec, and a local
  Lead runs it (recommended; it is what the bullet says).
- F5. The model: (a) the Codex host's critic binding, Sol (measured); (b) a cheaper one first: Luna's two reviews gave
  one real point each, so (b) is not recommended.

## 7. What this draft does not claim

One plan and one diff of one change: no rate, no claim about releases or about a piece larger than 230 lines. The nine
points only our second pass named were not reread. The Codex session's served model is the requested one, not reported
(W-797CWD). Effort was `medium`, the one level the adapter has proved. Whether the other vendor's four points are a
matter of vendor or of one more pass is not decided by this sample.

## 8. The Architect's decision (26.12.2026, session 02d564ff, claude-fable-5-2)

The forks:

- F1: (a). (b) is not taken: the nine points of our second pass were not reread at source, its price is our own
  tokens, and the owner did not ask for it; K22's count of `real` findings is what can reopen it.
- F2: (a), more than four nodes.
- F3: (a), file tools only. (b) stays the owner's word and is not asked now.
- F4: (b), a work-list record `--for lead`, never a skip line.
- F5: (a), the model the Codex host binds to the critic. W-798CWD (one at a time, the cheaper first) was followed in
  the measurement: Luna first, one real point a review. The model between Luna and Sol was not measured.

Changed against section 3, the Architect's own:

- Home. `rules_coordinator` stood at 63,074 of 63,187 bytes (`python -B forge/tools/size_ratchet.py`), 113 bytes of
  room for a bullet of about 2,200; a raise of the ceiling is the owner's. And only the trigger is needed by every
  session. So the rule stands in the skill page `.claude/skills/other-vendor/SKILL.md`, met at the moment, and
  `forge/COORDINATOR.md` Critic gate holds one pointer line; `.claude/skills/idea-goal/SKILL.md` steps 6 and 7 name
  the step. The pointer to this draft's section 4 is gone: the page holds the road itself.
- The task text. "Our critic's dispatch text" exists at place 1 only. At places 2 and 3 (several code critics by
  topic; no release critic) the task is a critic dispatch over that diff and its spec, printed by `dispatch.py`.
- Budget. Counted in sessions; a cut diff reads money, schema and core paths first; more than six sessions for one
  step need the owner's word (six sessions are at most 42 points of one five-hour window by the measured 5 to 7;
  W-798CWD: her Codex limits are small). Decided by the Architect, until the owner's word.
- A spec reviewed, a piece closed or a release published before the page landed owes nothing; a piece still open owes
  its own step.
- The command of section 4 is built under L-681YTF by the Lead; until then the measurement's launcher is the road.

Cost of a mechanism: section 5 stands, with `detector:` K22 (its text is the row in `forge/calibration.md`) and the cost
line's ceiling of six sessions a step.

After the critic of the landed text (t-11131YTF, `blocker`, 2 blocking of 9,
`forge/specs/reviews/20261226-other-vendor-rule-landing-review.md`), its replacement texts R1 to R9 applied by the
Architect as written:

- The other vendor is counted from the critic that gave our verdict: work a Codex-hosted critic reviewed goes to a
  Claude Code critic, never to Codex again.
- An idea with a spec per phase owes the step at each spec (the critic's question; the Architect's call: where our
  plan critic reads a spec, the other vendor reads it too, one session each).
- Over six sessions: the six run, the parts left unread are named, and for a release they are named to the owner when
  her word to publish is asked.
- A piece's close and an idea's fix round do not wait for a `--for lead` record; a release does.
- K22 finds a `--for lead` record still open at the next reading, and a window of two or more places all skipped.
- The sandbox phrase was false in code (`codex_arm.py::child_argv` passes `-s read-only`): corrected on the page and in
  the measurement's README.
