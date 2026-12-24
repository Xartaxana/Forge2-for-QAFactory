# Draft: texts of five rule changes (t-10913EVD, designer, 24.12.2026)

Brief: `forge/specs/20261224-rule-texts-brief.md`. Records: L-626EVD, L-627EVD, L-629EVD, L-630EVD, L-631EVD (first line of the file only).
Память: `memory.py find` is unavailable in this cloud session (no archive folder); searched instead: `forge/owner-words.yaml`, records D-90EVD, W-749EVD to W-754EVD, W-188.
designer: this draft. manifest-skip: none.

## 1. How to apply

- Each block: the file and item stand in its heading; `OLD:` and `NEW:` each hold their text on one line, from after the one space to the line end.
- `<NL>` in a NEW text stands for one newline (blocks 29 and 38 only); no other character is encoded.
- Every OLD was matched once in its file by Grep (section 8); no OLD overlaps another, none holds a `carry:`, `rows:` or pointer-only case note.
- Order: L-628EVD lands first (`rules_coordinator` has 8 bytes of room now). Block 01 lands together with or after the code of L-631EVD, never before: until then the sentence would be false.
- Invariants: the four pieces of `dispatch.py::SPEC_RULES` are untouched (no block enters those two bullets); no rule is dropped (W-188); no new duty beyond the five items.
- variety: none -- forge rule texts only, nothing in `factory/`.
- Direction of error (item 1): when it is unclear whether a check covers every named edge, the critic is owed.
- Owner of the reworded check: judgment (the Lead accepts, the calibration reads from outside); no code gate is added.
- Mark forms: (a) discipline with a detector, (b) discipline with no detector, (c) the tool exists, (d) a leak seen, a tool debt.

## 2. Blocks: forge/COORDINATOR.md

### 01 forge/COORDINATOR.md, item 5
OLD: Read at every session start by the Lead and the Architect.
NEW: Read at every session start by the Lead and the Architect up to its last section, Dispatch form, which `dispatch.py new` prints at the move.
Why: the reading border, named by heading and not by line; the rest of the paragraph stands.

### 02 forge/COORDINATOR.md, item 1 (first Acceptance bullet)
OLD: A builder accept with no critic input under its task was self-certification.
NEW: A builder accept with no critic input under its task, where no check named by the dispatcher covers every named edge, was self-certification.
Why: without it the bullet forbids what D-90EVD allows; the tier-above half of the bullet is unchanged.

