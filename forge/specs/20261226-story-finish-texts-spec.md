# Story finish, texts: the deep look in `product` (node A) and three text fixes (node B)

Cards L-359JGZ (A) and L-673CWD (B). Brief: `forge/specs/20261226-story-finish-texts-brief.md`. Draft of t-11113PEF, not yet accepted.
designer: this file. Память: not searched: cloud host.

One builder, one dispatch, two commits: A, then B. Both write the `product` row of `factory/data/assignments.yaml` and the same golden. No Go code outside one test file.

owns: `factory/data/assignments.yaml`, `factory/craft/report.md`, `factory/craft/bug.md`, `factory/craft/red-analysis.md`, `factory/craft/exploration.md`, `factory/tools/free/story_brief_test.go`, `factory/tools/free/testdata/story/golden.json`, `forge/FACTORY.md`
non-goals: `stages.yaml` and any other data file, any non-test Go file, the critic, stops, the `tests` launch, a new record section or field.

How to read an edit: OLD is copied from the file without JSON escapes; NEW stands in its place; the rest of the row or line does not change. In `assignments.yaml` a `"` inside a text is written `\"`.

Plan review: `forge/specs/reviews/20261226-story-finish-texts-plan-review.md`, verdict blocker (its F1, F2, F3, F12). Its fixes F1 to F12 are applied in this revision by the Lead, with its replacement texts word for word.

## 0. What the brief did not know

1. **Card 18 was asked, but at the end.** The brief says nobody was asked about RED-11 of story 2. `measure/runs/20261225-story-thin-2/questions.md`, last row of pass2-story-2, holds it as open question 2: "the badge in a second tab stays stale until reload". It was asked after the report, too late to become a bug. So cases 1 and 3 are one failure met twice, and fix 1 carries most of fix 3.
2. **The strongest text that sends a question to the end is not in the brief's list.** The shared row `part_ask` says "A question nothing rests on is not asked now: it goes into %(road_open)s", and line 1 of `part_road_story` sends it to a `findings` row. It is fixed here.
3. **`part_ask` reaches a brief only in live** (`run.go::brief`: `if r.live`). `part_ask_bug` reaches live and comparison, not night (`story_brief.go::storyText`). In the measured pass (comparison) the only words on asking were `part_ask_bug`, and they covered only "something on the product". So the home of the rule is `part_ask_bug`.
4. **The rule against internal ids already stands** on `report.md` ("No factory word, internal id or machine state"; "no internal names"), and was broken. The samples of the same page show "(requirement 4, check C-9)", and the default form of `bug.md` shows "R-4", "run r-7", "q-9". The samples taught the breach, so they are part of the fix.
5. **The unknown of the dispatch, answered: yes, the page is there.** `record.go::craftFiles` copies every page of the craft index into the request's `pages/` when the request is opened, whatever a row's `craft` cell says. A page named only in a performer's text is in the folder.

## 1. Frame

**Invariants touched** (headings of `factory/RULES.md`), each with its change check, all in the DoD:

| invariant | how it is kept | check |
|---|---|---|
| Universality: every form is a default | ids of the project, and ids its form asks for, stay (B2) | the two sentences of B2 say it |
| Every choice has an otherwise | section 5 | read by the critic |
| One action, one way | the page name comes from the one row `free_plan`, slot `test_page`; one home per rule | the test line of A |
| Every field produced has a reader | `kind` `look` is read by the report's text (A3) | `TestStoryGolden`, report |
| Text shown to a person; no wording checked by code | no detector is added; the self-check and a later critic judge it | none by code |
| Text is added tersely | word table, section 7 | the Lead's `wc` |
| Refusals and doors | no brief names a command that its mode lacks: night has no `--bug` | `TestStoryBriefParts` |

**Checks added or altered:** none in code. The rules here are judgment (P27), owned by the stage's performer and accepted by whoever reads the work after him.

