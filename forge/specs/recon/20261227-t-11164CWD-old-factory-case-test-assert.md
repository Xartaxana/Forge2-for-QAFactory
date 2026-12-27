# Recon t-11164CWD: the old factory on a case against an autotest and on tracing by asserts (27.12.2026)

The scout's final message, verbatim. For the goal document `forge/specs/20261227-story-on-request-road-plan.md` (L-698CWD), on the owner's word W-863CWD. The scout read the old factory package outside this repository (the later copy under the old forge's `ai-packages/qa-factory/`, the older repository only for gaps); its paths are relative to that package. The Architect's second pass is at the end.

DIGEST t-11164CWD (scout, read-only; no file written, no command run, no edit made, so no verification run). Subject: the later copy of the old package; the older copy was searched only for E1, E2, E5 gaps. Keys are path::heading or path::symbol.

SUMMARY: The later copy has no sentence that equates "check" with "test case" or calls an autotest a different thing from a check in those words. It does say, in several places, that a case (what to check) and the tests that prove it are different things with a many-to-many relation, that a Then clause is bound to a test instance and an assert line, and that several assert forms are recognised. Owner's "many to many" wording: the literal phrase appears once, but about review links, not checks.

E1 Places that separate case/check from autotest, and how they relate
- agents/qa-automator.md::(H1 intro): "A case says WHAT to check; at which level, in which test and in how many tests is your call." Relation: case to tests is the automator's choice.
- agents/qa-case-designer.md::(H1 intro): "how many tests it becomes is the automator's call."
- agents/qa-automator.md::## Techniques, bullet "Many cases to many tests.": "One test may cover several cases, one case several tests." (many-to-many, stated).
- references/test-code-patterns.md::## Executable shape: "Cases specify coverage; the number of test methods is chosen here."
- references/artifact-contract-automation.md::## Instance identity: "One `tests[]` entry per instance, never one per case. An id names no case".
- scripts/contract.py::instance_id (docstring): "A case is a coverage specification, not a test method."
- CHANGELOG.md::## 0.7.7 — 2026-09-21, bullet "A case is coverage, not a test method."
- scripts/manifest_put.py::module docstring: "a case is a relationship and several tests may prove it, and one test may prove several cases".
- scripts/manifest_put.py::_merge_entry (comment): "Links are a many-to-many relationship." Scope: review/result link fields (case_links, cases), not tests.
- references/coverage-design.md::## Coverage obligations / ### The obligation record: "One obligation is one observable assertion, though one test may prove several obligations".
- scripts/factory_dashboard.py::"Tests by task (pyramid)" section string: "Each row shows the case as a person reads it; the autotest id appears on hover." Autotest id is a separate key from the case.
- Older copy, CHANGELOG.md::## 0.4.0 — 2026-09-16, bullet "One case per result row." (a compound "TC-001/TC-002/TC-003" cell refused).

E2 Tracing: what links to what
- Chain as stated: requirement R-n -> case (TC-n) -> Then clause (number) -> instance (tests[] id `<function>[<param>]`) -> assertion (file:line). Carriers: references/artifact-contract-automation.md::### then_bindings: `{case, then (number), instance_id, assertion_ref (file:line), status covered|unresolved, ...}`; scripts/traceability.py::module docstring: "one row per requirement x case x Then group".
- Identifiers in test code: (a) pytest marker, closed list in references/case-markers.json (note: "`@pytest.mark.<case>(case=..., then=..., ...)` binds a test to its case"); example in CHANGELOG.md::## 0.8.0 — 2026-10-04: `@pytest.mark.qa(case=..., then=[...], partition=..., obligations=[...])`; a pin `then={1: "579-584"}` per scripts/manifest_from_tests.py::module docstring. (b) comment `qa-provisional: P-n` (references/artifact-contract-automation.md::### provisional section). (c) the assert's own position `<file>:<line>` (scripts/probe_by_code.py::_ASSERTION_ID = `^(?P<file>.+):(?P<line>\d+)$`). (d) a probe marker `qa-probe-<token>` in a failure message (references/detectors.json::assertion_probes, marker_expr).
- Readers and refusals:
  - scripts/manifest_from_tests.py::_assert_span reads the Python AST and sets assertion_ref to the function's assert span; _then_numbers refuses a `then` that is not a positive int (exit 2).
  - scripts/manifest_put.py::assertion_line_problems refuses a `tests[].assertion_id` whose line holds no check (name `manifest_put:assertion_line`, gate S5 in references/stage-joints.json).
  - scripts/s5_precheck.py (bindings check): "no `then_bindings` row — nothing says which test and which assertion proves each one".
  - scripts/ledger.py::_sides_units: "a Then proven by SEVERAL tests is proven when ANY one test proves it on its own".
  - references/artifact-contract-automation.md::### Checked before the critic: stage_guard rule 3 blocks S6-S8 while an unresolved row lacks deferred_by_decision (doc only; script not read).
  - references/detectors.json::assert_lines_note: validate_artifacts.check_self_fixes refuses a fix whose `after` lacks an assert line that `before` had.

E3 Kinds of asserts named
- Python AST forms, references/detectors.json::assertion_probes_ast.python.forms: PY-assert (shape assert: bare `assert`, inverted by wrap_test); PY-assert_that (call, hamcrest); PY-unittest (method, self.assertEqual etc., inverted by rename); PY-unittest-none (no inversion: assertRaises, assertCountEqual, fail); PY-pw-expect (chain: Playwright expect(...).to_*); PY-with-unittest and PY-with-pytest (shape with; invert null). Shape set: "a row {id, shape assert|call|method|chain, invert, ...}" (assertion_detectors.py::AST_SHAPE_KIND).
- Tracing count: scripts/manifest_from_tests.py::ASSERT_CALL_PREFIXES, comment "a bare `assert`, a hamcrest/unittest call whose name starts with `assert`, and a `with pytest.raises(...)`". Reading of _assert_span: Expr calls named assert/expect/verify/should count; `with` counts only for raises, warns, deprecated_call (RAISES_NAMES). By reading, unittest `with self.assertRaises` is not in that list (not run).
- Soft forms: references/detectors.json::assertion_probes soft_scopes / soft_assert_patterns (csharp Assert.Multiple; java assertAll, AssertJ assertSoftly, SoftAssertions, TestNG SoftAssert; Playwright expect.soft): "names the forms that record a failure and let the test go on". Not found: a tracing rule that treats soft forms differently from plain ones.
- Also named but not kinds of assert for tracing: relative-result asserts (references/test-code-patterns.md::## Executable shape), negative asserts (detectors.json::negative_code), blocked_by_check (a Then behind a red assert).

E4 Rules on extra tests, merging, parametrising, count per check/requirement/bug
- agents/qa-automator.md::## Techniques: "Look for the old test first" (extend before you add); "Many cases to many tests"; "A case expected red never shares an instance with another: a parameter, never a consolidated body."
- references/test-code-patterns.md::## Executable shape: "Parameterize when setup and action are the same"; "Keep several asserts of ONE behavioural outcome together"; s5_precheck.py and s5_plan.py --check "hint at tests that could merge: advice only."
- agents/qa-case-critic.md::dimension 2 and 2b: "how many tests the automator writes for it is its call (P17), never yours"; `keep` only for P16 or P19.
- CHANGELOG.md::## 0.10.5 — 2026-10-29, bullet: "new cases with the same setup and action may be one parameterized test".
- Bug: references/artifact-contract-run.md (draft fields): red test "one of the two, never neither, never both"; "A draft with 2+ `manifestations` is one bug".
- Requirement: no count rule found; not found: rule stating how many tests a requirement gets (searched `(one|a|each|per) (bug|requirement)...tests?` and `(tests?) (per|for each|for every) (bug|requirement)` in references/: hits only red_test lines).

E5 Decision and date
- 0.7.7 — 2026-09-21 (CHANGELOG.md::## 0.7.7): bullet "A case is coverage, not a test method." No decision id in the bullet. Measured case cited in contract.py::instance_id: splitting one parametrized test into per-partition instances "ADDED four manifest rows".
- P16/P17: cited in design/role-rules.json with sources "X5-1; P16; t-1675 K9b", "X5-1; P17; t-1675 K9d", "TQ2-1; P16; owner 13.11.2026 (option c)". The principles' text is not in the package: not found (search `\bP1[67]\b`, package outside scripts/tests).
- Case markers cosmetic: D-0017, D-0019 cited in references/case-markers.json note and scripts/diff_scope.py self-test block; their dates not in the package: not found.
- 0.10.2 — 2026-10-26 heading: "a Then is the unit of outcome".

SEARCHES (case-insensitive, hit counts; the whole tree of the later package)
1. `assert`: 16359 occurrences / 958 files.
2. `many[- ]to[- ]many|one[- ]to[- ]one`: 3 occurrences / 3 files (many-to-many 1 in manifest_put.py; one-to-one 2: contract.py, handoff_check.py).
3. `many[- ]to[- ]many`: 1 / 1 file.
4. `one[- ]to[- ]one`: 2 / 2 files.
5. `traceab|trace|tracing`: 2751 / 568 files.
6. `parametri`: 409 / 115 files.
7. `autotest`: 17 / 10 files.
8. `assertion kind|kinds? of assert|assert kind`: 0 (earlier run, 6 across 4 files were other words; not the kind claim).
9. Cyrillic words for assert, many to many, tracing, test case, autotest, test, check: 0 each; the Cyrillic letter class: 0 in the package. Positive control, same tool and flags, Cyrillic class, other folder: the forge folder of forge 2 gives 18073 occurrences / 738 files. The package has no Cyrillic at all; the control is outside the package folder (no Cyrillic exists inside it to control with).
10. Older copy: `assert` 15335 / 906 files (control); `many[- ]to[- ]many|many-to-many|one[- ]to[- ]many|...`: only manifest_put.py comment repeated; `several tests|one test per|...`: hits in CHANGELOG 0.4.0 and agents, same as later copy; `traceab|...|autotest`: 15 files (capped at 15).
11. `a check is|the check is|check \(` over the package: 290 files, generic usage. not found: a sentence defining "check" as a test case (no definitional line read).

TRAIL
Files read: references/artifact-contract-automation.md (lines 1-75, 138-177); agents/qa-automator.md (1-70); agents/qa-case-designer.md (8-11); agents/qa-case-critic.md (36-43); references/test-code-patterns.md (1-60); references/case-markers.json; references/detectors.json (44-134, 333-375); references/coverage-design.md (40-80); references/vocabularies.md (107-114); scripts/manifest_put.py (1-130, 1674-1686, 2108-2130, 2240-2246); scripts/contract.py (3945-4004, 4180-4195); scripts/manifest_from_tests.py (1-75, 150-156, 604-656); scripts/assertion_detectors.py (1-40, 118-130); scripts/traceability.py (1-40); scripts/handoff_check.py (866-880); scripts/s5_precheck.py (1280-1305); scripts/ledger.py (501-504); scripts/diff_scope.py (370-381); scripts/probe_by_code.py (_ASSERTION_ID grep only); scripts/factory_dashboard.py (1777-1780); references/artifact-contract-reference.md (5-20); references/artifact-contract-run.md (grep only); design/role-rules.json (grep lines); CHANGELOG.md (headings; 0.7.7; 0.8.0; 0.10.5; 0.10.2); the older copy's CHANGELOG.md (headings; 0.4.0).
Greps run: the ones listed in SEARCHES 1-11, plus: `@pytest\.mark\.qa\(case=`, `then=|# then|qa-probe|mark\.qa\b` in references, `marker|qa-provisional` in references, `soft.?assert|hard.?assert|assert_kind|kinds? of ...|matchers?` over the package, `"shape": "..."` in detectors.json, `\bP1[0-9]\b` in CHANGELOG, `not the same|is not a test|...` (package, excluding tests), `(one|a|each|per) (bug|requirement)...`, `trace` and its Russian forms in CHANGELOG, `then_bindings` in CHANGELOG and s5_precheck.py, `checks?[- ]ledger|...` in references, `_ASSERTION_ID\s*=` in probe_by_code.py, `assertion_id|assertion_ref` in artifact-contract-run.md (no hits), `D-0019|D-0017`, `relationship|principles?\.md|PRINCIPLES`.

Not done
- hooks/ folder and the stage_guard script were not read; the gate and hook readers in E2 come from docs and scripts named above.
- The older copy was searched only for gaps, not fully read; its CHANGELOG 0.7.7 counterpart was not compared line by line.
- Non-Python tracing (manifest_from_tests.py refuses a suffix with no reader) was not traced further.
- No decision was taken on merits; the fork (case-as-coverage versus case-as-test-unit) is reported as facts only.
- Positive control for the Cyrillic search is outside the package folder (see SEARCHES 9).

## The Architect's second pass (27.12.2026)

Read in the old package by search with the lines printed: `agents/qa-automator.md`, section Techniques, holds "Look for the old test first", "Many cases to many tests. One test may cover several cases, one case several tests. The same setup and action is one parametrised test ... the parameter id names the case" and "A case expected red never shares an instance with another"; `references/artifact-contract-automation.md` holds the heading Instance identity with "One `tests[]` entry per instance, never one per case" and the section `then_bindings` ("says which test and assertion proves each Then clause"); `references/coverage-design.md` holds "One obligation is one observable assertion"; `references/test-code-patterns.md` holds "Cases specify coverage; the number of test methods is chosen here", "Parameterize when setup and action are the same" and "Keep several asserts of ONE behavioural outcome together"; `scripts/ledger.py` holds the Then proven by several tests; `references/detectors.json` holds seven Python assert form ids. All hold.

What forge 2 already carries (the main checkout, read the same way):

- `factory/craft/automate.md`: "Cases say what to cover; you choose how many tests carry them ... reuse an existing test unchanged, extend one, parametrise, consolidate into one scenario, or write a new one. Cases and tests are many-to-many, never assumed one-to-one. One obligation is one observable assertion".
- `factory/craft/test-code.md`: existing tests are judged by the assertions read; one setup and action is one parametrised test whose parameter id names the case; independent observations stay visible by a soft assertion or separate tests; "Each assert observes its obligation's Then and its kind fits what the Then states, in the framework's own assertion forms: equality for an exact value, containment for a part, a schema or shape check for a structure, a tolerance"; the critic reads the group "per obligation, never one test per case".

What forge 2 does not carry, read on the checkout of `w/story-flow`:

- The link of the story record (`factory/data/record-schema.yaml`, section links) holds an obligation, a test, a check and evidence; it has no field for the assert that proves the obligation. The old `then_bindings` row held `assertion_ref` (file and line).
- `factory/tools/record/trace.go`, function `LinkedTest`: a test row whose `requirement` is filled is linked only to a check of the same requirement, and a test row has one `requirement` field. So one test that proves obligations of two requirements cannot name both: the record nudges towards a test per requirement.
- The tester's brief (`factory/data/assignments.yaml`, the performer row of the stage tests) says "Write a case for each check that needs one. Automate the checks marked automated ... record each run and result against its check": the unit it names is the check, not the obligation, and it does not say that one test may carry several checks.
- The old readers of asserts worked on Python only (the AST of the test file); forge 2 keeps no code that reads a language (the variety walk, axis 1).
