# Plan review: PR 101 piece 4 fix draft (t-10336PGG, critic)

Plan: forge/specs/20261215-pr101-piece4-fix-draft.md, with section 8 (the Lead's fork rulings). Base tree /home/user/wt/piece4-int at b7891280, read only, status clean. This is a proposal: the Lead accepts or rejects it.

overall: blocker -- 3 blocking findings (1 order, 2 rulings not carried, 3 named start withholds); failure_class: spec

## Verdict lines
- node A (local, journal tickets): fit_with_fixes -- F-a is sound and the 64-byte rows kill the defect; the F-e text is missing (2), the project-differs line is wrong (10), and the time claim of test 3 is wrong (6e)
- node B (context, rows, data, Proven): blocker -- F-e and F-g(a) are not in its owns or tests (2); a named start still withholds the context (3); a Go role line stays (4); the busy line drops the lock door (5)
- node C (collect): fit_with_fixes -- one parser, paths.Rel, a 1 MiB AT row and the F-d message are all sound; the words-growth edge has no row (6f)
- node D (cmd, START, FACTORY.md): fit_with_fixes -- the prepare fallback of F-e is missing (2), plus 6a-c, 7 and 9
- order and seams: blocker -- section 8 says "B lands first, then A and D" but B's context.Run calls A's SessionTicket (S1), and C has no place in that order (1); owns are disjoint and every shared file has one writer
- ruling 1: fit_with_fixes -- 8, 9. ruling 2: fit. ruling 3: fit (knowledge half; journal half in 3). ruling 4: fit_with_fixes -- 4. ruling 5: fit_with_fixes -- 6b, 6c. ruling 6: fit. ruling 7: fit_with_fixes -- 6f. ruling 8: fit, via F-f (13). ruling 9: fit. ruling 10: fit (out of scope). ruling 11: fit_with_fixes -- 6a, 7
- F-a: fit. F-b: fit_with_fixes -- 11. F-c: fit_with_fixes -- 12. F-d: fit. F-e: blocker -- 2. F-f: fit_with_fixes -- 13. F-g(a): blocker -- 2. F-g(b): fit
- edges: 64-byte ticket fit (A test 1); 1 MiB fit_with_fixes (6f); absent knowledge fit (context_test.go::TestFreeShippedData asserts `knowledge_given: []`); absent host profile fit (Status reads the receipt and the line prints whenever !Proven); absent FACTORY_STORY fit (A test 2); journal failure blocker (3, 5)
- verbs at piece 4: fit -- every verb that lines[0..5], host_unproven and the new START text name is in the usage table at base (trail); context.go:129 `journal refile` stays in Go (4)
- stage, route or host literals in Go: fit -- none added (Proven compares the state token `UNPROVEN` that state() writes itself)
- premises: fit -- all seven re-run premises hold (Spot-checks)
- W-564PGG per path: fit_with_fixes -- the free-request row says a `stories` entry "no longer withholds", which is false for a named ticket (3); "waits for stale-lock recovery (piece 2)" is stale, because Locked already names the door (5)
- estimates: fit_with_fixes -- plausible per node; F-e and F-g are not counted (about +10); the "2 s saved" claim is refuted (6e)
- ONE ROAD: fit_with_fixes -- no language or project branch; the S8 and S9 residuals have no id (11)
- factory node: fit -- each node answers `project differs:` and `free agent:`; one correction (10)
- VARIETY: blocker -- unknown project state (a `stories` file) still stops the free entry on the named path (3); the walk itself (axes 6, 8, 9) is right
- architecture: fit_with_fixes -- AR-2, AR-3, AR-4 and AR-5 are touched but only AR-1 is named (12)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the same busy error gets two treatments, B's and C's (5); the record instruction has two homes (9)
- CODE QUALITY: fit_with_fixes -- Proven is a constant false in this build, and the row that claims to kill its point clause cannot (6d)
- tests: fit_with_fixes -- 6a-f
- readers: fit_with_fixes -- knowledge.go is answered "unchanged" but changes under F-e and F-g (2); stale base: `base b7891280 is origin/main: no` (origin/main fc3f968f plus 2 commits)
- class completeness: fit_with_fixes -- surface: Go-coded role text on the free entry; walked Fprintln, Fprintf, knowledge's fence and refusals; one sibling missed (4)
- probe: none -- plan gate, no new behaviour in a tree

## Findings
1. **Blocks: unsound order** (section 8 order line; section 5 S1). Node B's Run calls `local.SessionTicket` (node A), so B does not compile before A. F-e needs no B-before-A order: A's nextTicket only refuses an empty prefix, and only D's prepare calls B's `DefaultPrefix`. Node C is not placed at all. Smallest fix, which is the Lead's decision: keep section 3's order, A, then B and C, then D, and restate F-e as "D's prepare calls B's DefaultPrefix". failure_class: spec.
2. **Blocks: F-e and F-g(a) are carried into no node** (section 8, rulings F-e and F-g, against section 3). B's owns lack knowledge.go and knowledge_test.go, and B has no behaviour, edge or row for DefaultPrefix or for the moved lines (knowledge.go::ContextWithIDs "Project knowledge: verify observations ..." and areaLine's "write it with --area <name>"). A only says "The `LOCAL` literal: F-e." D's prepare fallback is absent. The readers section answers knowledge.go "unchanged". Smallest fix:
   - B: owns widen; `DefaultPrefix` returns `loadRules(...)["ticket_prefix"].Default`, the reader that already exists. Rows: it equals the default of the data row; the context prints the moved line outside the fence, once.
   - A: an empty prefix is refused with `name a ticket with --story`, with its row.
   - D: prepare sets `s.Prefix = knowledge.DefaultPrefix(...)` when the knowledge file is unreadable. Row: a broken knowledge.yaml plus `context --free` gives `LOCAL-1 (assigned)` through cmd.
   - Update the estimates and the readers line.
