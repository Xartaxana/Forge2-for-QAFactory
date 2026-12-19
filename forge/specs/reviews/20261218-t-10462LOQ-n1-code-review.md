# Code review: N1 project knowledge (t-10463LOQ, critic of t-10462LOQ)

Diff: `git -C /home/user/wt/t-10462LOQ diff 70080f22..d0dac946`, 8 files. Spec: forge/specs/20261218-project-knowledge-spec.md N1 with r1/r2, part2 section 8. Q1-Q12 are the standing lines of .claude/agents/critic.md in its order (no carrier numbers them: `grep -rn "Q12" forge/*.md` hits only COORDINATOR/calibration).

## Verdict lines

- diff d0dac946: blocker -- 2 blocking findings (F1 capability, F2 spec), 8 non-blocking.
- Q1 fit to spec: fit_with_fixes -- items 1-11 are present as written. Spot-checked: ScopeForm, where, readers, SetAnswer refusals, the marker, Scopes, the yaml row, the door texts. Two spec texts are faulty: F3 breaks the spec's own edge, and F4 claims more than the code does.
- Q2 builder's own decisions: fit. Refusing a non-empty `Entry.Area` is loud and matches the one consumer (save.go now passes Scope). `CheckOptions` is exported for N2's reuse. `answerRule` on key rows goes beyond item 5, but the safe way (FACTORY 7); its missing door is F5.
- Q3 seams: fit. save.go gets 3 local edits. N4 takes over `scopeOf` and the duplicate MaxText check (part2 N4 item 4). The `--options` in the ask doors exists only after N2.
- Q4 class completeness: blocker -- the class is "a write road writes a row the reader refuses, so the whole store bricks". Walked add, set, stale, SetAnswer, MarkOnboarded:
  - stale: F1, new.
  - add with a key: F6, old at base.
  - read of old area data: F3.
  - SetAnswer and MarkOnboarded: clean (E5, E7).
- Q5 tests: fit_with_fixes -- probe 3/3 killed. No new file, no subprocess. The removed rows are justified (Seam notes). Gaps: F8.
- Q6 claims: fit. The witness reproduces: free FAILs only TestEmptyStoreKnowledgeSlot. My own sha256 of the printed slot is `9e2615a4...4bf4258`. The builder's 438 lines is consistent with my 434. The rows walk was not re-run (the Lead ran it).
- Q7 code quality: fit_with_fixes -- the largest new function is personProblem at keys.go:165-204 (40 lines); nesting is at most 2; no dead branch. One text lies (F4).
- Q8 DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5, F7, F9. Grepped `free ask --` in non-test tools/ (4 copies in knowledge.go), `stand.variants|"stand.name"` outside knowledge.go (0; without the exclusion it hits knowledge.go), and `answer:` in non-test tools/free (no second parser).
- Q9 ratchets / exclusions / doors: none in the diff.
- Q10 architecture: fit_with_fixes -- F10. Twins walked:
  - SetAnswer <-> checkKeys/personProblem
  - MarkOnboarded <-> Onboarded and validateHistory
  - the Scope that add writes <-> `where` in every reader
- **VARIETY**: blocker -- an unresolved person row is skipped and printed, as specified. But a legal stale after it (F1) and an old area word with `:` (F3) each refuse the whole store.
- Q11 judgment in code: fit -- code judges form, joins and presence; the scope judgment stays the stage's.
- Q12 one road: fit -- `grep -rn 'By: *"person"'` over non-test Go finds only knowledge.go:446 (SetAnswer). runSet refuses person keys. `Answers` is one hook. No language or project name is in code.
- factory node: fit -- N1 carries `project differs:` and `free agent:`.
- hygiene: fit -- 0 CR before and after in 8 files. 0 Cyrillic in the added lines and the commit message (positive control: the spec has 78).
- CI: not read -- `git ls-remote origin w/t-10462LOQ` printed nothing.
- similar:/friction: not checked -- the report prose was not attached.
- probe: 3 runs of `forge/tools/mutate_once.py --root /home/user/wt/t-10462LOQ`, 3 killed. Porcelain was empty before and after each, and the control (the dispatch test, knowledge ok) was green.

## Findings

