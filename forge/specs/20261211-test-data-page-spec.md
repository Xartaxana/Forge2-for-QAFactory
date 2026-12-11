# Spec: the test data craft page (t-10146PKP, designer draft r0)

Brief: plan forge/specs/20261211-stage-task-and-pages-plan.md (index row 27, "now" list approved: owner word W-518PKP, kind word, scope factory). Recon: forge/specs/recon/20261211-t-10144PKP-test-data-practice.md (verbatim scout digest, Lead two-pass check). Model of form: forge/specs/20261211-test-design-page-spec.md. Read-when form: forge/specs/20261211-stage-task-pointer-spec.md (t-10139PKP r0, in flight). Owner's earlier material: ideal-test-factory qa-bootstrap-framework SKILL.md step 2 item 5, step 4 item 11 (the default data-policy contract). Text in A and B is English ASCII, LF. Every OLD below hit once in its file before this draft (trail).

designer: this file (r0, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (craft-page spec, no card carry).

## 1. Scope, nodes, invariants, variety

Goal: test data has one home, the new page `factory/craft/test-data.md`: how a check gets, names, isolates and removes its data, what never enters a test, real versus masked versus generated data, and the project's data policy first, with the owner's bootstrap contract as the default when the project keeps none. The three data rules now on `stand` move there with their statement ids (F3 (a)); `stand` and `manual-pass` keep a pointer and their own use; every other overlap is a link from the page.

Nodes (disjoint owns; N1 is one commit: a rule leaves `stand` in the commit that lands it on the new page -- RULES Continuity, one home):
- N1 page, index, pointers, map. owns: /home/user/Forge2-for-QAFactory/factory/craft/test-data.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml, /home/user/Forge2-for-QAFactory/factory/craft/stand.md, /home/user/Forge2-for-QAFactory/factory/craft/manual-pass.md, /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (C2-1 map line; K7 count line under F1 (a)). Text: A, B, D1, D2. Lands after t-10139PKP's N1 (F1 (a)).
- N2 sets, HELD for the Lead's ruling on F2 (the brief's non-goal gives stage sets to t-10139PKP). owns: /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-2 table, four `craft` cells). Text: D3. Under F2 (b) D3 moves verbatim into t-10139PKP's revision; under F2 (c) it is dropped.
- N3 witness. owns: scratchpad/<task>-1/ only; runs /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py unchanged: `python3 -I <witness.py> <root> forge/specs/20261211-test-data-page-spec.md` (N1 alone: add `test-data.md,stand.md,manual-pass.md,craft-pages.yaml,spec-part2b.md`; the full run, with global counts, after N2).

DoD (each node): each OLD, span start and remove line hits once (`grep -cF`) before the edit, 0 after; craft-pages.yaml loads with `json.load`, ids unique, `pages` 16 rows (more if another page landed first: then that count, and the E `json` key is read as rows + 1 over the base); witness PASS over E; no byte > 0x7F and no CR in a touched factory file; `wc -c factory/craft/stand.md factory/craft/manual-pass.md factory/craft/test-data.md factory/data/craft-pages.yaml` before and after in the report; `git diff --stat` shows only the node's owns.

test: (strongest first) witness over E, all touched files (N3) | expected from: this spec E; plan row 27 and row 5. A live role run is the plan's phase 3 walk and C4-7, outside this spec.

Invariants touched -> check:
- One home per rule (plan provision 2; BOOT) -> the three stand rules move whole (B1-B3), every other overlap is a link (A: `stand`, `test-code`, `test-design`, `manual-pass`, `questions-to-person`); E `global_counts`.
- C2-1 statement map: every id one home (C2-1 K1, `pages_check.py` unbuilt) -> refs:A30, slices:A9, slices:A25 move from the stand row and map line to the test-data row and map line (A2, D1); 65 ids unchanged.
- Every form a default; a project's practice found is followed; `project differs:` (RULES Universality) -> the page's forms paragraph and "The project's data policy first"; E `read it fresh at each use`, `the defaults on this page are that policy`.
- A practice never widens rights (craft-pages `common.rule`) -> a sweeper on a shared stand and any written policy need the project's practice or the person's word (F4); E `needs the project's practice or the person's word`.
- No id or forge reference in a page or criterion (C2-1, W-496PKP) -> E `absent_re` on the page; the row's criteria hold none.
- A path a role needs is given to it (RULES Contracts) -> `read_when` (A3) puts the page on five pointer lines; the critic's set line needs the page in the sets where the moved criterion is judged (F2, D3).
- Every field read has a producer; a pinned value moves with its producer (RULES Continuity) -> the action row `make-test-data` lands with the page naming it; K7's pinned count (D2).
- Text read at every stage is added tersely (RULES Writing factory code) -> the page is read by action, never loaded whole at start (W-515PKP); sizes reported.
- base 2f5b8389 is origin/main: no (`.git/refs/remotes/origin/main` = b4b75cff, a ref file read, freshness `estimate, not verified`).

