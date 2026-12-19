# t-10495LOQ critic: review of t-10490LOQ (secret table /2, three Go rules moved), 5859fb64..7b621f48

factory/data/secret-patterns.yaml: fit -- jwt, bearer-token, auth-header patterns and the auth-header `ref` are byte-equal to the deleted Go rules and refHeader (cmp.py)
factory/tools/secret_rows/secret_rows.go: blocker -- F1 dead refHeader plus an unmarked second copy of varRef; F2 the Go reader accepts a `ref` on a path_glob row that the Python reader refuses
forge/hooks/secret_scan.py: fit_with_fixes -- F3, F4 (non-blocking)
factory/tools/secret_rows/secret_rows_test.go: fit_with_fixes -- the TestLoad row for F2 (blocking, part of F2)
forge/tests/test_hooks.py: fit
factory/tools/rows/walk_test.go: fit -- the one literal now mutates /2; `go test ./tools/rows/` is green
overall: blocker -- 2 blocking findings (F1, F2); failure_class: capability
tests (Q5): fit -- 3 Go mutants, 3 killed (probe lines below). Expected values come from L-449PGG and the TestRedact rows the Python test names. TestRedact loads the real table (`../..`), so its existing authorization, cookie, bearer, JWT overlap and ref header rows now check the moved rules through the table. No duplicate row, no new file, one world per test. The Python side was not probed because the runner only takes Go; I traced is_ref instead: with is_ref always False, the `Bearer ${TOKEN}` and `$TOKEN` spared rows fail.
DUPLICATION AND CONSISTENCY: F1 (refHeader/varRef against the table `ref`); F4 (SCHEMA constant against the hard-coded message). I grepped the tokenizer, the refusal-text builder and the path resolver: the diff does not touch them.
CODE QUALITY: F1 (an unread var). Touched functions: compileRow is 16 lines, check_row 17, is_ref 6, nesting at most 2. Nothing over 60 lines or 3 levels.
one road: fit -- the shapes now reach both readers through one data row. The five code rules stay outside the table on the Lead's non-goal (carrier: c6 brief `non-goals`), named here as a staying exclusion. Residual: proposed node below.
factory node: fit -- commit 48dd400e carries `project differs: n/a -- ... person writer (L-450PGG)` and `free agent: not worse`. For the factory both hold, because the Go rules are byte-equal.
VARIETY: fit -- no new block. An unknown schema or kind is refused by both readers with the existing "restore" door (frame 6 closed point, pre-existing). An absent `ref` spares nothing (the safe direction).
architecture: AR-15 (one secret table for both hooks) is touched. Producer (the table) and both readers were walked with positive controls: TestRedact through the real table, and test_secret_moved_rules_python plus my ctl.py through `ss.load_table`. Not named in the commit: F6.
ratchet rows: none added or raised (the diff touches no baseline file).
class completeness: surface = table validation by two readers. Walked: ref on path_glob (F2), empty ref (F2), ref on a named-group row (F2), unknown key (pre-existing divergence, 5859fb64), non-string ref (both refuse), bad ref (both refuse, tested both sides), /1 schema (both refuse, tested both sides). Second surface = RE2 vs Python re dialect: \s and \b (F3). Siblings: no other secret-like MustCompile in factory/tools, and no other bearer/eyJ holder in factory, forge/hooks or forge/tools.
probe: 3 runs of forge/tools/mutate_once.py --root /home/user/wt/t-10490LOQ, each with its own green control, git status empty before and after: (1) `if row.Ref != "" {` -> `if false && row.Ref != "" {`, TestRedact/ref_header: killed; (2) `compiled.pattern != nil && err == nil` -> `compiled.pattern != nil`, TestLoad/invalid_ref: killed; (3) schema check also accepting /1, TestLoad/unsupported_schema: killed.

## Findings

F1 (blocks merge; secret_rows.go:38, :34; secret-patterns.yaml auth-header `ref`). After the move, `refHeader` (secret_rows.go:38) has no reader: `grep -rn refHeader factory/` returns only its definition. The table's `ref` is byte-equal to refHeader+varRef. `varRef` (:34) still serves refValue for the two code rules, so the reference forms now exist twice, and nothing links the copies. A failure scenario: a new form added to varRef (say `env.X`) spares JSON and name=value values but not header values. Fix: delete :38. Then make the duplication visible: a comment at varRef naming the table copy, or a TestRedact row such as `Authorization: Bearer %DB%` next to `password: %DB%` so both forms are checked side by side.

