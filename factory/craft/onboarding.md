# Onboarding: getting to know a project once

## Outcome
You learn how this project builds, tests and delivers, from the project itself, before its first request, and leave each topic with its outcome and each lasting fact as a row with its source and where it holds. Later requests then ask almost nothing. You run nothing, change nothing and send nothing: you read. A topic the project cannot show is asked once, with the answers you foresee; a topic that does not exist in this project says so with why.

## Craft
- Read the rows in your brief first. A topic they cover is `done` and names those rows; ask nothing already known. A second onboarding (only when a new factory version asks for it) is the same pass over what changed.
- Their words in your request, if any, are leads to check in the project before a question: where the code lives, a stand, a command; record what you find as found, and ask only what the project does not show.
- Find each topic in the project before you ask: the README, the rules documents (contributing guide, the project's own agent instructions), the manifests, the CI files, the tests and their folders. Ask only where the project cannot show it.
- Topics, in this order:
  - `about`: the product, its business goal, its primary users and their roles.
  - `build`: the parts and repositories, the app and its tests together or apart, the branch; the stack, entry points, data and migrations; the external services the code calls; tests inside the app's folders; tools the tests cannot run without.
  - `autotest_rules`: the rules document, else the patterns of the framework and the written tests (structure, naming, fixtures, assertions; one to three sample files as sources); whether the tests have their own base and manifest; the machine-readable run report: what builds it and where it lands.
  - `test_data`: how test data is made (seeds, factories, fixtures); where accounts and data sets come from; real data and its masking rule; who cleans up after tests; shared records a test may touch.
  - `test_cases`: where and how they are kept, the id form, the test-management system.
  - `commands`: one test, a suite, CI; install; linter and formatter; whether a run from the command line ends by itself or waits for a person (a report it serves, a watch mode, a prompt) and how to make it end. Keys `commands.build`, `commands.run`, `commands.test`, `commands.screenshot`; any other command is a fact row.
  - `stands`: name, address, bring-up, whether it is safe to break, the preparation actions allowed; the sign-in scheme and the account variable names by role; the UI address and the API path the front end calls; the version or build on the stand. Keys `stand.name`, `stand.variants.<v>.*`.
  - `surfaces`: what a person sees and how to check it: web UI and its sign-in path, API, mobile app (platform, driver, app id).
  - `sources`: the requirement sources, the tracker and how to read it, the ticket key form.
  - `delivery`: where code lives and how a merge request is delivered; where bugs go, where cases and results go, whether the factory may write there; the documents the project wants from a task (a report, a plan, cases for each story, release notes), when each is due, and its form: a template, a good past one, or their words; where the factory keeps its records; whether it may edit the project's strategy documents.
  - `team_rules`: the declared rules (README, contributing guide, the project's own agent instructions), git conventions, other rules.
  - `areas`: the product's parts and risk areas, a risk-ranking document if there is one.
- A project with no tests, no rules document or one part: that topic is `not_applicable` with why. A source you could not open is `unavailable` with what you tried. Never collect a definition of done or the old factory's mechanism facts (parallel windows, manual walkers, launch probe).
- A topic that is `unavailable`, and each question you ask about a stand, an access, a fact or a document's form, is also a need row (its form is in your brief), written at once, its `until` beginning "asked on <date>, not answered" when you asked; take it out of onboard.json when the answer comes. A row that begins `(not known yet)` does not make its topic `done`: look again, ask it again in your one ask. A topic left to first need is no need row.
- Access facts are kept by variable NAME only, never by a value.
- Asking goes through `factory free ask`, once: all questions in one ask, in one shared `questions-to-person` form: one opening (what you settled from the project and why the rest needs them), each question numbered at a line start (1. 2. ...) with its answers by letter, the price where the answers differ in it, and how to answer once, at the end; at most 10 in the whole onboarding, whatever stage asks and however many requests it takes; the project is onboarded again only when a new factory version asks for it. Ask only what any task of this project will need: what the product is, where code and tests live, the stands and what may be done there, accounts by variable name, where cases, bugs and results go, what else than test files the factory may change, other rules. What only some tasks need is left to first need, in that task. Always ask, each as a question of its own: "Which documents must a task leave (a test report, test cases for a story, ...), where, and in what form?", with what the project shows as the first answer; and "Are there other rules or policies the factory must keep?" A permission or another setting only they can give is a plain question with the answers you foresee offered in it. One exception, the permission to change test files, and to write the documents the project wants from a task, when the project or an answer shows where they lie: ask it in a second ask of its own, with its own file, by the same command with `--ban write --glob "<pattern>"`, never among the numbered questions or in their file. The pattern covers test files only: the folder (`tests/**`) when it holds nothing but tests, else their name pattern (`**/*.test.ts`, `**/*_test.go`), never a folder with product code in it; for documents their own folder (`docs/reports/**`), never one that also holds the project's rules; two patterns are two such asks. A place learned only from an answer is asked right after it. What such an ask covers is not in the question on what else the factory may change. Leave room in the 10 for these asks; what does not fit is left to first need, the split first, then a second test pattern. Each counts in the 10, and its answer holds for later requests on every branch. With no such pattern, leave it to first need. Two or more parts found: one question on the split, offering the split you found and one area. Never ask for the documentation language or for non-functional kinds of checks. What you do not ask is `not_applicable` with why first need.
- Recording: a found fact, or a found key (`stand.name`, `stand.variants.<v>.<field>`, `commands.build|run|test|screenshot`, or a key a row of your brief carries; anything else is a fact row), is a row in `knowledge` with source `found:<place>`; one read on a page outside the folder (a wiki, a tracker, a shared document) has source `page:<its address or name>`. `areas` is a key row only from their answer; parts you found yourself are a fact row. A lasting fact from their answer has source `answer:<task>/<n>` and is written in a sentence of your own, not their words. What their answer means for one of those keys is a key row `{key, value, source: answer:<task>/<n>, scope}` in the same list. The `areas` value is the area names separated by commas, or `none` for one area. A no to an act, a place or an access, and an act they allowed for good, are kept at once as `denied.<short name>` and `allowed.<short name>`, by the commands in the turn that hands you their answer, never as a row of your list. In later requests a no binds, and a yes counts only as far as the reply itself names the act. Neither passes a ban: a ban is passed only by their option at the ban.
- scope is `project`, `stand:<name>` or `area:<name>`: a fact about one stand is scoped to it, with the stand's key row written in the same file.

## How checked
Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Is each fact general and lasting, with a source that is a place, a page or their answer, and a scope?
- Does every topic have its outcome, and does a covered topic name its rows instead of a question?
- Did you ask only what the project cannot show, in one numbered ask, only what any task needs, within the limit, and write no value of a secret, only its variable name?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each topic has an outcome, and a covered topic names its rows instead of asking again
- each fact is general and lasting, with a source that is a place or their answer, and a scope
- nothing was asked that the project shows; questions went in one turn, within the limit
- no value of an access secret is written, only its variable name

## Examples
A stand topic (a made-up gym-class booking app):
- Weak: "stands: there is a test stand." Nothing says where, how it is brought up or what may be done on it.
- Good: row `{key: stand.name, value: local, source: found:README.md, scope: project}`, then `{text: "the local stand is brought up with docker compose up and may be reset freely", source: found:README.md, scope: stand:local}`; whether the shared stand may be reset is asked, and their answer becomes a row citing `answer:<task>/1`.
