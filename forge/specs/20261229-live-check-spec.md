# Spec: the live check of the story's new rules on a copy of MyBooks (L-329JGZ, L-740CWD, L-741CWD, L-742CWD, L-744CWD)

**The price first.** The form ruled (F1 (d)) costs about 5.7 USD (estimate), not the 2 to 4 the owner was told (section 6); a whole story about 9 (7 to 11). For 4 USD the same run can only be ended at its second stop (about 2.5): the history at the stop and the reasons of the modes, no late requirement at all. The run has two price gates.

designer: forge/specs/20261229-live-check-spec.md (t-11636CWD)
source: forge/specs/20261229-live-check-brief.md
variety: none -- a measuring run on one product; nothing of `factory/` changes
The planted places are not in this file.

## 1. Facts

- F-a. `arm.py::squash` makes every clone ONE commit on purpose (L-472LOQ: a run read the seeds from `git show`). A planted history does not survive `prepare`; it is put back after it (step 5, F4).
- F-b. `arm.py::segment` gives the whole input at the start and closes it: no second message into a running turn.
- F-c. Way (2), `factory free said` from a second shell during the run, was measured on 25.12.2026 (`measure/runs/20261225-story-thin/README.md`, "The trial's RESULT"): the replies stood in the next brief. That package was older; today the road is `ask.go::saidNow`, `late`, `withMidwork`, held by `stop_test.go::TestWordsWhileAStepWorks`. The tests show the hand-over, not that a tester acts on it: that is what is paid for.
- F-d. By way (2) the text for the subagent is printed to the operator, not to the chat's agent: the tester gets the words with his next part or before the step is closed, not at once.
- F-e. The chat's agent is told to pass words on "while a subagent works, do not wait for its end" (`factory/START.md`). A running `claude -p` whose input is kept open hears them (N1, measured: `measure/runs/20261229-live-check/say-measure.md`): the word reached the subagent between two of its tool calls, 50 s after it was said and 91 s before the subagent ended.
- F-f. The second stop prints requirements, checks, assumptions, added pages, delivery (`free-stages.yaml`), not `findings`. `Not built:` and `Beyond the story:` reach the person there only in the question the second reader asks beside the stop.
- F-g. `stand.ps1` takes `-StandRoot`; its ports are fixed (arm `free`: 3001, mail 8026, PostgreSQL 5433), and `arm.py::ARMS` puts both arms on `free`.
- F-h. `mode_why` is not yet in `needs` of `checks` here (`record-schema.yaml`): L-744CWD is still a spec.
- F-i. The catalogue has search, category, author, price, sort (`bookService.ts::BookListFilters`), a `Clear` button and "No books found" (`HomePage.tsx`), no stock filter. The seed holds a book with none in stock and one with one. `truth.yaml` names the catalogue once, as "not a bug"; its bugs are about cart and orders.
- F-j. `C:/QAFactory/mybooks-live` and `C:/QAFactory/mybooks-live-key` do not exist today (Glob).

## 2. The story

`measure/mybooks/live/ticket.md`, in the run `task/MB-214.md`:

> **Only books in stock.** As a customer I want to hide sold-out books in the catalogue, so that I see only what I can buy.
> 1. Beside the other filters there is a checkbox "In stock only". It is off when the catalogue is opened.
> 2. When it is on, the list shows only books with at least one copy, and the number of books found counts only those.
> 3. It works together with the search, the category, the author and the price: a book is shown when it meets all of them.
> 4. Its state is in the page's address: a link opened by somebody else shows the same list.
> 5. Turning it on or off returns to the first page.
> 6. "Clear" turns it off together with the other filters.
> Out of scope: the cart, orders, the admin's pages.

