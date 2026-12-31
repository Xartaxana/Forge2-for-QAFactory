# Verdict: the hooks' signature (L-758EIN) and the long-call hint (L-759EIN), t-11790THK

Reviewed: 64a2a4d45 in /home/user/wt-ff/hooks, `git diff origin/main...64a2a4d45` (t-11788THK a17ff3794, t-11789THK a9ae1ccf5).

L-758EIN, the journal hooks sign `hook`: fit_with_fixes -- the diff does what the spec asks and misleads no reader; the same defect stands in two places outside its owns (F3, F4)
L-759EIN, the long-call hint: fit_with_fixes -- the condition is exact at every edge; the text speaks as if the call could still be changed (F1), and K29 cannot read the hint's own failure (F2)

Blocking: 0. F1, F2 and F3 are fixed before the merge; F4 is fixed in this round or leaves it as a node with an id (the Lead decides).

## Findings

**F1. The hint arrives after the hold and is worded as an order about the call that has just ended. forge/hooks/budget.py, LONG_SAID. Fix before merge, not a blocker.** The context of a PreToolUse hook reaches the model together with the call's result: in my own run the hook's lines came after the results of the calls they belonged to. The neighbour WAIT_SAID therefore says "Next time". LONG_SAID says "until it ends. Send it with run_in_background and end the turn". Failure: a foreground push or `ci.py` with timeout 600000 ends after 5 minutes, the session then reads "Send it with run_in_background" and runs the same command again. 172 of the 494 calls counted ended in under 60 s and would be told too. The spec's own words lack "next time", so the cause is the spec, not the builder. Replacement (188 characters; the limit is 200):

```python
LONG_SAID = ("long foreground call: the owner cannot talk to you until it ends. Next time send such a call with"
             " run_in_background and end the turn: its end wakes you. Do not run this one again for that.")
```

**F2. K29 is readable by hand but does not read the hint's own failure, and its measure can point the wrong way. forge/calibration.md, row K29. Fix before merge, not a blocker.** COORDINATOR, Cost of a mechanism: a row is a detector only when it reads that mechanism's own failure.
- Not printed and ignored look the same. A fault in `wait_line` goes to stderr with exit 0, which the session does not see; the row would show only that holds did not fall. The transcript can tell them apart: a hook's line is stored as an attachment `hook_additional_context` with the call's `toolUseID`.
- "A share of long holds" names no whole. Read as held / declared it is 322/494 = 65 %. A hint that works moves calls to the background, so both numbers fall: 20 calls left with 15 held is 75 %, a finding against a success.
- A week is set against five weeks as bare counts: 100 holds in one week look like a fall from 322 and are a rise.
- A session that declares 589999 leaves the count while the owner waits as before.

The same review holds the numbers needed: 16,759 foreground shell calls, 900 of them held 60 s or longer with any timeout. Replacement row:

| K29 | five weeks of transcripts to 30.12.2026: 494 foreground shell calls declared 590,000 ms or more, 322 held the chat 60 s or longer (forge/specs/reviews/20261230-notes-into-rules-plan-review.md) | a long foreground call keeps the owner from the chat, and the long-call hint of `forge/hooks/budget.py` is not printed, or is printed and ignored | weekly reading of the window's transcripts, main chain only, one row per call id, Bash and PowerShell. Four counts: the foreground calls (`run_in_background` not true); those of them with a declared timeout >= 590000 (long calls); the long calls that held 60 s or longer (time of the result less time of the call); all foreground calls that held as long, whatever their timeout. Not printed: a long call with no `hook_additional_context` attachment of its own `toolUseID` that says `long foreground call` or `foreground wait` is a finding; a call that runs `dispatch.py new`, a call a hook refused and a host that does not wake the session are none. Ignored: long holds per 1,000 foreground calls not below the baseline is a finding. Gone round: long holds fell and all holds per 1,000 foreground calls did not is a finding. A window with no long call is said in one line and is no finding (tool: none, by hand) |

The page's head puts baselines on the project's page. Row for forge/project/calibration-history.md, table "What the project adds to the general rows", after K26:

| K29 | baseline, five weeks to 30.12.2026, before the hint: 16,759 foreground shell calls; 322 long holds (19 per 1,000); 900 holds of 60 s or longer with any timeout (54 per 1,000) (`forge/specs/reviews/20261230-notes-into-rules-plan-review.md`, N4 and its Trail) |

In forge/mechanisms.json, row budget.py, `detector`, the last sentence becomes:
> Long-call hint: calibration check K29 reads whether the line stands beside each long call and whether the long holds fall.

