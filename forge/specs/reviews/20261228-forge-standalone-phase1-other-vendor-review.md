other-vendor review | model: gpt-6.2-sol | reviewed: 79ca2c6a0182997e7b354e2dd6be2aac5519d8a0 | sessions: 6 | parts not read: tests, measure, forge/project pages, calibration.md, PRINCIPLES.md
spec: forge/specs/20261227-forge-standalone-phase1-frame-spec.md

## Part stores

part 1: unfit

**Blocking findings — failure class: capability**

1. `forge/tools/words.py` — `read_registry`, `resolve_id`, `lookup`, `id_cause`; `forge/tools/worklist.py` — `done_fields`. Put the same decision ID in both registries, with a different decision in each. `words.py resolve` refuses the duplicate, but `resolve_id` takes the project copy from `by_id`. `worklist.py set --state done --answer <id>` can then seal a question with that ambiguous answer. An equal duplicate left by an interrupted promotion also passes through `resolve_id`. Use one lookup that detects a collision for the requested ID before returning a record. Give the CLI and worklist callers the same recovery door.

2. `forge/tools/ratchets.py` — `suffixed`. Configure a real directory `checks.py` with the `test-lines` capability and put `test_api.py` inside it. The helper treats `checks.py` as a file because of its suffix. `files_of` discards the directory, and the size ratchet omits its tests. The same issue affects suppression and Go scans. Always emit the recursive pattern and add the literal pattern when the suffix matches. The existing file filter can distinguish the directory from a single configured file.

**Fix before merge**

3. `forge/tools/worklist.py` — `not_in_chat_language`. With `chat_language` missing, null, or set to a number, a question or hold condition containing a Cyrillic letter bypasses `project.read` and can be saved. English text reaches the reader and is refused for the same configuration. Read `chat_language` before inspecting the text on both paths. Apply the Cyrillic check only when the validated value is `ru`.

4. `forge/tools/project.py` — `load` and `DOOR`. Delete `project.json` from an established, uncommitted starter project whose worklist and registry still exist. The diagnostic offers restoration from Git or `start_project.py`. Git has no copy, and `start_project.py::look_problem` refuses while either store exists. Reserve the starter command for fresh trees and give an existing project a direct repair door that preserves its stores.

5. `forge/tools/words.py` — `id_cause`; `forge/tools/worklist.py` — `resolve_refusal`. When `forge/forge-words.yaml` is unreadable, a worklist source that names a valid word gets a generic message about `forge/owner-words.yaml` and a door to cite another ID or record one. Every lookup remains blocked, and `append` also refuses while the shipped half is unreadable. Preserve the failing filename and read error in `id_cause`, and give callers a repair or restore door for that half.

**Dispatch edges**

- **No product folder:** Holds on the traced null path. `rule_files` uses the forge roots and `mismatch` skips product-based scope checks. A null design gets a listed notice.
- **No plan page:** Holds for a BOOT plan citation with `plan_page: null`. `boot_findings` lists the skip once. A configured unreadable page produces exit 2 with its path.
- **No documentation map or remote:** Outside the four changed modules’ consumer paths. Dispatch and push behavior remain unverified.
- **English chat and a project’s own record tag:** English question and hold text passes the language check with `en`. `judged_record` supplies the caller’s session and IDs from both halves to `journal.next_id`. Tag issuance was traced to that call and was not run.
- **Null, absent, or broken keys:** The shared reader distinguishes these per `KEYS`. Missing and ill-typed requested keys refuse, and unrelated faults are printed. Empty `code` is reported while the ratchet still checks its baseline. Finding 3 is the worklist exception.
- **Registry pair:** Ordinary reads name an unreadable half. The promotion writer writes the receiving half first, and a repeated explicit promotion can remove equal copies left by a cut. Duplicate resolution and refusal guidance fail as described above.
- **Unreadable hook payload:** Outside this diff. Hook behavior remains unverified.
- **Working refusal doors:** Fail in findings 4 and 5.

