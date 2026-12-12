# Plan-gate review: hardcode guard spec (t-10224PKP, reviewed 7f29aa72)

Reviewed: `forge/specs/20261212-hardcode-guard-spec.md` against the plan v1 (W-540PKP), W-539PKP, the Lead's rulings F1-F8 (all (a)), `universality.py`, `ratchets.py`, the list file, `mechanisms.json`, `ci-jobs.json`, RULES, critic.md, TESTING. Decisions stay the Lead's; every fix below is proposed.

## Verdict lines

- spec: fit_with_fixes -- 0 blocking, 7 non-blocking fixes (findings 1-7)
- serves the approved plan: fit -- one scanner grows (N1), hit = red CI naming file and value (K1 detail), nightly only over 60 s (K10 -> N2), craft pages out of roots (section 8); W-539PKP "real projects show what is missed" carried as the list-row road (section 1 checks table, E5 detector text)
- kind lists carry carriers or an estimate label: fit -- every token is `inv` with a quoted row or `seed` labelled `estimate, not verified`; three inventory quotes re-found (Spot-checks)
- default_of marker and allow door decidable by code: fit_with_fixes -- shape decidable; one sentence pair contradicts (finding 1), case-folding unsaid (finding 6)
- factory own wiring not flagged: fit -- own layout and ids unlisted; collisions (C3-1 rungs, the question form `critical`) take an `own wiring` allow row read by the critic (E6), never a marker
- planted test (each kind caught, clean tree green): fit_with_fixes -- findings 2, 3
- pinned OLDs hit once: fit_with_fixes -- all re-counted; E8 scoped by row and field words but the count is unsaid (finding 4)
- a builder implements N1 without a question: fit_with_fixes -- findings 1 and 6 are the two questions a builder would ask; both have a safe reading in section 1 (AR-28) and `key_of`
- TESTING volume and time: fit_with_fixes -- K1 duplicates K7 and eats rule 5's budget (finding 2)
- tests (Q5): fit_with_fixes -- duplicate rows K1/K7 (2); negative control inside K7 (3); three adversarial inputs of section 1 carried by no row (2); expected-from sources legal (plan, W-539PKP, W-540PKP, spec)
- one road (Q12): fit -- the guard forces a project form through a door (data row read by key, project entry, person's word); the exits it leaves (allow rows, unscanned `factory/craft`, `factory/templates`, names out of data) exclude files from a forge scan, not a project or language from a shared mechanism
- factory node (project differs / free agent): fit -- both answered in section 1 and N1/N2, `n/a -- package-internal` with its road for a project form
- VARIETY: fit -- `variety: none` with its reason; on an unknown value the tool never defaults silently: unknown kind exit 2, malformed marker red, unreadable file red
- architecture (AR-n): fit_with_fixes -- AR-1, AR-20, AR-27, AR-28, AR-29, P27, P31 named with checks; the `default_of` producer is added with its second reader left as a hand-on line (finding 5)
- DUPLICATION AND CONSISTENCY: none found: Grep `(?i)default_of` over `*.py, *.yaml, *.json, *.go` outside logs -> 0 hits (positive control, same shape over `forge/specs/*.md`: 14); the spec reuses `pattern`, `names_removed`, `ratchets.finding`, `Scan.green`, `files_of`, `parse_all`; no second scanner, list or printer
- CODE QUALITY: n/a at plan gate -- 45 lines estimated; note: the marker parse plus the per-file pairing inside `file_scan` would pass 3 nesting levels inline; a `marker(line)` helper keeps it under
- readers: fit -- every changed file answered; blind spots answered; stale base measured here: reviewed files unchanged `7f29aa72..HEAD` (0fad280c, `git diff --stat` empty); `origin/main` has no ref in this clone (`git rev-parse origin/main`: fatal), so `base is origin/main: not measurable here`
- forks vs evidence: fit -- F1-F8 (a) break no frame invariant, principle, RULES line or W-539PKP/W-540PKP; F5 matches the plan's own scope line (code and data code reads)
- exclusions that stay: named in Seam and class notes
- class completeness: mechanisms.json neighbours of the three edited rows walked (cost, skip, detector) -> finding 6; RULES neighbours of E4 walked (line "Every form of the factory is a default" has no tool note; adding one is role text, not proposed); C3-2 reader of the new field -> finding 5
- probe: none -- plan gate, no built behaviour and no tree to mutate

## Findings

1. Malformed marker on a line with no hit: green or red (spec section 2, S9). Section 2 says "A `default_of` field on a `factory/data` line with any other value is red" and then "a marker on a line with no hit is silent"; section 1 says "a malformed marker is red, never green". Input `{"id": "x", "default_of": "levels"}` in `factory/data`, no listed token on the line: red by the first sentence, silent by the second. Surface: the marker shape check; neighbours walked: a non-string value (`null`, a number) and two `default_of` fields on one line fall under the same sentence. Fix (non-blocking, spec section 2 and S9): "the shape check runs on every `factory/data` line holding the field, hit or not; `silent` means a well-formed marker with no hit prints no `default:` line"; K3 gains the no-hit malformed row. The safe reading (red) is the one a builder must take now.

2. K1 duplicates K7, and section 1's adversarial inputs have no rows (N1 keys, test line). K1 is "each form kind caught in each of its roots" (12 rows); K7 plants one file per form kind per root (N = 12) and asserts the `new:` lines name exactly the planted files with their tokens: same behaviour, same 12 cells, so K1 adds rows and no killing power, against TESTING rule 3 and the rule 5 budget (about 45 code lines). Meanwhile `TestResultsDir` (camel step), `LEFT TO YOU` (case) and `e2e_ui` (longest token, one site) are listed as "rows of N1's test" yet no key carries them. Fix (non-blocking, N1 keys and test line): K1 becomes those three rows on the forms helper; K7 keeps the per-kind-per-root proof and the `(<kind>)` detail.

3. K7's clean run is a negative control inside the test (N1 K7). The planted run already asserts the `new:` set equals the planted set; any finding from the copied real tree would be an extra line, so the first run (clean copy, exit 0) proves nothing the second does not, and it doubles the CI `universality` row (K8). Fix (non-blocking): one run; the exact-set assertion is the "clean tree green" half the Lead's edge asks for.

4. E8's scope is in the header, not stated as a count (section 4 E8). The OLD stands in the `skip` field of 9 rows (`ci:carry`, `ci:rates`, `ci:rule-cuts`, `ci:secrets`, `ci:size`, `ci:tests`, `ci:universality`, `ci:words`, `ci:worklist`) and once inside `ci:universality`; the header's words "row `ci:universality`" and "`skip`" scope it, but a builder doing a whole-file replace corrupts 8 rows. Fix (non-blocking, E8): "(the OLD stands in 9 rows' `skip`; replace inside row `ci:universality` only)". E5's two detector phrases hit 3 each, exactly the three rows E5 names: correctly scoped.

5. The `default_of` field's second reader is a hand-on line (section 5 readers, N1 edges). The readers entry ends "a line for C3-2's builder, carried by this readers entry", resting on `estimate, not verified` that Go's `encoding/json` ignores unknown fields; C3-2's `rows.py` load and W1 walk ("each miss class") are unbuilt and nothing in C3-2's text tells them the field exists. Scenario: the first default row written with the marker meets a W1 that refuses unknown fields -> the factory's W1 CI row red, or a launch refused, on a field the forge told writers to add. A line for someone to pass on is itself a finding (critic rules). Fix (non-blocking for N1: no marker exists in the tree and N1 writes none): an E9 the Lead applies at acceptance like E1/E2 -- C3-2's loader and W1 read `default_of` on any `factory/data` row as an optional known field, never refused (hardcode guard N1) -- or a proposed node with its id and the Lead as owner.

6. Neighbours in the same artifact (class completeness, E5, E8, N2 owns). (a) N2 makes the `skip` of row `forge/tools/universality.py` ("runs on every push and pull request under the required `all-green`") and of row `forge/universality-names.json` ("on every push") false, and N2 owns only `ci:universality`. (b) N1 leaves the `cost` of `forge/tools/universality.py` ("76 nonblank lines of code", measured 76 today) and `forge/universality-names.json` ("21 lines of data", measured 21) stale after about +45 lines and four lists. Fix (non-blocking): E5 re-measures both costs by command in the build commit (precedent: rulings, r1 t-10193PKP craft-pages `cost`); E8 widens to the two `skip` fields and N2's owns to those rows.

7. Case-folding unsaid (N1 (1)). `check_names` refuses "a token listed under two kinds" and the paired rule counts "two distinct tokens"; match and `key_of` are case-insensitive. Input `{"result_place": ["TestResults"], "level": ["testresults"]}`: an exact compare passes `check_names`, then one hit maps to two kinds. Fix (non-blocking): "compared stripped and lowercased" for both rules.

Severity note (Q11): E4 (+168 chars in RULES, replacing a tool note) and E6 (+99 bytes in critic.md) add text roles read; low, no fix: E6 is the one carrier of the critic's judgment of a marker (P27), E4 the existing tool-note convention. `rules_worker` after E6: 45325 + 99 = 45424 of 45568 (`cat CLAUDE.md .claude/agents/*.md | wc -c`).

## Seam and class notes

- Exclusions that stay, row by row: allow `factory/data/craft-pages.yaml::smoke`, `::unit`, `::where%20tests%20go` (mechanism: the list's allow door; carrier W-540PKP or a decision the Lead names; raise lines in the DoD); unscanned roots `factory/craft/`, `factory/templates/` (plan "Чего план сознательно не делает", carrier W-540PKP); names out of `factory/data` (F3, the Lead's ruling); `api`, `manual` out (F8, ruling); paired-rule misses (F2, ruling, W-539PKP accepts the miss); the honored marker (a door without a raise: its trail is the `default:` line, judged by the critic per E6).
- Seam with siblings writing `factory/data` (free-path-blocks, knowledge-area, launch-text-form): handled by the N1 builder's run after a rebase; the later commit takes a reword or an allow row.
- Seam with C1-8: NAME_ROOTS growth flows into form roots; E2 also corrects C1-8's `--update` sentence (confirmed: `ratchets.door` says `--update does not touch basis`).

## Spot-checks

- Pinned OLDs, `str.count` in the named files: E1 1, E2 1, E4 1, E5 protects (three rows) 1 each, E5 `cost` 1, E5 detector phrases 3 and 3 (the three rows), E6 1, E7 1, E8 9 (one per ci row's `skip`, once in `ci:universality`).
- Current-tree hits re-run with the tool's own `uni.pattern` over `factory/data` with section 2's lists: craft-pages.yaml level 34 `smoke`, 46 and 388 `unit`; doc_heading 280 `where tests go`; nothing else (positive control: the same run found these). `api`/`manual`: assignments.yaml `manual` only, secret-patterns.yaml `api` only, craft-pages.yaml both: as the spec says.
- Tool read against N1: `Scan.green` printed by `conclude` with no verdict; `names_removed` iterates every kind of `names`; `check_basis` refuses a non-python drift (K6); `raised` keys `basis` on any change; `judge_list` dead-scanner rule holds with 3 allow rows and their sites; `files_of` is a glob (the K7 temp root needs no git); red findings in `Scan.red` cannot be allowed (malformed marker stays red).
- Premises: `ci.py parse_rows` refuses any key but `FIELDS` and `local`; `ci.yml` `on:` push and pull_request only: reproduced.
- Inventory carriers found: "blocker -- data or money lost" (t-9214 A35), "Left to you" / "Replays to keep as regression" (t-9213 A25), "No field names a project report file" (t-9212 C4-4).
- Frame line 23: factory code is Go; C3-2 still names `rows.py`: the spec's "Go loader (C3-2 `rows.py`)" reflects that state.

## Trail

- Read: the spec whole; the plan whole; rulings 360-376; `universality.py` whole; `ratchets.py` 40-279, 336-550; the list file, `ci-jobs.json`, TESTING whole; `test_budgets.py` 1-80, 150-299; RULES 80-88; owner-words W-539PKP, W-540PKP (kind `word`, scope `forge`); COORDINATOR Cost of a mechanism; part3 C3-2 lines by Grep; frame AR-1.
- Commands: `python3` str.count over the pinned files (output above); `python3` mechanisms rows dump (E8 rows list); `sim.py` in `scratchpad/t-10224PKP-1` (pattern over `factory/data`); `grep -cv '^\s*$' universality.py` -> 76; `wc -l universality-names.json` -> 21; `cat CLAUDE.md .claude/agents/*.md | wc -c` -> 45325; `git diff --stat 7f29aa72 HEAD -- <reviewed files>` -> empty; `git rev-parse origin/main` -> fatal.
