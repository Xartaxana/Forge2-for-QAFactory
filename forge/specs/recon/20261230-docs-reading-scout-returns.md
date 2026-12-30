# Second reading of the product pages, 30.12.2026: the scouts' digests, verbatim

Saved by the Architect (session f8fc2e00) from the scouts' final messages, with one change: the absolute path of the session's scratch folder is written `<scratchpad>`. The pages and the code are those of main at e465e9067. The list made from them after the second pass is `measure/runs/20261230-docs-reading/README.md`.

## factory/README.md (t-11699EIN)

Digest for t-11699EIN: factory/README.md checked sentence by sentence against the Go code under factory/cmd and factory/tools, the data under factory/data, and the attached program output. Nothing was written or fixed; no journal accept or reject was run; no edits were made, so no verification run was needed.

## False sentences

1. Line 105: "While stopped, only `version`, `install`, `stop`, `free status` and `journal tickets` run."
- True instead: `factory record load` also runs while the stop stands. The list is version, install, stop, free status, journal tickets and record load.
- Carrier: C:/QAFactory/forge2-repo/factory/cmd/factory/main.go::commands (the record entry has whileStopped: recordReadOnly) and C:/QAFactory/forge2-repo/factory/cmd/factory/record_cli.go::recordReadOnly (true when args[0] == "load").

2. Line 161: "...and against one pattern of your own if one is on record from your answer to a question..."
- True instead: every live project-scope row of the key secret_patterns and of the dotted keys secret_patterns.<name> is joined to the redactor, in any number.
- Carrier: C:/QAFactory/forge2-repo/factory/tools/knowledge/patterns.go::SecretPatterns and ::JoinSecretPatterns; C:/QAFactory/forge2-repo/factory/tools/knowledge/knowledge.go::secretPatternKey; key table C:/QAFactory/forge2-repo/factory/data/knowledge-keys.yaml.

3. Line 7: "...hands that file to a new helper agent that starts with a fresh context (a stage)."
- True only for a step's first hand-out. A later page of a step, a return after a check, an answer turn and a cut step use the same-worker text: send the brief to the subagent that did the stage last if it can still be messaged; a fresh one only otherwise.
- Carrier: C:/QAFactory/forge2-repo/factory/data/assignments.yaml::part_next_same; C:/QAFactory/forge2-repo/factory/tools/free/next.go::door (chooses part_next_same when same or reopened holds, part_next_led otherwise).

## Mode-qualified diagram edges (true in one mode, false in another)

4. Diagram 3, edge RUN -->|dead end| DE ("You choose retry or stop").
- Holds in live only. In comparison and night a dead end writes "stopped" and the request ends without a choice.
- Carrier: C:/QAFactory/forge2-repo/factory/tools/free/run.go::deadEnd (mode == "comparison" || mode != "live" && as.reached == nil writes stopped).

5. Diagram 3, edge RUN -->|ceiling reached| CE ("You choose go_on or stop").
- Holds in live and night. In comparison a ceiling also ends the request without a choice.
- Carrier: the same run.go::deadEnd (the comparison branch applies to ceilings too; the night branch sends the ceiling question).

## Checked and consistent (main points)
- Routes answer, work, work_checked; the two-checker limit (groups_max: 2 in data/free-stages.yaml).
- Onboarding is one step; the --onboard refusal of ordinary requests; the "knowledge unavailable" fallback.
- A gate sends back once; a plan-form dead end; other leftovers become debt.
- Story: sources stop, plan-check stop, two checkers, returns: 2; --flow story and qa-story.
- Ceilings 20100 s and 110 steps; free ceiling --set; onboarding cap of 10 with one ask; FACTORY_MODE values.
- allow holds on its branch, and at onboarding on every branch; deleting lines in opened.jsonl.
- Changed-file check: factory folder, allowed places and plan results are not asked; needs git.
- Install .gitignore contents and conditions; .light-factory paths; collect .gitignore and pack/; project.txt.
- Secret masking in collect words and finding; dashboard rates.yaml; unmeasured.
- No network call: the only process starts are git and the program itself. No hook code.
- All other diagram edges (diagram 1: 16 edges, diagram 2: 10, diagram 3: 18, excluding edges 4 and 5).
- Every linked docs/*.md file exists.

Side note, outside the page: the qa-story text in factory/data/craft-pages.yaml promises an exception "unless they lifted a stop for good". The knowledge key stops (knowledge-keys.yaml) has no reader in factory/tools (grep for "lifted" finds nothing).

## Not checkable from code (listed apart)
- Line 14/16: cost ("several times"; "30 to 40 times" on an 18-line project; "In our measured runs").
- Line 5: the counterfactual "An agent ... could take that as one request and do it in one go."
- Line 163: "A story sends nothing out on its own, only on your word". The no-network part is checked; the agent's own sending and "on your word" are not.
- Line 97: "in a story most of them come before the report" depends on run-time order of questions.
- Line 161: "Files are not cleaned: your answer ... stored as you gave it ... and in the brief". refuseSecret refuses secret text; I did not trace every brief path.
- Line 161: "Text sent to ... is stored with each match". Ambiguous wording; the code masks, stores the masked text, and refuses only if a match remains. Not called false.
- Line 162: "The dashboard is no bill" (statement of intent).
- Line 69: what docs/collect.md says the pack holds (another page).
- Line 159: "does not check whether the steps were really run by separate agents". No such check found, but a negative not proved exhaustively.

## Sentences read
About 118 prose and bullet sentences (my segmentation, approximate); the 13-line generated Commands block is excluded by the non-goals; plus 44 diagram edges (16 + 10 + 18).

## Verdict for the Lead
The page is not accurate as written: sentences 1 to 3 are false, and edges 4 and 5 need a mode qualifier. No accept or reject was run.

## Trail
Files read:
- C:/QAFactory/forge2-repo/factory/README.md (whole)
- <scratchpad>/arch-20261230/docs-reading/program-output.txt (whole; used only for command-level consistency)
- factory/cmd/factory/main.go
- factory/data/free-stages.yaml
- factory/tools/free/free.go, onboard.go, flow.go, next.go, readonly.go, mode.go, ceiling.go, back.go, changes.go, record.go (lines 30-100)
- factory/tools/free/ask.go (lines 160-200, 340-390, 1035-1085)
- factory/tools/free/run.go (lines 40-230, 585-660, 730-780)
- factory/data/gate-rules.yaml
- factory/data/hosts/claude-code.yaml, codex.yaml
- factory/tools/host_adapter/adapter.go
- factory/data/craft-pages.yaml (lines 1-60)
- factory/data/assignments.yaml (lines 1-40, 140-178)
- factory/tools/journal/readonly_test.go
- factory/tools/install/install.go, swap.go (lines 100-175)
- factory/tools/stop/stop.go
- factory/tools/opened/opened.go, branch.go
- factory/tools/collect/collect.go (lines 148-172, 236-258, 380-430), pack.go (lines 1-150), hide.go
- factory/tools/changes/changes.go (by grep)
- factory/tools/knowledge/patterns.go
- factory/data/knowledge-keys.yaml
- factory/docs/dashboard.md

Glob: factory/**/* (in C:/QAFactory/forge2-repo); .light-factory/**/*.{yaml,yml,json} returned nothing.

