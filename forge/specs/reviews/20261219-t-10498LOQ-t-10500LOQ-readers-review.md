# t-10504LOQ critic: t-10498LOQ (b8988b19) and t-10500LOQ (69b08e45), factory data readers

t-10498LOQ: blocker -- F1 adds a second bounded confined read in package local, and it drops the ReadBounded guard. T1: a probe mutant that drops install's text-keeping branch survives. failure_class: capability
t-10500LOQ: fit_with_fixes -- the about_tags row has one reader, and that reader accepts the key. The four refusals name the file. Validation behaves as before. F5, not blocking, is the axis line in the commit.
TESTS t-10498LOQ: fit_with_fixes -- P2 is killed and P1 survives (T1). Expected values come from the dispatch edges and the measured old text. No row is a duplicate. One test was rewritten: TestOutsideSymlink now also checks "is not regular"; before, nothing pinned that text.
TESTS t-10500LOQ: fit -- P3 is killed. The bogus:KN-1 row has no red-before, which is right: edge (3) says the behaviour does not change, so this is not a defect item. The absent and empty rows hit one branch, and both are named by edge (2).
ONE ROAD: fit -- CheckWork, checkFile and regular() now read through the one local.RegularFile. The tag set is one data row with one reader. No language, project or case reaches a shared mechanism by another way.
FACTORY NODE: fit -- both dispatches carry `project differs:` (none / factory vocabulary) and `free agent: n/a`. These are internal readers.
DUPLICATION AND CONSISTENCY t-10498LOQ: blocker -- F1. readLimited copies the closure of local/store.go:171-181.
DUPLICATION AND CONSISTENCY t-10500LOQ: fit -- none found. I grepped the old literal and the tag words in factory/tools Go code outside tests (0 code hits; the positive control `"onboard"` gives hits), and found one decoder of record-schema.yaml.
CODE QUALITY: fit_with_fixes -- the new functions are at most 22 lines with at most 2 nesting levels. F1 is the only copy. F3 is a note.
VARIETY: fit -- an unknown value is never let through silently. A missing about_tags refuses at the schema read and names the file. An unlisted tag is refused as before. Over 1 MiB refuses with the startOver door.
ARCHITECTURE: fit_with_fixes -- F4: neither commit names an AR-n. No reader is starved: every producer/reader twin was walked (below).
RATCHETS: none raised -- neither diff touches a ratchet row. CI was not run on either branch (not pushed), so the CI result is the batch's.
probe: P1 survived, P2 killed, P3 killed (3 of 3, runner forge/tools/mutate_once.py --root, control green before each, trees clean before and after)
class completeness: axis 1 (one road) walked. (a) Lstat+IsRegular+ReadFile triples under factory/tools: none left. rows/package.go:96 is the non-goal. rows/package.go:46, rows/pages.go:41, rows/walk_data.go:97, paths.go:64 and install/tree.go:24 only stat; tree.go:55 streams a hash. (b) bounded reads `io.ReadAll(io.LimitReader(`: store.go:177 is copied by the diff (F1). host_adapter/launch.go:255, free/free.go:105, collect/collect.go:85 and free/next.go:261 read a person's path or stdin, not an os.Root. They are analogs and are not wired here. (c) readers of record-schema.yaml: one decoder.

## Findings

F1. Blocks the merge. local/package_data.go:59-71 `readLimited` repeats the ReadBounded closure, local/store.go:171-181 (Open, deferred Close join, `io.ReadAll(io.LimitReader(f, limit+1))`, `> limit` -> ErrReadLimit). The package now has two bounded readers, which is an axis-1 copy. The copy also loses the guard at local/store.go:168 (`limit < 1 || limit == 1<<63-1`). Failure scenario: `RegularFile(r, "f", math.MaxInt64)` on a non-empty regular file. `limit+1` wraps to MinInt64, LimitReader returns EOF at once, and the call returns (empty, true, nil): a silent empty read. No caller passes that today. Fix: ReadBounded's closure calls readLimited(r, p, limit), and the limit guard lives in one place.