**variety walk.** The numbered axes are met as in part S2: 1 to 4, 7, 12 the performer's; 5 an unread source, unchanged; 6 and 10 the form of a document and of a question: the project's form wins; 8 no harness is named; 9, 11, 13 unchanged. Nothing narrows. The numbers are taken from the walk in `20261224-story-flow-part-S2.md`; I did not find the numbered list itself.

**project differs:** the texts fix no path, format or limit a project holds. A project's bug or report form, its requirement numbers and its way to name a build are followed: found by the performer, or given by the person's word. The page `deep-look` already takes "a list of such ways the project keeps" as its practice.
**free agent:** no, the factory does not do this worse than a free agent. A free agent asks when it meets something and writes in the reader's words; today's texts hold the story back from both. The free request gains the page edits (B2, B3) and loses nothing: its brief bytes do not change.
**Unknown harness (W-662LOQ):** works; no text here names a harness, a tool of one or a profile.

**Direction of error.** The deep look may cost more or find what is no fault. It files no bug: what it sees is a look, a question or a hand-over. Asking at once may ask one question too many; `questions-to-person` rules that asking more is no defect and missing a bug is. A project id cut from a report by mistake is the harm of B2; the sentence names the exception.

## 2. Node A: the deep look in `product`

**One home for the page's name: the performer's text, through `%(test_page)s`.** The rows `plan` and `tests` do it so, and `storyOwn` fills the slot for any stage whose text has it, so no code. The `craft` cell is not changed: a second name there would have to be kept equal to `free-stages.yaml` by hand and would print the page's outcome again.

**The page works without code, and no separate launch is needed.** S1-10 as written costs about 40 code lines (its own estimate) and one more launch, whose floor is paid in every story; it also stands before the gate of `reds`, after the plan, where eight of the ten losses of the pass have already happened. It stays a later node.

**How deep.** First every target gets its first look (part_scope, "Breadth first"). Then the page is used on the `main` targets and on the later acts that take what the change made. From the page the stage takes its way of looking (hypothesis, control, one change at a time) and its list "Where bugs hide in a live flow", two at once and a failing request first. It goes on only where a look shows something odd. Everything else stays for the checks.

### A1. `assignments.yaml`, `performer` / `product`

OLD:
> take a first look as a user would, a row per look as you make it; a breach no test can show becomes a finding,

NEW:
> take a first look as a user would. When every target has had its first look, read `%(task)s/pages/%(test_page)s.md` and break by it each `main` target and each later act that takes what the change made and writes data of its own (such an act is a target you add): a request that fails and, where it writes, two at once; another place the page lists only where a look or the story's risk points to it. The rest is left to the checks, whatever the shares below say. Each look is one `findings` row with `kind` `look`, added as you make it: what you did, what must hold and by which source, what you saw; one that found nothing says what was tried. A breach no test can show becomes a finding,

In the same row, after the words OLD:
> and a `findings` row about `product`, outcome `unavailable`, with what you tried.

add:
> Then no target is broken: its `not_looked` says why, and the look stays for the plan.

### A1b. `assignments.yaml`, `performer` / `plan` (plan review F1)

A look that shows a breach a test can show (two orders at once, both saved) would end as a `look` row that neither the planner nor `reds` is told to take. After the words "name the regression the change could break." add:
> A product look (a `findings` row of `kind` `look`) that shows a breach or something odd gets a check.

A look that found nothing gets none; an odd one gets a check whose expectation may be `none`; with no stand there are no such rows. The cost node edits another sentence of this row after this node (LD-4).

### A2. `assignments.yaml`, `part_account` / `product`

OLD: `A first look is enough at this stage; for a target you leave to the checks`
NEW: `A first look is enough for a target you do not break; for a target you leave to the checks`

### A3. `assignments.yaml`, `performer` / `report` (the reader of `kind` `look`)

After OLD: "in the plan stage's account `looks` counts planned checks, not looks made."
add:
> The `findings` rows with `kind` `look` are the looks made: those no requirement asked for go into the answer, each with what it found, as the report page says.

`report.md` keeps the rule itself ("Show everything looked at beyond the requirements, whole, in two groups"): it already asks for each place, its answer, and what a look that found nothing tried. The deep look falls into its first group, before the plan.