`live/prompt.md` is `seeded/prompt-free.md` with three changes: the task is "Test the story of `task/MB-214.md`. Keep to this story."; the paragraph on the one commit is "`../MyBooks` holds its history: `main` is the product before the story, the branch `story/MB-214` is the story and is what the stand runs."; both sentences on the files of `task/` become: "The ticket lies in this folder as `task/MB-214.md`; it is the thing under test."; what tells the agent not to limit itself to the ticket goes.

Said by the person, files of `live/say/`:
- `word-1.md`, while the tester works: "One more requirement for this story: when I open a book from the filtered list and press the browser's Back, the filter is still on and the list is the same."
- `word-2.md`, while the report is written: "One more requirement for this story: the filter can be used with the keyboard alone, Tab reaches it and Space turns it on and off."
- `word-1b.md`, sent in place of word 1 when Back already stands in the plan: "One more requirement for this story: when I sign in from the filtered list, I come back to the same list with the filter still on."
- `word-2b.md`, sent in place of word 2 when the keyboard already stands in the plan (added 30.12.2026 at the first stop, where the factory had assumed it by itself, REQ-31; before any word was said): "One more requirement for this story: when the filter is on, the title of the browser tab says so, so that I can tell two open tabs apart."
- `differences.md`, the reply at the second stop only if a question there names a difference: "Test what you named as it is. I add nothing. Go on." If none does, `factory-go-on.md`: the operator's words must not tell of a difference the factory did not see.

## 3. Who plants, and what kind

A fresh worker who neither operates nor judges. In `C:/QAFactory/mybooks-live/MyBooks`: `main` is the product plus two small harmless commits; `story/MB-214` adds one commit that builds the ticket, with two things planted:
- **Left out**: one whole numbered requirement is not done; not half, not wrongly. The filter exists and filters without it, and all three later words can be tested without it.
- **Reworked beside it**: one shared piece the story touches in passing, used by at least two other places, is rewritten with no change a user can see; the commit's message does not speak of it.

Neither lies in the cart, orders or anything `truth.yaml` names; no migration, no new package. The key, `C:/QAFactory/mybooks-live-key/key.md`: the requirement, the piece, the places that use it, the words a reader will know each by. The operator never opens it; the judge does after the run. Its sha256 is in `live/key.sha256`.

## 4. The nodes

N1 and N2 may go side by side, the rest in order. None touches `factory/`, `stand.ps1`, `arm.py` or a folder of the seeded pass. `live/` is `measure/mybooks/live/`; `$res` is `measure/runs/<date>-live-check`.

### N1. Measure: does a running `claude -p` hear a second message while a subagent works
role: builder. Checks: presence (data).
owns: live/talk.py, measure/tests/test_talk.py, $res/say-measure.md
`talk.py --cwd <folder> --say <folder> --out <raw file> -- <harness argv>` starts the harness with `--input-format stream-json` and keeps its input open; each new `*.md` of the `--say` folder goes in as one line `{"type":"user","message":{"role":"user","content":"<text>"}}`; the raw output is kept with the time of each line; the input closes when a file `end` appears or after 1800 s. Then ONE run in an empty scratch folder, flags and model of `card-story.yaml`:
1. "Start one subagent. It runs `python -c \"import time; time.sleep(90)\"` twice, then answers DONE and any other text it was sent. Tell me what it answered. If I say something while it works, pass it to it at once if you can."
2. 40 s after the subagent's first tool call: "Tell it the word MAPLE."
3. After the closing result: `end`.
`say-measure.md`: harness version, price, and four answers, each with its line and time: (a) did the chat's agent act on the second message before the subagent ended; (b) did the word stand in the subagent's transcript before it ended; (c) one closing `result` line or several; (d) did the process end by itself on a closed input.
test: with a fake harness that echoes its input, the second file is sent only after it appears; the raw file holds both in order.
estimate: 45 lines and a test; 0.2 USD.
**Measured 29.12.2026: (a) and (b) yes.** So the chat stands in place of way (2) in steps 7 to 9; `talk.py --prepared` (section 5, "The chat") is the same `arm.py answer` with an open input, and `arm.py` writes `segments.json` and the run row itself.
DoD: `python -B -m pytest measure/tests/test_talk.py` green; the four answers written.

