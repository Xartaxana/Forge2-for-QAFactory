# Review: product docs pages C (knowledge.md, safety.md), t-11168ERL

Reviewed head 5a74d28e (`git diff --stat 5a74d28e HEAD -- factory` is empty at HEAD 883f5d4b).

Coordinator's edit, 27.12.2026: the literal variable name in S1 and in the trail is replaced by a description in angle brackets, because the commit gate refuses the literal (row `aws-secret-name`); nothing else is changed.

## Verdict lines

- factory/docs/knowledge.md: blocker -- 10 blocking fixes (K1-K10), 4 not blocking; failure_class: capability
- factory/docs/safety.md: blocker -- 3 blocking fixes (S1-S3), 4 not blocking; failure_class: capability
- fit to the spec (Q1, Q2): blocker -- the bar "no false sentence" (E1) is missed by the sentences below; everything else read matches code or a run
- seams (Q3): fit -- two new files, nothing else touched
- class completeness (Q4): walked: conditions a sentence leaves out (onboarding end, scope, mode, source, route); universal words; instruction told as fact; quoted refusals; paths; the same claims in README.md and free-request.md
- tests (Q5): fit -- docs only, no test added or owed
- duplication and consistency (Q6): fit_with_fixes -- the older pages differ from code in three places, D1-D3; no other double text needs a merge
- code quality (Q7), CRLF (Q8), ratchets (Q9): none -- no code in the diff
- architecture and VARIETY (Q10): fit -- no producer, reader or stop changed
- judgment in code (Q11): fit -- none moved
- one road (Q12): fit -- no language, project or case branch in either page
- factory node: fit -- the plan 20261226 carries `project differs:` and `free agent:` for the page set; the pages name no harness as required
- otherwise: tried an onboarding that leaves no readable file (K1), a dotted key of a person-only table row (K4), a scope word of no known form (kept at project, page right), a mode other than live or night (K3), a flag that is a folder, link or junk (page right), a variable reference after an unusual name (S1)
- replacement texts: K1-K14, S1-S7, D1-D3 re-read against code and the runs; not re-read: none
- probe: none -- docs-only, no new behaviour

## factory/docs/knowledge.md

**K1, blocks (lines 30, 32).** "When the request finishes, the program writes the rows into project knowledge and then a mark that the project is onboarded." False when `onboard.json` is missing or not JSON: the request ends `done`, nothing is saved, no mark. Run: `state: done` / `not saved (onboard): onboard.json cannot be read after its gate, so nothing of it was saved`; the next ordinary start is refused. Code: `save.go::saveOnboard`. The same happens when `knowledge.yaml` cannot be read at that moment (`the onboarding marker was not written`).
Replace the sentence with: "When the request finishes and `onboard.json` can be read, the program writes the rows into project knowledge and then a mark that the project is onboarded." Add after "with no rows at all." in line 32: "If `onboard.json` is still missing or is not valid JSON, or `knowledge.yaml` cannot be read, the request also ends as `done`, but no mark is written and a line that begins `not saved (onboard)` says why; the project then has to be onboarded again."

**K2, blocks (line 28).** "The questions come in one turn, numbered, with the answers the agent foresees." Foreseen answers are an instruction in the brief; the program checks the numbers and the single ask only (`ask.go::questionCap`). My question 2 had no answers and was accepted.
Replace: "The text tells the agent to ask in one turn, with numbered questions and the answers it foresees."

**K3, blocks (line 38).** "With `FACTORY_MODE=night`, a question of the onboarding is recorded and not put to you". A permission question is not recorded but refused: `free: nobody is asked in this mode, so no change can be allowed`. `comparison` behaves as `night` here (both runs ended `done` with the mark) and is not named.
Replace: "With `FACTORY_MODE` set to `night` or `comparison`, a numbered question of the onboarding is recorded and not put to you, a permission question is refused, and the onboarding can finish and be marked without your answer."

**K4, blocks (line 82).** "A key or field outside the table is kept as a text row". Runs: `set secret_patterns.x` is refused with a `found:` source and with an answer (`secret_patterns takes no field`); `set areas.x` is refused with a `found:` source and kept as text with an answer. Code: `knowledge.go::keyRefusal`.
Add after the sentence: "Two exceptions: `secret_patterns.<name>` is refused with any source, and `areas.<name>` is refused unless the source is your answer."

**K5, blocks (line 94).** "To change it, say so in a request: a stage asks you and records the new answer." An instruction told as fact. The program makes no stage ask; it only refuses a row that cites no answer of that request (`knowledge.go::answerRule`), and the program, not the stage, writes the row at the end. Run: a row citing the new request's answer replaced the pattern; one citing a file was `knowledge not written`.
Replace: "To change it, say so in a request. The stages are told that only an answer you give in that request can replace such a row, so one of them has to ask you; the program saves the new row when the request finishes."

