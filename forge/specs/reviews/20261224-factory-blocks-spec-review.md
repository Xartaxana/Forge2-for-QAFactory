# Plan review: the Factory page's three blocks (t-10947IMT, L-640IMT)

Reviewed: `forge/specs/20261224-factory-blocks-spec.md`, sha256 6805271b, the version with open kinds of a finding. Code read at fe442c6a, `factory/` clean. The archive's code read on w/dash-archive, 6d7c662b.

20261224-factory-blocks-spec: blocker -- 6 blocking (F1-F6), failure_class: spec

The build itself (two stores, one page function, needs ended by a stale row) is right. What blocks is mostly text.

- (1) simpler: fit_with_fixes -- F7, F8, F14e
- (2) the brief text: blocker -- F1, F3; F9
- (3) need rows and the store: blocker -- F5; F11, F14c, F14d
- (4) asked twice: fit_with_fixes -- F10
- (5) the version rule: blocker -- F4
- (6) one fault, many words: blocker -- F3
- (7) empty, archive, no journal: fit_with_fixes -- F14f; the archive case is sound
- (8) readers: blocker -- F2; F13
- one road: fit -- no project, language or harness is named; kinds are open
- factory node: fit_with_fixes -- `project differs:`, `free agent:` and the harness answer are given; F14g
- VARIETY: fit_with_fixes -- an unknown kind is kept; an unknown stand is refused (F5)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F7, two writers of one fact; `writeRow`, `clean`, `readInput`, `kindRing` are reused
- CODE QUALITY: none found in the plan; `factory.go` +150 has no split named, the builder keeps functions under 60 lines
- tests: fit_with_fixes -- no row for F1, F4 or F5; rows 3 and 4 shrink with F7 and F8
- class completeness: all 5 record lists, all 3 routes and the onboarding, all 4 places a remark can be heard, scopes project/stand/area, store read/absent/unreadable/older reader

## Findings

**F1. Blocks. A question the verdict rests on is taken from the person.** Section 6, second paragraph: what "every later request will miss too" is a row "and no entry of `questions_open`". Section 3 makes an exception when this request's verdict or a check hangs on the answer. The brief text has none. `free_execute` and `free_final` say the opposite: `questions_open` holds each question "whose answer would change something: a defect, a check, a test, the verdict". Example: the severity rule for payments is unknown and decides ready / not ready. By the new text it becomes a need, and the person is never asked in the closing list.
Fix: "... and no entry of `questions_open`, unless this request's verdict or a check rests on it: then ask it as a question."

**F2. Blocks. The instruction on a person's remark stands where the hearer does not read it.** Section 6 puts it into START.md. In a request the leading chat follows `command_text` of `data/craft-pages.yaml`. That text never names START.md or `collect`, and the entry line sends there only to set the factory up. A remark after the end ("the report repeats itself", the owner's own example, W-777IMT) has no stage left to hear it, so nothing is recorded.
Fix: one sentence in `command_text`, at the step "When the request ends" and valid for any message; START.md keeps the bare form of the command. Add `craft-pages.yaml` to owns. The release note says the command file is registered again.

**F3. Blocks. The brief text makes noise and repeats.**
- `poor_result` in a stage's brief reads "what it handed over ... is wrong, unclear or out of form". Judging that in the first tester's work is a checker's normal task (`free_check` step 1). Each weak bug report then becomes a fault of the factory. The exclusions do not name another stage's work.
- "A remark of the person ... is recorded the same way" goes to every stage, and planner, executor and final read the same request text. One remark gives up to five rows in five wordings, plus the chat's.
- A fault in a shared part of the brief is met by each stage in turn. Section 2 rightly does not join different wordings, so the block fills with one fault.

Fix, no code: (a) `poor_result` and the remark go to the leading chat's text only (F2); (b) the stage's text says "unless a file of `.light-factory/collect/findings/` already says it"; (c) the exclusions add "what another stage did badly".

