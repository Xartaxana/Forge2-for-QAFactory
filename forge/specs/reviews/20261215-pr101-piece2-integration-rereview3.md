# t-10303PGG -- re-review of fix round 4 (t-10297PGG), PR 101 piece 2 integration

Tree /home/user/wt/review-p2, diff `git diff 73a4bda4 f368cb33` (4 files, +64 -25). Spec: forge/archive/20261215-pr101-piece2-runset-doors.md (re-spec t-10302PGG) with its section 9 Lead rulings.

## Verdict lines

- tier and logic: fit -- 933dc05f, 9f83fb3d and f368cb33 carry the Opus 5.5 trailer, and the diff stays inside the owns (knowledge, pages_check). runSet's branch is `row.Source == "person"` (cli.go::runSet). notTaken's first case is `row.Source == "person_outside_roots"` (cli.go::notTaken). Valid takes (form, value) pairs (knowledge.go::valid). pairs checks an unknown option before an empty value (cli.go::pairs). permits, localPlace and projectPlace are untouched. localPlace keeps its caller, keys.go::projectPlace.
- R1: fixed (unchanged) -- cli.go::runSet person branch; TestDoorTexts work_root entry.
- R2: fixed -- cli.go::notTaken pors case; entry `docs_place ../external`. The G1 loop of TestScopedValues still finds the person sentence as a substring. Witness: `C:\x` gives S.
- R3: fixed -- same case; entries `afile/sub` and `afile`, with afile written into s.Project. Probe 1 killed. Witness: `evidence_place afile` gives S.
- R4: fixed -- entry `docs_place "a /b"` pins the placeRule clause on S.
- R5: fixed -- entry `docs_place.x qa/x`. The pors case comes before the no-field case, so the field is dropped.
- R6: fixed (unchanged) -- `linter.x` and `linter` entries.
- R7: fixed -- entry `accept_target.x md:docs` gives `accept_target takes no field`.
- R8: fixed -- the `md:../x` substring is kept; placeRule is appended after the move.
- R9: fixed -- entry `accept_target md:afile`.
- R10: fixed -- entry `accept_target "md:a /b"` pins placeRule on N2.
- R11: fixed (unchanged) -- `commands.bogus` keeps its exact text (no `*` in commands' fields).
- R12: fixed -- cli.go::fieldList ReplaceAll; entries `closed_points x` -> `(fields: <name>)` and `closed_points.p1` accepted. Witness: `stand` lists `variants.<name>.address`.
- H1: fixed -- cli.go::notTaken first case. `fields: none` is now reached only by a key with no fields and no source of its own; that is the dead branch's class, and its last reach is gone.
- H2: fixed -- pages_check.go::pageChecker.warn at its 3 sites, and ::reportFailure's parameter is `errs`. Sibling walk: every io.Writer in the package is named: Run(out, errs), reportFailure(errs), pageChecker.warn. selfcheck.go has none.
- H3: fixed -- knowledge_test.go::TestDoorTexts no longer has `accept_target md:docs ""`; `linter x ""` is kept.
- Q1: fixed -- one text S, as the first case of notTaken.
- Q2: fixed -- cli.go::placeRule, one constant read by S and N2.
- Q3: fixed -- cli.go::fieldList.
- Q4: fixed, fit_with_fixes -- knowledge.go::valid, ::nothing, cli.go::pairs; the Q4 map in TestDoorTexts. See J1 and J2.
- deviation placeRule for PLACE_RULE: fit -- an unexported Go constant is camelCase, and the spec's name was a label. Grep `no file or link on the way` over factory/*.go gives 1 code literal.
- deviation Q4 widened to `--why`, `<key>`, `<id>`: fit -- the ruling reads "names the empty option of the running command and its form". The builder did that for every form valid takes, with one builder (nothing), and pinned each with an exact-equality row. Its non-UTF-8 half on `<id>` is J2.
- deviation unknown option before empty value: fit -- without it, `set k --bogus ""` would print `nothing to record: give --bogus <bogus>`, a door to an option that does not exist. Witness: it now prints `unknown option --bogus; use ...`. No row pins it (J1).
- deviation backslash through a heredoc: fit for the byte. cli.go::placeRule holds one 0x5C inside a raw string (python bytes read). The rendered refusal shows `no \ or :`. The file has 0 CRLF, as on the base. The process breach (CLAUDE.md "A backslash is written with Edit or Write") is the builder's, and the product is not harmed.
- analog local/store.go::Check: not a dead door, J3.
- tests (Q5): fit_with_fixes -- 3 probes, 2 killed, 1 survived (J1). One row per R-row and per Q4 text. No duplicates: H3 was cut, and the new place rows are refusals while TestPlacePrefixRow holds acceptances. No new file.
- one road (Q12): fit -- the texts branch on source_must_be, place_prefix and observed_fields. Grep `docs_place|accept_target|evidence_place` (-i) over knowledge non-test .go gives 0 hits; positive control, the same grep including tests, gives 20. CI universality: success.
- factory node: fit -- no form a project holds changes (refusal texts and one stream field name). A free agent gets a working move on every set refusal in the table.
- DUPLICATION AND CONSISTENCY: fit -- the empty-value text was in two literals (pairs, valid) and now has one builder, knowledge.go::nothing. The person sentence is one literal (knowledge.go::personOnly; callers :169, cli.go:230, :258). The place clause is one constant. `must be a folder inside the project` appears in S and N2 with different subjects, which is not a copy. Tokenizer and path resolver are untouched. The refusal-text builder local.Usage is reused by pairs.
- CODE QUALITY: fit -- notTaken is 13 lines, valid 16, nothing 6, nesting at most 2. `valid(s, "", value)` in validateNew passes an empty form, which is never rendered because the loop runs only on a non-empty value. It is not a finding. No dead branch, no unread result.
- architecture: fit -- AR-9, AR-3 and the RULES lines of spec section 1 are named in 933dc05f. Twins: personOnly's producer was renamed to `subject`, and its 3 readers were walked. The pairs and valid producers of the empty-value text share one reader, nothing. The pages_check warn writer goes to stderr, as before.
- VARIETY: fit -- no axis value is read. An unknown source cannot reach notTaken, because keyRule.valid admits three values.
- class completeness: I walked every refusal set, add and stale can return: pairs (shape, unknown, empty), valid (empty, non-UTF-8, Check NUL, secret), the --by refusal, errAnswer, and notTaken's 4 cases and the P branch. Each was walked by witness or by a row. The leftovers are J2 and J3, each with a smallest fix and owner. Every writer name in pages_check was walked (H2).
- overall: fit_with_fixes -- 0 blocking findings.

## Findings

J1 (fix before merge, not blocking; Q5 surviving mutant; failure_class capability). cli.go::pairs `case args[i+1] == "": return nil, local.Usage(nothing(args[i]), Usage)` is the road for an explicitly empty option (`set linter --value ""`, witness: `nothing to record: give --value <value>; use ...`). No row reaches it with a text check. The Q4 map reaches only valid's missing-option road, and TestCheckArgs and TestCommandsAndPolicy assert only a refusal. Probe 2 put back the old dead text `nothing to record` and survived. Smallest fix (0 lines): in the Q4 map of TestDoorTexts, change the `--source <source>` row's args to `{"set", "linter", "--value", "x", "--source", ""}`. The row then runs through pairs and wants the same text. The `--value`, `--text` and `--why` rows keep valid's road. The unknown-before-empty order then stays pinned only by reading.

J2 (non-blocking; AR-9, RULES Refusals and doors; failure_class spec, because the ruling named set only). knowledge.go::valid now gives one non-UTF-8 text for every form, `save the bytes as a file and give its path: knowledge add --link <path>`. On a positional id it is a dead door. Witness: `stale "\xff" --why w --source found:x` gives that text, but `add` makes a new entry and never stales the one meant. An id is never bytes, and the move is to find the id (`factory knowledge list`). Reach: a raw-byte argv on POSIX. Windows argv is UTF-16, so the go-windows target cannot produce it (estimate, not verified). Smallest fix (about +2 code lines, +0 test lines packed in the Q4 map): in valid, a form without the `--` prefix gets `nothing`'s shape, `expected <id> as text` (the same for `<key>`). Otherwise, a proposed node owned by the knowledge zone (this node's builder lane); the Lead opens it.

