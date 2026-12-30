# Re-review: the three fix diffs of phase 2 and their join (t-11426ZSB)

Reviewed: `d4b8882f2`, with the diffs A (`0ab61d07b..fb9af9494`), B (`b7843922f..9acd0c7cb`) and C (`267fb64cc..f571a38b3`). Critic: claude-opus-5-6, 28.12.2026. The decision is the coordinator's.

**Verdict: blocker**, failure_class: capability. One finding blocks: the pull request's own check is red (finding 1). With the patch the verdict is fit, once the check on the patched commit is green.

## Verdict lines

- edge 1, the fixes stand: fit -- each verdict's patch, applied to its base, gives the diff's result; the only differences are the Lead's two additions
- edge 2, pushes: fit -- eleven cases run end to end, table below
- edge 3, the journal's secret check: fit_with_fixes -- finding 3; all five events refuse, the rest as asked
- edge 4, the critic's tree: fit -- five kinds of root, two commits each, five kinds of link and a submodule: every file is its blob, nothing left in the temporary folder
- edge 5, emptied lists: fit_with_fixes -- the code is right; its test does not guard the case that made the fix (finding 2)
- edge 6, the join: blocker -- finding 1; nothing is undone: both merges equal git's own merge, each fix diff still reverses cleanly from the tip, the four counts are right (`other_vendor.py` says "about 330", counted 331)
- edge 7, the rest: fit -- `tests` on the runner: 4826 passed, 2 skipped
- Q1 spec: fit. Q2 silent points: fit -- an unreadable table writes the line and says it was not judged, as ruled for `accept`
- Q3, Q8, Q10, Q11, Q12: fit
- Q4 class: fit_with_fixes -- question 1
- Q5 tests: fit_with_fixes -- two mutants killed, one survived (finding 2)
- Q6 DUPLICATION AND CONSISTENCY: none found: `judge_list`, `emptying`, `secret table`, `whole_history` grepped over the Python files
- Q7 CODE QUALITY: blocker -- finding 1
- Q9 ratchets: blocker -- finding 1; no row raised
- factory lines of ROLES.md: not applicable, no `factory/` file in the diffs
- class completeness: walked: the events of the journal, one-line and many-line notes, an unreadable table and an absent data file; push, tag, pull request and hand start with the old commit there, gone and all zeros

## Findings

1. **blocks** -- `forge/tools/chat_gateway.py::read_stream` (354-387). The run of pull request 373 on this commit is red: `new: forge/tools/chat_gateway.py::read_stream crap 20.10 (complexity 20, coverage 93.8%)`, over the limit of 20. It comes from the phase 2 change of the model check, older than the fix diffs; the review of B left the ratchets unjudged. It is the only red row. Fix: the same rule in one statement, complexity 19, which gives 19.09 at the same coverage.

2. fix before merge -- `forge/tests/test_ratchets.py::test_list_rules`, the row of the moved folder. With `lost` taken out of the condition in `ratchets.py::emptying` the row stays green. Its world has no readable file, so "no file read" refuses alone. The real case, a folder moved while other folders are still read, is guarded by nothing. Fix: the other folders hold a file; the scan then reads 6 files, not 0.

3. fix before merge, low -- `forge/tools/journal.py::secret_hit`, a false alarm. A note of three lines whose middle line is an authorization header with only a variable reference (`$TOKEN`) is refused, exit 2, `row auth-header`. The scan reads line by line and spares it; here the value is taken to the end of the whole text. Fix: line by line, as the scan. What is lost: a key and its value on two lines, which the scan does not see either.
   In the same patch: the comment in `write` says that ON_ISSUED is "the events typed by hand"; `session_end`, `ask_owner` and `dispatch_skipped` are typed by hand too.

4. fix before merge, low -- `forge/mechanisms.json`, row `other_vendor.py`: "about ten git commands". Diff B made it sixteen (counted by reading, one run with no `--input`).

## The Lead's two additions

