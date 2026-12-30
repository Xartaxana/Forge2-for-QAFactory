# Plan review: the person's words at a ceiling stop (L-643XKW), t-11019GJT

Reviewed: `forge/specs/20261225-ceiling-words-spec.md` ("the spec", line numbers at c35df060). Code paths are under `factory/tools/`. I built items 1 to 6 and the texts in a scratch copy of `factory/` and ran the present tests and the spec's rows there.

## Verdict lines

- the spec: blocker -- 1 blocking finding (1), a contradiction inside one shipped text; 3 major (2, 3, 4), 2 minor (5, 6). failure_class: spec. Every fix is replacement text below; the design stands as drafted.
- 1, edges: fit_with_fixes -- all ten are named, with an invariant and exact expected values; edge 5 of the brief ("every refusal writes nothing") is not kept for a late `stop` (3), and a short reply on a long record is lost (4)
- 2, the words reach every brief: fit -- six places traced and run, the cut hand-out exactly once
- 3, nobody chooses for the person: blocker -- the choice itself is safe, but the text orders "run nothing" where a number must be kept (1), and leaves open whether a plain "go on" names the choice (2)
- 4, refusals: fit_with_fixes -- the order is stated and right; finding 3
- 5, no words, no change: fit -- the present tests of `free` and `rows` are green unedited on the scratch build
- 6, names: fit -- every sampled symbol stands as described
- 7, texts: blocker -- finding 1; finding 5 is a sentence that can be read backwards
- 8, otherwise, `project differs:`, `free agent:`: fit_with_fixes -- answered; the first `otherwise` row repeats finding 1
- 9, estimate and size: fit_with_fixes -- code is right, test lines are low (6); it fits one dispatch
- 10, conflicts and guesses: blocker -- finding 1 (K4 against K6); nothing else has to be guessed
- tests: fit_with_fixes -- each row has a source and can fail; rows to add in 3 and 4
- one road, factory node: fit -- one door, one writer, one reader for both stops; no language, harness or project is named; all three answers stand
- otherwise: fit_with_fixes -- cases tried: a reply with a number alone (1); "go on, but ..." in plain words (2); an unknown `choice` with words (kept, shown nowhere); `%(task)s` inside the words (not filled); mode `zzz` (taken)
- VARIETY: fit -- no axis value is read
- DUPLICATION AND CONSISTENCY: none found: grepped `"words"\]`, `deadEnd(`, `part_retry_words`; `withWords` is extended, no second reader
- CODE QUALITY: fit -- in my build `withWords` is about 22 lines, nesting 2
- siblings: fit -- `TestRetryWithTheirWords` and the retry rows of `TestNeedSaved` are green unedited; the one change to `retry` beyond the ruling is in finding 4
- class completeness: walked the person's words at every stop (retry, go_on, stop, without, number, late answer), and size, encoding, empty and broken input; leftovers: none
- ratchets, exclusions, `remains:` doors: none in the plan
- probe: none -- plan gate, and the dispatch rules mutation runs out

## Findings

**1. BLOCKS. The question's text forbids keeping the person's number (spec line 130; pair (a), line 173; the first `otherwise` row, line 240).** Input: the person answers "make it 200 steps". That names neither word, so the text says "run nothing and show them the two words once more". Its last sentence says to run `free ceiling` for such a reply, and the line above it invites the person to say a number. An agent that follows the first order sets nothing; the number then travels as words with the `go_on`, and no step can act on it. K6 sends a number through `free ceiling`. Replace line 130 whole (this holds fix 2 too):

```text
For the agent only: factory free resume --task %(task_id)s --choice <the word>. When their reply names go_on (the word itself, or a plain "go on" in any language) and says more, write everything they said in reply to this question word for word to `.light-factory/reply.md` with your file-writing tool and run factory free resume --task %(task_id)s --choice go_on --file .light-factory/reply.md instead. Words alone choose nothing: when the reply names neither word, or both, run no resume and show them the two words once more; what they said already goes into that file with their go_on. stop takes no words. A new number in the person's own words is not a choice: keep it at once, before any go_on, with factory free ceiling --task %(task_id)s --set <name>=<n>, <name> one of %(names)s. The choice is the person's: never answer it yourself and change no ceiling yourself; when nobody answers, end your turn.
```

