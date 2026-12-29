# Build report: the move from the old kit (t-11515ZSB, builder)

Branch `w/t-11515ZSB`, head `2b4344733`, four commits over `9e7e3e61b`. Not pushed.
Commits: `31899f98c` (page, code, tests, changelog), `ef6a993b7` (test rows cut to budget), `8ce5d28a0` and `2b4344733` (page).

## dispatch check
(1) Claims.
- `old is None` in `rule_cuts.run` is the base with no forge: holds.
- `install.py` refuses on `tools/install_parity.py`: holds, but **only tag v0.9.0 has that file** (measured over the 12 public tags). A project at v0.1.0 to v0.8.1 gets no old-kit refusal from the installer. Not changed; see Open.
- The unset plus a session start sets the right hooks path: holds (run).
- "The version stands in docs/ADOPTION_LEDGER.md": partly false. The ledger comes with v0.5.0, and the public `main` holds two fixes after tag v0.9.0 (six tool files), so a v0.9.0 project can differ from the tag with no edit of its own. The page counts equal files instead.
- The stops and the files of the kit: hold.

(2) Fit: one existing row (`.githooks` with no folder, expected the "folder of your own" text) contradicted edge 2; changed per edge 2. Silent edge: the setting held in global config; the printed command carries the scope (`--global`), one row.

(3) Outside owns: a link for the README (below); `forge/hooks/session_start.py` (below).

(4) Mechanism paths: dispatch `mechanism:` line not printed. Touched: `forge/tools/install.py`, `forge/tools/install_joins.py`, `forge/tools/rule_cuts.py` (MECHANISM, MECH), `forge/CHANGELOG.md` (MECHANISM); commits `31899f98c` (all four).

## Items
- DONE page: `forge/docs/move-from-old-kit.md`, linked from `forge/docs/install.md`.
- DONE cuts: a base with no `forge/rule-cuts.json` prints `born: <sha> holds no forge/rule-cuts.json, cuts not judged`, exit 0.
- DONE hooks folder gone: the plan says git runs no hook now and prints the unset command (the test runs it).
- DONE door: names `forge/docs/move-from-old-kit.md`.
- DONE changelog.

## Deviations
- The page is about 125 lines, not about 90 (command fences).
- The page fetches `<address>`, not the public URL: the URL holds the account name and the `ties` check went red on it. The two fixes are fetched by commit id, not by `main`, because the forge release replaces that repository's `main`.
- The kit's hooks come out and the session restarts before any file is deleted: `python tools/<missing>.py` exits 2 (run), which Claude Code reads as a refusal (from Claude Code's hook contract and `forge/hooks/foreign_write.py` "Exit 2 refuses"; not run in a live session).
- `git config --unset core.hooksPath` is step 1, so the kit's commit checks do not stop the move's commits.

## Verification
DoD, after `git diff --quiet HEAD`, at `8ce5d28a0` (the later commit changes the page only):
```
229 passed, 1 skipped in 270.50s (0:04:30)
dod rc=0
```
Red before the code (same three files): `10 failed, 219 passed, 1 skipped` (old-kit row, the hook-folder rows, the base with no forge).

`ci.py --local --head HEAD` at `8ce5d28a0`: exit 1, one red row, `ties`: `move-from-old-kit.md:17: qafactory`; `crap` not judged (coverage not importable); tests and Go rows not run here. After the fix, at `2b4344733`, `--only ties,rule-cuts,refs,words,size,secrets,universality`: all seven `ok`. The full run was not repeated.

Complexity (`crap_ratchet.py --local --list`): `plan` 16, `refused_files` 13, `run` 10, `hook_notes` 6; limit 20.
Test budget against `9e7e3e61b` (numstat added): tests 16, code 18.

