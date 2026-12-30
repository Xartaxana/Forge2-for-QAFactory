# Helper digest t-11695EIN, verbatim (calibration reading 4)

Saved by the Architect with one change: the absolute path of the session's scratch folder is written `<scratchpad>`.

t-11695EIN: calibration reading 4, window 2026-12-23T00:41:11Z to now. Every row has a count. No edits and no git state change. The one write outside scratch: K21's plain `archive.py` run, twice, into C:\QAFactory\memory-archive (the row asks for it). Scratch: <scratchpad>\t-11695EIN-1.

**K3: two red-then-green shas, both on probe branches**
- Command: `gh run list --limit 1500 --json attempt,conclusion,headSha,createdAt,name,event,headBranch,databaseId,updatedAt`, grouped by sha and workflow. The row's `--limit 100` only reaches 29.12 15:13, so I widened it. 1362 runs in the window.
- Runs with attempt above 1: 0.
- a27f4dd1b on w/ci-speed-probe-d (red 51741878448 and 51741894122, green 51741886365).
- 6896cb0af on w/ci-speed-probe-v (red 51744802536, seven green).
- All are workflow_dispatch and the failing job is `suite`. I did not get the failing test's name.
- Looked for a test fix or record: `git log --all -i -E --grep='flak|ci-speed-probe|under load|intermittent'` and the same grep in forge/worklist.yaml. None names these reds. measure/runs/20261225-ci-go-speed/README.md grep for red|fail|flak|probe shows no line about them either.

**K12: under the hour**
- `gh run list --workflow ci.yml --limit 20`: longest 5.1 min. `forge-ci.yml` returns 404.
- Longest `ci` run in the whole window: 28.5 min (51678947208, 24.12).

**K13: leftovers**
- Commands: `git worktree list`, `git branch [-r] --merged origin/main`, `journal.py open`.
- Merged, task accepted, not removed: origin/w/records-20261230c, origin/w/t-11669CWD, local w/t-11650CWD and w/thin-6.
- Detached worktrees in main: forge2-wt/live-package (109a73ec3, clean), thin-6-package (0ecf4729e, clean), traps-5 (600e5bcc3, one untracked measure/runs/20261229-traps-5/; the safety run L-667CWD is in work, so keep).
- Codex worktrees: w/t-9292, w/t-9294, w/t-9295 are not in main (tasks rejected; named in measure/runs/20261223-calibration-3/dead_worktrees.out). factory-agreements and planning-board-answers are detached, in main, dirty.
- Aside: local main 6053c0ff5 is not in origin/main (e465e906).

**K16: green**
- `carry.py check --source-root C:/QAFactory/forge-repo`: `carry: green`. No red and no `source not judged` line.
- The printed `exit 0` is the pipe's status, taken through PIPESTATUS.

**K20: 38 of 130 carry a `Память:` line, 92 do not**
- Command: the brief's `git log --diff-filter=A` list, then `^Память:` in each file at origin/main. The 38 hits are the positive control.
- By kind: specs 21 of 87, plans 8 of 16, briefs 9 of 27. Added 29.12 or later: 5 of 31.
- Nine of the 92 mention Память in another form, for example "Memory line: Память:" or "- Память: not searched". These are memory-measure-plan, memory-find-spec, codex-exam-adapter-brief, exam-runner-fixes-brief, free-fixes-brief, score-cells-spec, retro-destructive-brief, live-check-brief and talk-texts-share-spec.
- "We already discussed it": a regex over forge/owner-words.yaml found W-640LOQ (18.12, before the window) and W-717IMT (23.12, "я уже говорила что мы это при каждом прогоне видим", my date filter is by day only).

**K21: finding, check exit 1 both times**
- `archive.py`, then `archive.py --check --coverage`, run twice as the row says.
- First: bad 0, orphans 0, `unarchived: new 31, changed 9, rewritten 4`.
- Second: 15232 files, bad 0, orphans 0, `unarchived: new 18, changed 17, rewritten 14`.
- Sessions were being written during the runs. I did not establish whether that explains all 49, the 14 rewritten in particular.

**K22: three places with no verdict, skip line or record found**
- `other_vendor_adapter` is set; the rule's skill landed 27.12 00:05.
- Product docs large piece (nodes N1 to N5 and more, L-686DJU closed 27.12): only its two spec reviews exist (product-docs-tool, release-readme). I found no piece review.
- forge/specs/20261227-collect-phase4-spec.md (idea plan collect-skill): none.
- forge/specs/20261227-docs-line-dispatch-spec.md (idea plan product-docs): none.
- Not established whether they belong to an idea: 20261228-session-accounting-spec and token-page-spec.
- `other-vendor: skipped`: grep of specs, journals, worklist and changelog finds only the rule's own wording (the grep does hit).
- Factory releases 1.1.0 to 1.3.0 were published before the rule. Forge 1.0.0 and 1.1.0 have reviews.
- Owed records L-690ALQ and L-702DJU are done.
- Verdicts: 19 `*-other-vendor-review.md` in forge/specs/reviews/, 51 sessions by their headers. The three `story-road-other-vendor-fixes-*` files are our critic's reviews and are left out.
- Marks, parsed by script so approximate: real 261, taste 71, false 28, other 22 (known, dropped, cross-references).
- The free-request marks-1..5 files are not counted again; their total is in the combined review (22 real, 4 taste, 1 false).
- "Real findings our critic did not name": no total. Only some files state it, for example one says 17 of 19 distinct.
- Two false marks reread in spend-all-devices-code-other-vendor-review.md: mark 4 (odd ids are hashed, spend_counts.py `SESSION` and sha256) and mark 5 (`max(1, …)` in spend_share.py `left`). Both hold.