3. **Blocks: a named start still withholds the context on project state** (node B ticket rule; B test 2 row "+ `--story PROJ-1` -> refused, out empty"; g2-F1; VARIETY). Measured: `Start(s, "PROJ-1")` with `stories` a regular file returns `refused: stories must be an ordinary directory ...`, the same `invalid()` kind as a bad ticket. So with FACTORY_STORY set, which is the ordinary installed session, every `context --free` prints 0 bytes, and B's own row pins that. Smallest fix: B refuses only when the caller's value fails journal's own ticket rule (A exports `validTicket` as `journal.ValidTicket`: a seam A to B). Every other Start error prints `ticket: not recorded -- <reason>` with the context and exits 0. Flip the row. Fix the W-564 row.
4. **Fix before cut: a Go-coded role line stays** (context.go::ticket, line 129 at base: `Fprintf(b, "If it continues an open task ... Say which in one chat line; unsure: ask there, work on.")`). The section-1 check `Fprintln\(&?b, "[A-Z]` cannot see Fprintf (measured: 6 hits, not this line). Smallest fix: make it a free-row line with `<id>` (the ticket line above prints the id), and widen the check to `Fprint(f|ln)?\(&?b, "[A-Z]`.
5. **Fix before cut: B's busy line drops the door** (node B ticket; small choice 12). local/store.go::Locked returns `lock <path> is held; no factory command running? delete <path>` (the earlier decision: no breaking by age). `ticket: not recorded: busy -- run the same command again` discards that text, so on a stale lock the agent reruns forever, which is g2-F12's case. C prints the reason for the same error. Fix: `ticket: not recorded: busy -- <s.Redact(reason)>`, plus one held-lock row in B test 2. In the W-564 table, "waits for" becomes "door exists".
6. **Tests, fix before cut** (Q5):
   a. D test 1 carries a positive control inside the test (a cut-text sample), which is a listed finding: cut it.
   b. D test 3's new row (FACTORY_STORY=QA-1 with `--story QA-2`) duplicates B test 2's row through the same context.Run: cut D's row.
   c. D test 2's collect shape variants duplicate C's ValidArgs table: keep one cmd row per tool.
   d. B test 5 row "hook table emptied" has no killing power: state() writes every channel `UNPROVEN`, so Proven is false regardless of points, and the only killable mutant is `return true`. Cut the row (weakest); keep "shipped profile probed" and "no receipt".
   e. A test 3: both tests run t.Parallel. Measured 1.41 s and 3.62 s with a package wall of 3.618 s, so the merge saves no wall time. Keep the merge for the duplicate assertion and drop "about 2 s saved".
   f. C's edge "secret replacement growing the words past 1 MiB" has no row: add one with a growing test Redact.
