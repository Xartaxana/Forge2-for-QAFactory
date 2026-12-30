# Rework of the story, part two: items 6, 7, 11 and 12 (t-11413CWD, 28.12.2026)

Part one: `forge/specs/20261228-story-rework-spec.md` (items 1 to 5, 8 to 10, the nodes, forks F1 and F2, readers of its files). Brief: `forge/specs/20261228-story-rework-brief.md`, its four added sections. Part three: `forge/specs/20261228-story-rework-spec-3.md` (item 12). Facts of the old critics and of the five missed behaviours: `forge/specs/recon/20261228-old-critics-against-story.md`, taken as the Lead's measurement. Branch `w/story-road`, head d90cc67d7.

designer: forge/specs/20261228-story-rework-spec-2.md

No code in this part. A text is a fragment to find and what stands in its place, as in part one, section 3.

## 1. What it touches

**Variety walk.** 12 (craft kinds): four pages change (`test-code`, `automate`, `red-analysis`, `test-design`), none is added. 9 (stops): part three. The other axes: not touched. variety: narrows none.

**Invariants.** A rule has one home: how values are laid out and where asserts stand is `test-code`; `automate` and `red-analysis` point at it. Change check: a search of `factory/craft` for `shares an instance`, `joins no row`, `own parameter`, `reordered or split` gives no hit (today one each: `test-code`, `automate`, `test-code`, `red-analysis`). Every form is a default: a row or a test per value stands where the person or the project wants it. The critic judges by the page the author worked by: T11.5.

**Checks altered:** `join` or `keep` (owner the story's critic, class judgment, accepted by the Lead's tier above in the factory's build and by the person's report in use); the checks held against their targets (TP2 here, T12.1 in part three; judgment). **Direction of error.** The critic's question on extra tests goes from a remark to a return. Its error loses a test that alone catches a fault. Held by: `join` names the place, every assert moves with the test, and the tester keeps a test whose assert has no place (T11.3). Adversarial inputs: three values of three classes, all red by one cause (all stay, one test); two bodies alike but for a value (one body, two parameters); a `join` across levels (`keep`); a `join` that puts an assert behind one that can stop the test (the placing rule); a project of one test per case (`keep`, the reason is the project's rule).

**project differs:** no soft assertion in the framework: T6.3 gives the other two forms; no parameters: the framework's own equivalent, as the page says today; a test per case or value wanted: it stands; no tests of its own: the join question is asked of the new tests alone; cases only, no autotests: the critic judges the cases. **free agent:** both stories missed behaviours a free agent or an ordinary request checked; item 7 answers that. Outside a story an agent gets the four pages. **harness:** texts and one data list; nothing reads a profile.

**otherwise:** a test that is neither `join` nor `keep` in the critic's eyes: `keep`, with the doubt said. Two values for which nobody could tell whether they are one class: both are taken, and that is said. An act whose overlap could not be shown: `unknown`, never passed.

## 2. Facts looked at before use

| claim | what the carrier says |
|---|---|
| the rule on placing asserts is there by half | holds: `test-code`, "Independent observations stay visible", names the soft form or separate tests; it lacks the order without a soft form, the junk read and the blocked record |
| "expected red never shares" stands once | **no, twice**: `test-code` ("never shares an instance with another") and `automate` ("joins no row or test body of another case"); both change |
| `test-design` clashes with the new form | no: "One invalid value per attempt ... with its own assertion ... such attempts may live in one case" agrees with it and stays |
| the story's own texts agree with the owner's word on one cause at several places | **no**: `story_test` says "shown by one red test", the moment `first_run` says "fold reds of one cause into one test"; T6.9 |
| the critic has no page on cases | holds: `free-stages.yaml`, `critic_start` lists `test-code`, `automate` |
| the person can compare the checks with the targets at the second stop | **no**: its `stop` list holds checks, assumptions, added_pages, delivery, findings, and no `targets` |
| surplus rows are copied tests | no: 35 and 15 are parameter rows, and an upper bound, for values of another class among them are not surplus; the bodies are 47 and 43 (the brief) |

## 3. The rulings

### Item 6. The form of a test

