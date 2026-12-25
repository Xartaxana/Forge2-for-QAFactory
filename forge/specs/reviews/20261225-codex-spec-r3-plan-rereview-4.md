reviewed:5322d439

One read, t-11034JHC, critic, under D-100CWD. Scope: `git diff 6276d98e 5322d439` on forge/specs/20261224-codex-exam-adapter-spec.md (f1395e85 only merges main's stores), read against 20261225-codex-spec-r3-plan-rereview-3.md and D-100CWD. Proposals only.

## Verdict lines

B1 by D-100CWD: fit_with_fixes -- G12 carries D-100CWD clause by clause. An exit-15 session writes `<home>/refused.json`. A second exit 15 while the file stands writes paused.json with `reset: unknown` and removes the marker. Any exit other than 15 or 23 removes it. Every later session then exits 23 with no service call until the Lead removes paused.json after reading raw.txt and `harness.limits`. The adapter never writes into the call log. Part 3 allows `refused.json`. C4's sentence now reads "two runs in a row ending in exit 15 pause the step through G12's rule; seeded.py is never killed". C2 test (9) holds the three-session row and the exit-0 removal. Walked: a recognised limit becomes 23 before the marker rule is read, so only unrecognised refusals count. A fail-fast 23 leaves the marker as it is. One wording fix follows (X1).
F1: fit -- paused.json now holds "the tree, task and role digests the adapter computes from its own inputs (the cwd tree, task.md, `--role-file`), and `--model`". That is my F1 text word for word.
G5 row: fit -- `response_item` `reasoning` is in P12.txt (branch of t-11036JHC, eef5fd21): one record in each of runs 2 and 3 (`kinds=None`), both resumed live gpt-6-luna turns with 8 tool calls each. It is not a message record, so part 3's kind check does not read it. Without the row, a run with reasoning output would exit 17 on an unknown record type.

verdict: fit_with_fixes -- one fix, no logic, for the Lead to check (X1)

## Fix

X1. Part 7's check order, the paused check, says "a `paused.json` whose reset time is still ahead gives exit 23 before the child starts; an unreadable one gives exit 10". The marker rule now makes `reset: unknown` a common case. A builder who parses the reset time would read `unknown` as unreadable and exit 10. Nothing is spent, but arm.py records `unmeasured: harness exit 10`, and C4's summarise copy counts it as an outage, not `paused: limit`. G12 already says such a file gives exit 23, so the fix restates it.
Exact text: replace "a `paused.json` whose reset time is still ahead gives exit 23 before the child starts" with "a `paused.json` whose reset time is still ahead, or which says `reset: unknown`, gives exit 23 before the child starts".

## Trail

Read: `git log --oneline -4`; `git diff --word-diff=plain 6276d98e 5322d439` on the spec (every span); D-100CWD in forge/owner-words.yaml (kind decision, by the Architect, rests on W-798CWD, W-796CWD); the spec at 5322d439, Grep `refused.json` (part 3, C2 test (9), G12, the D-98CWD record line) and `Check order:`; C:/QAFactory/forge2-wt/t-11036JHC/measure/runs/forge-roles/codex-probe-20261225/P12.txt (the header, runs 1-3, the kind tables). Run: `git status --porcelain` (clean before this file). Verification: `python -B forge/tools/refs.py check` (output in the hand-back).