**F3. The builder's snag is right: OWED_LINE makes an Architect sign as the Lead. forge/tools/journal.py:517. Fix before merge, not a blocker.** The printed command has no `--by`, and journal.py writes `a.by or "lead"`. Six `escalated` lines signed `lead` stand in the 30 sessions whose `session_end` lines are the Architect's alone. No code reads the signer of an `escalated` line, so the harm is a false record. My ruling as a proposal: widen the fix round to journal.py and its test. The default itself stays (non-goal).

```python
OWED_LINE = 'owed: python -B forge/tools/journal.py --session %s --event escalated --task %s --by <lead or architect> --note "<role>: <reason>"'
```
forge/tests/test_journal_dispatch.py:178 gets the same words: `--task t-1 --by <lead or architect> --note "<role>: <reason>"`.

**F4. `dispatch.py new` signs `lead` in every session, the same defect in a third writer. forge/tools/dispatch.py:1395. Not a blocker; this round or a node with an id.** `by="lead"` is a literal in the `prepare` line and no rank is read. It is the largest of the class: 904 `prepare` lines signed `lead` in the same 30 Architect sessions. The builder's sibling search stopped at forge/hooks, as its dispatch told it to, so this is not the builder's miss. Replacement, signing as the tool, as `budget` and `foreign_write` do: `by="lead",` becomes `by="dispatch",`. With it, forge/docs/journal.md's new sentence becomes:
> These two lines say `hook` in `by`, and the line of `dispatch.py new` says `dispatch`: neither is a role.

## The Lead's questions

1. Does `hook` mislead a reader of `by`? No. In a copy of the store I changed `by` to `hook` in all 4,299 `dispatch` and `ask_owner` lines signed by a role; `journal.py open`, `calibration.py journal` and `worklist.py list` printed the same bytes as on the unchanged copy. `calibration.py` reads `by` on `refuse` lines only. `session_start.py::last_text` prints "by hook", which is true. Calibration row 6 and COORDINATOR's acceptor rule read `accept` lines, which no hook writes; rows 3 and 5 read rejects, escalations, model windows and transcripts; K2's grep does not touch `by`.
2. Is K29 readable, and does it read the hint's own failure? Its counts can be made: a 30-line script over this session's transcript found 1 long foreground call, held 8 s. Its verdict cannot be relied on, and it does not read the failure: F2.

## Edges of d4.txt

- both hooks sign `hook`: fit -- the two HIO.journal calls; the probe on dispatch_line killed.
- doors ask for `--by <lead or architect>`: fit -- ask_line's DOOR and all four doors of dispatch_line.
- the door stays one readable line in a shell quote: fit -- no newline. Pasted unfilled, bash answers `lead: No such file or directory`, exit 1, nothing runs and no file is made: a loud failure, never a wrong signer.
- note, event, task and exit code unchanged: fit -- only `by` differs in the diff; the tests compare event, task and note.
- readers listed, stop on a misread: fit -- question 1.

## Edges of d5.txt

- 590000 told, 589999 silent: fit -- run; the boundary probe killed.
- no timeout, string, bool, null, list, NaN silent: fit -- each run. Infinity is told; it is a number above the limit.
- background true silent: fit. `false`, null and the string "true" are told, as "is not true" asks.
- also matches WAITS: WAIT_SAID alone: fit -- run.
- beside `dispatch.py new`, codex, worker: silent: fit -- rows in the test.
- a fault: no line, exit 0, other lines and the save kept: fit -- the test breaks WAITS and reads both the reminder and the saved state.
- the text: at most 200 characters, says what to do: fit_with_fixes -- 133 characters; F1.
- threshold beside WAITS, its count and file named: fit.
- the form's size test stays green: fit -- the form's call gets no hint; the builder's run (139 passed) holds it.
- mechanisms.json: fit_with_fixes -- origin, cost and skip stand, 856 lines re-counted; `detector` by F2.
- K29: fit_with_fixes -- F2.

## Seam and class notes

