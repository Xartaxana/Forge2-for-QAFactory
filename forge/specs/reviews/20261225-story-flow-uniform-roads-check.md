# The story-flow design against the list "one thing done in two ways" (t-11023CWD)

Critic, 25.12.2026. Question: does the design answer every row of `forge/specs/recon/20261225-story-free-two-ways.md` as frame item 0 (W-785CWD) asks?

the story-flow design against W-785CWD: fit_with_fixes -- 34 of 46 rows are answered; 12 are not, and each has a recommended ruling below. None blocks the build.

**Count: 46 rows** (stage table 12, mode words 2, own files 7, field names 9, questions 2, gate 7, verbs 5, lists 2). `bindRoutes` stands in rows 5 and 9 and `exit` in rows 1 and 4, each time with another question, so no row was merged.

- answered, the same way: **22**
- answered, a difference with its reason: **12**
- not answered: **12** (rows 7, 8, 10, 14, 17, 30, 36, 38, 40, 41, 43, 44)
- unclear: 0

"Not answered" includes rows where one half is settled and the other is not mentioned; the open half is named. File names: S1, S2, P, C, D are the part files, "later" their second files, "seams" the seams file. Agreement of step 1's code is noted and does not count as an answer.

## Findings: the row list

Stage table and its readers

| # | row | verdict | where in the design |
|---|---|---|---|
| 1 | two stage tables | reason | frame spine 2 and F2 (W-608LOQ); S1-1 renames the keys and removes `routes.yaml` for `runs_on` |
| 2 | `name` / `label` | same | S1-1, renames |
| 3 | `grouped`, `parallel_max` / `groups_max` | same | S1-1, renames |
| 4 | `exit`, list / one id | same | seams R2; S1-1, renames |
| 5 | two readers, `Routes` / `FreeStages` | reason | F2 ("each with its own reader"); S1-1, `owns` |
| 6 | two row types and two sets of checks | reason | frame spine 2 (each table has its own fields), F2; S1-1, Reader; see note A |
| 7 | when a table is checked | **not answered** | S1-1 edits `package.go`, and never says that the whole check stays or why |
| 8 | two readers of the craft index | **not answered** | S1-5 slot `pages` reads "the craft index"; `readPages` is not mentioned |
| 9 | where the route words come from | same | S1-1: words of `runs_on`, first row's list; `bindRoutes` goes |
| 10 | in-memory form, `contract` / `freeTable` | **not answered** (half) | the leader's form is one: S1-4 `leadStage`, `ledTable`. The record's: S1-1 "`loadContract` ... unchanged", no reason |
| 11 | "is this stage on the route" | same | S1-1 `Routes` builds each route by `runs_on`; S1-4 `ledTable` |
| 12 | "which stage is the last" | reason | S1-4: the last of `r.led` for both roads; `IsFinal` means another thing, the last stage that requires a section: seams Q8, Q16, S2 N1 |

Mode words

| # | row | verdict | where |
|---|---|---|---|
| 13 | the list of words held twice | same, **contradicted** | frame spine 2; S1-2 take-back table: `modeWord` is the one list, the record keeps any word. S2 section 6, `otherwise`, says "a mode outside the three: the record refuses it at the start"; see note B |
| 14 | carrier of the mode, places it is stored | **not answered** (half) | carrier the same: S1-2, only `free start` calls `Init`. The second copy, header `mode`, has no reason |

The request's own files

| # | row | verdict | where |
|---|---|---|---|
| 15 | the folder | same | frame spine 3; S1-2 `openFile`; S1 section 3 |
| 16 | the rule of an id | same | S1-2: `journal.ValidTicket`, `ResolveTicket` leaves |
| 17 | the lock key | **not answered** | no part names it; step 1 keeps `story-<id>` |
| 18 | reading the record | reason | F3, spine 3 (one file passes between stages, provision 3); S1 later section 4; the refusal, seams Q17 |
| 19 | writing the record | reason | the same; the leader's own rows are appended as on a free request (spine 3) |
| 20 | creating the request | same | S1-3: `start` runs as today, then `record.Init`; the package hash leaves the header (S1-2) |
| 21 | digest / baseline | reason | P section 2 (one file serves several results; the bytes are opened again later); the baseline check is the free one, S2 section 1 point 2 |