**Trail:** Read all of `input/part1.diff`, the frame and N14 close specs, the project data, and the relevant source paths. Walked axis 1 across registry lookup, worklist writes, and ratchet glob consumers. Static review only. CLI exits, Git merge behavior, hooks, and the promotion retry were not run.

## Part dispatch and journal

part 2: unfit

**Blocking findings**

1. `forge/tools/dispatch.py::carry_line` and `carry_problems`, `forge/tools/carry.py::ledgers`. A project sets `carry_ledgers` to `ops/carry` and puts its valid ledgers there. Both dispatch creation and header validation still use the fixed `forge/specs/recon/carry` folder. With that folder absent, creation or row validation fails. If an old copy remains there, both can judge stale rows. Make `carry.py` resolve the configured folder and have both dispatch paths use that reader.

2. `forge/hooks/dispatch_line.py::not_a_worker` and `plan`. A `general-purpose` launch has description `scout: t-41ABC` and a prompt headed `task: t-42ABC`. The prompt qualifies the launch as a Forge dispatch, then `plan` takes the ID from the description. If both tasks are prepared, the hook journals the worker against the wrong task. Parse the prompt header with the shared dispatch parser and require matching IDs before writing.

3. `forge/hooks/dispatch_line.py::body`. If the journal is busy after a valid launch, the hook tells the Lead to prepare again. The recovery text includes a literal `%s`, leaves `<id>` unresolved, and omits the known session. Re-preparing also does not repair lock contention. For a busy journal, print a complete retry command for the same task, session, and launch note. Keep preparation advice for a confirmed missing prepare.

**Other findings**

4. `forge/tools/journal.py::secret_gate`. With a valid secret table and an unrelated broken key such as `docs_data: 7`, the scanner can return success and emit the configuration fault on stderr. The journal discards that output. Forward the scanner’s diagnostics on success so the accept can proceed with the required warning.

5. `forge/tools/dispatch.py::with_ci_run` and `ci_lines`. In a repository with local `main` and no remote, the generated DoD promises checks against `origin/main`, but its command resolves no base. Base-sensitive checks therefore lack the comparison the dispatch advertises. Resolve the local comparison through the shared CI base logic and print the base used. `journal.py::pick_base` already handles this repository state for acceptance.

6. `forge/hooks/budget.py::body`. Malformed JSON produces a stderr message and exit 0. The hook’s `additionalContext` channel is the visible channel for successful calls, so the Lead can miss that the budget check did not run. Emit the warning there as well, preserving exit 0. `dispatch_line.py::tell` already demonstrates that behavior for the sibling hook.

7. `forge/tools/dispatch.py::memory_lines`. With `chat_language: en`, the command correctly supplies `--ru none`, but the dispatch still requires a brief field headed `Память`. Render the English label from the same language selection as the command. Keep the existing option names.

8. `forge/tools/journal.py::blocker_lines`. A critic return note `blocker: none -- all items fit` triggers instructions to reject and re-review. The regex accepts a bare `none` or one followed by selected punctuation, but misses the reason suffix. Read the verdict token in its field and treat `none` with a reason as clear.

**Edges and verification**

- **No product folder, plan page, or documentation map.** With `product_root: null`, the product-only dispatch conditions are off. `plan_page` is outside these consumers. `docs_data: null` suppresses the docs hint as specified. For a configured but unreadable map, dispatch prints the path and the error.
- **No remote, English chat, own record tag.** The first two are partial passes with findings 5 and 7. A fresh project with `forge_home: false` and numeric `first_task` skips the shipped registry when seeding and gets a session-derived tag. The hook accepts the supported tag format. The mismatch in finding 2 breaks end-to-end task identity.
- **Null, absent, or broken keys.** Dispatch and journal use the shared schema reader. Dispatch stops on missing or invalid keys it consumes. Journal requires `forge_home` for issuance and reads `first_task` on the first issue. Null module omits its extension, null carry reports the skip, null product rules omits the citation, and null measure root removes the measure exclusion silently. Findings 1 and 4 cover failures after schema validation.
- **Paired stores.** Dispatch reads joined CI rows through `ci.jobs`. Journal issuance samples raw task-number sources under the journal lock and includes both word files at home. Registry writing and recovery are outside this diff. **Unreadable payload and refusal doors** are partial passes under findings 3 and 6.
- **Class completeness.** Followed axis 1 across the carry readers, dispatch ID carriers, both launch hooks, and the CI and acceptance base readers. Reviewed the full `input/part2.diff` and traced the affected source paths. Commands were unavailable, so live hook delivery, actual journal writes, and no-remote CI remain unverified. `probe: none -- command execution unavailable`.

