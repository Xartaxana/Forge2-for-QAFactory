# Critic, third pass: Savant 1.5 gateway, second fix round (t-10825PUV)

Tree C:/QAFactory/forge2-wt/t-10821PUV at 77c5190b, diff 1f5c0f75..77c5190b (f1a2749a builder, 77c5190b Lead). Overall: fit_with_fixes, 0 blocking. One fix, a wording of EXAMS.md (P1).

## Verdicts

N1: fit -- ValueError is caught, a tool id with a lone surrogate is a 400 that names the class; `Fail` is no ValueError, so its own 400s keep their text; the row asserts status and message
N2: fit -- a second, different string under one key stores `""`, nothing is sent, and it stays so; the mutant that forgets the key was killed by the third pass of the row's loop
N3: fit_with_fixes -- the count in (c) is right on the exam log, but the side-call description in (d) misses a side call that ended at `length` (P1)
N4: fit -- `client_gone` is its own field, the upstream's error stays; no code reads the old `"client gone"` text; the row forces a reset on the socket and checks both fields
N5: fit -- the mutant that survived last time is now killed on the `stopping` assertion
N6: fit -- both cut replies carry `finish="stop"`, so only the missing [DONE] can make the 502
N7: fit -- the three rows wait for the line in the log they read (`gw`, not `world`); the pad row got its own gateway, so an older line cannot satisfy the wait
follow-up 77c5190b: fit -- a turn without a string counts as another string, in both orders: string then none drops it, none then string stores nothing sendable
repeated tool ids with and without a reasoning string: fit -- same string kept, other string or none gives none; two threads of one session end in `""` as well, because `setdefault` is one step and every mismatch writes `""`
key never in a log or reply: fit -- the diff adds no text to a reply but a class name, and one boolean to the log; every key-in-log row now looks at a written line
TESTS: fit -- each changed row fails for the reason it names; no new file, no duplicate row; the file takes 15.43 s
ONE ROAD: fit -- no provider, model, language or project name in a branch
FACTORY NODE: fit -- not a factory node: measure/ is the forge's own exam tool, nothing under factory/ changed
VARIETY: fit -- the unknown case (which turn is meant) sends nothing and stops nothing
DUPLICATION AND CONSISTENCY: fit -- none found: the diff adds no function or class; grepped `\bkept\b` and `.setdefault((` in *.py of measure and forge/tools for a second store
CODE QUALITY: fit -- three small edits, no new function, no nesting over 3, no dead branch
class completeness: walked: stores keyed by an upstream id (`kept` only; `latched` is keyed by model); order and concurrency of repeated ids; exception classes of request conversion; rows asserting an absence in the log (142, 151, 162, 389, 399, 504: all read a written line, 389 after the process ended)

## Findings

P1. Fix before merge, not blocking. measure/seeded/EXAMS.md:244 (item (d)), used by :243 (item (c), "every call of the conversation"). Surface: how a side call is told from a conversation call. The text says `finish` stop. In the exam log 351 calls are side calls: 350 end with `stop`, one with `length` (session 0f8a1e02, prompt 5631, `reasoning_sent` 0 after 27 tool turns). By the text it counts as a conversation call, so (c) fails (0 against 27) and (d) fails (prompt 2264489 against 2258858, completion 65154 against 62082) on a healthy run. The error is a false fail, not a false pass. Two of the other marks also do not help a reader: the log holds no history, and `reasoning_sent` 0 is the very failure (c) looks for. The log has an exact mark: Claude Code sends no `thinking` key in a side call, so `dropped` lacks `thinking`. With it both sums are equal in 189 of 189 sessions; with the present wording in 188 of 189.
Fix: in (d) replace the parenthesis by "(their `dropped` has no `thinking`; a conversation call's has it)", and in (c) write "every call of the conversation (not a side call, see (d))".

## Seam and class notes

- The rule of (c) itself holds: without the side calls `reasoning_sent` equals the count of earlier tool turns with `usage.reasoning` above 0 on every one of the 2285 conversation calls of the exam log. This also answers N3's open question: Claude Code returns a many-tool turn as one message, else the count would fall short.
- Invariants: AR-27 (an unknown never passes) is touched and holds; neither commit names an AR-n, as in the earlier rounds.
- Ratchet, allow and door rows in the diff: none.
- CI: no pull request exists for w/t-10821PUV (`gh pr list --state all --head` gives `[]`), so no ratchet has run; the Lead opens the draft PR before the merge.

## Spot-checks

1. "70 passed": reproduced, 70 passed in 15.43s.
2. No reader of the old text: `client.gone` grepped in *.py, *.md, *.json of the tree; hits only in the gateway, its test file and the review files (positive control: the gateway's own line 562).
3. Red-before lines of N1, N2, N4 and the follow-up are assertion or connection failures, none an import or collection error. Not re-run.
4. The follow-up's own branch was not killed by my probe (invalid, see the trail); it rests on the Lead's red-before `['of-A', 'of-A'] == [None, None]`, which is exactly the second pass of the loop, and on reading.

## Trail

- Read: second verdict, whole fix diff, chat_gateway.py whole, the test file's helpers and changed rows, EXAMS.md 10.3 L1.
- Status clean before the probes, after them and before this file; HEAD 77c5190b.
- Probes, mutate_once.py `--root` this tree, target measure/tools/chat_gateway.py:
  1. `self.server.kept[session, tuple(ids)] = ""` -> `self.server.kept.pop((session, tuple(ids)))`, test_reasoning_is_kept_per_session: `outcome: killed` (line 564, `assert ['of-A', 'of-A'] == [None, None]`).
  2. `if ids:` -> `if ids and reasoning:`, same test: `outcome: invalid` (--old did not match exactly once; no mutant ran).
  3. `self.server.last = time.monotonic()` -> `pass`, test_idle_exit_waits_for_the_request_in_flight: `outcome: killed` (line 603, `not True`).
- Log counts: C:/Users/i_mas/AppData/Local/Temp/claude/s/518356760892/scratchpad/t-10825PUV-n3.py, -n3b.py, -n3d.py over exam-savant15-1222/measure/runs/forge-roles/all-20261222/gateway.jsonl (2636 lines, 189 sessions) and the runs' raw.txt. Read only; no live call, the real key not read.
