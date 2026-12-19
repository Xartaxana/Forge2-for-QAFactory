# Code re-review: N1 fix round (t-10464LOQ, critic of t-10462LOQ)

Fix diff: `git -C /home/user/wt/t-10462LOQ diff d0dac946..b4f18b83`, 4 files, +85 -64. Against: 20261218-t-10462LOQ-n1-code-review.md.

## Verdict lines

- fix diff b4f18b83: blocker -- 1 blocking finding (N1, failure_class spec: my own F1 fix text, which the round applied as written, breaks spec item 5), 1 non-blocking (N2).
- F1 stale under a forged row: fixed as written -- the store no longer bricks (E4 re-run below). But the fix as I wrote it brings in N1.
- F2 brief_test.go pin: fixed -- `9e2615a495193f2078960e5ebd92f50d27fd74f7fff5e42e8c00c3fe16bf4258`, as ruled.
- F3 old area `a:b`: fixed -- `v.Area == "" && ScopeForm(w) != nil`, and TestOldRowsRead has a row for it. Base checked no area form either, so nothing is loosened. Spec item 3 still says `ScopeForm(where(v)) == nil`; amending it is the Lead's job.
- F4 text: fixed -- the ruled text is at unresolvedLines; the spec's F4 note records it.
- F5 one askDoor: fixed -- five sites (personOnly, unresolvedLines, herAnswer, answerRule, knownScope). Grep `free ask --` over non-test tools/ -> knowledge.go:172 (askDoor) and free.go:27 (Usage) only.
- F6 session add on a person key: fixed -- refused before save, and the store still reads (probe below). Its refusal text is N2.
- F7 heads: fixed -- slotHead is deleted, validateHistory returns `values`, and parse keeps it as `d.heads`. Equivalent to slotHead for `set` rows. It also counts a hand-written keyed `entry` row, as `values` does, which is a gain.
- F8 (a) MaxText+1 on set and (b) entryRow + Replace: fixed.
- F9 trimmed Replies: fixed.
- F10: the Lead's accept note -- not judged.
- size cut F7: fixed, -21 lines.
- size cut one lookup in SetAnswer: fixed. `row := rs.lookup` runs before `err` is checked, but `rules` is a map, so a lookup on nil is safe.
- size cut one sort less in Scopes: fixed. areas() and stands() each return `slices.Sorted`, and "area:" < "stand:", so the concatenation is sorted.
- size cut Replies-only AnsweredQuestion: fixed. The grep `AnsweredQuestion` over non-test Go finds keys.go only (personProblem, answerCited). Seam: spec item 7 still lists `Reply string`, and N2 must fill `Replies`.
- class completeness: every write road walked against the reader (add keyed, add keyless, set, stale, SetAnswer, MarkOnboarded). stale is N1. add keyed is N2 (text only).
- probe: 3 runs of `forge/tools/mutate_once.py --root /home/user/wt/t-10462LOQ`, 3 killed. Porcelain 0 before and after; control `go test -count=1 ./tools/knowledge/` ok.

## Findings

**N1. knowledge.go::stale (the `target = d.heads[...]` line) -- blocks merge, failure_class spec.** The fix writes a session `stale` whose target is the slot head, here a person row. Spec item 5 says "`stale` by session of a person row -> same refusal", and the spec's safety row says "session write cannot supersede or stale a person value". The file now holds `{"kind":"stale","target":"KN-2","by":"session"}` with KN-2 `by: person` (E4 dump). The reader accepts it and `ended` walks it to KN-1: her row is ended for good, and its unresolved line disappears.
- Concrete loss, E4b: SetAnswer writes her genuine `stand.name=other` (KN-2, record present). In a build where `Answers` is nil, a session runs `stale KN-1`. When the hook is back, `get stand.name` -> `default: none`, not `other`. Before the fix it bricked; now her answer is silently dropped, which a skip (reversible) never did.
- Fork, the Lead decides:
  - (a), my lean: in `stale`, a keyed target whose head is not `e.ID` is refused with the door: "<key> (<scope>): KN-2, a row of hers left out (<why>), stands over <id>; ask her: "+askDoor(key)". Nothing is lost and item 5 holds.
  - (b): the event keeps target `e.ID`, and validateHistory accepts a stale of a row whose successor is a person row. A bigger reader change.
- Either way TestStaleUnderForgedRow changes, and an E4b row is added (a genuine answer survives a session stale).

**N2. knowledge.go::add (the F6 guard) -- fix before merge, does not block.** The guard refuses every `!permits(...,false)` with personOnly. `permits` is also false for a field the key does not take. Probe: `add(Entry{Key:"stand.bogus",...})` -> "stand.bogus is set only by her answer...". That is false, because `stand` is `source_must_be: any`. Today only runSet passes a Key, and it classifies first. Closing-file key rows will reach Add (N4). The guard is a second copy of runSet's classification (cli.go runSet). Fix: move that else-if chain into one `keyRefusal(row, key, text) error`, which both runSet and add call. Or use the reader's text "key %s is protected or its value is not allowed".

## Seam and class notes

- F3: Scopes now lists `area:a:b`. save.go factReason accepts it, then Add refuses it through ScopeForm, so the refusal is loud (a `knowledge_not_written` row) and nothing bricks. `stale KN-1 --scope area:a:b` works.

## Trail

- Read: the whole fix diff; the touched knowledge.go/keys.go functions and their readers; cli.go runSet; free/save.go writeFact; spec N1 items 3, 5, 7 and the safety table; base validateEntry.
- Scratch copy: `git archive b4f18b83 factory` into scratchpad/t-10464LOQ-1, zz_probe_test.go, `go test -run TestZZProbe -v .`:
  - E4: `get` -> `local (source: found:x)` + "KN-2 ... so it is left out (...); ask her: ..." / `stale KN-1` -> `ok KN-1` / `get` -> `default: none ...` / file: `"target": "KN-2"`, `"by": "session"`
  - E4b: `stale KN-1` (Answers nil) -> `ok KN-1`; hook back, `get` -> `default: none ...`
  - F3: list -> `areas: ["area:a:b"]`; `stale KN-1 --scope area:a:b` -> `ok KN-1`
  - F6: raise_permission and stand.bogus -> "... is set only by her answer ..."; list then reads.
- Probes (tree /home/user/wt/t-10462LOQ):
  - P1 stale `target = d.heads[...]` -> `target = e.ID` (TestStaleUnderForgedRow): killed ("event 3: stale target is not a live entry").
  - P2 `v.Area == "" && ScopeForm(w)` -> `ScopeForm(w)` (TestOldRowsRead): killed ("event 1: invalid knowledge entry").
  - P3 F6 guard `row.Key != "" &&` -> `false &&` (TestPrecedence): killed ("session add on a person key: <nil>").
- Verification run: `cd /home/user/wt/t-10462LOQ/factory && go test ./tools/knowledge/ ./tools/free/ ./tools/install/ ./tools/host_adapter/ ./cmd/factory/` -> see the hand-back.
