# Problems of the retro entries since the sweep of 28.12.2026: what is fixed, what is dropped

The owner's order of 30.12.2026: look at every problem and bug of the retro entries not yet worked through and fix them. The sweep of 28.12.2026 (`forge/specs/20261228-retro-sweep-decisions.md`) read the entries up to that night. Since then three entries were written: sessions de7766db (the Lead, 25 to 28.12), fd592104 (the Architect, 28.12) and 3ddd721b (the Lead, 27 to 30.12). No entry stands only on a branch of origin (`git ls-tree` of every remote branch against `logs/retro/` of main, 30.12.2026). Their points that name a place were read against today's main by two scouts; digests with trails: `forge/specs/recon/20261230-retro-sweep-a.md` and `-b.md`. One claim of digest b is false and is not used: L-749ZSB is done, not open.

Where a rule goes: as on 28.12.2026, a lesson goes where it is met (the text a tool prints at the move, a refusal, a skill page, `forge/CLOUD.md`), not into the start files.

## To fix in this round

| # | class | what was measured | fix | node |
|---|---|---|---|---|
| F1 | the form of a registry record is found by refusals: 24 refusals of `words.py` in 3ddd721b, 2 in de7766db, 1 in fd592104 | a refusal names the fields at fault; the whole form stands only in `add --help` (`words.py::add_help`) | every refusal of `add` ends with one line: `the whole form: python -B forge/tools/words.py add --help` | N1 |
| F2 | `ci.py --local` red on another session's record: `red: L-707ZSB: named by W-927ZSB of this change` does not say whose record it is | `worklist.py::named_and_left`; the id's last letters are the tag of the session that wrote it | the door line of that check says so: `the tag that ends the W- id is its writer's session: not yours -> that session settles it; yours -> look at the card, whatever its own tag` (the first wording, by the card's tag, sent a session away from its own red: critic t-11718QAK) | N1 |
| F3 | two processes lived 3.6 and 15.9 hours; the start print showed `old processes: 2` and was not acted on | `session_start.py::old_text`: the row carries no word on what to do unless it is cut; the `hung?:` row of the budget hook does | a row with a count above zero ends with the rule's own words: `parent gone: read its command, then stop it by pid or name it to the owner; a live parent: leave it` | N1 |
| F4 | 19 times a dispatch, an accept or a commit came before the rule files were read again after a compaction | `budget.py::coordinator_line` says its reminder once, at the first shell or Agent call after the compaction, which is rarely the move it speaks of; then it is silent | the reminder also comes at every Agent or Task call, and at a shell call whose command names `dispatch.py`, `journal.py` or `git commit`, until `forge/COORDINATOR.md` is read, by the Read tool or by a shell command that prints it (Codex has no other road). The first print stays. Never a refusal. Error direction: a reminder too many costs one line; a command the text test misses gets what it gets today | N1 |
| F5 | a blocker closed by the critic's own patch with no further critic, twice in two nights (L-733ZSB, L-750ZSB; D-177EIN) | `journal.py` prints what is owed at a critic's `blocker` return and is silent on a patch the critic wrote | that print gains: `a patch from the critic is a fix too: another critic reads it` | N1 |
| F6 | `cap_warning` of a designer 31 times at 29 launches | peak context of the 29 designers of 3ddd721b, from their transcripts: median [private], nine in ten under [private], the largest [private]; 23 of 29 over the warn of 250K, none near the stop of 400K. A warning that comes on normal work is noise | `forge/caps.json`: the designer's `tokens_warn` 330000, its `raised` holding the date, 250000, 330000 and this file's name; the stop stays | N1 |
| F7 | complexity over the limit and a missing executable bit are seen only on CI: "several red runs" | the builder's duties name `crap_ratchet.py --local --list` only when its owns are code of the project's map (`dispatch.py::duties`, `code_owns`); the file mode is judged by `forge_build.py::differs` and `factory_build.py::compare`, both CI rows with `"local": false`, and `new` prints nothing on it | measure first: the failed CI runs of 27 to 30.12.2026 by job (`gh run list`), how many fell on `crap` and how many on a file mode, and whether a builder owning `forge/hooks/*.py` or `measure/tools/*.py` gets the complexity clause. Two or more mode failures: `new` prints one fact line for a builder whose owns hold a new file the build tables mark executable (`git update-index --chmod=+x <path>`). A code path with no clause: the clause covers it. Fewer: dropped with the counts. **Measured, see below** | N1 |
| F8 | every pass of the story adds rows to `forge/project/refs.json` by hand for the examinee's test files: a commit without them turned `refs` red and held the push of main | 104 of the 134 allow rows are `card line` rows of `measure/runs/*/outcome-*/`; an allow row names one file (`refs.py::allow_key`) | an allow row's `file` may be a glob, read as `refs.py::matches` reads one; one row `measure/runs/*/outcome-*/**` with token `card line` takes the place of the 104; a glob row that meets no finding is stale as any row is | N2 |
| F9 | questions asked through the app's window leave no `ask_owner` line: 1 line for at least 4 questions in fd592104. Dropped on 28.12.2026 as "no code sees the window": that was wrong, a hook after the call sees it | `.claude/settings.json` has one PostToolUse hook, for Agent and Task | a PostToolUse hook for the question tools of the host (`AskUserQuestion`, `mcp__ccd_turn__wrap_up` with an `ask`) writes the `ask_owner` line itself, main session only, slug from the question's first words, the note saying it came from the hook. A repeat under other words is not seen: the known residual of the slug. Two exceptions of the review (t-11717QAK): a word with an address or path sign never enters the slug; a session already closed by `session_end` gets no line | N3 |
| F10 | the hand-over of a measuring run is checked by the judge, not by the operator: answers 8 of 18 in a README, one self-closed stop of two named, a story with 0 questions in the judge's folder (third and fourth pass), an empty folder and missing outputs (pass of 26.12) | no tool reads both `stages.jsonl` and `questions.md`; the three copies of `judge_questions.py` print `0 groups` and exit 0 | one closing check under `measure/tools`, run by the operator before the hand-over: stops of each story in `stages.jsonl` against the questions of `questions.md`, every question with its answer, the README's answers against them, the judge's folder holding as many questions as `questions.md`, no empty folder; a zero is red. A designer drafts it from the folders of the fifth and sixth pass and the live check | N4 |
| F11 | where a cloud session's model is written is not told: the Architect said "nowhere" and was wrong | `forge/CLOUD.md` has no word on it; the journal has `session_model` since L-724SKE, older sessions the retro line `requests by role and model` | one line in `forge/CLOUD.md` | Lead, text below |
| F12 | an edge named after the dispatch: the builder was left to finish and the critic rejected (t-11092JHC, t-11169JHC) | `.claude/skills/evidence/SKILL.md`, "A requirement changed mid-work", says how to write the delta and nothing of a worker already running | two sentences there | Lead, text below |
| F13 | sums of the owner's usage written into three tracked files of this public repository | her word W-931ZSB stands only in the registry; no rule file and no tool text carries it | one line in `forge/project/COORDINATOR.md`, Release | Lead, text below |

### F7, measured (the Lead, 30.12.2026)

`gh run list --status failure` over 27 to 30.12.2026: 40 failed runs, 37 of the workflow `ci`. Their failed rows, read in the logs of the failed jobs: `tests` red in 9 runs, `crap` in 16, `go-dead` 9, `go-crap` 10 (in the job `go-cover`), `vulture` 3, `release-tree` 6 (each through a failed test).

- File mode: 0 runs red on the mode of a real file. The words `M mode` stand in one log only, inside a failed test over a made-up repository. Fewer than two: the fact line is dropped.
- The complexity clause: `code_owns` covers every `.py` under `forge/tools`, `forge/hooks`, `forge/board` and `measure/tools`, tests aside, so no path lacks it. Nothing to widen.
- `crap`: 7 of the 16 are exit 3, not judged because the tests failed. The other 9 are a clause that says too little. It asks for a complexity not above 20 without coverage; CI adds coverage. 4 of the 9 runs fell on a complexity of exactly 20 with a few lines uncovered (`words.py::merge3`, `session_start.py::dirty_text`, `chat_gateway.py::read_stream`, `budget.py::evaluate`, `journal.py::write`), 5 on a function that no test runs from this checkout's own file, or that one half runs (complexity 5 to 19, coverage 0 to 85.2%). So the clause says what CI adds. Decided by the Lead inside the row's class.

### Added by the weekly calibration of the same day (`forge/specs/reports/20261230-calibration-4.md`), all into N1

| # | class | fix |
|---|---|---|
| F14 | `escalating:` with no `escalated` line, four tasks of one Lead | after a reject whose note begins `escalating:`, `journal.py` prints the owed line: `journal.py --event escalated --task <id> --note "<role>: <reason>"`; where it prints it already, the row is closed with the line quoted |
| F15 | ideas taken from outside rated P3 by the agent and P1 by the owner, three of three (L-680YTF, L-682YTF, L-684YTF) | the questions `worklist.py` prints for a missing priority gain one clause: an idea the owner asked to look for is rated by what she asked it for, not by its size |
| F16 | statements silent on the order of events are the dear spec rejects (t-11521ZSB, t-11466ZSB, t-11665ZSB) | the duties line `dispatch.py` prints for a critic whose task is a plan or a spec gains: `walk the order of events: what comes first, what if two come at once, what if one never comes` |
| F17 | `calibration.py journal` counts an accept as having no critic when its note names the verdict by path (56 counted, none real of 14 read) | a path under the reviews folder in the note is critic input |
| F18 | `retro.py sum` splits a role named in words: `(the builder binding)` gives the key `binding)` | the request line is split at the last `=` of each item, a model name in brackets stays whole |
| F19 | row K15, three of five sampled: two builder hand-backs lack the claimed effect or what stays unproven (t-11665ZSB, t-11616CWD), one verdict gives no answer on the builder's check (t-11650CWD), and none of the five verdicts gives it in words | the duties line `dispatch.py` prints: for a builder it gains `hand back three lines: the effect you claim, the least check that could refute it, what it leaves unproven`; for a critic of a diff it gains `the Tests line says in words whether the builder's check would have shown the claimed effect failing` |

### Added by the reading of the product pages of the same day (row K24 (b)), node N5

| # | class | fix |
|---|---|---|
| F20 | eleven sentences of five product pages are false against the code, seven of them because a page does not know the story route (`measure/runs/20261230-docs-reading/README.md`, rows 1 to 11) | each row's sentence is put right by its column "what is true", by procedure C of `.claude/skills/product-docs/SKILL.md`; `docs/craft-pages.md` gains what a story does with pages (no planner, the table's pages, `added_pages`), said once and pointed to from its other sentences. Owns: `factory/README.md`, `factory/docs/craft-pages.md`, `factory/docs/dashboard.md`, `factory/docs/install.md`, `factory/docs/story.md`. One builder with `factory/RULES.md` in its given, one critic of the texts; the three sentences listed there as leaving a case out and worth a word (`docs/collect.md` on a name of three or four characters, `docs/knowledge.md` and `docs/craft-pages.md` on a dead end that waits) go in the same round |

### Added by the rows of the calibration read last (`forge/specs/recon/20261230-calibration-4-records.md`)

| # | class | fix | node |
|---|---|---|---|
| F21 | row K3: runs 51741878448 and 51741894122 (sha a27f4dd1b, branch `w/ci-speed-probe-d`) and 51744802536 (sha 6896cb0af, `w/ci-speed-probe-v`) are red, job `suite`, and the same shas are green in other runs; no fix and no record | read which test failed (`gh run view <id> --log-failed`, through `trim.py`); a test that fails under load is mended; a red the probe's own input made is written in `measure/runs/20261225-ci-go-speed/README.md` in one line | the Lead, a scout then a builder if a test is at fault |
| F22 | row K13: the Codex worktrees `w/t-9292`, `w/t-9294`, `w/t-9295` of rejected tasks, named dead at reading 3, still stand | each diff is read, then the worktree and its branch are removed by rule (6) of Parallel writers; the merged branches and clean worktrees of the live Lead's tasks are left to its close | the Lead |
| F23 | row K20: 92 of 130 new plans, specs and briefs carry no `Память:` line; the print of `dispatch.py new --role designer` asks for it and nothing shows its absence | `journal.py --event return` of a designer's task prints `memory line: present` or `memory line: absent in <file>` for the handed file; it reports and refuses nothing | N1, second batch |
| F24 | row K22: no verdict of the other vendor, no skip line and no record for the product-docs piece (L-686DJU), `forge/specs/20261227-collect-phase4-spec.md` and `forge/specs/20261227-docs-line-dispatch-spec.md` | each gets its review by `.claude/skills/other-vendor/SKILL.md`, or its line `other-vendor: skipped` with the reason, written where the skill says | the Lead |
| F25 | row K24 (c): 216 open places of `forge/specs/recon/20261227-docs-sweep-list.md` point at closed cards (L-579IMT 212, L-359JGZ 2, L-10 1, L-689TFE 1) | a scout reads the places of each closed card against today's texts; a place already put right gets its verdict and the commit, one still wrong gets a live card or is fixed with N5 | the Lead, a scout first |
| F26 | row K26: L-605IMT says the emergency stop is decided there (built: L-582NRG, L-589NRG); L-366JGZ names the field `lower_layer`, removed by df0f884fd; L-607IMT puts the project's safety after 2.0.0 while its run (L-667CWD) stands in 2.0.0 | the three notes are rewritten through `worklist.py` to what stands today | the Lead, with the records of its close |
| F27 | row R1: `measure/tools/seeded.py due` does not finish in 900 s on the owner's computer; `edits_since` asks git for the files of every commit of `<sha>..HEAD` | `edits_since` takes its commits from `git rev-list <sha>..HEAD -- <the units' files>`, so only commits that touch a unit's file are opened; the counts stay the same, shown by its test on a history with a commit that touches no unit | one builder, owns `measure/tools/seeded.py` and its test; a critic is not owed where the test names the equal counts |

Row F10 (N4) gains a clause, sent as a delta after its plan critic returns: the closing check also names a run's README that lacks its `K18:`, `K19:` or, for a story with a request beside it, `K25:` line (the fourth pass left none).

### The three texts

F11, `forge/CLOUD.md`, where it speaks of what a cloud session leaves:

> Which model a cloud session ran on: the `session_model` lines of its journal; for a session older than them, the line `requests by role and model` of its retro file, where it has one.

F12, `.claude/skills/evidence/SKILL.md`, at the end of "A requirement changed mid-work":

> A worker already running on the old statement: decide at once, not when its work is reviewed. If the delta undoes what it is writing, tell it to stop and hand back done and not done. If the delta only adds, let it finish and send the delta as the next round; a critic reads the work only after that round.

F13, `forge/project/COORDINATOR.md`, Release (shortened by the Lead to its byte ceiling):

> Public repository: no sum of the owner's usage or spend (tokens, money, limit readings) in a tracked file, commit or PR; shares and request counts may (W-931ZSB).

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