- **Forced push**: right. An all-zero and an empty `before` name no commit either, so the first push is as it was. The base stays the tip's parent.
- **F6**: right. The check runs before the lock and before any command; no hook writes one of the five events.

False alarms on real notes: none of the 5,898 accept, reject, return, escalated and defect_found lines of the main checkout's journals matches, nor any stored command or output. Condition: the files as they stood today, every line parsed.

## Questions

1. Shall `vet_secret` also judge the events that no hook writes (`session_end`, `ask_owner`, `dispatch_skipped`, `decomposable`, `calibrated`, `lead_degraded`, `lead_restored`)? I recommend yes; it does not hold the merge. A `dispatch` line with a secret is stored too, measured, but a hook writes that one.

## Replacement texts

replacement texts: 1 to 4 re-read in place and run; not re-read: none. Traced: streams with the right, a wrong and no model id; the five events, six notes with header words; thirteen list rows. `git apply --check` on a clean clone passes; LF. The patched commit has had no run on the runner, so its crap row is an estimate from the complexity.

## Trail

Read: the three verdicts and diffs whole; in part `ci.py`, `journal.py`, `ratchets.py`, `suppress_ratchet.py`, `other_vendor.py`; `secret_scan.py`, its table, `ci.yml`. Scripts in `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11426ZSB-1`.

```text
control at d4b8882f2
test_ratchets.py -k "list_rules or ci_feed or first_push or judge_list or matrix"   49 passed
test_token_tools.py -k "stores_no_secret or accept_witness or never_issued"         26 passed
test_other_vendor.py -k "tree_holds or shallow_root"                                2 passed
test_chat_gateway.py -k "ready_stop or serve"                                       27 passed
test_start_tools.py -k block6                                                       3 passed
test_worklist.py -k "line or question_done"                                         15 passed

mutate_once.py, clean clone
ci.py whole_history: only zeros count, a missing old commit does not   outcome: killed
journal.py write: accept alone is judged                               outcome: killed
ratchets.py emptying: `lost` ignored                                   outcome: survived

push cases, base c1 in all (secret in the root commit, removed in the next; fresh clone; row `secrets`)
main forced with the old commit gone; first push of main       whole='1'  red, the secret named
main: ordinary, forced with the old commit still held; release: forced, new; tag: new, moved;
pull request: its base there, gone; hand start                 whole=''   green

journal, scratch project: a secret in each of the five events: exit 2, nothing written; a plain note: exit 0;
an unreadable table or no data file: exit 0, "--note and --run not judged for a secret ..."

with the patch
test_chat_gateway.py 78 passed | list_rules 13 passed | stores_no_secret, accept_witness 21 passed
read_stream complexity 19 | the three-line note: exit 0 | a real header line in a note: exit 2
```

Run 52347604564 (pull request 373): every job but `suite` and `all-green` green.

