# Draft of a rule: a critic of another vendor (L-681YTF)

A plan for the Architect, not a landed rule: a rule text is a mechanism and is not landed by the session that drafted it.
Asked by the owner's words W-842YTF and W-846YTF; shaped by her condition W-853YTF and by one measurement,
`measure/runs/20261226-cross-vendor-critic/README.md` (called "the measurement" below; every number here is from it).

## 1. What the measurement gives the rule

- One accepted plan and one accepted diff of one change (the exam's model families), each reviewed three times on the
  same given: our critic (the stored verdict), the critic role through Codex on gpt-6.2-sol with file tools only, and a
  blind second pass of our own critic as the control.
- Against our first pass the Codex critic made 11 findings of its own: 8 real, 1 false, 2 taste. One of the 8 is a
  defect on a money path that stands in main (a second `--resume` after the judge's version changed launches every
  carried run again), reproduced by a run; record L-687VTL.
- The control found 3 of those 8, missed our first pass's own blocking finding, and named about nine further points
  (not reread at source). So a second pass of the same vendor also adds; it is not what found the other 5.
- The 5 only the other vendor found are one class: input or state nobody planned for (an id of an odd shape, a doubled
  key, a folder resumed twice, a display word compared as data, a fake that hides the real branch).
- The other vendor did not replace ours: it missed the most serious finding of our plan review and all five of our code
  review (two of them need test runs its road does not have).
- Its severity labels run high: 12 findings called blocking, 2 by the Lead's reading at source.
- The cheapest model (gpt-6-luna) found one real point per review: not enough for a gate.
- Price of one review on Sol: about 3 minutes, 5 to 7 points of one five-hour Codex window, under 1 point of the weekly
  window, for a 36,000-byte plan or a 230-line diff. One sample of each kind: a direction, not a rate.

## 2. The owner's condition

W-853YTF: «критик другого производителя должен планироваться не на каждого билдера, а на большие куски, идеи или релизы.»
So the unit is never a builder dispatch, a node or a diff of a node. It is planned: it stands in the plan of the idea or
of the release as a step of its own, with its budget.

## 3. The rule text proposed (forge/COORDINATOR.md, Critic gate; one bullet)

> A critic of another vendor (W-853YTF) is planned, as a step with its budget in the plan, for three things and no
> others: an idea (its goal document or the spec drafted from it, once, beside our plan critic and before the fix
> round, so both verdicts are fixed in one round); a large piece of work before it lands in main (the whole diff of the
> idea's nodes on the converged branch, with its spec, once); a release (the package diff since the last release,
> before publication). Never a builder dispatch, a node, a fix round or a re-review. It runs beside our critic and
> replaces nothing: our critic stays owed where Acceptance says. Its task names the class it is there for: input and
> state nobody planned for. Its verdict is input, never a gate: the Lead rereads each of its findings at the source and
> marks it real, false or taste (the mark and the check in one line under the verdict), and a real one enters the fix
> round like a finding of our critic. The step is skipped only by a written line `cross-vendor: skipped -- <reason>` in
> the plan (the other vendor's window is spent or its harness is not signed in on any machine the Lead reaches).
> (tool: `measure/tools/codex_arm.py`, one session a call; discipline; detector: section 5)

"A large piece" needs one meaning. Proposed: the work of one `idea` record of the work list (COORDINATOR, Delegation
and roles: a large idea keeps its goal document and one record of kind `idea`); work with no such record is not a large
piece. Fork F2 below.

## 4. How one use goes (today's road, measured)

1. The Lead exports the reviewed commit into a scratch folder, adds `task.md` (our critic's dispatch text; the diff and
   the outputs of the commands of the given attached as files, since the session has Read, Glob and Grep only) and
   commits the folder locally. By hand it took about ten minutes; `run_codex_critic.py` of the measurement is the launch.
2. One session through `measure/tools/codex_arm.py` on the model the Codex host binds to the critic
   (`.codex/agents/critic.toml`), in the exam home: no sandbox or approval flag, AGENTS.md kept out, the home checked
   before and after. One session at a time (W-798CWD).
3. The verdict is saved beside our critic's under `forge/specs/reviews/`; the Lead's marks go under it.

Not built, and owed before the rule can be followed without hand work: one command that builds the tree and the task
text from a commit, a spec path and a dispatch text (a tool card of its own, with the adapter's version pin kept).

## 5. Cost of a mechanism

- protects: a defect of the unplanned-input class reaching main or a release unseen by a critic that shares the
  builder's blind spots.
- the run where its absence hurt: t-11115JHC, accepted 26.12.2026 after two reviews of ours with the resume defect in
  it (`defect_found` line of 26.12.2026, record L-687VTL). No release has been hurt: for a release, `none -- prediction`.
- cost per use and who pays: the owner's Codex subscription, 5 to 7 points of a five-hour window and under 1 point of
  the weekly one per review of the measured size (a large piece is larger: estimate, not verified; the weekly window
  stood at 60 % on 26.12.2026); the Lead, the tree and task (about ten minutes by hand) and the reading of every finding
  at its source (3 of 11 were false or taste); wall time about 3 minutes; only on the owner's computer, where Codex is
  signed in.
- detector: the weekly calibration reads the window's closed `idea` records and published releases for a verdict file
  of the other vendor under `forge/specs/reviews/` or the written skip line; one with neither is the leak. A new
  calibration row, to be written with the rule (it reads this mechanism's own failure).
- skip: nothing on the execution path stops a skip; on discipline, with the detector above. A code gate only on
  evidence of a leak.
- axes of `forge/siblings.md`: axis 1 (one road for one action): covered: the launch is the exam's adapter, no second
  Codex road is added; the Codex host's own critic profile (`.codex/agents/critic.toml`) is the binding the model is
  read from.

## 6. Forks for the Architect

- F1. What the control shows: (a) the rule as written, the other vendor at three planned places (recommended: the class
  it alone found, the reproduced defect among it, at a price counted in minutes); (b) (a) plus a planned second pass of
  our own critic at the same three places (the control found 3 real points of 8 and claimed nine more; its price is
  our own tokens, 1.2 million a review); (c) no rule, the measurement kept as a record.
- F2. "A large piece": (a) the work of one `idea` record (recommended: a unit the work list already holds); (b) any
  batch of four or more nodes on one converged branch; (c) the Lead's judgment, named in the plan.
- F3. The tools of the other critic: (a) file tools only, as measured (recommended until measured otherwise); (b) a
  shell, which on this computer means the owner's own Codex home with her sandbox setting: her word, and a new
  measurement of what the shell adds (our critic's mutants were what the Codex session could not do).
- F4. Cloud Leads: Codex is signed in on the owner's computer only. (a) The step belongs to the local Lead that lands
  the piece (recommended); (b) a cloud Lead leaves a work-list record `--for lead` naming the commit and the spec.
- F5. The model: (a) the Codex host's critic binding, Sol (measured); (b) a cheaper one first: Luna's two reviews gave
  one real point each, so (b) is not recommended.

## 7. What this draft does not claim

One plan and one diff of one change: no rate, no claim about releases or about a piece larger than 230 lines. The nine
points only our second pass named were not reread. The Codex session's served model is the requested one, not reported
(W-797CWD). Effort was `medium`, the one level the adapter has proved.
