# C2-4 first half: pages test-code and manual-pass (t-10067PKP)

Files: factory/craft/test-code.md, factory/craft/manual-pass.md (new). No other file touched. Not pushed, no accept/reject.

## Per page
- test-code: DONE. 9 of 9 map ids carried (refs:A1, A13, A16, A17; slices:A5, A12, A13, A14, A20); 26 rules; amend:A7, A16, A32, A33, A35.
- manual-pass: DONE. 5 of 5 map ids (refs:A18, A19, A21; slices:A7, A8); 14 rules; amend:A7, A20, A26, A28, A32, A33, A35; the perception rule (W-214, W-492PKP, W-493PKP) is on it.
- Left out on purpose (not an invented rule): A25 manual-pass replay (card deferred by owner W-438JGZ to the last phase; the page rule waits, `amend:A25`). A33 L19 PA-209 product-mutation half dropped (`note: opposite: A22`, E3; the probe rule follows A22). PA-12 (expected value never from code) not repeated: home C3-8. PA-22/PA-24 stand-block rule: home `stand`. PA-23 "not executable here": kept as one clause in the credentials rule, home C4-4. Runner-only forms of the source (marker comments `oracle_unknown`, `blocked_by_check`, `qa_unresolved`) not carried (edges, slices C9); the range rule is stated as an outcome.
- Dropped reading: source `test-code-patterns` says a missing credential is `pytest.skip`; A33/C4-4 says a test this stand cannot run is not run here, left to a person. One rule: said as not run here, never an assert on the variable, never a pass.

## Index rows for craft-pages.yaml (C2-1, one writer later; not edited)
- id: test-code; file: factory/craft/test-code.md; title: "Test code: tests that can fail, reuse first, the project's way"; stages: [tests] (A33/A35 Delivers; the G4 critic reads it); statements: refs:A1, A13, A16, A17; slices:A5, A12, A13, A14, A20; seeded_set: none yet -- C2-6 not built; critic_criteria (A34 L7, L8, A33 L16, L18, L22, A32 L16, L21, A35 L5): a test that cannot fail or sees what a lower test sees; red before the change; assert kind fits and is no stricter than the requirement (stricter = a note, no round); extend versus new, structures used as the framework intends, declared deviations; a new file beside another group's file was forced = a note; a probe failure placed at the mutated line, never at setup, locator or timeout.
- id: manual-pass; file: factory/craft/manual-pass.md; title: "Manual pass: walk as a user, evidence of this attempt, what a person must perceive"; stages: [tests]; statements: refs:A18, A19, A21; slices:A7, A8; seeded_set: none yet -- C2-6 not built; critic_criteria: every verdict quotes a capture of this attempt; a pass has a quote per Then and a completion proof; policy not weakened after the run; a message shown to a person is judged as read (duration measured), not by presence; no workaround of an impossible step; personal data masked.

## Questions (none block the pages)
1. Perception rule id: the map has no id for it; I ended it `amend:A32` (A32 L4 `independent channel`, W-214) because A27's text calls it "A32's rule". If A27 or the map should own it, say so.
2. A34 is not in the dispatch's amending list; the A34 criteria above are only suggested index text.
3. Spec gap: C2-1 K3 says a missing section is a warning, but the Lead ruling here fixes How checked to one line; fine until `--write-how-checked` exists, then it overwrites that line.

## Witness (script attached below, not committed; the full run output)
Keys quoted verbatim from the C2-4 map rows before the run: test-code refs:A1, A13, A16, A17, slices:A5, A12, A13, A14, A20; manual-pass refs:A18, A19, A21, slices:A7, A8. Headings: Outcome, Craft, How checked, Examples, Seeded tasks.
```
ok   test-code: headings ['Outcome', 'Craft', 'How checked', 'Examples', 'Seeded tasks']
ok   test-code: no U+0400-U+04FF
ok   manual-pass: headings ['Outcome', 'Craft', 'How checked', 'Examples', 'Seeded tasks']
ok   manual-pass: no U+0400-U+04FF
ids: each found in exactly one owned page (its own)
--- negative control (one heading removed in a temp copy)
FAIL manual-pass: headings ['Outcome', 'Craft', 'How checked', 'Seeded tasks']
RESULT: green | negative control: fails as it must
```
`python -B forge/tools/refs.py check` -> `refs: green`. Script: /tmp/claude-0/s/677096537136/scratchpad/t-10067PKP-1/witness.py (regex per id with a digit lookahead so refs:A1 never matches refs:A13; reads both pages, checks heading order by `^## ` lines, U+0400-U+04FF, exactly-one-home; then copies to temp, removes `## Examples` from manual-pass, expects failure).

## dispatch check
(1) Claims: "no cart, no tags", measure/* not read: holds (not read; examples use a profile form and a settings page). Page paths absent before work: holds (factory/craft did not exist). (2) fit: dispatch rows vs code: no test rows, fit. (3) outside owns: none. (4) mechanism: none (dispatch `mechanism: none`; no other mechanism path touched). Result: clean.

## factory/RULES.md pass (read whole before the first edit; sections walked)
Every form of the factory is a default (both pages open with the person -> project -> default rule; examples marked default); Universality (language, runner named only under Examples; project differs: test places, norms, capture command, parallel groups are the project's, found first); Text a factory run reads (terse, no cap); Continuity (expectations from requirements, empty is not clean, unknown not a pass); Minimal code (no code written). `project differs:` page forms -> performer finds them / person's word / default. `free agent:` no -- pages add the probe, the perception rule, evidence by tool.

similar: Grep "the same problem" over factory/ and forge/specs/ for existing page text on probe/perception -> only spec lines (C2-4, A22, A32 L4, A33); no other page exists; each: reused (A22 probe ladder, A32 L4 wording of W-214). Positive control: same Grep for "test-code" returned 17 spec files.
friction: Read/Grep/Bash only; no factory tool a role calls except words.py (1 call, 0 refusals) and refs.py check (1 call, 0 refusals); before/after n/a.
card file header: pages are text, no `card:` line in them (rule is for code files).
carry: C2-4 -> skipped as the dispatch states: package-agents rows ride themes A31-A35 and A37; no per-row inventory; each rule above carries its amend id.
Read beyond the given basket: part2b whole, part4-2 A7/A20/A22, part5 A25, part6 A26 lines, part8 A28 (d), part10 A32/A33/A34/A35 tables, carry/package-agents.*.md rows PA-10..PA-45, agents/qa-automator.md, qa-runner.md, references/slices (probe, run-report), words.py show W-214/221/492PKP/493PKP/495PKP.
Pages bytes: test-code ~15 KB, manual-pass ~9 KB. Loops left running: none.
