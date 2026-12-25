# Tools round 4 (cloud track of 25.12.2026): decisions taken without the owner

Session a9acf148-321b-537c-93d5-aa4640a0714c, branch `claude/inspiring-turing-ahc4wj`. The session's actual model is
the Architect's (`claude-fable-5-2`, read from the host's session data), so by COORDINATOR (Tiers and roles) it IS an
Architect session doing a Lead's track; its journal lines are written `--by architect`. Every item below is "decided
by the Lead, until the owner's word": reversible, with its undo. By W-791CWD the list is read by the Architect.
Nothing here was merged or pushed to `main` by this session.

## State (kept current while the session runs; the next context starts here)

| item | what | where | state |
|---|---|---|---|
| **the file** | **this decisions file** | | **FINAL as of 25.12.2026 05:50 UTC: decisions D1 to D33, three friction tables; pull requests 243, 244, 245, 253, 254, 260 are to be read for landing, 246 is the draft with the records. CI at 05:47 UTC: 243, 244, 253 green; 260 and 246 twelve of thirteen green, one queued; 245 and 254 running on their last commits (7dd3c88b, 41cb1896); the last word is each pull request's own checks** |
| A1 | the hook's rule (c) door names how a merge and a cherry-pick are concluded | t-11045BVJ, branch `w/t-11045BVJ` | accepted (round 2); pull request 244, CI green |
| A2 | the Go toolchain refusal names `GOTOOLCHAIN=<pin>` | t-11046BVJ, branch `w/t-11046BVJ` | accepted; pull request 243, CI green |
| B3 | the critic's standing questions carry (Q1)..(Q12); the plan gate counts a test table | t-11047BVJ, branch `w/t-11047BVJ` | accepted after the critic's blocker and its fix round; pull request 245, CI green |
| 6 | proof run of the statement lesson (pull request 226) | t-11048BVJ designer, t-11049BVJ critic; `measure/runs/20261225-statement-lesson/README.md` | done: each of the two did what the lesson asks, one run each |
| 3 | L-641HJZ | commit 9217be41 on `main` | closed with evidence (D3) |
| C, A3, A4 | test row for the story-flow build's case; the refusal of `list`/`view` with an id names the one-record form; `add -h` explains `--new` and a queue kind | t-11050BVJ, branch `w/t-11050BVJ` | accepted; pull request 253 |
| A8 | `worklist.py set` refuses `--commit`, `--answer`, `--reason` given with no `--state` (they were dropped in silence) | t-11052BVJ, on the same branch `w/t-11050BVJ` | accepted; pull request 253 |
| A5, A6, A7 | three message texts: `journal.py` late close, `dispatch.py` advice on `-k`, the door of an id that stands on another branch (`refs.py`, `words.py`) | t-11051BVJ, branch `w/t-11051BVJ` | accepted; pull request 254 |
| second part: 1, 2, 3, 7, 9 | five more message texts (`dispatch.py` three, `journal.py`, `calibration.py`) and two spec quotes | t-11053BVJ, on the same branch `w/t-11051BVJ` | accepted in round 2 (D23); pull request 254 |
| second part: 4, 6 | the estimate clause (COORDINATOR, builder.md) and the cloud acceptance line (`forge/CLOUD.md`) | branch `w/r4-rule-texts`; critic t-11054BVJ, verdict `forge/specs/reviews/20261225-r4-rule-texts-review.md` | pull request 260; the critic's blocker and its four replacement texts applied (D24, D25); NOT accepted by this session: its own draft, the landing session accepts |
| live run | the builder role with the new counting line | t-11055BVJ; `measure/runs/20261225-estimate-count/` | accepted: the report says 65 added and 17 removed, the coordinator's own count; two points the line leaves open are named in pull request 260 |
| third part: 1, 2, 4 | three more texts of `dispatch.py` (the local CI run in a builder's DoD, the door of `held:`, a requirements entry on 19 to 21 edges) | t-11056BVJ, on the same branch `w/t-11051BVJ` | accepted, with the builder's snag fixed in the round (t-11059BVJ: the door says "accept or reject", a return frees nothing); pull request 254 |
| third part: 3, 5 | two lines of `.claude/agents/critic.md` (a proposed fix is played on inputs that passed; a role text inside a plan is read as the role meets it) | t-11057BVJ, on the same branch `w/t-11047BVJ` | accepted on the critic's verdict (t-11058BVJ, `fit_with_fixes`, its two replacement texts put in by a fix round; D32); pull request 245 |
| third part: the rest | the logic of held owns on a re-prepare | work-list record L-658BVJ, for the Lead | open, by the Architect session's ask (D28) |

Scratch (not committed): headers and builder reports in the session scratchpad `r4-reports/`, probes in `r4-probes/`
(`fw_merge_probe.py`, `critic_labels_check.py`, `behind_main_probe.sh`). Builders' worktrees: `/home/user/wt-r4/<task>`; pull request 226's
tree for the proof run: `/home/user/wt-r4/pr226`.

## Decisions

- **D1. Scope, changed by a peer message.** The task as given held five items. A message from the Architect session
  that wrote the task (a cross-session message, not the owner's typing) arrived at the start and narrowed it: L-650AQF
  and L-647AQF are NOT built (its decision D-107CWD; round 3's D16 and D17 with their measurements), L-126 is closed
  by pull request 226, the retro frictions are widened to all cloud tracks of 25.12.2026, and a proof run of round
  3's statement lesson is added. Taken as a teammate's request inside the task's scope. Checked: round 3's decisions
  file holds D16 and D17 as the message says. Not checked: D-107CWD itself is on no fetched branch (searched
  `forge/owner-words.yaml` on `origin/main`, `origin/w/arch-1225`, `origin/w/land-1225-8` and round 3's records
  branch: 0 hits; positive control D-105CWD: 1 hit on `origin/main`). Undo: build the two items from the task's text.
- **D2. `forge/hooks/foreign_write.py` is touched in one string, against the letter of that message.** The message
  says the file "stays untouched"; it says so about L-650AQF, the parser. Two retros (26fa1600, fc15f60e) name a
  wrong refusal no record covers: inside a merge with its conflicts resolved the door of rule (c) sends to
  `git commit -m <msg> -- <file>...`, which git refuses there ("cannot do a partial commit during a merge"); the
  safety track aborted its merge and rebuilt it by hand. The cheapest home is the refusal's own text (COORDINATOR,
  Cost of a mechanism). So the door's string names `git merge --continue` and `git cherry-pick --continue`; no rule,
  letter, parser or branch changes. It is its own pull request, so that not landing it undoes it; the pull request's
  text says this.
- **D3. L-641HJZ needs no build.** `measure/tools/arm.py::transcript_calls` already reads every line through
  `forge/hooks/usage_line.py::message_use` on `main` (commit 9217be41 of the local Lead, 25.12.2026 01:11Z, whose
  message names L-641HJZ; `arm.py::use_of` refuses a reader that answers another form). What `arm.py` still reads by
  itself, `passed_over_why`, is the reason it must give for a line `message_use` skips (an unmeasured sum), which
  `band.py` and `budget.py` do not need: a difference by design, not a second reader. `usage_line.py` was not edited.
  The record is closed with that commit as evidence; note for the local Lead: nothing to switch. Later in the
  round `main` brought the launcher track's own close of the same record (commit d530f0ac, pull request 242; the
  record was `in_work` there since 00:53Z, which this branch could not see). The two closes named different
  commits and the store merge stopped on it; this branch's record now names d530f0ac, and the merge went through.
- **D4. Three small cards went to builders at once, each its own branch**, not one batched dispatch: they land as
  three pull requests (A1 must be droppable alone: D2).
- **D5. A1, round 1 rejected with cause spec against my own statement.** The builder's snag showed, and the probe
  measured, that a conflicted cherry-pick meets the same dead end as a merge, and a revert does not (git takes the
  path list there). The statement named the merge alone. Round 2 went to a fresh builder with the door text for both.
- **D6. A2, the critic skipped in writing.** One message string and one expected string of an existing test row;
  each named edge has a deterministic check named in the dispatch; the acceptor is above the builder's tier. Dropped
  knowingly: a shell-neutral wording ("before the command" is POSIX shell syntax): the refusal is met only where the
  installed go differs from the pin.
- **D7. B3, the numbers go at the END of the critic's lines**, not the start: `forge/rule-origins.md` points to rules
  by their first words. Q13 of the old forge (the plan gate itself) gets no label. The map comes from
  `forge/specs/recon/carry/forge-roles.1.md`. Until a plan-gate critic launched with this text answers by the labels
  the change is coded, not verified.
- **D8. The plan-gate line on test volume lives in the critic's file**, not in the designer's (which already holds
  the rule) and not in COORDINATOR (held by pull request 226; a line every session reads): the plan gate is where
  an independent reader meets a designer's test table.
- **D9. The proof run's scenario is made up** (a function that reads `.gitattributes` text): no card asks for it and
  nothing of it is built. The designer got the two `retry:` lines exactly as pull request 226's `dispatch.py` prints
  them after a reject of cause spec; the critic got only the tree's Dispatch form as the form to judge against.
- **D10. B3, no repeat critic pass after the blocker.** The verdict's two findings were against the coordinator's own
  wording; the fix round put in the critic's two replacement texts, which the critic had re-read in place. The
  coordinator checked the fix diff against the verdict by a script (two added lines, both equal to the replacement
  texts, one file) in the accept run. Basis: Critic gate (a repeat pass only when the fixes change the architecture);
  the border rule of Acceptance speaks of code. Undo: one more critic dispatch on commit e03b18fc.
- **D11. The live case of the story-flow build's record (a branch behind `main` is red on `worklist`; the record
  stands on `claude/wonderful-galileo-pt6864`, id EEQ 649, not on `main`) was met in this round** and is kept as evidence for item C: the second builder of
  A1 ran `ci.py --local --head HEAD` on a branch 12 commits behind `main` and got `FAIL worklist` ("history lost an
  entry of the base's": L-651JHC, L-652JHC, L-653CWD, L-651OKF); with `--base` at the merge base 84f85dad the same
  check exited 0. Until pull request 238 lands, the round's branches merge `main` in before a push.

- **D12. Item C is one test function in `forge/tests/test_worklist.py`, not a row in the hook's tests.** Pull request
  238's own rows prove that the hook and `ci.py` hand over the merge base (a probe job reads it). What no row showed
  is the real `worklist` check on a branch behind `main`: so the row joins `ci.branch_base` with `worklist.py check
  --base` on the file's two-branch fixture, with the old base (the tip) as its red control. Measured first on a
  scratch clone of `main` 0a46e6e4 (`r4-probes/behind_main_probe.sh`): `ci.py --local --only worklist --head HEAD`
  exit 0 with the default base, exit 1 with `--base origin/main`. Undo: delete the function.
- **D13. A3 is a line in the refusal, not a new command.** `worklist.py list --all --grep <id>` already prints one
  record with its whole text; three sessions typed `view <id>` and met argparse's bare refusal. The refusal now names
  that form (W-789CWD: a refusal text before anything new). Not built: a positional id on `list` or `view`.
- **D14. A6 and A7 are clauses in texts the tools already print.** A6: the wide-run warning of `dispatch.py new` is
  where the tool itself advises `-k`, so the advice says what a `-k` must match; a new hint on every DoD that holds
  `-k` would print on most dispatches. A7: one clause, held once in `words.py`, ends both doors of an id that does
  not resolve (`refs.DOOR` for a work-list id, `words.NO_RECORD_DOOR` for a word or decision id): merge `main` when
  the record stands there, name it in words with its branch when it stands on another branch. Four pushes of three
  sessions were refused for this, each cured in one of those two ways. Not built: a check of cited ids at
  `worklist.py set --note` (a new check; the push gate catches it).
- **D15. The story-flow build wrote no retro while this round ran** (checked again at 05:00Z: no file of session
  01ef0c08 under `logs/retro/` on its branch, last commit 04:43Z, the session still works). Its frictions are taken
  from its decisions file and its two records; a retro written later is not covered by this round.

- **D16. The spec that quotes the late-close print was edited by the coordinator on the builder's branch** (pull
  request 254, its second commit): `forge/specs/20261125-forge2-light-factory-spec-part5.md` quoted the old text in
  two places; the builder reported it as a reader outside its owns. Reviews, recon and drafts that quote the old
  text are records of their day and stay. Undo: revert that commit.
