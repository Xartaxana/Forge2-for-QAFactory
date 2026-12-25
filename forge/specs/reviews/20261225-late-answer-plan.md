# Plan review: an answer after the end (L-664CWD), task t-11079JOR

Reviewed: `forge/specs/20261225-late-answer-spec.md` at d7bdae9e. Overall: **blocker**, failure_class: spec. Three small text fixes (1, 2, 3) clear it; the design itself holds. Paths without a root are under `factory/tools/`.

## Verdict lines

spec against D-122CWD: fit_with_fixes -- one row, verbatim but for masking, nothing reopened, place printed; the decision's "record does not change" is met only with X5; fixes 2, 5, 6
changes X1 to X5: fit_with_fixes -- all five premises reproduce in the code; X5 breaks no stage reader but ends one road the draft does not name (fix 5); X1 claims more than it holds (fix 4)
forks F-a to F-e: fit_with_fixes -- F-a (a) fit, needs fix 1; F-b fit, one place can go (fix 9); F-c (a) fit in intent, blocked by the flag check (fix 3); F-d (a) fit; F-e (a) fit, `handedTo` reads as the draft says
edges and otherwise: blocker -- `--option` runs into a refusal loop (fix 3); a raw-words file is left open to a commit (fix 1); a stored question carries a command (fix 2)
tests: fit_with_fixes -- the rows guard real doors, but the cap of 95 lines would cut the masking row; fixes 7, 8
readers: fit_with_fixes -- three readers are not named: `install/swap.go` (fix 1), `knowledge.Answers` after the end (fix 5), the craft page on the person's words (fix 6)
one road: fit -- one store, one write path (`add`, `save`), one `Theirs`; free request and story take the same command; no language, project or harness name enters the code
factory node: fit -- `project differs:`, `free agent:` and the harness answer are present and true; the door is a command and two files

## Sub-questions

- Q4 class completeness: line below.
- Q6 duplication: none found beyond reuse. Grepped `Cited(`, `fromAnswer`, `"answer:"` over non-test Go: every site that asks "is this row theirs" is in the draft or rightly left (`keyRefusal`, `event.validate`, `keys.go`, `handedTo`, `save.go::owners`).
- Q10 VARIETY: fit. No unknown state blocks or defaults; any words are kept.
- otherwise: tried an unforeseen case at each choice. State `resumed`: today's road. An option the question never offered: kept. Option with a broken `questions/1.json`: loop, fix 3. Store fault: refused with the store's door. An agent in a new chat with no id: fix 6b.
- The dispatch's special points: (1) fix 5; (2) fix 4; (3) fix 6; (4) fixes 7, 8; (5) fix 9.

## Findings and fixes

1. **Blocks. Spec 2.3 and `owns`.** `.light-factory/asked.md` holds raw words and is not ignored by git. `install/swap.go::createIgnore` writes `/request.md` and `/reply.md` into `.light-factory/.gitignore` for exactly this reason ("hold the person's raw words on their way in"). Input: a question with a token in it, given by `--asked`, then `git add .` -> the unmasked token is committed, against E7. Add to `owns`: `factory/tools/install/swap.go`, `factory/tools/install/install_test.go`. Add `/asked.md\n` after `/reply.md\n` in `createIgnore`, name the file in its comment, and change the substring in `install_test.go` ("/request.md\n/reply.md\n/stopped.json*\n"). `createIgnore` keeps a `.gitignore` that exists, so a project installed earlier does not get the line. Proposed node, id from the Lead, owner the coordinator of this track: an update adds missing lines to a kept `.light-factory/.gitignore`.

2. **Blocks. Spec 2.4, `lateQuestion`, "Return `qs[n-1].Text`".** The text of a permission or changes question ends with the line `For the agent only: factory free said --task <id> --question <n> --option <the word>` (`assignments.yaml`, `ban_question` and `changes_question`, joined in `ask.go::banPart`). Stored as it is, that command goes whole to every later stage whose plan names the row, inside a row marked `(their answer)`. The person never saw the line: `command_text` tells the agent to leave it out. Replace the sentence by: "Return `qs[n-1].Text` without its lines that begin `For the agent only:` (`regexp.MustCompile("(?m)^For the agent only:.*\n?")`, replaced by nothing): the person was shown the question without them." T1's fourth call then also checks that the row does not hold `For the agent only:`.