## Part hooks

part 3: unfit

**Blocking**

1. `forge/hooks/git/pre-push::step_irreversible` rejects a project whose trunk is `trunk`. Once the project configures its first remote, the hook still passes `refs/heads/main` to `git rev-list` even when that ref does not exist. Git fails and the hook tells the user to fix Git. Resolve the project's configured trunk before walking history, and name the missing setting or ref if it cannot be resolved. Use that same ref in `push_base` and the recovery instructions.

2. `forge/hooks/git/pre-push::read_cfg`, `old_roots`, and `DOORS["remote"]` give an incomplete first-push recovery. In a project with no `forge/remote.json`, following the door and supplying `origin` and `measure_cleared` gets past `read_cfg`, then fails at `old_roots`. The second refusal points back to the same incomplete door. Name all three fields and say that `old_roots: []` is valid for a project with no retired roots. Local startup already reports a missing remote-tracking ref and continues.

**Fix before release**

3. `forge/hooks/git/pre-push::docs_misses` discards the reason a documentation check was skipped. With `docs_data: null` and an available base, `product_docs.py` exits successfully and explains that the project keeps no map. The hook keeps only `miss:` blocks, so the explanation disappears. With no base, the hook reports only `no base`. Carry the tool's explicit skip outcome through as a visible advisory.

4. `forge/hooks/git/pre-push::step_ci` and `docs_misses` can report against the wrong documentation map. Push a branch that adds a map while the checked-out branch has `docs_data: null`. The hook passes the pushed SHA as `--ref`, but `product_docs.py::run` reads the settings and map from the checkout. The new branch's documentation obligations are skipped. Read the map and its settings at the pushed SHA, and pair each head with its own base. Keep the docs check advisory.

5. `forge/hooks/git/pre-push::clearance_refusal` reaches both word registries, but its recovery message can send the reader to the wrong one. Give it a valid tagged clearance id and a malformed `forge/forge-words.yaml`. `words.id_cause` refuses the lookup, drops the error identifying the damaged half, and names `forge/owner-words.yaml` in the resulting diagnostic. Preserve the failing half's diagnostic and tell the reader to repair it before retrying. Keep the joined lookup and the refusal for an id in both halves.

6. `forge/hooks/git/pre-push::owner_word` and the release and other-remote doors disagree on input format. An English commit trailer such as `owner-word: Approved for release 2026-12-28` follows the advertised shape and is refused. The parser accepts English text enclosed in guillemets. Print the accepted form in both doors and reuse it for clearance guidance.

**Edge verdicts**

- **No product folder or plan page:** holds in this slice. Startup omits a null design, and the hooks have no direct plan-page dependency.
- **No docs map or remote:** local startup continues. The docs advisory and first-push recovery have the gaps above.
- **English chat and a project-specific record tag:** English wording and a valid three-letter tag reach the common readers. The trailer-format and registry-diagnostic gaps are above.
- **Null, absent, and broken keys:** direct hook consumers distinguish a valid null or empty list from a fault. A null scan table is refused as specified. Missing or malformed consumed keys are reported, with refusal for Git gates and a warning for interactive hooks. The docs advisory loses its null outcome.
- **Registry pair:** clearance reads the joined pair and refuses an unreadable half or a duplicate id. Registry writes and merge recovery are outside this slice.
- **Unreadable payload:** `session_start` and `foreign_write` warn and continue. Pre-push refuses unreadable input. Pre-commit reads the index directly.
- **Refusal doors:** the typed scanner refusals name the key or table. Remote, release, and clearance recovery need the fixes above.

