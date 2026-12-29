# No words registry in the release, no record cited in a general file

task: t-11499ZSB, designer. Carries out the Architect's ruling of 28.12.2026, points 1 to 5 (`forge/specs/reviews/20261228-architect-queue-6.md`, "Corrections, 28.12.2026, later the same day"; D-174SKE on W-916SKE).
Память: мои слова; реестр слов / forge-words; cites no record -- found: W-916SKE, D-172SKE, D-174SKE, L-722SKE, W-101 (from the brief; the search was the Lead's).

Ruled by the Lead, 29.12.2026, until the owner's word: F1 (a), F2 (a), F3 (a) (no installed project holds a word of its own that names a shipped record: 1.0.0 is not out), F4 (a), N5 after the release. N1's rows R and P are compared with their records by the critic of this spec, before the build, not by the builder alone.
Critic t-11502ZSB (`forge/specs/reviews/20261229-no-words-registry-spec-review.md`, blocker by four texts): all its texts are put in, 29.12.2026. The ids in tests leave with N2 and N3 as drafted: the ruling's point 2 covers them.

## 1. What changes

A person who installs the forge meets no `W-` or `D-` id of the forge's own history and no dated word of an owner who is not theirs. Every rule still says why it stands. This repository still knows where each rule came from.

Four moves, in the smallest form found:

1. `forge/forge-words.yaml` becomes a file of this project by one entry in `project_files`. The build leaves project files out already, so nothing in the build is written for it.
2. The 50 citations in the rule pages go, line by line (section 2). An id goes to `forge/rule-origins.md`, or, for the reading of the principles, to `forge/project/PRINCIPLES.md`.
3. The ids in `forge/mechanisms.json`, `forge/batteries.json`, the tools, hooks, board and tests go by class (sections 3 and 4).
4. `words.py check` turns round at the home: a record id in a general file is red. The build refuses the same in every file it writes (section 5).

What can go with it: the special case `VERBATIM` in `ties.py`; step 1 of `next` in `forge/forge-build.json` (the Architect's reading of the list); the line `forge/forge-words.yaml absent` outside the home; and `words.py promote` (fork F4).

variety: none -- the change concerns texts and one check of the forge; it reaches no product, language or host.

Who owns each check (P27):

| Check | Owner | Class |
|---|---|---|
| a record id in a general file, `words.py check` at the home | data, code | xref |
| the same over the built files, `forge_build.py build` | data, code | xref |
| a reworded rule keeps its meaning | judgment, the critic of N1 | judgment |
| her words stay as they are in the registries | intent, the owner; `words.py` appends only | data |

Direction of error. Outside `forge/tests/` the check errs to red: every token of the id form is a citation, there is no exemption. Inside `forge/tests/` it errs to green: a real one-digit id (17 records: W-1 to W-5, W-7, W-8, D-1 to D-9) is not seen there. Section 4 names today's cases, and they are removed by hand once.

## 2. The rule pages, line by line

Verdicts: **S** the id only says where the rule came from, it is stripped. **R** the line leaned on the word, it now gives its reason. **P** a principle holds it. **M** the text moves to a project page. The columns "now" and "new" are also the gists of the commit line. "gate" says what `rule_cuts.py` wants (section 6): `--` nothing, the text stands in a `(case: ...)` span, which the gate drops; `line` one `rule-reworded:` line; `kept` the same words stand on the project page.

Counted by Grep `\b[WD]-\d+[A-Z]{0,3}\b` over these pages: 50 hits, as in the brief's facts. The rows marked `dated` hold no id: they are the 9 further lines that lean on a dated word of the forge's owner (fork F2).

### CLAUDE.md, Worker duties

| Rule | Now | New | Verdict, gate |
|---|---|---|---|
| A wait has a cap | `(case: W-95; stale wait loops` | `(case: stale wait loops` | S, -- |
| A claim needs a measurement | `rules 0/2 each; W-347)` | `rules 0/2 each)` | S, -- |
| One verification run, dated | `in the Lead alike (owner's word 24.11.2026; detector:` | `in the Lead alike, since fewer turns spend fewer tokens (detector:` | R, line |
| Write only your dispatch's owns, dated | `(an Edit/Write of a journal is never refused: owner's word 24.11.2026, and no hook warns of it yet:` | `(an Edit/Write of a journal may draw a warning, never a refusal: code reports, the agent decides (P1); no hook warns of it yet:` | P, line |

### forge/COORDINATOR.md

| Rule | Now | New | Verdict, gate |
|---|---|---|---|
| No tails | `No tails (W-370): work closes` | `No tails: work closes` | S, line |
| Two coordinator roles | `one per model level (W-607LOQ): the Architect` | `one per model level: the Architect` | S, line |
| Rules name functions | `the two coordinator roles (W-607LOQ).` | `the two coordinator roles.` | S, line |
| STAND-IN, dated | `STAND-IN (owner's word 17.11.2026): a model` | `STAND-IN: a model` | S, line |
| A second reject at the Lead's tier | `(no work-list record: D-84IMT)` | `(no work-list record)` | S, line |
| the same | `goes to a critic re-review (`re-review: tier`, D-36)` | `goes to a critic re-review (`re-review: tier`)` | S, line |
| A card that reaches the Architect | `(case: W-373, four rejects)` | `(case: four rejects on one card)` | S, -- |
| Fix the class, dated | `never a way to put off a rule fix (owner's word 17.11.2026)` | `never a way to put off a rule fix` | S, line |
| Small merges | `(case: W-471HOU; a branch 766 commits` | `(case: a branch 766 commits` | S, -- |
| Owner away | `only what the owner alone can decide (W-791CWD)` | `only what the owner alone can decide` | S, line |
| the same | `(code has none: W-371, W-389)` | `(code has none and gets none: a count of lines says nothing of the use, and a ceiling on it only hinders)` | R, line |
| the same | `(case: W-251, the forge_code ceiling` | `(case: the forge_code ceiling` | S, -- |
| Owner present or away, dated | `(case: owner 26.11.2026 and 03.12.2026, the Lead stopped` | `(case: twice the Lead stopped` | S, -- |
| The Lead writes a conclusion | `a from-now-on is one (W-331)` | `a from-now-on is one` | S, line |
| Purely technical decisions | `agents set priorities (W-574MQX).` | `agents set priorities, by importance.` | R, line |
| What code can do | `through `journal.py` (W-210).` | `through `journal.py`.` | S, line |
| A `hung?:` row | `(case: W-211, a background cat` | `(case: a background cat` | S, -- |

### forge/PRINCIPLES.md

| Place | Now | New | Verdict, gate |
|---|---|---|---|
| the head | `The texts are the nine the owner approved (W-886ZSB).` | gone from this page | M, kept |
| How this file is read, first line | `..., and where the English is in doubt the Russian original decides: the text the owner approved, or the owner's words a line names at its end.` | the line ends at `is never enough.` | M, kept or line |
| the same, second line | `A line the owner later reworded by the owner's words ...` | gone from this page, whole | M, kept |
| P1, its tail | `(reworded by the owner's word W-431HOU of 09.12.2026; for this line it decides, not the old carrier)` | gone from this page | M, kept |
| P22, its tail | the same with W-421HOU | gone from this page | M, kept |

These are no rules for a project of others: they say which Russian text decides, and it does not ship. `forge/project/PRINCIPLES.md`, "How this page is read", gets them in the same words, so that no sentence is lost:

- `The texts of forge/PRINCIPLES.md are the nine the owner approved (W-886ZSB). A one-line gist or index entry is never enough, and where the English is in doubt the Russian original decides: the text the owner approved, or the owner's words a line names at its end; for the general lines they are named here.`
- the second line of the general page, verbatim.
- `Two general lines carry no such tail, they are named here: P1 was reworded by the owner's word W-431HOU of 09.12.2026, P22 by the owner's word W-421HOU of 09.12.2026; for this line it decides, not the old carrier.` (a line that opened with `- P1:` would be read as the principle itself, and the check would turn red)

### forge/calibration.md

| Row | Now | New | Verdict, gate |
|---|---|---|---|
| 3 | `(statement, design, idea) is a finding (W-373)` | `(statement, design, idea) is a finding` | S, line |
| B1 | `W-102 (boot page: minimal vs grown)` | `none yet; kept because the page is read at every start: a line too many costs every session, a line too few makes the owner explain the same thing again` | R, line |
| B9, dated | `the owner's word of 25.11.2026` | `a store tool's form refusal named one error per call, found in three retro files; P11 of forge/PRINCIPLES.md asks for the measure` | P, line |
| R1 | `owner's word W-187 (a role's set is re-run after several accumulated edits, never after each one)` | `none yet; kept because an exam is dear: a role's set is re-run after several accumulated edits, never after each one` | R, line |
| R1 | `only by the owner's word (W-746IMT)` | `only by the owner's word` | S, line |
| R2 | `only by the owner's word (W-746IMT)` | `only by the owner's word` | S, line |
| K17 | `owner 15.12.2026 on W-573WAS: the rules for hard moments stand` | `none yet; kept because the rules for hard moments stand` | R, line |
| PR1 | `owner's words W-574MQX, W-575MQX, W-576MQX, W-579MQX (19.12.2026); none caught yet` | `none yet; kept because agents set the priorities (forge/COORDINATOR.md, Owner's words and questions) by an importance the owner judges` | R, line |
| PR1 | `a finding against the W-576MQX questions` | `a finding against the three questions `worklist.py` prints for a missing priority` | R, line |
| K20 | `owner W-715VHO (23.12.2026): a topic already discussed` | `none caught yet: a topic already discussed`, and the row's own `; none caught yet` goes | S, line |
| K21 | `W-277: the archive must hold everything; the owner's word of 23.12.2026` | `none yet; kept because a host removes its transcripts, so the archive must hold everything` | R, two lines (the old cell is two sentences) |
| K22 | `at three places, W-853YTF)` | `at three places)` | S, line |
| K26 | `the owner's word of 27.12.2026 (W-880CWD): the board must stay true without sweeps; 54 of 96 open cards changed by the sweep` | `27.12.2026: one sweep changed 54 of 96 open cards; the board must stay true without sweeps` | R, line |

The page's head allows two kinds of ground, a caught case or the rule that relies on the check. The new cells say "none yet" and the reason; B9 names a caught case.

### Role files, skills, CLOUD.md

| File, place | Now | New | Verdict, gate |
|---|---|---|---|
| builder.md, the dispatch check | `(case: W-256, W-258; in an exam` | `(case: in an exam` | S, -- |
| critic.md, Q6 and Q7, dated | `(owner's word 06.10.2026: keep things tidy)` | `(Q6, by P10 and P12) and CODE QUALITY (Q7), so that the code stays tidy;` in the place of both names and the word | P, line |
| evidence, the head | `kept as rules by the owner's word W-573WAS: each tool asked its caller` | `kept as rules and not as tools: each tool asked its caller` | R, line |
| evidence, fork 1 | `cannot judge by importance (W-576MQX's questions)` | `cannot judge by importance (the questions `worklist.py` prints)` | R, line |
| idea-goal, the head | `keeps its one record (D-157CWD).` | `keeps its one record.` | S, line |
| other-vendor, description | `a release before publication (W-853YTF).` | `a release before publication.` | S, line |
| other-vendor, the head | `Asked by the owner (W-842YTF, W-846YTF) under the condition W-853YTF: planned on large pieces` | `A critic of another vendor can name what ours misses, and it is planned on large pieces` | R, line |
| other-vendor, Budget | `the owner's Codex limits are small, W-798CWD, and the project's exam` | `those limits are the owner's to spend, and the project's exam` | R, line |
| other-vendor, Budget | `the cheaper model first (W-798CWD): the` | `the cheaper model first: the` | S, line |
| product-docs, the head | `Asked by the owner (W-849DJU, W-852DJU, W-856DJU).` | `A description goes stale with the next change unless that change updates it.` | R, line |
| session-retro, Goal, dated | `Goal (the owner's word 17.11.2026): find` | `Goal: find` | S, line |
| session-retro, The ending only links, dated | `(case: the owner's question of 02.12.2026)` | gone; the sentence before it gives the reason | S, -- |
| CLOUD.md, a refused start | `(case: W-811CWD, a card left` | `(case: a card left` | S, -- |

Unchanged on purpose: `W-<n>` and `D-<n>` as the form of an id; "the owner's word" where the owner is the reader's own (a release, a raise, a deep cut); `forge/TESTING.md` rule 4, which tells a project's tests to quote the word with its `W-` record. For the forge's own general tests the project page adds the exception (N1).

### Where the ids go

`forge/rule-origins.md`, under `## <file>::<heading>`. An existing line of the same rule gets the ids added; else a new line `- "<first words of the rule>" (case: <ids>)`. Two traps:

- `words.py` reads a note that BEGINS with a `W-` id and also holds a `D-` id as a decision passed off as her word, red. So a note with both begins with the `D-` id: `(case: D-36, D-84IMT; ...)`.
- The first words change for STAND-IN and for the heads of `other-vendor` and `product-docs`; their lines are keyed by the new words. The line `"Asked by the owner"` of `other-vendor` exists and is rekeyed; `product-docs` has none, a new one is written.

A dated word with no id goes there as `owner <date>`, the form that file has already.

## 3. forge/mechanisms.json, field `origin` and its neighbours

What a project of others reads there: why the mechanism exists, as an event or a measured number, without an id it cannot open. `size_ratchet.py` asks only that `origin` is not blank and does not begin with `not found`. The 28 ids stand in 17 rows, 44 hits, in `origin`, `protects` and `pays`. Every hit in `protects` and `pays` is a tail in parentheses: S, stripped. The origins:

| Row | New origin (the rest of the text stays) |
|---|---|
| `forge/mechanisms.json` | `44 of 63 items had no answer in history, 0 of 19 lines named a detector or a skip.` |
| `ci:size`, `forge/tools/size_ratchet.py` | `card B16; the rule was skipped before 89c7fea ...` |
| `forge/hooks/dispatch_line.py` | `the Lead wrote the dispatch line by hand and a launch could go unrecorded ...` |
| `settings:dispatch_line.py` | `no run or case named: commit 51ff163 wires ...` |
| `forge/remote.json` | `...; measure_cleared names the project's own word on it (commits ...)` |
| `forge/tools/trail.py` | the parenthesis with the three ids goes |
| `forge/tools/memory.py` | `L-97: a topic already discussed was taken up again as new; no vectors, a search in two languages; two measurements of recall ...` |
| `forge/tools/archive.py` | `L-76: a host removes its transcripts; the script of 01.12 moved under tests.` |
| `forge/tools/words.py` | the tail `W-390; D-43, D-46HOU` goes, `L-89` stays |
| `forge/tools/worklist.py` | the ids go; stay: `19.12.2026: 169 given in commit 2e80440; 190 live queue cards carry P1 44, P2 80, P3 66` and `27.12.2026: 54 of 96 open cards changed by one sweep` |
| `forge/tools/product_docs.py`, `ci:product-docs` | `nothing compared a text with the code.` |
| `forge/tools/retro.py` (a dated word, no id) | `what got in the agents' way was known to the session alone and was lost with it (calibration.md check B9).` |

`ci:worklist`, `forge/hooks/session_start.py`, `forge/tools/dispatch.py` and the product-docs skill hold ids in `protects` alone. The row `forge/forge-words.yaml` moves whole to `forge/project/mechanisms.json`: in a project it would name a file that is not there. The ids go to `## Tools` of `forge/rule-origins.md`, `- forge/mechanisms.json::<row id>: <ids>`, the form that section has.

## 4. Code, data and tests

| Class | Example | What is done |
|---|---|---|
| C1 a tail | `(W-390)`, `# W-735IMT` | the id and its brackets go; a comment that held nothing else goes |
| C2 a head | `D-7: ...`, `owner's word W-210` | the words after it stay; with no words, one clause of reason |
| C3 a text the program prints | `PRIORITY_RULE`, the two refusals with W-727IMT and W-735IMT in `worklist.py` | the id goes, the door stays; tests that compare the text change with it |
| C4 a test names its source | `# expected from: W-469HOU` | the words are said: `# expected from: the queue order, milestone then number` |
| C5 a made-up id that a real record holds | W-188, W-101, W-49, W-77, W-10, W-41, D-12 as test data | another id: one digit, or a number no record holds (`W-1000`, `W-401KQZ`) |
| C6 a made-up id already in that form | W-1, W-9, W-77KQZ, W-9999XYZ | stays |

`forge/batteries.json`, one row: `"cases": "W-85, W-86, t-10623LOQ F1, ..."` loses the two ids.

Files that ship and hold ids, by Grep in this tree:

- tools: `archive.py`, `band.py`, `dispatch.py`, `journal.py`, `memory.py`, `refs.py`, `rule_cuts.py`, `size_ratchet.py`, `words.py`, `worklist.py`; hooks: `budget.py`, `dispatch_line.py`, `foreign_write.py`, `session_start.py`; board: `board.js`, `digest.py`, `serve.py`.
- one-digit ids in tests that ARE citations, which the check will not see: `test_rule_cuts.py` (D-5.1 in the K33 row, beside a D-15 it does see), `test_band.py` (D-7, two comments), `test_dispatch_line.py`, `test_dispatch_paths.py` and `test_token_tools.py` (D-4; also D-1 "the event is unknown again" and D-3 item 3), `test_words.py` (D-3 item 3), `test_worklist.py` (D-1 "a take-over lives in the record alone").

Not shipping, untouched: `carry.py`, `go_checks.py`, `install_smoke.py`, `check_coverage.py`, `forge/FACTORY.md`, `forge/baselines/**`, `test_carry.py`, `test_home.py`, `test_universality.py`.

The ids of a code file go to `## Tools` of `forge/rule-origins.md` as ONE line per file, `- forge/tools/worklist.py: <ids>`; a finer place is in git. A test gets no line: its tool has one.

## 5. The check

`words.py` has the reader already: `general_cites` walks what git tracks, asks `ties.GENERAL` and `project_files`, skips binary files. It is changed, not doubled.

- It walks `forge/tests/` too; `forge/specs`, `forge/archive` and `forge/delivered` stay out.
- One pure function decides on a token, for `check` and for the build: outside `forge/tests/` every token of `CITE_RE` is a citation; inside, a token is one when a registry of this repository holds that id and its number has two digits or more. This is how a made-up id is told from a citation with no list: by its form and by the registries, which exist anyway.
- `held_back` turns: at the home each citation is `red: <file>:<line>: <id>: a general file cites no record (door: say the reason in the rule's own words or name a principle of forge/PRINCIPLES.md; the id goes to forge/rule-origins.md; a made-up id of a test has one digit or a number no record holds)`.
- The old judges (missing, superseded, scope) no longer read a general file at the home when git listed the files: one cause must not print two doors that contradict each other. Project pages and, outside the home, everything are judged as today.
- `check` prints `general files: <n> read, <m> citations`, so the count after is a line of the check; at the home 0 read is "cannot judge", exit 2 (`ratchets.tracked` answers an empty list, not None, where nothing is added yet).
- The build applies the same function to every file it is about to write. This also covers files that come from project files by `add` (the first page, the licence, the secret patterns), which the home check cannot see. The refusal names file, line, id and the door.

`otherwise`: an id in a file kind this spec does not name (a new data file, a workflow, a page) is red by its form alone, with file, id and door. An id of a kind that is no record (`L-`, `t-`, a card, a commit) is not judged: fork F1.

| State | At the home | In a project |
|---|---|---|
| `forge-words.yaml` present and sound | read; the general files are judged | read beside the project's own, as today (a project of an earlier build) |
| absent | read as empty, listed; `rule-origins.md` then turns red on the ids it cites | silent: the normal state |
| empty, cut, broken syntax | exit 2, names the line, as today | the same |
| busy | `add` waits on the journal's lock, exit 1, as today | the same |
| gone between two calls | each command reads once at its start; the next one sees the state above | the same |
| git cannot list, a `.git` stands | exit 2, `cannot judge: general files: git cannot list them` (the Lead's ruling after review t-11524ZSB: never green) | not asked |
| no `.git` at all | `listed: general files: git cannot list them, what they cite is not judged`, and the old judges read them, as today | not asked |

## 6. The reworded rules and the cut gate

`rule_cuts.py` compares sentences by their words AND by every number in them. `W-370` carries the number 370, a date carries three, so a line that loses only its id is a cut to the gate although no word of the rule went. The door is in its docstring, one line in the commit message for each such sentence:

`rule-reworded: "No tails (W-370): work closes" -- "No tails: work closes"`

A gist holds at least 3 words and no `"`, lies inside one sentence (the gate splits after `.`, `;`, `!`, `?` and a space), and the new one stands in a sentence that is not at the base. No owner's word is needed: `rule-cut:` with a `W-n` is only for a rule that leaves, and none does. The gate prints each uncovered sentence, so its own run shows what is still owed. The lines must reach `main` in the commit messages: no squash that drops them.

## 7. A project of others

- **Edge 5, an earlier release.** `forge/VERSION` stands at 1.0.0-alpha.1 and 1.0.0 is not out, so a project holding the file can only come from a trial install. The number of such projects outside this machine: `estimate: none`, for the Lead to confirm.
- **Edge 6, its update.** `install.py::verdict` already does it: a file gone from the release is deleted when it is the delivered one and left when the project changed it. `forge/owner-words.yaml` is in no manifest and stays. No code is written.
- What can break: a word of that project that names a shipped record (`supersedes`, `rests_on`, a citation) finds no such record, and a record cannot be edited. The door needs no code: `git restore --source=<commit before the update> forge/forge-words.yaml`, for the reader takes the file wherever it stands. One line of `forge/CHANGELOG.md` says so.
- **Edge 7, `ratchet-raise:` and `rule-cut:` with no record.** Until now a new project was born with 90 live words of another owner, and any of them confirmed a raise there: `ratchets.resolve` asks only for a live word. Without the registry only the project's own word confirms. The first raise costs one `words.py add`. What the release itself raises or cuts is not judged (`brought`).

## 8. Nodes

Each node's `designer:` line is this file. All are Lead's dispatches to a builder; N1 also goes to a critic as rule text.

### N1. Rule pages. Starts now.

owns: `CLAUDE.md`, `forge/COORDINATOR.md`, `forge/PRINCIPLES.md`, `forge/calibration.md`, `.claude/agents/builder.md`, `.claude/agents/critic.md`, the skills `evidence`, `idea-goal`, `other-vendor`, `product-docs`, `session-retro`, `forge/rule-origins.md`, `forge/project/PRINCIPLES.md`, `forge/project/COORDINATOR.md`.

What: section 2 without CLOUD.md; the origin lines of N2 as well, so that `rule-origins.md` has one writer. Before an R or P row the builder reads the record (`words.py show <id>`): a new text that says less or other than the word is a question in the hand-back. One new line in `forge/project/COORDINATOR.md`, Release: `A general file of the forge cites no record and leans on no dated word: a rule says its reason or names a principle, and the id goes to forge/rule-origins.md. A test's expected from: quotes the words; a made-up id has one digit or a number no record holds. (tool: words.py check at the home, for the id, once N4 of 20261229-no-words-registry-in-the-release-spec.md has landed; the dated word: discipline, no detector)`

edges: 1 no id left in the owned general pages; 2 no rule leaves, its meaning is the same; 3 each sentence that loses a number has its commit line; 4 a gist lies in one sentence and holds no quotation mark; 5 `D-` before `W-` in a note; 6 an origin line per id, under the rule's heading; 7 origin lines keyed by the new first words; 8 the moved principle texts stand on the project page word for word; 9 P10, P11, P12 and P1 resolve on the general page (no code walks `forge/calibration.md` or the skills for it: P11 there is looked up by hand); 10 a page over its byte ceiling after the edit: the text is shortened, no ceiling is raised; 11 no line of the project page opens with `- P<n>:` for a general principle.

DoD: `python -B forge/tools/words.py check` exit 0; `python -B forge/tools/rule_cuts.py --base origin/main` exit 0; `python -B forge/tools/size_ratchet.py --base origin/main` exit 0; `git grep -nE "\b[WD]-[0-9]+" -- CLAUDE.md forge/COORDINATOR.md forge/PRINCIPLES.md forge/calibration.md .claude` prints nothing.
test: none, rule text (`forge/TESTING.md` rule 1).

### N2. Free code and data. Starts now, beside N1.

owns: `forge/tools/{archive,ci,memory,refs,rule_cuts,size_ratchet}.py`, `forge/hooks/{budget,foreign_write}.py`, `forge/hooks/git/pre-push`, `forge/batteries.json`, `forge/tests/{test_archive,test_memory,test_refs,test_rule_cuts,test_budgets,test_ratchets,test_irreversible,test_landing_store}.py`.

What: section 4 in these files; in `pre-push` the dated word goes, new: `a local-false row runs on Actions only: the whole set is not run on a person's machine`. The hand-back lists the ids per file, for a comparison with N1's lines.

edges: 1 no logic changes, only comments, docstrings, messages and test data; 2 a comment that was the id alone goes, one that says why stays; 3 W-188 in `test_rule_cuts.py` gets one new id in all its rows, and the row on `not_confirming` still tests a listed id; 4 W-10 in `test_landing_store.py` stands beside W-1 to test the border of an id: its new id begins with `W-1` too; 5 a printed text and its test change together; 6 a held file is not opened.

DoD: `python -B -m pytest -q forge/tests/test_rule_cuts.py forge/tests/test_landing_store.py forge/tests/test_memory.py forge/tests/test_refs.py forge/tests/test_budgets.py`; `python -B forge/tools/lint_ratchet.py`.
test: no new row; the changed data of existing rows.

### N3. Held code and data. After t-11491, t-11495, t-11496, t-11497, the two later nodes on `worklist.py`, `session_start.py` and the board, and N1.

owns: `forge/tools/{band,dispatch,journal,worklist}.py`, `forge/hooks/{session_start,dispatch_line}.py`, `forge/board/{board.js,digest.py,serve.py}`, `forge/mechanisms.json`, `forge/CLOUD.md`, `forge/rule-origins.md`, `forge/tests/{test_band,test_worklist,test_serve,test_hooks,test_token_tools,test_dispatch_checks,test_dispatch_line,test_dispatch_paths}.py`.

What: section 3 without the moved row; section 4 in these files; in `CLOUD.md` the case of section 2 and, in "Work list and pull requests", the words `forge/owner-words.yaml or forge/forge-words.yaml` become `or forge/owner-words.yaml`.

edges: 1 to 3 as N2's 1, 2 and 5; 4 every origin stays an answer: not blank, not `not found ...`; 5 the one-digit citations of section 4 go by hand; 6 W-41 in `test_token_tools.py` is what the next-number function gives after W-40KQZ: both move together; 7 ids the waited-for branches brought are found by the same Grep, not from this spec's list; 8 `mechanisms.json` stays one row per line and valid JSON.

DoD: `python -B -m pytest -q forge/tests/test_worklist.py forge/tests/test_token_tools.py forge/tests/test_serve.py forge/tests/test_band.py`; `python -B forge/tools/size_ratchet.py --base origin/main`; `python -B forge/tools/words.py check`; `git grep -nE "\b[WD]-[0-9]+" -- <the owned general files outside forge/tests>` prints nothing; the same search over every general file outside `forge/tests` prints lines of `forge/tools/words.py` alone: another file's id is fixed here, its owns widened by the Lead.
test: no new row.

### N4. The registry stays home, the check turns. Last: after N1, N2, N3.

owns: `forge/tools/words.py`, `forge/tools/ties.py`, `forge/tools/forge_build.py`, `forge/forge-build.json`, `forge/project/project.json`, `forge/mechanisms.json`, `forge/project/mechanisms.json`, `forge/docs/memory.md`, `forge/docs/README.md`, `forge/CHANGELOG.md`, `forge/tools/ratchets.py`, `forge/tests/{test_words,test_ties,test_forge_build,test_ratchets}.py`.

What: `forge/forge-words.yaml` into `project_files`, its mechanism row into the project's table; section 5; `VERBATIM` and its printed line leave `ties.py`; step 1 leaves `next`, the others are renumbered; the ids in `words.py` and `test_words.py` go by section 4, and the docstring says what the second file is now: the forge's own history, at its home. Docs: the row "Records that come with the forge" leaves both pages, the paragraph on `forge/forge-words.yaml` leaves `memory.md`, "both files of records" becomes "the records"; `README.md` gets the sentence of fork F1. The changelog line of section 7. In `ratchets.py`: `RESOLVE_DOOR` ends `..., written by the Lead: python -B forge/tools/words.py add <file>`; `id_cause` and `NO_RECORD_DOOR` name `forge/forge-words.yaml` only where that file stands.

edges: 1 an id in a general page at the home is red, with the door; 2 a made-up one-digit id in a test is green; 3 a real id of two digits or more in a test is red; 4 an id no record holds is green in a test, red outside; 5 a project page cites as before; 6 outside the home a general file is judged as before; 7 one cause prints one door; 8 git cannot list: exit 2 where a `.git` stands, else said, and the old judges read; 9 no `absent` line outside the home; 10 a build with an id in a file brought by `add` is refused and nothing stands at OUT; 11 the built folder holds no `forge/forge-words.yaml`; 12 a registry absent at the commit is read as empty, an unreadable one: the build cannot judge, exit 2; 13 a new project's `words.py check` is green with an empty registry; 14 there a raise that cites a word of the forge's home is red, and its door leads to `words.py add`; 15 an update deletes the delivered file and leaves a changed one, the project's words untouched; 16 `ties.py` finds no name in the files it now reads.

DoD: `python -B -m pytest -q forge/tests/test_words.py forge/tests/test_ties.py forge/tests/test_forge_build.py`; `python -B forge/tools/words.py check`; `python -B forge/tools/ties.py --home`; `python -B forge/tools/forge_build.py prove --no-tests`; then the count of section 9 on a fresh build.
test, strongest first: `test_words.py`, the row "a general file citing a project record" rewritten: a git world with a page, a skill, a test holding W-1, a real two-digit id and an unknown one, home true and false (edges 1 to 7); `test_forge_build.py`, one row: an `add` source with an id (edge 10) and the absent registry (edge 11). Edges 13 and 14: a scratch project, its output in the hand-back. Edge 15 is held by `test_install.py` F9 and `test_write`, named, not written again.
estimate: 45 code lines written, 25 removed (counted from the functions read; the builder's report gives the real number).

### N5. `promote` leaves. Only on F4 (a); after N4, not needed for the release.

owns: `forge/tools/words.py`, `forge/tests/test_words.py`, `forge/tests/test_worklist.py`.

What: `promote`, `move`, `write_move`, `move_problems`, `cited_ids`, `canonical_halves`, `closure`, `named_ids` and the parser rows go (Grep: no caller outside `words.py`). The merge of a record that moved between the two files stays, for branches cut before.

edges: 1 the doors that name `promote` (`both_finding`, `unseen_move`) name a way that exists; 2 the merge rows of `test_worklist.py` make their move by writing both files; 3 `words.py promote` is an unknown command, exit 2; 4 `add`, `check`, `show`, `resolve` print the same as before.

DoD: `python -B -m pytest -q forge/tests/test_words.py forge/tests/test_worklist.py`; `python -B forge/tools/words.py check`.
test: rows removed with the command; none new.

Ruled by the Lead before the build, 29.12.2026 (edge 1 named no way that exists):
- One id in both files with one and the same record: one door everywhere, `(door: remove the copy in forge/owner-words.yaml, keeping the form of words.render)` (the form by its critic: the last record's comma), at the home as in a project, because `joined` already takes the forge's copy and a check over the base reads this as a move. `both_finding` loses `home`; `lookup` no longer reads `forge_home`, so a broken data file no longer hides the finding.
- `unseen_move`, a record gone from the project's file: the door keeps `use git merge in place of a rebase or cherry-pick` and the line on a broken file, and names no command. A record gone from the forge's file: `a revert of a move`, the rest of the door as it is.
- Two different records under one id: unchanged, the Lead decides.
- What the command alone used goes with it: a helper, constant, parameter or import that nothing else reads after the cut. What `add`, `check`, `merge3` or another module reads stays.
- The tests of a move between the files stay and make the move by writing both files (`by_hand` stands there already). A row leaves only when it judges the command itself.
- Changelog: its top section must be the version's own, so the line on the removed command is written with the next version.

### The order

| Step | Lands | Waits for | Why |
|---|---|---|---|
| 1 | N1, N2 side by side | nothing | disjoint owns; no open branch named in the brief holds these files |
| 2 | t-11491, t-11495, t-11496, t-11497, then the two later nodes | -- | they hold N3's and N4's files |
| 3 | N3 | step 2 and N1 (`rule-origins.md`) | each held file is opened once |
| 4 | N4 | N1, N2, N3 | the check turns when the last id is gone; whatever a late branch brought is red here |
| 5 | the release build | N4 | -- |
| 6 | N5 | N4 | tidying |

From step 1 to step 4 the old check stands and stays green, since it allows fewer citations as well as more. The Lead tells the open branches one line now: no new `W-` or `D-` in a general file. After N4 a branch that still adds one is red on its own pull request, with the door.

## 9. The count

Before, by the brief: 54 files of a release built on 29.12.2026; 50 hits in pages, 46 in data without the registry, 703 in code and tests; the registry itself 243 hits, 131,801 bytes.

Command, on the folder of `forge_build.py build OUT`: `grep -rnoE "\b[WD]-[0-9]+[A-Z]{0,3}\b" OUT --exclude-dir=tests | wc -l`, and the same over `OUT/forge/tests`.

After: 0 outside the tests, no registry. In the tests made-up ids alone remain; their number is not a target. `words.py check` prints `general files: <n> read, 0 citations`.

## 10. Readers

Not run: `dispatch.py context --all --owns <files>` is the Lead's. Found by Grep `forge-words|FORGE_REG|promote|held_back|general_cites` over `forge` without specs, archive and delivered: 24 files, 108 hits; and over the root's dot files.

| Reader | Unchanged, or changes in |
|---|---|
| `words.py` | N4, N5 |
| `ties.py` (`VERBATIM`) | N4 |
| `refs.py` (judges both registries at the home) | code unchanged; comments N2 |
| `journal.py` (seeds the first task id from the file, at the home only) | code unchanged; comments N3 |
| `memory.py`, `serve.py` (read both through `words.py`; absent is empty) | code unchanged; comments N2, N3 |
| `landing.py` (a record moved between the two) | unchanged |
| `install.py::stores_faults` (skips an absent file) | unchanged |
| `dispatch.py::RECORDS` (a name in a list) | unchanged: harmless where the file is absent |
| `.gitattributes` (the merge driver's line) | unchanged: it ships one line for an absent file, git ignores it, and the home needs it |
| `forge/mechanisms.json`, `forge/forge-build.json`, both docs pages | N4; `CLOUD.md` N3 |
| `size_ratchet.py` reads `mechanisms.json` and its twin joined | unchanged: a row may stand in either |
| `rule_cuts.py`, `carry.py`, `refs.py`, `words.py` read `rule-origins.md` | unchanged; the form is kept |
| `forge/worklist.yaml`, `forge/owner-words.yaml` (texts that name the file) | unchanged, records |
| tests: `test_words`, `test_ties` N4; `test_worklist`, `test_dispatch_checks`, `test_hooks`, `test_serve` N3; `test_landing_store` N2; `test_project_tools`, `test_journal_dispatch` | the last two unchanged: they write their own file |

Who else writes the same things: the origin lines, whoever rewords a rule (that file's head says so, no code checks it); the ids of new words, `words.py add` alone; new citations, any builder and the Lead, met by the check from N4 on.

Blind spots: a person who quotes a release file in another repository; the trial projects of t-11491, which hold a build with the file.

Siblings, axis 1: the citation of a principle that does not ship is judged by `principle_findings` in the same command, with the same door in kind; nothing to change.

## 11. Forks

**F1. The other ids a stranger cannot open.** The brief says the `L-` ids are gone from general files. That holds for the rule pages only: Grep finds `L-` ids in 27 hits of `journal.py`, 32 of `dispatch.py`, 25 of `worklist.py`, 42 lines of `mechanisms.json` and most other tools, beside `t-` ids, card ids, commits and paths under `forge/specs`. So after this change a reader of the CODE still meets ids of our history.
(a) They stay, and `forge/docs/README.md` says it once: `Ids such as L-12, t-345 or B7 and commit names in comments and in forge/mechanisms.json are the forge's own history; there is nothing to look up.` -- recommended: the Architect ruled the same for card lines (frame spec of phase 1, Q2 (a)), and the owner's question was about her words. (b) They go too: every general code file changes, a piece larger than this one, after the release. N4 runs on (a).

**F2. Dated words with no id** (`owner's word 17.11.2026`), 9 lines of section 2, and a few comments (`session_start.py`, `ci.py`, `dispatch.py`, `journal.py`, `size_ratchet.py`). The ruling speaks of record ids.
(a) The nine lines go with N1, the comments with the node that has the file open (`ci.py` joins N2), and no code looks for the form -- recommended: they are the "owner who is not theirs" the owner asked about, and they are few. (b) The check also refuses the words `owner` and a date within a few characters: one more pattern, which also hits honest events such as "the owner was told on 24.12". (c) They stay. N1 runs on (a).

**F3. A project of an earlier build whose words name shipped records.**
(a) No code; the changelog names the `git restore` door -- recommended while no release is out. (b) `install.py` keeps the file when a word of the project names one of its ids: about 15 lines and a test, for a case nobody has. If the Lead knows a real project with such a word, (b).

**F4. `words.py promote`.** Its one purpose was to make a cited record ship.
(a) It leaves as N5, after the release: about 120 lines of code and its tests -- recommended: a command a stranger reads in `--help` and can never use. (b) It stays as a way to sort records at the home. The ruling's "at home it stays what it is" speaks of the file, and N5 does not touch the file.

## 12. Small choices closed here

- The registry is kept out by `project_files`, not by a new key of the build: one entry, and the build, the ties check and the general walk follow.
- One line per code file in `rule-origins.md`, not one per function.
- No list of made-up ids and no reserved tag: form and registry decide.
- The build judges what it writes; `prove` gets no step of its own.
- `forge/TESTING.md` rule 4 stays, the exception stands on the project's page.
- `forge/rule-origins.md` keeps its form; its head needs no edit.

## 13. Reading trail

Read whole: `forge/tools/words.py`, `ties.py`, `rule_cuts.py`, `forge_build.py`, `forge/rule-origins.md`, `forge/COORDINATOR.md`, `forge/calibration.md`, `forge/PRINCIPLES.md`, `forge/CLOUD.md`, `forge/docs/memory.md`, `forge/forge-build.json`, `forge/rule-cuts.json`, `forge/project/project.json`, `forge/project/COORDINATOR.md`, `forge/CHANGELOG.md`.
In part: the Architect's queue file (from "L-379JGZ" to the end); `install.py` (from `kept_faults` to `ceiling_notes`); `size_ratchet.py` (the mechanism rows); `test_words.py` (the check table and both-file rows); the phase 1 frame spec (classes R1 to R11, F4 to F6, Q1, Q2); the heads of the five skills; `forge/TESTING.md` rules 1 to 8; `forge/project/PRINCIPLES.md` (its head to P5); `forge/project/ROLES.md` (designer).
By Grep, matching lines only: every `W-` and `D-` hit in the tools, hooks, board, tests, `mechanisms.json` and `batteries.json`; the ids of both registries; `forge/docs/README.md`; `start_project.py`; `ratchets.py` (`resolve`, `judge_raises`).

Measured: the 50 hits in pages, by file, equal the brief's fact. `forge/forge-words.yaml` holds 114 records. One-digit records: W-1 to W-5, W-7, W-8 in `owner-words.yaml`; D-2, D-3, D-8, D-9 there and D-1, D-4 to D-7 in `forge-words.yaml`.
Unknown 1 (rules that lean on the word alone): the R, P and M rows of section 2. Unknown 2 (made-up ids): section 4, C5 and C6.

Not read, so not claimed:
- The text of each record behind an R or P row; the token cap came first. N1 reads each before it writes; the critic of N1 compares. The rows most in need of it: `code has none` (W-371, W-389), B1 (W-102), the journal line of CLAUDE.md, STAND-IN.
- The plan `20261227-forge-standalone-plan.md` beyond its headings; no point of this spec rests on it.
- The open branches: their files are taken from the brief.
- `RESOLVE_DOOR` of `ratchets.py` (N4 edge 14) and `test_forge_build.py` (whether a row compares the text of `next`): the builder of N4 looks.

verification: no shell; the Grep checks named above.
similar: the citation of a principle that does not ship, in the same command; the `L-`, `t-` and card ids, F1.
friction: Grep leaves out long lines, and rule pages and the registries consist of them; the pages were read whole instead, which spent the cap before the records were read.