3. **Blocks. Spec 2.5, 2.4 steps 2 and 5, 2.1 step 2.** `saidFlags` runs first and refuses `--option` without `--question` ("name --question <n>"). Two refusals of the draft send the agent there: `questions/<n>.json` unreadable -> "name the question by its own words: --asked", and a question over 2000 bytes (a changes question lists paths) -> "give it with --asked". Input: `said --question 1 --option undo` on an ended request with such a question -> told `--asked`; `said --asked f --option undo` -> told `--question`; no refusal names the way that works, against RULES (Refusals and doors) and the draft's own "`--asked`, which always works". In 2.5 add: "In `saidFlags` the third case becomes `a["option"] != "" && a["question"] == "" && a["asked"] == ""`." In 2.8 the `Usage` form becomes `free said --task <id> --asked <file with the question's words> (--file <file> | --option <the chosen word>) (a request that has ended)`. Add to T1 a call `--asked` with `--option undo`: kept.

4. **Fix before merge. Spec 2.1 comment, X1, E12.** "Neither the command line nor a stage can" write a late row is not true: `free said` is a command line, and any session, a running stage's agent included, can call `free said --asked q --file r` on an ended request and get a row marked `(their answer)` that `knowledge stale` then refuses to end. This is no new power: today an agent can `ask`, `said` and cite `answer:` itself. But the older road shows in a request's `status`, this one only in the store. Say it as it is. Comment: "`free said` on an ended request alone writes it, through AddLate; SourceForm takes no such form, so `knowledge add` and a stage's record file cannot." E12, second column: "refused by `SourceForm` at `knowledge add` and at a stage's gate; `free said` itself cannot tell who wrote the words, as on a request that goes on". The unexported `late` field is sound: only package `knowledge` can set it, `DecodeJSON` cannot, and the row it makes passes `validateEntry` on every later read. What it skips in `validateNew` is replaced (`AddLate` bounds both texts, scope is a constant, the id passed `lookup`).

5. **Fix before merge. Spec X5 paragraph and section 5.** One road ends that the draft does not name: `knowledge.Answers` = `free/answers.go::AnswerOf` reads `questions/<n>.answer.md`. Today a question open at the end can be answered later and then cited (`knowledge set <key> --source answer:<id>/<n>`), which is how a key only the person may set gets its value. After X5 that citation is refused ("has no answer to cite"). It fits D-122CWD and E10. Add to "What is lost": "a late answer cannot be cited as `answer:<id>/<n>`, so it sets no key; a later request asks for the key and cites that answer." No other reader breaks: the briefs read only their own open request, `story_rows.go::bugEnd` still has replies given just before the end, and the dashboard and `measure/tools/arm.py` do not read answer files.

6. **Fix before merge. Section 5 and 2.10.**
   (a) `factory/craft/questions-to-person.md`, "Where their answer acts", says project knowledge keeps the meaning of their words, "never their words". Name it as a reader: "unchanged: it rules what a stage writes; after the end no stage is left to phrase the row, and D-122CWD asks for the words".
   (b) The changed command text needs an id, and `free status` without `--task` lists unfinished requests only (`entry.go::listOpen`). In a new chat the agent has no road to it. In the second step write: `a request that has ended is not gone on with, but an answer to one of its questions is still kept (the last step); when its id is not known, <factory> journal tickets, then <factory> journal tickets --ticket <t>, lists earlier requests.` (commands in backticks, as in the other steps).

7. **Fix before merge. Section 2, `estimate:`, and 2.11.** T1 to T6 as written need about 165 test lines (my estimate: T2 alone is a table of about 18 rows), not 95. Counted by forge/TESTING.md item 5 on the whole branch over main: tests 3701 + 165 = 3866, code 4096 + 95 = 4191 nonblank Go lines under `factory/`. It fits. Write "tests about 165 lines"; else the builder stops top-down at 95 and T4 to T6 are lost, the masking row among them. Order by strength: T1, T5, T2, T4, T6, T3. If rows must go, the weakest first: in T2 `--asked` twice, `--asked ""`, the wildcard (all three are `local.Options`), then unknown task; in T3 the runner-led case.

8. **Fix before merge. 2.11, change row.** `ask_test.go::TestAskAndSaidRefusals` has a header comment that states the old behaviour ("after `done` kept, this request has ended"); change it with the check.

9. **Does not block. 2.7 first bullet (minimum code).** The door in `refusal` can go. That refusal already names `factory free status --task <id>`, which prints the door. Dropping it saves one edit and half of T6. The other parts are needed.

10. **Does not block. 2.2.** `knowledge.go`'s comment on `fromAnswer` names `answerRule` among its readers; after the change that is false. Add: "in that comment drop `answerRule`; `Theirs` is its test".

## Claims checked

- Step 4 of 2.1 against 2.2: no contradiction. `Add` -> `add` -> `validateNew` returns at `late`; `placed`, `moved` and `filed` leave a project row alone. Masked text over 2000 bytes is not judged again.
- The mask in T5: the free tests' redactor writes `[redacted]`. Traced through `Redacted` on the two-line text: the one-line reading hides nothing more, so the row keeps its other words.
- Complexity: `said` counts 15 today by hand (`&&`, `||` and each `if`), so the split is needed; after it 13, `saidLate` about 12, `view` 13.
- Order of checks: a runner-led request that ended is not `runnerLed` (`StateClosed` is tested first), E8 holds. `--checker` on an ended request reaches `agentLed` -> `refusal`.
- Print pins: tests read the end print by substring only.
- The golden: `test_score.py` slices it at the entry line and `command place:`, not at the two sentences.

## Seams with the session on `main`

The safety block text and `changes.go`: not crossed. Crossed: node P3c of `forge/specs/20261225-safety-phase3-spec.md` edits `free/state.go::view` (closed case, its list is the last block printed) and `free/free.go::status`. This node's line stands after `lastQuestions`, well before that block, so both can stand; whoever merges second keeps P3c's block last. `craft-pages.yaml` and the golden are not in P3c's files. The build named in the report: not crossed. No commit on `origin/main` beyond this checkout touches `factory/`.

class completeness: walked flag pairs (`--asked` with each of `--question`, `--option`, `--file`, `--checker`; found fix 3); files that hold raw words (`request.md`, `reply.md`, `asked.md`; fix 1); kinds of stored question (plain, list, bug, permission, changes; fix 2); readers of the person's row (`answerRule`, `wholeRows`, `handedTo`, `keyRefusal`, `validate`, `owners`, `ending`; none missed); readers of the answer file (fix 5); dispatch siblings: "said on a request not ended" unchanged but for the `--asked` refusal, "free resume on an ended request" still refused

replacement texts: fixes 1 to 10 re-read; not re-read: none. Traced fix 3 on `--asked` with `--option` (ended: kept; live: refused at step 1), `--option` alone (refused as today), `--question` with `--option` (as today); fix 2 on a permission text (last line goes), a list whose entry holds the phrase inside a line (kept), a plain text (unchanged).

probe: none -- a plan gate, no code

## Trail

- Read whole: the draft, the brief, `knowledge/cli.go`, `free/answers.go`. In part, around the functions named above: `knowledge.go`, `ask.go`, `next.go`, `state.go`, `free.go`, `save.go`, `feed.go`, `story_rows.go`, `local/store.go`, `package_data.go`, `options.go`, `swap.go`, `adapter.go`, `project_test.go`, `journal/commands.go`, `craft-pages.yaml`, `assignments.yaml`, `factory/RULES.md`, `questions-to-person.md`, the thin pass README (F6), the Lead's decisions, the phase 3 spec (P3c), the readers file.
- `git diff origin/main...HEAD -- 'factory/*_test.go' | grep '^+[^+]' | grep -cv '^+\s*$'` -> 3701; the same for non-test `.go` -> 4096.
- `git log HEAD..origin/main` after a fetch -> 3 commits; files: `owner-words.yaml`, `worklist.yaml`, one `hand.md`.
- `grep "answer\.md"` over Go, Python and data (control: finds `ask.go` 89 and `feed.go` 134) -> no reader of answer files outside `free/`.
- `grep "is not gone on with\|they are a new request"` over `factory`, `forge/tests`, `measure` -> `craft-pages.yaml` and the golden only.
- Not run: any test or build, by the dispatch. Line and complexity counts above are by hand unless a command is given.
