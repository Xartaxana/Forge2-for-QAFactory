# Review t-10622LOQ: N1c + N6d (w/t-10618LOQ, 827cd97f over 5979e65b)

critic: t-10622LOQ. Tree: /home/user/wt/t-10618LOQ, clean before and after (`git status --porcelain` empty).

## Verdict lines
- N1c Store.Check on the model view (local/store.go:39-46): blocker -- the gate now judges ONLY the view, so a secret that the shipped table matches on the raw text but not on the view is accepted where the old Check refused it (finding 1). failure_class: spec (the dispatch reads "refuse only when RedactText(view) != view").
- local.ModelView one home (store.go:48-63, knowledge.go:888): fit_with_fixes -- one home, byte-identical move; the leftover `modelView` forwarder is a second name (finding 4, does not block).
- N6d unknownScopes through knowledge.Quoted (free/run.go:720-733): fit -- `known` printed through the view form; membership still tested on the raw names.
- N6d personOnly through quoted (knowledge.go:237): fit -- probe M2 killed.
- CheckWork passing local.Store{} (knowledge.go:139): fit_with_fixes -- no secret table on that refusal; the storeAction prints redact at `report`, the install print does not (finding 3, does not block; proposed node).
- Store.Check callers (journal, host_adapter, collect, record, free save/free.go, exit/record CLIs, knowledge Set): fit -- each walked below; every one turns the new refusal into its old refusal path. Behaviour change named: collect words and Doubt now REFUSE a split key instead of storing it (seam note).
- changed old tests (TestEveryDoorOneView, TestStoredTextQuotedOnOneLine): fit -- `w := s` is taken before `s.Redact` is set (store(t) has no Redact, knowledge_test.go:30), so `w` writes the same bytes; every door is still read through the redacting `s`; the stand:zz refusal still goes through `s`.
- innocent LRM / ZWJ / ZWNJ / CRLF / empty text: fit -- probe: Check nil on each (Trail 4).
- tests (Q5): fit_with_fixes -- three mutants killed; the fail-open row of finding 1 is missing; the LF row is a control the old code already passed (finding 5).
- one road: fit -- no language, project or host name; one view, one table (AR-15).
- factory node: n/a -- a bug-factory card (L-521LOQ, L-523LOQ) with no node text; its frame answers are the parent N1/N6's.
- VARIETY: fit -- an unknown character is kept and judged; no default, no hand-off to a person.
- architecture: fit_with_fixes -- the commit names no AR-n; it touches AR-15 (one secret table), AR-9 (refusal with its door, text unchanged) and AR-27 (an unknown never passes; finding 1 breaks this one). Finding 6.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `lineEnds` and the drop set now have one home (grep below: 1 hit each); `modelView` forwarder (finding 4).
- CODE QUALITY: fit -- no function over 60 lines or 3 levels; no dead branch; CRLF: all seven files LF at base and head; no Cyrillic in the diff or the commit message.
- ratchet rows: none changed.
class completeness: the raw-vs-view axis of finding 1 walked over Check (store.go:42), view (knowledge.go:893), Redacted (knowledge.go:933); the drop-set axis (zero-width splitters) walked over ModelView (proposed node N1d); every RedactText/Redact caller listed under Siblings.

## Findings
1. (blocks merge; local/store.go:42) Check lost every raw-only match. The diff replaced `s.RedactText(value) != value` by `s.RedactText(v) != v` on `v = ModelView(value)`. Dropping a bidi or tag character can remove a match the raw text had: the shipped row `bearer-token` is `(?i)\bbearer[\t ]+...` (data/secret-patterns.yaml), and RE2 `\b` is an ASCII word boundary. Input `"x" + U+200E + "bearer <a 30-char token>"`: raw matches (LRM is a non-word char, so `\b` holds); the view is `xbearer ...`, no boundary, no match. Base Check: refused. Head Check: nil (probe, Trail 4; same with U+2066). The token is stored, and the doors print it unredacted because `view` has the same one-sided form. This is a fail-open on the gate W-661LOQ names ("secrets never leave") and against AR-27. Fix: `if v := ModelView(value); s.RedactText(value) != value || s.RedactText(v) != v` -- an innocent LRM still passes (neither side matches). Row to add to TestCheckJudgesModelView: the `\bbearer` input above with a `(?i)\bbearer[\t ]+\S{20,}` fixture pattern, refused.
   Class sibling, same round, same file set: knowledge.go:893 `view` = `s.RedactText(modelView(text))` loses the same match at every door, and knowledge.go:933 `Redacted` compares against it. Fix: `s.RedactText(modelView(s.RedactText(text)))` (raw first, then the view, then the table again), so `x\u200ebearer tok` becomes `x<secret>`. Surface: the secret table's input form; neighbours walked: magnitude (1.3 MB of LRM+CR, Check nil, linear), empty (nil), encoding (non-UTF-8/NUL refused before the view, unchanged), nesting n/a.
