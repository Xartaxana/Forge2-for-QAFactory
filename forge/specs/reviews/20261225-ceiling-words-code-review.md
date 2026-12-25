# Code review: the person's words at a ceiling stop (L-643XKW), t-11021GJT

Reviewed: `git diff 5f46be2f d89848e7` (builder t-11020GJT). Go paths are under `factory/tools/free/`. Runs were made in scratch clones; the builder's tree is untouched.

## Verdict lines

- the diff: fit_with_fixes -- 0 blocking, 1 medium (1), 2 minor (2, 3). The behaviour is the spec's; no path was found where taken words miss a later brief.
- 1, test rows: fit_with_fixes -- rows 1, 2a, 2 to 7 are all there with the spec's values; two of three mutants are killed, the third shows a behaviour of item 6 with no row (1)
- 2, `withWords`: fit -- run: record order, last retry alone, no rows gives `"x\n"` back; `words` as a number or a list, an unknown `choice`, a `choice` that is a list, another row kind: text unchanged, no panic; `%(task)s` inside the words is not filled
- 3, `handCut`: fit -- the slice starts after the last `stage_start`, which is the row in flight; the mutant that passes all rows is killed; with no new words `withWords` returns the brief as it came
- 4, `wordsFit`: fit -- both sides of the number, escapes, no words, a short reply on a long record are tested; both `Marshal` errors are returned; it runs inside the claim, and `cmp.Or` gives `again`'s refusal first
- 5, `goOn`: fit_with_fixes -- the code is right, one of its two new places is untested (1). Run: `go_on` from a second chat gives one `free_on`, still one after its `next`; `stop` gives `free_on` then `path_end`; `stop` at the list with no plan gives the same two
- 6, order of refusals: fit -- `resume` keeps the order of the spec's table; the snapshot of the work folder is equal for all 14 refused calls and both late answers
- 7, texts: fit -- compared by script with section 4: both rows, both refusals and the FACTORY.md sentence are equal; the rest of `part_ceiling_end` and of FACTORY.md is byte-equal to the base; the agent's part is one line; no Cyrillic and no CR in the `factory/` diff
- 8, tests that stay green: fit -- `ceiling_test.go` is the only test file in the diff; its base version passes whole on the new code; the three edited tests lost no assertion
- 9, code size: fit_with_fixes -- it stands but for 9 lines (2)
- 10, factory/RULES.md: fit -- walked below
- tests: fit_with_fixes -- (1); sources named, no import-time red, no pin on role text
- one road: fit -- one door, one writer (`answerAt`), one reader (`withWords`) for both stops; no language, harness or project is named
- factory node: fit -- the spec's `project differs:` and `free agent:` hold for the code; no profile is read, so an unknown harness works (W-662LOQ)
- otherwise: fit -- tried: choice `zzz` with words (kept, in no brief), `words` that is no text (no words), a file of bytes that are no UTF-8 (taken, the record stays readable), mode `zzz` (taken), any other `--choice` with `--file` (refused, naming the two)
- VARIETY: fit -- no variety axis is read; nothing blocks or defaults on an unknown value
- architecture: fit -- the five invariants of the spec's section 1 are kept; producer and readers of `resumed.words` walked: written in `answerAt`, read in `withWords` and `wordsFit`
- DUPLICATION AND CONSISTENCY: none found: grepped `words"\]`, `withWords`, `r\.hand\(`, `r\.brief\(`, `goOn\(`, `maxRecord` over `free/*.go`; `withWords` was extended, no second reader; the size check has no twin that measures a whole record
- CODE QUALITY: fit_with_fixes -- (2), (3); no function is over 60 lines or 3 levels
- siblings: fit -- `TestRetryWithTheirWords` and `TestNeedSaved` are unedited and green; the `next` analog is another class (seam notes)
- class completeness: walked the words at every stop (`retry`, `go_on`, `stop`, `without`, late answer), every hand-out (first, return, page, answer turn, cut, after a retry), and size, escapes, bad encoding, empty input, wrong type; leftovers: none
- ratchets, exclusions, `remains:` doors: no row added or raised by the diff
- probe: 3 mutants, 2 killed, 1 survived (1)