### A4. `factory/craft/exploration.md`, last Craft line

OLD: `A place that needs depth is handed or asked with what you saw, never dug into here.`
NEW: `A place that needs depth is handed or asked with what you saw, or left for a deep look where your stage makes one; it is never dug into in this look.`

Reason: `product` now holds both pages, and this line alone would forbid the second.

### A5. `forge/FACTORY.md` (owner's document, Russian)

- Section 9, `Стадия 2`. OLD: `исполнитель сам неглубоко осматривает продукт.` NEW: `исполнитель сам неглубоко осматривает продукт, затем ломает главные места и действия, которые берут результат изменения, по странице deep-look; отдельного запуска для этого нет.`
- Section 3, table row 2. OLD: `неглубоко смотрит за пределы требований` NEW: `смотрит за пределы требований: всё неглубоко, главные места глубже`

### What the gate reads

Nothing new. G2 asks for `runs` and `evidence` as today; `targetGate` reads the account of the first stage's list as today. A target the performer added is not checked by code; the plan's own `part_account` tells the planner it is on his list too. That is how an act broken here gets a check.

### The stub row `explore` / `reds`

Kept idle, beside the idle `cases` and `critic` rows. No code reads it: a search for `"explore"|\bexplore\b` in `factory/` gives 2 hits, the row itself and an ordinary verb in `deep-look.md`. It reaches no brief, so it costs a run nothing, and S1-10 is redrafted before it is built.

### Edges of A

| edge | behaviour | invariant |
|---|---|---|
| no stand reachable | the empty words `no_runs` and `no_evidence` as today; no target is broken; each `not_looked` gives the reason; the plan keeps the look ("With no stand the look stays in the plan") | no invented look, and the stage closes |
| a stand that others use, where breaking needs a write or a stop | `part_safety` holds: the act waits for the person's word; a broken answer set on the tester's own side is free | a ban is not passed by the page |
| nothing a person sees (an API, a command) | the same looks through the call or the command: the page says "the button you press or the call you make" | the deep look does not depend on a screen |
| the page absent from a package | `craftFiles` refuses at the start with "restore the trusted package"; a `test_page` that names no page is refused by the walk test (`walk_test.go`, "test page outside the index") | no brief names a missing page (`TestStoryBriefParts`) |
| no list of targets | `%(scope)s` is empty; the performer takes the changed act and what uses it from the requirements | the look is still owed |
| a stage cut in the middle | rows were added as made; `part_cut` has the next worker keep them | no look is lost |

## 3. Node B

### B1. A question is asked at the stage that meets it

**Home:** `part_ask_bug`, the one text on asking that both a live and a comparison brief carry.