**Trail:** Read all of `input/part3.diff`, the phase specifications, and the relevant hook and tool bodies. Traced the shared project reader, push steps, docs command, and joined word lookup. Commands were unavailable, so hook execution, timing, output limits, and host behavior remain unverified. No files changed.

## Part checks and ratchets

part 4: unfit

**Blocking findings**

1. `forge/tools/refs.py`, `scan_findings` and `key_findings`. In another project with a card and a configured plan page, a shipped page containing `plan 3.2` can make `refs check` exit 2 if the configured page is unreadable, even when no local text cites it. The resolver runs before the shipped-file filter. An unreadable work list can likewise abort resolution of a shipped `L-` citation. Decide which citation kinds to judge before resolving them. Keep line-reference checks on shipped pages and report the skipped citation kinds.

2. `forge/tools/refs.py`, `card_states`. An adopter creates a local B1 that owns `src/new.py`, which has yet to be built. If a shipped Python file carries `# card: B1`, that file puts B1 in `named` and removes it from `refs cards` output. Reuse the shipped-file classification from `refs check` when collecting build evidence. A local file naming B1 should still clear it.

3. `forge/tools/landing.py`, `reverted`, `stored`, and `went_back`. If a regular commit deletes `forge/owner-words.yaml` and leaves its records out of `forge/forge-words.yaml`, the path check allows the deliberate deletion and `reverted` skips the record check. Compare the union whenever either registry changes, including when a half disappears. The same trace exposes two neighbouring defects. Conflicting copies of one ID silently collapse to the last half read, so refuse that ambiguity with both paths named. If a record moves and reverts a field in the same commit, the repair command points to its head registry at the merge base. Print the base registry path for recovery.

4. `forge/tools/size_ratchet.py`, `rows_at` and `items`. Take a base whose `project.json` exists but has malformed `code`. At head, repair the key while dropping a path from a `uses`-based budget. The comparison resolves both sides with the repaired scope, so neither the narrowing note nor the raise check sees the loss. `items` also discards the fallback diagnostic by omitting its output callback. Refuse malformed settings at the revision being judged. Keep the compatibility fallback for a genuinely absent historical file and report it wherever used.

5. `forge/tools/rule_cuts.py`, `changed` and `refusal`. Remove a rule and delete `tools/guard.py` under a `rule-code` root. A matching `rule-to-code:` declaration naming the deleted file covers the cut because `git diff --name-only` includes deletions. Require the destination to exist as a file at head as well as being changed and in scope.

6. `forge/tools/ties.py`, `run`. Restore a pre-close baseline and exactly the ties it allowed, then check against a pre-close `--base`. The baseline exists on both sides, so the closure check lets it through and the regular scan can accept every restored tie. With no base, the closure check is skipped entirely. Enforce the closed state in the current home check independently of the selected base. Keep historical comparison for auditing the original deletion.

**Other findings**

7. `forge/tools/suppress_ratchet.py`, `of_product` and `scan`. With `product_root: null`, a suppression receives ordinary baseline treatment, but the tool never tells the reader that product-specific owner-word review was skipped. Emit that note once while keeping the ordinary scan active.
8. `forge/tools/universality.py`, `text_judge`. A release-text file containing U+052F alone exits 0 because the matcher stops at U+04FF. Use Cyrillic script coverage for the text command, including Cyrillic Supplement.

**Dispatch edges**

- No product folder: supported by the general scope readers. The missing suppression note is finding 7. The factory Go checks and factory-mode universality scan are project tools under the frame.
- No plan page: a null key gives a note when a citation is reached. A configured unreadable page should refuse local citations. Finding 1 shows where that refusal also reaches shipped text.
- No documentation map: outside this part’s consumers. No remote: a local `--base <ref>` works by inspection. Without a resolvable default, base comparisons report the omission and landing refuses.
- English chat and a project’s own record tag: the reviewed reference grammar accepts any three-capital tag. Chat-language behavior is outside this part.
- Null, absent, or broken keys: the shared reader distinguishes these states for consumed keys. Historical size settings are the exception in finding 4. Split JSON readers use one revision for both halves. Registry moves, losses, and ambiguous copies have the defects in finding 3. This diff changes registry readers. Registry writers and unreadable hook payloads are outside the slice. The moved-record recovery door fails as described in finding 3.

