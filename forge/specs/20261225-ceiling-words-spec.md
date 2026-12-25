# The person's own words at a ceiling stop (L-643XKW)

designer: draft t-11018GJT (25.12.2026), on main 18a8ecbe. Brief: `forge/specs/20261225-ceiling-words-brief.md`. One node, one builder, one dispatch. After the plan review `forge/specs/reviews/20261225-ceiling-words-spec-review.md` (critic t-11019GJT, blocker by one text, the design stands) its six findings are written in by the Lead, word for word.
Память: слова человека; потолок / person's words; ceiling -- not searched: `python -B forge/tools/memory.py find` refuses, the memory folder is absent on this cloud host.

Paths without a root are under `factory/tools/`. "Words" are what the person said beside their choice. K1 to K9 are the Lead's rulings ("decided by the Lead, until the owner's word"), listed at the end. No shell was available to the designer: what is said of behaviour was read in code, not run.

## 1. What changes, in five lines

1. `free resume --choice go_on --file <f>` is taken at a ceiling stop; the words stand on that `resumed` row, as a retry's do.
2. Every brief written after it, to the end of the request, holds them, by the one reader `run.go::withWords`.
3. A step handed out once more after a cut (`next.go::handCut`) gets the words its old brief does not hold yet, by the same reader.
4. The question at a ceiling names the door for words and says that words alone choose nothing.
5. A defect in the same place is closed: words that would make the request's record unreadable are refused (item 5), and a refused `resume` writes nothing at all (item 6).

`variety: none -- the person's words are any text in any language; code reads only whether there are any`

**Invariants touched** (`factory/RULES.md`), each with its check in the DoD:

| line of RULES.md | how it is kept |
|---|---|
| Refusals and doors: a door a refusal names is one the refused party can use | the refusal of item 1 names a door true in every state (tests 4, 5) |
| Refusals and doors: free words never pass a ban or a gate (D-54HOU) | words choose nothing (K4); `--choice` alone does |
| Contracts between code and roles: code triggers on the presence of words, never on their meaning | the words are never parsed; blocks are told apart by row order, never by text |
| One action, one way: a fact with a reader function is read only through it | `withWords` stays the only reader of `resumed.words`, `answerAt` the only writer (check: Grep `"words"\]` over `free/*.go`, non-test) |
| Every state has a sanctioned way out | item 5: no answer of the person can make the record unreadable |

**Checks and their owners.** The refusals of items 1 and 5: data, code; class shape and safety (a limit). Which choice the reply names: judgment, the leading agent, by the person's own word; the intent is the person's. What the words mean for a step: judgment, the step that reads them.

**Direction of error.** `withWords` takes a larger role: from one stage to all. The costly error is a block that is missing: work the person refused is done and paid for. A block shown twice only costs reading. So a doubt is settled towards showing; the tests hold "exactly once". Adversarial input: the words as they come (a slot `%(task)s`, a heading of ours, a `go_on` or a number inside them): none is read by code; `rows.RenderBrief` never scans a filled value again.

## 2. owns

`factory/tools/free/free.go`, `run.go`, `next.go`, `ceiling_test.go`; `factory/data/assignments.yaml`; `factory/tools/rows/testdata/briefs/amend-rows.txt` (one name); `forge/FACTORY.md` (section 5, one item).

Not changed, looked at: `free/ceiling.go`, `state.go`, `ask.go`, `rows/*.go`, `factory/START.md`, `factory/data/craft-pages.yaml`, `forge/mechanisms.json`, `factory/RULES.md` (reasons in section 7).

## 3. Behaviour

**1. The door. `free.go::resume`.** The check `a["file"] != "" && choice != "retry"` becomes: the choice is neither `retry` nor `go_on`. It stays where it stands. New text of the refusal:

```text
free: --file holds what they want done differently and goes with --choice retry or go_on, where the request's question offers it, not %q; without --file the choice is taken
```

`free.go::Usage`: `[--file <their words file, with retry>]` becomes `[--file <their words file, with retry or go_on>]`.

Which refusal is seen first, when several apply (the order of today, unchanged):

