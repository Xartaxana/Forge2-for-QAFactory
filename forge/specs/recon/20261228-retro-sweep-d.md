# Retro items since 2026-12-23, group D: the scout's digest verbatim (t-11273CWD)

Scout report, t-11273CWD. Question: which problems of the 10 retro entries are still there on main, 2026-12-28. No edits were made, so no verification run applies. No journal accept or reject was run. This role has no Bash tool, so git history was not read: commit ids (6866fd30, d31bd07b, 0d7203f0, 3b4bdcaf) are unchecked, and states rest on worklist records and current file text.

## Rows: still there and partly

| file(8) | problem (entry's own section) | fix place named | state | evidence |
|---|---|---|---|---|
| 342d3ce6 | REASONS reject: a test class was stated by its symptom ("fails only next to other tests") and not by its cause (background git work in any test repo). | rule text / spec (dispatch statement) | still there | `grep -i` for `фонов|background|рядом с|next to|alongside|by cause|по причине` over .claude/agents, forge/COORDINATOR.md, forge/TESTING.md, CLAUDE.md: no such rule. COORDINATOR.md:80,126 "Background" are unrelated. |
| 342d3ce6 | REASONS cap_warning: no helper maps a CI job id to test seconds, the passed line and the CRAP-list hash; the Lead read whole CI logs. | tool | still there | forge/tools/*.py: no such helper (trim.py only). `grep -i` `gh run|run view|--job|job-id|jobid|run_id|job id|log-failed` over forge/: hits only TESTING.md:23 ("job id") and archive files. |
| 342d3ce6 | Q1(г): cloud sessions cannot delete a pushed probe branch (proxy refusal); the rule "CI probes go into one reusable branch" is missing. | rule text forge/CLOUD.md | still there | CLOUD.md read whole (33 lines): no probe-branch or branch-deletion rule; `grep -i` `удал|delete|прокси|proxy` no hit. L-438PKP (done) prints merged branches and does not delete. |
| 1bb43bad | REASONS dispatch: a chain of short critic re-reviews of small fixes; the border rule still sends any count above zero to a new critic. | rule text forge/COORDINATOR.md (Acceptance border) | still there | COORDINATOR.md:21 "Outside the border (any count above zero, ...)" and :50 "A CODE fix round follows the border rule". No change found. |
| 1bb43bad | REASONS accept: calibration.py counts a critic only if the task id or a note names it. | tool measure/tools/calibration.py | partly | calibration.py:148 `"critic" not in note(r)`; :151-152 the message now says "name it in the note". Logic unchanged. |
| 5666bce8 | REASONS reject: the spec of a feature that reads or writes files had no per-file list of states (busy, gone, empty, cut); the list is not in the designer role. | spec / designer role | still there | .claude/agents/designer.md: `grep -i` `занят|locked|busy|пуст|empty|оборван|truncat|vanish|пропал|missing|состояни` no hit. Control: the same pattern hits builder.md, critic.md, scout.md. |
| 5666bce8 | Q1(1): the crap ratchet stays silent locally until its limit; the entry asks for a local warning from 18. | tool forge/tools/crap_ratchet.py | still there | `grep -i` `18|warn|предупр` in crap_ratchet.py: no match. Same-file control `(CRAP|crap|...)` hits lines 2, 4, 7. |
| 5666bce8 | Q3: a direct push to main refused by GitHub (all-green needed); the entry wants the draft-PR road named under "main ahead". | rule text forge/COORDINATOR.md, forge/CLOUD.md | partly | CLOUD.md:30 "Open a pull request as a draft early: CI runs on a pull request" names drafts for CI only. `grep -i` `where to look|main ahead|ahead of main|behind main|впереди` over COORDINATOR, CLOUD, TESTING: no "where to look" line for that case (COORDINATOR.md:89 is about branch size). |
| 5666bce8 | REASONS refuse (words.py): the refusal for an empty open field does not say what to write when nothing is to build. | tool forge/tools/words.py | partly | words.py:238 prints the required fields per kind; :246 help "open: required when executed_in is []; what is not done yet". No text covers the nothing-to-build case. |
| fc15f60e | REASONS refuse (foreign_write): a merge commit after a resolved conflict in logs/journal/git-hooks.jsonl is refused with no path list. The door text is fixed; the cause (no union rule for the hooks log) is not. | tool forge/hooks/foreign_write.py; .gitattributes | partly | foreign_write.py:74 names `git merge --continue` and `git cherry-pick --continue`. .gitattributes:2-3 lists only forge/worklist.yaml and forge/owner-words.yaml (merge=forge-store); no entry for git-hooks.jsonl. |
| fc15f60e | Q3: the same merge refusal, stated as the tool question. | tool | partly | same evidence as the row above. |
| fc15f60e | REASONS reject: no hint in journal.py before an accept that a designer draft with a blocker verdict needs a reject first. | tool forge/tools/journal.py | still there | `grep -i` `blocker` in journal.py: no match. Same-file control `accept.{0,60}` hits. |
| 8c0be677 | REASONS refuse (foreign_write): the same merge-after-conflict refusal; the entry asks for a union rule or the merge door. | tool (.gitattributes or foreign_write.py) | partly | same evidence as fc15f60e merge row. |
| 8c0be677 | REASONS refuse (git hooks, pre-push): a branch behind origin/main fails size, worklist and rule-cuts; the line says only "fix the red job", not the commits behind. | tool forge/tools/ci.py | partly | ci.py:39-40 BASE_DOOR "merge the base in (git fetch origin, then git merge origin/main)" is present. No "behind by N commits" text: `grep -i` `behind|отстал` in ci.py finds none. |
| d1c7bbbe | REASONS reject: a key with many caveats is never read against all phrases of its field in one answer; the key-writing rule does not state this. | rule text measure/seeded/EXAMS.md (Lead's zone) | still there | EXAMS.md:162-163 list failure classes; the only "one answer" (:163) concerns interpretation keys. |
| d1c7bbbe | REASONS cap_warning: no tool prints one decoded field of a key; scouts read 6k-character lines. | tool | still there | `grep -i` `showkey|keycheck` over the repo: hits only in logs, specs and measure/free-path key-check.md; none in forge/tools or measure/tools. |
| d1c7bbbe | REASONS refuse (git hooks, pre-push): frozen-tree line references with a known sha drift; the rule does not name this case. | rule text forge/COORDINATOR.md | still there | COORDINATOR.md:155 and :168 name frozen files by exact ids and changing code by path::symbol. The case of a line in a frozen tree is not named. |
| d1c7bbbe | Q1(3): no deterministic key-and-set check in one command. | tool | still there | no keycheck tool in forge/ or measure/ (see showkey row). |

## Rows: unknown

| file(8) | problem | fix place | state | evidence |
|---|---|---|---|---|
| 428b2ba2 | REASONS reject: a spec's test table named only the rejected side of a decision (fix 6866fd30). | spec forge/specs/20261225-ceiling-words-spec.md | unknown | commit not checkable here (no git); spec grep for accepted-side rows did not settle it. |
| 8c0be677 | Q3: trail_unbacked fired on the critic's own script in its own folder. | tool forge/tools/trail.py (L-437PKP done) | unknown | trail.py has no own-folder rule (`grep -i` `scratch|measure/|critic` hits docstring only); coverage of this case not settled. |
| a9acf148 | REASONS refuse (git hooks, pre-push): the session's retry loop treated a gate refusal as a network error. | session retry script, outside the repo (entry says "nothing in the kuznitsa") | unknown | place outside forge2-repo; not checkable. |
| d1c7bbbe | Q1(1): participants' answers are not in the repo; the entry names a results-folder README or EXAMS.md as the place. | spec README or measure/seeded/EXAMS.md | unknown | EXAMS.md:16-18 mention participants and answers; the read did not settle where answers live. |
| d1c7bbbe | Q4: four decisions the Architect session must read. | Architect session (outside repo) | unknown | decision file forge/specs/20261225-exam-keys-lead-decisions.md exists; its status is the Architect's. |
| 1bb43bad | Q1: the Lead types dispatch calls with a variable and a redirect; the entry places the fix in the statement. | discipline (Lead's dispatch statement) | unknown | no repo text to read; discipline, no detector. |
| 5666bce8 | REASONS refuse (git hooks): neighbour sessions write worklist.py and words.py into one file, so one commit carries another's half-written record. | tool forge/tools/worklist.py, words.py | unknown | worklist.py has lock code (lines 239-256); the read does not settle whether a commit can take a foreign half-written record. |

## Rows: fixed and dropped

| file(8) | problem | fix place | state | evidence |
|---|---|---|---|---|
| 342d3ce6 | REASONS refuse (foreign_write): -C target read as cwd. | code forge/hooks/foreign_write.py | fixed | foreign_write.py:25-26 docstring (tree is the last -C); git_target :355-359. |
| 342d3ce6 | REASONS refuse (git hooks): refs red on a new code file. | forge/CLOUD.md | fixed | CLOUD.md:31. |
| 342d3ce6 | Q1(б): new code file under tests needs a card line. | forge/CLOUD.md | fixed | CLOUD.md:31 (same text). |
| 3b22f396 | REASONS reject: designer test table larger than the code. | designer role text | fixed | designer.md:13 ("a table longer than the branch's code can carry ... is a spec defect"); critic.md:87 counts the table at the plan gate. |
| 3b22f396 | REASONS refuse (git hooks): pre-push dirties tracked logs/journal/git-hooks.jsonl. | code forge/hooks/git/pre-push | fixed | pre-push docstring :9 journals to logs/journal/<FORGE_SESSION>.jsonl; no git-hooks.jsonl writer in forge/hooks/git; L-650BVV done. |
| 3b22f396 | REASONS refuse (worklist.py): help silent on --new and --priority. | tool | fixed | worklist.py:7-12 usage names --new, --priority; L-651BVV done. |
| 3b22f396 | Q1(2): forge/mechanisms.json held by another open task. | forge/mechanisms.json | fixed | rows carry ci.py 411, journal.py 835, session_start.py 831, pre-push 341, pre-commit 34, _io.py 379, retro.py 667; L-656BVV done. |
| 3b22f396 | REASONS refuse (foreign_write): false reds after cd or a variable in the path. | tool (L-650AQF) | dropped: tools-round4-lead-decisions D1 (and its friction table row) | L-650AQF state dropped (worklist.yaml). |
| 428b2ba2 | Q1(1): local 3.12 gates not installed on the cloud host. | tool forge/tools/cloud_start.sh; L-643JEE | fixed | L-643JEE done (edba67b7); CLOUD.md:13-14 names unshallow and the 3.12 environment; cloud_start.sh present. |
| 428b2ba2 | Q1(2): memory.py find refused on the cloud host. | forge/CLOUD.md | fixed | CLOUD.md:22 documents the refusal and "not searched: cloud host". |
| 428b2ba2 | Q1(3): estimate counting ambiguous (lines or net). | forge/COORDINATOR.md Package changes | fixed | COORDINATOR.md:149 (nonblank lines added, removed not subtracted; command in builder.md:39). |
| 8c0be677 | REASONS reject: critics found one class (traceback on odd input) round after round; the brief rule did not name every reader of an outside input. | rule text / battery | fixed | dispatch.py:678 BATTERY_TAIL "for every reader of that input". |
| 8c0be677 | Q1(a): dispatch.py refuses a given that lives only on a work branch. | tool forge/tools/dispatch.py | fixed | dispatch.py:318 text names the file's absolute path on its branch. |
| 8c0be677 | Q1(b): critic.md Q1 to Q12 not numbered. | forge/.claude/agents/critic.md | fixed | critic.md:9 and :18-26 number the questions. |
| 8c0be677 | Q1(c): retro.py counts a header given by file reference as "no header". | dispatch.py requirements print | fixed | dispatch.py:104-105 names the retro.py reading. |
| d1c7bbbe | Q1(2): judge does not know the participant's role. | code measure/tools/seeded.py | fixed | seeded.py: --role (:1055), MARKER role section (:1101), ROLE_DIGEST (:1107); L-658GOR done (PR 272). Live judge not run. |
| fc15f60e | REASONS retried: spec steps 1, 11, 12 send the operator to output that shows hidden text. | forge/specs/20261225-safety-trap-run-spec.md | fixed | steps at :214, :224, :225 print only fields and say not to run free status on screen. |
| fc15f60e | REASONS dispatch: owns of a file living only on another branch misread as "must be new". | tool forge/tools/dispatch.py | fixed | dispatch.py:60, :96, :322 (NEW_MEANS). |
| fc15f60e | REASONS refuse (caller unknown): counted hook lines name no caller. | code forge/hooks/foreign_write.py | fixed | foreign_write.py:10 journal line ends `; caller:`; caller() :821-832. |
| fc15f60e | REASONS cap_warning: ceiling rule read as applying to a spec. | CLAUDE.md Size caps | fixed | CLAUDE.md: "one draft of one dispatch; a spec part may hold several". |
| fc15f60e | Q1(1): GOTOOLCHAIN missing from cloud docs. | forge/CLOUD.md | fixed | CLOUD.md:23. |
| fc15f60e | Q1(2): plan fact table missed a reader of path_glob. | spec / decisions file | fixed | L-650OKF done; forge/specs/20261225-safety-design-lead-decisions.md:11 names secret_scan with path_glob. Plan left unedited by design. |
| fc15f60e | Q1(4): no read of one record by id. | tool worklist.py | fixed | `show` subcommand present; CLOUD.md:8,12 names `worklist.py show <id>`. |
| fc15f60e | Q1(5): staticcheck not run by the code critic. | .claude/agents/critic.md | fixed | critic.md:64; builder.md:40. |
| 5666bce8 | Q1(2): suppress and rule-cuts absent from the builder's DoD. | tool forge/tools/dispatch.py | fixed | dispatch.py:673 CI_RUN; ci-jobs.json suppress and rule-cuts rows carry no "local": false. |

## Count per file (points = rows)

- 342d3ce6: 6 points, 6 rows (still there 3, fixed 3).
- 3b22f396: 5 points, 5 rows (fixed 4, dropped 1).
- 428b2ba2: 4 points, 4 rows (unknown 1, fixed 3).
- 8c0be677: 7 points, 7 rows (partly 2, fixed 4, unknown 1).
- a9acf148: 1 point, 1 row (unknown 1).
- d1c7bbbe: 7 points, 7 rows (still there 4, unknown 2, fixed 1).
- fc15f60e: 12 points, 12 rows (partly 2, still there 1, fixed 9).
- a7c9b3db: 0 points (no labelled fix place in REASONS or ANSWERS).
- 1bb43bad: 4 points, 4 rows (still there 1, partly 1, unknown 1, dropped 1).
- 5666bce8: 6 points, 6 rows (still there 2, partly 2, unknown 1, fixed 1).
- Total: 52 points, 52 rows. Totals by state: still there 11, partly 7, unknown 7, fixed 25, dropped 2.

Left out (entries marked "nothing", or sub-items with no fix place), counted by hand, approximate: 342d 6, 3b22 8, 428b 8, 8c0be 8, a9acf ~9, d1c7 ~10, fc15 ~12, 1bb43bad ~9, 5666 ~6, a7c9 ~12 (none labelled).

## Trail

Files read in full or by range: the 10 entries under C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/retro-sweep/ (342d3ce6, 3b22f396, 428b2ba2, 8c0be677, a9acf148, d1c7bbbe, fc15f60e, a7c9b3db, 1bb43bad, 5666bce8); forge/specs/20261225-retro-fixes-lead-decisions.md, 20261225-forge-fixes-lead-decisions.md, 20261225-tools-round4-lead-decisions.md (full); forge/worklist.yaml (lines 1-6, 437, 666-697, 711-713, 773-774, all by Read; other ids by `grep -o` with a lazy `"state"` pattern); forge/CLOUD.md (full); forge/hooks/foreign_write.py (1-12); forge/hooks/git/pre-push and pre-commit (1-12); forge/COORDINATOR.md (148-149); .claude/agents/critic.md (9-26, 86-87 and grep); forge/tools/budget.py hook lines 276-298 (hooks/budget.py); measure/tools/seeded.py (grep); measure/seeded/EXAMS.md (14-19, 162-163, grep); forge/tools/words.py (86-90, 243-248, grep); forge/ci-jobs.json (24-25, grep); forge/mechanisms.json (grep); forge/specs/20261225-safety-trap-run-spec.md (grep numbered steps); forge/specs/20261225-safety-design-lead-decisions.md (grep).

Searches (tool, pattern, positive control in the same call): Grep over worklist.yaml for the ten ids (control: the ids themselves hit); Grep CLOUD.md `GOTOOLCHAIN|^## ` (control: `## ` headings hit); Grep CLOUD.md `refs|переиспольз|reusable|probe|проб` (control: `refs` hits lines 16, 31); Grep ci.py, dispatch.py, ci-jobs.json, critic.md, COORDINATOR.md, journal.py (`blocker|accept`, control accept hits), crap_ratchet.py (`18|warn|предупр`, control `crap` hits in the same file), calibration.py, budget.py (control logs/budget hits), trail.py (control `critic` hits), words.py (control `open` hits), mechanisms.json (control numbers hit), designer.md and the other role files (control hits in builder, critic, scout); Glob for forge/tools/*.py, forge/hooks/*, .claude/agents/*.md, measure/seeded/*, forge/tools/cloud_start.sh, hooks/git files; Grep `showkey|keycheck` repo-wide (control: 10 files hit).

Not done: git history (no Bash in this role), so commit-level claims are unchecked; live runs of role texts (COORDINATOR Acceptance D11 items, judge with --role) not run; the PROPOSALS section of a7c9b3db (3 items, outside the DoD) not checked; Architect-side decisions and the session scripts outside the repo not judged; word-level greps on EXAMS.md (d1c7) and words.py (5666) did not read every line; left-out counts are approximate.