2. (does not block this card; proposed node N1d "the view's drop set misses zero-width splitters", owner the Lead, under L-343JGZ) ModelView drops U+200E/F, U+202A-E, U+2066-9 and tags only. A key split by U+200B, U+2060, U+FEFF or U+00AD passes Check (probe: `AKIAQQQQQQQQ<c>QQQQQQQQ`, Check nil for each of the four; controls U+200E and U+E0041 refused). A model reads these as one key. The set is N6's moved verbatim, so this is not the diff's miss. The node would judge Check (not the shown text) on a form with those also dropped, so Thai or Khmer ZWSP in shown text is untouched.
3. (does not block; proposed node N6e "the install refusal prints with no table", owner the Lead, under L-346JGZ) CheckWork parses with `local.Store{}`, so personOnly prints `inline(modelView(key))` with no table. project.go:145/122 redact the message at print, and the view now JOINS a split key there, so `s.Redact` catches it (better than base). install.Run reports with a nil redactor (project.go:50 `report(..., nil)`), so a session-written `secret_patterns.<split key>` row prints a whole key at install time. Base printed the same key split by an invisible LRM, also unredacted, so the exposure is not new. The fix needs install to load the table (outside these owns).
4. (does not block; knowledge.go:888) `func modelView(text string) string { return local.ModelView(text) }` is a second name for the one home. Fix: call `local.ModelView` at its three sites (knowledge.go:893, :933, and any test), delete the forwarder.
5. (does not block; local/store_test.go:224) The "LF" row of TestCheckJudgesModelView is refused by the base Check too. It proves nothing new; cut it, or keep it named as the anchored pattern's own row. The missing row is finding 1's.
6. (does not block; commit message) The commit names no AR-n. It should name AR-15, AR-9 and AR-27.

## Seam and class notes
- Store.Check callers, each walked: journal.go:146/257/307 (control characters refused first, then Check; a split key now refused); host_adapter adapter.go:380/395/682/749/758 (a payload or line now refused on a view match, error unchanged); collect.go:110 words and :216 Doubt redact RAW and then Check the VIEW, so a split key now refuses the whole input ("redacted words still contain sensitive data") instead of being removed. This errs the safe way, and TestDoubtJudgesModelView pins it. A view-aware redactor (the `Redacted` of S2) would remove it instead: the Lead's call. collect.go:241/246/324/347 metadata; record fields.go:111, storage.go:35/131/163, edit.go:122, history.go:43, pause.go:29/71; record.go:15 `(local.Store{}).Check` (no table: unchanged, it only tests UTF-8/NUL); knowledge.go:350; free save.go:288, free.go:124; exit_cli.go:56/59, record_cli.go:152.
- Siblings, every gate that runs the table on raw text: collect.go:103 (words), collect.go:215 (Doubt), collect.go:257 (path-end error), run.go:384 (runner words), brief.go:352 and :431, free.go:223, save.go:39 and :297, record/details.go:21, project.go:122/145/176 (`report` and Unavailable). The two collect gates are now followed by the view Check. The others print factory or error text and are named, not judged here. keys.go D2 sites (keys.go:187, :264; knowledge.go:522) are outside the owns and named only.
- unknownScopes membership still uses the raw `known` (`slices.Contains(known, w)`). That is correct: the plan's raw scope is compared with stored raw names; only the print uses the view.

## Spot-checks
- One home: `grep -rn "0x2066\|lineEnds\|ModelView(" factory --include=*.go` (non-test) gives store.go only for the set and the replacer (positive control: the same grep hits store.go:50/55/58).
- The claim "an innocent LRM is not refused" is true at head: probe M3 (compare with raw) was killed by the innocent row.
- Cyrillic: 0 in the diff and the commit message (control: the same regex finds 3 in "абв").

## Probe (runner `forge/tools/mutate_once.py --root /home/user/wt/t-10618LOQ`; control run green inside each)
- M1 store.go `ModelView(value)` -> `value`, TestCheckJudgesModelView: outcome: killed (VT and split key accepted).
- M2 knowledge.go `personOnly(quoted(s, e.Key))` -> `personOnly(e.Key)`, TestPersonOnlyRefusalOnView: outcome: killed.
- M3 store.go `!= v` -> `!= value`, TestCheckJudgesModelView: outcome: killed ("an innocent LRM refused").
- After: `git status --porcelain` empty.

## Battery
- magnitude: empty Check nil; 1.3 MB of LRM+CR, nil in 0.03 s. Very large inputs are capped by callers (1 MiB).
- nesting: n/a (flat text).
- encoding: non-UTF-8 and NUL are refused before the view (unchanged line); a BOM (U+FEFF) is kept and is a splitter (finding 2); CRLF becomes "\n", innocent.
- empty or broken input: empty passes; truncated UTF-8 is refused.
- limits: n/a (no limit added).
- os-error-text rows: n/a (no file or OS path changed; TestPersonOnlyRefusalOnView writes a fixture only).
- Row to add to forge/batteries.json: "encoding: a character the normalised view drops sits next to a word-boundary pattern (`\b`): judge raw and view both".

## Trail
1. Read: the brief; re-review-2 (S2, Seam notes N1c); re-review-3 (D1, D2, N6d); worklist L-521LOQ, L-523LOQ; the full diff; store.go 30-70; knowledge.go 110-240, 880-950; keys.go 225-230; collect.go 90-250; run.go 710-735; project.go 28-180; install swap.go 108-122, state.go 168-178; data/secret-patterns.yaml.
2. DoD, `go test -count=1 ./tools/local/ ./tools/knowledge/ ./tools/collect/ ./tools/free/ ./tools/journal/ ./tools/record/ ./tools/host_adapter/ | tail -8`: ok local 0.022s; ok knowledge 0.686s; ok collect 0.149s; ok free 50.578s; ok journal 2.700s; ok record 1.441s; ok host_adapter 0.767s.
3. Mutants as above.
4. Probes ran through `go test -overlay` from scratchpad/t-10622LOQ-1, with no file in the tree. Output: `"x\u200ebearer abc...0123" raw-match=true Check=<nil>`; `"x\u2066bearer ..." raw-match=true Check=<nil>`; control `"bearer abc..." Check=secret detected`; ZWJ/ZWNJ text, CRLF and empty: Check=<nil>; `U+200B/U+2060/U+FEFF/U+00AD Check=<nil>`; `U+200E`, `U+E0041`: secret detected. Tree status after: empty.