Ruling: surplus is a second value of a class already tried, or a second test body for the same setup and action; nothing else is surplus by its number. Every class is tried and an assert names its value: a **parameter** where setup and action must run again for it, **one more assert** where one setup serves many. A value of another class stays, also when one cause turns all of them red. The placing of asserts has one home, whole. No text here aims at a number of tests.

**T6.1** `craft/test-code.md`, the values a test takes. Old: "each invalid value is its own parameter, named by its id, with the rest valid; several values through one setup and action are one parametrised test, as above." New: "each invalid value goes in alone, with the rest valid; every equivalence class is tried, but none by a test body of its own: what counts is the assert that names the value. Values are parameters of one test where setup and action must run again for each, and further asserts of one test where one setup serves them all; then the state is read again after each and put back when a value was let in, and the asserts are placed as above, so that one red value hides no other. A value of another class is never surplus, also when one cause turns all of them red: where a field makes 1 of every invalid value, a negative number, zero and a text are three parameters of one test. A second value of a class already tried is surplus, unless the code or a look shows that the product treats it apart: then it is a class of its own. Where you could not tell whether two values are one class, take both and say so. Where the person or the project wants more values, or a test for each, it is so."

**T6.2** same page, bullet "One setup and action is one parametrised test". Old: "a case expected red never shares an instance with another; no near-copy, second helper or second fixture: extend the existing one." New: "a case expected red shares a test by the rule on placing asserts, below; no test body is repeated: another value is a parameter or one more assert; no near-copy, second helper or second fixture: extend the existing one."

**T6.3** same page. Old: "Independent observations stay visible: a soft (non-stopping) assertion or separate tests, so one red hides no other; dependent steps stop the chain at a failed prerequisite with its primary diagnostic." New: "Asserts are placed so that none blocks another. Dependent steps stop the chain at a failed prerequisite with its primary diagnostic. Independent asserts take the framework's own non-stopping (soft) form; where it has none, they stand before the one that can stop the test, or all are tried and the failing ones named together at the end. A soft assert is never followed by a read that is junk once it has failed: what a later read rests on is asserted by the stopping form. What a red still keeps from being reached is recorded as blocked by it where the work keeps its results, with its assert in place, never as passed or failed. A case expected red joins others by the same rule: as a row it fails alone, in a shared body its assert is soft or stands last; it gets a test of its own only where its red would hide the rest all the same."  The rest of the bullet ("Case identifiers are recognisable ...") stays.

Judged anew: the old ban was right for one body with stopping asserts and wrong for a row, which fails alone; T6.3 says exactly that.

**T6.4** `craft/red-analysis.md`. Old: "Independent checks after the red are reordered or split so each can fail alone." New: "Independent checks after the red are placed so that each can fail alone, as the `test-code` page says of placing asserts."

**T6.5** `craft/automate.md`, How many tests, second bullet.
- Old: "and you find no wrong change that turns it red and leaves them all green." New: "and neither the code nor a look shows a wrong change that turns it red and leaves them all green; one that can only be imagined saves no test."
- Old: "can break alone, and you name how." New: "can break alone, and you name where the code or a look shows it."
- Old: "One that is not extra but shares its setup and action with another may join it, as a row or as further asserts; a case expected red joins no row or test body of another case." New: "One that is not extra but shares its setup and action with another joins it, as a row or as further asserts; before you write a new test, ask whether it can be a step or an assert of another, a parameter of one, or part of an existing one, and say why when it cannot. How values and asserts are laid out in it, one expected red among them, is on the `test-code` page."

- Old: "The same expected result is not enough to call it extra: another edge of the same range," New: "The same expected result is not enough to call it extra, nor is one cause that turns both red: a value of another equivalence class is never extra, as a parameter of the same test; another edge of the same range,"
- Old: "One more entry point, role, state or value gets a test of its own only where". New: "One more entry point, role or state gets a test of its own only where".

"Could not tell ...: then one test for it" stays, so a project whose code cannot be read keeps its test.

**T6.6** same page, One cause, one red. Old: the sentence from "Another stays where it has" to "would leave broken." New: "Another stays when it stands at another place or another way in that can stay broken after the first is mended (one wrong caption on buttons of several pages is checked on each), and you name that place; this is rare. At the same place and way in, the values of other equivalence classes stay as parameters of the one test, red together; a second value of one class, or a second test body, does not stay. A test that falls on this cause before an assert of its own is no second red: it waits for the fix."