- **D17. Coded, not verified (COORDINATOR, Acceptance: a role's fix is proved by a live run of the role).** B3: no
  plan-gate critic has yet been launched with the labelled text. Item 6 proved the statement lesson by one run per
  role, the designer with the retry lines inline; a first-round designer was not run. The texts of pull requests
  253 and 254 change no role and are proved by their checks.
- **D18. Left open, with a record: the cells of `forge/mechanisms.json` that round 3 could not edit** (its record,
  id BVV 656, now on `main`). Not this round's: the task gives frictions no record covers, and this round adds no
  mechanism, so no row of that file is owed by it.

- **D19. One more card, from this round's own friction: a dropped flag of `worklist.py set` is refused.** Making
  the two closes of L-641HJZ agree (D3), `set L-641HJZ --commit d530f0ac --note ...` answered `set L-641HJZ`, wrote
  the note and left the old commit; only the next stopped merge showed it. A value dropped in silence is a defect,
  so the call is now refused with its flag named (10 code lines, three rows in an existing test table). It rides
  on pull request 253, the same file. Dropped knowingly: a flag that a named `--state` does not read (no case met).
  Undo: revert commit c4414271.

- **D20. Nine more frictions, by a second message of the Architect session (05:20Z; a peer message, not the owner's
  typing; it cites its decision D-110CWD, which stands in its local stores and on no fetched branch).** Four retros
  no track had read (8c0be677, 428b2ba2, 1bb43bad on `main`; e4563ded on `claude/tender-brown-izhd57`) and one line
  each of a97e646a and 26fa1600. Taken the same way as the table below, in its second part. Two of the nine carry
  the Architect session's rulings (the estimate clause and the cloud acceptance line); they are written as it ruled
  and read by a critic. Where this round measured otherwise than the message says, the table says so (the refusal
  of a missing `given` did name a door; `journal.py` stores the return it warns about).
- **D21. The two rule lines were written by the coordinator itself, in its own worktree** (branch `w/r4-rule-texts`),
  with a written `dispatch_skipped` line: the wording is the ruling. A critic (t-11054BVJ) reads them; the
  coordinator does not accept its own text, the pull request's text carries the verdict.
- **D22. The class "every reader of an outside input" goes into the battery's closing line, not into COORDINATOR.**
  The statement lesson of pull request 226 does not fire for it: it speaks of a language the code does not own
  (shell, a path pattern), and the launcher's five rejects were data inputs (a non-text value, a file not in UTF-8,
  a damaged rates file). The rule that does fire is Dispatch form's "Outside input ... gets an adversarial
  mini-battery", whose rows `dispatch.py new --input` prints; its closing line now says the rows hold for every
  reader of that input in the owns, listed in the first round. COORDINATOR has 125 bytes left under its ceiling.
