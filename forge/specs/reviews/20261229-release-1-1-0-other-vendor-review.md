other-vendor review | model: gpt-6.2-sol | reviewed: fde42d7c7f6c70399833a8911360aec090b3f240 | sessions: 3 | parts not read: none
spec: forge/specs/20261229-spend-all-devices-draft.md

## Part the counts and the page

part 1: unfit
N1: blocker — private data can leave the store, and saved counts can be lost or doubled.  
N2: fit_with_fixes — the page and guide misstate which counts are shown and when they were collected.

1. **The upload accepts arbitrary text.** `spend.py` (`Totals.bucket`, `record_of`) stores a price module’s string verbatim, so a bucket containing a private address becomes part of the upload. Separately, `spend_counts.py` (`sound`, `read_counts`) accepts a valid record with an extra `title` field, and `spend_share.py` (`copy_own`) copies that field into the outgoing clone. Project-folder, model and agent names can also contain private words. Rebuild outgoing records from an explicit schema, restrict bucket IDs to approved identifiers, and document which names are disclosed. Replace “no title and no words of a conversation” in `spend.md` with “Shared counts omit titles and message bodies. Model, agent, project-folder, session and rate identifiers are included and may reveal private names.”

2. **Counts can be written into a project checkout.** `spend_counts.py` (`folder`, `save`) checks the store root. If `~/.forge/spend/own` points into a checkout, `save` follows it and writes the counts there even with sharing disabled. Check the resolved destination before creating directories, writing or deleting. Cover Windows junctions as well as symlinks.

3. **Interrupted saves can double replies.** In `spend.py` (`read_own`, `read_one`, `write_last`), start with 100 saved tokens. Remove the worker transcript that contributed them, append a 50-token reply to the remaining transcript, and interrupt after the new 150-token file is saved but before state is published. On retry the old state lacks the 50-token reply’s ID, so `read_one` adds it to 150 and saves 200. `current` detects the mismatch, but the rebuild still uses the mismatched file as its baseline. Publish matching counts and reply IDs as one recoverable generation. The existing final-write-refusal test exercises rollback while the process is alive.

4. **Two distinct conversations can overwrite one another.** `spend_counts.py` (`own_files`, `save`) reads by `(host, session)` but writes and deletes by session alone. A Claude transcript and Codex rollout with the same UUID in the same month share a filename. Both can appear on the first page, then only the last saved copy survives on disk. A matching session in another month can also be deleted. Key storage and cleanup by host and session, using filenames that preserve case distinctions on Windows, and carry the same key through sharing.

5. **An empty setting enables cached sharing.** `spend.py` (`pour`, `others`) and `spend_counts.py` (`setting`) treat an empty `setting.json` as malformed but present, so a stale `shared/` still contributes rows. The spec gives empty the same behavior as absent. Read the setting once and use its result for both device naming and the shared-read gate. Preserve the separately specified behavior for malformed, nonempty settings.

6. **An unchanged legacy worker still gets opened.** `spend.py` (`conversations`, `sid_of`) calls `session_of_file` on a flat `agent-*.jsonl` before checking the saved signature. The second run opens it even when the CLI reports `read now: 0 files`. Reuse the saved session association for unchanged paths and test this layout alongside the existing unchanged-main-file case.

7. **The page overstates freshness and omits retained titles from the guide.** `spend.py` (`saved`, `shape`) stamps the current time even when a lock timeout makes it use earlier counts. `spend.html` (`renderDevices`) then displays “this computer, counted now.” Use “this computer” unless the count’s actual time is available. In `spend.md`, “one from another computer shows that computer and the day” misses the case where a fuller foreign copy wins and `pour` supplies a local title. Say “A session from another computer shows its device and last day when this computer has no saved title for it.”

Static review only. **Not checked:** pytest, mutation probes, browser rendering, filesystem behavior on Windows and Linux, live cloud sending, and CI or CRLF verification. The review is returned here because the workspace is read-only.

Files read whole: `input/part1.diff`, `forge/tools/spend.py`, `forge/tools/spend_counts.py`, `forge/tools/spend.html`, `forge/tools/spend-texts.json`, `forge/docs/spend.md`, `forge/tests/test_spend_counts.py`, `forge/BOOT.md`.

## Part the sending and the board

part 2: unfit

1. **Counts can go to a different repository.** `forge/tools/spend_share.py`, `same_place`, `Clone.check_address`, and `host_says`. A Git rewrite to another SSH host passes if its repository path ends the same way. The visibility check still examines the configured HTTPS repository. If that repository is private and the SSH destination accepts the push, counts can land in a public repository on the other host. Require the effective fetch and push destinations to match the verified repository’s host and full path. In `forge/docs/spend-devices.md`, “an ssh address of the same repository” should say “an SSH address whose host and repository path match the configured repository” once the check enforces that.

