# Problems of the retro entries since the sweep of 28.12.2026: what is fixed, what is dropped

The owner's order of 30.12.2026: look at every problem and bug of the retro entries not yet worked through and fix them. The sweep of 28.12.2026 (`forge/specs/20261228-retro-sweep-decisions.md`) read the entries up to that night. Since then three entries were written: sessions de7766db (the Lead, 25 to 28.12), fd592104 (the Architect, 28.12) and 3ddd721b (the Lead, 27 to 30.12). No entry stands only on a branch of origin (`git ls-tree` of every remote branch against `logs/retro/` of main, 30.12.2026). Their points that name a place were read against today's main by two scouts; digests with trails: `forge/specs/recon/20261230-retro-sweep-a.md` and `-b.md`. One claim of digest b is false and is not used: L-749ZSB is done, not open.

Where a rule goes: as on 28.12.2026, a lesson goes where it is met (the text a tool prints at the move, a refusal, a skill page, `forge/CLOUD.md`), not into the start files.

## To fix in this round

| # | class | what was measured | fix | node |
|---|---|---|---|---|
| F1 | the form of a registry record is found by refusals: 24 refusals of `words.py` in 3ddd721b, 2 in de7766db, 1 in fd592104 | a refusal names the fields at fault; the whole form stands only in `add --help` (`words.py::add_help`) | every refusal of `add` ends with one line: `the whole form: python -B forge/tools/words.py add --help` | N1 |
| F2 | `ci.py --local` red on another session's record: `red: L-707ZSB: named by W-927ZSB of this change` does not say whose record it is | `worklist.py::named_and_left`; the id's last letters are the tag of the session that wrote it | the door line of that check says so: `the letters that end an id are its session's tag: a record of another session is its own to settle` | N1 |
| F3 | two processes lived 3.6 and 15.9 hours; the start print showed `old processes: 2` and was not acted on | `session_start.py::old_text`: the row carries no word on what to do unless it is cut; the `hung?:` row of the budget hook does | a row with a count above zero ends with the rule's own words: `parent gone: read its command, then stop it by pid or name it to the owner; a live parent: leave it` | N1 |
| F4 | 19 times a dispatch, an accept or a commit came before the rule files were read again after a compaction | `budget.py::coordinator_line` says its reminder once, at the first shell or Agent call after the compaction, which is rarely the move it speaks of; then it is silent | the reminder also comes at every Agent or Task call, and at a shell call whose command names `dispatch.py`, `journal.py` or `git commit`, until `forge/COORDINATOR.md` is read. The first print stays. Never a refusal. Error direction: a reminder too many costs one line; a command the text test misses gets what it gets today | N1 |
| F5 | a blocker closed by the critic's own patch with no further critic, twice in two nights (L-733ZSB, L-750ZSB; D-177EIN) | `journal.py` prints what is owed at a critic's `blocker` return and is silent on a patch the critic wrote | that print gains: `a patch from the critic is a fix too: another critic reads it` | N1 |
| F6 | `cap_warning` of a designer 31 times at 29 launches | peak context of the 29 designers of 3ddd721b, from their transcripts: median 275K, nine in ten under 326K, the largest 328K; 23 of 29 over the warn of 250K, none near the stop of 400K. A warning that comes on normal work is noise | `forge/caps.json`: the designer's `tokens_warn` 330000, its `raised` holding the date, 250000, 330000 and this file's name; the stop stays | N1 |
| F7 | complexity over the limit and a missing executable bit are seen only on CI: "several red runs" | the builder's duties name `crap_ratchet.py --local --list` only when its owns are code of the project's map (`dispatch.py::duties`, `code_owns`); the file mode is judged by `forge_build.py::differs` and `factory_build.py::compare`, both CI rows with `"local": false`, and `new` prints nothing on it | measure first: the failed CI runs of 27 to 30.12.2026 by job (`gh run list`), how many fell on `crap` and how many on a file mode, and whether a builder owning `forge/hooks/*.py` or `measure/tools/*.py` gets the complexity clause. Two or more mode failures: `new` prints one fact line for a builder whose owns hold a new file the build tables mark executable (`git update-index --chmod=+x <path>`). A code path with no clause: the clause covers it. Fewer: dropped with the counts. **Measured, see below** | N1 |
| F8 | every pass of the story adds rows to `forge/project/refs.json` by hand for the examinee's test files: a commit without them turned `refs` red and held the push of main | 104 of the 134 allow rows are `card line` rows of `measure/runs/*/outcome-*/`; an allow row names one file (`refs.py::allow_key`) | an allow row's `file` may be a glob, read as `refs.py::matches` reads one; one row `measure/runs/*/outcome-*/**` with token `card line` takes the place of the 104; a glob row that meets no finding is stale as any row is | N2 |
| F9 | questions asked through the app's window leave no `ask_owner` line: 1 line for at least 4 questions in fd592104. Dropped on 28.12.2026 as "no code sees the window": that was wrong, a hook after the call sees it | `.claude/settings.json` has one PostToolUse hook, for Agent and Task | a PostToolUse hook for the question tools of the host (`AskUserQuestion`, `mcp__ccd_turn__wrap_up` with an `ask`) writes the `ask_owner` line itself, main session only, slug from the question's first words, the note saying it came from the hook. A repeat under other words is not seen: the known residual of the slug | N3 |
| F10 | the hand-over of a measuring run is checked by the judge, not by the operator: answers 8 of 18 in a README, one self-closed stop of two named, a story with 0 questions in the judge's folder (third and fourth pass), an empty folder and missing outputs (pass of 26.12) | no tool reads both `stages.jsonl` and `questions.md`; the three copies of `judge_questions.py` print `0 groups` and exit 0 | one closing check under `measure/tools`, run by the operator before the hand-over: stops of each story in `stages.jsonl` against the questions of `questions.md`, every question with its answer, the README's answers against them, the judge's folder holding as many questions as `questions.md`, no empty folder; a zero is red. A designer drafts it from the folders of the fifth and sixth pass and the live check | N4 |
| F11 | where a cloud session's model is written is not told: the Architect said "nowhere" and was wrong | `forge/CLOUD.md` has no word on it; the journal has `session_model` since L-724SKE, older sessions the retro line `requests by role and model` | one line in `forge/CLOUD.md` | Lead, text below |
| F12 | an edge named after the dispatch: the builder was left to finish and the critic rejected (t-11092JHC, t-11169JHC) | `.claude/skills/evidence/SKILL.md`, "A requirement changed mid-work", says how to write the delta and nothing of a worker already running | two sentences there | Lead, text below |
| F13 | sums of the owner's usage written into three tracked files of this public repository | her word W-931ZSB stands only in the registry; no rule file and no tool text carries it | one line in `forge/project/COORDINATOR.md`, Release | Lead, text below |