## Patch against d4b8882f2

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index c72c7c823..173e55687 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -40,7 +40,7 @@
 {"id": "forge/tools/clone_ratchet.py", "protects": "copied logic in the C1-3 roots only shrinks against forge/baselines/clone.json, each accepted group carrying a reason (card C1-3).", "origin": "card C1-3, plan 3.6 and 4.2: three ratchets at zero with accepted offenders shrink-only; no run or case named in the commit message (commit dbf2d39).", "cost": "239 nonblank lines of code; one parse of every source file of the roots per `clone` job run (read: forge/tools/clone_ratchet.py).", "pays": "CI time of the `clone` job, and the builder who copies logic and must extract it (read: forge/ci-jobs.json::clone).", "detector": "none -- no calibration row reads clone findings; the job's own red is its enforcement, not a detector of its being weakened.", "skip": "the `clone` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::clone)."},
 {"id": "forge/tools/crap_ratchet.py", "protects": "complexity and CRAP of every function in the C1-3 roots stay under the limit of forge/budgets.json `crap_limit`, offenders only shrinking against forge/baselines/crap.json (card C1-3).", "origin": "card C1-3, plan 3.6 and 4.2: three ratchets at zero; no run or case named in the commit message (commit dbf2d39).", "cost": "223 nonblank lines of code; coverage is run only for a function whose worst case is above the limit (read: forge/tools/crap_ratchet.py header).", "pays": "CI time of the `crap` job, and the builder who splits a function over the limit (read: forge/ci-jobs.json::crap).", "detector": "calibration check 40: the part not judged locally (exit 3, no coverage) is judged by the full run on Linux within the hour (calibration.md check 40).", "skip": "the `crap` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green`; exit 3 is red on Actions (read: forge/ci-jobs.json::crap)."},
 {"id": "forge/tools/dispatch.py", "protects": "a dispatch header with a missing line, a path that does not exist, or an owns area already held by another prepared task is refused before a builder starts (commits 45c2629, 607b235, fbe914d); a re-prepare of a rejected task prints the repeated-failure rule of the evidence page, a fact and never a refusal (t-10313WAS); a dispatch with owns prints the local CI jobs its DoD does not name, and a re-prepare after a reject of cause spec prints the forge/COORDINATOR.md rule on the amended statement, facts and never a refusal (L-460WAS); a designer's dispatch, or a builder's on the product's folder, with no `otherwise:` line is refused: presence and form only, the meaning is the critic's (W-779IMT, W-780IMT).", "origin": "t-2133 re-review N1 and N2 (runs A, C), t-1966 F4 and F7 (two sessions got one id or one owns area), card B18 (d) and a wrong path in the old forge (commits 607b235, fbe914d, 45c2629); 24.12.2026, a spec that refused a fault of an unfamiliar kind passed its author and the Lead.", "cost": "one git worktree list per `new`, one stat per path entry up to 200, a refusal costs a retry; 999 nonblank lines of code; one read of forge/ci-jobs.json per new with owns (commits 90b1d68, 45c2629).", "pays": "the Lead, who prepares every dispatch; no builder starts on a wrong path (commit 45c2629).", "detector": "none -- calibration check 34 reads only the size of a brief's prose, not whether dispatch.py judged the header right (calibration.md check 34); the retry lines: calibration check K17; the L-460WAS prints: calibration check 3, its count of builder spec-class rejects (a CI job a DoD missed shows more often as a red run than as a reject, which that count does not see). The `otherwise:` line: the critic's own walk of the choices (forge/project/ROLES.md) judges the meaning.", "skip": "journal.py::vet_launch refuses a `dispatch` line whose task has no prepare line written by dispatch.py new, and the PostToolUse hook dispatch_line.py writes that line after each launch (read: forge/tools/journal.py::vet_launch; forge/hooks/dispatch_line.py)."},
