# The Architect's check of three cloud tracks and of record L-700VTL (27.12.2026)

Session 02d564ff, the Architect's model. The owner's word of 27.12.2026 in chat: do steps 1 to 4 (check pull
requests 317 and 318, hand L-684YTF to a cloud Lead, settle L-700VTL). By her word of 25.12.2026 a Lead's list of
decisions "until the owner's word" is checked by the Architect, and only what it cannot decide goes to her. Nothing
here was merged into `main`: the three merges wait for her word.

Each line below is `confirmed`, `overturned` or `decided`, with what was read or run. A number names its carrier.

## 1. Pull request 317: the model of the parallel-writers protocol (my record L-680YTF)

The cloud session built it under its own record, number 677 with suffix NVY, on branch `claude/focused-cray-mn01j8`.

Read: the decision list `forge/specs/20261226-writers-protocol-decisions.md` (F1 to F45), the four new rows of
`forge/mechanisms.json`, the `tlc` row of `forge/ci-jobs.json`, the diffs of `journal.py`, `worklist.py`,
`words.py` and `forge/hooks/session_start.py`, the head of `measure/runs/20261226-writers-protocol/README.md`, the
verdict lines of the last three reviews.

- confirmed: F1 to F45 as a whole. The three defects the model found are real defects of the live tools and their
  fixes are small: a write waits up to one second for a second no other session holds for its task
  (`journal.py::stamp`), history entries carry the session (`worklist.py::hist`), and git's inner merge of two
  bases writes a mark the final merge refuses (`worklist.py::pick`, the `recursive` key of the driver).
- confirmed: the mechanism rows. Each of the four names what it protects, its origin, cost, payer, detector and
  what stops a skip; the `tlc` job's detector is its own control runs, which must break.
- confirmed: no review by a critic of another vendor (F33). The skill owes it for a piece cut into more than four
  nodes; the list counts four.
- confirmed, with a note: the ties node took four fix rounds, the card's ceiling, and was judged by the same
  session as "the Architect" because it ran on the Architect's model. That is what the rules say for that model;
  the cost is that nobody above read it until now.
- decided: landing. `origin/main` (cf768857) was merged into the branch: the work list by the stores' merge driver,
  two conflicts kept side by side (the rows `product-docs` and `tlc` in `forge/ci-jobs.json` and in the set of
  `forge/tests/test_ratchets.py`). The eleven applied reviews moved to `forge/archive/reviews/`. CI on that head,
  b123cd7d: 14 of 14 (`gh pr checks 317`). The branch was merged with `origin/main` once more after the fix
  round; a pull request that touches the work list turns conflicting on the host each time main's store moves,
  so the last merge of main belongs right before the merge.
