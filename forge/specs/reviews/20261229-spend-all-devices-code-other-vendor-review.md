other-vendor review | model: gpt-6.2-sol | reviewed: db8509613901dc910ca0465b68f0235eab7e9514 | sessions: 2 | parts not read: none
spec: forge/specs/20261229-spend-all-devices-draft.md

## Part the counting

unfit

1. **A linked counts folder can write into a Git checkout.** `spend_counts.py`, `folder`, `own_files`, `save`. A person moves the `own` folder into a checkout and links it from `~/.forge/spend`. The home check passes because it resolves only the home folder. Saving then writes counts into the checkout. Cleanup can also remove matching files from that checkout. **Mended text:** Resolve and validate `own` and each month directory before enumeration, writes, or cleanup. Refuse paths that leave the validated store or enter a Git worktree. On Windows, apply the same check to junctions.

2. **An interrupted save can count a reply twice.** `spend.py`, `read_own`, `read_one`, `write_last`. Save a main reply worth 10 tokens and a worker reply worth 20. Delete the worker transcript and append a main reply worth 5. Kill the process after the counts file reaches 35 but before the new reply ID reaches `state.json`. The next run notices the mismatch and rereads. Because the worker ID is missing, it keeps 35 and adds the supposedly new 5 again. If the second run finishes, 40 becomes the saved baseline. **Mended text:** Commit counts and their matching ID state as one recoverable generation. On restart, use the last complete pair before adding replies. Test interruption after counts replacement with a worker transcript already gone. The existing final-state write refusal test lets `write_last` roll back and misses this interruption.

3. **A refused device name can still hide another computer’s spend.** `spend.py`, `pour`, and `spend_counts.py`, `shared`. Laptop A fetches laptop B, then changes its device setting to B’s name. Sending refuses because B’s computer ID owns the folder. The page still treats B’s folder as A’s own. It labels B-only conversations as local and skips B’s copy of any conversation A also holds, even if B’s is fuller. **Mended text:** Identify the local shared folder by its `device.json` computer ID before suppressing any copy or marking it as local. Keep both devices distinct on the page when their names collide.

4. **Two hosts can overwrite each other’s saved conversation.** `spend.py`, `read_own`, and `spend_counts.py`, `save`, `own_files`. Give a Claude transcript and a Codex rollout the same UUID and first month. The in-memory keys include the host, but both records write the same monthly filename. After the run, only the last writer’s record remains for sending. The overwritten conversation disappears after its transcript is deleted. **Mended text:** Include the host in the storage key, and scope lookup and cleanup to that key. Read existing files using their embedded host so earlier counts remain usable.

5. **A conversation can stay on the wrong day after its file moves months.** `spend_counts.py`, `save`, `shared`, `choose`, and `spend_share.py`, `copy_own`. Send a conversation dated February 28. Correct the timestamp of the same reply to March 1 without changing its usage, then send again. The local February file is removed, but the shared February and March files both remain. On another computer they have the same token sum, sender and send time. The sorted file scan puts February first, and `choose` keeps that copy. **Mended text:** Record the current file for each conversation in the device’s metadata. Use that metadata to resolve superseded files from one sender before comparing copies across senders.

6. **A Codex copy with a missing prefix can count cumulative usage twice.** `spend.py`, `read_codex`, and `band.py`, `codex`. Keep a live rollout ending at 100 cumulative input tokens and an archived copy of the same UUID whose first surviving usage event is later, at 130. The archive starts its baseline at zero and emits 130. Its timestamp differs from the live event’s, so both increments survive deduplication and the page shows 230. **Mended text:** Reconcile cumulative events from copies of one rollout before computing deltas. Test a shared prefix and an archive that starts after the live copy’s last event.