-{"id": "forge/tools/journal.py", "protects": "the one writer of the session journal: an accept of a builder's work rests on a run in the task's tree, a reject names its cause, one lock keeps both lines (commits 2d057cd, fbe914d, 788aed3); an accept also scans the task branch with secret_scan.py --range, and a found or unjudgeable scan refuses it with no line written (L-526LOQ); a second non-tooling reject of one task is refused until its note begins with a mark of where the rounds go, a third or later one only with `escalating:` (L-584NRG); a non-tooling reject stores its attempt number, and a dispatch on a task with an unclosed non-critic dispatch prints one hint line, never a refusal (L-634EVD).", "origin": "card B18 (an accept resting on a retelling or a red or stale run, H6 and H27); t-2103 finding 11 for the take-over event; t-2133 re-review for vet_launch; L-584NRG for the reject mark; for L-634EVD the journal of 24.12.2026: 36 of 675 non-tooling rejects with no attempt, 54 repeat dispatch lines with no reject between, 34 of them one launch written twice (commits 2d057cd, 4358233, 607b235).", "cost": "one lock and one journal read per prepare; one run per builder accept; one secret_scan.py subprocess per accept of a task with a branch, bounded by 120 s; 932 nonblank lines (commits fbe914d, 2d057cd).", "pays": "the Lead, who writes accept and reject; a known-red accept is never written (commit 2d057cd).", "detector": "calibration check 3 counts reject lines per task against `escalated` lines, the rejects the mark gates. For the accept: none -- calibration check 6 reads the acceptor's tier and dispatches never closed, check K2 reads a reviewer's edits with journal.py as its first catcher; no row reads an accept written on a retelling or a stale run (calibration.md check 6, check K2).", "skip": "the Lead calls journal.py by hand for accept and reject, so a skipped accept is on discipline alone -- calibration.md check 6; hooks write their lines through it (read: forge/hooks/_io.py::journal)."},
+{"id": "forge/tools/journal.py", "protects": "the one writer of the session journal: an accept of a builder's work rests on a run in the task's tree, a reject names its cause, one lock keeps both lines (commits 2d057cd, fbe914d, 788aed3); an accept also scans the task branch with secret_scan.py --range, and a found or unjudgeable scan refuses it with no line written (L-526LOQ); a second non-tooling reject of one task is refused until its note begins with a mark of where the rounds go, a third or later one only with `escalating:` (L-584NRG); a non-tooling reject stores its attempt number, and a dispatch on a task with an unclosed non-critic dispatch prints one hint line, never a refusal (L-634EVD).", "origin": "card B18 (an accept resting on a retelling or a red or stale run, H6 and H27); t-2103 finding 11 for the take-over event; t-2133 re-review for vet_launch; L-584NRG for the reject mark; for L-634EVD the journal of 24.12.2026: 36 of 675 non-tooling rejects with no attempt, 54 repeat dispatch lines with no reject between, 34 of them one launch written twice (commits 2d057cd, 4358233, 607b235).", "cost": "one lock and one journal read per prepare; one run per builder accept; one secret_scan.py subprocess per accept of a task with a branch, bounded by 120 s; 933 nonblank lines (commits fbe914d, 2d057cd).", "pays": "the Lead, who writes accept and reject; a known-red accept is never written (commit 2d057cd).", "detector": "calibration check 3 counts reject lines per task against `escalated` lines, the rejects the mark gates. For the accept: none -- calibration check 6 reads the acceptor's tier and dispatches never closed, check K2 reads a reviewer's edits with journal.py as its first catcher; no row reads an accept written on a retelling or a stale run (calibration.md check 6, check K2).", "skip": "the Lead calls journal.py by hand for accept and reject, so a skipped accept is on discipline alone -- calibration.md check 6; hooks write their lines through it (read: forge/hooks/_io.py::journal)."},
 {"id": "forge/tools/trail.py", "protects": "a scout's or a critic's report whose Trail names files its worker never met is used unseen (L-437PKP); a warning at accept and return, never a refusal", "origin": "two dispatches in the journal of the old forge; 23.12.2026, fifteen digests accepted, none compared (FO-1121, W-551PKP, W-553PKP)", "cost": "one transcript read per critic or scout dispatch at accept and return, 0.04-0.10 s per task measured on 15 scout tasks; no tokens beyond the printed line", "pays": "the Lead, who accepts and returns", "detector": "forge/calibration.md check K11 (a digest with an absent or fabricated trail accepted)", "skip": "runs inside journal.py accept, the only road to an acceptance"},
 {"id": "forge/tools/lint_ratchet.py", "protects": "pyflakes findings over the C1-3 roots and the folders of tests only shrink against forge/baselines/lint.json, a syntax error is red and never baselined (card C1-3).", "origin": "card C1-3, plan 3.6 and 4.2; calibration check 24 names a defect found twice by canon in two waves that became a gate step (calibration.md check 24).", "cost": "59 nonblank lines of code over ratchets.py; one pyflakes pass over the roots per `lint` job run (read: forge/tools/lint_ratchet.py).", "pays": "CI time of the `lint` job, and the builder who fixes a new finding (read: forge/ci-jobs.json::lint).", "detector": "none -- calibration check 24 is an acceptance question about a defect fix, not a reading of the lint ratchet's own failure.", "skip": "the `lint` job of forge/ci-jobs.json runs on every pull request and every push to main, release or a v* tag under the required `all-green` (read: forge/ci-jobs.json::lint)."},
 {"id": "forge/tools/ratchets.py", "protects": "the one module of every list tool: finding lines, exit precedence, base and raise lines, one id surface, and the strict UTF-8 reader that refuses a BOM (commits fb2de06, 6fd305a, 3f160a1).", "origin": "t-2128 review H3 (a tool path a%20b.py hid beside a b.py), t-2137 verdict F1-F3, t-2123 critic finding 16 (a third UTF-8 reader) (commits 6fd305a, fb2de06, 3f160a1).", "cost": "428 nonblank lines of code; +10 lines and one test of 4 rows for the id surface (commit 6fd305a).", "pays": "CI, through test_ratchets (commit fb2de06); one reader instead of two (commit 3f160a1).", "detector": "none -- no calibration row reads the shared ratchet module; a hole in it shows only as a wrong verdict of a list tool.", "skip": "every list tool (universality, crap, lint, clone) and carry, refs, rule_cuts and size_ratchet import it, so no ratchet job runs without it (read: forge/tools/ratchets.py)."},