Field names

| # | row | verdict | where |
|---|---|---|---|
| 22 | where the request stands | same | S1-2: header `stages` and `pause.go` go, the leader's rows hold it |
| 23 | `since` / `at` | same | S1-2: `since` goes with `pause.go`; a record row has no time |
| 24 | the request's id | same | S1-2: header `request` and `ticket`, flag `--task` |
| 25 | the person's text | same | S1-3 (`Open` as today writes `request.md`); S1-5 `part_story`, `%(request)s` |
| 26 | question and answer | reason | S2 section 4 (later stages read them in the record, the files stay the first copy); N2 |
| 27 | a check | reason | S1 section 1, S1 later section 4 (provision 3); C section 5 |
| 28 | a learned fact | same | seams R7 |
| 29 | an outcome | reason | P section 2, rows "the outcome word" and "who writes"; gate problems keep the `gate` row, S2 N1 |
| 30 | correcting an earlier row | **not answered** | S1-2 table: "kept"; no part names it as a difference |

Questions and pauses

| # | row | verdict | where |
|---|---|---|---|
| 31 | stopping for the person | same | S1-2: `pause` goes; S2 section 4 |
| 32 | going on | same | S1-2: `resume` goes into `free resume` |

Gate path

| # | row | verdict | where |
|---|---|---|---|
| 33 | a second gate path | same | seams R3; `exit check` prints the same gate's problems, reason in R5 |
| 34 | choosing the rule row | same | S2 N1: `Family` by the stage's `exit` id; `RuleFor` goes |
| 35 | the form of a verdict | same | S2 N1: lines "in the free gates' form"; an unknown is a problem |
| 36 | exit codes | **not answered** | S2's verb and seams Q17 set 0, 1, 2 and give no reason for the difference |
| 37 | the text of a refusal | reason | S2 N1: one line form; `debt` and `door` stay in the row, since the brief's slot `exit` prints them (S1-5) |
| 38 | an empty outcome | **not answered** | used by S1-5 and S2 N1, N3; not named as a difference |
| 39 | X1, X7, `implied` | same | S2 N1, Data: all three go |

Verbs

| # | row | verdict | where |
|---|---|---|---|
| 40 | ways into a project | **not answered** | S1-2 and the S2 verb change the row of `commands`, not how it opens |
| 41 | argument parsing | **not answered** | no part; step 1's `record_cli.go` already reads one table through `local.Options`, `exit_cli.go` still has a `FlagSet` |
| 42 | naming the request | same | S1-2: `--task`, `SessionTicket` not asked |
| 43 | handing content in | **not answered** (half) | the carrier is the same, a file (S1-2). The reader is not named and differs: see ruling 43 |
| 44 | what a verb prints | **not answered** (half) | `exit check` prints lines (S2). `record load` prints JSON, no reason |

Lists

| # | row | verdict | where |
|---|---|---|---|
| 45 | lists of what is open | reason, **contradicted** | seams Q18 and S1-2: the `stories/` join stays "for old folders"; S1 later section 9: "no `record/1` shipped"; see note C |
| 46 | where the goal is read | same | seams Q18; S1-2: the request's words, `TicketDetails` goes |

## The rows not answered, by what settles them

**One sentence in S1 or the seams file: the difference stays, no code**

- **7**: stays. The owner's word W-691IMT item 3 keeps the story's route loading as it is until trial operation, and `factory/RULES.md` names it as the standing exception. S1-1 cites it. The free request does not take it over.
- **8**: stays. Both already read through `pagescheck.ReadIndex` and `PagePath`. `readPages` checks that a stage row's `craft` ids exist; `craftFiles` copies pages at `Open`, for a story too. Two purposes, one reader.
- **10**: stays. `tools/record` is called by `tools/free` and cannot use the leader's type; it looks a stage up by id for each row.
- **30**: stays. Record rows are linked, so a corrected row must make what rests on it stale (P2 point 7: no result outlives its proof). A free request's stage rewrites its own file. Knowledge rows are staled by the free saver on both roads (R7).
- **38**: stays. The next stage reads a section, and only a declared word tells "nothing found" from "forgotten" (RULES: every required list declares its empty outcome). At `report` the free gate rules apply.
- **44**: stays for `record load`. Its reader is an agent that reads rows, as it reads `plan.json` on a free request. Verbs for the person and the executor's check print text.

