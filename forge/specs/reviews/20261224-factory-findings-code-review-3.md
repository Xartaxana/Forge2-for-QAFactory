# Code review 3: the stores and the trends, both fix rounds (t-10970IMT)

Reviewed, both written by the Lead: `f5e2bf11..c22b521f` of `w/findings` (stores) and `57e379cc..8fc58c12` of `w/trends` (trends). Everything marked "run" ran in clones; the reviewed trees were only read. Paths are under `factory/tools/`.

## Verdict

- stores, code against the spec: blocker -- S1 (CI is red on this head); S2 to S5 are fixes of this round
- trends, code against the spec: fit_with_fixes -- T1 to T3, none blocks
- tests: fit_with_fixes -- one of three probes killed; two new behaviours have no row (S6, T2)
- one road: fit -- no language, project or runner name in either diff; `universality.py` on the stores prints only `default:` rows neither diff added
- factory node: fit -- the specs' three answers are not touched
- otherwise: fit_with_fixes -- S2, S3, T1; the cases tried are listed below
- VARIETY: fit_with_fixes -- nothing stops a stage; S2 loses a fact, T1 takes an unknown week for an empty one
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- T3 (one phrase in two places); no second reader or helper added
- CODE QUALITY: fit_with_fixes -- S1; no new function over 60 lines or 3 levels
- architecture: fit -- AR-27, AR-28 named in the commits
- class completeness: axes walked: letter case, blanks, repeat, order in one list and in time, size, look-alike, empty, unreadable; every reader of a row's scope walked, one left (S5)

failure_class: capability

## The second reviews' findings

| Stores | State | What was run |
|---|---|---|
| N1 | closed; leaves a copy (S4) | A key at an unknown stand, then the stand known, then the key again: it is a key. In one list, the stand's name before or after it: a key at once |
| N2 | closed | `Project`, ` project `, `Stand: local`, `AREA:web`: stored at the known place, by command line and by saver, with no "kept at project" line |
| N3 | closed | A secret that only the place in front makes is refused, nothing stored (the new row of `TestOneScopeRoad`) |
| N4 | closed for web addresses; S3 for the rest | `page:https://...` with the folder's name in path or query is taken; `page:file:///`, `page:file:/`, `./`, `C:\` into the records are refused |
| N5 | closed | The three texts read |
| N6 | closed | 65 bytes, `..`, a slash, a tab, a device name: each refusal says "task" |
| N7 | closed | One row of the table; the second folder is gone |
| N8 | closed; opened S2 | With `until`: a source gives a known fact ("... Until then: ..."), their answer stays "their answer"; a blank source, or a `need` beside a source, gives a need |

| Trends | State | What was run |
|---|---|---|
| N1 | closed | weeks.json held for two end builds: the second page shows the line. Then free: the page says it once more, the file is emptied, the next page is clean |
| N2 | closed; opened T1 | The week of 30 Nov after the loss of one session, then of both: `no data; kept from 2026-12-19`, no dashed frame |
| N3 | closed | The comment says "exact fractions"; the commit says to delete the file of the earlier head |
| N4 | closed | `life` takes a nil request; the nesting is 3 |

## New findings, stores

**S1, blocks. CI is red.** Run 51671277901 on `c22b521f`, job `go-cover`: `knowledge.go::Holds crap 30 > 20 (complexity 5, covered 0/3)`. The merge gate `all-green` fails with it. `Holds` is reached only from tests of `free`, and coverage is counted per package. Smallest fix: in `TestOneScopeRoad`, call `Holds` for a key at a known and at an unknown stand (about 4 lines). By the formula one covered statement of the three is enough.

