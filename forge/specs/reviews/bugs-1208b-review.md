# Review t-9575: merge-1208b (t-9569 budget.py, t-9570 foreign_write.py + test_hooks.py), diff 5542ac6..f9170ac

t-9569: fit_with_fixes -- 0 blocking; F1, F3, F5, F6 fix before merge; F4 and F7 are the Lead's call
t-9570: blocker -- 1 blocking (F2, failure_class: capability); F8 fix before merge
tests (Q5): fit_with_fixes -- F5 and F8 (duplicated world and rows, a row half without killing power)
duplication and consistency: fit_with_fixes -- F3 (second path normaliser beside foreign_write.path_form)
code quality: fit_with_fixes -- F6 (dead condition in resumed)
one road: fit -- no language, project or case branch added; LONG_RUN is one word read the same way for every host row
factory node: n/a -- forge hooks, no factory/ node
variety: fit -- on an unknown (no root, toplevel unreadable) other_repository returns False and the old rule judges (errs to refusing, AR-27); resumed() on a state without last_at keeps the clock
class completeness: L-78 axes walked: cwd, -C, `cd X &&`, --git-dir/--work-tree, GIT_DIR=/GIT_WORK_TREE= prefix, linked worktree, submodule (none tracked: `git ls-files .gitmodules` -> 0). Two missed (F2). L-142(b) neighbours: foreign_write.norm (the analog), dispatch.py related (F7). L-142(a) neighbours: every `said` mark resumed() drops (F1). L-53: the other test file that drives budget.evaluate (test_budgets.py has its own autouse GIT_* clean; journal writes need forge/tools/journal.py under root, absent in tmp: no live path).
probe: none -- no runner with `--root` in forge 2 (tool: none yet); behaviour probed instead on scratch repositories and a base copy (`git archive 5542ac6`), the tree untouched
mechanical layer: DoD tail from the Lead (258 passed) and my rerun below; builders' red-before lines not attached (request); L-78 red-before reproduced by me at base (Trail 3)

## Findings

**F1 (t-9569, fix before merge) a resume lifts a forced cut.** `resumed()` (budget.py, def resumed) drops `cut` from `said` whatever caused it. A tamper-write cut or a lost-state cut (cause_of: TAMPERED / LOST, t-2032 N1: "a state that cannot be proved is a cut, not a pass") is lifted by any gap over wall_stop_s. Input: state `t0=now-100, last_at=now-4000, said=["cut"]`, a Read -> exit 0 (same state with last_at=now-5 -> exit 2; Trail 4). The Lead's decision restarts the wall clock only; the builder's choice on the silent point goes the unsafe way. A token cut is re-judged by judge() each call, so only the forced causes are lost.
Fix: in evaluate, where `forced` is built: `if cause and "cut_forced" not in st["said"]: st["said"].append("cut_forced")`; in resumed: `keep = ("cut_forced" in st["said"]); st["said"] = [x for x in st["said"] if x != "wall" and (keep or x != "cut")]`. Row: add `({"said": ["cut", "cut_forced"]}, gap 3601) -> code 2` to test_resume_restarts_clock.

**F2 (t-9570, BLOCKS) --git-dir/--work-tree and GIT_DIR= prefix into the main checkout from a clone now pass.** main_rule (foreign_write.py, def main_rule) unpacks `tree, _, i = git_chain(c.args, base, {})`: it drops git_chain's `raw` and passes no env, so other_repository() judges the cwd clone while git writes the main checkout. Base refused both (the clone was judged main); the Lead's decision ("refuses only when the effective repository is the main checkout") says refuse. Measured (Trail 3): from clone cwd, `git --git-dir=<main>/.git --work-tree=<main> checkout -b q` -> base `b`, new `None`; `GIT_DIR=<main>/.git GIT_WORK_TREE=<main> git checkout -b q` -> base `b`, new `None`.
Fix (foreign_write.py main_rule): `tree, raw, i = git_chain(c.args, base or os.getcwd(), c.env or {}) if c and c.head == "git" else ("", {}, 0)` and `main_refusal(c.args[i], c.args[i + 1:], tree, None if any(raw.values()) else root)` (root None: other_repository is False, the rule judges as before). Rows in test_main_checkout_rule_scratch_clone: both forms above from `c` -> `[1] == "b"`.

