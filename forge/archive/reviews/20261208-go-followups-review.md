# Critic plan pass: Go follow-ups draft (designer t-9720, L-154; D-40) -- critic t-9728

Reviewed: `forge/specs/20261208-go-followups-draft.md` (G1-G27, GQ1-GQ12, rulings 4b) and `forge/specs/20261208-go-followups-cards-draft.md` (C1-8, C1-9) at e925d23; HEAD moved during review to 6528e93 (only `20261208-parallel-sessions-ids-draft.md` and a journal changed: `git diff --stat e925d23 HEAD`), seams re-checked there. Locations are passage and card keys (refs forbids line numbers).

## Verdict

**unfit** -- 1 blocking finding (N1, C1-8 under GQ6 (b); failure_class: spec -- the card was written under GQ6 (a), the ruling came after). Passages G1-G27 are fit to apply now with the non-blocking fixes N3-N5; C1-9 is fit_with_fixes.

1. Olds at HEAD: fit -- 32 Olds (27 passages, G10 and G11 two each), each exactly 1x in its target at e925d23 and at 6528e93 (script count, trail).
2. Seams with in-flight drafts: fit -- 0 Olds in the five pre-start/R21 drafts and in the parallel-sessions draft at HEAD; G12, G13 Olds also stand in `20261208-spec-walk-p2e-draft.md`, which is already applied (a36b70a: the HEAD text came from it), not in flight; the rest are recon carry records and the architect queue (records). Positive control: `PG43` found in the pre-start gaps draft by the same script.
3. Passages do the brief and D-40, no more: fit_with_fixes -- N3, N4.
4. Rule-file ceilings and rule-cut lines: fit -- simulated apply of all 27 passages with the draft's commit lines: `rule_cuts.py` exit 0 (`cuts: 3 fragments, 0 ids gone, 3 covered`); `size_ratchet.py --base e925d23` exit 0, rules_worker 45045 -> 45043, rules_coordinator 60275 -> 59902; without the G23 raise line it reds (`scan narrowed needs ratchet-raise`), so the line is load-bearing and resolves on W-386. Two `rule-reworded` lines (G17, G18) print `unused:` -- harmless, the Lead may drop them.
5. C1-8 edges, keys, tests, mechanism rows: blocker -- N1, N2.
6. C1-9 edges, keys, tests, mechanism rows: fit_with_fixes -- N6, N7.
7. Readers: fit_with_fixes -- N5, N8.
8. Class completeness: fit_with_fixes -- axis "factory code roots" (N8), axis "A19 neighbours" (N4), axis "rulings against each other" (N2, N9, N10). Walked: the four siblings of the dispatch, `rule_cuts.py` CODE, `refs.py` CODE_DIRS, `ratchets.py` ROOTS, `size_ratchet.py` MECH/PRODUCT/TESTS, `mechanisms.json` universality row, the A19 card whole, the board.
9. One road: fit_with_fixes -- the release binary and the between-release local build reach A19 by one path only if N1 (c) holds; GQ11 (a) as worded makes the forge's secret hook read a committed binary that GQ6 (b) removes (N9).
10. VARIETY: fit -- axis 8 walked (a system with no row -> one question, agent-led path); no block, no silent default; the `narrows` residual is GQ4 (N10).
11. Factory node (`project differs:` / `free agent:`): fit -- both cards answer both; A19 r2 answers both.
12. Duplication and consistency: fit_with_fixes -- `suppress_ratchet.py` and `go_checks.py` reuse `ratchets.py` (Spec, driver); the release identity C1-8 needs exists already (C1-5 pre-push: a `v*` tag or branch `release` with `owner-word:`) and must be reused, not re-invented (N1 (b)).
13. Code quality: none found: plan gate, no code.
- probe: none -- plan gate, no new behaviour in a tree.

## Findings