T1. Blocks the merge (test killing power on edge 2). install/install_test.go:277 expects "regular file". Once the ErrNotRegular branch of install/state.go:78 is dropped (P1), the receipt directory gets local's "<receipt>: expected a regular file". That still contains "regular file", so the mutant survived. Nothing pins install's own "%s must be a regular file". Fix: make the row expect "must be a regular file". The link branch (state.go:80, node's "symbolic links and special files are refused" for a receipt link) has no row either. A receipt-link row would pin it, if the budget allows.

F2. Fix before merge, not blocking. Edge (4) asks that an absent file behave "exactly as today". At pages_check/pages_check.go:327-329 an absent page file now ends `page P file F: file does not exist`. Before, it ended `page P file F: statat craft/a.md: no such file or directory` (measured below). The class, page and file are kept; only the OS tail changed. Fix: wrap the name as adapter.go:290 does (`fmt.Errorf("%s: %w", name, fs.ErrNotExist)`). Otherwise the Lead accepts the shorter tail.

F3. Note, not a finding. pages_check.go:355 does a second Lstat after the read, only for the mode the rewrite keeps. The fail path that follows is reachable only by a race. It is kept on purpose, with a comment.

F4. Not blocking. The b8988b19 commit names no AR-n, yet it touches AR-9: the knowledge wholeFile/unreadable doors and the install and pages texts are kept. The 69b08e45 commit names no AR-n either, yet it touches AR-27: an unknown tag never passes, and a missing table refuses. The builder reports are not in my manifest, so I could not check whether the reports name them.

F5. Not blocking (t-10500LOQ commit 69b08e45). It says `axis 1: n/a tag set moved verbatim, no new gate`. The diff adds a new gate, four refusals in rows/schema.go:124-131, with rows in schema_test.go:34-37. The move is itself axis-1 work (one table instead of a literal), so the honest line is `axis 1: covered`.

## Seam and class notes
- t-10500LOQ: schema.go:42 adds a field to Schema and :102 adds a call ahead of the record/1 check. Both are additive and nothing is reordered for other callers. A schema without about_tags now fails on about_tags before the record/1 check.
- Stale prose outside owns: forge/specs/20261216-free-stages-plan-nodes.md:51 still names `local.PackageData`/`PackageBytes`. The second name no longer exists (`grep -rn PackageBytes` finds only that file and archived reviews).
- The two branches touch disjoint files. Base f67866aa is an ancestor of the main checkout HEAD 4bc897d2, and HEAD has not changed the reviewed files since then. `base f67866aa is origin/main: no` (local origin/main e0075255 has diverged).
- install/state.go:77 discards `found`, and readWitness (state.go:111) tells absent by `b == nil`, as before the diff. TestRegularFile's absent row checks `b == nil`, which this reader relies on, so the row is not a duplicate of TestPackageData's absent.json row.

## Spot-checks
- "Every reader accepts about_tags": the one decoder is rows.ReadSchema -> local.PackageData -> DecodeJSON with DisallowUnknownFields (local/json.go:32), into Schema, which now has AboutTags. There are no other decoders. `grep -rln record-schema --include=*.go --include=*.py --include=*.js --include=*.sh` finds only rows/* and record/fields.go (the positive control is the same grep finding schema.go). There is one copy of the file (`find -name 'record-schema*'`). Schema id record/1 unchanged: correct.
- "No tag literal left": grep `"knowledge", "plan", "onboard"` in factory/tools Go gives 0 hits. Producers `"knowledge:|"plan:|"onboard:` in non-test Go: 0.
- Refusals name the file: schema.go wraps check errors as `record-schema.yaml (C3-1): %w` (ReadSchema, about line 90).
- CheckWork classes, traced: Lstat error -> unreadable, as before. Directory -> ErrNotRegular -> "must be an ordinary file" (row knowledge_test.go:537). Over maxStore -> "is larger than 1 MiB" (new row). Absent -> nil (new row).
- install regular(), traced: directory -> node nil -> "must be a regular file"; link -> node's refusal; absent -> (nil, nil). All the same as before.
- No caller of PackageBytes is left in Go. Callers of RegularFile: 6 (pages_check.go:322, install/state.go:77, host_adapter/adapter.go:288, knowledge.go:128, local/package_data.go:19, free/record.go:79).

## Trail
- Read: both briefs and c10.brief.md; `git diff f67866aa..b8988b19` and `f67866aa..69b08e45` whole; local/store.go:165-186; install/tree.go:16-28 and 45-68; install/state.go:76-116; knowledge/knowledge.go:100-160; knowledge_test.go:180-210 and 520-590; install_test.go:232-300; package_data_test.go:1-58; rows/schema.go:60-100; schema_test.go:1-75; record/contract.go:17-34; local/json.go; forge/tools/mutate_once.py.
- Narrow tests (control): `go test -count=1 ./tools/local/ ./tools/pages_check/ ./tools/install/ ./tools/knowledge/ ./tools/host_adapter/ ./tools/free/` in t-10498LOQ gave ok for all 6 (free 46.4s). `go test -count=1 ./tools/record/ ./tools/rows/` in t-10500LOQ gave ok, ok. `gofmt -l ./tools` printed nothing in both trees. CRLF: 0 CR before and after in all 14 touched files.
- Old absent text, measured in scratchpad/t-10504LOQ-1/main.go with Go 1.26: `before: page P file craft/a.md: statat craft/a.md: no such file or directory` / `after:  page P file craft/a.md: file does not exist`.
- P1: `mutate_once.py --root /home/user/wt/t-10498LOQ --target factory/tools/install/state.go --old '	if errors.Is(err, local.ErrNotRegular) {' --new '	if false && errors.Is(err, local.ErrNotRegular) {' --package tools/install --test TestNonPackagePaths` -> control PASS, mutant `--- PASS: TestNonPackagePaths`, `outcome: survived`.
- P2: `--target factory/tools/local/package_data.go --old 'int64(len(data)) > limit' --new 'int64(len(data)) >= limit' --package tools/local --test TestRegularFile` -> control PASS, mutant `package_data_test.go:79: at the limit: [] false work file exceeds read limit`, `outcome: killed`.
- P3: `--root /home/user/wt/t-10500LOQ --target factory/tools/record/fields.go --old 'slices.Contains(v.doc.rules.AboutTags, prefix)' --new 'prefix != ""' --package tools/record --test TestProtectedBatch` -> control PASS, mutant `--- FAIL: TestProtectedBatch` (an assertion failure, not a build error; the only row this mutant changes is bogus:KN-1), `outcome: killed`.
- `git status --porcelain` printed nothing in both trees before P1 and after P2 and P3.
- The builders' mechanical layer (verbatim DoD tails, `similar:`/`friction:` lines) was not attached; the dispatch gave only a summary (go test ok, go-crap/go-dead 0). I did not check `similar:`/`friction:`.
