# Re-review 2 t-10380LOQ: NB escalated round (e1347a8f..6ff3c039)

Critic, 16.12.2026. Answers: `forge/specs/reviews/20261216-t-10380LOQ-free-nb-rereview.md` (F9, F10, F11, T7, T8, T9). Rules: factory/RULES.md (Universality across projects; Closed variety; Open variety). Tree: clone `scratchpad/t-10380LOQ-6` at 6ff3c039, `git status --porcelain` empty before the probes and after each. Scope: the fix diff only (F3 residual P-NB1 and P-NB2 out, as the dispatch says).

## Verdict lines

- F9 (id rule): fixed -- Open calls `journal.ValidTicket` (record.go:36); `validID` and its dead `.`/`..` clauses gone; `a:b`, `a\nb`, `a\tb`, `.`, `..`, `""`, 65 bytes all say "is not a request id" (S1); probe 3 killed.
- F10 (node answer for the request bound): fixed -- the commit's `project differs:` names the bound (`maxRecord`, collect's 1 MiB) and the door the refusal names. The new 64-byte id limit is answered `n/a -- package-internal`; no non-test caller of `Open` yet (grep `Request{ID`: 9 hits, 0 outside `_test.go`), so the caller node answers it when it lands.
- F11 (pointer to an absent copy): fixed -- the brief names `knowledge.md` only when the record holds it (brief.go:320-330, 346-351); broken-then-repaired and empty-then-filled both reach the same `copied=false` branch (S3); probe 1 killed. The `noCopy` phrase stays in code -> F13.
- T7: fixed -- both rows assert the refusal text (brief_test.go:196, :199); both texts exist (brief.go:125, :203).
- T8: fixed -- p3 has no blank line, `want` holds `Gives: A B` (record_test.go:40, :72), so only the heading stop ends the paragraph. Kill of a dropped heading stop: `estimate, not verified` (probe cap reached).
- T9: fixed in substance -- TestShippedIndex reads index.md over the shipped package; it pins shipped counts and craft text -> T10.
- factory node: fit -- `project differs:` and `free agent:` present, the bound has its clause (F10); the commit's Continuity claim is too wide -> F12.
- tests (Q5): blocker -- T10 (pins); T11 (no row for the over-bound copy). 3 probes: 2 killed, 1 invalid.
- one road: blocker -- F13: a role-read phrasing reaches the brief outside the `part_` rows; its `remains:` names the Lead's word with no carrier.
- VARIETY: fit_with_fixes -- an unreadable record copy turns into "project knowledge: unavailable" and drops the readable rows (F14); no block anywhere.
- architecture: fit_with_fixes -- Closed variety (F13), Continuity (F12) named in the commit; producer `Open` (record.go:90-95) and readers (`part_knowledge`, `part_pointer`) walked both ways: absent copy agrees now; stale copy does not (F12).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the second id rule is gone (grep `== ".."` over tools/ and cmd/: one hit, tickets.go:26); the brief's phrasings now have two homes, assignments.yaml and `noCopy` (F13). Record readers: `rec.read` (record.go:106) and gates.go `readRecord` (gates.go:99) both existed before; not new.
- CODE QUALITY: fit -- `knowledge` grew 16 lines, nesting 2; the read's text is discarded (`_`) because Store has no stat (store.go methods: Check, RedactText, Read, ReadBounded, Create, Write, Append, Locked), so presence through the one bounded reader is the road, not an unread result.
- hygiene: fit -- `grep -c $'\r'` = 0 in the 4 changed files; commit message Cyrillic count 0 (control `Яx` -> 1).
- ratchets: none raised in the diff. CI run of 6ff3c039: not attached, not read.
- class completeness: walked: ValidTicket callers (context.go:85, tickets.go:126, :170, journal.go:242, record.go:36; the diff does not touch the rule); the record copy surface: absent (S3), over the bound (S4), not a regular file (S5), stale (S2); the copy's producer (record.go:90-95) and its two data readers (assignments.yaml `part_knowledge`, `part_pointer`); every `knowledge.md` mention in factory/ (Go, yaml, md: assignments.yaml x2, knowledge.go:488, record.go, brief.go). F12 is the class's sibling the base verdict missed (my miss in re-review 1).
- failure_class: spec (F13: data/ was a non-goal of the dispatch while the fix needed a phrasing); capability (T10)
- probe: 3 run -- 2 killed, 1 invalid (build failure)
- final verdict: blocker -- 2 blocking findings (F13, T10); F12, F14, T11 do not block merge.

