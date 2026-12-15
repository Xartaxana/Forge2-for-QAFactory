# t-10302PGG -- knowledge set refusal doors (re-spec for fix round 4 of t-10297PGG)

Re-spec after two spec rejects on t-10297PGG: the Lead's c1 scoping (review F1) and the Lead's G2 wording (rereview G2), which left the place miss of docs_place on a dead door (rereview2 H1). Tree: /home/user/wt/review-p2 at head 73a4bda4 (from the dispatch; the live head is not measured, see Verification). Code is named by path::symbol.

## Manifest

- designer: this draft (forge/specs/20261215-pr101-piece2-runset-doors.md)
- manifest-skip: carry -- re-spec of a fix-round item of PR 101 piece 2 (the dispatch's carry line)
- owns (builder): factory/tools/knowledge/cli.go, factory/tools/knowledge/knowledge.go, factory/tools/knowledge/knowledge_test.go, factory/tools/pages_check/pages_check.go
- non-goals (the Lead's): no change to which values `keyRule.permits` accepts; no change to factory/data/knowledge-keys.yaml; no item outside knowledge runSet refusals except H2 and H3.
- test (strongest first; all are entries of knowledge_test.go::TestDoorTexts, packed several per line): R3 (H1), R2, R4, R5, R8, R9, R10, R7. The other rows are already pinned (column "test").
- volume: code about +3 lines (one constant, one case, one ReplaceAll); test about +6 lines (9 entries packed 3 per line, plus the file setup). The branch stands at test +120 vs code +159 (rereview2 H4: `git diff --numstat 6edd3c1a 73a4bda4 -- factory`), so it stays within forge/TESTING.md rule 5.

## 1. Frame

Invariants touched, with the check each demands:
- AR-9 and RULES "Refusals and doors" (the door a refusal names is usable; a test opens every door it names): every table row has a move and a move check that a test runs (column "test").
- AR-3 (a person-only refusal names the default from the key row): the person text is unchanged for `person` keys (R1) and for the history check `event.validate`; the pors text keeps the same sentence and `absent_means` (R2 to R5).
- RULES "One action, one way": "a refusal's lines are built once": the place rule clause is one constant read by both place texts; the person-only sentence stays in knowledge.go::personOnly only. Check: Grep `no file or link on the way` over factory/*.go gives 1 code literal; `is set only by the person` gives 1 code literal.
- RULES "Universality across projects" (one road): the texts branch only on data columns read by key (`source_must_be`, `place_prefix`, `observed_fields`), never on a key name. Check: Grep `"docs_place"|"evidence_place"|"accept_target"` over factory/tools/knowledge non-test .go gives 0.
- RULES "Contracts between code and roles", script output: H2 renames a stream field only, no write changes stream.
- RULES "Changing the factory": the commit names AR-9, AR-3 and these RULES lines and how each is kept.

variety: none -- no axis value is read or added; the accepted places are unchanged (permits, localPlace, projectPlace unchanged).

Checks added or altered: none. Only refusal texts change. `permits`, `localPlace` and `projectPlace` keep their verdicts. The texts are data owned by code (AR-9 doors), not checks.

Direction of error: no function takes a more consequential role. One road changes: in runSet, a `person_outside_roots` key whose value is not a local place no longer goes to the person-only branch. Its new text keeps the person-only sentence and adds the session's own move. A refusal stays a refusal; nothing new is accepted.

project differs: n/a -- package-internal (refusal texts). The places a project keeps docs or evidence in are unchanged. A project that keeps them outside the project reaches them through the person's answer, and the pors text now says so next to the in-project move.

free agent: no worse. A free agent that tries `knowledge set` now gets the move that works for each refusal, never "set one of them" with no fields. The tool needs no stage, so this holds on a free request.

## 2. The refusal table (every way `knowledge set <key>` refuses a key the rules file knows)

Facts (the Lead's, `facts:` line): 27 keys; source_must_be: any 11, person 14, person_outside_roots 2; place_prefix only on accept_target (`md:`); observed_fields on commands, stand, closed_points. The designer's own read of factory/data/knowledge-keys.yaml (Read tool, the review tree) gives the same split: the 11 `any` keys are 7 with no fields and no prefix (linter, parallel_max, test_timeout_s, marathon_minutes, publish_commands, case_id_form, change_ref), accept_target (prefix, no fields), and the 3 with fields.

Branches (cli.go::runSet after `permits` fails): `person` source goes to the person text. Every other source goes to cli.go::notTaken. notTaken gets one new FIRST case, `row.Source == "person_outside_roots"`, which gives the pors text for any name and any value of that key. After it come the existing cases: a field on a key with no fields (no-field text); a value with the row's place prefix (place text); and the general text. runSet's old condition `row.Source == "person" || row.Source == "person_outside_roots" && !localPlace(e.Text)` becomes `row.Source == "person"`.

Texts. Placeholders like `<folder>` are literal. No text echoes a value (it may be a secret); a key name may be echoed (through `inline`, as today). `PLACE_RULE` is one constant in cli.go with the text ` (no file or link on the way, no \ or :, no name ending in a dot or space, no device name)`; it covers localPlace's own refusals (IsLocal, `\` and `:`, local.Component) and projectPlace's (a file or link on the way).
- P (person, unchanged): `<key> is set only by the person's authenticated answer, which this version cannot record; work goes on with the default: <absent_means>`
- S (pors, new): `<key> must be a folder inside the project: set <key> --value <folder>` + PLACE_RULE + `; ` + personOnly("a place outside the project") + `; work goes on with the default: <absent_means>`. Rendered for docs_place: `docs_place must be a folder inside the project: set docs_place --value <folder> (no file or link on the way, no \ or :, no name ending in a dot or space, no device name); a place outside the project is set only by the person's authenticated answer, which this version cannot record; work goes on with the default: default, printed`
- N1 (no field, unchanged): `<key> takes no field: set <key> --value <value>`
- N2 (place prefix): `the place after <prefix> must be a folder inside the project: set <key> --value <prefix><folder>` + PLACE_RULE (the clause goes after the move, so the pinned text stays a substring)
- N3 (general): `<name> is not a field or value that <key> takes (fields: <fieldList>); set one of them, or knowledge add it as a note`, where fieldList renders each `*` as `<name>` (Q3)

| id | input class (example; key is known) | text | move it names | move check (accepted) | test |
|---|---|---|---|---|---|
| R1 | person key (14), any name, any value: `set work_root --value x`, `set hook_registration.hook --value x` | P | none to record; work goes on with the default | `get raise_permission` prints `default: false (absent_means: ...)` | exists: TestDoorTexts work_root text; TestScopedValues get raise_permission |
| R2 | pors key, value outside the project: `set docs_place --value ../external` (also `/absolute`, `C:\x`, `a:b`) | S | `set docs_place --value <folder>`; else the default | `set docs_place --value qa/reports` accepted | new entry `{"docs_place", "../external", "docs_place must be a folder inside the project: set docs_place --value <folder>"}`; the G1 loop of TestScopedValues keeps its person-sentence check; move check exists in TestScopedValues |
| R3 | pors key, a local value through a file or link (H1): `set docs_place --value afile/sub` and `--value afile`, where `afile` is a file in the project | S (was N3, `fields: none`, dead) | as R2 | as R2 | new: write `afile` into s.Project, entries `{"docs_place", "afile/sub", "must be a folder inside the project"}` and `{"docs_place", "afile", ...}` (one entry may carry both if the builder packs them as a loop of values) |
| R4 | pors key, bad component: `set docs_place --value "a /b"` (also `CON/x`, `a./b`) | S (was P, which said the session may not set it) | as R2 | as R2 | new entry `{"docs_place", "a /b", "no name ending in a dot or space"}`; localPlace's verdicts stay pinned by the E2 map in TestDoorTexts |
| R5 | pors key with a field, any value: `set docs_place.x --value qa/x` (was N1 with `<value>`), `set docs_place.x --value ../x` (was P) | S | as R2 (drop the field) | as R2 | new entry `{"docs_place.x", "qa/x", "set docs_place --value <folder>"}` |
| R6 | `any` key with no fields and no prefix (7), with a field: `set linter.x --value x` | N1, unchanged | `set linter --value <value>` | `set linter --value x` accepted | exists: TestDoorTexts linter.x and linter rows |
| R7 | accept_target with a field: `set accept_target.x --value md:docs` | N1 (field named before the place) | `set accept_target --value <value>` | `set accept_target --value md:docs` accepted | new entry `{"accept_target.x", "md:docs", "accept_target takes no field"}`; move check exists in TestPlacePrefixRow |
| R8 | accept_target, place after `md:` outside or empty: `md:../x` (also `md:`, `md:/abs`) | N2 | `set accept_target --value md:<folder>` | `set accept_target --value md:qa/cases` accepted | exists: TestDoorTexts `md:../x` (substring kept); move check exists in TestScopedValues |
| R9 | accept_target, place through a file: `md:afile` | N2 | as R8 | as R8 | new entry `{"accept_target", "md:afile", "the place after md: must be a folder inside the project"}` (shares R3's file) |
| R10 | accept_target, bad component: `md:a /b` | N2 | as R8 | as R8 | new entry `{"accept_target", "md:a /b", "no name ending in a dot or space"}`, which pins PLACE_RULE on N2 |
| R11 | `any` key with fields (3), a field it does not list, the bare key included: `commands.bogus`, `commands`, `stand.variants.qa.account`, `stand.unrecognized` | N3, unchanged for keys without `*` | `set one of them` (named fields), or a note | `set commands.build --value make` accepted | exists: TestDoorTexts commands.bogus text and commands.build row; TestScopedValues refusals |
| R12 | `any` key whose fields carry `*`: `set closed_points --value x`, `closed_points.a.b`; stand's `variants.*.address` | N3 with `(fields: <name>)` and `variants.<name>.address` | `set closed_points.<name> --value <value>` | `set closed_points.p1 --value x` accepted | new entries `{"closed_points", "x", "(fields: <name>)"}` and `{"closed_points.p1", "x", ""}`; the stand variant move check exists in TestScopedValues (`stand.variants.qa.address`) |

Test guard: TestDoorTexts's loop refuses any wanted text that contains `person's`, and S contains it by design, so R2 to R5 would fail. The guard becomes "the text does not START with `<key> is set only by`", where `<key>` is the entry name cut at its first dot. That is the F1 claim the guard exists for. It is a one-line change in place, not a new loop.

An accept_target value without the `md:` prefix (`pdf:docs`), a pors value that is a project folder, and a listed field are accepted; they are not refusals (TestPlacePrefixRow, TestScopedValues).

Not in the table: refusals that are not about the key. They are reached by `set` for any key and shared with `add` and `stale` through knowledge.go::valid, ::validateNew and the store. They are listed for completeness, and two of them are Q4:
- `nothing to record` (an empty or missing `--value` or `--source`): it names no move (Q4).
- `save the bytes as a file and give its path as the entry's link` (a non-UTF-8 value): `set` has no `--link`, so for `set` the door is `knowledge add --link`, which the text does not name (Q4).
- `secret detected: mask the value before recording it`: a live move.
- `answer cannot be authenticated; name a verified source` (errAnswer): a live move.
- `free request writer must be session` (`--by` other than session): a live move.
- the store's state doors (knowledge.go::startOver, the package defect of the keys table): unchanged, out of scope.

## 3. H2 and H3 (one line each)

- H2: in factory/tools/pages_check/pages_check.go, rename the field `pageChecker.out` (the stderr writer) to `warn` at its 3 sites (the struct, the literal in ::Run, the write in ::checkFile). Sibling, same round: the parameter of ::reportFailure is also named `out` while every caller passes `errs`, so rename it to `errs`. Test: none new; TestWriteValidationAndWarning already reads errs.
- H3: delete the entry `{"accept_target", "md:docs", ""}` from knowledge_test.go::TestDoorTexts, which duplicates TestPlacePrefixRow `"md:docs": true`; keep `{"linter", "x", ""}`, the only opener of the `set linter --value` door.

## 4. Forks (questions; the Lead rules the words)

- Q1 (pors refusals). (a) recommended: one text S for every refused set of a `person_outside_roots` key (outside, through a file or link, bad component, with a field), as the first case of notTaken. Cost: +2 code lines; R2, R4 and R5 change text, and the person sentence stays a substring. (b) the critic's smallest H1 fix: only R3 gets `must be a folder inside the project: set <key> --value <folder>`. Then R4 keeps P, which tells the session that a key it may set is person-only (the F1 class again), and R5's local half keeps `<value>`.
- Q2 (PLACE_RULE clause). (a) recommended: one shared clause after the move in S and N2, so a session whose own name failed (`a /b`, `CON`, a file on the way) learns why and does not resend it. (b) no clause: the door still works, but nothing tells the session why `a /b` is not "a folder inside the project".
- Q3 (wildcard fields in N3). (a) recommended: fieldList renders `*` as `<name>`. Cost: 0 lines (one ReplaceAll). (b) keep `*`: following `(fields: *)` literally stores a variant named `*`, which permits accepts (cli.go::fieldList, keys.go::matchesField), so the door works but records a wrong key.
- Q4 (key-independent refusals of set). `nothing to record` names no move, and the non-UTF-8 text names a link that `set` lacks. Both are in knowledge.go::valid, shared by add, set and stale. (a) recommended: a separate node that owns knowledge.go::valid and ::validateNew texts for all three commands, with one TestDoorTexts entry per text. This re-spec's non-goals keep it to runSet's key refusals, and fixing set alone leaves two siblings. (b) widen this re-spec, which costs about +4 code and +3 test lines and touches add and stale.

## 5. Small choices closed by the designer

- The pors sentence reuses knowledge.go::personOnly with the subject `a place outside the project`, and personOnly's parameter is renamed `key` -> `subject`. One literal for the sentence; event.validate's call is unchanged.
- A link on the way gets no test row: os.Symlink needs a privilege on the go-windows job. It shares projectPlace's not-a-folder branch with the file row R3.
- The command forms stay as the Lead's G2 words: `set <key> --value ...` and `knowledge add`, with no `factory` prefix.
- PLACE_RULE sits after the move, so the existing N2 pin and the G1 person-sentence pin stay substrings.
- Move checks reuse existing acceptances where a row already opens the door, so no duplicate rows are added (the H3 class).

## 6. Readers (Grep tool over the review tree; READER_ROOTS less RECORDS = forge/, factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md less forge/specs/, forge/owner-words.yaml, forge/worklist.yaml, logs/journal/)

- File names: pattern `knowledge/cli\.go|knowledge/knowledge\.go|knowledge_test\.go|pages_check\.go`, -i, glob `!forge/specs/**`: 24 hits in 1 file, measure/runs/20261215-crap4go-k6-trial/go_metrics-limit0.txt, which is outside READER_ROOTS (a run record). Positive control, same filters, `tools/pages_check|tools/knowledge`: 74 hits in 21 files.
- Package readers from that control: factory/cmd/factory/main.go (imports both packages), factory/cmd/factory/project.go, factory/tools/install/state.go and swap.go (import knowledge): unchanged, because no exported symbol changes. forge/mechanisms.json rows factory/tools/knowledge and factory/tools/pages_check: unchanged (ids and detectors). forge/tools/go_checks.py (fuzz of ./tools/pages_check): unchanged. forge/universality-names.json (pages_check selfcheck rows): unchanged.
- Refusal texts: pattern `personOnly|notTaken|fieldList|takes no field|must be a folder inside the project|is not a field or value|set only by the person`, -i, whole tree: 20 lines. cli.go has 8 (changes in this node), knowledge.go has 4 (personOnly parameter rename only), and knowledge_test.go has 6 (changes in this node, R-rows and H3). The other 2 are forge/archive/recon/20261202-t-9212-fixed-things-c4-a1-a23.md (record) and forge/specs/20261125-forge2-light-factory-spec-part4.md (a doc_language axis line), both unchanged.
- Callers of the command: pattern `factory knowledge|knowledge set`, -i, over READER_ROOTS: 9 hits in 6 files (factory/RULES.md, project_test.go usage row, knowledge.go startOver, knowledge_test.go, owner-words.yaml, worklist.yaml). None parses a set refusal: unchanged.
- pages_check field: pattern `pageChecker|\bout:` over factory *.go: 4 lines, all in pages_check.go (H2).
- Blind spots: transitive readers: no role text or craft page parses a set refusal (callers grep above). Built path or name: none. Pinned value: the person sentence `is set only by the person's authenticated answer` has 4 hits in the review tree (knowledge.go::personOnly; knowledge_test.go: the G1 loop, the history row, the work_root row), and every changed text keeps it as a substring; its count on origin/main: environment check is outside this role's tools -- a tier with Bash is needed. Short stems `folder` and `place` are common words and owe nothing. Prose out of scope: the two forge records above. Stale base: `base 73a4bda4 is origin/main: environment check is outside this role's tools -- a tier with Bash is needed`.

## 7. DoD (for the builder of fix round 4)

- Every table row's text appears as its test entry asserts. `GOTOOLCHAIN=go1.26.12 go -C factory test -count=1 ./tools/knowledge/ ./tools/pages_check/` passes, and so does `GOOS=windows go -C factory vet` for both packages.
- The greps of section 1 give the counts named there.
- The commit names AR-9, AR-3, the RULES lines of section 1, H1, H2, H3 and the Lead's rulings on Q1 to Q4. It has no Cyrillic.

## 8. Verification and trail

- `python -B forge/tools/ci.py --base origin/main --only refs` and `--only words` on this draft: environment check is outside this role's tools -- a tier with Bash is needed (the Lead runs them). The draft cites no W-, D-, L- or plan key, and no file:line reference.
- Facts measured by the designer: the key split is a Read count of factory/data/knowledge-keys.yaml in the review tree, not a command. That the tree is at 73a4bda4 is an estimate, not verified.
- Read: rereview2 (whole), review F1 and rereview G2 (grep context), factory/RULES.md (whole), cli.go::runGet to ::runSet, keys.go (whole), knowledge.go::personOnly to ::validate and ::validateNew, ::add, local/store.go::Check and ::Component, knowledge-keys.yaml (whole), knowledge_test.go::store, ::TestScopedValues (head), ::TestPlacePrefixRow, ::TestDoorTexts, pages_check.go (grep of `out`, reportFailure, pageChecker), forge/TESTING.md rule 5, the frame section of forge/archive/20261215-pr101-piece2-integration-node.md, .claude/agents/critic.md readers-search line, forge/tools/dispatch.py::READER_ROOTS, refs.py and words.py patterns.

## 9. Lead rulings (15.12.2026, decided by the Lead, until the owner's word)

- Q1: (a) one text S for every refused set of a `person_outside_roots` key.
- Q2: (a) the shared PLACE_RULE clause after the move, in S and N2.
- Q3: (a) fieldList renders `*` as `<name>`.
- Q4: (b) widen, in the same round (No tails, Fix the class): knowledge.go::valid's `nothing to record` names the empty option of the running command and its form (`nothing to record: give --value <value>` for set, `--text <text>` for add, `--source <source>` when the source is the empty one); the non-UTF-8 refusal for `set` names `knowledge add --link <path>` as the move; one TestDoorTexts entry per new text, its move opened by an accepted row.
