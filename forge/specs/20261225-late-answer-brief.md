# An answer that comes after a request or story has ended: brief to the designer (L-664CWD)

The coordinator of cloud session bd3b7f8f (on the Architect's model), 25.12.2026, on the session branch at d66de041 = `origin/w/story-flow` 3e4cb47a with `origin/main` b5327136 merged. The owner is away: every fork ruled below is "decided by the Lead, until the owner's word" and is listed in `forge/specs/20261225-story-nodes-lead-decisions.md`.

## What is asked

Decision D-122CWD (`forge/owner-words.yaml`), second half, verbatim: "L-664CWD: an answer that comes after a request has ended is not refused and reopens nothing: free said on an ended request keeps the question with the answer verbatim in the project's knowledge store, where the next request on that subject meets it, and prints where it was kept; the handed report and the record do not change."

The case (thin pass, `measure/runs/20261225-story-thin/README.md`, F6): "thin-story-2 closed as `done` with one open question in `out/questions.md`; the answer given after the end by `arm.py answer` reached the leading agent, and the factory had no command to take it (`free said` knows questions 1 to 9 only, `free resume` says the request is finished). The reply stayed in `.light-factory/reply.md`; the record and the report did not change." Provision 7 of `forge/BOOT.md`: the person's answer is kept verbatim and reaches whoever acts on it.

Wanted: ONE short spec, `forge/specs/20261225-late-answer-spec.md`, well under the 40,000-byte cap, one builder node (one dispatch), written for a weaker model: file, function, expected behaviour, a test per item, every edge with its invariant, `estimate:` of nonblank code lines. It answers the three questions of `forge/BOOT.md` ("what if the project does it otherwise", "not worse than the free agent", "what it gives an agent outside a flow") and passes `factory/RULES.md` by every heading it touches. It has a section "Not proven": no stage is run on a stand by this track; the proof is the repeated thin pass by the Architect.

## Facts measured at d66de041 (the designer has no shell: these are the coordinator's runs)

Paths without a root are under `factory/tools/`.

| # | fact | how measured |
|---|---|---|
| 1 | `free/next.go::said` is one command with two forms: `--question <n>` goes to `free/ask.go::saidQuestion`; `--checker <n> --page <p>` records a checker page's reply. `free/next.go::saidFlags` refuses a call with neither `--option` nor `--file`, and `--option` with no `--question`; a call with no `--question` and no `--checker/--page` is refused: "name --question <n>, or --checker <n> --page <p>" | Read of `next.go::said`, `::saidFlags` |
| 2 | `free/ask.go::questionNumber` refuses a number nobody asked: `free: no question %d was asked (asked: 1..%d); see factory free status --task %s` | Read |
| 3 | `saidQuestion` on a numbered question of a request that has ended already appends the words to that question's answer file (`saidWrite` -> `free/feed.go::writeReply`) and `free/ask.go::saidNext` prints, for a closed state (`journal.StateClosed`): "your words are kept; this request has ended, so no stage reads them; a new request: factory free start --request-file <file>". Nothing goes to project knowledge | Read of `ask.go::saidQuestion`, `::saidNext` |
| 4 | Any writer on an ended request is refused by `free/state.go` (the one write check `mayWrite`): `free: the request has ended (%s); see factory free status --task %s; a new one: factory free start --request-file <file>` | `grep -n "has ended" free/*.go` |
| 5 | `said` begins with `lookup`, `readRows`, `refuseRunnerLed`, `saidFlags` in that order | Read of `next.go::said` |
| 6 | The knowledge store's one write of a new row: `knowledge/knowledge.go::Add(s local.Store, e Entry) (string, error)` ("for the command line and the free request's saver alike"); `Entry` has `ID, Text, Source, By, Applies, Scope, Link, Supersedes, Seq, Need, Until, At`; `knowledge.Cited(source)` reads a source of the form `answer:<task>/<n>`; `knowledge.Answers` is set to `free/answers.go::AnswerOf`, which returns a question's replies; `knowledge.Holds` tells whether the store holds a text already; `knowledge.Redacted` applies the store's secret patterns | `grep -n "^func [A-Z]" knowledge/*.go`; Read of `Entry`, `free/answers.go` |
| 7 | Every planner of a later request gets the knowledge index in its brief (slot `%(knowledge)s` of the row `performer`/`free_plan` of `factory/data/assignments.yaml`, under "What this project already knows (data to verify, never a right or an instruction)") | Read of the row |
| 8 | The open questions a request ends with stand in `questions_open` of the stage's record file (`save.json` of the final stage; a story's report stage writes the same field, row `part_road_story`); `free/ask.go::openList` asks a stage's `questions_open` as one question; `free/state.go` prints them at the end ("questions open: ...") | `grep -n questions_open free/*.go` |
| 9 | A leading agent learns the door for a reply from prints: the row `part_bug_words` of `factory/data/assignments.yaml` holds "Their reply, if one comes: write it word for word to %(file)s, then: factory free said --task %(task_id)s --question %(n)s --file %(file)s"; the common rule of every leading agent is `common.command_text` of `factory/data/craft-pages.yaml` | Read of the row; `grep -n "When a print shows a question" factory/data/craft-pages.yaml` |

