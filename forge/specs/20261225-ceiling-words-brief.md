# The person's own words at a ceiling stop: brief to the designer (L-643XKW)

The Lead, 25.12.2026, cloud session 428b2ba2, on main 18a8ecbe. The owner is away: every fork below is ruled "decided by the Lead, until the owner's word" and listed for her in `forge/specs/20261225-emergency-stop-followups-lead-decisions.md`.

## What is asked

After phase 1 of the emergency stop (card L-589NRG, specs `forge/specs/20261224-emergency-stop-spec-r4-n1.md` and `-n23.md`) a request stops at its ceiling and asks `go_on` or `stop`. The person answers "go on, but leave the mobile part out". Today the agent runs `go_on` and the second half reaches no step: `free resume --choice go_on --file <f>` is refused. An ordinary dead end already takes such words by `free resume --choice retry --file <f>`. Provision 7 of `forge/BOOT.md`: the person's answer is kept verbatim and reaches whoever acts on it.

Wanted: one short spec (well under the 40,000-byte cap; one builder must be able to build it in one dispatch) that says how the words travel with `go_on`, what the next steps' briefs show, what stays refused, and every edge with its invariant; one way for both stops wherever it can be one. Card L-643XKW; a builder and a code critic follow.

## Facts measured on main 18a8ecbe (the designer has no shell: these are the Lead's runs)

Paths without a root are under `factory/tools/`.

| # | fact | how measured |
|---|---|---|
| 1 | `free/free.go::resume` refuses `--file` with any choice but `retry`: `free: --file holds what they want done differently and goes with --choice retry at a dead end that offers it, not %q; without --file the choice is taken`; the check stands before `offeredAt` | Read of `free.go::resume` |
| 2 | `free/free.go::answerAt` already writes the words for ANY choice it is given a file for: `resumed["words"] = knowledge.Redacted(s, strings.TrimSpace(words))` after `readReply(file)`; `stop` returns before it | Read of `free.go::answerAt` |
| 3 | `free/next.go::readReply` = `readGivenFile(path, "reply", ...)` = `local.ReadText(path, maxRecord, ...)`, `maxRecord = journal.MaxRecord`; refusals are one line each (`local/package_data.go`) | Grep `func readGivenFile`, `maxRecord =` |
| 4 | `free/run.go::withWords(rs, st, text)` is the one reader of the stored words: the last `resumed` row with `choice` `retry`, `stage == st.ID` and non-empty `words`, rendered by the row `part_retry_words` of `factory/data/assignments.yaml` | Read of `run.go::withWords` |
| 5 | `withWords` is called from `run.go::withList` alone; `withList` from `run.go::brief` alone; `r.brief(st, k)` composes the text of a first hand-out (`next.go::stage`), a return (`next.go::sendBack`), a checker's page (`next.go::handPage`) and an answer turn (`ask.go::answerTurn`) | Grep `withList(\|withWords(\|\.brief(` over `free/*.go`, non-test: 2, 2 and 4 call sites |
| 6 | The one hand-out that does NOT go through `brief`: `next.go::handCut` reuses the old brief file whole and adds `part_cut` | Read of `next.go::handCut` |
| 7 | `free/ceiling.go::pastCeilings` takes the ceiling stops and the `go_on` rows out of the copy `next.go::lead` walks; `withList` reads the rows afresh (`readRows`), so it still sees the `go_on` rows | Read of both |
| 8 | `part_retry_words` text: `## What the person said when the step stopped\n\n%(words)s\n\nWhere they differ from the request, they decide. Later stages do not see them: put what they change into the plan.` It speaks to the planner: an ordinary dead end is the planner's stage alone | Read of `assignments.yaml` |
| 9 | `part_ceiling_end` ends: `Answer with one word: go_on or stop.` and an agent line that names `factory free resume --task %(task_id)s --choice <the word>` and `factory free ceiling ...`; it names no door for words. `part_dead_end` ends: `Answer retry or stop, or say in your own words what to do differently.` and its agent line names `--choice retry --file .light-factory/reply.md` | Read of `assignments.yaml` |
| 10 | The common rule every leading agent gets (`factory/data/craft-pages.yaml`, `common.command_text`): run the line's command "with the one offered word their reply names (the word or its label alone); if it names none or two and that line names no command for words of their own, show them the offered words once more and wait; never choose for them" | Grep `When a print shows a question` |
| 11 | Outside `free` nobody reads `words` or `choice` of a `resumed` row | Grep `"words"\|\["words"\]` over `factory/tools/**/*.go` less `free/`: hits in `collect` (its own verb), `local`, `dashboard/page.go` (a scale's field), `opened` (a test's key): none reads a stage record's `words`; `"choice"` in `dashboard`, `collect`, `journal`: none (r4 n23, Readers) |
| 12 | The one test of the words today: `free/next_test.go` near the call `say(t, s, "resume", "--task", rec.ID, "--choice", "retry", "--file", words)`; it holds the redaction (`leave the [redacted] part out`) and the heading in the brief | Grep `"--file", words` |
| 13 | `forge/FACTORY.md` section 5 holds the items «Потолок» and «Тупик» and the table row «Потолок запроса»; none says anything of the person's own words at a stop | Grep `Потолок` |
| 14 | The six places a ceiling can meet (r4 n23, N3 item 9): a first hand-out, a cut hand-out, the return after it, a checker's next page, an answer turn, the launch a `retry` gave | the spec |

