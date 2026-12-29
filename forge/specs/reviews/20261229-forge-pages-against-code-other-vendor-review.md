other-vendor review | model: gpt-6.2-sol | reviewed: fed1136a4eb4df3d7c72a4c92195bc2a3a12a7ae | sessions: 6 | parts not read: none
spec: forge/specs/20261227-forge-standalone-plan.md

## Part a session: start, memory, close

part 1: fit_with_fixes

**False statements**

1. **`session.md` · Compaction — “A fresh start in the main checkout?”** The diagram routes compaction back through a decision that could imply another cleanup. `session_start.py::body` also treats missing or unrecognized `source` as startup, and `can_sweep` allows cleanup on that path. Show the post-compaction return on the no-cleanup path and state that missing or unrecognized sources are treated as startup.

2. **`session.md` · What is printed before the first turn — “The state of the hooks.”** `session_start.py::harness_text` reads `.claude/settings.json`, including when Codex launches the shared script through `.codex/hooks.json`. Call this a check of Claude Code wiring and Git hook configuration. The harness count does not verify Codex hook registration.

3. **`session.md` · Limits — “When several replies in a row each carried a single read-only call.”** `budget.py::scan` takes only token counts from Codex rollouts. The Claude transcript path feeds tool calls to `close_reply`. Attribute this batching reminder to Claude Code.

4. **`session.md` · Unfinished work, other sessions, old processes; `close.md` · When the close was missed — “five rows at most” and “Did it write any journal line?”** `session_start.py::neighbours` uses configurable `rows_max`, whose default is five in `_io.py`. `nb_parts` filters Git hook refusals and budget model and spend marks through `journal.py::no_work`. Both pages should say “five by default.” The diagram should ask whether there is an activity line after those exclusions and show that an unreadable journal can yield `neighbours: unknown`.

5. **`memory.md` · Past conversations — “The text in `text/` is made when you search” and “It covers conversations you held” in the parent or its repositories.** `memory.py::main` refreshes for `find`, `contents` and `refresh`. `archived_sources` does not use Claude desktop app archives as a fallback, even though `archive.py::store_roots` collects those files on Windows. Explain which commands build the text and distinguish the searchable stores from the wider archive.

6. **`memory.md` · Past conversations — “Without one, search reads the records.”** `memory.py::kept_nowhere` permits registry-only `find` when `forge_home` is false, no explicit folder is set and the default path does not exist. An invalid configured location or an existing non-directory at the default path causes `memory_dir` to refuse. State the conditions for the fallback.

7. **`close.md` · The steps of a close — “The full checklist … In its order.”** The table skips `session-handoff` steps 2a and 2b as separate checks and makes the retro unconditional. The skill requires verification in committed `HEAD` before pushing, a list of critic-trail candidates by topic, and allows a brief session to report `retro: skipped` with a reason. Include those checks and the skip rule.

8. **`close.md` · The retro — “Where the conversation’s transcript is on the computer, it also reads from it.”** `retro.py::counts_block` uses `band.py::transcripts`, which searches Claude Code’s project store and its subagent files. A local Codex rollout alone supplies none of those counts. The same limitation applies to calibration’s `calibration.py::session_tx`, which can fall back to stored retro counts.

9. **`close.md` · The retro — “`retro.py check` … fails if the counts differ” and “`sum` … adds up the retros from that day on.”** `cmd_check` and `judged_here` can print `not judged here` and pass when local inputs are missing. `cmd_sum` selects by the recorded window’s **start date**, recounts available inputs and uses stored counts for some unavailable inputs. Describe those conditions so a green check or a weekly total can be interpreted correctly.

**Omissions**

10. **`session.md` · Limits — “After the cut it can still hand back.”** `budget.py::cause_of`, `shell_door` and `resumed` expose other outcomes a worker can encounter. Unreadable budget state or a Write/Edit targeting `logs/budget/` can force a cut. A shell call naming that directory is refused for that call. A gap longer than the wall cutoff restarts the wall clock on the next call.

11. **`session.md` · Compaction — “If that fails, compaction still goes ahead.”** `pre_compact.py::body` reports snapshot failure through `hook_failed`. Tell the reader that the snapshot named at restart may be from an earlier compaction and to check its age and the failure report.

12. **`memory.md` · How a word reaches a later session — “Is there a memory folder?” → “find.”** The diagram skips the refresh that writes searchable copies of eligible live or archived transcripts. `memory.py::refresh` and `update` create `text/` and can search existing text if the refresh lock is unavailable. Show that write step. In **Past conversations**, also explain that `archive.py::settle` can preserve older copies after a transcript rewrite, so removing the host’s copy leaves archived versions behind.