## The walk (scratch project: clone of the kit copy; own app, AGENTS.md of 44,862 bytes, ledger, test of a kit tool, exam file; one changed tool; two own lines in the marked block; own hook and permission; hooksPath set; bare origin)
- Step 1: `git switch` -> `Switched to a new branch 'move-to-forge'`; unset rc=0, a second time rc=5; fetch listed `[new tag] v0.1.0 ... v0.9.0`.
- Step 2: counts ended `92 refs/kit/v0.8.1`, `157 refs/kit/v0.9.0`; with the fixes `157 v0.9.0`, `163` the fixed commit (then fetched as `main`).
- Step 3: the settings diff showed the own permission and hook; the block diff showed `+Bread is baked at night.`, `+Never ship a loaf without a label.` and the marker lines. `git show <ref>:.claude/settings.json` failed in Git Bash (`ambiguous argument 'refs\kit\v0.9.0;.claude\settings.json'`), so the page uses `git diff`.
- Step 4: changed against the fixed commit: `.claude/settings.json`, `CLAUDE.md`, `DECISIONS.md`, `tools/usage_report.py`; `git rm` of 159 equal files rc=0; the name search printed `.gitattributes`, `tests/test_dispatch.py`.
- Step 5: plan: `161 new`, own hook `as before`, `agents_md: 44862 of 1024: put a ceiling ...`; write: `written and checked; written: 183 of 183`. A relative `--origin` path was refused (a `file:///` URL was used). Session start: `git: hooksPath set, 2 of 2 tracked executable`. Ceiling and notes committed. `ci.py --local` rc=0 at the first run, `born: a96e437e0e7b holds no forge/rule-cuts.json, cuts not judged`, `ok   rule-cuts`.
- Push of the branch: refused twice for reasons of the scratch setup (remote URL differing from `forge/remote.json`; my copy of the kit is a shallow clone, door `git fetch --unshallow`), then `gates: ok (6 checks)` and `[new branch] move-to-forge`.
- Step 6: refs dropped, 0 left. The way back: `Switched to branch 'main'`, `tools/` back; untracked `logs/journal/` stayed; branch deleted.

`pip install -r forge/ci-requirements.txt` was not run (the packages were present).

## Unproven
A live agent session doing the page; a real project at a version below v0.9.0; GitHub Actions; a POSIX shell other than Git Bash; `git` older than 2.26 (`--show-scope`: the hooks line would be silent).

## Battery (git child)
Inherited `GIT_DIR`/`GIT_WORK_TREE`: `journal.git_rc` drops `GIT_*`; `rule_cuts` gained no git call. Person's git config: the tests point `HOME` at the scratch folder; the global-scope row covers the one value read. `GIT_LITERAL_PATHSPECS`, `diff.relative`: not applicable, no pathspec or diff is read by the new code.

## similar
- `grep hooksPath forge/{hooks,tools}/*.py` -> `install_joins.hook_notes`: changed; `session_start.git_hooks_text`: differs, not owned (it says `wrong: <value>` for a folder that is gone); `start_project` text line: differs, no check.
- `grep 'ratchets.table(|base_doc(' forge/tools` -> `rule_cuts.run`: changed; `ratchets.judge`, `size_ratchet`, `refs`, `ties`: differ, they print `born:` and pass on a base with no forge (seen in the walk's `ci.py`).

friction: install.py plan and rule_cuts: before the walk's two dead stops (no command; 1624 cuts), after none in the walk; counts of calls not measured.

## claim -> source -> its words
- versions v0.1.0 to v0.9.0, block markers in each -> `git ls-remote --tags`, `INSTALL.md` of each tag -> `BEGIN supervised-delegation` found once in each.
- the ledger's line -> kit `ADOPTION_LEDGER.template.md` -> "Kit snapshot revision: `<commit/tag ...>`".
- two fixes after v0.9.0 -> public repo `log v0.9.0..main` -> "v0.9.0 hotfix", "v0.9.0 hotfix 2".
- a kit hook fails with 2 -> run; `forge/hooks/foreign_write.py` -> "Exit 2 refuses".
- the kit's hooks are `python tools/...` -> kit `.claude/settings.json`.
- commit checks of the kit stop commits -> kit `INSTALL.md`, "A note on your first commit" -> "the commit-msg hook ... will stop that commit".
- a forge-path role file kept stays yours -> `forge/tools/install.py` `meet` -> a path not in `KINDS` returns "yours".
- `the old kit is here` -> `install.py` `refused_files`.
- the ceiling -> `forge/docs/install.md`, "The size of the rules".
- `cuts not judged` -> `rule_cuts.py` `run`; seen in the walk.
- the groups, block diff, name search, ref drop -> the walk above.
- every other clone unsets -> `core.hooksPath` is local git config; my conclusion, not run on a second clone.

## Needed from integration
- README (another builder's): `forge/docs/move-from-old-kit.md` beside the install link, for `forge/project/first-page.md`: `A project with the old kit reads [Move from the old kit](forge/docs/move-from-old-kit.md) first.`

## Open
- The installer does not see kits v0.1.0 to v0.8.1 (no `tools/install_parity.py`): it installs beside them. Whether to detect them by another file is a decision.
- snag: the start line says `hooksPath wrong` for a folder that is gone -> no command is given -> `git_hooks_text` to name the unset command.
- Read beyond `given`: `project.rows`, `ratchets.table`, `journal.git_rc`, `session_start.git_hooks_text`, the kit's `INSTALL.md`, onboarding skill and ledger template.
- No loop or process of mine is left running.
