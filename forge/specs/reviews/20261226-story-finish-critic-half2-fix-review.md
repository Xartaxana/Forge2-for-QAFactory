# Re-review of the fix round: the story's critic, second half (t-11117PEF, node N8, L-335JGZ)

Reviewed: `git diff 0ac2cef6..13f09530` (3 files, +80 -37) against F1 to F7 of `20261226-story-finish-critic-half2-code-review.md`, and the edit of spec 4.4 in 67ece6a5.

whole fix diff: blocker -- F1 to F6 are done as prescribed and work. One sibling of F1 is still open (N1): after a retry with words, the report's critic is told to put them into the answer. The fix is one data line.
failure_class: spec (the first verdict walked this part and kept it whole: "the critic must know them"; it did not separate the words from the order beside them)

## Findings

**N1 (blocks). A performer's order still reaches a critic through `withWords`.** `factory/data/assignments.yaml`, `part_retry_words`, filled from line 8 of `part_road_story` (`road_words`).
- Input, reproduced: the report comes to a dead end, the person runs `resume --choice retry --file <words>`, the performer repairs `save.json`, the critic is handed.
- Wrong output: `briefs/17-report.md` (`critic: 1`), and 18 after silence, hold "Where they differ from the request, they decide ... put what they change into the rows this brief has you write, and what fits none of them into a `findings` row (at the report stage, into the answer)."
- Harm: that of F1. The report's critic is ordered to edit the answer it then calls `independent`; `part_critic` above it says "change nothing else", and `MayWrite` does not guard files.
- The words must stay, for the critic judges by them. Only the order must name its addressee.
- Fix, in `part_road_story`:
  - OLD: ``into a `findings` row (at the report stage, into the answer)",``
  - NEW: ``into a `findings` row (at the report stage, into the answer). Only the author of the work does this: a second reader leaves the work unchanged and holds it against these words",``
- `road_words` stands in this one part and only in a story's words; a free request does not change. No test row is owed: it is role text.
- Tried in my clone: `./tools/free`, `./tools/rows`, `./cmd/factory` ok. Patch: `/tmp/claude-0/s/673870711827/scratchpad/t-11117PEF-critic-2/n1.patch`.

## Verdict per thing

F1: fit -- the branch is the first statement of `listPart`, as prescribed. It closes part_answer_list, part_final_again and the part_answer of a list. Every other road was walked (class completeness); the one left is N1, outside `listPart`.
F2: fit -- the filter is gone in `namedAtEnd` and stays in `readingOf`. Judged: what it can name beyond a critic's debt is an older performer's own marked row at `report`. `MayWrite` refuses such a row today, so this holds only for a story in flight across the package change. The words "a second reader's finding" are then inexact, but nothing is lost or stopped, and E7 already counts the row as unsettled. `fixed`, `note` and replaced rows stay out.
F3: fit -- `withPart` keeps the text, order and separator of both briefs; `part_cut` comes last and only when `r.cut`. As read by a critic it fits: "forgot to write what this brief asks for", "or the record rows", "repair what is half done" is bound to what this step made, and "inside the limits this brief sets" keeps the critic's own ban. After `critic_again` the two do not clash: one narrows what is judged, the other says to look for what was left behind.
F4: fit -- all rows are there: the two method words, the settled finding with a broken file, `bug_answer`, the ceiling, the cut fix, the retry. Each asserts at a door or in a brief and would fail on its mutant; the builder's kills agree with the assertions.
F5: fit -- whole-word grep for `readRow` in `factory/tools`: 0 hits; `rowAfterCritic` has its comment, definition and one call.
F6: fit -- `firstBrief`: 0 hits; `briefOf(..., "reds", 0)` is a performer's brief, for `reds` has no critic.
retry words in a critic's brief: blocker -- N1.
border: fit -- the changed lines equal the first critic's patch (compared by script, no difference). Beyond the verdict's text there is one doc sentence on `handCritic`, and it is true.
spec edit of 4.4: fit -- the `left` line says what `namedAtEnd` does; the line on handing says when `critic_again` goes out, that its `seq` is `rd.before`, and that `part_cut` stands at the end. "Never holds the person's list or the order to take answers in" is true of the code. With N1 add after it: "The person's words at a retry stay in it, with the order to write them in addressed to the author of the work alone."
tests (Q5): fit -- no duplicate row; the new test is 11 lines. 40 code lines and 77 test lines touched, inside the sums of the first verdict.
DUPLICATION AND CONSISTENCY (Q6): fit -- `withPart` replaces two appends. `handCut` keeps its own: it starts from an old brief's text and sets three fields between, so nothing is gained by joining them.
CODE QUALITY (Q7): fit -- `handCritic` 14 lines, one level; gofmt and vet clean.
VARIETY: fit -- the fix adds no refusal and no stop.
one road (Q12): fit -- no language, project or case is named; N1's fix is a data line of the story's road.
factory node: fit -- the fix changes none of the answers in the spec's 1.6.
ratchets (Q9): fit -- no ratchet, allow or `default_of` row in the diff.
CI run: not judged -- not looked up; the pull request's to show.

