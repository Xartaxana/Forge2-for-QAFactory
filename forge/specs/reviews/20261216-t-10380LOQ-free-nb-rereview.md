# Re-review t-10380LOQ: NB fix round (ba04d011..e1347a8f)

Critic, 16.12.2026. Base verdict: `forge/specs/reviews/20261216-t-10380LOQ-free-nb-record-brief-review.md` (F1-F8, T1-T6). Spec: nodes NB card, factory/RULES.md (Universality across projects). Tree: clone `scratchpad/t-10380LOQ-4` at e1347a8f, `git status --porcelain` empty before and after the probes.

## Verdict lines

- F1 (missing check page): fixed -- `fill.page` (brief.go:161-168) refuses `!found` for the executor and the checker alike; probe 1 killed.
- F2 (node answers in the commit): fixed for what ba04d011 lacked (`project differs:`, `free agent:`, invariants kept); the fix's own new limit has no answer -> F10.
- F3 (row count by regexp): residual, marked -- brief.go:26-28 `remains:` names P-NB1 and NS; the commit names it; L-476LOQ (state `open`) carries the P-NB1 note for NS.
- F4 (stage-id literals): fixed -- `roleOf` (brief.go:66-85) reads the role by row place as `routeSets` does (gates.go:184-196: grouped = `GroupsMax > 0`); part rows looked up by `f.id`; TestStageIDRenameInData green.
- F5 (length, nesting): fixed -- `slots` brief.go:106-160 = 55 lines; `evidenceTops` brief.go:274-289 nests 3 (not over).
- F6 (id rule): fixed for the listed inputs ("..", "CON", "x.", `a\b` now say "is not a request id"); the class is not closed -> F9.
- F7 (request over the bound): fixed -- refused before any write; a request of exactly `maxRecord` opens and its brief reads it (S4).
- F8 (broken knowledge.yaml): fixed by the Lead's ruling -- every knowledge read error prints "project knowledge: unavailable -- <err>" redacted, as context.go:131; Open goes on. A defect the branch brings in -> F11.
- T1 fixed (TestOpenRefusesBadRequests; CheckSlots rows), but see T7. T2 fixed (TestFinalIndex). T3 equivalent (unchanged). T4 the missing-page row added. T5 fixed (table cut; rows moved), but see T8. T6 not fixed -> T9.
- factory node: blocker -- F10.
- tests (Q5): fit_with_fixes -- 3 probes: 2 killed, 1 survived (T7); T8, T9.
- one road: fit -- no stage, project or host name in a branch (grep below); stage roles from the table rows.
- VARIETY: fit_with_fixes -- an unknown stage id refuses with its name; a stage the data adds between rows reads as executor and needs its `part_` rows (a refusal naming the row); F11 points an agent to a missing file.
- architecture: fit_with_fixes -- AR "Closed variety", "One artifact one writer", "Open variety", "Contracts" named by title in the commit; one reader per table kept (`rows.FreeStages`, `pagescheck.ReadIndex`, `knowledge.*`, `*Plan`); producer/reader of `knowledge.md` walked both ways -> F11.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F9 (`validID` beside `journal.ValidTicket`); the "unavailable" line has two producers (brief.go `unavailable`, context.go:131) -> P-NB2. `headingName` shared (selfcheck.go:85) closes the old duplicate.
- CODE QUALITY: fit_with_fixes -- dead branch record.go:31 (F9); the old unread results fixed (`no performer row`, PagePath `!ok`).
- hygiene: fit -- `grep -c $'\r'` = 0 in the 5 changed Go files (LF like before).
- class completeness: walked: every `rec.read` caller in brief.go (request.md, `page` x2, `checks/<n>.said.md` optional by design); every knowledge read (Index, Context, Selected -> unavailable); the id rule against the store's own path rule and journal's two name rules; `roleOf` against routeSets on 5 table shapes (S5); the knowledge.md producer against its two readers' texts (`part_knowledge`, `part_pointer`).
- failure_class: capability
- probe: 3 run -- 2 killed, 1 survived (T7)
- final verdict: blocker -- 1 blocking finding (F10), 5 fixes before merge (F9, F11, T7, T8, T9)