Grep (content mode unless noted):
- qa-|--flow|command_default|collect pack|only when|went wrong in factory/data
- qa-story|--flow|qa-collect in factory
- recordReadOnly|func checkRecord|func runRecord|func ReadOnly in factory
- gitignore|install.json|.light-factory|opened.jsonl|stopped.json|reply.md|ceilings.jsonl|knowledge.yaml|project.txt|journal.jsonl in factory/tools
- opened\.Any|opened\.Add|opened\.Branch|Any\b in factory/tools/free
- QuestionsMax|questions_max|onboardingAsked|one ask|at most one in factory/tools/free
- "night"|"comparison"|"live" in factory/tools/free
- answer\.md|not independent|independent|same helper|fresh|route in factory/data
- part_next_same|part_next_led|part_onboard_request|part_cut in factory/data/assignments.yaml
- unavailable in factory/tools/free
- "net/http"|"net"|os/exec|exec\.Command|"git" in factory (positive control: matched os/exec and "git")
- settings\.json|hooks|PreToolUse|PostToolUse in factory (positive control: matched the word hooks in comments)
- "lifted"|stops in factory/tools (positive control: matched stops)
- ModelView|RedactText|Redacted\(|Masked\( in factory/tools/free
- rates\.yaml|index\.html|unmeasured|transcript|weeks|archive in factory/tools/dashboard
- func Start\(|func ResolveTicket|assign in factory/tools/journal
- ignored|--ignore|ls-files|"diff" in factory/tools/changes/changes.go

## Not done
- Not read: factory/tools/free/stop.go, brief.go, save.go, state.go; dashboard Go code beyond grep; dashboard/price.go; journal code beyond grep.
- Not verified: the dashboard's unmeasured wording for a model with no rate (checked only against the dashboard doc).
- Not compared: the attached output's build (e465e9067) against current HEAD; I read the current code.
- Not read: factory/craft/ pages and docs/collect.md (existence only).
- Not run: no verification command, since no edits were made.

## factory/docs/collect.md (t-11700EIN)

t-11700EIN scout digest: factory/docs/collect.md checked against the Go code and the attached program output. Repo root: C:/QAFactory/forge2-repo. Keys are path::symbol.

VERDICT (facts, not a judgment on the page): 1 sentence is false against the code in substance; 2 quoted messages differ from the code in form only (backticks). Everything else checked matches.

## False sentences

1. Sentence (page line 103, verbatim): "A name of up to four characters written in plain Latin letters and digits can stay where it is part of a path or of a longer word: for the user `zq`, `/opt/zq/x` changes while `zq/x` and `zq` in a sentence stay, and `anna` stays in `annasmith`."
   - True instead: only names of one or two characters stay where they are a path part with no separator before them. Carrier: factory/tools/collect/hide.go::pathOnly (n<2, or n==2 and not CJK) and factory/tools/collect/hide.go::nameRule (the `len(name) <= 4` branch, boundary `(^|%[0-9a-f]{2}|[^a-z0-9])` before and `([^a-z0-9]|$)` after). A 3- or 4-character plain name is replaced when a separator or the text start stands before it: user `anna` gives `anna/x` becoming `<user>/x` and `/opt/anna/x` becoming `/opt/<user>/x`.
   - The `zq` example (2 characters) and the `annasmith` half (stays inside a longer word) are true. Only the "part of a path" clause is false, for 3–4 character names.

2. Quote form (page line 26, table): "the words file `<path>` cannot be read: `<cause>`".
   - Code prints "the words file <path> cannot be read: <cause>" with no backticks. Carrier: factory/tools/local/package_data.go::ReadText. Substance true.

3. Quote form (page line 113, print list): "Left out: `collect/<name>` (`<reason>`)".
   - Code prints "Left out: collect/<name> (<reason>)" with no backticks. Carrier: factory/tools/collect/pack.go::gathering.leave. Substance true.

## Sentences not checkable from code (listed apart, not called true or false)

- Page line 72, "In a trial, requests run outside a chat, with no session id, were marked as unmeasured." (a trial claim).
- Page line 103, "In a trial, the name of a made-up person and company went into the file as written." (a trial claim).
- Page line 181, "another version control system does not read this file." (a fact about other tools, not in the code).
- Page line 72, "A request can be priced only when the program finds the session file of the chat that ran it and can read it": the rates half is traced (factory/tools/dashboard/price.go::Compute, ::Load). The session-file matching (factory/tools/host_adapter, dashboard/capture.go) was not traced. Partly checkable only.

## Checked and true (summary by section, each read in full)

- Intro and "What it is for" (lines 3–11): the three commands, the `.light-factory/collect/` root and "The pack sends nothing" match cmd/factory/main.go::commands and collect.go::Run.
- "Your words" (15–31): path `words/<stamp>-<n>-request.txt` matches collect.go::create; the ReadText messages (empty, over 1048576 bytes, read failure) match package_data.go::ReadText; the UTF-8/NUL message matches collect.go::readInput; "redacted words still contain sensitive data" and "the words with secrets removed exceed 1 MiB: send shorter words" match collect.go::words; the print line matches. The page is right that nothing is written on a refusal.
- "A note of a fault" (35–45): kinds list, 40-character cut, `other` default match collect.go::word and ::finding. The slash refusal matches journal/tickets.go::ValidTicket and ::badRune. "secret detected: mask the value before recording it" matches local/store.go::Store.Check. The blank-space rule matches ::finding.
- Typed wrong (49–51): the message matches collect.go::parse and local/options.go::Options. The stop refusal matches cmd/factory/main.go::refusedByStop (collect has no whileStopped) and tools/stop/stop.go::standingText ("factory stop --lift").
- The pack and `--questions` (55–57): collect.go::Run passes questions to pack.go::pack; questions are cut and set to `not_said` by default.
- What it reads (61–72): records folders, project.txt and .gitignore match pack.go::pack and ::records. journal path requests/journal.jsonl matches journal/journal.go (journalPath). stages.jsonl and free/<id>/ match capture.go (the "free/<id>/stages.jsonl" message) and free/state.go (rec.Dir). Session places match data/hosts/claude-code.yaml::transcript.place (~/.claude/projects/*/{session}.jsonl) and data/hosts/codex.yaml::transcript.place (~/.codex/sessions/*/*/*/rollout-*-{session}.jsonl). Correction path matches dashboard/page.go::rateList (Work/dashboard/rates.yaml) and the package list at data/rates.yaml. Git check matches changes/changes.go::Tracked.
- File name and fields (76–92): pack/<stamp>-<n>-<project>.json matches pack.go::pack. Each field name in the table matches packFile, packFinding, packPath (no request id, no ticket name), packDoubt, returnRow. RequestRow and StageTime fields match the page. Gap words match pack.go's RequestGaps constants and dashboard/numbers.go::requestGaps. An empty list when there are no requests and the omission when not counted match pack.go::requests.
- What is cleaned (96–105): first cleaning matches collect.go::finding, ::words, ::Doubt, ::Return (names stay, mask only). Second cleaning matches pack.go::gathering.clean and hide.go::hider.text, ::anyHome, ::identity (user, full-name words, project folder, home folders). Mail address and `name@intranet` behaviour match the emailRe in collect.go. The words of the program's own lists are kept (ownWords in pack.go). The `<secret>` fallback matches local/store.go::Mask. The "/srv stays" claim matches anyHome (only home and users). Secret patterns from project knowledge are wired at cmd/factory/project.go::openStore via knowledge/patterns.go::JoinSecretPatterns, matching data/knowledge-keys.yaml::secret_patterns.
- What it prints (109–118): the Packed line, Requests lines, "Left out" with the 20-line cap, repository lines, the words-theirs line, the .gitignore warning, user-name warnings, and the closing lines match pack.go::gathering.print and ::requests.
- When it refuses (122–125): both messages match pack.go::list and ::projectNumber exactly.
- Chat command (129–142): craft-pages.yaml::more_commands (qa-collect) text matches each listed instruction (only on request, two questions in one message, "Ask once; when their call already answers, do not ask", reply via collect words and finding, pack with `--questions answered`, read whole and offer replacements, repository files on the person's word, end with path and "nothing was sent", hand-made file with no program clean). The `--command qa-collect` flag is in the attached usage line. Installing is covered in docs/install.md (line 126).
- Free-request records (146–158): paths written only by free/save.go::pathLine (no path for an answer route, via closeAnswer; none when no steps; none after a stop via run.go mayWrite). doubt written by free/save.go::doubt after the planner gate (run.go, call near line 210) and only when plan.Doubt is set. return written by free/run.go::keepReturn, from giveBack and back.go. Onboarding path via save.go::saveOnboard → pathLine. Fault-note brief: data/assignments.yaml (section "A fault of the factory itself"). Planner masking brief: data/assignments.yaml (route_doubt, request_masked "replaced by [masked]"). Dashboard reads findings: dashboard/factory.go (collect.Findings).
- What you decide (162–167) and the .light-factory table (171–181): project.txt from ::projectNumber, .gitignore "*" written only when absent or 0 bytes (collect.go::ignore), other text kept.
- What it does not do (185–191): no deletion code in the three collect files, no encryption, no name masking of record texts: all match.

## Side observation (code, not the page)

- factory/tools/collect/collect.go::finding has a comment "it works after a stop too". factory/cmd/factory/main.go::commands gives collect no whileStopped, so under a stop it is refused. The page is right; the comment is stale.
- The attached program output (usage lines for collect, stop, dashboard, host_adapter, install and the free/record refusals) matches the current Usage constants. Its build digest (6aa1a02f...) was not compared with the repo HEAD, which was not measured.

## Sentence count

About 148 units: sentences, table rows and bullets, one each, counted by hand from the page. The count is approximate (±5).

## Trail

Files read in full: factory/docs/collect.md; <scratchpad>/arch-20261230/docs-reading/program-output.txt; factory/tools/collect/collect.go; factory/tools/collect/pack.go; factory/tools/collect/hide.go; factory/cmd/factory/main.go; factory/tools/local/options.go; factory/tools/free/save.go (lines 108–243 and 520–633); factory/tools/free/run.go (190–230, 660–710); factory/data/craft-pages.yaml (1–60); factory/data/hosts/claude-code.yaml; factory/data/hosts/codex.yaml; factory/tools/dashboard/numbers.go.
Read in part: factory/tools/local/package_data.go (20–100); factory/tools/local/store.go (25–215, 356–380); factory/tools/journal/tickets.go (1–62); factory/tools/changes/changes.go (60–110); factory/cmd/factory/project.go (100–140).
Globs: factory/tools/collect/**; factory/cmd/**/*.go; factory/data/**.
Content searches (case-insensitive where stated, positive controls included): in factory/tools/local for `func (ReadText|Options|Usage|Plain)|func ReadText|...|Mask\s*=|...`; in factory/cmd/factory/main.go for `(?i)stop`; in factory for `qa-collect|collect\.(Path|Doubt|Return|Requests|Findings)\(`; in factory/tools for `func Standing|func ValidTicket|func Tracked|func Requests...`; in factory/tools for `rates\.yaml|journal\.jsonl|stages\.jsonl|plan\.json|"projects"|\.claude|\.codex|sessions`; in factory/tools/dashboard for `rateList|func Load|note|Why`; in factory/data for `(?i)collect finding|fault note|...` (positive control: hits at assignments.yaml line 97 and craft-pages.yaml lines 17, 29); in factory/data/assignments.yaml for `request_masked|masked` (hit at line 7); in factory/tools for `secret_patterns|func Component`; in factory/tools/free for `\.pathLine\(|\.doubt\(\)|\.giveBack\(|keepReturn\(|closeAnswer`; in factory/tools for `mayWrite\(|\.light-factory`.
Docs grepped only for cross-checks: factory/docs/install.md, dashboard.md, knowledge.md, safety.md, journal.md, free-request.md.

## Verification run

None: this scout edited nothing and wrote no file. The journal was not touched (no accept or reject).

## Not done

- No binary was built or run (no shell tool). The attached output was used as given; the usage lines were compared with the source constants only.
- The `register --print` output of qa-collect was not traced through factory/tools/host_adapter (the test expectation at factory/tools/host_adapter/adapter_test.go was seen in a grep, not run).
- The session-file matching that decides whether a request is priced (factory/tools/host_adapter, factory/tools/dashboard/capture.go) was not read in full.
- The Store.Redact pattern table (factory/tools/local/store.go and the shipped patterns in factory/data/secret-patterns.yaml) was not read; only the wiring at project.go::openStore was checked.
- The full free-request briefs (factory/tools/rows) were not read beyond the two passages in data/assignments.yaml.
- factory/FACTORY.md and factory/RULES.md were not used, as instructed.

## factory/docs/craft-pages.md (t-11701EIN)

DIGEST, t-11701EIN, scout, page factory/docs/craft-pages.md (read against the code under factory/cmd and factory/tools, factory/data, factory/craft, and the attached program output)

VERDICT (for the Lead; I wrote no journal row and ran no accept or reject): the page is not clean. Six sentences are false as written: five are false for `--flow story` requests, and one is false in part. For ordinary (non-flow) requests, every claim I checked matches the code.

A. FALSE SENTENCES (verbatim | what is true | carrier)

1. Section "The briefs", after the table: "The planner, an agent, chooses the pages."
 True: a planner runs only for ordinary requests. For `--flow story` no planner runs; the plan is built by storyPlan. Carriers: factory/tools/free/run.go::newRunner (a flow goes to storyPlan, not readPlan), factory/tools/free/flow.go::storyPlan ("no planner runs").

2. Section "What you decide, and where you are asked": "The program has no question about which pages to use, and no command to pick, add or swap them. You decide what you ask for in your request, and the planner picks the pages from that."
 True for ordinary requests only. For `--flow story` the step pages come from the table's core lists (factory/data/free-stages.yaml, rows story_sources, story_plan, story_plan_check, story_test, story_check, story_report), plus added_pages rows. The agent writes those rows with `factory record add --task <id> --file <rows>` (the usage line in the attached output; factory/data/record-schema.yaml::added_pages, steps story_plan and story_plan_check). factory/tools/free/flow.go::portions adds them to the first part. So a command does add pages in that route, and no planner picks them.

3. Table row in "The briefs": "doing the work | the pages the plan sets aside for this step, whole; the other pages of its actions by path"
 For `--flow story` there is no plan. A step is handed its moment's pages whole from the table (factory/tools/free/flow.go::core, ::portions; story_test core: stand, exploration, deep-look, manual-pass), plus the added pages. Ordinary requests: true (factory/tools/free/brief.go::fill.executor; factory/data/assignments.yaml rows free_execute and part_exec_pages).

4. Table row in "The briefs": "the final answer | no page whole; where its instructions rest on a page, they name its path"
 For `--flow story` the last step, story_report, is handed the page `report` whole (factory/data/free-stages.yaml::story_report, core moment report_start with pages ["report"]; factory/tools/free/flow.go::core hands parts[0].Pages whole). Ordinary requests: true (factory/tools/free/brief.go::fill.final passes no page; the free_final text in factory/data/assignments.yaml names pages by path).

5. Section "The briefs", refusals: "when the missing page is the one due to a checker as its second or later page, the message begins \"feed: page\"."
 For a flow checker's second or later part the message begins "brief: page", not "feed: page". The flow branch of factory/tools/free/feed.go::partText calls fill.pageBlocks, which calls factory/tools/free/brief.go::fill.page ("brief: page %s of %s: ..."). "feed: page" comes only from the non-flow branch of partText. Ordinary requests: true.

6. Section "What the program checks in the plan" (tail of "What it does not do and does not guard"): "Whether they are the right pages for your request is not checked."
 False in part. When the plan answers tests_product true (and person_sees true), the program does check that the tied pages sit in executor_pages and in one checker group: factory/tools/free/gates.go::testingProblems and ::heldProblems, with the pages from factory/data/free-stages.yaml::free_plan (test_page deep-look, view_page manual-pass). The sentence holds for every other page. The page itself says this in its "Two pages are tied" paragraph.

B. TRUE WITH A QUALIFIER (not counted as false)
- "makes a record folder for the request and copies the pages into it": when other unfinished requests are open and --new is not given, nothing is written (factory/tools/free/free.go::startLocked, sayHeld).
- "the request stops" (plan form still fails after the return): the request waits at a dead end for `free resume --choice retry|stop` (factory/tools/free/state.go text "the request waits for your choice at a dead end"; free.go::offeredAt; ceiling.go::deadChoices). Wording only.
- "After planning, the program checks the page ids..." and "The planning step is handed back once...": these describe the ordinary route. A flow has no plan.json; its added pages are checked by story_gate.go::pageFault. Onboarding has no planner either (run.go::onboardPlan), which fits its table row.
- "After a page, `factory free next` tells the agent to write the checker's reply...": not after a flow step's last part (flow.go::replyDue: no reply owed for the last part of a flow step).
- "The checks that the shipped table and the page files agree are tests run on the factory's source. The installed program does not run them.": the installed program does run one check on every start: factory/tools/free/record.go::craftFiles refuses a listed page that is missing or unreadable, and pagescheck.PagePath checks the file's form. The tests are not run by the installed program.
- "about 3 pages": the constant is factory/tools/rows/brief.go::MAX_PAGES = 3, a code constant, not a data file. "up to two checkers": factory/data/free-stages.yaml, free_check, groups_max 2.
- The diagram: it shows ordinary routes only (no flow, no onboarding).

C. NOT CHECKABLE FROM CODE OR THE ATTACHED OUTPUT
- "The second holds questions for the author of a piece of work and criteria for whoever reviews it." The content of 33 craft page files. I read the How checked sections of factory/craft/bug.md and factory/craft/questions-to-person.md (head) and they match. I did not read the other 31.
- "A craft page is written testing know-how on one topic": a description, no carrier.
- The attached output covers only usage lines, version, install digest, and "no root" exits. It has no output for `host_adapter register --print`, `free start`, `free next` or `free said`. The printed texts of those commands (the entry and command text, the refusals, the brief and reply messages) are checked against code only. No program was run.

D. COUNT
About 101 units read: prose sentences, bullet items, table rows and diagram edges, counted by hand. The generated table between the generated marks was not read (excluded by the brief).

E. TRAIL
Files read (absolute, under C:/QAFactory/forge2-repo): factory/docs/craft-pages.md; the attached output <scratchpad>/arch-20261230/docs-reading/program-output.txt; factory/data/craft-pages.yaml (whole); factory/tools/host_adapter/adapter.go (whole); factory/tools/free/record.go (whole); factory/tools/pages_check/selfcheck.go; factory/tools/pages_check/pages_check.go; factory/tools/free/brief.go (whole); factory/tools/free/feed.go (whole); factory/tools/free/gates.go (ranges 250-520 and 360-520); factory/tools/free/next.go (1-400); factory/tools/free/flow.go (whole); factory/tools/free/save.go (300-400, 530-620); factory/tools/free/run.go (55-100, 585-685); factory/tools/free/story_gate.go (215-265); factory/tools/free/free.go (94-213, 300-330); factory/tools/free/ceiling.go (360-375); factory/tools/install/swap.go (50-95); factory/data/free-stages.yaml (whole); factory/data/assignments.yaml (lines 1-60); factory/data/record-schema.yaml (30-50); factory/craft/bug.md (78-100); factory/craft/questions-to-person.md (1-12); the list of factory/craft/*.md (33 files).
Searches (Grep unless noted): in factory/craft, "^## Outcome\s*$" and "^## How checked\s*$" (both 33 files); in factory/tools, "digest|sha256|Verify\(|trust" (non-test; hits in install, changes.go, and adapter.go's comment); in factory/tools/free, "digest|sha256|trust" (no hits in free); in factory/cmd, "craft|pages|ReadIndex" (hits only in tests); in factory/tools, "CriticCriteria|critic_criteria|HowCheckedHead|How checked" (hits in pages_check.go struct and in run_test.go's renderer only); in factory/tools/rows, "MAX_PAGES|STAGE_MINUTES"; in factory/tools/free, "added_pages" (positive hits in flow.go, story_gate.go); in factory/tools/free, "retry|handed back|go_on" (hits in free.go, ceiling.go, run.go); in factory/tools/free, "craft page|pages/|index\.md" and "unreadable|restore the trusted package"; in factory/tools/free, "is missing|has no reply yet|is not in the plan|feed: page|brief: page" (hits in next.go, feed.go, brief.go, record.go); in factory/tools/paths, "light-factory"; in factory/tools/install, "Join\(|factory|craft"; Glob factory/craft/*.md (33) and factory/**/*.
Positive controls, same tool and pattern shape, each returned hits in the same tree: "craft|pages|ReadIndex" in factory/cmd returned pagescheck hits in verbs_test.go; "digest|sha256|trust" in factory/tools returned hits in install and changes.go; "CriticCriteria|..." returned hits in pages_check.go; "MAX_PAGES" returned rows/brief.go; "feed: page" and "brief: page" both hit their own files.

NOT DONE
- No program run; the built binary was not executed. Findings rest on code reads and the attached output only.
- The attached output is from build e465e9067; I read the working tree at C:/QAFactory/forge2-repo. I did not check the working tree against that commit.
- Not read: factory/tools/free/onboard.go and state.go in full; factory/data/assignments.yaml beyond lines 1-60 (part_checkers, part_knowledge_field, part_aim not read); factory/tools/rows/brief.go beyond the constants; the bodies of 31 craft pages; the generated table (excluded by the brief).
- Not verified end to end: that `record add` accepts an added_pages row in a live story request (read from record-schema.yaml, the usage line and story code only).
- No edits were made, so no verification run was due. No journal row was written; no accept or reject was run.

## factory/docs/dashboard.md (t-11702EIN)

DIGEST t-11702EIN: factory/docs/dashboard.md checked against the Go code under factory/tools/dashboard, factory/tools/free, factory/tools/journal, factory/tools/stop, factory/cmd/factory, the data under factory/data, and the attached program output.

Result: 2 sentences false (1 in the command form, 1 in a narrow case). Everything else checked is consistent with the code. Only two of the page's sentences are false against the code.

FALSE 1
- Page sentence (section "When the page is built", last paragraph): "`factory free status` for a request that is finished, stopped or at a dead end prints a `cost: see` line with the place of the page."
- What is true: the line is printed only with a task id, `factory free status --task <id>`. With no `--task`, `status` lists the unfinished requests only and prints no cost line. The line is printed when the request's last state is done or stopped, or it is at a dead end.
- Carriers: C:/QAFactory/forge2-repo/factory/tools/free/free.go::status (a["task"]=="" -> listOpen; a task -> view); C:/QAFactory/forge2-repo/factory/tools/free/state.go::view (prints "cost: see %s", gated by stopsHere); C:/QAFactory/forge2-repo/factory/tools/free/state.go::stopsHere; C:/QAFactory/forge2-repo/factory/tools/journal/account.go::StateClosed (done or stopped).

FALSE 2
- Page sentence (section "What it does not do and does not guard", bullet 2): "It does not guess a price. A model with no rate has no amount, and a total that includes it is marked incomplete."
- The first sentence is true. The second is false when every part of the total lacks a rate: the cell then reads `unmeasured: <reasons>`, not `incomplete`. It reads `<amount> (incomplete: ...)` only when some part is priced.
- Carriers: C:/QAFactory/forge2-repo/factory/tools/dashboard/page.go::money (case len(parts)==0 && len(why)>0 returns plain(tt.f("unmeasured", ...))); C:/QAFactory/forge2-repo/factory/tools/dashboard/price.go::Compute (returns Why "no rate for <key>"), price.go::Sum.

NOT CHECKABLE FROM CODE (listed apart, neither true nor false)
1. "You open it in a browser." (L9): browser behaviour.
2. "...or ask the agent in your chat to run them." (L11): agent/host behaviour.
3. "Warnings names the gaps and does not say which lines they touch" (L150): "lines" is ambiguous. Warnings lines do carry the request id and session text (C:/QAFactory/forge2-repo/factory/tools/dashboard/capture.go::Unmeasured.Line), with no link to table rows. Needs the owner's meaning of "lines".
4. "...the stop can leave no end in the journal, and then the page is not rebuilt" (L82), the runtime condition "the host gave the chat that stops it no session id": a live-state condition, not measured here. The consequence is code-consistent: C:/QAFactory/forge2-repo/factory/tools/journal/journal.go::PathEnd (a closing form with no file and a printed session gives id "", so no EndBuild); C:/QAFactory/forge2-repo/factory/tools/free/save.go::closeEnded.
5. "...it does not stop anyone who can read your disk from reading the amounts" (L154): OS permissions; the code only writes a `.gitignore` containing `*`.
6. The content claims about journal.md and collect.md (L156): the link targets exist (C:/QAFactory/forge2-repo/factory/docs/journal.md, C:/QAFactory/forge2-repo/factory/docs/collect.md); their content was not read.

CHECKED AND CONSISTENT (summary)
- Commands and output: the usage refusal `expected the verb page, archive or show` plus the usage line (program output line 65; dashboard/cmd.go::CheckArgs); `dashboard: built <place>` (cmd.go::sayBuilt, page.go::ShownPlace); `dashboard: not built: ...; if the dashboard folder is in the way, free it` (cmd.go::page); `--end` form, 60 s cap, build.log, build-error.txt (cmd.go::pageEnd; end.go::StartEnd, writeBuildError); `dashboard is a link or not a folder` (page.go::folderState); `archive`/`show` success line `dashboard: moved to the archive|shown: <ids>; built <page>` and `also in the archive now:` (archive.go::move, keepWords, movedLine; labels in dashboard.yaml); `no request or ticket` refusal (archive.go::named, journal/tickets.go::ResolveTicket returns the id unchanged when unmatched); "the choice is not saved" on refusal (keepWords returns before write); archive.json not overwritten when unreadable (keepWords).
- Archive rule: latest 5 per group (tested / others), open requests shown, archived left out of Cost and single-request views, counted in trends and in findings and needs (archive.go::archived, shownPart; page.go::cutArchived; trends.go::costByWeek uses captured; factory.go::factoryPage findings from collect.Findings; blocks.go::findingsBlock).
- `no ticket since <date>` line, and the `no ticket` line of By ticket (archive.go::shownPart; page.go::walkTickets).
- Active time: 120 s gap cap; waiting counted whole (page.go::timelines, waitCells; data/dashboard.yaml active_gap_s=120).
- Trends: 12 weeks (data/dashboard.yaml trend_weeks=12; trends.go::window); orchestrator share over requests known in full (trends.go::share, costWeek.N/M); kept weeks with "kept from" (trends.go::costWeeks); weeks.json only for finished whole weeks, not written over when damaged (trends.go::keepWeeks, readWeeks, weeks_damaged label).
- Price: kinds in, out, cache_read, cache_write, cache_write_1h (journal/journal.go TokenKinds); rate row fields incl. tariff_date/currency/model (price.go::rowJSON.rate, lineRows); latest row on or before the day, else the earliest (price.go::pick); correction replaces every row of its model (price.go::withCorrection); unreadable correction -> list alone plus warning (withCorrection Notes -> page.go::warnings); `<low> to <high>` (page.go::money); server-tool gap (price.go::Price); `no rate for` (price.go::Compute); "not your subscription bill" label (data/dashboard.yaml tariff); the cross in the Data column (labels complete/not_complete).
- Data files: data/rates.yaml row format matches the example; data/hosts/claude-code.yaml place `~/.claude/projects/*/{session}.jsonl` with children `{stem}/subagents/*.jsonl`; data/hosts/codex.yaml place `~/.codex/sessions/*/*/*/rollout-*-{session}.jsonl`; `session not found` (host_adapter/transcript.go:661).
- Files: index.html, weeks.json, archive.json, rates.yaml, build-error.txt, build.log, and the `.gitignore` with `*` (page.go::place); Testing per-request tabs and verdict/questions/tests (testing.go::testing, requestTab); Factory tab (factory.go::factoryPage); top 10 tools (page.go::topTools); hot share over in+cache_read+both writes (page.go::hotShare, price.go::promptKinds); tabs and sections (page.go::Build views map; Tabs array).
- No script and no server: the template has no script (page.go pageTemplate; CSP default-src 'none'); no net listener in factory/ (grep, non-test files).
- Stop refusal: dashboard has no whileStopped, so refusedByStop applies (cmd/factory/main.go::commands, refusedByStop; tools/stop/stop.go standingText).
- The `factory` program path: .light-factory/factory/bin/ (cmd/factory/main.go::packageRoot; stop.go text); the page's data path .light-factory/factory/data (Package/data).
- Background build triggers: EndBuild called after a path_end write (free/save.go lines for closeEnded, closeAnswer, the saver), so "the background when a request's end is recorded" holds.
- Sentence "build-error.txt ... absent until a build fails, emptied by a good one" holds (end.go/pageEnd clears on success only when old != "").

COUNT: about 115 sentence units read (sentences, bullets, the 9 Cost-tab table rows, the 6 file-table rows, the 4 mark bullets and the code block, counted by hand; no diagram on the page).

VERIFICATION RUN: none. No edits, so no verification run was due. journal.py was not run.

TRAIL
Files read (Read): C:/QAFactory/forge2-repo/factory/docs/dashboard.md; <scratchpad>/arch-20261230/docs-reading/program-output.txt; C:/QAFactory/forge2-repo/factory/tools/dashboard/cmd.go, page.go, end.go, archive.go, price.go, trends.go, capture.go, testing.go (lines 100-220), blocks.go (195-265), factory.go (200-260); C:/QAFactory/forge2-repo/factory/data/dashboard.yaml; C:/QAFactory/forge2-repo/factory/data/rates.yaml; C:/QAFactory/forge2-repo/factory/data/hosts/claude-code.yaml; C:/QAFactory/forge2-repo/factory/data/hosts/codex.yaml; C:/QAFactory/forge2-repo/factory/cmd/factory/main.go; C:/QAFactory/forge2-repo/factory/tools/free/save.go (grep context), state.go (lines 170-180, 236-256, 350-400), free.go (lines 236-257); C:/QAFactory/forge2-repo/factory/tools/journal/journal.go (lines 400-445); C:/QAFactory/forge2-repo/factory/tools/journal/tickets.go (lines 95-140).
Searches (Grep/Glob): Glob "factory/**/*" under C:/QAFactory/forge2-repo; Grep "(?i)dashboard" in factory (files_with_matches); Grep "EndBuild|StartEnd\(|cost: see|session not found|TokenKinds\s*=|Start = |var Start" in factory, glob !**/*_test.go; Grep "dashboard" in factory/cmd; Grep "(?i)dashboard|stop --lift|--lift" in factory/tools/stop; Grep "closeEnded\(|func PathEnd|func stopsHere|stopsHere\(|no session id|printed:" in factory/tools; Grep "func ResolveTicket|func Accounting|...|journal\.jsonl|Package|Work" in factory/tools; Grep "linesShown|view\(|\.captured\b|\.cap\." in factory/tools/dashboard; Grep "<script|ListenAndServe|net\.Listen|http\.Serve|net/http" -i in factory; Grep "view\(s, |status" in factory/tools/free; Grep "findingsBlock|needsBlock|collect.Findings|requestTab|col_questions|col_verdict" in factory/tools/dashboard; Grep "archived_here|archivedNote" in factory/tools/dashboard; Grep "func StateClosed|StateKinds" in factory/tools/journal; Grep "^func |..." in free/state.go.
Not read: numbers.go, factory.go beyond 200-260, testing.go beyond 220, free/run.go, host_adapter/transcript.go beyond line 661, journal/account.go, install package, collect.md and journal.md contents.

Not done: the content of journal.md and collect.md (outside the page's claims); the live state of a host session id (not measurable from this role's tools); the browser behaviour; the exact wording of `session not found` in the Unmeasured line (only the string's existence was checked).

## factory/docs/free-request.md (t-11703EIN)

DIGEST t-11703EIN: factory/docs/free-request.md checked against the Go code and data

Verdict on the page: two statements are not true as written; the rest of the checked claims hold. Nothing was edited, so no verification run was needed. No journal accept or reject was run.

A. False or not true as written

1. Line 28, "**A held start.** When the project has unfinished requests, `start` creates nothing." Line 18 says the same ("Unfinished requests also hold a new start back"). This holds only when at least one unfinished request is readable. An unfinished request whose record cannot be read is listed but does not hold a start.
   - True instead: the held start needs a readable unfinished request; an unreadable one is listed with "its record cannot be read" and holds nothing.
   - Carriers: `C:/QAFactory/forge2-repo/factory/tools/free/free.go::startLocked` (`if open.readable > 0 && !as.anyway { return sayHeld }`); `free.go::openOthers` and `free.go::others` (comment: "Only a readable one holds a start"); `free.go::look` (an unreadable record returns an entry with `readable` unset).

2. Diagram edge `plan -->|"the plan's form fails twice"| dead["your choice: retry or stop"]` (line 93). The label is true in live mode only. In comparison mode, and in night mode for a plan-form failure, the request stops with no choice offered.
   - True instead: live waits for your choice; comparison and night stop. The Modes table on lines 177-181 says this correctly; the diagram does not qualify it.
   - Carrier: `C:/QAFactory/forge2-repo/factory/tools/free/run.go::deadEnd` (`if mode == "comparison" || mode != "live" && as.reached == nil { row["kind"] = "stopped" }`).

B. Checked and true (carrier given in short; full trail below)
- Refusals (lines 11-16): onboarding refusal names the command and ignores an unreadable knowledge file (`onboard.go::startRequest`, `knowledge.Onboarded` err check); request file missing, empty or over 1 MiB (`local/package_data.go::ReadText`, `journal/journal.go` MaxRecord = 1<<20); secret refused before any write (`next.go::refuseSecret`, `free.go::startRequest` before `journal.Start`); ticket conflict and empty FACTORY_STORY (`local/caller.go::SessionTicket`); FACTORY_MODE unknown (`mode.go::modeWord`); emergency stop, only `status` runs (`cmd/factory/main.go::commands` whileStopped, `free/readonly.go::ReadOnly`).
- Start, reminder and listing (lines 24-30): held start lists up to 5 (`free.go::shownOpen`); `--new` (`free.go::startLocked`); reminder once in 7 days, `journal remind --days` (`journal/journal.go::remindDays = 7`, `RemindDays`); reminder only in live mode (`free.go::startLocked`, `remind :=`); status writes nothing and works under stop (`free/free.go::status`, `readonly.go::sayStopped`).
- Onboarding (line 32): one step, no planner (`run.go::onboardPlan`, planning index 0 skipped in `run.go::stages`); 10-question cap (`free-stages.yaml` free_onboard questions_max 10; `ask.go::questionCap`, permission counts in the cap); done saves rows and marker (`save.go::saveOnboard`); onboarding again only for a newer version (`onboard.go::reonboardRefusal`); `--choice stop` writes no marker (`save.go::saveOnboard` runs only in the saver).
- Kinds and stage table (lines 36-75): the generated table matches `factory/data/free-stages.yaml` rows and exits (T1, T5, T2, T3, T4, T6); "six steps of a story" correct (six story_* rows); checkers max 2 (`free-stages.yaml` free_check groups_max 2); route checks (`gates.go::routeProblems`, `checksProblems`, `targetProblems`).
- Diagram edges other than the one in A2 hold: `run.go::stages` (answer: planning only; work: planning and execute; work_checked: plus check and final).
- Hand-over (lines 100-106): brief path `briefs/<n>-<stage>.md` (`next.go::hand`); instructions read from `.light-factory/factory/data/assignments.yaml` (package root, `rows/rows.go::read`); checker reply needed before next (`next.go::needSaid`); ceiling check before brief (`ceiling.go::ceiling`, `hand`).
- Status of the in-flight step with time handed out (line 106): `state.go::handed` and the `part_in_flight` slots with `since`.
- Gate table (lines 112-118): T1 `gates.go::checkPlan` (goal, route, route_why, answer.md for answer, actions and risks for later routes, checkers only for work_checked, pages in index, no page given to two checkers, targets); T2 `gates.go::gateWork`, `evidenceProblems`, `notDoneProblems`, `accountProblems`; T3 `gates.go::gateCheck`, `checkFileProblems`; T4 `gates.go::gateSave`, `shownProblems` (verdict words), `wordProblems`/`noVerdict` (verdict required when tests_product), `defectProblems`; T5 `onboard.go::gateOnboard`, `topicProblems`. Gate predicate taken from `gate-rules.yaml` (`run.go::predicate`, `pages_check/due.go::ReadGateRules`).
- Gate handling (lines 120): one return (`run.go::gate`, `giveBack` when not `r.returned`); plan dead end (`run.go::planLeft`); knowledge leftovers dropped or debt (`run.go::planLeft`, `left`); other stages debt (`run.go::left`); cut hand-out not a return (`next.go::handCut`).
- Answer location (lines 79-81): `answer.md` is read only by the gate (`gates.go::checkPlan`, `readRecord`); no command prints it (`state.go::answerLine` reads save.json only). save.json answer shown while the list waits or the request has ended (`state.go::view`, `stopsHere`).
- Stop table and questions (lines 128-150): offered choices (`free.go::offeredAt`, `deadChoices`); `--file` only with retry or go_on (`free.go::resume`); question file inside the request folder and not empty (`ask.go` near line 481/490); `without` makes nobody asked (`free.go::unattendedFirst`, `ask.go::unattended`); list stop (`free.go::closeList`, which runs `next` after the without claim; falls to a plain end when the plan or a question cannot be read).
- Changed files (line 144): exit check at last route exit only (`changes.go::changes`, `lastOnRoute`); own folder excluded, allowed places excluded, plan results listed separately with deletions still asked (`changes.go::exitChanges`, `madeHere`); git ignored files not seen (`changes/changes.go::Take`, "untracked ones not ignored"); no git or no baseline is a debt (`changes.go::exitChanges`, `sayNoGit`).
- Permission (line 146): `--ban write --glob` (`ask.go` ban branch); allow on current branch, any branch at onboarding (`ask.go`, `opened.Branch`, `opened.Any`); take back by deleting opened.jsonl lines (`ask.go` note text); no permission when unattended (`ask.go`, unattended refusal); ended request opens nothing (`ask.go::saidWrite`, `ended`).
- Ceilings (lines 156-171): defaults work_s 20100 seconds and stages 110 (`free-stages.yaml` ceilings, also `rows/free_stages.go`); 4-hour gap (`gap_max` 14400); 80% line (`ceiling.go::ceiling`, `t.used >= t.Max-t.Max/5`); stop before brief (`ceiling.go::stopAtCeiling`); go_on restarts count (`ceiling.go::portionStart`); word precedence request, project, default (`ceiling.go::ceilings`, `words`); `default` removes (`words`, `delete`); set command (`ceiling.go::ceilingWord`, `ceilingSet`).
- Modes table (lines 177-181): `mode.go::modeWord`, `run.go::deadEnd` (ceilings: comparison stops; night and live wait); no permission when unattended (`ask.go`).
- Record folder (lines 189-200, 202-212): `record.go::Open` (request.md, knowledge.md, index.md, pages/, checks/evidence); `journal.RowsFile` = stages.jsonl; baseline.json (`changes.go::baselineFile`); briefs, questions, plan, work, save, onboard names (`next.go::hand`, `ask.go`, `gates.go`); `.light-factory/` items: `journal/journal.go::journalPath` = requests/journal.jsonl, `knowledge.go` file knowledge.yaml, `opened.go::File` = opened.jsonl, `ceiling.go::ceilingsFile`, `paths/paths.go::ReplyFile` = reply.md, `collect/collect.go::ignore` (creates or fills `collect/.gitignore` with `*`), dashboard rebuilt on end (`save.go::closeAnswer`, `saveFile` path, `dashboard.EndBuild`).
- What a free request does not do (lines 216-221): `stop` refuses later free request commands except status (`cmd/factory/main.go::run`, `refusedByStop`); no undo (no undo code path); debt without git or baseline (`changes.go::exitChanges`).
- Links on the page: `factory/README.md`, `factory/docs/story.md`, `factory/docs/collect.md` exist.
- Attached program output (`scratchpad/arch-20261230/docs-reading/program-output.txt`): usage lines match the page's commands and flags (free start/status/resume/next/said/ask/ceiling; journal remind; stop [--lift]). `--flow` appears in the usage but not on the page; this omission makes no sentence false. The output's "no root" refusal is not on the page.

C. Sentences not checkable from code or the attached output
- Line 139, "When you add words to an ordinary question after its stage has passed, the stage at work gets them: at once where your harness can send a message to a working subagent, and otherwise before that stage is closed." The code has `next.go::withMidwork` and the answer turn, but whether a harness can message a working subagent is host behaviour; not decided from code.
- Line 102, "A stage that goes on from earlier work ... may go back to the same subagent." Depends on the agent host's ability to resume a subagent; the brief text (`assignments.yaml` free_plan/part_next_same) says it, but the host behaviour is outside the code.
- Line 26 and line 110, which depend on the installed package location: the page says `.light-factory/factory/data/...`; the repository holds `factory/data/...`. Checked as the installed path via the package root (`cmd/factory/main.go::packageRoot`, `install/swap.go`); not confirmed against a live install.
- Line 30, "`factory free status --task <id>` shows ... the answers about file changes". Only the permission list (`free.go::openedNote`) and the open questions (`state.go::view`) were read; whether keep/undo answers to changed-file questions are printed was not confirmed.

D. Sentence count
About 110 prose sentences and table rows across 9 tables (generated and hand-written), plus one diagram of 9 edges. This is an approximate count, not a line-by-line tally.

E. Trail
Read (absolute paths under C:/QAFactory/forge2-repo):
- factory/docs/free-request.md (whole)
- <scratchpad>/arch-20261230/docs-reading/program-output.txt (whole)
- factory/data/free-stages.yaml, factory/data/gate-rules.yaml (whole)
- factory/data/assignments.yaml lines 1-419 of 515 (the rest not read; see F)
- factory/tools/free/entry.go, mode.go, stop.go, ceiling.go (whole); free.go (whole); readonly.go (whole); run.go lines 80-130, 480-490, 586-656, 744-777; gates.go lines 265-364, 367-476, 503-692, 693-790, 843-872; onboard.go lines 28-85, 106-125, 256-280; next.go lines 1-215, 396-425; state.go lines 175, 300-305, 335-405, 432-440, 684-705; changes.go lines 40-180, 236-285; ask.go lines 1016-1051; save.go lines 212-232, 352-383, 560-575
- factory/tools/local/caller.go (whole); local/package_data.go lines 28-68; rows/rows.go lines 1-30
- factory/tools/journal/journal.go lines 186-225 and 230-235
- factory/tools/collect/collect.go lines 390-411
- factory/tools/pages_check/due.go lines 1-80
- factory/tools/free/record.go lines 30-60
- factory/cmd/factory/main.go lines 40-118
- factory/tools/free/changes.go, changes/changes.go via grep only (Take/Since comments)
Searches (ripgrep via Grep and Glob):
- Glob factory/**/*.go; factory/data/*; factory/craft/**/*; factory/docs/*.md
- Grep in factory/tools/free (non-test): mode strings "comparison"|"night"|"live", unattended, deadEnd, debt, RunsOn; add( lines in gates.go; verdictWords, noVerdict, needSaid, stopsHere, handed, RowsFile, FACTORY_STORY, SessionTicket, MaxRecord, ReplyFile, opened.jsonl, requests/journal.jsonl, knowledge.yaml, .gitignore, dashboard.EndBuild, Package, predicate, ReadGateRules.

Not done
- assignments.yaml lines 420-515 not read; the brief wording there was not checked beyond what the code paths required.
- factory/craft/*.md not read; not needed for any sentence on the page.
- Not run: no program execution; the attached output was used as given. No live install was inspected.
- changes/changes.go Take and Since bodies, opened.go Branch/Any/Standing, journal.Start/nextTicket, and the test files were not read in full (only the comments and grep hits).
- Story flow files (story_gate.go, record/*) were out of scope and not read.
- Status-view detail for changed-file keep/undo answers (sentence in C) not confirmed.

## factory/docs/install.md (t-11707EIN)

DIGEST t-11707EIN, page factory/docs/install.md (role: scout; no files written, no journal.py call, no accept/reject)

VERDICT
Three sentences are false against the code. Two are flat false and one is a narrow edge. Every other program claim on the page that I could check matches its carrier. The page's refusal texts, the install output, the receipt and digest rules, the gitignore content, the profile and command-form rules and the stop texts all match the code. The attached program output matches the code too.

FALSE SENTENCES

1. Section "Setting up the chat command", bullet for `qa-story`. Verbatim: "`qa-story` starts a [story](story.md): a story, a task or a feature tested as a whole, on a longer and dearer route than `qa-factory`. Nothing else starts one."
   - The second sentence is false as a flat claim. The program also starts a story-flow request from the CLI: `factory free start --request-file <file> --flow story`.
   - Carriers: factory/tools/free/free.go::start (the flag table accepts "flow": true); factory/tools/free/free.go::knownFlow (accepts any word that rows.Flows of the table lists, with no chat-command check); factory/data/free-stages.yaml (top-level "flows": ["story"]).
   - The qa-story command text itself names this same CLI call (factory/data/craft-pages.yaml, more_commands[qa-story].text, second entry).
   - The sentence holds only read as "none of the three chat commands other than qa-story starts one". Read as written it is false.

2. Section "After an interrupted install", third paragraph. Verbatim: "If the folder holds something the install does not put there, it refuses: `incoming directory contains unrelated files; move it aside manually`."
   - False for a run without `--after-cut`. Carrier: factory/tools/install/swap.go::prepare. When the repair flag is false it returns "factory.incoming exists; after confirming no installer is active, rerun with --after-cut" for any existing folder, before the content check that produces the unrelated-files text. The unrelated-files refusal happens only with the flag.
   - True as written for a run with `--after-cut` (the same function's content loop).

3. Intro section, exit-code paragraph. Verbatim: "A refusal goes to the error stream, with exit code 2 when the command was typed wrong and 1 for the other cases."
   - Narrow exception. Carrier: factory/cmd/factory/main.go::main. When os.Executable or paths.Canon fails, it prints the raw error to stderr and exits 2. That case is not a typed-wrong command.
   - Minor. Every other refusal on the page matches report(), which returns 2 only for usage errors (factory/tools/local/refusal.go::Usage and ExitCode) and 1 otherwise.

NOT CHECKABLE FROM CODE (listed apart, not called true or false)

a. Section "Removing the factory", first bullet. The clause "and so do bug reports for which nobody named another place" is not decided by the code I read. factory/README.md (section "What it stores in your project, and where", paragraph after its table) says only that request outputs go "where the request, you or the project say", and gives a default (evidence/) only for evidence. I did not trace the default place for bug files in factory/tools/free. Would need: the free request's default path for bug files.

b. Section "What the written `.gitignore` leaves out". The sentence "Git can see the rest, unless your own ignore rules leave it out." depends on git's behaviour and the user's ignore rules. Not code.

c. Section "Printing the text". The call text `qa-factory: <request>` and "`qa-collect` by its name alone" is data-true (factory/data/craft-pages.yaml; factory/tools/host_adapter/adapter.go::commandBlock). Whether a host routes a typed call to that command is host behaviour. Not checkable.

d. Sections "What it does not do and does not guard", host-side parts. "A printed profile is no proof that your host reads the files as described" is host behaviour. Not checkable. The program-side parts of the same section were checked and are true.

e. Section "The digest of a package", "The digest you approve has to come from a place you trust. A digest computed by the copy you are about to install ... proves nothing". Advice / judgment, not a program claim.

f. Section "What you decide". The "choices are yours" lines are judgment, not claims.

g. Section "Which hosts are known". The generated block between the generated marks was not read (non-goal). The two data files it would name, factory/data/hosts/claude-code.yaml and factory/data/hosts/codex.yaml, exist.

h. Section "Installing and updating", the stop-line case where `.light-factory` is a file: "When `.light-factory` is a file, Windows prints the refusal alone; on other systems the line saying the factory is stopped can be printed ahead of it". This is code-consistent. Carriers: factory/tools/stop/stop.go::Standing (returns "no stop" only on errors.Is ErrNotExist) and factory/cmd/factory/main.go::installPackage. The outcome depends on each OS's Lstat error mapping (ERROR_PATH_NOT_FOUND on Windows, ENOTDIR elsewhere), which I did not measure. The environment check is outside this role's tools -- a tier with Bash is needed.

TRUE, BUT INCOMPLETE (not false, noted)
- Section "Which hosts are known": "its id, then the host's name". The actual line is "claude-code (shipped): Claude Code" (factory/tools/host_adapter/adapter.go::list). The "(shipped)" origin is omitted.
- Section "What it does not do...": the `.git` skip in the digest also applies at any depth (factory/tools/install/tree.go::tree, treeEntry). "at the top of the package" is still not false.

CHECKED AND TRUE (coverage by section; carriers)
- Intro and "What it is for": release layout (factory/tools/install/install.go::Run, factory/tools/install/tree.go::packageShape). Digest definition (tree.go::tree, treeEntry, copyDigest). Exit codes: see item 3.
- "Which build you have": factory/cmd/factory/version.go::versionLine, checkVersion; the `version takes no arguments` text matches Usage in factory/tools/local/refusal.go. The `unknown` default is `source` in version.go. factory/tools/... `factory_build.py` (forge/tools/factory_build.py: `-X main.source`, source_hash, filename `<goos>-<goarch>/factory<suffix>`).
- "The digest of a package": install.go::Run (digest print, EqualFold, PackageDefect "package unreadable:"), tree.go exclusions (.git dirs, no modes, no empty dirs).
- "Installing and updating": install.go::parse, Run, runInstall; install.go::Usage text; swap.go::lockedInstall, stageCopy, swap, writeWitness; state.go::status.print (output lines); ignoreFile, hasGit, createIgnore (gitignore content matches). Refusal texts in the table verified against install.go, state.go, swap.go, install.go::runInstall and local/refusal.go::PackageDefect.
- "After an interrupted install" paragraphs 1, 2 and 4: swap.go::prepare (repair path), lockedInstall (remove old receipt message), swap failure messages, state.go::receiptTree message.
- "Setting up the chat command": cmd main.go command table (three chat commands: craft-pages.yaml common command_name qa-factory plus more_commands qa-collect and qa-story). docs/collect.md and docs/story.md exist.
- "Printing the text", flags and output order: adapter.go::registerArgs, register, chosenCommand, commandBlock (`factory` path with `.exe` on Windows), `command form:`, the markers.
- "The two shipped profiles": factory/data/hosts/claude-code.yaml (entry_place CLAUDE.md, command place `.claude/skills/%(name)s/SKILL.md`, call `/%(name)s <request>`) and codex.yaml (AGENTS.md, no command key, so the default form). Default form place `<work>/%(name)s.md` and call `%(name)s: <request>` in craft-pages.yaml command_default.
- "How a profile is chosen" and its refusals: adapter.go::active, Session, errBadSessionProfile, errTwoProfiles, notShipped, chosenCommand, the gone map (probe, grant).
- Refusals shared by list and register: main.go::refusedByStop, paths.go::Find (no root text), install.go::Approved (run the installed factory copy), stop.go::standingText ("factory stop --lift"), local/store.go::Check ("secret detected: mask the value before recording it").
- "Removing the factory": no uninstall command in main.go's command table; entry line ends "(light-factory entry)" (craft-pages.yaml entry_line); README anchor "what-it-stores-in-your-project-and-where" exists.
- "What you decide": judgment, see item f.
- "The files it keeps" table: install.go, state.go, swap.go, and host_adapter adds no file (adapter.go writes nothing).
- "What it does not do": no signature or download code (grep, below); exec only for git (changes.go) and the factory itself (dashboard/end.go); no uninstall; install does not import free (install.go, state.go, swap.go imports).
- The stop claims: install is `whileStopped: always` and prints the stop line (main.go::installPackage); `stop` is exempt from the receipt check (no openStore in stop.go::Run).

COUNT OF SENTENCES READ
About 150 sentences, bullets and table rows, counted by hand (+/- 5), across all sections of the page. The generated block (items under "Which hosts are known") was not read, per the non-goal.

TRAIL
Files read (Read tool):
- C:/QAFactory/forge2-repo/factory/docs/install.md
- <scratchpad>/arch-20261230/docs-reading/program-output.txt
- factory/cmd/factory/main.go, factory/cmd/factory/version.go, factory/cmd/factory/project.go
- factory/tools/install/install.go, tree.go, state.go, swap.go
- factory/tools/local/refusal.go, factory/tools/local/store.go (lines 30-70)
- factory/tools/stop/stop.go
- factory/tools/host_adapter/adapter.go
- factory/tools/paths/paths.go
- factory/tools/pages_check/selfcheck.go (lines 1-70)
- factory/tools/collect/collect.go (lines 385-415)
- factory/tools/free/free.go (lines 100-145)
- factory/data/hosts/claude-code.yaml, factory/data/hosts/codex.yaml
- factory/data/craft-pages.yaml (lines 1-60)
- factory/README.md (lines 131-155)
- forge/tools/factory_build.py (grep and the lines around its matches only)

Searches (Glob, Grep; the same tool and syntax used for each claim):
- Glob factory/**/*.go; Glob factory/data/**/*; Glob factory/docs/*.md
- Grep in factory/ (non-test .go): `secret detected|no root: walked|run the installed factory copy|light-factory entry|\.gitignore|net/http|os/exec`. Positive control: the same run matched os/exec in tools/changes/changes.go and tools/dashboard/end.go and the `.gitignore` strings. The net-package alternative (`"net"$|"net/`) with crypto/ed25519 and signature was run in a separate query; it matched only os/exec and signature text, and no net import was found.
- Grep in factory/data/craft-pages.yaml, factory/README.md (`what-it-stores|^## `), factory/tools/pages_check (Command, Request), factory/tools/free (flow, --flow, "story"), factory/tools/stop (GOOS, ErrNotExist), factory/tools/free (knownFlow, start, ReadOnly), factory/tools/free (bug), forge/tools/factory_build.py (ldflags, sha256, bin, .exe, def filename)
- Grep in factory/docs for `.gitignore` and `collect/`, `dashboard/` (grep lines only, not whole pages): collect.md, dashboard.md, safety.md, journal.md, knowledge.md.

Not done
- The program was not executed. This role has no Bash tool. The attached output was used as the program's output and was not re-run; this matters for the OS-dependent item h.
- The default place of bug files (item a) was not traced through factory/tools/free.
- Only install.md was read in full. Other pages (collect.md, dashboard.md, safety.md, README.md's other sections, free-request.md) were grepped for the lines the page's claims touch, not read.
- factory/tools/knowledge, factory/tools/journal and factory/tools/dashboard were not read beyond the grep hits.
- No file was edited, so no post-edit verification run applies. No journal.py accept or reject was run.

## factory/docs/journal.md (t-11708EIN)

DIGEST t-11708EIN: factory/docs/journal.md checked against factory/tools/journal/, factory/tools/free/, factory/tools/local/, factory/tools/stop/, factory/cmd/factory/, factory/tools/install/, factory/data/ and the attached program output.

FALSE SENTENCES (1)

1. Row of the table "The row kinds", kind `path_end`, cell verbatim: "end id, request id, ticket it started with, and the name of a file under `.light-factory/collect/` if one was written"
- What is true instead: a path_end row has no `ticket` key. The start ticket is written under the JSON key `story`, not `ticket`. Carriers: factory/tools/journal/journal.go::safeEnd refuses any path_end with a non-empty Ticket, so a row with a `ticket` key is skipped as invalid. factory/tools/journal/journal.go::PathEnd builds the event without a Ticket field and sets `Story` from the story argument. factory/tools/free/save.go::storyOf returns the start row's ticket, and that is what the saver, closeAnswer and closeEnded pass as the story. So the content is the ticket the request started with, under key `story`, resolved to the held spelling. The key is nil when the story argument is "", which happens in the start rollback at factory/tools/free/free.go::startRecord (PathEnd(s, "", "", req.ID)).
- The other half of the cell is true: the file is `collect/<dir>/...` relative to the work folder (factory/tools/collect/collect.go::create), stored as PathFile.

TRUE BUT INCOMPLETE (not counted as false)
- The same path_end row says "a request ends by a stop or by saving its result". factory/tools/free/save.go::closeAnswer also writes a path_end with no file for the answer route, which the page omits.
- The free_on row (through `next`, `said` or `resume`) matches the callers of goOn: factory/tools/free/next.go (two calls), factory/tools/free/ask.go (said route, after the write), factory/tools/free/free.go::answerAt (resume), and factory/tools/free/state.go::writeStop (resume --choice stop). Complete as far as goOn goes.
- The unwritable refusal says "check that the `requests` folder is writable". The code text (factory/tools/journal/journal.go::unwritable) says "check that requests in the work root is a writable folder". Same meaning, wording differs.

SENTENCES CHECKED AND TRUE (grouped; all carriers below)
- Ticket names: 64-byte limit, `.`/`..`, trailing dot or space, Windows device names, control characters and `/ \ : * ? " < > |`, secret refusal: factory/tools/journal/account.go::ValidTicket, badRune; factory/tools/local/store.go::Component, device; factory/tools/journal/journal.go::Start, refile.
- Case-insensitive match to held spelling, A to Z only: factory/tools/journal/account.go::fold, resolve.
- Assigned name LOCAL-<n> one above highest held: factory/tools/journal/account.go::nextTicket, highestFitting.
- Ticket from --ticket or FACTORY_STORY: factory/tools/local/caller.go::SessionTicket; factory/tools/free/free.go::start.
- Printed text on start (file it; say which in one chat line; ask when unsure): factory/data/assignments.yaml, performer-free row `free` (lines[0]); factory/tools/free/free.go::sayFront.
- tickets listing: no journal means no output; line format `<ticket> <date>: <words>`; date UTC from start, refile or end; "no words recorded"; 100-byte cut with "...": factory/tools/journal/tickets.go::runTickets, Ticket.String, OpenTickets; the date and words come from factory/tools/journal/tickets.go::projectRequests and tickets.
- tickets --ticket: order by start, status words open, ended, unknown (only when still open and the session is printed): factory/tools/journal/tickets.go::printRequests; ambiguous-name refusal text: account.go::resolve.
- refile: row added or not (same ticket, no --about: no row, same line); works on ended requests; record keeps start ticket; 200-byte and control-character rules; the four refusal texts and the request-not-found text: factory/tools/journal/tickets.go::refile, refileLocked, runRefile, parseArgs; factory/tools/journal/tickets.go::Usage.
- Secret refusal text "refused: sensitive input; remove the secret and retry": factory/tools/journal/journal.go::check.
- A mail address is not masked: no mail pattern in factory/data/secret-patterns.yaml (positive control: the same grep pattern matches other rows of that file).
- remind: 1 to 3650, no leading zero, `never`, latest row holds, output lines, refusal text: factory/tools/journal/tickets.go::checkRemind, runRemind; factory/tools/journal/journal.go::termDays, RemindDays, remindDays=7.
- Reminder conditions (--new with readable others, live mode, not off, no reminded start row within the term; up to 3 waiting named; held start carries no reminder): factory/tools/free/free.go::startLocked; factory/tools/free/entry.go::openOthers, look, remindedWithin, sayReminder, sayHeld; shownWaiting=3. Onboarding goes through the same start path: factory/tools/free/onboard.go::startRequest.
- Reminder text to the agent: factory/data/assignments.yaml, part_remind, part_remind_waiting.
- Stop: tickets runs while stopped; refile and remind are refused with the standing text beginning "The factory is stopped in this project": factory/cmd/factory/main.go::commands (journal whileStopped = journal.ReadOnly, which is true only for `tickets`), main.go::refusedByStop; factory/tools/stop/stop.go::standingText.
- Outside a project, "no root:": factory/tools/paths/paths.go::Find; factory/cmd/factory/project.go (project path); output of `factory free status` and `factory knowledge list` in the attached output shows the same text.
- Journal file path, one JSON object per line, kind, UTC time, session or "printed:" placeholder: factory/tools/journal/journal.go::journalPath, event, session, now, appendEvent.
- Row kinds: free_start (named or assigned), free_refile (ticket and words), remind (term): journal.go::event, Start, refile, runRemind. free_on rule (unfinished, not last marked, not ended, session id given): journal.go::GoOn, lastMarked.
- Row cases that write no row (held start, refused before the request): free/free.go::startLocked (sayHeld before startRecord), startRecord (oversize before journal.Start). A failed record folder keeps its free_start row: free/free.go::openRecord failure path.
- An end can leave no row (printed session, invalid target, no file): journal.go::PathEnd.
- Lock path requests/journal.lock, about 10 s wait, error text with lock path and advice: factory/tools/journal/journal.go::locked; factory/tools/local/store.go::Locked (wait 10 s, 200 ms steps), ErrBusy.
- invalid line skipped message: factory/tools/journal/journal.go::reportBroken, readReport.
- Listing and refile print the skipped-line message; remind and tickets read via read(): journal.go::read.
- .gitignore does not list the journal: factory/tools/install/swap.go::ignoreFile, createIgnore (list: /factory/, /factory.*/, /install.json*, /request.md, /reply.md, /stopped.json*). The sentence holds; the file is written only on a first install in a git project (swap.go::hasGit).
- Dashboard reads the journal: factory/tools/dashboard/capture.go::Capture (journal.Accounting).
- Does not contact a tracker; does not check who runs a command (no identity code); no text of the request kept (free_start has no text field); refile moves no file (refile writes only the journal); status word is not state; free status with no --task lists unfinished (free/free.go::status, entry.go::listOpen); no sign when a chat closes: all consistent with journal.go and free.go. Verified by absence of stdin reads: grep of factory/tools/journal for Stdin|bufio|ReadLine|Scanner gives 0 matches; the same pattern matches 5 files elsewhere under factory/tools.
- Attached output: usage lines of `factory journal` and the `factory free` form, the "no root:" lines and exit 2 for missing subcommands match the page's commands.

SENTENCES NOT CHECKABLE FROM CODE OR THE ATTACHED OUTPUT
- "Whether git leaves it out depends on your own ignore rules." Depends on the user's repository.
- Which hosts give a session id, so when the `printed:` placeholder or `unknown` status appears in practice (page: "the host gave none" / "a chat whose agent host gives no session id"). The code branches are confirmed (journal.go::session, safeSession); the host adapters were not checked for what they really send.
- "The listing can then still show the stopped request as `open`" and the stop-from-printed-chat example: the code path matches (the start's session decides the status), but a live stop was not run.
- "tells it to ask you" and "tells the agent to file it": the printed text is confirmed; whether the agent obeys is not checkable.
- The link targets (../README.md, free-request.md, collect.md, dashboard.md) exist as files in factory/; their content was not judged.
- "The secret check finds what its patterns describe": a tautology about factory/data/secret-patterns.yaml; the matching engine (secret_rows.go::LoadWithPatterns) was not run.

COUNT: about 86 sentences, bullets and table rows read (counted by hand, +/-2).

TRAIL
Files read (in full or by range): factory/docs/journal.md (whole); <scratchpad>/arch-20261230/docs-reading/program-output.txt (whole); factory/tools/journal/journal.go (whole); factory/tools/journal/commands.go (whole); factory/tools/journal/tickets.go (whole); factory/tools/journal/account.go (whole); factory/tools/local/store.go (lines 30-55, 355-390, 500-580); factory/tools/local/caller.go (whole); factory/tools/local/refusal.go (whole); factory/cmd/factory/main.go (lines 30-120); factory/cmd/factory/project.go (lines 30-80); factory/tools/stop/stop.go (whole); factory/tools/free/free.go (lines 60-300, 405-430); factory/tools/free/entry.go (lines 1-230); factory/tools/free/mode.go (whole); factory/tools/free/save.go (lines 339-383, 530-589); factory/tools/free/state.go (lines 215-260); factory/tools/free/ask.go (lines 515-540); factory/tools/free/onboard.go (grep only); factory/tools/free/next.go (grep only); factory/tools/install/swap.go (lines 110-190); factory/tools/install/install_test.go (lines 95-110); factory/tools/secret_rows/secret_rows.go (lines 75-115); factory/data/secret-patterns.yaml (whole); factory/data/assignments.yaml (lines 255-395).
Searches (Grep, content or file mode): "journal" -i in factory (files_with_matches); "FACTORY_STORY|journal\.lock|record busy|ErrBusy|10 \* time|Second|retry the operation|no root:|factory is stopped in this project|reminders of unfinished|unfinished" in factory, non-test; "journal|ReadOnly|stop\.|Stopped|paths\." in factory/cmd/factory non-test; "journal\.(Start|GoOn|PathEnd|RemindDays|Requests|OpenTickets|Accounting|Ended|EndedWithFile|ResolveTicket|ValidRequest)|SessionTicket|sayReminder|RemindDays|GoOn\(" in factory/tools non-test; "goOn\(|startLocked\(|sayHeld|func modeWord|func openOthers|reminded" in factory/tools/free non-test; "part_ticket|part_remind|part_open_list|FreeLineRefile|FreeLineUntrusted|refile|journal" -i in factory/data and factory/tools/rows; "gitignore" -i in factory/tools/install and factory/tools/local; "mail|@" -i in factory/data and "(?i)pattern|rows|name" count in factory/data/secret-patterns.yaml (positive control) with "(?i)mail|@|\w+|email|address" (no match); "Stdin|bufio|ReadLine|Scanner" in factory/tools/journal (0) with positive control in factory/tools (5 files); "^func " in factory/tools/collect/collect.go; Glob factory/**/*.go.
Commands: none run. No program executed; the attached output was taken as given. journal.py was not run. No file was edited, so no verification run applies.

VERDICT ON THE PAGE (facts only): one sentence false as written (the path_end `ticket` field, true in content under key `story`); the other checked sentences are true, the three incomplete notes are listed above; the not-checkable list stands.

Not done: no live run of any journal command (no binary run, no test run); the host adapters were not read, so which hosts give a session id is not checked; the secret matching engine was not executed; the test files (journal_test.go, readonly_test.go, free/*_test.go) were not read; factory/tools/rows/assignments.go and factory/tools/free/onboard.go were read by grep only; dashboard reading of the journal was checked by a grep, not by a read of archive.go/capture.go bodies; the README and collect/dashboard pages linked from the page were checked only for file existence.

## factory/docs/knowledge.md (t-11709EIN)

DIGEST: factory/docs/knowledge.md against factory/ code and the attached program output (scratchpad arch-20261230/docs-reading/program-output.txt). Scout tier, no shell: no program was run; the attached output is the only run evidence. No files were edited, so no verification run applies. No journal accept or reject was run.

VERDICT (facts only): the page is accurate on nearly every checked claim. One sentence is false as written in one operating mode, one is true only at the shipped version, and two are loose. Everything else checked matches the code.

== 1. FALSE AS STATED ==

(a) Section "How knowledge reaches a request", paragraph 3, sentence: "A plan that names an unknown scope or row id is handed back once. If it comes back the same, an unknown row id is dropped, and an unknown scope stops the request."
- The first two clauses are true (factory/tools/free/run.go::gate, ::planLeft; unknown row id becomes knowledge_dropped).
- "stops the request" is true only in the comparison mode, and in night or an unnamed mode when no ceiling applies. In live mode, which is the default (factory/tools/free/mode.go::modeWord, default "live"), factory/tools/free/run.go::deadEnd writes a priced dead_end question to the person and the request waits.
- Carriers: factory/tools/free/run.go::deadEnd (mode == "comparison" || mode != "live" && reached == nil gives kind "stopped"; otherwise a question), factory/tools/free/run.go::planLeft (form problems go to deadEnd).

(b) Section "Onboarding", sub-part "A second time", sentence: "A project that has the mark is refused another onboarding, with words that begin `free: this project was onboarded (request <id>, onboarding version <v>)`."
- The refusal text is exact (factory/tools/free/onboard.go::reonboardRefusal).
- The unconditional "is refused" is true at the shipped onboarding version (factory/data/free-stages.yaml, row free_onboard, onboarding_version 1, so 1 <= 1 is refused). It is false once the program's onboarding version is above the marker request's version: reonboardRefusal then returns no error. The page's next sentence gives this condition, so this is a missing qualifier, not a contradiction.

== 2. TRUE BUT LOOSE (not counted as false) ==

(c) Section "The knowledge commands > factory knowledge set <key>" (the "Refused or replaced" paragraph): "`factory knowledge set <key>` never replaces such a row: it is refused, or it adds another row beside it."
- On the command line the answer is always refused. factory/cmd/factory/project.go::project runs knowledge with records=false, so s.Request is empty, and factory/tools/knowledge/knowledge.go::answerRule refuses in keyedRow.
- The "adds another row beside it" branch is not reached for the same key and scope. The disjunction is loose but not false.

(d) Section "How knowledge reaches a request", paragraph 2: "When the request finishes, the program saves the rows that rest on your answers in it".
- Rows that cite an answer of another request, in a file that is not the closing one, are dropped without a message. Carrier: factory/tools/free/save.go::owners (mine is 0 for another request's answer, so own = last, and the row is marked silent). The sentence does not say so.

(e) Section "The knowledge commands > set", the "A secret pattern that does not compile ... is accepted at the scope `project`" sentence: true for project. At another scope a valid pattern is refused with "a secret pattern masks only at scope project" (factory/tools/knowledge/knowledge.go::filed). The page states that refusal elsewhere (scope paragraph), so this is not a contradiction.

== 3. CHECKED TRUE (selected, with carriers) ==
- Usage line of the knowledge command: exact match with the attached output and factory/tools/knowledge/cli.go::Usage.
- Option tables (add: --text 2000 bytes, "-" from stdin, --scope default project, --supersedes; set: --value, --source, --scope): factory/tools/knowledge/cli.go::runAdd, ::runSet, factory/tools/knowledge/knowledge.go::valid, ::MaxText.
- Exit codes 2 for shape refusals and 1 for content refusals: factory/tools/local/refusal.go::Usage (exit 2), factory/cmd/factory/project.go::report (exit 1 otherwise).
- Refusal texts quoted (nothing to record, over 2000 bytes, a source is a place reached from the project root, a fact for this request only is not stored, no live entry ... to supersede, no live entry for, no live value in this scope, answer refusals, "is set only from the person's answer", "not a usable secret pattern", "secret detected: mask the value before recording it"): knowledge.go::valid, ::validateNew, ::SourceForm, ::canSupersede, ::staleTarget, ::personOnly; cli.go::parseArgs; factory/tools/local/store.go::Check.
- "kept at project: <scope> is not known" and "stored as entry KN-<n>": cli.go::tellPlace, ::runSet.
- Scope handling (request refused, unknown stand or area kept at project, secret pattern refused at non-project scope): knowledge.go::ScopeForm, ::filed, ::unknownScope.
- Four keys with special handling and their table rules (permits, Only, person source): factory/data/knowledge-keys.yaml, factory/tools/knowledge/keys.go::permits, ::keyRefusal, knowledge.go::stands, ::areas, ::StopLifted.
- list output, the "(their answer)" mark, the "(scope)" prefix and the "(not known yet)" prefix in the right order: knowledge.go::Context, ::wholeRows, ::rowText. "list --all" JSON: cli.go::listAll.
- Files and paths: knowledge.yaml under .light-factory (factory/tools/paths/paths.go::Marker; factory/tools/knowledge/knowledge.go::read); the event-position KN numbers with gaps (knowledge.go::add); 1 MiB read limit and write refusal (factory/tools/local/store.go::readLimited, knowledge.go::save); opened.jsonl under the work root (factory/tools/opened/opened.go::File).
- The ignore file written at a first install does not name knowledge.yaml: factory/tools/install/swap.go::createIgnore (its body names /factory/, /factory.*/, /install.json*, /request.md, /reply.md, /stopped.json*).
- Knowledge copy knowledge.md (project rows only) and the "project knowledge: unavailable" line: factory/tools/free/record.go::Open, factory/tools/free/brief.go::Unavailable, ::knowledge.
- Brief table (onboarding = every scope whole; planning = answer rows plus index; work/checking/final = plan's rows, named scopes, answer rows, final also index): factory/tools/free/brief.go::knowledge, factory/tools/knowledge/knowledge.go::Selected, ::handedTo, ::Index, ::Context.
- "knowledge handed: <n> of <m> rows" and its place in the status and end print: factory/tools/free/state.go::handed, ::view; factory/tools/free/next.go::knowledgeCounts.
- Saving at the end (not written when already live, the "knowledge not written" print, "kept from your answer <n> -- ...", "not saved (onboard)", "debt", "knowledge written"): factory/tools/free/save.go::saveOnboard, ::owners, ::factReason, ::writeFact; factory/tools/free/state.go::endNotes, ::writtenNotes.
- Onboarding flow: one step (free_plan is skipped on onboarding, factory/tools/free/run.go::stages); the "at most 10" cap and its refusal text (factory/data/free-stages.yaml questions_max 10; factory/tools/free/ask.go::questionCap); "asks once" refusal (ask.go::questionCap); permission ask counted as one (ask.go::numbersIn, ::onboardingAsked); "recorded; unattended" and refused permission in unattended modes (ask.go::ask, ::banPart; factory/tools/free/mode.go::modeWord for FACTORY_MODE values).
- Refusal to start an ordinary request until onboarded, and the "to know a project once" wording; no refusal when knowledge.yaml is unreadable: factory/tools/free/onboard.go::startRequest.
- The "done" end state is written after the savers whatever the debts: factory/tools/free/run.go::stages (appendRow kind "done").
- Emergency stop refuses the knowledge command (no whileStopped entry): factory/cmd/factory/main.go::commands, ::refusedByStop.
- Onboarding topics and checklist: factory/craft/onboarding.md (topic list is a summary of its twelve topics; not exhaustive, not false); onboarding text and access-by-name: factory/craft/onboarding.md, factory/data/assignments.yaml::part_onboard_request.
- Source forms (found: exists and not inside .light-factory; page: not opened; answer: needs a reply): knowledge.go::PlaceProblem, ::inRecords, ::SourceForm, ::answerCited.
- Links to ../README.md, free-request.md, craft-pages.md, safety.md, story.md, dashboard.md exist under factory/docs and factory/README.md.

== 4. NOT CHECKABLE OR NOT TRACED END TO END ==
- "the onboarding can finish and be marked without your answer" (FACTORY_MODE night or comparison): code path read, not executed.
- "the dashboard lists the open ones" (need rows): factory/tools/dashboard/blocks.go::needs call site seen by grep; the dashboard render was not read.
- "A request that ends with the plan's own answer prints no such line": code path read (no stage_start after the plan gate), not executed.
- "If onboard.json is still missing ... the request also ends as done": the done row is written in run.go::stages after saveOnce; the gate debt path was not run.
- The generated table between the generated marks (the knowledge-keys table): not read, per the non-goals.

== 5. COUNT ==
About 137 sentences and list items read (hand count, roughly +/- 5), covering every section: intro, what it is for, onboarding (all sub-parts), the commands (add, set, stale, list), how knowledge reaches a request, what you decide, the files it keeps, what it does not do.

== 6. TRAIL ==
Files read in full or by range: factory/docs/knowledge.md; <scratchpad>/arch-20261230/docs-reading/program-output.txt; factory/tools/knowledge/knowledge.go, cli.go, keys.go, patterns.go; factory/data/knowledge-keys.yaml; factory/tools/free/onboard.go, save.go, mode.go; factory/tools/free/state.go (470-730 range); factory/tools/free/brief.go (380-476); factory/tools/free/next.go (245-285); factory/tools/free/run.go (95-125, 545-690, 745-775); factory/tools/free/ask.go (160-390, 1010-1050); factory/tools/free/record.go (30-70); factory/cmd/factory/project.go; factory/cmd/factory/main.go; factory/tools/local/refusal.go; factory/tools/local/store.go (30-60, 452-490); factory/tools/install/swap.go (110-175); factory/tools/paths/paths.go (160-240); factory/craft/onboarding.md; factory/data/assignments.yaml (40-72, 170-182).
Searches (Grep, Glob): factory/**/*.go for the file list; "knowledge handed|knowledge not written|project knowledge: unavailable|not saved \(onboard\)|kept from your answer|this project was onboarded|FACTORY_MODE|secret detected|at most 10 questions|asks once, all its questions|opened\.jsonl|knowledge\.md"" over factory with glob !*_test.go; "knowledge\.(Selected|Index|Rows|Context|Needs|Ending|StopLifted|ScopeKnown|Holds|Texts)\(|Unavailable\(|knowledge\.md|..." over factory/tools/free; "unattended\(|questions_max|QuestionsMax|func banPart" over factory; "gitignore|knowledge\.yaml|opened|Marker\s*=|func Place|func Find|ErrReadLimit|..." over factory/tools; "\"allow\"|\"deny\"|func deadEnd|func banRow" over factory/tools/free; "handed\(|Rel\s*=|func place\(|\"done\"" over factory/tools/free; glob factory/docs/*.md.

Not done:
- No program was executed (scout tier, no shell); the attached output is the only run evidence and was used only for the usage lines and exit codes.
- The generated table and its marks were not read (non-goal).
- factory/tools/dashboard render, factory/tools/journal, factory/tools/stop internals, and factory/data/secret-patterns.yaml were not read.
- The gate rules (factory/data/gate-rules.yaml) and the full onboard.json gate path were not traced beyond the onboarding gate function.
- The brief text for the planner and the final role (factory/data/assignments.yaml part_knowledge, part_pointer, part_knowledge_none) was not read; only the Go code that chooses them.
- No edits were made, so no verification run was required.

## factory/docs/safety.md (t-11705EIN)

**Digest for t-11705EIN: `factory/docs/safety.md` checked sentence by sentence against `factory/` code, data and the attached output**

**Verdict:** the page is mostly accurate. I found four false statements, one of them a closed list that is not closed. Everything else I checked agrees with code, with minor notes below.

**False sentences**

1. Line 11 (What the program reads): "Besides the files handed to them, they read the factory's records, what git says has changed and the content of those changed files, the names of files below your project root when an agent asks for a permission to write, whether a place named as a source exists and, for the dashboard and the pack, the session files of your agent application."
   - Not a closed list. The program also reads:
     - the installed package's data tables: `factory/tools/secret_rows/secret_rows.go::readTable` (`data/secret-patterns.yaml`), `factory/tools/free/ask.go::banPart` (`rows.ReadAssignments(s.Package)`), `factory/tools/dashboard/numbers.go::Requests` (`freerows.FreeStagesIn(s.Package)`), and the host profiles read by `factory/tools/host_adapter/adapter.go::Session` (`active`);
     - the install receipt `.light-factory/install.json`: `factory/tools/install/state.go::receiptTree`, reached through `state.go::Approved` from `factory/cmd/factory/project.go::openStore`;
     - environment variables: `FACTORY_MODE` (`factory/tools/free/mode.go::modeWord`) and the session-id variable named by the host profile (`adapter.go::Session`).
   - The "session files for the dashboard and the pack" part is true: `factory/tools/collect/pack.go` calls `dashboard.Requests`, which calls `dashboard/capture.go`, which calls `host_adapter/transcript.go::ReadTranscript`.

2. Line 83: "A question a stage asks stays as given in the request's `questions/` folder and in the instruction files (briefs)."
   - Not true for the stop, list and changes questions. Each is written with redacted text: `factory/tools/free/stop.go::writeStop` (`r.s.RedactText(text)` before `writeQuestion`), `factory/tools/free/ask.go::openList` (`r.s.RedactText(text)`), and `factory/tools/free/changes.go` (the `keep`/`undo` question, `RedactText` before `writeQuestion`).
   - Only the plain `free ask` path stores as given: `factory/tools/free/ask.go::ask`, `questionFile`, `writeQuestion`, with no redaction.

3. Lines 111-116, the table headed "The files it keeps under `.light-factory/`": the four rows are correct, but the heading presents them as the complete set, and the set is incomplete. Also kept there:
   - `install.json` (`factory/tools/install/state.go::writeWitness`; `factory/docs/install.md` says the program writes it);
   - the package copy `.light-factory/factory/` and the staging folder `factory.incoming/` (`factory/tools/install/swap.go::lockedInstall`);
   - `requests/journal.jsonl` (`factory/tools/journal/journal.go::journalPath`);
   - `ceilings.jsonl` (`factory/tools/free/ceiling.go::ceilingsFile`);
   - the `free/<id>/` request folders, including `baseline.json` and `runs.jsonl` (`factory/tools/free/changes.go::takeBaseline`, `factory/tools/dashboard/testing.go::launches`);
   - the `collect/` and dashboard output folders.
   - Line 118 names the request folders, so only the table heading is at fault.

4. Note on line 76 (not counted as false): the quoted refusal `free: the request: secret detected: mask the value before recording it` is only a prefix. The code (`factory/tools/free/next.go::refuseSecret`) inserts "(first at line N)" before "; nothing was recorded." This is a truncation, not a falsehood.

**Checked and consistent (carrier in brackets)**

- Stop text, refused-command text, and the "no stop" / "not readable" / folder / cannot-remove lines match `factory/tools/stop/stop.go` constants.
- The stop does not read the package, receipt or knowledge: `stop.Run` calls only `paths.Find` and `local.Store.Create`.
- The stop flag is checked before every command, and only `version`, `install`, `stop`, `free status`, `journal tickets` and `record load` run while it stands (`factory/cmd/factory/main.go::refusedByStop`; `free/readonly.go::ReadOnly`; `journal/commands.go::ReadOnly`; `record_cli.go::recordReadOnly`). `knowledge`, `dashboard`, `collect`, `host_adapter` and `free next` have no `whileStopped`, so they are refused. Usage errors print before the stop check (`main.go::run`).
- Wrong `stop` arguments exit 2 (`factory/tools/local/refusal.go::Usage`; `local/options.go::Options`); outside a project `paths.Find` gives the `no root: walked ...` text (`factory/tools/paths/paths.go::Find`).
- `factory install` prints the stop line and leaves `stopped.json` alone (`factory/tools/install/swap.go`; `main.go::installPackage`).
- The `.gitignore` text, and that it is written only at a first install inside a git repository (`install/swap.go::ignoreFile`, `hasGit`, `createIgnore`).
- Secret patterns: `factory/data/secret-patterns.yaml` path_glob rows are dropped (`secret_rows.go::compileRow`). Built-in extra rules in `secret_rows.go::extensions` cover private keys, assignments, URL passwords (not spared for references), AWS name and value, and bearer and other header lines. Percent and backslash decoding (`decode.go`); base64 is not decoded.
- Refusal and masking cases: `local/store.go::Check` (`secret detected: ...`); `free/next.go::readReply` and `free/free.go::readRequestFile` refuse before anything is written; `collect/collect.go::words` and `finding` mask mail addresses and print the removal line; `knowledge/patterns.go::JoinSecretPatterns` refuses broken project patterns.
- Own patterns: `knowledge/knowledge.go::patternRefusal` and `answerCited`; `answerRule` blocks changing an answer-sourced row from the command line.
- Broken `knowledge.yaml`: `cmd/factory/project.go::prepare` warns and continues, and `free status` still runs. Moving it aside removes the onboarding mark (`knowledge.go::Onboarded`), so `free/free.go` and `onboard.go::startRequest` refuse the next ordinary request.
- Permission to write: `free/ask.go::banPart` (`--ban write`, `--glob`); options `allow`/`deny` (`ask.go::banOptions`); last row decides (`opened/opened.go::Allowed`, `Standing`). "Default mode" is `live` (`free/mode.go`, `ask.go::unattended`).
- Changed files: `factory/tools/changes/changes.go` uses `git diff` against HEAD and `ls-files -o --exclude-standard`, hashes file content, and never reads ignored or out-of-repo files. Keep/undo question in `free/changes.go`; without git it says "nothing could be checked (no baseline, no git)".
- No hook: `host_adapter/adapter.go` register prints command text and writes nothing.
- `.light-factory/factory/bin/` path (`factory/docs/install.md`, `START.md`): the executable is `bin/<os>-<arch>/factory`; `main.go::packageRoot` resolves the package root correctly.
- Attached output: the usage lines, the `no root: walked ...` line and the exit codes match the code.

**Not checkable from code (listed apart; none called true or false)**

- Line 22 and line 48: "stop it in your harness" and "stop it in the application that runs it" describe the host application.
- Line 125: "installs no hook in your agent application" is consistent with the code, but the agent application's own settings cannot be read from code.
- Line 83: "Replies recorded by an earlier version of the program stay as they were given" needs an older project's `.light-factory` files.
- Line 83: "Files that agents write are not cleaned either" is a negative claim; I saw no cleanup code, but did not search exhaustively.
- Line 94: "The program cannot see who wrote the reply" is consistent with `knowledge.go::answerCited`, which checks only that the question has a reply.
- Line 105: "The text tells the agent to ask before it changes test files" is consistent with `factory/data/assignments.yaml` (grep only), not read in full.
- Line 124: "Anyone who can run the command or delete the flag file can lift the stop" is consistent with `stop.go::lift` (no identity check); it depends on OS permissions.

**Count of sentences read:** about 100 units. I counted sentences, bullets, table rows and quoted blocks, each once. The count may be off by a few.

**Trail**

- Searches: Glob `factory/**/*.go`, `factory/data/**/*`; Grep for `stop.Standing`, `ReadOnly`, `StopLifted`, `gitignore|stopped|receipt`, `Options|Create|ReadBounded|Approved`, `secret detected|mask the value|mail address|removed`, `path_glob|hooks?|Session\(`, `\.Check\(|RedactText\(|Plain\(` (non-test), `refuseSecret|readReply|readGivenFile`, `writeQuestion|func ask`, `unattended|"allow"|"deny"`, `answerCited|patternRefusal|Onboarded|secretrows.Pattern`, `Requests|Transcripts|ReadTranscript`, `\.claude|projects|UserHomeDir`, `bin/|packageRoot`, `not checked|without git|hasGit`.
- Files read in full: `factory/docs/safety.md`; the attached `program-output.txt`; `factory/tools/stop/stop.go`; `factory/tools/free/stop.go`; `factory/tools/free/readonly.go`; `factory/cmd/factory/main.go`; `factory/cmd/factory/project.go`; `factory/tools/paths/paths.go`; `factory/tools/local/refusal.go`; `factory/tools/local/options.go`; `factory/tools/local/store.go` (1-170, 440-520); `factory/tools/opened/opened.go`; `factory/data/secret-patterns.yaml`; `factory/tools/knowledge/patterns.go`; `factory/tools/secret_rows/secret_rows.go`; `factory/tools/secret_rows/decode.go`; `factory/tools/free/mode.go`; `factory/tools/free/free.go` (60-105, 225-250).
- Files read in part: `factory/tools/install/swap.go` (1-180); `factory/tools/free/next.go` (385-420); `factory/tools/free/ask.go` (177-190, 286-325, 398-435, 474-493, 1014-1053); `factory/tools/collect/collect.go` (150-260); `factory/tools/knowledge/knowledge.go` (400-420, 470-530, 808-820); `factory/tools/free/onboard.go` (109-120, 150-180); `factory/tools/host_adapter/adapter.go` (225-265); `factory/tools/dashboard/numbers.go` (15-50).
- Grep only, not read: `factory/tools/install/state.go`, `factory/tools/changes/changes.go`, `factory/tools/free/changes.go`, `factory/tools/journal/commands.go`, `factory/data/assignments.yaml`, `factory/docs/install.md`, `factory/START.md`.

**Not done**

- I did not run the program; the only program evidence is the attached output, whose header says it was built from commit e465e9067. This role has no git access, so I could not check whether that commit matches the working tree I read.
- Not read in full: `knowledge add`/`set` paths (`knowledge.go` around 349 and 648), `free/changes.go`, `changes/changes.go`, `free/feed.go`, the masking in `view()` for `free status`, and `collect/pack.go` line by line.
- Only the secret-pattern rows and their code were checked against each other, not the full table-driven behaviour.
- No verification run: I made no edits, so the one-run duty does not apply. I did not run `journal.py` with accept or reject; this verdict is the handoff.

## factory/docs/story.md (t-11706EIN)

**Digest for t-11706EIN: `factory/docs/story.md`**

**Verdict:** The page is largely accurate against the code. Two statements are false (F1 and F2), and one sentence is false as a universal (F3). Nothing was edited, so no verification run was needed. No journal accept or reject was run.

**False sentences**

**F1. The results table (section "The six results"), its header and all six rows.** Verbatim header: "Default place, when you and the project name none". Verbatim rows: `results/requirements.md` in the request's folder; `results/cases.md`, cases with steps; "none: the project's own tests, else a reason why there are none"; `results/bugs/`; `results/questions.md`; `results/report.md`.
- What is true instead: the program has no default place for any of the six results. `factory/tools/free/story_gate.go::askDelivery` refuses a step that gives no place: "delivery names no place for …: add doc with path, or with why there is none". The only default is in the planner's brief, `factory/data/assignments.yaml` (performer `story_plan`, step 6): "the place the request or the person gives, else the project's own practice, else `%(task)s/results/`". That is one folder for all six, not per-file names. The `results/bugs/` path appears only in the `first_bug` moment as the copy location when the bug place is outside the project.
- The per-file names `results/requirements.md`, `results/cases.md`, `results/questions.md` and `results/report.md` occur nowhere under `factory/` except this page. A grep for `results/` with `-o` found only the planner's and bug brief's text and this page.
- For autotests, the planner's fallback is `results/`, which conflicts with the page's "none".

**F2. "What the reader changed is kept in the record and not shown; a doubt about something you agreed to comes to you as a question."** (section "The two stops", the last sentence of that paragraph.)
- What is true instead: the second stop shows the reader's changed rows. `factory/tools/free/stop.go::stopShown` prints every live row of the stop's sections that the first stop did not show, with "in place of" lines. For `story_plan_check` those sections are `requirements`, `checks`, `assumptions`, `added_pages` and `delivery`, per `factory/data/free-stages.yaml` (row `story_plan_check`, key `stop`). The reader may split or add requirements, revise checks and add rows (`factory/data/assignments.yaml`, performer `story_plan_check`, step 3). Those rows are new to the stop and are printed. `factory/tools/record/story.go::Seen` and `reads` decide what counts as unseen.
- Only the `findings` rows that begin `Plan changed:` stay unshown. The critic's brief says so ("were shown to nobody"). The page does not limit the sentence to those rows.

**F3. "Each expected result names the requirements it proves, and `load --chain` …"** (section "The record and its links").
- What is true instead: an expected result names what it proves only when its check has two or more requirements. `factory/data/record-schema.yaml` (section `checks`, field `proves`) says "leave it out when the check has one requirement". `factory/tools/record/fields.go::tied` accepts a missing `proves` for a single-requirement check. `factory/tools/record/trace.go::proven` then takes all the check's requirements.

**Sentences checked and found consistent with code** (grouped by section; carrier in brackets)
- Starting: the `--flow story [--ticket] [--new]` form, `qa-story` as the only starter, `qa-story:` prefix fallback, the refusals for an unknown word, `--flow` with `--onboard`, and the unknown project [`factory/tools/free/free.go::knownFlow`, `start`; `factory/tools/free/onboard.go::startRequest` (refusal text names `--onboard --request-file` and "the same flags"); `factory/docs/install.md`; `factory/data/craft-pages.yaml` (qa-story entry)].
- The flow start row, the `record.yaml` creation, and the stored `flow` word [`factory/tools/free/run.go::openRecord`; `factory/tools/record/storage.go::file`].
- A request for a flow the package lacks is refused by `next` with the `resume --choice stop` hint [`factory/tools/free/run.go::newRunner`].
- The six steps, their labels and their order [`factory/data/free-stages.yaml`, `story_*` rows]. The checkers are the second tester, then the critic [same file, `story_check`].
- The two stops, after `story_sources` and `story_plan_check` [`free-stages.yaml`, `stop` keys]. Stop contents: "autotests proposed" count, "nothing recorded", "it names what the gate still found missing" [`stop.go::stopShown`, `story_gate.go::openAt`; `assignments.yaml`, `part_stop` texts].
- The answer forms `--option go_on`, `--file`, and the repeat refusal naming the new question number [`stop.go::askedAgain`, `passed`].
- Modes `live`, `comparison`, `night`; nobody is asked outside `live` [`factory/tools/free/mode.go::modeWords`; `ask.go::unattended`].
- Lifting a stop by knowledge row `stops.<step>` with value `lifted`, from a person's answer only [`factory/tools/knowledge/knowledge.go::StopLifted`; `factory/data/knowledge-keys.yaml`; `factory/docs/knowledge.md`].
- Parts and replies: `next` waits for the reply before the next part; no reply for the last part; `free said --checker <n> --page <p>`; `status` shows "(part n of m)" [`factory/tools/free/next.go::gateHanded`, `replyDue` in `flow.go`; `state.go`].
- Returns: `returns: 2` on `story_check`; one send-back at the gate; the critic reads the first mend and nobody reads the second; the older-version rule via the absent `rows` key [`factory/tools/free/back.go::checkReturn`, `returnLeft`, `mended`, `returnSlots`; `free-stages.yaml`].
- Record commands and flags, and `load --trace`, `--chain`, `--open` [`factory/cmd/factory/record_cli.go`; `factory/tools/record/trace.go::ByHand`, `Chain`; `factory/tools/free/story_gate.go::StoryOpen`].
- Gate asks per step (filled sections, closed readings, links unless by hand, cases, reds, the verdict and six-results checks, blocked results) [`story_gate.go::storyAskOf`, `askLinks`, `askCases`, `askResults`, `askSixResults`, `askVerdict`; `free-stages.yaml`].
- Record write rights: a later step only adds to add-only sections [`factory/tools/record/edit.go::own`; `record-schema.yaml`].
- Where results go: delivery places, evidence files and run outputs are not asked about, while a deletion is still asked about [`factory/tools/free/flow.go::storyPlan`; `changes.go::madeHere`].
- Unread record refuses before anything is written [`factory/tools/free/next.go::next` (newRunner before the writes); `flow.go::storyPlan` message].
- The report's requirement count and the "words not read by the program" claim [`back.go::countSlots`, `addedLine`; `story_gate.go::askVerdict` reads only `save.json`].
- Command and file paths named on the page all exist: `install.md`, `knowledge.md`, `free-request.md`, `../README.md`, `record-schema.yaml`, `free-stages.yaml`.

**Sentences not checkable from code** (listed apart, neither true nor false)
- "Expect it to take longer and cost more than a free request; how much has not been measured." Cost and time are not measured in code.
- "Its cost and duration have not been measured." Same.
- "The verdict speaks for the testing alone: whether to deliver is your decision." Report wording is not read by the program.
- "If the step also asked you a question and you have not answered it yet, you get both in one message." Not traced in `ask.go`.
- "An answer given before the stop goes to the step first; while another question of the step is still open, it may reach the step only after the stop." Not traced.
- "what you say while a step works is passed to it at once where your harness allows, and otherwise before that step is closed." Depends on the host harness.
- "Words said after it has gone past open no stop again: the step at work takes them in, and every later brief carries them." Partly seen in `stop.go`; the carry path into later briefs was not traced.
- "A later step can still change such a row … and that opens no stop." Not traced.
- "After the last checker's gate … in a fresh subagent" and "both by fresh subagents." `next.go` comments say so, but the freshness is the host's subagent behaviour, not code.
- "Before the return you are asked, in one message, the questions left open so far …". The ask is in the critic's brief (`assignments.yaml`, critic step 5). `back.go::checkReturn` asks nothing itself.
- "Writing into your repository still needs your permission, as in a free request." This is an agent-level permission, not a gate.
- "It sends nothing out on its own: no ticket, comment or merge request is posted." A grep over `factory/tools` for `gh`, `git push`, `http.Post` and similar found no match, but no positive control was run on that pattern, so this is unverified.
- "where your agent's program has no commands, begin your message with `qa-story:`." Matches `install.md`; host adapter output was not run.

**Near miss (true as written, narrow)**
- "a part with nothing in it says so" (section "The two stops"): on a repeat stop, a part whose rows were all shown earlier is printed nothing (`stop.go::stopShown`, default branch). A part with no rows at all says "nothing recorded".

**Sentence count:** about 117 sentences and table cells, counted by hand (±5).

**Trail**
- Files read: `C:/QAFactory/forge2-repo/factory/docs/story.md`; the attached `<scratchpad>/arch-20261230/docs-reading/program-output.txt`; `factory/data/free-stages.yaml`; `factory/data/record-schema.yaml`; `factory/data/assignments.yaml` (lines 375–515); `factory/tools/free/flow.go`; `factory/tools/free/free.go` (lines 80–230); `factory/tools/free/run.go` (lines 40–160); `factory/tools/free/story_gate.go`; `factory/tools/free/back.go`; `factory/tools/free/stop.go`; `factory/tools/free/next.go` (lines 20–140 and 270–340); `factory/tools/free/changes.go` (lines 60–120); `factory/tools/rows/free_stages.go`; `factory/tools/record/edit.go` (lines 20–190); `factory/tools/record/trace.go` (lines 60–105); `factory/tools/record/fields.go` (lines 110–150); `factory/tools/record/story.go` (via grep with 22 lines of context).
- Searches (ripgrep, case-insensitive where noted): `flow` under `factory/` and `factory/tools/free` (non-test); `qa-story|qa-factory` under `factory/` (case-insensitive); `record\.yaml|func Init` under `factory/tools`; `onboard` under `factory/tools/free`; `by hand|ByHand|\bwhy\b|refus` under `factory/tools/record`; `mode|trace|chain|open` in `record_cli.go`; `results/[A-Za-z_.%()/]*` with `-o` under `factory/`; `stops\.|lift` under `factory/`; `add_only|AddOnly` under `factory/tools/record`; `check_return|checkReturn|Open question` under `factory/tools/free`; `Outputs|outputs` under `factory/tools`; `"of"|"moment"|part %d` under `factory/tools/free`; `gh (pr|issue|api)|git push|…` under `factory/tools`; `fresh` under `factory/tools/free`; `func unattended|modeWords|"comparison"|"night"` under `factory/tools/free`; `returns|debt` under `factory/tools/free`; plus `Glob factory/**/*`.
- Attached output: the usage strings of `factory free start`, `free resume`, `free said`, `record` and `stop` match the code's usage strings (`record_cli.go::recordUsage`, `free.go` command table). The output is labelled as built at e465e9067; the code read is the working tree at HEAD 6053c0ff5. Only the usage strings were compared across the two.

**Not done**
- The `ask.go` paths for answer-before-stop ordering, the "both in one message" behaviour, and the carry path for later briefs were not traced, so they sit in the not-checkable list.
- No binary was run and no test was run. Nothing was edited.
- Cost and duration are not checkable from code.
- Host-side subagent freshness and harness-side delivery of replies were not checkable from code.
- The negative claim "sends nothing out" has no positive control, so it is unverified.
