# Code review t-10782IMT: card M2 (branch w/t-10781IMT, a1bcc7e3 on 5ab42af7)

Judged against card M2 of forge/specs/20261222-duplicates-merge-draft.md (section 3), the rulings and their amendment (forge/specs/20261222-duplicates-merge-rulings.md: the verb `collect path` stays in M2).

## Verdict lines

- M2: fit_with_fixes -- every merge keeps behaviour on every input I traced; 3 mutants (2 killed, 1 survived as near-equivalent); no blocker; five small fixes, none adds logic
- behaviour kept (Q1): fit -- kind order, counts() order, checkAll orders, folds all traced equal to base; the counts() swap and the folds drop are killed
- folds in tests (Q2): fit_with_fixes -- no Parallel, cleanup LIFO restores the original, no other package can reach `folds`; setFolds took TestMarkerWalk's `Expected from` line (finding 1)
- removed forms (Q3): fit -- exit 2 with the usage text, nothing written, end to end on a built binary; SessionTicket("", "") traced
- dead or beyond the card (Q4): fit -- no name only a test reaches, no exported name added or removed, nothing beyond the card
- tests: fit_with_fixes -- one duplicate test function (finding 2); killing power: counts() order and folds guarded, checkAll order not (equivalent in effect, below)
- DUPLICATION AND CONSISTENCY: fit -- none found beyond the card: grepped `tokenKinds|isTotal|checkMetadata|checkStep|func rel\(|func isMarker\(|func same\(` in factory/tools, 0 hits (positive control `TokenKinds` hits journal.go, price.go, launch.go, transcript.go); `json.Marshal\(` + `create\(s,` in collect.go now only in writeRow
- CODE QUALITY: fit_with_fixes -- two comments that now say something false or broken (findings 1, 3); no function over 60 lines or 3 levels added
- one road: fit -- no language, project or case reaches a shared mechanism; the kind list is the journal's data, read alike by dashboard and host_adapter
- factory node: fit -- the card carries `project differs: n/a -- package-internal`, `free agent: not worse`, harness `works` (the list is the journal's, not a profile's); the diff matches them
- VARIETY: fit -- no unknown value newly blocked or silently defaulted: an unknown launch kind is still refused with its name (launch.go check), an absent kind stays absent in byKind (the `p != nil` test kept, AR-27/AR-28)
- architecture: fit_with_fixes -- AR-4 (paths: Rel, IsMarker, Same bodies) and AR-27/AR-28 (absent kinds stay absent) touched, producer and readers unchanged, but not named in the commit (finding 4)
- class completeness: walked the twins of each merge -- kind lists (journal, dashboard `kinds`, host_adapter kindNames and launch check), the three collect tails (Path, Doubt, Return), the three check loops (Path, Return, normalize), the three paths wrappers; card items 2, 4-tail (journal check/safeText/safeTicket), 5, 6, 7 are Left by the card and not reviewed; no sibling left
- ratchets and exclusions: none raised, none added
- probe: 3 mutants in a copy (C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10782IMT-1), listed in the trail

## Findings

1. paths_test.go, setFolds and TestMarkerWalk (fix before merge, not blocking; no logic). The helper was inserted between TestMarkerWalk's doc line `// Expected from C4-15: nearest physical directory wins, files and Git roots do not.` and the test, so that line is now setFolds' doc and TestMarkerWalk has no `Expected from` line (paths_test.go top: the comment, then the setFolds comment, then `func setFolds`). Fix: move setFolds and its own comment above the `Expected from C4-15` line (or below TestMarkerWalk).

2. collect_test.go, TestRemovedFormsRefused (fix before merge, not blocking; no logic; less code). It duplicates TestRunUsage: TestRunUsage's map row (collect_test.go, the `for args, want := range map` line in TestRunUsage) already holds `"path --story X": false` and `"doubt": false`, and TestRunUsage's first block asserts Run's refusal is exit 2 with Usage; Run's first statement is CheckArgs, which refuses before the store is touched, so "nothing written" is structural. Fix: delete TestRemovedFormsRefused (15 lines); card row 1 is then held by TestRunUsage's map row (red on base: base mapped `"path --story X": true`). If the Lead wants row 1 by name, keep the function and drop the two map entries instead -- one of the two, not both.

3. journal.go, counts() and collect.go, Doubt (fix before merge, not blocking; no logic). counts()' comment says "(a test joins the list to the json tags)": that test (dashboard TestKindsJoinJournal) joins TokenKinds to the struct tags, not counts() to TokenKinds; what guards counts()' order is journal_test.go TestStageSessionSpend's "all kinds" row (mutant 1 killed there). Fix: name that row in the comment. Doubt's comment reads "project-relative path. the free runner calls it: one writer per collect file," -- a fragment left by the cut; fix: "The free runner calls it; as the one writer of a doubt file it holds the required field itself (review t-10383LOQ N1)."

