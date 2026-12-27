# First reading of the product pages, 27.12.2026: the scouts' digests, verbatim

Saved by the Architect (session 2cf7c849) from the scouts' final messages, with one change: the absolute path of the session's scratch folder is written `<scratchpad>`; the pages and the code are those of main at the merge of pull request 335. The list made from them after the second pass is `measure/runs/20261227-docs-reading/README.md`.

## factory/README.md (t-11196DJU)

DIGEST t-11196DJU: sentences of factory/README.md false against factory/ code, data, craft pages and the attached program output

Verdict: one sentence is false as written (the secret-pattern count, item A1). Every other checkable sentence agrees with its carrier (section B). Sentences that code cannot settle are in section C. No edit was made, so no verification run was needed. No journal.py accept or reject was run; this verdict is the handoff.

A. False against the code

A1. Verbatim (page section "What it does not do and does not guard", the bullet on secret patterns): "Some texts are checked against the shipped secret patterns, and against one pattern of your own if one is on record from your answer to a question and the knowledge file can be read."
- True instead: the redactor takes every live project-scope answered secret-pattern row at once, not one. That is the bare key secret_patterns and each dotted row secret_patterns.<name>; every non-empty value other than none becomes a pattern, and the whole list is passed to the redactor together.
- Carriers: C:/QAFactory/forge2-repo/factory/tools/knowledge/patterns.go::SecretPatterns (collects all matching rows, sorted by key) and ::JoinSecretPatterns (passes the list on); C:/QAFactory/forge2-repo/factory/tools/knowledge/knowledge.go::secretPatternKey (accepts "secret_patterns" and any "secret_patterns." prefix).
- Qualifier: the key table C:/QAFactory/forge2-repo/factory/data/knowledge-keys.yaml declares only the key secret_patterns. One key holds one live value, so "one" is right per key, not per project. The sentence is false as a count; whether it should say "each" is the owner's call.