**Class completeness and trail.** Read all of `input/part4.diff`, the phase plan and frame provisions for this slice, N14, and the supporting readers. Walked axis 1 across reference checking and card discovery, registry presence and field history, historical scope consumers, and the shared ratchet driver. No commands or probes ran. Exit behavior is traced from source. Live Git behavior, hook behavior, analyzer output, and CI remain unverified.

## Part start, CI, board

part 5: unfit

**Blocking findings**

1. `forge/tools/ci.py`, `tests_value` and `fill`. An existing test directory named `--help` passes project path validation and is inserted as a bare argument. Pytest prints help and exits successfully without running the tests. Prefix repository-relative test paths with `./` before shell quoting so they reach pytest as paths. Apply the same expansion to the coverage feed.

2. `forge/tools/band.py`, `rates_tag` and `report`. Switch `price_module` from one valid module to another that classifies the same model into a different bucket, leaving the rate file untouched. Both runs have the same cache tag. Old transcript entries retain their original bucket and are priced by the new module. Include the selected module’s identity and revision in the cache tag so changing it forces a rescan.

3. `forge/board/serve.py`, `owner_words`, `change` and `answer_question`. A board POST can validate its revision and find an open question, then wait while a separate `words.py add` closes the question. The POST’s subprocess subsequently acquires the registry lock and appends a second answer. Move the answer precondition into the existing locked write path. Have the shared reader return the registry records and the bytes used to parse them together, so the revision describes the records the board actually used.

4. `forge/tools/start_project.py`, `judge` and `data_text`. A printable 262,144-character product name passes validation. The starter serializes it twice, writes all targets and reports success, but `project.py` refuses the resulting file as oversized. A retry then refuses because the targets exist. Serialize and validate the generated data against the shared reader’s limits before creating any target.

**Other findings**

5. `forge/tools/start_project.py`, `root_problem`. The linked-worktree refusal prints a command without the required product and language arguments. Running it as shown yields another refusal, and a main checkout path containing spaces also needs quoting. Name the main checkout and tell the caller to rerun the original invocation there with its arguments preserved.

6. `forge/board/serve.py`, `Handler.do_POST`. If a client ends a request early after sending a complete JSON object, `read` can return fewer bytes than declared. The handler parses the object and can apply the change. Require the actual length to equal the declared length before decoding. Handle read timeouts and socket errors at the same boundary.

7. `forge/tools/ci.py`, `check`, through `forge/tools/project.py::rows`. A base commit containing the project CI twin but missing the general table is reported as having no list. The check exits green without comparing the jobs still present in the twin. At a historical revision, check both paths before declaring the table absent. Refuse an orphan twin and name the missing general file.

**Dispatch edges and sibling checks**

- **No product folder, plan page or documentation map:** the starter leaves their keys null. The plan readers have a no-plan path, and `product_docs.py` explicitly reports that documentation was skipped. The starter’s empty `code` list leaves `{tests}` without a value, which is reported if that job runs.
- **No remote:** startup has no remote dependency. The pre-push reader refuses a missing `forge/remote.json` when invoked. An actual push was unverified.
- **English chat and a project’s own tag:** the starter accepts `en` and passes it through to the data file. Russian board text is permitted by F6. Board answers use a matching configured `product_scope`, and fall back to `unknown` when the area has no legal scope. First record issuance with a fresh session tag was unverified.
- **Null, absent and broken keys:** `project.read` distinguishes a legal null from a fault. Null documentation and pricing have explicit skip paths, and a null vendor adapter gives a named refusal before scratch creation. CI rejects malformed `code` when it fills `{tests}`. Board requests surface faults in `board_areas`; the board suppresses unrelated key diagnostics, leaving those to `project.py check`.
- **Paired reads and writes:** CI, snapshot carriers and carry rules use the shared table joiner. The historical CI exception is finding 7. The board delegates writes to `words.py`, but its read and save precondition remain separate from the registry lock, as in finding 3.
- **Unreadable payload and recovery guidance:** the session-start guard reports malformed input and continues with startup facts. The board POST and linked-worktree recovery failures are findings 5 and 6.

