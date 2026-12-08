# Critic re-review: Go follow-ups r2 (designer t-9720 fix round) -- critic t-9734

Reviewed: the fix diff e925d23..b4f7b5c of `forge/specs/20261208-go-followups-draft.md` and `forge/specs/20261208-go-followups-cards-draft.md` against verdict `forge/specs/reviews/20261208-go-followups-review.md` (N1-N10) and section 4b with the r2 forks (GQ4 (b), GQ5 (b), GQ14 (a), contradiction (9)). HEAD is 832d05e; since b4f7b5c only `20261208-parallel-sessions-ids-draft.md` and a journal changed, and since e925d23 the only target change is `forge/board/plan.json` (rows O1-O4 and Архитектура, not A19 or C1-7). Locations are passage and card keys.

## Verdict

**blocker** -- 2 blocking findings (R1 G32 mechanism, R2 refs DoD red); failure_class: capability (the round's text; both are small edits). N1-N10 are all closed; no N stays open.

- N1 (C1-8 under GQ6 (b)): fit -- (a) off a release exit 0 plus the not-judged line, tracked file red (K8); (b) C1-5's `v*` / `release` carrier reused (K9); (c) `.gitignore` owned, one path; (d) GQ5 (b) release step, `release.yml` owned; (e) `host` plus hash (K10), GQ14; (f) edges re-read, K6 tracked or ignored; (g) G16 "at a release".
- N2 (`version`, C4-1, C4-5 amends): fit_with_fixes -- R5 (C4-1 insertion point).
- N3 (block -> owner): fit -- C1-8 edges, carrier the pilot's or the run's hand-back.
- N4 (G28): fit -- Old 1x in part 4-2; after apply A19 holds no Python or install line except G8's history clause.
- N5 (G29, G30): fit -- both Olds 1x; `plan.json` parses after apply; `check_coverage.py` needs exactly one board row per canonical `### C1-n` heading and allows a row before its heading, so G30 is green either order.
- N6 (vulture, K3, tool rows): fit.
- N7 (suppression globs, baseline): fit -- but R2 (its baseline sentence reds `refs.py`).
- N8 (code-root readers): fit_with_fixes -- R7 (which universality row).
- N9 (G33-G41): fit_with_fixes -- R3, R4.
- N10 (GQ4 (b)): fit -- six targets in C1-8 (1), cost per release 6 x 3.1-3.2 MB, `narrows` gone from section 1, G4 reads "was".
- New Olds unique at HEAD: fit -- 47 Olds of G1-G41 each count=1 in its target at 832d05e, the C4-1 and C4-5 amend anchors 1 each (trail); r1 passages byte-identical except G4, G16 (claim verified, G4/G16 detected as the positive control).
- Seams: fit -- G28-G41 Olds stand in no in-flight draft; G33-G41 Olds stand in `20261130-secret-parser-draft.md` only (an applied record, as the draft says; it counts "7 hits", the script finds 11 Olds there: harmless). The parallel-sessions draft also edits COORDINATOR but shrinks it about 4 bytes.
- Rule-file ceilings and rule cuts (scratch clone, all 41 passages applied, the draft's 7 commit lines): fit for size, R6 for the figure -- `rule_cuts.py` exit 0 (`cuts: 3 fragments, 0 ids gone, 3 covered`); `size_ratchet.py --base 832d05e` exit 0; rules_coordinator 60275 -> 60148 of 60416 (G25 -373, G32 +246), rules_worker 45045 -> 45043.
- Tests (card rows): fit_with_fixes -- a row per behaviour (K8, K9, K10, `version_test.go`, K3, K7, the C4-1/C4-5 rows); R4 (G34 fixture on Windows).
- One road: fit_with_fixes -- one binary path read by A19 r2, `host`, the release and the forge hook; one hash definition; R3 (stale host build behind the hook) and R8 (a second copy of the release ref names).
- VARIETY: fit -- axis 8 walk holds (six rows, a system with no row -> one question, agent-led path); the forge machine with no Go fails closed with a door (AR-28, safety class), not a project value.
- Factory node (`project differs:` / `free agent:`): fit -- both cards answer both.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R8; `factory_build.py` the only hash definition; `suppress_ratchet.py`/`vulture_ratchet.py` reuse `ratchets.py`.
- CODE QUALITY: none found: plan gate, no code.
- class completeness: walked the N8 readers (NAME_ROOTS, both universality rows of `mechanisms.json`, MECH, PRODUCT, TESTS, CODE, TESTING rule 1, `refs.py` CODE_DIRS), the secret-hook chain (G33-G41: pre-commit, pre-push, `secrets` row, `test_hooks.py` fixture, hooksPath), the freshness axis (release `check`, `host`, measuring run G32, forge hook) -- R1, R3 are its leftovers; build-config axis of the hash (R9).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings

**R1 (blocking; G32, GQ14 (a) mechanism)** -- G32 says a measuring run or pilot story "starts on a fresh host build: its dispatch's first DoD line is `python -B forge/tools/factory_build.py host` (... exit 2 stops it)". A DoD is the check run after the work (CLAUDE.md Worker duties: "One verification run after your last edit"). Input: a measuring-run dispatch whose DoD opens with `host`, main's last Go merge after the last local build. Output: the story runs first on the stale build (or, with none, A19 r2 takes the no-runner road and the run measures the agent-led path); `host` then prints `built` after the fact and exits 0 -- the error direction "toward a fresh build" (section 1) does not hold. Fix (decision stays the Lead's; still GQ14 (a)): «starts on a fresh host build: the Lead runs `python -B forge/tools/factory_build.py host` in the run's tree before dispatching it (exit 2: not dispatched) and quotes its `fresh` or `built` line in the dispatch's `given:`». Same words in GQ14 (a) and the C1-8 edge "run as the first line of a measuring-run or pilot-story dispatch".

**R2 (blocking; DoD red; cards draft, C1-9)** -- `python -B forge/tools/refs.py check` at HEAD: `refs: red, 2 findings`, both new in r2 (0 such tokens in r1's cards file): (a) C1-9 amends writes a card id with no heading in front of "`rule_cuts.py` CODE gains `factory/cmd/`"; fix: drop the id, «`rule_cuts.py` CODE gains `factory/cmd/` (N8)». (b) C1-9 Delivers (2) baseline facts write the ruff code of the single bugbear site bare, which matches the `B<n>` card form; fix: write it as the source does with the colon, `noqa:B018`, which the card-word pattern skips (its look-behind excludes `:`), or name it «one bugbear code 1». Same fix for the copy in the main draft if any (none there: Grep 0, control: E402 found in the cards file).

**R3 (fix before apply of G33-G41, not blocking: CI backstops)** -- G33 says "the forge hook runs the host build of the placed source"; nothing makes it so. G35 fails closed only on an absent or failing executable; a present but stale one runs. Trace: hooksPath is canonical to main's `forge/hooks/git` (`session_start.py` `git_hooks_text`), so the hook's `parents[2]` is main and its build is main's ignored `factory/bin/`. Input: the Lead places a `secret_rows` `.go.next` tightening a refusal or fixing `hits`; no one reruns `host`. Output: pre-commit and pre-push judge with the old parser (a local miss where the old Python import always read current source); only CI's `secrets` row (`host &&`) catches it. Fix: G33 «placed by the Lead, who runs `python -B forge/tools/factory_build.py host` in the main checkout in the same step», and a G39 edge «a present but stale host build -> the local scan runs the old parser; the CI `secrets` row rebuilds first and judges».

**R4 (fix before C4-10 build, not blocking; G34)** -- the stand-in "script" sits at `factory/bin/<goos>-<goarch>/factory`, and G35 resolves `.exe` on Windows; on the Lead's Windows host (narrow tests run locally) a script named `factory.exe` does not execute, so the fixture rows red there for the wrong reason (CI is ubuntu-only: `ci.yml` runs-on). Fix: name the Windows form -- e.g. the test replaces the one resolving helper in-process (the hooks tests load `secret_scan` as a module), no env override, no second road.

**R5 (fix at apply, not blocking; C1-8 amends, C4-1 sentence)** -- the anchor «with env `FACTORY_STORY/STAGE/GROUP/AGENT/ATTEMPT`» is followed in part 3b by «(`FACTORY_ATTEMPT`: the launch's attempt id, ... frame 2f)»; inserting after the anchor puts the PATH clause between the env list and its gloss. Anchor after «frame 2f)» instead (check it 1x).

**R6 (fix at apply, not blocking; G32 size, cards section 6)** -- "about 190 bytes, rules_coordinator about 60,090": measured +246 bytes and 60148 of 60416 (268 left). Replace both figures with the measured ones.

**R7 (fix at apply, not blocking; C1-8 (6), owns)** -- "the universality row's `protects`": `mechanisms.json` holds two, `ci:universality` and `forge/tools/universality.py`; the second names "factory/tools and factory/hooks". Name that id.

**R8 (fix before C1-8 build, not blocking; C1-8 (3) `check`)** -- the release ref names become a second literal beside `pre-push` `release_refusal` (`refs/tags/v.*|refs/heads/release`); the draft calls it "one carrier, two readers", but a later edit of one copy forks the release notion. Fix: one constant both read (e.g. `factory_build.py` reads the names from where `pre-push` keeps them, or both from one data row).

**R9 (fix before C1-8 build, not blocking; C1-8 (2), K10)** -- the source hash covers `factory/go.mod` and `factory/**/*.go` only; a `flags` edit in `forge/factory-build.json` leaves `host` printing `fresh` over a build made with the old flags. Fix: the hash also covers `forge/factory-build.json` bytes; K10 gains {a flags edit -> `built`}.

## Seam and class notes

- Contradiction (9) verified: `ci.py` docstring "a token with no value is exit 3 (not judged here, red on Actions)"; the loop prints not-judged for 3 only off Actions.
- `forge/board/check_coverage.py` is red at base on `Unlinked decision records: {'D-43'}` (same at 832d05e and after apply): outside this diff; it masks later asserts, not the coverage assert G30 needs (that one runs earlier and passes).
- G36's `host &&` runs through `ci.py`'s `shell=True`; no other row uses `&&` today (Grep 0), so the draft's "as other rows' commands" means the shell, not a precedent.
- Go is present in this container (`go version go1.24.7 linux/amd64`); the Lead's Windows machine: environment check is outside this role's tools.

## Spot-checks

- r1 passages unchanged except G4, G16: script over both revisions (27 r1 ids; changed `['G4','G16']`; new G28-G32).
- `pre-push` reads `refs/tags/v.*|refs/heads/release` in `release_refusal` (Read by grep, the function body).
- Both draft files under 40,000 bytes: 38343 and 32608 (`wc -c`).
- N8 roots at HEAD: NAME_ROOTS `("factory/tools", "factory/hooks")`, CODE four roots, MECH/PRODUCT/TESTS `.py` only -- matching the cards' changes.

## Trail

- Read: verdict whole; both drafts whole at HEAD; the fix diff (stat and parts); part 3b C4-1/C4-5 anchors in context; COORDINATOR Measuring runs and DoD lines; `ci.py` exit-3 lines; `size_ratchet.py` MECH/PRODUCT/TESTS; `universality.py` NAME_ROOTS; `rule_cuts.py` CODE; `ratchets.py` ROOTS; `refs.py` Forms and `key_findings`; `check_coverage.py` coverage block; `session_start.py` `git_hooks_text`; `mechanisms.json` universality rows; `ci.yml` runs-on; `pre-push` release lines; `.gitignore` not needed (C1-8 owns one line).
- Commands: `scratchpad/t-9734-1/olds.py` (47 x count=1, anchors 1, 1); seam script over all other `forge/specs/**/*.md` (hits only the applied secret-parser draft); clone at 832d05e, `apply.py` all 41 applied, commit with the 7 lines; `rule_cuts.py --root . --base 832d05e` exit 0; `size_ratchet.py --root . --base 832d05e` exit 0 (rules_coordinator 60148, base 60275); byte deltas G25 -373, G32 +246, G31 +34, G22 -2, G21 0; `check_coverage.py` base and applied (same D-43 assert); `refs.py check` at HEAD: red, 2 findings (R2).
