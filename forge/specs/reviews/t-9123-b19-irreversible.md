# t-9123 critic: card B19 (pre-push `irreversible`, `old_roots`, wrapper clause of B14 rule 3) at e244baa

verdict: blocker -- failure_class: capability -- 4 blocking findings (F1 door not shown, K7; F2 wrapper look-through passes refused commands; F3 the fail-closed git read has no row, two mutants survive; F4 run time 23-28 s against TESTING rule 5), F5-F8 fix before merge

## Verdict lines

- SHALLOW: fit_with_fixes -- refuses (`need` reads `--is-shallow-repository`, a git failure is Cannot), but the person sees `pre-push: refused: cannot judge: shallow clone` with no door (F1).
- (1) NAME: fit -- `LOCAL_REF.match` on local and remote ref, deletes dropped by `parse`; git sends full names (fixture dry-run: `refs/heads/local/x <sha> refs/heads/y`), so a short `local/x` cannot dodge it; live: `refs/heads/local/pre-email-rewrite` refused under its own name and as `refs/heads/x`.
- (1b) CONTENT: fit -- LOCAL-ONLY once per push (live: one `rev-list --glob` per call, 7 git calls for one line, 9 for two), PUBLISHED per distinct sha, main excluded; live: the bare sha `2e6fd18d` refused to `refs/heads/x` and to `refs/heads/main` (16 commits), `local/pre-name-rewrite` and `refs/original/refs/heads/main` by sha refused (9 commits).
- (2) OLD ROOTS: fit_with_fixes -- absent root no line, present ancestor refused naming root and ref, merge-base exit >1 Cannot; the peel's exit-128 path has no row (m5 survived, F3); the root line carries its own inline door while the journal gets DOORS[history] (F1).
- wrapper clause: blocker -- the ten words, AT 8 passes, 9 refuses with the door, `timeout 60 git clean -fd` refused; but `env -S`/`--split-string`, `env -C`/`--chdir` and xargs long value options turn a refused command into a pass (F2).
- K1: fit -- ROWS[9] (root OR present, `holds` refused naming `{OR}` and `refs/heads/holds`), ROWS[10] (root absent passes).
- K2: fit -- ROWS[5], [6], [7], [8].
- K3: fit -- re-measured: `git -C C:/QAFactory/forge-repo rev-list --max-parents=0 --all` prints the three ids written to remote.json; each `rev-parse --verify -q <id>^{commit}` on the live clone: empty, exit 1; positive control `cb9d29e^{commit}` prints `cb9d29e9b967...`.
- K4: fit -- ROWS[9] (main + holds, refusal names holds only).
- K5: fit -- ROWS[11], [12], [13].
- K6: fit -- ROWS[0], [2], [3], [4].
- K7: blocker -- ROWS asserts only `shallow clone`; the door is not printed (F1).
- deviation step name `irreversible`: fit -- the card names one step at the slot, no name; docstring, STEP and comment agree.
- deviation shallow door through DOORS[shallow]: blocker -- `_io.refuse_git` prints the text only and journals the door, so the card's `door: git fetch --unshallow, then push` never reaches the person (F1).
- deviation cap of 20 lines: finding F5 -- a narrowing of "every refusal named"; the journal line holds only the door, so name 21+ is lost everywhere.
- deviation one (text, door) pair: fit -- STEP's protocol; the door half is F1.
- deviation wrapper limit counts stripped heads, 9th refuses with no git behind: fit -- the card's "more than 8 -> refused" errs toward refusing; nine wrappers do not occur in ordinary work.
- deviation memo instead of `setdefault`: fit -- the argument of `setdefault` is evaluated per line; ROWS[14] (10000 lines) 1.2 s.
- unwritten test, git failing for rev-list/rev-parse: owed -- the card's fail-closed edge; m2 (`need` reads exit 128 as pass) and m5 (peel reads 128 as absent) survive the file (F3).
- unwritten test, remote as URL: not owed -- the fixture has no `refs/remotes/*`, so `--remotes=<url>` and `--remotes=origin` give the same PUBLISHED; a row is equivalent to ROWS[3]/[4] here. Probe: URL remote, main passes, local-only sha refused.
- unwritten test, annotated tag peeled: not owed -- equivalent mutant: `rev-list` and `merge-base` peel a tag themselves. Probe: tag of L refused, tag of main passes.
- unwritten test, tag of a tree or blob: not owed -- dropping the peel makes `rev-list <tree>` exit 128, which refuses (errs toward refusing). Probe: tree tag passes.
- test_hooks 25 red: stated cause right -- reproduced on the byte copy: `25 failed, 43 passed, 208 deselected`; test_pre_push_range: the twin push now refused (`old_roots` missing in mkrepo's remote.json); 22 test_pre_push_steps rows: `cannot judge: git rev-parse failed: fatal: not a git repository` (the steps() stub patches `ss.git`; `rungit` is a second runner it does not reach, F6). Stubbing the step in steps() hides nothing a steps row tests, provided the seam round keeps one row where `irreversible` refuses and `scan` is not reached (the order; no row of test_irreversible.py checks it). The builder's exact new assertions are not in the commit and no report was attached to me: question 1.
- class completeness: wrapper axis walked (each word with short, `=`, separate-value long forms; env's chdir and split; nesting 8/9; non-git at 9); door axis walked over every pre-push step (all reach only the journal: analog, F1); the protected-root write rule in the same file does not look through wrappers (`fw.targets("timeout 60 rm C:/P/a")` -> `[]`, bare `rm` -> `['c:/p/a']`): analog, F2.
- DUPLICATION AND CONSISTENCY: F6 -- `rungit`/`need` beside secret_scan.py::git; `old_roots` reuses `read_cfg` and `HEX`; tokenizer, refusal-text builder and path resolver not re-implemented (grepped `def git\|subprocess.run(\["git"` over forge/hooks: secret_scan.py::git and pre-push::rungit; positive control: both hit).
- CODE QUALITY: F7 -- no function over 60 lines or 3 levels (step_irreversible 25 lines, look_through 15, complexity under 15 by count of branches); `line_refusals(f, memo)` takes one memo entry.
- ONE ROAD: fit -- no language, project or case branch; `refs/heads/main` is the card's literal.
- VARIETY: fit -- an unknown (no `refs/heads/main`, git exit 128, malformed `old_roots`, shallow) refuses with a named reason (probe: no main -> `cannot judge: git rev-list failed: fatal: ambiguous argument 'refs/heads/main'`); the card's fail-closed direction for an irreversible act.
- ARCHITECTURE: F8 -- AR-27 (an unknown never reads as pass: held) and AR-9 (every refusal names a door: broken by F1) are touched, the commit names neither.
- outside input: fit -- ref names never reach git (regex only); shas pass `HEX` in `parse`, roots `HEX` in `old_roots`, the peeled sha is git's output, the remote is one `--remotes=` token.
- limits: test lines 70 non-blank against 111 non-blank code (raw 86 against 135): under the rule, with room (F3).
- seams: fit -- STEP gained one entry between remote and scan, nothing reordered; foreign_write additive except main_rule's loop body; LF blobs as at base.
- probe: 5 mutants via scratch runner with `--root` on a byte copy, control green; see Mutants.

## Findings

F1 (blocking; pre-push step_irreversible, joined). The card's SHALLOW text is `cannot judge: shallow clone; door: git fetch --unshallow, then push` and K7 says "refused naming its door". Input: the step on a depth-1 clone; terminal: `'pre-push: refused: cannot judge: shallow clone\r\n'`, no door. The same for (1)/(1b): `'pre-push: refused: local-only history: 1 commits of ae5636cc... (first ae5636ccac76)\r\n'`, the F17 door absent. Smallest fix: the shallow text `"cannot judge: shallow clone; door: " + DOORS["shallow"]`; `joined` ends with one line `door: ` + DOORS["history"] (drop the inline door of the old-root line, or keep it and give that line its own key); K7's row asserts the door. Analog: every pre-push step's door reaches only the journal (forge/hooks/_io.py::refuse_git, t-9117's file): proposed node N-9123-1, owner the Lead, after t-9117 lands.

F2 (blocking; forge/hooks/foreign_write.py look_through, WRAPPERS). Looking through makes a refused command pass, on a dirty main checkout: `env -S 'git clean -fd'` -> pass (bare -> a); `env --split-string='git clean -fd'` -> pass; from a linked worktree of it `env -C <main> git clean -fd` and `env --chdir=<main> ...` -> pass while `git -C <main> clean -fd` -> a; `xargs --max-args 1 git clean -fd`, `--max-procs 2`, `--arg-file f`, `--delimiter x` -> pass. Smallest fix: env's `-S`/`--split-string` value is tokenized as the command; `-C`/`--chdir` value moves the cwd handed to parse (path_form); xargs gains its separate-value long forms (`--max-args`, `--max-procs`, `--max-lines`, `--max-chars`, `--arg-file`, `--delimiter`, `--eof`); two rows in the wrapper table (`env -S`, `xargs --max-args 1`). Analog in the same file: targets() (protected roots) sees `timeout 60 rm C:/P/a` as no write; walk() is "the ONE walker of targets() and the main-checkout rule", so moving look_through into walk fixes both; if the card's scope keeps it out, proposed node N-9123-2, owner the Lead.

F3 (blocking; forge/tests/test_irreversible.py). m2 and m5 survive: no row reads a git failure of rev-list or of the peel; the report's "budget stopped it" does not reproduce (70 against 111 non-blank). Smallest fix: one parameterised in-process row over (`rev-parse`, `rev-list`) injecting exit 128 through `pp.rungit` -> `cannot judge` raised (probe output: both refused today).

F4 (blocking; TESTING rule 5). 21 passed in 25.70 s (worktree), 22.88 s (copy). Cause (`--durations`): each ROWS entry starts a hook process (python + 5-7 git spawns), 0.9-2.4 s a row; fixture setup 4.51 s. The world is already one module-scope fixture, so sharing it gains nothing. Smallest change keeping the rows: ROWS call `pp.step_irreversible(r, "origin", "o", act)` in-process (the `--step` entry's own function; measured 0.39 s against 0.58 s per row here), one row through the hook (K7, which also checks the door text of F1), and the fixture built with one `git fast-import` stream; reaching 10 s: estimate, not verified.

F5 (fix before merge; joined). The cap hides name 21+ and the journal holds only the door. Smallest fix: one refusal per distinct pushed sha listing its refs (10000 identical lines give one line, no name lost), no cap; or the Lead amends the card's "every refusal named" (decision theirs).

F6 (fix before merge; pre-push rungit/need). A second git runner beside forge/hooks/secret_scan.py::git (subprocess, KEEP env, Cannot on non-zero). `need` is ss.git plus the `cannot judge:` prefix: write it as `try: ss.git(...) except ss.Cannot as e: raise ss.Cannot("cannot judge: %s" % e)`; `rungit` stays for the exit-1 reads, or ss.git gains an exit-code form (secret_scan.py is outside owns: the Lead widens owns, or node N-9123-3, owner the Lead).

F7 (fix before merge; pre-push line_refusals). The parameter `memo` is one memo entry `(n, first, held)`; rename it.

F8 (fix before merge; commit message). Name AR-27 and AR-9 under `invariants:` in the fix commit.

## Live probe (read only)

The branch's pre-push imported with the live clone C:/QAFactory/forge2-repo as root, `read_cfg` reading the worktree's remote.json (old_roots), remote `origin`, synthetic act:

```
main                     0.68s git calls=7 PASS
w/t-9123                 0.71s git calls=7 PASS
main+w together          1.06s git calls=9 PASS
w/t-9123 to main         0.81s git calls=7 PASS
email own name           0.59s git calls=5 REFUSED [history] local/ refs stay on this machine: refs/heads/local/pre-email-rewrite
email as x               0.64s git calls=5 REFUSED [history] local/ refs stay on this machine: refs/heads/local/pre-email-rewrite
email bare sha           0.95s git calls=7 REFUSED [history] local-only history: 16 commits of 2e6fd18d... (first 2e6fd18d2664)
email bare sha to main   1.02s git calls=7 REFUSED [history] local-only history: 16 commits ...
name-rewrite sha         0.91s git calls=7 REFUSED [history] local-only history: 9 commits of 4006e844... (first 4006e844f502)
original sha             0.81s git calls=7 REFUSED [history] local-only history: 9 commits of 4006e844...
```

LOCAL-ONLY read once per push (one `rev-list --glob` in each call list), PUBLISHED once per distinct sha; history 539 commits, LOCAL-ONLY 25; cost 0.6-1.1 s per push plus one python start. Shallow: `false`. 10000 distinct shas would pass 120 s and be refused by the timeout (fail closed, bounded).

## Mutants (runner `mut.py --root` on the byte copy t-9123-2/tree, control `21 passed in 22.88s`, sha256 restored each)

- m1 LOCAL-ONLY keeps main: killed (ROWS[0]).
- m2 `need` reads exit 128 as pass: survived (F3).
- m3 remote ref name not checked: killed (ROWS[8]).
- m4 `timeout`'s duration not skipped (look-through): killed (`timeout 60 git clean -fd`).
- m5 peel reads 128 as absent: survived (F3).

## Trail

- Read: dispatch d-b19c, builder dispatch s-b19.json, card B19 (amends, Delivers, keys, edges, test), `git diff main...w/t-9123`, pre-push (whole step code, parse, body, step_body), _io.py run_steps/guard/refuse_git, foreign_write.py git_chain/parse/walk/main_refusal/main_rule, secret_scan.py::git, TESTING.md, commit e244baa body.
- DoD: `python -B -m pytest forge/tests/test_irreversible.py -q` -> `21 passed in 25.70s` (worktree, clean status).
- Fixture dry-run (scratch t-9123-2/fx, hook printing stdin, exit 1): full ref names, annotated tag object sha, URL as argv 1.
- Edge probes: t-9123-2/edges.py, envc.py, wrap2.py (outputs quoted above).
- `pytest forge/tests/test_hooks.py -q -k "pre_push or foreign_write or git_launches"` on the copy -> `25 failed, 43 passed, 208 deselected in 25.68s`.