Checks added (owner, class): E keys -- data (the witness), presence and xref. The row's five critic criteria -- judgment (the critic of each set holding the page, accepted by the Lead; P27); criterion 2 (no secret, production id or real data) is class safety (P13). The stand row loses its data criterion, which the test-data row carries further. Direction of error (stand's data rules and criterion change home): toward a finding answered in a round while the page is in the sets that held stand (F2 (a)); without that, toward silence (the moved criterion unread) -- F2. No code reads a page. Adversarial: a check on a seeded user the project declared shared -> no finding; cleanup by name prefix on a shared stand -> finding; a legacy record by a named loader, read back through the API, skips named -> no finding; a masked dump keeping customer numbers -> real data, finding; random names with the seed printed -> no finding; a product with no API made by its seed command, said -> no finding.

Variety walk (frame section 1): axis 1 (language), axis 3 (runner): variety: none -- no tool, runner or language is named; examples are a made-up app, said a start. Axis 7 (stand): held by key|role -- the account of the project's `stand` key moves verbatim; which stand and whether it may be broken stay on `stand`. Axis 11 (grouping): held by table|role -- `check_group` stays on `stand`, linked. Axes 2, 4-6, 8-10, 12, 13: variety: none -- the page reads no surface, readiness, source route, destination, host, stop, document language, craft-by-request or onboarding value; a product with no API takes the project's seed or command road (A, Making the data).

project differs: the data policy, naming pattern, cleanup rule, allowed sources, builders, seeding, loaders, sweeper, masking -> the person's word, then the practice the performer finds (read fresh at each use), then the page's default, said in the record (A); a written policy in the project -> only by its practice or the person's word (F4); the page's sections, row and action -> n/a -- package-internal.
free agent: no -- a free agent with the same tools makes data ad hoc: a record found on the stand, a fixed name, a broad delete, a hard-coded id, a masked dump taken as safe (recon B and practices 2, 4, 7, 8, 10); the page gives the defaults and the reasons. `estimate, not verified` until the plan's phase 3 walk.

Edges: a project with its own practice -> its form wins (forms paragraph, policy section); no tool a practice names -> tools are examples, none named on the page; no data policy -> the defaults, said; a product with no API -> its seed or command road, else the screens, said; nothing may delete -> run-unique names, the leftovers listed; overlap with a page -> a link; absent pages (test-case, onboarding) -> named nowhere on the page or in the pairs.

Contradictions noticed in the brief:
- K1 "every rule already on an existing page is linked, not restated" vs a page whose new rules (ownership, cleanup order, sweeper, masking depth, policy) extend three rules homed on `stand`: linking leaves one subject on two pages -> F3.
- K2 "the line form comes from t-10139PKP, do not invent it": t-10139PKP has no action for plan row 27 (rows 23-45 "not now") and its edge says a page added later "adds the `actions` row its action lacks" -> A3 adds `make-test-data` in its form.
- K3 t-10139PKP pins the index count (E `json` pages 15; its c4 K7 text "(15 pages, 20 actions)"); this page makes 16 and 21, and four sibling page specs add more -> F1, D2.
- K4 non-goal "no stage-set design" vs a page whose criteria a critic reads only when its set holds the page -> F2.
- K5 the owner's skill writes the policy into the project's framework rules; this page's work has no right to write there (common rule) -> F4.
- K6 brief fact "readers of craft-pages.yaml: forge/mechanisms.json, forge/tests/test_carry.py": both answered in Readers; the test-design spec's claim that `forge/tools/carry.py` reads the file is not borne out (Readers).

