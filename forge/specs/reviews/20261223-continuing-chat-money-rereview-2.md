# t-10912IMT: re-review of `1c70bed9..31f4c31f`

Verdict: fit_with_fixes

- question heads (`31f4c31f`): fit_with_fixes -- F2, F4
- bug page in two briefs (`fe726426`): fit_with_fixes -- F1, F3

## N1-N4

- N1: fixed. The verdict's three runs of `free status` (exit check, permission, unattended) now read "closed"; the plain words-only case keeps its head.
- N2: fixed (row `chosen`)
- N3: fixed; "whole flow" is gone from `factory/`
- N4: fixed

## Findings

Blocking: none.

Should fix:

**F1. The last stage may rewrite bugs this request did not write.** `assignments.yaml`, `performer/free_final`, step 2: "a bug already written is brought up to it too". On a request to verify a fix or re-check stale bugs, the project's own bug files are also "already written"; `craft/bug.md` says a filed ticket's text is the state before the fix, and changing the ticket waits for permission. By reading, not a live run.
Fix: "a bug this request already wrote is brought up to it too". Same edit in `golden.json`.

**F2. An `allow` on another branch closes the question.** `ask.go::askedAgain` ignores `Branch`. Run: question 1, `src/**` on `main`, words only; question 2, `src/**` on `dev`, `allow`. Question 1 reads "closed: do not ask it again", but the permission stands on `dev` only.
Fix: add `&& l.Branch == q.Branch` to the glob half, and a row.

Small:

- **F3.** `performer/free_execute`, step 1: "the steps are a person's" is narrower than the page, where a step only a program can do "is written as exactly that". Fix: "the steps are a person's, or say which step only a program makes".
- **F4.** Another settled question keeps the old head: exit check answered "put them back please", files put back, exit check passes with no second question. Question 1 still says "show the offered words once more". Fix, not tried: a `Changes` question is closed once the request's last state row is at another stage.

## Answers

1. **Pairs.** Changes question of another stage: stays, right. Later one open: first closed, second open, right. Later one in words only: the second carries the head, right. Later one carried: both closed, right, since a carry happens only when nobody is asked. Same stage, other files: closed, right, since the later question lists everything still left. Other branch: F2.
2. **Is the page there?** Yes: `record.go::craftFiles` copies every page into every request, planned or not; a cut or resumed stage uses the same record. A request with no bugs is not touched ("before you write the first bug"). A project's own template: the page puts it first. Onboarding has its own brief.
3. **The case.** Confirmed: BUG-1 to BUG-5 give no reason. The plan did name `bug` for `write-bug`, so the new line repeats a pointer that was passed over; only a live run shows whether it works.
4. **`golden.json`.** It still checks that the rows render, the path included (three EXECUTE cases, one FINAL). It cannot show the wording is right: row and expected text came from one edit.

## Standing questions

- tests: fit_with_fixes -- F2 has no row. The other new rows each differ from the "once" row by one condition.
- one road, factory node: fit; no project, tool or language named.
- DUPLICATION AND CONSISTENCY: none found: grepped `wordsOnly`, `isOption`, `.Branch`, `pages/bug.md`.
- CODE QUALITY: none found; no CRLF.
- VARIETY: fit, nothing blocks. Judgment moved into code: none.
- Ratchets: the `mechanisms.json` size (57148) matches the file.
- CI: this head is not on origin and has no run; the ratchets are unproven.
- class completeness: heads over stage, glob, branch, open, words, carried, undone; briefs over all rows naming the bug page.

## Trail

- Clone `r/`, probes `p/` in `scratchpad/t-10912IMT-1/`: `TestZZHeads`, `TestZZBan`, `TestZZPairs`, `TestZZUndone`. The last did not move the state row; the head does not read it.
- Control: `rows` whole and `TestStageWordsAndRowLineRedacted` green.
- Mutant 1, `askedAgain` call dropped: `outcome: invalid` (unused variable).
- Mutant 2, `l.Stage == q.Stage` dropped: `outcome: killed`.
- Not run: the whole `free` package, a live request.

## Last look (d0529bb6)

- F1: fixed. F3: fixed.
- F2: fixed; `allow` on `dev` leaves the `main` question asking.
- F4: fixed in `free status`; F5 and F6 are its remainder.
- Same stage started again: the head stays, right.

New, not blocking:

- **F5, should fix.** A checker's question answered in words still tells the last stage "show the offered words once more" (run: `r.brief` for `free_final`). The brief is rendered before its own `stage_start` row is written, so the last row is still `free_check`. Fix, not tried: `brief.go::final` passes `askedText` the rows plus `Row{"kind": "stage_start", "stage": f.id}`; add a row.
- **F6, small.** After the final list, `free_execute` starts again and its old question asks again (run). Fix, not tried: closed once another stage started after the question's `at`.

Probes in `scratchpad/t-10912IMT-1/q/`; `rows` and the head test green.

Verdict on d0529bb6: fit_with_fixes

## Last look 2 (4e5098a4, with 9babbc3c)

All right: F4, F5, two questions waiting, `without` by real `next`; F2, F6, the pairs, a restarted stage by rows.

**F7, should fix: the doubt holds.** Permission answered "yes, allow it please" while the stage runs: nothing opens, `status` says "closed: do not ask it again" (d0529bb6 said "once more"), `next` hands the stage the bare words and the request ends `done`, never asking again. Only the chat that ran `said` is told. Same after `next` from `waiting`.
Fix, not tried: `ask.go::partAnswer` adds for `q.wordsOnly()`: no offered word chosen, nothing opened, ask again if needed. Add a row.

Mutant (`holds` dropped): killed. New `bug.md` line: fit.

Verdict on 4e5098a4: fit_with_fixes

## Last look 3 (fe3b025b)

- F7: fixed. By real `next`, words-only replies (also repeated) bring the new line; `allow` does not.
- Onboarding: true; at the 10-question limit asking again is refused, `--option` on the old question works.
- **F8, small** (run): one place asked twice, words then `allow`: the brief says "changes allowed" and "you may not write there yet". Fix: "...opened nothing. When your work needs that place and no answer allows it, ask...".

Verdict on fe3b025b: fit_with_fixes