@@ -71,7 +71,7 @@
 {"id": "forge/batteries.json", "protects": "a test of an input-reading tool misses the edge rows its kind of input is known to break on (generic, OS error text, record file, transcript, money, CLI args), so the same edge is not found again by a review", "origin": "L-518LOQ, class 3 of the 19.12.2026 escalations (forge/specs/reviews/20261219-architect-queue-2.md)", "cost": "one JSON catalogue read per `dispatch.py new --input`; a row added when a review finds a missed edge", "pays": "the builder and the critic who read the printed rows; CI time, negligible", "detector": "calibration's read of reviews that find a missed input edge of a kind already in the catalogue (a miss means the dispatch lacked --input or the row)", "skip": "--input is optional and only prints; a dispatch that omits it is caught by the review finding the missed edge, and forge/tests/test_dispatch_checks.py parses the catalogue"},
 {"id": "forge/tools/cloud_start.sh", "protects": "a cloud Lead's first push and its local gates: the clone gets its full history, and Python 3.12 with forge/ci-requirements.txt stands ready.", "origin": "retros 0d704ee3, bbaf1360 and 8de61ba2 of 24.12.2026: three cloud Leads found the shallow clone and the missing Python environment by trial.", "cost": "one run at a cloud session start, about a minute (estimate, not verified).", "pays": "the cloud Lead.", "detector": "pre-push's shallow refusal and the `not judged here` lines of `ci.py --local`.", "skip": "the pointer line of the start print; nothing forces the run (discipline; detector: pre-push's shallow refusal and the `not judged here` lines of `ci.py --local`)."},
 {"id": "forge/hooks/limits.json", "protects": "the hooks' numeric limits (session start budget, git and process-list timeouts, list row caps, stdin size cap, hung-call thresholds) stand in one data file the hooks read at run time (card B17); a changed value lands together with `_io.py::DEFAULTS`, which forge/tests/test_hooks.py::test_limits_defaults_and_note holds equal to it.", "origin": "t-1973 F2 and architect decision wl-21, as the commit that adds the file names them (commit f5c7ac14).", "cost": "2 lines of data; read by _io.py::limits at a session start, on a hook's stdin read without a size of its own and in budget.py's hung check (read: forge/hooks/_io.py; forge/hooks/session_start.py; forge/hooks/budget.py).", "pays": "every session start and hook run that reads a limit pays one file read (read: forge/hooks/_io.py::limits).", "detector": "the line `limits.json missing: defaults` of the session start print for an absent or unreadable file, a missing key or a bad value (read: forge/hooks/session_start.py::apply_limits); a valid number that differs from `_io.py::DEFAULTS` reds forge/tests/test_hooks.py::test_limits_defaults_and_note; none for a wrong number written in both places.", "skip": "_io.py::limits reads it; when it is absent or broken the defaults in _io.py stand, so no hook stops (read: forge/hooks/_io.py::limits)."},