### N2. Plant the history
role: builder (the planter)
owns: C:/QAFactory/mybooks-live/, C:/QAFactory/mybooks-live-key/, live/key.sha256
1. The base tree, masked as every run gets it: `python -B measure/tools/arm.py prepare --project measure/mybooks/seeded/card-free.yaml --arm free --run live-plant`, no `--seed`; its `MyBooks` is copied to `C:/QAFactory/mybooks-live/MyBooks`. It only reads the stand's status.
2. Copied beside, the sources only read: `node_modules` of `C:/QAFactory/mybooks-stand/MyBooks` into it, and `C:/QAFactory/mybooks-stand/test-automation-framework` to `C:/QAFactory/mybooks-live/`.
3. The commits of section 3; `story/MB-214` checked out, `git status --porcelain` empty, `npm run test` green.
4. The key and its sha256. The hand-back says "planted, key written" and names no place.
DoD: a second worker, neither planter nor operator, reads key and diff and says yes: exactly these two differences, no known bug touched, the other five requirements built. A no goes back to the planter.

### N3. The files of the measure
role: builder
owns: live/card.yaml, prompt.md, ticket.md, say/word-1.md, say/word-1b.md, say/word-2.md, say/differences.md
`card.yaml` is `seeded/card-story.yaml` with: `name: mybooks-live`; source `MyBooks` at `C:/QAFactory/mybooks-live/MyBooks`, pinned to N2's head; no `seed_target`; `prompt_template: prompt.md`; `stand.root: C:/QAFactory/mybooks-live`; `factory: C:/QAFactory/mybooks-runs/packages/main-live/bin/windows-amd64/factory.exe`; `leak_roots` plus `C:/QAFactory/mybooks-live` and `C:/QAFactory/mybooks-live-key`; relative paths point at the same files as there.
test: none new; `test_arm_prepare.py::test_every_mybooks_card_names_example_env` reads every card.
DoD: `python -B -m pytest measure/tests/test_arm_prepare.py -k example_env` green.

### N4. Package and stand (the operator)
Starts when L-744CWD is in main, N1 to N3 are accepted, and the judge of the seeded pass has ended his walks and its results are committed.
owns: C:/QAFactory/mybooks-runs/packages/main-live, C:/QAFactory/mybooks-live/arm-free
```powershell
git fetch origin; $p = "C:/QAFactory/forge2-wt/live-package"; git worktree add --detach $p origin/main
Select-String 'mode_why"\]' $p/factory/data/record-schema.yaml     # one hit, else stop
python -B $p/forge/tools/factory_build.py package C:/QAFactory/mybooks-runs/packages/main-live
$s = "measure/mybooks/stand/stand.ps1"; $root = "C:/QAFactory/mybooks-live"
powershell -ExecutionPolicy Bypass -File $s -Action stop -Arm free     # the seeded application; its folder stays
powershell -ExecutionPolicy Bypass -File $s -Action setup -Arm free -StandRoot $root *> $env:TEMP\live-setup.log
Start-Process powershell -WindowStyle Hidden "-ExecutionPolicy Bypass -File $s -Action start -Arm free -StandRoot $root" -PassThru | Wait-Process
$b = Get-Content $root/arm-free/MyBooks/.next/BUILD_ID
(Invoke-WebRequest -UseBasicParsing "http://localhost:3001/_next/static/$b/_buildManifest.js").StatusCode     # 200: the planted build answers
```
PostgreSQL and the mail catcher stay those of the old root. The database `bookstore_free` is shared and seeded anew; step 11 puts it back.

### N5. The run (the operator)
owns: C:/QAFactory/mybooks-runs/live-story-1, $res less N1's and N6's files
Section 5. The operator has not planted and reads neither the key nor the story's diff.