J3 (non-blocking; the builder's analog, judged). local/store.go::Check `expected UTF-8 text without NUL` is reached from knowledge only through `add --text -` with a NUL on stdin. Witness: `add --text - (stdin a NUL b) -> expected UTF-8 text without NUL`. Its UTF-8 half is unreachable from knowledge, because valid checks UTF-8 first, and argv cannot carry NUL. It is not a dead door: it names the input it expects, and the session can give it. But bytes that must keep their NUL have one move, `add --link`, which knowledge already names. Smallest fix inside these owns (0 lines): knowledge.go::valid `!utf8.ValidString(v)` -> `!utf8.ValidString(v) || strings.ContainsRune(v, 0)`, plus a packed Q4 entry `{"add", "--text", "a\x00b", "--source", "found:x"}`. Check's own text serves journal and host_adapter, and its owner is the piece-2 journal-and-local node (`git log` of local/store.go: c7702645, fd499081). It needs no change there.

J4 (non-blocking; claim not reproduced exactly). The volume claim was "since ce7fda41 test +139 code +195". `git diff --numstat ce7fda41 f368cb33 -- factory` gives test +161 code +202 over all files. Less local/store*.go and secret_rows/* (the sibling nodes' files) it gives +140 / +195. The rule holds by both counts. Fix: the acceptance record quotes the count with its filter.

## Seam and class notes

- After fix round 4, notTaken has 4 cases in this order: pors, no-field, prefix, general. A pors key never reaches the general text, so `fields: none` is now unreachable for pors keys.
- valid returns the first empty form only. `set linter` with neither option takes two round trips (`--value`, then `--source`). The ruling asks for one form. RULES "a combined refusal lists every problem" may read wider. I record this, it is not a finding, and the Lead decides.
- `nothing to record: give --area <area>` on an empty optional option: the door is usable (give a value or drop the option).

## Spot-checks

- "go test ./... ok, GOOS=windows vet ok": I reran knowledge and pages_check tests (ok) and windows vet for both (ok). CI run 49451934122 at f368cb33: go-windows success, go-test success, go-crap success. All jobs succeeded except python `crap`, which was still in_progress when read. I did not rerun go_checks or ci.py; those are CI's.
- "every go_checks row 0 findings, go-crap 0 with 2009/2223": not rerun. The CI go-* jobs read success.
- Section 1 greps: `no file or link on the way` gives 1 code literal (cli.go::placeRule); `is set only by the person` gives 1 code literal (knowledge.go::personOnly); key-name grep 0 with control 20.
- Commit messages: 0 Cyrillic in all three. 933dc05f names AR-9, AR-3, H1 to H3, Q1 to Q4 and the 5 RULES lines (python check, none missing).
- Rendered S for docs_place matches the spec's text byte for byte (witness line for `C:\x`).

## Probes (forge/tools/mutate_once.py --root /home/user/wt/review-p2, package tools/knowledge, test TestDoorTexts; `git status --porcelain` empty before and after each; the runner's control passed each time)

1. cli.go::notTaken `case row.Source == "person_outside_roots":` -> `case false:`: killed (`set docs_place: docs_place is not a field or value that docs_place takes (fields: none)`; `set docs_place.x: docs_place takes no field`).
2. cli.go::pairs `return nil, local.Usage(nothing(args[i]), Usage)` -> `return nil, local.Usage("nothing to record", Usage)`: survived (J1).
3. cli.go::runSet `} else if row.Source == "person" {` -> `} else if row.Source != "any" {`: killed (`set docs_place: docs_place is set only by the person's authenticated answer ...`).

## Trail

Read: the re-spec (whole); rereview2 (verdict lines, findings, probes); factory/RULES.md (headings, Refusals and doors, One action one way, Universality, by grep); dispatch p2I1h.head; `git diff 73a4bda4 f368cb33`; cli.go (shapes, parseArgs, pairs, Run, runAdd, runStale, placeRule to runSet); knowledge.go (personOnly, event.validate, valid, nothing, validateNew, stale); knowledge_test.go (TestCommandsAndPolicy head, TestScopedValues G1 loop, TestDoorTexts, TestCheckArgs); pages_check.go (writers); local/store.go::Check; knowledge-keys.yaml closed_points row.

Runs:
- `go -C factory test -count=1 ./tools/knowledge/ ./tools/pages_check/`: `ok factory/tools/knowledge 0.085s`, `ok factory/tools/pages_check 0.131s`.
- `GOOS=windows go -C factory vet ./tools/knowledge/ ./tools/pages_check/`: ok.
- Scratch witness /tmp/claude-0/s/994208489731/scratchpad/t-10303PGG-1/factory (git archive f368cb33) with zz_witness_test.go, which produced the quoted witnesses: `set k --bogus ""`, `set linter --value ""`, `--area ""`, `docs_place C:\x`, `evidence_place afile`, `evidence_place qa/ev` (nil), `stand x`, `stand.variants.qa.address` (nil), `stale KN-1 --why \xff`, `stale \xff`, `add --text a\x00b`, `add --text -` with NUL on stdin.
- `git diff --numstat ce7fda41 f368cb33 -- factory` with an awk split (J4).
- `gh run list --branch w/review-p2` and `gh run view 49451934122 --json jobs`.
- Probes 1 to 3 above; `git status --porcelain` empty before and after each.
