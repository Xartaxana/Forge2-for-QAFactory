# The second reading of the product pages against the code, 30.12.2026

Row K24 (b) of `forge/calibration.md`, read at the weekly calibration (reading 4, `forge/specs/reports/20261230-calibration-4.md`). The first list is `measure/runs/20261227-docs-reading/README.md`.

**false sentences: 11 on 5 pages** (ten pages read; five pages have none). **Standing a second time: 0** (number 3 of the goal document; goal 0): none of the eight sentences of the first list came back.

## How it was done

- Pages and code: main at e465e9067. Ten pages: `factory/README.md` and the nine pages of `factory/docs/` (`story.md` is new since the first reading).
- First pass: ten scouts, one per page (tasks t-11699EIN to t-11709EIN less t-11704, journal of session f8fc2e00). Each read its page whole against `factory/` code and data and the program's printed usage, and returned the sentences it found false, the ones no code can settle, and its trail. Generated blocks were not read. The digests stand verbatim in `forge/specs/recon/20261230-docs-reading-scout-returns.md`.
- The program's output given to the scouts: the package built by `python -B forge/tools/factory_build.py package <scratch>/pkg` (digest `6aa1a02fe6014995c67a8ec95c6b9e09ba98ee56e19c4eee48dd03ee56b2d810`), the Windows program run in an empty folder with each command's name alone; every print with its exit status.
- Second pass: the Architect read each claimed sentence on the page and its carrier in the code.
- What counts as false, as at the first reading: the code contradicts the sentence as written in a case a reader can meet. A sentence that is true but leaves a case out is listed apart and not counted.
- The scouts claimed 27 sentences and three diagram arrows false; the second pass confirmed 11 and turned down the rest.
- Size of the reading: about 1,235 sentences, bullets, table rows and diagram arrows, as the scouts counted them by hand (README about 162, collect 148, craft-pages 101, dashboard 115, free-request about 119, install 150, journal 86, knowledge 137, safety 100, story 117). An estimate, not a tool count.

## The false sentences

