other-vendor review | model: gpt-6.2-sol | reviewed: 7605a034f9be0c63e121b71e759751cee3894f68 | sessions: 3 | parts not read: tests, budgets and baselines
spec: forge/specs/20261228-forge-standalone-phase2-spec.md

## Part build and start

part 1: unfit

**Blocking findings**

1. `forge/tools/forge_build.py::against` can approve the wrong release tree. If the checkout tracks a symlink where the build contains a regular non-executable file, and the link points to a file with the expected bytes, `is_file()` and `read_bytes()` follow it. Index mode `120000` also passes the non-executable comparison. A clean checkout can therefore report `A 0, D 0, M 0` and reach the tag step. Compare the full expected index mode and reject working-tree symlinks before reading bytes.

2. `forge/tools/start_project.py::manifest_fault`, `texts_of`, and `main` accept malformed manifests too far into startup. Give a complete part a `calibration_tool` key pointing to one of its own files. Validation passes, `runnable()` changes hook modes and stages files, then `data_text()` raises `TypeError` because `VALUES` already supplies that key. A file row with a null or missing `sha256` also passes validation. Validate the manifest fields and allowed part keys, reject duplicate key ownership across parts, and render all target texts before changing the filesystem or index.

3. `forge/start/ci.yml`, `concurrency`, can cancel the project’s existing CI. A project with a different `ci.yml` that also uses `ci-pr-<PR number>` gets `forge-ci.yml` alongside it. On a pull request, either workflow can cancel the other. The closing advice about `all-green` leaves the concurrency collision in place. Give the generated workflow its own concurrency namespace and apply the same change to the home workflow.

4. `forge/tools/factory_build.py::staged` can replace an output directory created by another process. On Linux, if another process creates an empty `OUT` after `place_of()` checks it, `os.rename(stage, out)` can replace it and report success. The spec requires refusal. Use a no-replace publish operation in the shared helper so both packers get the same protection.

**Other findings**

5. `forge/tools/forge_build.py::contents` inherits the wrong Git context through `secret_scan.blobs()`. With `GIT_DIR` pointing at an unrelated repository, enumeration reads the intended commit through the scrubbed helper, then the batch reader looks for its blobs in the unrelated repository and can advise fetching history. Let the shared batch reader accept an explicit Git environment. Keep the hook’s existing environment for commit scans and pass the scrubbed one from the packer.

6. `forge/tools/forge_build.py::ci_rows` and `step` overstate what the proof covers. The second commit only adds `product.txt`; a `tests` or `crap` failure introduced in that commit would go unseen because `suite` runs only on the first. On the first commit, the proof hoists two identical `not judged` messages without their row IDs and drops the surrounding verdicts. Name the omitted suite in the second-commit result and retain each skip with its row ID. Describe this as a check of the two base cases and reserve the workflow claim for an actual workflow run.

7. `forge/tools/forge_build.py::build` and `links` make the allowed prerelease exception unreachable with the supplied first page. Remove `forge/docs/README.md` from an alpha commit and the full build refuses its README link before it reaches the `must` warning. Handle the allowed missing target before link validation and exempt that link alone while the prerelease exception applies.

**Dispatch edges**

- **Release contents and parts.** The selection code excludes `project_files`, adds the four declared exceptions, and filters exact paths by part. The proof rows exercise full and core-only builds by design. Each optional part alone, dependency closure, and the final shipped inventory remain unverified.
- **Startup.** A fresh Git repository with the release copied in has a complete startup path by inspection. A distinct existing `ci.yml` is preserved, with the collision above. A cut before `project.json` leaves partial targets. A rerun refuses those targets and offers manual cleanup. Windows and Linux execution remain unverified.
- **First and second push.** On a root commit with no base, `worklist` and `landing` explicitly skip, the CI list comparison skips, and `secrets` gets the root commit as its range. With a valid previous commit those comparisons run and the secret scan gets `base..head`. `suite` is scheduled by the hosted workflow on both pushes. With the generated config, `product-docs` reports its null documentation map on both.
- **Data and doors.** Null, missing, or malformed `project_files` refuses the build. An absent manifest explicitly leaves parts unjudged. Broken JSON refuses startup with the door to retake the release. The malformed rows above bypass that door.
- **Repeatability and refusals.** The normal payload comes from commit blobs in sorted order. The code checks unknown parts, duplicate destinations, chosen links and submodules, and an existing release tag. The Git environment, publish race, and prerelease behavior fail the stated contract.

