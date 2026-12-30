# The story after the fifth pass, part C: words of the person while a step is at work (node N4)

Version 3, 29.12.2026, by the Lead on the owner's word W-955CWD: what the person says about the plan while the tester works is passed to him and he changes the work. It is section 4.7 of `forge/specs/20261229-story-fixes-b-code-spec.md`, a node of its own, N4, built after N2. Version 2 was blocked by the critic (`forge/specs/reviews/20261229-story-fixes-n2-rereview.md`); its mends F1 to F7 stand here word for word, compiled and run by it. Ruled by the Lead: a free request is in, one road (its F3). The owner's other word of the hour, W-954CWD, stands in part A, AS-15 and AS-22.

## Now

Words said to a question whose step has passed its gate are written into the answer file and stand in later briefs (`ask.go::saidNext`; `askedText`). The step at work gets them never: `partition` takes only questions of the step in flight.

## New: two roads, the second one sure

**1. At once, by the chat's agent.** `said` prints a text to send (below). `START.md`, the point "Every brief goes to a subagent": replace `; in a story the request stops twice` by:

> . When the person says something about the request while a subagent works, do not wait for its end: pass it on the same way, to the question it speaks of (when they name none: in a story the last stop shown, else the last question that takes words). When the print holds a text for the subagent, send it that text, if your harness can send a message to one at work; if it cannot, `factory free next` hands it over before the step is closed. When you do the step yourself, take it in now. Where no question was asked yet, send the subagent their words as they are and have it record them as theirs; when you cannot send, give them with the next brief you hand on. In a story the request stops twice

Same point: replace `and waits for a new reply, also when the earlier one said to go on: never` by `and the work goes on without waiting; never`.

**2. Before the step is closed, by code.** `free/ask.go`:

```go
// late: words said to a question whose step has passed, which no brief held yet (W-955CWD). A permission and a keep-or-undo
// question take offered words alone; a record with a row of an older package does not say what its briefs held.
func late(q Q, rs []Row) bool {
	if q.Glob != "" || q.Changes != nil || !q.behind(rs) ||
		slices.ContainsFunc(kindRows(rs, "stage_start"), func(r Row) bool { return r["replies"] == nil }) {
		return false
	}
	return slices.ContainsFunc(q.Replies[min(taken(q, rs), len(q.Replies)):], func(reply string) bool { return !isOption(reply) })
}
```

`partition` (its caller is `asked` alone):

```go
closed := slices.ContainsFunc(qs, func(q Q) bool { return q.List && q.Stage == stage && q.Carried != "" }) // no brief goes out over their "close"
// first case of the switch
case !closed && late(q, rs):
```

In `next.go::hand`, before `name := ...`:

```go
if text, err = r.withMidwork(rs, text); err != nil {
	return err
}
```

and in `ask.go`:

```go
// withMidwork ends the brief of a step that goes on with what the person said since its last one: its worker reads only the file's end.
func (r *runner) withMidwork(rs []Row, text string) (string, error) {
	if _, ok := inFlight(rs); !ok || r.held == nil { // a new step's worker reads its brief whole
		return text, nil
	}
	qs, err := questionsOf(r.s, r.rec, rs)
	if err != nil {
		return "", err
	}
	for _, q := range qs {
		if slices.Contains(r.answers, q.N) || !late(q, rs) {
			continue
		}
		part, err := midwork(r.s, r.items, r.rec, q)
		if err != nil {
			return "", err
		}
		text += "\n\n" + part
		hold(r.held, q)
	}
	return text, nil
}
```

