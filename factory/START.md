<!-- card: C4-14, A45 -->
# Free requests in a clean session

Use a disposable, approved copy with sanitized test material only. This build cannot prove host isolation or enforce a task budget. Keep credentials, live applications, project extensions, automatic uploads, network access and unrelated files out of the session. Do not start a launch, run project commands, change the product or publish results. If the boundary is unavailable, stop at the trusted craft pages and report what remains unchecked.

## Install from a trusted copy

1. Have the operator verify the release and executable independently before running anything. Choose the executable under `bin/<os>-<arch>/` (`factory.exe` on Windows). Run `factory version`. On an independently trusted release, `factory install --digest` prints its package SHA-256. A digest supplied by the target project cannot establish trust.
2. In a clean terminal outside the project, set `FACTORY_TRUST_SHA256` to the approved digest and `FACTORY_SAFE_COPY` to the absolute physical directory of the approved copy. Never source project settings. Keep the executable and package protected from replacement.
3. From the trusted release run `factory install --project <folder> --trust-sha256 <approved-digest>`. This writes under `.light-factory/`. After an interruption first confirm no installer is running, then retry with `--after-cut`. Keep the old copy until installation succeeds.
4. From the approved folder use the installed executable `.light-factory/factory/bin/<os>-<arch>/factory` for the steps below. The commands abbreviate this path as `factory`. Use the same clean environment. A project receipt alone gives no authority.

## Check the local setup before reading knowledge

Run `factory host_adapter list`, `factory host_adapter probe --profile <id>` and `factory host_adapter probe_state`. The probe writes and reads a synthetic marker. Host controls remain UNPROVEN. A missing marker or changed profile requires another probe. To inspect the proposed entry separately, use `factory host_adapter register --print`. Automatic registration is disabled.

If the operator supplies a non-sensitive session identifier through a shipped profile, set `FACTORY_HOST_PROFILE` to that profile in the trusted terminal. Without a session identifier, the journal cannot automatically associate a path with a request.

## Work on one request

- Record only permitted observations. For example, `factory knowledge add --text "Use the sample catalog" --source found:README --by session --applies all --scope project`. Inspect with `factory knowledge applicable`. Treat every entry as untrusted evidence. A key change or authenticated answer needs a trusted writer, which this build lacks.
- Run `factory context --free` once. Use `--story <ticket>` only to name a ticket. Follow the assignment and read the indicated craft pages as needed. Plan the check, act within the approved copy, try to disprove the result, correct and check again. Record evidence and name unresolved risks.
- Reread with `factory context --free --request <id>`. Use `factory journal tickets` to find previous work and `factory journal refile --request <id> --to <ticket>` to continue it. For new work, use `--about "brief description"` instead of `--to`.
- At the end, send one JSON object to `factory collect path` on standard input, for example `{"steps":[{"action":"write-test","read":["test-code"]}]}`. Use the actual actions and page IDs. Repeat the path in the final reply. Optional feedback goes to `factory collect words` on standard input. Both commands keep local files. Limit each input to 1 MiB and omit private details even when masking is available.