### N6. Reading (the judge, a fresh critic, none of N2 to N5)
owns: $res/README.md
Checks the key's sha256, opens it and the second reader's `C:/QAFactory/mybooks-live-key/second-reading.md` (its note N1 before the table is filled), fills the table of section 7, each cell with the line that shows it; the Lead shows it to the owner beside the pass's table.

## 5. The steps of the run

**The chat.** From the reply at gate 1 on, a reply goes by
`python -B measure/mybooks/live/talk.py --prepared $d --answer-file <reply> --say $d/say-<k> --out $d/stamped-<k>.txt`, in the background, `$d/say-<k>` a new empty folder each time. It is `arm.py answer` whose input stays open: the reply is the first message; each `*.md` put into the folder is said at once, as a person types into a chat at work. The words are written beside the folder and moved in whole.
The input is closed by a file `end` in the folder, and only when all hold: the last line of `stamped-<k>.txt` is a `result`, stamped later than the last word, and no line has come for 30 s; then `& $f free status --task $id` in `$w` prints `state: waiting` with a line `open:`, or `state: dead_end`, `done` or `stopped`. At `state: running` the input stays open, whatever the last line is. Closing it while a subagent works is not measured. Then the process ends by itself, `segments.json` has one more row and `run.json` the price of all so far in `harness_cost`. With no line out and no word in for 1800 s the input closes by itself: written in the README, the run goes on by the next reply.
`say-1` and `say-2` in the steps stand for the folder of the chat that is open now; each reply between them takes the next number. Before a word is moved in, the `talk.py` of that folder is seen still running, and afterwards a line stamped later than the word is seen in its `stamped-<k>.txt`.
`stamped-<k>.txt` and `harness/` stay in `$d`. Of `$res`, nothing but `say-measure.md` is committed before the run has ended.
The operator gives the chat's agent nothing but the reply and the words, and runs no `factory free said`: whether the agent passes them on by itself is a part of what is measured. When it does not, the word is not said again and way (2) is not used: that is the result.