**Trail:** Read all of `input/part5.diff`, the phase plan and frame, N14, and the relevant node specs and source paths. Findings are from static inspection. No files changed. No commands, probes, browser checks, registry race reproductions or CI runs were executed.

## Part rule texts

part 6: unfit

**Blocking findings**

1. `.claude/agents/builder.md`, “Tests are few and strong”, and `.claude/agents/critic.md`, “Mechanical layer and probe”. In a Git repository with local `main` and no remote, `git diff --numstat origin/main...HEAD` cannot produce the branch’s test budget. The critic’s prescribed draft PR and Actions run are also unavailable. Use the recorded local cut point for the budget. Where the project has no remote CI, name a local witness for the relevant ratchets and record which CI checks remain unjudged.

2. `forge/COORDINATOR.md`, “Delegation and roles”. With `measure_root: null`, a Lead comparing a proposed automation with the role’s reference run is required to save the evidence under a runs folder the project does not have. The session-end rule in the same file already sends measurements to the spec in this case. Use that same fallback when the comparison is made, so the evidence exists when the decision is taken.

3. `forge/COORDINATOR.md`, “Parallel writers”. Item (4) now lists the work list, both word registries and journals, then says to commit “the two shared stores” together. After a promotion removes an ID from `forge/owner-words.yaml` and adds it to `forge/forge-words.yaml`, a Lead following the old work-list-and-words pairing can commit the removal alone. That revision cannot resolve the ID. Name the files and require one commit containing both word registries when a record moves, as N14 requires.

**Other findings**

4. `.claude/skills/other-vendor/SKILL.md`, “How one use goes” and “When it is not run”. A project with `other_vendor_adapter: null` and no signed-in Codex home is told to leave a skip, but the no-harness rule directs its Lead to queue the review for a local Lead and makes a release wait. A local Lead has the same null setting. Check the setting first, make the null outcome explicitly take precedence, and use the queue only when the configured adapter can run on another Lead’s host.

5. `.claude/agents/critic.md`, Q6 and Q12. A forge-only project with no product folder or `ROLES.md` can still introduce a duplicate parser in `forge/tools/`. Q6 tells the critic to use a positive control over the product, and Q12 points to the project’s role page without qualifying its presence. Scope the Q6 control to the code under review and make Q12’s project-page reference conditional, as `CLAUDE.md` already does.

**Edge disposition and trail**

- **No product folder or documentation map.** The product-design read is conditional. `dispatch.py::docs_lines` returns no line for `docs_data: null` and reports a configured map it cannot read. The critic’s review instructions still fail the no-product case in finding 5.
- **No plan page.** N14 specifies an explicit unjudged result for null and a refusal naming an unreadable configured page. The part 6 architecture and variety rules condition their frame-spec reads on presence.
- **No remote.** Fails finding 1. **English chat.** The changed chat and goal rules follow `chat_language`. `--ru none` and the retained literal memory label match the frame. **Own record tag.** The reviewed rules use ID forms and issue through the journal. Tag issuance and collision handling are outside this text verdict.
- **Null, absent and broken keys.** The text fails for the null cases in findings 2 and 4. `dispatch.py::otherwise_problems` supplies an inline repair example when `product_rules` is null, and `other_vendor.py::adapter` distinguishes null from configuration failures. Missing and malformed values for every key were not exercised.
- **Split stores, unreadable hook payload and refusal doors.** The word-registry commit instruction fails finding 3. `forge/TESTING.md` names both CI table halves. The inspected `foreign_write.py::body` reports an unreadable payload and returns 0. Hook execution, same-revision table joins and whether refusal doors work end to end remain unverified.