**K24(a): no miss under the row's own base**
- `changes --since f3683ee4` (the first-reading base on forge/project/calibration-history.md): `good 6 of 6`, no miss, no `not in the map`.
- `changes --since 2026-12-23` (the brief's form): `good 7 of 36`, 29 `miss:` lines, no `not in the map`. All 29 are ancestors of f3683ee4, so by the row they are named, are no finding and leave number 4.

**K24(c): finding, open places on closed cards**
- File: forge/specs/recon/20261227-docs-sweep-list.md (97 rows). No row lacks a verdict, and no `open:` lacks a card.
- L-579IMT is dropped and holds 212 places.
- L-359JGZ is dropped and holds 2.
- L-10 is done and holds 1.
- L-689TFE is done and holds 1.
- The pairs file has its list. I did not check whether words or decisions of the window need a new pairs file. K24 (b), (d), (e) were not asked.

**K25: no line for four story folders, all older than the row**
- Window folders: `git log --name-only -- measure/runs` gives 49 names.
- Lines present, quoted to the measure, not in full:
  - thin5-story-1: worse on rows 2 and 6 than the request; 6.7 times the price, 1.6 the time; 6 of 6.
  - thin5-story-2: worse on row 6; 10.2 and 3.0; 6 of 6.
  - thin6-story-1: worse on row 5; 9.5 and 3.2; 6 of 6.
  - thin6-story-2: worse on row 5; 8.3 and 2.3; 6 of 6.
- By the row, all four are findings against L-698CWD: a worse row, row 12 not named better, price above five.
- Story and request, no `K25:` line: 20261225-story-thin, -story-thin-2, 20261226-story-thin-3, 20261228-story-thin-4. The earliest commit with the K25 row that I found is 28.12 04:30.
- No request arm: story-walk-price, live-check. No story: traps-1.
- K18 lines:
  - story-thin, -2, -3, -5 and -6: all zeros.
  - traps-1: 5 plans, last count 2 (borderline `person_sees`).
  - live-check: 0 plans read.
  - story-thin-4: no line.
- K19 lines, entries with no row:
  - story-thin: 2 of 8.
  - thin-2: 2.
  - thin-3, -5, -6: 0.
  - traps-1: 1.
  - live-check: 0 records read.
  - story-thin-4: no line.

**K26: 2 clearly untrue of 10, plus 1 borderline**
- Ten oldest of 40 open cards by last history date: L-605IMT, L-607IMT (23.12), then L-362, 363, 364, 365, 366, 370, 381, 383 (JGZ, 23.12).
- L-605IMT "Release 2.0.0" (11:41): **untrue in a clause**. Its note says the emergency stop is decided here, but L-582NRG and L-589NRG are done and the stop is on main (free/ceiling.go). Cause: the note was never rewritten.
- L-366JGZ "analyse a missed defect" (11:52): **stale**. Its note says field `lower_layer` is filled and counted, but df0f884fd removed it from factory/ (`git grep` finds it only in forge/archive).
- L-607IMT "after 2.0.0" (11:52): **borderline**. It puts project safety after 2.0.0, yet safety run L-667CWD is in release-2.0.0 and ran 30.12. L-120 itself stays after-2.0.0.
- L-362JGZ bug route (11:52): holds, 2.0.0 and the story flow are still open.
- L-363JGZ check-before-code route and L-365JGZ research route (11:52): hold, no such route in factory/data.
- L-364JGZ rerun route (11:52): holds, no rerun route found.
- L-370JGZ person's bans (11:52): holds, I found no "lasting no" row in knowledge-keys.yaml or safety.md.
- L-381JGZ new project and second harness (11:52): holds, profiles are claude-code and codex only, and L-10 (29.12) says no story run on a second harness.
- L-383JGZ CI test runs (11:52): holds, no CI route.
- The row's threshold is more than two: 2 is under it, 3 with the borderline one is over.

**K27: 246 of 258 landings lack the line (95 %)**
- Commands: the row's two `git log origin/main --first-parent` calls. 12 carry `landed-by`.
- The tool's first commit is 29.12 16:40. It reached main with #406 at 29.12 17:58.
- Before 16:40, 237 landings lack it:
  - 143 merged w/* pull requests, 5 claude/*, 3 codex/*.
  - 5 other merge commits.
  - 19 direct commits of records alone.
  - 62 direct commits touching code or rules; 56 of them name no task id (the coordinator's own edits, by that test).
- Since #406 inclusive: 19 landings, 12 with the line, 7 without (all merged by Xartaxana through pull requests; none states a reason):
  - #406 is the tool's own arrival.
  - #409 e-652523c63, #422 fc382a0c1, #423 3b86647ec: records alone.
  - #425 e465e9067: records and measure.
  - #417 ee4bfb990: specs and measure of the safety run.
  - #407 4c22043e7: the forge 1.1.0 changelog, tools and tests.
- Without #406: 6 of 18 (33 %).
- #404 and #405 (29.12 16:41 and 17:37) also lack it; they fall before the tool was in main.
