# PATHRES-1 plan review (t-9841JGZ, critic, 09.12.2026)

Reviewed: forge/specs/20261209-pathres1-path-resolver-draft.md r0 (card C4-15, node L-186JGZ) at HEAD 8992fe9a9562. Forks F-PR1..3 (a) are taken as ruled; nothing below re-opens them.

## Verdict lines
- draft PATHRES-1 r0: blocker -- 5 blocking findings (F1-F5): paths outside the project have no road, the stored form contradicts the safety judge, nine sites uncovered, a second root road left in C4-9, an undecided working-folder edge. failure_class: spec.
- class completeness: walked the stored/printed/resolved-path axis over every card of `forge/specs/2026112*-spec*.md` (count of `path|_place|folder|--out|--report|where:` per card), neighbours twin-walked (producer and reader of `permissions.paths`, record path fields and `observe` paths); 9 cards hold path sites with no passage and no `unchanged:` line (F3), plus C4-9 (F4).
- tests: fit_with_fixes -- one table, both flavours, a key per named edge; the rows for F1, F2, F5, F6 and a volume-root key are missing (list under Tests). No duplicate row; budget held.
- one road: blocker -- C4-9 keeps its own project-root and project-path road ("not proposed here", F4); the A2 matcher and the C3-4 join keep their own containment/compare (F3).
- factory node (project differs / free agent): fit_with_fixes -- both answers present; the marker line is mislabelled (F10).
- duplication and consistency: blocker inside F2 (PR-P4 vs C4-15 Delivers 3) and F1 (PR-P5 vs PR-P6, PR-P22 vs Delivers 4); C3-7 `where:` keeps its own `<work_root>/stories/<id>` spelling while Expand is declared "the one expander" (F3).
- code quality: n/a -- plan gate, no code.
- VARIETY: holds for an unknown harness (no token, floor) and an unknown folder (`no root` named, door); breaks once in F5(a): a probed-then-unstartable hook command is no known state.
- Olds: fit -- 23 Olds, each once in its named target (Spot-checks).
- probe: none -- plan gate, no new behaviour in code.

## Findings

**F1 (blocks) -- outside paths have no road.** C4-15 Delivers 3, 4, 5; PR-P5, PR-P6, PR-P9, PR-P18, PR-P22; touches RULES Delivery "Nothing the factory writes or names", frame 2e OUTWARD, A2, AR-4. F-PR2 (a) decides the *value* of an outside place or root (her literal); nothing decides the *paths under it*, and the card's functions refuse them:
- (a) `lease_place` `/srv/leases` (her literal) -> PR-P22 "made absolute by the resolver's `Abs`" -> Delivers 4 "one outside ... returns `outside`" -> `stand.py` cannot open the lease. The same for an outside `docs_place`/`evidence_place` (PR-P9).
- (b) a `tests` root `/home/u/autotests` beside the product repository (2e: writes under a `tests` root are allowed; A2 K2) -> PR-P18 judges by `Rel` -> `outside` -> the hook refuses every test write her G3.P approval opened (the draft's edges: "outside the fence (hooks)").
- (c) a `tests`/`evidence`/`delivery` row for a file under that root: PR-P6 admits "the granted roots", PR-P5 `check` demands the stored form (relative to the project root, no `..`, no leading `/`) and "under ... a `repositories` root": no string satisfies both. PR-P5 contradicts PR-P6.
Fix: the resolver holds the granted roots (project root plus each outside literal); a path under an outside root is stored as that root's literal plus `/`-segments (or a root id prefix, the Lead's pick); `Abs` returns an outside granted literal; containment is judged per granted root; keys and rows for (a)-(c).

**F2 (blocks) -- lexical stored form vs the resolved judge.** C4-15 Delivers 3 and small choice 5 ("the stored form keeps the lexical path"), PR-P4 ("both in the resolver's stored form after resolving `..` and links"), PR-P18; touches A2, C3-1 `permitted` (K14), the draft's own error direction. The two texts define the stored form opposite ways; the builder picks one. If the lexical form reaches `permitted`: her row `paths: [qa/out/]`; `qa/out` replaced by a link to `src/` (an `exec` write the hook does not see, A12 residual) -> write `qa/out/main.go` -> `Rel` stores `qa/out/main.go`, inside -> byte match -> allowed, product source written. C3-1 at HEAD resolves links first -> `src/main.go` -> refused. The same hole opens in A2's longest-root judge if it reads the stored form. Second gap in the same sentence: `Find` returns the resolved root; an absolute input given through the unresolved prefix (a home on a link, macOS `/var` -> `/private/var`) has no textual prefix to cut, so "the lexical path" is undefined. Fix: `Rel` returns the stored (lexical) form for records and the resolved form for every judge (`permitted`, `outward_write`, A2 roots, X5), or one resolved form for both; PR-P4 and Delivers 3 say the same thing; keys: a retargeted link refused; an absolute input through the root's link -> the same stored form as the resolved one.

