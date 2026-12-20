# Re-review t-10681LOQ: L-450PGG fix round (w/t-10677LOQ, df6872fb..a586cf5d) against t-10679LOQ F1-F6

verdict: fit_with_fixes
blocking: 0

F1 project.go door: fit -- project.go:119 now names `factory knowledge set secret_patterns --value <RE2 pattern> --source answer:<request>/<n>`, the bare key the shipped table permits; the same call (`set secret_patterns --value zzq-[0-9]+ --source answer:T1/1` through knowledge.Run, the function main.go:43 routes `knowledge` to) is stored by patterns_test.go::refuseBadPatterns; project_test.go:490 now asserts the door text
F2 one shared check: fit -- secret_rows.go::compilePattern holds the two rules textRule held at df6872fb (regexp.Compile errs -> refuse; MatchString("") -> refuse) in the same order on the same bytes; textRule keeps its body otherwise, so both its callers (LoadWithPatterns:107 project patterns, compileRow:165 token_regex/block_regex table rows) accept exactly what they accepted; knowledge.go::patternRefusal calls secretrows.Pattern, which is compilePattern minus the value; no widening, no narrowing (traced and probed, M1, M2); the key test is one helper used by validate and patternRefusal
F3 refusal names the rule: fit -- "not a usable secret pattern: the pattern does not compile as RE2: ..." / "... the pattern matches the empty text; give the pattern again"; `a*` no longer called invalid RE2; the test greps both causes
F4 dotted row: fit -- patterns_test.go:39-42 writes `secret_patterns.a` on the shipped table and asserts err; the `none` row at :33 uses the same file form, source and scope, so the error is the key's
F5 dead branch: fit -- the fromAnswer filter is gone from SecretPatterns and its doc names event.validate as the gate; fromAnswer keeps its one reader in validate
F6 one world: fit -- the write-refusal row moved into TestSecretPatterns' world as helper refuseBadPatterns (the verdict's second option); the file now builds store(t) once and testpkg.Package(t) once for the field rows
new in the diff: fit_with_fixes -- one name (N1), nothing else the verdict did not ask
tests: fit -- 3 of 3 probe mutants killed; TestPattern is a row at the new exported door (4 entries, one table); refuseBadPatterns is the knowledge door's row; no duplicate row (different doors; F3 asks the knowledge door to name the rule)
one road: fit -- unchanged from t-10679LOQ: no language, project or harness name; the one acceptance now lives once, in the package that owns the table
factory node: not judged -- outside F1-F6 (the brief's non-goals); a586cf5d's message names no AR-n either
DUPLICATION AND CONSISTENCY: fit -- none found: `MatchString("")` over factory/ (case-insensitive Grep) has one hit, secret_rows.go:197; `secret_patterns.` key test: one hit, knowledge.go:1165 (positive control: the same greps find the new sites)
CODE QUALITY: fit_with_fixes -- N1; compilePattern 11 lines, Pattern 4, securePatternKey 3, patternRefusal 10; gofmt -l prints nothing; no CR in the 7 touched files (LF kept)
VARIETY: fit -- unchanged: an unknown pattern is RE2-compiled by the one function on both sides; a refused write names its cause and the door
architecture: AR-15 (one secret table): strengthened -- the table's text-pattern acceptance is now one function, read by the table rows, by project patterns and by the knowledge write; AR-14 (one knowledge writer): the write check stays in keyRefusal, unchanged in place
class completeness: walked every caller of textRule (LoadWithPatterns:107, compileRow:165) and of secretrows.Pattern (knowledge.go:1174 only); the refusal-text surface (project.go door, LoadWithPatterns' safe error, the knowledge refusal) and the key-test sites (validate, patternRefusal); no sibling left
probe: 3 runs, all killed, each with its unmutated control green in a clean scratch clone (Trail)

## Findings

N1 (fix before merge, does not block the merge by itself) factory/tools/knowledge/knowledge.go:1164 -- the helper is named `securePatternKey` but tests the key `secret_patterns`; "secure" says the pattern is safe, which it is not about, and a grep for `secretPattern` (SecretPatterns in patterns.go is the neighbour) misses it. Fix: rename to `secretPatternKey` (two call sites: knowledge.go:251, :1171). Surface: names of the key test; neighbours: SecretPatterns, patternRefusal named right.

## Seam and class notes

- secret_rows.go is touched locally: textRule's first three lines now call compilePattern; compilePattern and Pattern are appended after it; nothing reordered. `git diff --stat de55d1fa...origin/w/dash-int` on secret_rows, knowledge.go and patterns.go prints nothing. Older unmerged branches (w/piece3-int, w/free-request-pilot, w/t-10333PGG, dated 14-15.12) differ on secret_rows.go, but none edits textRule or MatchString (the one hit is a base-side ref line).
- origin/main is 72b64a1d; `git diff --stat de55d1fa origin/main` on the touched knowledge, secret_rows and project paths prints nothing (no drift).
- knowledge now imports secret_rows; secret_rows imports only factory/tools/local, so no cycle (the DoD builds).

## Spot-checks

- Same acceptance as before: at df6872fb textRule was `regexp.Compile(pattern)`; `err != nil || compiled.MatchString("")` -> rule{}. At a586cf5d compilePattern returns an error in exactly those two cases and the regexp otherwise; textRule returns rule{} on that error and builds the rule from the same regexp. Empty text, `a*`, a broken class, invalid UTF-8, a very large pattern fall the same way as before on every caller. M2 shows TestLoad holds textRule to the empty-text rule.
- Pattern's error carries the regexp error, which quotes the bad fragment, while LoadWithPatterns keeps its safe error (secret_rows_test.go:205). Pattern's only caller prints through storeAction's `report(err, s.Redact)` (project.go:179), and the knowledge refusal held the same regexp text at df6872fb: no new exposure. Not a finding.
- Battery: magnitude, encoding, empty and broken input are unchanged from t-10679LOQ (one function now); nesting, link and span-less redactor n/a (no new input surface). No row owed to forge/batteries.json.

## Trail

- Read: the brief t-10681LOQ; the verdict t-10679LOQ whole; the diff df6872fb..a586cf5d whole; secret_rows.go (LoadWithPatterns, readTable, compileRows, compileRow, textRule, compilePattern, Pattern); secret_rows_test.go:196-212 and TestPattern; patterns_test.go whole; knowledge_test.go::runOut; cli.go::CheckArgs; main.go:43; project.go:170-182; .claude/agents/critic.md; CLAUDE.md.
- DoD rerun in /home/user/wt/t-10677LOQ/factory: `go test -count=1 ./tools/knowledge/ ./cmd/factory/ ./tools/secret_rows/ 2>&1 | tail -4` -> `ok factory/tools/knowledge 0.473s` / `ok factory/cmd/factory 0.965s` / `ok factory/tools/secret_rows 0.977s`.
- Probe tree: `git clone --shared` of the worktree into scratchpad/t-10681LOQ-1, checked out at a586cf5d; `git status --porcelain` printed nothing before and after the runs. Runner `python -B forge/tools/mutate_once.py --root <that tree>`, control inside each call:
  - M1 secret_rows.go compilePattern `if compiled.MatchString("") {` -> `if false && compiled.MatchString("") {`, TestPattern: control PASS; `secret_rows_test.go:245: Pattern("a*") = <nil>, want "matches the empty text"` and the same for `""`; outcome: killed.
  - M2 secret_rows.go textRule `compiled, err := compilePattern(pattern)` -> `compiled, err := regexp.Compile(pattern)` (textRule leaves the shared check), TestLoad: control PASS; `--- FAIL: TestLoad`, subtests ran (not a build error; the failing subtest's line fell outside my tail -12, by its table the `empty match` row); outcome: killed.
  - M3 knowledge.go patternRefusal `err != nil {` -> `false && err != nil {`, TestSecretPatterns: control PASS; `patterns_test.go:21: "zzq-[" stored or wrong reason: <nil>` and `"a*"`; outcome: killed.
- Other commands: `gofmt -l tools/knowledge tools/secret_rows cmd/factory` printed nothing; `grep -c $'\r'` printed 0 on all 7 touched files; `git ls-remote --heads origin w/t-10677LOQ` printed nothing (not pushed, no CI run to read); the commit message read by eye: English, no Cyrillic.