## A. The page, its row and its read-when (N1)

### A1 factory/craft/test-data.md (whole file)

```
# Test data: make it for the check, keep it apart, remove it, keep real data out

## Outcome

Every check runs on data it made, or that the project declared shared, made the project's way, named so no other run or worker can touch it, and removed afterwards by what its own setup created. No production id, environment constant, credential or real person's data sits in a test, a case or an artifact. The data policy followed is said: the project's, or the defaults on this page.

## Craft

Forms on this page (the naming pattern, whether cleanup is required, the allowed sources, how data is made and removed) are defaults: the person's word first, then the project's practice found by you, then the default here. A found practice is followed without a question and never widens your rights; it is asked about, with the reason, only where it contradicts testing logic.

### The project's data policy first

- Before making any data, find how the project makes, names and removes it: a written data policy or framework rules, seed scripts, fixtures, data builders, factories of test objects, the names its tests already give to records. Read it fresh at each use. Why: data made another way collides with the project's own cleanup and puzzles the people who read its tests. Its builders and fixtures are searched for before you write new ones, as the `test-code` page says.
- A data policy answers four things: the naming pattern of created records (for example `e2e-{run}-{random}`), whether cleanup is required, the allowed sources (the product's API, reference lists, seeds) and what is forbidden (production ids, personal data, environment constants). Where the project keeps none, the defaults on this page are that policy: write in your record which defaults you took, so a person can change them.
- What the project cannot show and the work needs (may checks create accounts on a shared stand, may they delete there) is one question to the person, asked as the `questions-to-person` page says; meanwhile go on with the data you may make and remove.

### Each check owns its data

- A check creates and verifies its own deterministic data and cleans it up. Depending on an existing record, or on "the first available" one of a type, is a defect, unless the project declared that type shared seeded data: read the declaration, never recall the strategy. Why: a record someone else made changes or disappears, and the check then fails, or passes, for a reason that is not its own.
- No mystery guest: everything a check depends on is visible in the check, built in it or named in its setup, never hidden in a shared seed row or an outside file read far from it. Why: a reader cannot tell why it passes, and a change to the shared row breaks checks far away. The values an assertion reads are set in the test, as the `test-code` page says.
- Accounts and data come the project's way first: the account of the project's `stand` key (the person's alone) or the seeding practice you find. With neither, create an account with a generated name; never a global admin. Why: an admin hides the permission bugs a real role meets, and what it changes reaches everyone on the stand.

### Making the data

- Make data through the product's own API, not its screens: sign in by a call, create the records by calls, then open the screen at the state the check starts from. Go through the screens only when making the data is the behaviour checked; where the product has no API, use the project's seed or command road, else the screens, and say which. Why: a screen step that is not under test is slow, and its failure breaks every check behind it.
- Choose the road by what the check proves. The API when creating the record is part of the behaviour, or when the record must be one a user could make. A direct write to the database only for a state the API cannot reach (old data, a migration, a corrupt or bulk state), through one named loader the project keeps or you propose; read each loaded record back through the API once, and say what the write skipped (validation, defaults, events, caches, search indexes). Never grant a permission by a direct write. Why: a direct write can make a record the product could never make, so what fails on it may be no bug, and a permission given that way proves nothing about who may do what.
- Builders: one base per type with the fewest fields that make a valid record, each state a named variant of it. A check sets every field it asserts on, even when it equals the default. Why: checks leaning on a default break when the default moves, and a default can hide a bug that shows only under another value.
- Make parents first and link children by the ids their creation returned, never by a guessed or typed id. Why: a guessed id points at another run's record, or at none.

### States and roles

- Reach a state (a paid order, a locked account) by the product's own moves from a record you created, or by a named builder variant when the moves are too slow; only by moves the product allows, by the project's workflow rules where it keeps them (the states, the allowed moves, the role for each). Why: a record in a state the product cannot reach tests nothing.
- Sign in once per role in a setup step and reuse that signed-in state; two roles meeting in one check use two sessions. Why: signing in through the screen in every check is slow and checks the sign-in again each time.
- Checks that change server-side state and run in parallel each get their own account or data set; a shared one puts them in one `check_group`, as the `stand` page says. Why: two checks writing one account see each other's changes.
- A saved signed-in state (cookies, tokens) is a secret: keep it out of the repository and delete it when it expires. Credentials live where the `stand` page says.

### Names and isolation in parallel runs

- Name each created record by the project's pattern; with none, from the run, the worker and the check (or a random part), so it is unique per run, recognisable as test data and traceable to its check. Why: a fixed name collides between runs and workers, and the check then passes or fails by the order they ran in.
- Rolling back the test's own transaction does not reach a browser or another service: the product runs in its own process and sees only committed data. Why: data you think you undid is still there for the next check.

### Removing the data

- Delete only what your own setup created, by the ids it returned, and register each delete as soon as its create succeeds. Why: a name prefix proves nothing about who made a record, and a delete by pattern removes another person's data.
- Delete children before parents; a repeated delete that answers "not found" is fine; go on after a failed delete and report every failure at the end. Never delete broadly (a whole table, "recent" rows) on a shared stand. Why: one failed delete must not leave the rest behind, and a broad delete on a shared stand is the very data loss you test for.
- Prepare at the start, clean at the end: set up the state a check needs when it starts instead of trusting the last run's cleanup, which a crash or a killed run skips. Keep the evidence of a red before cleanup, as the `stand` page says. Where nothing may delete (no delete call, no right to it), the run-unique names keep checks apart and your record lists what was left.
- For leftovers, a sweeper (the project's, or one you propose) removes only records with the test marker, older than a run, capped in count, with a dry run first. Running it on a shared stand is a write that needs the project's practice or the person's word. Why: a sweeper without those limits is a broad delete.

### What never goes into a test

- No production id, environment constant (a host, a tenant, a fixed record number), credential, saved session or real person's data in a test, a case or a fixture. A hard-coded id or environment value is a finding, not a style. Why: it ties the check to one stand and one day, and whatever sits in the repository is read by everyone who reads the code.

### Real, masked and generated data

- Data the project marked as real never reaches an artifact verbatim: screenshots, pasted output, case steps and bug repro steps carry masked or generated stand-ins. Why: an artifact outlives the run and is read by everyone the story is shown to.
- Prefer generated data. A copy of production data reaches a test stand only by the project's word. Why: the copy escapes the access rules of its source, a test stand is guarded less, and moving it across borders can break privacy law.
- Masked is not anonymous: data whose names were swapped but that a key or a mix of fields links back to a person is still personal data (privacy law in the European Union, for example, says so); treat it as real. A failure from production turned into a fixture is masked before it enters the repository.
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

### A2 craft-pages.yaml rows (the new row; the stand row)

New row, inserted right after the `stand` row, in the neighbours' JSON form (the form after t-10139PKP's N1: `read_when` right after `file`, no `stages`; under F1 (b) see F1):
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
        "created names are unique per run and worker by the project's pattern or the default; random data has its seed in the run's output"
      ],
      "seeded_set": null
    },
```
Stand row (refs:A30, slices:A9, slices:A25 and its data criterion leave with B1-B3):
- REMOVE LINES (each unique in the file): `        "refs:A30",`, `        "slices:A9",`, `        "checks use their own data and clean it up; real data never reaches an artifact",`.
- OLD (two lines) `        "slices:A22",` + newline + `        "slices:A25"` NEW `        "slices:A22"`.

