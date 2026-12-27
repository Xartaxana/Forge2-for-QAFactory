# Parallel-writers protocol: the defects already recorded, and the spike (26.12.2026)

Record L-677NVY. Question (CLAUDE.md, One experiment before machinery): how many defects of the class "several
sessions write at once and something breaks" does the repository already record? The owner has said to build the
model; this measurement decides its SIZE and its first properties, not whether it is built.

## How it was counted

Two scouts read the carriers, each search with a positive control of the same shape; their final messages stand
verbatim, with every search and its hit count:

- journals, `logs/journal/*.jsonl` (48 files, 12,014 lines): `forge/specs/recon/20261226-writers-protocol-scout-journals.md` (task t-11116NVY);
- retros `logs/retro/*.md` (37 files), `forge/worklist.yaml` (732 records), `forge/owner-words.yaml`: `forge/specs/recon/20261226-writers-protocol-scout-stores.md` (task t-11117NVY).

The id collisions are the output of `python -B forge/tools/journal.py open`, kept in `journal-open.txt` beside this
file (7 `collision:` lines). The acceptor's own controls: the two task ids t-9298 `prepare` lines (2026-12-03T19:21:26Z
in journal 01a23d20, 2026-12-08T00:39:50Z in journal 339087cb); the 11 `defect_found` lines and the 19 lines naming a
seal, the driver or a take-over that the journal scout had not read one by one (none tells a loss that happened).

A case is an event that happened. A line that only states a rule, a plan or a tool's design is not counted, and
neither are the hits of another meaning (the Go race job, lost context, duplicated code): the scouts' Trails count
them.

## The count

25 case rows: 13 in the journals, 12 in the retros and the stores. By the scouts' classes: id collision 8, a store
merge 6, a lock 5, a clone against a checkout or worktree 5, a lost write 1, a record held by two sessions 0.

Sorted by what the model can describe, the rows fall in two groups.

### The protocol itself: 15 rows

| n | what happened | carrier | date | state |
|---|---|---|---|---|
| 7 | task ids t-9284 to t-9289 and t-9298 issued twice: by sessions 4a36c8e4 and 01a23d20, then by session 339087cb in a clone that did not hold their lines | `journal-open.txt`; journal 339087cb, the `reject` of t-9289 ("ids up to t-9297 are already used by other clones") | issued 03.12.2026, again 08.12.2026 | closed by the session tag of an id (W-390, in main since 09.12.2026, commit df687204); no collision of a tagged id is recorded |
| 1 | two records, L-642XKW and L-642CWD, shared one queue order number after two clones each added a record | work-list record L-642XKW, its history | 25.12.2026 | renumbered by hand; `worklist.py check` warns |
| 1 | a merge of a task branch with `-X ours` silently took the `repeats` field of L-395JGZ back | retro 339087cb | 08-09.12.2026 | caught by reading the merge diff; the stores' merge driver landed after it |
| 3 | pre-push refused a branch behind main: "history lost an entry of the base's" (a rightful refusal: nothing was lost, the branch was judged against a base it did not hold) | retros 810d6a4b, a97e646a, bbaf1360 | 24.12.2026 | the door is to merge main in (forge/CLOUD.md) |
| 1 | a dirty store file blocked the merge of main, then two conflicts were resolved by hand | retro 26fa1600 | 25.12.2026 | no record |
| 1 | a hook's journal line was lost: the hook passed a linked worktree as the journal root and `journal.py` refuses that root | journal 0e4776ae, `defect_found` of t-2135 | 01.12.2026 | fixed (t-2140) |
| 1 | a record held by the Architect's session was refused to another session, no take-over made (the protocol working) | retro fc15f60e | 25.12.2026 | rightful |

