# History taken out of 20261126-forge2-light-factory-spec-part6.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revision r1

- Fix round by verdicts t-1949 (A26), t-1965 section F30 (the link F3+F9) and t-1966 section B15, under the plan records of 26.11 about 01:23, 01:38, 01:45 and 01:58 (the decisions win over the critics' fixes). One line per finding, with its place, stands in the closing section `## Fix round 2026-11-26`; cards A26 and B15 are rewritten whole in place; sections 1, 3 (F113 text), 4, 5, 6 and 7 carry the deltas. The plan's split of this file into 6a/6b is not done (the dispatch: never split).


## 7. Trail

- Read whole: spec part 5; the digest; the scratchpad `ledger_check.py`; `forge/ci-jobs.json`; `forge/tools/ci.py`; `forge/tools/dispatch.py`; the plan's records 26.11 00:03, 00:06, 00:08, 00:19, 00:26; `P/references/explore-charter.md`, `walk-charter.md`, `perturbations.json`, `place-answers.json`, `investigation-budget.json`, `charter-form.md`; `P/agents/qa-failure-analyst.md`, `qa-runner.md`, `qa-test-strategist.md`.
- Read in part: part 2 (C1-1..C1-7); 2b (C2-1..C2-5); 3 (C3-1..C3-6); 4 (A1-A5); 4-2 (A8, A21); 4-3 (A36 r1, F70-F72); 4b-2 (B7); 4b-3 (B11); 4b-4 (B13); the frame's gate rows X1-X6, G2, G4.2, G5, D1-D3 and its axis walk; recon `references` rows A18-A31; `role-slices` lines A8-A27; the ideas-lessons carriers digest (headings, trail); `thinking-roles.md` head; `plans/piles/exploratory/README.md` lines 1-60. Not read: `batch-2-charters-and-exploration.md`, the other agents and package files (the sibling's ledger covers agents/).
- Measured by me: `ci.py check` prints FAIL when a `not_built` row is new against the base ("a new job enters built"), so the carry row lands `built`; `dispatch.py`'s docstring "A called tool: it gates nothing" and its `NAMES` tuple; C1-5's foreign-write hook sees Write/Edit/Bash only (no agent-launch hook in forge 2's cards); the analyst's § Where bugs hide holds 14 bullets (the digest lists 10), the runner's 8; recon `references` maps refs:A20 to `exploration` and refs:A21 to `manual-pass`, `role-slices` A15 (FLAKY) and A16 (control run) feed `red-analysis` (C2-1 map), so part of the look craft already has homes with no text; Glob `forge/specs/recon/**` in forge 2: no `carry/` folder yet (positive control: the same Glob found `ideas-lessons/thinking-roles.md`).
- `facts:` used (the Lead's): part 5 holds A24 r2, A25, B14; last cards A25, B14; last fork F109; spec files naming `exploration.md`; no spec file holds the old craft words; the four axes; place-answers keys; the CI job ids; `dispatch.py` NAMES; carrier sizes; the pilot's 143 rows; the handoff absent.
- Estimates: the seed table's cards per carrier and the counts of notes and experiments; the split threshold; the readers above; this file's size (the Lead measures: `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261126-forge2-light-factory-spec-part6.md`, written to stay under 40000 bytes).
- DoD: `grep -c -E '^### (A26|B15) ' docs/tasks/specs/20261126-forge2-light-factory-spec-part6.md` -> 2 expected; r1: `grep -c -E '^- t-19(49|65|66) F[0-9a-z+]+: ' docs/tasks/specs/20261126-forge2-light-factory-spec-part6.md` -> 24 expected (12 + 11 + the link).
- Noticed, not in scope: sibling t-1952 writes `carry/package-agents.md` in the pilot's 8-cell form now; B15's builder migrates it; the digest's analyst count (10) under-reports the file (14).
- r1 (t-1968) read: plan records 26.11 01:23, 01:38, 01:45, 01:58 (from their heading lines only); verdicts t-1949 (findings and fidelity sample, lines 1-66), t-1965 section F30 and its verdict lines, t-1966 section B15; `forge-hooks-themes.md` (head, H1-H3, every `- verdict:` line), `package-agents-themes.md` (head, T1-T4); `forge-hooks.1.md` (head, rows 1001-1014); part 4b-4 B13 (`refs.py cards`); part 3 C3-1 (`revise` = new row `supersedes`); `P/agents/qa-test-strategist.md` § Where bugs hide (15 bullets, measured by Read) and § Techniques.
- r1 measured: theme verdict words in use: carry, carried-differently, dropped, split, work-list (Grep `^- verdict: [a-z-]+` over `forge/specs/recon/carry/`); no row holds an `architect` decider (Grep `\| architect [0-9]`: 0; same-form control `\| spec [A-Z]`: 111, equal to the plan's 111 dropped rows); `forge-hooks.1.md`'s head holds no `glob:`, `blocks:` or freeze block (Read, lines 1-9; the other five heads per t-1966 F11, not opened by me). Not read: A24 r1 and r2 text (part 4-3, part 5; current keys A36 and A24): their words are quoted from verdict t-1949, `estimate` of their exact wording; A28 (d) text (part 8).
- r1 size: the file was 53492 bytes before (the Lead's fact) and grows; the dispatch forbids the split; measure with the command above.


## Fix round 2026-11-26

Decisions: plan records 26.11 about 01:23 (section 2) and about 01:58 (sections 1-3); where a decision differs from the critic's fix the decision is written and the line says so; otherwise the critic's smallest fix.

- t-1949 F1: fixed at A26 amends C3-2 (the `explore` launch's craft set: exploration, deep-look, the axes through `data`), amends A36 r1 (the "no exit" sentence rewritten: X4 at the launch's own exit only, never `reds` or `report`), Delivers STAGE 5 (the `--group explore` context line), K3, K6.
- t-1949 F2: fixed at A26 amends C2-4 HOMES (refs:A20 moves to `deep-look`, C2-1 map line; `exploration` keeps only the tried rule), Delivers `deep-look.md` list, K10, section 5.
- t-1949 F3: fixed at A26 amends C3-1 (`bug` only where the stage writes `bugs`: `reds`, and `product`/`tests` once A28 (d) with F140 (a) lands; never the explore launch; refusal with door), amends C3-3 (door per debtor), ANSWERS, K5 -- as DECIDED 01:23, which differs from the critic (not "`reds` only": the stage that saw the breach writes the draft; a suspicion it cannot settle is handed).
- t-1949 F4: fixed at A26 amends A36 r1 (the goal row carries no outcome, X4 reads none, never meets the filter), EXIT (4), K4, K13.
- t-1949 F5: fixed at A26 amends A24 r2 by pointer ("its empty outcome written at the exiting stage"), EXIT (4), K4, test row X1 filter {`product` `nothing_beyond` only}.
- t-1949 F9: fixed at A26 Delivers STAGE 5 (handed places and every manual-check observation, a green one too, are places), ANSWERS (`handed`), EXIT (3), carry lines L1, L13 -- as DECIDED 01:23 (F3 + F9 + F140: the hand word to `reds`, its home A28 (d)), not the critic's alternative drop.
- t-1949 F10: fixed at A26 Delivers STAGE 5 (NO RED AT ALL: run suspicions, handed places, seams of the changed feature), EXIT (NO RED AT ALL), K14, test row zero reds.
- t-1949 F11: fixed at A26 amends A24 r2 by pointer (K3 with `--tried`, the `nothing_beyond` edge, the cut close line + "revise it to `not_done`, reason `stopped at a cap`"), edges (cut, invariant reworded "by itself"), K16.
- t-1949 F12: fixed at A26 amends NEW `perturbations.yaml` (`subject` carried; step values as words in the kind's `why`), carry line L32, K6.
- t-1949 F13: fixed at A26 carry line L14 (v `X`: dropped, `decider: architect 2026-11-26`, `note: opposite:`, owner's dropped list), Delivers STAGE 2 (reading code legal, expectation never from it), edges -- as DECIDED 01:23.
- t-1949 F14: fixed at A26 amends C3-2 ORDER (the set naming `deep-look` lands with or after C2-4's page) and PAGE WORLDS.
- t-1949 F15: fixed at A26 amends C3-1 (`seen` other than `present` with `matched` refused, text given), section 1 checks table, K15, test row `seen`.
- t-1949 fidelity sample (L4, L5, L12, L35, L41, L42; decided 01:23 "returned"): fixed at carry lines L4 (§ Techniques cited whole), L5, L12, L35, L41 (15 bullets, plan/look split named), L42 (the box), and Delivers STAGE 5 / `deep-look.md`.
- t-1965 F3+F9: fixed at A26 amends C3-3 (X4 at `reds` reads live `handed` rows of any stage; answering one is not its beyond row), EXIT (3)-(5) (point (4): unanswered after refusal max or a cut -> `left open: handed, not answered`, no gate debt), HANDED PLACES (no handed row, handing stage relaunched, row superseded, answer to a non-live row), amends C3-5, K11, K12; points (2), (3), (5) named to A28 (d) of part 8 (deps, section 5); the answer form is fork F160 (rec (a)).
- t-1966 F9: fixed at B15 amends C1-6 (` --final` at the last phase), TOOL `late [--since]`, CHECK KEYS (2) (`K<n>` against the card's keys line) and (8), OWNER VIEW AND PHASE CLOSE (pasted at each phase close, one `L-<n>` per group), edges FINAL and LATE, K13, K15, K16 -- both keys as decided; "already accepted" read as fork F161 (rec (a)).
- t-1966 F10: fixed at B15 THEMES (verdict by theme, decider `architect <date> T<n>|H<n>` on any verdict, unwritten home -> `not-found` with `theme <id> -> <card>`, no new cell, split laid out by a BUILDER with neither-part rows back to the Architect and dropped rows spot-checked; edges: no verdict, no theme, two themes, split with one part, verdict changed after migration with the 26.11 measurement), WHO WRITES DECIDER FORMS, CHECK KEYS (2), K17 -- as DECIDED 01:58, which differs from the critic (the Architect does not lay out split themes).
- t-1966 F11: fixed at B15 SEED TABLE (row forge-hooks FH, 42 files, 6 parts; FT minus the 37 FH files), HEAD (`glob: !` exclusion), amends and MIGRATION (the six ledgers named, heads completed by `freeze`), CHECK KEYS (3) (a path in two carriers is red), K18.
- t-1966 F12: fixed at B15 HEAD (prefix unique per carrier, shared by its parts), ROW FORM (ids unique across parts), CHECK KEYS (1) and (5) (an id moved between parts is not gone), K18.
- t-1966 F13: fixed at B15 FIDELITY (`none` is the writer's informed pass, performer or Architect, listed under `proof waived` with its decider), TOOL `dropped`, K13 -- the critic's second option, the smaller.
- t-1966 F14: fixed at B15 WHO WRITES (a: the Lead opens every cited spec line at ledger acceptance), FIDELITY (b: rows naming a `- status: deferred|withdrawn` card listed apart, A25 named, the pre-status-line world a named residual; c: `advice` resolves against C2-1's `craft-pages.yaml`, both worlds), K13, K20.
- t-1966 F15: fixed at B15 WHO WRITES and MIGRATION (an opposite is `not-found`, `note: opposite: <spec key>`, the Architect decides), CHECK KEYS (2), K23.
- t-1966 F16: fixed at B15 ROW FORM (`same as <id>`: id exists in the carrier, verdicts equal, one hop), CHECK KEYS (2), edges (AT one hop, BEYOND a chain), K19.
- t-1966 F17: fixed at B15 RELATIONS (FR rows copy C1-1's carry map with `decider: spec C1-1`, PR/PA rows C2-1's claim map with `decider: spec C2-1`; the maps stay indexes, never a second verdict).
- t-1966 F18: fixed at B15 SPLIT and HEAD (a: a one-file part with `cap: lifted -- one file <path>`, no ledger cap, row caps hold), ROW FORM and edges WORLDS (b: `topic` `-` = `topic not set`, counted, never red, filled by the migration builder after B11), WHO WRITES (c: the duplicate/mistaken door), K21, K22.
- t-1966 F19: fixed at B15 CHECK KEYS (head sentence: the row proves a decision exists, never fidelity; the second layer is the card critic's per-row answer).
- recount: the only line of this file saying F9's budget was reached (section 1) now reads 39 in the frame, 44 with part 4's five, one under 45; F113 (b)'s "goes to 46" corrected to "the last free row, 45".

## Forks and small choices, moved after their choices were stated in the cards (pass 3, L-203HOU)

## 3. Forks

None is decided by the designer; each card is written for the recommended option.

**F110** (A26, where the deep craft lives): (a) a new page `deep-look.md` in the craft sets of `reds` (so its explore launch) -- `exploration.md` stays shallow and reaches stage 2; (b) one page with two sections, handed whole everywhere: stage 2 is told the deep techniques (against "the first look stays shallow"); (c) the deep craft inside `red-analysis.md` -- the analyst gets it, a planned exploratory check at `tests` cannot. Rec (a).

**F111** (A26, stage 4): (a) `tests` gets `deep-look` too: a check of level `exploratory` is a planned deep look (the old S6 cells and the strategist's "exploratory charters" land there); (b) not: the exploratory level has no craft. Rec (a).

**F112** (A26, first-look words): (a) an optional field `seen` (`present|missing|unreachable|access|nature`) on findings, home `record-schema.yaml`, never asked at exit; the plan reads it; (b) no field: free words in `reason`, the words as examples on the page. Rec (a): a closed word lets `plan` tell "absent" from "could not reach" at the cost of one enum.

**F113** (A26, places): (a) a place is a `findings` row `outcome: open`, answered by `revise` to matched / asked / not_done / bug (`bug` new, with its id); X4 widened ("no stale row and no open place", predicate `no_unresolved`), no new row; the explore launch's own exit asks it too; (b) a new row G5.5 "each place opened is answered": one predicate per row, taking the last free row of F9's budget (39 + 5 = 44 -> 45 at r1, plan record 26.11 01:58; after X7, G1.5 and OB.1 (counted 09.12.2026): 42 + 5 = 47, so a G5.5 would be the 48th row, inside `forge/budgets.json` `gate_rules` 50 since W-409JGZ, raised from 45); (c) no gate: open places printed "not settled" in the report (the old `close_unsettled`), the owner's "an answer for every place" only told. Rec (a).

**F114** (A26, a `reds` stage that opens no place and names no goal): (a) the `reds` exit asks a `kind: beyond` row or `nothing_beyond` with tried (the `product` filter): A36 r1's line `not done at stage 5: no goal named` becomes a debt; cost: one record per story; (b) as A24 r2: nothing owed, the report line only. Rec (a): the owner's two places both leave a record.

**F115** (A26, the exploratory pile's unbuilt frame -- L39, L40, L51, L52, L54, L56, L62, L63): (a) one B11 work-list record per item (the feature-on-request skill, the feature map, the coverage matrix, the product map at onboarding, E6-E7), each ledger row `carried` with `where: L-<n>` (F120); dropped on purpose: the ten-axis proposal (its file is not in the tree) and E4-E5's two new roles (no new role; the looks are performer work); (b) all dropped (route `story` only; stage 1 and the plan cover a story's search and coverage). Rec (a).

**F116** (A26, the owner's word of 31.10.2026 «как минимум эти 3 бага»): (a) `deep-look`'s `## Seeded tasks` names a C2-6 set holding the MyBooks cart bugs Б-1 (cannot enter «12»), Б-2 (`GET /api/books/{id}` 500 takes the cart page down), Б-4 (`POST /api/cart/merge` 500); its seeded run is the page key (C2-2 K4); (b) not carried: the skill it was set for is not built. Rec (a).

**F117** (B15, what refuses a builder dispatch): (a) `dispatch.py new|check` through `carry.py rows`; errs GREEN on a hand-typed dispatch (no `carry:` line: acceptance sees it); (b) a PreToolUse hook on the agent-launch tool reading the dispatch text: a machine layer, one more enforcement file. Rec (a): no new enforcement hook; promotion after a caught case. W-210 amends C1-5 (owns and K3): the Lead registers `forge/hooks/dispatch_line.py` for Claude Code PostToolUse on Agent or Task. The hook records the returned handle through `journal.py` after the launch, with no permission check on the launch. The Lead uses the same writer if the host has no active launch hook or the automatic write is missing. `forge/tests/test_dispatch_line.py` exercises the hook; the first live launch after placement must leave one dispatch row.

W-210 integration with future B14 and B18: the task id, ownership and DoD must be available for preflight before launch. A successful launch writes exactly one dispatch event with its returned handle. A failed launch writes no dispatch; what the preflight keeps held for it is decided by D-4 (forge/specs/reviews/20261130-architect-queue.md, wl-23): the prepared owns stay held until a relaunch or a tooling reject. The B14/B18 integration must demonstrate both cases before acceptance.

**F118** (B15, carriers that block before their inventory): (a) package and forge carriers block their cards by `blocks:`; the 34 piles, notes and experiments block nothing until their rows exist (the plan's order: piles last); risk: a card built before its pile is read takes a later amendment; (b) every carrier blocks: nothing is dispatched until the 1195 findings are read (about 40 runs, `estimate` from the pilot). Rec (a).

**F119** (B15, the ideas-and-lessons tables): (a) one form: they become the piles' ledgers (`findings-<pile>.md`), the pilot's 143 rows gain the verdict columns, `n` -> `<prefix>-n`; (b) two forms: a ledger row per finding file pointing at its idea rows, verdicts in the ideas tables -- a second checker or none. Rec (a).

**F120** (B15, `where: L-<n>`): (a) a row carried beyond phases 1-4 names its B11 record; the B11 import of themes goes through it; (b) cards only: such a row stays `not-found`, `where: none`, until its card exists. Rec (a).

**F121** (B15, a drop already in the spec, e.g. C2-1's not-carried lines): (a) the performer copies it as `dropped`, `decider: spec <key>`, the key resolved by code; (b) strict: always `not-found`, the Architect rewrites each. Rec (a): the decision was the Architect's when the spec was accepted; the key is its trace.

**F122** (B15, group no-mechanism lines): (a) for pure data and fixture files only; tests and changelog entries get rows per file (they hold lessons); (b) also tests and changelog (cheaper; lessons there may be lost). Rec (a).

**F160** (A26 r1, how `reds` answers a place handed to it): (a) a new `findings` row written at `reds`, `kind: beyond`, `about: <handed id>`, with its answer; the handed row stays the hander's, untouched; X4 matches by `about`; the filter excludes it; (b) `record.py revise <handed id>` by `reds`: a new row superseding the handed one (C3-1 `revise`), one row fewer, but one stage rewrites another stage's row and the hander's X4 history moves to `reds`. Rec (a): each stage writes only its own rows, and the report shows the hand and its answer side by side. The card is written for (a).

**F161** (B15 r1, what `late` reads as "the card is already accepted", t-1966 F9 as decided): (a) built = B13's `refs.py cards` no longer lists it `not built` (a code file names it); a card with no code-kind owns (pages, data) is printed `state not judged`, the Lead judges it at the phase close; (b) a new status line `- status: accepted <date>` written under each card heading by the Lead at acceptance, read by `carry.py` -- exact for every card, one more duty per acceptance and a line a missed acceptance leaves silent. Rec (a): no new duty; the unjudged cards are printed, never read as unbuilt.

## 4. Small choices closed

- A26: the look craft is split by depth across two pages, never repeated; general rules (record at once, oracle, nothing-found) live on `exploration.md`, which `reds` and `tests` also receive (telling them the shallow rules costs nothing; the constraint is only that stage 2 never gets the deep page).
- A26: `perturbations.yaml` is a data file handed with the page through a `data` column, not copied into it (one home); its rows carry no surface column: the performer judges fit (axis 2).
- A26: project axes are knowledge entries, not a key (decision 9: no tool reads them, `context.py` prints them) and not a project file: one writer (`knowledge.py`), a source on every entry, a project's own list linked.
- A26: the place answers reuse A4's outcome words plus `bug`; no second vocabulary.
- B15: ledgers stay in `forge/specs/recon/carry/` (the pilot's path); ids never renumbered; `topic` is B11's list; the CI row is born `built` (C1-6's ratchet); `carry.py` is its own small tool because no existing tool owns this input (it imports the resolvers it needs).
- B15: "carrier" here means an old source folder; B7's `carriers.json` keeps its meaning (named, not renamed).
- B15 limits 240/300/200/1200 chars and 300 rows / 150000 bytes: the pilot's `what` bounds kept; the rest sized for one performer's reading.
- r1, A26: the hand word is written `handed` here (plan record 01:23: "the Lead chooses the word at the fix"); its home is A28 (d) -- if the Lead or A28's round names another word, it replaces `handed` in this card word for word, with no other change.
- r1, A26: the old step values travel as words in the kind's `why`, not as a new `values` field (t-1949 F12 offered both; the smaller one); `matched` names what was seen in `reason`, no new evidence field (L12; the themes' frame: no new required field).
- r1, A26: the explore launch answers a suspected bug `asked` (t-1949 F3's fix; only `product` and `tests` hand, A28 (d) point (2); the launch writes no bug, plan record 01:23).
- r1, B15: `none -- <why>` proofs stay legal for the performer and are listed under `proof waived` (t-1966 F13's second option, the smaller: no red on the 82 such rows the critic counted); `late --since` takes the previous phase close as a git ref rather than reading acceptance dates from history.
- r1, B15: the theme-verdict check compares words by one table; a change that keeps the word but moves the home is named as a residual, not machined.
- r1: the Revision block points at the closing section instead of repeating its lines (the DoD counts lines of that form; a copy would double the count).