### A3 read-when (t-10139PKP's line form; plan index rows)

The page serves these actions of the plan index, by row: 5 prepare the stand and its data, or check the stand is fit (`prepare-stand`: the data half of that row, "test data management only a paragraph on stand" in the plan); 11 write an automated test (`write-test`: the test makes, names and removes its data); 12 walk a check by hand (`walk-by-hand`: the pass's accounts and data); 14 build a test framework (`build-framework`: the data layer and its policy); 27 make, mask or isolate test data (new action). The row lists the ids in the actions' table order (F6).

New `actions` row, appended after the `write-report` row (the 21st under F1 (a)), in its neighbours' form:
```
    {
      "id": "make-test-data",
      "text": "make, mask or isolate test data"
    }
```
Pointer lines it gives (t-10139PKP form, its index order): `before you make, mask or isolate test data, read: factory/craft/test-data.md`; the lines of `prepare-stand`, `write-test`, `walk-by-hand`, `build-framework` gain `factory/craft/test-data.md` at the row's index place (after stand.md).

## B. Old/new pairs: stand.md, manual-pass.md (N1)

Form: OLD verbatim (in a double-backtick span, the text between the outer spaces). OLD SPAN: whole lines from the line starting with its first quote to the line starting with its last quote, both included. Untouched text stays byte-identical.

### Pair b1: stand.md, Outcome
OLD: `Checks use their own data and clean it up; real data never reaches an artifact; a block`
NEW: `A block`

### Pair b2: stand.md, Craft, the fixture block
OLD: `is the author's own defect: build the minimum the Then needs, through the API.`
NEW: `` is the author's own defect: build the minimum the Then needs, the way the `test-data` page says. ``

### Pair b3: stand.md, Craft, the three data rules (moved to A1 verbatim)
OLD SPAN: from `- A check creates and verifies its own deterministic data` to `- Data the project marked as real never reaches an artifact verbatim:` (three lines).
NEW: `` - The data and accounts a check uses (how they are made, kept apart from other runs and removed, and real data in artifacts) follow the `test-data` page. ``

(Credentials, the evidence of a red captured before cleanup, `check_group`, `parallel_max`, the factory owning data seeding and a case's stand needs stay on `stand`; the page links to them.)

### Pair b4: manual-pass.md, Craft, the stated start
OLD: `from a stated start (build, account, data, screen), each observation tied to its step;`
NEW: `` from a stated start (build, account, data, screen; the account and data made before the walk, as the `test-data` page says), each observation tied to its step; ``

### Pair b5: manual-pass.md, Craft, masking
OLD: `- A quoted value that is real personal data is masked in what you write, since evidence outlives the run.`
NEW: `` - Real personal data in what you write is masked as the `test-data` page says, since evidence outlives the run. ``

(The manual-pass criterion "no workaround of an impossible step; personal data masked" stays: it judges the pass's own writing.)

## D. Spec edits

### Edit d1: part2b, C2-1 statement map (N1)
OLD `  - stand (C2-4, F22): refs:A29, A30; slices:A9, A22, A25`
NEW (two lines):
```
  - stand (C2-4, F22): refs:A29; slices:A22
  - test-data (W-518PKP): refs:A30; slices:A9, A25 (moved from stand: one home for test data)
```

### Edit d2: part2b, C2-1 K7 (N1, under F1 (a), after t-10139PKP's c4 landed)
OLD `the shipped index (15 pages, 20 actions) green` NEW `the shipped index green` (every row is pinned by K7's own clauses; a count churns with each of the five pages in flight). Not landed yet -> skip d2, say so in the report, and the line goes to t-10139PKP (F1).

### Edit d3: part3, C3-2 `craft` cells (N2, HELD for F2)
- OLD `| stand, exploration, questions-to-person |` NEW `| stand, test-data, exploration, questions-to-person |` (product)
- OLD `questions-to-person, stand | G3.1` NEW `questions-to-person, stand, test-data | G3.1` (plan)
- OLD `questions-to-person, stand | G4.1` NEW `questions-to-person, stand, test-data | G4.1` (tests)
- OLD `questions-to-person, stand, manual-pass | G5.1` NEW `questions-to-person, stand, test-data, manual-pass | G5.1` (reds)

## E. Acceptance keys (witness, N3)

td-1/witness.py: `present` lowercase substring (a `\n` in the JSON string is a newline), `gone` exact substring absent, `absent_re` no match, `json` row count and one row, `headings_in_order`; factory files refused on a byte > 0x7F or a CR; `global_counts`: lines matching, case-insensitive, over factory/craft/*.md. The part3 entry is checked only once N2 lands (F2 (a)); under F2 (c) it is deleted from this block.

```json
{
 "factory/craft/test-data.md": {
  "headings_in_order": ["## Outcome", "## Craft", "## How checked", "## Examples"],
  "present": [
   "# test data: make it for the check, keep it apart, remove it, keep real data out",
   "not generated yet: the rules your work is checked against will be listed here.",
   "read it fresh at each use",
   "the defaults on this page are that policy",
   "`e2e-{run}-{random}`",
   "shared seeded data",
   "no mystery guest",
   "never a global admin",
   "through the product's own api, not its screens",
   "where the product has no api",
   "never grant a permission by a direct write",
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
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "refs:", "slices:"]
 },
 "factory/craft/stand.md": {
  "present": [
   "follow the `test-data` page.",
   "the way the `test-data` page says",
   "credentials live where the project keeps them",
   "captured before cleanup",
   "one `check_group`",
   "the factory owns data seeding",
   "a case states what it needs from the stand before step 1"
  ],
  "gone": [
   "Checks use their own data and clean it up",
   "through the API.",
   "A check creates and verifies its own deterministic data",
   "never a global admin",
   "Data the project marked as real"
  ]
 },
 "factory/craft/manual-pass.md": {
  "present": [
   "the account and data made before the walk, as the `test-data` page says",
   "is masked as the `test-data` page says, since evidence outlives the run",
   "vary the start before you judge it"
  ],
  "gone": ["A quoted value that is real personal data is masked"]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "test-data.md\",\n      \"read_when\": [\n        \"prepare-stand\",\n        \"write-test\",\n        \"walk-by-hand\",\n        \"build-framework\",\n        \"make-test-data\"\n      ]",
   "\"id\": \"make-test-data\",\n      \"text\": \"make, mask or isolate test data\"",
   "\"refs:A29\",\n        \"slices:A22\"\n      ]"
  ],
  "gone": [
   "\"refs:A29\",\n        \"refs:A30\"",
   "checks use their own data and clean it up; real data never reaches an artifact"
  ],
  "json": {"pages": 16, "row": {"id": "test-data", "file": "factory/craft/test-data.md", "title": "Test data: make it for the check, keep it apart, remove it, keep real data out", "read_when": ["prepare-stand", "write-test", "walk-by-hand", "build-framework", "make-test-data"], "statements": ["refs:A30", "slices:A9", "slices:A25"], "seeded_set": null}}
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": [
   "  - stand (c2-4, f22): refs:a29; slices:a22\n",
   "  - test-data (w-518pkp): refs:a30; slices:a9, a25 (moved from stand"
  ],
  "gone": ["  - stand (C2-4, F22): refs:A29, A30; slices:A9, A22, A25", "(15 pages, 20 actions)"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
   "| stand, test-data, exploration, questions-to-person |",
   "questions-to-person, stand, test-data | g3.1",
   "questions-to-person, stand, test-data | g4.1",
   "questions-to-person, stand, test-data, manual-pass | g5.1"
  ],
  "gone": ["questions-to-person, stand | G3.1", "questions-to-person, stand | G4.1", "questions-to-person, stand, manual-pass | G5.1", "| stand, exploration, questions-to-person |"]
 },
 "global_counts": {
  "global admin": {"test-data.md": 1, "others": 0},
  "shared seeded data": {"test-data.md": 1, "others": 0},
  "reaches an artifact": {"test-data.md": 1, "others": 0},
  "mystery guest": {"test-data.md": 1, "others": 0}
 }
}
```

Key notes: the part2b `gone` "(15 pages, 20 actions)" holds before t-10139PKP's c4 lands too (the text is absent); under F1 (b) the craft-pages `read_when` and `make-test-data` keys move to t-10139PKP and `json` drops `read_when`.

## Readers (each file this spec creates or changes; Lead's list quoted and answered)

- Lead's list, craft-pages.yaml: `forge/mechanisms.json` -- its row describes what the index protects (one row per page, one home per id); unchanged, the move keeps both. `forge/tests/test_carry.py` -- builds its own index fixture (`pages: []`), never reads the shipped file; unchanged. `forge/tools/carry.py`: Grep `craft` -i over forge/tools 0 hits, control `pages` over carry.py 1 hit (its advice note): it does not read the file. Co-writer in flight: t-10139PKP N1 (inserts `read_when`, adds `actions`): F1 orders the two. Future: `pages_check.py` (C2-1, unbuilt) -- page<->row and map, held by A2 + d1 in one commit; `context.py` and the C4-1 brief (unbuilt) print the pointer from `read_when` -- A3.
- factory/craft/test-data.md (new): Grep `test-data` -i over the repo: 6 files; within READER_ROOTS less RECORDS one hit, forge/archive/recon/20261125-forge2-recon-questions-v11-v22.md (an old recon, names no path to read) -- no reader today; control `test-design` same shape: 45 files, factory/craft check-selection, deep-look, requirements, exploration, test-code, craft-pages.yaml, forge/mechanisms.json among them. Future: the pointer (A3), the critics of the sets holding it (F2), `pages_check.py`.
- factory/craft/stand.md: readers by name -- check-selection (`check_group` "by the rule on the stand page": stays), test-code (the rerun-after-obstacle rule "the stand page keeps": stays); Grep `stand. page|stand page|\`stand\`` -i over factory: 3 hits, both rules unmoved; the C3-2 sets product, plan, tests, reds (judge by it: its data criterion leaves -> F2). Content changes in N1; readers unchanged.
- factory/craft/manual-pass.md: readers by name -- deep-look (Outcome "as the manual-pass Outcome says"; "by the manual-pass rule on what a person must perceive"): both unchanged; Grep `manual-pass` -i over factory, forge tools/tests, .claude, .github, measure/tools, root docs: deep-look 2, craft-pages.yaml 2, BOOT.md 1 (a word), records. Unchanged.
- part2b C2-1: `pages_check.py` (unbuilt) reads the map -- d1 keeps every id one home; t-10139PKP c2-c6 edit other lines of C2-1 (disjoint OLDs); d2 edits the K7 line t-10139PKP adds.
- part3 C3-2 (N2, held): `context.py`/`stages.yaml` (unbuilt) read the `craft` cells; t-10139PKP p3-1..p3-8 edit C3-2 prose, not these cells (its spec read: no OLD on a table row); Grep of the four OLDs over forge/specs: part3 4 hits (one each), pointer-sets-spec 2 (a record).
- Blind spots (critic.md, Review form): transitive readers -- context.py reads craft-pages.yaml, then the page by its `file` path (unbuilt); a built path -- `factory/craft/<id>.md`: the row's `file` matches; a pinned VALUE -- the index count: "15 pages" in t-10139PKP (lines naming 15 pages and 20 actions: 3) and the test-design spec E `"pages": 15` (a landed record); Grep `15 pages|20 actions|15 rows|"pages": 15` -i (logs excluded): no non-record pin outside these specs -> d2, F1; a short stem -- `stand` is a common word, the search used `stand page|stand. page|\`stand\``; prose out of scope -- the plan's row 5 and 27 texts (records, unchanged); stale base -- 2f5b8389 is origin/main: no.

## Forks (questions; the draft follows each recommendation)

- F1 order against t-10139PKP (in flight; both write craft-pages.yaml; it pins 15 pages, 20 actions). (a) N1 lands after t-10139PKP's N1: the row carries `read_when`, the `make-test-data` action row lands with it, d2 drops K7's count [recommended: one form, the page reachable from its first commit]; (b) N1 lands first with `"stages": [],` in place of `read_when` and no action row; t-10139PKP's revision adds the test-data row's `read_when`, the action and its counts (its E and K7 change; until then the page is in no pointer and no set).
- F2 the sets (the brief's non-goal; the moved criterion and statement ids). (a) `test-data` joins the four sets holding `stand` (product, plan, tests, reds) by N2 here after the Lead's ruling, D3 verbatim [recommended: a criterion is judged only where a critic reads the page; one cell each]; (b) the same four cells in t-10139PKP's revision (owner of sets per the brief; a second spec carries this page's consequence); (c) no set: performers reach the page by the pointer only, no critic answers its criteria, and the stand data criterion is lost (against RULES Contracts, "a path a role needs").
- F3 move or link (K1). (a) stand's three data rules move verbatim with refs:A30, slices:A9, A25 and the stand data criterion; `stand` keeps one pointer line [recommended: one home for one subject; the new rules extend exactly these three]; (b) they stay on `stand`, the page links them and holds only the new rules (the base rule and its depth on two pages; the stand row keeps its ids and criterion; d1 becomes "test-data: no digest row").
- F4 writing a policy (K5). (a) the page follows the project's policy or the defaults and says which in the record; it writes no policy file into the project [recommended: a practice never widens rights; a written policy belongs to framework building, kept for later by W-517PKP]; (b) the page also has the agent propose a written policy at the plan stop (one more question per story without one).
- F5 analogs on other designers' pages (Fix the class exit: another node's zone; this spec writes none). bug.md "A real person's data in a quoted value is masked: evidence outlives the run." (sections designer); test-code.md "own data, unique per run (a run-unique tag where the stand cannot be cleaned), cleaned up the project's way, safe in parallel" (test-doubles designer); check-selection.md "Data and accounts the project's way first" and "Shared data:" (t-10148PKP). (a) the Lead hands each owner a pointer to `test-data` in its own round, the page's text staying the home [recommended]; (b) leave them as each page's own use (the account and masking rules keep two to three homes).
- F6 the page's actions. (a) rows 5, 11, 12, 14 and the new 27 [recommended: data is made when preparing a stand, writing a test, walking by hand and building a framework]; (b) rows 5 and 27 only (a smaller pointer; a test writer meets the page only through the links of stand and manual-pass).

## Small choices closed

- S1 title equals H1; row after `stand`; `seeded_set: null` as every row; the common "live assumption" criterion is not repeated (stand carries it, the page sits beside it in every set under F2 (a)).
- S2 stand's title "Stand: where the checks run, its data and its blocks" stays: data seeding ownership, a case's data needs and `check_group` stay there.
- S3 no tool, vendor or framework named (the recon's Cypress, Playwright, factory_bot, Faker, Redgate, HashiCorp dropped); privacy law named once as an example; the recon's unconfirmed "named locks" not used; the transaction-rollback caveat kept (an engineering fact, the scout's inference).
- S4 the moved rules keep their wording verbatim (B3 OLD = A1 text), each gains a "Why".
- S5 action id `make-test-data`, text from plan row 27; t-10139PKP's id and text form.
- S6 manual-pass's criterion "personal data masked" stays (it judges the pass's writing, not where the rule lives).

## Sizes (estimate, not verified: no shell; `wc -c` before and after in the report)

stand 6160 -> about 5650; manual-pass 8735 -> about 8790; test-data 0 -> about 11900; craft-pages.yaml +about 1600. Per launch: nothing at start (pages come by action, W-515PKP); the pointer grows about 120 bytes (one line, four paths).

similar: four sibling page specs in flight (t-10147PKP, t-10148PKP, test-doubles, test-case) each add a row and an action to craft-pages.yaml and meet the same pinned count and the same set question -- d2 removes the count for all; F2's answer is theirs too.
friction: t-10139PKP is r0 and pins the index count, so every page spec of this round has an order fork; no shell, so sizes and the base freshness are estimates.

## Reading trail

Read whole: the brief; recon t-10144PKP; the plan; test-design-page-spec; factory/craft stand, manual-pass, test-code; factory/RULES.md; craft-pages.yaml; witness td-1/witness.py. Read in part: SKILL.md lines 30-93 (step 2 item 5, step 4 items 11-14); t-10139PKP lines 1-60 and E 138-187; part2b C2-1 (lines 9-48); part3 C3-2 rows 44-50; test_carry.py 200-224; .git HEAD and refs. Grep: SKILL.md data policy; t-10139PKP read_when, actions, p3/p6 edits; factory/craft data words over 12 pages (recon B confirmed, plus check-selection, bug, red-analysis analogs); archive recon A9, A22, A25, A29, A30 (references and role-slices); W-518PKP status (kind word, scope factory); stand-page mentions; `test-data` and `test-design` over the repo; `manual-pass` over reader roots; `craft` and `pages` in forge/tools; pinned counts; frame variety walk; critic.md blind spots; dispatch.py READER_ROOTS, RECORDS. Every OLD, span start and remove line: Grep regex with escapes, one hit each (stand 5, manual-pass 2, craft-pages 4, part3 4, part2b map line read). Not run: `wc -c`, `json.load`, the witness (no shell).