- Q1 fit to the spec: fit; F1 and F2 are the spec's own words.
- Q2 silent points: fit -- Infinity told, a lost main state silent; both only cost or save one advice line.
- Q3 seams: fit -- additions are local, nothing reordered.
- Q4 class: fit_with_fixes -- F3, F4.
- Q5 tests: fit -- three probes killed; the builder's check would have shown each claimed effect failing (red before, by the reports: 20 failed and 59 passed, 2 failed and 17 passed, so no collection error). Expected values come from the edges. No duplicate row; 17 test lines for 22 code lines. No row for bool, null, list and NaN: rightly named, and I ran them.
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `run_in_background|timeout` readers in hooks and tools (`wait_line` alone) and every printed `journal.py` command.
- Q7 CODE QUALITY: none found: `wait_line` is 20 lines, one nesting level; `isinstance` repeats what the catch would do for a string, and saves a false stderr line.
- Q9 ratchet: fit -- no row raised in the diff; `size_ratchet.py` exit 0.
- Q10 architecture, VARIETY: fit -- an unknown host reads as the default row, an unknown timeout is silent, nothing is blocked. The commits name no AR-n and I found none touched.
- Q11 judgment in code: fit -- advice only.
- Q12 one road: fit -- the host's difference is the data row `wakes`; the hint has no word list.
- Q8, factory node, `otherwise:`: n/a -- no product code, nothing in `factory/`.
- Docs: fit -- journal.md's sentence is true; no page tells of the foreground advice, and the hint speaks to the session, not to a person.
- `coordinator_line` and `form_line` have no catch of their own before the load. I found no input that makes them raise (`call_of` levels a wrong `tool_input`), so no finding.
- `similar:` and `friction:` of both reports agree with the diff.

class completeness: walked -- writer of a role unread (both hooks, the hooks that sign themselves, journal.py's default, OWED_LINE, `dispatch.py new`); printed journal.py commands with no `--by` (OWED_LINE alone is a whole command; the mentions in COORDINATOR.md, the skills and dispatch.py's flag note name an event, not a command to paste; `journal.py open` signs nothing); timeout (type, limit, magnitude); caller; host; order of hint and hold.
replacement texts: F1, F2, F3, F4 re-read; not re-read: none. F1, F3 and F4's code ran in a scratch clone: test_journal_dispatch.py 152 passed, test_hooks.py -k "foreground or form" 44 passed, test_dispatch*.py -k "prepare or issue or new" 100 passed; a `sleep 90` with 600000 still gets WAIT_SAID alone.

## Trail

- Read: d4, d5, d6, p4, p5; both records; the diff and commit messages; the changed functions and their callers; journal.py, dispatch.py, session_start.py and calibration.py where they write or read `by`; COORDINATOR Cost of a mechanism; calibration.md head and rows 3 to 8, K2, K29; calibration-history.md; the plan review's N4, N5 and Trail.
- Control runs in the clean tree: test_hooks.py -k foreground `19 passed, 456 deselected in 3.61s`; test_ask_line.py and test_dispatch_line.py `79 passed in 10.03s`.
- Probes, mutate_once.py `--root /home/user/wt-ff/hooks`, status empty before and after:
  1. budget.py `ms >= LONG_MS` to `ms > LONG_MS`: `outcome: killed` (row 590000).
  2. budget.py the type check to `float(ms)`: `outcome: killed` (row "600000").
  3. dispatch_line.py `"hook"` to `"lead"`: `outcome: killed` (4 rows of test_edge_table).
- Signer counts: the store at 64a2a4d45, sessions with a `session_end` by architect and none by lead: 30; `prepare` signed lead 904, `escalated` signed lead 6.
- Search control: the pattern for `by` finds worklist.py, cardfacts.py and calibration.py:193; in *.js, *.ts, *.html and *.go it finds no reader of the journal.
- Not checked: CI, since neither branch is pushed and there is no pull request run to read (coverage, the `local: false` rows); the hint in a live main session on the new code; PowerShell's answer to an unfilled `<lead or architect>`.

## Fix round, checked by the Lead (31.12.2026)

Base: 64a2a4d45. Fix diffs: `git diff a9ae1ccf5..37f83347b` (t-11789THK) and `git diff a17ff3794..581b8c1fd` (t-11788THK); the files are the same bytes at the base. Border 0: string constants, one literal, table rows and assertions; no new function, branch, state or write path.

- F1 fixed: forge/hooks/budget.py::LONG_SAID, the verdict's words, 188 characters.
- F2 fixed: row K29, its baseline row and the `detector` sentence of budget.py; both rows compared with this file by code, equal.
- F3 fixed: forge/tools/journal.py::OWED_LINE and its test.
- F4 fixed in this round: forge/tools/dispatch.py::prepared and the sentence of forge/docs/journal.md.
- Q1 fit: nothing beyond the four fixes. Q2: no new silent point. Q3: nothing reordered. Q4: `by="lead"` stands nowhere in forge/tools and forge/hooks any more; journal.py's default stays by the non-goal. Q5: each changed assertion was red before. Q6, Q7: no code added. Q8: n/a, no product code. Q9: no ratchet raised. Q10: no AR-n touched. Q11: advice only. Q12: one road, no host named.
- Dropped: budget.py's REMIND line also comes with the call's result -- it speaks of every next dispatch, accept or reject, so it does not mislead.