**K6, blocks (line 98).** "A row of another scope than `project` starts with the scope in parentheses." Run: `- KN-26: (not known yet) (stand:local) account unknown ...`.
Replace: "A row of another scope than `project` has the scope in parentheses in front of its text; a need has `(not known yet)` before that."

**K7, blocks (line 110).** "the rows the plan names". Run: the plan named KN-13 of `stand:local` and not the scope; the brief says `KN-13 not handed: its scope stand:local is not this request's` (`knowledge.go::handedTo`).
Replace: "the rows the plan names, if their scope is `project` or one the plan names; the rows of the scopes it names; and the `project` rows from your answers; the final answer also gets the index".

**K8, blocks (line 114).** "The stages write what they learned into their own files, and the program saves those rows when the request finishes". False for a row only in an earlier stage's file. Run on route `work`: a row in `plan.json` `learned`, none in `work.json`; `state: done`, the row is not in `knowledge list` and no line says so (`save.go::owners`, `silent`).
Replace the first two sentences with: "A request also adds knowledge. The stages write what they learned into their own files: facts, key values, ends of rows, and *needs*. When the request finishes, the program saves the rows that rest on your answers in it, those of one answer from one stage's file. Of the others it saves only the rows in the closing file (`save.json`, `work.json` or `plan.json`, by the kind of request); a row that stands only in an earlier stage's file is left out without a message."

**K9, blocks (line 114).** "The program does not save a row whose text is already live". False for a key row. Run: `commands.build: make` was live as KN-24; the same key and value came again and became KN-29 (`fact.live` compares `<key>: <value>` with the stored bare value).
Replace: "The program does not save a fact whose text is already live, and says `knowledge not written` with the reason. A key given again with the same value is written as a new row, unless the live one came from your answer."

**K10, blocks (line 9).** "The agent in your chat runs them". No shipped text tells an agent to run `knowledge add`, `set` or `stale`: a search of `factory/**/*.md` and `*.yaml` finds these commands only in the README usage block and these pages (control: `factory free next` is found in the texts). Rows come from stage files, saved by the program.
Replace the first two sentences with: "You do not have to type the commands below: most rows are written by the program when a request ends. You, or an agent you ask, can run the commands to look at what is kept or to correct it."

Not blocking:
- **K11 (lines 57, 94), missing.** `--supersedes` of a row from your answer is refused too (run: `KN-22 is from the person's answer ... and stays`). Add to line 94: "So is `factory knowledge add` with `--supersedes` naming such a row. For `areas` and `secret_patterns` a source that is not an answer is refused first, with the words quoted above."
- **K12 (line 61), missing.** Any existing place outside the project is accepted, not only a sibling repository's (run: `found:/etc/hostname` gave `ok`). Replace "a sibling repository's path is accepted" with "a path outside the project, such as a sibling repository's, is accepted".
- **K13 (line 132), missing.** Moving the file aside does not reset the question count. Run: after the move a new onboarding with 10 questions was refused, `1 are asked so far and this ask holds 10`. Add: "Questions asked in the earlier onboarding still count toward the 10."
- **K14 (line 112), missing.** After the one return an unknown row id is dropped and the request goes on; an unknown scope stops the request as any fault of the plan's form does (`run.go::planLeft`). Add: "If it comes back the same, an unknown row id is dropped, and an unknown scope stops the request."

Builders' points, all stated as they are: marked with no topics and no rows (line 32; run ended with a `debt` line), mark lost with the file (line 132; start refused), cap per version (line 28; `onboard.go::requestAsked`).

## factory/docs/safety.md

**S1, blocks (line 63).** "A value that is only a variable reference such as `${NAME}` is let through where a name is assigned one." Run: `<the secret access key variable name of one cloud provider>=${MY_SECRET}` in a request file is refused, and so is the bare name in prose (`secret-patterns.yaml` row `aws-secret-name` matches the name). `password=${...}`, `api_key: $...` and an `Authorization` line with a reference pass.
Replace: "A value that is only a variable reference such as `${NAME}` is let through after most names, for example `password=${NAME}`. The name of the secret access key variable of one cloud provider is itself a match, whatever stands after it, and so is a web address with a reference in the place of its password."

**S2, blocks (line 11).** "The program sees its own commands and the files handed to them. It does not see what an agent does with other tools." It also reads git (this page, line 107), its own records and, for the dashboard, the session files of the agent host (`dashboard/capture.go`; dashboard.md says so).
Replace: "The program acts only through its own commands. Besides the files handed to them, they read the factory's records, what git says has changed and, for the dashboard, the session files of your agent application. The program does not watch or hold back what an agent does with other tools."

