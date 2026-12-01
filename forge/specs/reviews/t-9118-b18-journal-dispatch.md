# Code review of card B18 (journal half, dispatch half, seam round) on w/t-9118 (head 65a7947)

verdict: blocker -- 4 blocking findings (F1-F4); failure_class: capability (F1: the dispatch said to keep the Lead's wrapper working and named mkdispatch.py; F2: the card's own invariant "a builder accept never passes for want of a role")

## Verdict lines

- (a) WITNESS: blocker -- F2 (three unknowns turn into a pass with no witness), F4 (lock order unguarded: mutant m2 survived); the run, tree, head, red-run refusal, prunable refusal and bounds work (byte-copy probe below)
- (b) CAUSE: fit -- four words, required on reject, refused elsewhere (vet_fields); K2 row present
- (c) REJECTS PER TASK: fit_with_fixes -- F2 (iii) sibling: a later critic prepare relabels an unread builder dispatch, so its reject is not counted (journal.py scan, `prep` dict)
- (d) DISPATCH PATHS: blocker -- F1 (every Lead dispatch whose given entry is prose with a slash is refused through `new`)
- (e) HELD OWNS: fit_with_fixes -- F6 (label), F7 (the card's no-owns line), F9 (second in-main form); component compare, `(new)` strip, same task, incomplete and git-failed refusals all hold (m3, m4 killed)
- (f) DUTIES LINE: fit -- DUTIES equals the card's text character for character; NAMES after `test`; `missing: duties` row
- K1: fit_with_fixes -- F2
- K2: fit
- K3: fit (row test_reject_cause_and_builder_reject_count); F2 (iii) is its sibling axis
- K4: blocker -- F1: the card's own example `C:/x/spec.md -- the frame` passes `check` on unquoted text but is refused through `new`, which backticks it
- K5: fit
- K6: fit
- K7: fit -- verified on a byte copy: tree = the linked worktree of w/t-9119, head = its HEAD
- deviation J1 (DoD compare takes the first backticked span): fit_with_fixes -- F5: the code anchors at the start (`re.match`), not the first span
- deviation J2 (tail stored as one string): fit -- the card says "the tail", K1 asks only for it
- deviation J3 (non-git root refused): fit -- the card: `git worktree list` failing -> refused
- deviation J4 (late rejects pass `--cause`, flow dispatches `role:critic`): fit -- forced by (b) and by (a)'s unread-role rule
- deviation D1 (200 cap counts given and owns together): fit -- the card says "path entries" of both headers; rows 1+199 / 1+200
- deviation D2 (a reject-closed task held like an accepted one): fit_with_fixes -- holding is right (the card's refused-check edge implies a closed task with a branch holds), the printed word `accepted` is false for it: F6
- deviation D3 (in_main by `rev-list -n1 <branch> ^refs/heads/main`): fit_with_fixes -- equal to `merge-base --is-ancestor` (the branch is an ancestor iff nothing is reachable from it but not from main); second form of B17's test: F9
- deviation D4 (a non-git root holds nothing): fit -- no `w/<task>` branch can exist there
- deviation D5 (dispatch.py docstring silent on B18): fit_with_fixes -- F8
- seam S1 (test_journal_first_issue row 2): fit_with_fixes -- F11: the id read from a broken line is still covered (`task: t-81`); the label `from journal` on a broken line is truly unreachable at any door (a broken line refuses `new` before a prepare is written, and journal.py refuses `prepare` unless held), but `from journal` on a complete line is reachable and no row asserts it any more
- TESTS (Q5): fit_with_fixes -- F4 (survived mutant), F10 (two tables, 16.9 s), F11; expected values cite the card; test lines 229 added vs code lines 261 added (`git diff --numstat main...w/t-9118`)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F9 (in_main vs forge/hooks/session_start.py::tree_state); trim.py main now calls trim_lines/read_lines (one trimmer, good); entry() replaces problems()' own backtick strip (no second tokenizer); refusal texts and the path resolver (rel_owns) reused
- CODE QUALITY: blocker -- F3 (complexity over 15), F12
- ONE ROAD: fit -- none found: grepped for language, project or runner names in the diff; `refs/heads/main` is the card's and B17's own form
- VARIETY: blocker -- F2 is the variety finding (an unknown role or an incomplete journal becomes a pass); held owns on an unknown refuses with a door, as the card decides
- ARCHITECTURE: fit_with_fixes -- the commits name no AR-n: AR-14 (one writer: the witness goes through journal.write, kept), AR-9 (each refusal names a door; F1's door "write the absolute path" is false when the cause is the tool's own quoting), AR-20 (the forge_code ceiling, D-19, non-goal); name them in the fix commit
- class completeness: walked the role-of-a-dispatch axis (note, latest prepare, no dispatch line, broken line) for both readers (witness window, reject count); the entry-reading axis for given and owns in `check` and in `new` (backticked whole, inner backticks, ` (new)`, URL, spaces); the held axis (open, accepted, rejected, merged, absent branch, no repo)
- similar: the builders named trim_lines as the one trimmer -- true; in_main is a second in-main test (F9), not named as similar
- friction: the dispatch asks four mutants, the critic card caps at three per verdict: ran four (the dispatch is this task's DoD); there is no `--root` mutant runner in forge 2, so a byte-copy runner of my own was used (t-9118-3/mut.py)

## Findings

F1 (blocking). forge/tools/dispatch.py entry() with header(). `new` writes every spaced entry as `` `<entry>` `` (header), and entry() then judges the backticked text: the whole prose, or the prose up to its first inner backtick. Any slash makes it a path that does not exist. Input: given `the spec: forge/specs/x.md heading `### B18`` -> `given missing: the spec: forge/specs/x.md heading  -- write the absolute path, or prose without a slash`, exit 1. BOTH WORLDS probe 3: all 7 of the Lead's spec files replayed are refused. The rows test `check` on unquoted text only, never `new`. Smallest fix: in entry(), an entry wholly wrapped in one pair of backticks is unwrapped; owns keep the whole text (` (new)` stripped); a given keeps the whole text when it exists under the root, else its first whitespace-free word. Add one row through `new` with a prose given that holds a path and an inner backtick. With this fix patched in, all 7 replays print `ok` (probe3fix.py).

F2 (blocking). forge/tools/journal.py scan()/witness(). Three ways an accept of a builder task is written without a witness, all byte-copy probes, exit 0:
(i) a broken journal line (the builder's dispatch line unparsable): witness reads only parsable lines, finds no builder, writes `{"task": "t-5", "event": "accept", ...}` with no witness;
(ii) a builder prepare and no dispatch line (the hook did not fire): written (t-6). The card's edge: "dispatch notes unparsable or absent -> role unknown -> --run required";
(iii) a dispatch note with no `role:` (63 of 214 live dispatch notes have none) takes the task's LATEST prepare anywhere in the journal (`prep` is built over all lines first), so a critic re-prepare after the builder's return relabels the builder dispatch as `critic`: the accept is written (t-7). The same relabel drops that builder reject from (c)'s count.
Smallest fix: in scan(), take the role from the latest prepare at or before the dispatch (build `prep` in the loop); count a builder prepare since the last accept with no later dispatch as a builder entry of the window; in witness(), with no `--run`, refuse when load() reports bad lines (`--run is required: journal incomplete`). One row for each of (i)-(iii).

F3 (blocking, code quality). Complexity over the dispatch's limit 15, measured by forge/tools/crap_ratchet.py own(): journal.py vet_fields 19 (main 13), write 16 (main 14); dispatch.py held_by 20 (new), prepared 19 (main 17), reach 16 (new). Smallest fix: split vet_fields' B18 checks into vet_b18(a); held_by's collect and judge loops into two functions; reach's per-entry judgment into one function; prepared's held block into a helper.

F4 (blocking, tests). Mutant m2 (the witness run moved under the journal lock) survives the whole of both files, 213 passed. The lock order is load-bearing (a long DoD run would block every writer). Smallest fix: one row in test_accept_witness whose `--run` takes the journal lock itself (for example a python -c that runs journal.py `--event refuse` for another task and must exit 0 within a second), killed by m2.

F5 (non-blocking). journal.py dod_command: `re.match(r"\s*`...`")` reads a span only at the start; dod `tests green: `pytest x`` compares the whole prose and always prints `run differs`. The builder reported "the first backticked span". Fix: `re.search`.

F6 (non-blocking). dispatch.py held_by prints `accepted, not in main` for a task closed by a reject (live: t-2123, t-2126). Propose `closed, not in main`, or the closing event's word; the card's text is the Lead's to amend.

F7 (non-blocking). The card's edge line `held owns: <n> open dispatches carry no owns` is not built and not named as a deviation; a prepare without owns (write() drops an empty list) is skipped silently. Fix: print it, or the Lead records it void under D-4.

F8 (non-blocking). dispatch.py module docstring does not describe B18 (paths, held owns, duties), owed by the builder.

F9 (non-blocking). dispatch.py in_main is a second in-main test beside forge/hooks/session_start.py tree_state (`merge-base --is-ancestor`, B17); the card says "B17's in-main test". Proposed node for the Lead to open: one in-main helper in journal.py used by both, owner the Lead, after t-9117 (session_start.py's writer) lands.

F10 (non-blocking, tests). forge/tests/test_dispatch_paths.py, a new file, holds two parameterised tables (test_held_owns, test_paths) and runs 16.9 s (budget 10 s). Fix: move test_paths' seven rows (no git) into test_token_tools.py's test_dispatch_check table; test_held_owns stays.

F11 (non-blocking, tests). Restore the `from journal` label: add row `(10, 81, 50, 0, ['"task": "t-82"', "largest t-81 from journal"])` (the fixture writes a complete line when jour != 80).

F12 (non-blocking). witness() Popen inherits stdin: a run that reads stdin waits on the caller's stdin (estimate, not verified); fix `stdin=subprocess.DEVNULL`. A Windows run stores `\r` at line ends (probe tail `err \r`); trim at read is cosmetic.

## BOTH WORLDS (read only on C:/QAFactory/forge2-repo, branch functions imported)

(1) journal complete: `journal.load` over the 4 live files (01a21dac..., 0e4776ae..., 90d4afc4..., git-hooks.jsonl): 417 entries, bad 0; no prepare carries a non-list owns. After the merge `new` is not refused today; any one broken line in any of them (git-hooks.jsonl included) refuses every `new` until it is mended by hand.
(2) closed tasks held as `accepted, not in main` (branch exists, `rev-list --count w/<t> ^main` > 0, local main = origin/main = 7541695): t-2122 (accept; 13 commits) owns forge/tools/band.py, forge/tests/test_band.py, forge/specs/reviews/t-2122-b12-cost-band-6.md; t-2123 (reject; 13) owns forge/specs/20261126-forge2-light-factory-spec-part6.md, forge/specs/reviews/t-2123-b15-card-amendment-plan-2.md; t-2126 (reject; 7) owns measure/tools/seeded.py, forge/tests/test_seeded.py, forge/specs/20261125-forge2-light-factory-spec-part2b.md, measure/seeded/EXAMS.md, measure/seeded/arms.yaml, forge/specs/reviews/t-2126-seeded-repeat-cleanup-3.md. t-2123 and t-2126 are also open again (re-prepared), so they hold as `open` anyway. Open now: t-2123, t-2126, t-9117, t-9118, t-9119, t-9121, t-9123.
(3) mkdispatch.py specs replayed through the branch's header()+check()+held_by(), no write: s-b19, s-2123l, s-b18c, s-b18j, s-b18d, s-b18seam, s-2126j all exit 1, each with 2-5 `given missing: <prose cut at the first inner backtick>` lines (F1). Entries without a slash print `not a path, not checked` (fine); owns marked ` (new)` pass; paths plus words after them in a given are refused (F1). Held lines seen are true (t-9123 holds pre-push, t-9118 journal.py, t-9119 dispatch.py).

Accept on a byte copy (t-9118-3/R, a git repo with the live journals copied, sha256 equal to live; worktree of w/t-9119): no `--run` -> `--run is required`, exit 2; `--run "...exit 3"` -> `refused: the run exited 3`, exit 2, journal sha d9866c8210167157 before and after; green run -> line written with tree = the worktree, head fd35ba7..., stderr merged, control bytes JSON-escaped, `run differs from the dispatched DoD` printed.

## Mutants (byte copy t-9118-3/M = `git archive HEAD forge`; control: 26 passed; restore sha equal to the worktree's after each)

- m1 when-required: `("builder", "?")` -> `("builder",)`: killed by test_accept_witness[evs6] (unread role)
- m2 lock order: witness moved under the lock after judge(): survived, 213 passed (F4)
- m3 component compare -> string prefix: killed by test_held_owns[rows3] (tools2)
- m4 incomplete-journal refusal dropped in prepared(): killed by test_held_owns[rows9]

## Spot-checks

- DoD in the worktree: `python -B -m pytest forge/tests/test_token_tools.py forge/tests/test_dispatch_paths.py -q` -> `213 passed in 120.65s (0:02:00)`
- equivalence of D3: positive control on the live repo, `rev-list --count w/t-2122 ^refs/heads/main` 13 and in_main True
- line endings: trim.py is LF in index and work tree on main too (`git ls-files --eol`), kept; others CRLF in the work tree, kept

## Trail

Read: dispatch d-b18c.txt; s-b18j/s-b18d/s-b18seam.json; part9 `### B18` lines Delivers (a)-(f), amends, keys, edges, test; `git diff main...w/t-9118` of the five files; journal.py load, judge, write; dispatch.py header, prepared; session_start.py tree_state; crap_ratchet.py own. Ran: probe12.py, probe3.py, probe3fix.py, mut.py (all in scratchpad t-9118-3); journal.py accept probes on byte copies R, I, J.
