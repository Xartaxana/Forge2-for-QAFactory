# Brief: the re-spec of A39's node N1, the write road (L-370JGZ)

Written by the Lead, 31.12.2026, for the designer: the fourth and last round on this spec. The ruling text is the Architect's answer, `forge/specs/20261231-access-denials-architect-answer.md`: its invariants A to F bind, word for word. The first brief `forge/specs/20261231-access-denials-brief.md` stands where that answer does not change it (its R2, R3, R6 to R9, seams, non-goals).

## Goal and measure

The person's lasting no, its lift, their lasting yes and its taking back reach the store in the turn that hears them, so the store is right at every moment and no text rebuilds an order. Measure: the walks below, as tests where code can show them, and the texts that carry them; behaviour of a model is shown only by the later measuring run.

## What to draft

1. `forge/specs/20261231-access-denials-spec.md`, in place, complete: scope and head, N1, otherwise, edges, readers, seams, forks, trail. The head says in two or three sentences what changed and why; the two paragraphs "State on ..." and "For the Architect ..." go. No text the answer removes stays anywhere (in 1d to 1g, 2.2, 5, 6, 10: "older", "later", "newer", "earlier" as a rule for the role; the end row of a no or a yes in a list; an `allowed` row in a list).
2. "The saver as it is" stays, with S14 added (third review, H4) and H5's half sentence in S1; its column "what it means for N1" and "The ready texts against this model" follow the new road or go. S8 and S13 say what the code does before and after N1.
3. New code of N1: invariant D in `knowledge.go` (`answerRule` and what calls it), the end print of D in `state.go`, D's print in the last stage's brief (E), F in `save.go` or the gate. Every fragment whole, ready to paste, with the reason for each line's existence; the estimate of lines.
4. New texts of N1: the four commands (no, lift, yes for good, yes taken back) in `part_answer` and its twin `part_said_midwork`; the block `part_acts`; the last stages `free_final` and `story_report`; `free_execute`, `free_onboard`. Every edit as exact old text and new text.
5. H3 as the third review gives it: 1c's condition, `part_acts_unread`, section 5, the test rows; and in the second file N2's `settled` case and test row.
6. `forge/specs/20261231-access-denials-spec-n2-n3.md` (split off by the Lead, no word changed): N2 and N3 stay as they are but for H3 and for each sentence of N3 and 3b to 3d that the new road makes false (a yes saved at the end; the command ends no row of theirs). List each such edit in the head.
7. Section 9 gains the six walks of the answer and the seventh below.

Each file stays at or under 40,000 bytes. The first has 44,603 now: shorten by what the new road removes; if it still passes the cap, move sections 6 to 11 into a third file `forge/specs/20261231-access-denials-spec-readers.md`, never cut them.

## Facts, measured by the Lead at 8d38ecb2 (0 behind origin/main)

- W1. **One reply can be handed to a stage more than once.** `ask.go::saidNow` prints `part_said_midwork` for the worker at once, and the next brief hands the same words again (`withMidwork`, `late`); `next.go::handCut` hands a cut answer turn its old brief again. (existing test `TestWordsWhileAStepWorks`, "in the last part": both prints hold the head and the words; green). So a no heard, stored, then lifted by another answer can be heard again after its lift. The three reviews did not try this.
- W2. `answerRule` has four callers: `moved`, `keyedRow`, `canSupersede`, `Stale` (`grep -rn answerRule factory --include=*.go`). `s.Request` is set only by `run.go::newRunner`; at the command line it is "".
- W3. So a guard that merely opens for the command lets `set denied.x` over a taken key REPLACE the older no by name, not by id (`keyedRow`, S7, M1 of the second round). Today that call is refused.
- W4. `knowledge` cannot import `free` or `journal` (`go list`: `journal` imports `knowledge`); its one hook is `keys.go::Answers`, set by `answers.go::AnswerOf`, which already runs in `answerCited` before each session write that cites an answer, and holds the record (`lookup`). `journal.StateClosed(lastState(rs))` is the one test of an ended request. Test fakes build `AnsweredQuestion{Replies: ...}` in 6 places of `knowledge_test.go`: a new field's zero value is what they get.
- W5. The saver runs before the `done` row is written (`saveOnce` checks `mayWrite`), so its request has not ended then. A stopped request has a `stopped` row; `said` on an ended request still keeps the words in the answer file (`saidWrite`, `ended`).
- W6. A set row that replaces and a stale row both keep their source in the store: `event.Supersedes` with `Source`, `event.Target` with `Source`; a note's `Entry.Supersedes` with `Entry.Source`. `moved` writes a stale event with the new row's source. The text of an ended row is still in `document.Events`; `live` views an `asText` row as a note.
- W7. The end print today: `state.go::endNotes` over the request's rows (`writtenNotes`, `endedNote`), called by `view` (every end, a stop included, and a dead end) and `waitingNotes` (the list before the close). Its wordings "kept from your answer <n> -- say so in any request if this is not what you meant:" and "no longer kept (<why>), it was from your earlier answer -- ..." are pinned by `save_test.go` (3 tests) and `ask_test.go::TestStageWordsAndRowLineRedacted`, and named by the last text of `data/craft-pages.yaml`. A row of the saver on their answer must not print twice.
- W8. The gate reads list rows by `gates.go::knowledgeRowProblems` / `rowFormProblems` (five callers: plan, work, checks, save, onboard), with the project root and no store; it returns a problem to the stage while the stage can still act. The saver refuses after the last stage has gone, so a no it refuses has nobody left to store it, only the end print's "knowledge not written".
- W9. The last stage of a free request sees every question and reply by its slots; a story's by `%(said)s` (`flowSlots`, `f.questions()`). `ask.go::lastOnRoute` tells the last stage of a route.
- W10. `go test ./...` in `factory/tools`: 16 packages ok, 43 s.