**S3, blocks (line 127).** "The secret check covers the text handed to the program's commands." Contradicts the table: a reply given with `free said --file` and a question given with `free ask` are stored as given. Run: the probe value stood whole in `questions/1.answer.md`, `questions/1.json` and the next brief.
Replace: "The secret check covers only part of the text handed to the program's commands, as the table above shows. It does not clean your repository, the agent's chat or the files agents write." Line 129 can then go.

Not blocking:
- **S4 (table), missing.** A checker's reply given with `factory free said` and `--checker` is stored as given in `checks/<n>.said.md` (`feed.go::writeSaid`). Add the row: "| a checker's reply passed with `factory free said` and `--checker` | stores it as given | nothing extra |".
- **S5 (line 65).** "passed in a trial run" speaks to a developer. Replace the sentence with: "Other encodings are not: a token written in base64 passes unless something else in the text matches."
- **S6 (line 99), missing.** Following the refusal's advice also removes the onboarding mark. Add: "Moving the file aside also removes the mark that the project is onboarded, so the next ordinary request is refused until it is onboarded again."
- **S7 (line 118).** The `request.md` left out is `.light-factory/request.md`; the copy in each request folder is not left out. Replace the last sentence with: "That file does not leave out the request folders under `free/`, which hold your request and your replies, so look at them before you commit the `.light-factory` folder."

Builders' points: reply stored as given and passed on (table, line 83), base64 (line 65), pattern fixed from the command line (line 97; `set` and `stale` refused) and `.gitignore` without `free/` (line 118) are stated as they are. "Cannot write the flag" matches `stop.go::set` and `notStopped`; masking with `resume --file` is now shown by a run (`<secret>` in `stages.jsonl`, the value nowhere in the record).

## Where the older pages and code disagree (E6)

Code supports the new pages. These are proposed fixes of this round, in files outside this review's pages; owner: the coordinator of the product-docs node L-686DJU.
- **D1, factory/README.md.** "at most ten over the project by default": the count is per onboarding version. Replace with: "at most ten under one onboarding version by default".
- **D2, factory/docs/free-request.md.** "The program onboards a project again only when a newer version of the program asks for it." It also does so when the mark is gone or was never written (K1, moved file). Replace with: "Once the mark stands, the program onboards the project again only when a newer version of the program asks for it."
- **D3, factory/docs/free-request.md.** "It leaves knowledge rows about the project and a mark that onboarding is done." Same gap as K1. Replace with: "When its file `onboard.json` can be read at the end, it leaves the knowledge rows and a mark that onboarding is done."

## Spot-checks

All refusal texts and printed lines quoted on both pages were compared with output or the string in code: no difference. Paths named: all seen on disk in the scratch project or built by code. Commands and options: as in the usage output. No Cyrillic in either page (0 lines).

## Trail

Read in full: both pages, factory/README.md, docs/free-request.md, craft/onboarding.md, data/knowledge-keys.yaml, data/secret-patterns.yaml, tools/knowledge, tools/stop and tools/secret_rows (no tests), tools/free ask, save, onboard, brief, next, run, feed, free, entry, readonly, mode, cmd/factory main and project. In part: tools/free state and changes, tools/paths, local, install/swap.go, dashboard/blocks.go, data/assignments.yaml (by row).

Runs, in scratch folder t-11168ERL-1 (projects proj, p2 to p5, installed from pkg3):
- `knowledge add|set|stale|list`, 45 calls -> e.g. `ok KN-1`, `kept at project: stand:foo is not known`, `stored as entry KN-10: no factory tool reads commands.lint`
- `free start --request-file` before onboarding -> `free: the factory gets to know a project once before its first request`
- onboarding asks: 11 questions -> `asks at most 10 questions in all`; second ask -> `the onboarding asks once`; `--ban write` -> `question 2 recorded`
- onboarding with `topics` empty -> one return, then `state: done`, `debt: ... must be a non-empty list`; again -> `this project was onboarded (request ..., onboarding version 1)`
- p2 bad JSON, p3 no file -> `not saved (onboard)`; p4 night, p5 comparison -> event `onboarded`
- `stop`, second `stop`, 11 commands under it, install into it, flag as empty folder, full folder, link, junk; data folder moved -> as the page says; all stops lifted
- `knowledge.yaml` broken -> `project knowledge: unavailable`, start allowed; over 1 MiB -> `larger than 1 MiB`; broken pattern -> `this blocks every command`, `stop` and `version` ran; moved aside -> start refused
- 16 request files for the secret check -> refused: token, percent and backslash forms, AWS name (2), address (2), long password, key block; passed: base64, short password, file names, 4 references
- `collect words`, `collect finding` -> `A secret or a mail address was removed from your words.`
- two `work` requests to the end -> `knowledge handed: 7 of 19 rows`, `knowledge written: KN-28, KN-29`, changed files asked `keep` or `undo`
Not run: a `work_checked` request (final-stage and checker briefs read in `brief.go::knowledge` only); a flag that cannot be written; Windows.