-{"id": "forge/tools/other_vendor.py", "protects": "a planned review of another vendor is launched one way, on a clean tree, and its verdict file carries the first line the page fixes (spec 20261227-other-vendor-command-spec).", "origin": "L-681YTF, its measurement of 26.12.2026.", "cost": "about 330 nonblank lines of code; per session one python process beside the adapter and about ten git commands; the session itself is the Codex window the page budgets; a session whose part cannot be written keeps its answer in the scratch folder (exit 5), and the Lead adds the part by hand.", "pays": "the Lead, at one of the three places of the page.", "detector": "forge/tests/test_other_vendor.py in the CI `tests` job (against a stand-in program) and calibration row K22.", "skip": "nothing starts it by itself, the page's step 2 names it."},
+{"id": "forge/tools/other_vendor.py", "protects": "a planned review of another vendor is launched one way, on a clean tree, and its verdict file carries the first line the page fixes (spec 20261227-other-vendor-command-spec).", "origin": "L-681YTF, its measurement of 26.12.2026.", "cost": "about 330 nonblank lines of code; per session one python process beside the adapter and about sixteen git commands; the session itself is the Codex window the page budgets; a session whose part cannot be written keeps its answer in the scratch folder (exit 5), and the Lead adds the part by hand.", "pays": "the Lead, at one of the three places of the page.", "detector": "forge/tests/test_other_vendor.py in the CI `tests` job (against a stand-in program) and calibration row K22.", "skip": "nothing starts it by itself, the page's step 2 names it."},
 {"id": "forge/tools/product_docs.py", "protects": "a page shows the command list the program prints, and `blocks --write` puts it there; a table cell reads as the data has it; an item no page names is listed; landings that edited a page of their code are counted; the live texts are listed, with a no where a path or a record's document has no file; a list or file that could not be read is cannot judge, never empty; the first page of a release is the overview of the package it ships with, and each relative link of it resolves there.", "origin": "W-849DJU, W-852DJU, W-856DJU; forge/specs/recon/20261226-product-docs-recon.md F2: nothing compared a text with the code.", "cost": "718 nonblank lines of code; one start of the product's program per kind and run, none in `changes`, which starts git at most seven times.", "pays": "CI time; the author of a change to the usage text.", "detector": "forge/tests/test_product_docs.py under the `tests` job. Calibration row K24 runs `changes` and reads the pages for false sentences.", "skip": "the `product-docs` job runs `blocks` without `--write`; `blocks --write`, `inventory`, `complete`, `changes` and `readme` are on discipline alone."},
 {"id": "ci:product-docs", "protects": "a generated block that differs from its source turns CI red; a block no page holds yet is still built, so a broken program or pattern is exit 2.", "origin": "W-849DJU; forge/specs/20261226-product-docs-plan.md.", "cost": "one `quick-a` row and one `go run` per run; seconds not measured before the first CI run.", "pays": "CI time; the author of a change to the usage text.", "detector": "forge/tests/test_home.py::test_ci_real_list_local_false_set goes red when the row is dropped; calibration row K24 reads the page text around the blocks.", "skip": "none: ci.py check refuses a deleted built row."},
 {"id": ".claude/skills/product-docs/SKILL.md", "protects": "a product the forge builds has a description of what it does today, and the description changes with the code and with the idea (W-849DJU, W-852DJU, W-856DJU).", "origin": "forge/specs/recon/20261226-product-docs-recon.md: no text said what was built; the first sweep found 336 places of three changes of the idea.", "cost": "about 175 lines, read at the moment of its procedure; a `docs:` line per dispatch and commit on product code; one change followed in small cost [private] tokens (forge/specs/recon/20261227-docs-first-pass-notes.md); a reading of every page a week.", "pays": "the author and the critic of a product change; the scouts and the Architect at the weekly reading.", "detector": "calibration row K24.", "skip": "on discipline alone: nothing starts the page by itself; the dispatch form, the builder's and the critic's files, idea-goal and Release name it, and `changes` counts the product changes that missed their page or line. A refusing gate comes only by the numbers of row K24."},
