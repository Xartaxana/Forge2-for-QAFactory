# Review t-11148ERL: product docs, first pages

Reviewed head: 0e5ad1ebe9 (diff from 01cbbe82). Line numbers are those of this head.

## Verdict lines

- factory/README.md: blocker -- F1 to F6 (F3 and F6 also concern the other page)
- factory/docs/free-request.md: fit_with_fixes -- F3 blocks (one false sentence); F7, F10, F11, F12 do not
- factory/cmd/factory/verbs_test.go: fit -- pages are read, both page rules can fail, pages do not count as naming a verb
- forge/factory-build.json package list: fit -- both pages reach the package, the package installs and runs
- overall: blocker -- five false or misleading statements and one missing stop, all text fixes
- failure_class: capability -- the pages were written from digests and these sentences were not held against code
- E1 no false sentence: blocker -- F1, F2, F3, F4, F6
- E2 usage block: fit -- equal to the program's output (rerun)
- E3 diagrams: blocker -- F2, F6; the other two hold. Syntax checked by reading only, no Mermaid renderer here
- E4 carriers: blocker -- F4; ceilings, 80%, 4 hours, 7 days, 5 listed, 10 questions, 1 MiB, 2 checkers and the choice words match
- E5 agreement of the pages: blocker -- F5, F6
- E6 negatives: fit_with_fixes -- F7; no hook, no network, no agent start confirmed
- E7 missing for a first reader: blocker -- F5; also F7, F9
- E8 test diff: fit
- E9 package list: fit
- E10 RULES and form: fit -- no Cyrillic (coordinator's control), no ids, no money amounts
- tests: fit -- the can-fail rows assert both page rules; the coordinator's probe killed the span rule
- duplication and consistency: none found: `pageVerbProblems` reuses `unshippedVerbs`, `withoutPages` feeds `unnamedVerbs`, `verbSources` stays the one reader
- code quality: none found: new functions are under 15 lines, nesting 2
- role judgment in code: none -- the test compares words with the usage table
- one road: fit -- no language, project or host branch in the diff
- factory node: not checked -- the builders' `project differs:`, `free agent:`, `similar:` and `friction:` lines were not given to me; the harness wording is F9
- VARIETY: fit -- no program behaviour changes
- otherwise: a page folder with no file -> `no source` failure; a code span naming no command -> reported; a host with no profile -> the program has a default form, the page omits it (F9); a plan problem that is not one of form -> the request goes on, the pages say it stops (F3)
- architecture: no AR-n touched; the package list's readers walked
- ratchets and exclusions: none raised in this diff; two `default:` lines on dashboard.yaml are in the coordinator's output, outside this diff
- class completeness: walked for each finding: the same claim on the other page, the diagram, the table; result under Seam and class notes
- replacement texts: F1 to F12 re-read; not re-read: none
- probe: none -- the tree is dirty (`M logs/journal/1e5c3234-...jsonl`, the live session journal); the coordinator's probe is on record

## Findings

### F1. README.md:144, blocks: a secret in an answer is stored unmasked

"Text that holds a secret is refused when it is to be recorded, or masked, by the shipped patterns and any you add."

False for answers. An answer holding `password = "<20 characters>"`, passed with `factory free said`, returned 0. It then stood verbatim in `questions/1.answer.md` and in `briefs/2-free_onboard.md` (run1.sh). Code: `ask.go::saidWrite` calls `feed.go::writeReply`, which has no secret check; `ask.go::partAnswer` puts the raw reply in the brief. Only prints are masked. Controls: the same text as a request is refused, and `free next` printed `<secret>`.

Correct: "Some texts are checked against the shipped secret patterns and any you add. A request or a knowledge row that holds a match is refused, text sent to `factory collect` is stored with the match masked, and questions and answers are masked when the program prints them. Files are not cleaned: your answer to a question is stored as you gave it, in `questions/` of the request record and in the brief that passes it on, and so is whatever the agents write. A pattern-based check can only find what its patterns describe."

Proposed node (id and owner from the coordinator): `install/swap.go::createIgnore` says "the record keeps them redacted", and the run shows it does not; `.light-factory/.gitignore` does not cover `free/`, so such an answer can be committed.

### F2. README.md:104-107, blocks: the diagram sends `stop` back into the work

`DE --> RUN` and `CE --> RUN` leave nodes reading "retry or stop" and "go_on or stop". `stop` ends the request: `free.go::endRequest`; run2 printed `state: stopped`. `CH --> END` is also not always so: after `undo` git is asked again, and an answer to the open questions starts more work (`ask.go::answerTurn`).

Correct, in place of lines 104 to 110:

```
    Q --> RUN
    AD --> RUN
    DE -->|"retry"| RUN
    DE -->|"stop"| FIN["The request ends"]
    CE -->|"go_on"| RUN
    CE -->|"stop"| FIN
    RUN -->|"work finished, something left to ask"| CH["You answer: the open questions, and keep or undo for files changed outside the allowed places"]
    CH -->|"your answers are taken in"| RUN
    CH -->|"nothing more to do"| END["You get the answer"]
    RUN -->|"work finished, nothing to ask"| END
```

### F3. README.md:30 and free-request.md:98, blocks: not every remaining plan problem stops the request

"If it fails again, a plan stops the request at a dead end" and "If a planning problem remains, the request stops".

Only a problem of the plan's form stops it. `run.go::problems` keeps knowledge problems apart and `run.go::planLeft` records them and goes on. In run2 a plan with a faulty `learned` field failed twice; the next print was the brief of the work step, with one `debt` row.

README: "A gate that finds a problem sends the step back once. If the plan's form is still wrong after that, the request stops at a dead end (below); in the modes where nobody is asked, it ends. Any other remaining problem is written down and the request goes on."

Free request: "If the plan's form is still wrong, the request stops; in the live mode it waits for your choice. A remaining problem with the project knowledge the plan names or adds does not stop it: a named row that does not exist is dropped, a faulty new row is recorded as a debt. For the other stages each remaining problem is recorded as a `debt` line and the request goes on."

### F4. README.md:26, blocks: the path exists only in the source repository

"the default in `factory/data/free-stages.yaml`". The package holds `data/free-stages.yaml`; from the project root it is `.light-factory/factory/data/free-stages.yaml` (`install/state.go::Approved`; package listing). The page ships in that package and gives other paths from the project root.

Correct: "The limit of two checkers is the default in the shipped table `.light-factory/factory/data/free-stages.yaml`."

### F5. README.md:79-91, blocks: the list of open questions at the end is missing

The section lists the stops but not this one, and free-request.md:110 has it. In run2 a `work` request with its work finished stayed `state: waiting` on one open question (`ask.go::openList`). A reader of the overview would take the finished answer for the end; the unfinished request then holds back the next start.

Add a bullet: "**The questions left open.** When the work is finished you get the answer and, as one list, the questions the steps left open. The request stays open until you answer all or some of them, or close it with `stop`; what was done is kept."

### F6. README.md:23 and node R at README.md:43, blocks: the wrong thing is called the result

"its account of the work is the result". The account is `work.json` (the table at line 123 calls it "the work account"). The answer is the agent's last message, also kept in a file (`assignments.yaml`, `free_execute`, step 4), as free-request.md:58 says.

Correct: "`work`: the planner, then one agent that does the work; its last message is the answer, which it also keeps in a file." Node R: "The worker's last message is the answer".

### F7. README.md:139 and free-request.md:120, does not block: what the look at changed files cannot see

`changes.go::list` runs git with `--exclude-standard` in the project's repository. In run2 a new ignored file was not listed and `out.txt` was. `START.md` states the limit; the pages do not.

Add on both pages: "It does not see files that git ignores or files outside the repository."

### F8. README.md:82, does not block: how far an `allow` reaches

"An `allow` holds for later requests too". It holds on the branch where it was given, and on every branch only when asked at the onboarding (`ask.go::banPart`, `opened.go::Standing`), as free-request.md:122 says.

Correct: "An `allow` holds for later requests on the same git branch too (on every branch when asked at the onboarding)".

### F9. README.md:53, does not block: other hosts look unsupported

"one profile per supported agent host (Claude Code and Codex)". With no profile the program printed a working default form: command place `.light-factory/qa-factory.md`, call in plain words (`adapter.go::register`).

Correct: "and profiles for two agent hosts, Claude Code and Codex; for any other host the program prints a default form of the command".

### F10. The two sentences the reader's test named, does not block

- README.md:85, "for those in no place you opened and none the plan names for the results". Code: asked about is every changed file except those in the factory's folder, in a place with a standing `allow`, or in a place the plan names for results; a file deleted in a results place is still asked about (`changes.go::exitChanges`, `madeHere`). The sentence is true but for that deletion. Replace the bullet's text after its title: "At the end of a request the program asks git which files changed since it began. It does not ask you about files in its own folder, in places where you allowed changes, or in places the plan names for the results (a file deleted there is still asked about). For the rest you choose `keep` or `undo`. Undoing is yours to do, and git is then asked again."
- README.md:30, "A step that left no record file is handed out once more without using that one return". Code: the extra hand-out is not the return, so a gate may still send the step back (`next.go::handCut`); run2 gave briefs 3, 4 (extra) and 5 (return). A step already sent back gets no extra hand-out. Correct: "A step that left no record file and was not sent back before is handed out once more; that does not count as its one return, so a gate may still send it back." Use the same sentence at free-request.md:98.

### F11. free-request.md:59, does not block

"`factory free status` shows that name once the request has ended." It shows it earlier too, while the request waits on the list of open questions (`state.go::waitingNotes`). Correct: "once the final stage's work is finished and its open questions are put to you, or the request has ended".

### F12. Small gaps, none blocks

- free-request.md:161-171: `runs.jsonl` is missing; agents write it when the request tests the product (`brief.go::slots`, `part_runs`). Row: "`runs.jsonl` | the agents' log of autotest runs, when the request tests the product".
- free-request.md:14: a `FACTORY_STORY` that is set but empty also refuses the start (`caller.go::SessionTicket`). Add: "or `FACTORY_STORY` is set but empty".
- README.md:146: "The story route: not built" uses a term the page never explains. Correct: "It has one way to work, the free request described here. A second, fixed flow for whole stories is not built."

## Test diff and package list

- `pageVerbProblems` reads each page twice, as prose and by one-line code spans; rows cover both. `TestShippedVerbsAreNamed` passes `withoutPages(texts)`. By reading, passing `texts` there instead would stay green today, since every verb is named elsewhere; the helper has its own row, so no row is asked.
- Not read by the test: a span with no `factory` in it (README.md:93, `free status`, `journal tickets`). Both were run and are right.
- `factory_build.py::package_parts` accepts the two names; `release.yml` and `install_smoke.py` take the package the tool assembles; `test_factory_build.py` configures its own list. My package digest equals the coordinator's (435ab484...).

## Seam and class notes

- F1: neither page repeats the claim; free-request.md:13 (requests) is right.
- F2: the free-request diagram shows "retry or stop" with no arrow back, so it is not false.
- F3 and F6 were walked on both pages, F4 on every path of both; no further case.
- No replacement names an unshipped command. The test must be run again after the fix.

## Spot-checks

- No network, no agent start: `"net|exec\.Command|net/http` over `factory/*.go` finds, outside tests, only git (`changes.go`) and the program's own dashboard build (`end.go`). The hits are the positive control.
- No hook: `hook` over `cmd` and `tools` outside tests: the ten lines I printed are comments (output cut at ten).
- Stop: `version`, `journal tickets` and `free status` returned 0; `host_adapter list`, `knowledge list`, `collect`, `free next` and `dashboard page` returned 1. `install` read in code (`main.go::commands`).
- `.gitignore`, `install.json`, the refusal before onboarding, the second onboarding refused, `allow` for every branch at onboarding: as the pages say, by run.

## Not checked

- Mermaid rendering; the CI run of the branch; Codex by run.
- `work_checked` end to end by run (read in code); `comparison` and `night` by run (read in code).
- The dashboard's shown content beyond its files, `unmeasured` and `rates.yaml` (grep only).
- `factory knowledge add` refusing a secret by run (the refusal was read in `save.go::factReason`).

## Trail

- Read whole: both pages, the diff, `START.md`, `free-stages.yaml`, `gate-rules.yaml`, `assignments.yaml`; `tools/free` (all non-test files); `cmd/factory/main.go`, `project.go`; `stop.go`, `opened.go`, `changes.go`, `swap.go`, `install.go`, `state.go` of install; `dashboard/end.go`, `cmd.go`.
- Read in part: `store.go`, `journal`, `collect.go`, `adapter.go`, `knowledge.go`, `verbs_test.go`, `factory_build.py`, `RULES.md` (headings, Text shown to a person, Universality, One action). The digests, the inventory, the capability map and the plan were not opened.
- Headers of t-11144ERL, t-11145ERL, t-11146ERL printed.
- `go test ./cmd/factory -run Verb -count=1` -> `ok factory/cmd/factory 0.152s`
- usage block diff -> no difference
- `factory_build.py package <scratch>` -> `435ab4843e099f01b1a6a4e55bba576a213c52f337fa238e1e4627052581817e`
- run1.sh, run2.sh in `/tmp/claude-0/s/114005936746/scratchpad/t-11148ERL-1/` (an installed copy in a scratch git project), tails:
  - run1: `my answer: password = "<20 characters>"` in the stored answer (the probe value is masked here by the coordinator: the commit gate refuses a staged secret); `reply used: ### reply 1 / my answer: <secret>` in the print
  - run2: `plan 2nd, problem remains -> Brief: .../3-free_execute.md`; `state: waiting`; after `stop` at the list `state: done`; after `stop` at a dead end `state: stopped`