**N1 (blocking, C1-8, whole card)** -- under GQ6 (b) the card as written breaks. Concrete: on any commit between releases `factory/bin/` holds no tracked binary, so `check` (CI row `factory-build`, every push) reds every target as `missing` (K4), forever red off-release. What C1-8 must change:
- (a) `check` judges only at a release commit; off a release it prints `not judged here` (exit 3, the ratchets' convention) and reds a tracked file under `factory/bin/` (a dev build committed by `git add -A`). New keys and test rows for both.
- (b) The release commit is C1-5's existing carrier (a `v*` tag or branch `release`, `owner-word:` in the tagged commit, read by `forge/hooks/git/pre-push`); no second release notion. Today "release commit" is named nowhere in the frame or parts (Grep `release commit|release tag|release branch`: 1 unrelated hit, part 4b-3).
- (c) Where the release binaries live versus the local build: if a release commit on main keeps `factory/bin/` tracked, a later session's own build overwrites tracked files (dirty tree; a stale-or-dev binary rides the next commit). One road: main ignores `factory/bin/` (owns `.gitignore`, absent from the owns now), the `release` ref carries the force-added binaries, and the local build writes the same path, so A19 r2 reads one path (G9 unchanged).
- (d) Delivers (2) door "`build` and a commit of `factory/bin/`" by the builder contradicts the ruling and D-40 ("built by CI"): name who makes the release commit -- CI artifact plus the Lead's commit (GQ5 (b)) or a bot push (GQ5 (c), an outward write); the Lead's choice. `ci.yml` then is owned outright (a release build job), not only "if the first run shows".
- (e) A host-only build (`build --host`, one target) for between releases, and who runs it before a measuring run or pilot story; a local build older than the source measures old code -- an edge and a key (e.g. `factory version` prints the source tree hash and the runner compares it).
- (f) Edges re-read: "Go source changed, binaries not rebuilt -> K2" holds only at a release; "history grows 9.3-9.6 MB per rebuild -> GQ6" becomes per release; K6 must cover an ignored local build too (`ratchets.files_of` walks the file system, `glob.glob`, so an untracked binary in `factory/bin/` reds `cannot parse` on the operator's machine).
- (g) Frame table row (G16) and the heading say "committed per system": add "at a release".

**N2 (blocking inside N1's round, C1-8 Delivers (6) and A19 r2 via G9)** -- G9 runs `factory/bin/<goos>-<goarch>/factory version`; no card delivers a `version` subcommand (Grep of the spec parts for `` `version` ``/`--version`: only part 2's frozen truth `version` and the old `python3 --version`). Input: a pilot build of the cards' subcommands -> `factory version` exits "unknown subcommand" -> A19 takes the failed-run branch on every machine: a question and the agent-led path. C1-8 delivers `version` (a key). Also Delivers (6) puts behaviour in other cards' code: `run_stage.py` putting the executable first on a role's `PATH` is C4-1's (owns `factory/tools/run_stage.py`), `register --print` writing `os.Executable` is C4-5's; C1-8 amends neither (G6 touches C4-5 deps only). Add amends lines or passages for C4-1 and C4-5.

**N3 (fix at apply, not blocking; C1-8 edges / G4)** -- D-40 says a measured block by Defender or Gatekeeper returns the decision to the owner; A19 r2 and C1-8 handle a block per person (question, agent-led path) but name no road from an observed block to the owner. Add to C1-8's edge: a block measured on the pilot's clean machines or a measuring run -> D-40 returns to the owner (W-387, 5), carrier the pilot's hand-back.

**N4 (fix at apply, not blocking; part 4-2 A19, sibling of G10)** -- after G7-G13 the AR-16 exception still reads "the session asks the installation question"; r2 has no installation (G8: "nothing to install"). One more Old, 1x at HEAD in part 4-2: «the session asks the installation question» -> «the session asks the runner question».

**N5 (fix at apply, not blocking; readers, section 6)** -- `forge/board/plan.json` holds the A19 title "Проверять наличие Python при первом запуске" (stale after G7: the answer "unchanged" is wrong); and `forge/board/check_coverage.py` expects one board row per `### C1-n` heading (`spec_ids` regex), so C1-8 and C1-9 headings need board rows when they land.

**N6 (fix before C1-9 apply; C1-9 Delivers, keys, test)** -- GQ8 is ruled (a) (vulture as a baseline-and-shrink ratchet), yet C1-9 has no vulture row: no Delivers item, key, test row, CI row or mechanisms row; only a conditional `ci-requirements.txt` owns. Add them, or the ruling is unexecuted. K3 (`go-crap` reads `crap_limit`) has no test row. `suppress` and `go_checks.py` name no `forge/mechanisms.json` rows for the tools themselves (only "each subcommand"): name `forge/tools/go_checks.py`, `forge/tools/suppress_ratchet.py`, `ci:suppress`.

**N7 (fix before C1-9 apply; C1-9 Delivers (2))** -- the suppression scope is `forge/**`, `measure/**`, `factory/**` with no file globs: read literally it scans `.md` specs (this draft holds `# noqa`, `//nolint` as text) and, at a release, `factory/bin/` binaries. Name `**/*.py` (tokenize COMMENT) and `**/*.go`. Measured baseline facts for the spec: 99 sites in 32 files, all `# noqa` (E402 58, E731 22, BLE001 18, B018 1); `type: ignore` and `pragma: no cover` 0 today.

**N8 (fix before C1-8/C1-9 apply; the `factory/cmd/` root)** -- GQ2 (a) adds `factory/cmd/factory/` (main, the subcommand table) and G23 counts it, but every other forge reader of the factory code roots skips it: `universality.py` NAME_ROOTS (`factory/tools`, `factory/hooks`) -- input: `"claude"` in the subcommand table of `factory/cmd/factory/main.go` -> no finding (a harness name passes); `size_ratchet.py` MECH and PRODUCT; `rule_cuts.py` CODE; `forge/TESTING.md` rule 1 (lacks `factory/hooks/` too -- the draft reports it as an analog with no executor, which the Fix-the-class rule does not allow). `refs.py` is covered by G24 (`code_kinds` glob wins outside CODE_DIRS). Owners: NAME_ROOTS and the `mechanisms.json` universality row -> C1-8 (owns universality scope); MECH, PRODUCT, CODE -> C1-9 (owns `size_ratchet.py` globs; add `rule_cuts.py`); TESTING rule 1 -> a passage in this draft now (rule file, unbudgeted).

**N9 (residual, proposed node; GQ11 vs GQ6)** -- GQ11 (a) says the forge's `secret_scan.py` "calls the committed executable of its host"; under GQ6 (b) no executable is committed between releases, so the hook fails closed (`Cannot`) on every commit off a release, on any machine without a local build. The C4-10/C4-11 texts are not in this draft ("by the Lead or a short draft"). Proposed node: L-154 sub-item "C4-10/C4-11 under D-40 and GQ6 (b)" (the local build path, the `secret_rows.py.next` placement of C1-5 re-read for a Go subcommand), owner: the Lead.

**N10 (fork consistency, decision stays the Lead's or the owner's; GQ4)** -- the GQ4 ruling rests on "+9.6 MB per rebuild"; under GQ6 (b) the cost is per release only, so GQ4 (b) six targets (adds darwin/amd64, windows/arm64, linux/arm64) costs about +9.6 MB per release and removes the `narrows` line. GQ4 is marked `narrows`; COORDINATOR (Owner's words and questions) keeps a narrowing of what she asked for her. Alternative named: GQ4 (b), or (a) put on her list as a narrowing.

## Seam and class notes

- G25 widens "every rule-file ceiling" to "any `forge/budgets.json` ceiling": consistent with plan 4 item 2 ("поднять потолок может только владелец"), so it removes W-251's exception and adds nothing; errs toward waiting.
- Brief gap, not the draft's: W-388's "no cyclic imports" for the forge's own Python has no row (the brief asks Go only). Proposed node with the Lead.

## Spot-checks

- F31: 9 lines in 6 files (`grep -c F31`: frame 3, 3b 1, 4-2 1, 4-3 1, 4b-4 1, part 8 2); part 8 lines are "t-1965 F31", 4b-4 the id-use trail -- kept rightly.
- F10/F31 outside specs and records: 11 files, all other ids (`git grep -c -i -E '\bF(10|31)\b'`).
- C3-1 S11 already maps escaped bytes to U+F780..U+F7FF; G1's "U+F700 plus the byte" matches (traced, no finding).
- Secret table: 7 glob rows, 9 regex rows, no lookaround, backreference, `\Z` or `(?x)` (script over `secret-patterns.yaml`).
- `ci.py check` refuses a growing `not_built` set (TESTING rule 6; `ci.py` usage line) -- contradiction (1) holds.
- `test_budgets.py`, `test_refs.py`, `test_carry.py` hold `factory_code` and `code_kinds` only in fixtures -- the draft's estimate verified.
- No tool reads `# remains:` (Grep of tools, hooks, tests; positive control: the RULES and `critic.md` lines found).

## Trail

- Read: brief, draft, cards whole; D-40, W-386..W-389; architect queue (Factory language); after apply RULES Writing factory code and A19; COORDINATOR owner-away; plan 4 item 2, S1; `universality.py`, `ratchets.files_of`, `size_ratchet.py`, `rule_cuts.py`, `refs.py`, `check_coverage.py` (the parts cited); C1-5 release clause.
- Commands (outputs quoted above): Old counter `scratchpad/t-9728-1/olds.py` (32 x `count=1`, seams `[]`); apply simulation in a scratch clone at e925d23 (`apply.py`: all 27 applied, each Old asserted 1x), commit with the draft's lines; `rule_cuts.py --root . --base e925d23` exit 0; `size_ratchet.py --root . --base e925d23` exit 0, and exit 1 with the raise line removed; `refs.py check` in the clone: `refs: green`; suppression grep over `forge/**/*.py measure/**/*.py`: 32 files; `git grep` of the release words, `version`, `check_coverage`, `code_kinds`.