13. **`close.md` · The steps of a close — “Adds the `session_end` line … then commits and pushes.”** `journal.py::vet_secret` refuses matching secret values in the note. With `journal_tokens` enabled by `start_project.py::VALUES`, `journal.py::count_tokens` can attach available token counts by role and model. Say that those counts travel with the journal on push and that a refused note must be corrected before closing.

Static review only. Command execution, live hook behavior, installation variants and the pages’ reported trials were not checked. The verdict is delivered here under the read-only dispatch.

Pages read whole: `session.md`, `memory.md`, `close.md`. Code opened: `session_start.py`, `pre_compact.py`, `usage_line.py`, `budget.py`, `codex_hook.py`, `snapshot.py`, `memory.py`, `words.py`, `archive.py`, `retro.py`, `calibration.py`, `journal.py`, `band.py`, `start_project.py`.

## Part the work: road, roles, journal

part 2: fit_with_fixes

`road.md`: fit_with_fixes  
`roles.md`: fit_with_fixes  
`journal.md`: fit_with_fixes

**False or overstated**

1. **Road / The eight steps — “a designer writes the spec” at three items or files.** `COORDINATOR.md`, Delegation and roles, allows the Lead to draft above that threshold with a `dispatch_skipped` event naming the reason. Say the threshold normally calls for an independent designer.

2. **Road / When the result is a text — “the accept line keeps git’s ids of the text and the page.”** `journal.py::witness` saves a trimmed command-output tail and can withhold it. It validates neither ID. Say to use the `text-result` witness command to print the committed text and judging-page IDs, when a page exists, and check that the stored witness contains them.

3. **Road / When the critic finds faults — “if the corrections change the design.”** `COORDINATOR.md`, Critic gate, requires another plan review when fixes change the **architecture**. The overview diagram repeats the broader “change the design” test. Use the architecture condition in both places.

4. **Road / When the critic finds faults — “the designer writes the spec again.”** The diagram routes two spec rejects straight to the designer and then back to building. `COORDINATOR.md`, Escalation and delegation, gives the re-spec its own task ID. Delegation and roles requires plan criticism for spec edits that change a field, condition or gate’s meaning. Show the separate task and the applicable review before rebuilding.

5. **Roles / How a task reaches a worker — “the launch text it prints.”** The sample quotes the repo-relative `README.md` and `src/app.py (new)` rows. `dispatch.py::header` adds backticks only when the path contains a space, so only the second row is quoted. The page already shows that correctly for `README.md`. The operational mismatch is the DoD: `with_ci_run` appends a local CI command when the job list loads. Show it as a separate backticked command after the primary DoD.

6. **Journal / Acceptance and its proof — “a second accept of a closed task is written.”** `journal.py::write` checks fields, runs any required witness and scans the branch before `judge` emits the already-closed notice. Say a repeat accept that passes the checks is appended with that notice. Likewise, “another command … is … accepted” under *What the journal does not show* means the mismatch alone is a warning.

7. **Journal / Rejects — “a third unless it begins with `escalating:`.”** `journal.py::vet_reject` applies that requirement to every third **or later** non-tooling reject since the last accept or escalation. `reject_attempt` separately stores the lifetime non-tooling count. State both windows. The road’s fix-round section repeats the shortened gate description.

**Omissions**

8. **Road / A critic from another vendor — “runs through a program named” and “a step that is not run is written down.”** `other_vendor.py::adapter` refuses a null setting with exit 2. The skill distinguishes an omitted part from a configured part on a machine without the harness, which queues a local Lead and holds publication for a release. It also sends a Codex-first review to Claude Code. Name both routes and link the setup and quota details. `codex_arm.py::prompt` and `child_argv` show that the task, role instructions and optional `CLAUDE.md` enter the Codex session, with the reviewed files available to its read tools.

9. **Roles / Optional parts with another model — “a release with the part … also sets the key.”** `install.py::parts_here` selects explicitly requested and previously installed parts. `start_project.py::parts_of` supplies keys for whole parts. Say a fresh install selects `--part other-vendor` to get the adapter and `--part api` to get the gateway. `chat_gateway.py::fetch_reply` sends the converted request to the configured upstream under the supplied API key. Link the optional setup pages.

10. **Roles / How a task reaches a worker, and Journal / The life of a task — “a hook … records the launch.”** `.codex/hooks.json` has no post-launch hook. `dispatch_line.py::body` can also report a missed Claude Code entry. Show the manual `journal.py --event dispatch` step in both diagrams. `journal.py::states` leaves a return on a merely prepared task in `PREPARED`.

11. **Roles / A worker’s limits — “warned … and cut at” the defaults.** `budget.py::judge` evaluates caps on tool calls, and `measure` reports unreadable or missing usage. Say that the wall limit is checked on a tool call and the token limit depends on readable usage data.