Память: слова человека; потолок / person's words; ceiling -- not searched: `python -B forge/tools/memory.py find` refuses, the memory folder is absent on this cloud host. The draft carries this line.

Readers of every file the change may touch (`python -B forge/tools/dispatch.py context --all --owns <the nine files>`, counts outside the owns): `free/free.go` 1 (`knowledge/knowledge.go`, names a door of `ask`); `free/run.go` 3 (`free/gates.go`, `free/onboard_test.go`, one archive file); `free/next.go` 0; `free/ceiling.go` 0; `factory/data/assignments.yaml` 14; `rows/testdata/briefs/amend-rows.txt` 2 (`rows/brief_test.go`, archive); `factory/START.md` 58; `forge/FACTORY.md` 46; `forge/mechanisms.json` 54. Mechanism paths among them: `factory/data/assignments.yaml`, `forge/FACTORY.md`, `forge/mechanisms.json`. Changed names, files that hold them (Grep over `factory`, `.claude`, `.github`, `forge/tools`, `forge/hooks`, `forge/tests`, `measure/tools`): `withWords` 2 (`free/run.go`, `free/free.go`, a comment); `part_retry_words` 3 (`assignments.yaml`, `amend-rows.txt`, `free/run.go`); `part_ceiling_end` 3 (`assignments.yaml`, `amend-rows.txt`, `free/ceiling.go`); `answerAt` 1; `handCut` 3 (`free/next.go`, `run.go`, `next_test.go`). Re-read each before you rely on it.

## Forks already ruled (do not return them; say in the spec that each is the Lead's)