diff --git a/forge/tests/test_ratchets.py b/forge/tests/test_ratchets.py
index 9c0dfca7d..269e81f5a 100644
--- a/forge/tests/test_ratchets.py
+++ b/forge/tests/test_ratchets.py
@@ -249,7 +249,7 @@ def test_list_rules(tmp_path, src, rows, basis, args, code, has, left):
     put(root, {path: json.dumps({"basis": dict(basis_of(lint), **basis), "rows": [
         {"id": i, "reason": "r"} if rows == "ok" else {"id": i} for i in IDS]})})
     for folder in lint.SPEC.roots[0 if src else 1:]:  # basis_of loaded them; without a source the first, bakery, has moved
-        os.makedirs(os.path.join(root, folder), exist_ok=True)
+        put(root, {folder + "/y.py": "x = 1\n"})  # files are read there: a count of files alone does not tell the move
     c, o = run(lint, root, *args)
     assert c == code and has in o and len(json.load(open(os.path.join(root, path), encoding="utf-8"))["rows"]) == left, o
 
diff --git a/forge/tools/chat_gateway.py b/forge/tools/chat_gateway.py
index 1104676c8..cb3dd83a8 100644
--- a/forge/tools/chat_gateway.py
+++ b/forge/tools/chat_gateway.py
@@ -369,9 +369,9 @@ def read_stream(r, deadline, key, requested):
             raise Fail(502, "api_error", "upstream error inside the stream")
         if chunk.get("error"):
             raise stream_error(chunk["error"], key)
-        out.update({k: chunk[k] for k in ("id", "usage") if chunk.get(k)})
-        if chunk.get("model") and out.get("model", requested) == requested:  # a wrong id stays: convert_response refuses it
-            out["model"] = chunk["model"]
+        # a wrong model id stays: convert_response refuses it
+        keys = ("id", "usage", "model") if out.get("model", requested) == requested else ("id", "usage")
+        out.update({k: chunk[k] for k in keys if chunk.get(k)})
         for c in chunk.get("choices") or []:
             delta = c.get("delta") or {}
             msg["content"] += text_of(delta.get("content"))
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index 95a9d2e89..de8748948 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -689,9 +689,10 @@ def secret_rows(root):
 
 
 def secret_hit(rows, texts):
-    """The id of the first row a text matches, as it is or as a journal line writes it, else None; the value is never told."""
+    """The id of the first row a text matches, line by line as the scan reads it or as a journal line writes it, else None; the
+    value is never told."""
     import secret_scan
-    forms = [f for t in texts for f in (t, json.dumps(t, ensure_ascii=False))]
+    forms = [f for t in texts for f in (*t.split("\n"), json.dumps(t, ensure_ascii=False))]
     return next((r["id"] for r in rows or [] for f in forms if r["rx"].search(f) and not secret_scan.is_ref(r, f)), None)
 
 
@@ -954,7 +955,7 @@ def write(a, held=False, issued=None):
         print(words.refusal_text(bad))
         return 2
     try:
-        proof, table = None, vet_secret(a) if a.event in ON_ISSUED else None  # the events typed by hand; a hook's line is never lost
+        proof, table = None, vet_secret(a) if a.event in ON_ISSUED else None  # ON_ISSUED alone; a hook's line is never lost
         if a.event == "accept":  # the one event that reads the journal here: no other event pays a load (re-review t-10501LOQ N2)
             loaded = load(a.root)  # once: the witness and the owns line read this one journal (critic t-10493LOQ F4)
             vet_issued(a, loaded)  # before the witness: no command runs and no check is told for a task nobody issued
```
