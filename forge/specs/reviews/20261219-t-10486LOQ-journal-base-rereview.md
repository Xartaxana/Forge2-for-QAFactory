# Re-review t-10501LOQ of t-10486LOQ fix round 2 (ee2f2ae4..6d63e402 on w/t-10486LOQ)

L-445PGG cut point: blocker -- the card's case is clean (W1), but the code takes the oldest reflog line whatever it is. It never reads the `branch: Created from` entry the edge names, so when the creation entry is gone or is not a cut, the owns line lists too few paths and says nothing (N1). failure_class: capability
builder's deviation (cut point already in origin/main keeps "against origin/main"): fit -- it never lists a path that is not the task's. It misses only paths of the task that are already in origin/main (W3: a landed round-1 path is not listed in round 2). It also leaves out main's commits merged into the branch, which a diff against the cut point would list.
L-464WAS all problems at once: fit -- F2 and F3 are fixed (spot-checks)
F1: fixed in substance -- reflog cut point, prepare base and dispatch.cut_base removed; N1 is still open in the same function
F2: fixed -- dispatch.refusal, dispatch.new, journal.write and judge go through words.refusal_text
F3: fixed -- (a) vet_fields, (b) write_problems and form_problems, (c) new 2 > 1, (d) check exits 2 with the missing parts named
F4: fixed for accept (one load before the lock, one changed()) -- a new unread load on every other event (N2)
F5: fixed in the owns -- one line with the reason; the COORDINATOR.md Acceptance residual has no node yet (N4)
F6: fixed where git fails -- `cannot say: <why>`; W8 shows that git hides a missing reflog object and does not fail (N1)
F7: gone with the prepare base
tests (Q5): fit_with_fixes -- T1 is fixed: the row's cut point comes from git's own reflog, not from a hand-written field. There is no row for N1 (a reflog with no creation entry) and none for F6 (N3).
DUPLICATION AND CONSISTENCY: fit -- none found: grep `join(bad|"%s\n%s"|raise Refused("\n` over journal.py and dispatch.py finds only `"; ".join` journal-state texts (360, 487, 667) and the `read` listing (792). Positive control: the same grep finds journal.py:360. Only one `cut_*` name is left (cut_point).
CODE QUALITY: blocker -- N2: an unread full journal load on every non-accept write, and a comment that says one ancestry run where there are two
VARIETY: fit_with_fixes -- N1: an unknown cut point becomes a silent under-list. It is a warning line only and no stage stops.
one road: fit -- one reader of the cut point (journal.cut_point via changed). No language, project or case branch.
factory node: n/a -- forge tooling
AR-n naming: fit_with_fixes -- commit 6d63e402 names no AR-n again (`axis 1: covered` only), but dispatch.py new cites AR-9 for the '.' owns rule. Not blocking.
similar:/friction: not checked -- the builder report and its DoD tails are not attached to this dispatch (request)
class completeness: walked the oldest-reflog-entry surface: creation entry present (W1), removed (row 2, W6 fully expired), pruned with later entries kept (W7), an object git skips (W8), a branch made from its own remote tip (W5), main merged into the branch (W4), cut point landed in origin/main (W2, W3). Refusal side: every Refused/print site of write, judge, vet_fields, form_problems, new and check.
probe: none -- the one runner with --root, forge/tools/mutate_once.py, runs `go test` only (add_argument --package, --test: Go). No Python runner exists (tool: none yet).

## Findings

N1 (blocks; F1 edge as written; failure_class capability). journal.py cut_point runs `git reflog show --format=%H refs/heads/w/<task>`, takes `shas[-1]` and checks only that the branch contains it. The edge names "the worktree add -b entry 'branch: Created from ...'". The subject is never read, so whatever line comes last is taken as the cut:
- W7: the creation entry is pruned and later entries stay. Oldest is `commit: fix.py`, so the label says "its cut point cef439c62" and fix.py drops out of the check.
- W8: the creation entry's object is missing. git skips the entry silently (rc 0), so the oldest is the tip: `owns check against its cut point 1b434632f: no changed path`.
- W5: `git branch w/t-B origin/w/t-B` gives `branch: Created from refs/remotes/origin/w/t-B`, the task's own tip: `no changed path`, while `origin/main...w/t-B` lists fix.py and other.py.