12. **Road / How accepted work reaches main, and Journal / Acceptance and its proof — “runs the check command.”** `journal.py::word_problems` requires `--done` for an applicable builder card or `--left` describing remaining work. `witness` also requires a run for an unread-role dispatch or an incomplete journal. `secret_gate` can refuse after a passing run if the branch scan cannot decide. Add those branches to the acceptance instructions.

13. **Road / How accepted work reaches main — “then goes to `main` soon.”** `COORDINATOR.md`, Parallel writers, includes cleanup. `session_start.py::sweep_row` and `remove_tree` can remove a closed, merged worktree at a later main-checkout startup, including ignored files. Link the session page’s cleanup conditions. The workflow’s `on` block also includes `v*` tag pushes and manual runs.

Static review only. No commands were available to verify a fresh install, live hooks, provider calls or the examples.

Pages read whole: `road.md`, `roles.md`, `journal.md`. Code opened: `dispatch.py`, `journal.py`, `trail.py`, `other_vendor.py`, `start_project.py`, `install.py`, `codex_arm.py`, `chat_gateway.py`, `dispatch_line.py`, `budget.py`, `foreign_write.py`, `codex_hook.py`, `session_start.py`, `forge/start/ci.yml`.

## Part checks, the project's own ways, the product's description

part 3: fit_with_fixes

**False claims**

1. **checks.md, Four moments.** “The first row is Claude Code” puts write and budget refusals outside Codex. `.codex/hooks.json` wires `codex_hook.py::body`, which calls both `foreign_write` and `budget`. Say which refusals both hosts share and which launch records are specific to Claude Code.

2. **checks.md, At a commit and at a push.** “Looks for secrets by `forge/secret-patterns.yaml`” hardcodes the default. `secret_scan.py::load_table` reads `secret_patterns` from project data. Say the commit, push and CI scans use the configured table, which defaults to that path. An unreadable or invalid table, including block-style YAML, can itself refuse the commit or push.

3. **checks.md, At a commit and at a push / What no program checks.** “Read the start line” does not establish that Git ran a hook, and “reads only what `.claude/settings.json` wires” overlooks Git. `session_start.py::hooks_text` reports Claude wiring, Git’s configured path and tracked executable modes. Say the start line checks configuration and `gates: ok` witnesses a commit-hook run.

4. **checks.md, In CI.** “On the first push of the main branch, in its whole history” uses the wrong condition. `ci.py::whole_history` selects a push to the repository’s default branch whose previous commit cannot be resolved, including a force push with an unavailable old tip. Say “default branch” and explain why making `main` the default matters.

5. **checks.md, In CI.** “`refs`: a reference that leads nowhere” implies general link checking. `refs.py::check` and `scan_findings` use configured scans, skip frozen files and exempt shipped pages from key checks. Say it checks supported references in configured files, subject to allow and legacy rules.

6. **checks.md, Known faults and size limits.** “`--update` removes [a stale row]” misses a consequential write mode. `suppress_ratchet.py::update_with_record`, also used by `vulture_ratchet.py::main`, can add current findings and rewrite the baseline. Product suppressions require an owner word. State both behaviors beside the command.

7. **checks.md, The price of a mechanism / Tests.** “A new … JSON or YAML file in `forge/`” overstates the scan, and “prints both counts” implies branch additions. `size_ratchet.py::items` uses specific globs and configured rows. `figure` prints current nonblank totals for selected product and test files. Describe the configured scope and distinguish those totals from the branch’s test-line rule.

8. **project.md, What a new project holds / What an update does with your change.** “An update does not rewrite” the project files misses `install.py::data_rows` and `install_joins.py::data_file`. Say updates preserve project rules and can migrate `project.json`, fill a null key when an optional part is added, or clear a path when its part is withdrawn.

9. **project.md, See your mistake.** “With a wrong value the commit passes with a warning” fails for `secret_patterns`. `pre-commit::step_body` refuses when `secret_scan.py::load_table` cannot read that key. Also, `project.py::check` treats missing paths as red when `forge_home` is true. State both exceptions here and cross-reference the secret-table rule in checks.md.

10. **product-description.md, What is kept / Commands you may run.** “The five commands … exit 0” with a null map and “`readme` also takes” four flags imply those arguments are optional. `product_docs.py::run` parses required arguments before checking the map, and `--data` overrides it. Show `changes --since <date-or-commit>` and `readme --package <dir> --notes <file> --out <file> --version <version>`.

11. **product-description.md, Does it update itself?** “Neither edited a page … nor said `docs: none`” misses an independent failure. `product_docs.py::named_miss` and `miss_of` flag an ambiguous page name or a known page named but left unedited, even when another mapped page was edited. Without a mapped edit, every mapped-code commit in the landing needs a reasoned `docs: none`.

**Omissions**

