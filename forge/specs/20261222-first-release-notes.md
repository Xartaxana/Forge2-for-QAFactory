# First release of the light test factory: notes and publishing steps (the Lead, 22.12.2026)

Draft. The part between the lines goes with the release; the rest is for whoever publishes it. Publication, the version name and the release repository's name are the owner's.

---

# Light test factory, first release

A test factory that works inside your project and your coding agent. You ask for testing in your own words; the factory splits the request into stages, gives each stage tested craft and what it knows about your project, has the result checked by independent checkers, and answers with a verdict, the defects found and what stayed unchecked.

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
- It is not cheap on small requests. Checking an 18-line module took it 17 to 23 minutes and, by our estimate, 30 to 45 times the tokens' price of one agent with one prompt, which found the same three planted defects in half a minute. For a small question ask your agent directly; use the factory where the answer must stand on evidence and be checked by someone else.
- Codex: the chat-led road only. Starting stages by itself is not measured there.
- File names that are not UTF-8 are not shown in the list of changed files (Linux).

## Install

You need: git in the project (without it the list of changed files is not shown) and a coding agent. The package holds executables for Windows, Linux and macOS, amd64 and arm64. Nothing else is installed.

1. Compare the package digest with the one published beside this release: `factory install --digest`, from the folder `bin/<os>-<arch>/`.
2. `factory install --project <your project> --trust-sha256 <digest>`
3. Follow `.light-factory/factory/START.md`: choose your harness's profile, answer the launch question once, place the command.

Everything the factory keeps is in `.light-factory/` of your project. To remove it, delete that folder, the command file and the line it added to `CLAUDE.md` or `AGENTS.md`.

---

## Publishing steps

State, 22.12.2026: steps 1 and 2 are done on a868c933 (CI run 51000985423, release run 51000999756); step 4 is done with a package built locally from the same commit, digest `e7c820b40dd77e4ed17d70237ff00728b22013d435945f7e621599653ae6d352`, equal to the one of the release run. Step 3, the download of the artifact, and step 5 wait for the owner. A later change of `factory/` makes a new digest: steps 1 to 4 again.

1. All nodes of `forge/specs/20261222-first-release-node-order.md` are in main; CI on main is green.
2. `gh workflow run release.yml --ref main`: both hosts build, the bytes are equal, the artifact `factory-package` holds the package and `digest.txt`.
3. The artifact is downloaded; the digest is counted again on Windows and equals `digest.txt`.
4. The package is installed into an empty project by `START.md` as written, up to the first brief of an onboarding request.
5. The owner: the release repository's name, the version name, her word to publish. Then: the package, `digest.txt` and the notes above go there as they are; the digest is counted last, on the published copy.

## Not in this release, and where it is kept

- The choice between the two launch roads: the measuring run L-569IMT, waiting for a login on the owner's machine.
- Codex starting stages by itself: L-562IMT.
- A profile drafted for an unfamiliar harness: L-564IMT, the second release.