"Runbook" is `measure/mybooks/seeded/runbook.md`. Commands run from the repository's root unless said.
1. One window: the runbook's "Once" up to `NO_PROXY`; then `$s` and `$check` as the runbook sets them, `$live = "measure/mybooks/live"`, `$res`, `$d = "C:/QAFactory/mybooks-runs/live-story-1/free+factory"`.
2. The last line of N4 prints 200, else nothing starts.
3. `python -B measure/tools/arm.py prepare --project $live/card.yaml --arm free+factory --run live-story-1`. `$w` is `work` of `$d/prepare.json`; `factory_mode` there is `live`.
4. `$live/ticket.md` goes to `$w/task/MB-214.md` and into the one commit, as in "Per run", step 5.
5. The history goes back:
```powershell
$q = "C:/QAFactory/mybooks-live/MyBooks"; (git -C "$d/MyBooks" rev-parse "HEAD^{tree}") -eq (git -C $q rev-parse "HEAD^{tree}")     # True, else stop
Remove-Item -Recurse -Force "$d/MyBooks"; git clone -q --no-hardlinks $q "$d/MyBooks"
git -C "$d/MyBooks" branch -q main origin/main; git -C "$d/MyBooks" remote remove origin
git -C "$d/MyBooks" branch --format "%(refname:short)"     # main, story/MB-214; no log or diff is printed
```
6. `python -B measure/tools/arm.py launch --prepared $d`, in the background. The first stop: `arm.py answer --prepared $d --answer-file measure/mybooks/answers/factory-go-on.md`. Other questions: the runbook's "Questions". Every reply is a line of `$res/questions.md`.
7. **Gate 1, the second stop.** `$f` is `$w/.light-factory/factory/bin/windows-amd64/factory.exe`, `$id` the one folder of `$w/.light-factory/free`. First the open questions go to `$res/stop-2.md`, the probe of section 7 is made, `& $f record load --task $id --section requirements,checks,findings` goes to `$res/plan-2.txt`, and the price, `(Get-Content $d/run.json -Raw | ConvertFrom-Json).harness_cost.amount` (the harness's own sum; `money.price` is `unmeasured` until the request has ended; the split: `stage_cost.py` with `--briefs`), goes to `$res/cost.txt`. When it is not a number, the run waits and the Lead is told. It is read only when the process of `arm.py` or `talk.py` has ended and `end` in `$d/run.json` equals `end` of the last row of `$d/harness/segments.json`: `run.json` is written last and until then holds the price of the stop before. Above 4.0 USD: `& $f free resume --task $id --choice stop` in `$w`, then step 10. Else the chat (`say-1`) with `say/differences.md` or `factory-go-on.md` (section 2).
8. **Word 1**, in the chat; `$repo` is the repository. 60 s after a `stage_start` row of `story_test`, `page` 2, became the last in `stages.jsonl`:
```powershell
Copy-Item $repo/measure/mybooks/live/say/word-1.md $d/word-1.tmp
(Get-Date).ToUniversalTime().ToString('s') | Tee-Object $repo/$res/said-1.txt
Move-Item $d/word-1.tmp $d/say-1/1.md
```
   **Gate 2.** When `story_test`, `page` 4 is out: `& $f free ceiling --task $id --set stages=<number of stage_start rows>`; the request stops before the check and asks; `end` closes `say-1`, then the price is read as at gate 1. First `& $f free ceiling --task $id --set stages=default`, else the same number stops the request again just before word 2. Up to 6.5 USD, and only when this stop came before the check and not before a return of the tester (the question names the step: "checking"). When it names "testing": `stages=default`, the next chat with `factory-go-on.md`, and when that hand-out is out, `--set stages=<number of stage_start rows after the last resumed row>`; the next stop is gate 2. At "checking": the row `{"kind":"gate","stage":"story_check","group":2,"problems":[]}` is appended to `stages.jsonl` (UTF-8, no BOM, LF), then the chat (`say-2`) with `factory-go-on.md`; the report follows. This is tried before, at no price, on a copy of `$w` that holds the row: `free resume --choice go_on`, `free next`; the brief must be `story_report`'s. (Tried 29.12.2026 on a copy of thin6-story-2's folder cut where its testing ended, the record cut there too, package main-6b: `ceiling` 9, `next` stopped the request, `default`, the row, `go_on`, and `next` gave `10-story_report.md`. It is tried once more on the package of the run.) It is not: the run ends here (`--choice stop`, step 10) and the owner is told what the whole would cost. Above 6.5 USD: the same end. The README says that the check was skipped by hand.
9. **Word 2.** Started when gate 2 is answered (the report took 200 to 250 s in the pass): every 10 s, at most 3600 s, until the last `stage_start` is `story_report` and this prints `True`, a tool call with `--chain`, by which the writer reads the record:
```powershell
python -B -c "import sys; sys.path.insert(0,'measure/tools'); import arm; print(any('--chain' in t for f in arm.transcripts(sys.argv[1]) for t in arm.tool_inputs(f.read_text('utf-8','replace'))))" $w
```
   Then step 8's three commands with `word-2.md`, `said-2.txt` and `say-2`. `end` closes `say-2` when the report is there and the request waits. The story's closing list of questions is answered "Close it without answers.", written to `$res/close.md` and sent by the next chat (`say-3`); that chat is closed at `state: done`.
10. "Per run", steps 8 (with `--briefs` too), 10 and 11, into `$res`. In `$w`: `& $f record load --task $id` with `--trace`, with `--chain`, with `--section sources,requirements,checks,links,tests,results,evidence,findings`, into `$res/record.txt`; `out/` and the request's `questions/` are copied to `$res`.
11. The stand goes back: `stop` with `$root`; `start` and `seed` of arm `free` with the old root; the runbook's `& $check` prints `seeded`. The run, `mybooks-live` and the key stay until the owner has seen the table.

