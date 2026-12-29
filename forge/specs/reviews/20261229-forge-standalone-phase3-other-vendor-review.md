other-vendor review | model: gpt-6.2-sol | reviewed: 57eddbb84d5582abd618645e24503beb241bf895 | sessions: 3 | parts not read: tests and baselines
spec: forge/specs/20261228-forge-standalone-phase3-spec.md

## Part the installer

part 1: unfit

### Blockers

1. **A moved rule can disappear silently.** In `forge/tools/install.py::moved_notes`, start with an untouched `CLAUDE.md` and a locally edited `forge/tools/job.py`. The release moves a rule from the page into that tool. The page is replaced and the tool stays local. The source never enters `said.pages`, so the plan misses that the rule will stand nowhere. Check removals from replaced and joined pages against the destination bytes that will actually stand.

2. **Startup bypasses destination checks.** `install.py::place_faults` uses the startup targets for ignore notices only. If `.github/workflows` is a directory symlink and the selected workflow is absent, `start_project.py::look_problem` accepts it and `write` creates the workflow through the link. Include all startup targets in the same link, case and Git checks as installer rows.

3. **A failed start can tell the user to delete someone else’s work.** In `install.py::write_out`, if another process creates `forge/BOOT.md` after the startup check, `start_project.py::write` stops at that file. The installer adds *every* startup target to its cleanup commands, including the other process’s file. Have startup return the paths it actually created, including any partially written file, and generate undo from that list.

4. **Adding a part can leave an unreadable manifest.** In an already installed project with its own committed `forge/tools/codex_arm.py`, ask for `--part other-vendor`. `install.py::rows_of` omits the locally owned file from the manifest but retains the part key pointing to it. `release_manifest.py::key_fault` rejects that manifest when `mark` rereads it, after the write. Validate the rendered manifest before offering a code and refuse the incomplete part by name.

### Fix before release

5. **A customized workflow can crash an update.** When the shipped template changes, `install.py::workflow_rows` marks a customized `forge-ci.yml` as `yours`. `moved_notes` then looks up that destination in `release.files`, which holds the template under `forge/start/ci.yml`. Use the template mapping already used by `difference`, or exclude workflow rows from rule-move detection.

6. **A malformed budget table can escape refusal.** A committed `forge/budgets.json` containing `[]`, with no project twin, reaches `install.py::ceiling_notes` as a list and raises `AttributeError`. Validate the effective table’s shape through the shared budget reader before counting.

7. **Approval and staging can cross the intended boundary.** `install.py::plan_code` accepts the same code after switching to another branch with identical affected bytes. `closing` also prints a top-level `git add -A` that stages unrelated edits under `forge/`, and the documented commit-then-revert undo can include previously staged work. Bind approval to the checkout and HEAD. Print exact installer paths and scope the commit and undo instructions accordingly.

8. **Shell and hook instructions overpromise.** `install.py::quoted` wraps a path such as `C:/My ”project` in straight double quotes, but PowerShell treats the embedded smart quote as syntax. Emit shell-specific commands and label the POSIX hook snippet in `install_joins.py::hook_notes`. In `forge/docs/install.md`, “After the write” promises checks after restart even when a project’s custom `core.hooksPath` is preserved. Make that promise conditional on the hooks being wired.

### Edge verdicts

1. **Project files — fails.** Ordinary dirty, staged and ignored managed paths are checked. Branch approval, startup destinations and staging have the gaps above.
2. **Interruption, retry, open session — fails.** Per-file replacement and dirty checks help on retry. Startup undo can delete a concurrent file. Session coordination is advisory.
3. **Local rules, keys, hooks and ceilings — fails.** The part key and moved-rule cases break preservation. Ceiling overrides have a documented project-owned path.
4. **Broken, absent, empty, encoding and line endings — fails.** Readers handle manifest syntax and report converted release bytes. The budget shape above escapes the refusal path.
5. **First install — partial.** An empty Git repository has a startup path. A differing hand copy under `forge/` is refused. Migration from v0.9.0 belongs to phase 5.
6. **Printed commands — fails.** The PowerShell quoting case above breaks the cross-shell claim.
7. **Install page — fails.** Read all sections against the code. Correct the plan-invalidation, staging, undo and hook promises above. The journal warning identifies the ignore rule currently in effect, so qualify it accordingly.
8. **Proof — incomplete.** `forge_build.py::first_commit`, `planted` and `updated` exercise an empty install and an in-page conflict. They can pass with the moved-rule, customized-workflow and interrupted-start defects. Add a populated-project case with a blocked move destination and a recovery check.