Reviewed the full supplied diff and traced the shared readers and hooks. This was read-only. No commands, probes, builds, or hosted runs were available, so byte equality and platform behavior were not measured.

## Part checks, hooks and stores

part 2: unfit

**Blocking findings**

1. **A first push can leave earlier commits unscanned.** In `forge/tools/ci.py::resolve_base`, take a new remote whose first push publishes two commits to its default branch. The workflow supplies an all-zero previous SHA and the fetched default branch points at the tip. The fallback selects the tip’s parent, so `secrets` scans only `parent..tip`. A flagged value introduced in the root commit and removed in the tip goes unreported. Preserve the first-push state separately from the comparison base and scan all published history when there is no previous remote tip. Cover this through the workflow’s actual base-resolution path. `forge_build.py::ci_rows` currently models a one-commit first push without the workflow fallback.

2. **CI applies the root-commit exception to the wrong command when a feed is active.** In `forge/tools/ci.py::commands`, a source row can require `{base}` in its standalone command while its feed command requires no base. On a root commit, the source becomes an echo, gets `ok`, and `close_feed` runs without the producer having produced anything. Conversely, `{base}` introduced only by the feed misses the exception. Select the effective command before checking its tokens, and keep a skipped producer out of feed completion. Report root-commit skips as skips in the row verdict while allowing the workflow to succeed.

3. **The printed release instructions and the push hook disagree.** `forge/forge-build.json::next` prints an `owner-word: <words> <date>` template. `forge/hooks/git/pre-push::owner_word` requires guillemets around the words and a valid calendar date. A release lead following the printed template can make the commit and tag, then be refused at push. Make the release instructions use the hook’s accepted form and check the two together.

**Fix before release**

4. **A deleted hand-managed file disappears from the startup change list.** In `forge/hooks/session_start.py::dirty_text`, delete a tracked `forge/BOOT.md`. The existence filter excludes it from `git status`, so the hook prints `unknown -- not there` where Git could report a deletion. Query literal configured paths even when absent. Use the absence note for a path that has neither a file nor a Git status entry, such as a new project’s spec directory.

5. **Question closure and the other store consumers disagree on registry records.** `forge/tools/worklist.py::done_fields` accepts a superseded answer because `words.resolve_id` returns a tuple and the caller ignores the superseding ID. It also accepts an identical duplicate across registry halves, which `words.id_cause` refuses in the ratchet and push paths. Resolve once through a shared registry result that distinguishes live, superseded, duplicate, and unreadable records. Apply the question’s permitted kinds to that result and print the corresponding repair door.

6. **The workflow recovery commands require guessing.** `forge/hooks/session_start.py::WHERE` and `forge/calibration.md::K12` supply `[forge-]ci.yml` as a CLI argument. In a project with its own `ci.yml` and Forge in `forge-ci.yml`, that literal selects neither. Tell the reader to identify the Forge workflow with `gh workflow list` and pass its actual filename or ID.

**Edge verdicts**

