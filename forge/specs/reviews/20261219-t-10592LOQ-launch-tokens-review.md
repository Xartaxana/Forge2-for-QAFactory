# Review t-10597LOQ: N2b launch tokens (t-10592LOQ, w/t-10592LOQ 0162c8db, base 0b6e9497)

verdict: blocker
failure_class: capability
blocking findings: 1 (F1)

## Verdict lines

- launch.go result usage (ResultUsage, tokens, results): fit_with_fixes -- per-kind read, range, missing kind, unknown profile all measured right (E1-E8, E17); the several-result-lines choice is F1.
- last-line choice: blocker -- F1: cost and tokens can come from different result lines; the choice has no test row (probe M3 survived); its comment states an F8 unknown as fact.
- shared capped reader (readLine on readCappedLine): fit_with_fixes -- a last line with no newline is still taken (E12, TestReadLineCap); F3 (doc now wrong, cap boundary off by one on two edges).
- journal.go `tokens`: fit -- 0..10^12 per kind, absent stays absent, strict nested decode (J1-J8); red-before reproduced on base.
- free/run.go sr / sessionEvent: fit_with_fixes -- both row forms reach the event (TestSessionEventTokens); F6 (non-strict roundtrip, `tokens:{}`).
- transcript.go errcheck edits: fit_with_fixes -- scan close joined, readMeta on readCapped correct; F4 (found() Why beside Main, against Found's doc).
- profiles (claude-code.yaml, codex.yaml): fit_with_fixes -- data rows, codex `unknown: <tried>`; F5 (an empty or absent usage row passes silent).
- tests (Q5): fit_with_fixes -- rows at doors, one world each; no row for the last-line choice (F1); per-kind path guarded by distinct expected values 5/7/3 (read, not probed, see Probe).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F2 (strictObject re-implemented, check rule in two forms, three kind lists, a third maxTokens).
- CODE QUALITY: fit_with_fixes -- no function over 60 lines or 3 levels in the diff; F3 lying comment, F1 comment; putTokens a 5-line single-use helper (low).
- one road: fit -- no host, language or project branch; usage keys are a profile data row read by the `usage` key, codex carries `unknown: <tried>`; no exclusion stays.
- factory node: fit -- spec node N2b carries `project differs:` and `free agent: no -- reads the result line the launch already returns`.
- VARIETY: fit_with_fixes -- unknown value -> absent, no block, no default 0; a bad journal line is skipped by name (`invalid line n skipped`), as every invalid line; F5 leaves `<tried>` unnamed for a profile without the row.
- architecture: fit_with_fixes -- AR-28 touched (absent never 0, unknown by name); commit 0162c8db names no AR-n and the builder report is not in the brief (F7). One reader of journal lines (journal.read) serves every importer; no second reader or writer.
- ratchets: no ratchet row added or raised; branch not on origin (`git ls-remote --heads origin w/t-10592LOQ` empty; positive control lists other heads), so no CI run to read.
- size: 133 nonblank product lines added, 14 of them comments -> 119 code, 36 removed (carrier: `git diff 0b6e9497 0162c8db -- <file> | grep '^+'` minus blank and `//`), estimate 60: 1.98x, under 2x; F2 cuts about 8.
- hygiene: LF kept in all 10 files (base and head 0 CR); no Cyrillic in diff or commit message (positive control 6 of 6).
- class completeness: walked the stage_session readers (journal.read -> Spend, bestCosts, Ended, Requests; free owed/writeOwed, ask.go, state.go timing; collect, record, cmd/factory via journal API only), the twin kind lists (kindNames, tokenKinds, journal.Tokens), the three maxTokens, the shared reader's both callers (scan, readLine), the profile row check twin (Transcript.check).

## Findings

F1 (blocks merge) launch.go:501-503. `results` sets Tokens from the last result line holding any kind, Cost from the largest cost, durations summed. Inputs (shipped claude-code row, my E9/E10):
- line1 cost 0.9 usage in=100, line2 cost 0.6 usage in=10 -> Result{Cost 0.9, Tokens in=10}: the pair is from two lines.
- line1 cost 0.5 usage in=100, line2 cost 0.9 no usage -> Result{Cost 0.9, Tokens in=100}: the last line's counts are unknown, yet line1's stale counts are journaled as this launch's.
The comment "a resumed session's line holds its own running count, so the last one stands" asserts F8, which the spec keeps `estimate, not verified` until N8 (section 3 unknowns list). The second case is a known-looking number for an unknown (AR-28 direction). Probe M3 (first line wins instead of last) survived: no row guards the choice the dispatch named. Fix: take tokens from the same line that sets Cost (or from the last result line unconditionally, nil when it holds none); mark the comment `estimate, not verified (N8, F8)`; one row in launch_test.go with two result lines (a stub mode next to `usage`). Shipped argv (`claude -p`, no stream input) likely emits one result line (estimate, not verified), so the defect is on the multi-line road the base code already supports.

F2 (fix in this round, does not block alone) duplication.
- launch.go:93-98 `ResultUsage.UnmarshalJSON` re-implements transcript.go:85-92 `strictObject`'s string branch; reuse: `return strictObject(data, &u.Unknown, &u.Kinds)`.
- launch.go:81-91 `check` repeats transcript.go:114-129 `Transcript.check` with a different string rule (`unknown: ` plus text vs prefix `unknown:`): two forms of one row rule. One helper for both rows.
- launch.go:71 `tokenKinds` is transcript.go:155 `kindNames` minus `cache_write_total`, and journal.go `Tokens` tags are a third copy; nothing joins them: a kind added to tokenKinds passes check, is read, rides the row, and run.go `rowTokens` (non-strict json.Unmarshal) drops it silently.
- journal.go:62 `maxTokens` is the third 10^12 (transcript.go:25, dashboard/price.go:29); spec section 5 keeps one `MAX_TOKENS`. journal and host_adapter share only `local`; one constant there, or a node for NM (one money road, journal.go/free) with its id.

F3 (fix in round, non-blocking) transcript.go:231-232. readCappedLine's doc says a last line with no newline "is never taken"; since N2b it is the shared reader and launch.go readLine takes it (E12). Say the caller decides. The cap test `len(line)+len(chunk) > lineCap+1` (transcript.go:237) counts one terminator byte: an unterminated last line of maxResultLen+1 bytes is taken (E18: len 1048577 returned; base ReadLine skipped it) and a CRLF line of exactly maxResultLen content is dropped (base kept it). Not money; boundary only.

F4 (non-blocking, seam to N2) transcript.go:611-614. A bad children pattern now sets Found.Why while Main stays set; Found's doc (transcript.go:443) says "the files, or one named word in Why". No in-tree reader yet (grep `\.Why\b`: only launch.go:216, another type); N2 following the doc would drop the main file. Fix the doc or name the children unknown apart.

F5 (non-blocking) launch.go:75-76, 81-91. A usage row `{}`, `null`, absent, or `{"in":""}` passes check (E: decode nil, check nil) and yields no tokens with no `<tried>`; spec "project differs: none -> `unknown: <tried>`, read as `second sum: not measured: <tried>`". Refuse an empty path; let an absent row read as a named unknown so N2 can print it.

F6 (non-blocking) run.go:959-970. `rowTokens` decodes non-strict, so a row whose tokens hold only unnamed keys journals `"tokens":{}` (StageSession(&Tokens{}) wrote `"tokens":{}`), against putTokens' "absent, not empty" (run.go:950). Return nil when no kind decoded.

F7 (non-blocking) commit 0162c8db names no AR-n; AR-28 is touched. The builder's mechanical layer and report (red-before line, downgrade-not-supported naming the spec edges ask) are not attached to the brief; I re-ran the red-before myself (below). Request: the report names AR-28 and the downgrade line.

## Seam and class notes

- journal.go (serial N2b -> N2 -> NM): `event.Tokens` additive; `StageSession` gained a positional parameter, every caller updated (run.go:901, 947; tests). N2 reads tokens through journal.read only.
- `tokens` is accepted on other kinds (a free_start line with tokens read: events=1); same as cost/stage today (safeFiling checks neither). Not new class; any token reader must filter kind.
- A row tampered past 10^12 makes sessionEvent return the refusal, as a bad cost does today.
- The spec row "reconciliation reads `second sum: not measured: <tried>`" is N2's (reconcile_test.go); N2b exports `Launch.Result.Usage.Unknown` for it.

## Spot-checks

Empirics (scratch clone `emp` at 0162c8db, test calling `results` on the shipped profiles):
- E1 all five kinds 1..5 -> {in1 out2 cache_read3 cache_write4 cache_write_1h5}; E2 10^12 kept; E3 10^12+1 -> nil; E4 10^13 in + out2 -> {out2}; E5 missing -> absent; E6 5.0, -1, "3", null, 1e3 -> nil; E7 usage null -> nil; E8 codex -> nil; E12 no-newline last line -> {in3}; E13 CRLF ok; E14 over-cap then result ok; E16 non-result usage ignored; E17 int64 overflow -> nil.
- Journal raw lines: {in5} read; 10^12 read; 10^12+1, 10^13, 5.0, 1e3, extra key `total`, -1, "5" -> skipped, Spend unknown; {} and {"in":null} read as empty; all five read.
- Red-before on base 0b6e9497: line without tokens -> events 1, spend 0.5; with `"tokens":{"in":5}` -> `request journal: invalid line 1 skipped`, events 0, spend unknown. Reproduced.
- Negative claims with positive controls: Cyrillic regex (control 6); stage_session readers grep found journal.go:192 and run.go:882 (control hits).

## Probe

Runner `forge/tools/mutate_once.py --root .../t-10597-1/tree` (clean clone at 0162c8db; status empty before each run; control green inside each run):
- M1 journal.go `(*n < 0 || *n > maxTokens)` -> `(*n < 0)`, TestStageSessionTokens: killed (`a count past 10^12 accepted`), control ok.
- M2 launch.go `count(get(rec, path))` -> fixed path, TestCallTokens: invalid (build failed: `declared and not used: path`).
- M3 launch.go `tokens != nil {` -> `tokens != nil && res.Tokens == nil {`, TestCallTokens: survived (F1).
Cap of 3 runs reached (invalid included); the brief's "at least 3 killed" is not met: per-kind path not validly probed, guarded by reading only.

## Trail

- Read: brief; draft-b section 4 N2b, N8, section 5 limits; frame spec AR-27/AR-28 line; git diff 0b6e9497..0162c8db (factory only; the forge drafts in the range are 54bd5c23, not N2b); transcript.go 85-130, 133-300, 435-450, 600-640; launch.go 40-100, 275-300, 421-550; journal.go 40-75, 150-300; run.go 875-970; state.go 81-100, 170-185, 620-640; ask.go 101-111.
- DoD run (worktree): `ok factory/tools/host_adapter 1.183s`, `ok factory/tools/journal 2.892s`, `ok factory/tools/free 50.804s`; errcheck `1 findings` -- `tools/dashboard/price.go:158:19 defer root.Close()` (N3's file, b722ce6d, not this diff); universality tail `default: factory/data/record-schema.yaml:4 ...`, `listed: 1 files not judged (binary)`.
- Worktree /home/user/wt/t-10592LOQ: `git status --porcelain` empty at start and end.
