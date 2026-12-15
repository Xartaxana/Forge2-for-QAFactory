# Calibration 2: the two scout digests, verbatim (t-10319WAS, t-10320WAS), 2026-12-15

## t-10319WAS

Scout report, task t-10319WAS. All five retros were read to the end, and each has counts, REASONS, Q1–Q5 and a `missing:` line. The B9 list was read at calibration.md lines 83–90.

Trail
- Read whole: `339087cb` (70 lines), `5c534ac3` (32), `8bd14f5e` (32), `a7f77d62` (43), `b7dfdfe3` (34). Each has all sections; none lacks reasons or answers. `339087cb` has a Russian sub-block "Отрезок 09.12 вечер" inside REASONS.
- `/home/user/Forge2-for-QAFactory/forge/calibration.md`: Grep `B9 classes`, -A 40, returned lines 83–90.
- Files: the five retros under `/home/user/Forge2-for-QAFactory/logs/retro/`.

1. Obstacles, by file
- `339087cb`: refusals before compaction with causes lost (C1, retro gap); `?=1` critic description lacked id (C12); 8 critic accepts batched before compaction (C11); 6 spec rounds, seams moved mid-round (C7); worklist refusals: unknown topic, source form, L-14 shown as duplicate (noise), done without --commit (C4, C5); journal note 444 vs 300 (C6); red CI from a heading starting with a card id (C9); red lint never run with --base (C10); `-X ours` merge silently rolled back `repeats` in L-395JGZ (single, adjacent to B9 #4); COORDINATOR reread after compaction (C2); cloud CI with hooksPath unset, start prints "hooks 5 of 5" (single); Lead edited draft body, decision F9 missing (single); t-9574 DoD missed a test file (C10).
- `5c534ac3`: old factory repo not reachable, scout takes no `--owns` (C8); no `worklist.py show` (single); two scouts over the 2,000-char cap for a full enumeration (single); accept note over 300 (C6); done without --commit (C5); foreign_write on a logs/journal path (C1); most of COORDINATOR unneeded (C2).
- `8bd14f5e`: Architect cap warning at about 300K (C3); rules b and c refused the Lead's branch, rightly, with no road left (C1, C8); words.py refused a linked worktree (C8); worklist text cap 500 (single); `hung check: ?` line on every call, noise (single); L-154 collision of two live sessions (B9 #4); one-off CI red for one push (single).
- `a7f77d62`: spec headings "### B6" collide with card keys, refs.py red (C9); worklist 11 refusals, one error per call (C4, C5); words.py add wants a path not JSON (C4); journal "already closed" wrongly refused a correction (C6); N1 accepted before its critic (C11); 3 retried tasks, siblings S1–S5 missed (C7); Lead rewrote spec after two rejects (C7); COORDINATOR reread whole (C2); `?=8` with no cause (C12); Q5 carried four answered items as open (single, own error).
- `b7dfdfe3`: CI judges against base and reads commit lines, learned from red CI (C10); open task holds owns, refusal right (single); 8 form-error calls, one error per run (C4); `given missing: origin/main` on a slashed branch name, noise (C4); size_ratchet without --base exits 0 (C10); Auto-mode filter refused the accept write (single); 2 spec rejects of the dispatcher's cut (C7); cap_warning before compaction (C3); checkout --detach refused, rightly (C1); COORDINATOR read twice (C2).

2. Classes (biggest first; count = files naming it)
1. foreign_write and commit/checkout refusals -- 5 -- all five -- refused rightly each time; cost is the detour (8bd14f5e: no legal road for a cloud Architect to another branch's stores).
2. COORDINATOR.md read whole after each compaction -- 4 -- 339087cb, 5c534ac3, a7f77d62, b7dfdfe3 -- 53–60 KB; 8bd14f5e says its full read was needed (counter).
3. Main-session context cap before compaction -- 4 -- 339087cb (main=2), 8bd14f5e, a7f77d62, b7dfdfe3 -- 8bd14f5e: about 300K in one session.
4. Form refusals report one error per call -- 3 -- 339087cb, a7f77d62, b7dfdfe3 -- b7dfdfe3: 8 extra calls.
5. `done` refused without --commit -- 3 -- 339087cb, 5c534ac3, a7f77d62 -- forces a second commit.
6. journal.py refusals (note over 300; "already closed" on a correction) -- 3 -- 339087cb, 5c534ac3, a7f77d62.
7. Spec/draft rework rounds (seams or decisions missing, rejects, Lead rewrites) -- 3 -- 339087cb, a7f77d62, b7dfdfe3.
8. Cross-repo and cloud reach undocumented -- 3 -- 5c534ac3, 8bd14f5e, a7f77d62 -- BOOT names no copy; add_repo found by trial.
9. Id-shaped text read as a card id reds CI -- 2 -- 339087cb, a7f77d62 -- neighbour of B9 #3, different cause.
10. Local gate or DoD without base comparison -- 2 -- 339087cb, b7dfdfe3.
11. Accept recorded late, batched or ahead of the critic -- 2 -- 339087cb, a7f77d62.
12. Dispatch counter `?` (no role/id line) -- 2 -- 339087cb, a7f77d62.

3. Against B9 classes (calibration.md)
- #1 skill names a thing differently from the spec: not seen.
- #2 store refusal missing from counts: not seen; store refusals appear in the counts of all five.
- #3 superseded id reds words.py: not seen.
- #4 sealed stores carry a neighbour's records: seen again (`8bd14f5e`, L-154); adjacent in `339087cb` (merge rolled back a field).
- #5 `line NOT written` for web-fetch: not seen.
- #6 ended session wrote no retro: partly; each file's `missing:` line names 4–6 session ids, the same ids recur, and I did not check whether they are ended sessions.
- #7 one-call share: not seen; no such count in these files.
- All 12 classes above: new, none matches an existing B9 class.

4. Open owner questions (Q5)
- `339087cb`: (1) agreement on the single architecture after reconciliation; (2) A37: meaning of G1.1 and gate budget 45→46 (L-141); (3) evaluating the topic "questions to a human" (L-14); (4) merge into main; (5) Architect binding in `.claude/agents/architect.md` (L-79); (6) L-57; also PR 76–84 merge order and her measurement of main's protection.
- `5c534ac3`: none; for information, branch ccr-8f9272d0-04m4j6 is pushed and not merged.
- `8bd14f5e`: whether Windows Defender and macOS Gatekeeper let an unsigned Go binary run (not measured).
- `a7f77d62`: (1) NFR v2 questions 2 and 3 (reference results; permission for load and active scanning), deferred; (2) where bug investigation lives (W-508PKP); (3) Lead's F1–F7 on the test-design spec await her word. The file admits four of its own Q5 items were already answered (W-500PKP, W-501PKP, L-398JGZ, L-193JGZ); I excluded them and did not check their status lines.
- `b7dfdfe3`: (1) merge of PR 103 after the fix round; (2) whether build-artifact upload counts as publication for the public repo (g5 F2); (3) how the permissions rule and this session's record reach main (branch ccr-31bbe3ed-ng613n); no PR was asked.

Not done
- `339087cb` counts block and REASONS disagree (foreign_write 36 vs 5; worklist 61 vs 9; words 31 vs 3); the file says the rest were lost at compaction. I used counts as the carrier and reasons as the only named causes.
- The dispatch asked for under 900 words; CLAUDE.md caps a final message at 2,000 characters. I followed the dispatch; the Lead should decide the cap. (The `5c534ac3` scouts exceeded it too.)
- Class counts are files, not instances.
- Not checked: whether the `missing:` ids are ended sessions; any status line; token costs (the files say "not measured").
- Single obstacles are listed in section 1, not grouped.

## t-10320WAS

Calibration digest, five critic verdict files (week 08-15.12.2026). All five paths exist, so no swap was needed. Each file was read to its end. K1 counts only search-form negative claims ("no X", "0 hits", "not found", "never"); claims that rest on code reading are not counted.

Line counts (Trail): 20261213-words-binary-review-r4.md 38; 20261214-pr101-g3-story-kernel.md 52; 20261215-pr101-piece2-integration-rereview3.md 83; 20261215-pr103-crap4go-review.md 65; 20261215-pr104-places-review.md 68.

Per file, under /home/user/Forge2-for-QAFactory/forge/specs/reviews/:

1. 20261213-words-binary-review-r4.md
- K4a yes. First verdict line: "r3 N1 (dead `import ratchets` in dispatch.context_lines): fit". Closed words also used: fit_with_fixes, blocker.
- K4b yes. "## Trail": git diff, words.py, grep ratchets, pytest 358 passed, words check, red-before tree.
- K1 4 found, 1 with control. The grep for "import ratchets" finds the known import, which is a same-shape positive. Unanchored: `git ls-remote` "prints nothing" (no control); "CRLF: 0 in the diff" (no control); "Neither ID is printed ... silent" / "no W-998x line" from words check (no control of that search; the red-before run is a test control, not a search control).
- K15 yes. Spot-checks: BE red-before "fail on the u16 row and the u16be row only"; red-before tree "2 failed, 103 passed".

2. 20261214-pr101-g3-story-kernel.md
- K4a yes. Top-of-file closed-word lines ("record: blocker -- ...", "rows: fit_with_fixes -- ..."). No "verdict" heading.
- K4b yes. "## Trail": files read, go test runs, probes M1-M3, byte-copy restore.
- K1 5 listed (cap), 0 with control: "none of these sections exists in record-schema.yaml"; "The record-schema has no section for a plan, a change or a next step"; "universality.py -> no hits in these packages"; "a crashed holder leaves a `.lock` that is never reclaimed"; "the PID is written but never read".
- K15 yes. "TESTS: fit_with_fixes ... M1 survived, M3 killed (FAIL TestRowOrEmpty/wrong_empty)".

3. 20261215-pr101-piece2-integration-rereview3.md
- K4a yes. "## Verdict lines": "tier and logic: fit -- ..."; "overall: fit_with_fixes -- 0 blocking findings".
- K4b yes. "## Trail" (diff, cli.go, knowledge.go, knowledge_test.go) and "Runs" (go test ok, GOOS=windows vet ok); "## Probes".
- K1 3 found, 2 with control. With control: "`docs_place|accept_target|evidence_place` (-i) ... gives 0 hits; positive control ... gives 20"; "key-name grep 0 with control 20". Without control: "Commit messages: 0 Cyrillic in all three".
- K15 yes. "tests (Q5): fit_with_fixes -- 3 probes, 2 killed, 1 survived (J1)"; probe lines are listed under "## Probes".

4. 20261215-pr103-crap4go-review.md
- K4a yes. "## Verdict lines": "overall: fit_with_fixes -- 0 blocking findings, 4 fix-before-merge (F1-F4), 2 non-blocking"; "forge/tools/go_checks.py: fit_with_fixes".
- K4b yes. "## Trail" (dispatch, diff, go_checks.py, mutate_once.py, go_metrics/main.go; pytest 47 passed; timed crap4go run; F2 and F4 witnesses).
- K1 5 listed, 1 with control. With control: "pageChecker.checkFile ... so the receiver form exists" (same-file control for the 31-distinct-names claim). Without control: "no Python runner with `--root` exists"; "no ratchet row added or raised"; "nothing under factory/ changed"; "The commit has no Cyrillic".
- K15 yes, by trace, not by run. "tests (Q5): fit_with_fixes -- 8 of 10 traced mutants killed; the one load-bearing survivor is `not gm` (F3)"; the Probes note says "traced against the fixtures, not run".

5. 20261215-pr104-places-review.md
- K4a yes. Opening line "verdict: blocker -- 2 blocking findings ..."; "Per thing" lines use closed words (fit, fit_with_fixes).
- K4b yes. "## Trail" (diff, keys.go, cli.go, knowledge.go, knowledge_test.go; go test ok; "Probes"; mutate_once.py).
- K1 4 found, 2 with control. With control: "A Grep over factory/ finds no caller left (positive control: placeValue and personOnly give 8 hits)"; "`"docs_place"|"evidence_place"|"accept_target"` ... gives 0 (control `"ticket_prefix"` gives 2)". Without control: "`git show origin/main:...` prints `does not exist`, so piece 2 was never released"; "'invalid or duplicate key row' has no other test row".
- K15 yes. "tests (Q5): fit_with_fixes. 3 probes, 2 killed and 1 survived (F4)".

Summary table
file | K4a | K4b | K1 (found/with control) | K15
words-binary-r4 | yes | yes | 4/1 | yes
pr101-g3-story-kernel | yes | yes | 5/0 | yes
pr101-piece2-rereview3 | yes | yes | 3/2 | yes
pr103-crap4go-review | yes | yes | 5/1 | yes (traced, not run)
pr104-places-review | yes | yes | 4/2 | yes

Finding sentence: no file lacks verdict lines, a trail, or a test-failure answer; the gap is K1 in all five, with no control named for most negative claims, and pr101-g3-story-kernel is the weakest at 0 of 5.

Trail: searches run by me: none (Read only). Files read in full: the five paths above.

Not done: I did not rerun any of the reviewers' greps, probes, tests or git commands, so their results are reported as the files state them. I did not read the companion documents the files cite (for example 20261214-pr101-review.md, the spec parts, RULES.md). Judgment on the quality of the reviews is outside this scout's station, so none is given.