7. **Fix before cut: per-node DoD** (section 2). The brief asks every node's DoD to name the go_checks and ci jobs; the draft gives them to D alone, while D cannot write context.go or collect.go if cognitive or clone fires there. The draft also says only vulture, tests, go-test and factory-build are `local: false`; forge/ci-jobs.json marks every go-* row `local: false`. Fix: A, B and C each run the static go_checks jobs; correct the sentence.
8. **Non-blocking: lines[1] gives the wrong record input form.** record add decodes `{"rows":[{"section":"notes","fields":{"kind":...,"text":...}}]}` (record/story.go::Draft); "rows of section notes with a kind and a text" leads an agent to a flat row and a refusal. Fix: give the literal form.
9. **Non-blocking: second home** (D, START "Work on one request"; A47). START restates lines[1], and the verbs test checks verbs, not kinds or input. Fix: the START bullet points to the context's record line.
10. **Non-blocking: node A's `project differs:` line is wrong.** "the person's answer (F-e)": knowledge.go::Prefix returns the row default only, and knowledge_test.go::TestBrokenFiles refuses ticket_prefix events. The person's road is a named ticket (`--story`, FACTORY_STORY). Correct the line.
11. **Non-blocking: S8 and S9 residuals have no id** (section 5). C4-9 K15 (a launch env leads to the file and no line) loses its code under F-b; S9 names "piece 5". Proposed: the Lead opens two work-list records with owners (collect in a launch; the F-c line's replacement).
12. **Non-blocking: AR naming and F-c's carrier** (section 1). Name AR-2 (B), AR-3 (F-e), AR-4 (F-f) and AR-5 (Proven). F-c: RULES (Writing factory code) says a missing route "leaves the agent-led path ..., never a free request". The line's exception rests on the person's word, so the line should ask the agent to keep her answer as a `question` note in the free record (the carrier).
13. **Non-blocking: `packageAbs` has no source** (B pointer). The check wants 0 `filepath.Abs` in context.go, and TestPointerPaths' "`../..` from two cwds -> identical" holds only for an absolute Package. Fix: state approvedStore's contract (s.Package absolute, project.go::approvedStore) and have the test build an absolute Package.

## Seam and class notes
- FACTORY_STORY readers in non-test Go: project.go, install.go, collect.go, context.go, caller.go. All are in owns; after the round, caller.go only.
- Hand-rolled parses in cmd: checkCollectArgs, checkPages, checkRows (D). exit_cli.go::exitArguments and record_cli.go::parseRecord are one parser each, called twice: no twin.
- Go-coded role or host lines: context.go:84-93 (B), context.go:129 (missed, 4), knowledge.go ContextWithIDs and areaLine (F-g, 2). The approvedStore refusal is a door, not a role line.
- Analog outside the zones: knowledge.go::Prefix ignores any person value (10). Its owner is node B's builder this round, if the Lead widens it.

## Spot-checks (each re-run in the base or a scratch copy)
- Exhaustion: probe test in scratchpad/t-10336PGG-1. `LOCAL-`+58 nines accepted, then an assigned start gives `refused: ticket number exhausted`; 65 bytes gives `number at most 64 bytes`; Prefix "" gives `LOCAL-1`. Holds.
- Launch branches unreachable: project.go::approvedStore refuses any LaunchField before collect.Run. Holds.
- FACTORY_STORY readers: 9 Go lines plus START.md 1 = 10, in 6 files. Holds.
- `Fprintln\(&?b, "[A-Z]` in context.go: 6. `filepath\.(Abs|Rel)\(|os\.Getwd`: 4 + 2. `freeTicket|collectUsage|contextUsage`: 10 (same count case-insensitive). Positive control: the Fprintf grep hit 129.
- `rows walk` at base: exit 1, 12 lines, `W1 finding: ... reader "context" is built`. Holds.
- Control: `go test ./tools/context ./tools/collect` gives ok 0.047 s and ok 0.040 s.

## Trail
- Read: draft whole; brief; readers trail; g2 whole; g4 F1, F6, F10, F12; g1 F11, F12, F14; frame spec section 1 variety walk; RULES (Writing factory code, Universality). Base: context.go, collect.go, tickets.go, caller.go, main.go, project.go, record_cli.go (start, add), rows.go, exit_cli.go, install.go::Run, adapter.go (selected..Status), knowledge.go (Prefix, ContextWithIDs, areaLine), local/store.go::Locked, paths.go::Rel, walk_test.go::walkRoot, assignments.yaml free row, record-schema notes, project_test.go::TestInstalledRequest, ci-jobs.json rows.
- Commands: `go test ./tools/journal -run TestZZProbe -v` (output above; the probe file was removed after); `go test ./tools/journal -run TestConcurrent -v` gives 1.41 s / 3.62 s, ok 3.618 s; the built binary's usage table (11 lines) and `rows walk` (rc 1); `git log fc3f968f..HEAD` shows 2 commits.
