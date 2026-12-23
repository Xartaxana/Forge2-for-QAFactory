# Fixes after the outside review of version 1.0.0 (the Architect, 23.12.2026)

Source: the review of the published version 1.0.0 by an outside agent in a Codex session of 23.12.2026, kept verbatim in `forge/specs/reviews/20261223-astra-release1-audit.md`, with its test in `forge/specs/reviews/20261223-astra-release1-audit-test.go.txt`. The Architect compared it with the code at commit ceaafff9, with the plans and with the owner's words, and she answered (chat with the Architect, session fb76fde5, 23.12.2026). Her go-ahead for this work: «чиним сейчас».

The four nodes below land in version 1.1.0, which is not published yet (`forge/specs/20261222-1.1.0-release-notes.md`).

## What is taken, what is not

Taken, four nodes: G1, G2, S1, S2 below.

Already closed by version 1.1.0 (the review read 1.0.0): the launch limits nobody applied and the one tool set of the free stages (the free rows left `launches.yaml`); the second harness falling back to a single context (one road: the agent in the chat leads the stages, W-699IMT); the launch code.

Not taken, by her words:
- the manual-pass page and its tie in the plan gate stay as they are: W-703NRG («это страницы для тестирования продукта, а не документов. Так что оставляем»); the tie itself is W-630LOQ and W-637LOQ;
- onboarding before the first request stays: W-640LOQ;
- no short route and no standalone light entry: W-696IMT;
- the cost page and the idle code of the story flow stay: W-691IMT, W-557AMX;
- the comparison that separates the gain of the pages from the gain of the checkers is not moved up: W-704NRG (the runs already show it: the executor with every page misses defects the checkers find);
- the craft pages the review proposes are not written now; they are named in the work list beside the planned pages: W-702NRG.

## Facts the nodes rest on

| fact | carrier | result |
|---|---|---|
| The work gate accepts a done action with no evidence, an empty or non-list evidence, a folder as evidence, an empty done row and a skipped action with no reason; the final gate accepts a defect with no file | the review's test run through a Go overlay against `factory/` at ceaafff9: `go test -overlay <overlay.json> -count=1 -run TestAuditEvidence -v ./tools/free` | 4 controls pass, 7 cases accepted that the rule lines refuse |
| The rule lines already promise it | `factory/data/gate-rules.yaml` rows T2 and T4, field `debt` | T2: "what was done with evidence that exists, or what was not done and why"; T4: "each defect's file" |
| Real records already keep the form | `measure/runs/20261223-gate-evidence-premise/notes.md` | 6 requests, 40 done rows, 71 evidence items, 8 skipped rows, 14 defects: none would be refused |
| `gateSave` judges a path with `isFile`, `gateWork` with a bare `os.Stat` | `factory/tools/free/gates.go::gateWork`, `::gateSave`, `::isFile` | a folder passes T2 and not T4 |
| START.md sends the reader to a data key that is gone | `factory/START.md`, section Recover the assignment, names the common `path_line` of `data/craft-pages.yaml`; the key left in commit 62c73b30 | the key is in no file of `factory/` |
| The command text has the reply given as `< <reply file>` | `factory/data/craft-pages.yaml`, `common.command_text`, the fourth line | PowerShell 5.1 on this machine: "The '<' operator is reserved for future use"; the review saw the same on 7.6.9 |
| `free said` reads the reply from standard input only | `factory/tools/free/next.go::readReply`, `::said`; the flag table in `factory/tools/free/free.go` | no file flag; `free start` takes `--request-file`, `free ask` takes `--file` |
| The plan gate refuses any count of main targets but one | `factory/tools/free/gates.go::targetProblems` | "exactly one is main" |

## Node G1: the work gate and the final gate hold what their rule lines say

Where: `factory/tools/free/gates.go::gateWork` and `::gateSave`; the T2 row of `factory/data/gate-rules.yaml` (field `door`); the table of `factory/tools/free/gates_test.go`.

Behaviour, T2 (`work.json`):
1. `done`, when present, is a list, and `not_done`, when present, is a list; another type is a problem naming the key (as `gateSave` already does for `defects`).
2. Every row of `done` is an object that names its evidence: `evidence` is a non-empty list of strings. A row with no `evidence`, a non-list, an empty list or a non-string item is a problem that names the action and the door: name the file that shows it, or move the action to `not_done` with why.
3. Every evidence path is inside the project and is a regular file there, judged by `isFile` (the one judge `gateSave` uses). A folder is not a file.
4. Every row of `not_done` is an object with a non-empty `what` and a non-empty `why`.
5. Unchanged: both lists empty is a problem; the `learned` rows and the account of the targets are judged as today.