| order | refusal | why here |
|---|---|---|
| 1 | the request has ended (`state.go::refusal`) | nothing else matters any more |
| 2 | `--file` with a choice that takes no words | about the call alone, the same in every state; the way on it names (drop `--file`) works in every state, and the next refusal, if any, then names the offered choices |
| 3 | version 1.0.0 led the request (`refuseRunnerLed`) | its only way on is `stop` |
| 4 | the choice is not offered here (`offeredAt`, then the list of offered ones) | so `go_on --file` at an ordinary dead end says `retry, stop`, at a wait `without, stop`, while running "only --choice stop ends it now"; `retry --file` at a ceiling says `go_on, stop` |
| 5 | the words file: missing, a folder, over the bound, empty or blank (`readReply`) | read only for a choice that will be taken |
| 6 | the state row changed meanwhile (`stillAt`), then the words do not fit (item 5) | both need the rows as they stand under the lock |

**2. The row.** `answerAt` writes the words as today: `resumed["words"] = knowledge.Redacted(s, strings.TrimSpace(words))`. The outer blanks go, a byte-order mark goes (`local.ReadText`), inner line ends stay as they came, a secret is masked; nothing else is changed. The row: `{"kind":"resumed","choice":"go_on","stage":...,"words":...}`. No `words` key without `--file`.

**3. The one reader. `run.go::withWords(rs []Row, st rows.FreeStage, text string) (string, error)`.** Same name and signature. It walks the rows of kind `resumed` with non-empty `words` in record order and adds one block for each of these:
- a row whose `choice` is `go_on`, whatever its `stage`: the row `part_ceiling_words`;
- the LAST row with words whose `choice` is `retry` and whose `stage` is `st.ID`: the row `part_retry_words`. Earlier retries of the stage are not shown, as today.

Every other row adds nothing. A block is added as today: `strings.TrimRight(text, "\n") + "\n\n" + <the rendered row>`. With no such row, `text` is returned as it came, byte for byte. So the order of the blocks is the order of the person's answers, and a retry said after a ceiling stands below it.
Two `go_on` rows with the same words give two blocks: they are two answers, and code does not compare words.
Shape (the builder may write it otherwise): first find the index of that last retry; then one loop over `rs` with a `switch` that picks the kind of text or `continue`s.
Comment of the function: `// withWords adds what the person said at the stops of the request, in the order said: every go_on with words, which binds all later steps (L-643XKW), and the last retry of this step with words (W-779IMT).`