### F7, measured (the Lead, 30.12.2026)

`gh run list --status failure` over 27 to 30.12.2026: 40 failed runs, 37 of the workflow `ci`. Their failed rows, read in the logs of the failed jobs: `tests` red in 8 runs, `crap` in 16, `go-dead` 9, `go-cover` 10, `vulture` 3, `release-tree` 6 (each through a failed test).

- File mode: 0 runs red on the mode of a real file. The words `M mode` stand in one log only, inside a failed test over a made-up repository. Fewer than two: the fact line is dropped.
- The complexity clause: `code_owns` covers every `.py` under `forge/tools`, `forge/hooks`, `forge/board` and `measure/tools`, tests aside, so no path lacks it. Nothing to widen.
- `crap`: 7 of the 16 are exit 3, not judged because the tests failed. The other 9 are a clause that says too little. It asks for a complexity not above 20 without coverage; CI adds coverage. 4 of the 9 runs fell on a complexity of exactly 20 with a few lines uncovered (`words.py::merge3`, `session_start.py::dirty_text`, `chat_gateway.py::read_stream`, `budget.py::evaluate`, `journal.py::write`), 5 on a function that no in-process test runs or half runs (complexity 5 to 17, coverage 0 to 50%). So the clause says what CI adds. Decided by the Lead inside the row's class.

### The three texts

F11, `forge/CLOUD.md`, where it speaks of what a cloud session leaves:

> Which model a cloud session ran on: the `session_model` lines of its journal; for a session older than them, the line `requests by role and model` of its retro file.

