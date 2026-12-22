<!-- card: C4-14, A45 -->
# Free requests in your project

The factory works in the project it is started in. Your harness's own permission questions guard each write and command (keep them on); a launch the factory starts gets the harness's own allow and deny lists from your grant. At each stage's end the factory asks the project's git which files changed since the request began; the changed files outside the places you opened with an `allow` answer and outside `.light-factory/` are shown to you as one question: keep them, or undo them yourself. The factory never reverts a file. Without git it says so once and shows nothing. This build sends nothing outside your machine by its own step: no merge request, no tracker write. Not guarded: a write the harness lets through is not stopped; a secret typed into a command is not refused (the factory masks only its own records); the check at a stage's end shows only what git reports: not an ignored file, a file you told git to skip, your own unfinished file committed as it was, a file whose name is not UTF-8, a file outside the repository, a database, a push, a new branch, a tag or a stash; of a repository inside yours it shows the folder, not its files, and after you keep it, not its later changes; a stage that writes the factory's own records under `.light-factory/` can hide its changes. Outside a request the person started with the factory's command, do not start a launch, change the product or publish results.

## Recover the assignment

Keep the assignment you already received, even when there are no launch variables. For an interrupted free request, read where it stands with `factory free status --task <id>` and go on as it says. When the id is lost, `factory journal tickets` lists the tickets and `factory journal tickets --ticket <ticket>` the ids of a ticket's requests with their start times; its word `ended` or `unknown` is about the session, so ask `factory free status` about each. If the executable is missing, read only the row with `kind: free` and `stage: null` in the trusted `data/assignments.yaml`, with its `lines`. Use `actions`, the pages' `read_when` lists and the common `path_line` in `data/craft-pages.yaml`. Read the applicable pages and report the path in chat. State that project knowledge and persistence were unavailable. If the package itself is absent, report the missing coverage and any conclusions left unchecked.

## Install from a trusted copy

1. Have the operator verify the release and executable independently before running anything. Choose the executable under `bin/<os>-<arch>/` (`factory.exe` on Windows). Run `factory version`. On an independently trusted release, `factory install --digest` prints its package SHA-256. A digest supplied by the target project cannot establish trust.
2. Never source project settings. Keep the release copy and its executable protected from replacement.
3. From the trusted release run `factory install --project <folder> --trust-sha256 <approved-digest>`. This writes under `.light-factory/`. After an interruption first confirm no installer is running, then retry with `--after-cut`. The digest is checked here, once; no later command checks it, so install only a release you verified in step 1.
4. From the project folder use the installed executable `.light-factory/factory/bin/<os>-<arch>/factory` for the steps below. The commands abbreviate this path as `factory`.

## Check the local setup before reading knowledge

This section is the operator's, in the operator's terminal; an agent in the project's chat never runs it.

1. Run `factory host_adapter list` and pick your harness's profile. A harness with no profile still works: one agent leads the stages, under the harness's own permissions; go to step 4.
2. Choose the profile with `factory host_adapter probe --profile <id>`; the next step needs it chosen.
3. Say once whether the factory may start each stage as its own agent. No: `factory host_adapter grant --answer none`; the agent in the chat leads the stages. Yes: `factory host_adapter grant --answer grant --tool-config <mcp config>` (leave the config out when the harness takes none), then the command of step 2 again: it makes one short test launch with the grant and records the harness version. A free start repeats the test launch itself after a new package or harness version while your grant stands. If it fails, the agent in the chat leads until you run the probe command again. A launch gets the harness's own allow and deny lists from the grant.
4. Run `factory host_adapter register --print`. Add the entry line it prints to the file named as the entry place, put the command file where it says, and tell the person the call; `--name <name>` gives the command another name.

If your harness settings still hold an old hook line that calls the factory, remove it.

If the operator supplies a non-sensitive session identifier through a shipped profile, set `FACTORY_HOST_PROFILE` to that profile in the trusted terminal. Without a session identifier, the journal cannot automatically associate a path with a request.

Use the operator's terminal for setup commands. Even an empty launch field counts as present. FACTORY_STORY may name the free request's ticket for free start, record and collect; an empty one is refused.

## Work on one request

- The person starts a request with the factory's command and their request. Its text leads you: write their words to the request file, run `factory free start --request-file <file>` once, and do what it prints; when it says the project has not been got to know, run `factory free start --onboard --request-file <the same file>` to its end first, then start their request again; `--ticket <n>` only to name a ticket. Never start a request or answer the grant on your own. The factory splits the request into stages, each with a brief. Plan the check, act within the project and the places the person opened, try to disprove the result, correct and check again. Record evidence and name unresolved risks.
- On the agent-led road every brief goes to a subagent with a fresh context, and the person sees a blocking question when its stage returns; pass their answer on with `factory free said`, then run `factory free next`. A checker page's reply goes back with `factory free said --task <id> --checker <n> --page <p>` (the reply on stdin) before the next `factory free next`; the number in the brief's file name is not `<n>`: when you do not know the two numbers, run `factory free next`, and it names them. On a host with no subagents the factory says so first; then do each brief yourself, one at a time, and say in your answer that the stages were not independent and the result was not independently checked.
- Read installed craft paths from the project root even if you change directories. Keep the task record where `free start` names it, and recheck earlier claims before reuse. If you cannot save the work, include the handoff and its limits in your answer.
- Reread with `factory free status --task <id>`. Use `factory journal tickets` to find previous work and `factory journal refile --request <id> --to <ticket>` to continue it. For new work, use `--about "brief description"` instead of `--to`.
- The factory writes the path line itself when a request ends on the save or work route; the answer route ends with no path line, declared empty. Optional feedback goes to `factory collect words` on standard input. Limit each input to 1 MiB and omit private details even when masking is available.