- K1. **The door.** The words travel the way a retry's do: `factory free resume --task <id> --choice go_on --file .light-factory/reply.md`; `answerAt` stays the one writer; they are the `words` of that `resumed` row, trimmed and redacted exactly as a retry's (fact 2). No new verb, no new file, no new row kind.
- K2. **Who sees them.** Every brief written after that `go_on`, to the end of the request: every later stage, checker, page, return, answer turn and cut hand-out. Reason: "leave the mobile part out" binds the doer, the checkers who would else return the missing part as a gap, and the report. The plan is already written at most ceilings, so "put it into the plan" cannot be the carrier.
- K3. **One way for both stops.** One reader (`withWords`, fact 4) picks both: a retry's words for its stage as today, and the words of every `go_on` in record order, oldest first; where two clash, the later decides, and the text says so. The retry text keeps its meaning for the planner; the ceiling words get their own text row, which never tells a checker to edit the plan.
- K4. **Words do not choose.** `go_on` lets the factory spend up to the same amount once more, and the choice is the person's (r4 n23: "never answer it yourself"). So the words go with `go_on` only when the reply names `go_on` (the word or its label); a reply that names `stop` ends the request and its words are not carried (there is no later step); a reply in their own words that names neither gets the two words shown once more. The question's texts must say this so that fact 10 leaves the agent no room to choose.
- K5. **What stays refused.** `--file` with `stop` or `without`; `go_on` wherever it is not offered (an ordinary dead end, a wait, a running request), with or without `--file`; an empty, missing, oversized or unreadable words file. Every refusal writes nothing and the stop stands. Name which refusal a person sees first when two apply, and why.
- K6. **A number is not words.** A reply that sets a ceiling still goes through `free ceiling`; the words file is never parsed.
- K7. **The cut hand-out** (fact 6) is the one place the single reader does not cover. The spec says how a brief handed again holds the words: the invariant is "every brief written after a `go_on` with words holds each of those words blocks exactly once", also when the cut brief was itself written after that `go_on`.
- K8. **Modes.** Comparison asks nothing, so it has no words. A night request keeps its question; the words come with the morning's `go_on`. No mode gets new behaviour.
- K9. **Old stops.** A request that stopped at a ceiling under the previous package keeps its stored question with the old words; `go_on --file` works for it all the same.

## What the spec must hold

Dispatch form of `forge/COORDINATOR.md`: `file::symbol` as on main 18a8ecbe; behaviour by numbered items; every text whole (rows of `assignments.yaml` with their names for `amend-rows.txt`, the refusal, `factory/START.md`, `forge/FACTORY.md` section 5 in Russian, `forge/mechanisms.json` if a row's words stop being true); a test table strongest first with input and expected value per row, written for a weaker model; the edges below, each with the invariant it protects and the row that tests it; readers of every touched file re-read; the shared-functions table (as landed, ours); an `otherwise` table (`factory/RULES.md`, Every choice has an otherwise); `project differs:` and `free agent:`; `estimate:` of new nonblank code lines; what was NOT probed; forks you cannot decide as questions with a recommendation; a trail of what you read whole, in part, by Grep.

Edges the Lead already sees (add yours; a silent edge is the dispatcher's defect):

1. The words file: empty; blank only; missing; a folder; exactly at `maxRecord` and one byte over; a byte-order mark and CRLF; a secret inside (redacted in the record and in every brief).
2. `--file` with `go_on` at a ceiling in live; in night; with `stop` at the ceiling; with `go_on` at an ordinary dead end, at a wait, while running; on a request of the 1.0.0 runner; under the stop flag (N1 refuses before `free` runs).
3. Each of the six places of fact 14: the brief handed after `go_on --file` holds the words; for the cut hand-out exactly once.
4. Two ceilings, words at each; words at the first and none at the second (the first still shown); the same words twice.
5. A retry with words and then a ceiling with words on the planner's stage: both shown, each under its own heading.
6. A checker's brief and the last stage's brief after the words: both hold them; nothing tells a checker to change the plan.
7. A portion's first brief is not compared with the ceiling (r4 n23 item 5): the words do not change the count.
8. `free status --task` at the ceiling and after `go_on --file`: what it shows of the words, if anything, and why.
9. Two answers at the same instant (`claim`): one `resumed` row, the other refused; no words written twice.
10. A request with no `go_on` words prints byte-equal briefs to today's (the present tests stay green unedited; name them).

Not yours: `factory/tools/dashboard/` (L-641XKW, another builder this night); the count, the stop and the four-fifths line of N3; any number of `free-stages.yaml`; a measuring run on a stand. A parallel session builds the story flow in `rows`, `record`, `journal`, `cmd/factory`: keep out of `rows/*.go`; `rows/testdata/briefs/amend-rows.txt` gains names only.