**F1. knowledge.go::stale, ::ended -- blocks merge, failure_class capability.** A legal session stale bricks the store when an unresolved person row has superseded the target. `live()` shows the predecessor (R1), but validateHistory has already dropped it from `active`.
- E4: (1) `set stand.name --value local`; (2) `SetAnswer` `stage` writes KN-2; (3) her record is gone, so `get` shows `local`; (4) `stale KN-1` prints `ok KN-1`; (5) the next read says "event 3: stale target is not a live entry; move knowledge.yaml aside...".
- Every answer is lost. The spec's own edges lead to this state: record removed, `Answers == nil`, a hand-written row.
- Fix:
  - In `stale`, a keyed target becomes `slotHead(d.Events, e.Key, where(e))`.
  - In `ended`, a stale walks R1's chain: `for id := e.Target; id != ""; id = pass[id] { dead[id] = true }`.
  - Add a row: session `change_ref`, a forged person row over it, `stale KN-1` -> the store reads and `get` shows the default.

**F2. free/brief_test.go::TestEmptyStoreKnowledgeSlot -- blocks merge, failure_class spec.** Item 11 changes the guidance text, and this test pins its sha. The file is outside N1's owns, so the DoD is red. Part2's pinned-VALUES walk grepped `--area` only. Fix (the Lead widens owns): `const pin = "9e2615a495193f2078960e5ebd92f50d27fd74f7fff5e42e8c00c3fe16bf4258"` (recomputed). This is a pin on role text; replacing it is the Lead's call.

**F3. knowledge.go::validateEntry -- fix before merge, does not block, failure_class spec.** Item 3's ScopeForm on read bricks a store with `"area":"web:admin"`.
- Base reads that store, and base also wrote such rows: `add --area a:b` -> ok in a control run at 70080f22.
- This contradicts the spec's edge "old area -> area:<a>, no rewrite".
- Measured: 0 of 64 real stores here carry `area`.
- Fix: `ScopeForm(w) != nil` -> `v.Area == "" && ScopeForm(w) != nil`. Add a row with `"area":"a:b"` to TestOldRowsRead.

**F4. knowledge.go::unresolvedLines -- fix before merge, does not block.** The text says "so the default holds" when an earlier value holds. Both E4 and TestForgedRowThenAnswer print `ru (source: answer:T1/1)` beside "KN-2 ... so the default holds". Fix: "so it is left out (an earlier value of the slot, else the default, holds)". The spec's item 3 text has the same error.

**F5. knowledge.go::personOnly, ::unresolvedLines, ::herAnswer, ::knownScope, ::answerRule -- fix before merge, does not block.**
- There are 4 copies of the ask door in 3 forms. Only personOnly has `--blocks ... --file ...`, which free.go:42 requires.
- answerRule's refusal names no door (AR-9). E6: "KN-1 cites her answer (answer:T1/1); only a row that cites an answer replaces it".
- Fix: one `askDoor(key string) string` -> `factory free ask --task <id> --key <key> --options <JSON list> --blocks ... --file ...`, used by all five. answerRule appends `; ask her: `+askDoor(old.Key).

**F6. knowledge.go::add -- fix before merge, does not block.** The builder's open point is confirmed (E2): `Add(Entry{Key:"raise_permission", By:"session", Source:"found:x"})` -> KN-1, then the next read says "key raise_permission is protected". This is old at base; today only runSet passes a Key, and it checks first. It is a sibling of F1 inside the owns. Fix, before `save` when `e.Key != ""`: `rs, err := loadRules(s)`; `if row := rs.lookup(e.Key); row.Key != "" && !row.permits(e.Key, e.Text, false) { return "", errors.New(personOnly(e.Key, e.Key)) }`. Add one row to TestPrecedence.

**F7. knowledge.go::slotHead -- fix before merge, does not block (size cut).** It re-implements validateHistory's `values` map (R1: "the same rule validateHistory checks"). Fix: validateHistory returns `values`, parse keeps it as `d.heads`, and add/SetAnswer read `d.heads[[2]string{key, w}]`. Delete slotHead (about 17 lines).

**F8. knowledge_test.go -- Q5, fix before merge, does not block.**
- (a) The edge says text over MaxText is refused on every write road, but the CLI/Add road has no row for it; TestScopedValues:290 checks only that exactly MaxText is accepted. Add a clause: `set` with MaxText+1 bytes is refused.
- (b) TestChosenKnowledge's `row` re-implements `entryRow` (:476). Use `entryRow` + `strings.Replace`, as `fill` does.