F2 (blocks merge; secret_rows.go:147-155, secret_rows_test.go TestLoad). On `{"id":"g","kind":"path_glob","pattern":"a","what":"w","ref":"x"}`, Go Load accepts the table, because the path_glob branch never reads Ref. Python load_table refuses it (test_hooks row `g`). The edge in this dispatch says "ref on a path_glob row is refused", so one table gets two validity answers. Same class, fixed in the same round:
- `"ref": ""`: Go treats it as absent (:152), Python refuses it (non-empty check).
- A ref on a row with a `secret` named group: Go matches the ref against the group (:190-191), Python against the text after the first `:`/`=` of the whole match (secret_scan.py is_ref). No such row exists today, so this is latent.

Fix: refuse Ref on path_glob, and add a TestLoad row for it. Make Ref a `*string` and refuse an empty one. Refuse a ref together with a `secret` group, or state one meaning in both readers.

F3 (non-blocking; secret_scan.py check_row). The Python reader compiles the RE2 patterns with Unicode `\s` and `\b`:
- "Authorization: Basic " + 10 `z` + U+00A0 + 10 `z`: Go matches, Python does not.
- "é" + "bearer " + 20 `z`: Go matches, Python does not.

Python is narrower, never wider, and the class predates the diff (key-assignment uses `\s`). Fix: compile pattern and ref with `re.ASCII`.

F4 (non-blocking; secret_scan.py check_row, load_table). When a bad `ref` fails to compile, the refusal says "pattern does not compile", which names the wrong field. The load_table message hard-codes "secret-patterns/2" next to the new `SCHEMA` constant. Fix: write "pattern or ref does not compile", and build the message from SCHEMA.

F5 (non-blocking; Lead's call). The forge scanner (pre-commit, pre-push, CI secrets) now refuses placeholder doc lines that it passed before: `Authorization: Bearer <token>`, `... {token}`, `Cookie: session=<value>` (ctl.py: match=True, ref=False). Nothing reds today. Over the current tree's 4636 tracked files the three moved rows have 0 hits, and over `git log --all -p` they have 0 hits in 1,720,057 added lines. The positive control of the same shape, the URL-credentials rule, finds 34 commit-files. A placeholder form in `ref` could only spare.

F6 (non-blocking; commit 48dd400e message). AR-15 is touched but not named. No reader is starved.

F7 (non-blocking; secret_rows.go:41-44). The comment carries counts (1/55/176/52/12) with no carrier anyone can rerun. My added-line reader counts the URL rule at 34 commit-files, against 52 in the comment. The readers differ, so the numbers cannot be compared, and that is the point. Fix: drop the numbers and keep the reason, or name the command.

## Seam and class notes
- walk_test.go: one literal changed. package.go's reader is unchanged. pre-commit and pre-push call `scan` and `load_table` with unchanged signatures, and `rf` is set for every token_regex row before `is_ref` reads it.
- Proposed node (owner: Lead, to open). L-449PGG's text names the forge scanner missing URL rows. After this diff the forge scanner still misses URL credentials, JSON pair, name=value, private-key block and vendor tokens, which only the factory redactor sees. L-449PGG should close only for header, bearer and JWT, and the residual becomes a node. This does not ask to move the five rules (non-goal).
- Requests: the builder's DoD tails (gofmt, go-crap, go-cognitive, the secrets job, the crap_ratchet list) and its `similar:`/`friction:` lines are not in my given files (those are the dispatch briefs, not the hand-backs). The branch has no CI run (not pushed), so the ratchets are unread.

## Spot-checks
- The moved rules are byte-equal to the old Go code (cmp.py: ref, bearer, jwt True; auth-header True after correcting my own join artifact).
- The Go redaction is unchanged: the old table jwt match is a prefix of the old extension match, so the union equals the new row.
- `ref` can only spare: Go checks it only inside the `!r.isRef` condition of a match, Python only in `rx.search(line) and not is_ref`.
- No value reaches a message: finding lines print the id and `what` only, and Go errors print a row number.
- No Cyrillic in the diff or in either commit message (positive control counted 1). CRLF: 0 before and after in all 5 files.

## Trail
- Read: c6 brief, both builder briefs, `git diff 5859fb64..7b621f48`, secret_rows.go 1-228, secret_rows_test.go 1-100, secret_scan.py 120-175, mutate_once.py, worklist L-449PGG/L-450PGG, spec AR-15 (`grep -n AR-15 forge/specs/20261125-forge2-light-factory-spec.md`: "AR-15: one secret table (`secret-patterns.yaml`) for both hooks -> a second table.").
- `go test ./tools/secret_rows/ ./tools/rows/`: `ok factory/tools/secret_rows`, `ok factory/tools/rows`. `pytest forge/tests/test_hooks.py -q -k secret`: `11 passed, 327 deselected`; `-k "table_refused or moved_rules or real_seed"`: `16 passed`.
- Scratch: /tmp/claude-0/s/381213511738/scratchpad/t-10495LOQ-1/{cmp,ctl,tree,hist,histctl}.py and g.go (`go auth nbsp: true`, `go bearer e-acute: true`).