## Blocks merge, and what can go later

- Blocks merge (the last fix round): F13, T10. Each is small: one assignments row with two `f.part` calls; two lines of the test.
- Can go to a named later node: F12 and F14 -> proposed P-NB3 (owner: NQ, the node that next owns brief.go per the seam note of re-review 1; the Lead opens it). T11 can go with them or with F13, since it uses the same lines.

## Findings

F13 (blocks merge; the dispatch's question). `noCopy` (brief.go:34) is a phrasing the planner, executor and final read. It stands in for `part_knowledge` and `part_pointer`, which are data (assignments.yaml:237-254). RULES Closed variety: "a closed set of values (vocabularies, phrasings, ...) lives in one data table with one reader". The diff gives the brief's phrasings a second home in code. The `remains:` exit names "the Lead's word" but quotes no carrier. A Lead's ruling is not one of the three exits (a data row, one role step, the owner's word with its carrier). This is a second instance of what P-NB2 already carries for "unavailable", and it makes that residual bigger. Answer to the dispatch: the phrasing is not acceptable for merge in code. It must move to an assignments row (for example `part_knowledge_nocopy`) before merge. Side gain: `noCopy` replaced the whole `part_knowledge` head, so S3's planner and final lose "This is an index: one line per row, cut short." The row can carry that line again. The index lines still show `...` and `(N bytes)`, so this is not a finding of its own. Whether a new row trips a rows golden: `estimate, not verified`.

T10 (blocks merge). TestShippedIndex (record_test.go:84-106) pins a measured constant and role text:
- `a != 25 || g != 20` holds only while craft-pages.yaml has 25 actions and 20 pages (python json count: `{'actions': 25, 'pages': 20}`), and only while every shipped page has `## Outcome`. Adding a 21st page, which is ordinary craft growth, makes the test red while the behaviour is right.
- The two literal lines copy the shipped title and Outcome text of `requirements`. Any craft edit to that page reds a Go test.

Fix: take the counts from `pagescheck.ReadIndex(pkgRoot)` (one line per action; a `Gives` line per page whose `OutcomeParagraph` is non-empty), and check that each action id and page id has its line, without copying craft text.

F12 (later node P-NB3; one commit clause in the last round). A stale copy: producer and reader are still out of step on F11's surface. S2: a store with KN-1 at Open, KN-2 added later. Executor and final get "All project knowledge (2 rows) is in `.light-factory/free/t1/knowledge.md`", but the copy holds `- KN-1: alpha note\n` only. The final's index lists KN-2 under "Every row whole is in knowledge.md". The count comes from the live `idx` (brief.go:347), while the file is frozen at Open (one writer, once). The commit's "Continuity: ... agree" claims more than this. The fix's shape is the Lead's word: (a) count the copy's rows and say that newer rows are only in the index, or (b) read the copy, not the store, in the briefs. This defect was there before the diff and is not dangerous: the selected rows are read live. For the last round: one clause in the commit naming the residual and P-NB3.

F14 (later node P-NB3, or rides with F13). This branch is new in the diff. A record `knowledge.md` that exists and cannot be read (not absent, not over the bound) goes to `unavailable(err)` (brief.go:324-326). S5 (a folder in its place): "project knowledge: unavailable -- work path requires ordinary directories and a regular file". The cause is put on the project knowledge, the record file is not named, and the selected rows (readable from the store) are dropped. Safer shape: treat it as no copy, and name the file in the way gates.go `readRecord` does. It needs a tampered record (Open writes the file once), so it does not block.

T11 (does not block; rides with F13 or P-NB3). The over-bound branch (brief.go:321-323) has no row: grep `ErrReadLimit|maxRecord` over the free tests finds only the request rows (record_test.go:133, :139). S4 shows the branch works (the pointer is kept). By reading, deleting it turns S4 into "unavailable -- ..." and every row stays green: `estimate, not verified` (probe cap). One assertion in TestSlotsRefusalsAndBrokenKnowledge's world closes it.

