# t-2127 critic verdict: card B17 part 2 (builder commit 075ac23 on the part-1 merge 57f19b5)

verdict: blocker -- 1 blocking finding (F1: the guard's unknown policy now fails open); 8 more findings, none blocking, each with a smallest fix for this round; failure_class: capability
reviewed: `git diff 57f19b5..075ac23` (14 files) against card B17 (a) guard text, (b) git steps, K2, K3, the snapshot edge of the owns line, `take_lock(..., wait_s=0)` of (e); part 1 (PR 20) not judged

## Verdict lines

- item 1 git hook steps (pre-push, pre-commit): fit -- order remote -> scan -> measure -> release -> ci kept (STEP dict, insertion order), B19 slot named, a timeout beside each step (`None` only for ci); every step keeps its old function, door key (DOORS unchanged) and exit meaning (refuse_git -> 1, crash/timeout -> `code or 1`); a refusal stops the plan before ci (P3, M1, M2); GIT_INDEX_FILE survives `commit -a` (P1, `keep=ss.KEEP` in both hooks)
- item 2 guard policy warn/refuse: blocker -- F1; F2, F3 beside it
- item 3 snapshot absent-journal line: fit_with_fixes -- the text matches the owns line (`open tasks: ? -- no journal`, empty-but-present stays `no journal lines`); F5 (the second half has no row)
- item 4 take_lock wait_s: fit_with_fixes -- `take_lock(path, wait_s=None)` reads LOCK_WAIT_S at call time (test_worklist's monkeypatch still works), session_start passes 0 and no longer swaps the module global; F6
- item 5 one SHELLS: fit_with_fixes -- foreign_write imports budget.SHELLS (no import cycle: budget imports no hook); codex_hook's `foreign_write.SHELLS` still resolves; F7
- tests (Q5): fit_with_fixes -- F5, F6 (traced survivors), F7 (a structure pin); the rewritten `test_pre_push_steps` / `test_pre_push_lines` keep their behaviour (first refusal over `pp.STEP`; plan names and stdin text; the e2e `test_pre_push_range` runs the real `--step` processes); no red-before owed (a feature item, not a defect item)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F4; grepped `("Bash", "PowerShell")` over forge and factory (one hit, budget.py: positive control), `set(f[1]) != {"0"}` over forge/hooks/git (two hits, F4), `guard(` callers over forge (9, all on `warn`/`refuse`)
- CODE QUALITY: fit_with_fixes -- F8; no new function over 60 lines or 3 nesting levels (pre-push `body` 20 lines, `step_body` 12, `run_steps` unchanged shape)
- ONE ROAD: fit -- no language, project or host branch; `python -B forge/tools/universality.py --base 57f19b5` silent exit 0 (control without base prints `raises not judged: no base`)
- VARIETY: blocker -- F1 (an unknown policy reads as warn = pass); an unknown step name -> KeyError -> refuse; absent remote.json -> refuse; a step timeout -> refuse
- ARCHITECTURE: fit_with_fixes -- AR-14 (hook_failed only through journal.py: guard calls HIO.journal), AR-27/AR-28 (timeout refuses, `?` for an absent journal) touched; the commit names none (F9); twins: snapshot's open-tasks text has no parsing reader (grep `no journal` over forge/*.py: only own producers)
- ratchets: no ratchet row in the diff; CI not readable (branch not pushed: `gh run list --branch w/t-2127` empty) -- crap with coverage (limit 20) stays the Lead's CI read before merge
- class completeness: F1 walked over every policy reader (`policy ==` over forge/hooks: one site, _io.py); F2/F3 walked over all 7 guard callers of warn; F4 over both pre-push entry points; seam: hooks edited in place (owns says `git/ (as <file>.next)`): the hook path is relative (`core.hooksPath forge/hooks/git`), so the branch's own push already runs the new hook; placement stays the Lead's call
- probe: 2 mutants killed, 1 invalid (cap of 3 reached); live probes P1-P3 on a temp clone

## Findings

F1 (BLOCKS) `forge/hooks/_io.py` guard, the except branch: `if policy == "refuse": return code` ... `return 0`. Any policy that is not exactly `refuse` is now a pass. Input: `guard(<raising body>, "Refuse", "lines")` -> exit 0; the base returned the string and `sys.exit("Refuse")` exited 1. A git hook with a mistyped policy would pass every push on its own error, and no row catches it (`test_crash_git_absent` refuses inside `body`, not in the guard). Spec: the safe way on a silent point. Fix: `if policy != "warn": return code` (and the printed word `not checked` only for `warn`).

F2 (fix before merge, not blocking) guard root vs body root: budget.py, foreign_write.py, pre_compact.py pass `dirname(dirname(HERE))` to guard while the body honours `--root D`. pre_compact regresses: an own error under `--root D` was journaled into D (the removed inner catch), now into the hook's own repository. Production passes no `--root` (.claude/settings.json), tests do. Fix: resolve `--root` once before guard (as session_start.run does) and pass the same value to guard and body.

F3 (fix before merge, not blocking) sibling of the warn class: `dispatch_line.py` and `codex_hook.py` call `guard(..., "warn", "json")` with no root, so their own error never writes `hook_failed` even with a session id (K2). Fix: pass the root (codex_hook: `ROOT`; dispatch_line: its run_root default).

F4 (fix before merge, not blocking) pre-push copy: the None check and the delete filter `[f for f in ... if set(f[1]) != {"0"}]` stand in `body` and again in `step_body`. Fix: `parse` returns `(ok, bad, act)`; both call it.

F5 (fix before merge, not blocking) test_token_tools.py `test_snapshot`: the rewrite dropped the only `no journal lines` word for the open-tasks section; trace: mutant `if not found` -> `if not entries` survives all 7 rows (`odd` row: found True, entries [] prints `open tasks: ? -- no journal` and its words still match; `no journal lines` also appears in the last-20 section). Fix: add `"## open tasks\nno journal lines"` to the `odd` row's words.

F6 (fix before merge, not blocking) test_hooks.py `test_sweep_edges`, the lock-busy assert: no time bound; trace: session_start `take_lock(..., 0)` -> `take_lock(...)` waits 10 s and still prints `swept by another session now`. Fix: time that `sweep` call, assert under 5 s.

F7 (fix before merge, not blocking) `test_guard_policies`: `fw.SHELLS is bd.SHELLS` pins source structure, no door behaviour. Fix: cut the conjunct.

F8 (fix before merge, not blocking) cost line: commit says "one python start per step (about 0.1 s)"; the range is now walked by scan AND measure. Measured on the clone: `ents_of` 13.6 s for a 1736-row full-history range, `step_measure` 13.2 s (P3 push 36 s). Fix: state the second walk beside STEP (or have measure walk paths only).

F9 (fix before merge, not blocking) AR-14, AR-27, AR-28 touched, not named in the commit. Fix: name them in the fix commit.

## Builder deviations judged

- budget/session_start keep their inner hook_failed: accepted -- budget's note carries the role (t-2027 F3), session_start's carries the one fallback text with its door (t-1973 F9); the guard's generic line has neither; no double line (the inner catch returns).
- None payload in each body: accepted -- the card gives per-hook behaviour (session_start and pre_compact run anyway, budget and foreign_write skip); still one stdin reader.
- ci output captured, shown only on refusal: accepted -- FH-4008 one success line; named cost: no live progress during ci.py.
- range walked once per step: accepted with F8.
- take_lock wait_s without a row: F6.
- no red-before: none owed (feature item).
- in place, not .next: named under class completeness; the Lead's call.

## Spot-checks

- GIT_INDEX_FILE under `commit -a` (P1): a tracked file changed only in the working tree (never `git add`), `git commit -a` -> `pre-commit: refused: secret: staged forge/BOOT.md:42 row private-key-header`, exit 1; control clean change -> `gates: ok (1 checks)`, exit 0. Only git's temporary index holds the change, so the child saw GIT_INDEX_FILE.
- P2 push to a non-origin bare remote -> `pre-push: refused: push to remote probe (...) not origin: tip commit 2518ac16f963 lacks an owner-word line`, 0.47 s, journal line door `other`.
- P3 secret commit then owner-word tip -> remote step passes, `pre-push: refused: secret: 18cd37f906ea leak.txt:1 row private-key-header`, ci not reached; bare remote empty (`git ls-remote` printed nothing).
- Exit meaning: step code `code or 1`; a timeout is `SubprocessError` -> code None -> 1 (run_steps); git-hooks.jsonl doors match DOORS keys (P1-P3 lines).
- Bad lines: parent journals each, ci dropped from the plan, `gates: ok` suppressed, exit 1 -- as the base.
- Line endings: all 14 blobs LF before and after (`git cat-file -p` byte count), mode of pre-push unchanged.

## Probe

No runner with `--root` exists (tool: none yet). Road used: a disposable clone of 075ac23 (`git clone --no-hardlinks`, origin removed), a Bash Python script: byte copy, one replace, narrow `pytest -k`, byte restore, sha256 compare. Control (same selection, clone clean): `38 passed, 214 deselected in 7.23s`.

| # | place | mutation | outcome |
|---|---|---|---|
| M1 refuse step passes | pre-push `body` | `return code or int(bool(bad))` -> `return int(bool(bad))` | killed: `FAILED test_pre_push_range` (line 159), sha256 equal |
| M2 step order | pre-push STEP | `"ci"` inserted before `"scan"` | killed: `FAILED test_pre_push_range` (line 160, ci ran on a refused push), sha256 equal |
| M3 guard policy | _io.py guard | `return code` -> `return 0` | invalid: old text found 0 times (CRLF working copy), nothing written |

The DoD's guard-policy mutant is not met: the cap counts the invalid run. By reading, `test_guard_policies` asserts `guard(boom, "refuse", "none", code=2) == 2`, which M3 would fail.

## Trail

- Read: dispatch d-2127c.txt; card B17 (a), (b), edges, test, K1-K3 (part9); diff 57f19b5..075ac23; pre-push whole; _io.py whole; budget.py 505-546; session_start.py 615-654; pre_compact.py 1-60; journal.py take_lock; snapshot.py 55-110; test_hooks.py 95-194, 1086-1105; test_token_tools.py 320-345; .claude/settings.json hook lines; review t-2124-b17-rest-part1-2.md.
- `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_token_tools.py forge/tests/test_start_tools.py -q` in the worktree: `411 passed in 124.19s (0:02:04)`.
- Clone: M1/M2 tails above; P1-P3 outputs above; `ents_of rows 1736 seconds 13.6`, `step_measure None seconds 13.2`.
- `git config --get core.hooksPath` in the main checkout: `forge/hooks/git`.
- Builder report not in the dispatch: `similar:` / `friction:` lines not checkable.