Same slots, one line. Line 173 (a): "words alone run no `resume`; a number in them is kept by `free ceiling` (K6); the two words are shown once more (K4)". Line 240: "none or both: no `resume` is run, a number said is kept by `free ceiling`, the two words are shown once more, what was said is kept for the `go_on`".

**2. Major, fix before the build. "Names go_on" does not say whether the card's own example passes (line 130).** The brief's case is "go on, but leave the mobile part out", in the person's language. The token is `go_on`; the label is "Go on from the same place". An agent reading the token literally asks again: nothing is lost, but the very case of this node costs one more question. The text in fix 1 settles it. This is a reading of K4 ("the word or its label"), so the Lead decides it; if he reads K4 strictly, drop the bracket and say in the hand-back that such a reply is asked once more.

**3. Major, fix before the build. A refused `stop` still writes (item 6, lines 98 to 100; section 1 line 14).** The spec says "a refused `resume` writes nothing at all", yet puts `goOn` before `endRequest`, whose check under the lock can refuse. Run: `answerAt(..., "stop", ...)` from another chat with the index of a row already answered gives "the request changed since it was read", and the Cost line is written. Replace line 99:

```text
- for `stop`: inside `endRequest`, in its function `ending`, after `again(rows)` held and before `closeEnded` (which ends the request in the journal, and after that the journal takes no mark);
```

`closeEnded` already takes the journal's lock under the rows lock at this place, so no new lock order appears. In section 8 add: `free.go::endRequest` | `again`, then `closeEnded` | `goOn` between them. In test row 5 (line 186) add: "then `answerAt` with `stop` and the same old index under `chat-d`: the same refusal, and `testpkg.Snapshot(t, s.Work)` is equal before and after". With this change my build passes that row and `TestAnotherChatGoesOn`, `TestStopRefusedOverANewerRow`.

**4. Major, fix before the build. On a long record every word is refused, however short (item 5, lines 90 to 96).** Input: a record already over 524288 bytes (earlier long words, long gate problems) and the reply "leave it". Output: refused, with two doors. Fewer words does not help, and "without `--file`" drops what the person said. Today's `retry` takes those words, so this is also a loss for the sibling. Q1 (a) stays; only the measure changes: the words may take at most half of the room that is left. Replace the second bullet, the text and the note after it:

```text
- Else, with `held` the length of `json.Marshal(rs)` and `line` the length of `json.Marshal(row)` (escapes counted: a `<` is six bytes there), it refuses when `held + 2*line > maxRecord`: the words may take half of the room left, so a short reply always fits a record that still has room, and the next steps keep the other half.
```

```text
free: these words would take %d bytes, more than half of what is left of the %d the request's record holds, and the rest is kept for the steps to come; put the long text in a file of the project, name that file in the words file and say the substance there in fewer words, or take the choice without --file
```

The first `%d` is `line`, the second `maxRecord`. An error of either `Marshal` is returned. Follow-ups:
- test row 4 (line 185): `passes 524288 bytes` becomes `more than half of what is left of the 1048576`;
- test row 6 (line 187): the numbers stay. `json.Marshal` of nil rows is `null`, 4 bytes, and the row around the words is 12: 4 + 2*(12 + 524274) = 1048576. Reword the reason in brackets so. Add the input: `rs` with one row over the half and the words `leave it`, expected nil;
- E5 (line 150): "words that take exactly half of the room left; one byte over; escapes";
- line 278: "Half of the room left: a short reply is never refused for the length of the record".

Run in my build: every row above holds.

**5. Minor, fix before the build. A sentence can be read backwards (`part_ceiling_words`, line 121).** "do not do it, ask for it or return it" also reads as "do not do it: ask for it or return it", the opposite order to a checker. Replace with: "do not do it, do not ask for it, and return no step for it."