- **Release contents and parts:** The build data assigns the API and adapter files separately, keeps board and calibration in core, and brings the secret table into core. The proof has full and core-only paths. Complete membership, exclusion of home-project files, and each optional part on its own remain unverified.
- **Startup:** The empty-repository path writes the workflow before the project data file. An existing workflow with different bytes is preserved and Forge goes beside it. A cut start reports existing targets on retry and may require manual cleanup. Windows and Linux execution and interruption recovery remain unverified.
- **Pushes:** For one root commit with no base, the secrets job scans the root, `worklist` and `landing` explicitly skip, and the list comparison says it was unjudged. Other jobs follow their own capability checks. With a valid base, the base-dependent rows receive it. A non-root commit with neither a base nor a successful fallback is red on Actions for the shipped `{base}` rows. The multi-commit first push fails the coverage edge above.
- **Data and doors:** `code: []` leaves calibration row 2 unmeasured, while absent or malformed `code` reports the reader’s fault. `measure_root: null` disables clearance and a missing or malformed value refuses. The registry and workflow doors have the defects above.
- **Build twice and refusals:** The build pins a commit, reads blobs, and stages output before renaming. Equal bytes across runs and systems, refusal exits, and cleanup remain unverified.

**Trail:** Read the full part 2 diff, the plan, brief, spec, and the relevant workflow, build, hook, and store code. No files changed. No commands, tests, or probes ran.
environment check is outside this role's tools -- a tier with Bash is needed

## Part optional parts and texts

part 3: unfit

API: blocker — the gateway can accept a stream that reports the wrong model.
Other vendor: blocker — the review can use another project’s adapter or read bytes that differ from the named commit.
Texts: fit_with_fixes — the setup and workflow instructions leave gaps for standalone projects.

### Blocking findings

1. **`forge/tools/chat_gateway.py`, `read_stream` and `convert_response`.** A stream reports model B with its first content chunk, then model A in its final chunk. When A was requested, `read_stream` overwrites B and `convert_response` accepts the combined answer. Check every model ID the stream supplies against the requested ID and use the existing mismatch refusal. Chunks that omit the ID can still follow a valid model declaration.

2. **`forge/tools/other_vendor.py`, `review` and `adapter`.** Run the launcher from a full checkout with `--root` pointing at a valid core-only project. The commit and model come from that project, but `adapter(ROOT)` reads the full checkout’s settings and can spend a session even when the reviewed project explicitly disabled the adapter. Resolve the adapter from `a.root`, as the skill’s project-setting rule requires.

3. **`forge/tools/other_vendor.py`, `check_commit` and `build`.** In a project whose `.gitattributes` marks the requested spec `export-ignore`, `cat-file` confirms it exists and `git archive` omits it. The scratch tree is clean, so the launcher can spend a session and save a verdict for a commit whose spec the critic never received. `export-subst` can also change the supplied bytes. Use a committed-tree export that preserves blobs regardless of archive attributes, and verify the required inputs before launching.

### Fixes

4. **`forge/tools/chat_gateway.py`, `serve_refusal` and `cmd_ready`.** A mistyped HTTPS URL with an unclosed IPv6 bracket raises `ValueError` before the documented exit-2 refusal. Separately, an unrelated local service returning 200 to `HEAD /api/hello` produces `ready None` and exit 0. Validate the parsed URL at startup and require the gateway’s expected identity headers before reporting readiness.

5. **`.claude/skills/other-vendor/SKILL.md`, “How one use goes” and “When it is not run.”** A fresh full release can set the adapter path, but the skill sends the Lead to an “exam home” and project-specific pages for setup. A newcomer who passes an ordinary Codex home with a nonempty `config.toml` is refused by `codex_arm.py::home_why`, which allows no configuration keys. Ship a short setup procedure for a dedicated signed-in home, including the supported CLI version and how to check the executable and home before a review.

6. **`forge/docs/README.md`, “What it does not do,” and `forge/start/ci.yml`, `concurrency`.** An existing `ci.yml` can have a differently named required job and still use the same `ci-pr-<number>` concurrency group. Writing Forge’s workflow beside it leaves the file intact, but the two PR runs can cancel each other. Namespace Forge’s concurrency group independently. The same README section should say that staging the hooks makes them executable and that git begins using them once the hooks path is configured.

### Edge coverage

