Scout digest, task t-10951IMT. Question: where do the texts that a tester agent or the chat agent reads offer known cases (a fork, a closed word list, a state of stand/tool/person's answer) and say nothing of other cases, or tell the agent to stop, refuse or leave out?

Base for short names: C:/QAFactory/forge2-wt/open-lists/factory/ (RULES.md and START.md at its root; data/ and craft/ below it). Rows are ordered so that the unforeseen-case-lost, refused or stopped rows come first. "Nothing" = the text gives no word for the other case. Quotes are verbatim, at most 25 words. Examples sections and "Where bugs hide" lists are not rows (dispatch: a list given as examples is not a row).

## Table

| No | file, section or row | choice and known cases | other case | quote |
|---|---|---|---|---|
| 1 | data/assignments.yaml, free_final, path[].gap | none, no_page, partial, not_found, file_missing, fact_missing, permission_missing, tool | nothing; RULES.md line 82 names this same loss ("a path step's unfamiliar `gap` word was dropped") | `"gap": "none|no_page|partial|not_found|file_missing|fact_missing|permission_missing|tool"` |
| 2 | data/assignments.yaml, free_final, defects[].scale and tests[].scale/level | scale: critical, major, medium, low; tests scale: unit, component, api, integration, e2e | nothing; levels.md rungs (unit, api, integration, e2e_ui, manual, exploratory) and bug.md default severities (blocker, critical, major, minor) sit outside these | `"scale": "critical \| major \| medium \| low"`; `"scale": "unit \| component \| api \| integration \| e2e"` |
| 3 | data/craft-pages.yaml, part_dead_end | dead_end door: retry or stop | nothing in the question; RULES.md line 17 names a third door, `go_on_without` where the debt rule allows; the template omits it | "Answer with one word: retry or stop." |
| 4 | START.md, Recover the assignment | executable refused (ask once), person picks the second, nobody answers, refused again, bin/ has no executable | nothing for other tool states (crash, wrong build) | "or when `bin/` holds no executable for this system, call no `factory` command" |
| 5 | craft/questions-to-person.md, Questions about requirements | two or more readings | leave out as a reading: the person's own wording is not recorded as a reading | "Their own wording stays open to them and is never written down as a third reading." |
| 6 | data/craft-pages.yaml, part_ask_list | four answer forms: all or some now; some now, rest later; later for all; close | nothing in the block; the reply words go to the questions-to-person table (row 28); part_answer_words asks once more | "they may close it without answers." |
| 7 | craft/report.md, Left with you | four kinds: check not executable here; worded deferral; unconfirmed expectation; stricter expected value | nothing; "one item per left entry" | "Four kinds are each listed:" |
| 8 | craft/manual-pass.md, Craft, evidence by kind | UI/visual; API/command line; absence of record; static state | nothing for other kinds (email, file, printed page), though line 22 names email and document as product outputs; the next line makes a missing capability an environment gap | "A missing capability is an environment gap unless another allowed form is enough" |
| 9 | craft/exploration.md, Craft, a place | seen fine; asked; not done; handed to analyst | nothing | "A place you cannot settle now stays open and is answered before you return: seen fine" |
| 10 | craft/automate.md, What to automate, bullet 2 | five dispositions: automated; walked by agent; handed to person; not tested on purpose; unverifiable | nothing | "Give every check one disposition with a reason, never without one" |
| 11 | craft/regression.md, Find the places at risk, bullet 2 | disabled, skipped, unstable (flaky) = not coverage | nothing; a known-fault-marked test is not named (report.md counts a known fault that ran as failed) | "A found test that is disabled, skipped or unstable (flaky) is not coverage" |
| 12 | craft/stand.md, Craft, bullet 2 | owner: the factory (data, services, test config) or the person (beyond rights or access) | nothing for an owner outside these two | "An environment problem is a blocker, not a debt line, and has one owner." |
| 13 | data/secret-patterns.yaml (rows); data/knowledge-keys.yaml, secret_patterns | 15 shipped pattern rows | nothing for other secret shapes; absent_means "shipped patterns only"; a person's answer may add | `"absent_means":"shipped patterns only"` |
| 14 | craft/stand.md, Craft, another stand | equal stand (allowed, probed, compared) or not | stop for that check: "unknown or different" is not equal; the check needing the meant stand stays open | "a condition unknown or different means not equal" |
| 15 | craft/test-code.md, Craft, smoke-only forms | element visible; page title; URL after navigation; first available record | stop: never automated (a smoke observation at most); other "only" forms not named | "Never automate a check that only shows an element is visible, only the page title, only the URL after navigation" |
| 16 | craft/test-data.md, Real, masked and generated data | copy of production data: only by the project's word | stop (refused); "Prefer generated data" is the default | "A copy of production data reaches a test stand only by the project's word." |
| 17 | craft/test-case.md, Supplied cases and returns | defective part: start, precondition, data, step, expected, requirement; revise or "case kept" | nothing for title, level or mode | "A return names the defective part (start, precondition, data, step, expected, requirement)" |
| 18 | craft/requirements.md, Words that switch a rule on and off | only, unless, except, at least, by default, also | nothing for other switching words | "only", "unless", "except", "at least", "by default" and "also" each hide a second branch |
| 19 | craft/test-doubles.md, Choose: the real side first | order: real dependency, fresh real thing, fake, stub, mock or spy | nothing for other kinds (a recording proxy is named only as a source) | "Use, in this order, the first that serves the check" |
| 20 | craft/test-design.md, Flags, settings | production's state now; planned release; fallback default; any state broken before | nothing for other states (e.g. a tenant setting) | "the one production has now, the one planned for the release, the default the product falls back to" |
| 21 | RULES.md, Text shown to a person (line 12) | reasons phrased as decisions: product, person, environment | leave out: factory-owned reasons go to factory_findings; line 42: an unrecognised reason is a defect of the classifier | "only `product`, `person` and `environment` reasons are phrased as decisions" |
| 22 | data/craft-pages.yaml, ban_question | allow / deny | ask again ("show them the offered words once more and wait"); RULES line 15: free words never pass a ban | "Answer with one word: allow or deny." |
| 23 | data/craft-pages.yaml, part_open_request lines | nine state lines (handed out, waits, answers in, dead end, version 1.0.0, between two steps, unreadable record, more older, none) | nothing for other request states | "it stands between two steps" |
| 24 | data/craft-pages.yaml, command_text, end of request | six kinds of kept-line: not saved, knowledge not written, no longer kept, kept from your answer, debt | nothing for other line kinds | "each `not saved`, `knowledge not written`, `no longer kept`, `kept from your answer` and `debt` line" |
| 25 | data/craft-pages.yaml, part_remind_waiting | now / later / close | nothing for other answers | "Later: do nothing." |
| 26 | craft/requirements.md, A skip is never your own call | two legitimate shapes: documented deferral; environment blocker raised as stop | a word of its own: reported as "did not run, and why" | "Anything else that did not run is reported as exactly that: did not run, and why." |
| 27 | craft/questions-to-person.md, Whether to ask, bullet 1 | seven ask-owners (access, meaning, money, risk, leaving the project, team convention, judgment, gate word) | go on by judgment, stated | "Anything else: decide, write your reasoning where they will see it at the next stop, and go on." |
| 28 | craft/questions-to-person.md, Their words after a question | five classes: OPTION, FIXES, REOPEN, STOP, REMARK | a word of its own: REMARK is the catch-all; a doubt between two classes gets one follow-up | "REMARK, a note that changes no work and reaches its executor verbatim." |
| 29 | data/craft-pages.yaml, command_text bullet 4; part_answer_words | a print's offered words | none or two words: show the words again and wait ("never choose for them"); other reply: "Otherwise write their reply word for word" | "Otherwise write their reply word for word to `<reply file>`" |
| 30 | data/craft-pages.yaml, command_text bullet 6 | ask where things stand; ask to stop; "may not mean stop"; reminders | a word of its own: "otherwise tell them in one line that the running stages take their words" | "otherwise tell them in one line that the running stages take their words at the stages' next question or at the end" |
| 31 | data/craft-pages.yaml, command_text bullet 2 | open requests: one fits, two fit, none fits | ask (two fit: one line; none fits: ask whether to start new); ended request: stop | "a request that has ended is not gone on with." |
| 32 | START.md, Work on one request | unfinished requests listed: go on with the one meant, or --new; not yet got to know: --onboard | ask the person when not sure (part_open_list); "Never start a request on your own." | "when it lists unfinished requests, no request was started: go on with the one the person means, or run it again with `--new`" |
| 33 | START.md, Install from a trusted copy, steps 1 and 3 | digest given by the person; interruption: confirm no installer, then --after-cut | ask for the digest; nothing for another interruption kind | "an agent never takes it from the package or the project." |
| 34 | START.md, Check local setup; FACTORY_STORY | harness named or not; another harness's shell: unset its variable first | nothing for other harness states; stop: an empty FACTORY_STORY is refused | "an empty one is refused." |
| 35 | craft/api-and-contract.md, A change others consume | breaking list ("unless the project's policy says otherwise"); usually-compatible list | nothing for a change in neither list (e.g. response order); a change of meaning is named from code | "Breaking, unless the project's policy says otherwise" |
| 36 | craft/bug.md, Verify a filed bug's fix | four words: confirmed, same bug, another defect, not yet possible | a word of its own: green on an unidentifiable build is "not yet possible"; a partial fix is not named | "the outcome is one of four words" |
| 37 | craft/bug.md, Origin | introduced by this change; was there before; already registered; cannot be established | a word of its own: "cannot be established" | "State where the bug came from, in one of four ways" |
| 38 | craft/bug.md, Severity | project scale when kept; else default words blocker, critical, major, minor | a word of its own: outside words kept as written; conflicts with row 2 (save.json scale) | "A word outside them is kept as the project wrote it." |
| 39 | craft/report.md, Outcome and What counts as proven | three outcomes (clean, found something, could not check); proven / reviewed only / not proven | nothing for other states; an unverified green is not proven | "A green test the critic could not verify is left with the person, never counted as proven." |
| 40 | craft/report.md, delivery word; data/assignments.yaml, free_final verdict | four words: not ready / not decided / ready after your checks / ready | a word of its own: "ready from the testing side": none of these; "the first line that fits the record" | `"ready from the testing side": none of these.` |
| 41 | craft/questions-to-person.md, Access a person could give | not needed; here is how to get it; here it is as text | nothing for other access answers | "Access a person could give is a question with three answers" |
| 42 | craft/questions-to-person.md, How to ask, price lines | closed price words (factory, you, story lines) | a word of its own: "A cost nobody measured is one of these words" (the story's "not known") | "A cost nobody measured is one of these words, never a number" |
| 43 | craft/questions-to-person.md, Assume or ask | common logic (may be assumed) vs business decision (always asked) | ask: "Not sure it is common logic: ask." | "Not sure it is common logic: ask." |
| 44 | craft/questions-to-person.md, Whether to ask, bullet 2 | question where no option changes anything | leave out: it becomes a line in the report | "A question where no option changes anything is not asked: it is a line in the report." |
| 45 | craft/questions-to-person.md, Try the factory's own ways first | pass or stop (factory-owned problem) | stop: unattended run offers only stop | `In an unattended run only "stop" is offered.` |
| 46 | craft/requirements.md, Expected value source | requirement, spec, precedent, person, unknown (code is not a word) | ask: unknown is asked | "An unknown is asked, never guessed, never asserted as an expected value" |
| 47 | craft/requirements.md, Where the sources are, bullet 4 | "missing or no access" answer (a 404) | ask, with the response shown | "is asked with the response shown, in the one stop" |
| 48 | craft/requirements.md, Outcome: source outcomes | used; not relevant (why); read in part; unclear (why); left out by person; unavailable | nothing beyond the six words; doubt stays "unclear" | `Doubt stays "unclear" with why, never "excluded".` |
| 49 | craft/test-design.md, Time and the clock | whose time zone: person's, server's, place's | ask: silence is a question | "comes from the requirements; silence is a question" |
| 50 | craft/test-design.md, Permission matrix | cells the matrix names | ask; meanwhile a granted access is a risk, never a pass | "an action the matrix lacks is a question, its expected result open until answered" |
| 51 | craft/test-design.md, Calculations and money | rounding rule given in the text | ask | "A rule the text does not give is a question." |
| 52 | craft/deep-look.md, Craft, oracle breach | a bug where the stage writes bugs | ask (otherwise) | "a bug where your stage writes bugs, otherwise asked" |
| 53 | craft/red-analysis.md, Name the class of a red's cause | product bug, test mistake, wrong case, stricter expectation, stale mock, environment, wrong version, flaky, no defect | a word of its own: state the cause in your own words | "When none fits, say the cause in your own words." |
| 54 | craft/red-analysis.md, The control experiment | effect without change, requirement asks or not; no effect | a word of its own: control the stand cannot run is "control not run" | "A control the stand cannot run is said so, with why" |
| 55 | craft/red-analysis.md, When the budget runs out | unfinished analysis | leave out, listed by name with why | "listed by name with why" |
| 56 | craft/check-selection.md, Impact words and depth | low, moderate, severe, unknown; critical, normal, low depth | a word of its own: unknown or disputed sources never go to low; "The rest is normal depth." | "Unknown impact or oracle, or sources that disagree, never go to low" |
| 57 | craft/manual-pass.md, Craft, deviation | a step cannot run; unexpected error; read otherwise | stop: a second stop on that step is a result | "a second stop on that step is a result (fail or inconclusive), not a reason to retry." |
| 58 | craft/manual-pass.md, Craft, impossible step | step impossible in the product | stop and ask; no workaround | "report the step and why it cannot be done, as a question, and leave the check unfinished" |
| 59 | craft/exploration.md, Craft, core path | product will not start; core path gone | stop: say at once | "say at once that this blocks further testing" |
| 60 | craft/exploration.md, Craft, stand | no stand | a word of its own: a "stand unavailable" not-done row | "A look that needs the stand is a not-done row" |
| 61 | craft/impact-analysis.md, Read the change as behaviour | ticket or plan, no code yet | a word of its own: estimate, redone later | "call it an estimate, and redo it when the code exists" |
| 62 | craft/impact-analysis.md, Trace outward | file beyond the ticket's subject | ask | "name it with the requirement or place it touches, or ask" |
| 63 | craft/test-doubles.md, Keeping a double; Substitution | request the double does not know | stop by design: fails at once | "A request the double does not know never gets success: it fails at once" |
| 64 | craft/test-data.md, Each check owns its data | project stand key; seeding practice; neither | a word of its own: generated account name; stop on a global admin | "never a global admin" |
| 65 | craft/test-data.md, Project's data policy | may checks create or delete on a shared stand | ask, and go on with own data meanwhile | "meanwhile go on with the data you may make and remove" |
| 66 | craft/test-code.md, Craft, credentials | variable present or missing | stop: fails at setup naming the variable | "never a skip and never a pass" |
| 67 | craft/test-code.md, Judge existing tests (ladder) | reuse; extend; new | a word of its own: the last rung is new | "nothing sufficient to reuse or extend -> a new test" |
| 68 | craft/stand.md, Craft, inconclusive | obstacle the screen shows (clear, re-run); product red | a word of its own: "inconclusive" | "A step that fails twice with nothing in its way is inconclusive" |
| 69 | craft/regression.md, Run on request, scope | change named / none named | a word of its own: key flows and highest-risk places | "with no change named, as before a release, the key flows and the places of highest risk" |
| 70 | craft/regression.md, Run on request, key flow | key flow red | stop: a block of build or stand, not a list of reds | "a red there stops the run and is reported as a block of the build or the stand" |
| 71 | craft/regression.md, Sort every red | baseline run exists / none | a word of its own: count every red as new | "With no baseline run, say so and count every red as new." |
| 72 | craft/onboarding.md, Topics and Outcome | twelve topics | a word of its own: not_applicable with why | "a topic that does not exist in this project says so with why" |
| 73 | craft/onboarding.md, Recording | commands keys build, run, test, screenshot | a word of its own: any other command is a fact row | "anything else, a permission included, is a fact row" |
| 74 | craft/onboarding.md, Ask only what any task needs | what some tasks need | leave out: left to first need | "What only some tasks need is left to first need, in that task." |
| 75 | craft/levels.md, Craft, level words | default rungs unit, api, integration, e2e_ui, manual, exploratory | a word of its own: "other" with words | "a boundary no default rung fits is written as other with words" |
| 76 | craft/levels.md, Craft, project lacks a level | no end-to-end level, say | ask once, with the reason | "ask once, with the reason you ask" |
| 77 | craft/automate.md, No working test base | no working base; tests root already granted | ask (one question); granted root asks nothing | "The approval of the test plan is the one ask and writes the root." |
| 78 | data/assignments.yaml, free_plan, route | answer; work; work_checked | a word of its own: heavier route | "In doubt between two routes take the heavier" |
| 79 | data/assignments.yaml, free_plan actions[].id; free_execute done[].action | action id from the index | a word of its own: "or other" | `"id": "<action id from the index, or other>"` |
| 80 | data/assignments.yaml, free_check, checks/<n>.md | defect; question for the person; clean | nothing beyond the three (a look that found nothing names what was tried) | "a question for the person, or clean" |
| 81 | data/assignments.yaml, free_execute, learned source | found:<file>; answer:<task>/<n> | nothing for other sources | "found:<the file where it shows> or answer:<task>/<n>" |
| 82 | data/craft-pages.yaml, part_checkers | request whose result is requirements | nothing for other results in this line | "never none, never two" |
| 83 | data/craft-pages.yaml, part_ask | changes allowed; not allowed | a word of its own: keep the patch under the work folder | "otherwise keep the patch under the work folder" |
| 84 | data/dashboard.yaml, scales and labels | severity (4 words); level (e2e, integration, api, component, unit); request states (6); problem kinds (5) | nothing for other values; read by code, not by an agent | `"state_resumed": "open"` |
| 85 | data/rates.yaml; dashboard.yaml labels | model rows, basis list_price, prompt tiers | a word of its own: missing model shown as "rates not loaded" | "rates not loaded: %s" |
| 86 | data/hosts/claude-code.yaml | skip_models; not_person markers; spawn_tools | nothing; read by code | `"skip_models": ["<synthetic>"]` |
| 87 | data/hosts/codex.yaml | service tier; unpriced payload types | a word of its own: Standard rates assumed when tier unrecorded | "the service tier is not recorded: Standard rates are assumed" |
| 88 | data/gate-rules.yaml, on_unknown (T1 to T5) | gate cannot read its input | ask (declared) | `"on_unknown": "ask"` |
| 89 | data/free-stages.yaml, rows | stages with route lists | nothing for other routes or stages | `"runs_on":["answer","work","work_checked","onboard"]` |
| 90 | data/knowledge-keys.yaml, guidance | scope stand, area, or project | a word of its own: project when it has none; a request-only fact is not stored | "or project when it has none" |
| 91 | RULES.md, Universality, line 82 | known cases get colour, order or move | a word of its own: any other kept, shown under its own name, carried on by the general way | "any other is kept as it is, shown under its own name and carried on by the general way, led by the agent" |
| 92 | data/craft-pages.yaml, common.entry_line | package present or absent | leave out: ignore the line | "If the package is absent, ignore this line." |

## Files read (each with its rows; none had zero places)

- RULES.md: 21, 91
- START.md: 4, 32, 33, 34
- data/assignments.yaml: 1, 2, 40, 78, 79, 80, 81
- data/craft-pages.yaml: 3, 6, 22, 23, 24, 25, 29, 30, 31, 82, 83, 92
- data/dashboard.yaml: 84
- data/free-stages.yaml: 89
- data/gate-rules.yaml: 88
- data/hosts/claude-code.yaml: 86
- data/hosts/codex.yaml: 87
- data/knowledge-keys.yaml: 13, 90
- data/rates.yaml: 85
- data/secret-patterns.yaml: 13
- craft/api-and-contract.md: 35
- craft/automate.md: 10, 77
- craft/bug.md: 36, 37, 38
- craft/check-selection.md: 56
- craft/deep-look.md: 52
- craft/exploration.md: 9, 59, 60
- craft/impact-analysis.md: 61, 62
- craft/levels.md: 75, 76
- craft/manual-pass.md: 8, 57, 58
- craft/onboarding.md: 72, 73, 74
- craft/questions-to-person.md: 5, 27, 28, 41, 42, 43, 44, 45
- craft/red-analysis.md: 53, 54, 55
- craft/regression.md: 11, 69, 70, 71
- craft/report.md: 7, 39, 40
- craft/requirements.md: 18, 26, 46, 47, 48
- craft/stand.md: 12, 14, 68
- craft/test-case.md: 17
- craft/test-code.md: 15, 66, 67
- craft/test-data.md: 16, 64, 65
- craft/test-design.md: 20, 49, 50, 51
- craft/test-doubles.md: 19, 63
- craft/test-design.md and the 21 craft pages above were all read in full; craft/requirements.md, craft/stand.md, craft/test-case.md, craft/test-code.md, craft/test-data.md, craft/test-doubles.md were read in the second batch.

## Cross-file conflicts seen while reading (facts only)

- Severity sets: bug.md default words (blocker, critical, major, minor) vs save.json and dashboard.yaml (critical, major, medium, low).
- Level sets: levels.md rungs (unit, api, integration, e2e_ui, manual, exploratory) vs save.json tests scale (unit, component, api, integration, e2e) vs dashboard.yaml (e2e, integration, api, component, unit).
- Dead-end doors: RULES.md line 17 (retry, go_on_without, stop) vs part_dead_end (retry, stop).
- Verdict wording: save.json "ready | ready after your checks | not ready | not decided" vs report.md "ready from the testing side once you finish the checks left with you" (same four-word rule).

## Trail

- Glob `**/*` in C:/QAFactory/forge2-wt/open-lists/factory (listing; Go files under cmd/ and tools/ were not read; not in the dispatch's list).
- Grep A: pattern `(?i)any other|anything else|otherwise|unknown|other than|another (kind|case|shape)|a new (word|value)`, glob `{START.md,RULES.md,data/**,craft/**}`, output content. Control: the same search returned RULES.md:82 (the "Every choice has an otherwise" line, containing "any other"), so the pattern and glob shape are positive. START.md had no hit for it; that negative is backed by the full read of START.md.
- Grep B: pattern `(?i)\b(only|either|one of)\b`, same glob. Output persisted (37.9 KB), not read in full; no row rests on it.
- Grep C: pattern `(?i)\b(refuse[sd]?|stop|leave[sd]? out|never (passed|taken|dropped)|dropped)\b`, same glob. Output persisted (28.5 KB), not read in full; no row rests on it.
- Read in full: RULES.md; START.md; data/assignments.yaml; data/craft-pages.yaml; data/dashboard.yaml; data/free-stages.yaml; data/gate-rules.yaml; data/hosts/claude-code.yaml; data/hosts/codex.yaml; data/knowledge-keys.yaml; data/rates.yaml; data/secret-patterns.yaml; craft/api-and-contract.md, automate.md, bug.md, check-selection.md, deep-look.md, exploration.md, impact-analysis.md, levels.md, manual-pass.md, onboarding.md, questions-to-person.md, red-analysis.md, regression.md, report.md, requirements.md, stand.md, test-case.md, test-code.md, test-data.md, test-design.md, test-doubles.md (21 pages).

## Not done

- Go source under factory/cmd and factory/tools (in the Glob, not in the dispatch's list): the error strings and any closed cases there were not read.
- Persisted outputs of Grep B and Grep C were not read in full; the rows rest on the full reads, not on those searches.
- Examples sections and the "Where bugs hide" lists were not rowed (the dispatch says a list given as examples is not a row).
- No runtime check: the rows describe the texts only; what the factory code does with an unlisted value was not measured.
- Length: the digest is longer than the 2,000-character final-message cap in CLAUDE.md "Size caps", because the dispatch's DoD asks one row per place; the table was kept as the DoD requires.