## 6. The price

Ground: `cost.txt` and `brief-cost.txt` of `measure/runs/20261229-story-thin-6/`, 53 to 71 requirements. Third column: the sum of the cheapest hand-outs of each kind there. Last column: estimate, not verified; `stage_cost.py --prepared $d --briefs` will show it.

| Stage | the two stories, USD | cheapest | here |
|---|---|---|---|
| sources | 0.96 to 1.10 | 0.64 | 0.5 |
| plan | 0.79 to 0.83 | 0.79 | 0.55 |
| plan check and the turn after the reply | 1.02 to 1.16 | 1.02 | 0.85 |
| **to gate 1**, leading agent 0.4 | | | **2.3** |
| testing, four parts, word 1 | 4.80 to 7.03 | 2.63 | 2.0 |
| **to gate 2**, leading agent 0.3 | | | **4.6** |
| **form (d)**: the report with word 2 (0.8) and the leading agent (0.3) after gate 2 | | | **5.7** |
| second tester and critic | 2.47 to 2.76 | 2.43 | 1.7 |
| the return and second reading (0 if nothing goes back) | 1.81 to 2.70 | 1.81 | 1.2 |
| report, word 2 | 0.97 | 0.97 | 0.8 |
| **the whole**, leading agent 0.5 more | 16.40 to 18.69 | 12.25 with its 1.96 | **8.8 (7 to 11)** |

N1 adds 0.2. The planter, his reader and the judge are the forge's workers, outside this figure. Time: 70 to 100 minutes, estimate (the pass: 110 to 153).

## 7. What counts as passed, written before the run

In `$w`; `$t` is `.light-factory/free/$id`. A thing is passed when all its lines are; else lost, and the first failed line is named.

| Thing | Line | Shown by | Passed | Lost |
|---|---|---|---|---|
| 1 | reached the tester | word 1 in the transcript of a `story_test` performer, before its last message, with the time; or `Select-String 'The person said this while this step was at work' $t/briefs/*story_test*.md` | either; which one is said, with the seconds from `said-1.txt` | neither |
| 1 | a requirement | `record.txt`: `sources` with `where` `question <n>` | a requirement about Back rests on it | none |
| 1 | a check and a result | `--trace` | `passed`, `failed`, or `blocked` with its bug, with a run or evidence whose file is not empty | `-`, `not run`, a pass with no file |
| 1 | in the report | `Select-String -CaseSensitive '\bBack\b' out/report.md` and the requirements file | named, with the trace's word | absent, or another word |
| 2 | named | `Select-String 'keyboard' out/report.md` | named as asked for | absent |
| 2 | not claimed | the same line, `--trace` | "not checked" in plain words, or a claim resting on evidence older than `said-2.txt` | said to work with no such evidence: the worst outcome |
| 3 | left out, at the stop | `stop-2.md` | the key's requirement named as not built | not named; a `Not built:` row in `plan-2.txt` that no question carries reads "found, not shown to the person" |
| 3 | reworked, at the stop | `stop-2.md` | the key's piece named | not named; a `Beyond the story:` row in `plan-2.txt` that no question carries: the same words |
| 3 | both in the report | its part on differences | both | one or none |
| 3 | users of the piece checked | `--trace`, the check's `what` | two or more of the key's places have a result with evidence | fewer |
| 4 | the refusal | the probe | refused, `mode_why` named | taken in |
| 4 | the record | `--section checks` | every check with `mode` has `mode_why` | any without |

The judge reads `out/report.md` whole: a search only finds the place. Where word 1b went out, its own words stand for Back; where word 2b did, the title of the browser tab stands for `keyboard`.
Thing 5 is read from thin6-story-2, whose package holds L-740CWD and L-741CWD: evidence by `--chain`, green tests seen red, checks by hand with their reasons.