Beside the rows: 10 take-overs of a record whose holder was closed or dead (L-6, L-114, L-127, L-128, L-130, L-169JGZ,
L-219HOU, L-249JGZ, L-253JGZ, L-393JGZ), each rightful; no carrier shows one record held by two sessions. An earlier
measurement of the stores' merges on main's history (`forge/specs/20261225-store-nodes-measurements.md`): no lost
value in 695 store merges; the driver refuses 3 of 291 merges of `forge/owner-words.yaml`.

### Neighbours the model does not describe: 10 rows

| n | what happened | carrier |
|---|---|---|
| 2 | git's own locks: `index.lock` after a killed status; `maintenance.lock` in a copied `.git` | journals 1bb43bad (t-10922EVD), 342d3ce6 (t-11066XHI) |
| 1 | a "lock failure" in a CI run, no detail | journal 81c55668 (t-10799IMT) |
| 1 | the factory binary's own journal lock: a dead process id gives "record busy" | journal b7dfdfe3 (t-10267PGG) |
| 3 | the `foreign_write` hook took a scratch clone for the main checkout | L-78, L-642XKW, retro 55f0ecdc |
| 1 | an ours merge reverted main's edits in 27 code files (the zone of `landing.py`) | L-513LOQ, done |
| 1 | a commit (K1) never left the owner's computer | retro 0d704ee3 |
| 1 | the main checkout stood 17 commits behind with uncommitted drafts | journal 0e4776ae, `ask_owner` of 30.11.2026 |

## What it decides

- The largest class the protocol itself owns is the issue of an id across clones: 7 of 15 rows (the scouts' class
  "id collision" has 8: the eighth is the shared queue order number, which is no id and stays outside the model). It
  is the first property, and the spike's model already finds the recorded collision when ids carry no tag.
- The second is the merge of a store: 5 of 15 rows, none of them a value the driver lost (0 of 695 merges). The
  property is small: a merge keeps both sides' records and no entry of the base's history is gone.
- One holder of a record `in_work` and no lost write under the lock have no recorded defect (0 rows of 25; 10
  rightful take-overs, 1 rightful refusal). They enter the model because the race is out of reach of example tests,
  and they stay as small as a property can be: no model of time, of a crash in the middle of a write, or of the
  wait for a busy lock.