Class completeness, axis 1. Manifest validation is shared. Startup and the installer need the same destination checks and write accounting.

Trail. Read the full diff, dispatch documents, install page, relevant sibling code and test witnesses. Commands, probes, shell behavior and live-session behavior were unverified.

## Part the joins and the checks they touch

part 2: unfit

**Blocking findings**

1. `forge/tools/install.py::judge_file` and `json_lines` — An installed `.claude/settings.json` is committed empty, and the next release leaves its settings unchanged. The installer takes F5, keeps the empty file, and prints “not read” without refusing the update. A malformed incoming settings file can also reach the direct replacement path. Validate present project and selected release hook files with `page_merge.hooks` before choosing a file verdict. Preserve F8 for deliberate deletions.

2. `forge/tools/ratchets.py::hook_entries` and `forge/tools/page_merge.py::hooks` — A group with `"hooks": false` passes the shared shape check because `or []` converts it to an empty list. The installer can carry the malformed group into its output and pass read-back with the same interpretation. Treat only missing and null as empty, in the shared reader used by both host settings files.

3. `forge/tools/release_manifest.py::digest_of`, `fault` and `kept_name` — Moving a file from core to an optional part at the same version leaves the digest unchanged. `install.py::version_faults` accepts the altered release and can drop that file from the installed manifest. Separately, line-page rows `a/b.md` and `a~b.md` pass path uniqueness but map to the same kept file. Bind delivery metadata to release identity and enforce unique kept paths in the shared reader. Keep build and start on that reader.

4. `forge/tools/install.py::table_faults` and `forge/tools/project.py::_ceilings` — A release retires a budget row for which the project has a ceiling. Planning rejects the orphaned ceiling and tells the project to edit it. The comparison path already knows how to ignore a ceiling for a retired row, but the planning path supplies no previous general table. Apply that retirement rule during planning and handle the obsolete override in the same plan, showing the edit before writing. Unknown ceiling keys should still be refused.

5. `forge/tools/install.py::write_rows` — A session saves a rule page after its byte check and before `os.replace`. The approved update overwrites the save, and read-back sees the approved bytes. Recheck immediately before replacement and coordinate writes with Forge sessions and concurrent installers. State the remaining restriction for external editors before issuing the plan code.

**Fix before release**

6. `forge/tools/install.py::quoted`, `difference` and `command` — A project named `O'Brien Lab` produces double-quoted Bash arguments containing literal backslashes in `git diff --no-index` on Windows. A path containing both an apostrophe and `$` takes the Bash quoting branch, whose adjacent quoted fragments PowerShell does not pass as one argument. Normalize Windows paths consistently and print separate Bash and PowerShell commands where escaping differs. `install_joins.py::hook_notes` should label its hook snippets as shell-script bodies.

7. `forge/tools/install_joins.py::hook_notes` and `forge/docs/install.md`, “After the write” — A project using `core.hooksPath=.githooks` keeps that setting. The installer prints no integration instructions, and restarting an agent leaves Git using `.githooks`. Show the configured hooks directory and qualify the documentation. “What stays yours” also promises deleted files stay away without the F15 exception. A path dropped from both manifests and shipped again is treated as new.

8. `forge/tools/forge_build.py::updated` — A faulty installer can create an ignored file during the expected conflict stop and still pass the proof. `git status --porcelain` omits it, and the later byte comparison covers the planted rule page alone. Compare worktree contents including ignored files around the stop and check the index separately.

**Edges**