**The story takes the free request's way, small code**

- **14**: drop `mode` from the record's header, from the schema's header row and from `Init`. The `start` row holds it and `free/state.go::modeOf` reads it. No code but the header's own check reads `Story.Mode`. This edits what step 1 built.
- **17**: keep a lock of its own, since the record is a file of its own, but name it in the free form: `free-<id>-record`, the id as given.
- **36**: `exit check` uses `report`'s codes like every verb: 0 nothing missing, 1 problems or a refusal, 2 bad arguments. No party reads the code 2 of Q17; the printed text tells the two apart. This changes Q17 and the S2 verb.
- **40**: `exit` enters through `project(..., false)` like `record`, so `checkExit`'s own opening goes. `false` stays for both: only a verb that writes journal rows opens the host session.
- **41**: one table of flags and `local.Options`; `exit_cli.go` loses its `FlagSet` at step 2.
- **43**: `writeRecord` reads `--file` through `local.ReadText`, the one reader of a given file. Today it opens the file itself: a rows file with a byte order mark, which PowerShell 5.1 writes, does not begin with `{` for `DecodeJSON` and is refused as "record input needs an explicit rows list". `ReadText` strips the mark.

**The free request moves to the story's way**: none.

## Notes on answered rows (recommended, not blocking)

- **A, row 6.** S1-1 writes again five checks that `rows/free_stages.go::freeRowProblem` has: id, `label`, `runs_on` words, `exit` as one id, `groups_max`. The fields now have one name and type, so one helper for these cells can serve both readers.
- **B, row 13.** S2's sentence is wrong after S1-2. It becomes: "`free start` refuses it (`modeWord`); the record keeps the word". The comment over `free/mode.go::modeWords`, which points to the schema's list, goes too.
- **C, row 45.** Drop `storyFolders`, its use in `held`, and `install/swap.go::checkStories`: the story takes the free way. Main removed all three on 23.12.2026 (df0f884f), and the frame says a draft starts from what main ships. Kept, they make an install refuse on a `stories/` folder that main's package accepts. "No `record/1` shipped" is not exact either: the verb `record` stood in main's `commands` until that commit.
- **Outside the list.** S2 N1 says the story's `path` row has "the stages led as its steps (Q24)"; Q24 and D-1 say `pages` and `gap` and no `steps`. S2's words are to be corrected.

## Seam and class notes

class completeness: all eight headings walked; each "same" row was also looked at for a second half (storage, reader, wrapper), which gave rows 10, 14, 43 and 44.
one road: fit_with_fixes -- the 12 rulings above.
duplication: note A and ruling 43.
otherwise: a row whose halves differ is counted as not answered; no row was unclear.
probe: none -- a design check, no new behaviour.
tests: none -- no diff.

## Spot-checks

- `Story.Mode` readers: a grep for `.Mode` as a field over `tools/record`, `exit_check`, `free`, `dashboard`, `cmd` finds only `storage.go::checkHeader` and tests (control: the same call finds `fi.Mode()` in `dashboard/end.go`).
- The design's silence on rows 17, 40, 41, 43: case-insensitive grep over the twelve design files for `storyLock`/`lock`, `project(`/`openStore`/`host session`, `FlagSet`/`local.Options`, `ReadText`/`readDrafts`: no line on the subject (control: `loadContract` and `exit code` hit in the same run).
- Row 45: a grep for `stories` in main's Go code (`land-194`, tests left out) has 0 hits; the branch has them in `swap.go` and `tickets.go`.
- Row 43 was read in `record_cli.go`, `local/json.go`, `local/package_data.go`; not run.

## Trail

- Read whole: the list, the frame, the seams file, S1, S2, P, C, S1 later. In part: D (its end, section 9), S2 later (N5 to N10).
- Code, read only: `t-11012CWD` at 0ac3cd7b (`rows`, `record`, `exit_check`, `free`, `journal`, `local`, `cmd/factory`), `land-194` at 09a278e7. Owner's words W-608LOQ and W-691IMT read in `forge/owner-words.yaml`.
- Nothing was built or run.