**T6.7** self-checks and the criterion.
- `test-code`, How checked. Old: "and no wrong change turns it red alone? Is there a second red of one cause with no reason to stay?" New: "and neither the code nor a look shows a wrong change that turns it red alone? Does a test repeat the body of another with a different value? Can an assert stop the test before an independent one is reached? Is there a second red of one cause at the same place and way in that is neither another place nor a value of another class?"
- `automate`, How checked. Old: "so that some wrong change turns it red and leaves them green, and does one cause hold one red, or is it said why a second stays?" New: "so that a wrong change the code or a look shows turns it red and leaves them green, could it join none of them, and does one cause hold one red, or is the other place, way in or class of values named where a second stays?"
- `data/craft-pages.yaml`, page `automate`, second criterion. Old: "and no wrong change turns it red alone, and so is a second red of one cause with no reason to stay: name the tests that already assert it". New: "and neither the code nor a look shows a wrong change that turns it red alone, and so is a second test body for the same setup and action, and a second value of an equivalence class already tried: name the tests that already assert it; a parameter whose value is of another class, an edge of a range among them, is no finding, also when one cause turns all of them red".
- same file, page `test-code`, one criterion more: "an independent assert behind one that can stop the test, or a soft assert before a read that is junk once it has failed, is a finding".
- The blocks under How checked are made anew by `go -C factory test ./tools/pages_check -run ^TestShippedIndex$ -args -write-how-checked`.

**T6.8** `story_plan`. Step 4. Old: "and where it stands, is a `findings` row with `files`." New: "and where it stands, is a `findings` row with `files`; so is each lower test of the project that already holds a rule of this story, with the rule: what it shows needs no new test. That the project has no tests of its own is said in one row." Step 5. Old: "How many tests there are is the tester's to decide." New: "Name the classes of values and the outcomes that matter, never rows or a number of tests: that is the tester's to decide, unless the person or the project sets it."

**T6.9** `story_test`. Second bullet, old: "or why no test can." New: "or why there is none: no test can, a test of the project holds it already, or one look was enough by the page on automation. A requirement on an assumption the person was shown gets its test like any other; for one you add yourself, write an `Open question:` row beside its case, and its test too when nobody can be asked." Fourth bullet, old: "shown by one red test, or by its evidence". New: "shown by one red test, and one more only at another place or way in that can stay broken after the first is mended, or by its evidence". Moment `first_run`, old: "fold reds of one cause into one test." New: "fold reds of one cause into one test, values of other classes as its parameters, but for one at another place or way in, as the page on automation says."