- **D23. The header entry of the requirements print is 175 characters, not the 218 first stated.** The coordinator's
  statement for t-11053BVJ gave a text over the limit a test holds (every entry under 200 characters); the builder
  returned it as a question with three ways. Taken: one shorter entry of the same meaning; the limit and the test
  stay. Recorded as a reject of cause spec against the statement, the rest done by a fresh builder.
  Undo: revert commit b8928bbb.
- **D24. Only added lines meet an estimate; the Architect session's ruling (head minus cut point) is not taken.**
  The critic found it stands against the owner's word W-571PGG ("removed code never counts toward a card's
  estimate") and against builder.md, which already said so. An owner's word stands above a session's ruling, so the
  clause follows the word (the critic's variant B). The one counting command stands in builder.md; COORDINATOR
  points to it and is 17 bytes shorter than before this round's first wording (63045 of 63187). Measured on the
  retro's commit d89848e7: 65 added, 17 removed (the builder there said 72, the critic 54).
  Undo: the verdict holds variant A's texts; taking it needs a record that replaces the reading of W-571PGG.
- **D25. The cloud acceptance line says "never its own drafts without critic input".** The message said "never its
  own drafts"; to the letter that leaves an Architect's draft pending for good (no tier stands above it), and
  COORDINATOR, Acceptance says "from a tier above or with critic input". The line also says what to do when the
  host's permission check refuses the accept (retro e4563ded): the tasks stay pending and the pull request names
  them. The case "three sessions read this three ways" was dropped from the line: the critic found no carrier for a
  third reading. Undo: one line of `forge/CLOUD.md`.
- **D26. The counting command is spelled without a backslash.** The verdict's command held escaped plus signs; the
  refs check reads a backslash token of a rule file as a path and refused the push. The patterns are written
  `[+]{3}` and `[+]`; both spellings give 65 and 17 on d89848e7. The critic did not read this respelling.
- **D27. The rule texts are not accepted by this session.** They are the coordinator's own draft (D21); the critic's
  verdict was a blocker, its replacement texts were applied byte for byte by a script that reads them from the
  verdict file, and no second critic pass was run: the fixes are the critic's own words, the one change past them is
  D26. The journal holds the accept of the critic's review as a review, and no accept of the texts. builder.md is a
  role text, so a live run of the builder role with the new line was made (t-11055BVJ).
- **D28. Five lines of the story-flow build's retro, by a third message of the Architect session (about 05:40Z; a
  peer message).** The retro (session 01ef0c08) stands on `claude/wonderful-galileo-pt6864`; D15 said it was not
  written yet. Taken the same way, the table's third part. The one thing left is a change of a gate's logic (what
  an open task holds after a new header): it is the one work-list record the message asked for, L-658BVJ, for the
  Lead, feature `dispatch` (the store has no feature `hooks-ci`; that is its topic).