2. **The sender copies fields outside the counts format.** `forge/tools/spend_share.py`, `copy_own`, and `forge/tools/spend_counts.py`, `sound`. Add a `title` field containing conversation text to an otherwise sound `own/` file. `sound` accepts the record, and `copy_own` serializes the whole object into the commit. The same applies to extra fields holding a path or a credential. Serialize only the defined fields and validate the metadata allowed in their cells. The sentence “No title, no words of a conversation, no file path and no price is sent” in `forge/docs/spend-devices.md` currently overstates the guarantee. After the fix, say “The sender exports only the counts fields and the identifiers listed above.”

3. **A branch with unrelated work passes the ownership check.** `forge/tools/spend_share.py`, `Clone.take` and `Clone.send`. A branch with `laptop/device.json` and `laptop/notes.txt` passes `take` because both paths have a device marker in their top-level directory. If `device.json` identifies this computer, an unrelated file at a counts destination can also be overwritten. The check ignores entry types, so it admits symlinks where the checkout supports them. Validate the permitted paths, regular-file modes, and contents before reset or copy. Refuse when ownership or file type is uncertain.

4. **A timeout can leave Git running after the board reports failure.** `forge/board/serve.py`, `spend_run`, through `forge/tools/child.py`, `end`, and `forge/tools/journal.py`, `git_rc`. On Linux, Git starts in a separate session. If the board hits its cap during a push, killing the sharing process group leaves Git outside that group. The sharing lock can be released while the push is still active. Use process containment that covers nested Git calls while retaining their individual deadlines. On Windows, also bound the `taskkill` invocation itself. “A run is stopped after 30 minutes” in `forge/docs/board.md` should say “The board reports a timeout after 30 minutes” until termination is verified.

5. **Lock contention can consume the entire sharing budget and still start Git.** `forge/tools/spend_share.py`, `share`, `rounds`, and `Clone.left`. If the lock becomes available at the deadline, `rounds` starts anyway. Each network call gets at least one second, and local calls can still get 120 seconds each. Pass the remaining budget through lock acquisition, local and network calls, retry sleeps, and rebuilds. Refuse before starting another operation once it expires.

6. **A disappearing page returns HTTP 500.** `forge/board/serve.py`, `Handler.send_spend_page`. If `spend.html` disappears after `spend_page()` checks it and before `read_bytes()`, the outer handler sends 500. Catch `FileNotFoundError` at the read and send the specified 404.

7. **The close instructions have an uncapped wait and the cloud page overstates when sends happen.** `.claude/skills/session-handoff/SKILL.md`, step 5, tells the agent to wait for the background command’s last line without a deadline or an expiry action. Specify a bounded wait for process exit and continue the close with a chat-only result on expiry. In `forge/docs/spend-devices.md`, “A session that ends without a close is not sent” omits the manual command and board refresh, which also invoke sharing. Say “Closing runs the send automatically. You can also send before closing by running the command or refreshing from the board.”

**Class and test checks.** I traced fetch and push destination checks, local and cloud visibility, branch validation and copy, and both timeout callers. The destination test accepts same-path SSH rewrites, the cloud test stubs visibility, and the board test stubs the child runner. The page test covers a file already missing, leaving the check-to-read race untested. Probe: none. Tests, live Git and GitHub behavior, Windows termination, browser behavior, and CI were not checked. The workspace was read-only, so the review is delivered here.

Files read whole: `input/part2.diff`, both supplied specs, `forge/tools/spend_share.py`, `forge/tools/spend_counts.py`, `forge/tools/child.py`, `forge/docs/board.md`, `forge/docs/spend-devices.md`, `.claude/skills/session-handoff/SKILL.md`, `forge/BOOT.md`, and `forge/siblings.md`.

## Part the landing command, the start and the pages

part 3: unfit

1. **A retargeted pull request can merge into another branch.** `forge/tools/to_main.py`, `Land.found`, `Land.view`, and `Land.merge`. The initial list filters on base `main`. If someone changes the PR’s base to `release` while checks are running, the next view still reports the expected head and can report `MERGEABLE`. The command then asks GitHub to merge that PR into `release`. `--match-head-commit` checks the head only. Read and require `baseRefName == "main"` during polling and immediately before merging. Treat a missing base as unreadable.

2. **A fetched rejection can be ignored.** `forge/tools/to_main.py`, `Land.place` and `Land.accepts`. Suppose the checkout contains an accept for H, and a newer `defect_found` for H has reached `origin/main` in another session’s journal. Fetching moves the remote-tracking ref, while both acceptance checks read the unchanged checkout through `journal.load(ROOT)`. With non-strict protection and green checks, H can merge. Check the fetched journal as well as local records, or refuse to land while the checkout lacks the fetched journal changes. The test that appends a defect locally during polling covers a different input.

3. **The privacy check and the push can address different repositories.** `forge/docs/README.md` and `forge/CHANGELOG.md` promise that sharing goes only to the named private repository. In `forge/tools/spend_share.py`, `same_place` accepts an SSH rewrite to a different host if its path suffix matches. `Clone.check` checks visibility at the configured HTTPS address, then Git uses the rewritten destination. Counts can therefore go to a different, potentially public repository. Require the effective fetch and push destinations to identify the repository whose visibility was checked. Apply this to both URL lookups.