## Findings

F9 (fix before merge). record.go:30-35 `validID` is narrower than the store it guards and than the factory's one name rule. Input `a:b` -> `free: writing .light-factory/free/a:b/request.md: expected a relative work file` (store.go:55 refuses `\` and `:`; S2): F6's misnamed refusal stays for `:`. Input `a\nb` -> Open passes, `Rel` = `.light-factory/free/a\nb`: the `task` slot of every brief and the index.md heading break across lines (S2; `a\tb` too). Dead branch: `id == "." || id == ".."` -- `local.Component` refuses every trailing dot (store.go:70; S1), so only `""` and the separators are load-bearing. The existing rule: `journal.ValidTicket` (tickets.go:19-38: "", ".", "..", control runes and `/\:*?"<>|` by `badRune`, 64 bytes, then `Component`); free may import journal (journal imports only `local`; grep of `"factory/tools/free"` importers: 0, control `"factory/tools/journal"`: 3 files). The journal's own request ids are `r-` + 8 hex (journal.go:133, :309). Fix: Open calls the one rule (ValidTicket, or an exported rune check beside it) and drops the dead clauses; rows `a:b`, `a\nb`.

F10 (blocks merge). The fix adds a limit on the person's content -- a request over 1 MiB is refused (record.go:46-48) -- and the commit's `project differs:` has no clause for it (factory/RULES.md, Universality: "for each path, format, list, order and limit it fixes or changes"; a missing answer blocks). The refusal names a door ("put the long text in a file of the project and name it"), so the answer exists; it is not in the node's text. Fix: amend the message with one clause: the bound is the record read bound (`maxRecord`, collect's 1 MiB), the road is the door the refusal names.

F11 (fix before merge). Producer/reader of `knowledge.md` out of step on F8's branch. Open writes `knowledge.md` only from a readable store (record.go:96-101); the briefs read the store live. Input: knowledge.yaml broken at Open, repaired by its door before the next stage -> `Slots(free_execute)` knowledge = "...All project knowledge (1 rows) is in `.light-factory/free/t1/knowledge.md`..." and that file does not exist (S3); `part_knowledge` ("Every row whole is in `<task>/knowledge.md`") says the same on the planner and final. Sibling on the same surface (pre-existing, same fix): an empty store at Open with a row added before a later brief. Fix in brief.go: the pointer and index name `knowledge.md` only when the record holds it (otherwise the slot says the record has no copy); the shape is the Lead's word.

P-NB2 (proposed node, owner NE, which replaces `context --free`): one producer of "project knowledge: unavailable -- <err>" -- today brief.go `unavailable` and context.go:131 format it apart; NE leaves one. The coordinator of the tier opens it.

## Tests (Q5)

- T7 (fix before merge): probe 2 survived. brief_test.go:196-201 asserts only `err == nil` for ruling 1 (Slots on the checker) and the n-outside edge; with the checker reading broken (`GroupsMax > 9`) the stage reads as executor and fails elsewhere, the rows stay green. Assert the refusal texts ("needs its checker's number", "the plan names 2"). Whether TestFragmentSlotsEqualGolden kills the mutant: `estimate, not verified` (cap of 3 probes reached).
- T8 (fix before merge): TestOutcomeParagraph was cut; its rows now live at record_test.go TestOpenWritesRecord: "first paragraph only" -> p1, "no outcome" -> p2, "crlf" -> p3. "ends at the next heading" is claimed by p3's comment, but p3's first paragraph ends at the blank line before `C` (S6: "A B" with or without the heading stop), so no row checks the heading end any more. Fix: p3's Outcome `A\r\nB\r\n### Sub\r\nno\r\n` (no blank line), want `Gives: A B`.
- T9 (fix before merge, from T6): the card's row "index of the shipped craft pages" still has no row; index.md is read only over `miniPackage` (record_test.go:73; grep `index.md` over free tests: 1 read).
- New rows: one world per test; expected-value sources named; no duplicate row found (TestFinalIndex vs TestChosenKnowledgeSlots: the latter has no final row, base T2).