- **D29. The drop of "`dispatch.py` adds `ci.py --local` to a builder's DoD" is reversed.** The first table dropped it
  on one retro's word "rightly"; the second retro counts at least eight builders who reported it as a contradiction
  with the worker rule. The command stays in the DoD (it is the gate before a push); the text beside it now says
  what it is: the checks a push runs, no test set (measured: the `tests` row of `forge/ci-jobs.json` is
  `local: false`, so `ci.py --local` runs the ratchets and checks only).
- **D30. No count of edges is built.** The message offered the Dispatch form or the hint of `dispatch.py new`; a
  count needs a reader of the `--edges` text, which the round may not add, and COORDINATOR has 142 bytes left. The
  lesson stands with its measured numbers in the requirements print the tool shows before the first dispatch. The
  numbers are the retro's two cases, not a tested threshold.
- **D31. The plan-gate line of pull request 245 does not cover role texts** (it counts a test table against the
  volume rule). A new plan-gate line does: a text a plan gives a role word for word is read as that role meets it
  at its stage. The dispatcher's side is unchanged: COORDINATOR, Acceptance already owes a critic for a role text.
- **D32. The two critic lines stand in the critic's wording, and this session accepted them.** The coordinator's
  first wording was read by a critic (t-11058BVJ): fit with two fixes, a replacement text for each. A fresh builder
  put the two texts in; a script checked them byte for byte against the verdict. Unlike the rule texts of pull
  request 260 (D27), the verdict here was not a blocker and nothing was changed past the critic's words, so the
  accept stands on the critic's input (`basis: critic`). Not verified by a live run of a critic with the new lines.
  Undo: revert commits 918d3d67 and 7dd3c88b.
