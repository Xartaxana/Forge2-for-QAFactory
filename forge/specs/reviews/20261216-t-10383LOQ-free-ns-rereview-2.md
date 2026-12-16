# Re-review 2 t-10383LOQ -- NS savers, fix round 2 (diff gate)

Critic, 16.12.2026. Fix diff 51fbd843..1162348a on `w/t-10383LOQ` (one commit, 3 files, +31 -14). Under re-review: `20261216-t-10383LOQ-free-ns-rereview.md` (N1 blocker, N2, N3). Tree: clone `scratchpad/t-10383LOQ-3/repo` at 1162348a; `git status --porcelain` empty before the probes and after each. Re-review by tier (round 2 ran on the Lead's model).

verdict: fit -- 0 blocking findings; N1, N2, N3 fixed; no new finding introduced by the fix diff.

## Verdict lines

- N1: fixed: collect.go:194-198 `type doubtRow` is the one shape, used by the CLI parse (collect.go:206 `var row doubtRow`) and the writer (collect.go:225 `row := doubtRow{...}`); the anonymous struct is gone from both (grep `struct {` collect.go: only :128, the path CLI's `{Steps}` input, a different shape). The refusal sits at collect.go:222-224 as Doubt's first statement, same text byte for byte as the removed CLI line (diff `-`/`+` lines compared), before masking (:226) and before `create` (:236), so nothing is written; `doubt` (collect.go:201-216) keeps only readInput, DecodeJSON and the call. CLI output unchanged: the same error text returns from `doubt` through `Doubt`; no other check moved.
- N1 edge `""` to Doubt directly (the builder's "unproven"): proven by trace and by an existing row. `strings.TrimSpace("") == ""` refuses at :222; and the CLI row `{"between":"a","why":"b"}` at collect_test.go:467 now reaches Doubt with `""` (DecodeJSON, local/json.go:17-32, refuses unknown fields but not a missing key; `doubt` has no other check), so that row already guards `""` through the one refusal.
- N2: fixed: save_test.go:194-202, inside TestSaverNamesWhatItCouldNotDo, no new world: route `work`, `work.json: "not json"` -> exactly one `save_note` whose reason contains `work.json`, and one `collect/paths/*.json` file. `worked` comes from the stage table by route (save.go:20-31), not from stage rows, so the fixture reaches save.go:70-75. Probe 2 killed.
- N3: fixed: commit 1162348a carries an `invariants:` paragraph naming the collect writers (`collect.Path`, `collect.Doubt`, each holding its own required-field rules), the `path_end` producer (runner through `journal.PathEnd` after a written line, the CLI's same call) and the writer bound paired with the reader's (maxStore vs `len > limit`). Each matches the code read in round 2 and here (create callers: collect.go:113 words, :168 Path, :236 Doubt; the paragraph scopes itself to paths and doubt). No Cyrillic in the message (count 0; control on a Cyrillic word: 6).
- collect.Path sibling ruling: agree, not the same class. Every step rule is inside `Path` via `normalize` (collect.go:303-330: "name at least one step" :305, checkStep, resolveAction, ValidGap :316, resolvePage) and checkMetadata/storyForFile inside Path. What stays in the CLI `path` (collect.go:122-143) is input-source handling, not a field rule: `local.SessionTicket` (the session's FACTORY_STORY against `--story`; the runner names its own story) and `readInput` (1 MiB stream cap, UTF-8/NUL; per-field UTF-8/NUL is re-checked inside Path by `s.Check` in checkStep/checkMetadata). The same split now holds for doubt: stream checks in `doubt`, field rules in `Doubt` (`s.Check` per field at :228). The 1 MiB stream cap has no direct-call twin in either writer; that is the same in Path and Doubt and outside N1's class (a required field), so no finding.
- tests (Q5): fit -- new rows: collect_test.go:479-486 (direct `Doubt(s,"a","b"," ")` -> error, no `collect/doubt`), save_test.go:194-202 (N2). Not a duplicate of :467: the :467 rows go through the CLI and would stay green if the refusal moved back into `doubt` (the round-2 N1 shape); only the direct row sees the rule's place. Expected values from review N1/N2, named in the rows' comments. Probes 2 run, 2 killed. Red-before lines: claimed in the dispatch, not attached to it; the probes reproduce the claimed failing effect for both rows' guarded behaviour, so the verdict does not rest on them.
- DUPLICATION AND CONSISTENCY: none found: grepped `struct {` in collect.go (the doubt struct copy is gone), `request_masked|RequestMasked` over factory *.go non-test (one refusal text in collect, the plan gate's own sentence at gates.go:230-231 is the planner-facing check on a different object), `create(s, ` in tools/collect non-test (3 writers, one per collect file).
- CODE QUALITY: none found: `doubt` 201-216 (16 lines), `Doubt` 221-241 (21 lines), nesting 2; no dead branch (the CLI check removed, not left beside the new one); names true.
- one road: fit -- the rule now has one holder (`Doubt`); both callers (`doubt`, save.go:225) reach it alike; no language, project or case branch.
- factory node (`project differs:` / `free agent:`): unchanged by this fix diff.
- VARIETY: a blank or empty request_masked from the runner -> `Doubt` refuses -> save.go:225-226 writes one `save_note` "collect refused the entry: ..." and returns nil: named, no block, no silent default (the plan gate refuses it first anyway, gates.go:230).
- architecture: the commit names the invariants it touches (N3); producer/reader pairs unchanged by this diff (Doubt's file shape is the same three json keys).
- hygiene: no CRLF in the three files at base or head (count 0/0 each), kept.
- class completeness: required-field rules of the collect writers (Path, Doubt; words has no exported writer); callers of `collect.Doubt` (collect.go:210, save.go:225); the CLI rows of TestDoubt walked against the moved refusal (" " and missing key both reach Doubt now).
- probe: 2 runs, 2 killed (Trail)

## Findings

None.

## Seam and class notes

- Round 2's open seam note stands as written there (knowledge.go::CheckWork unbounded read, proposed node owned by the Lead); not touched by this diff.

## Spot-checks

- Builder's claims: "one named type doubtRow for the CLI parse and Doubt" -- reproduced (collect.go:194, 206, 225). "refusal moved into Doubt with the same text, before masking or writing" -- reproduced (diff lines compared; :222 precedes :226 and :236). "CLI rows at collect_test.go:467 still pass" -- reproduced (DoD run). "new TestDoubt row" -- present at :479-486. N2 row -- present, probe 2 killed. N3 -- present. Sibling Path ruling -- agreed above. "Unproven: `""`" -- closed by trace and the :467 missing-key row.

## Trail

- Read: the round-2 re-review whole; factory/RULES.md (given); `git diff 51fbd843 1162348a` whole; `git log -1 1162348a`; collect.go 80-100, 120-184, 185-300, 300-345; collect_test.go 19-31, 430-487; save.go 20-86, 217-232; save_test.go 21-55, 160-205; local/store.go 30-50; local/caller.go 20-52; local/json.go 17-32.
- DoD in the clone at 1162348a, before the probes: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/knowledge/ ./tools/collect/ ./cmd/factory/`
```
ok  	factory/tools/free	9.930s
ok  	factory/tools/knowledge	0.223s
ok  	factory/tools/collect	0.131s
ok  	factory/cmd/factory	0.631s
```
- Probes (`GOTOOLCHAIN=go1.26.12 python3 -B forge/tools/mutate_once.py --root <clone>`, control green in each, status empty after each):
  1. collect.go `strings.TrimSpace(requestMasked) == ""` -> `requestMasked == ""`, TestDoubt: control PASS; `outcome: killed` (collect_test.go:470 `accepted "{\"between\":\"a\",\"why\":\"b\",\"requ"`).
  2. save.go `"work.json")` -> `"work.json"); problem = ""` (the note silenced, safe default returned), TestSaverNamesWhatItCouldNotDo: control PASS; `outcome: killed` (save_test.go:201 `unreadable work.json: [], path files [.../collect/paths/...-1.json]`).
- Greps: `"work.json")` save.go (1, probe target unique); `strings.TrimSpace(requestMasked) == ""` collect.go (1); `struct {` collect.go (4: Step, pathLine, :128 input, doubtRow); `create(s, ` tools/collect non-test (3); `request_masked|RequestMasked` factory *.go non-test (10 lines, all named above); `\r` counts in the 3 files at base and head (0 each); Cyrillic in the commit message (0, control 6).