**F3 (blocks) -- path sites not covered or named.** C4-15 amends line, section 7 Readers; touches RULES One action "A tool that exists for a problem is wired everywhere" (every site listed), "A change finds its twins", Continuity "Every field read has a producer"; AR-4 (PR-P1 changes its meaning). No passage and no `unchanged: <why>` for:
- C3-4 `world.py diff`: touched paths from `observe` events against "every path field of live rows" -- a join. `file_path /home/u/p/docs/r.md` (harness input, absolute: estimate, not verified) vs `delivery.path docs/r.md` -> listed `unreferenced` -> a false X3 debt; the snapshot yaml stores file paths too.
- C4-5/C4-6: the `observe` event's `paths` written to the journal -- a store; PR-P16 judges them, never says their stored form.
- C3-7: `where: <work_root>/stories/<id>/delivery/md/` (a second spelling of `<story>`, though Expand claims C3-7), `accept_target` `md:<path>`, the `delivery` row's `path`, and the text "paths relative (AR-4)" whose AR-4 changes. Section 1 axis 6 promises `accept_target` stored by `Rel`; no passage carries it.
- C4-4: `--tests <paths>` (given relative to the agent's folder), `--report <path>` copies, `--evidence <path>`, `bind.yaml` artifact path, the printed "raw path" and "read <raw path>"; only `cwd` is amended (PR-P17).
- C3-2 `context.py`: record path, facts path, default form path, destination, `project:<path>` -- the twin of PR-P3 (frame 2b) left as is; section 7 says "each changes in its passage or seam", but C3-2 has none.
- C4-3 `ask.py` and frame 2a `paths`: the producer of `permissions.paths` (from role-written `permits`) is unchanged while PR-P4 makes its reader compare stored forms: a starved twin (`./ci/nightly.yml` stored as written never matches).
- A2 Delivers: the longest-root judge and the `test_form` glob match (C4-5's one matcher) compare paths by their own rule; SD-1's seam routes `path_glob` to the stored form, A2's matcher is left out.
- A7: G4.6 "a `mock` path under a `mock_base` path" -- containment.
- C4-2 `critic.py` and C4-8: open/write the file at a `delivery` row's `path` (`Abs`).
Fix: a passage or an `unchanged: <why>` line per site; the amends line gains C3-2, C3-4, C3-7, C4-2, C4-3, C4-6, C4-8, A7 and frame 2a.

**F4 (blocks) -- a second root road left in C4-9.** Section 1 contradiction (6), section 4 RE2-R1 seam; touches P31, RULES Delivery ("one project-marker walk finds it"). The collector computes `project_id` over "the project path relative to the git top" (collector card Q11) and maps absolute paths to `<project>` (R16): both need the project root, which C4-9 finds by its own road. "May later take the root from `Find` (not proposed here)" is a non-goal that leaves a shared mechanism outside. Fix this round: a passage on C4-9 (root from `Find`, project path by the resolver) or a seam line with the C4-9 executor named.

**F5 (blocks) -- the working folder is not the root.** C4-15 Delivers 3 and 6, PR-P12, PR-P15, profile row `command_root` (default empty); touches P8, A2, RULES Contracts "A path a role needs is given to it", AR-28. The draft expects sessions in subfolders (project differs: "found by the walk from the folder the session or hook works in"), but three neighbours of that surface stay undecided:
- (a) with `command_root` empty, the registered command `.light-factory/factory/bin/<host>/factory` resolves against the hook's working folder; a session opened in, or moved by `cd` to, `proj/src` cannot start it. The probe proved it once from its own folder, so the point reads proven while the fence does not run; how the harness treats an unstartable hook is estimate, not verified (non-blocking errors fail open). No error direction, no key.
- (b) outside a launch (the agent-led path, which C3-2 keeps; the person's own session) a root-relative print seen from `proj/src` opens `proj/src/docs/x.md`. PR-P15 fixes launches only.
- (c) `Rel(p, from)` with `from` not the root has no key.
Fix: a command form that does not depend on the working folder (the harness's project variable as the claude-code `command_root`, estimate, or the Lead's pick) and its key "hook fired from `proj/src` runs"; prints from a non-root folder name the root relative to that folder once (or the Lead's form); keys `Rel("../docs/x", "src")` -> `docs/x`, `Rel("../../x", "src")` -> outside.

**F6 (fix before merge, not blocking) -- two stored forms for one Windows file.** C4-15 Delivers 3, K4; AR-4 "one stored form". `c:\P\A` is inside, but the lexical form keeps `A`, so `Docs/r.md` and `docs/r.md` both occur: `permitted` refuses (errs safe) and the C3-4 join reports a false `unreferenced`. Fix: store the case found on disk, or one compare function used by every join; a key.

**F7 (fix before merge, not blocking) -- the DoD grep checks less than AR-4 says.** C4-15 DoD; PR-P1 New "joined, split or found by hand". `filepath.Rel|os.Executable|EvalSymlinks|Getwd` misses `filepath.Join|Abs|Clean|Dir|ToSlash|FromSlash`, `path.Join`, `os.Chdir`, and it runs once. Fix: the wider pattern (package data through a `Package()` helper), kept as a C1-2-style counter row.

**F8 (fix before merge, not blocking) -- "a different volume" is undefined on POSIX.** Section 1 error direction, Delivers 3. Read as a device id, a mount inside the project (a bind-mounted `node_modules`) becomes `outside` and every write there is refused. Fix: a volume is a drive letter or UNC share; a key.

**F9 (fix before merge, not blocking) -- a premise that does not reproduce.** facts line one: "Glob `factory/*` -> `factory/RULES.md` only"; `find factory -type f` also gives `factory/data/secret-patterns.yaml`. "No Go code" holds. In owns, `factory/data/hosts/claude-code.yaml` is absent at HEAD: name it as rows in C4-5's file.

**F10 (fix before merge, not blocking) -- a mislabelled project-differs line.** C4-15 project differs, `.light-factory/`; RULES Universality "Every factory node". This folder sits in her project, so "n/a -- package-internal" is the wrong label. Under F-PR1 (a), the line should say: fixed, her word has no road, carrier the Lead's ruling (owner may cancel). Proposed node PATHRES-1b, owner the Lead: the owner's word on a fixed marker folder, quoted with its carrier.

## Tests (rows per edge)
Present: K1-K9 and the battery cover absent root, nesting, links, separators and outside. To add: outside granted root write/store/open (F1); a retargeted link refused, an input through the root's link (F2); a hook from a subfolder, a print from a subfolder, `Rel` with `from` (F5); Windows case canonical (F6); a volume root as project root (an edge with no key); `Command` in the `windows` flavour (`.exe`, `\`); `.light-factory` as a file -> not a marker. Duplicates: none found (keys and site rows compared by input).

## Seam and class notes
- INS-1: Delivers 1 and 9 match `Package()`/`Rel` (the INS-1 Delivers 9 line names L-186JGZ); fine.
- HP-1a K10 (a clone holding the source's registration bytes) agrees with F-PR3 (a) only once F5(a) is decided.
- SD-1 seam is the model F3 asks of A2's matcher.
- Forge analogs (`refs.py` `local_roots`, `dispatch_line.py`, `secret_scan.py`) are another pile: named, not widened.
- Invariants not named by the draft but touched: X3/X5 (C3-4, F3), 2a `paths` (F3).

## Spot-checks
- 23 Olds, each once: python `str.count` per Old over the parts plus RULES -> 22 x `1 0`, PR-P23 `0 1`; each Old's file matches its named part. Control: same script found 23 Old markers in the draft.
- No Go code: `find factory -name '*.go'` -> empty; control `find factory -type f` -> 2 files (F9).
- L-186JGZ: status field `"state": "open"` (forge/worklist.yaml grep of the row).
- Uncovered cards: grep -c -i -F over the draft: C3-4 0, C4-2 0, C4-3 0, C4-8 0, A7 0, `world.py` 0, `observe` 0, `test_form` 0; control `C3-6` 13.
- C3-1 `check` at HEAD: "paths relative (AR-4) and under the story folder or a `repositories` root"; C3-7: "not outward, paths relative (AR-4)" (grep -o, part 3).
- factory-design.md: Russian; English greps are void (control `the` -> 0); read by Russian stems: no path text.

## Trail
- Read: the draft; RULES Delivery..Changing the factory; A2; C3-4 Delivers; C3-1 `check`; C3-7 edge; C4-4 Delivers; C4-5 profile line; INS-1 Delivers 1, 9, R8; HP-1a register, K10; collector Q11, R16; L-186JGZ.
- Commands: `git status --porcelain` (journal, snapshot: not mine); a per-card path-word count over the parts; path-word grep -i over the parts; Old scripts; `find factory`; the grep -c table; `python -B forge/tools/refs.py check` -> `refs: green`.
