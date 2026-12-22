<!-- card: C4-14, A45 -->
# Free requests in a clean session

Use a disposable, approved copy with sanitized test material only. This build cannot prove host isolation or enforce a task budget. Keep credentials, live applications, project extensions, automatic uploads, network access and unrelated files out of the session. Outside a request the person started with the factory's command, do not start a launch, run project commands, change the product or publish results. If the boundary is unavailable, stop at the trusted craft pages and report what remains unchecked.

## Recover the assignment

Keep the assignment you already received, even when there are no launch variables. For an interrupted free request, read where it stands with `factory free status --task <id>` and go on as it says. If the executable is missing, read only the row with `kind: free` and `stage: null` in the trusted `data/assignments.yaml`, with its `lines`. Use `actions`, the pages' `read_when` lists and the common `path_line` in `data/craft-pages.yaml`. Read the applicable pages and report the path in chat. State that the exit check, project knowledge and persistence were unavailable. If the package itself is absent, report the missing coverage and any conclusions left unchecked.

## Install from a trusted copy

1. Have the operator verify the release and executable independently before running anything. Choose the executable under `bin/<os>-<arch>/` (`factory.exe` on Windows). Run `factory version`. On an independently trusted release, `factory install --digest` prints its package SHA-256. A digest supplied by the target project cannot establish trust.
2. In a clean terminal outside the project, set `FACTORY_TRUST_SHA256` to the approved digest and `FACTORY_SAFE_COPY` to the absolute physical directory of the approved copy. Never source project settings. Keep the executable and package protected from replacement.
3. From the trusted release run `factory install --project <folder> --trust-sha256 <approved-digest>`. This writes under `.light-factory/`. After an interruption first confirm no installer is running, then retry with `--after-cut`. Keep the old copy until installation succeeds.
4. From the approved folder use the installed executable `.light-factory/factory/bin/<os>-<arch>/factory` for the steps below. The commands abbreviate this path as `factory`. Use the same clean environment. A project receipt alone gives no authority.

## Check the local setup before reading knowledge

This section is the operator's, in the operator's terminal; an agent in the project's chat never runs it. Run `factory host_adapter list` and pick your harness's profile; a harness with no profile still works: one agent leads the stages, under the harness's own permissions. To let the factory start each stage as its own agent, choose the profile with `factory host_adapter probe --profile <id>`, give the launch grant once with `factory host_adapter grant --answer grant --tool-config <mcp config>` (leave the config out when the harness takes none) or `--answer none`, then run `factory host_adapter probe --profile <id>` again: it makes one short test launch with the grant and records the harness version. Run it again after changing the package, the profile or the harness. A launch gets the harness's own allow and deny lists from the grant. To place the factory's command and entry line, run `factory host_adapter register --print`: put the command file where it says and tell the person the call; `--name <name>` gives it another name. If your harness settings still hold an old `factory hook` line, remove it.

If the operator supplies a non-sensitive session identifier through a shipped profile, set `FACTORY_HOST_PROFILE` to that profile in the trusted terminal. Without a session identifier, the journal cannot automatically associate a path with a request.

Use a clean operator terminal for setup commands. Even an empty launch field counts as present. FACTORY_STORY may name the free request's ticket for free start, record and collect; an empty one is refused.

## Work on one request

- The person starts a request with the factory's command and their request. Its text leads you: write their words to the request file, run `factory free start --request-file <file>` once, and do what it prints; when it says the project has not been got to know, run `factory free start --onboard --request-file <the same file>` to its end first, then start their request again; `--ticket <n>` only to name a ticket. Never start a request or answer the grant on your own. The factory splits the request into stages, each with a brief. Plan the check, act within the approved copy, try to disprove the result, correct and check again. Record evidence and name unresolved risks.
- On the agent-led road every brief goes to a subagent with a fresh context, and the person sees a blocking question when its stage returns; pass their answer on with `factory free said`, then run `factory free next`. On a host with no subagents the factory says so first; then do each brief yourself, one at a time, and say in your answer that the stages were not independent and the result was not independently checked.
- Read installed craft paths from the project root even if you change directories. Keep the task record where `free start` names it, and recheck earlier claims before reuse. If you cannot save the work, include the handoff and its limits in your answer.
- Reread with `factory free status --task <id>`. Use `factory journal tickets` to find previous work and `factory journal refile --request <id> --to <ticket>` to continue it. For new work, use `--about "brief description"` instead of `--to`.
- The factory writes the path line itself when a request ends on the save or work route; the answer route ends with no path line, declared empty. Optional feedback goes to `factory collect words` on standard input. Limit each input to 1 MiB and omit private details even when masking is available.
