# Calibration 1 (the first reading), 2026-12-08

Reader: the Architect, session 339087cb, a cloud host. Rows: forge/calibration.md. Window: every journal line in this clone, 2026-11-27T11:33Z .. 2026-12-08T07:30Z, 1711 lines of 7 sessions (`ls logs/journal/*.jsonl`; counts by measure/runs/20261208-calibration-1/journal_reading.py, its output beside it).

Not read here, named once:
- Transcripts of other sessions live on the owner's computer. Rows that need them (4, 5, 18(e), 34, K5's transcript half) are read on this session's 40 transcript files only (`~/.claude/projects/-home-user-Forge2-for-QAFactory`).
- A session on the owner's computer is live or unpushed: L-140 names t-9273..t-9283 and no journal here holds them (same grep finds t-9226). Lines of that session are not judged.
- R1 exam runs: not run. The exam work waits for the owner (L-122, L-124, L-125, L-72).

## Findings and what happens to each

| # | row | finding | carrier | decision |
|---|---|---|---|---|
| 1 | 8 | 37 of 94 non-merge commits on mechanism paths since 2026-12-01 carry no `axis` and no `axes: not a mechanism` line; 31 carry no `tier:` line; 12 of the 37 are builders' commits of 2026-12-08 | `git log --since=2026-12-01 --no-merges --format=%B --name-only -- <MECHANISM paths>` | fix: dispatch.py prints the duty beside its `mechanism:` line, so a builder's commit carries the lines (this session, after merge-1208c; dispatch.py is held by t-9573 until then) |
| 2 | R2 | `seeded.py live` prints `unmeasured: B18 not built` for ever: its window is the FIRST 27 builder accepts of the whole journal (30.11 to 01.12), whose rejects predate the `cause` field | measure/tools/seeded.py window_events, live | a work-list record; exam tooling waits with the exam bugs (owner's word W-372) |
| 3 | R1 | all six roles are due: 14 to 27 edits since 1d371b2 against a batch of 3 | `python -B measure/tools/seeded.py due` | told to the owner; the runs wait for her |
| 4 | 18(e) | the one-call share does not fall: coordinator 93 % (baseline 85), builder 82 % (77), critic 96 % (95); turns with tools 348, 408, 342 | this session's transcripts, assistant messages grouped by message id | not fixing: one session is no trend, and a code nudge is not worth its cost before a second reading (W-252); class kept in B9 classes |
| 5 | K6 | 20 of 201 critic `dispatch` lines carry no `reviewed:`; 15 of them are all 15 of session a9e39d3d (02.12); 0 of 11 in 339087cb | journal_reading.py; per session by the same filter | not fixing: the later sessions comply; a first plan review has no commit to name |
| 6 | 3 | 81 tasks have rejects. t-2107: two capability rejects (27.11), no `escalated`, no closing line. t-9123: seven rejects against the ceiling of four, closed by W-253 and D-31. t-2123: eight rejects over two parts of one card, the Architect was called at the second | journal_reading.py and the per-task trail | not fixing: all three predate 02.12; since then every task with two non-converging rejects has its `escalated` line (t-9570, t-9574, t-9257 under W-355/W-357) |
| 7 | 6 | 11 dispatches of session 4a36c8e4 (t-9234..t-9237, t-9255, t-9256, t-9258..t-9262; 9 critics, 1 builder, 1 designer) have no accept or reject in this clone | journal_reading.py | not judged here: that session's later journal is on the owner's computer; its Lead closes them or the next Lead rejects them as a dead session's |
| 8 | 6 | 48 of 111 accepts on builder tasks store no witness; all 48 are of 30.11 and 01.12, before B18. Since 02.12: 0 of 36 | journal_reading.py; by day in the same loop | closed by B18; nothing to do |
| 9 | K11 | 2 of 22 scout accepts name no spot check (t-2120, t-2117; 30.11) | journal_reading.py | not fixing: both predate the rule's first week; none since |
| 10 | B1 | forge/BOOT.md grew from 3930 bytes (first commit 1a6236a, 01.12) to 5054 (ceiling 5120) | `git show 1a6236a:forge/BOOT.md \| wc -c`; `wc -c forge/BOOT.md` | left for reading 2: which added line nobody needed cannot be read without the owner-side transcripts |
| 11 | 33(h) | one rule restated outside its home: the Architect checklist pointer in Tiers and roles (L-80); no section over 50 lines in CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md | awk over `## ` headings | fixed in this session (L-80) |
| 12 | 51 | two requirements met only at review in session 339087cb: a dispatch asked for `env GIT_DIR=` reading against W-253 (the builder returned it); t-9574's first DoD did not run test_token_tools.py (four red rows unseen for a round) | forge/specs/reviews/bugs-1208c-rereview2.md B1; journal note of t-9570 attempt 3 | the dispatcher's defects (Dispatch form, checklist items 2 and 5); no rule |
| 13 | - | forge/COORDINATOR.md is at its ceiling, 59392 of 59392 bytes | `python -B forge/tools/size_ratchet.py` | told to the owner |

## Rows with nothing found

- 2: 16 non-merge commits since 2026-12-01 change over 100 non-test lines under the code roots; all 16 name a task, a card or a review in the subject (`git log --since=2026-12-01 --no-merges --numstat -- forge/tools forge/hooks factory measure/tools`). Four accepts on builder tasks have no critic: t-2138, t-9264, t-9298, t-9571, each a small diff or no code.
- 3, `escalated` with no reject trail: 0.
- 4: critic turns all on the critic binding (342 of 342); builder turns on the builder binding (255) or on the escalated tier named in the journal (153); `.claude/agents/*.md` and `.claude/settings.json` read for the bindings.
- 5: the Lead main chain ran on the Lead binding (294 turns), then on the Architect's (54): no window.
- 34: 39 dispatches with a header in this session; prose lines after the header: median 1, max 19, target 8.
- K1, K4: five verdicts read whole (forge/specs/reviews/bugs-1208b-rereview3.md, bugs-1208c-review.md, -rereview.md, -rereview3.md, t-9226-positive-set-r2.md): each has its verdict lines and a trail; each negative claim names a control of the same shape.
- K3: 200 CI runs, 2026-12-01 .. 2026-12-08: 194 green, 6 red, 0 with an attempt above 1, 0 shas red then green (`gh api repos/<repo>/actions/runs?per_page=100&page=1,2`).
- K12: the longest run is 5.4 minutes against 60.
- K5: 28 `cap_warning` and 2 `cut` lines (10 warnings on designers, 1 warning and 1 cut on a builder, the rest on tasks whose dispatch line names no role).
- K8: two accepts with `fixes checked by Lead` re-read against their fix diffs: t-9226 (two wording fixes and one test row) and t-9570 (N6: an existing condition moved one call earlier; forge/specs/reviews/20261208-architect-queue.md, L-146). No new function, state or write path.
- K13: 4 linked worktrees, all of the live batch merge-1208c; `git branch -r` holds origin/main and this session's branch only.
- 40: the last five pushes of this session's branch are green on CI.
- K2: not read (critic commits are made by the Lead in this session; the name lists were not sampled). Left for reading 2.

## B9 retro reduction

`python -B forge/tools/retro.py sum --since 2026-11-27`: 2 sessions with a retro file (a273aa52, a9e39d3d); dispatch builder 14, critic 22, scout 10; accept 25, reject 9, retried tasks 3, cap_warning 4, refuse foreign_write 2, ask_owner 3. `retro.py missing`: 5 (01a21dac, 0e4776ae, 4a36c8e4, 90d4afc4, and the live 339087cb).

Classes read from the two files:
- a skill names a thing by a name the spec does not use (idea-goal: "difference map", the frame says "variety walk"; four wasted searches) -- fix: this session, the skill now says "variety walk".
- a store tool's refusal is not in the counts -- already fixing: L-88 (t-9574).
- a superseded id reds `words.py check` wherever history cites it -- already fixing: L-119, L-85 (t-9572, accepted).
- the sealed shared stores carry a live neighbour's records -- fix: L-118, decided in this session.
- the dispatch hook prints `line NOT written` for a web-fetch agent -- fixed: L-75.
- four of six ended sessions wrote no retro -- not fixing by code: the session-handoff skill already asks for it; counted again at reading 2.

## Numbers for the next reading
check 34 median 1; K6 20 of 201; 18(e) coordinator 93 %, builder 82 %, critic 96 %; builder-task rejects of cause capability or spec per accept on builder tasks: 66 to 111 (journal_reading.py; `seeded.py live` gives no number, finding 2).
