# Re-review 3 t-10380LOQ: NB last fix round (6ff3c039..f6377db9)

Critic, 16.12.2026. Answers: `forge/specs/reviews/20261216-t-10380LOQ-free-nb-rereview-2.md` (F13, T10, F14, T11, the F12 commit clause). Rules: factory/RULES.md (Closed variety, Open variety, Universality across projects). Tree: clone `scratchpad/t-10380LOQ-8` at f6377db9 (branch `w/t-10380LOQ`), `git status --porcelain` empty before the probes and after each. Scope: the fix diff only. P-NB1, P-NB2 and P-NB3 stay out, as the dispatch says.

## Verdict lines

- F13 (no-copy phrase in code): fixed. The phrase is now the row `part_knowledge_nocopy` (assignments.yaml:256-260), read through `f.part` -> `rows.FindAssignment` like `part_knowledge` and `part_pointer`. It is listed in amend-rows.txt:22, so TestPartRows checks it both ways (listed -> row, part_ row -> listed). grep `no copy of the project` over factory/ non-test finds only the yaml row. `const noCopy` is gone. One non-blocking text defect is new with the fix -> F15.
- T10 (pins in TestShippedIndex): fixed. Ids and counts now come from `pagescheck.ReadIndex(pkgRoot)` and `OutcomeParagraph`, and no craft text is copied. Craft growth stays green (S1: 26 actions and 21 pages -> PASS; control: the 6ff3c039 test on the same package -> `26 action lines, 21 Gives lines`, FAIL). Probe 2 killed. The text form of the action and Gives lines is still checked whole by the fixture golden in TestOpenWritesRecord (record_test.go `want` with `Gives: First para joined.`).
- F14 (unreadable record copy): fixed. A copy that exists but cannot be read now counts as no copy. The brief names `` `<rec.Rel>/knowledge.md`: <err> `` and keeps the selected rows (S2, all three roles). Probe 1 (back to `return unavailable(err)`) killed.
- T11 (no row for the over-bound copy): fixed. brief_test.go:237-246 writes `maxRecord+1` bytes over t3's copy and asserts `(1 rows)`. Probe 3 (`copied = true` -> `false`) killed.
- F12 commit clause: fixed. The commit narrows Continuity to "agree on presence (absent, unreadable, over the bound)", names the residual (the copy is frozen at Open while the count and the index are live), and gives it node P-NB3 (owner NQ).
- factory node: fit. `project differs:` and `free agent:` are present. The new copy branch is answered: `A record copy that cannot be read: n/a -- package-internal`.
- tests (Q5): fit. The two new rows go into the existing world (no new file, no new world). Their expected values are the shipped row and `rec.Rel`. 3 probes, 3 killed. No duplicate row: the F11 loop checks the no-copy state with no path, the F14 row checks the named-file state. No test was deleted. T10's rewrite keeps the text check in TestOpenWritesRecord.
- one road: fit. All of the brief's knowledge phrasings are now `part_` rows with one reader. The added line `` "\n`" + rel + "/knowledge.md`: " + err `` has no words. "unavailable" is P-NB2's residual and stays out.
- VARIETY: fit. A broken, foreign or over-bound copy never blocks and never defaults silently. Each case is named or kept (S2, probe 3).
- architecture: fit. The commit names Closed variety, One artifact one writer, Open variety, Contracts and Continuity. The producer (`Open`, record.go:90-95) and the readers (`part_knowledge`, `part_pointer`, `part_knowledge_nocopy`) were walked: they agree on presence. F12's content gap is P-NB3's.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -> F16. The diff adds a second classifier for read errors of a record file (brief.go:317-327), modelled on gates.go `readRecord` (gates.go:99-115).
- CODE QUALITY: blocker -> F17. `knowledge` is at brief.go:291-357, 67 lines.
- hygiene: fit. `grep -c $'\r'` = 0 in the 5 changed files. The commit message has 0 Cyrillic characters (python `[Ѐ-ӿ]`; control `Яx` -> 1).
- ratchets: none raised in the diff. CI run of f6377db9: not attached. `gh run list` cannot reach the host from the clone ("none of the git remotes ... known GitHub host"), so it was not read.
- class completeness: walked the record-copy surface: absent (F11 row), empty store at Open (TestOpenWritesRecord), not a regular file (S2, F14 row), over the bound (T11 row, probe 3), stale (F12 -> P-NB3), and a PathError read failure. On that last one: os.Root errors carry the relative name (go1.26.12 src/os/root.go:119, :368, :404), and read errors from a root-opened file carry the joined name. So the unwrap at brief.go:319-321 has a real case, though no row covers it (equivalent in the tested world, not a finding). Sibling rows `part_knowledge` and `part_pointer` keep their text. The `part_knowledge_nocopy` text is F15. Record-file readers: `rec.read` (record.go:106) and `readRecord` (gates.go:99), plus the diff's ladder -> F16.
- failure_class: capability (F17)
- probe: 3 run -- 3 killed
- final verdict: blocker -- 1 blocking finding (F17); F15 and F16 do not block.