4. commit a1bcc7e3 message (not blocking; no logic). It names no AR-n; the diff touches AR-4 (the one path resolver's comparison: Rel, IsMarker, Same) and AR-27/AR-28 (an absent token kind stays absent through byKind and valid). Producer and every reader walked: signatures of Rel/IsMarker/Same unchanged; byKind keeps `if p != nil`. Fix: the merge commit (or an amended message) names AR-4 and AR-27/AR-28 with "unchanged behaviour".

5. card M2 DoD (spec, not the builder's; no code fix). The key `Grep '"doubt"|"--story"' factory/tools/collect/collect.go` 0 hits cannot hold together with item 3 and "byte-identical in shape": the doubt file's folder is `collect/doubt/`, so `writeRow(s, "doubt", row)` must keep the word (base had it too, in `create(s, "doubt", ...)`). The builder's 1 hit is the right reading. Fix: the Lead records the key as met by `Grep 'case "doubt"|== "doubt"|"--story"'` 0 hits (measured: the only `"doubt"` is the writeRow argument).

6. builder's report, line counts (not blocking; no code fix). "non-test code 63 in and 115 out" does not reproduce: `git diff --numstat 5ab42af7 a1bcc7e3` over non-test files gives 76 in, 136 out (collect.go 38/84, paths.go 22/33, journal.go 9/4, price.go 2/6, transcript.go 2/7, launch.go 3/2). Net removal is 60 either way; the report should name its counting carrier (perhaps code lines without comments).

Less code (Q6), beyond findings 2: parseArgs now returns one word of two; CheckArgs could test `len(args) == 1 && (args[0] == "path" || args[0] == "words")` and Run use `args[0]`, removing parseArgs (about 7 lines). Not a finding: parseArgs is the one reader the g4-F12 review asked for; the Lead's call. The 63-76 added lines are otherwise the moved bodies (Rel, Same, IsMarker), writeRow, checkAll, counts() and their comments; nothing else can leave without losing a merge.

## fixes

- F1 paths_test.go setFolds placement: no logic (a move)
- F2 collect_test.go TestRemovedFormsRefused: no logic (a deletion)
- F3 journal.go counts() and collect.go Doubt comments: no logic (text)
- F4 commit message names AR-4, AR-27/AR-28: no logic (text)
- F5 card DoD key re-read by the Lead: no logic (spec record)
- F6 builder report names its count carrier: no logic (report)

## Seam and class notes

- dashboard `kinds` now aliases journal.TokenKinds' backing array: a write `kinds[i] = ...` or an append to `kinds[:3]` in dashboard would change the journal's list. No such write exists (every use is range, Contains, or `kinds[:3]`/`kinds[3:]` in a range, price.go and capture.go/page.go). The card chose the alias; a future writer must clone.
- host_adapter kindNames is built at package init from journal.TokenKinds; host_adapter imports journal, so journal's vars are initialised first (Go spec). Order kept: in, out, cache_read, cache_write, cache_write_1h, cache_write_total.
- The launch join row (launch_test.go TestUsageRowRefused) compares sorted lists, so order is held by TestKindsJoinJournal (slices.Equal, ordered) alone -- as on base.

## Spot-checks

- Q1 kinds: TokenKinds unchanged; dashboard kinds == TokenKinds (same slice); total kind refused as a launch kind (launch.go check reads journal.TokenKinds, which lacks it) and accepted as a transcript kind (kindNames has it); transcript_test "F4 kinds typo" green in the package run.
- Q1 byKind/valid: old map literal and slice listed the same five fields; counts() order equals TokenKinds; valid's range bounds unchanged.
- Q1 collect files: writeRow marshals the same struct values (pathLine, doubtRow, returnRow) into the same folders `paths`, `doubt`, `return`: byte-identical shape.
- Q1 checkAll: Path (Version, story) = old checkMetadata; Return (stage, Version) = old loop; normalize (Action, Gap, Read...) = old checkStep.
- Q1 paths: Same body `a == b || folds && strings.EqualFold(a, b)` = old same(a, b, folds); IsMarker and Rel likewise.
- Q2: `Parallel()` in factory/tools/paths tests 0 hits (positive control: journal_test.go 1 hit); no goroutine in paths tests; `folds` is unexported, read by no other package's test (each package is its own test binary); TestRel and TestIsMarker register one cleanup per setFolds call, LIFO, the first restores the original; TestResolve's `Same("A", "a") != folds` runs outside setFolds.
- Q3: SessionTicket("", ""): FACTORY_STORY set and empty -> "FACTORY_STORY is empty: unset the variable" (TestSessionTicket row); unset -> "", nil, a path line with no story (fixture unsets it; TestPath). The conflict branch (`named != ""`) is unreachable from collect, as the card says. FACTORY_STORY carries the ticket: TestSessionTicket, TestRunPathAndWords, TestStoryResolution set it and pass. START.md names FACTORY_STORY for collect.
- Q4: readInput, DecodeJSON, fmt, doubtRow, emailRe each still have a non-test caller in collect.go; SessionTicket's `flag` parameter still used (record_cli.go `--story`, free.go `--ticket`); no old usage text pinned anywhere (Grep `words | doubt|\[--story <ticket>\]|collect takes` over factory, forge/tools, forge/tests, measure/tools: 1 hit, the new text in collect.go).
- RULES (Q5), one line per touched heading: Minimal code -- kept (less code, no new tool). Refusals and doors -- kept: the refusal names `factory collect path | words`, both usable. Contracts between code and roles -- kept: no role text names `collect doubt` or `--story` for collect (Grep over factory *.md, *.yaml, *.json). Writing factory code -- kept: `collect` still in main.go's table, mechanisms.json row names no verb. Measurement and money -- kept: kind order and absent-kind rule unchanged. Universality -- n/a (package-internal). One action, one way -- served: one list, one tail, one loop, one body, one carrier of the ticket.
- Battery: cli-args rows -- the removed forms are a closed shape; an empty argument (`path ""`), a flag twice (`path --story X --story Y`) and any extra word fall to `len(args) == 1` and are refused; quotes, spaces, non-ASCII, a config-document argument: not applicable, no free argument is left. record-file rows: not applicable, no reader changed.
- Hygiene: no Cyrillic in the diff (0, python count); `git diff --check` clean; collect.go LF ASCII.

## Probe (mutate_once.py, `--root` the scratch copy; git status empty before each)

- M-1 journal.go counts(): CacheRead and CacheWrite swapped, test TestStageSessionSpend -> killed (`all kinds: "in 1, out 2, cache_read 4, cache_write 3, ..."`); control `ok factory/tools/journal`.
- M-2 paths.go Same: `folds &&` dropped, test TestIsMarker -> killed (`IsMarker(".LIGHT-FACTORY") = [true true], want [false true]`).
- M-3 collect.go Path: `checkAll(s, s.Version, story)` -> `checkAll(s, story, s.Version)`, test TestSecretInStageAndStory -> survived. Near-equivalent, no finding: Store.Check has two texts ("expected UTF-8 text without NUL", "secret detected..."); the order shows only when Version and story both fail, each the other way; both refuse with nothing written, no caller branches on which text; base had no guard either.

## Trail

- Read: dispatch header h28.txt; draft section 3 and the small-choices line; rulings F3 and amendment; factory/RULES.md headings 1-93; frame spec AR-4, AR-15, AR-27/28 lines.
- `git diff 5ab42af7 a1bcc7e3` whole (10 files); paths_test.go top lines by Read; collect_test.go TestRunUsage, TestSessionTicket, TestDoubt, TestRemovedFormsRefused, TestSecretInStageAndStory; journal_test.go TestStageSessionSpend, TestStageSessionTokens; price_test.go TestKindsJoinJournal; local/caller.go SessionTicket; local/store.go Check; dashboard uses of `kinds`.
- Copy: `git archive a1bcc7e3 | tar -x` into scratch t-10782IMT-1, committed in a scratch git.
- `go vet` five packages: clean; `GOOS=linux go vet` the same (build-tagged paths_unix_test.go, end_unix_test.go compile).
- `go test -count=1 ./tools/journal ./tools/dashboard ./tools/host_adapter ./tools/paths ./tools/collect`: dashboard, paths, collect ok; journal FAIL TestStoriesAndUnwritable, host_adapter FAIL TestProfileNotRegular (known symlink reds, no finding).
- Built cmd/factory in the copy; `factory collect doubt`, `collect path --story X`, `collect path --story`, `collect` -> each `collect takes path or words; use factory collect path | words`, exit 2; the scratch project folder holds only `.git` after.
- `git diff --numstat 5ab42af7 a1bcc7e3` (finding 6).

## Fix round checked by the Architect (base a1bcc7e3, head 8d4ad887; border 0)

The fix diff is 4 files, 3 lines in and 19 out: two comment lines, one moved comment line, one deleted test function. No new function, branch, state or write path.
- fixed: F1 paths_test.go -- the line `Expected from C4-15` stands directly above TestMarkerWalk again; setFolds keeps its own comment.
- fixed: F2 collect_test.go -- TestRemovedFormsRefused is gone; the rows `"path --story X": false` and `"doubt": false` of TestRunUsage hold card row 1.
- fixed: F3 journal.go::counts and collect.go::Doubt -- both comments read as the finding gives them.
- F4: the fix commit names AR-4 and AR-27/AR-28 with unchanged behaviour.
- F5 (the card's DoD key): taken as met by the builder's reading; the one `"doubt"` of collect.go is the folder name passed to writeRow.
- F6: the counts in this file's numstat form are the ones used: non-test code 76 in, 136 out.
- Q walk: no behaviour line changed, so questions on inputs, errors, state, concurrency, security and universality have nothing to read; tests: one doubled test left, no assertion weakened; names and comments: now true; scope: inside the three fixes.
- dropped: a test row for the order of checkAll's values -- the order shows only when two values fail in different ways, the base did not guard it and no claim of the factory rests on it; removing parseArgs -- it is the one reader an earlier review asked for.