**F3 (t-9569, fix before merge) second path normaliser.** budget.norm (budget.py, def norm) re-implements foreign_write.path_form (foreign_write.py, def path_form: slashes, relative-under-cwd, posixpath.normpath, plus //?/, MSYS /c/x and trailing dots that budget.norm lacks). foreign_write imports budget (`from budget import SHELLS`), so budget cannot import it back at module level: the shared form belongs in hio. Fix: move path_form into forge/hooks/_io.py as `path_form`, keep `path_form = HIO.path_form` in foreign_write, and make budget.norm `re.sub(r"^[A-Za-z]:", lambda m: m.group(0).lower(), HIO.path_form(clean_path(p), cwd if isinstance(cwd, str) else ""))`. Note: path_form resolves a relative path only when cwd is non-empty; with cwd None both sides stay relative, as the old code did.

**F4 (t-9569, Lead's call, not blocking) whole-path case on Windows narrowed.** The old norm ended in `os.path.normcase`, which on nt folds the whole path; the new one folds the drive letter only. Measured with ntpath (Trail 2): `C:/QAFactory/Forge/rep.md` vs `c:\qafactory\forge\rep.md` matched before, not now. The edge says "any other path stays refused", so the builder fits the edge; but on the owner's Windows host the same file in another case is now refused after a cut (the L-142 symptom), and CI is ubuntu-only so nothing shows it. Fix if the Lead wants the old reach: last line of norm `return out.lower() if os.name == "nt" else out`, and a row with `monkeypatch.setattr(budget.os, "name", "nt")` asserting `rep.md` == `REP.md`. Else drop-ok: the edge chose case-exact.

**F5 (t-9569 tests, fix before merge) the budget-hook rows are in the wrong file and rebuild worlds test_hooks.py has.** test_budgets.py is card C1-2 (size_ratchet / universality data joints); the budget hook's rows live in test_hooks.py. Duplicates: `hook_call` = test_hooks.py `call_wall` (in-process, clock frozen at 1e9, sidecar seeded, chdir + GIT_* clean); `SESS`, `BASH`, the four base rows and the patch block of test_long_run_declared = test_hooks.py `SESS`/`BASH`/`hung_world`/`hung`; the `other.md -> 2` assert of test_handoff_forms_pass_after_cut = the `("Write", {"file_path": "other.md"}, 2)` row of test_budget_cut_passes_only_three_moves. Fix: move the four tests into test_hooks.py; long run becomes `hung(tmp_path, monkeypatch, hung_world(wrap(201, 100, age, cmd)))[0]`; resume and handoff rows extend call_wall with a seed dict (last_at, said, handoff); drop CLK, CAPS, side, hook_call, SESS, BASH and the `sys.path`/`import budget` block from test_budgets.py; drop the duplicate other.md assert.

**F6 (t-9569, fix before merge) dead condition.** resumed(): `and st["t0"] is not None` is always true: begin() stamps t0 at the first call and evaluate calls begin before resumed. Fix: delete the clause.

**F7 (t-9569 class, Lead's call) L-104 has a reader and no producer.** The word `forge-long-run` is known only to budget.py; forge/COORDINATOR.md's hung row (the `hung?:` rule, tool B17 (f)) does not say how a run declares itself, and the test's form `python forge-long-run exam` is not runnable. Fix: append to that COORDINATOR.md line: "a run started on purpose carries the word `forge-long-run` in its command line (e.g. a trailing `# forge-long-run`); it is shown as `long run:` until 4 x hung_after_s". Analog, same class as L-142(b), in dispatch.py (def related): `related("`a/b.md` (new)", "a/b.md")` -> False (a trailing backtick survives NEW.sub). Fix `NEW.sub("", x.strip().strip("`")).strip("`")`; drop-ok while the form is unprinted (0 owns/handoff lines of that form in forge/specs and logs, 1 of the wider `(new)` form as positive control).

**F8 (t-9570 tests, fix before merge) half a row with no killing power, one duplicated.** In test_main_checkout_rule_scratch_clone, `got(c, "git checkout side") is None` and `got(r, "git -C <clone> checkout side") is None` pass at base too: `side` is no local branch in the clone, so checkout_letter returns None (base probe: `clone plain: None`). The first is also repeated in the third assert. Fix: use `git checkout -b y2` in the `-C <clone>` form (base `b`, Trail 3) and delete the repeated `got(c, "git checkout side") is None`.

**Analog reported by t-9569 (foreign_write.norm on posix): drop-ok, not a live defect.** path_form does `p.replace("\\", "/")` on every OS and norm lowercases the whole result: `fw.norm(r"C:\QA\x.md")` == `fw.norm("c:/QA/x.md")` == `c:/qa/x.md` (Trail 2). No fix.

## Seam and class notes
- Lead's decisions: resume = gap over wall_stop_s -> implemented as `gap > stop` (3600 keeps the clock, the row covers it). A merely slow worker cannot open such a gap with today's tools (all wall_stop_s are 3600 in forge/caps.json; a foreground Bash call caps at 600 s): estimate, not verified for future tools. Long run up to 4 x hung_after_s: `<=` at 14400, hung at 14401: rows cover both sides. foreign_write: fits except F2.
- The declared lines are not capped by rows_max (k runs -> k lines per check): drop-ok, the Lead starts them by hand.
- AR-27 is touched (other_repository on doubt; resumed on a state without last_at) and honoured; neither commit names it: the Lead's accept note should.
- L-53 guard compares the live journal listing around its own three calls only; a whole-file guard would flake under a live Lead session writing the same journal: drop-ok as written.
- CRLF: all four files LF at base and head (kept).

## Spot-checks
- L-78 at base: clone `git checkout -b y` -> `b` (reproduced the record); head -> None. `-C <main>` from a no-repo dir -> `b` both. `cd <main> && git checkout -b q2` from the clone -> `b` (walk moves the base).
- CI for w/merge-1208b: `gh run list --branch w/merge-1208b -L 3` printed nothing; ratchets not read.

## Trail
- Read: `git diff 5542ac6..f9170ac` (4 files); budget.py evaluate/judge/verdict/allowed/cut_once/resumed/hung_lines; foreign_write.py path_form, norm, git_chain, git_writes, main_refusal, main_rule; _io.py is_main_checkout, checkout_of, journal, genv; test_hooks.py fx, call, call_wall, test_budget_cut_passes_only_three_moves, hung_world, hung; dispatch.py related; worklist L-53, L-78, L-104, L-142; COORDINATOR.md hung row.
1. DoD (control, before any probe): `258 passed, 166 deselected in 14.57s`.
2. scratchpad/t-9575-1/n.py: `fw.norm c:/qa/x.md c:/qa/x.md True` / `old-nt True new False` / `old-nt (new) form False` (the old ` (new)` miss L-142 named).
3. g.py (head) vs gb.py (base copy): `GD clone --git-dir/--work-tree -b: None` vs `b`; `ENV clone GIT_DIR prefix -b: None` vs `b`; `base clone: git checkout -b y b`; `base clone: git -C .../cb checkout -b y2 b`; `CD clone cd main && checkout -b: b`.
4. r.py (temp root): `tamper-cut, no gap: 2` / `tamper-cut, gap 4000: 0`.
5. `dispatch.related('`a/b.md` (new)','a/b.md')` -> `False`, `related('`a/b.md (new)`','a/b.md')` -> `True`.