12. **checks.md, At a commit and at a push / project.md, See your mistake.** Add the old-history refusal and the local CI limits. `pre-push::step_irreversible` also checks `refs/original/` and configured `old_roots`. `step_ci` uses temporary clean worktrees for pushed tips from a dirty main checkout. `ci.py::fill` and `verdict` leave range/head-dependent jobs unjudged without `--head`, and base-dependent jobs can also be unjudged. The bare `--local` command needs that qualification.

13. **project.md, What an update does with your change / Change a rule.** `install.py::verdict` deletes an unchanged managed file withdrawn by the release and preserves a locally edited copy. `dispatch.py::role_lines` can cut a long role section and prints a pointer to read the rest. Add both outcomes.

14. **product-description.md, How a change reaches a page / Commands you may run.** Insert a workflow-trigger decision before CI in the diagram, using `forge/start/ci.yml`. `product_docs.py::output` runs commands from the map, including when CI needs generated inventory. Say to use a trusted map, and document that `readme` refuses an existing output and requires it beside the package (`readme`, `write_new`).

Static review only. Command output, browser rendering, GitHub behavior and fresh installs with optional parts omitted were not checked live.

Pages read whole: checks.md, project.md, product-description.md. Code opened: ci.py, project.py, all six `*_ratchet.py` files, ratchets.py, refs.py, universality.py, rule_cuts.py, ties.py, product_docs.py, diagrams.py, dispatch.py, install.py, install_joins.py, start_project.py, cloud_start.sh, pre-commit, pre-push, secret_scan.py, session_start.py, codex_hook.py and forge/start/ci.yml.

## Part the first page, the board, the spend page

part 4: fit_with_fixes

`README.md`: fit_with_fixes  
`board.md`: fit_with_fixes  
`spend.md`: fit_with_fixes

**False statements**

1. **README, Where you decide.** “The deletion of a tag or a branch” is not stopped. `pre-push.parse` removes deletions from commit checks, but `body` still runs the remote step and `read_cfg` can refuse a missing `forge/remote.json`. Say that deletions skip the owner-word and CI checks, while the push still needs valid remote configuration. `owner_word` also requires nonblank words and a real calendar date.

2. **README, How an idea becomes merged work.** “Records the command and the end of its output.” `journal.py::witness` can withhold the tail while acceptance proceeds. Say that the journal keeps the command and ordinarily its output tail, with a withholding notice when the secret check requires it. The same promise appears in `road.md`, “How accepted work reaches main.”

3. **Board, What you can set.** “Each is … marked as yours” includes a dragged row. `board.js::backlog` sends only a milestone change when dropped into an empty group. `serve.py::change` then saves milestones alone. Say that dropping on a row saves an owner-set position, while dropping into an empty group changes the milestone assignment.

4. **Board, What you can set and Who changes what.** The state table says an in-work card’s holder changes its state. `worklist.py::hold_refused` and `take_over` let another session take over with a reason and change state. Mention the takeover in the table as well as under “Several writers.” The pane impersonation refusal also applies to Codex through `codex_hook.py::body` and `foreign_write.py::body`.

5. **Board, Questions to you.** “A question … is a card” and an answer leaves it “open.” `worklist.py::question_of` also reads an embedded question on another kind of card. `serve.py::snapshot` includes unresolved questions on held and in-work cards. Say that an answer leaves the card’s existing state intact. `worklist.py::visible_records` also includes in-work and due held cards in ordinary `view`.

6. **Spend, Making the page, and README, What is kept, and where.** “Every conversation on the computer” overstates `spend.py::collect`. Say that it scans the configured Claude Code projects directory and Codex rollouts under `~/.codex/sessions` and `archived_sessions`, with this project’s journal as fallback. It does not read Forge’s transcript backups. Sources are selected in `band.py::everything` and `memory.py::live_sources`.

7. **Spend, Where the numbers come from and What a project sets.** “With … `journal_tokens` false, the journal holds no token counts.” `journal.py::count_tokens` stops adding new counts, while `spend.py::cloud` still reads existing ones. Say that disabling the setting leaves earlier counts available. Enabling it alone does not capture Codex totals in the journal. `journal.py::session_tokens` reads Claude transcripts.

8. **Spend, What is counted once.** “Where it first appears” suggests chronological deduplication. `band.py::everything` visits main files before worker files, then sorts by file modification time and path. `spend.py::Reader.count` keeps the first countable occurrence of each message ID in that scan. Replies without IDs bypass deduplication.

9. **Spend, What a price is.** “It also says so, once” and “a price module that fails costs the price of those replies” need conditions. `spend.py::Totals.unpriced` warns once per distinct reason encountered while pricing. `band.py::prices` disables pricing for the run when the module cannot load. Say that a failure on one bucket can leave only that bucket unpriced.

