# Calibration 2 (the second reading), 2026-12-15

Reader: the Architect, session 9866fdd0, a cloud host. Rows: forge/calibration.md. Window: journal lines from 2026-12-08T07:30Z to 2026-12-15T14:55Z, 3433 lines of 8 sessions, 736 tasks (`python -B measure/runs/20261215-calibration-2/journal_reading.py`; its output and three more readings with their scripts lie beside it: check3_trails, git_reading, transcript_reading). The two scout digests are in forge/specs/recon/20261215-calibration-2-scouts.md.

Not read here, named once:
- Transcripts of other sessions are not on this host. Rows 4, 5, 18(e), 34 and K5's transcript half are read on this session's 13 transcript files only; the rest stays owed on the owner's computer (L-148).
- K16 (the old forge's source root) and B1 (which added boot line nobody needed) need the owner's computer.
- R1 exam runs: not run; all six roles print `due: ... exam sha unknown`.
- K2: not read for the second time; see finding 9.

## Findings and what happens to each

| # | row | finding | carrier | decision |
|---|---|---|---|---|
| 1 | 3, 34, 51 | 220 rejects in the window, 66 of cause spec, 117 capability, 21 recon, 16 tooling. 44 tasks hold two or more counted rejects; 15 of them have no `escalated` line next after the second non-converging (or a third) reject: seven designer tasks of one batch of 12.12 (t-10139PKP, t-10146PKP..t-10151PKP), three designer tasks of 08.12, two builder tasks that got a third builder round after two spec rejects where the rule sends the card to the designer (t-10109PKP, t-10273PGG), t-10287PGG, and two where the line came one dispatch late (t-9574, t-10304PGG). This session added its own case: three blocker verdicts in a row on the Lead's rulings, with prose outside the header at median 11.5 lines of 12 dispatches (target 8; reading 1: 1) and the designer skipped twice | journal_reading.out, check3_trails.out, transcript_reading.out | fix: L-460WAS. Dispatch form already says the checklist moves to a machine layer at the next recurrence; this is it. No new rule |
| 2 | K1 | in five verdict files 6 of 21 negative claims from a search name a control of the same shape; 20261214-pr101-g3-story-kernel.md names none for five. Reading 1 found none missing | scout t-10320WAS | not fixing by a rule: the rule stands in CLAUDE.md and the acceptor's spot check is its catcher; counted again at reading 3 (6 of 21) |
| 3 | 8 | 23 of 83 non-merge commits on mechanism paths carry no `axis` and no `axes: not a mechanism` line, 24 no `tier:` line; by day 3, 2, 2, 7, 10 on 08..12.12 and none on 13..15.12. Reading 1: 37 of 94 | git_reading.out | not fixing: the duty line dispatch.py prints since reading 1 holds for the last three days; counted again |
| 4 | 5 (W-301 detector) | this whole session ran Lead-class work (12 dispatches, their acceptances, three fix rounds) on the Architect's model: 385 coordinator turns, none on the Lead binding | transcript_reading.out; `.claude/settings.json`, `.claude/agents/architect.md` | told to the owner: the session was opened on the Architect's model for a review and never switched; the line "the rest is better switched to the Lead" was owed at the first dispatch and was not said |
| 5 | 18(e) | the one-call share does not fall: coordinator 90 % (baseline 85, reading 1: 93), builder 93 % (77; 82), critic 96 % (95; 96); messages with tools 177, 69, 115 | transcript_reading.out | not fixing: two readings of one session each; the measure cannot tell a dependent step (edit, then run) from an independent one; class kept, count 2 |
| 6 | K6, B9 | 132 of 977 `dispatch` lines carry no role, and 33 of 349 critic dispatch lines no `reviewed:` (reading 1: 20 of 201) | journal_reading.out | fix: L-463WAS |
| 7 | K3 | 300 CI runs of 14..15.12: 211 green, 84 red, 0 with an attempt above 1; four shas of w/t-10273PGG are red on one `pull_request` run (job `secrets`) and green on another | `gh api .../actions/runs`, per-run jobs | joined to L-461WAS: read which base each run used (two bases is an estimate, not verified) |
| 8 | B9 | seven sessions with journal lines have no retro file (four of reading 1, this live one, 9cc6dd3e, codex-pdca); K17's count covers only sessions with one | `retro.py missing` | not fixing by code; counted again; row K17 names the limit |
| 9 | K2 | the row cannot be read as written: a critic's or designer's file is committed by the Lead, and `journal.py accept` prints `no branch, nothing compared` for them | this session's accepts of t-10315WAS, t-10317WAS, t-10318WAS | left: the row waits for a tool that lists a worker's writes; not read is said at each reading |
| 10 | - | both rule budgets are at their ceilings: rules_worker 25 bytes left, rules_coordinator 13 | `python -B forge/tools/size_ratchet.py` | told to the owner; no rule line fits without her word or a boot-diet pass |
| 11 | retro.py | `check` is red for a file whose detail lines were cut, on a host without the transcript (logs/retro/339087cb...md, on main too) | forge/specs/reviews/20261215-retry-evidence-counter-rereview2.md | fix: L-457WAS (a designer spec first) |

## Rows with nothing found

- 2: 16 non-merge commits change over 100 non-test code lines; 8 name a task, card, review or PR, four more name their node (N1, N2, N3, N7), two are landings; 091d578 and 1f1ac41 name none. The critic entry of each was not traced: not judged to the end.
- 3, `escalated` with no reject trail: 3 (t-10041XPQ, t-10226PKP, t-10240PKP), each a worker's "beyond my level" signal by its note form; 30 escalations to the Architect on 26 tasks.
- 4: builder turns on the builder binding (120), critic on the critic's (208), scout on the scout's (13).
- 5: no `lead_degraded` line in the window.
- 6: 0 dispatches left with no accept or reject; 0 of 105 accepts on builder tasks without a stored witness; of 33 with no critic dispatch under the same task id, seven sampled each name a basis (a re-review file, a border-0 check, a three-line diff).
- K4, K15: five verdict files of five carry closed-word lines, a trail and an answer whether the tests would fail (one by trace, not by run).
- K5: 50 `cap_warning` lines (26 designer, 7 critic, 17 with no role), 0 `cut`.
- K8: 79 accepts hold `fixes checked by Lead`; one read against its diff (t-10316WAS: 54 lines deleted, none added). A second was not read.
- K11: 1 of 44 scout accepts names no spot check (t-9938JGZ, 08.12).
- K12: the longest CI run is 21.2 minutes against 60.
- K13: no linked worktree left; `origin/w/forge-adaptive-support` is the branch of the closed PR 102, kept until the owner's word.
- 33(h): no section over 50 lines in CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md; restated rules not sampled.
- B1: forge/BOOT.md is 6022 bytes (reading 1: 5054).
- R2: `unmeasured: B18 not built`, as at reading 1 (its finding 2).
- 40: PR 108 merged green (33 of 33 on main); PR 110's head is green on 62 jobs at the time of reading.

## B9 retro reduction

`python -B forge/tools/retro.py sum --since 2026-12-08`: 5 sessions with a retro file; dispatch builder 142, critic 281, designer 192, scout 34, no role 126; accept 473, reject 165, retried tasks 33, cap_warning 30, refuse foreign_write 42 and role 3, ask_owner 48. With PR 110 the same sum also prints the store-tool refusals from the files: worklist.py 72, journal.py 8, words.py 37, dispatch.py 1, compound 11. `retro.py missing`: 7.

Classes read from the five files (scout t-10319WAS), by the number of files naming each:
- foreign_write and commit or checkout refusals (5) -- not fixing: every file calls them right; the missing cloud road is in L-462WAS.
- forge/COORDINATOR.md read whole after each compaction (4) -- fix: L-459WAS.
- the main session's context cap before a compaction (4) -- not fixing: the warning is the mechanism working; the cost is class 2's.
- a form refusal reports one error per call (3) -- fix: L-458WAS.
- `done` refused without `--commit` (3) -- joined to L-458WAS as a question.
- journal.py refusals: a note over 300, `already closed` on a correction (3) -- not fixing: the cap is the typed-facts rule; the correction case is single.
- spec and draft rework rounds (3, and this session) -- fix: L-460WAS.
- cross-repository and cloud reach undocumented (3) -- fix: L-462WAS.
- id-shaped text read as a card id reds CI (2) -- not fixing: both fixed by renaming the heading; counted again.
- a local gate without the base comparison (2) -- fix: L-461WAS.
- an accept recorded late, batched or ahead of the critic (2, and this session: two accepts with a critic skip note, then three `defect_found` lines) -- not fixing: the rule exists; counted again.
- dispatch lines with no role (2) -- fix: L-463WAS.
Old classes: the sealed stores carrying a neighbour's records was seen again (8bd14f5e, L-154), count 2; no retro at a session end, counted above; the other four were not seen.

## K17, the first reading

No number yet: `evidence page read: not counted for 5 of 5 sessions` (the counter lands with PR 110). The baseline it will be read against: 44 tasks with two or more counted rejects and 33 `retried tasks` in the sum. The print fired twice in this session, on the two re-prepares of t-10316WAS.

## Open records for the Architect

- L-453PGG (calibration overdue): closed by this reading.
- L-452PGG (t-10297PGG, a second reject at the Lead's tier, no blocker): read; the last round was a test row only, as the rule allows; nothing waits. Closed.
- L-148 (rows owed on the owner's computer): left: this reading was on a cloud host again.

## Numbers for the next reading
check 34 median 11.5 (one session); K6 33 of 349; dispatch lines with no role 132 of 977; 18(e) coordinator 90 %, builder 93 %, critic 96 %; row 8: 23 of 83; K1 6 of 21; rejects by cause: capability 117, spec 66, recon 21, tooling 16; builder-task rejects of cause capability or spec per accept on builder tasks: 82 to 105; second rejects with no `escalated` next: 15 of 44 tasks.
- reading 3, L-460WAS (built in f25c6dd): row 3 builder spec-class rejects against the baseline 25 of 67 (08..15.12.2026); and the 7 owns-too-narrow builder rejects of reading 2 read against their dispatch's `readers:` lines -- printed and missed, or never printed (draft forge/specs/20261215-l460-spec-checks-draft.md, Q4); a print follows only from that result.
