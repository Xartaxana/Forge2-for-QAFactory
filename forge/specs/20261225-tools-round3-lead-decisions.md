# Tools round 3 (cloud track of 25.12.2026): decisions taken without the owner

Session 3b22f396-4f77-5ce5-975d-af3e395e9285, branch `claude/wizardly-knuth-b9s9if`. The session's actual model is
the Architect's, so by COORDINATOR (Tiers and roles) it IS an Architect session doing a Lead's track; its journal
lines are written `--by architect`. Every item below is "decided by the Lead, until the owner's word": reversible,
with its undo. By W-791CWD the list is checked by the Architect, so its work-list record is `--for architect`.
Nothing here was merged or pushed to `main` by this session.

## The round in one table

| item | record | pull request | state |
|---|---|---|---|
| 1 a refused push dirties a tracked journal | L-650BVV | 234 | accepted, CI green (D2, D3) |
| 2 limits learned only by a refusal | L-651BVV | 225 | accepted, CI green |
| 3 `return` after a new `prepare` | L-652BVV | 225 | accepted, CI green |
| 4 the statement lesson | L-653BVV | 226 | accepted, CI green; coded, not verified |
| 5 five things a cloud Lead meets | L-643JEE | 226 | four named already, the fifth added |
| 6 calibration row R1 | L-126 | 226 | accepted |
| 7 the forge suite once a CI run | L-561LOQ | 228 | accepted, CI green (D10) |
| 8 L-647AQF, L-650AQF | the same | none | measured, nothing built: L-650AQF dropped (D16), L-647AQF left to the Architect's ruling (D17) |
| 9 the local base is the tip (peer finding) | L-654BVV | 238 | accepted, CI green (D14) |
| 10 the `(new)` mark (peer finding) | L-655BVV | 230 | accepted |

## Decisions

- **D1. Role.** The session reads its role from its model: Architect. It still ran the track as given (dispatches,
  acceptance, fix rounds): the task was handed to this session and no Lead session could be started from it.
- **D2. Item 1, direction.** A git hook's refusal is written to the refusing session's own journal
  (`logs/journal/<FORGE_SESSION>.jsonl`); the shared file `logs/journal/git-hooks.jsonl` stays tracked and frozen.
  Rejected: untracking the file (a modify/delete conflict in every open branch that touched it), a union merge driver
  (a dirty file still blocks the merge, and GitHub ignores a local driver). Forks of the draft, all by its
  recommendation: F1 the count is own refusals plus the legacy file by window; F2 no session id means no line and one
  stderr line, the refusal stands (reopened if the owner's Windows push tool runs hooks with no `FORGE_SESSION`: the
  cloud half is measured, `set`; the Windows half is not); F3 a missing session file is created; F4
  `measure/tools/calibration.py` is left; F5 the residual (a merge still stops when `main` holds a newer version of
  the session's own journal) is accepted. Undo: revert the one commit; the legacy file was never touched.
- **D3. Item 1, test volume.** The draft's table of eight tests needed 117 test lines for 25 code lines (measured on
  the plan critic's build). `forge/TESTING.md` item 5 holds and no waiver was given: rows were written strongest
  first, top-down to the count. The coordinator's order put the defect row T1 first; the code critic showed an existing
  test already carried it, and its fix replaced T1 with one assertion and added T7 (a git refusal is no sign of life)
  and T8 (the hooks tuple is the folder). Branch after the fix: 38 test lines, 39 code lines. Written: T4, T7, T8 and
  the two existing tests that changed. Not written, over budget: T2, T3, T5, T6; each ran green once on the plan (plan
  review) and once on the code (critic, builder's throwaway rows). Learned about the statement: a designer's test
  table is counted against item 5 when the draft is accepted, not after the dispatch (reject 1 of the card, cause
  spec, came from that). A waiver for a card like this is the owner's to give, not taken here.
- **D4. Item 2.** `journal.py` already names its limit in help, refusal and the requirements print: nothing added.
  `worklist.py` help now names its limits and the flags `add` requires.
- **D5. Item 3.** A `return` on a prepared task is no refusal and its state logic is right; only the hint was wrong.
  The line stays accepted; the hint names both cases. Dropped, with the reason in the accept note: a late return
  after the new round's dispatch marks that round RESULT PENDING (needs a return that names its dispatch: a journal
  schema change).
- **D6. Item 4.** One home for the lesson, COORDINATOR Dispatch form (printed by `dispatch.py form` at the first
  dispatch), quoted by the retry line `dispatch.py new` prints after a `spec` reject. No pointer in `designer.md` or
  `critic.md`, no new gate. The first wording was this session's and the critic replaced it in four places.
- **D7. Items 5 and 6.** As pull request 226 says; `measure/seeded/EXAMS.md` was not touched.
- **D8. Records.** The four records of items 1 to 4 and the three later ones carry `session:<id>` as their source:
  `retro:<session>` was refused while the retro file was not on `main`.
- **D9. Where things travel.** Work pull requests carry code and rule text only; drafts, verdict files, this file, the
  journal and the work list ride the one draft records pull request 223, to land last.
- **D10. Item 7.** Rulings on the draft: Q1 the coverage commands are data in `forge/ci-jobs.json` (`feed` key), no
  edit of `crap_ratchet.py`; Q2 the card owns `forge/TESTING.md` (and would have owned `forge/mechanisms.json`: D12);
  Q3 the Go pair (`go-test`, `go-crap`) is dropped: `go-cover` is 127 s in all, no record. Measured: run A
  51711926961 on `main` 10403a39, `tests` 202 s + `crap` 318 s = 520 s; run B 51718563175 on pull request 228,
  `suite` 386 s; run B2 51719845165 on its fix commit, `suite` 359 s. Saving 134 and 161 runner-seconds a run on
  that pair (8 other `main` and pull request runs of the day: `tests` 150 to 214, `crap` 248 to 343). The cost: `suite` is now the longest job (386 s and 359 s against 329 s and 327 s
  for `go-windows`), so a run's wall clock grows by half a minute to a minute. Taken: land it (the record asked for one
  run; billed minutes fall). Undo: remove the `feed` key from the `crap` row, nothing else.