10. **Spend, What a project sets and What each block shows.** Folder patterns apply case-insensitively to Claude transcripts. `read_codex` and `grow` leave the group unset, and `spend.html::renderOverview` puts those rows under Codex or Cloud. `renderWhere` uses Claude Code data, and its “Most expensive sessions” list ranks by tokens and filters by last active day. State those scopes.

**Omissions**

11. **README, How an idea becomes merged work.** The diagram ends at “merged into main.” Add the PR and CI step between acceptance and merge, and a return path for failed checks. `forge/start/ci.yml` supplies the workflow and `landing.py::main` can fail for dropped merge edits, missing paths or reverted records. The install guide separately tells the owner to require `all-green`.

12. **README, What stands where and Optional parts.** Show that Claude Code journals worker launches through its `PostToolUse` hook, while Codex needs a manual entry. The shipped hook settings differ. Say that a plain install selects core, even from a full release, and requires `--part` for each add-on (`install.py::parts_here`, `rows_of`). The Codex review can send reviewed material to the service, consumes subscription quota, and refuses a null adapter (`other_vendor.py::build`, `adapter`, `session`).

13. **README, What happens around the work.** Link the fresh-start cleanup beside the session diagram. `session_start.py::can_sweep` and `remove_tree` can remove eligible task worktrees, including ignored files, and attempt branch deletion.

14. **Board, What you can set and Questions to you.** Say that hold dates must be after today and within 366 days (`worklist.py::held_date`, `MAX_AHEAD`), and that a variant can require a comment before it will save (`serve.py::chosen`).

Static review only. No files changed. Command execution, browser behavior, hook registration, and install outcomes were not checked.

Read whole: docs `README.md`, `board.md`, `spend.md`, and the release README source. Code opened: `worklist.py`, `serve.py`, `board.js`, `answers.py`, `digest.py`, `open-board.cmd`, `spend.py`, `spend.html`, `band.py`, `memory.py`, `archive.py`, `landing.py`, `journal.py`, `install.py`, `start_project.py`, `project.py`, `other_vendor.py`, `pre-push`, `session_start.py`, `foreign_write.py`, `codex_hook.py`, and `cloud_start.sh`.

## Part install, update, the move | unproved: exit 19

The adapter refused the session's record (a call group without its usage record); the answer is the session's last message, whole, added by the Lead.

part 5: unfit

### False claims

1. **Install → Install. “If anything changed in between, nothing is written.”** `install.py:plan_code` hashes the release digest, conflict texts, planned writes and startup arguments. A change to an unrelated project file does not by itself invalidate the code. Say that the installer replans and requires a new code when the write plan changes. A refusal or a no-op may produce no code.

2. **Install → Install and After the write. “Your own files stay” and “git runs the forge’s checks … from that first session on.”** `start_project.py:look_problem` refuses an initial install if a startup target such as `forge/BOOT.md` already exists. `install_joins.py:_by_key` preserves `disableAllHooks`, and `session_start.py:set_hooks_path` can fail to set the Git hooks path. Say that existing startup targets block initialization and that the reader should verify hook activation before relying on the checks.

3. **Install → Update. “The hook files are joined by key and hook” and a conflict prints “the page, the line and three texts.”** `page_merge.py:JSON_PAGES` limits structured merging to `.claude/settings.json` and `.codex/hooks.json`. `install.py:clash_lines` omits the line number for a conflict without one. Name both files, and distinguish hook conflicts from numbered line conflicts.

4. **Install → What stays yours. “Your own files, `forge/project/`.”** `install_joins.py:data_file` modifies `forge/project/project.json` to add missing optional keys, set unset keys for requested parts, and clear eligible paths for parts the release drops. Name this exception and say to review the planned changes.

5. **Install → What stays yours, Parts. “The plan names the parts left out” and “add `--part ID`.”** `forge_build.py:build` removes excluded parts from the release manifest. `install.py:part_lines` can list only parts present in that manifest, and `install_joins.py:unknown_parts` refuses unavailable IDs. Say that the plan lists available parts not selected and that adding a part requires a release containing it. The release README’s **Optional parts** needs the same qualification.

6. **Move from the old kit → 1. A branch, and the kit’s git hooks off. “Turn the kit’s commit checks off” with `git config --unset core.hooksPath`.** `install_joins.py:hook_notes` distinguishes an effective path from hooks in the default Git hooks directory. Unsetting a local value can expose a path at another scope or reactivate default-directory hooks. Record the original setting, verify which hooks remain active, and restore that setting on rollback instead of always setting `.githooks`.

7. **Move from the old kit → 1, 5 and 6. “The rest [the agent] does alone,” including Git commands after installation.** `foreign_write.py:main_refusal`, `LETTERS`, `add_letter` and `commit_letter` cover broad staging and ordinary commits in the main checkout as well as switches. `install.py:closing` prints broad `git add -A` staging, which can include unrelated changes. Have the person review the staged paths and perform the commands that the active agent hook refuses.