- decided: one fix round at landing, task t-11184YTF. Measured on the owner's computer (Windows), merged tree:
  `python -B -m pytest forge/tests/test_writers_model.py` gave 2 failed of 49 in each of two runs; the trace
  `nosession` was "not judged" under the test's four parallel jobs in 3 runs of 3 and "ok" alone in 3 runs of 3
  (`python -B forge/tools/replay.py forge/models/writers/traces/nosession.json`). By COORDINATOR (Acceptance) a
  test that fails only under load is a defect of the test. The fix: `replay.py::replay_all` replays a not-judged
  trace alone once. CI on Linux was green before and after, so the defect was invisible there. Accepted on its
  witness in the task tree, on Windows: `python -B -m pytest forge/tests/test_writers_model.py
  forge/tests/test_worklist.py` gave 341 passed (the journal's accept line of t-11184YTF). No critic: the
  acceptor is above the builder's tier and read the whole diff, three code lines and two test reads. The
  builder's two text findings (a docstring residual that said Windows was not run, a cost cell with the cloud
  session's time only) were fixed in the landing branch.
- decided, a sibling met on the way: `forge/tests/test_worklist.py` cannot run on Windows at all (193 failed of
  283 on `origin/main` itself, UnicodeDecodeError: the rows file is read with the console's encoding). It is the
  narrow test of the tool this pull request changes, so the same round fixes its two reads.
- named residual: the start hook now writes three git config keys for the stores' driver. A clone or worktree
  that has not started a session since the landing lacks two of them and merges two bases the old way until its
  next start; nothing breaks, the old defect stays for that one merge.

## 2. Pull request 318: the counter of destructive commands in the retro (my record L-682YTF)

The cloud session built it under its own record, number 677 with suffix NCK, on branch `claude/exciting-lovelace-8ovdf0`.

Read: the decision list `forge/specs/20261226-retro-destructive-decisions.md` (D1 to D31), the verdict lines of
the fourth code review and of the acceptor's fix check, the changed row B9 of `forge/calibration.md`, the three
lines of the session-retro skill.

- confirmed: D1 to D31. The two judgments the session made as "a task, not another fix round" (D20, D26) name a
  real cause each: the detail line hid a secret by a list of carriers and now hides by rule; the hook's tokenizer
  drops quotes, so a quoted brace cannot be told from a block's, and the rule says where that is decided.
- confirmed: the direction of error (D4, D21). The count errs toward counting, the committed detail line toward
  hiding.
- confirmed: D15, the detector reads a silent miss. Its cost is one search per weekly reading, paid by the
  Architect.
- confirmed: D28, no review by a critic of another vendor: one node, no goal document.
- decided: D10. `DESTRUCTIVE_SINCE = "2026-12-28"` holds for a merge on 27.12.2026 UTC. Whoever merges on or
  after 28.12.2026 UTC sets the next day in `forge/tools/retro.py` and in row B9 first.
- decided: landing. `origin/main` (cf768857) merged into the branch with no conflict; the seven applied reviews
  moved to `forge/archive/reviews/` (D31 left it to whoever merges). On the merged tree, on Windows:
  `python -B -m pytest forge/tests/test_retro_destructive.py forge/tests/test_start_tools.py` gave 119 passed.
  CI on the new head f1627346: 13 of 13, mergeable.

## 3. Pull request 332: signs of a faked check on the tests page (L-684YTF)

Read: the decision list `forge/specs/20261227-faked-check-signs-lead-decisions.md` (D1 to D22) and every line the
pull request adds under `factory/`.

- noted: D1. The session ran on the Architect's model, not on the Lead's, though the start call named the Lead's.
  The start call's own answer said the model was ignored. The session stopped when asked and reported the model
  from its session data. The result counts: the builder and the critic ran on their bound models.
- confirmed: D3 and D4. My measurement handed over was wrong in one place: the tests page already held the first
  sign under the words "known-failure mark", which a search for "expected-to-fail" could not find. Three signs
  were missing, not four.
- confirmed: D5 to D11, D15. One home, `factory/craft/test-code.md`; one pointer sentence on the impact page, which
  the critic showed is needed; a hit is a finding and never a question to the person.
- confirmed: D12. The spec written without a designer got a blocker of cause `spec`; the session's own reading
  (the independent draft would have cost less) stands as the lesson.
- decided: D17. The rule of `factory/RULES.md` (factory text added to a role's start load removes at least as
  much) is not met: the tests page grows from 4103 to 4690 words by the session's count. The growth is let
  through, until the owner's word: the threshold the rule measures against, `stage_start_load` of
  `forge/budgets.json`, is not set, and cutting 587 words of other craft to make room would be a narrowing of
  craft nobody measured. Undo: revert the pull request, or cut the page when the threshold is set.
- decided: D20, D22. The page text is accepted as text. The check the factory rules ask of a craft-page line, a
  task with a known outcome, is not done and the merge does not close the record; it rides on the next measuring
  run of the factory, with one planted case per sign, and is not a run of its own. That run is the owner's word.

## 4. Record L-700VTL

Answer: a rule, no code. The start call is the host's tool, so no check of the repository stands at it.

- The rule, `forge/CLOUD.md`, section "Before the start": before a cloud start or a card the starter takes every
  record of the brief in the main checkout with a note `cloud: <name>`, gets the take onto `origin/main` by a
  landing pull request, and only then starts; the brief names the records. The cloud session, at its first
  command, reads each record and takes it over only when it is held under its own name; a record taken back
  meanwhile is not worked on. Taking such a record back, and a card nobody started at a session's end, have
  their own lines (the same section; `.claude/skills/session-handoff/SKILL.md`, section 5).
- Protects: one piece of work done twice by a cloud and a local session. Origin: 27.12.2026, records L-689YTF and
  L-691YTF, about [private] tokens of the cloud Lead and [private] of its plan critic by its retro. Cost: one `set` per
  record and one landing per cloud start, paid by the starter; one `show` and one `set` per record, paid by the
  cloud session. Detector: the cloud session's check at its first command; none for a brief that names no
  session. Skip: discipline at the start call; the pointer stands in COORDINATOR (Tiers and roles).
- The sentence on a cloud session's model moved to that section from `forge/COORDINATOR.md`: the two coordinator
  rule files stood 13 bytes under their ceiling (`python -B forge/tools/size_ratchet.py`, row rules_coordinator:
  63174 of 63187 before, 63111 after).
- My first text was wrong and the critic stopped it: verdict `forge/archive/reviews/t-11185YTF-cloud-start-take.md`,
  blocker, cause spec. I had the starter take the records without landing the take, and free them before the
  landing of the cloud branch. The critic ran the stores' merge on the real versions: an unlanded take is
  invisible to the cloud session, and the freeing still stops the merge when the record's state differs from the
  merge base. Its replacement texts R0 to R6 were taken as worded; three places were reworded because `main` takes
  no direct push, and its re-review (fit_with_fixes, F8) gave the final wording of step 2, taken as worded.
- Pull request 332 met the case before the rule existed: its record L-684YTF was changed on both sides. Settled by
  hand in a scratch clone of the branch: the record was taken over from the ended cloud session and set to main's
  state, then `origin/main` merged in clean.