Behaviour, T4 (`save.json`):
6. Every row of `defects` is an object with a non-empty `file` that is a file of the project. No `defects` key, and an empty list, stay legal: a request with no defect is no problem.

The `door` of row T2 is reworded to say the same doors as the refusals (name the evidence file, or move the action to `not_done` with why; give a skipped action its why). The `debt` lines of T2 and T4 do not change: the code moves to them.

Direction of error: toward the refusal. A refusal costs one return to the stage with every problem listed at once; what the stage still leaves is named under the answer as debt, and the request goes on (the present behaviour of a T2 or T4 refusal, unchanged). An acceptance of a record with no evidence loses what the rule line promises the checkers and the person.

Edges, each with what it protects:
| input | outcome | protects |
|---|---|---|
| done row, evidence one existing file | accepted | the control: the gate still passes a whole record |
| done row, evidence names a missing file | refused | evidence exists |
| done row with no `evidence` key | refused | a done action is shown |
| `evidence: []` | refused | the same |
| `evidence` is a string, a number or an object | refused | a wrong type never reads as "nothing to check" |
| evidence item that is not a string | refused | the same |
| evidence names a folder | refused | a file, not a place |
| evidence path outside the project | refused, the present text | the record names only project files |
| `done: [{}]` | refused (no evidence) | an empty row is no account |
| done row that is no object (a string, a number) | refused | the same |
| `done` or `not_done` that is no list | refused, naming the key | a wrong type never reads as empty |
| `not_done` row with `what` and no `why`, or `why` of spaces only | refused | a skip has its reason |
| `not_done` row with `why` and no `what` | refused | a reason names what it is about |
| only `not_done`, every row whole | accepted | work honestly not done passes the form gate |
| defect with an existing file | accepted | the control |
| defect whose file is missing | refused, the present text | the person can open it |
| defect with no `file`, or an empty one | refused | each defect's file |
| defect that is no object | refused | the same |
| no `defects` key; `defects: []` | accepted | a clean result is legal |

Every problem of a file is returned in one list, as today. No problem text names a path or tool the stage cannot use (P15).

Not judged here, on purpose: whether the evidence shows what the row claims. That is the checkers' and the final stage's judgement (P27); the gate checks the form of the record only.

Tests: rows of the existing gate table in `gates_test.go`, one row per input class of the table above; `expected from:` this spec. The review's eleven cases are a starting list, not a file to copy.

Siblings to walk in the same round (an enumeration with a verdict per place in the hand-back): every place of `factory/tools/free/gates.go` and `factory/tools/free/onboard.go` where a record names a path, and every use of `list(` there whose wrong type reads as an empty list. A place inside T1, T3 and T5 with the same defect is fixed here; a place outside these two files is reported, not fixed.

## Node G2: one or more main targets (W-701NRG)

Where: `factory/tools/free/gates.go::targetProblems`; the planner's text and the look-share line in `factory/data/assignments.yaml`; their rows in `gates_test.go` and the brief goldens under `factory/tools/rows/testdata/`.

Her word W-631LOQ asked that the agent look over the whole scope and not spend itself on the first target met; one main target with half of the time was her example («Со страницами это только пример»). W-701NRG: several main targets are allowed, every target stays accounted.

Behaviour:
1. `targetProblems` refuses a list with no main target ("at least one is main") and accepts one or more. Every other check of the list stays: a name per target, no name twice, a weight of main or ordinary.
2. The refusal of an absent list says "at least one of them main".
3. The planner's text: at least one target is `main`, the part or parts the person named as mattering most, else the one the request leans on most; more than one only when they matter equally; the rest are `ordinary`.
4. The look-share line: the main targets together get about half of the looks, shared equally among them; the others share the rest equally; when every target is main, all share equally. The rest of the line stays (the next look goes to the target furthest behind its share; shares cap nothing).
5. The account of every target at T2 and T3 (looks, or why not looked) does not change.

Edges:
| input | outcome | protects |
|---|---|---|
| one main, others ordinary | accepted | the present plans stay valid |
| two or more main | accepted | two parts that matter equally (W-701NRG) |
| every target main | accepted; shares are equal | no hidden ceiling |
| no main | refused | the planner still says what matters most |
| a single target, main | accepted | a scope of one part |
| a single target, ordinary | refused | the same rule, no special case |
| a weight that is neither word | refused, the present text | the weight is one of two words |

Siblings: every reader of a target's weight in `factory/` (code and texts) is named in the hand-back with its verdict; one that assumes a single main target is fixed here.

This node changes what a planner and a tester are told, so tests prove the gate only. Its live proof is the walk of version 1.1.0 (L-577IMT); until then it is coded, not verified by a live run.

## Node S1: `free said` takes the reply from a file