### 03 forge/COORDINATOR.md, item 3, mark 1 (b)
OLD: (detector: records opened vs closed by a session's rounds, read at calibration; tool: none yet)
NEW: (discipline; no detector: records opened vs closed by a session's rounds are read by no calibration row)
Why: forge/calibration.md has no such row; the text promised a reading that does not happen (fork 3).

### 04 forge/COORDINATOR.md, item 3, mark 2 (b)
OLD: verbatim to a file under the specs folder (tool: none yet)
NEW: verbatim to a file under the specs folder (discipline; no detector)
Why: calibration row K11 reads the spot check, not whether the message was saved.

### 05 forge/COORDINATOR.md, item 1 (the bullet of the line count)
OLD: A diff over about 100 lines, one touching a schema, money or a core, and a plan that forks or carries a schema or money change (a plan or recon deliverable that will serve as the spec for more than about 30 minutes of work) get an independent critic review before acceptance; the builder's own run is the first filter, not a substitute; a skip is a written note with its reason, allowed only to an acceptor above the executor's tier.
NEW: An independent critic review before acceptance is owed where acceptance needs judgment: a plan or spec (a plan or recon deliverable that will serve as the spec for more than about 30 minutes of work), a rule or role text, a design choice, code whose named edges are not each exercised by a deterministic check the dispatcher named in the dispatch (the DoD command with its expected values, control values, an existing suite, a validator); and always for a schema, money or a core. Where such a check covers every named edge, the witness run is the acceptance; a test the builder wrote in the same diff is not that check; the line count of a diff is no criterion; the builder's own run is the first filter, not a substitute; a skip is a written note with its reason, allowed only to an acceptor above the executor's tier.
Why: the text of D-90EVD; the 30-minute floor for plans is kept from the old sentence (fork 1).

### 06 forge/COORDINATOR.md, item 1 and item 3, mark 3 (c)
OLD: for acceptances with no witness (it reads B18's stored witness; the read itself: tool: none yet) or critic input, that same reading sums the window's small commits (each under the roughly 100-line critic threshold) by topic, and a topic whose sum passes the threshold owes the critic entry or the written skip like one diff of that size;
NEW: for acceptances with no witness (it reads B18's stored witness; tool: `measure/tools/calibration.py`) or no critic input where it was owed, that same reading sums by topic the window's commits accepted with no critic input, and a topic whose sum, read as one diff, needs judgment owes the critic entry or the written skip;
Why: with no threshold left, the sum is judged by the same question as one diff, not by a size (fork 2); `calibration.py`, part `journal`, prints accepts with no witness and with no critic.

### 07 forge/COORDINATOR.md, item 3, mark 4 (the promise)
OLD: A counter measures the fix diff against that base: border 0 means
NEW: The Lead counts the fix diff against that base: border 0 means
Why: no code counts it; calibration row K8 names the Lead by hand as the first catcher.

### 08 forge/COORDINATOR.md, item 3, mark 4 (a)
OLD: or unmatched or tier`. (tool: none yet)
NEW: or unmatched or tier`. (discipline; detector: calibration rows K6, K8)
Why: K6 reads the missing `reviewed:`, K8 reads new logic behind `fixes checked by Lead`; `calibration.py` prints both counts.

### 09 forge/COORDINATOR.md, item 3, mark 5 (a)
OLD: - Ranks are read from a delegation config by code. (tool: none yet)
NEW: - Ranks are read from a delegation config, the active host's bindings, by the session; no code reads them. (discipline; detector: calibration check 5)
Why: no tool or hook holds a rank or a binding reader; the sentence promised code.

### 10 forge/COORDINATOR.md, item 3, mark 6 (a)
OLD: before the result counts as that tier's word. (tool: none yet)
NEW: before the result counts as that tier's word. (discipline; detector: calibration check 4)
Why: check 4 reads this very failure; `calibration.py`, part `transcripts`, prints requests by role and model.

### 11 forge/COORDINATOR.md, item 3, mark 7 (c)
OLD: with window coverage by matched line pairs. (tool: none yet)
NEW: with window coverage by matched line pairs. (calibration check 5; tool: `measure/tools/calibration.py` prints the models, the pairs are matched by hand)
Why: row 5 names that tool; it has no pair matching.

### 12 forge/COORDINATOR.md, item 3, mark 8 (a)
OLD: line `architect: <reason>` (tool: none yet)
NEW: line `architect: <reason>` (discipline; detector: calibration check 3)
Why: `calibration.py`, part `rejects`, prints second rejects with no `escalated` next.

### 13 forge/COORDINATOR.md, item 3, mark 9 (b)
OLD: (counted by code, tool: none yet; the Lead drafting it anyway
NEW: (counted by the Lead: discipline; no detector; the Lead drafting it anyway
Why: no code counts items or files; `calibration.py` counts only the skips somebody wrote.

### 14 forge/COORDINATOR.md, item 3, mark 10 (b)
OLD: (detector: Lead-class journal lines under the Architect's model, read at calibration; tool: none yet)
NEW: (discipline; no detector: Lead-class journal lines under the Architect's model are read by no calibration row)
Why: check 5 says outright that an Architect chain doing Lead work is not its failure (fork 3).

### 15 forge/COORDINATOR.md, item 3, mark 11 (c)
OLD: (tool: ahead/behind print, none yet)
NEW: (tool: `session_start.py`, its `main:` line)
Why: `session_start.py::main_sync` prints ahead and behind of origin/main.

### 16 forge/COORDINATOR.md, item 3, mark 12 (a)
OLD: a test checks that role carriers have one owner and a calibration check covers the rest (tool: none yet)
NEW: no test checks that role carriers have one owner: a calibration check covers it (discipline; detector: calibration check 33(h))
Why: no such test was found; 33(h) samples rules restated outside their home (reading 3 found eight).

### 17 forge/COORDINATOR.md, item 3, mark 13 (c, and a for `basis`)
OLD: stores the class as the reject's `cause` field; none yet for attempt, basis and node; `journal.py` checks the agent prefix)
NEW: stores the class as the reject's `cause` field, the dispatch hook writes `node`; attempt is counted by `journal.py rejects <task>`; basis is discipline; detector: calibration check 6; `journal.py` checks the agent prefix)
Why: `journal.py::NODE_RE` names the hook as the writer; `rejects` prints every reject of the task; check 6 reads the acceptor's tier and the queued notes.

### 18 forge/COORDINATOR.md, item 3, mark 14 (c, and b for the open task)
OLD: on a closed task it is forbidden. (tool: none yet)
NEW: on a closed task it is forbidden. (tool: `journal.py` refuses a closed or never prepared task; the open-task cases: discipline; no detector)
Why: `journal.py::vet_launch` refuses both and passes any dispatch on an open task.

### 19 forge/COORDINATOR.md, item 3, mark 15 (a)
OLD: the rank check: tool: none yet)
NEW: the rank check: discipline; detector: calibration check 6)
Why: check 6 compares the acceptor's tier with the executor's, by hand.

### 20 forge/COORDINATOR.md, item 3, mark 16 (c)
OLD: (tool: none yet for these checks in `journal.py`)
NEW: (tool: `journal.py` stamps `ts` itself under the lock, only appends, and refuses a malformed field or an unprepared id)
Why: read in `journal.py::write`, `vet_fields`, `vet_launch`; `ts` is never an input, so there is nothing to validate but a clock set back (not checked).

### 21 forge/COORDINATOR.md, item 3, mark 17 (b)
OLD: (tool: none yet for a line not written by journal.py)
NEW: (`journal.py` writes no other form; a line written past it: discipline; no detector)
Why: `journal.py::load` takes any text as `ts` and sorts by it, with no warning.

### 22 forge/COORDINATOR.md, item 3, mark 18 (a)
OLD: found by a recognition audit at calibration. (tool: none yet)
NEW: found by a recognition audit at calibration. (discipline; detector: calibration check 8)
Why: check 8 holds the recognition audit.

### 23 forge/COORDINATOR.md, item 3, mark 19 (a, with the promise)
OLD: a tier below the Lead binding is refused with a queue-to-Lead instruction, and calibration reconciles the tier lines against transcripts. (tool: none yet: a commit-msg gate, B16)
NEW: a tier below the Lead binding is queued to the Lead and reaches main only by the Lead's merge, and calibration reconciles the tier lines against transcripts. (discipline; detector: calibration check 8)
Why: no commit-msg hook exists (`forge/hooks/git/` holds pre-commit and pre-push), nothing refuses; `calibration.py`, part `git`, lists commits with no axis or tier line.

### 24 forge/COORDINATOR.md, item 3, mark 20 (a)
OLD: `factory_code` is measured, no ceiling (W-389). (tool: none yet)
NEW: `factory_code` is measured, no ceiling (W-389). (discipline; detector: the builder's report line, lines written against `estimate:`)
Why: .claude/agents/builder.md makes the builder print both numbers side by side.

### 25 forge/COORDINATOR.md, item 3, mark 21 (b)
OLD: so parallel writers never edit one file. (tool: none yet)
NEW: so parallel writers never edit one file. (discipline; no detector)
Why: the factory keeps no CHANGELOG yet, so nothing reads it.

### 26 forge/COORDINATOR.md, item 3, mark 22 (c, with the promise)
OLD: A gate refuses a dispatch without the header lines and names what is missing (tool: none yet: `dispatch.py` is a called tool, no hook runs it on a dispatch); until that hook exists the header check is the Lead's discipline before sending;
NEW: `dispatch.py new` refuses a header with a missing line, names it and issues no id; no hook holds the launch itself, so launching only an issued header is the Lead's discipline before sending; detector: the dispatch hook's `dispatch line NOT written`;
Why: `dispatch.py::check` and `::prepared` do refuse; `journal.py` takes no dispatch of an unprepared id, and the hook then says so.

### 27 forge/COORDINATOR.md, item 3, mark 23 (b)
OLD: (manifest-skip: tool: none yet)
NEW: (discipline; no detector)
Why: no file of forge/tools or forge/hooks names `manifest-skip`.

### 28 forge/COORDINATOR.md, item 3, mark 24 (c, and b for the rest; with the promise)
OLD: in the role's folder, and a gate refuses otherwise. (tool: none yet)
NEW: in the role's folder. (tool: `dispatch.py new` refuses a header with no `handoff:` and a designer's with no `unknowns:`; `designer:`, `facts:` and the form of the path: discipline; no detector)
Why: `dispatch.py::problems` and `::unknowns_problems` check those two; `designer` and `facts` are no header names of it.

### 29 forge/COORDINATOR.md, item 2 (new bullet in Cost of a mechanism)
OLD: - A mechanism's commit enumerates the axes of
NEW: - A lesson is written where it is cheapest to meet, in this order: the tool's own refusal or hint text; a test; a section a tool prints at the moment of the move; a line in a start file only when every session needs it, or in the role's own file when no tool stands on the path. The level is the one Fix the class names, the time is the same round (No tails); an owner's word goes to `forge/owner-words.yaml` in any case.<NL>- A mechanism's commit enumerates the axes of
Why: L-629EVD; the ladder chooses the form, Fix the class still chooses the level and No tails the time, so the three do not contradict.

## 3. Blocks: CLAUDE.md

### 30 CLAUDE.md, item 3 (the legend)
OLD: marks a command whose card is not built yet.
NEW: marks a command whose card is not built yet; `discipline` marks a rule no code holds, `detector:` what shows its breach, `no detector` that nothing does.
Why: forge/COORDINATOR.md refers here for the legend.

### 31 CLAUDE.md, item 3, mark 25 (c)
OLD: detector: the share of one-call turns, read at calibration; tool: none yet)
NEW: detector: the share of one-call turns, calibration check 18(e))
Why: the row exists and `calibration.py`, part `transcripts`, prints the share by role.

### 32 CLAUDE.md, item 3, mark 26 (b, with the promise)
OLD: (an Edit/Write of a journal draws a warning, never a refusal: owner's word 24.11.2026; tool: none yet)
NEW: (an Edit/Write of a journal is never refused: owner's word 24.11.2026, and no hook warns of it yet: discipline; no detector)
Why: no hook watches a write of the journal; the owner's word stands and the warning is no longer told as a fact.

### 33 CLAUDE.md, item 3, mark 27 (c, and b outside the probe runner)
OLD: proves the point: corrupt a copy. (tool: none yet)
NEW: proves the point: corrupt a copy. (tool: `mutate_once.py` for a code probe; else discipline; no detector)
Why: `mutate_once.py` restores by byte copy and hash; a probe made by hand is seen by nothing.

## 4. Blocks: role files

### 34 .claude/agents/builder.md, item 4 (a)
OLD: (its test rows against its code size, an edge against an invariant of a file it changes -- its `invariants:`, `exits:` lines): `fit` or `conflict: <which>`;
NEW: (its test rows against its code size, an edge against an invariant of a file it changes -- its `invariants:`, `exits:` lines) and which edge it is silent on (a limit, an empty or absent input, a conflicting pair): `fit`, `conflict: <which>` or `silent: <edge> -- <question, or the spec line or reader that settles it>`;
Why: a silent edge is named before code; one the spec or a named reader already settles needs no question.

### 35 .claude/agents/builder.md, item 4 (a)
OLD: A false claim or a conflict is returned as a question before the work it touches.
NEW: A false claim, a conflict or a silent edge that needs a decision is returned as a question before the work it touches.
Why: the same door for the third finding; the next sentence (inventing a problem is as bad) stands untouched as the guard.

### 36 .claude/agents/builder.md, item 3, mark 28 (a)
OLD: is a role violation. (tool: none yet)
NEW: is a role violation. (discipline; detector: the critic's question on points the spec left silent)
Why: .claude/agents/critic.md asks it on every diff.

### 37 .claude/agents/builder.md, item 3, mark 29 (c)
OLD: without starting work. (tool: none yet)
NEW: without starting work. (tool: `dispatch.py new` issues no id to such a spec; past it: discipline)
Why: a missing `DoD:` or `given:` line is refused before the launch; the builder's return is the net.

### 38 .claude/agents/builder.md, item 4 (b), new bullet
OLD: and what it leaves unproven.
NEW: and what it leaves unproven.<NL>- Before hand-back read your diff by what the critic judges (.claude/agents/critic.md): each requirement and edge as written, no unknown turned into a pass; a test that fails when the behaviour breaks, its expected value from outside the code; no second reader, writer, helper or table; the defect's siblings in the same file; no function over about 60 lines or 3 nesting levels, no dead branch, no lying name; a control beside each negative claim.
Why: L-626EVD; the content of the critic's standing questions in one bullet, with the page named and not copied.

### 39 .claude/agents/builder.md, item 3, mark 30 (the promise)
OLD: A wait loop with no bound is refused by the gate, which prints the form to paste in its refusal;
NEW: A wait loop with no bound is never started, and no gate refuses it (the form: CLAUDE.md, the wait line);
Why: no hook refuses a wait loop; `budget.py` only reports a call that hangs.

### 40 .claude/agents/builder.md, item 3, mark 30 (a)
OLD: RUNBOOK.md 9.8). (tool: none yet)
NEW: RUNBOOK.md 9.8). (discipline; detector: the `hung?:` rows of `budget.py`)
Why: `budget.py` prints `hung?:` with a wait-loop hint to the Lead.

### 41 .claude/agents/critic.md, item 3, mark 31 (a, with the promise)
OLD: a gate lets it write only that file (forge/hooks/foreign_write.py guards protected roots and foreign trees, not the handoff-only rule: tool: none yet)
NEW: no gate holds it to that file (forge/hooks/foreign_write.py guards protected roots and foreign trees, not the handoff-only rule; discipline; detector: calibration row K2)
Why: the two halves of the old sentence contradicted each other; the row exists but was left unread three times (fork 5).

### 42 .claude/agents/designer.md, item 3, mark 32 (a, with the promise)
OLD: Intended gate: a hook limits any Write and Edit to that single path, and `tools` carry Write and Edit only together with that hook; when a Write is refused the draft comes back as text in the final message (tool: none yet)
NEW: No hook limits a Write or Edit to that single path yet, though `tools` carry both (the intended gate; discipline; detector: calibration row K2); when a Write is refused the draft comes back as text in the final message
Why: `tools` carry Write and Edit today with no such hook; the intent stays named.

### 43 .claude/agents/scout.md, item 3, mark 33 (b)
OLD: never closed by a recommendation. (tool: none yet)
NEW: never closed by a recommendation. (discipline; no detector)
Why: K11 reads only the spot check of a digest.

### 44 .claude/agents/scout.md, item 3, mark 34 (b)
OLD: before the search starts. (tool: none yet)
NEW: before the search starts. (discipline; no detector)
Why: `dispatch.py` checks that lines are present, not that a question is asked; no calibration row counts returns.

## 5. Blocks: skills

### 45 .claude/skills/boot-diet/SKILL.md, item 3, mark 35 (c)
OLD: (tool: none yet -- size_ratchet.py gates a raise of a ceiling, nothing gates a cut of a rule line)
NEW: (tool: forge/tools/rule_cuts.py, CI job `rule-cuts`, reds a cut sentence with no `rule-cut:`, `rule-reworded:` or `rule-to-code:` line; size_ratchet.py gates a raise of a ceiling)
Why: the gate was built after the skill was written.

### 46 .claude/skills/boot-diet/SKILL.md, item 3, mark 36 (c)
OLD: the point check, at a breach, of the path liveness the `refs` job (B13, not built) will run. (tool: none yet)
NEW: the point check, at a breach, of the path liveness the `refs` job (B13) runs. (tool: forge/tools/refs.py, for the backticked paths of the files in `path_scan` of forge/refs.json)
Why: the job is built; `path_scan` holds BOOT, CLAUDE, the role files, COORDINATOR and TESTING, no skill page.

### 47 .claude/skills/boot-diet/SKILL.md, item 3, mark 37 (a)
OLD: (tool: none yet -- the byte ceilings bound files, not sections)
NEW: (discipline; detector: calibration check 33(h), from 50 lines up; the byte ceilings bound files, not sections)
Why: 33(h) reads sections over 50 lines.

### 48 .claude/skills/boot-diet/SKILL.md, item 3, mark 38 (b)
OLD: so the `size` job would not see it. (tool: none yet)
NEW: so the `size` job would not see it. (discipline; no detector)
Why: nothing found that reads CLAUDE.md for an import.

### 49 .claude/skills/boot-diet/SKILL.md, item 3, mark 39 (a, with the promise)
OLD: until code checks pointers and contents (the `refs` job, B13, not built). (tool: none yet -- forge/calibration.md row 33(h) is the weekly reading)
NEW: until code checks pointers and contents (the `refs` job, B13, checks that a named path exists, no more). (discipline; detector: calibration check 33(h))
Why: the job is built and covers one part of the promise.

### 50 .claude/skills/session-handoff/SKILL.md, item 3, mark 40 (c)
OLD: (tool: none yet -- journal.py has no degradation event)
NEW: (tool: `journal.py --event lead_degraded` and `lead_restored`; detector: calibration check 5)
Why: both events stand in `journal.py::EVENTS`.

### 51 .claude/skills/session-handoff/SKILL.md, item 1 and item 3, mark 41 (c)
OLD: - The handoff report lists the session's commits over 100 lines (by numstat) with no critic trail in the journal as CANDIDATES, not a verdict, and the window's count of small commits by topic; the listing only reads git and the journal. The candidates are read by the weekly reading of acceptances with no critic input, and the count by that same reading, which sums the small commits of a topic against the critic threshold (forge/COORDINATOR.md, Acceptance; forge/calibration.md row 2). (tool: none yet -- the old informant tools/r3_integration_check.py has no forge 2 twin)
NEW: - The handoff report lists the session's commits with no critic trail in the journal and no check from outside the builder that covers their named edges as CANDIDATES, not a verdict, and the count of such commits by topic; the listing only reads git and the journal. The candidates and the count are read by the weekly reading of acceptances with no critic input, which reads the commits of a topic as one diff (forge/COORDINATOR.md, Acceptance; forge/calibration.md row 2). (tool: `python -B measure/tools/calibration.py --since <session start> journal` lists the builder accepts with no critic; the check and the topics are read by hand)
Why: the same criterion as block 05; the tool twin exists now.

### 52 .claude/skills/session-handoff/SKILL.md, item 3, mark 42 (c, and b for the start print)
OLD: (tool: none yet; B13's `refs` job checks keys and card lines, not these paths)
NEW: (the `refs` job, B13, checks the backticked paths of forge/BOOT.md; the names in the start print: discipline; no detector)
Why: forge/BOOT.md stands in `path_scan`; the hook's own strings do not.

### 53 .claude/skills/session-handoff/SKILL.md, item 3, mark 43 (a)
OLD: (tool: none yet -- `retro.py missing` keeps a skipped session listed as missing)
NEW: (discipline; detector: `retro.py missing`, which lists a skipped session too)
Why: the detector was already named in the mark.

### 54 .claude/skills/session-handoff/SKILL.md, item 3, mark 44 (c)
OLD: after ...`; tool: none yet for the dirty tree)
NEW: after ...`, and `dirty hand files: ...` for the hand-written carriers; any other dirty path: discipline; no detector)
Why: `session_start.py::dirty_text` prints the changed hand carriers of forge/carriers.json, nothing else.

## 6. Blocks: readers of the old threshold (item 1)

### 55 forge/calibration.md row 2
OLD: critic input on a diff over about 100 lines, the one-critic-per-topic cap
NEW: critic input where acceptance needs judgment, the one-critic-per-topic cap
Why: the row restates the rule it reads.

### 56 forge/calibration.md row 2
OLD: a large diff accepted with no critic entry and no written skip
NEW: a diff that owed a critic accepted with no critic entry and no written skip
Why: the outcome is the owed review, not the size.

### 57 forge/calibration.md row 2
OLD: commits of the window over roughly 100 changed lines (`git log --stat`) against the journal; each needs a critic entry or a `critic: skipped, <reason>` note from an acceptor above the executor;
NEW: commits of the window (`git log --stat`, the largest first: an order of reading, no criterion) against the journal; each needs a critic entry, a check from outside the builder in its dispatch's DoD that covers every named edge, or a `critic: skipped, <reason>` note from an acceptor above the executor;
Why: the row's tool lists commits over 100 lines; that list stays useful as a sampling order, and the tool is not changed.

### 58 forge/calibration.md row 2
OLD: the window's small commits are summed by topic, and a topic whose sum passes roughly 100 lines with no critic entry and no skip note is the same finding
NEW: the window's commits with no critic entry are summed by topic, and a topic whose sum, read as one diff, needs judgment and has no critic entry and no skip note is the same finding
Why: the reading D-90EVD keeps, with no size (fork 2).

### 59 forge/calibration.md row K9
OLD: a commit over about 100 lines with no critic
NEW: a commit with no critic where one was owed
Why: the row points at check 2.

### 60 forge/mechanisms.json (outside the brief's list, a reader of the threshold found by the draft)
OLD: forge/COORDINATOR.md Acceptance: a diff over about 100 lines takes critic input
NEW: forge/COORDINATOR.md Acceptance: acceptance that needs judgment takes critic input
Why: a registry row cites the old sentence as a detector; the Lead reads the whole row once before applying (only this piece was read here).

Unchanged, answered: .claude/agents/critic.md, "a small diff is not grounds to send such a review back" stays as it is. It speaks of a coordinator below Lead rank, where no tier above the builder accepts, so the critic is owed whatever the size; D-90EVD does not touch that case and the sentence names no threshold.

## 7. Commit lines, bytes, lists

### Commit lines for rule_cuts.py
Expected to be needed (a number or most words of the old fragment leave):

    rule-reworded: "a diff over about 100 lines" -- "the line count of a diff is no criterion"
    rule-reworded: "each under the roughly 100-line critic threshold" -- "sums by topic the window's commits accepted with no critic input"
    rule-reworded: "commits of the window over roughly 100 changed lines" -- "an order of reading, no criterion"
    rule-reworded: "a topic whose sum passes roughly 100 lines" -- "a topic whose sum, read as one diff, needs judgment and has no critic entry"
    rule-reworded: "a commit over about 100 lines with no critic" -- "a commit with no critic where one was owed"
    rule-reworded: "the session's commits over 100 lines" -- "the session's commits with no critic trail in the journal and no check from outside the builder"
    rule-reworded: "none yet for attempt, basis and node" -- "attempt is counted by journal.py rejects"
    rule-reworded: "a gate refuses a dispatch without the header lines" -- "dispatch.py new refuses a header with a missing line"
    rule-reworded: "a wait loop with no bound is refused by the gate" -- "a wait loop with no bound is never started"
    rule-reworded: "refs job checks keys and card lines, not these paths" -- "checks the backticked paths of forge/BOOT.md"

Reworded in meaning, though the word share may keep them green; harmless when not needed (the tool prints `unused:`, no verdict):

    rule-reworded: "until that hook exists the header check" -- "launching only an issued header is the Lead's discipline before sending"
    rule-reworded: "sums the small commits of a topic against the critic threshold" -- "reads the commits of a topic as one diff"
    rule-reworded: "a tier below the Lead binding is refused with a queue-to-Lead instruction" -- "a tier below the Lead binding is queued to the Lead"
    rule-reworded: "a gate lets it write only that file" -- "no gate holds it to that file"
    rule-reworded: "a hook limits any Write and Edit to that single path" -- "no hook limits a Write or Edit to that single path yet"
    rule-reworded: "a test checks that role carriers have one owner" -- "no test checks that role carriers have one owner"
    rule-reworded: "a counter measures the fix diff against that base" -- "the Lead counts the fix diff against that base"
    rule-reworded: "ranks are read from a delegation config by code" -- "no code reads them"
    rule-reworded: "a builder accept with no critic input under its task was self-certification" -- "where no check named by the dispatcher covers every named edge"
    rule-reworded: "an Edit/Write of a journal draws a warning" -- "an Edit/Write of a journal is never refused"

### Byte change per file
All numbers: estimate, not verified (no shell). To measure: apply, then `git diff --numstat` for the lines, `wc -c` before and after for the bytes, and `python -B forge/tools/size_ratchet.py` for the ceilings.

| file | estimate, bytes |
|---|---|
| forge/COORDINATOR.md | +2,000 (05: +480; 29: +430; 01: +85; the marks: about +1,000) |
| CLAUDE.md | +200 |
| .claude/agents/builder.md | +900 |
| critic.md, designer.md, scout.md together | about 0 |
| boot-diet, session-handoff | +350 together |
| forge/calibration.md, forge/mechanisms.json | +150 together |

`rules_worker`: about 47,000 of 50,000. `rules_coordinator`: fits only after L-628EVD (about 5,000 freed).

### Marks by form (44 of 44)
- (a) discipline with a detector, 16: 4, 5, 6, 8, 12, 15, 18, 19, 20, 28, 30, 31, 32, 37, 39, 43.
- (b) discipline with no detector, 11: 1, 2, 9, 10, 17, 21, 23, 26, 33, 34, 38.
- (c) the tool exists, 17: 3, 7, 11, 13, 14, 16, 22, 24, 25, 27, 29, 35, 36, 40, 41, 42, 44. A part of 14, 24, 27, 42 and 44 stays open with no detector; `basis` of 13 has one.
- (d) a tool debt with a seen leak: none.
- Block of each mark: the heading that names it.

### For the Lead: the rules nothing watches (form b)
Whole marks: records opened vs closed (1); the scout message saved to a file (2); the designer threshold (9); Lead-class work on the Architect's model (10); a journal line with a foreign `ts` (17); CHANGELOG fragments (21); `manifest-skip` (23); an Edit/Write of a journal (26); the scout's judgment (33); a scout dispatch with no question (34); an import in CLAUDE.md (38).
Parts: a repeat dispatch on an open task (14); `designer:`, `facts:`, the form of the report path (24); a hand probe's rollback (27); names in the start print (42); a dirty path that is no hand carrier (44).

### Why no (d)
The three calibration reports and a word search of the retros were read for a leak of a marked rule. The one leak counted three times is mark 19, commits with no axis line: 37 of 94, 23 of 83, 3 of 83. It falls and check 8 sees it, so it is (a). The journals themselves were not walked rule by rule; a leak only they show is not excluded.

## 8. Forks, small choices, readers, trail

### Forks
1. The 30-minute floor for plans. D-90EVD says "a plan, spec, rule or role text" with no floor; the old sentence holds one. (a) Keep it, as drafted: a narrow node written inside a dispatch owes no critic, and nothing of the old rule is lost. (b) Drop it: every plan or spec owes a critic, the plain reading of the decision, at one critic run per narrow node. Recommended: (a). The decision is the Architect's, so she confirms this reading of D-90EVD or picks (b).
2. The sum of small commits with no threshold. (a) As drafted: no number, the topic is read as one diff by the same question. (b) Keep about 100 lines as the number of this reading only: cheaper to read, but the count comes back as a criterion by the side door. Recommended: (a).
3. Two texts promised a calibration reading that no row holds (marks 1 and 10). (a) As drafted: say `no detector`. (b) Add a row for each to forge/calibration.md and a count to `calibration.py`: honest detectors, but a new duty, outside this brief. Recommended: (a) now, and the next calibration decides (b) from the list above.
4. factory/RULES.md holds 13 lines with `none yet` and its own legend for it: the same class, outside the brief's 44. (a) A separate node for the factory's rules, with factory/RULES.md whole in its `given`. (b) Leave it, since its legend is its own. Recommended: (a). The marks in forge/calibration.md say that a reading has no script; they are true and stay.
5. Calibration row K2 is the detector named for marks 31 and 32, and reading 3 found it unread for the third time and not readable as worded (L-585NRG rewords or drops it at reading 4). (a) As drafted: name the row, and L-585NRG carries both lines when it decides. (b) Write `no detector` now. Recommended: (a).

### Small choices closed by the designer
- `calibration check <n>` for the numbered rows and `calibration row K<n>` for the lettered ones, as the files already say it.
- Mixed marks name the built half first, then the open half; one mark, one class by its first half.
- The new bullet of item 2 stands before the axes bullet, after the three "a mechanism also names" bullets.
- `mark 30` and `mark 4` take two blocks each: the false promise and the mark stand apart in the line.
- The seventh reader of the threshold, forge/mechanisms.json, gets a block of its own, because a sibling of the defect is fixed in the same round.

### Readers (the list of forge/specs/20261224-rule-texts-readers.md)
- `forge/calibration.md`: changes in blocks 55 to 59. `forge/mechanisms.json`: changes in block 60.
- `forge/tools/dispatch.py` and `forge/tests/test_dispatch_paths.py`: unchanged; the quoted pieces are untouched, and L-631EVD reads the heading `## Dispatch form`, which no block changes.
- `forge/hooks/session_start.py`, `forge/hooks/budget.py`, `forge/tests/test_hooks.py`: unchanged; they name the file, not its text; the border print is L-631EVD's.
- `forge/tools/journal.py`, `forge/tools/words.py`, `forge/tools/refs.py`, `forge/hooks/_io.py`: unchanged; every id and every backticked path in NEW texts resolves today (section below).
- `forge/refs.json`: unchanged; its allow rows for these files hold tokens no block removes. `forge/rule-cuts.json`, `forge/budgets.json`, `forge/universality-names.json`: unchanged.
- The other `forge/tests` files on the list: unchanged; they build their own small copies of the rule files.
- `.claude/agents/architect.md`, the skills evidence, idea-goal and session-retro, `AGENTS.md`, `factory/RULES.md`, `forge/FACTORY.md`, `forge/PRINCIPLES.md`: unchanged; they point at sections, and no heading changes.
- `forge/worklist-rows.yaml`, `factory/data/hosts/claude-code.yaml`, the `testdata` golden and `pages_check_test.go`: unchanged; they name a file, not a sentence.
- Everything under `forge/archive/`: unchanged; history.
- Blind spots. Transitive: `measure/tools/calibration.py` keeps its list over 100 lines, now an order of reading (block 57). Built names: none found in the tools read. Pinned value: `100[- ]line`, `100 changed`, `critic threshold`, `over 100` over the rule files, tools, hooks, tests, forge/*.json, measure/tools and .codex: 7 hits, all in blocks 05, 06, 51, 57, 58, 60. Short stem: none. Prose out of scope: the archive and the specs. Stale base: the readers list was taken at HEAD 749e1320; not compared with origin/main (no shell).
- Role exams: these texts change what the arms of `measure/seeded/arms.yaml` read; exams run only by the owner's word (W-746IMT).

### Trail
- Read whole: the brief, the readers list, the plan, COORDINATOR, CLAUDE.md, the four role files, both skills, calibration.md, `rule_cuts.py`; records W-188, W-749EVD to W-754EVD, D-90EVD.
- Read in part: `journal.py` (head, load, the reject marks, the vet functions, write), `dispatch.py` (head, checks, new, the context functions), `calibration.py` (all four parts), `refs.py` (head, class 5, the check), `session_start.py` (head, dirty_text, main_sync), `foreign_write.py` (head), `retro.py` (function list, dated_bad), calibration report 3 (findings), one retro.
- Grep, facts: ranks or bindings in forge/tools and forge/hooks: only words in comments and the work-list queue rank. `manifest-skip`, `estimate:` in forge/tools and forge/hooks: 0 hits, the same call hit `tier:` in `dispatch.py` (control). `logs/journal` in forge/hooks `*.py` and `*.json`: only two lines of `session_start.py`, so no hook watches a journal write by that path. `Lead-class`, `records opened` in calibration.md and mechanisms.json: 0, the same call hit `small commits` in calibration.md (control). CI jobs `rule-cuts`, `refs`: state built in forge/ci-jobs.json. `factory/**/CHANGELOG*`: no file.
- Not measured: whether the hooks run in a live session (environment check is outside this role's tools -- a tier with Bash is needed); `rule_cuts.py` on the applied text (the Lead's run); the byte numbers.

## 9. Rulings of the Lead on the forks, 24.12.2026

1. (a): the 30-minute floor for plans stays; D-90EVD rewords the old sentence and does not drop its parts (W-188).
2. (a): no number for the sum of small commits; it is read as one diff by the same question.
3. (a): `no detector` is said; no new calibration row in this round.
4. (a): the 13 lines of factory/RULES.md are a node of their own (the factory's zone), opened as a work-list record.
5. (a): row K2 stays named; L-585NRG carries both lines when it decides.