- **D11. Fix rounds applied by the coordinator.** Card t-11041BVV: the critic's exact patch, applied with
  `git apply`, `dispatch_skipped` journaled, diff equal to the patch. Plan reviews of t-11039BVV and t-11040BVV: the
  text fixes went into the drafts by the coordinator ("fixes applied by Lead"), no repeat critic pass: no fix changed
  the architecture.
- **D12. `forge/mechanisms.json` was held** by another session's open task (t-11038JHC), so cards t-11043BVV and
  t-11044BVV neither own nor edit it. The cells they would have written are below; record L-656BVV (a held path).
- **D13. Two findings of the Architect session on the owner's computer** (a cross-session message, not the owner's
  typing) were taken into the round as a peer's request inside the task's scope: items 9 and 10.
- **D14. Item 9.** The default base of a local run and of the pre-push `ci` step becomes the merge base of
  `origin/main` and the judged head (spec `forge/specs/20261225-local-base-merge-base-spec.md`, premise measured).
  Error direction: never red for a change the branch did not make; the strict judgment stays on CI. The spec was
  the coordinator's (`dispatch_skipped`, one value in two functions) and a plan critic read it: `blocker`, the third
  head (`landing.py --head`) was missed; revision 2 holds its nine replacement texts, and no second plan review was
  run (the critic had built and run its own fix; the code critic read the code against revision 2). Dropped
  knowingly: the "against origin/main" wording of one `dispatch.py` hint, and judging a pushed commit other than HEAD
  on a clean checkout. Seam: pull request 228 and this one both edit the module docstring of `forge/tools/ci.py`;
  whichever lands second merges `main` in. Undo: revert the two commits.
- **D15. Item 10.** No `--tree` flag and no second mark; the refusal's text says what `(new)` means.
- **D16. Item 8, L-650AQF: dropped, with the reason.** Pull requests 211 and 220 reached `main` during the session
  (landing pull request 229, `main` 9c0ac01e), so the item was taken. The "older record of parser gaps" is not a
  second record: a search of the open records for the hook and its forms finds L-650AQF alone (its own title says
  "old gaps"), so the class already stands in one record. Its question was "a real shell parser or the list".
  Neither: the hook is protection against a slip, not against an author who hides a command (its docstring's words);
  every form it reads wrongly stays named there; no slip through one of them is recorded (17 retro files name the
  hook, none a command it let through; no `defect_found` journal line names it); a
  shell parser from the standard library alone is the card that took five rejects of cause spec (t-10994AQF), and
  `tokens` stands at complexity 19 of 20. `forge/hooks/foreign_write.py` was not edited. Undo: set the record open;
  it is reopened by the first recorded slip through a named form.
- **D17. Item 8, L-647AQF: measured, nothing built, the ruling left to the Architect.** Each node left by the store
  revert check was measured on `main`'s history first (`forge/specs/20261225-store-nodes-measurements.md`, scripts
  and outputs): N3 (the twin) 0 lost values in 695 store merges; F1 (the driver) refuses 3 of 291 merges and none
  lost a value; F3 the 32 gone ids are explained (30 left by one reviewed landing, 2 never stood on `main`); the
  hand-mixed ledger 0 of 249; N2 (nine work-list fields) 0 reverts, 4 false reds as specified (`repeats` `[]` against
  an absent key), and its history call reads 27 MB on 121 of the last 200 landings. Recommendation: build none of
  them (COORDINATOR, Cost of a mechanism: a gate follows evidence of a leak, not symmetry); N1, built on the one
  recorded case, stays the net. Not building is a narrowing of what the task asked, so it is not taken here: the
  record stays open, `--for architect`, with the measurements in its note. If the ruling is "build": N2 needs one
  spec edit first (an empty value reads as null for the work-list row), then a plan critic.

