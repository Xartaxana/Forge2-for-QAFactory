# Draft t-10012JGZ: one work tracker, phase 4 (cleanup: plan.json and the texts that state the order of work)

Brief: forge/specs/20261209-one-work-tracker-plan.md (v6, W-475HOU): Phases row 4, "Что меняется" (Тексты с порядком, Доска), "Чего план сознательно не делает", "Ответы владельца". Inputs: the accepted phases 1-3 draft forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (its phase-4 deferrals: the N5 README line, its section 5 words.py row, its "prose out of scope" line, its section 7 line on import-board and plan.json); scout table (1) of forge/specs/reviews/20261209-t-9980JGZ-work-carriers.md (the 8 carriers); the Lead's readers list /tmp/claude-0/s/162320899550/scratchpad/tq1-1/ctx4.txt; N5 head /home/user/wt/t-10009JGZ/forge/board/serve.py (no plan.json read).
designer: this file once accepted. manifest-skip: none.
Base: main after N5 (t-10009JGZ, under review) and N6 merge (plan: phase 4 waits for phases 2 and 3). Each node is its own PR (W-471HOU). Node numbers go on from the phases 1-3 draft (N7..N9); edges E17.., invariants I10.., forks F9.. so that no key clashes with that draft.

## 0. Contradictions in the brief and dispatch

- C8. Success check 2 (plan) wants 8 carriers -> 1, but the same plan keeps two of the 8: the owner-words registry ("Не трогает реестр слов владельца") and the archive plan's "Порядок фаз" (forge/archive is history; check_coverage.py reads its phase list as data keys). Only 6 carriers are live text (measured, section 7). F12.
- C9. The plan lets the designer pick "remove or print from the store" for FACTORY section 13 and the BOOT line by cost; the dispatch says both are an Architect document and a boot file whose change is proposed text. The draft picks the road by cost (pointer, small choice s1) and leaves the words to the Architect (N9 gate, F13, F14).
- C10. The dispatch non-goal "rule files are not cleaned (W-474HOU (1))" meets three readers of the BOOT state line that say what goes there: forge/COORDINATOR.md (Journal: "the state line to forge/BOOT.md"), .claude/skills/session-handoff/SKILL.md ("the state line of forge/BOOT.md is current"), forge/carriers.json row 6. Deleting the line makes two rule texts point at nothing. F13 (a) keeps a state line (a pointer) so no rule file changes.
- C11. Not in the brief: words.py::boot_findings demands the line `phase <n>: <state> -- <date>` exactly once (EXEMPT[1]; history card B1 K2). Deleting the BOOT line turns the CI job `words` red; N9 changes the check with the line.
- C12. Not in the brief: import-board is the only writer of the record field `doc` (worklist.py: `"doc"` written at import only; add and set take no --doc), and the open build record L-394JGZ (key BOARD) has `doc: board/plan.json`. check_coverage.py asserts every doc exists, so deleting plan.json reds it and removing import-board leaves `doc` with no producer. N7 adds `--doc` to add and set and repoints L-394JGZ.
- C13. Facts line "4 specs": forge/specs holds 5 files naming plan.json outside reviews (ins1-install-entry draft 2, spec-walk plan 1, spec-walk prestart-gaps part2 draft 3, the one-tracker plan 4, drafts/p1-3 21; Grep count). All are records: unchanged.

## 1. Section 1: variety, invariants, checks

variety: none -- a forge cleanup; no factory/ path and no customer project reads the work list, the board, BOOT or FACTORY section 13 (plan, "Что затронуто"). project differs / free agent: not asked (not a factory node). factory/ invariants touched: none.