**F9. keys.go::personProblem -- fix before merge, does not block.** It trims `Reply` but not `Replies`, while SetAnswer trims. An untrimmed `"true\n"` from N2's AnswerOf would be skipped. Fix: `r = strings.TrimSpace(r)` in the loop.

**F10. commit d0dac946 -- does not block.** It names no AR-n. Touched: AR-3 (the `areas` row), AR-7/AR-14 (one writer), AR-9 (doors), AR-27/AR-28 (unknown, unreadable), AR-29 (shape, joins). Fix: the accept note names them.

## Size audit (438 against ~200)

Cut:
- F7 (about 17 lines)
- F5 (net 0, one home)
- the double `rs.lookup` in SetAnswer (1)
- the double sort in Scopes (1)

A spec cut needs the Lead's word: `AnsweredQuestion.Reply` next to `Replies` gives two forms of one reply. Each reader carries a fallback (personProblem, answerCited, about 5 lines). Keep `Replies` only.

The rest traces to items the estimate under-counted:
- R1 `ended` (28 lines)
- R2 `unresolvedLines` (13)
- item 4's stands/areas/knownScope/Scopes (63)
- SetAnswer with CheckOptions (46)
- personProblem (40)
- answerCited (19)

No other unneeded test was found.

## Seam and class notes

- Removed rows:
  - The stale `answer:` rows (TestCommandsAndPolicy, TestDoorTexts): removed by item 7 and S6.
  - The add errAnswer row: now TestAnswerSource.
  - The two TestForgedKnowledgeIsRefused session `answer:` rows: readable under item 3(a).
- N2 must call `CheckOptions` and fill `Replies` trimmed.
- `readRows` takes no lock, so `Answers` under `save`'s lock cannot deadlock `said`.
- Entry.Area readers: `grep -E '\.Area\b'` over non-test Go -> 7 sites, all in knowledge.go. The `"area"` field elsewhere is the closing-file field (save.go:77, gates.go:621; N4's).

## Spot-checks

- E1: a forged person row reads; `get` gives the default plus the ask line.
- E1b: a person row with a `found:` source bricks, as at base and as item 3(b) asks.
- E3: an old area `set` row -> `get --scope area:web` = `make t`, and `set --scope area:web` supersedes KN-2.
- E5: `/` in the task, work_root, an unknown key, duplicate options and an unknown stand are each refused.
- Real stores: 64/64 read at HEAD; positive control: the same Run fails on E3b.
- DoD grep: `--area` over factory non-test = 0; `--scope` = 11.

## Trail

- Read: spec N1, r1/r2; part2 section 8; critic.md; frame AR lines.
- Diffs of all 8 files; knowledge.go:70-345 and 530-560; keys.go:206-247; brief_test.go:40-75.
- `go test ./tools/knowledge/ ./tools/free/ ./tools/install/ ./tools/host_adapter/ ./cmd/factory/` -> `ok knowledge; --- FAIL: TestEmptyStoreKnowledgeSlot; FAIL factory/tools/free 42.674s; ok install; ok host_adapter; ok cmd/factory`.
- Scratch copy of d0dac946 at scratchpad/t-10463LOQ-1, zz_probe_test.go:
  - E2 `add: "KN-1" err=<nil>` / `event 1: key raise_permission is protected or its value is not allowed`
  - E3b `invalid knowledge entry`
  - E4 `stale KN-1: "ok KN-1"` / `event 3: stale target is not a live entry`
- Base copy at scratchpad/t-10463LOQ-2: `BASE list err=<nil> ... areas: ["web:admin"]` and `BASE add --area a:b err=<nil>`.
- TestRealStores: `read ok 64, bad 0, with person 0`.
- Probes:
  - P1 keys.go `case last != ev.Value:` -> `case false && ...` (TestForgedPersonRowSkipped): killed.
  - P2 `if old.By != "person" {` -> `if true {` (TestPrecedence): killed ("session stale of her answer: <nil>").
  - P3 `id = pass[id]` -> `id = ""` (TestForgedRowThenAnswer): killed.
