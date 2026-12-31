# Plan review: the stops of the story, a digest and the full list (t-11802CWD, L-761CWD)

Spec: `forge/specs/20261231-stop-digest-spec.md`, sha256 `3eb27ff8b8ad`. No code exists; nothing was run but reads.

stop-digest plan: blocker -- three texts would still order the whole list shown, and the digest order lets facts that decide consent drop out (F1-F3); harness answer missing (F4)
failure_class: spec

The direction is right: consent, repeats and the readers in code stay as they are. All blocking fixes are edits of the spec's text.

## Findings

**F1. Blocks. The order "show it whole" stands in three places the plan does not change.**
- `factory/START.md:31`, on the two stops: "show the whole text".
- `factory/data/craft-pages.yaml:15`, the chat command's page: "end your turn with it word for word". Its copy is `factory/tools/host_adapter/testdata/register-claude-code.golden`.
- `factory/data/assignments.yaml:468`, the LAST paragraph of `part_stop_again`: "show the person this word for word". The plan replaces only "show the person all of it".

Failure: the agent reads two opposite orders and pastes 30,000 characters as today, or picks at random. The readers' search went by row names, so it could not find these.
Fix: add all three to "The change": a stop is shown as its own `For the agent only:` paragraph says, every other question word for word. That wording also serves a stop written by an older package. In `part_stop*`, "after they were shown this print" and "Show it" become the digest. The clause in `part_stop_again` on a cut way on (`free status` names the brief) stays.

**F2. Blocks. Sources: facts folded into a count or left to the agent's choice** (spec, change 2, `story_sources`).
- "How many sources were read" hides the unread ones. In question 9, SRC-9 (the tracker) was "not reached", and SRC-7 and SRC-8 were read in part. The digest would say "11 sources".
- "Left out that bears on the story": what was left out is what the step judged not to bear, so the agent may drop it all. Today's text invites "name what you want back in". SRC-3 leaves out restore and sync, which "also write ratings".
- Requirements no source states, yet with no assumption row: REQ-80, 81, 82 ("derived norm") and REQ-42, 83, 84 ("not stated, asked"). They would vanish into group counts.

Fix: EVERY source not reached or read in part; EVERY thing left out, in a few words with its reason; EVERY requirement whose own words say that no source states it, that sources differ, or that an answer is awaited.

**F3. Blocks. Plan stop: ended rows and limits are not named** (change 2, `story_plan_check`).
- `stopShown` (`stop.go:230`) also prints rows the person agreed to at the first stop that were ended since; `docs/story.md:49` promises them. The digest order says only "new or changed". A requirement dropped by the second reader goes unseen, and `go_on` agrees to it.
- "Since the first stop" and "new assumption" are wrong when the first stop was lifted or unanswered: the list then holds all rows (`looks`, `stop.go:62`).
- A check that says it proves less is lost in the count: CHK-13, "claimed as effect only, there is no positive control on this stand".

Fix: speak of the list, not of "since": every requirement of the list by group; EVERY changed or ended row, with what it replaces; EVERY assumption in the list; EVERY limit a check states of itself.

**F4. Blocks. No harness answer; the link is assumed to open "by a click"** (spec, "What the person gets"). In a terminal, or where the agent works on another machine, it does not (W-1010CWD).
Fix: a `harness:` line, and in the text: give the path, as a link where the harness makes one; when the person cannot open it or asks, show the list in the chat, in their language. E6 becomes part of this.

**F5. Fix before merge. The step does not see what the person answered.** Words reach the step with a pointer to the `.json` (`askedAs`, `stop.go:29`), not with the digest. "Drop the third group" cannot be resolved.
Fix: each group carries the numbers of its rows (REQ-30..36), not only a count.

**F6. Fix before merge. A cut between the two writes is never healed.** On the next `next`, `openStop` finds the stop open, `heldBy` holds, `liftStop` returns nothing (`stop.go:94-99`), and the stop is printed with a dead link. The `.json` is one line of escaped text, no way out for a person.
Fix: derive the file from the question's `text`, and write it when missing both in `writeStop` and where `openStop` meets an open stop; "exists already" is no error (two `next` at once).

**F7. Fix before merge. The file's content and form.** "The lines and what is still open" needs a heading between them, which would be wording in code, and separate redaction can differ from the question's: `RedactText` pairs a value with the line before it. Rendered as Markdown, consecutive rows run together and `works/<id>` (CHK-14) loses `<id>`.
Fix: `questions/<n>.txt` = the redacted `text` without lines beginning `For the agent only:`. Same bytes, headings kept, less code. The digest order must then be ONE line.