Invariants (each node's DoD re-checks those it touches; I1-I9 of the phases 1-3 draft stand):
- I10 one place: after phase 4 the success measure (section 7) lists forge/worklist.yaml alone.
- I11 history resolvable: every `carried` value `forge/board/plan.json@<sha>` (394 records, all `ba28d47ef877`) still yields the bytes by `git show <sha>:forge/board/plan.json` from origin/main.
- I12 history untouched: no forge/archive file and no owner-words.yaml record is edited; a move into forge/archive is a byte-identical rename or a verbatim block.
- I13 every field has a producer: `doc` gets add/set before its only writer (import-board) leaves.
- I14 BOOT stays valid: `words.py check` green on BOOT, boot_page ceiling 5120 bytes (forge/budgets.json) not raised (the new line is shorter).
- I15 rule files unedited (W-474HOU (1), dispatch non-goal): CLAUDE.md, forge/COORDINATOR.md, .claude/agents, .claude/skills untouched; their "state line" texts stay true (F13 a).
- I16 one road (siblings axis 1): BOOT and FACTORY point at the store, never hold a second copy of the order (printing into a file is a second copy; s1).

Checks added, altered or removed (owner; class):
- K-h words.py BOOT state line: the required exempt line moves from `phase <n>: <state> -- <date>` to `state: <what> -- forge/worklist.yaml`; data (code), its form accepted by the Architect (judgment); presence.
- K-i words.py: a BOOT line starting `phase <n>:` is red ("order of work on BOOT"); data; shape. It guards I10 against the rule text that still tells sessions to write a state line.
- K-j words.py::cite_findings: the scope exemption for `forge/board/plan.json` removed (dead once the file is gone); data; xref.
- K-k worklist.py add/set `--doc`: doc_problem (path relative to forge/, 1-200 characters); data; shape. Existence stays check_coverage's.
- K-l worklist.py check: info `<id>: carried <sha> not found locally (<git words>)`, the twin of the existing commit info line; data; xref (info, never red: a shallow CI clone lacks history).
- Removed with import-board: the phases 1-3 draft's K-f refusals (the one-shot ran; a rerun was already refused).

Direction of error: K-h and K-i gate the push (CI job `words` under `all-green`) and err RED: on a BOOT with no pointer, two pointers, or a `phase <n>:` line (door: the pointer line; the order goes into the store through worklist.py). A capitalised `Phase 1:` or a `phase 1` with no colon passes (accepted: the old form was lower case with a colon). K-l errs toward INFO (never blocks); K-k errs REFUSED on a malformed path (store bytes unchanged).
Adversarial inputs (node test tables): BOOT with the pointer and `phase 2: x -- 2026-12-10`; the pointer naming another file; `--doc` absolute, `forge/`-prefixed, `..`, 201 characters, a backslash; a carried sha absent from the box's history.

## 2. The eight carriers: fate and the invariant each protects

| # | carrier (table (1)) | fate | node | invariant protected |
|---|---|---|---|---|
| 1 | forge/board/plan.json | REMOVED (git rm); history by `git show ba28d47ef877:forge/board/plan.json` (F9) | N7 | I1 one writer, I10 one place, I11 history |
| 2 | forge/worklist.yaml | STAYS: the one place (order = milestone then number, phases 1-3) | -- | I1, I2, I10 |
| 3 | forge/owner-words.yaml | STAYS untouched: her words verbatim, not a queue; store records cite them in owner_source and owner_ids (plan: "Не трогает реестр") | -- | P27 verbatim words, I12 |
| 4 | forge/specs/do-koda-fabriki.md | REMOVED to forge/archive/do-koda-fabriki.md (rename, 100 %); citations resolve by words.archive_twin | N8 | I10, I12 |
| 5 | spec-walk plan, section "Что осталось до старта кода фабрики" (with "Состояние на 09.12.2026") | REMOVED: the block moves verbatim to forge/archive/20261208-spec-walk-light-plan-remaining.md; one POINTER line stays (F15) | N8 | I10, I12; open items keep a record each (N8) |
| 6 | forge/FACTORY.md section 13 (phase table 0-4, "далее") | becomes a POINTER to the work list; Architect's text (F14) | N9 | I10, I16; FACTORY stays the factory description BOOT routes to |
| 7 | forge/archive/20261125-forge2-light-factory-plan.md, "#### Порядок фаз" | STAYS (history); check_coverage.py keeps reading its phase list as keys (`Фаза n`, `phase-<n>` milestones); words.PLAN keeps its `(plan <h>)` keys (F12) | -- | I12 |
| 8 | forge/BOOT.md state line `phase 1: ... -- 2026-11-27` | becomes a POINTER state line `state: order, milestones and priority of work -- forge/worklist.yaml`; Architect's text (F13) | N9 | I10, I14, I15 |

## 3. plan.json: its remaining readers, each with its change

| reader | what it reads | change |
|---|---|---|
| forge/board/serve.py | `PLAN`, `save`, N4's guard (main checkout) | none in phase 4: N5 deleted them (N5 head: Grep `(?i)plan\.json` 0 hits in serve.py and test_serve.py) |
| forge/tests/test_serve.py | plan fixtures | none in phase 4 (N5) |
| forge/tools/worklist.py `import-board` (PLAN_REL, plan_read, plan_sha, RAW_STATES, shape_causes, id_causes, import_state, import_stage, import_card, import_plan, import_report, cmd_import_board, parser row, COMMANDS row, docstring line) | the file, once | DELETED (F11). KEPT: CARRIED_PREFIX, `carried` in STATE_FIELDS, record_problems' carried check, column_of (serve.py reads it), new_record, change_field |
| forge/tests/test_worklist.py | test_import_board_world, _refusals, _refuses_her_number, _once_and_dry_run and their plan helper | DELETED with the command; test_title_required_and_carried_and_stored_shapes kept (carried shape) |
| forge/tools/words.py::cite_findings | literal `"forge/board/plan.json"` (scope exemption) | literal removed: `rel != WORKLIST` (K-j) |
| forge/board/answers.py `BOARD_ANSWER = "forge/board/plan.json#question?"` | a parse key of owner-words carriers (4 records before N5, every board answer since: N5's serve.py writes `answers.BOARD_ANSWER + urlencode(...)`) | literal KEPT as a key, one comment line says it is never a path read (F10) |
| forge/worklist.yaml L-394JGZ `doc: board/plan.json` | check_coverage asserts the file | `set L-394JGZ --doc specs/20261209-one-work-tracker-plan.md` through the tool (N7) |
| forge/worklist.yaml 394 `carried` values | history | unchanged; resolvable (I11, N7 step 0, K-l) |
| forge/owner-words.yaml (4 carriers, 4 executed_in `forge/board/plan.json · L-n`, W-468JGZ asked) | provenance text | unchanged; words.py judges a carrier only for `file:line` tokens (words.carrier_exempt), none here |
| README.md | N5 already replaced the plan.json pointer (N5 head line 21) | the do-koda sentence leaves in N8 |
| forge/specs/** (5 files, C13), forge/archive/** (148 files, ctx4) | prose | unchanged (records, history) |

## 4. Nodes

Order: N7 and N8 in parallel (disjoint owns; both may write forge/worklist.yaml only through worklist.py, merged by the store driver); N9 after N7 (shared words.py, test_words.py) and after the Architect accepts its proposed text. Every node: one narrow pytest run after the last edit. N7 and N9 touch MECHANISM paths (forge/tools/, forge/*.md): their commits carry the axis block of forge/COORDINATOR.md (Cost of a mechanism: `axis 1: covered -- <how>`) and a `tier:` line.

### N7 (phase 4): plan.json deleted; its code readers follow

owns: forge/board/plan.json (delete), forge/tools/worklist.py, forge/tests/test_worklist.py, forge/tools/words.py, forge/tests/test_words.py, forge/board/answers.py (one comment), forge/worklist.yaml (through worklist.py only)
- Step 0, measure before deleting (One experiment): `git fetch origin main && git merge-base --is-ancestor ba28d47ef877 origin/main; echo $?` and `git cat-file -e ba28d47ef877:forge/board/plan.json; echo $?`. Both 0: go on (F9 a). Otherwise stop and hand back `snag: carried sha not on main -> I11 breaks on delete -> F9 (b)`.
- `git rm forge/board/plan.json`.
- worklist.py: delete the import-board names of section 3; drop `--dry-run` from the store_true tuple when no other subcommand takes it; delete any helper left with no caller (Grep each name; `git` stays: tags, base_check, merges use it). The comment above CARRIED_PREFIX says: carried names the plan.json bytes the one-shot import read (L-219HOU); the file left in phase 4; `git show <sha>:forge/board/plan.json` reads them.
- worklist.py: `--doc PATH` on add and set; refused by doc_problem with its text; `set --doc none` drops the field; usage lines name it. MERGE_RULES already has `doc` (I5 holds).
- worklist.py cmd_check: info `<id>: carried <sha> not found locally (<first line of git's words>)` when `git cat-file -e <sha>:forge/board/plan.json` fails, one git call per distinct sha (cached), beside the commit info line (K-l).
- Store, same PR (W-471HOU): `python -B forge/tools/worklist.py --session <S> set L-394JGZ --doc specs/20261209-one-work-tracker-plan.md`.
- words.py::cite_findings: `rel not in (WORKLIST, "forge/board/plan.json")` -> `rel != WORKLIST`.
- answers.py: one comment line above BOARD_ANSWER: "a parse key of board-answer carriers in forge/owner-words.yaml, kept after plan.json left (phase 4); never opened as a path".
test (strongest first):
- test_set_doc (one table, through `box`): add and set `--doc specs/x.md` stored; `set --doc none` drops it; `/x`, `forge/x`, `a/../x`, 201 characters, a backslash -> refused with doc_problem's text, store bytes unchanged (hash). expected from: doc_problem, K-k.
- test_carried_after_import_board: `worklist.py import-board` exits 2 (argparse: invalid choice); in a box whose git history holds forge/board/plan.json at commit X, a done record carrying `forge/board/plan.json@X` -> `check` green, no carried info; carrying `@0000000` -> info `carried 0000000 not found locally`, exit 0. expected from: I11, the commit info precedent (cmd_check).
- test_words.py, one row in the scope table: a fixture `forge/board/plan.json` citing a factory-scope record with scope_by owner -> red "scope mismatch" (exempt before). expected from: K-j.
DoD: step 0 exits 0 and 0 in the hand-back; `python -B -m pytest forge/tests/test_worklist.py -q -k "doc or carried or import"`; `python -B -m pytest forge/tests/test_words.py -q -k scope`; `python -B forge/tools/worklist.py check` green; `python -B forge/board/check_coverage.py` prints its line with no assertion; `python -B forge/tools/words.py check` and `python -B forge/tools/refs.py check`: no red that is absent at the base; Grep `(?i)plan\.json` over forge/ *.py: hits only CARRIED_PREFIX, the carried check text, answers.py BOARD_ANSWER, test_worklist's carried rows (control: the same Grep at the base, 25 hits in 7 files with plan.json itself).

### N8 (phase 4): the order documents leave the live tree

owns: forge/specs/do-koda-fabriki.md -> forge/archive/do-koda-fabriki.md (git mv), forge/specs/20261208-spec-walk-light-plan.md, forge/archive/20261208-spec-walk-light-plan-remaining.md (new), README.md, forge/worklist.yaml (through `worklist.py add` only)
- `git mv forge/specs/do-koda-fabriki.md forge/archive/do-koda-fabriki.md`, bytes unchanged (its inner links were already stale; archive is not link-checked).
- Spec-walk plan: the block from `## Что осталось до старта кода фабрики` to the end of `### Состояние на 09.12.2026` (the file's end) moves verbatim to the new archive file under one head line: `Перенесено из forge/specs/20261208-spec-walk-light-plan.md при уборке фазы 4 плана одного трекера: порядок и состояние работ живут в forge/worklist.yaml.` In its place one line: `Остаток работ и их порядок — в списке работ (доска, \`python -B forge/tools/worklist.py list\`); прежний раздел — forge/archive/20261208-spec-walk-light-plan-remaining.md.`
- Open items of the moved block, each mapped to an open record id in the PR text: O3 (agree the revocation, pass the scenario again); the manual pass of the five unlike projects; the repeat of the 27-28 November scenarios (W-219, W-222 acceptance); the owner's approval of forge/FACTORY.md (L-204HOU). One with no open record gets `worklist.py --session <S> add --kind task --topic <t> --text <en> --title-ru <ru> --milestones precode`.
- README.md (N5's line): drop the one sentence `Обязательные зависимости описаны отдельно в [решениях о порядке работ](forge/specs/do-koda-fabriki.md).`; the rest of the line stays.
test: none -- documents and a rename; witness: the markers `^## Порядок работ` and `^## Что осталось до старта кода фабрики` have 0 hits over the live tree (section 7's command, before N9 its output lists them no more); Grep `do-koda` over README.md 0 hits (control: `worklist\.yaml` in README.md 1 or more).
DoD: `git diff --stat -M` shows the rename at 100 % similarity; the archive file's body equals the removed block byte for byte (compare by script); `python -B forge/tools/words.py check` and `python -B forge/tools/refs.py check`: no red absent at the base (a cited forge/specs/do-koda-fabriki.md reads as archived); the open-item map in the PR text.

### N9 (phase 4): FACTORY section 13 and the BOOT state line become pointers (the Architect's text)

Gate: dispatched only after the Architect accepts or replaces the two proposed texts below (FACTORY.md is the Architect's document, BOOT.md the boot page); the builder applies the accepted text verbatim, and K-h's pattern follows the accepted BOOT line.
owns: forge/FACTORY.md, forge/BOOT.md, forge/tools/words.py, forge/tests/test_words.py
- PROPOSED FACTORY.md section 13 (Russian, verbatim; the table goes, the three paragraphs after it stay; the Architect may also cut the A27 and A25 sentences, whose placement the records A27, A25 carry, F14 b):

```
## 13. Что строится и в каком порядке

Порядок работ, вехи (фазы и контрольные точки на одной временной оси) и номера по порядку живут в одном месте — в списке работ `forge/worklist.yaml`; их показывают доска и `python -B forge/tools/worklist.py list`. Своей нумерации фаз в этом документе нет.
```
- PROPOSED BOOT.md line in "Decisions and state", replacing `phase 1: the forge 2 skeleton is being built; the session moved to forge 2 -- 2026-11-27` (68 bytes against 72): `state: order, milestones and priority of work -- forge/worklist.yaml`. The line above it (factory coding waits for the manual review and the agreed architecture) is a start condition, not an order: kept.
- words.py: EXEMPT[1] = `re.compile(r"state: .+ -- forge/worklist\.yaml")` (fullmatch, as now); boot_line, after the id checks and before the exempt patterns: a line matching `re.match(r"phase \d+:", s)` returns `order of work on BOOT: it lives in forge/worklist.yaml (door: a milestone or number through worklist.py)`. "Exactly once" unchanged. The usage docstring names the new class.
test (strongest first):
- test_boot_state_line (one table, test_words.py): the pointer once -> 0 red; absent -> `exempt line 2 must stand exactly once, found 0`; twice -> `found 2`; `phase 2: x -- 2026-12-10` beside the pointer -> `order of work on BOOT`; the pointer naming `forge/plan.md` -> `found 0`. expected from: F13 (a), K-h, K-i.
- BOOT_OK's state line becomes the pointer; the B1 class rows already in the table stay green with it (one constant edit).
DoD: `python -B -m pytest forge/tests/test_words.py -q -k boot`; `python -B forge/tools/words.py check` on the real repo: green on BOOT; the CI rule-cuts and size jobs green (BOOT is a rule-cuts file; boot_page 5120); section 7's command prints `forge/worklist.yaml` alone (run after the last of N7-N9 merges; the Lead runs it if N9 lands first).

## 5. Edges

- E17 the carried sha is not on origin/main (a squash or an unpushed session commit): N7 step 0 stops before the delete; F9 (b) keeps the bytes in forge/archive. I11.
- E18 a fresh or shallow clone lacks the object: K-l prints info, never red; CI stays green.
- E19 a branch cut before N7 that edits plan.json: git reports modify/delete, loud. No writer exists after N4 (guard) and N5 (save deleted), so none is expected.
- E20 the owner's board on a checkout still holding plan.json: N5's serve.py never reads it; the next pull deletes it (phase 5 reads main).
- E21 a record whose doc or ref source names a moved or deleted file: check_coverage asserts. Measured: L-394JGZ only (`"(doc|source)": "[^"]*board/[^"]*"` 1 hit; no doc or source names do-koda or the spec-walk plan, control `"doc": "worklist.yaml"` many). N7 repoints it.
- E22 owner-words carriers starting `forge/board/plan.json#question?`: opaque keys; no reader opens them; board answers keep their carrier form (F10 a).
- E23 a citation of forge/specs/do-koda-fabriki.md (records, history notes): words.twin_state reads it as archived, no red.
- E24 a session follows COORDINATOR's "the state line to forge/BOOT.md" and writes `phase 2: ...`: K-i red in CI (beside the pointer) or K-h red (in its place). I10.
- E25 N9 merges before N7 or N8: the measure still lists plan.json or the specs; the Lead runs it after the last merge (N9 DoD).
- E26 phase 1a adds build records later: `add --doc` (N7) gives them a doc; before N7 they have none (the board shows the feature's source links, as today).
- E27 words.py's citation count drops by plan.json's W-ids (ownerIds were judged there): a printed count only; CI judges reds.

## 6. Readers of every touched file

Readers list by the Lead (ctx4.txt, `python -B forge/tools/dispatch.py context --all` at HEAD b98d9cbb for the seven files plan.json, do-koda, spec-walk plan, FACTORY.md, BOOT.md, README.md, answers.py; mechanism: FACTORY.md and BOOT.md), answered line by line; files the draft adds (worklist.py, test_worklist.py, words.py, test_words.py, the new archive file, the store) by Grep.

| file (readers outside owns) | reader | answer |
|---|---|---|
| forge/board/plan.json (153) | 148 under forge/archive | history: unchanged |
| | forge/board/serve.py, forge/tests/test_serve.py | unchanged in phase 4 (N5 removed the read) |
| | forge/tools/worklist.py, forge/tests/test_worklist.py, forge/tools/words.py | change in N7 (section 3) |
| forge/specs/do-koda-fabriki.md (3) | 3 under forge/archive/reviews | unchanged; the path resolves as archived |
| | README.md (outside READER_ROOTS, Grep) | changes in N8 |
| | forge/owner-words.yaml 5, forge/worklist.yaml 2 (RECORDS) | unchanged (text; archived twin) |
| forge/specs/20261208-spec-walk-light-plan.md (25) | 25 under forge/archive | unchanged: the file stays, they link the file, none links the section (Grep `(?i)что-осталось` 0 outside the plan and two reviews) |
| forge/FACTORY.md (21) | 17 under forge/archive | unchanged |
| | forge/hooks/session_start.py (prints the path) | unchanged |
| | forge/tools/words.py::factory_design_findings, forge/tests/test_words.py | unchanged: the proposed text cites no W/D id |
| | forge/worklist-rows.yaml (epic sources `FACTORY.md`, no anchor) | unchanged (Grep `(?i)FACTORY\.md#` 0; control `(?i)FACTORY\.md` 22 hits in 14 files) |
| forge/BOOT.md (83) | 63 under forge/archive | unchanged |
| | .claude/agents/architect.md, .claude/skills/boot-diet/SKILL.md, CLAUDE.md, forge/PRINCIPLES.md | unchanged (route to BOOT) |
| | forge/COORDINATOR.md, .claude/skills/session-handoff/SKILL.md, forge/carriers.json (the state line) | unchanged: a state line stays (F13 a); change under F13 (b) only |
| | forge/budgets.json (boot_page 5120, rules_coordinator 60416) | unchanged ceilings; BOOT 4 bytes shorter |
| | forge/calibration.md (rows 33(h), B1) | unchanged |
| | forge/hooks/session_start.py (prints BOOT whole) | unchanged code; output 4 bytes shorter |
| | forge/mechanisms.json, forge/refs.json, forge/rule-cuts.json | unchanged (no row names the state line; rule-cuts scans BOOT: N9 DoD) |
| | forge/tests/test_hooks.py, test_rule_cuts.py, test_seeded.py, test_start_tools.py, test_token_tools.py | unchanged (fixtures; Grep `phase 1:` hits test_words.py only) |
| | forge/tests/test_words.py, forge/tools/words.py | change in N9 |
| README.md (62) | 60 under forge/archive | unchanged |
| | forge/tests/test_refs.py, forge/tests/test_words.py | unchanged (the string `README.md:12` in fixtures) |
| forge/board/answers.py (3) | 3 under forge/archive | unchanged |
| | forge/board/serve.py, forge/tools/worklist.py (importers; not in ctx4) | unchanged: a comment only |
| forge/tools/worklist.py (import-board names: 48 hits in 5 files) | forge/tests/test_worklist.py 14 | N7 |
| | forge/board/serve.py 1 (N4's guard comment) | gone at N5 head (0 hits) |
| | forge/refs.json 1, forge/owner-words.yaml 1 | prose: unchanged |
| | `--doc` readers: the box cli of test_worklist.py; foreign_write.py (gates owner-set argv only); the pane (view --json) | N7; unchanged; unchanged |
| forge/tools/words.py (EXEMPT, boot_line: Grep) | forge/tests/test_words.py | N7, N9 |
| | measure/runs/forge-roles/critic/20261126/set/T5/input/change.diff (a frozen copy of EXEMPT) | unchanged (exam input, non-goal W-375) |
| forge/archive/20261208-spec-walk-light-plan-remaining.md (new) | words.py (EXEMPT_DIRS skips forge/archive) | not judged |
| forge/worklist.yaml (through the tool) | read_store readers (board, list, line, view, check_coverage, session start) | unchanged code; L-394JGZ's doc, maybe N8's added records |

Blind spots of the critic's readers-search line (.claude/agents/critic.md):
- transitive readers: check_coverage.py via the store's doc fields (E21), session_start.py via BOOT and `line`, the board's `/source` allowlist via record docs (N5: L-394JGZ's doc would 404 without N7), words.py via rule_files walking forge/ (plan.json was walked).
- a built path or name: answers.py BOARD_ANSWER (F10), words.py's literal (K-j), worklist.py PLAN_REL and CARRIED_PREFIX. Grep `(?i)plan\.json` over READER_ROOTS less RECORDS: outside forge/archive 25 hits in 7 files (answers.py 1, plan.json 1, serve.py 3, test_serve.py 3, test_worklist.py 9, words.py 1, worklist.py 7; main checkout, before N5); forge/archive 148 files (ctx4); .claude, factory, measure/tools, .github, CLAUDE.md, AGENTS.md: 0 (control: `(?i)BOOT\.md` under the same glob 7 hits in 4 files).
- a pinned value: `phase \d+: .+ -- \S+` (words.py EXEMPT) 1 live hit plus test_words.py BOOT_OK; `phase 1:` in tests: test_words.py only; carried sha `plan\.json@ba28d47ef877` 394 lines = `plan\.json@[0-9a-f]+` 394 lines (one sha).
- a short stem: `board`, `phase` are common words; the measure uses anchored markers.
- prose out of scope: forge/specs plans and drafts naming plan.json (C13), forge/specs/20261202-factory-security-plan.md ("Место в порядке фаз плана фабрики — 7а"), spec part5's "after B1 the state line is BOOT's": F16.
- stale base: base 51b95e27 is origin/main: no (origin/main ref 4f54aab9 at the last fetch; ctx4 at b98d9cbb). The nodes cut from main after N5 and N6 merge.

## 7. Success measure (plan check 2: 8 places with order -> 1) as a command

```
git grep -lE '^[|] Фаза [|] Что [|] Состояние [|]|^phase [0-9]+: |^## Порядок работ|^## Что осталось до старта кода фабрики|"milestones": [[]' -- . ':!forge/archive' ':!logs' ':!forge/specs/reviews' ':!forge/specs/drafts' ':!forge/tests'
```
Expected after N7-N9: one line, `forge/worklist.yaml`. Positive control, measured now with the Grep tool (same pattern with `\|` and `\[`, same exclusions, count mode): 6 files -- forge/BOOT.md 1, forge/FACTORY.md 1, forge/board/plan.json 184, forge/specs/20261208-spec-walk-light-plan.md 1, forge/specs/do-koda-fabriki.md 1, forge/worklist.yaml 183. The Lead runs the git grep once before N7 as the same-tool control (expected the same 6 paths). The two carriers outside the count (owner-words, the archive plan) stay by F12. One marker per carrier: plan.json and the store by `"milestones": [`, FACTORY by its table head, BOOT by the old state-line form, do-koda and the spec-walk plan by their headings.

## 8. Small choices closed by the designer

- s1 Pointer, not printing: a generated table or line in FACTORY or BOOT is a second copy of the order (the measure would find two files) and needs a freshness check; the pointer costs no code for FACTORY and three lines for BOOT. `worklist.py line` already prints the top with its milestone at session start (N6), which is the live "where we are".
- s2 L-394JGZ's new doc is the one-tracker plan (the board card's design source); a later archive of that plan is the general doc case (check_coverage names it).
- s3 K-l is info, cached per sha, beside the commit info line (one form); it mirrors `commit not found locally`.
- s4 `set --doc none` drops the field (the `--milestones none` form).
- s5 N8's archive file name `<plan>-remaining.md`: the live plan keeps its name, so words.archive_twin is not needed for it.
- s6 README: only the do-koda sentence leaves; N5's text stands.
- s7 N7 and N8 in parallel, N9 last; the success measure is a DoD command, not a CI job. Offered, not a fork: a CI row running section 7's command (a standing guard for I10) if the Lead wants one.
- s8 The "phase" red (K-i) is matched case-sensitively with a colon, the old form exactly.

## 9. Reading trail and measurements

Read: CLAUDE.md (start block); the brief whole; the phases 1-3 draft whole; the scout digest whole; ctx4.txt; worklist.py (import section 907-1052, doc_problem, cmd_check's commit info, the parser and COMMANDS); words.py (constants 25-74, rule_files, cite_findings, boot_line, boot_findings); answers.py whole; check_coverage.py whole; BOOT.md whole; FACTORY.md section 13; do-koda-fabriki.md (head 60 lines); spec-walk plan (headings, 250-276); owner-words.yaml W-466JGZ..W-479JGZ (whole records; W-474HOU (1), W-479JGZ owner away); carriers.json; budgets.json (BOOT rows); mechanisms.json (words.py, worklist.py rows); siblings.md; COORDINATOR.md (Cost of a mechanism); dispatch.py MECHANISM, READER_ROOTS, RECORDS; critic.md blind-spot line; history card B1 (forge/archive/spec-history/...part4b.md); .gitattributes; N5 head serve.py and README.md (Grep, line 21).
Measured with Grep (no shell; each negative with a same-shape control):
- `(?i)plan\.json` counts: repo less archive, logs, reviews 15 files; forge/ *.py 25 hits in 7 files (above); N5 worktree *.py: serve.py and test_serve.py 0 (control: answers.py, words.py, worklist.py hit there).
- worklist.yaml: `plan\.json@ba28d47ef877` 394 = `plan\.json@[0-9a-f]+` 394; `"(doc|source)": "[^"]*board/[^"]*"` 1 (L-394JGZ); `do-koda-fabriki|20261208-spec-walk-light-plan` 2 (history note, L-219HOU text), none a doc or ref source; keys A27 and A25 present.
- the git object ba28d47ef8776bdb22cfb6d2f74e02d2a69fbc91 exists loose in this checkout (Glob .git/objects/ba/); its reachability from origin/main is not measured (no shell).
- import-board names: 48 hits in 5 files. EXEMPT/boot_line/BOOT_OK: words.py, test_words.py, one frozen diff. `(?i)что-осталось|Что осталось до старта` 3 files. `(?i)FACTORY\.md#` 0 (control 22).
- section 7's pattern: 6 files (above).
Estimates (the Lead runs): carried sha on main (`git merge-base --is-ancestor ba28d47ef877 origin/main; echo $?`, N7 step 0); BOOT bytes after N9 at most 5120 (`wc -c forge/BOOT.md`); session-start bytes at most 9500 (`python -B forge/hooks/session_start.py < /dev/null | wc -c`); this file's bytes (`wc -c`; about 30,000, estimate).

## 10. Forks (nodes follow the recommendation unless the Lead rules otherwise; owner away, W-479JGZ)

- F9 plan.json's fate. (a) RECOMMENDED: delete; history by `git show ba28d47ef877:forge/board/plan.json`, conditional on N7 step 0 (both exits 0). (b) `git mv` to forge/archive/20261209-board-plan.json: bytes survive any squash; cost one archive file (words.py skips forge/archive; the measure excludes it). (c) keep it frozen in place: breaks success check 2 and invites a second writer.
- F10 BOARD_ANSWER. (a) RECOMMENDED: keep the literal as an opaque key plus a comment; cost none. (b) a new prefix `forge/worklist.yaml#question?` for new answers, both prefixes parsed (a tuple in board_answers); cost about 3 lines and a test, two carrier forms in the registry. (c) rewrite the 4 old carriers: edits her registry's provenance (against the plan and I12).
- F11 import-board after the run. (a) RECOMMENDED: delete the command and its tests, keep the carried check (minimum code; a rerun is refused anyway). (b) keep it: it refuses "runs once" or a missing file; about 150 lines of dead code and four tests kept.
- F12 the measure's scope. (a) RECOMMENDED: count live text (section 7: less forge/archive, logs, reviews, drafts, tests); owner-words (words, not a queue) and the archive plan (history) stay; the Lead tells the owner "8 -> 1, counted as 6 live -> 1; the registry and the archive plan stay as records". (b) also strip the order from the archive plan: edits history and moves check_coverage's phase keys onto milestone records; cost a check_coverage change and an archive edit.
- F13 the BOOT state line (Architect's text). (a) RECOMMENDED: a pointer state line `state: ... -- forge/worklist.yaml`, K-h and K-i; no rule file edit (I15). (b) delete the line; words.py drops EXEMPT[1]; carriers.json row 6 and the two rule lines (COORDINATOR, session-handoff SKILL) amended: needs the Lead to lift the dispatch non-goal (W-474HOU (1)). (c) print the line from the store into BOOT: a second copy (s1).
- F14 FACTORY section 13 (Architect's text). (a) RECOMMENDED: the table becomes the pointer paragraph, the A27 thin-pass, A25 and acceptance paragraphs stay as design notes. (b) cut the A27 and A25 sentences too (their placement lives on records A27, A25). (c) a generated table (s1: rejected by cost).
- F15 the spec-walk section. (a) RECOMMENDED: the block moves verbatim to a new archive file, a pointer line stays; the plan's own fate stays with the Lead's specs cleaning (W-474HOU (2)). (b) archive the whole plan (forge/archive twin keeps its 25 readers resolving): decides another work row's file.
- F16 order statements outside the 8 (Fix the class, another zone): forge/specs/20261202-factory-security-plan.md ("Место в порядке фаз плана фабрики — 7а"), spec part5's "after B1 the state line is BOOT's", spec part2's "Order (plan «Фазы»)" card-dependency lines. (a) RECOMMENDED: not carriers of the queue (design dependencies and their reasons); the Lead names them in the specs-cleaning work row (W-474HOU (2)), executor the Lead. (b) widen N8 to edit them: another work row's files.

Lead rulings 09.12.2026 (owner away, W-479JGZ; decided by the Lead, until the owner's word): F9 -> (b), measured: `git merge-base --is-ancestor ba28d47ef877 origin/main` exits 1 (the carried sha is on the session branch only), so plan.json is moved by `git mv` to forge/archive/20261209-board-plan.json and the carried pointer is read there; F10 (a); F11 (a); F12 (a); F13 (a); F14 (a), N9 still waits for the Architect; F15 (a); F16 (a) without a new record: the three lines state design dependencies, not the queue, so nothing is owed (dropped: no record -- not a carrier of order).