1. **Partial.** The dirty-path checks cover staged, unstaged, ignored and hidden target paths. The write race remains. Branch switching was unverified.
2. **Partial.** Returned write errors have undo output and retries replan. Open sessions and simultaneous writers remain exposed.
3. **Fails.** Hook validation and ceiling retirement fail in the cases above.
4. **Fails.** The manifest reader handles empty, invalid JSON and non-UTF-8 input, but accepts the manifest inconsistencies above. Hook fast paths can bypass validation.
5. **Partial.** The empty-project path and differing hand-copy refusal are wired. Live installation and recovery were unverified.
6. **Fails.** Printed quoting is shell-dependent.
7. **Fails.** The hook and deletion promises exceed the code.
8. **Fails.** The proof can miss writes during a conflict stop.

Class completeness and trail — Read the full part 2 diff, the plan, spec, brief, install page, and the relevant installer, build, project, ratchet and session-start paths. Walked the sibling axis across build, start and install for manifest handling, and across both hosts for hook validation. This was static review. Git state, shell behavior, interruption recovery and live hook loading were unverified. No commands or probes ran.

## Part build, proof, start and pages

part 3: unfit

**Verdicts** — Build and proof: fit_with_fixes. Project start and recovery: unfit. Project data and CI: unfit. Install and first pages: fit_with_fixes.

### Blocking findings

1. **The printed recovery can delete a project file.** `install.py::write_out` adds every planned start target to its cleanup list whenever start exits 1. If an open session creates `forge/project/ROLES.md` after `start_project.py::judge` and before the exclusive create, `write` refuses to overwrite it. The outer undo then includes that path in `git clean -x`, which can delete the session’s file. Return the actual paths created by `start_project.write`, including any partial file it owns, and clean only those. The same ownership check should cover executable files staged by `runnable` and `mark`.

2. **Bootstrap paths bypass the installer’s safety checks.** `install.py::place_faults` uses `started` for ignore notices but leaves it out of the link, case and dirty checks. In a repository with `.github/workflows` symlinked to another directory and no `ci.yml` there, `start_project.py::write` follows the link and creates the workflow outside the checkout. The installer can then report success. Include bootstrap targets and their parent directories in the shared preflight and recheck them at creation. Use the same guard for standalone start.

3. **Broken settings can ship and install successfully.** `forge_build.py::lined` accepts a UTF-8 `.claude/settings.json` containing only `{`. On a fresh install, `install.py::judge_file` takes the new-file path and `json_lines` turns the parse failure into a notice. The write and project-data check can succeed with unusable host settings. Validate incoming hook files with the shared hook parser before offering a plan. Apply the same check to the settings that will stand after an update, including paths that bypass the merge.

4. **CI can clear a project’s deleted job against the wrong revision.** `ci.py::main` loads the current checkout’s jobs, while `check` uses `--head` for release attribution through `project.py::rows`. If the named update commit deletes the project’s built `lint-own` job and the checkout restores it, `check` sees the restored job and misses the deletion. Load the judged list from the named head whenever one is supplied and keep the working-tree path for calls without `--head`.

### Fix before release

5. **Bootstrap mistakes an existing workflow for a failed install.** `start_project.py::targets_of` selects `ci.yml` if its bytes already equal the shipped workflow, then `look_problem` refuses because that path exists. A clean project with a committed copy matching the release should be able to reuse it. Distinguish a tracked, clean match from an uncommitted bootstrap artifact.

6. **Printed commands have shell-specific quoting.** `install.py::quoted` uses Bash quote splicing for `O'Brien project`, which PowerShell does not interpret as the same single argument. This affects stage, diff and recovery commands. `forge_build.py::against` independently uses `shlex.quote` for its mode command. Share a formatter that emits labeled Bash and PowerShell commands, and use it in both tools. Label the hook-chaining snippet from `install_joins.py::hook_notes` as shell-script content.

7. **The install page overstates what a successful run guarantees.** In `forge/docs/install.md`, **Install** promises a new plan if anything changes, although `plan_code` omits unchanged rows and the target root. **After the write** promises active checks after restart, although `session_start.py::set_hooks_path` preserves existing `.git/hooks` and a configured `core.hooksPath` is left alone. **What stays yours** promises a diff every time for an edited program, although an unchanged incoming file gets only a `yours` listing. Scope each sentence to the implemented condition. Carry the hook qualification into `forge/project/first-page.md`.