8. **Move from the old kit → 2 and 4. “Take the last line,” then “Equal to the kit’s: they go.”** The printed shell sorts by match count and supplies no minimum or tie check. Even zero matches can produce a winner. It counts and deletes by full `git ls-tree` row equality, including mode, blob and path. The deletion filter also omits the history paths the prose promises to keep. Require a confirmed kit baseline and explicitly exclude the promised history before deletion. Shell execution and actual tag contents were **not checked**.

### Omissions

9. **Install → Update and What stays yours.** Explain that an update deletes untouched files removed from the incoming release, including files of an installed part the incoming release omits. Edited copies survive. Older releases, a different digest for the installed version, and damaged delivered baselines can also stop the update. `install.py:verdict`, `rows_of`, `version_faults`, `kept_faults`.

10. **Install → After the write; release README → Start.** State that the trunk must be `main` for the supplied push checks. For migration from another trunk name, give the rename and remote setup step before the branch is pushed. Also explain that a migration branch push alone does not trigger the bundled workflow and that a PR does. `start_project.py:closing`, `pre-push`’s trunk refusal, `forge/start/ci.yml` triggers.

11. **Install → After the write.** Tell Codex users to review and enable the project hooks, then confirm the start output. Link cloud users to `forge/CLOUD.md` and the cloud startup script for shallow clones and the Python environment. Both hosts configure `SessionStart`, and Git hook activation depends on that handler running. `.claude/settings.json`, `.codex/hooks.json`, `session_start.py:git_hooks_text`, `cloud_start.sh:clone_step` and `environment_step`.

12. **Release README → Optional parts.** Say that `api` forwards Claude Code requests and tool results to the configured endpoint using its API key. Say that the optional Codex reviewer gets a scratch copy of the selected commit, task and supplied inputs for a model session. `chat_gateway.py:convert_request` and `fetch_reply`, `other_vendor.py:build` and `session`.

Static review only. Fresh installs, updates, migration commands, GitHub checks and live host behavior could not be run.

Read whole: `install.md`, `move-from-old-kit.md`, `first-page.md`. Code and configuration opened: `install.py`, `install_joins.py`, `page_merge.py`, `release_manifest.py`, `start_project.py`, `forge_build.py`, `forge-build.json`, `forge/start/ci.yml`, `ci.py`, `rule_cuts.py`, `project.py`, `journal.py`, `session_start.py`, `foreign_write.py`, `codex_hook.py`, `pre-push`, `cloud_start.sh`, `chat_gateway.py`, `other_vendor.py`, `.claude/settings.json`, `.codex/config.toml`, `.codex/hooks.json`.

## Part what stands on no page

part 6: fit_with_fixes

1. **Cloud launch can push a branch before the session starts.** `session.md`, “Where it differs,” describes the cloud startup text and points to `forge/CLOUD.md`. `forge/tools/worklist.py::take_road` can fetch from `origin`, commit the reservation and push a `cloud-take/` branch. `take_lines` tells the Lead to open the PR and rerun after landing. The cloud instructions require `start: ready` before launching. Put this in “Where it differs” so the owner can see what gets sent and when to start the session. Searched `worklist.py take`, `start: ready`, `cloud:`, `--take-over` and `origin/main`.

2. **An update can delete a previously shipped file.** `install.md`, “What stays yours,” covers files the user deleted and programs the user edited. `forge/tools/install.py::verdict` also selects deletion when the next release drops a file whose installed content still matches the old delivery. `write_rows` removes it during `--write`. Add that case under “Update” so a planned deletion is recognizable before approval. Searched `removed from`, `gone from`, `no longer ships` and deletion near update wording.

3. **Dispatch and acceptance have an undocumented work-list step.** The example in `roles.md`, “How a task reaches a worker,” works with an empty list. Once there is a live queued card, `forge/tools/dispatch.py::work_of` and `missing_work` require a card or `--work "none -- <why>"`, with an earlier value reusable on retry. For a first builder acceptance tied to a card that is still open, `forge/tools/journal.py::word_problems` and `card_fields` require `--done` for that card or `--left` before running the witness. Add both branches to the task flow and the second to `journal.md`, “Acceptance and its proof.” Otherwise the examples leave the Lead without the required flags on a working project. Searched `--work`, `linked card`, `ties … card`, `--done`, `--left` and `nothing left`.

4. **Read-only Codex review still sends and records project material.** `forge/other-vendor.md`, “Run one review,” explains which files the critic can read. `forge/tools/codex_arm.py::prompt` puts the task, critic instructions and `CLAUDE.md` when present into the Codex request. File contents read by the model can reach the service. `session` sets a call-log path in the separate home, `forge/tools/tree_tools.py::answer` logs tool arguments there, and `forge/tools/other_vendor.py::publish` can copy that log to `--out`. Add this to “Run one review” so the owner can decide what to submit and where to keep the resulting records. Searched `sent to`, `vendor service`, `transcript`, `call log`, `tool arguments` and `calls.jsonl`.