otherwise: blocker -- cases tried: a list answered, the report returned, dead end, retry with words, critic, silent critic (the list is absent from both critics' briefs, the old findings are named at the end, state `done`; the words' order leaks, N1); a critic silent at a later reading (gets `critic_again`, then `part_cut`; the old finding stays open); a fix performer after an answer turn (`r.critic` is 0, so it keeps the list); a ceiling at the silent critic's hand-out (read only: `hand` stops before its row, so the next `next` reads the same state).

class completeness: surface: text for a performer in a brief made by `brief` for a critic. Walked: part_ask, part_ask_bug, part_travels, open_bug, part_answer (its three callers: `withList`, `answerTurn`, `bugReplies`), part_answer_words, part_answer_list, part_final_again: absent from a critic's brief. `answerTurn` hands before the gate, so `r.answers` is never set at a critic's hand-out. `handCut` passes a critic over, so no old brief is copied. part_ceiling_words binds every step and orders no edit of another's work: fit. part_safety, part_factory: fit. part_retry_words: N1. Seq windows: `open`, `word` and `before` are unchanged; `left` has none now, as meant. `replies` on a critic's row is empty, and its reader (`taken`) takes the most of all rows, so "reply used" still prints: seen in the end print.

probe: none -- I ran `mutate_once.py` three times with `--test TestCritic`; it needs a whole test name, so each run ended `outcome: invalid` with no mutant run. The limit of three counts invalid runs, so I stopped. The kills rest on the builder's six, checked by reading against the rows.
replacement texts: N1, spec sentence re-read; not re-read: none. N1 traced for the performer after a retry (its order is unchanged), the critic of the plan and of the report (words, no order to edit) and a free request (the line is not used). A first wording of mine broke the text row at `story_brief_test.go:178`; the one above keeps the pinned sentence.

## Trail

- Read: the first verdict; the fix diff; the spec diff, and by grep the lines of sections 3, 4.4 and 6 on retry and marks. In the code: `story_critic.go` whole; of `run.go` the brief, list and gate parts; of `next.go` `next` to `needSaid`; of `ask.go` the list, asking and answer turn; `story_brief.go` to line 257; `record/edit.go::MayWrite`; the shared parts named above.
- Not read: the first diff as such, the frame spec, the plan review.
- Run in a clone at 13f09530: `go test ./tools/free -run Critic` ok (4.9 s); `gofmt -l`, `go vet ./tools/free` no output; two throwaway test files that walk the cases under `otherwise` and print each brief's flags, removed after.
- Run with N1's line: `./tools/free` ok (44.3 s), `./tools/rows` ok, `./cmd/factory` ok; then restored, status empty.
- Taken from the builder's layer, not re-run: `cognitive`, `staticcheck`, `./tools/record`, the six mutants.
- The builder's worktree: status empty, HEAD 13f09530.
