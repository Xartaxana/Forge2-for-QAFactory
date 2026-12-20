# Code review t-10625LOQ: dashboard N2 CAPTURE (t-10619LOQ, dc263679 over w/dash-int 93200276)

Spec: `forge/specs/20261219-dashboard-free-cut-draft-b.md` section 4 N2, section 5 edges, part A section 1 (AR-5, AR-27, AR-28, reader rule).

## Verdict lines

- N2 CAPTURE diff: blocker -- 6 findings block the merge (F1-F6), 3 do not (F7-F9); failure_class: capability (F1, F2, F4, F5, F6), spec (F3: an edge needing a row outside N2's owns).
- journal.Accounting: fit_with_fixes -- on `projectRequests`, one read (`readReport`), one max rule (`keepBest` shared with `bestCosts`, mutant 2 killed); `Best` and `Unmatched` have no reader (F7).
- capture labelling (REACH-FORWARD / REACH-BACK, per-session timelines, stage split, killed, copied history): blocker -- two printed requests in one file mislabelled (F2); REACH-BACK person guard has no row (F5).
- second sum (recon): blocker -- an unknown part becomes `agree` or a known `differs` (F1).
- SumTokens: blocker -- an absent write kind is never named unknown (F1, same surface).
- open item "child file absent while spawned": blocker unless the Lead moves it as node N2c (F3).
- open item "ambiguous only for stage sessions": blocker -- the printed case is exactly a session in two requests (F2); the stage branch has no row (F5).
- open item "no exported accessor for the usage source": fit_with_fixes -- the caller passes a string; an unknown value passes as independent (F4).
- open item "no 100k-line streaming test": fit_with_fixes -- not built, not measured (F8).
- open item "printed path_end not used as bounds": fit -- `journal.go::PathEnd` writes `unknown: no session id` for a printed session, so no bound exists; `end unknown` is the spec's own word (section 5 row "no profile session id").
- money at display only (W-658LOQ): fit -- capture.go has no write: Grep `Write|Append|\.Put|Locked` -> only the `CacheWriteTotal` / `CacheWrite1h` identifiers (lines 342, 515), no write calls; parts are priced in memory.
- tests (Q5): fit_with_fixes -- 2 of 3 mutants killed, 1 survived (F5); hand counts reproduced (Spot-checks); missing rows F5.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F6.
- CODE QUALITY: fit_with_fixes -- F6 (lying comment, fixed count text); no function over 60 lines or 3 nesting levels (longest `stageUnit` 270-305, `children` 239-268).
- one road: fit -- branches are on journal forms (`printed:`, `killed:`) and on the profile's usage value passed in; no harness, language or project name in capture.go (Grep `Claude|claude|codex|Codex` = 0, control: the same Grep over `data/hosts/claude-code.yaml` matches).
- factory node (`project differs:` / `free agent:`): fit_with_fixes -- the spec carries both for N2; the builder's hand-back was not attached to this dispatch, the commit carries neither (F9).
- VARIETY: blocker -- unknown usage value -> treated as independent (F4); no-date record -> latest tariff (F4); unknown token parts -> known verdict (F1).
- architecture (AR-5, AR-27, AR-28, reader rule): blocker -- AR-27/AR-28 broken by F1; AR-5 and the reader rule hold (Spot-checks); the commit names no AR-n (F9).
- ratchets: none touched (diff is five Go files); CI run not read here.

class completeness: walked the unknown-part surface over every sum in capture.go (`sums`, `SumTokens`, `money`, `priceRequest`, `Money`), the session-to-file axis (profile id, printed id, stage id, killed id), the date axis (`dayOf`, `parse`), the usage-source values; neighbours: `journal.go::ended` (F6), `price.go::kinds` (F6).

## Findings

F1 (blocker, capability; AR-27/AR-28; fix before merge). Surface: a sum with an unknown part. `capture.go:452-468 sums` adds only `n.OK` counts and drops request `Incomplete` and file `Unread`; `verdict` (470-492) compares `ev[k] != whole[k]` on those partial sums. Inputs -> wrong outputs: (a) a launch with request a (usage 1,2,3,4,5) and request b with `usage: null` (N1 keeps b as a request, every kind not OK, transcript.go `request`), event tokens 1,2,3,4,5 -> `second sum: agree` with one part unknown; (b) a transcript giving only `cache_creation_input_tokens` (`cache_write_total` OK, 5m/1h not) and event `cache_write` 4 -> `differs: cache_write from 4 to 0` (absent read as 0); (c) the main file unreadable (`files` 139-163 skips it) -> `differs: in from 1 to 0 ...` with money; (d) unread lines in the file -> `agree` possible. `money` (494-511) builds a Request without `Incomplete`/`ServerTools`, so the `to` price is a known figure over the same partial sum. Sibling in the artifact: `SumTokens` (385-397) excludes `cache_write` and `cache_write_1h` from `unknown` (line 391), so rows with an unknown write kind sum to a known total, and its comment ("a kind some row does not know is listed in unknown") lies. Fix: one summing helper returning sums plus named unknowns (kinds, incomplete, unread, unread main); `verdict` returns `second sum: not measured: <unknown>` when any compared kind or part is unknown; `SumTokens` names every kind. Rows: reconcile (a) null-usage request -> not measured; (b) total-only write -> not measured; SumTokens with a write kind absent -> named.

F2 (blocker, capability). Surface: one transcript file reached by two journal sessions. A caller with no profile id writes `printed:<id>` per request (`journal.go::session`), so two requests in one harness session give units `printed:r-A`, `printed:r-B`; `hostadapter.Transcripts` resolves both to the same file. Trace: unit A (`callerUnit` 201-237) has one bound (start A), labels every request after A's start to A (`label` 179-199: last bound is a start); unit B reads the same file, every key is in `c.seen` (`rows` 308-329) -> B gets 0 rows and the warning `printed:r-B: copied history: N`. Wrong output: B's cost under A, and a false copied-history word. Spec edge: "a session in two requests -> ambiguous". Fix: group caller units by the found main file (all bounds of the units on one timeline), or name both `ambiguous`; row in the world: a second printed start in `pr.jsonl`.

F3 (blocker unless moved, spec/capability). Edge "a child file absent while spawned -> `child: unmeasured: file absent`" (section 4 N2 edges; part A AR-27/28 "absent-file row reads a named word") is not built: a spawn with no child file leaves its cost silently absent. The spawn signal needs a profile row (spawn tool name) in `factory/data/hosts/claude-code.yaml` `transcript.form`, outside N2's owns. Proposed node N2c CHILD ABSENT, owner: the Lead of L-440AMX (N1's row plus N2's check); else fixed in this round with that file added to owns.

F4 (fix before merge, VARIETY). (a) `notMeasured` (437-449): a usage value other than `""`, `result`, `transcript`, `unknown:...` (e.g. a future `result_line`) falls through and the second sum is made as independent -> `agree` on a value nobody named; add a default `second sum: not measured: usage source <v>`. The value `transcript` has no producer in the profile form (N2b writes a map or `unknown:`); seam for N4: it must map the profile's `launch.result.usage` to this string. (b) `dayOf` (331) on a record with no `at` returns "", and `price.go::pick` reads "" as "no limit" -> the request is priced at the newest tariff; check `validDay` and name `unmeasured: no date`.

F5 (test, fix before merge). Mutant 3 (REACH-BACK person guard removed) survived: the world has no record before a person's message that precedes a start, so `no ticket` is never produced. Add one P record before P's human -> `no ticket` 1 (the spec's "`no ticket` 0" then reads as QA-1's turns; spec note for the Lead). Rows with no test: stage `ambiguous` branch (274), `no request journal` and invalid-line warnings in `Capture` (journal_test covers only the reader), a journal session with no transcript file -> `Unmeasured`, a missing rate in `money` -> `unmeasured`. The spec's P-row red-before (time-join mutant) is not attached; builder's layer not attached.

F6 (duplication and quality, fix before merge). `capture.go:59 kindsOrder` is `price.go:28 kinds` verbatim in the same package: reuse. `eventCounts` (513-521) is a second name-to-field table for `journal.Tokens` (the JSON tags are the one; `free/run.go::rowTokens` converts through them). `capture.end` (353-375) re-reads "ended" from marks beside `journal.go::ended`; carry the end on `Account` per request. Line 274 text `ambiguous: 2 requests` is fixed whatever the count. `sums` sets `day` from map order across files (random for a session over midnight).

F7 (fit_with_fixes, not blocking). `Account.Best`, `Account.Unmatched` and `Stage.Cost` have no reader in the diff and `Captured` does not carry them, so N4's harness-cost column would need a second `Accounting` read: carry the account (or the two fields) on `Captured`.

F8 (not blocking). "100k lines -> streamed": `readReport` reads the whole journal through `Store.Read` (unbounded, `local/store.go`), as every journal reader does; not measured: `estimate, not verified` that 100k lines fit; one measurement (a 100k-line fixture, wall and peak) closes it, or the Lead drops the word "streamed".

F9 (not blocking). The commit message names no AR-n (AR-5, AR-27, AR-28 touched) and no `project differs:` / `free agent:`; the builder's hand-back (DoD tails, red-before, `similar:`, `friction:`) was not attached to this dispatch: request to the coordinator.

## Seam and class notes

- `journal.go`: additive: `read` now calls `readReport` (same output, `reportBroken` kept); `bestCosts` body moved into `keepBest` unchanged (mutant 2 killed on TestAccounting; Spend tests green). NM will edit `Spend` next: keep `keepBest` as the one rule.
- Readers of journal `stage_session` / `path_end` events: `commands.go::history.apply` (path_end closes), `journal.go::readReport` (stage_session exempt from id dedupe; `ID()` of path_end), `safeEvent` -> `safeEnd` / `safeStageSession`, `bestCosts`/`keepBest` (`Spend`), `Ended`, `EndedWithFile`, `ended`, `Accounting` (new), `dashboard/capture.go::units`, `end`, `stageUnit` (new). Same kind name, other carrier (stages.jsonl rows, not journal events): `free/run.go` lines with `kindOf(...) == "stage_session"`, `free/ask.go` one site, `measure/runs/20261217-plan-test-field/planonly.py`. Python under forge/tools: 0 (control `free_start` Grep shape run alike).
- Residual edge, not in the builder's list: a `path_end` written under another session than the start's (`free resume` in a second session) bounds nothing on the start's timeline, so later records of that timeline stay under the request; no world row (section 5 row "path_end by free resume", N2/N6).
- Battery rows to add to `forge/batteries.json`: `money: a comparison of two sums where one side has an unknown part -> not measured, never agree`; `transcript: two journal sessions resolving to one file`.
- Battery walk: magnitude (empty: F5 missing row; one: R3; large: F8); nesting (depth-2 child b1 row; depth 3 n/a: depth sort is generic); encoding, person with no origin, unknown origin kind, isMeta/isCompactSummary/isSidechain, quoted path with spaces, string for object: N1's rows, N2 reads `Read` only; null usage and sum with one part unknown: F1; absent token kind: F1; tier edge, empty correction path: N3/N4 (Capture takes rates); missing rate: F5 row; broken input: grown file row and journal invalid line (journal_test); limit AT: P's pk17 at the end's own second is a tail (in the 22 count).

## Spot-checks

- Hand counts reproduced: 39 rows = C 9 + a1, b1 + L1x 4 + P 22 + pr 1 + C2 1 (20 copied); R1 8 with tail c4, R2 6 with tail c8 (traced through `label`); price per row 1+4+9+16+25 = 55 per million = 0.000055; off-by-1h 50 -> 0.00005; S6 doubled 0.00011, gap 1,2,3,4,5 = child.
- Capture read check: Grep `\bos\.|ReadFile|ReadDir|\.Open\(|WalkDir|Glob\(` over capture.go = 0; control over `host_adapter/transcript.go` = 5.
- AR-5: Grep `session_id_from|SessionIDFrom` non-test outside host_adapter = 0; control inside = 4. Reader rule: `requests/journal` in non-test Go = journal.go only (2 hits).
- Hygiene: CR count 0 in all five files (base journal.go 0 too); Cyrillic in the diff 0 (control: Latin found).

## Probe

- control: TestCaptureWorld and TestAccounting green in the tree before each mutant; `git status --porcelain` empty before and after.
- mutant 1 `capture.go::label` REACH-FORWARD return -> `return "", false`: killed (TestCaptureWorld: R1 "7 0", R2 "5 0", no ticket 5).
- mutant 2 `journal.go::keepBest` `> 0` -> `< 0`: killed (TestAccounting: Best 1/5).
- mutant 3 `capture.go::label` `bounds[next].start && !spoke(t, bounds[next].at)` -> `bounds[next].start`: survived (F5).

## Trail

- Read: crdn2.brief.md, dn2.brief.md (builder dispatch), draft-b section 4 N2/N3/N4 and section 5, part A lines on Q2, AR-27/28, AR-5, reader rule; `git diff 93200276..dc263679` (5 files); host_adapter/transcript.go (`Read`, `request`, `Transcripts`, `found`, `readMeta`); price.go (`Price`, `fill`, `pick`, `kinds`); journal.go (`readReport`, `ended`, `PathEnd`, `session`), commands.go `projectRequests`; local/store.go `Read`; data/hosts/claude-code.yaml `transcript`.
- `go test -count=1 ./tools/dashboard/ ./tools/journal/ ./tools/host_adapter/ | tail -4` -> `ok factory/tools/dashboard 0.177s`, `ok factory/tools/journal 2.708s`, `ok factory/tools/host_adapter 1.178s`.
- `mutate_once.py --root /home/user/wt/t-10619LOQ` x3 -> `outcome: killed`, `outcome: killed`, `outcome: survived`.