## Cells for `forge/mechanisms.json` (L-656BVV)

From card t-11043BVV (pull request 228):

- `ci:tests`, cost: "one matrix job per run" becomes "one row of the `suite` matrix entry per run
  (forge/ci-jobs.json::tests group), run there under coverage by the crap row's `feed`".
- `ci:crap`, cost: "one matrix job per run" becomes "one row of the `suite` matrix entry per run
  (forge/ci-jobs.json::crap group), fed by the tests row's run".
- `forge/ci-jobs.json`: "35 today: 34 built, 1 not_built" becomes "33 today: 33 built, 0 not_built"; "optional
  `group` and `setup` keys" becomes "optional `group`, `setup` and `feed` keys".
- `forge/tools/ci.py`: "319 nonblank lines" becomes "403 nonblank lines" (pull request 228 alone; the merge-base card
  adds to it: count at landing).

From card t-11044BVV (pull request 234):

- `forge/hooks/git/pre-commit`, pays: "every committer pays one scan; a refusal is journaled into the session's own
  journal, or only said on stderr with no session id (read: forge/hooks/_io.py::refuse_git)."; detector: "none -- no
  calibration row judges git-hook refusals or a commit made with hooks off; retro.py counts them as `refuse (git
  hooks)` (searched: forge/calibration.md checks and K rows)."; cost 33 becomes 34 nonblank lines.
- `forge/hooks/_io.py`, origin, append: "; L-650BVV: a refusal line in one file shared by all sessions blocked merges
  of main". Its cost says 365; the file holds 379 (not moved by this card).
- `forge/tools/retro.py`, protects, append: "; a git hook's refusal is counted from the session's own journal, an
  older one from the frozen git-hooks.jsonl by window (L-650BVV)". Its cost says 311; the file holds 667.
- `forge/tools/journal.py`, cost: 781 becomes 831 nonblank lines (pull request 225 adds to it too: count at landing).
- `forge/hooks/session_start.py`, cost: 785 becomes 831. `forge/hooks/git/pre-push`: the row says 326, the file
  holds 339.

## State at the end of the session

Read on 25.12.2026 at the session's close; `main` was at af2a2882.

- Six work pull requests, each ready (not a draft) and green on CI, none merged: 225 (run 51717506398), 226 (run
  51717557377), 228 (runs 51718563175 and 51719845165), 230 (run 51719191641), 234 (runs 51719557535 and
  51720706475), 238 (run 51723238846). Each was `behind` `main` and mergeable when read.
- One landing seam: 228 and 238 both edit the module docstring of `forge/tools/ci.py` (a trial merge by the code
  critic of 238); the second to land merges `main` in. 234 and 238 merge clean.
- The records pull request 223 is a draft and lands last.
- Open after the round: L-657BVV (this list, `--for architect`), L-647AQF (D17, `--for architect`), L-656BVV (the
  cells above, a held path). Closed: L-650BVV to L-655BVV, L-643JEE, L-126, L-561LOQ; dropped: L-650AQF.
- Coded, not verified: the rule text of item 4 (no live run of a designer or critic on a statement of that kind).
- Not run anywhere: the owner's Windows computer (the `FORGE_SESSION` half of item 1's measuring step; `merge-base`
  in pre-push; Python below 3.10 for one test of pull request 228).
- Retro: `logs/retro/3b22f396-4f77-5ce5-975d-af3e395e9285.md`. No worker of this session is still running.