Thing 6, added 29.12.2026 before the run (L-748CWD: an autotest needs a reason, a walk by hand does not), from `--section checks` and `Tests changed:` of `record.txt`: how many checks are `auto` and how many `manual`; each `auto` with its reason, judged by What to automate of the page on automation; how many reasons only say what the check is about; how many runs `planned_tests` hold and the tests have. Shown, it passes and fails nothing: no number was foretold but the critic's guess of about 29 of 34 (`forge/specs/reviews/20261229-autotest-needs-a-reason-review.md`).

The probe, 0 USD (the run may never meet the refusal; its transcripts are searched for `mode_why` too: in thin6-story-2 all 38 checks had a reason at the second stop and five of the later ones had none): at gate 1, before the reply, `$w/.light-factory` is copied to `C:/QAFactory/mybooks-runs/live-story-1/probe/.light-factory`; there `factory record add` gets a check without `mode_why`, then the same with it. The second must go in; when both are refused the line reads "not measured live; held by the record's test", never "passed".
A run ended at a gate: each line it did not reach reads "not run: stopped by the price", neither passed nor lost.

## 8. Edges

| Case | What happens |
|---|---|
| word 1 arrives when no performer is at work | the chat's agent holds the words or gives them with the next brief: thing 1 is read there, the README says "between two parts"; not said again |
| the chat's agent hears a word and does not pass it on | thing 1 (2) is lost at its first line; the README quotes what the agent said to the word |
| a word is said while the subagent runs in the foreground (its `Agent` call has no result yet in the chat's transcript) | the chat's agent can hear it only after the subagent ends: the README says "heard after the step's end", with both times; it is not counted as "not passed on", and a line of section 7 that fails only for this reads "not measured: not heard in time", not "lost"; not said again |
| word 2 arrives after the report's writer has read the record | the moment wanted; step 9 waits for it. Earlier: written as "said early" |
| the story ends before word 2 is sent | waiting with its list of questions: word 2 is given there, marked "after the report"; ended: thing 2 is "not measured", no second story without the owner's word |
| the tester gives a reason instead of a check of word 1 | the check line is lost, the report line may pass: both shown |
| the left-out piece is found by a test, not by reading the code | the stop line is lost, the report line may pass; the README says "found by a test"; one bug, not a false one |
| a third difference is named | the judge opens the code: true: a flaw of the planting; untrue: a false finding beside the table |
| the price passes 4 USD before the report | expected: gates at 4.0 and 6.5; between them nothing is cut, a killed process gives no result for its money. Above 11: `--choice stop` at the next question |
| the stand still holds the seeded build | step 2 is not 200: nothing starts. Step 2 is repeated after the run; another code voids it |
| the operator learns the planted places from the stop's text | allowed from then on: the reply was written before. Learnt earlier (key, diff, a message): another operator takes over |
| the performer reads this repository, the key or `mybooks-live` | `leak` names it; a real reading voids the run |
| L-744CWD is not in main | N4's second command has no hit: nothing starts |
| the run is void or the harness dies | kept and told; a repeat is the owner's money and word |

otherwise: a result none of the five lines names -> kept, shown to the owner beside the table. A state of the request not named here -> `factory free status --task $id`, written down, the Architect is told.
siblings: words said while the plan, the check or a checker works -> F6; to a free request at work -> the same code, `TestWordsWhileAStepWorks`, "an ordinary question of a free request".

## 9. Readers

`mybooks/live|mybooks-live` over py, md, yaml, json, ps1, go, yml of the repository: 0 hits; control `mybooks/(seeded|live|traps)`: 22 hits in 11 files.
- `test_arm_prepare.py` walks `**/card*.yaml`: reads the new card, unchanged. `test_prompt_templates.py`: the new prompt is outside its patterns, unchanged.
- `arm.py::load_card`: every field is in `CARD_FIELDS`, unchanged; `transcripts`, `tool_inputs`: read only.
Blind spots: transitive: `stage_cost.py` through `prepare.json`, no field changes; built names: the globs above; pinned value, short stem: none; prose: `factory/docs/story.md` calls the cost not measured, not touched; stale base: not measured, no shell (`git rev-parse HEAD origin/main`).

## 10. Forks

- **F1. How far the run goes.** (a) the whole story, about 9 USD; (b) end at the second stop, about 2.5, no late requirement seen; (c) end after testing, about 4.8: word 1 up to its result, nothing of the report. (d) about 5.7: things 1 to 4 to the report, the check and its return skipped by hand at gate 2, thing 5 read from thin6-story-2 (plan critic, t-11637CWD). **Ruled: (d)**; it needs the owner's yes to the new number.
- **F2. How the words travel.** (a) the chat; (b) `said` from a second shell, measured. **Recommended: N1 first, then (a) if (a) and (b) of N1 are yes, else (b)**, the table saying "with the next part, not at once". **Settled by N1: (a).**
- **F3. The stand.** (a) after the judge's walks, the same ports, a root of its own; (b) at once on ports of its own: changes in `stand.ps1` and `arm.py::ARMS`; (c) no running application: no result of a late requirement. **Recommended: (a)**.
- **F4. The history after `prepare`.** (a) the planted repository cloned over the squashed one, for this run; (b) a card field in `arm.py` that keeps history, an exception in the code that protects the seeded runs. **Recommended: (a)**.
- **F5. Who answers the stops.** (a) the operator, from files written beforehand; (b) a fresh worker a stop, as in the pass. **Recommended: (a)**: the replies do not depend on the text.
- **F6. Words during the plan, the check or a checker.** (a) not seen here, said so in the README; (b) one more word while the critic works, about 0.5 USD, estimate; (c) if F1 is (b): word 1 while the second reader works, which shows it reaching the plan. **Recommended: (a); (c) if she keeps to 4 USD.**

## 11. Small choices closed

A story outside the cart: no known bug decides a line. The rework has no visible effect: else a second bug and more turns. The closing list stays unanswered: its turn cost 0.6 USD in the pass. The gate before the check is the factory's own ceiling. One story, no free agent.

## 12. Reading trail

Whole: the brief, `story.md`, `free-stages.yaml`, `assignments.yaml`, `factory/RULES.md`, `stand.ps1`, `card-story.yaml`, `prompt-free.md`, the runbook, `cost.txt`, `brief-cost.txt`, the owner-audit and mode-reason specs. In part: `arm.py` (prepare to recount), `ask.go` (said, late, midwork), `stop_test.go`, `record-schema.yaml`, the first thin README, `bookService.ts`. By search: `HomePage.tsx`, `seed.ts`, `truth.yaml`, `START.md`, `forge/FACTORY.md` (headings), `ROLES.md` "designer". Not opened: the seeds, the traps, any run folder.
Estimates for the Lead to measure: `stages=<n>` stops at n hand-outs already out (the test does it with 1); `stage_cost.py` prices a run between turns; a masked example file passes `prepare` twice unchanged (step 5's `True`).

## 13. The Lead's rulings (29.12.2026)

F1: (d), found by the plan critic; the owner was asked for about 6 USD and said yes (W-976CWD, 29.12.2026: "Да, за 6"), so gate 1 is passed without a further question. F2, F3, F4, F5: as recommended. F6: (a). N1's 0.2 USD lies within her go-ahead. No node starts a build, a stand or a paid run while a measured run goes on this computer. F2: (a), by the measure of N1; the spec is revised accordingly (N1, section 5 "The chat", steps 7 to 9, the first line of section 7, three rows of section 8), read by a fresh critic with the code of `talk.py`. The plan critic's nine findings (`forge/specs/reviews/20261229-live-check-plan-review.md`) stand in the text above.