| n | page | the sentence | what is true | carrier |
|---|---|---|---|---|
| 1 | `README.md`, where it tells of the stop | "While stopped, only `version`, `install`, `stop`, `free status` and `journal tickets` run." | `record load` runs too; `docs/safety.md` lists it. | `factory/cmd/factory/main.go::commands` (the `record` row's `whileStopped`), `record_cli.go::recordReadOnly` |
| 2 | `docs/craft-pages.md`, The briefs | "The planner, an agent, chooses the pages." | In a story no planner runs: each step gets the pages its row of the stages table names, and the pages added to the record. | `factory/tools/free/run.go::newRunner`, `flow.go::storyPlan`, `flow.go::portions`; `factory/data/free-stages.yaml`, the `story_*` rows |
| 3 | `docs/craft-pages.md`, What you decide, and where you are asked | "The program has no question about which pages to use, and no command to pick, add or swap them. You decide what you ask for in your request, and the planner picks the pages from that." | In a story the agent adds pages with `factory record add` (rows of `added_pages`), and they are shown at the second stop. | `factory/data/record-schema.yaml`, `added_pages`; `flow.go::storyPlan` |
| 4 | `docs/craft-pages.md`, the table of The briefs | "doing the work \| the pages the plan sets aside for this step, whole; the other pages of its actions by path" | A story has no plan: a step gets the pages of its moment whole, from the table, and the added ones. | `flow.go::core`, `flow.go::portions` |
| 5 | `docs/craft-pages.md`, the same table | "the final answer \| no page whole; where its instructions rest on a page, they name its path" | The last step of a story, the report, is handed the page `report` whole. | `factory/data/free-stages.yaml`, row `story_report`, `core` |
| 6 | `docs/craft-pages.md`, The briefs, the refusals | "when the missing page is the one due to a checker as its second or later page, the message begins \"feed: page\"." | For a checker of a story that message begins "brief: page". | `factory/tools/free/feed.go::partText`, its branch for a flow |
| 7 | `docs/dashboard.md`, When the page is built | "`factory free status` for a request that is finished, stopped or at a dead end prints a `cost: see` line with the place of the page." | Only `factory free status --task <id>` prints it; with no `--task` the command lists the unfinished requests and no such line. | `factory/tools/free/free.go::status` |
| 8 | `docs/dashboard.md`, What it does not do and does not guard | "A model with no rate has no amount, and a total that includes it is marked incomplete." | A total with no priced part at all reads `unmeasured:` with the reasons; `incomplete` stands only beside an amount. | `factory/tools/dashboard/page.go::money` |
| 9 | `docs/install.md`, Setting up the chat command | "Nothing else starts one." | The terminal form starts a story too, `factory free start --request-file <file> --flow story`, and `docs/story.md` says so; no other chat command does. | `factory/tools/free/free.go::start`, `knownFlow` |
| 10 | `docs/story.md`, the table of the six results | the column "Default place, when you and the project name none" with a file name for each result (`results/requirements.md`, `results/cases.md`, `results/questions.md`, `results/report.md`, `results/bugs/`, and "none" for the autotests) | The program has no default place: a step that names none is refused. The planner's brief gives one folder, `<request>/results/`, after the person's word and the project's own practice, for all six, the autotests among them; the file names stand nowhere but on the page. | `factory/data/assignments.yaml`, the `story_plan` brief, step 6; `factory/tools/free/story_gate.go::askDelivery` |
| 11 | `docs/story.md`, The two stops | "What the reader changed is kept in the record and not shown; a doubt about something you agreed to comes to you as a question." | A row that changed after you saw it is shown again, with the row it stands in place of, and nobody waits for you; the page's own next paragraph says so. | `factory/tools/free/stop.go::shownOn`, `stopShown` |

Rows 2 to 6 have one cause: `docs/craft-pages.md` was last edited on 27.12.2026, before the story route was built, and does not know it. Rows 1 and 9 are the same cause on two other pages.

## Claimed by a scout and not confirmed

- `README.md`, "against one pattern of your own": turned down at the first reading for the same reason, one key holds one live value.
- `README.md`, "a new helper agent that starts with a fresh context", and two arrows of the third diagram: true for a first hand-out and for the default mode; the modes stand in `docs/free-request.md`.
- `docs/collect.md`, the sentence on a name of up to four characters: its examples hold; it leaves out that a name of three or four plain characters is replaced wherever it stands as a whole word, a path part included (`factory/tools/collect/hide.go::nameRule`). The error is on the safe side. Two more claims are the marks around a quoted message.
- `docs/free-request.md`, "When the project has unfinished requests, `start` creates nothing": an unfinished request whose record cannot be read does not hold a start. The diagram's dead end shows the default mode.
- `docs/install.md`, the refusal `incoming directory contains unrelated files`: the paragraph before it speaks of the run with `--after-cut`. The exit code 2 when the program cannot find its own file is no case a reader meets.
- `docs/journal.md`, the row of `path_end`: the column says what a row holds, not its keys; the ticket is held, under the key `story`.
- `docs/knowledge.md`, "an unknown scope stops the request": in the default mode the request waits at a dead end for the person's choice; the same wording was left at the first reading on `docs/craft-pages.md`. "is refused another onboarding" is bounded by the page's next sentence.
- `docs/safety.md`: the list of what the program reads leaves out its own package and receipt; the questions it masks are the ones the program composes itself, not the ones a stage asks; "The files it keeps" lists this page's files, as on every page.
- `docs/story.md`, "Each expected result names the requirements it proves": with one requirement on the check the field is left out and the check's requirement is taken.

## Not done

- Nothing was run beyond the usage prints: every row rests on the code.
- Linux and macOS were not run.
- The generated blocks were not read: `product_docs.py blocks` compares them.
