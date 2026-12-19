# Plan re-review: piece 3 fix-round draft (PR 101 split)

task: t-10319PGG; critic. Changed lines only: `git diff 5c9cf65b a0c60f42 -- forge/specs/20261215-pr101-piece3-fix-draft.md`. Tree /home/user/wt/piece3-squash at 94e64dcf, status clean, read only. These are proposals; acceptance is the Lead's.

## Verdict lines

overall: blocker -- failure_class: spec. 4 blocking findings remain (8, 9, N1, N2), each a one-clause text fix.
1: fixed (section 4 DoDs, D owns exit_cli.go and runs go_checks). A sibling is left in B test 4 (N1).
2: fixed in D trace.go (the skip becomes `row.Stage == r.Stage`). Its killing row kills nothing (N2).
3: fixed (counts). The new test row contradicts it (N2).
4: fixed (A's closed pair list, edge and test 1).
5: fixed (Add and Revise skip enter, plus a Revise row). editable() only walks d.Stages, which is empty on a free record, so the skip loses no guard. Stale calls no enter.
6: fixed (C record_cli.go door).
7: fixed (C edges, test 5, F-f). Non-blocking edge: N6.
8: not fixed -- blocks. The guard is keyed on `empty`, but empty-outcomes rows are `{"kind","section","words"}`. My finding 8 had the same wrong key. As written, the test row is refused only as an unknown field (DecodeJSON). The real hole, `{"kind":"never","section":"requirements",...}`, is then accepted, and EmptyAllowed("requirements","never") returns true, against F-d/P23. Fix (B schema.go and test 3): refuse a `kind` value `never`. Refuse a row with both `kind` and `never`, and a section that has both a never row and an empty row. Test each with `kind`.
9: not fixed -- blocks. Pattern 1 also matches empty literals: rows/assignments.go:77 `a.Stage == ""`. No node owns that file. C's own free-record code needs `stage == ""` checks, so the check cannot reach 0. Fix: end both patterns with `"[^"]`. Measured: with that change, all 15 remaining hits are in lines that B, C and D delete or rewrite (validPair, local_late, local_route, checkHeader, storyRoute, trace.go), plus 3 note hits in D. The control hits 9.
10: fixed (section 3 table).
11: fixed. L-457PGG is open, with executor "the piece 6 fix round", and the revision refusal names its door ("save the rework at a new path"). Non-blocking: section 5 should cite L-457PGG by id.
12: fixed. (a) E exports HookTable, B calls it, and E comes before B. (b) ReadIndex goes to A, LoadWithPatterns to E, and the project_test fixture to C. Non-blocking: N4.
13: fixed. `deadcode -test ./cmd/factory` reaches testpkg through C's project_test fixture.
14: fixed. ebb916e1 is a commit, and the symbol list is in section 13.
15: fixed. `grep -c W-550CZK forge/owner-words.yaml` on 94e64dcf gives 2.
16: fixed (E edge and test 3; top-level free_route).
17: fixed (A pair list).
18: fixed (Routes only). Non-blocking: N5.
seams: fit_with_fixes. One writer per file holds across A, E, B, C, D (owns compared line by line). The import order compiles: host_adapter gains only pages_check, and rows already imports host_adapter, so there is no cycle. Seam note: C's cmd rows run in D's DoD, so a red C row there goes back to C, not to D.
section 13 decisions: sound. Routes as the one API fits One action. The kept revision refusal names a door (Refusals and doors). The reader copies have owners.
ONE ROAD: fit_with_fixes (9).
factory node: fit. No project differs / free agent line changed except C's, which cites W-570PGG, now on main.
VARIETY: fit_with_fixes (N4, N5, N6).
DUPLICATION AND CONSISTENCY: fit. No second reader is added. HookTable replaces the raw read.
CODE QUALITY: fit -- this is a plan.
TESTS: fit_with_fixes (8, N2, N3).
class completeness: walked the readers of hook-points.yaml (rows/package.go, walk_test.go, mechanisms.json) and empty-outcomes.yaml (rows/package.go, record/contract.go and fields.go, walk_test.go, record_test.go, mechanisms.json). Also walked the callers of enter, rows.Load and the removed record symbols, and every DoD's imports.
probe: none -- plan gate.

## New findings

N1. **B test 4 runs cmd before it compiles (blocks).** `go -C factory run ./cmd/factory rows walk` is B's witness. cmd imports exit_check, which calls SupportedPilot until D, and record, which calls rows.Load until C. Fix: move B test 4 into D's DoD, as was done for C's cmd rows. Section 4 still says "rows.Load's new signature"; make it "rows.Load gone".

N2. **D test 4 (blocks).** (a) index() now counts tests-stage results, so requireResults sees CHK-1.1's result whichever way priorResults' skip runs. The row passes under the inverted mutant. Fix: the killing row is a tests-stage result with a gap (no link to the obligation), checked at the final stage. The expected result is that the gap note appears. (b) "resultGap flags a count above 1" flags every row of the key, so two results give two notes, not "one resultGap". Fix: expect a note on each duplicate.

N3. **walk_test.go "wrong fallback" row (fix, does not block).** The row replaces `"floor":"X5"` with `"other"` and expects a hook-points.yaml finding. After E drops `floors`, a nonblank "other" is valid, so B's DoD goes red. B owns the file. Fix: B rewrites the row as a required outward_write with `on_hook_failure` open (F-g).

N4. **PackageData absent for the new callers (fix, does not block).** PackageData returns (false, nil) for an absent file. ReadIndex and LoadWithPatterns return errors today. If found is ignored, ReadIndex returns an empty Index silently. Fix: in A and E, found=false returns the caller's existing missing-file error, with one row in each.

N5. **Pieces 4-7 form `Routes(root)[route]` (fix, does not block).** A missing key returns nil stages silently, but the route must be refused. Fix: write it as a comma-ok lookup whose refusal names routes.yaml.

N6. **F-f edge (fix, does not block).** FACTORY_STORY present but empty: decide refused as a launch marker, which matches LaunchField's comment.

N7. **Size (does not block).** The draft is 44,949 bytes, over the 40,000-byte draft cap (5c9cf65b: 39,808). Fix: shorten the piece 6 carrier paragraph to a pointer to L-457PGG, which already holds it.

## Spot-checks
- exit_cli.go:28 `!local.InLaunch()` holds the exit_check guard, and InLaunch includes FACTORY_STORY. operatorProject's one user is the record command (main.go).
- 94e64dcf differs from 895ce1a0 in factory/ only in RULES.md and craft/bug.md, so the code is the same.

## Trail
Read: the draft diff; my review t-10318PGG; worklist L-457PGG and L-450PGG. In the tree: trace.go (whole); pause.go enter/editable; edit.go Add/Revise/revision/Stale; story.go EmptyAllowed; empty-outcomes.yaml; adapter.go CheckHookTable; rows/package.go, walk.go, walk_data.go validPair, rows.go Load/readStory; walk_test.go table; project.go operatorProject; local/caller.go; pages_check.go ReadIndex; secret_rows.go LoadWithPatterns; go_checks.py dead.
Ran: import lists per package. Pattern 1 and pattern 2 over the non-test files of rows, record and exit_check: 16 + 3 hits, 1 of them empty. With `"[^"]`: 15. Control on 895ce1a0 trace.go: 9. Literal sites the new pattern misses: all are section names, sentinels, or lines B deletes. Ran `merge-base`/`branch --contains` for 94e64dcf (on w/piece3-squash, parent d536c9f5 = origin/main), `git cat-file -t ebb916e1`, and `wc -c` on both draft versions.