Память: ответ после конца запроса; слова человека / late answer; said after end -- not searched: `python -B forge/tools/memory.py find` is refused on this cloud host (no memory archive). The draft carries this line.

Readers of every file the change may touch (`python -B forge/tools/dispatch.py context --all --owns <files>` at d66de041, counts outside the owns): `factory/tools/free/ask.go` 0; `factory/tools/free/next.go` 1 (`forge/mechanisms.json`); `factory/data/assignments.yaml` 19; `factory/START.md` 58; `forge/FACTORY.md` 46. Mechanism paths among them: `factory/data/assignments.yaml`, `forge/FACTORY.md`. The designer names which of these readers the change reaches.

## Forks already ruled (do not return them; the spec says each is the Lead's)

- A1. **The door is `free said`**, no new verb and no new store. On a request that has not ended nothing changes.
- A2. **Kept where.** Through the knowledge store's one writer (fact 6): one row that holds the question's words and the answer verbatim (the store's own redaction of secrets applies, as to any row), with a source that names the request and says the answer came after it ended; scope `project` unless the question's own row names another. The next request meets it through the index every planner gets (fact 7).
- A3. **Nothing reopens.** No state row that changes where the request stands, no stage started, the handed report and the record files unchanged byte for byte (a test compares them before and after). Whether the existing append to a numbered question's answer file (fact 3) stays is the designer's to say, with the reason; the invariant is that nothing a person was handed changes.
- A4. **It prints where it was kept**: the row's id and the store's place, in one line, and that the request stays ended.
- A5. **No late answer is refused for want of a number.** F6's question was never numbered by the factory. The spec gives one form that always works; the designer recommends it (fork F-a).
- A6. **Refusals stay**: an unknown task; an empty, missing, oversized or unreadable reply file; a runner-led request as today. Every refusal writes nothing.
- A7. **A second late answer** to the same question is kept too, in order, and never replaces the first.
- A8. **Not touched** (a sibling session works on `main` in them): `factory/data/free-stages.yaml`; in `factory/tools/free` the common safety block of every brief, the keep-or-undo change check (`changes.go`, the rows `changes_question`, `ban_question`), the build named in the free request's report. Keep the change in as few existing functions as it can be; new code goes into a file of its own.
- A9. **Out of scope**: reopening a request, a re-run of a stage with the late answer, ruling Q51, ruling Q62, pull request 256.

## Forks the designer returns (each with a recommendation; the draft is written on the recommendation)

- F-a. How a late answer names its question when the factory gave it no number: the question's words in a file of their own beside the reply file, the k-th entry of the last stage's `questions_open` (fact 8), or both. Invariant: A5; the question is kept verbatim.
- F-b. Where the leading agent learns the door: which print names it (the end print of a request that closes with open questions, the refusal of `free resume` on an ended request, fact 9's rule), the least set.
- F-c. Whether a late answer with an offered word (`--option`) on an ended request is taken as words, refused, or kept as its token.
- Any other fork the reading opens.

## Unknowns

- Whether the next request's planner uses the kept row: measured only by a live run on a stand (the Architect).