## Seam and class notes

- brief.go: `knowledge` changed inside; `Slots`, `CheckSlots`, `fill.part` and the part kinds are untouched. record.go: one import added, `validID` removed (grep `validID` over tools/free -> 0, control `ValidTicket` over tools/free -> 1; the 13 `validID` hits in factory/ are other rules: journal.go:133 (the `r-`/`e-` id form) and host_adapter adapter.go:111 (profile ids), not touched).
- Empty store at Open, row added later (the builder says no row covers it): it reaches the same reader branch as the broken-then-repaired row (`copied=false`, S3). The producer's empty clause is checked by TestOpenWritesRecord ("knowledge.md written for an empty store"). No extra row is owed.
- The refusal text of ValidTicket says "number" ("refused: name a number" for `""`). The wrapper "is not a request id" frames it, and the door (`-` in place of the rune) is right. Not a finding.

## Spot-checks

- One id rule: grep `== "\.\."` over tools/ cmd/ non-test -> tickets.go:26 only. Control: the same pattern without the filter hits the same line.
- free imports journal with no cycle: the package builds and the control run is green.
- `Open` callers outside tests: 0 of 9 `Request{ID` hits (the control is the 9 test hits).
- Commit `project differs:` has the 1 MiB clause and its door (read).

## Trail

- Read: re-review 1 (whole); factory/RULES.md Closed variety, Open variety, the path rule (grep); the diff (4 files); the commit message; brief.go 28-52, 290-356; record.go 30-112; tickets.go 18-45; journal.go 290; gates.go 98-112; knowledge.go 465-490; assignments.yaml 237-254; brief_test.go 20-60, 61-80, 141-238; record_test.go 15-140; store.go method list.
- Control: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/pages_check/ ./tools/rows/` -> `ok factory/tools/free 0.217s`, `ok factory/tools/pages_check 0.153s`, `ok factory/tools/rows 0.473s`.
- Probes (`forge/tools/mutate_once.py --root scratchpad/t-10380LOQ-6`; each control run green):
  1. brief.go `case copied:` -> `case true:`, TestSlotsRefusalsAndBrokenKnowledge -> `brief_test.go:233: free_execute: <nil> "...All project knowledge (1 rows) is in `.light-factory/free/t2/knowledge.md`..."`, `outcome: killed`
  2. record.go `journal.ValidTicket(req.ID)` -> `local.Component(req.ID)`, TestOpenRefusesBadRequests -> `./record.go:15:2: "factory/tools/journal" imported and not used`, `outcome: invalid`
  3. record.go `journal.ValidTicket(req.ID); err != nil {` -> `... err != nil && journal.ValidTicket("") == nil {`, TestOpenRefusesBadRequests -> `"a/b": <nil>`, `"a\nb": <nil>`, `written: [d free/]`, `outcome: killed`
- Scenario witnesses (not probes): `git archive 6ff3c039 factory` into `scratchpad/t-10380LOQ-crit-3`, `tools/free/crit_scenario_test.go`, `go test -run TestCritScenarios -v`:
  - S1 `"" -> refused: name a number`; `"." / ".." -> name the number with - in place of .`; `"a:b" -> ... ':'`; `"a\nb" -> ... '\n'`; `"a\tb" -> ... '\t'`; 65 x -> `number at most 64 bytes`; 64 x -> `<nil>`; `"CON"`, `"x."` refused; `"r-1a2b3c4d" -> <nil>`
  - S2 executor and final `All project knowledge (2 rows) is in .../t1/knowledge.md`; `copy="- KN-1: alpha note\n"`
  - S3 planner `...holds no copy... \n- KN-1: alpha note (10 bytes)`; executor `- the planner named no row...\n\nThis request's record holds no copy...`; final the same plus the index
  - S4 `err=<nil>`, the executor keeps `All project knowledge (1 rows) is in .../knowledge.md`
  - S5 `err=<nil> knowledge="...project knowledge: unavailable -- work path requires ordinary directories and a regular file\n"`
