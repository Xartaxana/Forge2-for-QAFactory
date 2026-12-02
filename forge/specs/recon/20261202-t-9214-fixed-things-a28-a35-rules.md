# t-9214: project-varying things fixed by the design -- cards A28-A35, factory/RULES.md, the universality names

Scout's final message, verbatim (copied by script from the worker's transcript), 02.12.2026.
Acceptor's note (not the scout's text): see the acceptance line of t-9214 in the session journal

---

SUMMARY (t-9214, scout, read-only)
All of A28-A35 read whole (Read in windows). Every card has rows below. Counting by position in the table: A28 12 rows, A29 12, A30 9, A31 3, A32 8, A33 9, A34 5, A35 9. No card is "nothing fixed that varies".
Main pattern: a project's own value gets in through a few named doors. These are knowledge key `stand` (name, sharing, reset), the `--tried "<way>: not possible -- <why>"` form, the data rows `severities.yaml`, `reasons.yaml`, `red-causes.yaml` and `questions.yaml`, and her word through `ask.py`/`passes`. Many other places state no door at all: the A35 bug-export fields, the A32/A33 test-code shapes, the A33 account rule, the A35 credentials rule, the A34 probe-waiver list, and the levels list.
Q2: RULES.md has three universality bullets. Two are about the code/data split and gate behaviour; one is a config-key rule. None forbids a fixed path, template or sequence by name. universality-names.json has 6 name kinds (language, runner, framework, tracker, case_manager, harness) and no kind for paths, folders, formats, templates or sections. RULES.md has no byte or token cap on a project's CLAUDE.md. The start-load rule does count the project's CLAUDE.md in a sum, but its threshold is not set yet.
Cls: I = factory-internal, O = output, R = reading, P = process. Differs: a=refused/stops, b=debt/warn and goes on, c=silently its own way, d=door quoted, e=not said.