- **Release contents and part combinations.** The part manifest lists the gateway and the Codex adapter with its sibling tool. The gateway imports the standard library, and the adapter’s imports lead to core code. Core-only selection works by inspection when using its own launcher. Cross-checkout selection fails as described above. Archive contents, project-file exclusion and live runs of each part are unverified.
- **Start states and platforms.** The source supports an initialized empty repository and writes beside a distinct existing `ci.yml`, subject to finding 6. An interrupted write leaves earlier targets in place, and the ordinary retry refuses those targets. Windows and Linux execution, including the gateway’s Windows port change, is unverified.
- **First and second push.** On a true root commit with no base, `worklist` and `landing` print `not judged`, while the secret scan can use HEAD. With an explicit valid base on the second push, the two checks receive that base. GitHub results are unverified.
- **Null, absent and broken data.** The adapter reader treats null as a disabled capability and refuses absent or malformed data with exit 2 in the checkout it reads. Calibration reports an unmeasured row for missing or invalid `code` when it can read the git log. The broken recovery doors are in findings 4 and 5.
- **Repeat build and refusals.** The build reads committed blobs and sorts the chosen paths. It refuses unknown parts, missing selected files and unsupported file modes. Repeated byte equality and actual refusal output are unverified.

Read the full Part 3 diff, the plan, brief and phase spec, and traced the affected entry points and release configuration. No commands or probes ran.

## Marks of the Lead, 28.12.2026

Each finding was read at its code; "measured" names a run. The tests, budgets and baselines were not read by this critic.
The real ones go into three rounds: the round of node N7 (`ci.py`, the workflows, the gateway, the launcher of this
review), node N1 of phase 3 (which owns `forge_build.py` and its data), and the board's fix round (which holds
`worklist.py` and `session_start.py`).

Part build and start:
1. real: `against` follows a link and compares only the executable bit; the full mode is compared. The road printed by
   the build never makes such a checkout. N1.
2. false: measured, `dict(VALUES, **{"calibration_tool": ...})` replaces the key and raises nothing; `TypeError` comes
   only for `chat_language` and `board_areas`, whose values no file of a part can be. No code of phase 2 reads the
   digest of a row; phase 3's N1 checks every field.
3. real: one concurrency group name in two workflows. N7.
4. taste: the folder replaced is an empty one made by another process within the seconds of a build; nothing is lost.
5. real: `secret_scan.blobs` keeps `GIT_DIR` for the hook's sake, and the build inherits it. N1.
6. real in one part: the proof does not say that the tests did not run on the second commit; one line. The rest is
   taste: each `not judged` line stands behind its step's name. N1.
7. real: with the overview gone the link check refuses first, so the exception for a pre-release version has no road.
   The page exists: the exception goes, nothing is added. N1.

Part checks, hooks and stores:
1. real: `resolve_base` gives the parent of the tip on the first push of `main`, so older commits of that push are not
   scanned on GitHub (the push hook does scan them where it runs). N7.
2. real, met by no shipped row: the order of `first` and the feed's command in `commands`. N7.
3. real: the printed line lacks the marks « » that the push hook wants. N1.
4. real: a deleted hand file reads `not there`. The board's fix round.
5. real in one part: a superseded record closes a question. The duplicate is taste: two equal copies are one record on
   purpose (`same`). The board's fix round.
6. taste: the brackets name the two names there are, and one of them stands in the project's folder.

Part optional parts and texts:
1. real: the last named model wins in a stream. N7.
2. false: on purpose, and the line says so: the adapter is the program beside the tool, and `--root` names what is
   reviewed.
3. real: measured, `git archive` leaves out an `export-ignore` file and fills an `export-subst` one, silently. N7.
4. real, both: measured, `urlsplit("https://[::1")` raises `ValueError`; `ready` reads any 200 as the gateway. N7.
5. known: this is what N7 was cut for (critic t-11393ZSB).
6. real as part 1, finding 3; the sentence on when git begins to use the hooks stands in `forge/docs/checks.md`.

Outcome of 19: 14 real (13 faults, one named twice), 2 false, 2 taste, 1 known.