## Findings

**1. Medium, does not block, fix in this round. Nothing checks that a taken `go_on` or `retry` counts its chat (`free.go:399`; spec section 6, row 5). Logic: no.**
Item 6 moves `goOn` into `answerAt`, after `claim`. With that line deleted, `TestAnotherChatGoesOn` and the whole package stay green: that test resumes only with `stop`, and in the walks `next` counts the chat again. Failure: the line is lost in a later edit, a second chat answers `go_on` and ends there, and its spend is on no Cost page. The refused side is tested, the taken side is not.
Fix in `ceiling_test.go::TestCeilingWordsRefused`: import `"factory/tools/journal"`, and around the present `ok(... " a\r\nb \r\n")` line put

```go
	s.Session = "chat-c"
	ok(t, s, rec, "resume", "--choice", "go_on", "--file", wordsFile(t, string(rune(0xFEFF))+" a\r\nb \r\n"))
	if m := testpkg.Ok(journal.Accounting(s))(t).Marks; m[len(m)-1].Kind != "free_on" || m[len(m)-1].Session != "chat-c" {
		t.Errorf("a taken answer counts no chat: %v", m)
	}
```

Run: green on the code, red on the mutant (`a taken answer counts no chat`). In the spec's row 5 add to "expected": "the first answer, given from `chat-c`, leaves one `free_on` mark of `chat-c`".

**2. Minor, does not block. Nine lines can go with no change of behaviour (`run.go:330-341`, `free.go:409-416`). Logic: no.**
In the second loop of `withWords`, `i == retry` already implies a `resumed` row with words, so the guard and the four-way `switch` repeat each other. Replace both, down to the line before `said, err :=`, with

```go
		kind := "part_ceiling_words"
		if i == retry {
			kind = "part_retry_words"
		} else if kindOf(row) != "resumed" || row["choice"] != "go_on" || str(row["words"]) == "" {
			continue
		}
```

In `wordsFit` replace the two `Marshal` calls and their checks with (the file already imports `cmp`)

```go
	held, err1 := json.Marshal(rs)
	line, err2 := json.Marshal(row)
	if err := cmp.Or(err1, err2); err != nil {
		return err
	}
```

Run with 1 and 3: `free` and `rows` green, vet clean, cognitive and errcheck 0 findings.

**3. Minor, does not block. A comment is no longer true (`free.go:388`). Logic: no.**
`// their own words go into the step run again (withWords)`: the words of a `go_on` go into every later brief. Replace with `// their own words go into the briefs written from here on (withWords)`.

## The size, point 9

The 72 is gross and counts 7 comment lines, 6 data lines, one name and one FACTORY.md line; 18 lines were removed, so the net is 54. The estimate was built from net parts ("`withWords` 12 net"), so 54 against 45 is the like comparison: 1.2 times. With finding 2 it is 45.

| place | added / removed | judgment |
|---|---|---|
| `withWords` | 27 / 8 | 6 lines go (2); the rest is needed |
| `wordsFit` | 19 with its comment | 3 lines go (2) |
| `handCut` | 9 / 1 | stands: the rows must be read afresh, since `lead` works on rows filtered by `pastCeilings` |
| `answerAt`, `endRequest`, `resume`, `closeList` | 9 / 7 | stands |
| data, names, FACTORY.md | 8 / 3 | the spec's texts |

Tests, 181 lines: no row is to be cut. Every case maps to an edge of section 5, and Q2 rules that no row goes to meet a number. The nearest to duplicates are the `without` case (same branch as `stop`) and the ordinary dead end, `waiting` and `point` cases (refused without `--file` in `TestCeilingChoices`). They are one table line each, and here they also hold the refusal order with a file and "writes nothing". The spec's estimate was low, not the tests long.

## Seam and class notes