- `answerTurn`: for a question with `!q.List && q.Stage != st.ID` the part is `midwork(q)` and not `partAnswer(q)`, which speaks of a question the stage asked itself.
- `midwork(s, items, rec, q)`: the row `part_said_midwork` with the slots `n`, `stage` (the label of the question's step), `reply` (`knowledge.Redacted`, as `askedText` prints it), `task`, `task_id`; no slot the text does not name.
- `saidOn`: when `inFlight(rs)` and `late(q, rs)` hold, with `q` read again after the write, and the last state is none of waiting, a ceiling stop or an end, it prints the line and then the same part: `recorded. Send the text below to the subagent at work now, if your harness can; when you do this step yourself, take it in now. factory free next hands it over before the step is closed.` In every other state `saidNext` keeps its words.
- `replyPart`: when `late(q, rs) && !journal.StateClosed(lastState(rs))`, `rest` is `their words, said after that step had passed: `; else today's words.

**`part_said_midwork`**, new, `stage` null, after `part_stop_again`:

> The person said this while this step was at work, to question %(n)s of the step "%(stage)s" (every reply in order, the later one decides; what was asked is the field `text` of `%(task)s/questions/%(n)s.json`):
> %(reply)s
>
> It decides over the plan and the requirements. Look what it touches and change that, first where your brief has you record it, then in the work. In a story: what your step may write you revise, a changed plan with the `findings` row that begins `Plan changed:` and names `question %(n)s`; what it may not write you name in a `findings` row of your own that names `question %(n)s`, with `send_back` where your brief lets you send something back. In any other request your record file says what you changed and what another step has to change. What is done and still holds stays. When the reply asks something, answer it in your last message. When you took these words in already, say so in one line and change nothing. The file: `%(task)s/questions/%(n)s.answer.md`; a later reply is added there, so read it once more before you end.

Direction of error: words may reach a step twice, never not at all. The price: one more short turn of the same subagent when both roads were walked; it counts as a step for the ceiling.

## Edges

| case | what holds |
|---|---|
| words said in an early part of a step | the next part's brief ends with them; not handed again |
| in the last part, or the step ends in the same minute | the next `next` hands an answer turn before the gate |
| a gate return comes first | its brief ends with them |
| said twice while one step works | one turn with both, or two when the second came after the first turn |
| `go_on` said to a passed stop | an option: nothing is late, no text to send is printed |
| said between a gate and the next hand-out | the next brief holds them |
| said while the step stands at its own question | after that is answered, one turn with both |
| said at the final list, then "close" | the request closes; no brief goes out |
| the step at work is a checker, first or second reading | he writes a finding with `send_back`; when no return is left the report names it |
| the step at work is the report or a mend | he takes them in; what nobody tested for them is named |
| the subagent was cut, or a ceiling stands | the brief handed again counts what the old one held, so the words come before the gate |
| nobody is asked in this mode | words can still be said and are handed; nobody is waited for |
| a permission, "keep or undo" | offered words alone, as today |
| a record with a row of an older package | today's road |
| a free request, an ordinary question | the same road |
| no question asked yet | the message, or the words given with the next brief |

project differs: n/a -- package-internal. harness: sending to a subagent at work is used where it exists and never needed.
free agent: it hears the person at once; without this the factory is worse.
otherwise: a state of the request not named above keeps today's words of `saidNext`.

## Node N4

owns: `factory/tools/free/ask.go`, `factory/tools/free/next.go`, `factory/START.md`, `factory/data/assignments.yaml` (`part_said_midwork`), `factory/docs/story.md`, tests `stop_test.go`, `ask_test.go` or where the named tests stand. estimate: 70 lines of Go, 70 of tests.

- test: TestWordsWhileAStepWorks, over the tale's flow: words to a passed first stop while a later step works in its last part: `said` prints the part; `next` hands the same step an answer turn with it and writes no gate; the next `next` gates, and the words are not handed again.
- test: same: words in an early part stand after the next part's own text and are not handed again.
- test: same: words at the list, then the close: `done`, no brief.
- test: same: `go_on` to a passed stop: `said` prints no part, `next` gates at once.
- test: same: words said at a ceiling between two steps: the next brief holds them, and `next` after it hands no answer turn.
- test: same: an ordinary question in a free request: one turn at the executor, none at the checkers, none for an old answer.
- Present tests that change: TestStopHoldsForWhatWasSeen ("too late" is no longer "not taken in"), TestStopLiftedByTheirWord ("and this"), TestWordsToAPassedStep (its carried row), TestReplyUsedAcrossTheSteps (the third word reaches the last step); any other red is named in the report with its reason. The whole package has not been run with these mends: run it early.

## Docs

`docs/story.md`, "The two stops": `Words said after it has gone past open nothing again: every later brief carries them.` becomes `Words said after it has gone past open no stop again: the step at work takes them in, and every later brief carries them.` The sentence on a repeat stands in part B, 4.6.