TABLE (card/item | quote | cls | differs | key or door)
A28 (a) follow-up limit | "`follow_up_max` 2 per root: the 2nd follow-up is asked; a 3rd is refused by `ask.py`" | P | a: target `stopped: unsettled` | frame 8 row `follow_up_max` (factory); no per-project key
A28 (b) causes table | "`owner` (`factory|product|person|environment`" and "an unknown way id or cause -> refused naming the table" | P | a | `questions.yaml` `causes` rows; none for a project
A28 (b) tried | "refused: cause <id> owes what was tried: <ways>" | P | a, with d | door "--tried "<way>: not possible -- <why>""
A28 (b) options | "In `mode: comparison|night` no `passes` row exists ... the other factory causes offer "stop" only" | P | a (stop) | none
A28 (c) identity | "A question's identity = form + section or cause + the sorted ids of `rows`, `holds`, `doc_ids`; never its text" | P | c: an already-answered question is cited, not asked | `--follows ... --unsettled "<words>"`
A28 (c)/edges encoding | "non-UTF-8 -> refused naming the byte offset" | R | a: a person's words in cp1251 etc. are refused | none
A28 (d) bug draft | "`no_test: <why no test can show it>`" plus evidence "`obtained_by: evidence.py`" or "`source_quote` read from a product repository" | O | b: G5.3 debt "an `evidence` row `obtained_by: agent` alone -> debt" | door "capture with `evidence.py`, quote the source, or keep it a finding"
A28 (d) bug fields | "`source_quote` (`path`, `line`, `quote`)" | O | e | none
A28 (d) acceptance | "She decides at G5.P as for any draft: `reds` stops with `bug_or_not`" | P | e (how the project accepts a bug) | ask.py answer only
A28 told at entry | "`bug page: factory/craft/bug.md -- read it before your first bugs row`" | I | n/a | stages.yaml `craft_ref`
A28 hand to reds | "`handed` written at another stage or by the explore launch -> refused by `record.py`" | I | a | door "answer the place -- matched, asked, not_done, bug"
A28 report | ""Product bugs" prints `no test: <why>` and the evidence form" | O | e | none
A29 key `stand` | "`sharing` (`one | walks:<n> | free`; absent -> `one`" | P | d: a bad value is read as one, "`stand sharing unreadable: <value> -> one`" | key `stand` (name, sharing, reset)
A29 key `stand` | "(n legal 1..99; AT 99 read, 100 unreadable)" | P | b | key `stand`
A29 (b) reset | "`reset` (a command; absent -> none)" | P | b/d: "`reset: not possible -- no reset command`" asks her, "I have reset it" / "it is fine as it is" | key `stand.reset`; her word
A29 frame-8 limits | "`claim_stale_s` 7200, `stand_wait_s` 1800 (carried), `stand_reset_timeout_s` 600" | P | b/a: at 601 s the reset tree is stopped, state `unknown`, question; at 1801 s `stand_busy` | frame 8 rows (factory); no project key; her `stand.py release`
A29 (c) torn run | "any torn run, read-only or not (code cannot tell)" -> "`stand.py mark unknown`" | P | a/b: a stand launch is held until a reset or her word | key `stand.reset`; her word
A29 S1-S7 order | "ORDER: L1 -> L2 -> L3" and steps S1-S7 | I | n/a | none
A29 (b) walk | "`walk` = a `tests` group launch whose checks are all `mode: manual`" | R | e | none
A29 files | "the one writer of `<work_root>/stand-lease.json`" and "`<work_root>/stand-lease.lock`" | I | n/a | none
A29 launches column | "A1 `launches.yaml` + column `stand` (`none|run|walk`)" | I | n/a | none
A29 edges | "a reset command printing a secret -> masked by the table (A9)" | R | c: fixed patterns | `factory/data/secret-patterns.yaml` rows (path_glob and token_regex rows: .env*, credentials, *.pem, AKIA, ghp_, sk-ant-, xox); a project row can be added
A29 K8 | "an isolated or independently protected stand may proceed with the limitation named" | P | d | "Confirm whether isolation or equivalent protection exists"
A29 (b) torn mark | "`run_tests.py` marks its torn runs" (the runner is the factory's own `run_tests.py`; its shape is read in C4-4, not in this card) | R | e | none in A29
A30 (a) warn keys | "default none, `absent_means: not set: C0-5 baseline`, `asked_when: never`" | P | d: "never a warn by default", "`spend warn unreadable: <value>`" | keys `story_spend_warn_tokens`, `story_wall_full_warn_s` (written by `knowledge.py` at 2x baseline)
A30 (a) Cost line | "`Cost: <n> launches, <spend> tokens, wall <h:mm> of which <h:mm> in test runs; waited for you <h:mm>`" | O | e | none
A30 (b) list cut | "a list over its row budget shows the first rows then `and N more`" | O | b: decision rows are never cut, the line "over budget: <n> rows need your decision" | `person-docs.yaml` `tail_by`
A30 (b) tail kinds | "kinds by the doc row's `tail_by` ... test_plan checks: `level`" | O | e | `person-docs.yaml`
A30 (b) D1 | "the rest over, or the line absent -> debt as before" | O | b | none
A30 (c) fix on unidentified build | "closes that red (G5.2) only when its run has a measured build or a scoped human confirmation" | P | b: G5.2 debt "identify the build (key `stand` build-identity command) and rerun, or her word"; `test`/`environment` reds are unaffected | key `stand` build-identity command; `passes` via `ask.py`
A30 (c) report line | "`fix of <red> not proven: green on an unidentified build (<run>)`" | O | e | none
A30 (c) causes | "every other cause of `red-causes.yaml`: G5.2 as written" | I | e | `red-causes.yaml` (factory table)
A30 (c) modes | "Comparison/night -> no pass: the stop named in the report" | P | a | none
A30 (d) bars | "THREE VARIANTS on the one MyBooks task" | I | n/a (the factory's own acceptance) | none
A31 L1/L8 sources | "linked work and every attachment of a kept source read, or named with why not" | R | d: "record `source unavailable` with the attempts (G1 door)" | G1 door; P5
A31 edges | "L2's bullet (requirements from description, comments, attachments, links, diff)" | R | e (a requirement source outside this list) | none
A31 L9 route | "the route is the performer's (AR-6; a tracker only as an example)" | R | d | the performer finds it
A32 intro/L1 | "equivalence classes and boundaries first"; "13 bullets (49-61), whole" | P | e | none (craft text, not read)
A32 L4 | "words `precondition: <what> -- given by <giver>`" | I | d: giver may be the check, key `stand`'s account, or a question | key `stand`; C4-3
A32 L14 | "one setup and action is one parametrised test whose parameter id names the case" | O | e (a framework without parameters) | none
A32 L19 | "an element stage 2 saw missing is a failing test with a placeholder locator, never a skip" | O | e | none
A32 L20 | "the lowest level that observes the check ... a level with no reason is a finding (P16, P19; the one list stays C3-1's)" | P | e: closed levels list, no add-path in A32 | C3-1 list (outside my files)
A32 L11 | "each check's reason says regression yes or no" | P | e | none
A32 L15 | "words `deviation: <what> -- <why>`" | I | e | `findings` row
A32 L18 | "a new word -> refused by the closed sets (C3-1 `add`)" | I | a | none
A33 L2 | "an observation (the step, what was expected, what was seen, the capture)" | I | e | none
A33 L3 | "no account: create one with a generated name, never a global admin; an existing record only on a shared seeded stand" | P | e | key `stand` (account)
A33 reasons | "`field absent from the response` (needs: the response-shape source read and a question id" | R | b: debt "naming the missing words" | `reasons.yaml` (factory)
A33 reasons | "`step impossible in the product` (needs: the step, a question id)" | P | b | `reasons.yaml`
A33 L14 | "`no tool for this surface`; ... `stand unavailable` ... `no reliable expectation source`" ("never a new word") | I | b: `other` with words, "provisional, routed" | `reasons.yaml`
A33 L15 | "results `not_reached` and summary `unknown` (C4-4), never passed" | R | e | none
A33 L16 | "would this test go red on the build before the change" | P | e (no build before) | none
A33 L20 | "a step failing twice with nothing in its way is `inconclusive`" | P | e | none
A33 Not proven | "never under Proven, a later green included" | O | e | none
A33 L21 | "another stand or device -> knowledge key `stand`, asked at first need" | R | d | key `stand`
A34 common | "one `common` critic-criteria entry" and "`pages_check.py --write-how-checked`" | I | n/a | `craft-pages.yaml`
A34 L10 | "a red at collection, import, setup, a locator or a timeout is no such red: the probe stays owed" | R | b: the probe is owed | `probes.method: observed_red`
A34 L7 | ""our marker", `tests[].provisional`, `qa-provisional: P-n` -> dropped: forge 2 has no marker or provisional-row form" | R | e: a project's markers are not read | none
A34 L12 | "A13 `fix_rounds_max` 2" | P | a: stuck split `to_report` | none per project
A34 report | "the report prints it under Not critiqued" | O | e | none
A35 export | "`severity: <word>` or `severity: not set`, `Impact: <severity_reason>` or `Impact: not stated`" and "`no red test: <why>`" | O | e | none; `export-bugs.md`
A35 severity | "blocker -- data or money lost; critical -- access lost; major -- a flow blocked; minor" | O | a: "refuses `severity: huge` naming `severities.yaml`" | `severities.yaml` rows (`id`, `words`)
A35 edges | "`severities.yaml` absent -> `rows.py load()` refuses naming it and card A35" | O | a | none
A35 L10 | "no tracker access for the duplicate search -> `duplicates not searched: <why>`" | R | b/d | the performer's search
A35 L15 | "four kinds, each built by code into Left to you" | O | e | none
A35 L5 | "credentials live in the environment the runner reads, never in a test; a remedy names variables" | P | e | none
A35 L5 | "put your check in a new file beside it" | O | e | none
A35 L4 | "never switch a branch of a product or tests repository" | P | e | none
A35 L11 | "a quoted value that is real personal data is masked ... advice, no code check" | O | e | none
A35 L17 | "`cut where: <the dearest stage>`" and "`unmeasured: <stages>`" | I | n/a | `dashboard.yaml`

Positive control: the grep for card headings returned all 8 A-cards (plus no B16, which was skipped). Each card was then read whole. B16 was skipped by instruction.

Q2 (a) RULES.md, with the heading of each rule and what it forbids
1. "Universality across projects": "Open variety is a role's judgment; code reports and leaves a move, and never decides meaning". Also: "on a project shape the factory does not know ... code never blocks and never takes a default branch silently". It forbids code from blocking on, or silently defaulting for, an unknown project shape. It is a SEQUENCE/behaviour rule for gates. It names no tool name, path or format.
2. "Universality across projects": "Closed variety lives in data, never in code: a closed set of values (vocabularies, ... tracker key forms, delivery commands, test-file markers, assertion shapes)". It forbids FORMAT sets in code (regex per site); "a new project's value becomes a row". The bullet itself says "(tool: none yet: forge/tools/universality.py scans names only)". It does not name paths or templates.
3. "Universality across projects": "Every config key has a default: what varies per project is a config key or a strategy-file section, and onboarding asks for it". It forbids any fixed project-varying value with no key, default or interview topic. Generic: it covers paths, formats and sequences without naming them.
4. "Contracts between code and roles": "A path a role needs is given to it ... never searched for." Opposite direction: the factory hands the path to the role; it does not make the role search.
5. "Refusals and doors": "Whatever the work needs from outside is read through a sufficient authorized route (P5)". It forbids a single fixed route (tracker API, git, browser or equivalent project tool).
6. "Delivery and reporting": "Nothing the factory writes or names is tied to one machine or one layout". It forbids machine-tied absolute paths and a fixed layout; stored paths are relative to the project root; a project may sit in a subfolder.
7. "Contracts between code and roles": "A detector never reads a person's or a role's wording by a phrase list". It forbids phrase lists (a FORMAT of wording).
8. "Continuity between stages": "A gate does not decide on an unknown, and an unknown never becomes a pass". It forbids a pass on unreadable input. It does not forbid fixed shapes.
RULES.md itself fixes some shapes (fact, not judged): "bugs go to a Markdown file or the chat" (comparison run) and "a bug file under the story's `bugs/`" (Delivery and reporting).

(b) forge/universality-names.json
Kinds (the `constants.kinds` list): language [python, java, javascript, typescript, kotlin, csharp, golang, ruby, php, swift]; runner [pytest, unittest, junit, testng, nunit, xunit, jest, mocha, vitest, rspec]; framework [selenium, playwright, cypress, appium, webdriverio, puppeteer]; tracker [jira, youtrack, redmine, gitlab]; case_manager [testrail, qase, zephyr, testlink, allure]; harness [claude, codex, anthropic, openai].
Match: "non-letter- or camelCase-bounded, case-insensitive". Roots: factory/tools, factory/hooks, factory. `allow` is empty. A Cyrillic range, U+0400-U+04FF, is listed under `constants`.
No kind covers paths, folders, file extensions or formats, templates or sections. No VCS-host kind, and no CI kind. `gitlab` sits under tracker. `allure` is a report tool listed under case_manager.
Fact on files: `factory/data/secret-patterns.yaml` holds the word "Anthropic" in a `what` field and an `anthropic-key` id, and it sits under the root `factory`. I did not run the tool.

(c) Limits on reading or documents in RULES.md
- "Writing factory code": "a document injected into a role is capped per file because it is that role's context, a document nothing loads is uncapped". As written it is about factory documents, so it does not name a project's own texts.
- "Writing factory code": "its whole start load (charter, the project's CLAUDE.md, injection, packet, launch card, brief with its side files, form) is one number per role, summed in tokens, under one threshold". The project's CLAUDE.md IS counted in the sum. The threshold is not set yet: "(tool: none yet: `stage_start_load` in forge/budgets.json is not set)". The same bullet requires that "text added to a role's start load removes at least as much".
- "Writing factory code": "Time and token ceilings and the turn watchdog protect each launch; they keep written work when they cut." These are per-launch limits, so they apply to whatever the launch reads, project texts included.
- "Writing factory code": "Text a factory run reads at every stage ... has no cap but is added tersely". This is factory texts only.
- "One action, one way, everywhere": "a detector prints one shape ... capped by bytes with the full list in a file". This is detector output only.

Places that do it the other way (max 10)
- A29 K8: "Confirm whether isolation or equivalent protection exists before taking that road"
- A29 key `stand`: "`reset` (a command; absent -> none)"
- A30 (a): "a project with no value -> the line `spend warn not set: C0-5 baseline`, never a warn by default"
- A30 (c): "a project with no build-identity command is never stopped by them"
- A31 L9: "the route is the performer's (AR-6; a tracker only as an example)"
- A32 L13: "search the project's tests and checks first; extend or parametrise before adding"
- A32 L10: "data and accounts the project's way first, only what it cannot make is a question at the stop"
- A33 L21: "another stand or device -> knowledge key `stand`, asked at first need"
- A35 edges: "no tracker access for the duplicate search -> the draft says `duplicates not searched: <why>`"
- A35 edges: "host collaboration unavailable -> the agent continues through its own tools"

TRAIL
Grep `^### A(2[89]|3[0-5])` over forge/specs, glob `*part{8,10}.md`: all 8 headings found.
Read part8: A28, A29, A30 whole (lines 43-97), plus B16 only enough to find where A30 ends.
Read part10: A31 through A35 whole, plus the Forks section for F210-F214.
Read whole: factory/RULES.md, forge/universality-names.json, factory/data/secret-patterns.yaml. The Glob of factory/data/** returned only that one file.

Not done: the old pages quoted by A31-A35 (`P/requirements-tester`, `P/scout`, `P/case-designer`, `P/automator`, `P/code-critic`, `P/bug-reporter`, `P/doc-scribe`) were not read. The fixed content inside those craft pages is therefore not enumerated. The cards the A-cards amend (C3-1, C3-5, C3-6, C4-4, C4-8, A9, A13, A15, A26) were not read: `severities.yaml`, `levels`, `export-bugs.md` and the `stand` key rows are quoted only as the A-cards state them. universality.py was not run. factory/data holds only secret-patterns.yaml; the other data files named in the cards do not exist yet. Parts of the spec outside these cards were not read.