5. **The second-vendor review has a handoff and a spending ceiling.** `road.md`, “A critic from another vendor,” lists when the review is owed. The skill alone explains that a Codex-first review routes to a Claude Code critic, that a cloud Lead with a configured adapter but no harness queues a local review, and that a release waits for it. It also requires the owner’s word above six sessions per step and records any unread parts. `forge/tools/other_vendor.py::write_part` and `spent` maintain the multipart verdict and session count. Add the handoff and ceiling to the road so the owner can tell what waits and what the planned review can spend. Searched `reverse`, `queued`, `--for lead`, `parts not read`, `unread` and `six sessions`.

6. **The landing check has a Git version requirement.** `install.md` lists Git as a prerequisite, and `checks.md`, “In CI,” lists the `landing` check. `forge/tools/landing.py::auto_merge` uses `git --attr-source` to replay merges. The tool records Git 2.43.0 as its tested minimum for that operation. Add the conditional requirement to both headings so someone whose checks passed before their first merge can diagnose a later `cannot judge`. Searched `2.43`, `attr-source` and `older git`.

**Candidate to omit:** `refs.py cards`. The shipped CLI prints card IDs marked `not built`. Searches for `refs.py cards` and `cards_not_built` found the implementation and references in home-only material, including `carry.py`, which the release list excludes. Searches also found `refs.py check` in the shipped CI table and agent rules. No shipped caller or public page for `cards` surfaced in those searches. Dynamic use remains unverified.

**Files opened and coverage:** Read the standalone plan in part, the release list and build manifest, the source release README, BOOT and coordinator excerpts, both host hook configurations, CLOUD, both optional pages, the other-vendor skill, and the documentation and source passages cited above. Other hooks, tools, role files and skills were sampled by search. Remaining release files, including most data files, tests and assets, were seen by manifest name alone. No commands were run and no handoff file was written.

## Marks of the Lead, 29.12.2026

Each finding reread at its source on fed1136a4. Read, not run, but where said. "small": a clause mends it.