8. **The release proof can pass while a locally edited tool is overwritten.** `forge_build.py::first_commit`, `planted` and `updated` cover a fresh install and compare the merged rule page byte for byte. They never give both the project and the release a different edit to the same program. They also leave the CI job list unchanged, so release retirement of a built row is unexercised. Plant those cases and assert retained tool bytes, the reported difference, and the expected CI verdict.

### Edge verdicts

1. **Fails.** Recovery can remove a concurrent project file. Dirty, staged, hidden and ignored files on ordinary release paths have checks. Branch switching was unverified.
2. **Fails.** Partial-start recovery can claim another writer’s file. Open-session handling is advisory. Retry was unverified.
3. **Partial.** The proof exercises rule conflicts and a release ceiling raise. The changed CI path mixes revisions.
4. **Fails.** Manifest parsing and release digest checks are present. Malformed settings can pass.
5. **Partial.** The empty install is exercised by the proof. A differing manifestless hand copy has a refusal path, but the committed matching workflow case blocks bootstrap.
6. **Fails.** Apostrophes break the shared-shell command assumption.
7. **Fails.** The install page needs the corrections above.
8. **Fails.** The proof leaves the edited-program and CI-retirement cases open.

Static review of `input/part3.diff` and the cited source. Shell commands, recovery, live hooks, and CI were unverified. No files changed.

## Marks of the Lead, 29.12.2026

Each finding reread at its source on main 57eddbb84; `I` the installer, `J` the joins, `B` build and pages. Read, not run, but where said.

| finding | mark | check |
|---|---|---|
| I1 a rule moved into a tool the project edited, from a page nobody joined | real | `moved_notes` walks `said.pages` alone; a page replaced whole is not there. A line of the plan is missing, no file is lost |
| I2, B2 the start's targets are not looked at for links | real | `place_faults` puts `started` into `writes` only; `link_faults` and `case_faults` get `paths` |
| I3, B1 the printed undo names files the start did not make | real | `write_out`: `new += start[0]`, all targets, at any exit but 2 |
| I4 a part whose key names a file the project keeps as its own | real | `judge_file` gives no row, `parts=here` keeps the key, `key_fault` refuses the manifest when `mark` reads it, after the write |
| I5 the project's own workflow and a changed template | real, the most serious | `moved_notes`: `release.files[path]` for every `yours` row; the workflow's row has a path the release does not hold: KeyError, no update possible |
| I6 a budget table that is a list | to be measured by the fix | `[]` is falsy and passes; a list with an item may reach `.get` |
| I7 the plan code across branches; `git add -A` | taste | the code covers every byte to be written; the printed line itself says "with whatever else is changed there" |
| I8, J6, B6 quoting | partly real | `O'Brien` goes out in double quotes, right in both shells; a name with an apostrophe AND one of `$` `!` `%` is wrong in PowerShell; a typographic quote is rare: dropped |
| I8, J7, B7 the page on hooks | real | `hook_notes` says nothing when `core.hooksPath` is the project's own folder; the page promises the checks from the first session on |
| B7 "shows the difference every time" | real | an unchanged incoming file shows none |
| J1 an empty settings file committed by the project | taste | the plan prints that it is not read; the file is the project's |
| J1, B3 a broken settings file in the release | real, small | `lined` judges UTF-8 only |
| J2 `"hooks": false` in a group | real, small | `group.get("hooks") or []` |
| J3 the digest leaves out the part of a file | real, small | `digest_of` takes path, bit and sha; cheap before 1.0.0 only |
| J3 `a/b.md` and `a~b.md` | taste | the release holds no such pair, its author would see it at once |
| J4 a ceiling of a row the release retired | taste | refused with a door that names the file; one edit |
| J5 a save between the check and the replace | taste | microseconds; the plan asks to let open sessions finish |
| J8 the proof does not see an ignored file | real, small | `git status --porcelain` without `--ignored` |
| B4 the job list of the checkout, not of `--head` | dropped | on CI and in the push hook the checkout is the head |
| B5 a committed workflow equal to the shipped one | dropped | only a project that threw the forge out and kept its workflow; refused with a door |
| B8, I8 the proof plants no edited program | dropped | `test_install.py` holds these cases; the proof is a smoke run |

Real: 12 after joining doubles. None loses a file of the project but I3 (another writer's file, in a race, by a command the person runs).
