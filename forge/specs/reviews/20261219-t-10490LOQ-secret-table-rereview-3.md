# Re-review 3 of t-10490LOQ (card L-449PGG, the secret table), fix round 5 -- critic t-10580LOQ

Scope: only the fix diff `git -C /home/user/wt/t-10490LOQ diff 32f69906..0e0a62cb` (commit 0e0a62cb), checked against F14 and F15 of `20261219-t-10490LOQ-secret-table-rereview-2.md` and the L-449PGG ruling in `20261219-architect-queue-2.md`. The two readers still differ on block_regex without a ref. That gap is by design and closes with C4-10/OB-2, so it is not a finding here.

## Verdict lines

factory/tools/secret_rows/secret_rows.go: fit -- F14 is closed. `case "token_regex", "block_regex":` is restored, which is the 459c93ca form. A ref on block_regex is refused by its own branch. The comment names the OB-2 switch as the carrier of the hook's refusal.
factory/tools/secret_rows/secret_rows_test.go: fit_with_fixes -- F15 is closed: "block regex" now expects acceptance, and "ref on a block regex" reaches the new branch. F17(b) is a comment-placement fix and does not block.
forge/hooks/secret_scan.py: fit -- the F14 part is closed. The KINDS comment now says that Go accepts the kind (C4-11) and that the hook refuses it until the OB-2 switch moves the hook to the one parser.
forge/tests/test_hooks.py: fit_with_fixes -- F15 is closed (`br` is dropped). F17(a): the source comment over `bk` still claims that Go refuses it. This does not block.
tests (Q5): fit_with_fixes -- 3 mutants: 2 killed, 1 survived as an equivalent mutant (see the probe). Each remaining row reaches a distinct branch or value. The expected-value sources are F17.
DUPLICATION AND CONSISTENCY: none found -- grepped `block_regex` over factory/*.go: 3 hits, all in the diff (compileRow case, the ref branch, the TestLoad rows). The kind check is reused from the existing switch, and no second reader was added.
CODE QUALITY: fit -- compileRow is 24 lines with nesting at most 2 (switch > if). No dead branch. The new `if row.Kind == "block_regex"` is reachable only from the two-kind case, and it is load-bearing (mutant 1).
VARIETY: fit -- block_regex is a value the spec defines, not an unknown one. The Go reader no longer stops a `secretrows.Load` stage on it. The hook still refuses it with exit 2 and the door, which is the named OB-2 gap and not a silent default.
one road: fit -- no language, project or case is handled outside the shared table. The kind is accepted through the one switch, and the reader gap is carried by the accepted OB-2 readers line (C4-10).
factory node (project differs / free agent): n/a -- this is a fix diff of a forge reader, not a factory node.
architecture: fit_with_fixes -- the diff touches AR-15 (one table, two readers). Commit 0e0a62cb names no AR-n, while 459c93ca and 32f69906 on the same branch name AR-15. No reader is starved: `go test ./tools/rows/` passes. F18 does not block.
class completeness: walked the kind axis (path_glob / token_regex / block_regex / unknown), the ref axis on each kind (absent, null, empty, beside a `secret` group, present), and the test sources on both sides. The neighbours of F17 in the same artifacts are the Go group header at secret_rows_test.go TestLoad ("expected from: secret_scan.py check_row and load_table refuse these too") and the Python group header at test_hooks.py test_table_refused. Both are covered in F17.
overall: fit_with_fixes -- 0 blocking findings (F17 and F18 are both fix before merge, comment or message only, no behaviour). failure_class: n/a.
work list: none outside the diff beyond what rereview-2 already named (F16, the L-449PGG residual node, the C4-10/OB-2 switch).

## Findings

F17 (fix before merge, not blocking; comment text only).
- (a) forge/tests/test_hooks.py, test_table_refused, the header comment "expected from: secret_rows_test.go TestLoad, whose Go reader refuses each of these (t-10490LOQ F2, F9, F12): one answer", over the row `(table(FIX + [_row(id="bk", kind="block_regex")]), "bk")`. After this diff, TestLoad "block regex" expects acceptance (`""`), so the stated source of `bk`'s expected value is false. A reader who follows the comment to TestLoad finds the opposite answer. A later builder could then "restore one answer" by re-refusing the kind in Go, which is the round-4 defect (F14) again. Fix: move `bk` under its own comment, for example "expected from: KINDS; Go accepts it (C4-11), the hook refuses it until the OB-2 switch (C4-10)".
- (b) factory/tools/secret_rows/secret_rows_test.go, TestLoad. The new comment "C4-11 Delivers reads block_regex: accepted without a ref (F14)" sits inside the group headed "expected from: secret_scan.py check_row and load_table refuse these too". The rows that follow it ("null what", "top-level extra key", ...) now read as if they fell under the F14 acceptance comment. Fix: move the "block regex" row and its comment after the refusal rows, for example next to "valid" or "decode disabled".
- Surface: expected-value source comments after a flipped answer. Neighbours walked: the Go group header covering "null ref" and "ref on a block regex" is still true, since Python refuses both. The Python header is false only for `bk`. The secret_scan.py KINDS comment and the secret_rows.go comment are true (see the spot-checks).

F18 (fix at merge, not blocking; commit message). Commit 0e0a62cb changes what the Go reader of the one table accepts (AR-15), but its message names no AR-n. The line "axes: not a mechanism (hook comment and a test row only; no behaviour of the hook changes)" is true for the mechanism path forge/hooks/secret_scan.py. Failure scenario: a search of the history for AR-15 touches misses this behaviour change of the reader. Fix: the merge or squash message names AR-15 (the branch's earlier commits already do).

## Seam and class notes
- The readers of `secretrows.Load` (factory/cmd/factory/project.go, factory/tools/rows/package.go walkOtherTables) have unchanged signatures, and `go test ./tools/rows/` passes. The shipped table holds 0 block_regex rows (positive control: token_regex 11), so no current load changes its answer.
- Go redact runs `matches` over the whole raw text and the decoded views per line (secret_rows.go redact). This matches C4-11 Delivers for block_regex ("over the whole text"; the decoded views per line), so accepting the kind as a text rule is the spec's reading.
- The hook's pre-commit and pre-push behaviour is unchanged: only the comment changed in secret_scan.py.

## Spot-checks
- Ruling, "Go accepts block_regex and refuses only a ref on it": the TestLoad "block regex" row loads, and redact replaces "matchthis" (killed by mutant 2). "ref on a block regex" gives "row 1" (killed by mutant 1). A null ref on block_regex: `row.Ref == nil` holds for JSON null, so it is accepted like an absent ref. This is the same answer token_regex gives in Go; Python refuses the whole kind. That is the by-design gap and not new.
- "The comments name the OB-2 switch truthfully": part3b C4-10's amend lands the `private-key-header` kind change "in the step placing this card's `secret_scan.py.next`", and C4-11 Delivers names `secret_scan.py` as the subcommand's caller (C4-10). Both new comments name that switch. Neither claims that Python scans block_regex.
- Builder's red-before claim: mutant 2 restores the old `case "token_regex":` and fails `TestLoad/block_regex` with "installed table rule did not apply", the same text the hand-back quotes. The claim reproduced.
- Distinct branches: Go "ref on a block regex" reaches the new branch (without it the row would pass: ref "x" compiles, is non-empty, group 0). "block regex" reaches the accept path of the two-kind case. "unknown kind" reaches `default:`. "ref on a path glob" reaches the path_glob case. In Python, `bk` and `k` (kind "word") both reach `r["kind"] not in KINDS`, but they guard different values: only `bk` kills a mutant that adds "block_regex" to KINDS. So `bk` is not a duplicate.
- No Cyrillic in the diff (0) or the commit message (0); the positive control forge/BOOT.md counts 467. CRLF counts are 0 before and 0 after in all 4 files. `gofmt -l factory/tools/secret_rows` prints nothing.

## Probe
- Control: `go test ./tools/secret_rows/ ./tools/rows/` passed, and `git status --porcelain` printed nothing before the first mutant. Each runner call also ran its own green control.
- Mutant 1: in secret_rows.go, `if row.Kind == "block_regex" {` became `if false {`, test TestLoad/ref_on_a_block_regex -> outcome: killed ("expected a safe load error").
- Mutant 2: in secret_rows.go, `case "token_regex", "block_regex":` became `case "token_regex":`, test TestLoad/block_regex -> outcome: killed ("installed table rule did not apply").
- Mutant 3: in secret_rows.go, `row.Kind == "block_regex"` became `row.Kind != "token_regex"`, test TestLoad/ref_on_a_block_regex -> outcome: survived. This is an equivalent mutant: only those two kinds reach that branch, so the two conditions agree. It is not a finding.
- After the probes, `git status --porcelain` printed nothing.

## Trail
- Read: the dispatch header cr-10490-r5.brief.md; the builder dispatch t-10490LOQ-r5.brief.md and hand-back t-10490LOQ-r5.handback.md; rereview-2 (verdict lines, F14, F15, F16, notes); architect-queue-2 section L-449PGG; part3b C4-10 amend and C4-11 Delivers (block_regex lines); secret_rows.go compileRows, compileRow, textRule, redact; secret_rows_test.go TestLoad; test_hooks.py test_table_refused; secret_scan.py KINDS and check_row.
- Ran (worktree /home/user/wt/t-10490LOQ, HEAD 0e0a62cb):
  - `cd factory && go test ./tools/secret_rows/ ./tools/rows/` -> `ok factory/tools/secret_rows`, `ok factory/tools/rows`
  - `python -B -m pytest forge/tests/test_hooks.py -q -k secret` -> `20 passed, 328 deselected in 0.77s`
  - `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10490LOQ --target factory/tools/secret_rows/secret_rows.go --package tools/secret_rows ...`, 3 times (outcomes above)
  - grep `block_regex` over factory/*.go: 3 hits; over factory/data/secret-patterns.yaml: 0 (control token_regex: 11)
- Not run (CI's layer): ratchets, go_checks crap and cognitive (the builder reported 0 crap findings and 2 cognitive "type errors" warnings, which the Lead measured on main too), universality.