4. **Nested worktrees from another repository are outside the cleanup check.** `forge/tools/journal.py`, `nested_tree`, is used by both `session_start.remove_tree` and `to_main.Land.drop_tree`. An ignored directory can hold a linked worktree registered to a different repository. The parent repository’s worktree list cannot report it, so both callers can proceed to remove the parent with that directory inside it. Check the ignored directories for worktree markers before removal, or leave the parent in place when their contents cannot be checked. The existing test creates a child registered to the same repository. The cross-repository removal outcome was not checked live.

5. **The polling cap does not bound the merge decision.** `forge/tools/to_main.py`, `Land.waited`. With `--wait 1`, a first look can spend several seconds in Git or GitHub and return green. `waited` returns that result before consulting the deadline, so the merge proceeds after the cap. Give each polling call the remaining budget and check the deadline before accepting green. Separately, `journal.waited` delegates Windows timeout cleanup to `child.end`, whose `taskkill` invocation has no timeout. Bound that call too.

6. **“Without that setting nothing leaves your computer” overstates the privacy boundary.** `forge/CHANGELOG.md` and the “go only” sentence in `forge/docs/README.md`. A Claude Code project with journal token recording enabled can still write counts into `session_end` and push that journal without a spend-sharing setting. `spend.cloud` also reads those records. Say “Without a sharing setting, the spend-sharing command sends no counts. The project journal has its own token-recording setting.”

7. **The release pages describe attempts as completed actions.** `forge/docs/road.md` and `forge/CHANGELOG.md` say landing removes the remote branch and worktree. `Land.tidy` reports leftovers, including an advanced remote branch or a dirty worktree. Say “After merging, it tries to remove the remote branch and worktree and reports anything left.” In `forge/docs/close.md`, `forge/docs/session.md`, and the changelog, say that a configured close **attempts** to share counts. The handoff continues after a refusal, and a cloud session without the setting sends nothing. The README’s “reads every conversation” also needs “reads new or changed transcripts and reuses saved counts.”

Static review only. The workspace was read-only, so this answer is the handoff. Tests, mutation probes, GitHub behavior, and Windows/Linux runtime behavior were not checked. The cloud setup claim matches the supplied two-session record. The API page’s live-service and log claims were not checked.

Read whole: `input/part3.diff` (including all of `to_main.py`), `forge/specs/20261229-land-command-draft.md`, `forge/BOOT.md`, `forge/project/ROLES.md`, `forge/CHANGELOG.md`, `forge/CLOUD.md`, `forge/api.md`, `forge/docs/{README,road,session,close,spend-devices}.md`, `forge/tools/child.py`, `forge/tests/test_to_main.py`, and `forge/specs/recon/20261229-spend-cloud-facts.md`.

## Marks of the Lead (29.12.2026, each reread at its source)

`before` = the same point stood in `20261229-spend-all-devices-code-other-vendor-review.md` and the code it names has not changed since.

The counts and the page:
1. taste (before) -- `own/` is written by this program alone from a fixed list of fields; the names that are sent are listed in `forge/docs/spend-devices.md`, What is sent, the user name in a folder's name too.
2. taste (before) -- the person would have to link `own` into a checkout by hand.
3. taste (before) -- the kill between a counts file and the state is a named limit of the spec.
4. false (before) -- the ids are made at random by each program.
5. taste -- the spec's table of stores gives an absent or empty setting "no sharing", and the code treats an empty one as unsound; the send refuses it with the words of what it must hold, and the page shows counts that were fetched and are true.
6. taste -- a cost of one opened line per file of an old layout; the counts are the same.
7. in part real, fixed -- the page `spend.md` now says that a title known here is shown. "Counted now" while another run holds the lock: taste, that run is counting at the same moment and the command says so.

The sending and the board:
1. taste (before) for the code: the host may be an alias of the person's ssh setting. Real for the page, fixed: it called the address one "of the same repository"; it now says that the host is not compared.
2. taste (before), as 1 above.
3. taste (before) -- the branch is the person's own.
4. taste (before) -- git gives up by itself after 30 s without data.
5. taste (before) -- a round does start when the lock comes at the limit; each of its network calls then gets one second, each local one up to 120.
6. taste (before) -- the page is replaced in one step, no program removes it.
7. real, fixed -- the close names a cap for both waits; the page says that a command run by hand sends too.

The landing command, the start and the pages:
1. real, fixed -- `to_main.py` reads the base at every look and once more right before the merge.
2. real, fixed -- a `defect_found` or a `reject` in the journals of origin/main stops the landing, at the start and after a fetch right before the merge.
3. as 1 of the sending.
4. taste -- what lies in ignored folders goes with the worktree, by the spec, and is named in the line before it goes; the check is for the worktrees of this repository, which sessions make.
5. taste -- the cap is of the wait for checks; a green answer that comes a few seconds late is still the answer of that commit.
6. real, fixed -- the changelog speaks of this command alone.
7. in part real, fixed -- the changelog and `road.md` say that a branch or worktree may be left, and why is told; the README says "counts" for "reads". "Sends" at the close: taste, `spend-devices.md` tells when it refuses.

Fixed by the Lead in the branch of the release; four mutants of the new checks killed.
