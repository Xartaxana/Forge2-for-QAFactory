# Code review: phase 2, node N6, the start of a project (t-11393ZSB)

Reviewed: C:/QAFactory/forge2-wt/t-11392ZSB at d6797ef5a, `git diff origin/main...HEAD`. All runs: clones and probe projects in the scratch folder.

## Verdicts

- first half (f77a5af93: `ci.py`, `crap_ratchet.py`): fit -- the excuse is given to a commit with no parent and to nothing else
- second half (2de575661 and the Lead's commits): blocker -- F1, F2, F3, F4. `failure_class: capability`; the patch below closes all of them
- edge 1, tables of section 7: fit_with_fixes -- every row is decided as written but `--origin` (F1) and the closing text over a standing `forge/remote.json` (F4)
- edge 2, the first commit: fit -- one residual, set by the spec's own rule, is named under Spot-checks
- edge 3, `--origin`: blocker -- F1
- edge 4, `forge/start/ci.yml`: fit_with_fixes -- F3, F5, F6
- edge 5, texts: blocker -- F4, F5
- edge 6, `prove`: blocker -- F2, F7
- edge 7, `calibration.py`: fit -- 2944 real commits and 7 made ones agree with an independent count
- edge 8, size: fit_with_fixes -- F8
- edge 9, the Lead's additions: fit_with_fixes -- F1 (half of the token doors stayed open), F9 (a third carrier missed)
- Q5 tests: fit_with_fixes -- two of three mutants survived; the rows are in the patch. Volume holds: 137 test lines added, 204 code lines
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- F8
- Q7 CODE QUALITY: fit -- none found: no added function is over 60 lines or 3 levels; `vulture`, `lint` and `size` end with 0
- Q10: fit -- an unknown value refuses or is said (manifest absent, git silent); producer and reader of each new file are named under Seam
- Q11, Q12: fit -- code judges form and presence only; no project name in a general file (`ties` in the green CI run)
- one road (ROLES.md, critic): fit -- the start and the build now ask one function about a part's key (patch)
- class completeness: axis 1 walked: two workflows (equal but for the marked blocks), four carriers of `ci.yml` in general rules (critic page, start print, workflow head, `calibration.md` K12: the last one missed, F9), two judges of a part's keys (F8), two readers of `remote.json` (`pre-push`, `start_project.py`)

## Findings

**F1, blocks. `start_project.py`, ORIGIN: five forms with a token pass and are written to `forge/remote.json`, a committed file.** Run on `ORIGIN.fullmatch`, all True: `https://h.io/a?access_token=TOKEN`, `https://h.io/a#TOKEN`, `https://me%3ATOKEN%40h.io/a`, `git@https://me:TOKEN@h.io/a`, `git+https://TOKEN@h.io/a` (also `ftp://TOKEN@...`). Surface: every place of a URL outside the path. Neighbours walked: capitals, a port, a missing slash, a `/` inside a password, an IPv6 host: refused or right. After the patch all are refused, and the good forms still pass (ssh with a port, Azure's `git@ssh.dev.azure.com:v3/...`, `%20` in a path). Left, and not decidable by form: a token written as a path word, or as the user name of ssh. A refused value is not printed.

**F2, blocks. `forge_build.py::ci_rows`: `prove --no-tests` is green when no entry ran.** Input: `matrix` lists `suite` alone. The entry is skipped on both commits, the guard sees a list that is not empty, and the end is `prove: green`. The Windows row runs in this form. The mutant that drops `not entries` survives too, so no row holds this guard. The patch asks for an entry other than `suite`.

**F3, blocks. A cut start leaves two identical forge workflows.** Run: the write of `project.json` fails; `ci.yml` stands. The next run names 7 of 9 targets, `ci.yml` not among them. The person removes those 7 and runs again: exit 0, `forge-ci.yml` equal to `ci.yml` byte for byte, and the text says "it is yours". Both share the concurrency group `ci-pr-<n>`; GitHub's page on concurrency says that a name must be unique across workflows, or runs of the other workflow are cancelled. So each pull request can show a cancelled run and a red `all-green`. The builder's test row had been loosened to let this pass (`n in (0, 8)`). Patch: a `ci.yml` with the forge's own text is a standing target and is named.

**F4, blocks. The closing text tells the person to write a file that stands.** `forge/remote.json` brought by hand and no `--origin`: "before the first push: write forge/remote.json". Patch: the line depends on the file, as the line on the secret table does.

**F5, fix before merge. Nobody is told what `all-green` needs.** GitHub, "About protected branches": the same job name in several workflows "can cause ambiguous status check results and block pull requests from being merged". A project whose own `ci.yml` has a job `all-green` gets exactly that, with no word. Nor does any text of the start say that the check must be made required: until then a red run stops no merge. Patch: the `forge-ci.yml` line, one closing line, the README.

**F6, fix before merge. The head comment of the shipped workflow says the flags "pick the setup steps"; the flag `go` picks none there.** The matrix of a started project gives `"go": true` for both entries. A project that adds a row with `setup: ["go"]` gets no step and no word. Patch: the comment says so, in both texts.

**F7, fix before merge. `prove` lost the counts of pytest.** Before, the last line of the step `tests` was `N passed`; now the CI log reads `ok suite, first commit: not judged: no code row with the word ratchet | ok   crap  0.0 s`. Patch: the line with `<n> passed` is kept.

**F8, fix before merge. Duplicates, with the replacement.** (a) `manifest_fault` repeats `forge_build.py::data_fault`: one `key_fault`, asked by both. The copy was also weaker: a manifest with the key `chat_language` ends in a traceback (`TypeError: dict() got multiple values`), and with the key `schema` in a red `project.json`; and `value not in held` had no test row (the mutant survived). (b) `shipped_workflow` and the reader of `VERSION` in `closing` are one `text_at`, which F3 needs as well. The rest of the 185 added code lines (118 `start_project.py`, 49 `forge_build.py`, 14 `ci.py`, 4 `crap_ratchet.py`) answers a row of section 7 or a step of `prove`: six manifest states, the closing text, two turns of the matrix. The estimate was short, not the code long.

**F9, fix before merge. `forge/calibration.md` K12 still says `--workflow ci.yml`;** beside a project's own `ci.yml` it measures the wrong workflow. The Lead's form `[forge-]ci.yml` is used there too. The form itself is right.

## Seam and class notes

- `VALUES`: read by `project.py check` (green, 25 keys), `words.py` (`product_scope`, now `project`), `ci.py` (`code`), `secret_scan.py`. `forge/remote.json`: read by `pre-push`; its three keys are the ones written. `forge/manifest.json`: written by the build, read by the start alone.
- `ties` `boundary:` lines: the new general file is `forge/start/ci.yml`, with no name of this project.
- `similar:` and `friction:` lines of the builder were not in the dispatch, so they were not checked.

## Spot-checks

- Edge 1. Release built from d6797ef5a and started: 10 files with `--origin`, 9 without; a `ci.yml` of the project's own unchanged; both workflows there: exit 2, nothing written. Core build: `parts: none, the core alone`, adapter null. Manifest states: 10 rows green, and an empty list, a list in place of an object, a part with no files run by hand. The project's first push through the real `pre-push`: `gates: ok (6 checks)`, exit 0.
- Edge 2, `ci.py --only worklist,landing,secrets` with `GITHUB_ACTIONS=true`:

| History | Exit |
| --- | --- |
| root commit, base of zeros or empty | 0, `not judged: the first commit has no base` twice, `secrets` judged |
| second commit; its clone of depth 1, with and without a fallback; a merge; a merge of two roots | 1, both rows exit 3 |
| first push of a long history, fallback `origin/main` | 0, judged against the head's first parent |
| a base that is no commit, no fallback | 2 |
| a second root alone as the head | 0, excused |

  The last row is the residual: a root commit that is not the first one in time (main force-pushed to one new root, an orphan `release`). The spec's words are "HEAD is a commit with no parent", and git cannot tell the two apart after the old history is gone. A pull request never gets there: its base always resolves.
- Edge 5: `project.py check`, `dispatch.py form`, `git init -b main`, `serve --help` run as written.
- Edge 6: a step over its limit is red (`no end in 5 s`, row `no end`); a list without `suite` is red when tests are asked for. A row dropped from the shipped list is held by `ci.py check` at home (`retire-job:`), not by `prove`.
- Edge 7: 2944 commits since 10.12.2026, 15806 files, 162 moved: every pair of old and new path equals `git diff-tree -M --name-status`, 0 commits differ. Made by hand: a message with the marks `\x01abc\x02`, an empty message, names with tabs, a line end and braces, a binary file, a commit with no file: 7 of 7. Condition: git's default similarity, no merges.
- Positive control for "no other carrier of `ci.yml`": `git grep -n -E 'ci\.yml|all-green'` finds the critic page and the start print, which were changed.

## Probes

Clone at d6797ef5a, clean before and after; control runs green (7, 10 and 4 rows).

| Mutant | Outcome |
| --- | --- |
| `ci.py`: `first_commit(head)` dropped from the condition | killed, two rows by their own assertion |
| `forge_build.py`: `not entries or` dropped | survived: F2 |
| `start_project.py`: `or value not in held` dropped | survived: F8 |

## Trail

Read: the spec, sections 6 to 13 and N6; the recon; ROLES.md; siblings.md; TESTING.md items 5 to 7; `start_project.py`, `forge_build.py`, `ci.py`, `calibration.py` whole; `crap_ratchet.py::write_rc`; `pre-push` 30 to 300; both workflows; first-page.md; README from line 85. CI run 52321621049 on d6797ef5a: success, `suite` and the three `release-tree` rows included, so `suite` inside `prove` has now run (95 s for each full row).

New rows on the old tools: `10 failed, 41 passed`, each failure one of F1 to F4, F7, F8. `prove --no-tests` with the patch: `prove: green`. `size`, `lint`, `vulture`: exit 0; `refs: green`; `rule_cuts`: 0 cuts; `secret_scan.py --range` over the patch: 0.

Verification, after the last edit: the block below taken out of this file, `git apply` in a fresh clone at d6797ef5a, then `test_start_project.py`, `test_forge_build.py`, `test_home.py`, `test_code_key.py`: `201 passed, 1 skipped, 15 errors in 89.68s`; the 15 are the known errors of the `foreign_cwd` fixture.

replacement texts: F1 to F9 re-read; not re-read: none. Inputs traced through the changed code: 32 forms of `--origin`; a start that is fresh, cut, beside an own `ci.yml`, with `remote.json` there; 12 manifests; three matrices.

## Patch

Against d6797ef5a, LF.

```diff
diff --git a/.github/workflows/ci.yml b/.github/workflows/ci.yml
index cc0f3dd2..dfb870fc 100644
--- a/.github/workflows/ci.yml
+++ b/.github/workflows/ci.yml
@@ -3,7 +3,8 @@
 # was cancelled or was skipped while count is above 0.
 # A push runs CI only on main, release and v* tags; a pull request always. A branch
 # with no PR gets a draft PR; a PR with conflicts merges main in; by hand: gh workflow run <this file> --ref <branch>. A matrix entry
-# is a group of rows of that list (`group` key) or one ungrouped row; its flags pick the setup steps.
+# is a group of rows of that list (`group` key) or one ungrouped row; its flags pick the setup steps of
+# the matrix job, and a flag with no step there picks nothing: a toolchain that a row needs gets its own step there.
 # A new run of a pull request cancels its older run still going: re-run only the newest head, a re-run of an
 # older head cancels the newer run. The key is the PR number, not the head ref: two PRs can share a ref. Every other run
 # has a group of its own, so no later run cancels it.
diff --git a/forge/calibration.md b/forge/calibration.md
index abe7a55e..e164d00f 100644
--- a/forge/calibration.md
+++ b/forge/calibration.md
@@ -34,7 +34,7 @@ One row per check of the weekly calibration. A number that is missing here is a
 | K8 | none yet; kept because forge/COORDINATOR.md Acceptance (the border of a fix round: no new function, branch, state or write path) relies on it | new logic slips in under `fixes checked by Lead` | first catcher: the Lead by hand, the Q1-Q12 walk; weekly reading: one accept of the window whose note holds `fixes checked by Lead` or `fixes checked by Architect`, the newest one with both shas in this clone and `git merge-base --is-ancestor <reviewed> <accepted>` exit 0: `git diff <reviewed> <accepted> -- $(git log --first-parent --no-merges --name-only --format= <reviewed>..<accepted>)`, run at the root of the repository, where `<reviewed>` is the `reviewed:` sha of the critic dispatch behind the verdict file the note names (the file's head names the critic's task or the commit; that task's `dispatch` line holds the token) and `<accepted>` is the `head` in the accept line's stored witness, or, with no witness or a head that is no descendant (a witness run in another tree), the sha its note names; an empty path list is no fix diff and the next accept is taken; the fix diff adds no function, branch, state or write path; one that does is a `defect_found` against that accept; no accept with a fix round in the window, or none with both shas, is said in one line and is no finding (tool: `python -B <calibration_tool> --since <last reading> journal` prints the accepts with either form; the fix diff is read by hand) |
 | K10 | none yet; kept because every row of this file relies on it | the calibration itself is not run, so every row above is a wish | first catcher: the session start line `calibration: ...` names a calibration overdue or never run; the Lead tells the owner once per session and opens one `--for architect` record |
 | K11 | none yet; kept because forge/COORDINATOR.md Acceptance (a scout digest is accepted by its trail) relies on it | a digest with an absent or fabricated trail accepted | first catcher: the `trail` lines `forge/tools/trail.py` prints at `journal.py` return and accept, and the Lead at acceptance; weekly reading: with check 6, the scout accepts of the window whose note names no spot check are counted; each is a finding (tool: `python -B <calibration_tool> --since <last reading> journal` prints the scout-only accepts and those whose note names no spot check) |
-| K12 | none yet; kept because forge/TESTING.md rule 6 (the whole CI canon runs within one hour) relies on it | CI grows past the hour unseen | weekly reading: `gh run list --workflow ci.yml --limit 20 --json createdAt,updatedAt,conclusion`; the longest run against 60 minutes; over it is a finding (tool: none yet) |
+| K12 | none yet; kept because forge/TESTING.md rule 6 (the whole CI canon runs within one hour) relies on it | CI grows past the hour unseen | weekly reading: `gh run list --workflow [forge-]ci.yml --limit 20 --json createdAt,updatedAt,conclusion`; the longest run against 60 minutes; over it is a finding (tool: none yet) |
 | K13 | none yet; kept because forge/COORDINATOR.md Parallel writers (in the same move as a merge the merged branches and worktree folders are removed) relies on it | leftovers of merges pile up and hide live work | first catcher: the session start `worktrees:` rows; weekly reading: rows whose task is closed and whose branch is in main, and `git branch -r --merged origin/main`; each leftover is removed or named with its reason (tool: none yet) |
 | K15 | a walk over the checks made before a manual review starts | a builder claim is backed by a check that could refute it, and the critic judges that check | first catcher: the critic's Tests verdict line on a builder diff, then the Lead at acceptance (critic half); weekly: sample 5 accepted builder hand-backs and their critic verdicts in the window; a hand-back with no claimed effect, refuting check or what that check leaves unproven, or a verdict with no answer whether that check would show the effect failing, is counted; a count above 1 opens a node (tool: none yet) |
 | K17 | owner 15.12.2026 on W-573WAS: the rules for hard moments stand on a skill page nobody is made to open | the repeated-failure rule of `.claude/skills/evidence/SKILL.md` reaches the agent at its moment | first catcher: `dispatch.py new`, which prints that rule's section on each re-prepare of a task with a non-tooling reject (delivery by code); weekly: `retro.py sum --since <last reading>`, its `evidence page read` against `reject` and `retried tasks` of the same sum, read with its `not counted for <k> of <n> sessions` and `missing` lines (a session with no retro file, or whose file holds no such line, is not counted, never zero; `sum` takes the count from the retro file when the transcript is on another host); no read in two readings whose `retried tasks` is above 0 is a finding: the page's other sections do not reach their moments, and each moves to the code that sees its moment or leaves the page. What the number cannot show: an open of the page is no read of the section and no sign the rule was followed; it counts every agent of a session, subagents included, and never a `/evidence` typed by a person; with sessions not counted it covers fewer sessions than `reject` and `retried tasks` of the same sum; the retry line names the page, so an open after a re-prepare is partly the print's own effect; `reject` holds tooling rejects, which get no print; a Bash read of the page is not counted |
diff --git a/forge/docs/README.md b/forge/docs/README.md
index ab97ce1a..be1e8171 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -158,9 +158,11 @@ one version of Codex, the one it was tried on, and refuses any other.
 
 Where the forge's files already stand in a git repository, `start_project.py` writes your project's data file, its
 pages, its empty records and a CI workflow for GitHub, `.github/workflows/ci.yml`, or `forge-ci.yml` beside a `ci.yml`
-of yours; it refuses when one of the others is already there. A release of the forge brings a table of
+of yours. If your `ci.yml` has a job `all-green` too, rename that job: GitHub cannot tell two checks of one name apart.
+Make the check `all-green` required for `main` in the settings of your repository; until then a red run stops no merge.
+The command refuses when any other file it writes is already there. A release of the forge brings a table of
 secret patterns, `forge/secret-patterns.yaml`; in a copy without that file you bring it before the first commit, and the
-commit hook refuses without it. With `--origin URL` it writes
+commit hook refuses without it. With `--origin URL` the command writes
 `forge/remote.json`, which the check before a push needs; without it you write that file before the first push. The command, with your own values in place of the three here:
 `python -B forge/tools/start_project.py --session first --chat-language en --product "My product"`. The session name is
 one word of Latin letters, digits, `-` and `_`.
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 2c40c354..7a2fe160 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -85,7 +85,7 @@
 {"id": "forge/tools/project.py", "protects": "one reader and one joiner; a missing key is named, never replaced by a default.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "363 nonblank lines, one read per run.", "pays": "the author of a tool.", "detector": "the battery table of `test_project.py`, in the CI job `tests`.", "skip": "the tools import it."},
 {"id": "forge/tools/ties.py", "protects": "a general file does not name the project it lives in.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "111 nonblank lines, one read of each general file per run.", "pays": "the author who rewords or moves a line.", "detector": "the rows of `test_ties.py`, in the CI job `tests`; the critic reads the `boundary:` lines.", "skip": "the CI row `ties`."},
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
-{"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "254 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
+{"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "261 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
 {"id": "forge/secret-patterns.yaml", "protects": "no secret is committed", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "read at each commit", "pays": "whoever commits", "detector": "the commit hook refuses when it is absent", "skip": "the key `secret_patterns` names another"}
diff --git a/forge/project/mechanisms.json b/forge/project/mechanisms.json
index feb991f5..055f8c6b 100644
--- a/forge/project/mechanisms.json
+++ b/forge/project/mechanisms.json
@@ -85,6 +85,6 @@
 {"id": "forge/tools/tlc.py", "protects": "a TLC run uses the pinned release of tla2tools.jar and nothing else (its SHA-256 is checked before java starts); every main run ends clean with its listed actions fired, and every control ends in the violation of the one invariant its row names.", "origin": "none -- prediction: a jar downloaded with no pin would run unreviewed code in CI; record L-677NVY.", "cost": "136 nonblank lines (read: grep -c . forge/tools/tlc.py); one java process per row of runs.json, 25 s for the whole command on 4 cores (record L-677NVY).", "pays": "CI time.", "detector": "forge/tests/test_tlc.py in the CI tests job; a hash mismatch, a failed download, a missing java or a malformed list is exit 2, a run that ends otherwise is exit 1: both are a red tlc job.", "skip": "only the `tlc` row of forge/project/ci-jobs.json calls it; with no java it says it cannot judge and never passes."},
 {"id": "forge/tools/replay.py", "protects": "a claim of the writers model is checked against the real dispatch.py, journal.py, worklist.py and git, and a counterexample of TLC can be replayed on them by one command, judged from exit codes and raw files (record L-677NVY).", "origin": "review t-11119NVY: its E1 is invisible when read through journal.py::states, and its finding 12 names three concurrent tests that pass with the lock gone.", "cost": "841 nonblank lines (read: grep -c . forge/tools/replay.py); a trace not judged under parallel load is replayed alone once; forge/tests/test_writers_model.py, which replays the traces, each in temporary clones, took 6.7 to 7.5 s in three runs on 4 cores in the cloud session (record L-677NVY), and 64 to 66 s in two runs on the owner's Windows computer (the builder's hand-back of t-11184YTF, 27.12.2026); the CI tests job prints no time per file.", "pays": "CI time; whoever renames a wrapped function (journal.py::judge, ::append_bytes, ::take_lock, ::tag_of, worklist.py::now_ts, ::save) or changes an exit code of the three tools.", "detector": "forge/tests/test_writers_model.py::test_a_missing_protection_shows replays traces with the lock or the tag taken out and demands red, so a replayer that sees nothing is red.", "skip": "the CI tests job replays every trace of the folder; by hand on a red tlc job, on discipline: no code asks for it, no detector."},
 {"id": "forge/models/writers/joint.json", "protects": "every action, invariant and control of the writers model names the code it abstracts and the test that drives it, so a renamed or removed function, test, invariant or trace is seen.", "origin": "none -- prediction: a proof about a model alone says nothing about the code (record L-677NVY).", "cost": "60 lines of data, read by one test and by replay.py --joint.", "pays": "whoever renames a function of the protocol or changes the model edits its row; dispatch.py context lists the file as a reader of the three tools.", "detector": "forge/tests/test_writers_model.py::test_joint_file in the CI tests job; none for a row whose names exist and whose meaning is wrong: the code critic reads it.", "skip": "the CI tests job runs the test on every pull request and every push to main."},
-{"id": "forge/tools/forge_build.py", "protects": "a release holds what one commit holds, each file with digest and part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "406 nonblank lines, seconds per run", "pays": "the Lead, per release", "detector": "`test_forge_build.py`; CI `release-tree`", "skip": "a folder copied by hand: no manifest, no update"},
+{"id": "forge/tools/forge_build.py", "protects": "a release holds what one commit holds, each file with digest and part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "407 nonblank lines, seconds per run", "pays": "the Lead, per release", "detector": "`test_forge_build.py`; CI `release-tree`", "skip": "a folder copied by hand: no manifest, no update"},
 {"id": "forge/forge-build.json", "protects": "what a release adds, cuts and calls a part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "20 lines", "pays": "who adds a part", "detector": "the build refuses a broken row", "skip": "no"}
 ]}
diff --git a/forge/start/ci.yml b/forge/start/ci.yml
index d2d32f63..c538a3f8 100644
--- a/forge/start/ci.yml
+++ b/forge/start/ci.yml
@@ -3,7 +3,8 @@
 # was cancelled or was skipped while count is above 0.
 # A push runs CI only on main, release and v* tags; a pull request always. A branch
 # with no PR gets a draft PR; a PR with conflicts merges main in; by hand: gh workflow run <this file> --ref <branch>. A matrix entry
-# is a group of rows of that list (`group` key) or one ungrouped row; its flags pick the setup steps.
+# is a group of rows of that list (`group` key) or one ungrouped row; its flags pick the setup steps of
+# the matrix job, and a flag with no step there picks nothing: a toolchain that a row needs gets its own step there.
 # A new run of a pull request cancels its older run still going: re-run only the newest head, a re-run of an
 # older head cancels the newer run. The key is the PR number, not the head ref: two PRs can share a ref. Every other run
 # has a group of its own, so no later run cancels it.
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index 5878d208..25a1408b 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -308,7 +308,7 @@ CI = """import json, os, sys
 if "matrix" in sys.argv:
     print(json.dumps({"include": [{"id": name} for name in open("forge/tools/entries").read().split()]}))
 else:
-    print("not judged: a row")
+    print("not judged: a row\\n7 passed in 1 s")
     print("base", sys.argv[sys.argv.index("--base") + 1].strip("0") or "none", os.environ.get("GITHUB_ACTIONS"), *sys.argv[-1:])
 """
 STUBS = {"forge/tools/start_project.py": "", "forge/tools/probe.py": PROBE, "forge/tools/ci.py": CI,
@@ -318,9 +318,10 @@ STUBS = {"forge/tools/start_project.py": "", "forge/tools/probe.py": PROBE, "for
 # the arguments, the check's names, what is replaced in the module, exit, what the output holds
 PROVED = {
     "green": (["--no-tests"], ["probe.py"], {}, 0, ["tests not run: --no-tests", "ok git add: no output", "ok probe.py: said by prove", "prove: green", "not in the build",
-                                                    "ok quick, first commit: not judged: a row | base none true quick\n", "ok quick, second commit: "]),
+                                                    "ok quick, first commit: not judged: a row | 7 passed in 1 s | base none true quick\n", "ok quick, second commit: "]),
     "a red check": (["--no-tests"], ["red.py", "probe.py"], {}, 1, ["red red.py: exit 1\nline 10\n", "ok probe.py", "prove: red: red.py\n"]),
     "with tests": ([], ["probe.py"], {}, 0, ["ok suite, first commit: ", "prove: green"]),
+    "nothing but the suite": (["--no-tests"], ["probe.py"], {"entries": "suite"}, 1, ["red the entries of ci.py matrix: suite\n"]),
     "no suite entry": ([], ["probe.py"], {"entries": "quick"}, 1, ["red the entries of ci.py matrix: quick\n"]),
     "no end": (["--no-tests"], ["slow.py", "probe.py"], {"CAP_S": 5}, 1, ["red slow.py: no end in 5 s", "ok probe.py"]),
     "nothing starts": (["--no-tests"], ["probe.py"], {"PYTHON": "no-such-python"}, 1,
diff --git a/forge/tests/test_start_project.py b/forge/tests/test_start_project.py
index 5cb948d4..5c6a2a80 100644
--- a/forge/tests/test_start_project.py
+++ b/forge/tests/test_start_project.py
@@ -119,7 +119,7 @@ def test_a_run_cut_at_each_write_names_what_stands(tmp_path, capsys, monkeypatch
         NINE[n], ", ".join(NINE[:n]) or "none", NINE[n]) in out
     monkeypatch.setattr(words, "create_empty", real)
     assert start(root) == (2 if n else 0)
-    assert n in (0, 8) or "%d of 9 targets exist: " % n in capsys.readouterr().out  # after ci.yml the next run goes beside it
+    assert not n or "%d of 9 targets exist: %s\n" % (n, ", ".join(NINE[:n])) in capsys.readouterr().out
 
 
 def test_a_file_another_run_made_is_not_named_for_removal(tmp_path, capsys, monkeypatch):  # expected from: section 2.3 (two runs at once)
@@ -195,16 +195,21 @@ def test_a_workflow_of_the_projects_own(tmp_path, capsys):
     root = new_repo(tmp_path / "r")
     (root / ".github/workflows").mkdir(parents=True)
     (root / WORKFLOW).write_bytes(b"mine")
+    (root / "forge").mkdir()
+    (root / "forge/remote.json").write_bytes(b"{}")  # brought by hand: nobody is told to write it
     assert start(root) == 0 and (root / WORKFLOW).read_bytes() == b"mine"
     with open(SHIPPED, "rb") as fh:
         assert (root / BESIDE).read_bytes() == fh.read()
-    assert capsys.readouterr().out.count("the forge's workflow is " + BESIDE) == 1
+    out = capsys.readouterr().out
+    assert out.count("the forge's workflow is %s; if yours has a job all-green too, rename" % BESIDE) == 1 and "with the keys origin" not in out, out
 
 
 # expected from: section 7, `--origin`, and the three keys `pre-push` requires (the row forge/remote.json)
 @pytest.mark.parametrize("origin, ok", [
     ("https://github.com/me/bread.git", True), ("git@github.com:me/bread.git", True), ("ssh://git@host:22/me/bread", True),
     ("https://me:s3cret@github.com/me/bread", False), ("https://me:12/s3cret@host/bread", False), ("HTTPS://s3cret@host/bread", False), ("", False),
+    ("https://h.io/me/bread?access_token=s3cret", False), ("https://h.io/bread#s3cret", False), ("https://s3cret%40h.io/me/bread", False),
+    ("git@https://me:s3cret@h.io/bread", False), ("git+https://s3cret@h.io/bread", False), ("https://h.io/my%20shop/bread", True),
     ("https://github.com", False), ("bread", False), (None, True)])
 def test_origin(tmp_path, capsys, origin, ok):
     root = new_repo(tmp_path / "r")
@@ -237,6 +242,8 @@ def manifest(**changes):
     (b"parts", [], 2, "take the release again", None),
     (manifest(schema="forge-manifest/2"), [], 2, "take the release again", None),
     (manifest(parts=[dict(PARTS[0], keys={"oven": "forge/api.md"})]), [], 2, "take the release again", None),
+    (manifest(parts=[dict(PARTS[0], keys={"calibration_tool": "forge/a.py"})]), [], 2, "take the release again", None),
+    (manifest(parts=[dict(PARTS[0], keys={"chat_language": "forge/api.md"})]), [], 2, "take the release again", None),
 ])
 def test_the_manifest(tmp_path, capsys, raw, gone, code, said, adapter):
     root = new_repo(tmp_path / "r")
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index ae264256..c42f7021 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -24,6 +24,7 @@ import factory_build as fb
 import product_docs
 import project
 import ratchets
+import start_project
 import ties
 
 sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "hooks"))
@@ -77,9 +78,9 @@ def data_fault(data):
     for part in data["parts"]:
         if part["id"] in ("core", "page") or not part["files"]:
             return "part %s: the word is taken, or the part has no files" % part["id"]
-        for key, value in part["keys"].items():
-            if key not in project.KEYS or value not in part["files"]:
-                return "part %s: key %s is no key of the data file with a file of the part" % (part["id"], fb.shown(key))
+        fault = start_project.key_fault(part, part["files"])
+        if fault:
+            return fault
     return None
 
 
@@ -378,10 +379,10 @@ def fault_of(argv, folder, env, log):
 
 def step(name, argv, folder, env, log, red):
     """Run one step and say it; returns its lines. A red one is added to `red` with its last 60 lines; a green one shows its
-    last line, and above it each line that says a row was not judged or not run."""
+    last line, and above it each line that says a row was not judged or not run, and the counts of pytest."""
     why = fault_of(argv, folder, env, log)
     said = log.read_bytes().decode("utf-8", "replace").splitlines()
-    kept = [line for line in said[:-1] if line.startswith(("not judged", "not run"))] + said[-1:]
+    kept = [line for line in said[:-1] if re.match(r"not judged|not run|[0-9]+ passed", line)] + said[-1:]
     print("red %s: %s" % (name, why) if why else "ok %s: %s" % (name, " | ".join(kept) or "no output"), flush=True)
     if why:
         red.append(name)
@@ -399,7 +400,7 @@ def ci_rows(folder, env, log, tests, red):
         entries = [entry["id"] for entry in json.loads([line for line in listed if line.startswith("{")][-1])["include"]]
     except (ValueError, LookupError, TypeError):
         entries = []
-    if not entries or tests and SUITE not in entries:  # nothing ran is no green
+    if set(entries) <= {SUITE} or tests and SUITE not in entries:  # nothing ran is no green
         red.append("the entries of ci.py matrix")
         print("red the entries of ci.py matrix: %s" % (", ".join(entries) or "none"), flush=True)
     base = "0" * 40  # what a first push gives
diff --git a/forge/tools/start_project.py b/forge/tools/start_project.py
index 6bcbab93..e7124bc5 100644
--- a/forge/tools/start_project.py
+++ b/forge/tools/start_project.py
@@ -21,10 +21,11 @@ FOLDERS = ("forge", "forge/project", "logs/journal", ".github/workflows")
 WORKFLOW, BESIDE = ".github/workflows/ci.yml", ".github/workflows/forge-ci.yml"
 REMOTE, MANIFEST, VERSION = "forge/remote.json", "forge/manifest.json", "forge/VERSION"
 SHIPPED = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "start", "ci.yml")
-# `git@host:path`, or a URL with a repository path: no user name in http, where a token may stand for one, and none with a
-# colon elsewhere; its port is digits and its path holds no `@`, so a password that holds a `/` does not pass as a port and a path
-ORIGIN = re.compile(r"[^/@:\s]+@[^/@:\s]+:\S+|(?i:file://(?=/)|(?:https?://|(?!https?:)[A-Za-z][A-Za-z0-9+.-]*://(?:[^/@:\s]*@)?)"
-                    r"(?:\[[0-9A-Fa-f:.]+\]|[^/@:\s\[\]]+)(?::[0-9]+)?)/+[^/\s@][^\s@]*")
+# `git@host:path`, or a URL with a repository path. A user name stands before `host:path` and in ssh alone: elsewhere a token may
+# stand for one. No query and no fragment, no `%` before the path, digits for a port and no `@` in a path: a secret stands there too
+ORIGIN = re.compile(r"[^/@:\s%?#]+@(?:\[[0-9A-Fa-f:.]+\]|[^/@:\s%?#]+):(?!//)[^\s@?#]+"
+                    r"|(?i:file://(?=/)|(?:ssh://(?:[^/@:\s%?#]+@)?|[a-z][a-z0-9+.-]*://)"
+                    r"(?:\[[0-9a-f:.]+\]|[^/@:\s\[\]%?#]+)(?::[0-9]+)?)/+[^/\s@?#][^\s@?#]*")
 FILE_ROW = lambda row: (project._path(row.get("path")) or project._word(row.get("part"))) if isinstance(row, dict) else "must be an object"
 PARTS = project._list(project._row(id=project._word, gives=project._text,
                                    keys=lambda v: "" if isinstance(v, dict) else "must be an object"), project._by_id)
@@ -129,10 +130,21 @@ def root_problem(root):
     return None
 
 
-def targets_of(root, origin):
-    """The targets of this call: the workflow goes beside a ci.yml that stands, which is the project's own."""
-    workflow = BESIDE if os.path.lexists(os.path.join(root, WORKFLOW)) else WORKFLOW
-    return (*TARGETS[:-1], workflow, *([] if origin is None else [REMOTE]), TARGETS[-1])
+def text_at(path):
+    """The text of a file as its bytes give it, or None when it cannot be read."""
+    try:
+        with open(path, "rb") as fh:
+            return fh.read().decode("utf-8")
+    except (OSError, UnicodeDecodeError):
+        return None
+
+
+def targets_of(root, origin, workflow):
+    """The targets of this call: the workflow goes beside a ci.yml that stands, which is the project's own. One with the
+    forge's very text is not: a start cut half-way left it, and two such workflows cancel each other's runs."""
+    standing = os.path.join(root, WORKFLOW)
+    beside = os.path.lexists(standing) and text_at(standing) != workflow
+    return (*TARGETS[:-1], BESIDE if beside else WORKFLOW, *([] if origin is None else [REMOTE]), TARGETS[-1])
 
 
 def look_problem(root, targets):
@@ -148,15 +160,21 @@ def look_problem(root, targets):
     return "\n".join(lines)
 
 
+def key_fault(part, held):
+    """Why a key of a part cannot be set, or "": it is a key of the data file, and its value a file of the part."""
+    for key, value in part["keys"].items():
+        if key not in project.KEYS or value not in held or project.KEYS[key][0](value):
+            return "part %s: key %s is no key of the data file with a file of the part" % (part["id"], " ".join(key.split()))
+    return ""
+
+
 def manifest_fault(doc):
     """Why the release's manifest cannot be trusted, or ""."""
     if not isinstance(doc, dict) or doc.get("schema") != "forge-manifest/1":
         return "not an object of the schema forge-manifest/1"
     fault = PARTS(doc.get("parts")) or project._list(FILE_ROW)(doc.get("files"))
     for part in [] if fault else doc["parts"]:
-        held = [row["path"] for row in doc["files"] if row["part"] == part["id"]]
-        if any(key not in project.KEYS or value not in held for key, value in part["keys"].items()):
-            fault = "part %s: a key is no key of the data file with a file of the part" % part["id"]
+        fault = fault or key_fault(part, [row["path"] for row in doc["files"] if row["part"] == part["id"]])
     return fault
 
 
@@ -186,15 +204,6 @@ def parts_of(root):
     return keys, ["parts: " + said, *broken], None
 
 
-def shipped_workflow():
-    """(the text of the workflow the release carries, the problem)."""
-    try:
-        with open(SHIPPED, "rb") as fh:
-            return fh.read().decode("utf-8"), None
-    except (OSError, UnicodeDecodeError) as exc:
-        return None, "forge/start/ci.yml cannot be read (%s); door: take the release again" % type(exc).__name__
-
-
 def judge(a, root):
     """(session, problems, found): every problem of the call at once; an absent folder gets no root or target check.
     found: what the writing needs, read here once."""
@@ -209,12 +218,13 @@ def judge(a, root):
     if not (a.product.strip() and a.product.isprintable()):
         problems.append("--product: must be a printable text that is not blank")
     if a.origin is not None and not (a.origin.isprintable() and ORIGIN.fullmatch(a.origin)):  # never printed: it may hold a password
-        problems.append("--origin: must be a URL of a repository or git@host:path, with no password or token in it, and in http no user name")
+        problems.append("--origin: must be a URL of a repository or git@host:path, with no password or token in it, no query, and in http no user name")
     if not os.path.isdir(root):  # a mistyped path never becomes a tree
         return session, problems + ["%s is no folder" % root], None
-    workflow, lost = shipped_workflow()
+    workflow = text_at(SHIPPED)
+    lost = None if workflow else "forge/start/ci.yml is empty or cannot be read; door: take the release again"
     keys, lines, broken = parts_of(root)
-    targets = targets_of(root, a.origin)
+    targets = targets_of(root, a.origin, workflow)
     found = {"targets": targets, "workflow": workflow, "keys": keys, "lines": lines}
     return session, problems + [p for p in (root_problem(root), look_problem(root, targets), lost, broken) if p], found
 
@@ -258,18 +268,16 @@ def closing(root, a, session, found):
     targets = found["targets"]
     branch = journal.git_text(root, ["symbolic-ref", "--short", "-q", "HEAD"], ok=(0, 1))[0]  # None: git cannot say
     trunk = ["the forge reads `main` as the trunk; if yours has another name: git branch -m <your trunk> main"] if (branch or "").strip() not in ("", "main") else []
-    beside = ["%s stands already, it is yours and is not touched: the forge's workflow is %s" % (WORKFLOW, BESIDE)] if BESIDE in targets else []
+    beside = ["%s stands already, it is yours and is not touched: the forge's workflow is %s; if yours has a job all-green too, "
+              "rename that job: GitHub cannot tell two checks of one name apart" % (WORKFLOW, BESIDE)] if BESIDE in targets else []
     table = VALUES["secret_patterns"]
     bring = [] if os.path.isfile(os.path.join(root, table)) else ["before the first commit: bring %s; the commit hook refuses without it" % table]
-    remote = [] if a.origin is not None else [
+    remote = [] if os.path.isfile(os.path.join(root, REMOTE)) else [
         "before the first push: write %s with the keys origin (your repository's URL), measure_cleared (null) and old_roots ([]); "
         "the push hook refuses without it (--origin URL at the start writes it)" % REMOTE]
-    try:
-        with open(os.path.join(root, VERSION), encoding="utf-8", errors="replace") as fh:
-            version = ["forge version %s" % fh.read().strip()]
-    except OSError:
-        version = []
-    return ["started in %s: %d files" % (root, len(targets)), *("  " + rel for rel in targets), *beside, *version, *found["lines"],
+    version = text_at(os.path.join(root, VERSION))
+    return ["started in %s: %d files" % (root, len(targets)), *("  " + rel for rel in targets), *beside, *(["forge version " + version.strip()] if version else []),
+            *found["lines"],
             *trunk,
             "now: python -B forge/tools/project.py check",
             "then: replace the lines in angle brackets in forge/BOOT.md and the pages of forge/project/",
@@ -277,6 +285,7 @@ def closing(root, a, session, found):
             "git runs the forge's commit and push checks, the secret check among them, from the first session start on, "
             "which sets core.hooksPath when it is unset; a commit made before it is not checked",
             *remote,
+            "if the project is on GitHub: make the check all-green required for main in the repository's settings; until then a red run stops no merge",
             "first task: python -B forge/tools/dispatch.py new --session %s ... (python -B forge/tools/dispatch.py form)" % session]
 
 
```