7. **The documentation overstates what a rate change rereads.** `spend.md`, “Making the page,” and `spend.py`, `current`, `read_own`. Count a conversation, let the host delete its transcript, then change the rate table. The saved row retains its original bucket because no transcript remains to reread. A run without a price module also keeps the saved buckets. **Mended text:** “Later runs read changed conversations. With a price module available, a rate-table or module change also rereads conversations whose transcripts are still available. Saved rows for deleted transcripts retain their existing buckets.”

Not checked: runtime reproduction, browser rendering, platform-specific filesystem behavior, and the separate review of sending, board and session-start behavior.

Files opened: `input/diff-counts.txt`, `forge/specs/20261229-spend-all-devices-draft.md`, `forge/tools/{spend.py,spend_counts.py,spend_share.py,spend.html,band.py,memory.py}`, `forge/docs/spend.md`, `forge/board/serve.py`, `forge/hooks/{session_start.py,usage_line.py}`.

## Part the sending, the board, the close

unfit

1. **The privacy check and the push can reach different repositories.** In `forge/tools/spend_share.py`, `same_place` and `Clone.check_address` accept an SSH destination based on its path suffix alone. If a global rewrite points to a different host with the same repository path, `visible` can verify the named HTTPS repository while `send` uploads counts and names to the other host. **Fix:** “Accept an SSH rewrite only when its host and full repository path identify the same repository as the HTTPS address. Refuse any destination whose equivalence cannot be established.”

2. **The first push can use a configuration the guard never checked.** In `spend_share.py`, `Clone.check_address` checks the existing clone’s effective remote. When `Clone.take` finds no branch, it deletes that clone and initializes another one before `send`. A local push URL can pass the check while masking a global push rewrite that becomes active after initialization. **Fix:** “After recreating the clone, configure and revalidate the effective fetch and push destinations before staging or pushing. Refuse if either destination differs from the one already verified.”

3. **The sender forwards fields outside the counts format.** In `spend_share.py`, `copy_own` reads through `spend_counts.sound`, which validates known fields and accepts extra keys. If an otherwise valid local counts file also holds a title or a source path, `copy_own` serializes that field into the shared repository. **Fix:** “Build the outgoing record from the documented counts fields. Compare and write that projected record so an existing shared copy with extra fields is replaced.”

4. **A mixed-use branch passes the branch guard.** In `spend_share.py`, `Clone.take` accepts any descendant of a top-level entry that also contains a path called `device.json`. If someone adds a personal file inside a device directory, the next send accepts and updates the branch despite the documented refusal for branches holding other files. The check also ignores Git entry types. **Fix:** “Before resetting, validate the tree by path and mode. Each device directory must contain a regular `device.json` and may contain month directories with regular counts files. Refuse unrelated paths and entries of other types.”

5. **The share deadline can expire before a round begins and the round still runs.** In `spend_share.py`, `share` starts the deadline before waiting for `share.lock`. If the lock becomes available just before expiry, `rounds` starts anyway. `Clone.git` still gives every local call 120 seconds, and `Clone.left` grants network calls at least one second even after expiry. A rebuild can start another round after the deadline. **Fix:** “Use one monotonic deadline for the lock and all rounds. Check it before every operation and retry, cap each subprocess and backoff by the remaining time, and report a sharing timeout when it expires.”

6. **A board timeout can leave Git running after the board reports failure.** On Linux and macOS, `child.run_child` puts the sharing process in a new session, and `journal.git_rc` puts each Git process in another. If the board times out during a push, `child.end` kills the sharing process’s group while Git can continue in its own group. On Windows, `child.end` calls `taskkill` without a timeout, before the bounded output wait. **Fix:** “Supervise the complete refresh process tree, including nested Git invocations, and bound termination itself. Keep Git’s per-call timeout under the same supervisor.” The shared termination path also serves the Codex and diagrams runners.