**S2, fix before merge. A fact with a source and a long `until` passes the gate and is then lost.** `free/save.go:94`, `free/gates.go:873`. The gate measures `text` and `until` apart, each up to 2000 bytes; the saver now joins them. Run: a text of 1400 bytes, an `until` of 800, a `found:` source. The gate says nothing; the store refuses, "--text is over 2000 bytes", and the fact is gone. The head before stored it. In Cyrillic that is about 1000 letters in all. Fix, tried: for a fact row with no `need`, the gate measures the joined text (`len(factOf(row, "", 0).text)`); about 4 lines.
Same line: a row with an `until`, a source and no text is stored as " Until then: only until" when no gate saw it (a checker's block has none); the head before said "no text". Fix, tried: join only when the text is not blank.

**S3, fix before merge. Three spellings of a path into the records pass as a page.** `knowledge/knowledge.go:452`. Run, all accepted: `page:FILE:///c/p/.light-factory/x`, `page: file:///c/p/.light-factory/x` (a blank after the colon), `page:.light-factory/a#http://x`. The spec refuses a path into the records. Fix, tried: trim, lower the case, cut at `://`; it is an address only when what stands before is a scheme (no `/` and no `.`) other than `file`.

**S4, fix before merge. The text copy stays beside the key for good.** `knowledge/knowledge.go:635`. Run: after N1's steps the store holds `stand phone: commands.run: npm start` as a project row, and the key `commands.run` at `stand:phone`. When the command changes, the old line still stands and contradicts the key. A key no tool reads (`deploy.env`) gets a second text row, though `Holds`' comment says it "becomes the key a tool reads". It does not grow: from the next save on the row is refused as a copy, five saves run.
Fix, tried, one for both: in `add`, before a row is stored at its own known place, end the live row whose text is the same with that place in front, unless `answerRule` keeps it (a helper of about 12 lines). Then only the row at its place is left; `knowledge` and `TestNeedSaved` are green. If the Lead wants both rows, section 3b and the comment should say so.

**S5, fix before merge. One reader of a row's scope still wants the exact letters.** `Stale`, `knowledge/knowledge.go:749`. Run: `set commands.build --scope "Stand: local"` is stored; `stale commands.build --scope "Stand: local"`, and `--scope Project`, answer "no live value in this scope, available levels: ...". Nothing is lost, the levels are named. Fix: `Tidy(scope)` in the call of `staleTarget`; one word, tried.
The plan's own `scope` list is read by its exact form too (`free/gates.go:373`, read, not run). It is returned to the planner with the forms, and it is no row: fit as it is.

**S6, fix before merge. The order in one list has no row.** Probe 1 below survived: with every key back in turn 1, `TestNeedSaved` is green. No other test I found has a key at a stand before that stand's name. Add to `TestNeedSaved` a key at a second stand and, after it, `stand.name` with that stand; expect the key. About 3 lines.

## New findings, trends

**T1, fix before merge. A build that could not read the request journal keeps every week it sees no row for as a known empty one.** `dashboard/trends.go:478`. Run, in a world with one model request in the week of 7 Dec:
1. The journal cannot be read (a folder in its place) for one build, with no weeks.json yet. A missing journal and a damaged one do the same: 11 weeks are kept, none with a row.
2. The journal is back, and that week's session is deleted.
3. The page says `7 Dec: no data; kept from 2026-12-19`. Without that file it says the truth: `no data; incomplete: B: session not found`.

An unknown is taken for a known empty week. A week already kept with rows is safe, it has more requests. The head before kept no empty week, so this is new. Fix, tried, one term: `len(nowhere)+len(b.captured.Journal) == 0`. The page then says "incomplete", and all `TestTrends*` are green. Add the three steps to `TestTrendsLostSession`.
A model request with no usable time leaves the same doubt about an empty week; not run.

**T2, fix before merge. "An unmeasured line of no week" has no row.** Probe 3 survived: with the condition dropped the tests are green. The behaviour is right. Run: a lost session whose request starts after the build's day; only the week with a row is kept, against 11 without that line. Smallest: that world as a row, sharing the build of T1's.

**T3, fix before merge. Two small texts.**
- `cmd.go:62` and `cmd.go:96` hold the same words, "weeks.json was not written"; a change of one alone brings the old N1 back. Make it one constant.
- `cmd.go`, comment of `page`: "beside it weeks.json once a week of Cost is finished". Now it is written at the first build, with the empty weeks.

## otherwise: cases tried

- scope: `stand:`, `project:x`, `stand:a:b`, `request: x`, `STAND:Local` where `local` is known: kept at project, the place in front, the caller told. `Request`, `REQUEST `: refused with the reason.
- a key no tool reads, saved again: at project one row; at a place with no form one row; at an unknown, then known stand two rows, then no more (S4).
- a key a tool reads, saved again with the same value: a new event each time, one live row; the same at the head before.
- `until` of blanks: ignored. `until` with a blank source: a need.
- their answer to `commands.run` at `Stand: local`, then ` STAND:local` from a `found:` source by command line: refused, their value stays (run in the copy with S4's trial fix, which does not touch this road). The saver's `ending` gets the same spelling: read, not run.
- a failed end build after an unkept one: the file holds the failure alone; the next good build empties it. A build-error.txt over its size: emptied.

## Seam and class notes

- `Tidy` runs once in `add` and once in `factOf`; the lookup for a copy, the slot and the print all see the same spelling.
- A key at a stand now waits for turn 2, with the facts; `areas` and `stand.name` at project stay in turn 1. I found no row that needs another order.
- For the first finished week of a page the trends read as before; the empty weeks add no currency and no figure ("no data yet" still stands with nothing measured).

## Trail

- Read: both fix diffs whole; `knowledge.go`, `cli.go`, `keys.go`, `save.go`, `gates.go` around them; `cmd.go`, `trends.go`, `trends_test.go`; spec 3b; both second reviews. Not read in full: `factory/RULES.md`.
- Control, clean clones at the two heads: `go test ./tools/knowledge ./tools/collect ./tools/local` ok (2.7, 1.5, 0.7 s); `./tools/free -run "TestNeedSaved|Save"` ok 11.3 s; `./tools/dashboard -run Trends` ok 3.3 s; `go vet` of the changed packages clean.
- Probes, `mutate_once.py --root <clone>`, `git status` empty before and after:
  - 1, `save.go::turn`, the scope condition dropped, `TestNeedSaved`: `outcome: survived` (S6)
  - 2, `knowledge.go::Holds`, the key's branch never taken, `TestNeedSaved`: `outcome: killed` (save_test.go:806)
  - 3, `trends.go::costWeeks`, the condition of an empty week dropped, `TestTrendsKeptWeeks`: `outcome: survived` (T2)
- Trial fixes: S2, S3, S5 in the clone after the probes: `knowledge` ok, `./tools/free -run "TestNeedSaved|Save|Knowledge|Row"` ok 33 s. S4 and T1 each in a copy of its own.
- My tests: `scratchpad/t-10970IMT-1/zz/`.
- CI: stores, run 51671277901 on `c22b521f`: failure (`go-cover`, and `all-green` by it; every other job success). Trends, `8fc58c12`: success.
- Not done: the whole `free` and `dashboard` packages; the trial fixes on CI.