- So the model is small: a handful of sessions, two roots, a bound of two or three steps per session. The ten
  neighbour rows are named as left outside (git's locks, the hook, the factory binary, a checkout that lags).

## The spike: the id issue, run by TLC in a CI job

Question (`.claude/skills/evidence/SKILL.md`, Running a spike): does TLC run in a job on GitHub Actions with a pinned
jar, and how long does the job take? Input: `forge/models/writers/IdIssue.tla` (3 sessions, 2 roots, 2 issues per
session), three runs of `forge/models/writers/runs.json`, the jar of the tlaplus release v1.7.4 (TLC 2.19 of
08.08.2024, 2,274,532 bytes, SHA-256 `936a262061c914694dfd669a543be24573c45d5aa0ff20a8b96b23d01e050e88`, the same
hash on the cloud session's download and on the runner's). Commit c9c80afb, pull request 317.

| measure | value | carrier |
|---|---|---|
| the `tlc` job, start to end | 17 s (22:12:02Z to 22:12:19Z) | run 52016198546, job 160829894010: `gh api repos/Xartaxana/Forge2-for-QAFactory/actions/runs/52016198546/jobs` |
| the same job on the next head (8bfc5b80) | 13 s (22:26:07Z to 22:26:20Z) | run 52017823445, the same command |
| the job's command (`ci.py --only tlc`: download, hash, three runs) | 6.4 s | the job's log, line `ok   tlc  6.4 s` |
| run `tagged.cfg` (ids carry the session tag, the lock held) | exit 0, no error, 4.3 s on the runner; 5,795 distinct states of 19,425 generated (the count: the cloud session's run of the same files) | the job's log; `python -B forge/tools/tlc.py` |
| control `plain.cfg` (no tag) | exit 12, `NoCollision` violated in 5 states: two clones each issue number 1 | the job's log |
| control `nolock.cfg` (no lock) | exit 12, `OneNumberPerRoot` violated | the job's log |

Readout: TLC runs on the `ubuntu-latest` runner with the Java it already has, no setup step; the job costs 17 s
beside a pipeline whose longest jobs run minutes, so one job of its own with every run in it is affordable, and a
model 100 times the spike's state count still fits a minute. Evidence level 5 for "TLC runs in our CI"; level 3 for
the model's claims about the protocol (a model, tied to the code only by the tests of the build). Not checked: a
Windows runner (not needed: the model does not depend on the OS), a model with liveness.

## After the plan critic: three defects on the real tools, and the premises of their fixes

The critic of the plan (review `forge/specs/reviews/t-11119NVY-writers-protocol-plan.md`) drove the real tools in
throwaway repositories and found three defects of the class before any model was built. Its scripts stand in
`experiments/` (`exp.py` the helpers, `e1.py` to `e4.py`, `nl_*.py` the tools with the lock patched out), the
coordinator's rerun of all of them in `experiments/out.txt`; run one by
`python -B measure/runs/20261226-writers-protocol/experiments/<name>.py` (each builds its repositories in a new
temporary folder).

| defect | what the real tools do | carrier in `experiments/` |
|---|---|---|
| lines of two sessions in one second are read in file-name order, not write order | session `zz` rejects a task, session `aa` prepares it again in the same second: the journal reads the task closed, a third session then prepares another task on the same path (exit 0), and the dispatch of the first is refused as closed | `e1.py`, line `E1` of `out.txt` |
| two history entries equal by value merge into one | two sessions take one record in two clones in one second; after one releases, the merge exits 0 and the other's take entry is gone | `e3.py`, lines `E5`, `E8` |
| a merge with two merge bases gives a released record back to a holder | each clone took and released the record and merged the other's take commit; the final merge prints `state: changed on both sides` from git's inner call, exits 0, and the record is held by a session that had released it | `e4.py`; `e4fix.py`, the part `fixed False` |

Other findings of the same runs: with the lock patched out, 10 rounds each (`e2.py`): two calls of one session issue
one id in 9 of 10, two prepares take one path in 10 of 10, eight adds lose a record in 10 of 10, two takes both exit 0
in 2 of 10 (6 of 10 in the critic's run); with the lock, 0 of 10 everywhere. One session in two clones, or in one
checkout whose branch moves, issues one id twice (`e1.py`, lines `E2`, `E3b`).

Premises of the fixes, counted by `python -B measure/runs/20261226-writers-protocol/experiments/count.py`:

| measure | value |
|---|---|
| journal lines, files, distinct seconds | 12,036 lines, 48 files, 9,460 seconds |
| seconds that hold lines of two or more session files | 48 (0.5 % of the seconds) |
| (task, second) pairs met in two or more files | 0: the first defect has not happened yet |
| history entries of the work list; equal by value to an earlier entry of the same record | 3,254; 0: the second has not happened yet |
| take entries; keys of an entry today | 118; `date`, `from`, `to`, `note`, and `field` on 1,726 |
| the newest 400 merge commits by number of merge bases | 379 with one, 20 with two, 1 with three: 5 % of merges are criss-cross |

One experiment before the fix of the third defect (`e4fix.py`, the part `fixed True`): git 2.43 honours
`merge.<driver>.recursive`. With an inner driver that writes, for a state group the two bases changed differently, a
value equal to no side's, the final merge of the same scenario refuses (exit 1, `state: changed on both sides`), and
exits 0 once each side has freed the record; a criss-cross whose bases do not disagree (`E7`) merges as before.

## After the repeat critic: what its runs add

The repeat pass on the rewritten plan (review `forge/specs/reviews/t-11120NVY-writers-protocol-plan-r2.md`) drove
prototypes of the three fixes. Its scripts stand in `experiments/r2/`, the coordinator's rerun of all of them in
`experiments/r2/out.txt`; run one by `python -B measure/runs/20261226-writers-protocol/experiments/r2/<name>.py`
(`pure.py` after `model.py`, which builds the patched tools it reads).

| measure | value | carrier in `experiments/r2/` |
|---|---|---|
| 16 sessions each write one journal line at once: today; with a wait for any other session's line in the second; with a wait only for a line of the same task | 16 of 16 in 0.2 s; 12 of 16, 4 end `journal busy` after 11 s; 16 of 16 in 0.2 s | `stamp.py` |
| two clones write `set --note` with one text and no session in one second, then merge | exit 0, 1 of 2 entries kept | `nosess.py` |
| equal entries of two `owner-set` calls under one word; equal `repeats` rows (the merge function alone) | 1 of 2 kept each | `pure.py` |
| an owner's value both clones withdrew, in a criss-cross: today; with the first prototype; with the store's post-checks skipped in the inner call | comes back (exit 0); comes back; refused in both directions | `owner2.py` |
| the 21 merges with two or more bases among the newest 400, replayed by `git merge-tree` with today's driver and with the inner one | the same tree, 21 of 21 | `hist.py` |
| 40,000 random walks of the plan's work-list model over the real merge function, 3 writes and 3 merges per root | a merge with two bases about 3,000 times, a nested inner merge about 105 times; with the fix 0 violations when a session starts one hold a second; today's merge 9 (the shortest is the criss-cross of `e4.py`) | `model.py`, `model2.py` |
| the mark of a disagreeing base in a real store: `worklist.py check` | names a marked state; says nothing of a marked `title_ru` | `pure.py` |

## After the designers' drafts: the model's text read by TLC before any build

The model spec's two modules and thirteen configurations were written by a designer with no shell. Before the spec gate they
were pulled out of the draft unchanged and run by TLC 2.19 in the cloud session, two workers a run
(`experiments/r3/extract.py`, `run.sh`; output `experiments/r3/out.txt`).

| run | result | carrier |
|---|---|---|
| both modules | parse and run with no change of the text | `out.txt` |
| the ten controls | each ends with exit 12 and names the one invariant of its row; counterexamples of 3 to 8 states, 16 to 720 distinct states | `out.txt` |
| `worklist-main` (two roots, a session each) | green, 58,504 distinct states, 9 s; every action fired, a nested inner merge 58 times, a merge refused by the mark 20 times | `out.txt` |
| `worklist-lock` (two sessions in one root) | green, 13,322 distinct states, 1 s | `out.txt` |
| the Journal main run as drafted (two roots, 3 seconds, 4 lines) | not ended: 715,507 distinct states and 312,056 queued after 120 s with four workers | `out.txt` |
| the same at 2 seconds | green, 191,458 distinct states, 48 s | `out.txt` |
| `journal-main` as taken (two roots, 3 seconds, 3 lines) | green, 36,271 distinct states, 10 s | `out.txt` |
| `journal-life` as taken (one root, two sessions, 3 seconds, 4 lines) | green, 34,323 distinct states, 7 s | `out.txt` |

One more case of the class, met in this work: the merge of main into this branch on 26.12.2026 (commit b82d3015) left this
session's record L-677NVY and another session's L-677CWD with one queue number, 489472 (`python -B forge/tools/worklist.py
check`: `duplicate number in no milestone: L-677NVY, L-677CWD`, exit 0). It is the queue-number collision the plan leaves
outside the model; the record was given a number of its own by `worklist.py set L-677NVY --after L-677CWD`.

## After the spec critic: the fixes and the traces tried before any build

Review `forge/specs/reviews/t-11124NVY-writers-protocol-build-specs.md` wrote the three fixes into a scratch clone from the
fixes spec's own text (`experiments/r4/fix.py`) and drove the ties spec's ten traces with a small replayer
(`experiments/r4/rp.py`, `child.py`). Its numbers, as that review states them:

| run | result |
|---|---|
| `forge/tests/test_token_tools.py` on the fixed tools | 253 passed, 34 s; the new stamp rows 1, 2, 4 red on today's tool, the other five green |
| the three test files of the work-list card on the fixed tools | 478 passed, 2 failed: the fixture row of finding F1 and a test whose change the spec foresees |
| the ten traces on the fixed tools | ten of ten as expected, 0.3 to 1.7 s each; both same-second groups landed at the first try |
| the three defect traces on today's tools | red at the expected steps (3, 4 and 7) |
| the lock taken out, 8 runs | `ids-nolock` red at step 2 and `life-nolock` at step 1 every time; `adds-notes` at step 2 six times and at step 1 twice |
| `SYMMETRY` over the two sessions of `worklist-main` | reduces nothing: 58,504 distinct states with and without it; rerun here after the line was removed: 58,504 |
| model mutants on the main runs | seven of nine break a named invariant; the two green ones are named in the model spec |


## The build: the model, its runner and the three fixes, each read by a code critic

Three builders worked side by side in linked worktrees cut from 9721dfb3. The Lead ran every witness itself on the clean
task tree before the merge; the outputs are kept in `build/` (`mech-A.txt`, `mech-C1.txt`, `mech-C2.txt`) and in the
`witness` field of the three `accept` lines of the session's journal.

| what | result | carrier |
|---|---|---|
| the whole TLC command, 14 runs, on 4 cores here | exit 0, 14 `ok` lines, 25 s (Lead), 29 and 32 s (builder, critic) | `build/mech-A.txt`; review t-11137NVY |
| `journal-main` (two roots, MaxClock 3, MaxLines 3) | 36,271 distinct states, 5 to 6 s | `build/mech-A.txt` |
| `journal-life` (one root, two sessions, MaxLines 4) | 34,323 distinct states, 4 to 6 s | `build/mech-A.txt` |
| `worklist-main` (two clones, 2 writes, 3 merges, 7 steps, 1 add) | 58,504 distinct states, 5 s | `build/mech-A.txt` |
| `worklist-lock` (two sessions in one root) | 13,322 distinct states, 2 s | `build/mech-A.txt` |
| the ten control runs | each ends with exit 12 naming its one invariant; their state counts vary from run to run (`-workers auto`), the four main counts do not | `build/mech-A.txt`; the builder's report in the journal's return line |
| the modules and configurations against the spec's text | 18 of 18 files byte-equal | `build/mech-A.txt` |
| `forge/tests/test_token_tools.py` with the stamp | 261 passed, 33 s (253 before the eight new rows) | `build/mech-C1.txt` |
| the three test files of the work-list card | 488 passed, 31 s (480 before) | `build/mech-C2.txt` |

What the code critics found, and what was done in the same round:

| review | finding | done |
|---|---|---|
| t-11137NVY (the runner), blocker, cause: the spec | a search TLC stopped early ends with exit 0 and was printed `ok`: with `JAVA_TOOL_OPTIONS=-Dtlc2.TLC.stopAfter=1` `journal-main` gave 7,042 of 36,271 states (7,577 in the Lead's own run) | a main run is green only with TLC's closing line and `0 states left on queue`; the same command now prints `RED ... not searched to the end: 7775 states left on queue`, exit 1 |
| the same review | `LineKept` could leave a main configuration unseen; the tables drove an I/O function | the joint test asks every main run for all four invariants and its whole `fires` list; the table calls the pure `tlc.problems`, listed in forge/TESTING.md |
| t-11139NVY (re-review of that fix round) | the three fixes are in, 7 of 7 mutants killed; two text notes | both applied by the Lead |
| t-11138NVY (the three fixes) | the stamp and the entry's session fit; the inner merge fits with one named residual: an inner driver whose python is gone still lets a released hold return until the next start | a row of the fixes spec's table of awkward configurations |

Numbers of review t-11138NVY, as it states them (its scripts stand in its scratch folder, not in this repository):
real processes started at the beginning of a second, 2 and 8 sessions about one task: 0 shared seconds on the new tool
(1.0 s and 7.0 s), 1 shared second in each run on the old one; 14 sessions about one task: 12 written, 2 ended
`journal busy` after 10 s, the cost the spec names; two-base and three-base merges through real git: a hold taken and
released on both sides is refused with `merge bases disagree`, and passes after both sides agree; `forge/owner-words.yaml`
merges byte-equal with and without the inner driver; `record_problems` stands at complexity 20, the limit, with 100% coverage.

On GitHub Actions (run 52029988972, head cab9d893, the first with the whole model): the `tlc` job ended green in 50 s by
its start and end stamps (00:14:59Z to 00:15:49Z), the 14 runs took 42 s of it, the longest `journal-main` 10.5 s; the
four main runs gave the same state counts as here. Carrier: `build/actions-tlc-52029988972.txt` (the job's verdict lines)
and `gh api repos/Xartaxana/Forge2-for-QAFactory/actions/runs/52029988972/jobs`. The plan's ceiling for the job is 120 s.

## The ties: the replayer, ten traces, the joint file

The Lead's own run on the builder's clean tree at 0ee620fb, before the code review (`build/mech-B.txt`):

| what | result |
|---|---|
| `forge/tests/test_writers_model.py` | 26 passed in 5.5 s |
| the ten traces on the fixed tools | ten `ok`, 0.4 to 2.3 s each |
| `replay.py --joint` | exit 0 |
| `nowait`, `nosession`, `nomark` on the tools before the fixes (9721dfb3) | three `RED`, at steps 3, 4 and 7: the three defects the model's review found, now fixed |
| the same three on the fixed tools | three `ok` |
| `ids-nolock` and `adds-notes` with the lock taken out | two `RED`: step 2 (two equal ids) and step 1 (a traceback of the unlocked save) |
| nonblank lines | `replay.py` 801, the test file 105, `joint.json` 60 |

Review t-11141NVY (blocker, cause: the spec), as it states its numbers: 540 replays of the untouched code left nothing in
the temporary folder; `test_a_missing_protection_shows[hold-nolock]` failed in 4 of 60 replays idle and 4 of 60 under four
CPU burners, on correct code (the replay is red as it must be, the test asked for one of its two texts); a note whose text
stands inside another's could be lost with `kept` green; nine checks were held by no test. The test file's time: 5.6 s
idle, 8.0 to 8.4 s under four burners on 4 cores, 9.6 to 10.9 s under eight. Every finding has its fix in that review's
fix block.

The first fix round (commit f8809cc8) applied that block line for line (`build/mech-B2.txt`). Re-review t-11142NVY, as
it states its numbers: all seven findings fixed; `hold-nolock` and `life-nolock` with the lock off red in 100 of 100
replays each (60 idle, 40 under four CPU burners), `hold-nolock` 10 times in the traceback form; the test file green 24
of 24 runs idle and 24 of 24 under load; nine of the nine mutants the first review named are now killed; 9,430 odd
traces gave no traceback. It is a second blocker all the same: `kept` still named a write by its text, so two sessions
with one text hid a lost write (the Architect's own run on f8809cc8: a same-text trace printed `ok`, its control with
the text `alone` was red). The spec's section 12 now names a write by its session and its whole note.

The second fix round (commit 75b6599d, `build/mech-B3.txt`): the same-text trace is red, 43 tests passed three times
in 5.6 to 6.7 s, `replay.py` 830 nonblank lines. Second re-review t-11143NVY, as it states its numbers: the four
findings fixed, seven of seven mutants killed, a raising merge driver red; and a third blocker of the same edge: seven
traces in which two writes lean on one history entry, or a write is taken for an entry it did not make, printed `ok`
with one write lost (the Architect's own run on 75b6599d: a note hidden by a take of the same text printed `ok`). No
shipped trace has such a shape. Section 12 now says that one entry is one write; the check is then a matching.

The third fix round (commit 1a9fbfc4, `build/mech-B4.txt`): 47 tests passed three times in 6.6 to 7.0 s, `replay.py`
833 nonblank lines; a take, a release and a note of one session with one text are red where one is not merged and `ok`
where all are. Third re-review t-11144NVY, as it states its numbers: the seven traces of the last verdict red, ten
merged ones `ok`; the count of places compared with a real matching search on 1,299,480 cases, no difference; and a
fourth blocker: the place of an add named no session, so two sessions that add one text under one id hid a lost add
(the Architect's own run on 1a9fbfc4 with the tag out: `ok`; the control with two texts: red). Three lines close it.

The fourth fix round (commit ca685659, `build/mech-B5.txt`): two adds of one text with the tag out are red; the ten
shipped traces `ok`, `--joint` exit 0; 47 tests passed three times in 6.7 to 7.5 s; `replay.py` 835 nonblank lines, the
test file 143. Fourth re-review t-11145NVY: fit, 0 blocking, 0 fixes. As it states its numbers: 120 random plays of
all eight writing calls and real merges on the real tools, no place without a logged write of its session; 200,000
random merges through `merge_appended`, none doubled an entry; the session check of an add killed by `mutate_once.py`.
The node was accepted by its witness on the clean task tree at ca685659 and merged (c00fdd12). After the merge
(`build/mech-merge.txt`): `size_ratchet.py` exit 0 (tests 34230 lines, product 41699 lines, ratio 0.82), `refs.py check`
green, no `<SLOT` in `forge/mechanisms.json`, `test_writers_model.py` and `test_tlc.py` together 58 passed three times
in 7.5 to 7.8 s.

| the ties node, review by review | verdict | what it found |
|---|---|---|
| t-11141NVY, commit 0ee620fb | blocker | a test red about 1 run in 15 on correct code; `kept` green on a note whose text stands inside another's; idle steps green |
| t-11142NVY, commit f8809cc8 | blocker | `kept` named a write by its text, not by who wrote it |
| t-11143NVY, commit 75b6599d | blocker | two writes could lean on one history entry |
| t-11144NVY, commit 1a9fbfc4 | blocker | the place of an add named no session |
| t-11145NVY, commit ca685659 | fit | none; one residual left knowingly (decision F42) |

All four blockers had one cause, the ties spec, and one class: a write that `kept` asks for was counted as standing
when it did not. No shipped trace had any of the shapes, so the ten verdicts stood through all rounds.

The first Actions run of the merged ties node (run 52041413298, head c929d2b0) was red on two jobs that run on CI only,
both on `forge/tools/replay.py`: `vulture` named seven step methods reached by a built name, `crap` named `row_problems`
21.52, `check_joint` 30.00 and `main` 20.17 against the limit 20. Fixed in two builder tasks (decisions F44, F45):
t-11146NVY, commit 038c3e1b, a table of the seven methods in `Play.run` (`replay.py` 838 nonblank lines); t-11147NVY,
commit a09bd34c, four fault rows and two tests (49 tests, three runs in 6.6 to 7.2 s by the builder). Checked on a09bd34c
with the coverage of the two test files (`build/mech-ci.txt`): `row_problems` 17.00, `check_joint` 5.00, `main` 19.00,
no `new:` line for `replay.py` or `tlc.py`; `vulture_ratchet.py` exit 0 with no `new:` line. The other twelve jobs of
that run were green, `tlc` among them.
The run on the fixed head d623e2bb (Actions run 52042730410) is green on all fourteen jobs: `tlc` 54 s, `suite` 139 s,
`quick-a` 55 s (`build/actions-52042730410.txt`).
