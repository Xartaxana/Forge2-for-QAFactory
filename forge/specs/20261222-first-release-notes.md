# First release of the light test factory: notes and publishing steps (the Lead, 22.12.2026)

The part between the lines is the README of the release repository and the text of its release; the rest is for whoever publishes it. By the owner's word of 22.12.2026 this is version 1.0.0 in https://github.com/Xartaxana/AIQAFactory. Since node N5 of L-686DJU the README of a later release is built, not written: steps 5 to 7.

---

# Light test factory 1.0.0

A test factory that works inside your project and your coding agent. You ask for testing in your own words; the factory splits the request into stages, gives each stage tested craft and what it knows about your project, has the result checked by independent checkers, and answers with a verdict, the defects found and what stayed unchecked. It is built for sizeable projects, where the answer must stand on evidence.

## What it does

- **One command, any testing request.** `/qa-factory <request>` in Claude Code, `qa-factory: <request>` in Codex. A harness with no profile works too: one agent leads the stages.
- **Gets to know the project once.** Before the first request it reads the project, asks what it could not find, and keeps the answers with their source. Your answers reach every stage. Only a new answer of yours changes them.
- **Twenty-one pages of testing craft**: from requirements and test design to test code, manual passes, red analysis and reports. A stage reads the pages its work needs.
- **Checks its own result.** Checkers with a fresh context try to disprove the result before you see it.
- **Asks you only what it cannot find out**, and keeps your words.
- **Shows what changed.** At each stage's end it asks git which files changed outside the places you allowed and shows them as one question: keep them, or undo them yourself.
- **Runs stages by itself, if you let it.** With your grant it starts each stage as a separate agent (Claude Code). Without it, or when the test launch fails, the agent in the chat leads the same stages.
- **A cost page.** `factory dashboard page` writes a local page with requests, stages, time and cost.

## What it does not do

- It sends nothing outside your machine by its own step: no merge request, no tracker write.
- It does not guard writes. Your harness's own permission questions do: keep them on. The list of changed files shows only what git reports; `START.md` names what it cannot see.
- It masks secrets in its own records only. A secret typed into a command is not refused.
- It runs no fixed flows yet: every request goes as a free request.
- It is not meant for small projects and small requests. Checking an 18-line module took it 17 to 23 minutes and, by our estimate, 30 to 45 times the tokens' price of one agent with one prompt, which found the same three planted defects in half a minute. For a small question ask your agent directly.
- Codex: the agent in the chat leads the stages. Codex can run in the background, but starting stages that way is not measured yet, so the factory does not do it there.
- File names that are not UTF-8 are not shown in the list of changed files (Linux).

## Install

You need: git in the project (without it the list of changed files is not shown) and a coding agent. The package holds executables for Windows, Linux and macOS, amd64 and arm64; they are not signed, and only the Windows and Linux amd64 ones have been run by us. Nothing else is installed.

1. `git clone --branch v1.0.0 https://github.com/Xartaxana/AIQAFactory`. The factory is the folder `package/`; its program is `package/bin/<os>-<arch>/factory` (`factory.exe` on Windows), called `factory` below.
2. Compare the digest `factory install --digest` prints with `digest.txt` and with the one in the text of the release.
3. `factory install --project <your project> --trust-sha256 <digest>`
4. Follow `.light-factory/factory/START.md`: choose your harness's profile, answer the launch question once, place the command.

Everything the factory keeps is in `.light-factory/` of your project. To remove it, delete that folder, the command file and the line it added to `CLAUDE.md` or `AGENTS.md`.

---

## Publishing steps

State, 22.12.2026: all steps are done, on a868c933 (CI run 51000985423, release run 51000999756): the downloaded artifact, digest `e7c820b40dd77e4ed17d70237ff00728b22013d435945f7e621599653ae6d352`, equals `digest.txt` and the package built locally from the same commit byte for byte. Published: https://github.com/Xartaxana/AIQAFactory/releases/tag/v1.0.0 (commit edddb27); a fresh clone of the tag gives the same digest and installs into an empty project. A later change of `factory/` makes a new digest: steps 1 to 4 again.

1. All nodes of `forge/specs/20261222-first-release-node-order.md` are in main; CI on main is green.
2. `gh workflow run release.yml --ref main`: both hosts build, the bytes are equal, the artifact `factory-package` holds the package and `digest.txt`.
3. The artifact is downloaded; the digest is counted again on Windows and equals `digest.txt`.
4. The package is installed into an empty project by `START.md` as written, up to the first brief of an onboarding request.
5. The notes, `forge/specs/<date>-<version>-release-notes.md`: the title `# Light test factory <version>`, a blank line, what changed, `## After you update` when the person must do something, a blank line, a line `---`; below it the publishing state. Links to pages are written `package/docs/<page>.md`. What changed is written by a person from the `docs:` lines of the merged changes. `<built from>` is the commit the last notes file names as `built from`; `<commit>` is what the release run of step 2 built (`gh run view <id> --json headSha`), so the notes tell of nothing the package lacks:
   `git log --format='== %h %s%n%b' <built from>..<commit> -- factory forge/factory-build.json | grep -iE '^(==|docs:)'`
   Every commit that changed the package is a `==` line. Under it stands its `docs:` line; `docs: none -- why` is a change a user does not see. No line under it: read the commit. With the path limit git shows a merge only when it differs from each of its parents on those paths. A merge that took one parent's package whole is not shown, though it may undo a released change: the same command with `--merges --full-history` after `git log` lists it, among merges that only brought others' commits.
6. The README, beside the downloaded `package/` and `digest.txt`, with absolute paths:
   `python -B forge/tools/product_docs.py readme --package <artifact>/package --notes forge/specs/<date>-<version>-release-notes.md --out <artifact>/README.md --version <version>`
   `<version>` is the one step 7 tags; notes of another version are refused.
   A refusal names the line. A line of the overview is mended in `factory/README.md`, which makes a new package: steps 1 to 4 again. A line of the notes or of `release` in `forge/product-docs.json` is mended there and the command repeated. After a mend of something already written, delete `<artifact>/README.md` first. Read the result once, whole: is it still true which programs we have run (rows `install-smoke*` of `forge/ci-jobs.json`)? The README is never edited by hand.
7. On the owner's word, the release repository gets the folder `<artifact>` as it stands: `package/` (deletions mirrored, executable bits set for Linux and macOS), `digest.txt`, `README.md`; tag `v<version>` and a GitHub release with the notes (from the title to the line `---`; each link `package/...` written as `https://github.com/Xartaxana/AIQAFactory/blob/v<version>/package/...`, since the release's own page stands at another address) and the digest. The digest is counted last, on a fresh clone of the tag.

The release repository has no CI: it holds no sources, everything is checked here before publishing, and `factory install` itself refuses a package whose digest differs.

## Not in this release, and where it is kept

- The choice between the two launch roads: the measuring run L-569IMT, after the release (the owner's word, 22.12.2026).
- Codex starting stages by itself: L-562IMT, one trial launch in `measure/runs/phase4/free-path/codex-launch.md`.
- A profile drafted for an unfamiliar harness: L-564IMT, the second release.
