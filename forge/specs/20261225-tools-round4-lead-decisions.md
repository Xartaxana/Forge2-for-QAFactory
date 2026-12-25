# Tools round 4 (cloud track of 25.12.2026): decisions taken without the owner

Session a9acf148-321b-537c-93d5-aa4640a0714c, branch `claude/inspiring-turing-ahc4wj`. The session's actual model is
the Architect's (`claude-fable-5-2`, read from the host's session data), so by COORDINATOR (Tiers and roles) it IS an
Architect session doing a Lead's track; its journal lines are written `--by architect`. Every item below is "decided
by the Lead, until the owner's word": reversible, with its undo. By W-791CWD the list is read by the Architect.
Nothing here was merged or pushed to `main` by this session.

## State (kept current while the session runs; the next context starts here)

| item | what | where | state |
|---|---|---|---|
| A1 | the hook's rule (c) door names how a merge and a cherry-pick are concluded | t-11045BVJ, branch `w/t-11045BVJ` | accepted (round 2); pull request 244, CI green |
| A2 | the Go toolchain refusal names `GOTOOLCHAIN=<pin>` | t-11046BVJ, branch `w/t-11046BVJ` | accepted; pull request 243, CI green |
| B3 | the critic's standing questions carry (Q1)..(Q12); the plan gate counts a test table | t-11047BVJ, branch `w/t-11047BVJ` | accepted after the critic's blocker and its fix round; pull request 245, CI green |
| 6 | proof run of the statement lesson (pull request 226) | t-11048BVJ designer, t-11049BVJ critic; `measure/runs/20261225-statement-lesson/README.md` | done: each of the two did what the lesson asks, one run each |
| 3 | L-641HJZ | commit 9217be41 on `main` | closed with evidence (D3) |
| C, A3, A4 | test row for the story-flow build's case; the refusal of `list`/`view` with an id names the one-record form; `add -h` explains `--new` and a queue kind | t-11050BVJ, branch `w/t-11050BVJ` | accepted; pull request 253 |
| A8 | `worklist.py set` refuses `--commit`, `--answer`, `--reason` given with no `--state` (they were dropped in silence) | t-11052BVJ, on the same branch `w/t-11050BVJ` | accepted; pull request 253 |
| A5, A6, A7 | three message texts: `journal.py` late close, `dispatch.py` advice on `-k`, the door of an id that stands on another branch (`refs.py`, `words.py`) | t-11051BVJ, branch `w/t-11051BVJ` | accepted; pull request 254 |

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
| `dispatch.py` adds `ci.py --local` to a builder's DoD, read as the coordinator's words | fc15f60e | none | dropped: the retro itself says "rightly" |