Static review of `input/part6.diff`, the phase frame and N14, the affected rule pages and the cited readers. No commands, probes or verification runs were available. No files changed.

## Marks of the Lead (28.12.2026)

Each finding reread at its source at 7d74dd05. 39 findings: 19 real and fixed in one round, 2 real and dropped with a reason, 7 false, 11 taste. Severity is ours: none stops the forge here, most mislead a project that is not this one.

Stores
- 1 real: `words.py::resolve_id` takes one of two different records of an id; `id_cause` refuses the same id.
- 2 real: `ratchets.py::suffixed`, a folder whose name ends in the suffix loses its files.
- 3 taste: a text with a Russian letter needs no key to be judged; a broken `chat_language` is named by the check `project`.
- 4 real: the door sends to `start_project.py`, which refuses while any target stands.
- 5 real: `id_cause` drops the read error and its file; the door then names the wrong file.

Dispatch and journal
- 1 real, dropped: `carry.py` keeps its folder as a constant and the key names the same one; the tool is this project's and never ships, so no second folder can meet it.
- 2 real, dropped: the hook takes the id from the label. In 1143 launches of this machine's transcripts label and header never differed (counted 28.12.2026), and a second reading adds a refusal.
- 3 real: a busy journal is answered by "prepare it". The `%s` it names is filled: that half is false.
- 4 taste: an unrelated broken key is named by the check `project` in every run.
- 5 false: `ci.py` prints `base: none -- ...` in that run; the first commit is node N6 of phase 2.
- 6 taste: one stderr line and exit 0 is the stated design of both PreToolUse hooks; no case.
- 7 false: the label stays in every language by the skill `idea-goal`, its template section.
- 8 real: ran, `blocker: none -- all fit` matches.

Hooks
- 1 real: `refs/heads/main` stands in the push hook, the journal, the start and `ci.py`, and nothing tells a project so. The answer is a stated condition and its door, not a new key.
- 2 real: the door names two of three fields.
- 3 taste: a project that keeps no map needs no line about it at every push.
- 4 taste: a warning that never refuses; the weekly reading counts the same landings.
- 5 real: Stores 5.
- 6 real: the doors show the line without its marks.

Checks and ratchets
- 1 taste: a set key whose page cannot be read is refused with that page named, and the check `project` is red on it.
- 2 real: a shipped file's `# card: B1` answers for the project's own B1.
- 3 false: a registry left out on purpose is the judge's own first finding, and two copies of one id are red in `words.py check`. The recovery path of a record moved and reverted in one commit: no case.
- 4 false: main cannot hold a malformed data file, `project` is red on it; the fallback is said by `rows_at`'s other caller.
- 5 real: a deleted file is listed as changed.
- 6 false: a pull request is judged against the tip of main, which holds no baseline since N14.
- 7 taste: with no product folder there is no product suppression to speak of.
- 8 taste: the range is stated in the docstring and in the basis.

Start, CI, board
- 1 taste: a test folder named like a flag, in a project's own data file.
- 2 real: the cache tag does not know which price module cut the buckets.
- 3 false: `words.py add` closes no question; a second answer is a second word, and the Lead closes the card by one of them.
- 4 taste: a product name of 262,144 characters.
- 5 real: the door prints the command without its arguments.
- 6 false: what is applied is the whole JSON object that arrived; a cut object does not parse.
- 7 taste: a base with the twin and no general table never stood on main.

Rule texts
- 1 real: with no remote `origin/main...HEAD` counts nothing.
- 2 real: `measure_root` null has its fallback in one rule and not in the other.
- 3 real: "the two shared stores" are three since N14.
- 4 real: the null adapter and the host without a harness read as one case.
- 5 real: Q6 and Q12 speak of a product and a page a project may not have.

Added from the scouts of L-707ZSB: three texts that say other than the code (`forge/specs/recon/20261228-forge-capability-map.md`, last section).