**F8. Fix before merge. The common order does not fit all four rows.**
- `part_stop_again`: nobody is waited for, so "what is asked", `go_on` and "both ways to answer" are wrong there. When the person's words changed nothing, say so in a line; do not stay silent.
- `part_stop` (null) gets no parts. Give it a general order: each section in a line or two, everything unread, assumed, unchecked or ended by name.

**F9. Fix before merge. The price is lost.** The digest order omits what each answer costs and leads to (RULES, Text shown to a person). The print says that testing is "the dearest part of the story".
Fix: both ways to answer, each with its consequence.

**F10. Fix before merge. "About one screen" against "EVERY".** Say which wins: EVERY does; groups shrink first.

**F11. Fix before merge. Small places.** `liftStop`'s print (`stop.go:164`) names the `.json`: name the readable file. `docs/free-request.md:198` describes `questions/`: add the file. E7's judge needs a carrier for the digest: name the chat transcript of the run.

## A simpler change
- Texts alone, linking `record.yaml`: no. The record is one line of JSON and later steps change it; the list agreed to must stay frozen and readable.
- The digest written by the step: rightly refused.
- The simplest that works: the texts, plus one short function by F6 and F7. About 12 lines of Go instead of 25 (estimate, not verified).

## The six edges
1. EVERY folded into a count: **not safe**, F2, F3, F10.
2. Repeat, lifted stop, comparison, night: code paths unchanged, **safe**; the repeat's text is not, F1, F8.
3. Words with the list they answer: the list **yes**, as today; the digest **no**, F5.
4. A cut between the writes: **not safe**, F6.
5. `part_ask_led` for a stop only: **safe** if the clause is bound to the paragraph that orders a digest; a permission question also has a `For the agent only:` line and must stay word for word.
6. A new file beside the readers: **safe**. `questionsOf` and `readQuestion` open exact names; the collector lists only `collect/`; `trap_scan.py:192` merely copies one more file.

Order of events: no answer ever comes -> the stop waits, as today. A question beside the stop -> both in one message, the question word for word.

## Verdict lines
- One road (Q12): fit -- one paragraph per row, no language or project in code.
- project differs: fit -- given. free agent: fit -- given. harness: blocker -- missing, F4.
- otherwise: fit_with_fixes -- tried: a stage with no text of its own (F8); a check whose `mode` is an unfamiliar word (the field is open: add "any other performer under its own word"); a lifted first stop (F3); a person who cannot open files (F4).
- Variety (Q10): fit -- nothing blocks on an unknown value; no reader is starved.
- Duplication and consistency (Q6): fit_with_fixes -- the file must derive from `text`, F7; no second writer of such a file found (search for writes under `questions/`: only `writeQuestion` and `writeReply`).
- Siblings (Q4): fit_with_fixes -- `part_ask_list` and `changes_question` need no change: in this run the open list (question 15) held 558 characters and the changed files (question 16) 1,767, with the file list capped. The final report's print was not measured. The spec should say so.
- Tests: fit_with_fixes -- branch not cut, so 0 lines so far; the plan's about 25 test lines meet about 12 of code after F7. Keep one row: first stop and repeat, a secret, the file restored after a cut. Cut E5 first (exact names, it cannot fail), then E2 (same writer).

class completeness: surface = every text that orders how a stop is shown, and every row kind `stopShown` prints; walked START, the chat page, four rows, `part_ask_led`, docs; sections of both stops against the digest order.
probe: none -- a plan gate
replacement texts: none

## Spot-checks
- 93,003 characters: reproduced, the sum of `text` of all 16 questions; the four stops 30,912 / 14,776 / 28,832 / 8,875 also.
- F1: content search "show the whole text|word for word, leaving" over `factory/` hits START, craft-pages and the golden file.
- Plan stop of the run: 28 checks, 14 auto, 13 manual, 1 not checked; no ended row there, so F3's first point rests on the code, not on this run.
- F7's filter tried on the four texts: two lines leave each, the rest stands.

## Trail
Base: the checkout at e7adc29bc; `git diff HEAD origin/main -- factory` prints nothing.
Read whole: the spec, `stop.go`, `ask.go`, `docs/story.md`, `RULES.md`. In part: the named rows of `assignments.yaml`; `START.md:31`; `craft-pages.yaml:12-18`; `run.go:585-625`; `store.go:160-182, 410-530`; `collect.go:205-240`; `record-schema.yaml` (fields of checks, sources); `stop_test.go:1-60, 329-362`; `FACTORY.md` section 4; ROLES `## critic`; W-1007CWD, W-1010CWD, L-761CWD. Data: `questions/*.json` and the head of `record.yaml` of `ao3-story-1`.