**6. Minor, does not block. The test estimate is low (line 194).** A compact version of all rows took 139 nonblank lines as a file of its own; with rows 2, 3 and 7 as edits expect about 110, not 75. Code: 46 changed nonblank Go lines with comments, so 40 to 50 is believable with fix 4. Write "about 110 test lines" so the builder does not cut rows to meet a number. If a row must go, the weakest is the `without` case of row 4 (the same branch as `stop`).

## Seam and class notes

- (a) `handCut`. `withList` reads the rows before `hand` appends the `stage_start`, and a ceiling met inside `hand` returns before any brief is written. So a row before the last `stage_start` is in that brief, a row after it is not. A stop and its `go_on` between that row and the cut fall into the slice, as wanted. A `retry` row cannot stand there: `deadEnd` has two callers, `stopAtCeiling` and `planLeft`; the second runs only after a `gate` row, and `inFlight` wants the hand-out after the last gate.
- `free status` offers the old brief again (`part_in_flight`) only while no `resumed` row follows the hand-out (`state.go::stepOut`), so after a `go_on` it cannot hand a brief without the words.
- (b) `answerAt` has two callers, both lose their `goOn`. `closeList` with a readable plan claims by itself and counts through `next`; with an unreadable one it goes by `answerAt`, counted once.
- (c) `claimRows` passes `pre` the rows read under the lock, so `again` and `wordsFit` see the same rows. `cmp.Or` evaluates both and returns the first error, so "the request changed" comes first, as line 57 says.
- `common.command_text`: once the line names a command for words, the general rule falls through to `free said`, which this print does not name. The line's own order fills that; with fix 1 there is no gap.
- K1 to K9 and Q1, Q2: none is decided wrongly; finding 4 changes the measure of Q1 (a), not the ruling.

## Spot-checks

- Words nowhere else: `with retry|goes with --choice retry` over `factory` gives `free.go` alone; positive control of the same shape, `part_retry_words`: three files.
- E12: `cmd/factory/project_test.go::TestStopHoldsEveryCommand` exists. E23 can fail: `staged` calls `journal.Start`, so `GoOn` from a second chat does write a line.
- Not run: `go-cognitive` (the scratch copy lacks `go_metrics`); by hand `withWords` is about 10.

## Trail

Read whole: the spec, the brief, the probe, `factory/RULES.md`, `free/free.go`, `run.go`, `next.go`, `ask.go`, `ceiling.go`, `state.go`, `ceiling_test.go`, `next_test.go`.
In part: `free/stub_test.go`, `run_test.go`, `save_test.go`, `ask_test.go`, `save.go` (`closeEnded`), `feed.go` (`pageText`), `entry.go`; `rows/brief.go` (`RenderBrief`), `rows/brief_test.go`; `journal/journal.go` (`StageRows`, `GoOn`); `local/package_data.go`, `local/store.go` (`Locked`); `factory/data/assignments.yaml`, `factory/data/craft-pages.yaml` (`command_text`); `factory/START.md`; `forge/FACTORY.md` section 5 (its lines on the ceiling), `forge/BOOT.md` provision 7, `forge/siblings.md`; `forge/specs/20261224-emergency-stop-spec-r4-n23.md` (N3 with its texts and tests).
Run in `/tmp/claude-0/s/576780019133/scratchpad/t-11019GJT-1/factory` (go1.27.5):
- the spec as drafted: `go test -count=1 ./tools/free ./tools/rows` -> `ok factory/tools/free 18.413s`, `ok factory/tools/rows 0.074s`
- the spec's rows (row 7 in modes `night` and `zzz`): `go test -count=1 -run TestZZ -v ./tools/free` -> PASS, row 2a by `-run TestYY` -> `ok`; the late stop printed `the request changed since it was read ... wrote: true`
- with fixes 3 and 4: `go test -count=1 -v ./tools/free` -> `ok factory/tools/free 20.511s`; the late stop printed `wrote: false`, short words on a long record were taken
