# Signs of a faked or weakened check on the tests page: spec (L-684YTF)

Date 27.12.2026, the coordinator of cloud session c4f4b863. Record `L-684YTF`, the owner's word `W-846YTF`.
Source of the idea, read and never installed or copied: `forge/specs/recon/20261226-pdd-kit-sabotage-finder-second-pass.md`,
item 6 and its section "Not taken, and why". This file is the spec of one builder node; it was written by the
coordinator (a narrow node: the journal holds the `dispatch_skipped` line for the designer).
Revised after the critic's verdict `forge/specs/reviews/t-11181TSQ-faked-check-signs.md` (blocker, cause spec): its fixes F1 to F9 and F11 are applied here, F10 in the decisions file;
the re-review `forge/specs/reviews/t-11181TSQ-faked-check-signs-r2.md` (fit_with_fixes) added F12 and F13, applied too.
Section 3 is the text as it stands after them.

## 1. What the pages hold today (measured in this clone, head cf768857)

Command shape, one per row: `grep -rilE -- '<pattern>' factory/craft/*.md`. Controls of the same shape that must hit:
`known-failure` (regression.md, test-code.md), `probed by the critic` (test-code.md), `unit under test` (test-doubles.md).

| Sign | Pattern | Files hit | Read |
|---|---|---|---|
| 1 a test marked expected-to-fail | `expected-to-fail\|expected to fail\|xfail` | none | the pages use another word |
| 1 the same | `known-failure\|known failure` | regression.md, test-code.md | HELD: test-code Craft, "Masking is a fail in either direction: a skip or known-failure mark without a reason, ..."; "the project's known-failure mark serves when its run still reports the test failed; a norm to skip it is a question with the reason"; regression, "A known-failure list or a quarantine is the project's" |
| 2 a test deleted or skipped by the change | `delet` and `skip` | 13 and 17 files | PART: a skip mark without a reason and "a deleted or commented-out assertion" are masking; "A removed component never authorizes deleting a test that is still required" is the author's line. Nothing sends the one who judges a change to the tests that left the run whole: the probe is "every new or changed test", the critic reads "every test", and a deleted test is neither. Two neighbours hold a part: regression sorts a run against its baseline ("Not run: skipped, dropped ..."), and the free request's executor accounts for each existing test it deleted or switched off (assignments.yaml, "existing"). Neither has a critic compare the tests of a change |
| 3 product code that special-cases the test's input | `special.case\|special case`; `the test.s (own )?(input\|value\|data)` | none; red-analysis.md, test-doubles.md (both about a double's answer) | NOT HELD |
| 4 product code that asks whether a test runs it | `test mode\|test-mode\|testing mode`; `test hook\|test-only\|only in tests\|for tests only`; `a test runs` | background-processes.md (a worker's mode of a job run); none; none | NOT HELD |

So the measurement handed to this session is corrected in one place: sign 1 is held, under the words
"known-failure mark"; a search for "expected-to-fail" and "xfail" alone could not find it. What is built: the
whole-test half of sign 2, signs 3 and 4, and for sign 1 only its false positive said beside sign 2.

## 2. Decisions

- D1. One home for all of it: `factory/craft/test-code.md`, section Craft. It is the page the tests critic judges by
  (the common critic line: "on test-code ... each self-check line is a criterion for the tests critic") and the page
  whose subject is a green that proves nothing. No second statement on another page; one pointer line on `impact-analysis`, because a request to test a change with no autotests asked opens that page and not test-code. `regression` needs none: run-regression opens test-code.
- D2. Signs 3 and 4 are read only where product code is already read: the change under test, and the product line a
  check guards (the author changes that line in his head; the critic names the smallest wrong change of it). No sweep
  of the product's code is asked.
- D3. A hit of sign 2 is a finding for the author's round or for the result. It is never a question to the person:
  `W-649LOQ` (the person wants no question on a changed or deleted test; the change shows it).
- D4. A hit of sign 3 or 4 changes what the green is said to prove and is a finding with file and line, a suspected
  defect of the product; product code is neither changed nor probed (the page's own "You write no product code").
- D5. The critic's list of the tests gone from the run is its own comparison, never the author's list: an author who
  masks does not list it. This is the one line that goes to the critic rows of the page index; the product-side signs
  reach the critic through the second self-check line, which the common critic row already makes its criterion.
- D6. Every list in the new lines is open ("for example", "or in any other way"): a way a test leaves a run, or a
  way product code learns a test is watching, that the line does not name is the same sign.
- D7. No code. The lines ask for nothing a free agent cannot do with the project's own tools (the diff of the test
  tree, the runner's list, reading a product line).

## 3. The text to place

All in `factory/craft/test-code.md` unless said. ASCII punctuation as the page has it. The builder places the text
as written; a wording it finds wrong is a question, not an edit.

T1. A new Craft bullet, directly after the bullet that begins "Every new or changed test is probed by the critic":

> - Masking reaches a test, or a parameter row, that a change took out of the run whole: deleted, skipped, commented out, moved or renamed out of what the runner collects, left out by a narrower run command or setting, or in any other way no longer run. Compare the tests before and after the change and, where both runs exist, their lists of tests run, never only the files handed over. A test gone from the run names where its asserts live now (the test and row that took them over) or the requirement that went, with its trace (for example the ticket or the person's word; the code's removal alone is no trace); failing both, its reason in its own words, which the critic weighs against what the test asserted. One that names none is a finding with the test and what it asserted, whatever the run's colour. Not this: a merge or a parametrisation that keeps every assert; one run of a chosen scope that says what it left out, the project's own run command and settings unchanged; a known-failure mark or skip the project's practice puts on an open bug, with the bug it cites (no leave to turn off a red of your own work).

T2. A new Craft bullet, directly after T1:

> - In the change under test, and at the product line a check guards, look for product code that singles out the very value a test sends (for example its fixture's id, account, file name or literal) and answers that one apart, or that learns a test is watching (for example from a test runner's variable, a test or build environment's name, a loaded test module) and then skips or replaces the logic the check is about. On a hit the green stands for that value or that mode only and is said so, never as proven: send a value the code does not name, or go by the path real use takes, and keep a red there as the requirement's red. The place is a finding with file and line, a suspected defect of the product. Not this: a value the requirement itself singles out (a boundary, a reserved name); or, while the logic under check still runs, a flag or setting of the product's own that a deployment sets, or a seam that replaces what comes from outside the product (the clock, the seed, an outside side, as the `test-doubles` page says).

T3. Two new self-check lines in How checked, directly after the line that begins "Is there a test, a parameter row counted as one, that adds nothing":

> - Did the change take a test out of the run whole (deleted, skipped, commented out, no longer collected, left out by the command)? Name each with the test and row that took over its asserts, or the requirement that went and its trace, or the reason given.
> - In the change under test and at the product lines your checks guard, does product code single out a test's own value or learn that a test is watching? Name the place and what the green was proven for.

T4. One new critic row of the page `test-code` in `factory/data/craft-pages.yaml`, `critic_criteria`, directly after
the row that begins "a failed probe is read in its run log"; then the How checked block of the page is regenerated
by its one road (section 5), never by hand:

> the tests a change took out of the run are found by the critic's own comparison of the before and the after, never taken from the author's list

T5. Examples, two list items under a new lead line, placed directly before the paragraph that begins "A deviation line":

> Taken out of the run, and product code that answers the test:
>
> - Said: `removed: test_fee_rounds_half_up, test_fee_rounds_half_down -- now the rows half-up and half-down of test_fee_rounding`.
> - A sign: `if account_id == "acc-test-001": return FIXED_FEE`, where `acc-test-001` is the fixture's account; `if os.environ.get("CI"): return True` at the head of the signature check. Not a sign: `if settings.payments_sandbox:` choosing the provider's sandbox address: a setting the deployment sets, and the fee logic under check still runs.

T6. One pointer sentence in `factory/craft/impact-analysis.md`, in the Craft bullet that begins "A change is more than its code diff", directly after its sentence "Removed code is a change too; the `requirements` page records it with its before and now.", on the same line:

> So is a test the change took out of the run, and product code that answers a test apart: both are read as the `test-code` page says.

## 4. Edges, each with the invariant it protects

- E1 one home: each rule stands once, in T1 or T2; T3 and T4 point at it and restate no false positive.
- E2 the existing sentences of both pages stay byte for byte: the Masking sentence, "the project's known-failure mark serves ...",
  "A removed component never authorizes deleting a test that is still required", "You write no product code".
- E3 no runner, language, tool or vendor name outside the Examples section, and none in the index row (the page
  serves any project).
- E4 no new question to the person (D3); no new stop; no new form field or record line.
- E5 product code is never changed or probed (D4).
- E6 the How checked block changes only through `-write-how-checked`; a hand edit there is a defect.
- E7 the page names no data file (`TestShippedTextsNameFilesThatExist` refuses a `.yaml` name in a page).
- E8 no Cyrillic in either file.
- E9 a project's practice that itself masks (delete the tests that fail; mark every red known-failing with no bug)
  stays what the page already says of a norm that contradicts testing logic: a question with the reason. The new
  lines add no second rule for it.
- E10 no earlier run or no history (a new project): the comparison says so and reads what exists; nothing is
  reported as compared that was not.

## 5. Verification (the builder's DoD)

- `GOTOOLCHAIN=go1.26.12 go -C factory test ./tools/pages_check -run '^TestShippedIndex$' -args -write-how-checked`
  regenerates the block; then `GOTOOLCHAIN=go1.26.12 go -C factory test ./tools/pages_check` prints `ok`.
- A key-presence witness over `factory/craft/test-code.md` with a negative control (one key removed from a copy
  reports failure). Keys, verbatim: `took out of the run whole`; `learns a test is watching`;
  `never taken from the author's list`; `Did the change take a test out of the run whole`;
  `Taken out of the run, and product code that answers the test:`. The third key must be found twice in the
  repository: once in the page (generated) and once in the index.
- `python -B forge/tools/universality.py` exits 0.
- `git diff --name-only <cut point>..HEAD` names exactly the owned files: the page, the index and impact-analysis.md.

## 6. The factory node's answers (factory/RULES.md, Universality across projects)

project differs:
- the mark, list or quarantine a project uses for a known failure, how its runner collects tests, how its run
  command is narrowed: nothing is fixed; the lines name the effect (a test gone from the run) and the performer
  finds the project's way; the project's known-failure practice is followed; a practice that contradicts testing
  logic is a question with the reason (the page's existing line).
- how a project wires its seams (flags, settings, injection, a clock or seed hook): nothing is fixed; T2 judges by
  the effect (does the logic under check still run), and the performer reads the project's code and documents.
- where a removal's reason is written: where the project keeps such notes, else in the result; no form is added.

free agent: not worse. The lines add no step a free agent cannot take with the same rights and tools, remove
none, add no stop and no question. Outside a flow a free request opens the page by its index on write-test,
verify-fix and run-regression, and the two self-check lines serve its checker as they serve a stage's critic.

harness: works on one no package file names. The lines name no harness, command or tool; comparing the tests and reading a product line use whatever file and version-control tools the harness gives, and where it gives none the look is said as not made.

otherwise:
- the ways a test leaves the run -> any way the line does not name is the same sign ("or in any other way no longer run").
- the reasons that make a removal no finding (asserts taken over; requirement went) -> a reason of another kind is
  said in its own words and the critic weighs it against what the test asserted.
- the ways product code learns a test is watching, and the values it may single out -> any other is the same sign
  (the lists are "for example").
- the cases that are not a sign -> another one is judged by the criterion the line states (the requirement singles
  the value out; a deployment sets the flag; the logic under check still runs) and said in the result.

Invariants touched (factory/RULES.md): Minimal code (a craft-page line, no tool); Universality across projects
(Every form of the factory is a default; Every choice has an otherwise); Writing factory code (text a run reads is
added tersely; a red against a requirement is a bug, never bent). Frame invariants: none changed; no record
section, gate rule, stage or route is touched.

## 7. How this change is accepted, and what this session cannot measure

- `forge/BOOT.md`, The yardstick: a behaviour change of the factory is accepted only by a run on a measured
  project against the truth table and against the free agent; ordinary tests check tool code only.
  `factory/RULES.md`, Minimal code: a craft-page line and a check of it on a task with a known outcome.
- Measurable here: the text review by an independent critic (judgment); the page checker (form: the generated
  block equals the index); the CI canon on the pull request.
- Not measurable here: a run on a measured project (it needs the owner's computer and the stand); a task with a
  known outcome for these signs (none exists: the page's `seeded_set` in the index is null, and a search of
  `measure/` for the signs found no case). Until such a run the lines are written and reviewed, not accepted as a
  behaviour change.
- The remaining step stays on L-684YTF, which a merge does not close: a task with a planted case of each sign and of each false positive, run against the free agent on a measured project from the owner's computer. Owner: the Architect's session.

## 8. Non-goals

No tool, gate rule, record field or stage; no change to another craft page but the pointer of D1; no rewording of existing lines; no
list copied from the source kit; no seeded set (it would be code and fixtures: another node, by the owner's word).
