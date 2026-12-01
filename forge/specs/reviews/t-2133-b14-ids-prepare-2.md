# t-2133 critic re-review: B14 fix round 1 (90b1d68 over 4453ff8)

verdict: blocker -- failure_class: capability (N1: a re-prepare under a live id frees that task's area, the Lead's own critic flow hits it)

## Verdict lines

- F1 owns road: fit -- repo-relative owns, worktree paths taken from the main root, `--worktree-base` header; the Lead's flow ran end to end (trail, run A); residual N3 (nested worktree)
- F2 bounded ids: fit -- TID and the tracked-files grep bounded as the Lead decided; row `(t-N) /t-3/ xt-999 backlog-audit-20261101`
- F3 hook: fit_with_fixes -- fixture prepares t-2109, cause and door in additionalContext; N5 (the no-session case is told the wrong door)
- F4 no reopening: fit_with_fixes -- refused after accept, passes after reject (m1 killed); N2 (accept then a late reject reopens)
- F5 one prepare road: fit -- write() refuses `prepare` unless held; the three CLI flags gone; row present
- F6 odd lines: fit -- o.get in states, held_by, open_lines, collisions, last_close; odd-file row
- F7 one worktree home: fit -- journal.linked_worktree kept, `worktree not judged` row (PATH empty); session_id / main_root shared with dispatch.py
- F8 rows: fit -- m1/m2 rows, K1 exact (t-9, t-10), (no note), no git, no session, concurrent issue (8 processes, 8 ids)
- F9 split: fit_with_fixes -- write 14, main split, new -> refusal/header/prepared 17; judge 20 and problems 20 sit AT crap_limit 20 (see CODE QUALITY)
- F10 rule text: fit_with_fixes -- the Lead's wording landed; "checks ... against prepared tasks' owns" claims more than held_by checks until N1 is fixed
- F11 incomplete journal: fit -- printed in judge (unheld) and prepared (held); row present
- re-prepare of a live task keeps its state and passes: fit as a state rule (D-4 item 6: a prepare runs nothing; one id across builder, critic and fix rounds is the Lead's practice, this very dispatch included) -- but blocker N1 on its owns
- tests (Q5): fit_with_fixes -- probe 1 killed, 2 invalid (runner timeout); N2 and N1 owe one row each; the F3 row asserts the hedge text, so it passes for any cause until L-50
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N4: dispatch.worktrees re-implements session_start.worktree_blocks + tree_roots with a different error behaviour; N6: two id boundaries (journal TID, dispatch_line TASK), the issuer's a superset (safe)
- CODE QUALITY: fit_with_fixes -- no function over 60 lines or 3 levels; judge (journal.py 274-292) complexity 20, problems (dispatch.py 119-134) 19 -> 20 in this round, both green only at 100% own-body line coverage; my line walk finds every line run by a named row -> CRAP 20.00, not red (estimate, not verified: no coverage module here); the split if CI reds is named in N4/F9 note; the commit says "one git worktree list per new", there are two (N4)
- one road (Q12): fit -- prepare only through dispatch.py new; no exclusion, no `not supported` row
- VARIETY: fit_with_fixes -- N4: a failing `git worktree list` silently narrows the bases to the root; the refusal then names the path, not the unknown (fails closed, wrong cause)
- architecture: finding N7 -- the fix commit again names no AR-n; the "unknown is never zero" invariant is touched by worktrees() (N4) and judge's incomplete-journal line
- ratchet raises: none named in the diff; forge_code 6176 is the builder's figure, the CI run is the judge
- class completeness: walked the owns surface (relative, absolute in root, in a sibling worktree, in a nested worktree, `..`, unresolvable), the task-lifecycle surface (prepare/dispatch/return/accept/reject/late close, re-prepare at each state) and every reader of prepare lines (held_by, open_lines, collisions, issue); N1-N3 are found on those walks
- probe: 3 runs through mutate_once.py --root C:/QAFactory/forge2-wt/t-2133: m1 killed, m2 invalid, m3 invalid (both 60 s runner timeouts); control green in the same tree (DoD run, 191 passed); tree clean before and after, sha256 equal each time

## Findings

N1 (blocker; dispatch.py held_by 155-162). `held[o["task"]] = (o["owns"], ...)` keeps only the LAST prepare line of each live task. Run A (trail): t-9 prepared with forge/tools/x.py, dispatched, returned; the critic re-prepare `dispatch.py new --role critic --task t-9 --owns forge/specs/reviews/r.md` passes; then a second session's `new --owns forge/tools/x.py` is issued t-10 while t-9 is RESULT PENDING. Control (same steps without the critic re-prepare): `owns held: t-9@lead1 (forge/tools/x.py)`. A fix round of t-9 then collides with t-10 on x.py -- the two-writer outcome D-4 item 4 removes, on the Lead's normal critic road. Smallest fix: a live task holds the union of the owns of its prepare lines since its last close (reset held[t] on a closing event of t in the same loop); one row: prepare a, dispatch, return, re-prepare --task with owns r.md, a new request on a -> `owns held`. This also makes F10's sentence true.

N2 (fix before merge; journal.py judge, last_close use near 283). The accept refusal reads only the last closing event. Run C: prepare, dispatch, accept t-9 -> re-prepare refused (control); a late `reject` t-9 (written and shown by K17) -> `dispatch.py new --task t-9` exit 0, `t-9@l1 PREPARED`. Accepted work reopened. Smallest fix: refuse prepare/dispatch when any `accept` line names the task (COORDINATOR Acceptance: never a reopening); one row: accept, late reject, re-prepare -> refused.

N3 (fix in this round, not merge-blocking alone: no nested worktree in `git worktree list` today; dispatch.py rel_owns). `next(b for b in bases if inside(b, path))` takes the root first, so a worktree nested inside the root stores its prefix: run B gives `"owns": [".claude/worktrees/w1/forge/x.py"]`, which never relates to `forge/x.py` in held_by. Smallest fix: the longest matching base, `max((b for b in bases if inside(b, path)), key=len, default=None)`; one parameter row.

N4 (fix in this round; dispatch.py worktrees 56-62, problems 128). Second reader of `git worktree list --porcelain` beside session_start.py worktree_blocks + tree_roots, which return the same `[root] + paths` and mark a git failure (`(worktree roots not read)`); dispatch's returns `[root]` silently. Reuse now is a cross-owner import of a hook (t-2135's file), so: in this round print `worktrees not read: <why>` when git fails, and compute bases once in check() and pass them to problems (one git call per new as the commit claims; problems back to 19). Convergence (one home in journal.py beside linked_worktree, session_start folding onto it): proposed as a scope add to L-50, owner the Lead -- the decision is the Lead's.