**F4. Blocks. After an update the page says "Nothing to fix is recorded" over faults nobody fixed.** Section 2 counts only rows of the running digest, and section 4 has one empty text. The digest covers every source file, so it changes with any edit. In the owner's own runs one project already holds rows of three versions (`live14`: 7a299bf4, 91287fad, 916b2063). On a forge or measured project the ring is empty after each build. RULES: an unknown is never reported as a fact.
Fix, keeping F1 (a) of the forks: when the fold is not empty, the block and its panel say "None met on this version; 7 on other versions, below". Add this to test 5.

**F5. Blocks. A need about a stand or an area the store does not know is refused.** This is the main case of the block ("the address of the stand for the mobile app"). `Add` calls `knownScope`. Tried in a copy: scope `stand:preview` gives "stand:preview is not known (known: none); write the stand's name first", `area:payments` the like; the control row with scope `project` was stored. The gate checks only the form, so the row is dropped after the last stage, and block 3 counts it as "not kept". Section 3 promises "No need is lost for a bad word".
Fix: the text says "scope: project, or a stand or area your knowledge rows already name"; the saver stores a need whose scope is unknown as `project`. Test row 3 gets this case.

**F6. Blocks. Three roads to a need have no stage to walk them.** Section 3: a question closed unanswered is written by "the last stage"; one on Testing "becomes a need only if it stays unanswered".
- When the person closes the list, no brief goes out again (`run.go::listClosed`), so a closed `questions_open` entry never becomes a need.
- On routes `work` and `answer` the asker is itself the last stage and gets no turn after "go on without".
- The text for it stands in `free_final`, which runs only on `work_checked`.

Fix: one rule for all: a blocking question that later requests will miss too is written as a need when it is asked, and the answer turn replaces it (savers run after all stages, so nothing wrong is stored). For the closing list, state the loss as accepted, as for a stopped request.

