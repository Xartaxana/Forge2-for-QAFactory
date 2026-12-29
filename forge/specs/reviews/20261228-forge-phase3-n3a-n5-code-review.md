# Code review: phase 3, N3a and N5 (t-11447ZSB)

Reviewed: `C:/QAFactory/forge2-wt/ph3` at b1194c22d.

t-11440ZSB: blocker -- 1 (a project's file replaced unnamed) and 2 (CI red)
failure_class: spec (section 8 calls a path clean by `git diff` alone); 2 is capability
t-11441ZSB: blocker -- 3 and 4: a project's cut told as the release's, and the reverse
failure_class: spec (section 7, `brought` and the fallback of `rows`, both built as written)
54037b459 (`_bounds`): fit -- the same three expressions, `line.strip()` handed in

The patch below mends 1 to 6; with it both nodes are fit. 7 and 8 are the Lead's.
class completeness: index flags, disk, path length; excused line, id, ceiling, row, digest, version; the neighbour left is named at 4

## Edges

1 writes nothing: fit -- 31 project states, every byte and mtime of the project and its `.git` equal after the run, a stale index too; the release's compared in one state
2 F1 to F15, versions: fit -- each row is in `test_files` or `test_versions` with one outcome; own runs of F1, F3, F6 to F9, F11, F13 agree. An update that brings nothing for a page says so by the page's count line
3 refusals: fit_with_fixes -- 1, 5. Exit, name and door agree elsewhere. A detached head's line belongs to N3b
4 plan code: fit -- equal on two runs and in six harmless states, another for a kept clash, a release file, a project page, a start option. An edit of a kept tool leaves it as section 2 step 8 says: nothing written changes
5 hostile paths: fit_with_fixes -- 1, 5. Junction, case of a folder, folder for file, file for folder, ignored, exclude, conflict, intent-to-add, sub-folder, `.git`, linked worktree: right
6 a range with an update: fit_with_fixes -- 3, 4. The release alone (rule cut, ceiling raised, CI row dropped, key of rule-cuts changed): rule_cuts, size_ratchet and ci check exit 0; a rule cut or a ceiling raised beside it: exit 1
7 escape: fit -- general table edited; that and the version edited; the table edited beside a true update: exit 1 each. Version and digests forged together pass, as section 1 admits
8 no update: fit -- tools of 39a3acd1f and of its parent over this repository, base 350cfb7dd: rule_cuts, size_ratchet and refs equal byte for byte; `ci.py check` exit 0
9 ceilings: fit_with_fixes -- 4. Unknown key and wrong numbers exit 2, a raise asks, a lowering does not
10 size: fit_with_fixes -- 6, and the account below

## Findings

1. **High, blocks. `install.py::dirty_faults`.** A path hidden from git passes as clean.
 - Own `CLAUDE.md` committed, `--skip-worktree` (a sparse checkout), absent on disk; install -> exit 0, `new: ... CLAUDE.md`, a plan code. The writer would put the forge's page in its place, unnamed (U1).
 - `--assume-unchanged` and an edited page -> `joined`, exit 0; the undo `git restore --source=HEAD` would lose the edit (U5).
 - `core.longpaths` in git, none in the system, root of 212 characters -> `deleted by you, not brought back: forge/mods/cost-band/.claude-plugin/plugin.json`, though it stands.
 - Fix: `ls-files -v`; another tag than `H`, or a tracked path that is not found, is refused.
2. **High, blocks. CI.** Run 52370767404 on b1194c22d: `crap` red, `install.py::hook_lines crap 30.52 (complexity 9, coverage 35.7%)`; all else green, 5003 tests passed. No test release holds a hook page. Fix: `test_notes` brings one hook. The new number is not measured here; N2b rewrites the function.
3. **High, blocks. `rule_cuts.py::release_cuts`.** The question on the whole rule set: yes, a real loss hides. The project had moved a rule from `CLAUDE.md` to `forge/project/COORDINATOR.md`; the release drops it; the project deletes its own copy in the update's commit -> exit 0, `by the release: 1 lines`. The same deletion with no update -> exit 1. Fix: a line stays excused over the whole set (moves between pages still pass), but no more often than it left the project's copy of the page the release cut it from; an id likewise.
4. **Medium, blocks. `project.py::rows`.** The project gave `rules_coordinator` a ceiling; the release drops that row and raises `rules_worker`. The plan refuses, its door says to take the ceiling out and commit. Then update, both commits in one pull request -> size_ratchet exit 1 and asks the owner's word for the release's raise and for its dropped row (U7). Fix: at the base a ceiling over a row the release dropped goes with it; the same range then exits 0. Neighbour, not patched: a twin's own row the release took over still falls back, so another raise in that table asks. There the project's number may truly change: the Lead decides, executor N6.
5. **Medium, fix before merge. `install.py::case_faults`.** Root of 232 characters -> traceback (`FileNotFoundError` of `os.listdir`), no door. Fix: `main` turns any `OSError` into exit 2 with a door; the handler in `read_file` goes.
6. **Low, fix before merge.** The cuts of edge 10; five rows of `test_refused` that repeat the reader's own: `manifest-no-key`, `-null`, `-wrong-type`, `-twice`, `-extra-key` (test_install.py:310-314) against test_start_project.py:276, 277, 292 and test_project.py:249-252. `manifest-empty` and `manifest-cut` keep the door.
7. **Medium, spec, does not block these nodes.** Section 7: "The plan measures the byte rows ... `rules_worker: 51200 of 50000`"; section 2: `let the sessions open here finish first`. Neither is in `install.py` (grep `ceiling|finish first`: 0; control, `ceiling` in size_ratchet.py: 15). N5 has the section but not the file. Executor: N3b.
8. **Low, the Lead's.** `forge/TESTING.md` item 5 gives a new test file 10 s. Here: 74 rows 52 s, after the cut 71 rows 60 s on a busier machine. CI prints no time per file; measure there before N3b adds rows.

## Edge 10

708 lines: read 140, judge 215, start, stores, tables and places 150, print 100, plan and call 55, the rest head and blanks (rounded by eye). The 150 of the plan left out section 8 and step 7, which section 12 gives to N3b and this node built, and the printed texts. So N3b's 110 should shrink.
Written twice, cut: the walk over a path's folders (links, case); the set of touched paths, built again though `rows` holds it; a row of the data file nobody read; a side road for a file moved to another part. 708 -> 696 with fixes 1 and 5 inside. What is left is a printed outcome or a refusal of the spec; a deeper cut changes one. `check_join`'s JSON half and `hook_lines` go with N2b.
Outcomes: the 31 states before and after the patch differ in the four states of finding 1 and the wording of that one refusal; the plan code of the clean update is equal.
Tests' time: each row copies a repository, reads every byte twice and starts several processes of git at about 70 ms each; 164 s against my 52 s is the machine's load.

## Questions

Q1 fit_with_fixes -- 7. Q2 fit -- unreadable manifest excuses nothing. Q3 fit -- optional arguments, old calls unchanged. Q4 -- 4's neighbour
Tests (Q5): fit_with_fixes -- 6, 8; three mutants killed; new rows red before: 4 of 4 (`told-not-to-look`, `sparse`, the moved rule, the dropped ceiling); the hook row is for coverage, green before
DUPLICATION (Q6): fit_with_fixes -- 6. The marker is looked for in three places (`forge_build.py:222`, `ties.py:39`, `install.py::head_of`) with three contracts (exactly once; text; first or whole): left
CODE QUALITY (Q7): fit_with_fixes -- 5, 6; no function over 60 lines
Q8 fit -- LF. Q9: no ratchet row raised. Q10, Q11: no `factory/` file in the diff, no role's judgment moved. Q12 fit -- the manifest has one reader, `release_manifest.read`; install, start, project and rule_cuts go through it
`docs: none`: right, the page is N6's
replacement texts: the patch, re-read; its code run on the states above; not re-read: none. Sections 7 and 8 of the spec need the sense of 1, 3 and 4: the Lead's

## Trail

- Read whole: install.py, release_manifest.py, project.py from `TABLES` on, rule_cuts.py, page_merge.py, start_project.py, the diffs of N5 and 54037b459, test_install.py; spec whole.
- Release: `forge_build.py build` from a clone at b1194c22d, 157 files; updates made by script, the writer imitated from `rows_of`.
- Control, clean clone at b1194c22d: `test_plan_code`, `test_an_update`: 10 passed. The unmutated `test_project.py` rows: CI alone.
- `mutate_once.py`, three: clashes out of the plan code -> `outcome: killed`; `listed_bytes` out of `delivered` -> `outcome: killed`; a page with no delivered text not left out -> `outcome: killed`. Tree clean after.
- With the patch: test_install 71 passed; test_rule_cuts whole, passed; `test_project`, `test_budgets` with `-k "update or brings or size"`: 64 passed; lint, vulture, clone ratchets exit 0. Not run: crap, the five other files of N5 whole.
- `git apply --check` on b1194c22d: ok, no CR. ph3 untouched, status empty.
- Not judged: Linux and macOS, a real writer, a host's reload.

## Patch

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 824844434..f644333df 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -46,7 +46,7 @@
 {"id": "forge/tools/ratchets.py", "protects": "the one module of every list tool: finding lines, exit precedence, base and raise lines, one id surface, and the strict UTF-8 reader that refuses a BOM (commits fb2de06, 6fd305a, 3f160a1).", "origin": "t-2128 review H3 (a tool path a%20b.py hid beside a b.py), t-2137 verdict F1-F3, t-2123 critic finding 16 (a third UTF-8 reader) (commits 6fd305a, fb2de06, 3f160a1).", "cost": "550 nonblank lines of code; +10 lines and one test of 4 rows for the id surface (commit 6fd305a).", "pays": "CI, through test_ratchets (commit fb2de06); one reader instead of two (commit 3f160a1).", "detector": "none -- no calibration row reads the shared ratchet module; a hole in it shows only as a wrong verdict of a list tool.", "skip": "every list tool (universality, crap, lint, clone) and carry, refs, rule_cuts and size_ratchet import it, so no ratchet job runs without it (read: forge/tools/ratchets.py)."},
 {"id": "forge/tools/refs.py", "protects": "references by key: card ids, `plan <h>` keys and L-n resolve exactly once, no line reference is new, every code file names its card (commits 7e44227, 0b70312).", "origin": "RELATED_WORK section 8 item 4, 113 line references measured; critic t-2104 verdict F1-F10 (commits 7e44227, 0b70312).", "cost": "one CI job of about 5 s, about 450 lines of code at the first build, 589 nonblank now (commits 7e44227, 0b70312).", "pays": "when a cited key or card line goes stale it is found, the cost of B20's one allow-list rule (commits 7e44227, 0b70312).", "detector": "none -- no calibration row reads refs.py; its job's own red is its enforcement, not a detector of the rules it scans being weakened.", "skip": "the `refs` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::refs)."},
 {"id": "forge/tools/retro.py", "protects": "what got in the agents' way in a session is counted by code from the journal and reasoned by the Lead, so it reaches a fix (card B9); the reads of the evidence page are counted from the transcripts for calibration check K17 (t-10313WAS); a git hook's refusal is counted from the session's own journal, a line of the frozen git-hooks.jsonl with no session key is printed apart as shared (L-650BVV, t-11082RIL); the destructive commands a session ran where no hook stands (a linked worktree, a clone, a plain folder) are counted from its transcripts, so work git cannot show as lost is asked about (L-677NCK).", "origin": "the owner's word of 25.11.2026 21:22, plan record, in calibration.md row B9 (calibration.md check B9).", "cost": "996 nonblank lines of code; the Lead writes a reason per non-zero counter before session_end (read: forge/COORDINATOR.md Journal, sessions and retro); one reason line per session with a non-zero destructive count, and the time of reading each shell command of the transcripts.", "pays": "the Lead at each session end, and the weekly reading of the counters (calibration.md check B9).", "detector": "calibration check B9: the weekly `retro.py sum --since <last reading>` with the reasons read and `retro.py missing` counted (calibration.md check B9); the evidence-page count is read by calibration check K17; the destructive-commands total, its reasons and one session's search for a missed command are read by calibration check B9.", "skip": "the Lead runs `retro.py write` before session_end by the COORDINATOR rule, on discipline alone -- `retro.py missing` counted at calibration check B9 (read: forge/COORDINATOR.md)."},
-{"id": "forge/tools/rule_cuts.py", "protects": "a range whose rule text loses a sentence or a carry id needs a commit line naming the cut and a live owner word (card B22).", "origin": "card B22 (t-2075), the rule-cut gate F19; closed holes in the gate in commit 127e5b2 (commit 09e8667).", "cost": "393 nonblank lines of code; one comparison of the rule set at the base and at HEAD per `rule-cuts` run (read: forge/tools/rule_cuts.py).", "pays": "CI time of the `rule-cuts` job, and the role that cuts a rule, who writes the commit line (read: forge/ci-jobs.json::rule-cuts).", "detector": "none -- no calibration row reads rule cuts; a cut under a changed globs list is caught by the tool's own unrecorded-config line, not by a detector.", "skip": "the `rule-cuts` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::rule-cuts)."},
+{"id": "forge/tools/rule_cuts.py", "protects": "a range whose rule text loses a sentence or a carry id needs a commit line naming the cut and a live owner word (card B22).", "origin": "card B22 (t-2075), the rule-cut gate F19; closed holes in the gate in commit 127e5b2 (commit 09e8667).", "cost": "402 nonblank lines of code; one comparison of the rule set at the base and at HEAD per `rule-cuts` run (read: forge/tools/rule_cuts.py).", "pays": "CI time of the `rule-cuts` job, and the role that cuts a rule, who writes the commit line (read: forge/ci-jobs.json::rule-cuts).", "detector": "none -- no calibration row reads rule cuts; a cut under a changed globs list is caught by the tool's own unrecorded-config line, not by a detector.", "skip": "the `rule-cuts` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::rule-cuts)."},
 {"id": "forge/tools/size_ratchet.py", "protects": "the cost rule: every mechanism item has a complete row in forge/mechanisms.json, and every budget ceiling of forge/budgets.json holds or is raised with a raise line (commits bc50c23, eb1f26a, 89c7fea).", "origin": "card B16 and the owner's word W-285; the rule was skipped before 89c7fea and gate rows and command ids were misread before f0ed319 (commits 89c7fea, f0ed319, bc50c23).", "cost": "188 nonblank lines, 12196 bytes per source file. One pass in its CI job.", "pays": "CI, and the role that adds a mechanism and writes its row (commits eb1f26a, bc50c23).", "detector": "calibration check 8: the weekly reading of every mechanism added in the window against the answers, with the `mechanism rows:` count (calibration.md check 8).", "skip": "the `size` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::size)."},
 {"id": "forge/tools/snapshot.py", "protects": "a state snapshot of open tasks, the last 20 journal lines, git status and the branch is written before a compaction, and it never refuses (card C1-4).", "origin": "card C1-4 key K5 and B7: an empty journal still yields a snapshot; no run or case named in the commit message (commit 7fc9068).", "cost": "112 nonblank lines of code; one file under logs/journal/snapshots per compaction (read: forge/tools/snapshot.py).", "pays": "the Lead, who reads the snapshot after a compaction (read: forge/hooks/session_start.py).", "detector": "none -- no calibration row reads snapshots; a failed snapshot.py shows as a text line in the hook's why, not as a registered check.", "skip": "the PreCompact hook runs pre_compact.py, which runs snapshot.py before every compaction; a failure or a timeout is written to the journal and the compaction goes on (read: forge/hooks/pre_compact.py::snapshot)."},
 {"id": "forge/tools/trim.py", "protects": "run output is cut to its last N lines plus the lines a --keep pattern matches before it enters a context, with a marker that says what was dropped (card C1-4).", "origin": "card C1-4 only, no run or case named: key K4 (1000 lines trimmed to a marker and 30) is the card's test key, not a case (card C1-4).", "cost": "93 nonblank lines of code; one pass over the text per use (read: forge/tools/trim.py).", "pays": "the worker that pipes output through it; the context it keeps free (read: CLAUDE.md Worker duties).", "detector": "none -- calibration check K5 reads only the count of DoD runs, not whether a worker trimmed its output (calibration.md check K5).", "skip": "on discipline alone -- no hook or job calls trim.py; CLAUDE.md Worker duties tells a worker to pipe a red CI run through it, with no detector registered (read: CLAUDE.md Worker duties)."},
@@ -82,12 +82,12 @@
 {"id": "forge/project/refs.json", "protects": "the exceptions of the reference check that rest on this project's files and records stand apart, so the forge's list is not stale in another project.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per run of refs.py.", "pays": "the author who adds an `allow` row and picks the half.", "detector": "a lost row turns the finding it covered red in the CI row `refs`; a row that covers nothing is `stale` there.", "skip": "`project.rows` joins both halves; an unreadable half is exit 2."},
 {"id": "forge/project/rule-cuts.json", "protects": "the project's own rule files are watched by the cut gate, and the words that never confirm a cut here are listed.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per run of rule_cuts.py and carry.py.", "pays": "the role that adds a rule file of the project.", "detector": "`rule_cuts.py` is red on a changed list `files` with no `ratchet-raise:` line (CI row `rule-cuts`).", "skip": "`project.rows` joins both halves; an unreadable half is exit 2."},
 {"id": "forge/project/carriers.json", "protects": "the end-of-session checklist also names the places this project alone keeps.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "one more file read per session start and per snapshot.", "pays": "the Lead, who reads each row.", "detector": "forge/tests/test_home.py::test_each_half_holds_its_own_rows goes red when the project's row is gone.", "skip": "`snapshot.py` joins both halves; an unreadable half prints `malformed` and names the file."},
-{"id": "forge/tools/project.py", "protects": "one reader and one joiner; a missing key is named, never replaced by a default.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "448 nonblank lines, one read per run.", "pays": "the author of a tool.", "detector": "the battery table of `test_project.py`, in the CI job `tests`.", "skip": "the tools import it."},
+{"id": "forge/tools/project.py", "protects": "one reader and one joiner; a missing key is named, never replaced by a default.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "452 nonblank lines, one read per run.", "pays": "the author of a tool.", "detector": "the battery table of `test_project.py`, in the CI job `tests`.", "skip": "the tools import it."},
 {"id": "forge/tools/ties.py", "protects": "a general file does not name the project it lives in.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "111 nonblank lines, one read of each general file per run.", "pays": "the author who rewords or moves a line.", "detector": "the rows of `test_ties.py`, in the CI job `tests`; the critic reads the `boundary:` lines.", "skip": "the CI row `ties`."},
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "256 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "608 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "594 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "175 nonblank lines, 15 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
diff --git a/forge/tests/test_budgets.py b/forge/tests/test_budgets.py
index aeddfc1d4..648cb7321 100644
--- a/forge/tests/test_budgets.py
+++ b/forge/tests/test_budgets.py
@@ -328,6 +328,8 @@ RAISE = "ratchet-raise: budgets.json rules_worker -- W-1"
     ({}, {**UP, TW: '{"ceilings": {"rules_worker": 300}}'}, RAISE, 0, 0, "ceiling 300"),
     ({}, {**UP, TW: '{"ceilings": {"rules_worker": 150}}'}, "m", 0, 0, "ceiling 150"),  # a lowering asks nothing
     ({}, {**UP, CI_TW: "[]"}, "m", 0, 1, "built row absent"),
+    ({**release("1.0.0", limits(100, **MINE), jobs("size", "old")), TW: '{"ceilings": {"mine": 2}}'}, {**UP, TW: '{"rows": {}}'}, "m", 0, 0,
+     "ceiling 200"),  # the release drops a row the project had given room, and raises another
     ({}, {GEN: limits(200), MF: manifest_of("1.0.0", {GEN: limits(200), CI_GEN: jobs("size", "old")})}, "m", 1, 0, "ceiling 100 -> 200"),
     ({}, {CI_GEN: jobs("size")}, "m", 0, 1, "built row absent"),
     ({MF: None}, release("1.0.0", limits(200), jobs("size", "old")), "m", 1, 0, "ceiling 100 -> 200"),
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 0e6352cea..c556bc22d 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -307,11 +307,6 @@ REFUSED = [  # (act, exit, what the output says)
         '"forge_home": false', '"forge_home": true').encode()), 1, "the forge's home"),
     ("manifest-empty", manifest(lambda raw: b""), 2, "empty; door: git restore"),
     ("manifest-cut", manifest(lambda raw: raw[:40]), 2, "door: git restore"),
-    ("manifest-no-key", manifest(lambda raw: raw.replace(b'"version"', b'"v"')), 2, "version: must be"),
-    ("manifest-null", manifest(lambda raw: raw.replace(b'"version": "1.0.0"', b'"version": null')), 2, "version: must be"),
-    ("manifest-wrong-type", manifest(lambda raw: raw.replace(b'"parts": []', b'"parts": 1')), 2, "parts:"),
-    ("manifest-twice", manifest(lambda raw: raw.replace(b'"parts": []', b'"parts": [], "parts": []')), 2, "stands twice"),
-    ("manifest-extra-key", manifest(lambda raw: raw.replace(b'"parts": []', b'"parts": [], "more": 1')), 0, "plan code"),
     ("hand-copy", both(lambda w: put(w["p"], rm.MANIFEST, None), committed("forge/t", MINE)), 1,
      "its edits cannot be told from its text: CLAUDE.md, forge/CHANGELOG.md, forge/t;"),
     ("hand-copy-no-data", both(fresh, committed("forge/t", MINE)), 1, "door: give the call"),
@@ -328,6 +323,10 @@ REFUSED = [  # (act, exit, what the output says)
     ("staged", staged, 1, "untracked or ignored: forge/t;"),
     ("untracked-new", edit("p", "forge/new", NEW), 1, "untracked or ignored: forge/new;"),
     ("ignored", both(committed(".git/info/exclude", b"forge/new\n"), edit("p", "forge/new", NEW)), 1, "ignored: forge/new;"),
+    ("told-not-to-look", both(lambda w: git(w["p"], "update-index", "--assume-unchanged", PAGE), edit("p", PAGE, MINE)), 1,
+     "hidden from git, untracked or ignored: CLAUDE.md;"),
+    ("sparse", both(lambda w: git(w["p"], "update-index", "--skip-worktree", PAGE), edit("p", PAGE, None)), 1,
+     "hidden from git, untracked or ignored: CLAUDE.md;"),
     ("forge-new-beside", edit("p", "forge/t.forge-new", NEW), 1, "forge/t.forge-new"),
     ("dirty-outside", edit("p", "own.txt", MINE), 0, "plan code"),
     ("link", linked, 1, "forge is a link"),
@@ -391,8 +390,8 @@ def test_install(tmp_path, template):
 def test_notes(tmp_path):
     project, new = str(tmp_path / "p"), str(tmp_path / "n")
     flow, beside = "forge/start/ci.yml", ".github/workflows/forge-ci.yml"
-    installed(project, {PAGE: text("a b k d e c f"), "AGENTS.md": text("z"), "forge/t": OLD, "forge/moved": OLD, flow: OLD},
-              lines=(PAGE, "AGENTS.md"))
+    installed(project, {PAGE: text("a b k d e c f"), "AGENTS.md": text("z"), "forge/t": OLD, "forge/moved": OLD, flow: OLD,
+                        ".claude/settings.json": b"{}\n"}, lines=(PAGE, "AGENTS.md"))
     put(project, PAGE, text("a k D e c f"))
     put(project, "forge/t", MINE)
     put(project, ".github/workflows/ci.yml", MINE)
@@ -400,12 +399,13 @@ def test_notes(tmp_path):
     put(project, ".git/info/exclude", b"forge/fresh\n")
     commit(project)
     release(new, {PAGE: text("a e f"), "AGENTS.md": text("z b d"), "forge/t": text("new c"), "forge/moved": OLD, flow: NEW,
-                  "forge/fresh": NEW}, "1.1.0", lines=(PAGE, "AGENTS.md"), api=("forge/moved",))
+                  "forge/fresh": NEW, ".claude/settings.json": b'{"hooks": {"PreCompact": [{"hooks": [{"command": "bake.py"}]}]}}'}, "1.1.0", lines=(PAGE, "AGENTS.md"), api=("forge/moved",))
     out = run(project, new, "--keep-mine")[1]
     for said in ("came to AGENTS.md, you had deleted it in CLAUDE.md: b",
                  "the release has the delivered text of CLAUDE.md in AGENTS.md: d",
                  "leaves CLAUDE.md; the release has it in forge/t, which stays yours: put it there by hand if you want it: c",
                  "forge/start/ci.yml, " + beside, "in a part that is not here: forge/moved", "not here: api (a thing)",
-                 "not in your commits, change that line or git add -f: forge/fresh"):
+                 "not in your commits, change that line or git add -f: forge/fresh",
+                 "hooks the host will run: .claude/settings.json: PreCompact, bake.py, added"):
         assert said in out, out
     assert "workflows/ci.yml" not in out  # the project's own workflow is not named
diff --git a/forge/tests/test_rule_cuts.py b/forge/tests/test_rule_cuts.py
index 4230cddd8..0d849c523 100644
--- a/forge/tests/test_rule_cuts.py
+++ b/forge/tests/test_rule_cuts.py
@@ -318,6 +318,8 @@ FORGED = dict(release("1.0.0", PAGE2, NOTE1, 0.6))
     ({}, {**UP, "forge/project/rule-cuts.json": '{"not_confirming": ["W-2"]}'}, 1, ["not_confirming key changed", "!::keep"]),
     ({}, {**UP, "CLAUDE.md": None}, 1, ['cut "- Velvet', 'cut "- Marble', "!Lantern", "!KT-1"]),  # deleted: the kept texts speak
     ({}, {**UP, "forge/BOOT.md": NOTE2 + MINE}, 1, ['cut "- Copper walrus', "!Lantern"]),  # a page the project edited
+    ({"CLAUDE.md": PAGE2 + MINE, "forge/BOOT.md": NOTE1 + "- Lantern quokka rules every zephyr.\n"}, UP, 1,
+     ['cut "- Lantern quokka', "!Marble"]),  # a rule the project had moved to a page of its own, and cut there with the update
     ({}, {**UP, KEPT: PAGE2 + MINE}, 1, ['cut "- Lantern', "!Copper"]),  # a kept text that is not the listed one
     ({}, {"forge/BOOT.md": NOTE2}, 1, ['cut "- Copper walrus', "!by the release"]),
     ({}, FORGED, 1, ['cut "- Lantern', "!by the release"]),  # page, kept text and digest edited, one version
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 60163ff6d..b43bf7b74 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -64,11 +64,8 @@ def read_file(root, rel):
     path = os.path.join(root, rel)
     if not os.path.isfile(path):
         return None
-    try:
-        with open(path, "rb") as fh:
-            return fh.read()
-    except OSError as exc:
-        raise Cannot("%s cannot be read: %s; door: make it readable, run again" % (rel, exc.strerror or exc))
+    with open(path, "rb") as fh:
+        return fh.read()
 
 
 def release_of(folder):
@@ -286,12 +283,9 @@ def change(path, before, after):
 def kept_rows(path, old, row, release, proj):
     """The kept text beside a row with `by`: the release's where the row is the release's, else the one that stands."""
     name = release_manifest.kept_name(path)
-    if not ((old or {}).get("by") or (row or {}).get("by")):
-        return []
-    held = proj.files.get(name)
+    held, theirs = proj.files.get(name), release.files.get(path)
     if not (row or {}).get("by"):
-        return [change(name, held, None)]
-    theirs = release.files.get(path)
+        return [change(name, held, None)] if (old or {}).get("by") else []
     return [change(name, held, theirs if theirs is not None and sha(theirs) == row["sha256"] else held)]
 
 
@@ -336,8 +330,8 @@ def refused_files(rows, proj):
 
 
 def rows_of(release, proj, keep_mine):
-    """(rows, said): one Row for each path, the kept texts, the manifest and the data file among them. Pure over the bytes
-    read, but for git's merge in a temporary folder."""
+    """(rows, said): one Row for each path, the kept texts and the manifest among them. Pure over the bytes read, but for
+    git's merge in a temporary folder."""
     said = Said([], [], [], {})
     olds = {row["path"]: row for row in (proj.doc or {}).get("files", [])}
     here = parts_here(release, proj.doc)
@@ -347,10 +341,9 @@ def rows_of(release, proj, keep_mine):
     for path in sorted(news.keys() | olds.keys()):
         old, new = olds.get(path), news.get(path)
         if new is None and path in release.files:  # moved to a part that is not here: nothing of it is said by the release
-            said.notes.append("yours now, the release has it in a part that is not here: %s" % path)
-            rows += kept_rows(path, old, None, release, proj)
-            continue
-        row, entry = judge_file(path, old, new, release, proj, keep_mine, said)
+            row, entry = Row(path, "away", proj.files[path], proj.files[path], ""), None
+        else:
+            row, entry = judge_file(path, old, new, release, proj, keep_mine, said)
         rows += [row, *kept_rows(path, old, entry, release, proj)]
         entries += [entry] if entry else []
     said.problems.extend(refused_files(rows, proj))
@@ -358,9 +351,6 @@ def rows_of(release, proj, keep_mine):
     head = {key: value for key, value in release.doc.items() if key != "files"}
     rendered = release_manifest.rendered(dict(head, parts=here), entries)
     rows.append(change(release_manifest.MANIFEST, proj.files[release_manifest.MANIFEST], rendered))
-    data = proj.files[project.REL]
-    if data is not None:
-        rows.append(Row(project.REL, "same", data, data, ""))
     return rows, said
 
 
@@ -459,49 +449,47 @@ def git_names(root, args, ok=(0,)):
     return [name for name in out.split("\0") if name]
 
 
+def folders_of(paths):
+    return {path[:at] for path in paths for at, char in enumerate(path) if char == "/"}
+
+
 def link_faults(root, paths):
     """A link on the way, a folder where a file goes, a file where a folder goes."""
-    found, top = {}, os.path.realpath(root)
-    for path in paths:
-        parts = path.split("/")
-        for n in range(1, len(parts) + 1):
-            prefix = "/".join(parts[:n])
-            full = os.path.join(root, prefix)
-            if not os.path.lexists(full):
-                break
-            if os.path.normcase(os.path.realpath(full)) != os.path.normcase(os.path.join(top, prefix)):
-                found[prefix] = "%s is a link, a write would land elsewhere; door: replace it by a file or a folder" % prefix
-                break
-            if os.path.isdir(full) != (n < len(parts)):
-                found[prefix] = "%s is a %s where a %s goes; door: move it aside, commit, run again" % (
-                    (prefix, "folder", "file") if n == len(parts) else (prefix, "file", "folder"))
-                break
+    found, top, folders = {}, os.path.realpath(root), folders_of(paths)
+    for step in sorted(folders | paths):
+        full = os.path.join(root, step)
+        if not os.path.lexists(full) or any(step.startswith(bad + "/") for bad in found):
+            continue
+        folder = os.path.isdir(full)
+        if os.path.normcase(os.path.realpath(full)) != os.path.normcase(os.path.join(top, step)):
+            found[step] = "%s is a link, a write would land elsewhere; door: replace it by a file or a folder" % step
+        elif step in (paths if folder else folders):
+            found[step] = "%s is a %s where a %s goes; door: move it aside, commit, run again" % (
+                (step, "folder", "file") if folder else (step, "file", "folder"))
     return list(found.values())
 
 
 def case_faults(root, paths, tracked):
     """A name that differs from a path of the run in case only, on disk or in the index, on every system."""
-    held, found = collections.defaultdict(set), {}
-    for name in tracked:
-        parts = name.split("/")
-        for n in range(len(parts)):
-            held["/".join(parts[:n])].add(parts[n])
-    for path in paths:
-        parts = path.split("/")
-        for n, part in enumerate(parts):
-            folder = "/".join(parts[:n])
-            there = os.path.join(root, folder)
-            names = held[folder] | set(os.listdir(there) if os.path.isdir(there) else ())
-            found.update(("/".join([*parts[:n], other]), "/".join(parts[:n + 1]))
-                         for other in names - {part} if other.casefold() == part.casefold())
-    return ["%s and %s are one name but for case; door: rename yours, commit, run again" % pair for pair in found.items()]
+    folders, held, found = folders_of(paths), collections.defaultdict(set), []
+    for step in folders_of(tracked) | set(tracked):
+        held[step.rpartition("/")[0]].add(step.rpartition("/")[2])
+    for folder in folders | {""}:
+        there = os.path.join(root, folder)
+        held[folder].update(os.listdir(there) if os.path.isdir(there) else ())
+    for step in sorted(folders | paths):
+        folder, slash, name = step.rpartition("/")
+        found += ["%s and %s are one name but for case; door: rename yours, commit, run again" % (folder + slash + other, step)
+                  for other in sorted(held[folder] - {name}) if other.casefold() == name.casefold()]
+    return found
 
 
 def dirty_faults(root, paths):
-    """git can undo every write: each path is committed as it stands, or is nowhere."""
+    """git can undo every write: each path is committed as it stands, or is nowhere. A path git was told not to look at
+    (assume-unchanged, skip-worktree), or holds and this system does not find (a path too long), is not known to be so."""
     status = git_names(root, ["--no-optional-locks", "status", "--porcelain", "-z", "--no-renames", "--untracked-files=no"])
     changed = {line[3:] for line in status}
-    modes = dict(line.split("\t", 1)[::-1] for line in git_names(root, ["ls-files", "-s", "-z"]))  # {path: mode, blob, stage}
+    modes = dict(line.split("\t", 1)[::-1] for line in git_names(root, ["ls-files", "-v", "-s", "-z"]))  # {path: tag, mode, blob, stage}
     tracked = set(modes)
     born = journal.git_text(root, ["rev-parse", "-q", "--verify", "HEAD"])[0] is not None
     delivered = os.path.join(root, release_manifest.DELIVERED)
@@ -511,7 +499,7 @@ def dirty_faults(root, paths):
     for path in sorted(paths):
         full = os.path.join(root, path)
         there = os.path.isfile(full) or os.path.islink(full)
-        if path in changed or there and path not in tracked or not born and path in tracked:
+        if path in changed or there != (path in tracked) or not born and there or modes.get(path, "H")[0] != "H":
             dirty.append(path)
         if os.path.lexists(full + ".forge-new"):
             dirty.append(path + ".forge-new")
@@ -527,26 +515,23 @@ def dirty_line(dirty, tracked, born):
     new = ['"%s"' % p for p in dirty if p not in tracked]
     undo = ["git restore --source=HEAD --worktree -- %s" % " ".join(held)] if held else []
     undo += ["remove: %s" % " ".join(new)] if new else []
-    return ("changed, staged, untracked or ignored: %s; door: commit what is yours or move it aside; after a run that was cut: %s"
+    return ("changed, staged, hidden from git, untracked or ignored: %s; door: commit what is yours or move it aside (hidden: git "
+            "update-index --no-assume-unchanged, then --no-skip-worktree; a shorter path); after a run that was cut: %s"
             % (", ".join(dirty), ", and ".join(undo)))
 
 
 def place_faults(proj, release, rows):
     """(refusals, notes) of the places the run touches, all of them, not only those to write: a cut run left files."""
-    here = {"core", *(part["id"] for part in parts_here(release, proj.doc))}
-    paths = {row["path"] for row in release.doc["files"] if row["part"] in here}
-    paths |= {row["path"] for row in (proj.doc or {}).get("files", [])}
-    paths |= {release_manifest.MANIFEST, project.REL} | {row.path for row in rows if row.act in WRITES}
-    paths |= {release_manifest.kept_name(row["path"]) for row in (proj.doc or {}).get("files", []) if row.get("by")}
+    paths = {project.REL} | {row.path for row in rows if row.act != "yours" or not row.path.startswith(".github/")}
     dirty, modes = dirty_faults(proj.root, paths)
-    found = link_faults(proj.root, sorted(paths)) + case_faults(proj.root, sorted(paths), modes) + dirty
+    found = link_faults(proj.root, paths) + case_faults(proj.root, paths, modes) + dirty
     writes = sorted(row.path for row in rows if row.act in ("new", "replace", "join"))
     ignored = journal.git_text(proj.root, ["-c", "core.quotePath=false", "check-ignore", "--no-index", "--", *writes],
                                ok=(0, 1))[0] if writes else ""
     notes = ["git ignores it, not in your commits, change that line or git add -f: %s" % path
              for path in (ignored or "").splitlines()]
     bits = {row["path"] for row in release.doc["files"] if row.get("exec")}
-    notes += ["the right to run is not set: %s" % path for path in sorted(bits & modes.keys()) if modes[path].startswith("100644")]
+    notes += ["the right to run is not set: %s" % path for path in sorted(bits & modes.keys()) if modes[path].startswith("H 100644")]
     return found, notes
 
 
@@ -594,14 +579,15 @@ def file_lines(release, proj, rows):
     """The files by what happens to each."""
     by = collections.defaultdict(list)
     for row in rows:
-        if not row.path.startswith(release_manifest.DELIVERED) and row.path not in (release_manifest.MANIFEST, project.REL):
+        if not row.path.startswith(release_manifest.DELIVERED) and row.path != release_manifest.MANIFEST:
             by[row.act].append(row.path)
     lines = []
     if by["replace"] or by["new"] or by["delete"]:
         lines.append("comes: %d files changed, %d new, %d gone" % (len(by["replace"]), len(by["new"]), len(by["delete"])))
     for act, label in (("replace", "changed"), ("new", "new"), ("delete", "gone"), ("join", "joined"),
                        ("recorded", "recorded, the release's text stands"), ("edited", "yours"),
-                       ("absent", "deleted by you, not brought back"), ("left", "yours now")):
+                       ("absent", "deleted by you, not brought back"), ("left", "yours now"),
+                       ("away", "yours now, the release has it in a part that is not here")):
         if by[act]:
             lines.append("  %s: %s" % (label, ", ".join(by[act])))
     for path in by["left"]:
@@ -698,6 +684,8 @@ def main(argv=None, folder=None):
         lines, code = ([why], 1) if why else plan(args, release, project_of(root, release))
     except Cannot as exc:
         lines, code = [str(exc)], 2
+    except OSError as exc:  # a file or a folder that cannot be read, a path too long for the system
+        lines, code = ["%s; door: make it readable, or take a shorter path, run again" % exc], 2
     print("\n".join(lines))
     return code
 
diff --git a/forge/tools/project.py b/forge/tools/project.py
index 37141be17..6b88f9361 100644
--- a/forge/tools/project.py
+++ b/forge/tools/project.py
@@ -410,14 +410,15 @@ def rows(root, table, rev=None, brought_to=None):
         raise Broken("%s: absent" % table)
     if brought_to is not None and delivered(root, rev, brought_to, table):
         try:
-            return _with_own(root, table, _half(root, table, brought_to or None), rev)
+            return _with_own(root, table, _half(root, table, brought_to or None), rev, general)
         except Broken:
             pass  # the two do not join (the release took a row over from the twin): both at rev, as with no release
     return _with_own(root, table, general, rev)
 
 
-def _with_own(root, table, general, rev):
-    """general joined with the project's half at rev."""
+def _with_own(root, table, general, rev, was=None):
+    """general joined with the project's half at rev. was: the general half the release replaced: a ceiling of the project's
+    over a row the release dropped goes with the row."""
     if general is None:
         raise Broken("%s: null is no table" % table)
     twin = "forge/project/" + table.rsplit("/", 1)[-1]
@@ -439,11 +440,12 @@ def _with_own(root, table, general, rev):
             raise Broken("%s: no list %s, which %s holds" % (table, name, twin))
         joined[name] = _join(files, name, general[name], add, parts[name])
     if lifted:
-        joined["rows"] = _ceilings(files, general.get("rows"), joined.get("rows"), own["ceilings"])
+        gone = was.get("rows") if isinstance(was, dict) else None
+        joined["rows"] = _ceilings(files, general.get("rows"), joined.get("rows"), own["ceilings"], gone or ())
     return joined
 
 
-def _ceilings(files, general, joined, add):
+def _ceilings(files, general, joined, add, gone):
     """The rows of joined with the twin's ceilings laid over the rows of the general table: a project's own room."""
     table, twin = files
     if not isinstance(add, dict) or not isinstance(general, dict):
@@ -451,6 +453,8 @@ def _ceilings(files, general, joined, add):
     out = dict(joined)
     for key, number in add.items():
         row = general.get(key)
+        if key not in general and key in gone:
+            continue
         if key not in general:
             why = "is no row of %s" % table
         elif not (isinstance(row, dict) and type(row.get("ceiling")) is int):
diff --git a/forge/tools/rule_cuts.py b/forge/tools/rule_cuts.py
index 2a9a83b4c..c1ceea598 100644
--- a/forge/tools/rule_cuts.py
+++ b/forge/tools/rule_cuts.py
@@ -321,12 +321,23 @@ def cover(cuts, gone, lines, cfg, out):
     return code, covered
 
 
-def release_cuts(texts):
-    """({line: copies}, ids) the release itself dropped from its delivered texts (brought); none with no release."""
+def fallen(base, head):
+    """{(page, line): copies} the pages of base hold and the same pages of head do not."""
+    was, now = (collections.Counter((place.split("::")[0], n.casefold()) for place, _, n in side.lines) for side in (base, head))
+    return was - now
+
+
+def release_cuts(texts, base, head):
+    """({line: copies}, ids) the release itself dropped from its delivered texts (brought); none with no release. A line, or an
+    id, counts only where it left the project's copy of that very page: one the project had moved to a page of its own is its cut."""
     if texts is None:
         return collections.Counter(), set()
     was, now = map(read, texts)
-    return collections.Counter(n.casefold() for _, _, n in removed(was, now)), set(was.ids) - set(now.ids)
+    left = collections.Counter()
+    for (_, line), times in (fallen(was, now) & fallen(base, head)).items():
+        left[line] += times
+    ids = {rid for rid in was.ids.keys() - now.ids if base.ids.get(rid, "").split("::")[0] == was.ids[rid].split("::")[0]}
+    return collections.Counter(n.casefold() for _, _, n in removed(was, now)) & left, ids
 
 
 def judge(base_files, head_files, log, cfg, resolve, changed=frozenset(), release=None):
@@ -335,7 +346,7 @@ def judge(base_files, head_files, log, cfg, resolve, changed=frozenset(), releas
     release: the delivered texts of brought, whose cuts are not the project's."""
     said = []
     base, head = read(base_files), read(head_files)
-    lines_cut, ids_cut = release_cuts(release)
+    lines_cut, ids_cut = release_cuts(release, base, head)
     cuts = cuts_of(base, head, cfg, said.append, lines_cut)
     gone = {rid: p for rid, p in base.ids.items() if rid not in head.ids and rid not in ids_cut}
     if release is not None:
```
