reviewed:518a8e3a

Re-review t-11034JHC round 3, critic. Scope: `git diff 3bfafc5b 518a8e3a` on forge/specs/20261224-codex-exam-adapter-spec.md against N1-N8 of 20261225-codex-spec-r3-plan-rereview.md. 100fa590 changes nothing in the spec (`git diff 518a8e3a 100fa590 --stat` on it: empty). Proposals only; the decisions are the Lead's.

## Verdict

verdict: blocker -- 1 blocking finding (R1), 2 fixes (R2, R3); N1-N8 all fixed. failure_class: spec. R1 comes from my own N3 replacement text, which the Lead wrote in as given.
N1 (paused.json vs exit 12): fixed -- part 3 allows `paused.json` (G12); part 7's order puts the paused check right after 12, before the child, with an unreadable file at exit 10; only the session whose own child met the limit writes the file, and it is removed at the end of the resumed or relaunched run; C2 test (9)
N2 (the limit before its form is known): fixed -- G12 reads the limit from `token_count.rate_limits` (P10), reset from `resets_at`, `reset: unknown` holds every session at 23 until the Lead removes the file; the form is added only between models; row 23 and G9 follow. One edge left: R2
N3 (resume vs per-run proofs): fixed in intent -- union of ids through paused.json, whole argv, `-C` the new tree, tree digest, G13's look list, and "any difference from a fresh run: no resume", which also covers a second session file. The log clause conflicts with part 4 and with C1: R1
N4 (cut step without a bound): fixed -- "at most once. Cut again: the queue stops", P11's figure, the gate asks for a fresh window; first bullet reads "bare runs now; ... once L-648JHC lands"
N5 (G11 carrier, outage door): fixed -- D-95CWD named; an outage row goes by section 7 with `--outages` and a line to the Architect
N6 (C4 summarise): fixed -- C4 counts exit-23 rows as `paused: limit` and counts `"resumed":"after limit"` rows
N7 (`continue` vs part 1): fixed -- part 1 names the one exception (G12, W-799CWD)
N8 (node for the seeded.py edit): fixed -- L-648JHC, kind build, state open, "Executor: the Lead, one builder plus critic", needs the Claude exam's end. Its text has a seam: R3
G11: fit -- N5 in; order unchanged from round 2
G12: blocker -- R1; fixes R2, R3
G13: fit -- the look list carries N3 (c)-(e); the fake first
class completeness: the new resume log clause walked against part 4 (`--log`, exit 10), part 7 row 10, C1's built server and C2 test (9): R1. The new limit rule walked against "at start" in row 23: R2. paused.json walked to its reader L-648JHC: R3
otherwise: a limit met at a session's start, with no `token_count` in that session (R2); `used_percent` above 100 (R2); a resumed session's server opening an existing log (R1); L-648JHC's step after the file is gone (R3)
one road: fit -- unchanged from round 2
factory node: n/a -- no factory/ path
VARIETY: R2: a limit at a start falls to exit 15 and an outage, and each of seeded.py's further launches calls the service
DUPLICATION AND CONSISTENCY: none found: the diff adds no second reader or table; Grep `already exists` in the spec: 1 hit (part 4), the one R1 contradicts
CODE QUALITY: n/a -- plan gate
probe: none -- plan gate, no code

## New findings

R1. BLOCKING -- the resumed session cannot reopen the cut call log. G12 now reads: "The resumed session appends to the cut session's call log". Part 4 still says "a log file that already exists is exit 10", and part 7 row 10 says "the call log exists already". C1 as built opens the log exclusively. measure/tools/tree_tools.py on w/t-11033JHC (dd906a64) has `out = open(args.log, "x", encoding="ascii")`. Scenario: Terra's run 40 is cut and P12 admits resume. After the reset the adapter passes the cut log's path. It then exits 10 by part 4, or, if the builder follows G12, tree_tools fails on `open(.., "x")`, the server is absent, and the exit is 17. Every resume ends unmeasured. C2 test (9) "a resume scenario appends to the cut call log" cannot pass against C1 through a real pipe (part 11: the fake starts the server named in its `-c` words). The direction is safe, since nothing scores. But the resume is dead, and the C2 builder meets a contradiction.
Replacement (keeps part 4, row 10 and C1 as they are). In G12, replace "The resumed session appends to the cut session's call log, which gets a second `start` and `listed`; calls are counted over both parts" with: "The resumed session writes a new log `calls/<uuid4 hex>.jsonl` as any session does. paused.json names the cut session's log. The count compares the session file's calls to our tools with the calls of both logs, and each log has its own `start` and `listed`." In C2 test (9), replace "appends to the cut call log" with "writes a second log; calls of both logs equal the session file's".

R2. Fix -- a limit met at a session's start is not recognised. Row 23 says "at start or mid-session (G12: from the session's last `token_count.rate_limits`)". A session refused at its first request writes no `token_count`. Scenario: run 39 ends normally at `used_percent` 100 and exits 0, so it is no limit. Run 40 is refused at once. Its file has no rate_limits, so it gets exit 15 and writes no paused.json. seeded.py's further launches each call the service, and each ends in exit 15, counted as an outage. That breaks W-799CWD's pause and the "no loop against a closed limit" of G12. Also, "`used_percent` 100" read as equality misses a value above 100. P10 measured fields on successful runs only; what a refused request writes is unmeasured (an estimate either way).
Replacement in G12's second bullet: "the session's last `token_count.rate_limits`, or, when this session has none, the last one in the newest earlier session file of the home, shows `rate_limit_reached_type` non-null or `used_percent` at least 100 in a window". Row 23 follows. When the refusal is first seen, the Lead notes whether this rule caught it.

R3. Fix -- L-648JHC's reader loses its key. L-648JHC's text says "new runs of a step that paused.json names are reused". G12 (the N1 fix) removes paused.json "when the resumed or relaunched run ends, whatever its exit". `seeded.py::reusable` decides per task as the step goes. After the first resumed run, no later task of the repeated step finds the file, so the finished `new` runs are launched again. Replacement in L-648JHC's text (the Lead's record): "new runs of a step cut by a limit (the cut result folder, named in result.md; paused.json is gone after the resume) are reused".

## Spot-checks

- C1's log open: measure/tools/tree_tools.py on w/t-11033JHC, the `open(args.log, "x", ...)` line, read by Grep. The branch head is dd906a64 ("L-130 C1: no suppression in the server's test").
- Part 4 `already exists` and row 10 `the call log exists already` stand at 518a8e3a (Grep: 1 hit each).
- L-648JHC in forge/worklist.yaml: state open, executor the Lead, source W-799CWD.

## Trail

Read: `git log --oneline -4`; `git diff --word-diff=plain 3bfafc5b 518a8e3a` on the spec (every changed span); `git diff 518a8e3a 100fa590 --stat` on the spec (empty); forge/worklist.yaml row L-648JHC; tree_tools.py on w/t-11033JHC (Grep `open(.*log|"x"|exists`). Run: `git status --porcelain` (clean before this file). Verification: `python -B forge/tools/refs.py check` (output in the hand-back).
