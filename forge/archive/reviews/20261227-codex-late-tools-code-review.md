# Code review: Codex adapter, tools that arrive in two records (t-11168VTL, L-690YTF)

Reviewed: `git diff 830a132d 64e88e52` (builder t-11167VTL) against `forge/specs/20261227-codex-adapter-late-tools-spec.md` version 2.

**Verdict: fit_with_fixes. Blocking findings: 0.** failure_class: none (F1 comes from the spec's wording). The proof itself is right: every doubtful form I tried is refused.

## Verdict per edge

1. `sent_why`: fit -- case 1 gives the old answer on every form tried; case 2 is section 3 as written. The new sentence appears only for the exact two-record form whose calls fail it.
2. call condition: fit -- live files hold one form of our call: `response_item` `function_call` with namespace `mcp__files` (8607 records). A call written another way (no namespace, `custom_tool_call`, `mcp_tool_call`, an unknown name) is exit 17, by this condition or by `tool_records`. The 16 late files hold 150 calls of ours, none before the second record.
3. `kinds_why`: fit -- allowed only when the next record equals `SENT[1:]`; the slice is the bound. Mixed kinds, a doubled kind, a user or assistant role, two such messages and an event in between are all refused. The other rules are untouched. One refusal has no test (F2).
4. `harness.tools_late`: fit -- true by case 2, false by case 1; `document` is reached only after `sent_why` passed. `arm.py` reads `result`, `modelUsage` and `permission_denials`, `seeded.py` never reads the object, `other_vendor.py` copies six named keys. An added key breaks none of them.
5. error direction: fit -- 44 hand-made forms (22 record orders and calls, 11 broken `tools` values in two places): no traceback. Of them only "two full records" passes, as before the change. Among the scenarios only row 9 is a form not seen live that passes, as decided.
6. stand-in: fit -- the record order printed for `late` is that of section 5, usage record included. The records of `ok`, `exit1` and every older scenario equal the base version's.
7. twelve rows: fit_with_fixes -- all present, each trips one proof alone, expected values are the spec's. The spec's "Decided" refusal has no row and its mutant survives (F2).
8. EXAMS.md: fit_with_fixes -- verbatim, nothing else changed; but the sentence sends its reader to a place where the field never stands (F1).
9. volume and time: fit_with_fixes -- time is fine; volume is over the rule when the stand-in counts (F3).
10. differential: fit -- my rerun equals `differential.txt` line for line: 955 files, 16 changed, all two-record; the 14 finished pass all five proofs. It is what section 6 expects.

## Findings

**F1 (does not block; fix before merge). `measure/seeded/EXAMS.md` step 4, and the spec, sections 2 and 3: "whose harness line holds `tools_late` true".** The same step has just called `fingerprint.harness` "the adapter's one line". That is the version line (`codex-cli 0.179.0 | ... | adapter ... | home none`), and it never holds `tools_late`. `arm.py::session` keeps the adapter's document only in `raw.txt`; the run row and `runs.jsonl` do not carry it.
Input: an exam with late sessions; the reader greps the run rows. Wrong output: 0 late sessions in result.md, a silent false zero in the one place that must show the handicap. The builder copied the spec faithfully; the fault is the spec's. Replacement for the EXAMS.md sentence, and for the quoted sentence in section 3:

> For a Codex exam also count, per model and step, the measured rows whose raw.txt (`<copies_root>/forge-roles/<set>/<stamp>/out/<run>/raw.txt`; the run row does not carry the field) holds `"tools_late":true`, and give the counts in result.md: such a session spent its first answer without the file tools.

In section 2, "whose harness line holds `tools_late` true" becomes "whose raw.txt holds `"tools_late":true`". The adapter prints without spaces (`main`, separators `,` and `:`), so the text matches; the same words quoted inside an answer are escaped and do not.

**F2 (does not block; fix before merge). `measure/tools/codex_arm.py::kinds_why`, the comparison `== [(0, SENT[1:])]`, is not held by a test.** Mutant 1 let the message pass before any tools record, and the whole exit table stayed green (49 passed). Input: one full record with the message directly before it. The code rightly gives exit 20; under the mutant it is exit 0. Spec section 4 decides this case in words ("Decided: ... a full one included, is exit 20") and gives it no row, so this too is a gap of the spec.
Row 12 (`late-space`) is the weakest written row: it checks the same equality as row 5 (`late-tool`). Swap it, at no cost in lines:

- `fake_codex.py::late`: delete `last += [("web", ["search"])] * (s == "late-space")` and `"late-space"` from the tuple of the `note` line;
- `fake_codex.py::records`, before the `end-message` line: `rows[3:3] = [message("developer", ["tools.incremental_update"])] * (s == "full-message")`;
- `test_codex_arm.py`, exit table: `(17, "late-space", nothing)` becomes `(20, "full-message", nothing)`;
- the spec's row 12: `| 12 | one full record with a developer message of that kind directly before it | exit 20 |`.

Run in my scratch clone: 128 passed. The row trips `kinds_why` alone.

**F3 (does not block; the Lead decides before merge). Volume, `forge/TESTING.md` item 5.** Added lines: code 31; tests 36 (stand-in 27, test file 9). Without blank lines: 27 against 32. Commit 0842484d stood at 31 against 31; 64e88e52 added 5. Its message says the first dispatch was wrong to count the stand-in. TESTING.md does not say so, and the plan review of this task (F8) and `20261227-collect-phase4-code-review.md` both count the fixture. Two ways out:

- the Lead writes into item 5 that a stand-in program is not a test line; then the count is 9 against 31;
- or rows go, weakest first: `late-space`, then `late-order`, then `late-early`. The last is the only row that kills mutant 2, so I would keep it and take the first way.

**F4 (does not block; fix before merge). `codex_arm.py`: `tools_records` beside `tool_records`.** One letter apart, both take `records`, both return tuples, and they answer different questions: the tools the harness sent, and the calls the model made. `split_proofs.py` and `differential.py` already call the second by name. Rename the new one to `sent_records` (definition and its three uses).

## Builder's not-proven list

- Live Codex: accepted. The spec forbids a live session. The 16 real files stand in for the reading side; that Codex will keep writing this form is not shown, and a new form falls to a refusal.
- "Ran no real records": closed by the acceptor's differential and my rerun.
- Not in their list: the red-before line of row 1 was not attached. I ran the base adapter's `sent_why` on the `late` records in memory: it refuses with today's sentence, so row 1 is red before the change for the right reason.
- Their mutants "order" and "extra namespace" I did not repeat; the call-place one I confirmed in another form (mutant 2).

## Standing questions

- Tests (Q5): fit_with_fixes -- F2, F3; no duplicate row except the near-duplicate `late-space`.
- DUPLICATION AND CONSISTENCY (Q6): none found: grep of `additional_tools` over all .py files gives the adapter, the stand-in and the run record's counting scripts. Both proofs and the field share one helper.
- CODE QUALITY (Q7): fit_with_fixes -- F4. No function over 60 lines, no dead branch.
- Q1 spec fit: fit. Q2 silent points: fit -- a malformed record becomes `None` and equals nothing. Q3 seams: fit -- additive. Q8 hygiene: fit -- LF before and after, no Cyrillic. Q9 ratchet raise: none in the diff.
- Q10 VARIETY: fit -- an unknown form ends in a named exit and the exam reruns it. No file under `factory/` is touched.
- Q11 judgment in code: fit -- code judges the shape and order of records only.
- Q12 one road: fit -- the vendor's rule stays in that vendor's adapter.
- factory node: n/a -- `measure/` and `forge/` only.
- otherwise: fit -- tried a third empty record, a full second record, a message in every wrong position, broken `tools` values; each ends in exit 17 or 20.

Siblings, axis 1: `seeded.py`, `arm.py` and `other_vendor.py` need no branch. No other place judges `additional_tools` records. The one text that needs a change for `tools_late` is EXAMS.md (F1).

class completeness: walked record order, number, content and broken shape; message position, kind, role and count; call form and position; both callers and the later exits. Sibling of F1: the spec's own two sentences, named there. Sibling of F2: the message before the `functions` record of the late form is the same comparison; the new row covers it.

replacement texts: F1, F2, F4 re-read; F2 also run (inputs: the full record with the message before it, and all existing scenarios). not re-read: none.

## Probe

`mutate_once.py --root <scratch clone at 64e88e52>`, test `test_each_failure_has_its_exit_and_never_scores`, control green before each (49 passed):

1. `== [(0, SENT[1:])]` to `!= []`: `outcome: survived` (F2).
2. `calls[0] > sent[1][0]` to `calls[-1] > sent[1][0]`: `outcome: killed`, by `17-late-early`.
3. `if seen != LATE:` to `if seen[:2] != LATE:`: `outcome: killed`, by `17-late-third`.

After the runs the clone was clean and the adapter's sha256 equalled the worktree's (d6c62199...). The builder's worktree was only read.

## Not checked

- CI: `gh pr list --head w/t-11167VTL` prints `[]`, so there is no pull request and no CI run to read. It is owed before merge.
- The builder's `ci.py --local` exit 0 was not rerun.

## Trail

- Read: the spec, the plan review, the run record with `differential.py`; the whole diff; `codex_arm.py` constants and lines 300-640; `fake_codex.py` and `test_codex_arm.py` whole; TESTING.md; EXAMS.md "Running with it"; `arm.py` 455-520; `other_vendor.py` 300-337; G14 of the adapter spec; one run row of the Codex exam.
- `pytest forge/tests/test_codex_arm.py` in the clone: `77 passed in 31.36s`; the three-scenario test 1.08 s, every new table row under 0.3 s.
- `differential.py` rerun: exit 0, `diff` against `differential.txt` empty; tail `files: 955, changed: 16`.
- In-memory trace of 15 scenarios and 44 forms through the five proofs: results as in edges 1 to 5.
- Names-only scan of the 955 files: `mcp__files` Read 6259, Glob 975, Grep 1373; `list_mcp_resources` 23; `calls of ours in late files {'after 2nd': 150}`. `auth.json` was not opened.
- Old against new stand-in records: the only differing word is `functions`, a namespace name at the base and a new scenario now; positive control `late` differs.
- With the F2 patch in the clone: `pytest test_codex_arm.py test_other_vendor.py`: `128 passed in 49.06s`.
- Scratch, left in place: `scratchpad/t-11168VTL-1` (the clone holds the F2 patch uncommitted).

## Fix round check (the Architect, 27.12.2026)

The fix round is commit 50b1f0cc on the reviewed head 64e88e52 (through the merge 95f8c9aa that brought the spec's
version 3). Border 0: a rename, one stand-in line swapped for another, one table entry, one sentence; no new
function, branch, state or write path. fixes checked by Lead: this file, border 0.

- fixed: F1 -- `measure/seeded/EXAMS.md` step 4 holds the sentence the spec's version 3 quotes, verbatim; the spec's
  sections 2 and 3 name raw.txt.
- fixed: F2 -- `late-space` is gone, `full-message` stands before the `end-message` line, the exit table holds
  `(20, "full-message", nothing)`; the builder's rerun of the review's mutant 1 gives `outcome: killed`.
- settled: F3 -- `forge/TESTING.md` item 5 now points to the count of `.claude/agents/builder.md` (test code files
  only): 9 test lines against 31 code lines on the branch.
- fixed: F4 -- `tools_records` is `sent_records`, the definition and its three uses; no other character of the
  adapter changed in the round.

Q1 spec fit: fit, the round is the review's texts. Q2 silent points: none added. Q3 seams: untouched. Q4 error
direction: unchanged, the differential rerun against 50b1f0cc equals `differential.txt` (955 files, 16 changed).
Q5 tests: fit, 128 passed, the surviving mutant is killed. Q6 duplication: none, one row replaced another.
Q7 quality: fit, the near-twin name is gone. Q8 hygiene: no Cyrillic, LF. Q9 ratchet: none raised. Q10 variety:
n/a, no `factory/` file. Q11 judgment in code: none added. Q12 one road: unchanged.