7. **Changing repositories can show spend from the old repository and suppress the start reminder.** After a successful send to A, switch to B while offline and press refresh. `spend.others` reads the cached `shared/` from A, and `spend_share.at_session_start` can use A’s recent timestamp to stay silent. The page now shows A’s devices under B’s setting. **Fix:** “Associate cached device data and the last successful send with the validated repository. After a setting change, use cached data only for that repository and treat it as never sent until its first successful push.”

8. **A disappearing page returns HTTP 500.** In `forge/board/serve.py`, `Handler.send_spend_page` checks the file through `spend_page`, then reads it separately. If the file disappears between those operations, `do_GET` returns 500 instead of the specified 404. **Fix:** “Translate `FileNotFoundError` from the page read into HTTP 404. Keep other read failures on the existing error path.”

9. **An older poll can overwrite the board’s completed status.** In `forge/board/board.js`, `loadSpend` distinguishes responses across presses, but concurrent focus and timer GETs share the same `presses` value. If an older `running` response arrives after a completed response, it disables the button again and restores the running text. **Fix:** “Sequence status GETs and ignore superseded replies, while preserving the press guard against GETs started before a refresh.”

10. **The start reminder can exceed its byte allowance.** `spend_share.at_session_start` clips by character count, and `session_start.run` joins the result into the protected archive block. A non-ASCII path or Git error can therefore add more than the specified 200 bytes near the hook cap. **Fix:** “Limit the complete spend note, including its separator, in UTF-8 bytes at a character boundary. Preserve the archive note and the existing cut order.”

**Not checked** — Live Git and credential behavior, OS process termination, browser timing, CI, and mutation probes. This was a read-only source review.

Files opened — `input/diff-share.txt`, `forge/{BOOT,COORDINATOR,siblings}.md`, `forge/project/ROLES.md`, `forge/specs/20261229-spend-all-devices-draft.md`, `forge/tools/{spend,spend_counts,spend_share,journal,child,memory}.py`, `forge/board/{serve.py,board.js}`, `forge/hooks/session_start.py`, `.claude/skills/session-handoff/SKILL.md`, `forge/docs/{spend-devices,board,close,session}.md`.

## Marks of the Lead (29.12.2026, each reread at its source)

The counting:
1. taste -- the person would have to link `own` into a checkout by hand; the home folder itself is refused inside a work tree.
2. taste -- the kill between a counts file and the state is a named limit of the spec, settled before this reading.
3. real, dropped -- with a name another computer holds the page labels that computer's folder as this one's. Every run, the board and the start say that the name is taken and what to write; the sum is wrong only for a conversation copied to both. One edit of the setting ends it.
4. false -- the names are ids that each program makes at random; an id that is not of that form is named by a hash of the whole file name.
5. taste -- the days of a counted reply do not change; after a move of the time zone one conversation may show one day off on another computer.
6. false -- Codex moves a rollout into its archive whole; no copy with its beginning cut was seen, and none is made by the program.
7. real, fixed -- `forge/docs/spend.md` says that a conversation whose transcript is gone keeps the tariff names it was counted with.

The sending, the board, the close:
1. taste -- an ssh address is accepted by its path: a rule of the spec, since the host may be an alias of the person's own ssh setting.
2. false -- the clone's own setting names the same address, and git adds the global addresses to it: `--all` shows them before and after the clone is made anew. A push address inside the thrown-away clone would have to be written there by hand.
3. taste -- `own/` is written by this program alone, from a fixed list of fields.
4. taste -- a file somebody puts into a device's folder is neither changed nor removed; the branch stays the person's own.
5. false -- after the limit each network call gets one second and a failed push ends the run; the local calls take milliseconds.
6. taste -- the board's limit is half an hour; git gives up by itself after 30 s without data.
7. taste -- until the first send to the new address the page shows the counts already fetched, which are true ones of the same person's computers.
8. taste -- the page is replaced in one step, never removed by a program.
9. taste -- an older answer is corrected by the next poll, two seconds later.
10. false -- the start text is measured in bytes as a whole (`CAP`), with this line in it.