**T6.10** `craft/test-design.md`, Equivalence classes, Rule, add after "when a Then differs, split it.": " The same refusal alone does not make one class: a negative number, zero and a text are three, for the product can treat each apart, also when one fault lets all of them in." (Without it the page's "the same Then holds for both" could be read as one class for all that is refused.)

**T6.11** `craft/test-code.md`. Old: "Avoid comparing two empty values and a copied helper." New: "Avoid comparing two empty values, or two masked ones (read the value where it stands whole, or assert what the write did), and a copied helper. A count taken by a matching text counts everything that repeats the word: count through the element's own locator." (Two marks of the old critic of autotests that no page held: the recon file, last section.)

For the free request: the four pages alone. It writes no second body and no second value of a class, and its checker names those and hidden asserts. Its rows in `assignments.yaml` are untouched.

### Item 11. The critic optimises

Ruling: the question `join` or `keep` is asked twice: by the tester before the first line of a test, where it costs a few lines, and by the critic of the finished tests. No new section and no list of verdicts: the two words stand in a `findings` row.

**T11.1** `critic`, question 2, new whole: "2. Are the new tests and cases as few and as well built as they can be? Read what the asserts prove, in `links` and in the file, and lay the new tests and the project's own of the same area side by side by setup and action. Of each new test ask: can it be a step or an assert of another, a parameter of one, or part of an existing one? Answer `join`, with the place, or `keep`, with the reason: another setup or level, a red line that could no longer tell what broke, a place or way in that the code or a look shows can break alone (never one that can only be imagined), the project's own rule. A second body for the same setup and action is `join`, and so is a second value of an equivalence class already tried. A value of another class (the edges of a range are classes of their own) is `keep`, as a parameter of the one test, also when one cause turns all of them red. A second red of one cause is `keep` at another place or way in that can stay broken after the first is mended; a test that waits behind a bug is `keep`. Can an assert stop the test before an independent one is reached, or is a soft one followed by a read that is junk once it has failed? Then the cases, by the page they were written by: does each step follow from the state before it, has each precondition its giver and each expected result its source and something to see, do two cases differ only in a value? One `findings` row holds the answer for each new test, a few words each. A second value of a class already tried is no gap when it is missing; a class nobody tried is one, and so is a value the check names that no parameter or assert takes."

**T11.2** `critic`, paragraph on `send_back`. Old: "or when something the plan or a requirement asked for is missing and the tester can still make it: there is one return, and taste is not worth it." New: "when a test repeats a body or proves nothing others do not, when an assert hides another, or when something the plan or a requirement asked for is missing and the tester can still make it: there is one return, and taste is not worth it. Put every `join` into one finding, each with its place; one that would only save upkeep goes back when something else goes back too." Its aim line ("or a new test that adds nothing") stays.

**T11.3** `part_check_return`, add after "Never make a test check less than its source asks.": " When a test joins another, each of its asserts goes with it, placed so that none blocks another; run the joined test, give the links to it, then end the old row. An assert that finds no place there keeps its test: say so."

**T11.4** moment `first_case`, add after "open the project's rules and the shared parts its tests use before the first line.": " Lay the checks and the project's own tests side by side by setup and action, and for each test you mean to write ask whether it can be a step or an assert of another, a parameter of one, or part of an existing one." And old: "and the command that runs it, or that no test is to be written;". New: "the command that runs it, and the tests you will write, a line each with the expected results it proves and why it joins no other; or that no test is to be written;".

**T11.5** `data/free-stages.yaml`, checker `critic`, `critic_start`: `"pages":["test-case","test-code","automate"]`. The page is about 17 thousand bytes, paid on each of the critic's turns; the alternative, three questions with no page, breaks "the critic judges by that same page".

What was taken from the old critics (the recon file's table):

| old rule | here |
|---|---|
| merge candidates; a new test where one can be extended; the same setup not parametrised | T11.1, T11.4, T6.5 |
| several inputs of one requirement are one case | T6.1, T6.2; `test-case` says it of cases already |
| independent assert behind one that stops; recorded as blocked; a junk read behind a soft check | T6.3, T11.1; item 5 of part one |
| seed the defect, asked of the plan; every requirement a row; a row with no hypothesis; a limit with no row at it and beyond | T12.1, part three |
| a case: reachable steps, preconditions, observable and sourced results | T11.1, T11.5 |
| red line names the result; assert stricter than the requirement; refusal that does not tell its cause | stand in `test-code`, unchanged |
| forms with ids and hashes, roll calls, round counters, a critic at every step | not taken |

### Item 7. What the plan did not see

Why the first three were lost: "twice or two at once" is asked of the changed act alone, and checkout is a later one; "in another state" does not say a state changed elsewhere while the place is open; an act left for a detour is named nowhere. The five of the recon file:

| behaviour | cause | answered by |
|---|---|---|
| two moves of the guest's cart at once | a target weakened when it became a check; the overlap was not shown | T7.2, T7.4, T12.1 |
| a free book ordered | extremes taken of the entered field, not of the data the feature reads | T7.1, T7.3 |
| a book added while the order is being placed | "while" became "before" | T7.2 |
| the line grows past the limit by adding again | the limit tried on one request, not on what adds up | T7.1, T7.3 |
| checkout says how many copies are left | the expected result asks less than the person needs | T7.2 |

**T7.1** `story_plan`, step 2. Old: the sentence from "The same place in another state" to "are targets too." New: "Targets too are: the same place in another state, one that changed elsewhere while it stood open among them; the changed act, and each later act that takes its result and writes data of its own, done twice and two at once; an act left in the middle for something it asks for, and taken up again after it; the extremes of the data the feature reads, not only of what a person enters; and a limit reached by what adds up over several acts, not only by one."

**T7.2** `story_plan`, step 5, add after "each one observable thing with a source.": " A check asks no less than its target and its requirement: \"while\" and \"at once\" stay so and never become \"before\" or \"twice\", and one you make weaker is a `findings` row with why. Where a person is refused or warned, ask what they need to know to go on (the reason, the limit, what is left): with no source for it, it is an assumption or a question, not left out."

**T7.3** `craft/test-design.md`, reworded at the root. The owner's supposition holds by the text: the rule speaks of a class, but every concrete word of it is of a field someone fills. The principle now: classes are drawn for every datum the behaviour depends on, entered or not, and each ordered class has its edges.
- Outcome. Old: "each class the story touches has an example or is set aside with a reason;". New: "for each datum the behaviour depends on, entered or not, each class the story touches has an example or is set aside with a reason;"
- Equivalence classes, Pays. Old: "Pays when inputs or outputs fall into groups the product treats alike:". New: "Pays when any datum the behaviour depends on falls into groups the product treats alike, whether a person enters it, it is read from a store or another service, is computed, adds up over several acts, or is a count or a time; the outputs too:". Rule, old: "Rule: one example per class that behaves differently,". New: "Rule: name the data the behaviour depends on first, those nobody enters here among them, then the classes of each; one example per class that behaves differently,". Mistake, old: "classes drawn from the field's name, not from the outcome." New: "classes drawn only for what is entered on the screen; classes drawn from a name, not from the outcome." (T6.10 stands in the same Rule.)
- Boundary values, Pays. Old: "a size, a position in a list." New: "a size, a position in a list, wherever the value comes from." Rule, old: "Edges and refusals are chosen by meaning and risk, not every edge of every field." New: "Zero, empty and the largest are edges of a value that is stored, computed or added up as much as of one that is entered; a limit on what adds up is reached by several acts, not only by one. Edges and refusals are chosen by meaning and risk, not every edge of every datum." Hidden edges, old: "the field's data type (the largest number it holds,". New: "the type the value is kept in (the largest number it holds,". Mistake, old: "edges on an unordered field; one fixed list of values for every field." New: "edges on data with no order; edges only of what is entered; one fixed list of values for every datum."
- Where bugs hide. Old: "Edges of input: the field's limits and the classes its type allows:". New: "Edges of the data: the limits and the classes the type allows, of what is entered and of what is only read or adds up (a stored amount of zero, a record with an empty name, none or very many of a thing, a total past its limit after several acts). For what is entered:"
- Concurrent and repeated actions, Rule, add after "at the API and not only through the button.": " A requirement that says \"while\" is checked with the two acts overlapping, and the proof shows that they did; one after the other is another check."
- Examples, a new line after "Boundary values.": "- Data nobody enters. Weak: \"the form has one number, seats, so its edges are the edges.\" Good: \"The booking also depends on the event's price and on its free seats, both only read here. Price: 0 (a free event, booked through to the end), the smallest and the largest the store can hold. Free seats: 0, 1, and exactly as many as are booked. A member may hold 8 seats of one event: 5, then 3, then 1 more.\"" The last sentence adds a rule to the made-up form, so its opening gains "at most 8 seats of one event a member," after "1 to 8 seats per booking,".
- How checked, self-check, a new second question: "Are the classes and edges drawn for every datum the behaviour depends on, what is read, computed or adds up included, and not only for what is entered?" `data/craft-pages.yaml`, page `test-design`, one criterion more after the first: "the data the behaviour depends on are named, entered or not, and each has its classes and, where it is ordered, its edges; a plan that draws them only for what is entered is a finding". The generated block is made anew as in T6.7.

By a search for edges and boundaries, `check-selection`, `requirements`, `exploration`, `deep-look` and `manual-pass` tie none of them to fields: they stay.

**T7.4** `story_test`, Part one, add after "a new expected result at the end of `then`, with its place in `proves`." (T3.3 of part one): " A check that says \"while\" or \"at once\" is done with the acts overlapping, and its proof shows it; when you could not make them overlap, it is `unknown`."

General words for any product; none names this one. The tester has no `test-design` page, so T7.4 repeats its point for the one who does it.

### Item 12. The plan has no second reader

Ruled (the brief, fourth addition): a critic of the plan stands before the person's second stop. It is written whole in part three, `forge/specs/20261228-story-rework-spec-3.md`.

## 4. The critic at the end keeps one question on the plan

**TP2**, `critic`, question 4, add after "whatever tool makes them?": " Does each check still ask what its target and its requirement asked, or did a word get weaker on the way (\"while\" to \"before\", \"at once\" to \"twice\")? The rows that begin `Plan changed:` were shown to nobody: does the reason of each hold, and is what was ended or narrowed still checked? With no row that begins `The plan was read a second time:`, write a finding that the second reading has no end." +0.03 to 0.1 USD, estimate. It is asked after the testing on purpose: the tester may weaken a check too.

## 5. Price of these items

Estimates, not verified, USD a story: item 6 -0.2 to 0 (31 tests fewer went with a slightly lower price, measured, one pair; no number is aimed at); item 7 +0.15 to 0.35 (more targets, real overlap); item 11 +0.1 to 0.25 (the page on cases in the critic's context, a line a test, joins made in the return, less by T11.4); item 12 in part three. The sum with part one stands there, item 10.

## 6. Where it is built

No new node. The texts go to the nodes of part one, whose `owns` hold these files:
- **R1**: T6.1 to T6.7, T6.10, T6.11, T7.3 (`craft/test-code.md`, `automate.md`, `red-analysis.md`, `test-design.md`, `data/craft-pages.yaml`)
- **R2**: T6.8, T6.9, T7.1, T7.2, T7.4, T11.1 to T11.5, TP2 (`data/assignments.yaml`, `data/free-stages.yaml`)

`test:` R1 `go -C factory test ./tools/pages_check` (fresh blocks, the criteria on the page). R2 `go -C factory test ./tools/free ./tools/rows -run "TestShipped|Story|Brief"` (a shipped story walks with the critic's third page; each step names only sections it may write). No test pins a wording.

**Need a live run:** all of it. To read there: test bodies and rows by places; the critic's `join` and `keep` against the reader's own count; asserts hidden behind a red; the five behaviours and the first three, each with its target, check and result; the proof of an overlap.

## 7. Readers, edges, trail

**Readers.** `red-analysis.md`, `test-design.md`: the page feed and `pages_check`, by name and headings: unchanged. `free-stages.yaml`: `rows` stages reader, `tools/free` (hand-out of core pages), their tests: the list of one moment grows by a shipped page; the builder looks for a test that pins the critic's pages (`flow_test.go` uses made-up rows). `assignments.yaml`, `craft-pages.yaml`, `automate.md`, `test-code.md`: part one, section 6. `craft/check-selection.md`: "one check at the lowest level, expected red" speaks of planning and stays.

**Who else orders the same act.** Merging: `levels` (merge candidates), `test-case` (cases one branch apart), `test-code` (extend before new): all to the author and in the same direction. Folding reds: `first_run`, `story_test`, `automate`, `red-analysis` ("how many of its tests stay is on the `automate` page"): brought in line by T6.6 and T6.9. Taking a test out of the run: `test-code` on masking asks where its asserts went; T11.3 answers.

**Edges.** Z5: one red value beside green ones: soft form, or all tried and named, or a row. A value let in by a fault spoils the next: the state is put back (T6.1). A joined test whose old results stand: the old row is ended, its results fall with their proof, the joined test is run. A project that wants a test per case: `keep`. A story with no data but what is entered: T7.3 asks to name the data, and that is the answer.

**States.** `links` of a test that joined: new place or, for an assert with no place, the old. A record begun before this change: its critic gets the new text and answers `join` or `keep` for the tests it finds; nothing in the record is needed for it.

**Trail.** Read whole for this part: the recon file, the pages `test-code`, `automate`, `red-analysis`, `test-design`, `test-case`, the rows `story_plan`, `story_test`, `critic`, `part_check_return`, `first_case`, `first_run`, the stage rows of `free-stages.yaml`. In part: `levels`, the criteria in `craft-pages.yaml`. By search: the old rubric's dimension 6. Not opened: the old agents' files, the records of the passes for the five behaviours (the recon file is the source). No shell: no test was run.
