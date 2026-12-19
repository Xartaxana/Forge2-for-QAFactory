# Re-review t-10658LOQ: N2b fix round (w/t-10653LOQ, 1ad89d81..796d746a)

critic, 19.12.2026. Spec: review t-10654LOQ findings F1-F4, F6 and seam S2. Builder hand-back dn2c2. F5 belongs to node N2d and is not judged here.

## Verdict lines

- diff 796d746a (N2b fix round): blocker -- one finding blocks the merge: R1, two stale field comments (a code-quality finding is fixed before merge). failure_class: capability. Every finding of t-10654LOQ is fixed.
- F1 (null server_tool_use): fixed -- `request()` now reads `lookup`'s present flag. A present null sets `Server = {path: Count{}}` (not OK), and `serverUses` writes `server tool uses unknown: message.usage.server_tool_use`. The absent key still gives nil, as before (F5c is with N2d). The new row (capture_test.go F1 row) holds this. The builder's red-before (`present && false`) gave the null row's FAIL.
- F2 (person split rows): fixed -- `Form.AbsentPerson()` lists type, human, content, tool.result_type and not_person (when both not_person and person_origin are gone). These are the rows `reading.add`/`tools`/`marked` read for the split (transcript.go:360-396, 403). `callerUnit` writes one Unmeasured row that names every absent row. Fix R2 (not blocking) covers an unguarded part.
- F3 (unguarded halves): fixed -- the `price_neutral: []` and the one-sided not_person rows are in. Mutant 1, which survived last round, is now killed. The builder killed `&&` -> `||` with the one-sided row.
- F4 (one writer of the word): fixed in code, in part in comments -- the default branch now feeds `serverUses`, the one writer (capture.go:439). The `Request.Gaps` comment still names the removed writer (R1).
- F4 has no behaviour test: fit, no row owed. At the door (`Capture`) the output is byte-identical with one writer or two, so a "one writer" row would pin a code shape, not a behaviour. The behaviour the replacement carries (a non-object form is never 0 uses) is held by row (5): mutant 2 turned the replacement into a known 0 and was killed. The single writer is checked by grep (Spot-checks).
- F6 (AR naming): fixed -- the commit subject and body name AR-27 and AR-28. The frame row is in forge/specs/20261125-forge2-light-factory-spec.md: "AR-27, AR-28 ... an unknown never passes".
- S2 (one word shape): fixed -- `hostadapter.Absent(row)` is the one home of the word. It is used for server_tools, price_neutral, spawn_tools and the person rows, and `noNotPerson` is gone. The only other "profile has no ..." words are launch refusals (adapter.go:529, launch.go:211/374/382, grant.go:154), a different mechanism (a refusal, not a money gap), so not siblings.
- spawn_tools word change ('spawn tools' -> 'spawn_tools'): fit -- no reader of the old text is left at 796d746a. On other branches, w/dash-int and w/t-10656LOQ (N4 page) carry the old text only in the same unchanged capture.go/capture_test.go lines. N4 has no page code that matches the word. The review files on claude/happy-mccarthy-po17om quote it as history.
- tests (Q5): fit_with_fixes -- 4 rows were added to the existing table, with no new file, no subprocess and no duplicate. The F1 row differs from row (5) (null vs string) and from transcript_test.go:225 (absent key). 2 of 3 mutants were killed. Mutant 3 survived: R2.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `server tool uses unknown: ` has one writer, capture.go:439. The absent-row word has one writer, transcript.go:210. The F2 loop reuses `Absent`. The stale Gaps comment that still names a second writer is R1.
- CODE QUALITY: blocker -- R1, stale comments at transcript.go:184 and :187. Sizes: `request()` 413-459 is 47 lines at depth 2; `AbsentPerson` 214-227 is 14 lines; `callerUnit` 249-280 is 32 lines. `gofmt -l` prints nothing. There is no dead branch: `case nil` with `!present` is the absent key.
- one road: fit -- `AbsentPerson` reads profile rows by key, and no harness, model or project name was added. The words are fixed English, built by one helper.
- factory node: fit -- unchanged from t-10654LOQ: the rule is for profiles no package names. F5 is still with N2d.
- VARIETY: fit -- an unknown value (null, a non-object, an absent split row) is named and never blocks a stage or defaults silently. Profile rows walked for a silent default: request_key, at, type, human, not_person, person_origin, content, model, usage (ReadTranscript:341 gives `unmeasured: no usage form`), kinds (a kind it does not name is unknown), server_tools, price_neutral (a null field gives `missing`, incomplete:475), skip_models, tool, spawn_tools, line_cap_bytes. Only speed is a silent default, and it is F5b, with N2d.
- architecture: fit -- AR-27/AR-28 are named. Producer and reader walked both ways: `request()` Server/Gaps -> `serverUses` (the only reader of `.Server` outside tests, by grep; mutant 2 is the positive control), and `AbsentPerson` -> `callerUnit`, its only reader. No second form or seam.
- class completeness: walked the encoding axis of server_tool_use (absent, null, {}, object, string, number, array, bool: the number, array and bool cases go to the same default branch as the string), all six rows the split reads, and every Form row for a silent default (VARIETY line). Neighbours in the artifact: the two `Request` field comments (R1). Left: F5 (N2d), S1 (N4), S3 (next price.go round, the builder's snag).
- probe: 3 mutants, 2 killed, 1 survived. The control ran green in the same tree. `git status --porcelain` was empty before and after each run.

## Findings

R1 (blocks merge, fix before merge; code quality; capability). transcript.go:187 says `Gaps` holds "a server_tool_use of another shape (N2b)". After F4 nothing writes that into `Gaps`. Its only writers are transcript.go:436 and :439, which write profile rows. The hand-back itself says "the Gaps field is now for profile gaps only". transcript.go:184 says `Server` holds "server-tool counts by tool". It can now hold one key that is the profile path (`message.usage.server_tool_use`) with a not-OK Count, for a null or a non-object. A next reader that lists `Server` keys as tool names would print the path as a tool. Fix: line 187 -> "a profile row it does not name (N2b)". Line 184: add "or the profile's path with a not-OK count when the field is null or not an object (never 0)".

R2 (does not block; tests; spec-class, because t-10654LOQ prescribed only the human row). Mutant 3 (`{"content", f.Content == ""}` -> `{"content", false}`) survived. Of the five `AbsentPerson` entries, only human and not_person are held by a row. Type, content and tool.result_type are F2(b) and (c), and dropping any of them gives no FAIL. A cheap fix that adds no row: widen the F2 row to delete human, content and type (and tool, whose result_type is then absent). The want is then the one Unmeasured row that names all four. A one-entry drop then changes the word and fails. Proposed for this fix round, since R1 opens one anyway. The decision is the Lead's.

## Seam and class notes

- The seam edits are additive and local: `Absent`/`AbsentPerson` were added after `Incomplete`; the `switch` was changed in place; `noSpawnTools` moved from const to var, with the same name and its readers unchanged.
- S1 (N4) still stands: the person-split row has `Request ""`.
- S3 (price.go:287 comment) is out of these owns. It is the builder's snag, for the next price.go round.

## Spot-checks

- One writer of `server tool uses unknown`: `grep -rn "server tool uses unknown" --include=*.go tools` -> capture.go:439 (code), price.go:287 (comment), capture_test.go:286/367/368. The same grep is its own positive control: it finds the test wants.
- `.Server` readers: `grep -rn "\.Server\b"` (non-test) -> capture.go:435-436 plus the writers in transcript.go. In tests: transcript_test.go:171/225/226 (absent and `{}`, not null).
- Old word: `git grep -i "names no spawn tools" 796d746a` -> 0 hits. Positive control: the same grep on 1ad89d81 -> 4 hits (capture.go:286, capture_test.go:303/308/325). Across all local branches, `git grep -l -i "spawn tools"` finds hits only on w/dash-int and w/t-10656LOQ (capture files, base text) and on claude/happy-mccarthy-po17om (spec drafts and reviews). On w/t-10656LOQ, `profile names no|noSpawnTools|noNotPerson` outside the capture files -> 0 hits. Control: the same grep on its capture.go -> 4.
- `lookup(rec, "")` returns (nil, false) (transcript.go:239), so an absent server_tools row does not land in the new null branch. Row (1) still wants `[profile names no server_tools] []` and passes.
- Hygiene: Cyrillic code points in the commit message and the diff -> 0 and 0 (control: the word "тест" -> 4). CR in the diff -> 0, and the base transcript.go has 0 CR: LF kept.
- CI: the branch is not pushed, so there is no CI run to read. The ratchets are left to the batch.

## Trail

Read: brief crn2c2, hand-back dn2c2, review t-10654LOQ whole, the fix diff whole, transcript.go 58-77, 118-200, 205-247, 333-483, capture.go 225-290, 427-443, and the AR-27/28 row in the frame spec.
Control: `go test -count=1 -run 'TestProfileRowAbsent|TestCaptureEdges' ./tools/dashboard/` -> `ok factory/tools/dashboard 0.062s`. The runner's own control before each mutant: PASS.
Mutants (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10653LOQ --target factory/tools/host_adapter/transcript.go --package tools/dashboard --test TestProfileRowAbsent`):
1. `if f.Neutral == nil {` -> `if len(f.Neutral) == 0 {` -> `price_neutral [] is the profile's word: no gap (F3): got [profile names no price_neutral] [] want "[] []"` -> `outcome: killed`
2. default branch `{f.ServerTools: {}}` -> `{f.ServerTools: {0, true}}` -> `server_tool_use a string (5): got [] [] want "[server tool uses unknown: message.usage.server_tool_use] []"` -> `outcome: killed`
3. `{"content", f.Content == ""}` -> `{"content", false}` -> PASS -> `outcome: survived` (R2)
`git status --porcelain` was empty after each run.
DoD (one run after the last probe): `ok factory/tools/dashboard 0.299s` / `ok factory/tools/host_adapter 1.046s` / `ok factory/tools/journal 2.888s`. HEAD is 796d746a and the tree is clean.
