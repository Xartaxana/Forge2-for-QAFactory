# Plan review: five-projects walk fix draft (critic t-9677, 08.12.2026)

Reviewed: `forge/specs/20261208-spec-walk-five-projects-fix-draft.md` (t-9674, Lead rulings F1, F3-F6 (a)) against the walk `forge/specs/reviews/20261208-spec-walk-five-projects-walk.md` (t-9670). Spec at HEAD `ef430066` (the spec parts are byte-equal to the draft's base `b857ae62`: `git diff --stat b857ae62 HEAD -- forge/specs/2026112*-spec*.md` prints nothing; control `5b7fa9bc..HEAD` prints 9 files). Given read: factory design (first, up to "Что проверить до реализации"), `factory/RULES.md` (Universality), frame (axis 6, 2e, 2g), plan kept-hard table and Решила сама, W-305, W-314. Passage keys below are the draft's `P<n>`; findings point by passage or card key, not by line number (CLAUDE.md).

## Verdict lines

- part4 (A2, P1-P13): blocker -- findings 1, 2 (blocking), 4.
- part3 (C3-1, C3-5, C3-6, C3-7, P14-P24, P45, P46, P49): blocker -- finding 3 (C3-6 ADOPTION reader list left false); the passages themselves fit.
- part4-2 (A10, A22, P27, P28, P31-P35): blocker -- finding 3 (A10 edges reader list); finding 6.
- part3b (C4-4, C4-8, P25, P26, P38-P41, P51): fit_with_fixes -- finding 5.
- part7 (A27, P30, P36, P37): fit -- holds once finding 2 lands; no own fix.
- part10 (A32, A35, P42-P44, P48): fit -- F4 door names who, where and the meantime.
- part2b (C2-3, P47): fit.
- frame (P29, P50, P52): fit.
- draft section 3 (siblings): fit_with_fixes -- finding 7.
- board (`forge/board/plan.json`): fit_with_fixes -- finding 8 (the Lead's file).
- class completeness: F1 surface = a found value becoming a write right: walked hook judge (P2, P3), X5 exemption (P5), key rows and their readers (P16-P18), the two invariant sentences naming what the hooks read (finding 3), frame 2g/1 "never widens rights" (2g already scopes result places to outside the roots: holds), A25 (rides), comparison/night (P7: closed). F3 surface = result rule per exit code x summary state: exit 0 parsed, exit 0 failed-in-summary, exit 0 unknown (P38), exit 0 empty (finding 5), non-zero no parse, non-zero empty (falls under no parse). F2 surface = probe write paths vs test write paths: tests root, `test_form`, mock base, permission-row inline file (finding 6).
- one road: fit -- places ride knowledge keys read through `knowledge.load` (a data row with a default); the probe rides A2's matcher; no project, runner or language branch.
- factory node: fit -- every card whose answer changes carries new `project differs:` / `free agent:` text (A2, A22, C3-6, C4-4, C3-1, A35); unchanged answers of C3-5, C3-7 re-read and still true.
- VARIETY: fit_with_fixes -- an unknown runner's exit-0 run is neither blocked nor silently passed (marked, critic reads raw); the empty-output cell stays silent (finding 5).
- tests: fit_with_fixes -- `test:` rows P12, P35, P41 cover the new axes; K9 (P8) lacks the row that guards finding 1 (an existing tracked file a row of the story names).
- DUPLICATION AND CONSISTENCY: findings 3, 4, 8; none other found: grep `read only permission rows` (2 hits, both finding 3), `under a .product. root` (6 hits, all passaged or A2's own correct line), `no e2e|level a check needs` (5 hits, all passaged or RULES owner words).
- CODE QUALITY: n/a -- no code.
- architecture: fit_with_fixes -- the draft names frame 2e, axis 6, 2g, AR-4, AR-9, AR-28; the producer/reader twin `knowledge.py set` (found:) -> new readers `outward_write.py`, X5 is walked in the key rows but not in the two invariant sentences (finding 3).
- probe: none -- plan gate, no behaviour to mutate.
- failure_class (blockers): capability (findings 1, 2: the draft's own "story's own file" rule and X5 exemption) and recon (finding 3: the reader sentences of C3-6 and A10 were not joined to P16-P18).

## Edges of the dispatch

| edge | verdict |
|---|---|
| each walk finding closed in text | F2-F6 closed; F1 open on findings 1-3 |
| F1: X5 refuses outside the granted roots | yes (P1, P3 "under no root -> outward", P24) |
| F1: X5 refuses tracked product files | no -- finding 1 |
| F1: found place recorded and shown | yes (P3, P15, P16-P18; G6.P seam: finding 7) |
| F1: widening bounded | partly -- finding 2 |
| F2: probe paths = test write paths | yes, one owner-word exclusion unnamed (finding 6) |
| F3: one C4-4 edge, marked | yes (P38 `summary: unknown: result by exit code`; K1, project differs, test agree) |
| every walk-named sibling changed | yes: C3-5, C3-6 K11, A10 S2, C3-7, C4-8, frame axis 6, A22 x4 (+test), A27 x2 (+C4-5 line), C3-1, C2-3 K5, C3-6 ADOPTION, titles; plus A32, C4-4 evidence place |
| every Old once at HEAD (script) | 52/52 once, 0 New already present |
| no U/T/draft pointer, no `<file>:<n>` | 0 added (regex control on a seeded string: 6/6 hits) |
| project differs / free agent where changed | yes |
| shared passages with L-14 r2 and reference drafts | 0 span overlaps; section 3 stale (finding 7) |

## Per walk finding

| walk | passages | closed | note |
|---|---|---|---|
| F1 | P1-P30 | no | findings 1, 2, 3 (blocking), 4 |
| F2 | P31-P37 | yes | finding 6 |
| F3 | P38-P41 | yes | finding 5 |
| F4 | P42-P44 | yes | door at G6.P (never waived); seam finding 7 |
| F5 | P45-P48 | yes | union, once per point and project; RULES keeps W-314 |
| F6 | P13, P49-P52 | yes | board A2 title finding 8 |

## Findings

1. BLOCKING (part4 A2, fix-draft P3, P5, P8; small choice 3). The "story's own" file includes "one a live `delivery` or `evidence` row of the story names", and P5 exempts it from X5. The performer writes that row itself: C3-5 "The performer records a `delivery` row through `record.py` (`target: person`, `doc`, `path`, `form`; `record.py add` computes `sha256` from the file)", and no card refuses a row whose path existed before the story. Input: the project tracks `qa/reports/summary.md`, `docs_place` `qa/reports` found; the performer adds a `delivery` row with that path (sha256 computed from the existing file), then edits the file -> P3 allows it, P5 says no X5 debt -> a tracked product file changed with no permission. This breaks the dispatch edge, the draft's own P4 invariant ("no existing product file opens without the person's word") and the kept-hard row Г. K9 tests only "an existing tracked `qa/reports/old.md` no row of the story names". Fix: the row clause holds only for a file this story created (a C3-4 snapshot of this story lists it absent or `created`; snapshots are kept per stage under `<story>/runs/`); K9 gains "an existing tracked file a `delivery` row of the story names -> refused, X5 debt when changed by `exec`". Blocks apply.

2. BLOCKING (part4 A2, P5, P9 against P13, P31, P36, P37 and plan Г). P9 names the residual "a found place over product source (`docs_place` `src`) opens new files there without her word", and P5 exempts every file added in a place from X5. A new file in a source folder is product code (a `conftest.py`, a Go file in a package folder): input `docs_place src` found (a project file says "reports go in src/", outside text, A10) -> `src/conftest.py` created -> hook allows, X5 silent, only the critic's later judgment remains. The draft's own New texts say "Product source read-only" (P13), "never product source" (P31), "no factory launch writes product source" (P36, P37); plan Г: "фабрика не пишет в код продукта ... без разрешения". Smallest fix within the ruling (one passage pair, no new mechanism): X5 exempts in a project place only a file the story created AND a live `delivery` or `evidence` row of the story names; any other file added there stays an X5 debt (the hook still allows the new file mid-stage; the stage clears the debt with a row or by removing it); P9's residual then reads "opens only result files the story records there; the critic reads each row's path against the place". This also closes finding 1. Blocks apply.

3. BLOCKING (part3 C3-6 ADOPTION; part4-2 A10 edges). Both cards keep the invariant sentence "X5, the hooks, `stand.py`, `run_tests.py` read only permission rows, `repositories` and person-sourced (`stand`) fields"; A10 adds "invariant: project practice governs how to work, never a right". After P3 and P16-P18, `outward_write.py` and X5 read `docs_place`, `evidence_place` and `accept_target`, which may be `found:`-sourced. The two sentences become false: two cards contradicting each other on one mechanism, the walk's F1 class itself. Fix: two passages adding to each list "and the project places (A2: inside the granted roots, new files and the story's own only)". Blocks apply.

4. Non-blocking, fix in this round (part4 A2, P2). "by its longest matching root (`work_root` > `tests` > project place > `product`)": the list reads as precedence, the rule as length. A place the person sets inside `work_root` (`docs_place .light-factory/reports`) or inside a `tests` root is the longest match, so an existing file there is refused where `work_root`/`tests` allowed it. Fix: "a project place adds rights only where the longest root would refuse (under a `product` root); it never narrows `work_root` or a `tests` root".

5. Non-blocking, fix in this round (part3b C4-4, P38; draft section 1 F3 error direction). "empty output with exit 0 -> its own edge (`unknown: empty output`, never passed)": that edge sets the summary only; the results per obligation for exit 0 with 0 bytes stay unnamed, the F3 hole's neighbour cell. Fix: one clause in P38, e.g. "exit 0 with empty output -> results `not_reached`, marked `unknown: empty output`" (value the designer's/Lead's; never `green`).

6. Non-blocking, fix in this round (part4-2 A22, P31, P32). "the same paths the tests may be written to" claims more than the body: A2 also opens a product source file for inline tests by a scoped permission row, and the probe never takes that path (A22, owner 25.11 ~21:01: never product code). The exclusion stays by the owner's word; name it: "a test inside a product source file (A2's permission row) -> `impossible`, the owner's word (A22)".

7. Non-blocking (draft section 3). (a) The reference draft is in the repository (commit `e2fdbfb`) and touches A15, C3-8, A36 fork F76, A31, the plan, the rulings and the board; its own text says "No passage in C3-1 or C2-3": the draft's t-9673 lines (P46, P47 overlap, `estimate, not verified`) are now false; say none. (b) Draft L14-6 rewrites C4-3's G6.P message (what it reads from C3-5's facts lists; L-14 rereview finding 14 is about exactly that list), while P3 relies on "Project places" being shown at G6.P and P42 hangs the branch question on G6.P: a shared meaning with no text overlap; name it so whichever lands second adds "Project places" to the G6.P read. (c) The base line is answered: Olds 52/52 at HEAD.

8. Non-blocking (`forge/board/plan.json`, the Lead's). A2's board title "Защитить корень продукта от записи" keeps "product root" after P13 renames the card "Product source read-only" -- the same class as the C4-8 title the Lead changed. Proposed: change it with the ruling (the Lead's decision).

## Seam and class notes

- No text overlap with siblings: 0 spans shared with the 20 L-14 r2 Olds and the 13 reference Olds (script below); cards disjoint.
- Rulings F1, F3-F6 (a) are the Lead's; findings 1-3 keep F1 (a) and bound it, no fork reopened.
- 2g "A found practice ... never widens rights: write roots, result places outside the granted roots ..." already scopes result places to outside: holds with P3 (a place is no root).

## Spot-checks

- Every Old once at HEAD, every New absent: script over the 52 `**P<n>**` lines -> 52 x `old 1 new 0`; each Old located under the card the draft names (nearest `### ` heading printed).
- Spec parts unchanged since `b857ae62`: empty diff; control `5b7fa9bc..HEAD`: 9 files.
- `read only permission rows`: part3 1, part4-2 1 (control `never a permission`: 3 hits incl. both).
- `under a .product. root` over the spec parts: 6 (part4-2 2, part4 1, part7 3), all passaged except A2's correct Delivers line.
- New-text pointer regex: 0 added; control string `part3b:48 U-12 p1b draft a.md:3 TQ-52` -> 6/6.
- `delivery` row writer: C3-5 and C3-7 "records a `delivery` row through `record.py`", `sha256` by `record.py add` from the file (finding 1 premise).
- Board titles: A2 "Защитить корень продукта от записи", C4-8 "Договор доставки кейсов и багов (по умолчанию Markdown)" (python json walk).

## Trail

Read: factory design (to "Что проверить до реализации"); the walk; the draft whole; plan "Что меняется", kept-hard table, Решила сама; W-305, W-314 (`forge/owner-words.yaml`); RULES Universality; frame axes 6, 7, 2e, 2g, Places, Keys; A2 whole; A22 whole; C4-4 Delivers, keys, edges; C3-4 whole; C3-5, C3-7 project differs and free agent; A35 Delivers, project differs, free agent; C3-6 ADOPTION and A10 edges sentences; C4-3 G6.P lines; L14-6; reference draft passage anchors; L-14 rereview and reference review sibling lines. Commands: `git rev-parse`, `git diff --stat` (above); `python3 -B scratchpad/t-9677-1/olds.py HEAD` (52/52); `overlap.py` (L-14: 0 overlaps); `refov.py` (reference: A15, C3-8, A36, A31 only); `news.py` (0 pointers); greps as in Spot-checks; `python -B forge/tools/refs.py check` (hand-back).
