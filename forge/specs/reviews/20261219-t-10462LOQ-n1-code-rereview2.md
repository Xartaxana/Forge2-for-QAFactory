# Code re-review 2: N1 fix round 2 (t-10465LOQ, critic of t-10462LOQ)

Fix diff: `git -C /home/user/wt/t-10462LOQ diff b4f18b83..cab0bfb7` (c5649481, cab0bfb7), 3 files, +76 -28. Against: 20261219-t-10462LOQ-n1-code-rereview.md.

## Verdict lines

- fix diff cab0bfb7: fit_with_fixes -- 0 blocking, 1 non-blocking (R1, against the spec).
- N1 stale under her left-out row: fixed. `stale` refuses through `underHer` before it appends, and the target is `e.ID` again, so no session stale targets a person row. E4/E4b give the ruled text, the file is byte-identical, and with the hook back `get` -> `other (source: answer:T9/1)`.
- add sibling: fixed. `add` calls the same `underHer` inside `save`, on slot `(e.Key, e.Scope)`, before it takes `Supersedes`. The text is the same as for stale.
- N2 one keyRefusal: fixed. runSet's chain moved into `keyRefusal`, and `add` calls it for every known key. add and set give equal errors (scratch N2: stand.bogus, raise_permission, work_root).
- deviation "the default": accepted. If `exact` finds no live row, under is "the default". The DEFAULT case (her left-out KN-1 with no predecessor) has `get` -> `default: none ...`, so the text is true. It also matches the spec's F4 line ("an earlier value of the slot, else the default, holds"). No row is owed: the branch changes text only, and the refusal does not depend on `under`. Wording: R1.
- resolved person row: safe, `herAnswer` refuses first.
- one road: none found. One helper serves stale and keyed add, and it uses the same `(key, where)` slot as the reader's `heads`.
- duplication and consistency: none found (grep `personOnly(`, `notTaken(` over non-test knowledge/*.go). The old second copy in add is gone. runSet calls keyRefusal and add calls it again: that is the same function and one extra `loadRules`, not a second implementation.
- code quality: none found. underHer is 7 lines, keyRefusal 16, add 43. The fix adds no nesting level. CRLF: 0 in the three files, as on base.
- tests: TestStaleUnderForgedRow is rewritten. Its old behaviour (the store still reads) is kept by its file and `get` asserts. It has an `expected from:` line, one world per pass and one table. TestPrecedence gains one N2 row.
- architecture/VARIETY: the reader is unchanged. On an unknown (Answers nil) the write is refused with her door, and work goes on with the live value or the default. Nothing defaults silently.
- class completeness: every write road checked against the reader. stale and keyed add/set are guarded. Keyless add and free/save.go `Add` have no slot. SetAnswer supersedes her head on purpose. MarkOnboarded has no slot. Scoping: TestZZScope.
- probe: 3 runs of `forge/tools/mutate_once.py --root /home/user/wt/t-10462LOQ`, 3 killed. Porcelain 0 before and after. Control `go test -count=1 -run 'TestStaleUnderForgedRow|TestPrecedence' ./tools/knowledge/` ok.

## Findings

**R1. Spec N1 item 5 (forge/specs/20261218-project-knowledge-spec.md), against the spec -- for the Lead to fix in this round, does not block.** The spec does not record the ruled text `<key> (<scope>): KN-<n>, a row of hers left out (<why>), stands over <id>|the default; ask her: <askDoor>`. It also does not record that a session set is refused the same way. The builder picked "the default" because the spec says nothing here.

## Seam and class notes

- With `underHer` off, a stale of `e.ID` bricks the store again (P1: "stale target is not a live entry"). The guard and the reader are paired, so the guard is load-bearing.

## Trail

- Read: the fix diff; knowledge.go document, where, parse, validateHistory, ended, live, exact, herAnswer, underHer, keyRefusal, add, stale, SetAnswer, save, read; keys.go checkKeys (fills `unresolved`); cli.go runSet and its scope default; the spec's F4 line.
- Scratch: `git archive cab0bfb7 factory` into scratchpad/t-10465LOQ-1 with zz_probe_test.go, then `go test -run 'TestZZProbe|TestZZScope' -v .`:
  - E4: stale KN-1 / set -> "stand.name (project): KN-2, a row of hers left out (no such question), stands over KN-1; ask her: factory free ask --task <id> --key stand.name ..."; unchanged: true (419 -> 419)
  - E4b: the same with "(answers cannot be checked in this build)". Hook back -> `other (source: answer:T9/1)`
  - DEFAULT: set -> "... stands over the default; ..."; unchanged: true (215 -> 215)
  - RESOLVED: set and stale KN-2 -> "... is her answer KN-2; ..."
  - N2: add and set give equal errors for all three keys
  - TestZZScope: her left-out `commands.test` (project). A set there is refused. `--scope stand:local` -> `ok KN-3`. Key stand.name -> `ok KN-4`
- Probes (tree /home/user/wt/t-10462LOQ):
  - P1 underHer `d.unresolved[seq] == ""` -> `true` (TestStaleUnderForgedRow): killed ("genuine false, stale: <nil>").
  - P2 add `underHer(...); err != nil` -> `false && err != nil` (TestStaleUnderForgedRow): killed ("the refused stale changed the store").
  - P3 add `row.Key != ""` -> `row.Key == "x"` (TestPrecedence): killed ("event 4: key raise_permission is protected").
- Verification: the dispatch's five-package `go test` -> hand-back.
