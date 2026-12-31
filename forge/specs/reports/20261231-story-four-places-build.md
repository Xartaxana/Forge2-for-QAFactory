# Build report: t-11808CWD, L-767CWD (sections 1 to 4; section 5 not built)

Commit 9421896e3 on w/t-11808CWD (C:/QAFactory/forge2-wt/t-11808CWD), not pushed.

## dispatch check: clean
1. Claims: every anchor stands once in its row or page -- holds (the edit script asserted it). "golden and amend rows change" -- golden.json and amend-rows.txt did not change: golden holds no story row and no part_ask text (0 hits; control "request" 251), amend-rows.txt is a list of row ids. story_report may revise a delivery row -- holds (record-schema.yaml steps).
2. Fit: fit. A case row with an empty reason: the dispatch's `otherwise:` settles it.
3. Outside owns: none.
4. Mechanism paths: `mechanism:` not printed in the dispatch; `mechanism_paths` prints factory/data/assignments.yaml (MECH), commit 9421896e3.

## Plan
- 1a DONE: trace.go, trace_test.go.
- 1b, 1c, 1d DONE: assignments.yaml, requirements.md.
- 2 DONE: assignments.yaml (part_ask), questions-to-person.md.
- 3a, 3b DONE: assignments.yaml.
- 4a to 4f DONE: automate.md, test-code.md, assignments.yaml.
- Docs DONE: story.md, free-request.md. craft-pages.md lists only titles: unchanged.
- 5 NOT DONE (non-goal).

## Effect, check, unproven
- Effect: `load --chain` says each reason for no case once; the story's texts carry sections 1 to 4.
- Least refuting check: `go -C factory test -count=1 -run Chain ./tools/record`.
- Unproven: what agents do with the texts; only the next story run shows it.

## Verification (after the last edit)
- `go -C factory test -count=1 ./tools/record ./tools/rows ./tools/pages_check`: ok ok ok, rc 0.
- `-run "Brief|Return" ./tools/free`: ok. `-run Record ./cmd/factory`: ok.
- universality.py rc 0, no text refused. cognitive 0, cyclomatic 0, staticcheck 0 findings.
- `ci.py --local --head HEAD`: rc 0; tail "not built: 0". dead, crap, errcheck, clone, race, windows run on CI.
- Red-before: with trace.go of HEAD, TestChain and TestChainNoCase failed (old print `case: no steps`, no reason line); restored by byte copy, cmp equal.

## Numbers
Code lines 40 added, 5 removed (nonblank, ROLES.md count) against estimate 14: the collector of reasons, the numbering and their comments. Test lines 34 added against 43 code lines added (numstat).

## RULES.md by heading
- Minimal code: one collector over the existing `once`; no gate or count.
- Contracts between code and roles: every order has a command (delivery is writable by story_test and story_report).
- Universality: every new place is a default with the person's word over it; no list is closed.
- One action: twins walked, the same rule in briefs, pages, critic, docs.
- Continuity: the `evidence` delivery row is read by storyPlan; the chain print has no parser in code.
- Writing factory code: stdlib only. NOT MET: factory text added to a role's start load removes none (part_ask, story_plan, critic grow); no threshold is set (discipline).
- Text shown to a person: no new question; the print's new lines carry no ids.
Invariants: no AR line beyond these; no gate changed.

## Choices (otherwise)
- Case row with no path and an empty reason -> as before, no blank reason line.
- Reasons differing only in spaces or line breaks -> one reason.
- Unknown delivery word -> kept, no code.

## siblings
Other statements of the same rules that would differ: 0 outside the edited files. Read and consistent: event-driven.md (bare sleep is a finding), test-code.md "Wait for an observable event", questions-to-person.md two criteria and craft-pages.yaml one, report.md line on the list of what was checked (allows a named file). Told, not changed: record-schema.yaml `delivery.doc` "which result" lists six known words and does not mention `evidence` (spec E5 keeps it).

similar: `grep "reason %d|, reason |no case" factory/{tools,cmd}` -> only trace.go and story_gate.go:171; `grep "once(|Compact(" tools/record` (control) -> once reused; story_gate.go differs: it asks for a missing case, prints no reasons.
friction: `load --chain` -- same call, no new refusal; report words not measured: needs a story run.
carry: skipped -- no old rule is carried.
Read beyond the given: record-schema.yaml, craft pages report.md, forge/TESTING.md, siblings.md, brief_test.go.
Scratch: /tmp/*.py, /tmp/msg.txt outside the tree; no process left running.