**F7. Fix, not blocking. Drop writer 2 (the saver's gap to finding).** In 43 distinct save.json files under `mybooks-runs`, 137 path steps hold one gap (many from one project). For that it costs a mapping, a text in `free_final`, half of test 4 and the clause "these two only where no last stage writes `path`". That clause is harmful: a checker is not told the route, and a tool the executor missed has no field in work.json to reach the last stage, so it is lost. With one writer every stage records what it met. About 20 lines and 60 words fewer; `collect/paths` stays.

**F8. Fix, not blocking. No gate demand for `until`.** Section 3 returns a row without `until` and then stores it anyway as "not recorded". A return is a whole new agent run (`giveBack`), for a cell of a table. Store it at once. The gate then asks only for `text` and an unmixed form.

**F9. Fix, not blocking. Length and place.** The part is 261 words. For a checker that is over a third on top of its own text (`free_check` 373, `part_ask` 266, language 89). RULES (Writing factory code) says text added to a role's start load removes at least as much; the spec does not name this line. The need form is not needed by a checker: its brief names no knowledge list at all (only `part_answer` does), so "where your knowledge rows go" points nowhere. On `answer` the plan "holds only title, goal, route, ...", without `learned`.
Fix: `part_factory` holds only the fault, about 95 words:

> A command, brief or page of the factory that is broken or contradicts itself, an action no craft page covers, a tool or file the factory should have given: go on, and record it once, unless a file of `.light-factory/collect/findings/` already says it. Write one English sentence with no product data in a file of your evidence folder, then run: factory collect finding --kind <broken, no_page, missing, or a word of your own> --task %(task_id)s --file <file>. Not such a fault: a product's bug, your own slip, work rightly returned, what another stage did badly.

The need form goes beside the other row forms of `free_execute`, `free_final` and `free_onboard`, and into the `answer` line of `free_plan`, with "no row when one already says it". Checkers need only the mark, which explains itself.

**F10. Fix, not blocking. The person can be asked the same thing twice within an hour.** They go on without answering at the onboarding; their first request starts at once and its planner sees `(not known yet)` with leave to ask. Nothing says they were already asked. "Each question you ask" also catches the page's catch-all ("Are there other rules?") and the permission asks, which are no needs and would stand on the page for good.
Fix in `onboarding.md`: only a question about a stand, an access, a fact or a document's form; and `until` begins "asked on <date>, not answered" when it was asked. The onboarding text should also say to delete the need from onboard.json when the answer comes: a stale row needs a stored id, and there is none yet.

**F11. Fix, not blocking. The price of an older executable is larger than section 3 says.** On an unknown field it refuses the whole store and advises "move knowledge.yaml aside to start it empty" (reproduced). Followed, that drops all project knowledge and the onboarding marker. Until then the person's own secret patterns are off (`project.go::prepare`). The release note must say: do not move the file; go back to the newer version.

**F12. Fix, not blocking. The open kinds are not carried through.** START.md's text still offers a closed list of four. The usage line shows `--kind` as required while section 1 allows none. Say that a known kind is matched after trimming and lower case. Section 1 gives "must not be lost" as the owner's words; W-778IMT is a question. Cite its id.

**F13. Fix, not blocking. Readers.** Missing from section 7: `craft-pages.yaml::command_text` (F2); `dashboard/factory.go::kept`, which counts a refused need or finding in block 3; `brief.go::knowledge`, which hands every row of a listed scope, needs included, and shows the planner scoped rows only as a count, against "Who gets it does not change ... the planner sees it in the index". `collect.CheckArgs` is not "unchanged": it accepts exactly `words --file <file>`. `readInput` says "words" in its refusals.

**F14. Small gaps, none blocking.**
a. `F-<n>` "by time": the time of a torn file is not readable, and `-10` sorts before `-2`. Number by the stamp and number in the file name.
b. A joined row: name whose Id and Created it shows (the newest).
c. `rowText` puts the scope first, so a scoped need begins `(stand:x) (not known yet)`, while the brief speaks of a row that "begins" with the mark. Put the mark first.
d. A `done` onboarding topic may name a need row and passes T5. Refuse `#k` that is a need, or say it is left to the text.
e. A request's tab: leave the needs block out.
f. With no readable journal the ticket cannot be looked up: say the cell shows the request id.
g. Section 0, "with no executable the fault is said in the final message": RULES keeps the factory's own defects out of the report (W-235). Say "in the chat".

## Seam and class notes

- Archive: the spec's "whole capture at hand" exists (`builder.captured`). `factoryPage` on that branch already asks the whole capture for "no readable journal", so blocks 1 and 2 fit.
- Store: gate, duplicates (`Texts`), slot rule, candidates (`owners`) and stale rows work for need rows as planned. A need has no answer source, so `answerRule` never locks it, provided the saver overwrites any `source` the agent wrote. Say so.
- Can an unknown reach an agent as a fact: not through any printer, all go through `rowText`. By a hand edit that removes `need`, yes (tried: it prints as a plain row "(request LOCAL-1)"). Rare.

## Trail

Read: the spec whole, its changed sections again; RULES.md; knowledge.go, cli.go, save.go, onboard.go, collect.go, factory.go; gates.go 440-530, 600-700, 800-887; run.go 60-240, 255-651; brief.go 60-425; ask.go 45-175, 304-349, 500-565; parts of page.go, version.go, main.go, project.go; assignments.yaml, onboarding.md, START.md, `command_text`; the trends spec to its line 60; the sketch; W-772IMT to W-778IMT.
Ran:
- a test of my own in a copy of `factory/` (`go test ./tools/knowledge -run TestZZ -v`: PASS, prints quoted in F5, F11 and the notes).
- a script over `mybooks-runs/**/save.json`: `43 distinct`, gaps `Counter({'tool': 1})`; one over `collect/paths` and `collect/return` for `factory_version`.
- `collect words` in `factory/` (md, yaml, go): START.md and collect.go only; control `free said`: assignments.yaml, craft-pages.yaml, START.md.
- `learned` in the performer rows: absent in `free_check` and `free_onboard`, present in the other three.
Not checked: `forge/tests` readers of the changed texts, beyond a search for the store and collect names; the frame spec's section 1.
probe: none -- a plan gate, no new behaviour in code.
