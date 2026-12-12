# Spec: the test data craft page (t-10146PKP, designer draft r2)

## Revision r2

Review forge/specs/reviews/20261212-test-data-page-review.md (t-10155PKP); rulings forge/specs/20261212-page-specs-lead-rulings.md. Section 1 changed: full rewrite.
- 1 -> no page or action count anywhere (R5); DoD: `json.load`, ids unique -> 1, E.
- 2 -> N1 owns forge/mechanisms.json and re-measures the craft-pages `cost` by command -> 1, Readers.
- 3 -> x2, K3, the part2b count key and its note deleted (pointer r1 c4 reads "whatever its page and action count") -> 1, D, E.
- 4 -> pair b6 on test-case.md carried here (R6); edge rewritten -> 1, B, E.
- 5 -> Builders bullet as the review gives -> d1.
- 6 -> three reasons added -> d1.
- 7 -> criterion 5 as the review gives -> d2, E.
- 8 -> criteria, b1's NEW and the row's place keyed by `present` (R5 drops the `json` key: it needs a count) -> E.
- 9 -> results "where the work keeps its results (on a flow, the story record)" (R8); free-path edge -> d1, 1.
- 10 -> N2 folded into N1 (F2 (a) ruled); forks shown as ruled -> 1, Forks.
- 11 -> pairs b7-b9 (bug, test-code, check-selection) carried here (R6) -> B, E.
- 12 -> answered: test-doubles.md lands 5th with test-data present; its link is t-10149PKP's own page text, not a pair -> Forks.
- 13 -> Readers line as the review gives -> Readers.
- R1 -> lands 2nd (after the pointer's N1 and test-case), `read_when` form, own action row, cells on the then-current line, `cost` re-measured -> 1. R2 -> d3 adds `make-test-data`. R3, R6 -> b6-b9 here; the manual-pass mock pair is test-doubles', not here -> B. R4 -> a tester action -> d3. R5 -> no count or cost in E; x3 as insertions; N1 owns part3 and mechanisms.json -> 1, D, E. R7 -> n/a: no idempotency, oracle or refusal seam here. R8 -> no record assumed -> d1. R9 -> what the work adds to the project's repository waits for the person's approval -> d1, E.

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md (row 27; "now" list W-518PKP, word, scope factory). Recon: forge/specs/recon/20261211-t-10144PKP-test-data-practice.md. Form: forge/specs/20261211-test-design-page-spec.md; read-when: forge/specs/20261211-stage-task-pointer-spec.md (r1). Default data policy: ideal-test-factory qa-bootstrap-framework SKILL.md step 2 item 5, step 4 item 11. d1-d3 and B: English ASCII, LF; every OLD hit once before this draft (trail).

designer: this file (r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (craft-page spec, no card carry).

## 1. Scope, nodes, invariants, variety

Goal: test data has one home, `factory/craft/test-data.md`: making, naming, isolating and removing a check's data, what never enters a test, real, masked and generated data, the project's data policy first (the owner's contract the default). Stand's three data rules move there with their ids (F3 (a)); `stand` and `manual-pass` keep a pointer; links toward the page on test-case, bug, test-code and check-selection land with it (R6).

Nodes (R1: lands 2nd, after the pointer's N1 and test-case; one commit -- a rule leaves `stand` in the commit that lands it on the new page, RULES Continuity):
- N1 page, index, pointers, map, sets, cost. owns: /home/user/Forge2-for-QAFactory/factory/craft/test-data.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml, /home/user/Forge2-for-QAFactory/factory/craft/stand.md, /home/user/Forge2-for-QAFactory/factory/craft/manual-pass.md, and for one pair each /home/user/Forge2-for-QAFactory/factory/craft/{test-case,bug,test-code,check-selection}.md, /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages row's `cost` only), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (x1), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (x3). Text: d1-d3, B, x1, x3.
- N2 witness. owns: scratchpad/<task>-1/ only; runs /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged: `python3 -I <witness.py> <root> forge/specs/20261211-test-data-page-spec.md`.

DoD: each OLD, span line and remove line hits once (`grep -cF`) on the file as the earlier landings left it (R6), 0 after; each x3 cell holds `stand` once before; craft-pages.yaml loads with `json.load`, ids unique; witness PASS over E; no byte > 0x7F, no CR in a touched factory file; `cost` re-measured after the edit, its numbers replaced in place: nonblank lines `grep -cv '^ *$' factory/data/craft-pages.yaml`, bytes `wc -c` of it, pages `python3 -c "import json;print(len(json.load(open('factory/data/craft-pages.yaml'))['pages']))"` (How checked lines = 6 x pages); `wc -c` of the touched pages before and after in the report; `git diff --stat` shows only N1's owns.

test: (strongest first) witness over E (N2) | expected from: this spec E; plan rows 5 and 27; rulings R1-R9. A live role run is the plan's phase 3 walk and C4-7, outside this spec.

Invariants touched -> check:
- One home per rule (plan provision 2; BOOT) -> the three stand rules move whole (b1-b3); the overlaps on manual-pass, test-case, bug, test-code, check-selection become links (b4-b9); E `global_counts`.
- C2-1 statement map: every id one home (C2-1 K1, `pages_check.py` unbuilt) -> refs:A30, slices:A9, slices:A25 move from the stand row and map line to the test-data row and line (d2, x1); 65 ids unchanged.
- Every form a default; a project's practice followed; `project differs:` (RULES Universality) -> forms paragraph and "The project's data policy first"; E `read it fresh at each use`, `the defaults on this page are that policy`.
- A practice never widens rights (craft-pages `common.rule`); R9 -> a sweeper on a shared stand needs the practice or the person's word; anything added to the repository waits for her approval; E keys on both.
- No id or forge reference in a page or criterion (C2-1, W-496PKP) -> E `absent_re` on the page; criteria hold none.
- A path a role needs is given to it (RULES Contracts) -> `read_when` (d3) puts the page on five pointer lines; the four sets holding `stand` gain it (x3), so their critics read the moved criterion.
- Every field read has a producer; a pinned value moves with its producer (RULES Continuity; R5) -> `make-test-data` lands with the page naming it; no count pinned; `cost` re-measured (DoD).
- Text read at every stage added tersely (RULES Writing factory code) -> the page is read by action, never at start (W-515PKP); sizes reported.
- The free path (P32, R4, R8) -> the action is a tester action; results "where the work keeps its results"; no stage word required on the page.

Checks added (owner, class): E keys -- data (the witness), presence and xref. The row's five criteria -- judgment (each set's critic, accepted by the Lead; P27); criterion 2 (no secret, production id or real data) class safety (P13); they carry the stand data criterion further. Direction of error (rules and criterion change home): toward a finding answered in a round, the page sitting in stand's four sets (x3). No code reads a page. Adversarial: a seeded user the project declared shared -> no finding; cleanup by name prefix on a shared stand -> finding; a legacy record by a named loader, read back through the API, skips named -> no finding; a masked dump keeping customer numbers -> real data, finding; random names with the seed printed -> no finding; a product with no API made by its seed command, said -> no finding; a project pattern unique per run only -> no finding (criterion 5).

Variety walk (frame section 1): axis 1 (language), axis 3 (runner): variety: none -- no tool, runner or language is named; examples are a made-up app, said a start. Axis 7 (stand): held by key|role -- the account of the project's `stand` key moves verbatim; which stand and whether it may be broken stay on `stand`. Axis 11 (grouping): held by table|role -- `check_group` stays on `stand`, linked. Axes 2, 4-6, 8-10, 12, 13: variety: none -- no surface, readiness, source, destination, host, stop, language, request or onboarding value is read; a product with no API takes its seed or command road (d1).

project differs: the data policy, naming pattern, cleanup rule, allowed sources, builders, seeding, loaders, sweeper, masking -> the person's word, then the practice the performer finds (read fresh at each use), then the page's default, said where the work keeps its results (d1); a written policy in the project -> only by its practice or the person's word (F4); the page's sections, row and action -> n/a -- package-internal.
free agent: no -- a free agent makes data ad hoc: a found record, a fixed name, a broad delete, a hard-coded id, a masked dump taken as safe (recon practices 2, 4, 7, 8, 10); the page gives defaults and reasons. `estimate, not verified` until the plan's phase 3 walk.

Edges: a project with its own practice -> its form wins (forms paragraph, policy section); no tool a practice names -> tools are examples, none named on the page; no data policy -> the defaults, said; a product with no API -> its seed or command road, else the screens, said; nothing may delete -> run-unique names, the leftovers said; overlap with a page -> a link; test-case present at landing (R1) -> its real-data link moves to this page (b6); onboarding absent -> named nowhere; a free path with no stage -> `make-test-data` and the four action lines reach it, no stage, plan or story word required on the page.

Contradictions noticed in the brief (r0; K3, K4 closed by R1, R5 and F2 (a)):
- K1 "every rule already on an existing page is linked, not restated" vs new rules that extend three rules homed on `stand` -> F3 (a).
- K2 "the line form comes from t-10139PKP, do not invent it" vs no action for plan row 27 there -> d3 adds `make-test-data` in its form (R2).
- K5 the owner's skill writes the policy into the project's framework rules; this page's work has no right to write there (common rule) -> F4 (a).
- K6 the test-design spec's claim that `forge/tools/carry.py` reads craft-pages.yaml is not borne out (Readers).

## A. The page, its row and its read-when (N1)

### d1 factory/craft/test-data.md (whole file)

```
# Test data: make it for the check, keep it apart, remove it, keep real data out

## Outcome

Every check runs on data it made, or that the project declared shared, made the project's way, named so no other run or worker can touch it, and removed afterwards by what its own setup created. No production id, environment constant, credential or real person's data sits in a test, a case or an artifact. The data policy followed is said: the project's, or the defaults on this page.

## Craft

Forms on this page (the naming pattern, whether cleanup is required, the allowed sources, how data is made and removed) are defaults: the person's word first, then the project's practice found by you, then the default here. A found practice is followed without a question and never widens your rights; it is asked about, with the reason, only where it contradicts testing logic.

### The project's data policy first

- Before making any data, find how the project makes, names and removes it: a written data policy or framework rules, seed scripts, fixtures, data builders, factories of test objects, the names its tests already give to records. Read it fresh at each use. Why: data made another way collides with the project's own cleanup and puzzles the people who read its tests. Its builders and fixtures are searched for before you write new ones, as the `test-code` page says.
- A data policy answers four things: the naming pattern of created records (for example `e2e-{run}-{random}`), whether cleanup is required, the allowed sources (the product's API, reference lists, seeds) and what is forbidden (production ids, personal data, environment constants). Where the project keeps none, the defaults on this page are that policy: say which defaults you took where the work keeps its results (on a flow, the story record), so a person can change them.
- What the project cannot show and the work needs (may checks create accounts on a shared stand, may they delete there) is one question to the person, asked as the `questions-to-person` page says; meanwhile go on with the data you may make and remove. Why: a right on a shared stand is the person's to give; a guess risks other people's data, and waiting idle wastes the run.
- Anything you add to the project for its data (a builder, a loader, a sweeper, a fixture file) reaches its repository only after the person approves: at the delivery stop on a flow, by her word on a free request. Why: the project's code is its team's to accept, and a change that lands unasked is one nobody reviewed.

### Each check owns its data

- A check creates and verifies its own deterministic data and cleans it up. Depending on an existing record, or on "the first available" one of a type, is a defect, unless the project declared that type shared seeded data: read the declaration, never recall the strategy. Why: a record someone else made changes or disappears, and the check then fails, or passes, for a reason that is not its own.
- No mystery guest: everything a check depends on is visible in the check, built in it or named in its setup, never hidden in a shared seed row or an outside file read far from it. Why: a reader cannot tell why it passes, and a change to the shared row breaks checks far away. The values an assertion reads are set in the test, as the `test-code` page says.
- Accounts and data come the project's way first: the account of the project's `stand` key (the person's alone) or the seeding practice you find. With neither, create an account with a generated name; never a global admin. Why: an admin hides the permission bugs a real role meets, and what it changes reaches everyone on the stand.

### Making the data

- Make data through the product's own API, not its screens: sign in by a call, create the records by calls, then open the screen at the state the check starts from. Go through the screens only when making the data is the behaviour checked; where the product has no API, use the project's seed or command road, else the screens, and say which. Why: a screen step that is not under test is slow, and its failure breaks every check behind it.
- Choose the road by what the check proves. The API when creating the record is part of the behaviour, or when the record must be one a user could make. A direct write to the database only for a state the API cannot reach (old data, a migration, a corrupt or bulk state), through one named loader the project keeps or you propose; read each loaded record back through the API once, and say what the write skipped (validation, defaults, events, caches, search indexes). Never grant a permission by a direct write. Why: a direct write can make a record the product could never make, so what fails on it may be no bug, and a permission given that way proves nothing about who may do what.
- Builders: one base per type with the fewest fields that make a valid record, each state a named variant of it. Why: a base with many fields ties distant checks to its values, and a default can hide a bug that shows only under another value.
- Make parents first and link children by the ids their creation returned, never by a guessed or typed id. Why: a guessed id points at another run's record, or at none.

### States and roles

- Reach a state (a paid order, a locked account) by the product's own moves from a record you created, or by a named builder variant when the moves are too slow; only by moves the product allows, by the project's workflow rules where it keeps them (the states, the allowed moves, the role for each). Why: a record in a state the product cannot reach tests nothing.
- Sign in once per role in a setup step and reuse that signed-in state; two roles meeting in one check use two sessions. Why: signing in through the screen in every check is slow and checks the sign-in again each time.
- Checks that change server-side state and run in parallel each get their own account or data set; a shared one puts them in one `check_group`, as the `stand` page says. Why: two checks writing one account see each other's changes.
- A saved signed-in state (cookies, tokens) is a secret: keep it out of the repository and delete it when it expires. Why: whoever reads it is signed in as that account, with no password. Credentials live where the `stand` page says.

### Names and isolation in parallel runs

- Name each created record by the project's pattern; with none, from the run, the worker and the check (or a random part), so it is unique per run, recognisable as test data and traceable to its check. Why: a fixed name collides between runs and workers, and the check then passes or fails by the order they ran in.
- Rolling back the test's own transaction does not reach a browser or another service: the product runs in its own process and sees only committed data. Why: data you think you undid is still there for the next check.

### Removing the data

- Delete only what your own setup created, by the ids it returned, and register each delete as soon as its create succeeds. Why: a name prefix proves nothing about who made a record, and a delete by pattern removes another person's data.
- Delete children before parents; a repeated delete that answers "not found" is fine; go on after a failed delete and report every failure at the end. Never delete broadly (a whole table, "recent" rows) on a shared stand. Why: one failed delete must not leave the rest behind, and a broad delete on a shared stand is the very data loss you test for.
- Prepare at the start, clean at the end: set up the state a check needs when it starts instead of trusting the last run's cleanup, which a crash or a killed run skips. Keep the evidence of a red before cleanup, as the `stand` page says. Where nothing may delete (no delete call, no right to it), the run-unique names keep checks apart; say what was left, where the work keeps its results.
- For leftovers, a sweeper (the project's, or one you propose) removes only records with the test marker, older than a run, capped in count, with a dry run first. Running it on a shared stand is a write that needs the project's practice or the person's word. Why: a sweeper without those limits is a broad delete.

### What never goes into a test

- No production id, environment constant (a host, a tenant, a fixed record number), credential, saved session or real person's data in a test, a case or a fixture. A hard-coded id or environment value is a finding, not a style. Why: it ties the check to one stand and one day, and whatever sits in the repository is read by everyone who reads the code.

### Real, masked and generated data

- Data the project marked as real never reaches an artifact verbatim: screenshots, pasted output, case steps and bug repro steps carry masked or generated stand-ins. Why: an artifact outlives the run and is read by everyone the story is shown to.
- Prefer generated data. A copy of production data reaches a test stand only by the project's word. Why: the copy escapes the access rules of its source, a test stand is guarded less, and moving it across borders can break privacy law.
- Masked is not anonymous: data whose names were swapped but that a key or a mix of fields links back to a person is still personal data (privacy law in the European Union, for example, says so); treat it as real. A failure from production turned into a fixture is masked before it enters the repository, since the repository is read by everyone who reads the code.
- Masking that must keep links between tables maps the same input to the same output everywhere, with a secret salt; a subset keeps every reference whole. Why: otherwise joins break and the check fails on the data, not the product; without the salt the mapping can be reversed.

### Odd values and random data

- Which values to try is chosen on the `test-design` page. For people and text keep at hand: names beyond plain Latin letters, one letter, no family name, mixed case, very long, a name that changes; length in characters is not length in bytes. A list of known troublesome strings (zero-width characters, a null byte) is used only on the product under test and is no security test. Why: every assumption about names is wrong for someone.
- Random data: seed the generator before any data is made, print the seed in the run's output, rerun with it, and pin the generator's version. An expected value that depends on randomness goes through the project's seed hook, as the `test-code` page says. Why: a random failure without its seed cannot be repeated.

### Data for a manual pass

- Before a walk by hand, list the accounts, data and environment it needs, make them, and name what someone else must provide before the walk starts; the pass's stated start names them (the `manual-pass` page). Why: a walk that stops to find an account loses its thread, and nobody can repeat it.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A made-up library app: members borrow books; a loan is open, returned or overdue. The names and commands are examples only, a start and never a list.

- A record someone else made. Weak: "Open loan 10452 on the test stand and return it." Good: "Setup creates a member and a book through the API, opens a loan by a call and keeps the three ids from the answers; the check returns the loan on screen; teardown deletes the loan, then the book and the member, by those ids."
- Removing data. Weak: delete every member whose name starts with `test` on the shared stand. Good: delete the ids this run registered, children first; a second delete answering "not found" is fine; one failed delete is reported at the end, the rest still deleted.
- A name: `e2e-{run}-{worker}-{check}`, for example `e2e-r1211a-w3-return-overdue`: unique, recognisable, traceable.
- A state the API cannot reach: a loan written before fines existed, with no fine field. The API refuses to make one, so a named loader writes it; the check reads it back through the API once, and its setup says the loader skips the loan-opened event.
- No policy found: "Data policy: none found (searched the framework rules, the seed scripts and the fixtures folder). Defaults taken: names `e2e-{run}-{random}`, cleanup required, source the API; forbidden: production ids, personal data, environment constants."
- A masked copy. Weak: "Member names are replaced; member numbers kept so the loans still join." Good: "Member numbers are a key back to the person, so this is still personal data. Use generated members, or numbers mapped the same way in every table with a secret salt."
```

### d2 craft-pages.yaml rows (the new row; the stand row)

New row right after the `stand` row, in the `read_when` form (R1):
```
    {
      "id": "test-data",
      "file": "factory/craft/test-data.md",
      "read_when": [
        "prepare-stand",
        "write-test",
        "walk-by-hand",
        "build-framework",
        "make-test-data"
      ],
      "title": "Test data: make it for the check, keep it apart, remove it, keep real data out",
      "statements": [
        "refs:A30",
        "slices:A9",
        "slices:A25"
      ],
      "critic_criteria": [
        "each check runs on data it made or on a type the project declared shared, made the project's way or by the page's defaults, said; a check leaning on an existing record, the first record of a type or a guessed id is a finding",
        "no production id, environment constant, credential, saved session or real person's data in a test, a case, a fixture or an artifact; masked data a key still links to a person counts as real",
        "cleanup deletes only the ids the check's own setup returned, children first, and reports each failed delete; a broad or by-pattern delete on a shared stand is a finding",
        "data made by a direct database write names the state the API cannot reach and what the write skipped; a permission granted by such a write is a finding",
        "created names follow the project's pattern, or with none are unique per run and worker; random data has its seed in the run's output"
      ],
      "seeded_set": null
    },
```
Stand row (refs:A30, slices:A9, slices:A25 and its data criterion leave with b1-b3):
- REMOVE LINES (each unique in the file): `        "refs:A30",`, `        "slices:A9",`, `        "checks use their own data and clean it up; real data never reaches an artifact",`.
- OLD (two lines) `        "slices:A22",` + newline + `        "slices:A25"` NEW `        "slices:A22"`.

### d3 read-when (pointer r1's line form; plan index rows)

Plan index rows served: 5 prepare the stand and its data (`prepare-stand`: the data half, "only a paragraph on stand" in the plan); 11 write an automated test (`write-test`); 12 walk a check by hand (`walk-by-hand`: its accounts and data); 14 build a test framework (`build-framework`: the data layer, its policy); 27 make, mask or isolate test data (new, a tester action, R4). Ids in the actions' table order (F6).

New `actions` row after the last `actions` row (R2):
```
    {
      "id": "make-test-data",
      "text": "make, mask or isolate test data"
    }
```
Pointer: `before you make, mask or isolate test data, read: factory/craft/test-data.md`; the four other lines gain the path at its index place (after stand.md).

## B. Old/new pairs (N1)

Form: OLD verbatim (in a double-backtick span, the text between the outer spaces); OLD SPAN: whole lines from the line starting with the first quote to the one starting with the last, both included. Untouched text stays byte-identical. b6-b9 are links toward this page on other specs' pages (R6); each OLD is re-grepped on the page as the earlier landings left it.

### Pair b1: stand.md, Outcome
OLD: `Checks use their own data and clean it up; real data never reaches an artifact; a block`
NEW: `A block`

### Pair b2: stand.md, Craft, the fixture block
OLD: `is the author's own defect: build the minimum the Then needs, through the API.`
NEW: `` is the author's own defect: build the minimum the Then needs, the way the `test-data` page says. ``

### Pair b3: stand.md, Craft, the three data rules (moved to d1 verbatim)
OLD SPAN: from `- A check creates and verifies its own deterministic data` to `- Data the project marked as real never reaches an artifact verbatim:` (three lines).
NEW: `` - The data and accounts a check uses (how they are made, kept apart from other runs and removed, and real data in artifacts) follow the `test-data` page. ``

(Credentials, evidence before cleanup, `check_group`, `parallel_max`, data seeding ownership and a case's stand needs stay on `stand`, linked.)

### Pair b4: manual-pass.md, Craft, the stated start
OLD: `from a stated start (build, account, data, screen), each observation tied to its step;`
NEW: `` from a stated start (build, account, data, screen; the account and data made before the walk, as the `test-data` page says), each observation tied to its step; ``

### Pair b5: manual-pass.md, Craft, masking
OLD: `- A quoted value that is real personal data is masked in what you write, since evidence outlives the run.`
NEW: `` - Real personal data in what you write is masked as the `test-data` page says, since evidence outlives the run. ``

(Its criterion "personal data masked" stays: S6. The mock pair on manual-pass is test-doubles', R6.)

### Pair b6: test-case.md (landed 1st, R1), Steps
OLD: `` real personal data never appears, as the `stand` page says. ``
NEW: `` real personal data never appears, as the `test-data` page says. ``

### Pair b7: bug.md, masking
OLD: `- A real person's data in a quoted value is masked: evidence outlives the run.`
NEW: `` - A real person's data in a quoted value is masked as the `test-data` page says: evidence outlives the run. ``

### Pair b8: test-code.md, isolation
OLD: `own data, unique per run (a run-unique tag where the stand cannot be cleaned), cleaned up the project's way, safe in parallel.`
NEW: `` own data, made, named and removed as the `test-data` page says, safe in parallel. ``

### Pair b9: check-selection.md, manual checks
OLD: `Data and accounts the project's way first; only what it cannot make is a question at the stop.`
NEW: `` Data and accounts as the `test-data` page says; only what it cannot make is a question at the stop. ``
("Shared data:" stays: a planning rule.)

## D. Spec edits (N1)

### Edit x1: part2b, C2-1 statement map
OLD `  - stand (C2-4, F22): refs:A29, A30; slices:A9, A22, A25`
NEW (two lines):
```
  - stand (C2-4, F22): refs:A29; slices:A22
  - test-data (W-518PKP): refs:A30; slices:A9, A25 (moved from stand: one home for test data)
```

### Edit x3: part3, C3-2 `craft` cells (insertions, R5; F2 (a))
Add `test-data` to the `craft` cell of set `product`, right after `stand`; of set `plan`, right after `stand`; of set `tests`, right after `stand`; of set `reds`, right after `stand`. Nothing else in the cells moves.

## E. Acceptance keys (witness, N2)

td-1/witness.py: `present` lowercase substring (`\n` a newline), `gone` exact absent, `absent_re` no match; factory files refused on a byte > 0x7F or a CR; `global_counts` matching lines, case-insensitive, over factory/craft/*.md. No key pins a page count, an action count or `cost` (R5). The part3 keys read the cells at this landing (no later landing before it, R1).

```json
{
 "factory/craft/test-data.md": {
  "headings_in_order": ["## Outcome", "## Craft", "## How checked", "## Examples"],
  "present": [
   "# test data: make it for the check, keep it apart, remove it, keep real data out",
   "not generated yet: the rules your work is checked against will be listed here.",
   "read it fresh at each use",
   "the defaults on this page are that policy",
   "where the work keeps its results (on a flow, the story record)",
   "reaches its repository only after the person approves",
   "`e2e-{run}-{random}`",
   "shared seeded data",
   "no mystery guest",
   "never a global admin",
   "through the product's own api, not its screens",
   "where the product has no api",
   "never grant a permission by a direct write",
   "whoever reads it is signed in as that account",
   "by the ids it returned",
   "never delete broadly",
   "a dry run first",
   "needs the project's practice or the person's word",
   "a hard-coded id or environment value is a finding",
   "masked is not anonymous",
   "with a secret salt",
   "print the seed",
   "as the `stand` page says",
   "as the `test-code` page says",
   "chosen on the `test-design` page",
   "the `manual-pass` page",
   "the `questions-to-person` page"
  ],
  "gone": ["A check sets every field it asserts on", "your record"],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "refs:", "slices:"]
 },
 "factory/craft/stand.md": {
  "present": [
   "before step 1. a block names its owner",
   "follow the `test-data` page.",
   "the way the `test-data` page says",
   "credentials live where the project keeps them",
   "captured before cleanup",
   "one `check_group`",
   "the factory owns data seeding",
   "a case states what it needs from the stand before step 1"
  ],
  "gone": ["Checks use their own data and clean it up", "through the API.", "A check creates and verifies its own deterministic data", "never a global admin", "Data the project marked as real"]
 },
 "factory/craft/manual-pass.md": {
  "present": [
   "the account and data made before the walk, as the `test-data` page says",
   "is masked as the `test-data` page says, since evidence outlives the run",
   "vary the start before you judge it"
  ],
  "gone": ["A quoted value that is real personal data is masked"]
 },
 "factory/craft/test-case.md": {
  "present": ["real personal data never appears, as the `test-data` page says."],
  "gone": ["real personal data never appears, as the `stand` page says."]
 },
 "factory/craft/bug.md": {
  "present": ["is masked as the `test-data` page says: evidence outlives the run."],
  "gone": ["is masked: evidence outlives the run."]
 },
 "factory/craft/test-code.md": {
  "present": ["own data, made, named and removed as the `test-data` page says, safe in parallel."],
  "gone": ["a run-unique tag where the stand cannot be cleaned"]
 },
 "factory/craft/check-selection.md": {
  "present": ["data and accounts as the `test-data` page says; only what it cannot make", "- shared data:"],
  "gone": ["Data and accounts the project's way first"]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"seeded_set\": null\n    },\n    {\n      \"id\": \"test-data\",\n      \"file\": \"factory/craft/test-data.md\",\n      \"read_when\": [\n        \"prepare-stand\",\n        \"write-test\",\n        \"walk-by-hand\",\n        \"build-framework\",\n        \"make-test-data\"\n      ],\n      \"title\": \"test data: make it for the check, keep it apart, remove it, keep real data out\",\n      \"statements\": [\n        \"refs:a30\",\n        \"slices:a9\",\n        \"slices:a25\"\n      ]",
   "\"id\": \"make-test-data\",\n      \"text\": \"make, mask or isolate test data\"",
   "\"refs:a29\",\n        \"slices:a22\"\n      ]",
   "each check runs on data it made or on a type the project declared shared",
   "masked data a key still links to a person counts as real",
   "a broad or by-pattern delete on a shared stand is a finding",
   "a permission granted by such a write is a finding",
   "created names follow the project's pattern, or with none are unique per run and worker"
  ],
  "gone": ["\"refs:A29\",\n        \"refs:A30\"", "checks use their own data and clean it up; real data never reaches an artifact"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": ["  - stand (c2-4, f22): refs:a29; slices:a22\n", "  - test-data (w-518pkp): refs:a30; slices:a9, a25 (moved from stand"],
  "gone": ["  - stand (C2-4, F22): refs:A29, A30; slices:A9, A22, A25"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": ["| stand, test-data, exploration,", "stand, test-data | g3.1", "stand, test-data | g4.1", "stand, test-data, manual-pass | g5.1"],
  "gone": ["questions-to-person, stand | G3.1", "questions-to-person, stand | G4.1", "questions-to-person, stand, manual-pass | G5.1", "| stand, exploration,"]
 },
 "global_counts": {
  "global admin": {"test-data.md": 1, "others": 0},
  "shared seeded data": {"test-data.md": 1, "others": 0},
  "reaches an artifact": {"test-data.md": 1, "others": 0},
  "mystery guest": {"test-data.md": 1, "others": 0}
 }
}
```

## Readers (each file this spec creates or changes; Lead's list quoted and answered)

- Lead's list, craft-pages.yaml: `forge/mechanisms.json` -- `cost` re-measured (R1, R5; DoD), `protects` unchanged (one row per page, one home per id: the move keeps both). `forge/tests/test_carry.py` -- builds its own index fixture (`pages: []`), never reads the shipped file; unchanged. `forge/tools/carry.py`: Grep `craft` -i over forge/tools 0 hits, control `pages` over carry.py 1 hit (its advice note): it does not read the file. Earlier writers: the pointer's N1 and test-case (R1 order). Future: `pages_check.py` (C2-1, unbuilt) -- page<->row and map, held by d2 + x1 in one commit; `context.py` and the C4-1 brief (unbuilt) print the pointer from `read_when` -- d3.
- factory/craft/test-data.md (new): Grep `test-data` -i over the repo: 6 files at r0; within READER_ROOTS less RECORDS one hit, forge/archive/recon/20261125-forge2-recon-questions-v11-v22.md (an old recon, names no path to read) -- no reader today; control `test-design` same shape: 45 files, factory/craft pages, craft-pages.yaml, forge/mechanisms.json among them. Future: the pointer (d3), the critics of the four sets (x3), `pages_check.py`, the links b2-b9.
- factory/craft/stand.md: readers by name -- check-selection (`check_group` "by the rule on the stand page": stays), test-code (the rerun-after-obstacle rule: stays), test-case (case needs: stays; real data: b6), page-sections' regression run ("as the `stand` page asks": build and stand, stays); the four sets (its data criterion leaves -> x3). Stand case-needs rule: unchanged -- a case's stand needs are stand's; the precondition giver is the plan's (check-selection).
- factory/craft/manual-pass.md: readers by name -- deep-look ("as the manual-pass Outcome says"; "by the manual-pass rule on what a person must perceive"): both unchanged; Grep `manual-pass` -i over factory, forge tools/tests, .claude, .github, measure/tools, root docs: deep-look 2, craft-pages.yaml 2, BOOT.md 1 (a word), records. Unchanged; test-doubles' mock pair lands later on the page b4/b5 leave.
- test-case.md, bug.md, test-code.md, check-selection.md: one line each changes to a link (b6-b9); no page or tool quotes those lines (Grep of each OLD over factory: 1 hit each, its own page). Later specs editing these pages re-grep on the page this commit leaves (R6).
- part2b C2-1: `pages_check.py` (unbuilt) reads the map -- x1 keeps every id one home; the pointer's c2-c6 edit other lines (disjoint).
- part3 C3-2: `context.py`/`stages.yaml` (unbuilt) read the `craft` cells; later page specs insert after their own neighbours (R5), so x3's insertions do not stale them.
- forge/mechanisms.json: read by `size_ratchet` and the `mechanisms` checks as a row list; only the `cost` text changes.
- Blind spots (critic.md, Review form): transitive readers -- context.py reads craft-pages.yaml, then the page by its `file` path (unbuilt); a built path -- `factory/craft/<id>.md`: the row's `file` matches; a pinned VALUE -- page and action counts: none in this spec's E (R5); the craft-pages `cost` numbers, re-measured (DoD); a short stem -- `stand` is a common word, searched as `stand page|stand. page|\`stand\``; prose out of scope -- the plan's rows 5 and 27 (records, unchanged); stale base -- not measured here (no shell; the review saw HEAD move to 0a5ce526 and no origin/main).

## Forks (ruled 2026-12-12: F1 by R1, F2-F6 (a))

- F1 order: by R1, the pointer's N1 and test-case land first; this row in the `read_when` form with its own action row. (b) landing before the pointer with `"stages": []` is closed.
- F2 sets: (a) taken -- `test-data` joins `product`, `plan`, `tests`, `reds` beside `stand`, written here (x3). Not taken: (b) the cells in the pointer's revision; (c) no set (the moved criterion unread).
- F3 move or link: (a) taken -- the three stand rules, their ids and the data criterion move; `stand` keeps a pointer. Not taken: (b) rules stay on `stand`, the page holds only the new ones.
- F4 writing a policy: (a) taken -- the project's policy or the defaults, said; no policy file written; additions to the repository after the person approves (R9). Not taken: (b) a proposed written policy at the plan stop.
- F5 analogs: (a) taken, narrowed by R6 -- the links on bug, test-code, check-selection and test-case land here (b6-b9). Routing (finding 12): test-doubles' "mask those before the recording is stored" is t-10149PKP's own page text (its page lands 5th, test-data present); the Lead routes it.
- F6 actions: (a) taken -- rows 5, 11, 12, 14 and 27. Not taken: (b) rows 5 and 27 only.

## Small choices closed

- S1 title equals H1; row after `stand`; `seeded_set: null`; the common "live assumption" criterion not repeated (stand carries it, beside the page in every set).
- S2 stand's title ("its data") stays: seeding ownership, a case's data needs, `check_group` stay there.
- S3 no tool, vendor or framework named (the recon's Cypress, Playwright, factory_bot, Faker, Redgate, HashiCorp dropped); privacy law once, as an example; the unconfirmed "named locks" unused; the rollback caveat kept (engineering fact, scout's inference).
- S4 moved rules verbatim (b3 OLD = d1 text), each gains a "Why".
- S5 action id `make-test-data`, text from plan row 27, the pointer's form.
- S6 manual-pass's criterion "personal data masked" stays (it judges the pass's writing).
- S7 the pairs b6-b9 keep each page's sentence and reason, changing only where the rule lives.

## Sizes (estimate, not verified: no shell)

stand 6160 -> about 5650; manual-pass 8735 -> about 8790; test-data about 12600 (d1 measured 12037 at r1 by the critic, plus the r2 reasons); craft-pages.yaml +about 1600; test-case, bug, test-code, check-selection about +20 to -40 each. Start load: nothing (W-515PKP); the pointer about +120 bytes.

similar: four sibling page specs (t-10147PKP, t-10148PKP, t-10149PKP, t-10151PKP) carry the same R5 and R6 changes: insert cells after a neighbour, drop count keys, re-grep each OLD on the page as earlier landings left it; t-10149PKP's recording-mask line is this zone's analog (Forks F5).
friction: the pointer's count text changed between r0 and r1 and staled x2 and a key; four landings edit the same pages in order, so every OLD here depends on the order R1 fixes; no shell, sizes are estimates and the spec's own bytes are counted by a multiline Grep of 1000-character chunks.

## Reading trail

Read whole: the brief; recon t-10144PKP; the plan; test-design-page-spec; factory/craft stand, manual-pass, test-code; factory/RULES.md; craft-pages.yaml; witness td-1/witness.py; r2: the review t-10155PKP, the rulings (both passes). Read in part: SKILL.md lines 30-93; pointer spec r1 lines 60-89 and E 160-184; part2b C2-1 (lines 9-48); part3 C3-2 rows 44-50; test_carry.py 200-224; .git HEAD and refs. Grep: SKILL.md data policy; pointer read_when, actions, c4 text; factory/craft data words over 12 pages; archive recon A9, A22, A25, A29, A30; W-518PKP status (kind word, scope factory); stand-page mentions; `test-data`, `test-design` over the repo; `manual-pass` over reader roots; `craft`, `pages` in forge/tools; pinned counts; mechanisms.json craft-pages `cost`; test-case spec headings and its real-data line (1 hit); the global terms over the five sibling specs (0; control `` `stand` page `` 2 files); frame variety walk; critic.md blind spots; dispatch.py READER_ROOTS, RECORDS. Every OLD, span line and remove line: Grep regex with escapes, one hit each (stand 5, manual-pass 2, craft-pages 4, bug 1, test-code 1, check-selection 1, test-case spec 1, part2b map line read). Not run: `wc -c`, `json.load`, the witness (no shell).