## Seam and class notes

- brief.go stays NQ's next file: `Slots`, `CheckSlots`, `proven` kept; `maker` is wrapped by `fill` (internal, no caller outside brief.go: grep `.results(|.knowledge(|roleOf(` -> brief.go only).
- selfcheck.go: `headingName` added, two call sites replaced, nothing reordered.
- `roleOf` on shapes (S5): [p,e,c,f] plan/exec/check/final; [p,e,f,c] -> f exec, c check, no final; [p,c]; [p]; [p,e,c,e,f] -> both e exec. Consistent with NG's reading.
- Not attached: the builder's mechanical layer (WALK, RATCHETS tails), `similar:`/`friction:` lines, a CI run of e1347a8f -- not run here.

## Spot-checks

- Stage literals: grep `free_\(plan\|execute\|check\|final\)` -> brief.go 0, record.go 0, gates.go 0; positive control brief_test.go 18.
- `Selected` returns unknown ids, not an error (knowledge.go:505-517), so "unavailable" fires only on a store read error.
- ReadBounded refuses only `len > limit` (store.go:177-179); request.md is written verbatim through `Create` (no redaction length change) -> "at the bound" holds (S4).
- Commit message: no Cyrillic (read).

## Trail

- Read: base verdict; nodes spec NB card; factory/RULES.md Universality; the diff (6 files); commit message; brief.go 28-47, function map; record.go 25-125; gates.go 23-24, 184-196; store.go 46-77, 167-203; tickets.go 18-52; journal.go 133-147; knowledge.go 500-545; context.go 125-135; assignments.yaml `part_knowledge`, `part_pointer`; free-stages.yaml; selfcheck.go 26-27, 155-170; brief_test.go 20-60, 190-202; worklist.yaml L-476LOQ.
- Control: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/pages_check/ ./tools/rows/` -> `ok factory/tools/free 0.249s`, `ok factory/tools/pages_check 0.233s`, `ok factory/tools/rows 0.673s`.
- Probes (`forge/tools/mutate_once.py --root scratchpad/t-10380LOQ-4`):
  1. brief.go `return "", fmt.Errorf("brief: page %s of %s: %v", ...)` -> `return t, nil`, TestSlotsRefusalsAndBrokenKnowledge -> `brief_test.go:208: a missing page: <nil>`, `outcome: killed`
  2. brief.go `case st.GroupsMax > 0:` -> `case st.GroupsMax > 9:`, TestSlotsRefusalsAndBrokenKnowledge -> `--- PASS`, `outcome: survived`
  3. record.go ``strings.ContainsAny(id, `/\`)`` -> `strings.ContainsAny(id, "")`, TestOpenRefusesBadRequests -> `"a/b": <nil>`, `written: [d free/]`, `outcome: killed`
- Scenario witnesses (not probes): copy `git archive e1347a8f factory` in `scratchpad/t-10380LOQ-crit-2`, `tools/free/crit_scenario_test.go`, `go test -run TestCritScenarios -v`:
  - S1 `Component(.)=the name ends in . or space; drop it Component(..)=<same> Component("")=<nil>`
  - S2 `id="a\nb" err=<nil> rel=".light-factory/free/a\nb"`; `id="a:b" err=free: writing .light-factory/free/a:b/request.md: expected a relative work file`; `id="a\tb" err=<nil>`
  - S3 `err=<nil> pointer="All project knowledge (1 rows) is in `.light-factory/free/t1/knowledge.md`..." knowledge.md stat=...no such file or directory`
  - S4 `open=<nil> slots=<nil> request len=1048576`
  - S5 as in Seam notes
  - S6 `"Only." "A B"`
  - S7 `"x." -> ...is not a request id: the name ends in . or space`; `"CON" -> ...Windows device name`; `".." -> ...name it with one folder name`