## Blocks merge, and what can go later

- Blocks merge: F17 (a code-quality finding has no queue severity). The fix is small: move brief.go:314-327 (read the copy, classify it, build the head) into one helper, for example `(f *fill) copyState() (copied bool, noCopy string)`. That also gives F16 its home.
- Can go later: F15 and F16 can ride in the fourth round with F17 (each takes a few lines), or go to proposed P-NB3 (owner NQ, already the owner of brief.go's copy handling through F12). The Lead decides.

## Findings

F17 (blocks merge; CODE QUALITY). `knowledge` runs brief.go:291-357, 67 lines, which is over the ~60-line bound. Nesting depth is 2. The function was 45 lines at e1347a8f and 62 at 6ff3c039 (awk over `git show`), and this diff adds 5. Re-review 2 passed it at 62; that was my miss. Fix: extract the copy-state block (brief.go:314-327) into a helper that returns `copied` and the no-copy head. That brings `knowledge` under 60 without changing behaviour, and the three probe sites stay testable through the same rows.

F15 (does not block; the text the fix added). The row text says "the store was empty or unreadable when it opened". On the F14 branch this is false. S2: the store held KN-1 at Open and the copy was written; then a folder replaced it. All three roles get "...the store was empty or unreadable when it opened." followed by `` `.light-factory/free/t1/knowledge.md`: work path requires ordinary directories and a regular file ``. The second line tells the truth, but the first states a wrong cause to the agent. Fix in data only (assignments.yaml:259): drop the cause clause, or say "holds no readable copy of the project knowledge". F14's test row does not pin the clause, and the F11 loop asserts only `no copy`, so no test changes.

F16 (does not block; DUPLICATION). brief.go:317-327 classifies the read error of a record file: ErrReadLimit means the copy is there, a PathError is unwrapped, any other error means named and absent. ErrNotExist is handled in `rec.read`. gates.go `readRecord` (gates.go:99-115) already classifies the same errors for record files (ErrNotExist, ErrReadLimit, PathError, other), and the new comment says it copies that one. The diff could not reuse `readRecord` as it stands: it reads through `Store{Work: record}`, does no redaction, and treats empty as a problem. The right move is to extend: one classifier in record.go next to `rec.read`, used by both. Convergence: with F17's helper, or P-NB3.

Builder's snag (the no-copy row is read even when a copy exists): not a finding. `f.part` renders a constant row. If that row is missing, every knowledge brief fails loudly through `m.err`, and TestPartRows already reds a listed id that has no row (`%s is no row`). The value goes unused only on the copied path, so it is not an unread result in the sense of a lost effect.

## Seam and class notes

- brief.go: only `knowledge`'s copy block changed, plus the `io/fs` import. `Slots`, `CheckSlots`, `fill.part` and the part kinds are untouched. assignments.yaml: one row appended after `part_pointer`, nothing reordered. amend-rows.txt: one id added in yaml order.
- The re-review 2 side gain ("This is an index..." for planner and final in the no-copy case) was not taken up. That is still not a finding: the index lines carry `(N bytes)`.
- Ordering at brief.go:319-324: the PathError unwrap runs before the ErrReadLimit test. ErrReadLimit is returned bare (store.go:179) and joined only with Close's error. It can be lost only when Close also fails with a PathError, and the result then is "no copy, named", which is the safe direction. Not a finding.
- brief_test.go:238 `t.Fatal(err)` prints `<nil>` when Mkdir or WriteFile fails, because their errors are only compared. This is a diagnostic gap with no masked bug. Noted, not a finding.

## Spot-checks

- One reader: grep `part_knowledge_nocopy` over factory/ -> assignments.yaml:257, brief.go:316 (comment), :318, amend-rows.txt:22. Control: the same grep for `part_pointer` hits yaml, brief.go and amend-rows.
- Phrase gone from code: grep `noCopy\|no copy of the project` (go, yaml, md, non-test) -> only the yaml text and the local variable `noCopy`.
- T10's growth claim: reproduced (S1 and its control, above).
- T11's "red with the branch removed": reproduced (probe 3).

## Trail

- Read: re-review 2 (whole); the diff (5 files); the commit message; brief.go 28-52 and 280-357; record.go 50-112; store.go 32-61, 127-187; gates.go 99-115; assignments.yaml 236-262; brief_test.go 141-246; record_test.go 60-115; rows/brief_test.go 72-108; go1.26.12 src/os/root.go PathError sites (grep).
- Control: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/pages_check/ ./tools/rows/` -> `ok factory/tools/free 0.271s`, `ok factory/tools/pages_check 0.164s`, `ok factory/tools/rows 0.540s`.
- Probes (`python3 forge/tools/mutate_once.py --root scratchpad/t-10380LOQ-8`; each control run PASS; status empty after):
  1. brief.go `noCopy += "\n`" + f.rec.Rel + ...` -> `return unavailable(err)`, TestSlotsRefusalsAndBrokenKnowledge -> `brief_test.go:242: a folder in place of the copy: <nil> "...project knowledge: unavailable -- work path requires ordinary directories and a regular file\n"`, `outcome: killed`
  2. record.go `for _, a := range ix.Actions {` -> `ix.Actions[1:]`, TestShippedIndex -> `--- FAIL: TestShippedIndex` (count line with the index printed), `outcome: killed`
  3. brief.go `copied = true` -> `copied = false`, TestSlotsRefusalsAndBrokenKnowledge -> `brief_test.go:245: a copy over the bound: <nil> "..."`, `outcome: killed`
- Scenario witnesses (not probes):
  - S1 `git archive f6377db9 factory` into `scratchpad/t-10380LOQ-crit-5`. craft-pages.yaml gained action `zz-act` and page `zz` (a copy of bug.md). `go test -run TestShippedIndex` -> `PASS` (26 21). The 6ff3c039 record_test.go on the same tree -> `record_test.go:104: 26 action lines, 21 Gives lines`, FAIL. (`go test ./tools/pages_check/` on that grown tree FAILs on my hand-made page; that is outside the claim.)
  - S2 `scratchpad/t-10380LOQ-crit-6`, `crit_scenario_test.go`: KN-1 in the store, `sealed`, the copy replaced by a folder, plan.Knowledge `[KN-1]`. The planner, executor and final each get `err=<nil>`, "This request's record holds no copy ... the store was empty or unreadable when it opened." and `` `.light-factory/free/t1/knowledge.md`: work path requires ordinary directories and a regular file ``. The executor and final keep `- KN-1: alpha note`. The planner and final keep `- KN-1: alpha note (10 bytes)`.
- Measured: `knowledge` span with grep/awk -> 291..357 at f6377db9, 295..356 at 6ff3c039, 290..334 at e1347a8f.