**B1-1. `part_ask_bug`, the whole text.** OLD: the row's whole text ("When you see something on the product and no source says ... if one follows."). NEW:
> A question no part of your work stops for is asked at the stage that meets it, never kept for the end: something seen on the product that no source calls right or wrong, a failure whose cause you cannot establish, a silence of the sources, a fact only the person has. Look first whether the person has already said it (the knowledge in this brief, the record's questions and answers). If not, write the question, with the answers you foresee, to a file under `.light-factory/free/%(task_id)s/evidence/` and run: factory free ask --task %(task_id)s --bug --blocks "<what rests on it>" --file <file>. Nothing waits for the answer: go on, and record what you saw as a finding. At the report stage no later step would take a reply in: there it goes into `questions_open` of `save.json`. A question may get no reply, one or several; what comes stands in a later brief, if one follows.

**B1-2. `part_ask`, with line 1 of both road rows.** The opposite words move from the shared text into the free road's line, so the free brief keeps its bytes.
- `part_ask`, OLD: `then end. A question nothing rests on is not asked now: it goes into %(road_open)s. Offer` NEW: `then end. %(road_open)s. Offer`
- `part_road_free`, line 1: put `A question nothing rests on is not asked now: it goes into ` before its present first words (`` `questions_open` of your record file ``); the rest of the line stands.
- `part_road_story`, line 1, the whole line. NEW:
> A question no part of your work stops for is asked at once too, by the words on it above (at the report stage it goes into `questions_open` of `save.json`), and the person gets what is still open as one list when the work is finished

`road_open` is used by `part_ask` alone (read in `assignments.yaml`).

**B1-3. `part_story`.** OLD:
> what it sends to `questions_open` is, before the report stage, a `findings` row with `kind` `question`.

NEW:
> what it sends to `questions_open` is, before the report stage, a question you ask at once, or, where this brief names no command to ask with, a `findings` row with `kind` `question`, its text ready to ask.

The second half is night: neither `part_ask` nor `part_ask_bug` is in that brief. The report still picks such rows up, and every question with no answer (`part_save_story`, line 10, unchanged).

**B1-4. `performer` / `product`.** OLD: from `When the product names none and the person is to be asked how this project names a build,` to `Do not wait for the answer.` NEW:
> When the product names none, and no knowledge row says how this project names a build or that the person was asked, ask them now, not at the report, and leave a `findings` row with `kind` `learned`: that the way is not known yet, with what was tried, its source and its scope `stand:<name>`, and that the person is asked or, when nobody can be asked, that nobody was asked yet.

It says "not at the report" because the shared `part_build`, in the same brief, gives the question to the report's stage. `part_build` keeps its words: they are right on the free road, and the story's report brief does not hold that part (`TestStoryBriefParts`: `part_build` stands in `product`, `tests` and `reds` alone), so the question is not asked twice.

**B1-5. `part_bug_words`, line 1.** OLD: `Asked about something seen on the product, nothing waits for this; go on. Show them:` NEW: `Asked (skip it when you have shown it or a list above holds it), nothing waits for this; go on. Show them:` (plan review F4: with LD-14 an open question of this kind is the common case, and at the end the same question stood under the list and under this line)

**What is kept:** in comparison `--bug` is recorded, holds nothing and is shown to the leading agent at the next hand-over; in night it is not offered; one with no reply is named in the report's brief ("asked, not answered") and goes into `questions_open`.

### B2. No number and no word of the factory in the report and the bug files

**Homes:** `report.md` for the report, `bug.md` for a bug. The stage `reds` writes the bug files and is not handed `report.md`, so each page says it for its own document. Both pages serve both roads.

**B2-1. `report.md`, second line under "Order, words and numbers".** OLD:
> No factory word, internal id or machine state stands where the person reads: a word they never learned (a state, a hash, a stage name) cannot decide anything for them.

NEW:
> No word, number or state of the factory stands where the person reads, for it decides nothing for them: no number the factory gave a requirement, a check or a row, no stage, record or critic, no path of the factory's folder but that of a file they are to open. Name the thing itself ("a cancelled booking leaves the list"); in a text you take over, put it in the number's place and change nothing else. A number of the project's own stands, and one its form asks for; a bug keeps its number of the report.

**B2-2. `report.md`, "Left with you".** OLD: `naming its requirement, its check, whether a test exists` NEW: `naming its requirement and its check in words, whether a test exists`

**B2-3. `report.md`, Examples.** Delete the numbers:
- "Good" verdict: `in 'My bookings' (requirement 4).` becomes `in 'My bookings'.`
- the left item: `Cancel with fewer than 24 hours left (requirement 4, check C-9).` becomes `Cancel with fewer than 24 hours left.`
- the not-proven line: `Requirement 7 (reminder email): not run,` becomes `Reminder email: not run,`
- the sample report: ` (requirement 1)`, ` (requirement 2)`, ` (requirement 3)` and ` (requirement 4)` go from the four rows of "What was checked" and from item 1 of "Not checked, and left with you".

**B2-4. `report.md`, last paragraph.** OLD: `what no critic looked at` NEW: `what nobody but its maker checked`

**B2-5. `performer` / `report`.** OLD: `Say in one line that no critic has read this work when none has.` NEW:
> Say in one line what of this work nobody but its maker has checked: all of it, when the record shows no second reader.

It holds with and without a critic: with none it is all of the work; once a critic reads a stage, the line names the rest. It names no critic to the person.

**B2-6. `red-analysis.md`, "Cases found missing".** OLD: `The report marks your cases as made by you and not critiqued.` NEW: `The report names your cases as made by you, and as checked by nobody else when nobody has.` (the page serves both roads; on a checked free request the checkers read the cases)

**B2-7. `bug.md`, "Whatever the form, the bug carries".** OLD: `the requirement or check it breaks; severity and impact; the red test or why there is none.` NEW:
> the requirement it breaks, in its own words; severity and impact; the red test or why there is none. No number the factory gave a requirement, a check, a run or a row stands in it, no other word of the factory, and no path of its folder but that of the evidence; a bug keeps its number of the report, a number of the project's own stands, and so does one its form asks for.

**B2-8. `bug.md`, "Verify a filed bug's fix".** OLD: `the run and the evidence ids, and proposes` NEW: `the run's output and the evidence files, and proposes`. OLD: `The report gives both runs with their evidence ids,` NEW: `The report gives both runs with their evidence files,`

**B2-9. `bug.md`, Examples.**
- `Requirement: R-4 "the guests field takes 1 to 12"` becomes `Requirement: "the guests field takes 1 to 12" (booking rules, Guests)`
- `(same result on the build before this change; run r-7)` becomes `(same result on build 1.4.0, before this change)`
- `an error that the field takes 1 to 12 (R-4).` becomes `an error that the field takes 1 to 12.`
- `Person's answer: q-9` becomes `Person's answer: none yet`
- "Verifying a fix": `(run r-7 red on build 1.4.1, evidence e-12)` becomes `(red on build 1.4.1, evidence e-12)`; `(run r-19, evidence e-31)` becomes `(evidence e-31)`

### B3. A failure whose cause cannot be established is asked: "bug or not"

**Home:** `red-analysis.md`, "Read the red, then the truth": the line that tells the analyst to write `not established`, so it is met at the moment of writing it. The command to ask with is B1-1's.

OLD:
> say `not established: <why>` with the readings you tried.

NEW:
> say `not established: <why>` with the readings you tried, and, when the product was reached, ask the person "bug or not": what was seen and from which start, what you tried, what each answer makes of it. What a source or an answer of theirs already decides is cited, not asked; it settles whether this is a bug, never what caused it.

### Edges of B

| edge | behaviour | invariant |
|---|---|---|
| comparison, nobody answers | asked with `--bug`, nothing waits; unanswered ones are in the report's list | no question holds the work, none is lost |
| night | no command to ask with; a `findings` row of `kind` `question`; the report lists it | the brief names no `--bug` in night |
| a question met at the report stage | into `questions_open` of `save.json`; live asks the list before the request closes, comparison and night show it in the answer | never sent by `--bug`, where the reply would be "not taken in" |
| live, and work rests on the answer | `part_ask` as today: a plain ask, and the step ends | only a question the work can go on without changes its road |
| the reply comes after the asking stage ended | the next brief holds it (`bugReplies`) and that stage takes it in | as today |
| the project's bug form asks for requirement ids | the project's own number is given; where the project numbers none, the requirement's words; a factory number only when the form can take nothing else, with the words beside it | the project's form is followed |
| evidence stands only in the factory's folder | its path is given: a file to open | a claim keeps its witness |
| a bug of the record already holds a factory number | the report puts the thing in the number's place and changes nothing else; severity and claim stand | `part_save_story` line 1 keeps its meaning |
| a failure with no cause, and the person already said it | their words are cited; the bug is written or the red closed by them; the cause stays `not established` | not asked twice |
| a failure that never reached the product (a launch that broke) | no question of bug or not: it is the environment's or the test's, as the page says | the person is asked about the product alone |

## 4. The same or the opposite, elsewhere; and the free road

Searches by Grep; the control of each is the known place it also finds.

| fix | pattern, scope, hits | places left, and why |
|---|---|---|
| B1 | `no critic\|not critiqued\|critic has read\|what no critic\|report stage\|open question\|part_build\|questions_open\|kind` `question`, case-insensitive, `factory/`: 143 lines in 59 files, a broad net; I read the `assignments.yaml` hits whole. Control: `part_story` found | `part_build` and `part_answer_list`: right on the free road. `part_need` and `part_safety` name `questions_open`: B1-3 translates it. `questions-to-person.md` says the same as B1 ("Write it at once and go on"): no edit |
| B1-5 | `Asked about something seen\|nothing waits for this`, `factory/`: 5 (the row 1, `ask.go` 1, `story_rows_test.go` 3) | the new line keeps "nothing waits for this; go on. Show them:", which two of the test hits pin; the third is `ask`'s own print, unchanged |
| B2, numbers | `REQ-\|CHK-\|requirement [0-9]\|check C-\|R-[0-9]\|requirement id\|q-9\|run r-\|evidence/e-`, case-sensitive, `factory/craft/`: 32 (report 8, bug 10, others 14) | the 14 are on pages about the tester's own rows (plan, cases, red analysis), not a text for the person. `bug.md` and `exploration.md` "hold the requirement id" is a condition for calling it a bug, not a line of the file. `evidence/e-12` is a file's name |
| B2, critic | `critic`, case-insensitive, nine craft pages | "Where your work has a critic" blocks are generated and speak to the critic; `report.md` "What counts as proven" tells the writer how to count, and B2-1 rules the wording |
| B3 | `not established` in `red-analysis.md` | the page's line on a place where the sources are silent already says "a question for the person, never a bug": the same rule |

**Free request, per fix:**

| fix | same class there? | does its text change? |
|---|---|---|
| A | no: its plan and work already hold the page | no |
| B1 | no: one list at the end is that road's rule (`ask.go`, type `Q`, field `List`, W-733IMT), and `ask` refuses `--bug` there | no; the shared text is cut anew, the rendered bytes stay (`shared-free.json`) |
| B2 | yes: executor, checkers and `free_final` write by the same two pages | yes, by the pages; no brief row. `free_final` orders no critic line; `part_unmade` is read by the agent alone |
| B3 | yes: the executor analyses failures by the same page | yes, by the page; he asks "the way the request says" or through `questions_open` |

The difference of roads in B1 is a data row (`part_road_free`, `part_road_story`), which is a legal form of a real difference.

## 5. `otherwise:`

| choice | known cases | any other |
|---|---|---|
| ways to break a target | two at once, a failing request, the page's list | the page: "a start, never a list"; an invented way is a look like any other |
| what a look comes to | nothing found, odd, a breach | written in its own words in `text`; carried to the plan and the report |
| `kind` of a finding | `look`, `question`, `learned` | free text in the schema; kept as written |
| weight of a target | `main`, `ordinary` | the existing check of the list judges it; not changed |
| what may be asked | the four kinds of B1-1 | "A question no part of your work stops for" takes all the rest |
| mode of the run | live, comparison, night | any other mode counts as unattended (`unattended`: not live) and gets `part_ask_bug`, as today |
| the person's reply to "bug or not" | a bug, not a bug, decide later | their words reach the next brief whole, and that performer judges them |
| a project's own form | asks for ids, or uses words of the factory's | the project's form is followed (B2-1, B2-7) |
| who has checked the work | nobody, a critic for some stages | the line names what is left unchecked, whoever the reader was |

## 6. Forks

- **F1. How deep the look goes in `product`.** (a) Recommended, as drafted: main targets and the later acts, two ways first. (b) The whole page on every target: nearest to the free request's worker; dearest, on a stage that already cost 0.65 and 1.01 USD. (c) Only name the page and let the performer choose: cheapest, but the pass showed that a page handed with no order gave two stories different norms.
- **F2. The door for a question about no product sight (a silent source, the build's name).** (a) Recommended: `--bug` for every question the work can go on without; text only. Its cost: the record's `questions` row says `form` `bug` for them (no reader outside the record's own print, `record-schema.yaml`), and the refusal text in `ask.go` still speaks of "something seen on the product". (b) A neutral flag beside `--bug`: a clean name, about 10 code lines and tests (`estimate`). (c) A plain ask: in live it holds the next stage, and FACTORY.md section 4 says such questions do not stop the work.
- **F3. `part_done_led`** ("Say in your answer how the stages were run") puts the word "stages" into the chat, on both roads. (a) Recommended: leave it. It is the chat, not the report or a bug file, and F5 did not name it. (b) Reword it now; that changes the free road's pinned prints.

**Small choices closed by the designer:** the stub `explore` stays; `evidence/e-12` in the bug sample stays, as a file name; the examples of pages that are no text for the person stay; no detector of factory words is built (RULES, Text shown to a person: code checks no wording); no new self-check line on the pages, since the last self-check of `report.md` already asks it.

## 7. Sizes, tests, DoD

Code outside tests: 0 lines. Test code: about 4 nonblank lines (`estimate`). Net words per story brief, as the plan critic counted on the applied spec: `product` +183, `report` +115, the others +73. Pages: `report.md` +35, `bug.md` +30, `red-analysis.md` +40, `exploration.md` +15. The dear part of A is not its words: it is the page read once (75 lines; Lead: `wc -c factory/craft/deep-look.md`) and the looks themselves. What they add to the price of `product` is not known; the third pass (L-646CWD) measures it: items 1 and 4 change in the same pass, so the `product` line alone is compared with the second pass's 1.01 and 0.65 USD. What that pass can prove is limited: the two ways named first in A1 are the classes of cards 25 and 9 of the seeded project. They are ordinary testing ways, so one road holds, but finding those two cards again is weak proof of a general gain.

Tests, strongest first; no other test is owed:

- test: `story_brief_test.go::TestSharedParts`: the `part_ask` row's expected words become B1-2's story line; the free bytes in `shared-free.json` are **not** touched and stay green. It alone guards the free road.
- test: `story_brief_test.go::pagesFromTheRow`: for `r.led[1]` (`product`), with `test_page` swapped to `stand`, the text holds ``read `<rec.Rel>/pages/stand.md` and break``. The bare path would prove nothing: `stand` is in the row's `craft` cell and is printed anyway.
- test: `TestStoryBriefParts`, unchanged: `--bug` in live and comparison, not in night; every page a brief names is in the folder; no story text says "checker".
- test: `TestStoryGolden`: `testdata/story/golden.json` written anew for all six stages by a one-off script that is not kept; its diff holds only the words of this spec.
- test: `TestSaveForm` and `TestStorySectionsToWrite`, unchanged and green.

DoD:
- `go test ./tools/free ./tools/rows ./tools/pages_check` in `factory/` is green; the full set runs on CI.
- `git diff --stat` holds only the files of `owns`; `shared-free.json` and `tools/rows/testdata/briefs/golden.json` are not in it.
- `grep -c 'no critic has read' factory/data/assignments.yaml` prints 0; `grep -cE 'requirement [0-9]|check C-' factory/craft/report.md` prints 0; `grep -cE 'R-4|run r-|q-9' factory/craft/bug.md` prints 0. Control: each prints 1 or more at the base.
- No Cyrillic in the changed files of `factory/`: `git diff -U0 -- factory | LC_ALL=C.UTF-8 grep -cP '[\x{0400}-\x{04FF}]'` prints 0 (with no locale set the pattern fails). Control: `printf 'я\n' | LC_ALL=C.UTF-8 grep -cP '[\x{0400}-\x{04FF}]'` prints 1.
- `python -B forge/tools/universality.py` as CI runs it: no new token (the plan critic ran it on the applied spec: rc 0 with A3 as now worded, rc 1 before).
- The change checks of section 1 are named in the commit.

## 8. Readers

The Lead's list, `forge/specs/recon/20261226-story-finish-readers.md` (head fb293331), covers `assignments.yaml`: 20 files outside owns.

| reader | answer |
|---|---|
| `tools/rows/assignments.go`, `package.go` | unchanged: the row shape and the number of lines stay |
| `tools/free/ask.go` | unchanged: it reads `part_ask` lines and `part_bug_words` by number |
| `tools/free/story_brief_test.go` | changes: section 7 |
| `tools/free/story_test.go`, `brief_test.go`, `ceiling_test.go`, `run_test.go`, `state_test.go`; `tools/collect/collect_test.go`; `tools/exit_check/check_test.go`; `tools/rows/{assignments,free_stages,rows,walk_check}_test.go` | unchanged: they use the kinds, not the words; `TestFreeRowLines` pins the `free` row alone. Proof: the test run |
| `forge/mechanisms.json` | unchanged: it names the file; its rows on `test_page` speak of the free plan |
| `forge/universality-names.json` | unchanged: allowances by token. Its token "not critiqued" loses one place on a craft page |
| 2 drafts and 1 review under `forge/archive/` | unchanged: records |
| `stages.yaml`, `gate-rules.yaml`, `craft-pages.yaml` and the Go files of the list | n/a: this spec does not change them |

Not in the Lead's list, searched here:

| file | who reads it | answer |
|---|---|---|
| the four craft pages | pattern `craft/(report\|bug\|red-analysis\|deep-look\|questions-to-person\|exploration)\.md` over `factory/`, `forge/` top files, tests and tools, `.claude/`, `.github/`, `measure/tools/`: 19 hits in 4 files (`factory/RULES.md` 1, `craft-pages.yaml` 6, `owner-words.yaml` 8, `worklist.yaml` 4) | unchanged. RULES points at the lines of the delivery word, not edited. `craft-pages.yaml` holds the criteria of the generated blocks, not edited |
| the same pages, read as files | `record.go::craftFiles`; `tools/pages_check`; `next_test.go` (reads `report.md` from the record) | unchanged: headings, Outcome and How checked stay |
| `golden.json` of the story | `TestStoryGolden` | changes |
| `forge/FACTORY.md` | people, and factory sessions through BOOT | changes: A5 |

Blind spots: transitive: every story brief, through the golden. A built path: `pages/` + `%(test_page)s`, section 0 item 5. Pinned values: `Asked about something seen|prepare it for the report|Do not wait for the answer|no critic|not critiqued|When you see something on the product|A question nothing rests on|first look as a user|A first look is enough|before the report stage, a|as you make it|not established`, case-insensitive, over `factory/`, forge tools, tests, top files, `.claude/`, `measure/tools/`: 30 hits in 12 files. In factory tests' data they are the story golden (6, written anew) and `shared-free.json` (1, bytes kept); the hit in `tools/rows/rows.go` is a comment on gates ("no critic or stop is defined yet"), unchanged. Short stem: none. Prose out of scope: S1-10 in the later file stays as it is. Stale base: `estimate`; Lead: `git log fb293331..HEAD -- factory`.

## 9. Trail

Read whole: the brief, the readers file, the Lead's decisions, the analysis, the pass's `README.md` and `questions.md`, the judging, the lost-roots recon, `RULES.md`, `stages.yaml`, `free-stages.yaml`, `assignments.yaml`, the pages `deep-look`, `exploration`, `questions-to-person`, `report`, `bug`, `red-analysis`, `S1-later`, and in `tools/free`: `story_brief.go`, `story_brief_test.go`, `story_rows.go`, `story_gate.go`, `record.go`, `ask.go`; `rows/assignments_test.go`. In part: `FACTORY.md` sections 3 to 10, `brief.go`, `run.go`, `record/fields.go::about`, `gate-rules.yaml` (G2, G5, T4), `record-schema.yaml`.

Not read: the two stories' records and reports themselves (the carriers above speak for them); the goldens; the owner's words behind W-733IMT, W-794CWD, W-834CWD and W-835CWD, cited by id from the brief and from code. Nothing was run: no shell. Every size marked `estimate` waits for the Lead's command.