- **The `next` analog the builder left: not this class, no node needed.** The defect here was a mark for an answer that was not taken. A chat that runs `next` has taken up the request whatever `next` then says (a missing checker's reply, for one), so its mark is true. The call must also stand before `lead`: `lead` can end the request, and `journal.GoOn` writes no mark for an ended one. Spec item 6 keeps it.
- `goOn` inside `ending` takes the journal's lock under the rows lock, as `closeEnded` does on the next line: no new lock order. A journal that cannot be written gives a note, never a refusal.
- Between `claim` and `goOn` another chat may end the request; `GoOn` then writes nothing, so nothing runs after the end.
- All five composed hand-outs go through `brief`, then `withList`, then `withWords`; the sixth is `handCut`. `state.go::stepOut` stops `free status` from offering an old brief once a `resumed` row follows it.
- factory/RULES.md, headings touched. Refusals and doors: the refusal names doors the agent has, and the question's own door is opened by row 1. Text shown to a person: the two words stay the closed set, the agent's line is left out when shown. Contracts between code and roles: presence of words is the trigger, never meaning. Universality: nothing of a project is fixed. One action, one way: one writer, one reader. Identity and evidence, a way out of every state: `wordsFit` keeps `stop` usable.

## Spot-checks

- Builder's claim "the three edited tests are green as they stood": reproduced (base test file on the new code, 14 of 14 `TestCeiling*` pass).
- Claim "one writer, reads in two places": Grep `words"\]` over non-test `free/*.go` gives `free.go` 393 (write), 406, and `run.go` 325, 330, 342.
- Bad encoding: seven answers of 30000 to 87000 bytes `E4` in a row. Five were taken, two refused; the record ended at 922180 bytes and was readable.
- Not checked: the CI run, `ci.py --local` (outside this dispatch), and how an agent acts on the texts.

## Trail

Read whole: `20261225-ceiling-words-spec.md`, `20261225-ceiling-words-spec-review.md`, `20261225-ceiling-words-probe.md`, the diff.
In part: `factory/RULES.md` (all headings, long lines cut at 1200 to 1500 characters); `free.go`, `run.go`, `next.go`, `ceiling.go`, `state.go`, `ask.go`, `save.go`, `ceiling_test.go`, `next_test.go`, `run_test.go`, `ask_test.go`; `package_data.go` (`ReadText`), `knowledge.go` (`Redacted`), `journal.go` (`StageRows`, `GoOn`); `assignments.yaml`; `forge/siblings.md`; `20261224-emergency-stop-spec-r4-n23.md` (by Grep: N3 items 5 to 9).

Runs, in `/tmp/claude-0/s/576780019133/scratchpad/t-11021GJT-1`:

```
control, clone c at d89848e7: go test -count=1 ./tools/free ./tools/rows
ok  	factory/tools/free	18.817s
ok  	factory/tools/rows	0.072s

mutate_once.py, next.go: rs[lastKind(rs, "stage_start")+1:] -> rs, TestCeilingWordsOnACutStep
outcome: killed
mutate_once.py, free.go: goOn after claim removed, TestAnotherChatGoesOn
outcome: survived
mutate_once.py, free.go: cmp.Or(again(rs), wordsFit(rs, resumed)) -> again(rs), TestCeilingWordsRefused
outcome: killed
git status --porcelain after them: empty

the survivor again, whole package (clone e): go test -count=1 ./tools/free
ok  	factory/tools/free	17.153s
the survivor with the row of finding 1: --- FAIL: TestCeilingWordsRefused

chats (throwaway test, clone d):
go_on: after resume ["free_start:chat-a" "free_on:chat-b"], after next ["free_start:chat-a" "free_on:chat-b"]
stop: after resume ["free_start:chat-a" "free_on:chat-b" "path_end:chat-b"]
closeList, no plan: <nil> ["free_start:chat-a" "free_on:chat-b" "path_end:chat-b"]

findings 1 to 3 applied (clone d): go vet ./tools/free && go test -count=1 ./tools/free ./tools/rows
ok  	factory/tools/free	17.353s
ok  	factory/tools/rows	0.072s
cognitive: 0 findings
errcheck: 0 findings
```