| finding | mark | check, and what is done |
|---|---|---|
| S1 the diagram after a compaction | taste | the diamond answers "no" there; a start with no source is the host's fault, no reader meets it |
| S2 the hook count is Claude Code's | real, small | `harness_text` reads `.claude/settings.json` alone; said under Codex |
| S3 the one-call reminder | real, small | `scan(codex=True)` takes usage only: Claude Code named |
| S4 five rows; "any journal line" | real, small | `limits.json` `rows_max`; `no_work` leaves a hook's marks out: "by default", "any other line" |
| S5 when the text is made; the desktop app | real | `archive.py` head names the desktop app's own records, the page does not; `archived_sources` leaves them out of the search |
| S6 search with no folder | real, small | `kept_nowhere`: a folder that is named and absent is refused |
| S7 the checklist | real | steps 2a, 2b and the skip of the retro (skill, step 6) stand in no row |
| S8 the retro reads Claude Code's transcripts | real, small | `band.transcripts` |
| S9 `check` and `sum` | real, small | `judged_here` drops what this computer cannot recount; `cmd_sum` compares the window's first day |
| S10 forced cuts, the clock after a pause | taste | no person meets them; the refusal text says why |
| S11 a snapshot that failed | real, small | `pre_compact.body` goes on: the name printed is an older file's |
| S12 the copy step in the diagram; older copies | real, small, in part | `archive.py` keeps the version before a rewrite: said; the diagram stays |
| S13 token counts at the close | real, small | the journal page says it, the page on the close does not |
| W1 a designer at three items | real, small | the rule lets the session write it with a reason in the journal |
| W2 git's ids in the accept line | real, small | the line keeps what the command prints; the rule's command prints them |
| W3 "change the design" | real, small | the rule says architecture; both pages |
| W4 the spec written again | real, small | a spec edit is read by a critic like a spec |
| W5 the printed launch text | false | the page shows `...` where the text is shortened |
| W6 a second accept | taste | the checks before it are told above on the page |
| W7 "a third" | real, small | `vet_reject`: `n > 1`, so each later one too |
| W8 the other vendor's step | real | a machine without the tool, a release that waits, and that the files go to that vendor stand nowhere |
| W9 how a part comes | real, small | `parts_here`: only the parts asked for with `--part` |
| W10 the launch line in Codex | real, small | `.codex/hooks.json` has no hook after a launch |
| W11 the limits measured on calls | taste | the session page says it |
| W12 `--done` or `--left` | real, the most serious of the part | `word_problems` refuses a builder's accept without one of them; no page says so, and the page's own example would be refused |
| W13 the cleanup; when the workflow runs | real, small, in part | the cleanup stands on the session page; the `v*` tags and the run by hand are added |
| C1 (checks 1) Codex refuses too | real | `codex_hook.body` calls `foreign_write` and `budget`; the page said "fewer hooks" and left it out |
| C2 the table of secrets | real, small | `load_table` reads the key `secret_patterns`; a table it cannot read refuses |
| C3 what shows that git ran the hook | real, small | only `gates: ok` does; the start line reads the settings |
| C4 the whole history | real, small | `whole_history`: the default branch, a forced push too |
| C5 `refs` | real, small | it reads the files `forge/refs.json` names |
| C6 `--update --record` writes new rows | real | `update_with_record`; a product row asks for a record of the person's words |
| C7 which files are a mechanism; the counts | real, small | `FORGE_MECH`; `figure` prints totals of the project |
| C8 an update and `project.json` | real | `install_joins.data_file` adds, fills and empties keys |
| C9 a wrong `secret_patterns` | real, small | the commit hook refuses on it |
| C10 the flags of `readme` | real, small | all four are required |
| C11 a `docs:` line of a page not edited | real, small | `named_miss` |
| C12 old history; `--local` alone | real | `step_irreversible` reads `refs/original/` and `old_roots`; without `--head` some jobs are not judged |
| C13 a withdrawn file; a long role section | real in part | `verdict` deletes an untouched file the release dropped: said; the 6,000 bytes stand on the roles page |
| C14 the trigger in the diagram; the map's commands; `readme` | real in part | the listing commands and the place of `--out` are said; the diagram shows a page's road, the trigger stands on the checks page |
| R1 (README 1) a deletion | false | the sentence speaks of the owner-word line, which a deletion does not need |
| R2 output held back | real, small | `witness`; README and the road |
| R3 a drop into another milestone | real, small | `placeAt`, `dropTarget`: the card takes that milestone |
| R4 take-over; the pane rule in Codex | real in part | the rule holds in Codex: said; the take-over stands under Several writers |
| R5 a question on another card | real, small | `question_of`; `visible_records` shows in-work cards too |
| R6 "every conversation" | real, small | the two hosts' folders, not the archive |
| R7 counts from before | real, small | `cloud` reads what the journal holds |
| R8 "where it first appears" | taste | older files come first, a session before its workers |
| R9 the words on a price | real, small | once a reason; a module that cannot be loaded leaves no money at all |
| R10 the groups, the twelve sessions | real, small | case is not looked at; Codex and cloud rows have no group |
| R11 the pull request in the picture | real | the road from accept to main left out the checks on GitHub |
| R12 the parts | real, small | they come only when asked for; what the other vendor reads leaves the computer. The journal of launches stands on the roles page |
| R13 the cleanup at a start | taste | the session page has it, and this page links there |
| R14 the bounds of a date, a variant's comment | real, small | `MAX_AHEAD`, `chosen` |
| I1 (install 1) the plan code | real, small | it stands for the plan, not for the whole project |
| I2 a start target that stands; hooks switched off | taste | the program refuses and names the door; the checks page says how to see that the hooks run |
| I3 the two hook files, a stop with no line number | real, small | `JSON_PAGES`, `clash_lines` |
| I4 `project.json` | real | as C8 |
| I5 parts of this release | real, small | `part_lines` knows only those the release holds |
| I6 hooks of your own in `.git/hooks` | real, small | they run again once the setting is out; the kit's setup sets the local one, so the rest is taste |
| I7 commits by an agent | real | once the forge is in, a commit that names no files is refused |
| I8 a count of 0; the history paths | real in part | 0 is now a stop; a file equal to the kit's holds no history of the project |
| I9 what an update takes away and refuses | real | as C13; an older release is refused |
| I10 the name `main` | real | `pre-push` asks for it; install and the move say it now |
| I11 Codex's review of hooks; cloud | real, small | both named after the write |
| I12 what leaves the computer | real | both parts, on the release's first page |
| N1 (no page 1) the branch of a cloud take | real, small | `take_road` pushes it; the session page says so |
| N2 a file the release dropped | real | as C13 and I9 |
| N3 `--work`, `--done`, `--left` | real | as W12; the roles page names `--work` |
| N4 what the Codex review sends and keeps | real | `codex_arm.prompt`, `other_vendor.publish`; the part's own page says it now |
| N5 the ceiling, the other direction | real, small | on the road |
| N6 the version of git | real, small | `landing.py`: 2.43.0 is the floor it was measured at |
| N7 `refs.py cards` as a thing to omit | taste | a few lines inside a program that ships for its `check` |

73 findings: 63 real (each mended in the same round, on the pages), 8 taste, 2 false. S and W: parts 1 and 2; C, R, I, N: parts 3 to 6.