N5 (fix in this round; dispatch_line.py body 107-111). Every _io.journal failure is told "likely the id is not prepared or is closed" with the door "prepare it: dispatch.py new". Traced: payload with no session_id -> _io.journal returns False before running journal.py -> the Lead is told to prepare an id; the real cause is the missing session, and test_no_session_id_gives_no_line checks stderr only. Smallest fix: the hook holds the payload, so `if not isinstance(session_id, str) or not session_id: tell("no session id in the hook payload")` before the call; the hedge stays for the rest until L-50 returns the cause (as the Lead decided).

N6 (note with a node; journal.py TID, dispatch_line.py TASK). Two id boundaries: `(?<![A-Za-z0-9-])t-(\d+)` and `(?<![\w-])t-\d+\b`. Every id the hook launches is counted by the issuer (journal's is the weaker lookbehind and has no trailing \b), so the drift errs high, the card's direction. Reuse is not forced in this round (the hook compiles TASK before the role table load by design, G1); proposed as a scope add to L-50 (one constant in journal.py), owner the Lead.

N7 (fix in the fix commit's message, non-blocking). Name the AR-n the diff touches (round 1's architecture line, unanswered).

## Seam and class notes

- dispatch_line.tell gains `door` with the old text as default: additive, the other callers unchanged.
- The hook's `res is not True and res is not None` reads today's bool and L-50's planned `None | why` alike: right for both forms.
- Crap split if CI reds: judge -> one helper for the three prepare/dispatch refusals (st None, accepted, not st); problems -> N4's bases parameter.
- test_token_tools.py ran 43.65 s under the runner for m1 and passed 60 s twice for m2/m3 (machine load); the CI part budget is 60 s: measured, no finding.

## Spot-checks

- The Lead's real flow (dispatch edge): `dispatch.py --root <main> new ... --owns forge/tools/x.py forge/tests/test_x.py --worktree-base <dir>` -> header owns `<dir>/t-9/forge/...`, `ok`, one prepare line in the main journal with repo-relative owns; `git worktree add <dir>/t-9 -b w/t-9`; `journal.py --event dispatch --task t-9` exit 0; `open` -> `t-9@lead1`. Works.
- A worktree root is refused before an id is issued (row test_owns_of_a_worktree_builder: no `task:` line, journal length 2): read in the row.
- Builder's "m1, m2 killed": not re-run (my three runs are other mutants); consistent with the two new rows read.
- Base complexities (crap_ratchet.function_rows): 4453ff8 write 42, main 25, new 28, problems 19; 90b1d68 judge 20, problems 20, prepared 17, issue 18, write 14.
- CRLF kept in all six files (CR count = line count at head).

## Trail

- Read: d-2133g, d-2133f, round 1 verdict, the fix diff whole, journal.py 55-292, dispatch.py 74-162, dispatch_line.py 60-121, _io.journal, session_start.py worktree_blocks / tree_roots / git_out, crap_ratchet.py header, own(), coverage_of, write_rc (patch = subprocess), L-50 in forge/worklist.yaml.
- DoD re-run, `python -B -m pytest forge/tests/test_token_tools.py forge/tests/test_dispatch_line.py -q`: `191 passed in 60.16s (0:01:00)`.
- m1 journal.py `close[4]["event"] == "accept":` -> `== "acceptX":`: `1 failed, 172 passed in 43.65s`, FAILED test_prepare_then_dispatch_flow (assertion), sha256 23cac74e... equal=True, `outcome: killed`.
- m2 journal.py TID -> `re.compile(r"t-(\d+)")`: `timed out after 60 s`, sha256 23cac74e... equal=True, `outcome: invalid`.
- m3 dispatch.py worktrees `[root] if r.returncode else` -> `[root] if True else`: `timed out after 60 s`, sha256 7d4984ca... equal=True, `outcome: invalid`.
- `git status --porcelain` empty before m1 and after m3.
- Run A (scratchpad t2133g-flow, git repo + worktree): outputs quoted in N1 and Spot-checks; control (t2133g-ctl): `owns held: t-9@lead1 (forge/tools/x.py)`.
- Run B (t2133g-ctl/n, worktree at n/.claude/worktrees/w1): prepare line `"owns": [".claude/worktrees/w1/forge/x.py"]`.
- Run C (t2133g-late): `t-9 is accepted: accepted work is never reopened ...`; late reject `already closed by l1.jsonl:3: ok`; then re-prepare exit 0, `t-9@l1 PREPARED 0 min`.
- `git -C C:/QAFactory/forge2-repo worktree list`: 19 entries, none inside the main checkout.