## Order of events to walk (each: the store after every step, the end print, what the person sees)

1. No, lift, no again, in one request.
2. A reply added to an earlier question after a lift: a second no there; heard, and missed until the end.
3. A missed no found at the end beside a yes.
4. A sibling request's no beside an answer of this request that allowed the act; and a sibling that lifts a no this request stored.
5. A yes taken back in a story, at an earlier step.
6. A lift, then the request stopped; a yes for good, then stopped.
7. The same reply handed twice (W1): a no, a lift, a yes for good, a yes taken back; and a no whose lift came between the two hearings.
8. Two replies in one turn, a no and a yes on one act; one reply that lifts one no and says another.
9. "Yes, this once" to a question that named the no: the act is done, no row changes, and the next stage of the same request.
10. The command after the request ended; the command with an answer of another request that has not ended; an emergency stop; a busy store.
11. Two stages or two requests ending the same row at once.

## Rulings of the Lead, until the owner's word

- L1. A no under a taken name must never replace the row under it (W3): invariant B. How code or text holds that is yours to draft.
- L2. F's place: draft the gate's refusal of a list row under `denied` or `allowed`, since that stage can still run the command (W8), and the saver's for what the gate cannot see (the end of such a row, whose id only the store resolves). If the two together are more than a few lines, return it as a fork with a recommendation.
- L3. Wording to the person names an act in words, never only by `KN-<n>` (RULES, Text shown to a person). "A question that named that no" is told by its words; the text for the role may add the id.
- L4. Forks the answer already names (a stopped request's print; how the command knows the request has not ended): draft the recommended side, list both in section 10. A fork that gives up any of A to C: say so first in your final message.
- L5. Unchanged: F1 (a), F3 (a) as a named limit, F4, F5, G7 (ask).

## Edges with invariants

A request whose rows cannot be read at the command (unknown is not "open": refused, nothing changed); an answer source of a request that has no folder; a row of theirs that is neither `denied` nor `allowed` ended by the command (D speaks of every row that rests on their answer: say what changes for `stops`, `areas`, `secret_patterns`, text rows, and what `docs/knowledge.md` then says); an ended row whose text holds a secret or a forged line (the one door of outside text stays); a key row kept as text at an unknown place, ended by id and by `moved`; an older store with no such rows (no word added to a brief, no line to a print); night and comparison (no answers, no writes); the print when the store cannot be read (said, never silence); a request that stored and ended the same row (both named); 200 rows of one request in the print.

## Non-goals

No new store, verb or hook; no order or time of answers in any text or code; nothing of P3b, P3c, P3d; the onboarding question; `forge/FACTORY.md` (3e stays worded, made only with the build); no edit of the two older branches; no change of what N2 decides beyond H3.

## Readers

By `python -B forge/tools/dispatch.py context --all --owns ...` (31.12.2026), live readers outside those files: `answers.go`, `state.go`: 0. `save.go`: `save_test.go`, `forge/product-docs.json`. `gates.go`: `brief.go`, `record.go` (comments). `docs/knowledge.md`: `README.md`, `docs/{craft-pages,free-request,story}.md`, `brief.go`, `brief_test.go`, `record.go`, `record_test.go`, `golden.json`, `forge/FACTORY.md`, `forge/product-docs.json`, two tests under `measure/`. `knowledge.go`, `keys.go`, `run.go`, `assignments.yaml`: section 6 of the spec, whose answers stand but for the new edits. Rows `knowledge_not_written` are read by `dashboard/factory.go`; `answer`, `line`, `ended`, `hers` of the saver's rows by `state.go` alone.

Память: not searched: cloud host