F12, `.claude/skills/evidence/SKILL.md`, at the end of "A requirement changed mid-work":

> A worker already running on the old statement: decide at once, do not wait for its review. If the delta undoes what it is writing, stop it now and take its hand-back as done and not done. If the delta only adds, let it finish and send the delta as the next round.

F13, `forge/project/COORDINATOR.md`, Release:

> This repository is public: no sum of the owner's usage or spend (tokens, money, the readings of her plan's limit) goes into a tracked file, a commit message or a pull request; shares and counts of requests may (W-931ZSB).

## Nodes

| node | owns | who reads it |
|---|---|---|
| N1 | `forge/tools/words.py`, `forge/tools/worklist.py`, `forge/hooks/session_start.py`, `forge/hooks/budget.py`, `forge/tools/journal.py`, `forge/caps.json`, `forge/tools/dispatch.py`, their tests | one builder, one critic (hooks and a journal print are mechanism paths) |
| N2 | `forge/tools/refs.py`, `forge/project/refs.json`, their tests | one builder, the same critic topic as N1 or its own |
| N3 | a new hook under `forge/hooks/`, `.claude/settings.json`, a row of `forge/mechanisms.json`, tests | the Lead drafts the statement (under the designer threshold), a builder, a critic |
| N4 | a new tool under `measure/tools/`, its test, a row of `forge/project/mechanisms.json`, one line of `measure/mybooks/seeded/runbook.md` | a designer first, then a builder and a critic |

The Lead puts in the three texts and has the critic of N1 read them as rule texts. Each node lands by its own pull request. Lead-class work goes to a Lead session, by the owner's standing word of 25.12.2026.

## Settled already, found so while checking

- A rule stated as a list of forms (the mask, rejected twice): the dispatch requirements print the rule since 28.12.2026; the mask is restated and confirmed (D-177EIN).
- `foreign_write.py` and a folder named through a variable: fixed on 28.12.2026 (L-642XKW, done).
- The text limit of `worklist.py add`: `--help` names 500 and lists kinds, topics and sources; the refusal prints the length and the limit.
- A plain request sent onto the story's road: the story runs by its own command alone (L-710CWD, done).
- Card conditions that asked the wrong thing: the board reads the state from facts (L-749ZSB, done).
- The sums of the owner's usage in the history of a pushed branch: her word W-931ZSB, the history stays.
- `judge_questions.py` exists since the fourth pass; its silent zero goes into F10.

## Dropped, each with its reason

| class | why |
|---|---|
| 47 refusals of git after a `cd` not joined by `&&`, 13 of a commit with no paths | refused rightly; the right form stands in the refusal; the Lead's own habit |
| 15 refusals for a shell command that names `logs/budget/` | the hook cannot tell a read of its state from a write in a language it does not own; the refusal names the door (the Grep tool) and costs one call; that session's work was about this folder |
| 37 refusals of `dispatch.py`, 34 of `worklist.py`, 5 of `journal.py` | each names its cause and all of them at once; a worktree made after a refused `new`, twice, with no loss |
| a refusal, not a reminder, before the rules are read again | the reminder came at the wrong move (F4); a gate follows a leak that survives the reminder at the right one. The weekly calibration reads the next entries for it |
| a retro counter for old processes | both prints exist (start row, `hung?:` row) and the hand-over step names processes; F3 adds the missing words |
| the cut of one builder on five lines of the story; estimates of a node | decided on 28.12.2026 (estimates); one cut in 134 launches |
| the device name equal on two computers | a known limit of the spend page, told there; a rename ends it |
| a skill loaded for prices that stood in `measure/rates.yaml` | the host's rule, not the forge's |
| Firefox does not start on this computer | the machine's state; the runs name the browser they used |
| one-call turns of the coordinator at 84% and 65% | the one-call line of the budget hook is on trial since 29.12.2026 and is judged at the weekly calibration (L-729ZSB) |
| defects found by the other vendor's critic after our accept (5 on 28.12) | that review exists to find them; fixed the same day |

Not touched, each with an owner already: L-725SKE (the owner adds the permission for the reading tool), L-730SKE (the cloud trial starts in a turn she writes on the computer), the list of the operator's answers of the fourth pass, shown to her by the Lead who ran it.