B. Checked and consistent (carrier in brackets)
- Routes and planner (page lines on answer, work, work_checked, and diagram 1): data/free-stages.yaml rows free_plan, free_execute, free_check (groups_max 2), free_final; tools/free/gates.go::gatePlan (answer.md required on the answer route); tools/free/save.go::save, closeAnswer, pathLine; data/assignments.yaml planner and executor texts (the executor's final message also stands in a file).
- Onboarding is one step and refused until onboarded; "unavailable" line when knowledge cannot be read: tools/free/run.go::onboardPlan (no planner runs), tools/free/onboard.go::startRequest, tools/free/brief.go::Unavailable.
- One return per gate, debts, plan-form dead end, night and comparison stops: tools/free/run.go::gate, ::giveBack, ::planLeft, ::deadEnd (mode logic), tools/free/mode.go::modeWord (FACTORY_MODE: live, comparison, night).
- Step without a record file handed out once and not counted as the return: tools/free/next.go::handCut.
- Helper-agent fallback and "not independent" wording: data/assignments.yaml part texts (both quoted in the page are present).
- Onboarding question cap (ten by default, one numbered ask, permission questions counted): tools/free/ask.go::questionCap, ::onboardingAsked; data/free-stages.yaml onboarding row questions_max 10.
- Ceilings 20100 seconds and 110 steps, go_on or stop, ceiling set by name or default: data/free-stages.yaml (ceilings), tools/free/ceiling.go::tallies, ::stopAtCeiling, ::ceilingWord; tools/free/run.go::deadChoices.
- Choices offered at a dead end (retry, stop) and at a waiting request (without, stop): tools/free/free.go::offeredAt, ::resume.
- Stop: whileStopped list is version, install, stop, free status, journal tickets: cmd/factory/main.go::commands, tools/free/readonly.go::ReadOnly (status only), tools/journal/commands.go::ReadOnly (tickets only); lift has no identity check: tools/stop/stop.go::lift, ::Run. The stop flag is stopped.json.
- Permission: an allow holds on its branch, or on every branch when given at onboarding; deleting its lines in opened.jsonl takes it back: tools/free/ask.go::banPart (branch = opened.Any when onboarding), tools/opened/opened.go::Standing, ::File (opened.jsonl under the work root), tools/free/ask.go::wordsNote (names the file).
- Files changed outside the allowed places, keep or undo: tools/changes/changes.go::Since, ::list (ignored files excluded, repository only); tools/free/changes.go::exitChanges (own folder skipped), ::madeHere (a deletion is never made-here, so it is asked), ::settled, ::changes; no git gives a debt row: tools/free/changes.go::exitChanges (no baseline and none-reason rows).
- Questions left open, stop closes the list: tools/free/free.go::closeList; ask.go::openList.
- Held start while requests are unfinished, --new: tools/free/entry.go::startLocked (held when readable > 0 and not --new).
- without marks what rests on the question not done: the part text in data/assignments.yaml that says to write it was not done, with their words as the reason.
- Tickets: tools/journal/journal.go::Start (assigned when --ticket is not given); no tracker call anywhere.
- Installing: cmd/factory/main.go usage; tools/install/install.go (digest must equal --trust-sha256); .light-factory/.gitignore written only at a first install inside a git repository, with the lines /factory/, /factory.*/, /install.json*, /request.md, /reply.md, /stopped.json*: tools/install/swap.go::ignoreFile, ::hasGit, ::createIgnore; receipt install.json: tools/install/install.go, tools/install/state.go::receiptTree.
- Storage table: tools/free/record.go::Open (request.md, knowledge.md, pages/ copies, checks/evidence); tools/free/state.go (free/<id>/ folder); journal.RowsFile = stages.jsonl; tools/journal/journal.go::journalPath = requests/journal.jsonl; tools/knowledge/knowledge.go (knowledge.yaml, Events history); tools/free/ceiling.go::ceilingsFile = ceilings.jsonl; tools/paths/paths.go::Marker = .light-factory, ::ReplyFile = reply.md; tools/collect/collect.go::ignore (collect/.gitignore "*" when absent or empty, other text kept); tools/collect/pack.go::projectNumber (project.txt, random); tools/dashboard/page.go (folder "dashboard", index.html, rates.yaml correction), tools/dashboard/cmd.go (weeks.json), tools/dashboard/archive.go (archive.json), tools/dashboard/end.go (build.log, build-error.txt).
- Chat command: tools/host_adapter/adapter.go::register, ::chosenCommand, ::commandBlock (default form when no host profile); data/hosts/claude-code.yaml has a command form; data/hosts/codex.yaml has none, so the default form prints; data/craft-pages.yaml common.command_name = qa-factory; more_commands qa-collect (asks only when the person asks, then collect pack).
- Collect pack figures (route, stage times, returns, price): tools/collect/pack.go::RequestRow, ::StageTime; pack writes under collect/pack (tools/collect/collect.go::create with "pack"); sends nothing (no network).
- Masking of collect words and findings: tools/collect/collect.go::mask, ::clean, ::words, ::finding (secret refused only if one still stands); pack masks home, user and project paths through tools/collect/hide.go::newHider.
- Dashboard: model requests, tokens, list price, waits, warnings: tools/dashboard/page.go (warnings, human_wait blocks); unmeasured for a missing rate: tools/dashboard/page.go (unmeasured line) and data/dashboard.yaml; tools/dashboard/testdata/price_cases.json ("no rate" cases).
- No network, no agent started, no hook installed: exec.Command appears only for git in tools/changes/changes.go::git and for the factory itself in tools/dashboard/end.go; no net/http in factory/ non-test code; hook word appears only in comments.
- No second story flow: no story flow code on this branch (the mode.go comment says it lives on branch w/story-flow).
- Docs pages the README links all exist under factory/docs/ (checked for existence only).
- The attached program output (usage, version, no-root, install digest, free status, knowledge list, journal tickets, stop) makes no claim the page repeats; nothing in it contradicts the page.

C. Sentences not checkable from code (listed apart, not called true or false)
1. Page cost paragraph: "In our measured runs the tokens of a finished request cost several times those of one agent given the same request; on a project of 18 lines of code, about 30 to 40 times." Excluded by instruction.
2. Page: "For something small, ask your agent directly." Advice, not program behaviour.
3. Page: "a new helper agent that starts with a fresh context". The code writes the brief and the wording "fresh context"; which host agent actually starts is host behaviour.
4. Page: "A later round of the same stage may go back to the same helper." The door wording (part_next_same in tools/free/next.go::door) supports it; whether the host returns to the same helper is outside the code.
5. Page: "The program starts no agent, runs no test and does not touch your product." No contrary carrier found, but a run was not made to confirm it.
6. Page: "The dashboard is no bill". A characterisation, not a checkable claim.

D. Count: 134 units read. Units are prose sentences, bullets, diagram edges and table rows. The generated Commands block between the generated marks was not read, per the non-goal.

E. Trail
Read in full: C:/QAFactory/forge2-repo/factory/README.md; <scratchpad>/DJU-reading/program-output.txt; C:/QAFactory/forge2-repo/factory/data/free-stages.yaml; C:/QAFactory/forge2-repo/factory/cmd/factory/main.go; factory/tools/free/ceiling.go, mode.go, run.go, gates.go, onboard.go, free.go, readonly.go, entry.go, ask.go, changes.go, next.go, save.go; factory/tools/knowledge/patterns.go; factory/tools/stop/stop.go; factory/tools/host_adapter/adapter.go; factory/data/hosts/claude-code.yaml; factory/data/hosts/codex.yaml; factory/tools/changes/changes.go; factory/tools/opened/opened.go; factory/tools/install/swap.go (lines 100-180).
Read in part: factory/data/craft-pages.yaml (lines 1-32); factory/data/assignments.yaml (grep only); factory/tools/free/record.go (lines 30-70); factory/tools/free/brief.go (grep); factory/tools/collect/collect.go (lines 140-180, 225-305, 336-411); factory/tools/collect/pack.go (lines 36-70, 340-380); factory/tools/journal/journal.go (lines 326-356); factory/tools/install/install.go and state.go (grep); factory/tools/knowledge/knowledge.go (grep); factory/tools/dashboard/* (grep); factory/data/knowledge-keys.yaml (grep); factory/tools/collect/hide.go (grep).
Searches (Grep tool, content mode, non-test .go files unless noted; each run had a positive control in the same grep, e.g. exec.Command matched changes.go and dashboard/end.go): "func ReadOnly|func StateClosed|func Onboarded|unavailable|not independent|one ask|ceiling|OnboardingVersion" in factory/tools; "ReadOnly" in factory/tools/journal; "net/http|net\.Dial|exec\.Command|os/exec|http\.Get|http\.Post" in factory/; "hook|Hook" in factory/tools; "unmeasured|warning|waits?|weeks\.json|archive\.|build" in factory/tools/dashboard; "last message|final message|not independent|independent|same helper|helper|subagent|unavailable" in factory/data/assignments.yaml (-o for long lines); "qa-collect|qa-factory|command_default" in factory/data/craft-pages.yaml; "knowledge\.yaml|opened\.jsonl|reply\.md|stopped\.json|ceilings\.jsonl|journal\.jsonl|install\.json|\.gitignore|project\.txt|rates\.yaml|index\.html" in factory/tools; "Marker =|opened\.File|\"dashboard\"|\"collect\"" in factory/tools; "secret_patterns|secret" in factory/data/knowledge-keys.yaml; "secretPatternKey|secret_patterns" in factory/tools/knowledge; "rand\.|RequestRow|route|price" in factory/tools/collect; "mail|match|refus|stored" in factory/tools/collect; "story|story-flow" in factory (non-test); "Start\(|RowsFile" in factory/tools.

F. Not done
- The Commands block inside the generated marks: not read, per the non-goal.
- Contents of the linked docs pages (factory/docs/*.md): only their existence was checked; they are not in the truth set.
- The dashboard "unmeasured" for a missing rate was confirmed by code and test-case data, not by running the program.
- Go code was not compiled and no tests were run (a scout does not run them).
- Whether a changes question is re-asked after an undo was traced by reading tools/free/run.go::gate and ::changes only; not traced through a live run.
- Host behaviour (fresh context, helper reuse, which agent runs a step) is outside the code (section C).
- The full text of data/assignments.yaml and data/craft-pages.yaml was not read; the parts used were found by grep and by reading the cited lines.

## factory/docs/free-request.md (t-11197DJU)

DIGEST t-11197DJU (scout) -- factory/docs/free-request.md against the code, data and attached program output

Verdict: two sentences are false as written; the rest of the page is not contradicted by the carriers I read. No edits were made, so no verification run was due.

## False sentences

1. Section "Starting one". Sentence: "The output ends with the next command, `factory free next --task <id>`."
   What is true: that holds for a plain start only. When the reminder is printed (live mode, `--new`, unfinished requests, reminder term due), the output ends with the reminder text, after the `factory free next --task <id>` line.
   Carrier: factory/tools/free/free.go::startLocked (calls startRecord, which ends with ledContinue; then `return sayReminder(...)` when remind is true). Reminder text: factory/data/assignments.yaml (part_remind).

2. Section "Starting one". Sentence: "`factory free status --task <id>` shows one: its state, the step handed out, the open questions, the record folder, the answers about file changes and the ceilings."
   What is true: the record folder is printed as its own line only when the request has ended or stands at a dead end. For a running or waiting request there is no record line; the folder name appears only as the prefix of the brief path inside the in-flight step line (part_in_flight, rendered by factory/tools/free/state.go::stepLine). The other items (state, step, open questions, answers about files, ceilings) are printed.
   Carrier: factory/tools/free/state.go::view (the early return `if !stopsHere(word)` comes before `p.printf("record: %s\n", rec.Rel)`); factory/tools/free/state.go::stopsHere (ended or dead_end only).

## Notes (not false, but the writer should know)

- Section "What the record folder holds", row `evidence/`: the program's Open creates `checks/evidence/.keep` (factory/tools/free/record.go::Open), not `<record>/evidence/`. The brief tells agents to save evidence under `<record>/evidence/` (factory/tools/free/gates.go::evidenceDoor). The row describes what agents save, so it is not contradicted, but the program creates the other path.
- Section "What each gate checks", T1 and the sentence on remaining knowledge problems ("A remaining problem with the project knowledge the plan names or adds does not stop it"): plan `scope` names the store does not know are plan-form problems and can stop the request (factory/tools/free/run.go::unknownScopes feeds `form`; a remaining form problem goes to dead end, factory/tools/free/run.go::planLeft). The page sentence does not cover `scope`, so it is not false.
- Section "Starting one", refusal of ticket names: the page says the names "differ"; factory/tools/local/caller.go::SessionTicket compares with EqualFold, so a case-only difference is accepted. The sentence does not mention case.
- Section "Changed files are recorded without a question" (modes): in unattended modes a question file is still written and then closed as carried (factory/tools/free/changes.go::exitChanges path, then factory/tools/free/ask.go::asked, then carry). Consistent with "without a question" in the sense of nobody being asked.

## Sentences not checkable from code (with the reason)

- Section "Stages and kinds", `work` row: "in the last message of the agent that did the work, and also in a file." The file is not named. The work route keeps no answer file that a reader opens: work.json is read for done, not_done, learned, questions_open and targets (factory/tools/free/gates.go::gateWork), and the work route has no save.json (factory/tools/free/save.go::workFacts). Needs: the file name the page means.
- Section "Starting one" (held start): "The agent asks you when it is not sure." Agent behaviour; only brief text exists.
- Section "Where the program stops for you", list at the end: "You get the whole answer first, then the questions left open." The whole answer is the agent's final message. The program prints only the answer line from save.json before the open questions (factory/tools/free/state.go::view), so the order is consistent but the "whole answer" is not checkable here.
- Section "Where the program stops for you", questions: "The agent goes on with whatever does not depend on the answer." Agent behaviour.
- Section "What the record folder holds", `runs.jsonl`: "the agents' log of autotest runs". The program only reads it (factory/tools/dashboard/testing.go); who writes it is in the briefs, not verified.

## Checked and consistent (coverage by section)

- Intro and "What a free request is": refusals for unknown project (factory/tools/free/free.go::startRequest and factory/tools/free/onboard.go::startRequest; knowledge.Onboarded read error does not refuse), unusable request file (factory/tools/local/package_data.go::ReadText; MaxRecord = 1 MiB in factory/tools/journal/journal.go), secret (factory/tools/local/store.go::Check, called in free.go::start before any write), ticket conflict (factory/tools/local/caller.go::SessionTicket), mode word (factory/tools/free/mode.go::modeWord), emergency stop (factory/cmd/factory/main.go::refusedByStop with factory/tools/free/readonly.go::ReadOnly = status only).
- "Starting one": record folder and id (free.go::openRecord), ticket assignment (factory/tools/journal/journal.go::Start), no-git line (factory/tools/free/changes.go::sayNoGit), held start listing five (factory/tools/free/entry.go::shownOpen = 5; sayHeld), reminder default 7 days (factory/tools/journal/journal.go::RemindDays, remindDays = 7).
- "Onboarding": one step, no planner (free.go::stages skips free_plan when onboard; onboard.go::onboardRow), 10 questions and the permission question counted (ask.go::questionCap, data free-stages.yaml questions_max 10; assignments.yaml onboarding text matches), done-save order knowledge, marker, path line (save.go::saveOnboard), stop leaves neither (free.go::endRequest), re-onboarding only on newer version (onboard.go::reonboardRefusal).
- Stages table and kinds: runs_on lists in data/free-stages.yaml; planner heavier-kind text in assignments.yaml matches; route check in gates.go::routeProblems.
- Handover: briefs/<n>-<stage>.md (next.go::hand), fresh subagent text and same-subagent door (next.go::door, assignments.yaml), "says that these stages were not independent" (assignments.yaml text), reply before next (next.go::needSaid), status shows in-flight step with time (state.go::stepLine).
- Gates table, rows T1-T5: checked row by row against gates.go (checkPlan, routeProblems, checksProblems, pageProblems, checkerProblems, targetProblems, testingProblems; gateWork, evidenceProblems, notDoneProblems, accountProblems; gateCheck, checkFileProblems; gateSave, shownProblems, wordProblems (via run.go::exitProblems), defectProblems; gateOnboard, topicProblems). All rows agree with the code.
- Gate behaviour (one return, plan dead end, debts, knowledge dropped vs debt): run.go::gate, giveBack, left, planLeft, deadEnd (mode table), next.go::handCut.
- Stops table: resume choices (run.go / free.go::offeredAt, deadChoices), said flags (next.go::saidFlags), ask (ask.go::ask, questionFile "inside the request's folder"), permission ban and opened store (ask.go::banPart, opened branch Any at onboarding), ended request opens nothing (ask.go::saidQuestion, wordsNote).
- Changed files: changes.go::exitChanges (factory's own folder, allowed places, plan outputs with deletions still asked), changes.Since uses `ls-files -o --exclude-standard` (ignored files not seen), no undo.
- Ceilings: free-stages.yaml counters, gap_max 14400 (4 h), 80% near line (ceiling.go::ceiling uses Max - Max/5), stop before the brief (ceiling.go::ceiling then stopAtCeiling), request over project over default (ceiling.go::ceilings), default removes (words), `go_on` restarts count (portionStart), `--set` usage (free.go usage text).
- Modes table: deadEnd (run.go::deadEnd) gives comparison: stop; night: plan dead end stops, ceiling waits; live waits. Unattended: banPart refuses permission, asked carries.
- Record folder list: record.go::Open, craftFiles, knowledge.md conditional; state files from ownFile, rowsFile = stages.jsonl, baseline.json, questions/, briefs/; outside files: requests/journal.jsonl, knowledge.yaml, opened.jsonl, ceilings.jsonl, reply.md (paths.ReplyFile), collect/.gitignore with `*` (collect.go::ignore), dashboard/ rebuilt via dashboard.EndBuild after path end (save.go).
- What it does not do: no watcher, no undo, status-only under stop: consistent.

## Attached program output

The attached output (program-output.txt) was produced in an empty folder with no factory installed. It shows only the "no root" refusal and the package-defect message, plus the usage lines. It tests no sentence of the page about a request's flow, so no page sentence was confirmed or refuted by it.

## Count

About 155 sentences, bullets and table rows read, counted by hand (each bullet and table row counted once; the generated ceilings table between the generated marks was not read, per non-goals). Approximate, not an exact tool count.

## Trail

Files read: factory/docs/free-request.md; <scratchpad>/DJU-reading/program-output.txt; factory/data/free-stages.yaml; factory/data/gate-rules.yaml; factory/tools/free/free.go (all); gates.go (all); run.go (lines 1-715 read in two parts, after 716 end-of-file); next.go (all); entry.go (all); onboard.go (all); record.go (all); changes.go (all); mode.go (all); readonly.go (all); ceiling.go (all); ask.go (lines 276-410, 450-500, 498-540, 693-772, 912-960); state.go (lines 36-95, 185-197, 330-500, plus grep hits); save.go (lines 205-240); tools/local/caller.go (all); tools/local/package_data.go (lines 25-75); tools/local/store.go (lines 28-50); tools/journal/journal.go (lines 333-362, plus grep hits for MaxRecord, RemindDays, RowsFile, journalPath); tools/collect/collect.go (lines 390-430); tools/changes/changes.go (grep); tools/dashboard/end.go (lines 10-40); tools/knowledge/knowledge.go (grep); tools/rows/assignments.go (lines 28-40); tools/rows/rows.go (grep); tools/install/install.go and state.go (grep); cmd/factory/main.go (lines 30-120); cmd/factory/project.go (lines 55-80); data/assignments.yaml (grep and grep -o on sentences); tools/paths (grep, ReplyFile).

Searches (ripgrep via Grep, case-sensitive unless noted): "free" in tools/free (files_with_matches); "maxRecord|MiB|1 << 20" in factory *.go; "wordProblems|Gates\[|droppedKnowledge|learnedLeftovers|debt|handed again|once" in tools/free non-test; "stop\.|Stopped|stopped\(|IsStopped|Stand" in factory non-test (noisy, read main.go instead); "func (startRequest|SessionTicket|RemindDays|sayNoGit|takeBaseline|Start|ReadText|Check|lookup|place|oversize|Open|view|standing|Standing|Branch|Any)\(" in tools non-test; "RowsFile|ReplyFile|runs.jsonl|stages.jsonl|..." in tools non-test; "answer\.md|\"answer\"" in tools/free non-test (positive control: returned known hits gates.go::gateSave, gates.go::checkPlan, testdata; the empty path-printing result for answer.md is therefore real); "func |inside|questions_max|ten|10|unattended|ended|without|ban|Any" in tools/free/ask.go; "independent|your word|can be undone|..." and "heavier.{0,160}|in doubt.{0,160}|delet.{0,160}|undone.{0,100}|--new.{0,120}" -o in data/assignments.yaml (positive control: matches returned the known planner and safety texts); "change nothing|read only|at most" in data/assignments.yaml; "MarkOnboarded\(|onboard\.json" in tools; "EndBuild" in factory; "func Onboarded|onboarded" in tools/knowledge; "ls-files|--porcelain|--ignored" in tools/changes/changes.go; "dashboard\.Start\b|StartEnd" in factory.

Not done: the generated ceilings table (non-goal). The mermaid diagram was checked by its edges only. Not read in full: ask.go lines 1-275, 410-450, 540-690, 772-912, 960-end; state.go 170-330 and 500-690 (only grep hits); run.go's remaining planners; opened.go (Standing, Branch, Allowed) and stop.Standing were not read, only their call sites; brief.go and feed.go not read. The statement "status writes nothing" was checked through lookup, place and the readers, not through every helper. Assignments texts were checked by grep and -o segments, not read in full. No binary was run and no tests were run: the scout is read-only and made no edits, so no verification run was due. No journal accept or reject was run.

## factory/docs/install.md (t-11198DJU)

DIGEST t-11198DJU: factory/docs/install.md against the code and the attached output

Verdict: the page is not clean. Four sentences are false as worded (F1-F4). Eight items are not checkable from code or the attached output (N1-N8). No edits were made and nothing was written.

Method limit: this role had no Bash tool, so no program was run. The attached program output was used as data. Behaviour was read from the Go source under factory/cmd/factory/ and factory/tools/, and the Windows error mapping was read from the local Go 1.26 source tree. The generated block between the profiles marks (around line 109) was skipped per the non-goals.

FALSE (sentence verbatim, what is true instead, carrier)

F1. Line 9: "A digest here is a SHA-256 of the package's files, written as 64 hexadecimal digits."
True instead: the digest is the SHA-256 of a manifest of rows, one per file, each row being `<path> <SHA-256 of that file>`, sorted. Empty folders, permissions and a top-level .git are left out. It is not the SHA-256 of the files' bytes, so a `sha256sum` of one file gives another number.
Carrier: factory/tools/install/tree.go::tree and ::treeEntry (rows, then sha256.Sum256 of the joined rows).

F2. Line 94: "If the old receipt cannot be removed, the line begins `remove the old receipt:` and gives only the cause: clear it and run the install again."
True instead: the line is `remove the old receipt: ` followed by the error of os.Root.Remove, which is a *PathError with Op "removeat" and Path "install.json". So the line also names the operation and the file, not only the cause.
Carrier: factory/tools/install/swap.go::lockedInstall (fmt.Errorf("remove the old receipt: %w")); Go source os/root_openat.go::rootRemove and os/root_noopenat.go::rootRemove (&PathError{Op: "removeat", Path: name}).

F3. Line 176: "...and so do bug reports for which nobody named another place;"
True instead: no default place inside .light-factory is named for bug reports. The default place is the work's own results record. Bug files go where the request, the person or the project say. Only evidence with no named place goes to evidence/ in the request record.
Carrier: factory/craft/bug.md, line 14 ("The default place is where the work keeps its results (on a flow, the story record)"); factory/README.md, line 141 (under "What it stores in your project, and where").
Caveat: copies may still land in the request record .light-factory/free/<id>/; the code for that was not traced.

F4. Lines 157-162, the four bullets under "What this command refuses" (both session variables set; profile not shipped; FACTORY_HOST_PROFILE not a profile id; the old words probe and grant is separate): these are produced by `register` only. `list` never reads --profile or FACTORY_HOST_PROFILE, so a bad FACTORY_HOST_PROFILE or two session variables do not make `list` refuse. Line 164 ("Both list and register also refuse in these cases") implies the scope but the earlier bullets do not state it. Scope defect, low severity.
Carrier: factory/tools/host_adapter/adapter.go::Run (list goes to list → shipped → load; no env read), ::active and ::Session (called from register only).

NOT CHECKABLE (reason, and what would settle it)

N1. Line 84: "When `.light-factory` is a file, the line saying the factory is stopped is printed ahead of the refusal, though you set no stop."
Code: factory/tools/stop/stop.go::Standing prints the stop line for any Lstat error other than ErrNotExist. The Go Windows errno mapping (syscall/syscall_windows.go, the oserror.ErrNotExist case) counts ERROR_PATH_NOT_FOUND as ErrNotExist. A path through a regular file is likely to give that code on Windows, which would mean no stop line on Windows, while Linux and macOS print it. Not measured. A run of the built binary with a regular file named .light-factory on Windows settles it.

N2. Line 15: "The commands here end with exit code 0 on success. A refusal goes to the error stream, with exit code 2 when the command was typed wrong and 1 for the other cases."
The code matches the page: factory/cmd/factory/project.go::report returns 1 for plain errors and the usage exit code 2; main.go passes it to os.Exit. The attached output, however, records `exit: 0` after every refusal (host_adapter list, install --digest, free status, knowledge list, journal tickets, stop). Either the capture pipeline replaced the status, or the binary exits 0. Not settled here. A rerun without a pipe, reading the real status, settles it.

N3. Line 15 "exit code 2 when the command was typed wrong": "no command <name> in this package" (host_adapter.go::register via chosenCommand) and "profile <id> is not shipped" (notShipped) are plain errors and exit 1 in the code. Whether a wrong chat-command name counts as "typed wrong" is a reading question. The page does not say.

N4. Lines 153 and 145 and 149 about the host's session variables and how the host calls a command (CLAUDE_CODE_SESSION_ID, CODEX_THREAD_ID, "/<name>"): the names are in factory/data/hosts/claude-code.yaml::session_id_from and factory/data/hosts/codex.yaml::session_id_from, and the command forms are in claude-code.yaml::command. Whether a running host sets those variables or calls the skill that way is a host fact; this role cannot check it.

N5. Lines 57-63 and 47-54: the install's success text, the .gitignore created with the "ignore: created" state, and its content. The code matches (factory/tools/install/swap.go::lockedInstall, ::ignoreFile, ::hasGit, ::createIgnore, ::status.print in state.go), but no install ran. Needs a real install into a folder with .git on Windows or macOS.

N6. Line 77: ".light-factory is a symbolic link" refusal text. Code matches (factory/tools/install/tree.go::node, install.go::openWork). Needs a symbolic link to test; creating one on Windows needs rights this role lacks.

N7. Line 45: "Files under bin/ are made executable." The code sets mode 0755 on the copy (tree.go::copyDigest). On Windows the mode has no execute bit, so the statement holds only as code, not as an OS effect. Not measured on Windows.

N8. Line 82: "A project folder that does not exist is refused with the system's own message about the path." The code returns the error of paths.Canon (EvalSymlinks) unchanged. The exact text on Windows was not measured.

Sentences in the page that are true against the code and the attached output (for the record, not findings): lines 19-27 (version, its refusal text), 31-35 (digest reading, package defect text, the attached output's install --digest line), 41-43, 47-54 (code), 57-63, 65, 71-80 (each refusal text matches factory/tools/install/install.go::parse, ::runInstall, swap.go::prepare, state.go::openWork), 86-94 except F2, 98-103, 107-113 (the list ids match factory/data/hosts/), 120-139, 141-147, 149, 166-170, 172-180, 184-211. Line 211 is true: install.go imports no free package. Line 206 is true: no net or exec import in factory/tools/install (positive control: the same pattern hits factory/tools/changes/changes.go and factory/tools/dashboard/end.go).

Count: about 140 sentences and table rows, counted by hand on the page; the generated block is excluded per the non-goals. Not measured, not counted.

Trail
Files read (Read): factory/docs/install.md; the attached program output (scratchpad DJU-reading/program-output.txt); factory/cmd/factory/main.go, project.go, version.go; factory/tools/local/refusal.go; factory/tools/host_adapter/adapter.go; factory/tools/install/install.go, state.go, swap.go, tree.go; factory/tools/stop/stop.go; factory/tools/paths/paths.go; factory/data/hosts/claude-code.yaml, codex.yaml; factory/data/craft-pages.yaml; factory/tools/pages_check/selfcheck.go (lines 30-60); factory/tools/local/store.go (lines 35-65); forge/factory-build.json; forge/tools/factory_build.py (lines 38-54); factory/README.md (lines 122-143); factory/craft/bug.md (grep only); C:/QAFactory/tools/go/src/syscall/syscall_windows.go, types_windows.go, zerrors_windows.go (grep); C:/QAFactory/tools/go/src/os/root_openat.go, root_noopenat.go (grep).
Globs: factory/cmd/factory/**; factory/tools/host_adapter/**; factory/tools/local/**; factory/tools/install/**; factory/tools/{paths,secret_rows,stop}/**; factory/data/**; factory-build.json; factory/{START.md,craft/requirements.md,docs/collect.md,README.md}; C:/QAFactory/tools/go/src/syscall/types_windows.go; C:/QAFactory/tools/go/src/os/root.go.
Greps: "secret detected|mask the value before recording|func \(c Common\) Command|func \(c Common\) CommandNames|func ReadIndex|\.gitignore|ldflags|factory_build" over the repo; "main\.source|-X|What it stores|bug report|sha256|def source|def tree_hash" in forge/tools/factory_build.py and factory/README.md; "bug" (-i) in factory/tools (non-test) and factory/tools/free; "evidence/|\"evidence\"" in factory/tools; "ERROR_PATH_NOT_FOUND|func \(e Errno\) Is" and "func \(r \*Root\) Remove|Lstat" and "rootRemove|rootStat|PathError" in the Go source; "bug" (-i) in factory/craft/bug.md; "net/http|net\.Dial|exec\.Command" in factory/tools/install (0 matches) and factory/tools (positive control, 2 hits); "secret|mask" count in factory/data/secret-patterns.yaml.
Verification run: none; no edits were made and this role has no Bash tool.

Not done
- No program was run: no build, no install into a test project, no exit-code check (N1, N2, N5, N6 stay open).
- The generated block between the profiles marks was not read, per the non-goals.
- Not traced: the request record's contents for bug copies (F3 caveat); the full collect and dashboard .gitignore writers beyond the grep hits; the local.Options parser used by host_adapter (the --name and --command value rules were taken from the page's own sentence and from registerArgs).
- No check of the Windows and macOS runtime behaviour of symbolic links, junctions or stop-flag lookups beyond the Go source.

## factory/docs/knowledge.md (t-11199DJU)

Digest t-11199DJU: factory/docs/knowledge.md against the code. No files edited, no journal accept/reject, no binary run, so no verification run was needed. Verdicts come from code reading.

FALSE SENTENCES (3)
1. Line 56, table row `--scope`, "What it takes": "`project` (default), `stand:<name>` or `area:<name>`". The code takes any other text. RowScope returns nil for it, and filed() keeps it at project with "<scope words>: " in front of the text; tellPlace prints "kept at project: <scope> is not known". ScopeForm's refusal is reached only from tests. Carriers: C:/QAFactory/forge2-repo/factory/tools/knowledge/knowledge.go::RowScope, ::filed, ::ScopeForm; factory/tools/knowledge/cli.go::tellPlace.
2. Line 65: "If the stand or area of the scope is not known to project knowledge, the row is not refused." False for a secret_patterns row: filed() refuses it first with "<scope>: a secret pattern masks only at scope project", before the unknown-scope fallback. Carrier: knowledge.go::filed (the secretPatternKey case).
3. Line 149: "Text, source, scope, key, value and the reason of `stale` that match ... are refused with `secret detected`". False for the scope of stale: knowledge.go::Stale runs valid() on <id>, --why and --source only, not on --scope. Low impact, since the scope is never echoed. Carrier: knowledge.go::Stale, cli.go::runStale.

AMBIGUOUS OR QUALIFIED (not counted as false)
- Line 36, "A project that has the mark is refused another onboarding": refused only when the factory's onboarding version is not above the marker's version (free/onboard.go::reonboardRefusal). The next sentence states this condition.
- Line 96, "it is accepted at the scope `project`": a valid secret pattern at any other scope is refused (knowledge.go::filed). The page does not say so.

NOT CHECKABLE FROM CODE, OR NOT RUN
- Line 38, onboarding "can finish and be marked without your answer": code path read (ask.go::unattended and questionCap, save.go::saveOnboard), not executed.
- Line 150, "masks matching text when the program prints a row": read through knowledge.go::view, not executed.

CHECKED AND TRUE (selection)
- Line 44 usage line: cmd/factory/main.go commands table and knowledge.go::usageOf. The attached output shows the same line.
- Line 46 exit codes: main.go::run runs the shape check first; project.go::report returns 2 for a usageError, 1 otherwise.
- Line 15 "one step": free/run_test.go::TestOnboardingRunsOnlyTheExecutor (only free_onboard launches).
- Lines 13, 34, 36, 38: free/onboard.go::startRequest, reonboardRefusal, onboardRequest; ask.go::questionCap (cap 10, "asks once"); ask.go::banPart (permission refused unattended); data/free-stages.yaml (questions_max 10, onboarding_version 1).
- Lines 32, 126, 134, 140: state.go::endNotes ("debt:", "not saved (onboard):", "knowledge not written:", "kept from your answer"); save.go::saveOnboard, gather, owners; install/swap.go::createIgnore (the .gitignore lists no knowledge.yaml).
- Lines 124, 118-122: state.go::handed; next.go::knowledgeCounts; brief.go::knowledge; knowledge.go::handedTo.
- Line 141: record.go::Open copies the project rows to knowledge.md.
- Line 65: knowledge.go::stands, areas.
- Line 71 and 96: knowledge.go::Stale and keyRefusal messages; the personOnly text and the default words match.
- Lines 98-112: cli.go::runStale, runSet, runAdd; knowledge.go::staleTarget, answerRule, canSupersede, listAll.
- The keys prose (line 86 and onward) matches data/knowledge-keys.yaml. The generated table itself is not read.
- Line 131: paths.go::Marker and ask.go line 574 (opened.jsonl under .light-factory).
- Line 137 installed copy path: install.go and project.go::openStore.

ATTACHED PROGRAM OUTPUT
Only the usage lines bear on the page, and they match line 44. The other lines are "no root" refusals from an empty folder and test none of the page's sentences. Their "exit: 0" for refusals conflicts with project.go::report, which returns 1 for non-usage refusals, so I did not use the exit column.

SIDE NOTE (not a page sentence)
cli.go::parseArgs gives "free request listing takes no options" as the message for `knowledge list` with options.

SENTENCES READ: about 138 (bullets and table rows counted as one each; the generated block between the marks excluded).

NOT DONE
- No binary was run. The `--scope` acceptance and the stale-scope secret behaviour could be measured with a scratch install; not done.
- Onboarding runtime paths (item 2 above) were not executed.
- The generated key table was excluded per the non-goals.
- Style, order and missing topics were not checked.

TRAIL
Read: C:/QAFactory/forge2-repo/factory/docs/knowledge.md; <scratchpad>/DJU-reading/program-output.txt; factory/tools/knowledge/cli.go, keys.go, knowledge.go; factory/data/knowledge-keys.yaml; factory/tools/free/onboard.go, save.go, mode.go, free.go (26-47); factory/tools/free/ask.go (160-190, 265-430); brief.go (348-443); record.go (30-60); state.go (325-352, 470-550, 670-700); run.go (538-611); run_test.go (932-961); factory/craft/onboarding.md; factory/data/craft-pages.yaml (633-649); factory/cmd/factory/main.go (56-116); factory/cmd/factory/project.go (20-85); factory/tools/local/refusal.go; factory/tools/paths/paths.go (18-21, 190-231); factory/tools/install/swap.go (100-161); factory/docs/safety.md (grep); factory/docs/*.md (glob).
Searches (ripgrep, case-sensitive): "asks at most|asks once|kept from your answer|not saved \(|debt|FACTORY_MODE|night|comparison|part_onboard" over factory/; "knowledge|os.Exit|whileStopped" in factory/cmd/factory; "knowledge handed|project knowledge: unavailable|opened.jsonl|questions/|knowledge.yaml" over factory/tools; "scope is project|masks only at scope project|secret detected" over factory/tools; "gitignore" in install; "handed(s"; "Needs("; "ScopeForm|RowScope"; "emergency|factory stop" in docs/safety.md. Positive controls: the same patterns matched their own definitions and call sites.

## factory/docs/craft-pages.md (t-11200DJU)

DIGEST, task t-11200DJU (scout, page factory/docs/craft-pages.md)

VERDICT: no sentence of the page is false against the carriers named in the dispatch. Every checkable claim matched code or data. Three sentences are true but imprecise (B1 to B3 below); they are listed, not called false.

SCOPE OF THE READ: 102 numbered sentences and bullets in the hand-written text, plus 13 table rows (the two brief/copy tables and the files table). The generated page table between the generated marks was not read.

FALSE SENTENCES: none.

BORDERLINE (true in substance, wording or timing off; not called false)
- B1. Sentence: "After a page, `factory free next` tells the agent to write the checker's reply to a file and pass it with `factory free said ...`". Carrier: C:/QAFactory/forge2-repo/factory/tools/free/next.go::hand (the line "Before that, give the checker's reply: " is appended to the page's own brief when the page is handed out, for k>0, not returned, not again) and C:/QAFactory/forge2-repo/factory/tools/free/next.go::needSaid (the refusal that enforces it at the next `next`). The reply command is printed with the brief of the page it belongs to, before that page is worked, not in a print that follows the page. Wording to match the code: "When `next` hands a checker page, it also says to pass that page's reply with `factory free said ...` before the next `next`."
- B2. Sentence: "Whether they are the right pages for your request is not checked." Carrier: C:/QAFactory/forge2-repo/factory/tools/free/gates.go::testingProblems and ::heldProblems check the two tied pages (deep-look, manual-pass) for presence in both places. The sentence holds for every other page; it reads as if the tie is not checked at all.
- B3. Sentence: "the profile id is not a shipped one: 'profile ... is not shipped'". Carrier: C:/QAFactory/forge2-repo/factory/tools/host_adapter/adapter.go::registerArgs refuses a malformed id with the usage line, and ::load returns "invalid profile id" for an id failing validID. The "not shipped" message applies only to well-formed unknown ids. Not false.
Also not false but missing cases: adapter.go::active returns errTwoProfiles (not the default form) when two shipped profiles fit the session; free.go::startLocked holds a start (no copy made) when other unfinished requests exist and --new is not given.

TRUE, CHECKED (carrier in brackets)
- Action coverage: all 38 action ids of data/craft-pages.yaml appear in some page's read_when (manual cross-check; carrier data/craft-pages.yaml, pages[].read_when).
- Shipped files: 33 craft files, each with "## Outcome" and "## How checked" (grep of ^## over factory/craft). The How checked sample (craft/requirements.md) holds self-check questions for the author and critic criteria for the reviewer.
- critic_criteria and the table's review criteria are read only by tests: C:/QAFactory/forge2-repo/factory/tools/pages_check/run_test.go (renderPage, How checked generation). Runtime does not read them: the sentence "the program ... does not read them from the table" holds.
- Chat command output parts and refusals: adapter.go::register, ::commandBlock, ::chosenCommand, ::registerArgs; local/refusal.go::Usage gives "<problem>; use factory host_adapter ...". "expected --print", "is not shipped", "no command ... in this package" match. register writes nothing (positive control: the same write pattern matches 6 occurrences in tools/free).
- Record copy: free/record.go::craftFiles (pages/<id>.md for each table page; index.md with actions, titles, "Gives:" first Outcome paragraph via pagescheck::OutcomeParagraph); refusal text "free: craft page %s is unreadable; restore the trusted package" matches. free.go::startRecord calls openRecord, which calls Open; onboarding uses the same path (free/onboard.go::startRequest).
- Record folder: free/state.go::place (rec.name "free/"+id under Work); Work is .light-factory (paths/paths.go::Find; host_adapter golden output paths).
- Briefs (free/brief.go::slots, ::planner, ::executor, ::checker, ::final; free/feed.go::pageText): planner gets index and page paths only; executor gets ExecutorPages (+ the stage's page) whole and other pages by path (data/assignments.yaml, part_exec_pages); checker gets its pages one at a time (feed_first, feed_next); final gets no page text (names paths only). Onboarding: data/free-stages.yaml free_onboard page "onboarding", whole.
- Planner numbers: data/free-stages.yaml free_check groups_max 2 (up to two checkers); rows/brief.go MAX_PAGES = 3 (the brief says "About 3 pages a checker"; checkerProblems does not count pages).
- Plan checks: gates.go::checkPlan, ::pageProblems ("not in the index"), ::checkerProblems ("needs `pages`", "given to two checkers"); tie: data/free-stages.yaml first row test_page "deep-look", view_page "manual-pass"; testingProblems runs only for routes with checkers. One return: next.go and run.go::gate (giveBack once, !r.returned), then planLeft to a dead end.
- Dead end wording: data/assignments.yaml part_dead_end ("retry or stop, or say in your own words what to do differently"); run.go::deadEnd gives the question only in live mode, else "stopped".
- Refusals: next.go::needSaid "free: checker %d page %d has no reply yet; give it: ..."; next.go::writeSaid "said: checker %d page %d is not in the plan"; free/brief.go::page "brief: page %s of %s: %v" with "is missing"; feed.go::pageText "feed: page ...".
- Files kept: save.go::pathLine is the only caller of collect.Path (writes collect/paths); save.go::save sends the answer route to closeAnswer, so no path line for it (matches "leaves none"). Other paths: free/state.go and feed/brief/record writers match the table.
- No command prints or lists pages: cmd/factory has no craft/pages verb (grep craft|"page"|pages; positive control dashboard|"page"|"stop" matched 6 in the same folder). "dashboard page" is the dashboard, not craft pages.
- Not a runtime check: tests on the table vs files are in tools/pages_check/*_test.go and tools/rows/walk_check_test.go; no non-test code runs them (install/install.go and free/* do not). Install: install/install.go::Run checks the digest once; cmd/factory/project.go reads the receipt; no per-command hashing (docs/install.md says the same). swap.go replaces the installed copy.
- Program output (attached): usage lines match the page's commands (free start --request-file; free said --task --checker --page --file; host_adapter register --print [--profile] [--name] [--command]). The empty-folder "no root" lines contradict no page sentence.

NOT CHECKABLE FROM CODE (reason)
- "so that the agent doing a step has the guidance in front of it" (purpose).
- "A craft page is written testing know-how on one topic" (quality of content).
- "This page says what the program does ... and what it leaves to the agents" (meta).
- "You or your agent put the text in place; see install" (agent procedure in the host; host_adapter writes nothing, but the procedure lives in docs/install.md and START.md, which were not read in full).
- "The second holds questions for the author ... and criteria for whoever reviews it" for the 32 files not sampled (content; headings checked for all 33).

Trail
Files read: C:/QAFactory/forge2-repo/factory/docs/craft-pages.md (whole); <scratchpad>/DJU-reading/program-output.txt (whole); C:/QAFactory/forge2-repo/factory/data/craft-pages.yaml (whole); factory/data/free-stages.yaml (whole); factory/data/assignments.yaml (offsets 1-60, 118-122, 215-260, 335-360; grep for part_dead_end, part_next_led, part_cut_door, part_ask); factory/tools/free/feed.go, brief.go, gates.go, next.go, run.go, record.go (whole); factory/tools/free/free.go (offsets 100-170); factory/tools/free/save.go (offsets 113-137, 215-228, 313-317, 530-618); factory/tools/host_adapter/adapter.go (whole); factory/tools/pages_check/pages_check.go, selfcheck.go, due.go (whole); factory/tools/local/refusal.go (whole); factory/tools/install/swap.go (offsets 20-70); factory/craft/requirements.md (offsets 1-20, 117-142); all factory/craft/*.md by grep ^## (headings only).
Searches (Grep, glob *.go unless stated): "craft|Craft|craft-pages|pages/|index\.md|Outcome|How checked|unreadable|not in the plan|has no reply|is missing|feed: page|expected --print|is not shipped|no command|read_when|critic_criteria" over factory/tools; "CriticCriteria|HowChecked|OutcomeParagraph|ReadWhen|Statements|SeededSet|critic_criteria|how_checked|self_check|SelfCheck" over factory (*.go); "MAX_PAGES|STAGE_MINUTES|FreeLineUntrusted|GroupsMax|TestPage|ViewPage|Page\b" over factory/tools/rows; "craft|\"page\"|pages" over factory/cmd/factory (count 0) with positive control "dashboard|\"page\"|\"stop\"" (6); "\.Write\(|\.Create\(|os\.WriteFile|os\.Create|os\.Remove|RemoveAll|Rename\(" over factory/tools/host_adapter (0) with positive control over factory/tools/free (6); "ReadIndex\(|pages/|craft/" over factory/tools (non-test); "trust|approved|Verify|sha256|Digest" over factory/tools/install and factory (*.go); "index\.md|pages/|%\(pages\)s|part_checkers|part_exec_pages" over factory/data/assignments.yaml; multiline and -o greps on assignments.yaml for part_dead_end; Glob factory/**/* in C:/QAFactory/forge2-repo.

Not done
- ask.go and onboard.go were grepped, not read in full (ask options and the onboarding question cap do not touch the page's sentences beyond "no pick command", checked by the usage line).
- free/state.go::place was not read; Work = .light-factory was taken from paths.go::Find and host_adapter output.
- collect/pack.go, rows/walk_check_test.go, pages_check tests, and the golden files were named or grepped only.
- The 32 craft pages not sampled were checked for headings only; their content is not checked.
- docs/install.md, docs/free-request.md, START.md were grepped only.
- No binary was run; the program output was taken as attached. No tests were run: no file was edited, so no verification run is due. journal.py was not run; no accept or reject written.

## factory/docs/journal.md (t-11201DJU)

Digest, task t-11201DJU, scout, page factory/docs/journal.md (read-only; no edit, so no verification run; journal.py not run).

FALSE SENTENCES: none found. Every command, refusal text, default (7 days, 3650 max, 64-byte ticket, 200-byte words, 10 s lock wait, 100-byte line cut), status word, row kind and file path matches the code or the attached output.

TRUE BUT INCOMPLETE OR WORDED DIFFERENTLY (not false):
1. Table row path_end, "When it is written: a request ends by a stop or by saving its result". Also written by the start rollback, when openRecord fails (factory/tools/free/free.go::startRecord, PathEnd with no file) and by the answer-route close (factory/tools/free/save.go::closeAnswer). The rollback is neither a stop nor a save.
2. Line "one that fails while its record folder is being written leaves its row": true, but the same start also gets a closing path_end (free.go::startRecord), not stated.
3. Line "tells you to check that the `requests` folder is writable": code text is "check that requests in the work root is a writable folder, then rerun" (factory/tools/journal/journal.go::unwritable).
4. Row path_end, "ticket it started with": value is right (journal.go::event.Story, set from free/save.go::storyOf), but the journal field is named `story`.

SENTENCES NOT CHECKABLE FROM CODE:
- "Whether git leaves it out depends on your own ignore rules." Depends on the user's git rules. Code side: install/swap.go::createIgnore writes /factory/, /factory.*/, /install.json*, /request.md, /reply.md, /stopped.json*; no journal entry.
- "The listing can then still show the stopped request as `open`." Needs a live host session id. Code path exists (journal.go::projectRequests); runtime not measured.
- "It does not check who runs a command." Code: no caller check in journal.go; asserted, not run.

SENTENCES READ: about 90 (hand count of sentences and bullets, lines 3-129 of the page).

TRAIL:
Read: factory/docs/journal.md; scratchpad DJU-reading/program-output.txt; factory/tools/journal/{journal.go, commands.go, tickets.go, account.go}; factory/tools/local/{store.go 1-120, 350-410, 416-438, 520-590; refusal.go; caller.go}; factory/tools/free/{free.go 90-413, entry.go 1-200, mode.go, onboard.go 100-135 and 255-290, save.go 330-380 and 520-590, state.go 190-245, next.go 20-45 and 410-430}; factory/tools/collect/collect.go 255-290 and 414-430; factory/tools/install/swap.go 110-180; install/install_test.go 100-110; factory/cmd/factory/main.go 36-120; cmd/factory/project.go 30-125; factory/tools/host_adapter/adapter.go 230-260.
Grep (ripgrep, case-sensitive unless noted): "FACTORY_STORY|RemindDays|journal\.Start|journal\.GoOn|GoOn\(|PathEnd\(|..." and "journal\.lock|requests/journal|light-factory|\.gitignore|record busy|ErrBusy|func Usage|func Component|Locked\(" over factory/; "ReadOnly|stopped|no root|Marker" over cmd/factory; "remind|Remind" over factory/ (incl. data/assignments.yaml); "@|mail|email" over data/secret-patterns.yaml and (?i)mail over tools/; "net/http|tracker|jira" (-i) over tools/; "ignore" (-i) over tools/install; "printed:|func Session\(" over host_adapter; "part_ticket|part_open_request|part_remind" over data/assignments.yaml; "held|hold" over docs/free-request.md.

NOT DONE: no Go test or binary run (code read only; the attached output covers only empty-folder runs, no live journal). Journal refile/remind outside a project inferred from cmd/factory/main.go::refusedByStop plus paths.Find, not run. Lock timing and wait not run. Test files not read. Attached output shows "exit: 0" after refusal lines; the page makes no exit-code claim, not checked. Dashboard and collect pages read only as links.

## factory/docs/dashboard.md (t-11202DJU)

DIGEST t-11202DJU (scout, read-only). Page: C:/QAFactory/forge2-repo/factory/docs/dashboard.md. Repo root for carriers: C:/QAFactory/forge2-repo/. Nothing was written, no journal.py accept/reject run, no edits, so no verification run was due.

VERDICT (facts for the handoff, not an accept/reject): 1 sentence is false; 1 sentence is false in one case only (narrow). Every other sentence I could check agrees with the code. Runtime claims were not run (no Bash tier here).

FALSE
1. Section "What it is for". Verbatim: "It is one file, `.light-factory/dashboard/index.html`, below your project root."
   True instead: the program writes several files into `.light-factory/dashboard/`: `index.html`, `weeks.json`, `archive.json`, `build-error.txt`, `build.log`, and a `.gitignore` containing `*`. The page's own section "The files it keeps" lists them.
   Carriers: factory/tools/dashboard/cmd.go::placePage (index.html); factory/tools/dashboard/trends.go::keepWeeks (weeks.json); factory/tools/dashboard/archive.go::keepWords (archive.json); factory/tools/dashboard/page.go::place (.gitignore); factory/tools/dashboard/end.go::StartEnd (build.log); factory/tools/dashboard/end.go::writeBuildError (build-error.txt).

2. Section "The files it keeps", table row. Verbatim: "`build-error.txt` | why the background build failed; empty after a good one"
   False in one case: a good background build writes the file empty only when an earlier error line existed (the `old != ""` branches). With no earlier error the file is never created, so it is absent, not empty.
   Carrier: factory/cmd.go::pageEnd (tools/dashboard). Narrow; the Lead decides whether it counts.

NOT CHECKABLE FROM CODE, OR NEEDS A RUN (reason given)
- "What it is for": "ask the agent in your chat to run them": agent behaviour, not code.
- "Where the numbers come from": the attribution sentence "Work just before a request starts, or after it ends, is counted with that request when no message of yours lies between": code is factory/tools/dashboard/capture.go::label, which matches; no transcript was run.
- "How a price is counted": the `<low> to <high>` range example: code is price.go::cacheSplit and Price; not run.
- "When the page is built": a stop whose host gave no session id leaves no end and no rebuild: code matches (factory/tools/journal/journal.go::PathEnd, factory/tools/free/save.go::closeEnded); no live stop run. Environment check is outside this role's tools -- a tier with Bash is needed.
- "Warnings is not the full list of gaps" example (price cells "unmeasured" while Warnings says "Nothing unmeasured."): code matches (cmd.go::warnings does not include the money reason); needs a run with a model that has no rate.
- "If your host removes them, ... unmeasured" and the weeks.json kept-week behaviour: code matches (capture.go::readOne, trends.go::costWeeks); needs a run.
- "It is no bill", "does not stop anyone who can read your disk", and the rationale "because the files hold amounts of money": not code claims.
- Any claim about a live stop, a live background process, or a live host's files: environment check is outside this role's tools -- a tier with Bash is needed.

CHECKED TRUE, BY SECTION (carriers)
- What it is for: no script and no server: page.go::pageTemplate (CSP default-src 'none', no script element); four tabs: page.go::Page.Tabs.
- What the page shows: tab and section names and order: factory/data/dashboard.yaml rows and labels; "up to 10" tools: topTools; "waiting counted whole": wait/waitCells; "12 weeks" and "archive included": dashboard.yaml limits.trend_weeks, trends.go::window and costByWeek; cards: page.go::Build.
- Where numbers come from: host paths: factory/data/hosts/claude-code.yaml::transcript.place and children, factory/data/hosts/codex.yaml::transcript.place; "session not found": factory/tools/host_adapter/transcript.go::notOne; no-ticket rows: capture.go::rows; "no ticket since": archive.go::shownPart, shownSpans, label "no_ticket_since".
- Limits: dashboard.yaml limits: active_gap_s 120, end_build_cap_s 60, shown_closed 5, trend_weeks 12; all read in code (timelines, pageEnd, archived, window).
- Prices: TokenKinds (in, out, cache_read, cache_write, cache_write_1h) in factory/tools/journal/journal.go; per-million Compute, pick (latest on or before, else earliest), withCorrection (own rows replace a model's shipped rows, unreadable correction gives a Notes line in Warnings), rowJSON.rate (model, currency, date required), money (currency not summed, "incomplete", "unmeasured", range), server tools unpriced (price.go::Price).
- When built: background build from journal end (end.go::EndBuild callers in tools/free/save.go and state.go::closeEnded), 60 s cap, previous page kept (pageEnd), `page` does not clear the error (page.go path, no touch), build-error line under Warnings (Build's own list), `cost: see` line (tools/free/state.go, printed when stopsHere).
- Commands: usage string = cmd.go::Usage (matches the attached output line); "dashboard: built <path>" (cmd.go::sayBuilt, ShownPlace); "dashboard: not built: ...; free the folder" (cmd.go::page); "dashboard is a link or not a folder" (page.go::folderState); CheckArgs refusal text and usage (cmd.go::CheckArgs, factory/tools/local/refusal.go::Usage); `--end` form; archive/show success lines (archive.go::move, movedLine, label also_archived); "no request or ticket" (archive.go::named; journal/tickets.go::resolve returns an unknown id unchanged); archive.json refusal "mend or delete it" and no write (archive.go::keepWords); records not changed (keepWords writes only archive.json).
- What you decide: no question in the dashboard package (grep, no stdin); latest 5 per group and override by archive/show (archive.go::archived).
- Files: `.gitignore` with `*` created with the folder (page.go::place); weeks.json holds finished whole weeks (trends.go::costWeeks, whole set); "kept from" hover (dashboard.yaml labels kept_from; costWeeks tail); unreadable weeks.json not written over (keepWeeks returns when readWeeks fails).
- Stop: dashboard command has no whileStopped entry, so refused while stopped and cleared by stop --lift (factory/cmd/factory/main.go::run table row "dashboard"; factory/tools/stop/stop.go::standingText).
- Links: factory/docs/journal.md, factory/docs/collect.md and factory/README.md exist.

Attached program output: only the usage line (matches cmd.go::Usage) and the paths.go::Find "no root" text (factory/tools/paths/paths.go::Find) were exercised; nothing about the dashboard page.

COUNT: about 104 sentences, bullets and table rows read in the page (hand count from the Read output, not tool-measured).

TRAIL
Files read: C:/QAFactory/forge2-repo/factory/docs/dashboard.md; <scratchpad>/DJU-reading/program-output.txt; factory/tools/dashboard/cmd.go, page.go, archive.go, end.go, price.go, trends.go, testing.go, factory.go, capture.go (whole); factory/tools/host_adapter/transcript.go (whole); factory/data/dashboard.yaml, hosts/claude-code.yaml, hosts/codex.yaml, rates.yaml; factory/tools/paths/paths.go; factory/tools/local/refusal.go, store.go (first 120 lines); factory/tools/journal/tickets.go (95-135); factory/tools/journal/journal.go (400-440); factory/tools/free/save.go (340-390, 550-585); factory/tools/free/state.go (236-260, 360-390); factory/cmd/factory/main.go (56-115); factory/cmd/factory/project.go (1-45).
Globs: factory/tools/dashboard/**, factory/tools/host_adapter/**, factory/data/**.
Content searches (output_mode content or files_with_matches, non-test .go unless stated): "no request journal|session not found|no rate for|cost: see|kept from|ListenAndServe|net/http|stop --lift|EndBuild\(|dashboard\.Start" over factory; "cost: see|whileStopped|dashboard" over factory/cmd/factory; "cost: see|ShownPlace|EndBuild" over factory; "session not found|file absent|Package:|journal\.jsonl" over factory; "TokenKinds\s*=|func ResolveTicket|func PathEnd|Work\s+string|Package\s+string|Project\s+string|func Usage" over factory/tools; "closeEnded\(|endedFirst\(|closeAnswer\(\)|func PathEnd|no session id" over factory/tools; "os\.Exit|ExitCode|func run\(" over factory/cmd/factory; "os\.Stdin" over factory (positive control: matched tools/knowledge/cli.go) and over factory/tools/dashboard (negative, no match); "func stopsHere" over factory/tools/free; "factory/bin|\.light-factory/" over factory/README.md.

NOT DONE
- No command was run: this role has no Bash tool, so no `factory dashboard` build, no journal or stop state, no host session files were measured. Every runtime sentence is listed above, not judged.
- Not read: factory/tools/dashboard/blocks.go (the bodies of the findings and needs blocks behind the Factory tab sentences; I checked only that factory.go calls collect.Findings(b.s) without an archive filter), numbers.go (number formatting), factory/tools/collect (Findings body), factory/tools/install (layout of `.light-factory/factory`; only README.md and cmd/factory/main.go::packageRoot were read), knowledge redaction, and the test files beyond the grep hits.

snag: the attached program output shows exit 0 after refusals, but factory/cmd/factory/project.go::report returns 1 or 2 -> exit codes cannot be read from the attached output -> check the capture wrapper before any exit code is cited.

## factory/docs/collect.md (t-11203DJU)

DIGEST t-11203DJU: factory/docs/collect.md against the Go code and the attached output

FALSE OR NARROWED (1)
- Sentence (docs/collect.md, section "What is cleaned", item 2 paragraph): "A name of up to four characters can stay where it is part of a path or of a longer word: for the user `zq`, `/opt/zq/x` changes while `zq/x` and `zq` in a sentence stay, and `anna` stays in `annasmith`."
- Verdict: true for ASCII names only. Carrier: factory/tools/collect/hide.go::nameRule. The boundary applies only when `len(name) <= 4 && utf8.RuneCountInString(name) == len(name)`, so a 3-4 character name in another script (Cyrillic, for example) gets no boundary and is replaced inside longer words, like a 5+ character name. A 1-character name, or a 2-character non-CJK name, is path-only (hide.go::pathOnly). The `zq`, `anna`, `annasmith` examples hold. The 'can stay where it is part of a path' wording is true only for a path with no leading separator (`zq/x`), since the before-group of nameRule is `[/\\~]|%2f|%5c|%7e` for path-only names.

NOTES, NOT FALSE
- Refusal lines (table, words; and "the finding file ..."): the code (factory/tools/local/package_data.go::ReadText) has no backticks around `<path>` and `<cause>`; the words match otherwise.
- All command forms, flags and refusal texts match: collect.go::Usage and ::parse (message "collect takes words --file <file>, finding with --file <file>, or pack"); stop.go::standingText names `factory stop --lift`; cmd/factory/main.go::commands gives collect no whileStopped, so it is refused under a stop.
- Kinds, gaps, 40-character cut (collect.go::cut), 1 MiB (collect.go::maxInput), `not_said`, the 20-line print cap (pack.go::print), the pack name `<time>-<n>-<project>.json` (pack.go::pack), `project.txt` text (pack.go::projectNumber), `.gitignore` rule (collect.go::ignore) all match.
- The `pack` fields (packFile, packFinding, packPath, packDoubt, packReturn, RequestRow) match the "What the file holds" table; findings and paths carry no request id or ticket.
- Free-request writes: paths via save.go::saveFile/pathLine and onboarding saveOnboard; no path on the answer route (save.go::save calls closeAnswer); doubt via run.go::doubt; return via run.go::giveBack. Checked.
- qa-collect instructions match factory/data/craft-pages.yaml, more_commands entry `qa-collect` (text steps 1-8). The chat answers `answered`/`declined`/`not_asked` (craft-pages.yaml, text step 4).
- Hosts: factory/data/hosts/claude-code.yaml `~/.claude/projects/*/{session}.jsonl`, codex.yaml `~/.codex/sessions/...` match the page.

NOT CHECKABLE FROM CODE OR OUTPUT
- "In a trial, requests run outside a chat, with no session id, were marked as unmeasured." Historical trial; no record in factory/. Code has an "end unknown: no session id" label (dashboard/capture.go), which is a different thing.
- "In a trial, the name of a made-up person and company went into the file as written." Historical trial.
- "A request can be priced only when the program finds the session file ... " Gap words exist (numbers.go::requestGaps, price.go::Compute); the session-file lookup in dashboard/capture.go was not read in full, so the detail is open.
- "A project with no git has no such effect, and another version control system does not read this file." Git and other-VCS behaviour; environment check needs a tier with Bash.
- `factory host_adapter register --print --command qa-collect` without --profile: the code takes the active profile (adapter.go::register, active(s)); what the live session yields is an environment question.

COUNT
- About 150 sentences, bullets and table rows read (estimate, not verified; counting carrier: manual reading of factory/docs/collect.md, one per sentence, bullet and table row).

Default numbers (40, 1 MiB, 20 lines, 64 lines in `.gitignore` read, 10 s lock) are set in Go code, not in factory/data; all match.

VERIFICATION RUN
- None: no file was edited and this role has no Bash tool, so no test or build was run; the findings come from reading code only.

TRAIL
- Read: factory/docs/collect.md; <scratchpad>/DJU-reading/program-output.txt; factory/tools/collect/collect.go, hide.go, pack.go, collect_test.go (1-200); factory/tools/local/store.go, refusal.go, options.go, package_data.go (1-60); factory/cmd/factory/main.go, project.go (56-124); factory/tools/stop/stop.go (grep); factory/tools/journal/tickets.go (1-60); factory/tools/changes/changes.go (60-110); factory/tools/dashboard/numbers.go, page.go (280-305), factory.go (205-235); factory/tools/free/save.go (120-240, 530-640), run.go (170-190, 600-640); factory/tools/host_adapter/adapter.go (328-395); factory/data/hosts/claude-code.yaml, codex.yaml; factory/data/craft-pages.yaml (14-35); factory/data/assignments.yaml (7, 97); factory/START.md (37); factory/tools/free/gates.go (grep).
- Globs: factory/tools/collect/**, factory/cmd/factory/**, factory/data/**, factory/tools/local/*.go, factory/tools/stop/*.go, factory/docs/*.md.
- Greps: "collect|qa-collect|--command|stop" in cmd/factory; "qa-collect|collect words|collect finding|collect pack|not_asked|declined" in factory; "journal\.jsonl|stages\.jsonl|plan\.json|rates\.yaml|\.claude|\.codex|sessions" in tools; "func Requests|UserHomeDir|claude|codex" in dashboard; "collect\.(Path|Doubt|Return|Findings)\(" and "pathLine\(|\.doubt\(\)|giveBack\(" in tools/free; "(fault|finding|collect)" in START.md, RULES.md, assignments.yaml; "EvalSymlinks|Chdir" in factory; "--command|--print|profile" in host_adapter; "factory_findings|fault note|collect/findings" in factory.

NOT DONE
- Not read in full: dashboard/capture.go (session-file lookup and price gaps), free/gates.go, secret-patterns.yaml content, factory/RULES.md beyond grep, factory/data/rates.yaml, tools/changes git() error path, free/run.go plan gate around line 150-190 (only the doubt call site), and the remaining dashboard files.
- Not run: no test or build run (no Bash tool).
- Not checked live: whether a project's `.gitignore` or session files exist; no live-state claim was made.

## factory/docs/safety.md (t-11204DJU)

DIGEST t-11204DJU (scout, page C:/QAFactory/forge2-repo/factory/docs/safety.md). All carriers are under C:/QAFactory/forge2-repo/.

VERDICT (for the Lead; I did not run journal.py and did not accept or reject): one sentence is false (F1), one is overstated (F2), no other false sentence found. Accept or reject is left to you.

FALSE
F1. Section "What it is for", verbatim: "The program acts only through its own commands. Besides the files handed to them, they read the factory's records, what git says has changed and, for the dashboard, the session files of your agent application."
True instead: the list is incomplete. The code also reads:
- installed package data: factory/tools/local/package_data.go::PackageData, called from factory/tools/secret_rows/secret_rows.go::readTable, factory/tools/knowledge/keys.go::loadTable, and host profiles via factory/tools/host_adapter/adapter.go::collectIDs;
- the bytes of changed files, streamed through sha256: factory/tools/changes/changes.go::hash, called from ::Take and ::Since;
- file names under the project root, up to 10000 entries: factory/tools/opened/match.go::Count, called from factory/tools/free/ask.go::banPart;
- existence of any found: place, including one outside the project: factory/tools/knowledge/knowledge.go::PlaceProblem (os.Stat).
The dashboard clause is true: only factory/tools/dashboard/capture.go reads transcripts (hostadapter.Transcripts, ReadTranscript). The session id comes from an environment variable (factory/tools/host_adapter/adapter.go::Session), not a file.

OVERSTATED
F2. Section "What you decide", verbatim: "The stop is yours to set and lift; the program asks nothing about it. Two other points protect your repository, and in the default mode the program stops for your answer at both."
- Permission to write: enforced only after an agent asks. The ask is text (factory/data/assignments.yaml kinds part_ask and ban_question). The program records the question (factory/tools/free/ask.go::ask, ::banPart) and parks the stage at its end (ask.go::asked, ::park) in mode "live" (factory/tools/free/mode.go::modeWord, default "live"). No write is blocked. The page's own last section says so, so the sentence reads stronger than the code.
- Changed files: enforced in code (factory/tools/free/changes.go::changes, ::exitChanges, then the same park).

NUANCE (true, narrower)
- Section "Your own patterns": "If a stored pattern is broken ... commands that open the project's records are refused". True for a pattern that cites an answer (factory/tools/knowledge/knowledge.go::JoinSecretPatterns fails openStore for every project command). A hand edit that drops the answer citation fails the read instead (keys.go::checkSet, fileDoor): the program warns and falls back (factory/cmd/factory/project.go::prepare), and record commands refuse. The outcome matches the page.
- Attached program output: every exit line reads "exit: 0", including "factory stop" with no root. The code returns 1 for that (project.go::report; the no-root error has no ExitCode). The output's exit column is therefore not the program's exit status. The page's "fails" holds per code.

CHECKED TRUE (enforced unless marked)
- Stop text, set, already-stands, not-written refusal, lift, folder/link/unreadable rules, no lift identity check: factory/tools/stop/stop.go::set, ::lift, ::unflag, ::fullFolder, ::whoAndWhen, ::Standing. Texts match the page verbatim.
- Refused and allowed commands under stop: factory/cmd/factory/main.go::refusedByStop, ::commands (whileStopped: version, install, stop always; journal.ReadOnly = tickets; free.ReadOnly = status); usage check before the stop check (main.go::run).
- "Wrong use", exit 2: factory/tools/local/refusal.go::Usage, ::ExitCode; factory/tools/local/options.go::Options.
- Secret table: factory/data/secret-patterns.yaml; factory/tools/secret_rows/secret_rows.go::compileRow (path_glob rows compile to no rule, so ".env" masks nothing), ::extensions, ::isRef (${NAME} spared), ::LoadWithPatterns; decode.go::appendEncoded (percent and backslash decoded, base64 not decoded). Text-only: none.
- Knowledge "set secret_patterns": factory/tools/knowledge/knowledge.go::set, ::keyRefusal, ::patternRefusal, ::answerCited, ::answerRule (command line cannot change or remove an answer row); secret_rows.go::compilePattern (RE2, empty match refused); knowledge.go::JoinSecretPatterns (adds to shipped table, does not replace).
- Refusal table: free/free.go::start (s.Check before the write, message exact); knowledge.go::valid (add and set, message exact); collect/collect.go::finding, ::words, ::clean, ::mask (masked, removal line); free/free.go::answerAt (resume words Redacted); free/next.go::said path and feed.go::writeReply (said --file stored as given); feed.go::writeSaid (checker stored as given); ask.go::writeQuestion (stored as given); ask.go::askText and ::replyPart and free/state.go (printed through knowledge.Redacted, "<secret>").
- Onboarding mark: free/onboard.go::startRequest; knowledge.go::Onboarded (file moved aside, so the next ordinary request is refused).
- opened.jsonl: factory/tools/opened/opened.go::Read (unusable lines skipped, so deleting a line lifts an allow); free/ask.go::openPlace.
- Changed files, keep or undo, no undo, no git means a debt row: free/changes.go::exitChanges; factory/tools/changes/changes.go::list, ::Take. No reset, checkout, restore or clean in factory/tools.
- .gitignore: factory/tools/install/swap.go::ignoreFile, ::createIgnore (lists /factory/, /factory.*/, /install.json*, /request.md, /reply.md, /stopped.json*), ::hasGit.
- No hook installed: factory/tools/host_adapter/adapter.go::register is print-only; no settings write (grep).
- Stop does not end a process: no kill or signal code; only factory/tools/dashboard/end.go starts a process.

NOT CHECKABLE (reason given)
- "A pattern finds what it describes and nothing more." Vague, no carrier either way.
- "To halt the agent at once, stop it in the application that runs it." Advice about the harness, outside the code.
- "If you pasted a real secret into a reply, remove it from those files and change the secret." Advice.
- "Files that agents write are not cleaned either." Absence claim; the grep found no removal under factory/tools/free except the lock release (factory/tools/local/store.go::releaseLock). Not an exhaustive search.

COUNT: 98 units (sentences, bullets, table rows and code blocks, each counted as one). Hand count per section; no tool.

TRAIL
Read: C:/QAFactory/forge2-repo/factory/docs/safety.md; <scratchpad>/DJU-reading/program-output.txt (whole, 39 lines); factory/tools/stop/stop.go; factory/cmd/factory/main.go; factory/cmd/factory/project.go; factory/tools/paths/paths.go; factory/tools/local/refusal.go; factory/tools/local/store.go; factory/tools/local/options.go; factory/data/secret-patterns.yaml; factory/tools/secret_rows/secret_rows.go; factory/tools/secret_rows/decode.go; factory/tools/knowledge/patterns.go; factory/tools/knowledge/cli.go; factory/tools/knowledge/knowledge.go; factory/tools/knowledge/keys.go; factory/data/knowledge-keys.yaml; factory/tools/free/ask.go; factory/tools/free/changes.go; factory/tools/free/mode.go; factory/tools/free/readonly.go; factory/tools/free/free.go (start, status, said); factory/tools/free/next.go (readReply, said); factory/tools/free/feed.go (replyProblem, writeReply, writeSaid); factory/tools/free/onboard.go (startRequest); factory/tools/opened/opened.go; factory/tools/opened/match.go; factory/tools/changes/changes.go; factory/tools/collect/collect.go (finding, words, mask, clean, Return); factory/tools/install/swap.go; factory/tools/host_adapter/adapter.go (Session, collectIDs, register); factory/data/assignments.yaml (part_ask, ban_question, changes_question, part_ask_led, part_answer); factory/data/hosts/claude-code.yaml.
Grep only (not read in full): factory/tools/free/ceiling.go; factory/tools/free/gates.go; factory/tools/free/state.go; factory/tools/journal/commands.go; factory/tools/host_adapter/transcript.go; factory/tools/dashboard/capture.go; factory/tools/dashboard/end.go; factory/craft/*.md (grep for ask-before-write text).
Searches (ripgrep, factory/ or the named subtree, non-test files unless noted): "stop" (-i) in factory/cmd/factory; "\.Check\(|RedactText\(|Redacted\(|secret detected|mail address|removed" in factory/tools; "ban_question|part_ask|changes_question|opened\.jsonl|allow" in factory; "ban_question|part_ask_led|changes_question|\"part_ask\"" in factory/data/assignments.yaml; "sayStopped\(|func status\(" and "knowledge\.Onboarded\(" in factory/tools/free; "settings\.json|\.claude/settings|PreToolUse|hook" (-i) in factory; "hostadapter\.Transcripts\(|ReadTranscript\(" in factory; "gitignore" (-i) in factory and factory/tools/install; "path_glob|base64" (-i) and "func writeSaid|func Unavailable" in factory; "exec\.Command|os\.Remove|Process|Kill|checkout|\"reset\"|\"restore\"|\"clean\"" in factory/tools; "func saidFile|checks/%d" in factory/tools/free; "ReadOnly" in factory/tools/journal; "ban|write|test file|glob" in gates.go and "refus|stop|ask|ban|write" in ceiling.go; "register|--print|Create\(|Write\(" in factory/tools/host_adapter/adapter.go.
Positive controls: the same patterns returned hits for their own words (exec.Command in changes.go and dashboard/end.go; "hook" in README and START.md; base64 in local/store.go), so the empty results for settings writes, reset/checkout and kill code are real absences, not a miscalled tool.

NOT DONE
- No Go test or binary run. I made no edit, so no verification run is due. The stop and install claims rest on reading code and on test names (cmd/factory/project_test.go::TestStopHoldsEveryCommand, ::TestInstallSaysTheStop), not on running them.
- Ceiling and gates (free/ceiling.go, free/gates.go): no page sentence names ceilings or gates; grep only.
- factory/tools/install/install.go Run body, free/state.go listOpen, the journal tickets handler: not read in full.
- The craft pages were searched, not read. README, START.md and RULES.md were used only as comparison and positive control, not as truth.
- The "free status still runs with unreadable knowledge.yaml" claim is traced through prepare and JoinSecretPatterns, not executed.

snag: the attached program output records exit 0 for failing commands, so its capture cannot evidence exit codes -> re-capture with the program's own exit status, not through a wrapper that masks it.