Call it as today, from `withList`, with the rows read afresh. The five hand-outs that compose their brief through `run.go::brief` (a first hand-out, a return, a checker's page, an answer turn, the launch a `retry` gave) need no other change. The words stand behind everything the step read before, so a worker who goes on from the same step finds them in the unread end of the file (`part_next_same`).

**4. The cut hand-out. `next.go::handCut`.** It keeps the old brief whole. After that brief is read and found, and before `part_cut` is added:

```go
rs, err := readRows(r.s, r.rec)
if err != nil {
	return err
}
if brief, err = r.withWords(rs[lastKind(rs, "stage_start")+1:], st, brief); err != nil {
	return err
}
```

(the variables as the function's scopes need them). The step in flight IS the last `stage_start` row, and its brief was composed from the rows before that row. So the words before it are in the old brief and the words after it are not: the position in the record decides, no text is searched. The result is `<old brief>\n\n<new blocks, if any>\n\n<part_cut>`; with no new words it is today's bytes. No `retry` row can stand after a step in flight (an ordinary dead end follows a `gate` row, and then the step is not in flight), so the same reader is safe here.
Invariant: **every brief written after a `go_on` with words holds the block of each such `go_on` exactly once**, also when the cut brief was itself written after an earlier `go_on`.
Add to the function's comment: `the person's words said since that brief was written are added (withWords over the rows after its stage_start)`.

**5. Words that do not fit. New `free.go::wordsFit(rs []Row, row Row) error`.** Why: `stages.jsonl` is read whole under `journal.MaxRecord` (1 MiB) by `journal.StageRows`, and a words file may be exactly that long. Such a row makes the record longer than its bound, and from then on every command on the request, `stop` and `status` included, is refused. This holds for a retry's words today; `answerAt` serves both, so one check closes both.
- A row with no `words` gives nil: a choice without words is never refused here.
- Else, with `held` the length of `json.Marshal(rs)` and `line` the length of `json.Marshal(row)` (escapes counted: a `<` is six bytes there), it refuses when `held + 2*line > maxRecord`: the words may take half of the room left, so a short reply always fits a record that still has room, and the next steps keep the other half. An error of either `Marshal` is returned.

```text
free: these words would take %d bytes, more than half of what is left of the %d the request's record holds, and the rest is kept for the steps to come; put the long text in a file of the project, name that file in the words file and say the substance there in fewer words, or take the choice without --file
```

(The first `%d` is `line`, the second `maxRecord`.) It is called inside the claim's lock, after the check that the state row still stands: `answerAt` passes `claim` the function `func(rs []Row) error { return cmp.Or(again(rs), wordsFit(rs, resumed)) }` in place of `again`. `free.go` gains the import `encoding/json`. The invariant of the place: nothing is written before both checks held.

**6. A refusal writes nothing.** Today `resume` calls `goOn` (this chat's line on the Cost page, in `requests/journal.jsonl`) BEFORE `answerAt` reads the words file, so a refused file leaves a line. `goOn` moves into `answerAt`, and its two calls beside `answerAt` (in `resume` and in `closeList`) go:
- for `stop`: inside `endRequest`, in its function `ending`, after `again(rows)` held and before `closeEnded` (which ends the request in the journal, and after that the journal takes no mark); `closeEnded` already takes the journal's lock under the rows lock at this place, so no new lock order appears;
- for the others: after `claim` succeeded, before `ledContinue`.

`next`, `said` and the last line of `closeList` (its `next` counts the chat) stay as they are.

**7. What stays as it is.** `ceiling.go::pastCeilings` hides `go_on` rows from `lead` alone; `withList` and `handCut` read the file. The count, the portion and the stop read `choice`, never `words`. A request that stopped under the previous package shows its stored question with the old text, and `go_on --file` works for it (K9). An agent that sends the words before the choice, by `free said` to a question, gets today's line of `ask.go::saidNext`: those words are an answer to that question and wait for `go_on`; the line stays true.

**8. `free status`.** At a ceiling it prints the stored question, now with the door for words. After `go_on --file` it prints what it prints today, and not the words: it does not show a retry's words either, whoever acts on them reads a brief, and the record keeps them. One way for both stops.

**9. Modes (K8).** No code here reads the mode. In `comparison` nothing is asked, so no `go_on` exists. In `night`, or a mode nobody named, the question waits and `go_on --file` is taken as in `live`.

**A limit, said in the hand-back.** A worker still at work on a brief from before the `go_on` does not learn of the words from code; if it leaves its record file, that work is gated as it is, and the next step's brief is the first to hold the words. `part_cut_door` already tells the leading agent that such a worker may be alive.

## 4. Texts

**`factory/data/assignments.yaml`.** One new row right after `part_retry_words`, `"stage": null`, no `lines`; its name goes into `amend-rows.txt` after `part_retry_words`. `part_ceiling_words`:

```text
## What the person said when the request stopped at its ceiling

%(words)s

This holds from here to the end of the request, for every step. Where it differs from the request or the plan, it decides. If they left something out, that is no missing work and no fault of another step: do not do it, do not ask for it, and return no step for it. Where the file your brief asks for wants an account of it, write that it was not done, with their words as the reason; the final answer names it as left out by the person. Of two parts of this brief that begin "What the person said when", the lower one is the later word.
```

No line end after the last sentence. `part_retry_words` is not changed: "Later stages do not see them" is said of a retry's words and stays true.

**`part_ceiling_end`**, the last two lines alone change (`Answer with one word: go_on or stop.` and the one that begins `For the agent only:`); everything above them stays byte for byte. New:

```text
Answer go_on or stop. With go_on you can say in your own words what to do differently from here on.
For the agent only: factory free resume --task %(task_id)s --choice <the word>. When their reply names go_on (the word itself, or a plain "go on" in any language) and says more, write everything they said in reply to this question word for word to `.light-factory/reply.md` with your file-writing tool and run factory free resume --task %(task_id)s --choice go_on --file .light-factory/reply.md instead. Words alone choose nothing: when the reply names neither word, or both, run no resume and show them the two words once more; what they said already goes into that file with their go_on. stop takes no words. A new number in the person's own words is not a choice: keep it at once, before any go_on, with factory free ceiling --task %(task_id)s --set <name>=<n>, <name> one of %(names)s. The choice is the person's: never answer it yourself and change no ceiling yourself; when nobody answers, end your turn.
```

The agent's part stays ONE line of text (one `\n` before it, none inside): only a line that begins `For the agent only:` is left out when the question is shown. The slots are the same (`step`, `why`, `time`, `task`, `task_id`, `names`).
"What they said already goes into that file": the person says "leave the mobile part out", is asked again, and answers "go_on" alone; without this sentence the first reply would be lost (`forge/BOOT.md`, provision 7).

**`forge/FACTORY.md`, section 5**, the item «Потолок»: before `Числа в разделе 11.` one sentence is added:

```text
Вместе с «дальше» человек может сказать своими словами, что делать иначе: эти слова дословно получает каждый следующий шаг до конца запроса; сами слова ничего не выбирают, выбор — «дальше» или «стоп».
```

## 5. Edges

| # | edge | what happens | invariant | test |
|---|---|---|---|---|
| E1 | words file missing; a folder | `cannot be read`, with the cause | a refusal writes nothing, the stop stands | 4 |
| E2 | empty; blanks alone | `the reply file is empty` | same | 4 |
| E3 | one byte over `maxRecord` | `over 1048576 bytes` | same | 4 |
| E4 | exactly `maxRecord` | read, then refused by item 5 | no answer makes the record unreadable | 4 |
| E5 | words that take exactly half of the room left; one byte over; escapes; a short reply on a record already over half its bound | taken; refused; escapes counted; taken | same | 6 |
| E6 | byte-order mark with CRLF | the mark and the outer blanks go, the inner CRLF stays | verbatim | 5 |
| E7 | a secret inside | masked in the row and so in every brief | a secret reaches no step (as a retry's words) | 1 |
| E8 | `go_on --file` in `live`; in `night` | taken; taken | the words come with the choice, whatever the mode | 1; 7 |
| E9 | `stop --file`, `without --file` at the ceiling | refused, refusal 2 | words are never dropped in silence | 4 |
| E10 | `retry --file` at a ceiling; `go_on --file` at an ordinary dead end, at a wait, while running | refusal 4 | only an offered choice is taken | 4 |
| E11 | `go_on --file` on a request version 1.0.0 led; on an ended one | refusal 3; refusal 1 | same | 4 |
| E12 | under the stop flag | refused before `free` runs (N1): no code here | the flag holds every command | none new: `cmd/factory/project_test.go::TestStopHoldsEveryCommand` |
| E13 | a first hand-out, a return | the words in the brief, once | item 4's invariant | 2, 1 |
| E14 | a cut hand-out whose brief is from before / after an earlier `go_on` with words | the new blocks alone are added | exactly once | 1 |
| E15 | a checker's next page, an answer turn, the launch a `retry` gave | the words in the brief, once | same | 3 |
| E16 | words at two ceilings; the same words twice | a block for each answer, oldest first | code never compares words | 1, 2a |
| E17 | words at the first ceiling, none at the second | the first still shown, no empty block | the words hold to the end | 2, 2a |
| E18 | a retry's words beside a ceiling's, on the planner's stage, in both orders | both, each under its own heading, in the order said | the later word is the lower one | 2a, 3 |
| E19 | another stage than the retry's | the ceiling's words, not the retry's | a retry speaks to its stage alone | 2a |
| E20 | a checker's brief and the last stage's | both hold the ceiling's words; the text never says to edit the plan | K2, K3 | 2 |
| E21 | the first brief of a portion | handed uncompared, words or none | the words do not touch the count | 1 (`stages=1` hands one brief after each `go_on`) |
| E22 | two answers at one instant | the second is refused by `stillAt` under the lock: one `resumed` row | one answer, one row | 5 |
| E23 | a refused words file from another chat | no line on the Cost page | a refusal writes nothing | 4 |
| E24 | no words anywhere | briefs byte-equal to today's | nobody pays for what they did not say | the present tests below |
| E25 | the old brief is gone or cannot be read at a cut | as today `handCut` steps aside; the return's brief is composed anew and holds the words | the words are not lost | none new: `TestBadRecordFileIsReturnedAtOnce` holds the road, `brief` the words |
| E26 | a stored question of the previous package | `go_on --file` is taken | the door reads the row's key `ceiling`, not the text | 4, 5 (their staged rows hold no question) |

**Pairs that could clash, settled.** (a) "The choice is the person's" and "own words that name no choice": words alone run no `resume`; a number in them is kept by `free ceiling` (K6); the two words are shown once more (K4). A plain "go on" in the person's language names the choice (K4, "the word or its label"; the Lead's reading). (b) "Kept verbatim" and the masking of secrets: verbatim but for a secret, as every reply of the person here (K1). (c) "One way for both stops" and a text that tells the planner to edit the plan: one door, one writer, one reader; two texts (K3). (d) "Every later step gets the words" and "the old brief is handed again unchanged": the old brief whole, then the missing blocks (item 4). (e) "Kept whole" and "the record has a bound": refused before anything is written, never cut short (item 5).

## 6. Tests, strongest first

All in `free/ceiling_test.go`. Helpers as they stand: `host`, `setup`, `walk`, `turn`, `staged`, `sum`, `say`, `ok`, `last`, `lastBrief`, `partCut`, `wordsFile`, `render`, `testpkg.Snapshot`. A small helper `block(t, s, words)` = `render` of `part_ceiling_words`. "Heading" = `## What the person said when the request stopped at its ceiling`.

| # | test, input | expected | the mutant it kills |
|---|---|---|---|
| 1 | new `TestCeilingWordsOnACutStep`. `host "happy"`, live, `s.Redact` masks `sk-SECRET1`; `ceiling --set stages=1`; `walk` (the planner runs, the ceiling stops the executor). `go_on --file` A = `leave the sk-SECRET1 part out`; `next` (the executor's brief, nobody runs it): keep it as `first`; `next` (the ceiling at the cut hand-out); `go_on --file` A again; `next`: brief `cut`. Then `next` (the ceiling at the return); `go_on --file` B = `and use the new stand`; `next`: brief `back` | `first` holds the heading once; `cut == first + "\n\n" + block(A masked) + "\n\n" + partCut`; the row has `cut: true`; `back` contains the blocks A, A, B joined by `"\n\n"`, the heading three times, one `gate_return` row in the record; the secret stands in none of the briefs | `handCut` with no words; with all the words; a search by text in place of the row's place |
| 2a | new `TestWordsInRecordOrder`, a direct call: `r := &runner{items: ...}`; `resumed` rows, in order: `go_on` "a"; `retry` "b" of `free_plan`; `go_on` without words; `retry` "c" of `free_plan`; `go_on` "d"; `answered` with words "e". `r.withWords(rs, <the planner's row>, "x\n")`, then with the executor's row, then with no rows at all | planner: `x`, ceiling a, retry c, ceiling d, joined by `"\n\n"`, exactly; executor: `x`, a, d; none: `"x\n"` unchanged | the last word only; blocks sorted by kind; every retry shown; a retry shown to a later stage |
| 2 | `TestCeilingStopsAndGoesOn`, edited: in its loop of `go_on` (`stages=2`, two stops) the first `go_on` takes `--file` with words, the second none | all it expects today, and: the heading once in every brief handed after the first `go_on` (both checkers and the last stage), nowhere before it | words for one stage only; words lost at the next `go_on` |
| 3 | `TestCeilingSamePlace`, edited: every `go_on` takes `--file` with words, the `retry` of `planbad` too | all it expects today, and the brief handed holds the ceiling's block once; for `planbad` the retry's block, `"\n\n"`, the ceiling's block | a hand-out that goes round `brief` |
| 4 | new `TestCeilingWordsRefused`, a table over a staged row, the request begun under `s.Session = "chat-a"`, the call made under `"chat-b"`: at a ceiling stop (`dead_end` with `ceiling`) `go_on` with an empty file, `" \n"`, a missing path, a folder, `maxRecord+1` bytes, `maxRecord` bytes; `stop`, `without` and `retry` with a good file; `go_on` with a good file at an ordinary dead end, a `waiting` row, a `point` row, a `running` row, a `stopped` row | in that order the error contains: `is empty`, `is empty`, `cannot be read`, `cannot be read`, `is over 1048576 bytes`, `more than half of what is left of the 1048576`; `retry or go_on` twice, `go_on, stop`; `retry, stop`, `without, stop`, `only --choice stop`, `does not take it up`, `has ended`. `testpkg.Snapshot(t, s.Work)` is equal before and after every one | the check dropped; `goOn` before the refusal |
| 5 | in the same test, after the table: at a ceiling stop `go_on` with the bytes `EF BB BF`, then `" a\r\nb \r\n"`; then `answerAt` called directly with the index of the stop's row as it was before that answer | the row's `words` is `"a\r\nb"`; the first answer, given from `chat-c`, leaves one `free_on` mark of `chat-c` (code review t-11021GJT, finding 1: a taken answer counts its chat); the late one is refused with `the request changed since it was read` and there is one `resumed` row; then `answerAt` with `stop` and the same old index under `chat-d`: the same refusal, and `testpkg.Snapshot(t, s.Work)` is equal before and after | the second answer written |
| 6 | direct calls of `wordsFit(nil, Row{"words": w})`: `w` is `x` 524274 times (`json.Marshal` of nil rows is `null`, 4 bytes, and the row around the words is 12: 4 + 2*(12 + 524274) = 1048576), 524275 times; `<` 100000 times; a row without words beside `rs` holding one row over the half; that same `rs` with the words `leave it` | nil; error; error; nil; nil | a limit off by one; the length taken before the escapes; a choice without words refused |
| 7 | `TestCeilingModes`, edited: its `go_on` takes `--file` with words | the brief handed in `night`, with no `start` row and in the mode `zzz` holds the block | words tied to `live` |

Row 1 has one more condition: the question its first stop stored contains `--choice go_on --file .light-factory/reply.md`, so the door it names is the door the test opens (P15).

Stay green UNEDITED, and hold E24: `next_test.go::TestNextWalksTheRoute`, `::TestNextPagesAndSaid`, `::TestNextReturnsOnceThenDeadEndsDebtsAndDrops`, `::TestCutStepIsHandedOnceMore`, `::TestCutAfterAQuestion`, `::TestAnotherChatGoesOn` (item 6: `stop` still counts its chat), `::TestRetryWithTheirWords`; `save_test.go::TestNeedSaved`; `run_test.go::TestRetryWritesOneResumedRow`, `::TestStopRefusedOverANewerRow`, `::TestResumeRefusalsAndStop`; `ceiling_test.go::TestCeilingCutStep`, `::TestCeilingChoices`, `::TestCeilingOtherDoors`. The three tests edited in rows 2, 3 and 7 are run once before the edit, on the new code: they are green as they stand too. A test of this list that goes red is a defect of the change, never a reason to edit it.

`estimate:` 40 new nonblank code lines (`withWords` 12 net, `handCut` 7, `wordsFit` 12, `answerAt`, `endRequest` and `resume` 4, data 5; 40 to 50 with the measure of item 5); about 110 test lines (question Q2, ruled (a); plan review, finding 6): no row is cut to meet a number.

## 7. Readers

The Lead's counts (brief, Readers), each answered; "unchanged" means looked at.

| file or name | readers | answer |
|---|---|---|
| `free/free.go` | 1: `knowledge/knowledge.go` | unchanged: names a door of `ask` |
| `free/run.go` | 3: `free/gates.go`, `free/onboard_test.go`, archive | unchanged: none calls `withWords` |
| `free/next.go`, `ceiling_test.go` | 0 | -- |
| `assignments.yaml` | 14 | they read rows by kind; one row is added, one row's text changes. The rows are read here by `rows.FindAssignment` alone; `rows/brief_test.go::TestPartRows` wants the new name in `amend-rows.txt`: done here |
| `amend-rows.txt` | 2: `rows/brief_test.go`, archive | one name added |
| `forge/FACTORY.md` | 46 | one sentence added, none changed; a mechanism path: the commit carries the axis lines |
| `withWords` | `free/run.go`, a comment in `free/free.go` | the call in `withList` stays, `handCut` is added; the comment stays true |
| `answerAt` | `free.go::resume`, `::closeList` | both change in item 6 |
| `part_ceiling_end` | `free/ceiling.go::stopAtCeiling` | unchanged: the same slots |
| the field `words` of a `resumed` row | nobody outside `free` (brief, fact 11) | a retry already writes it |
| `resume`'s refusal text, `with retry` in `Usage` | nobody else (my Grep of `with retry\|goes with --choice retry` over `factory`: `free.go` alone) | -- |

Not changed, and why:
- `factory/START.md`: "asks the person whether to go on" stays true, and the question itself names the door at the moment it is needed; the file is read at every start, so it gets no line it can do without.
- `craft-pages.yaml`, `common.command_text`: it runs the line's command "with the one offered word their reply names (the word or its label alone)", shows the words again "if it names none or two and that line names no command for words of their own", and else hands the reply to `free said`. The ceiling's line now names a command for words, so the general rule alone would leave a gap; the line itself therefore says what to do when no word or both are named. The text of the line decides; the page stays.
- `part_remind_waiting`: "do with their words what its status says" covers the new door.
- `state.go::refusal` at a ceiling sends to `free status`, which shows the door for words.
- `ask.go::saidNext`: stays true (item 7).
- `forge/mechanisms.json`, row `factory/tools/free`: what it protects is unchanged and it names `TestCeilingStopsAndGoesOn` and `TestCeilingSamePlace`, which gain the words.

Blind spots: Grep `withWords|part_retry_words|part_ceiling_end|part_ceiling_words|answerAt|handCut|goes with --choice retry` over `factory`, `.claude`, `.github`, `forge/tools`, `forge/hooks`, `forge/tests`, `measure`: 23 hits in 8 files; seven are named above, the eighth is a kept run's output (`measure/runs/20261223-calibration-3/journal_reading.out`). In the rest of `forge/` the names stand in specs, reviews and the work list alone, and in no rule file.

## 8. Shared functions

| function | as landed on 18a8ecbe | ours |
|---|---|---|
| `free.go::resume(s, a, out)` | `--file` with `retry` alone; `goOn`, then `answerAt` | `retry` or `go_on`; no `goOn` |
| `free.go::answerAt(s, rec, i, row, choice, file, out)` | reads the file, claims the row | the same signature; `goOn`, `wordsFit` in the claim |
| `free.go::closeList` | `goOn`, then `answerAt` for an unreadable plan | no `goOn` there |
| `free.go::endRequest` | `again`, then `closeEnded` | `goOn` between them |
| `free.go::wordsFit` | -- | new |
| `run.go::withWords(rs, st, text)` | the last retry of the stage | and every `go_on` |
| `next.go::handCut(st, k, row)` | the old brief and `part_cut` | the new words between them |
| `run.go::brief`, `::withList`; `state.go::claim`, `::stillAt`; `next.go::hand`, `::readReply`; `ceiling.go::pastCeilings`, `::deadChoices`, `::stopAtCeiling`; `ask.go::saidNext` | -- | not touched |

## 9. otherwise

| choice | a case it does not name |
|---|---|
| the choice a reply names at a ceiling | none or both: no `resume` is run, a number said is kept by `free ceiling`, the two words are shown once more, what was said is kept for the `go_on` |
| `--choice` with `--file` | any other word is refused naming the two that take words; dropping `--file` then names what is offered |
| the place a ceiling met | any step not named is handed through `brief`, or by `handCut`, and both read `withWords` |
| the `choice` of a `resumed` row with words | an unknown one is kept in the record and shown in no brief: nobody knows whom it binds; today no command writes one |
| the `stage` of a `go_on` row | not read: any stage, or none |
| `words` that is no text (a record edited by hand) | read as no words, as today |
| the words file | unreadable, empty, over the bound, too long for the record: refused in one line, no row, the stop stands |
| the person's words | any text, any language, a number or a choice inside: never parsed; a secret is masked |
| the mode of a request | not read |

`project differs:` nothing of a project is fixed: the words are kept in the person's language and form; `.light-factory/reply.md` and the record are the factory's own work folder, n/a -- package-internal. What the words change for a project's files or reports is judged by the step that reads them.
`free agent:` no: today the factory does this worse (a free agent told "go on, but leave the mobile part out" would leave it out; the factory drops the second half), and this node closes that. An agent outside a flow has no ceiling and loses nothing; a request with no such words prints the briefs of today. It works on a harness no package file names (W-662LOQ): the door is a file and a command, no profile is read.

## 10. DoD and witness

From `factory/`, once after the last edit: `go test -count=1 ./tools/free ./tools/rows`. The rest, `go-cognitive`, `go-errcheck` and `go-dead` among them, runs on CI: no error of a call is dropped in a test (`testpkg.Ok`).
Done: items 1 to 9; the texts of section 4 letter for letter; test rows 1 to 7; Grep `"words"\]` over `free/*.go`, non-test: one writer (`answerAt`), and reads in `withWords` and `wordsFit` alone; package text in English with no Cyrillic; the hand-back names the invariants of section 1 with how each is kept, the walk through the headings of `factory/RULES.md` it touches (Refusals and doors; Text shown to a person; Contracts between code and roles; Universality across projects; One action, one way), the limit of section 3, and code lines against the estimate.

## 11. Not probed

- Probed by the Lead after the draft (`forge/specs/recon/20261225-ceiling-words-probe.md`): on today's `retry` door words of 1048576 bytes are written, and `status`, `next` and `stop` are then refused with `stages.jsonl is larger than 1 MiB`; words of 524288 bytes leave the request usable. The premise of item 5 holds.
- The cognitive count of `withWords`, `handCut` and `answerAt`: estimate, under 15; `python -B forge/tools/go_checks.py cognitive`.
- How an agent acts on the two texts: only a live request shows it; none is measured in this track.
- Two `free next` processes at the same instant around a `go_on`: not looked at; one leading agent is the present assumption of `writeSaid` and `writeReply` too.

## 12. Forks

**The Lead's, ruled until the owner's word; nothing here reopens them:** K1 the door and the one writer; K2 every later brief; K3 one reader, two texts; K4 words do not choose; K5 what stays refused; K6 a number is not words; K7 the cut hand-out; K8 modes; K9 old stops.

**The designer's, ruled by the Lead on 25.12.2026 after the probe, until the owner's word: Q1 (a), Q2 (a). The spec is written on both:**
- **Q1. Words too long for the record** (item 5). (a) Refuse once the record with the words passes half of its bound, for `retry` and `go_on` alike; (b) for `go_on` alone; (c) leave it and record a finding. Recommended (a): the same function serves both, a request that can be neither continued nor stopped is the worst outcome here, and it costs about 12 lines. It changes the present `retry` door for words of about half a megabyte and more, and makes the brief's "exactly at `maxRecord`" a refusal.
- **Q2. The tests are longer than the code** (about 75 lines against 40): the brief asks a row for each edge, the usual measure is test lines up to code lines. (a) All rows; (b) stop after row 4. Recommended (a): three rows are edits of standing tests, and rows 5 and 6 alone hold one answer per stop and the limit.

## 13. Small choices closed

- The blocks stand in the order the person spoke, not grouped by kind: "the lower one is the later word" is then true with no date in the text.
- One block for each `go_on`, not one block for all: the cut hand-out can add only the new ones.
- At a cut the new words stand before `part_cut`, whose last sentence tells the step how to end.
- "Half of the room left": a short reply is never refused for the length of the record, and the steps to come keep the other half (plan review, finding 4).
- The retry's text is not reworded for the case of both blocks: the ceiling's text says which word is the later one.

## 14. Trail

Read whole: the brief; `factory/RULES.md`; the frame spec r4 n23; the code review of N3b; `free/free.go`, `run.go`, `next.go`, `ceiling.go`, `ask.go`, `state.go`, `feed.go`, `ceiling_test.go`, `next_test.go`, `stub_test.go`; `rows/brief.go`; `local/package_data.go`; `factory/START.md`; `amend-rows.txt`.
In part: `assignments.yaml` (rows `part_said_header` to `part_remind_waiting`); `forge/FACTORY.md` section 5; `free/brief.go`, `run_test.go`, `ask_test.go`, `save_test.go`; `local/store.go`; `journal/journal.go` (`StageRows`, `GoOn`); `knowledge.go::Redacted`; `rows/brief_test.go::TestPartRows`; `forge/COORDINATOR.md` (Dispatch form).
By Grep alone: `craft-pages.yaml` (the step on questions), `mechanisms.json` (row `factory/tools/free`), `forge/BOOT.md` provision 7, `dispatch.py::READER_ROOTS`, `stub/happy.json`. `forge/siblings.md`, whole: its one axis, one road for one action, is what K3 and item 5 keep.
Not read: the other stubs (`pages3`, `question`, `planbad`; their walks are taken from the tests that use them), `cmd/factory/project_test.go`.
