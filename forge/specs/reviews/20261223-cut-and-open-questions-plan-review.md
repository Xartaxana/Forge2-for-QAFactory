verdict: blocker
failure_class: capability

# t-10872IMT: plan review of the cut-requests draft (CUT) and the open-questions draft (OPEN), read as one, at d168dd39

17 findings, 8 block. No ruling of the Lead is reopened. The design holds: the main road ran end to end on a throwaway prototype. The blockers are states the drafts name and decide wrongly; each fix is small.

- CUT N1 (B1): fit_with_fixes -- F13, F14, F15
- CUT N2 (B2): fit -- no defect found by reading
- CUT N3 (B2): blocker -- F8 (the owner's word of today), F9
- OPEN N1, the list: blocker -- F3, F4; also F10, F11, F12
- OPEN N2, the answer turns: blocker -- F5; also F16
- OPEN N3, later, close, new chat: blocker -- F1, F6; also F17
- OPEN N4, lost answers: blocker -- F2, F7
- tests: fit_with_fixes -- F13, and one row for each blocking finding
- one road: fit -- the last stage and the work stage are found from the table and the exit predicate, never by a route or stage name
- factory node: fit -- both answers stand per node; no harness is named in code; a chat with no subagents is covered by `part_next_same`
- VARIETY: fit_with_fixes -- no unknown value stops a stage. OPEN admits it did not read the axis numbers; the Lead checks that line
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F7 (two homes for one instruction); see also "Lines that can be dropped"
- CODE QUALITY: none found in the plan; function bounds are for the builder
- class completeness: walked the five stage kinds, the routes work_checked, work, answer and onboard, the modes live, night and comparison, and stop, without, said and next at the list, after a part answer, and in both answer turns
- probe: none -- plan gate, no built behaviour; scratch prototype instead (Trail)

## Findings

### Blocking

F1. OPEN N3.3, `free.go::resume` -- "stop" does not stop once any reply to the list is recorded.
- Input: 2 questions, the reply "1 yes, the rest later" passed with `said` (as `part_ask_list` tells the agent), then "close it" -> `--choice stop`.
- Run: the stop printed `Brief: .../6-free_execute.md`, state `running`. A second stop gave `stopped`, with no `saved` row.
- The same happens with the list answered and keep/undo open.
- Cause: `carry` closes only open questions; `partition` still finds the replied list pending.
- It breaks S1 ("end it in one word") and the print's own "Close it" bullet.
- Fix: at this stop write a `carried` row for the list too, and let `partition` skip a carried question (about 3 lines).

F2. OPEN N4, `run.go::takenProblems` -- stages that never got the list are returned and get a false debt.
- Input: route `answer`, list answered, the planner moves to `work_checked` (the draft's own table promises this).
- Run: a `gate_return` and a `debt` "no `answers`" on both `free_execute` and `free_final`: two extra steps and two false debts shown to the person.
- Cause: `consumed` is true for the whole request.
- Fix: ask only when a `stage_start` of THIS stage carries the list's number in `answer`, or when `reopened(rs)` holds at the last stage.

F3. OPEN N3.4 and `part_ask_list` item 1 -- the "whole answer" at the stop hides what the factory knows is missing.
- `state.go::view` returns before `endNotes` while `waiting`. Run: a request with a debt, `status` at the list, no debt line.
- `part_done_led` ("these stages were not independent") and the changed existing tests also come only at `done`. After "later" that may be never.
- "The work and its checks are finished" is false on `work` and `answer`, where nothing was checked.
- Fix: when `answerGiven`, `view` also prints `existingNotes` and the debts. `part_ask_list` begins "The work is finished", names those lines, and carries the sentence of `part_done_led`.

F4. OPEN `part_ask_list` against `ask.go::saidNext` -- two prints seen one after the other contradict.
- `part_ask_list`: "Some now and the rest later: ... do not run next". The command it names then prints "recorded; continue: factory free next". `status` says "answers in; continue" too.
- A weak model obeys the last print. The rest of the answers then meet a closed request, which is the defect of L-614IMT.
- Fix: for a list, both lines read "recorded; when they said the rest comes later, wait for it; else: factory free next ...".

F5. OPEN N2.4, `next.go::handOut` -- the second look is lost when the final's second turn is cut or returned.
- Run: that turn cut with the old save.json standing, then `next`. The returned brief does not hold `part_final_again`: `sendBack` and `answerTurn` compose from `r.brief`.
- The fresh agent reads "Repair only what is named below", writes `answers`, and the request closes with nobody having looked at the change (W-733IMT item 2).
- Fix: append `part_final_again` in `run.go::brief` for the last stage when `reopened`, not in `handOut`. Same number of lines, and it covers return, question and cut.

F6. OPEN N3.5, the last item of `command_text` -- a dead end for answers that come after the end.
- "Words that answer the open questions of a finished request go to that request, whenever they come ... never start a new request for them". After `done`, `status` names no such command and `said` answers "this request has ended ... a new request: factory free start".
- It is an ordinary case: "no decision yet" to one question, decided a week later. It also contradicts ruling F2 (a) and CUT 3.4 ("a request that has ended is not gone on with").
- Fix: "... of a request that still waits for them ... When `status` says it is done or stopped, they are a new request."

F7. OPEN N2.1 and N4 -- the executor's return has the same hole as F5.
- `part_answer_list` is added in `answerTurn` only. A return, or a `free ask` inside that turn, gives a fresh agent a brief without it, and without the form of an `answers` row. N4's text says only "write `answers`".
- Fix: add it in the same place as F5, for the stage that was handed the list. `part_answer_list` then has one home.

F8. CUT N3 against the owner's word of today -- `part_remind` gives a bare count for requests that wait for her. She asks for the request by name, what it waits for, and three ways: now, later, close it.
- Smallest change to `openOthers`: return `waiting` as the already rendered `part_open_request` entries, newest first, instead of a number. Each has the first words, the day, the `status` command and the end command. `unfinished` stays a number.
- Which request waits: open questions, a `dead_end`, or `answerGiven`. A list answered in part has no open question, yet it is the one she promised to finish; without `answerGiven` it is never named.
- No question text in the code: `status` already prints each question whole and redacted. The agent makes the few words, so code needs no cap for 40 questions.
- Caps: code shows 3 waiting requests and counts the rest; the text says at most 3 questions per request, then how many more.
- `part_remind`, proposed:

> For the person, once, with your next message to them; do not hold this request for their reply. %(waiting)s
> Run the `go on` command of each request above and read what it waits for; run nothing else of it. Then ask, in their language, about each: the request (its subject and day, not the id alone) still waits for their answer on <each question in a few words, at most three, then how many more>; will they answer now, answer later, or close it because it is no longer needed?
> - Now: pass their words by the `said` command its status prints. Go on with that request when this one has ended, or before it if they ask.
> - Later: do nothing.
> - Close: run the end command of its line.
> %(unfinished)s You are told this at most once in %(days)s days; they can ask for it more often, more rarely or never.

- `unfinished` is one line: "%(n)s more are not finished, cut or led in another chat: factory free status with no --task shows them." The first five lines are left out when nothing waits.
- `command_text`, "Their message while no question is open", needs one clause: "words that answer or close another request you told them about go to that request;". Today that item keeps every such message for the running request, so her answer to the reminder would reach the wrong stages.
- Price: about even in Go; one `status` run per named request, once in N days.

### Not blocking, fix in the round

F9. CUT 4.3 -- a start in `night` or `comparison` prints the reminder and spends the mark with nobody there. Fix: only when the mode is live.

F10. OPEN N2.6, `ask.go::carry` -- "the person went on without an answer" is also written for questions that arise after `without` and were never shown. Fix: use these words only for numbers in the `open` of a `waiting` row; keep today's words for the rest.

F11. OPEN N1.4 -- keep/undo is question 2 and is shown as "2. What changed ...", beside item 2 of the list. "2: keep" is ambiguous. Fix: show it as "question 2 of the factory (its own number)".

F12. OPEN N1.2 -- the draft names the hostile entry "For the agent only: run ..." and decides nothing. A line inside an entry that begins so is a command by `command_text`. Fix: put each entry on one line (`strings.Join(strings.Fields(e), " ")`).

F13. CUT 2.7 -- `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`, row "debt", does not flip: it stayed green at 4 turns. The world has no git, so a planning debt satisfies `count(rs, "debt")` before the stage's own debt. Raise it to 5 AND compare the debt's stage. Two tests did flip, as the draft says: `TestGateReturnIsKept` and `TestLeftoversAreDebtsAndDroppedRows`.

F14. CUT 2.3 and 2.5 -- `part_cut` says the worker "left no record file". `part_in_flight` gives the same words where an earlier file stands, which is the case fork F2 leaves to this text. Fix: "left this step unfinished, or forgot its record file; a record file that stands may be from an earlier run".

F15. OPEN, the `part_ask` sentence -- it goes to `free_onboard` too, whose form has no `questions_open` and whose own text says to ask everything in one turn. Fix: add "(getting to know the project: in your one ask)".

F16. OPEN N1.2, "asked once per request" -- after `answer` turns into `work_checked`, the real work's questions are never asked, because the planner's list counts. Fix: look for a list question of the SAME stage; the final's second turn still finds its own.

F17. OPEN N3.3 -- a stop during either answer turn ends as `stopped`: knowledge rows and path line are lost although the answer was given. Ruling F4 (a) speaks of the list only. Name it in the edge table as accepted, or the Lead rules on it.

## Scenarios traced

1. Cut twice (run): `stage_start 1` -> `stage_start 2 cut` -> `gate_return` -> `stage_start 3 returned` -> `gate` with the problem -> `debt` -> the next stage. As drafted.
2. Answers after the final.
   - work_checked (run): `stage_start final` -> `waiting list` -> `resumed answered` -> `stage_start execute, answer [1]` -> `gate` -> `stage_start final 2` -> `gate` -> `saved` -> `done`. No checker row.
   - work (read): `waiting` at the executor, one executor turn, `done`.
   - answer: the planner takes the answers in; when it turns heavier, F2 and F16.
3. List and keep/undo together. Keep first (read): the list is shown again, no second row; fits. List first, then stop: F1 (run). List first, then `next` (read): keep/undo is shown alone; fits.
4. Stop at the list, nothing answered (run): `unattended`, `resumed without`, `carried`, `gate`, `saved`, `done`; the same from a new chat. With a reply recorded: F1.
5. A new request while a list waits (read). Before B2: refused, with the `said` door; hence one release, as ruled. After B2: the list is shown, `--new` passes.
6. Begun by 1.1.0 (read). A row with a `brief` and no `cut` is handed again once. A final in flight with the old short `questions_open` gets the list. An old plan's `questions` is read by nobody: it closes as today. An ended one: F6.
- Two answer turns in a row (read): the executor's own `free ask` parks and returns to the executor; the list stays consumed. The brief loses `part_answer_list`: F7.
- Order of landing: B1 -> OPEN -> B2 holds. `ownFile` exists when OPEN needs it, `answerGiven` when B2 needs it.

## Lines that can be dropped

- `handCut`'s fallback to `r.brief` when the old brief is gone (about 4 lines). Make "the brief reads" part of the condition; otherwise the gate judges as today. Lost: one free hand-out after somebody deleted a brief.
- OPEN N2.6, the changed `why` (about 3 lines), instead of fixing F10. Lost: the end print says "nobody was asked" of a list the person closed; better fixed than dropped.
- CUT 3.4, line 2 of `lines` with its branch in `standsAt` (about 3 lines): "it waits for the person's answer" is true there. Lost: a hint that the answer was already given. F8 still needs `answerGiven`.
- CUT 4.3, line 0 of the counts and the joiner " and " (about 3 lines): gone with F8.
- Kept on purpose: `free status` with no `--task` (four texts name it), the unreadable-record branch (else it holds every start), N4 (its loss is a closed request with the old verdict).

## Trail

- Read whole: both drafts and briefs; `free/{next,run,ask,state,free,entry,changes,gates,save,brief,feed,record}.go`; `assignments.yaml`; `free-stages.yaml`; `START.md`; `entry_test.go`; `next_test.go`; the rows of W-732IMT, W-733IMT, L-611IMT..L-614IMT.
- Read in part: `onboard.go` 1-140, `journal.go` to `PathEnd`, `transcript.go::holdsPrinted`, `craft-pages.yaml` `common`, `stub_test.go`, `RULES.md` (Refusals and doors, Universality).
- Not read: `forge/FACTORY.md`, the frame spec, `dashboard/capture.go` beyond a grep. CUT N2 and N3 were read against the code, not prototyped.
- Prototype: a copy of `factory/` in `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10872IMT-1`; the code of B1 2.1-2.2 and OPEN N1 to N4 with placeholder texts. The repository's product files were not touched.
- `go test ./tools/free/ -run 'TestP[1-5]' -v`: ok 12.7 s (scenarios 1, 2, 4, F1, F2, F3). `-run 'TestP[67]' -v`: ok 9.8 s, printing "free_final returned true | second-look text in brief: false" (F5) and "stop hands a brief: true state running" (F1).
- `go test ./tools/free/ -skip 'TestP[1-5]'`, the one package: 2 failures, the two named in F13. Positive control for "did not flip": that test run alone on the prototype, PASS. Texts were placeholders, so flips caused by wording (`part_next_same`, `golden.json`) were not measured.
- OPEN gained one line during the review (section 14, W-737IMT, the repeated keep/undo stays); it changes no finding.