Where: `factory/tools/free/next.go::said`, `::readReply`, `::saidCommand`; the flag table and `Usage` in `factory/tools/free/free.go`; `factory/tools/free/ask.go` (the refusals that name standard input); `factory/tools/collect` (the `words` verb); every text that tells an agent to give words on standard input: `factory/data/craft-pages.yaml` (`common.command_text`), `factory/data/assignments.yaml`, `factory/START.md`; the goldens that hold those texts; the 1.1.0 release notes.

Why a file: the reply is the person's words, kept verbatim (provision 7). A shell redirection is not one way in every shell: PowerShell refuses `<`, and its pipe may re-encode the text. `free start` and `free ask` already take a file. One action, one way (P31).

Behaviour:
1. `free said --task <id> --question <n> --file <file>` and `free said --task <id> --checker <n> --page <p> --file <file>` read the reply from the file. The file is read by the one reader the request file has (`readRequestFile`, given the noun it prints): any readable path, at most the record bound, not empty, the bytes kept as they are.
2. Standard input is no longer read by `said`. Without `--file` and without `--option` the command refuses with the usage line, which names `--file <file>`.
3. `--option` answers stay as they are and read no file; `--option` together with `--file` is refused by usage (a closed answer carries no words).
4. `factory collect words` takes `--file <file>` the same way and no longer reads standard input (the same class: words given on standard input).
5. Every text that names standard input or `< <reply file>` for these two commands names `--file <reply file>` instead: the command text (the agent writes the reply to the reply file with its file-writing tool and gives it as `--file`), the question prints, the checker print (`saidCommand`), the refusals, START.md.
6. The 1.1.0 release notes gain one line under "What is gone": `factory free said` and `factory collect words` take their text from a file, `--file <file>`; standard input is no longer read.

Edges (outside input: the person's words and a path):
| input | outcome | protects |
|---|---|---|
| a file with one line of Latin text | recorded | the control |
| Cyrillic, several lines, CRLF line ends | recorded byte for byte | her words verbatim |
| a file of exactly the record bound | recorded | the limit, AT |
| one byte over the bound | refused, naming the bound | the limit, BEYOND |
| an empty file; spaces and line ends only | refused: the reply file is empty | no empty answer |
| a missing file; a folder | refused, naming the path as given | a door, not a trace |
| no `--file`, no `--option` | usage refusal naming `--file` | one way |
| `--file` with `--option` | usage refusal | a closed answer is its token |
| a UTF-8 byte-order mark at the start; bytes that are not UTF-8 | whatever the request file's reader does today, unchanged and named in the hand-back | one reader, no second rule |
| a path with spaces; a relative path | read from the current folder as the request file is | the same reader |

Not owned: `factory/cmd/factory/record_cli.go` also reads standard input; it is the story flow's idle code (W-691IMT, item 3: not grown, judged again with the story flow) and no instruction names it. It is named in the hand-back as moved to the story flow's design, not changed.

Tests: the tests that feed `said` through the `stdin` variable give a file instead; the edge rows above join the existing table of `said`. The `stdin` variable leaves `next.go` if nothing reads it.

## Node S2: START.md names only what the package holds

Where: `factory/START.md`, section Recover the assignment.

Behaviour:
1. The sentence that names the common `path_line` no longer does. With the executable missing the reader is told: use `actions` and the pages' `read_when` lists in `data/craft-pages.yaml`, read the applicable pages, and say in chat which actions you took and which pages you read for each.
2. A walk of the whole file: every data key, file and command START.md names exists in `factory/` at this head. The hand-back lists each name with found or fixed. A name that does not exist is corrected in START.md; the code is not changed to fit the text.

If `factory/cmd/factory/verbs_test.go` already checks the commands a text names, the hand-back says what it covers; no new check is built for data keys in this node.

## Shared

Non-goals: no change to the story flow's code (`record`, `exit_check`, `routes.yaml`, `stages.yaml`); none to the cost page, onboarding, the tie of deep-look and manual-pass, the craft pages; no new command; no publication.

Order: one builder, one branch; the four nodes touch the same files (`gates.go`, `assignments.yaml`, `START.md`).

`project differs:` nothing in the four nodes reads a project's own format: the gates judge the factory's own record files, the reply file is the factory's own input, START.md is the factory's own text. A project that keeps evidence elsewhere names it in the request, and the evidence path in the record is any file of the project.

`free agent:` a free agent keeps no record, so the gates cost it nothing; what they add is that a done action with nothing to show cannot pass as done. The file form of the reply removes a failure a free agent does not have (a shell that refuses the redirection).

Estimate of new non-blank code lines, tests apart: 90.

Witness: `go test -count=1 ./tools/free ./tools/collect ./tools/rows ./cmd/factory` run from `factory/`, with its tail in the hand-back; the wider checks run on CI.