- **D33. One quote of an old text is left as it is**: `forge/specs/20261224-rules-round-statements.md` still shows
  the old words beside the local CI command. It is the statement of a finished round, a record of its day.

## Frictions of the cloud tracks' retros that no record covers

Retros read: round 3 (3b22f396, its records branch), the safety track (fc15f60e, `claude/optimistic-bardeen-ltf6yt`),
the retro-fixes track (26fa1600, `main`). The story-flow build (session 01ef0c08, `claude/wonderful-galileo-pt6864`)
had written no retro when the round started; its decisions file was read instead.

| friction | retro | home | state |
|---|---|---|---|
| rule (c) door is a dead end inside a merge | 26fa1600, fc15f60e | the refusal text | A1 |
| `factory_build.py package` refused: go1.27.5 against the pin, no way past named | fc15f60e | the refusal text | A2 |
| the critic's Q1-Q12 are numbered nowhere | fc15f60e | the role's file | B3 |
| a designer's test table is counted against the volume rule by nobody before the builder | 3b22f396 | the role's file (plan gate) | B3 |
| `worklist.py` has no view of one record | 3b22f396, fc15f60e, this session | the tool | A3 (D13) |
| `worklist.py` help is silent on `--new` and a question's `--priority` | 3b22f396 | the tool's help | A4, with A3 |
| `journal.py` prints "already closed" after a line it did write | 3b22f396, fc15f60e | the tool's text | A5 |
| a DoD with `-k` misses rows the builder adds | 26fa1600 | the hint `dispatch.py new` prints | A6 (D14) |
| a note cites an id not on the branch: caught only at push, and the door names neither cure | 26fa1600, fc15f60e, this session | the two doors' text | A7 (D14) |
| `worklist.py set --commit` with no `--state` says `set` and drops the value | this session | the tool refuses the call | A8 (D19) |
| the journal note's limit of 300 characters is named nowhere before the refusal | 26fa1600 | none | dropped: `journal.py --help` names it since pull request 225, and so does the requirements print of `dispatch.py new` |
| false reds of the hook after `cd` or a variable in the path | 3b22f396 | none | dropped: the refusal already names the door (`git -C <dir>`), and the parser stays as it is (D1) |
| a held path whose holder's pull request is merged but whose task is open | 3b22f396 | none | dropped: the refusal is right by the letter; the cells travel in round 3's record of them (on its records branch, id BVV 656); the holder's session closes its task |
| the cloud PATH prefix is not in the start print | 3b22f396 | none | dropped: `forge/tools/cloud_start.sh` prints the prefix at its run (pull request 211) |
| the designer's 40,000-byte cap read as a ceiling of the spec | fc15f60e | none | dropped: CLAUDE.md already says "one draft of one dispatch"; one misreading, caught at acceptance at no cost |
| `go-staticcheck` runs only on CI, red after the accept | fc15f60e | none | dropped: CI is the judge by design (TESTING item 7); the cost was one character and a `defect_found` line |
| `journal.py` could hint a `reject` before the `accept` of a draft with a blocker verdict | fc15f60e | none | dropped: the tool would have to read verdict files; the rule stands in COORDINATOR and the retroactive line repaired it |
| one builder on three tasks of one topic needs three headers | 26fa1600 | none | dropped: one session, two hand-written lines; a topic header is new logic |
| `dispatch.py` adds `ci.py --local` to a builder's DoD, read as the coordinator's words | fc15f60e | none | first dropped (the retro itself says "rightly"); reversed by D29 on the second retro's count |

