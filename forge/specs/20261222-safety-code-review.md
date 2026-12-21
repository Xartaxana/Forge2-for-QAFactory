# The factory's safety code judged by the owner's goal (the Architect, 22.12.2026)

The owner's goal, her words in forge/owner-words.yaml (the record of 22.12.2026 that names this file): less code, work on any harness, no code per known harness; code or a hook that breeds much code and is not reliable is not needed; another mechanism, or the harness's own. This file is the Architect's review she asked for. Nothing here is decided: the removal of built safety code is her word.

## What was measured
Counted by one script over `factory/**/*.go`, non-blank lines that are not comments: the factory holds 19,489 code lines and 16,763 test lines. The parts that exist for safety:

| part | code lines | where it stands | harness-specific |
|---|---|---|---|
| the hook command `factory/tools/hook` (the shell reader is 428 of it) | 757 | release branch, not in main | yes: tool names, event fields, a shell dialect per shell |
| the hook's rows in `host_adapter/adapter.go` (from `CheckProfile` down) | 303 | release branch | yes |
| profile, receipt, probe, `Status`, `Proven` in `host_adapter/adapter.go` | 539 | main | partly: the launch needs the profile, the receipt does not |
| `register`, `list` in `host_adapter/adapter.go` | 199 | main | yes |
| the launch grant `host_adapter/grant.go` | 180 | main | no: it hands the harness its own allow and deny lists |
| opened rows `factory/tools/opened` (her yes opens a place) | 246 | release branch | no |
| secret masking `factory/tools/secret_rows` | 345 | main | no |
| the path resolver `factory/tools/paths` | 185 | main | no |

Planned for the hook and not built: registration (card 280 lines), the proof of the hook points, the chat-led road, the second harness (near 350 to 390 built lines and a PowerShell dialect), the simple address check (near 565, already moved to priority 3), the profile for an unfamiliar harness (moved to the second release).

## The judgement
The hook line fails her test on both counts.
- It breeds code: 1,060 lines built, and every next step is more of the same kind, per harness and per shell.
- It is not reliable: the shell reader sees only a path written literally after a writer it knows (a script, a variable, a wrapper, a package manager are the remainder); on both measured harnesses a failing hook lets the call pass; the second harness changed its verdict behaviour between two versions a month apart, so a measured row goes stale.
- It checks moves. The factory's own provision 4 says a gate checks the record at stage exit, not the moves, and acting is never hindered.

## What stands in its place
1. **One check at stage exit, by the project's own version control.** Before a stage closes and before anything leaves the machine, code asks git which paths changed and compares them with the places she opened and the factory's work folder. A product path changed without her yes is shown to her with the choice to keep or to undo. It sees a write made by any tool, any shell and any harness, needs no profile row, and reuses the opened rows. Estimate 60 to 100 code lines (estimate, not verified). What it does not do: stop the write before it happens; see a change outside version control (a database on a stand, an ignored file, a project with no git: named once).
2. **The harness's own permissions for prevention.** Both measured harnesses have their own: the first asks its person before an edit or a command unless she switched that off, the second runs commands in its own sandbox mode (the `-s` flag of its measured launch); another harness: its own, unmeasured. A launch the factory starts is already given the harness's own allow and deny lists (`grant.go`, kept). START.md names this as the person's setting. The factory writes no hook into the harness and proves nothing about it.
3. **What stays as it is:** secret masking of everything the factory itself writes, the path resolver, the opened rows, the launch grant, the stop before an outward write.

## What is given up, plainly
- No refusal before a write: a wrong product write is caught at the stage's exit, visible in the diff and undone there.
- No refusal of a secret typed into a call's text; the factory still masks its own records.
- In a chat the person's commands are not guarded by code (in a launch the harness's deny list still refuses them).
- The rule "a real project only after a proof, else an approved copy" has no proof to wait for: either the factory works in the real project under the exit check, or the copy stays the rule. Her choice.

## If she says yes
One node removes the hook command, its rows and data, registration's hook part, the receipt that can never read "proved", and the cards of the unbuilt hook nodes; one node builds the exit check. A scout maps the exact removal list first (every symbol, data row, test and reader). The measurement records of both harnesses stay as records.