Before the diff, all three listed the task's paths. Now an unknown cut point passes as "nothing beyond". Gc expiry (gc.reflogExpire, 90 days) or a fetched task branch is enough to trigger it. Fix: read `--format=%H%x09%gs`. Take the last entry only when its subject starts with `branch: Created from ` and the from-ref does not end in `/w/<task>`. Otherwise fall back: `owns check against origin/main (oldest reflog entry of w/<task> is not its cut: <subject>)`. Add one row: delete the creation line from the reflog file, the same way row 2 deletes the file.

N2 (fix before merge, code quality). journal.py:709 `loaded = load(a.root)` now runs on every event. Only accept reads it (witness, owns_line), so dispatch, return, note and the held prepare each pay one extra full journal read outside the lock (0.04 s on the main journal: 6724 entries, 3.2M; command in Trail). Before the diff this load happened on accept only. Fix: load inside `if a.event == "accept"`. journal.py:712's comment "one ancestry run per accept" is also wrong: changed() runs `merge-base --is-ancestor` twice (cut_point, then against origin/main). Say "one changed() per accept".

N3 (tests, not blocking). F6 has no row, as the builder notes. W8 shows the reflog side cannot reach it, because git skips the missing object. It is reachable only through a timeout or a git failure, so a row would pin a mock: dropping it is acceptable, and that answers "no row for F6". The N1 row is part of N1's fix. Volume (TESTING rule 5): added lines are 72 test to 143 code; net lines are 71 to 66 (`git diff --numstat 5859fb64..6d63e402`). The rule does not say which count it means. Every row is one the brief asked for, so I name nothing to cut; the Lead decides which count applies.

N4 (residual, proposed node). forge/COORDINATOR.md Acceptance still says `git diff --name-only main...w/<task>`. The code now diffs against the cut point. Proposed node: owner the Lead (COORDINATOR.md is the Lead's file); the Lead issues the id. This line is not a message for someone to pass on.

## Seam and class notes
- W4 (not blocking, the non-deviation side). A branch cut from a piece, with origin/main merged in afterwards, lists main's paths as beyond the owns (`logs/journal/o.jsonl, mainonly.py`). Before the diff it listed the piece. Both outputs are wrong, but this one is new. COORDINATOR (3) cuts branches from pushed main or w/merge-<date> and has no merge-in step, so I name it and do not block.
- journal.py now needs words.py beside it on the refusal path (a late import outside the try in write and judge). forge/tests/test_hooks.py:99 mkroot copies journal.py alone. That is harmless while those worlds write no refused line, and CI (not pushed yet) will show it.
- write_problems: `session = check() or session` keeps the session only because main_root returns None. Correct today.
- extra_fields: `base` is gone. Old prepare lines with `base` are only read through `o.get`, and no reader is left: grep `"base"` over journal.py and dispatch.py at 6d63e402 gives 0 hits. Positive control: the same grep on journal.py at ee2f2ae4 gives 2.

## Spot-checks
- F3(c) (my run, temp root): `--role nobody --owns ""` gives `2 problems in one call` (role and empty entry), exit 2. `--non-goals "n<NL>m" --owns "" --card NO-SUCH-CARD` gives 3 problems, exit 2. `--owns ./ --owns a` with valid flags gives a single line, exit 1.
- W1, the card's case through `git worktree add -b`: `owns check against its cut point 29a3a8448: nothing beyond the owns`. Its reflog reads `branch: Created from w/t-A`.
- W2: piece landed and pushed gives `against origin/main: nothing beyond the owns`. W3: round 1's extra.py landed, round 2 lists only fix2.py.
- Cyrillic in the fix diff: 0 (control on a 4-letter Cyrillic word: 4). CR count: 0 in all four files.

## Trail
- Read: both briefs, the earlier verdict, diff ee2f2ae4..6d63e402 (4 files, numstat 9/2, 25/19, 25/32, 79/57), journal.py git_rc, load, main_root, write; words.py refusal_text; dispatch.py carry_line; TESTING.md rule 5; COORDINATOR.md (3) and Acceptance; mutate_once.py args.
- `git status --porcelain` in /home/user/wt/t-10486LOQ: empty before the walks. The walks ran in scratchpad/t-10501LOQ-1 (walk.py, walk2.py, walk3.py: temp repos importing the worktree's journal.py).
- Load timing: `journal.load('/home/user/Forge2-for-QAFactory')` gives `6724 0.04 s`. `du -sh logs/journal` gives 3.2M.
- DoD control: `python -B -m pytest forge/tests/test_journal_dispatch.py -q -k 'owns or cut or reflog'` gives `2 passed, 2 deselected in 0.83s`.