### Second part: the nine lines of the Architect session's second message (D20)

| n | friction | retro | home | state |
|---|---|---|---|---|
| 1 | `dispatch.py new` refuses a `given` that stands only on a work branch | 8c0be677, a97e646a | the refusal's text: it said "write the absolute path"; it now says whose path (a file of another branch or worktree: its absolute path there) | t-11053BVJ: accepted, pull request 254 |
| 2 | a class of readers of outside input walked one or two neighbours a round | 8c0be677 | the closing line of the battery `dispatch.py new --input` prints (D22) | t-11053BVJ: accepted, pull request 254 |
| 3 | `retro.py` counts a header given by a file reference as "no header" | 8c0be677, 3b22f396 | the requirements print of `dispatch.py new` (the counter's own label is compared byte for byte with old retro files, so it stays); the entry is 175 characters (D23) | t-11053BVJ: accepted, pull request 254 |
| 4 | `estimate:` does not say what is counted | 428b2ba2 | COORDINATOR, Package changes, one clause, and the counting command in builder.md; NOT as the message ruled: added lines only, by the owner's word (D24) | pull request 260 |
| 5 | a builder copied `<...>` placeholders of a handoff line into a commit text | 428b2ba2 | none | dropped: one case in the retros read (searched all retro files for the angle-bracket and placeholder wording: one hit, this one); it was repaired by the merge commit's text |
| 6 | who writes the accept in a cloud session on the Architect's model | e4563ded | `forge/CLOUD.md`, one line, with the critic's reading "without critic input" (D25) | pull request 260 |
| 7 | `calibration.py` prints "no critic" for an accept whose critic ran under its own task id | 1bb43bad | the line's own text says what to do | t-11053BVJ: accepted, pull request 254 |
| 8 | a critic testing the budget hook on a copy was refused for naming `logs/budget/` in a command | 1bb43bad | none | dropped: the refusal already says "refused for this call only" and names the read door; a test on a copy runs from a script file or the suite's fixture; a tamper guard that prints its own way round is weaker; no parser change (the message's own limit) |
| 9 | `journal.py --event return` after a new `prepare` of the task answers "no dispatch line" | 26fa1600 | the print's text: the line IS stored (measured in the code and its test), the text now says so and names the order | t-11053BVJ: accepted, pull request 254 |

### Third part: five lines of the story-flow build's retro (D28)

| n | friction | retro | home | state |
|---|---|---|---|---|
| 1 | `dispatch.py new` prints `ci.py --local` into a builder's DoD; every builder read it as against the worker rule | 01ef0c08, fc15f60e | the printed text itself says what the command is (D29) | t-11056BVJ: accepted, pull request 254 |
| 2 | a new header of an open task keeps holding its old owns | 01ef0c08 | the door of `held:` says what an open task holds; the logic itself: L-658BVJ | t-11056BVJ, t-11059BVJ: accepted, pull request 254; the rest open for the Lead |
| 3 | a fix a critic's verdict proposed, applied word for word, refused a story that had reached done | 01ef0c08 | the critic's file, the line on replacement texts | t-11057BVJ: accepted, pull request 245 |
| 4 | a dispatch of 19 to 21 edges cut two builders at their cap | 01ef0c08 | the requirements print of `dispatch.py new` (D30) | t-11056BVJ: accepted, pull request 254 |
| 5 | role texts taken from a spec word for word were read by a critic only after three rounds of code | 01ef0c08 | the critic's file, plan gate (D31) | t-11057BVJ: accepted, pull request 245 |
