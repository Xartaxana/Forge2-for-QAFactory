# Review: craft practice batches A, B, C, E (t-10107PKP)

Reviewed: w/merge-20261211-practice at 29ae3aa (base 8bb1ed0), worktree /home/user/wt/merge-20261211-practice. Spec: forge/specs/20261211-craft-practice-edits.md; owner's word W-503PKP.

overall: blocker -- 6 blocking findings (F1-F6), 7 non-blocking (F7-F13); failure_class: spec (F1, F2 come from the spec's own edit text, F3 from the misplaced sentence, F4-F6 are siblings the spec did not list; each builder did its batch as written and reported F3/F4 as out of owns)

## Verdict lines

- A1: blocker -- done as specified (requirements.md, oracle-source line); leaves four sentences contradictory (F5)
- A2: fit -- old sentence replaced as written (exploration.md)
- A3: fit -- done as specified (requirements.md, Techniques)
- A4: fit -- done as specified (report.md)
- A5: fit_with_fixes -- done; the good example "Not ready to ship as is" was changed beyond the spec, correctly (it was the release call A5 removes); the same values stay unreworded on two other places (F8)
- A6: fit -- done as specified (exploration.md)
- B1: fit -- in "Where bugs hide", Permissions bullet
- B2: fit_with_fixes -- owner's change kept (own assertion, may share one case); the replaced sentence says "never share an input", which reads as a field (F10)
- B3: blocker -- done as written, but the relation assert passes on two refusals and contradicts test-code's relative-result rule (F6)
- B4: fit -- pair per condition under Decision tables; "every state it can take" (owner's change) as its own bullet
- B5: fit -- levels.md; consumers not repeated
- B6: fit -- pairwise sentence replaced as written
- B7: fit_with_fixes -- both sentences fitted; the levels.md Outcome still says the lowest level that can observe (F11)
- C1: blocker -- done as written on test-code.md and stand.md; "is flaky" contradicts red-analysis (F1)
- C2: blocker -- in-order rerun done; "Only a suspected test is rerun" goes beyond the owner's word (F2); the flaky example is left contradicting (F4). Kept count of three: correct (see Seam notes)
- C3, C4, C5, C6, C7, C8: fit -- done as specified (C5 as its own bullet beside Mocks: compatible, Mocks orders among mocks, C5 orders before mocks)
- E1: fit_with_fixes -- done, but outside the "Whatever the form, the bug carries" list, so a project template can drop it (F12)
- E2, E4, E5, E6: fit -- done as specified
- E3: blocker -- done as specified on bug.md; the red-analysis flaky example confirms a one-in-four flake with three reruns, which E3's own arithmetic refutes (F4; F13 for the rule line)
- E7: blocker -- manifestations bullet done (every reproduction path); the reason sentence was not rewritten, it lives on red-analysis.md (F3); its first sentence duplicates red-analysis (F9)

Owner's changes in W-503PKP, word by word:
- item 10 ("separate assert, not separate case"): fit -- "with its own assertion ... such attempts may live in one case"
- item 12 ("all states of a toggle, switch, etc."): fit -- "a changed toggle, switch or other setting is checked in every state it can take"
- item 17 ("runs several times and in different order only for flaky tests; a test not suspected is not run several times in a row"): blocker -- the second half is verbatim; "Only a suspected test is rerun" forbids any single rerun, which the owner did not say (F2). The rejected proposal half (rerun every new test before hand-over) is absent: grep "several times" over factory/craft hits only red-analysis
- item 42 ("merged bug lists all found reproduction paths: several field values or steps"): fit on bug.md ("several field values, several step sequences"); the reason sentence it was to replace stays (F3)

one road: fit -- no language, project or case reaches a shared mechanism; text only, no branch
factory node: fit -- each report carries `project differs:` and `free agent:`; severity words, Build line, DoD line are defaults the project's way replaces
duplication and consistency: F1 (C1 twice, two wordings), F9 (E7 first sentence twice); none found beyond them: grep "flaky|rerun|oracle|precedent|ready|contract|stack trace" over factory/craft
code quality: none found -- no code in the diff
tests: fit_with_fixes -- the witness checks key phrases; B's builder ran a negative control (removed "stable interface", witness failed). The E row "Three bugs would be fixed once" GONE from bug.md is vacuous: base bug.md has 0 hits, red-analysis.md 1, so PASS could not show F3 (F7)
architecture / VARIETY: n/a -- no AR invariant, no code, no unknown-value handling touched
hygiene: no non-ASCII in the added lines, no CRLF in base or diff, no ids or source names added (grep of Bolton, Kaner, HICCUPPS, Playwright, BBST, W-50, PKP: 0 hits; control: "item 2" and "fewer" hit)
class completeness: walked the 14 pages for flaky/rerun, oracle/source words, delivery words, severity, working base, lowest level; leftovers named below; deep-look.md "The oracle is a requirement, quoted" stays for batch D (item 2 deep-look part, spec header, executor: lead)
probe: none -- docs-only gate, craft page wording, no behaviour to mutate

## Findings

F1 (blocks) stand.md:15 and test-code.md:36 -- "A check that fails and then passes on a rerun is flaky". red-analysis.md Flaky says the opposite: "Under the number in force it is not flaky yet: the product stays the default", and lists "one green after a red called flaky" as a policy that contradicts testing logic. Input: red, then one green on the stand -> stand says flaky, red-analysis says product. Replace on stand.md:15 with:
"- A check that fails and then passes on a rerun is never a pass: report both outcomes with their evidence and hand it on as a suspected flaky test; whether it is flaky is decided on the red-analysis page. The rerun after an obstacle the screen showed and you cleared (below) is not this case."
and on test-code.md:36 with:
"- A check that fails and then passes on a rerun is never a pass: report both outcomes with their evidence and hand it on as a suspected flaky test; whether it is flaky is decided on the red-analysis page. A rerun after a visible stand obstacle was found and cleared is not this case (the stand page keeps its own rule for it)."

F2 (blocks) red-analysis.md:54 -- "Only a suspected test is rerun" bans a single rerun of any test, against the stand rule "An obstacle the screen shows is cleared and the step run again" and bug.md Confirmed (the same check rerun on the fix build). The owner limited repeated and reordered runs only. Replace the sentence "Only a suspected test is rerun; a test with no sign of flakiness is never run several times in a row." with:
"Only a suspected test is rerun several times or in another order; a test with no sign of flakiness is never run several times in a row."

F3 (blocks) red-analysis.md:96 -- E7's reason sentence "Three bugs would be fixed once and leave two open." still stands; E's builder found it there (out of owns). Replace that sentence with:
"Until the cause was confirmed they were three bugs; as one bug it lists all three inputs, so a fix that handles only one never closes the other two unseen."

F4 (blocks) red-analysis.md:106 -- the "good" flaky case shows "Four isolated runs" (the procedure C2 replaced), and confirms a one-in-four flake "by three reruns" (E3: such a failure passes three runs in four unfixed; three greens in a row come 0.75^3 = 0.42 of the time). Replace the bullet with:
"- The booking test failed once in four runs. Four reruns of that test (counted across the stages), two alone and two in its original suite order, gave three greens and one red, in suite order; the mechanism: two checks share one booking slot (shared state). No repair has been made yet, so the obligation is not verified: it stays out of "proven" even if a later run is green, and the report shows the mechanism and the four runs. If a repair gives each check its own slot, it is confirmed by a series of reruns of the new bytes long enough for a one-in-four rate, with the count stated (with no fix, three greens in a row still come about four times in ten), not by one green."

F5 (blocks) A1 siblings. A value found in help text, an earlier version or a standard is "the source", but: requirements.md:53 "The oracle is the requirements or an approved decision"; the one-word list on requirements.md:54 has no word for help text or a standard (spec = "a document the story names"); check-selection.md:104 "a value imported from a precedent the story never states is unknown, not an assertion"; questions.md:44 "When requirements are silent ... the expectation stays open". Input: story silent, API docs say 50 -> A1: source, assert; check-selection: unknown, no assert. Replacements:
- requirements.md:53 first sentence -> "The oracle is the requirements, an approved decision, or another named source quoted as the next line says."
- requirements.md:54, in the word list -> "spec (a document the story names, or one the product publishes or must meet: its help or API docs, a standard or law), precedent (parity with older behaviour or the product's other screens, named)"
- check-selection.md:104 clause -> "a value taken from a precedent with no named, quoted source is unknown, not an assertion."
- questions.md:44 opening -> "When requirements and the other named sources (the requirements page says where to look) are silent on an expected value, show her how it was BEFORE and how it is NOW;" (rest unchanged)
(The word list's one home is requirements.md: grep "precedent" over factory/ hits only requirements.md and check-selection.md, no data file.)

F6 (blocks) check-selection.md:35 and test-code.md:26 -- B3's relation ("a narrower filter never returns more rows") holds when both runs are refused (0 <= 0), so the check cannot fail on a broken product; test-code.md:26 demands "both sides against expected values", which a relation-only source cannot give. Replace check-selection.md:35 ending "assert that relation and quote its source." with "assert that relation and quote its source; each run's base is asserted as working first, because two refusals keep every relation." Replace test-code.md:26 opening with:
"- A relative result (old and new, before and after, side, order) asserts both sides against expected values and the side, or, where the source fixes only a relation between the runs, that relation; a value taken before an action and compared after it, and each run of a relation, needs a base asserted as working and distinguishable from a refusal, because a refusal answers the same twice;" (rest unchanged)

F7 (not blocking; witness, the Lead's script) -- E GONE row checks bug.md for a sentence never there. Replace in GONE["E"] the bug.md entry by `"bug.md": ["blocker -- data or money lost"], "red-analysis.md": ["Three bugs would be fixed once and leave two open."]`, and add to GONE["C"] `"red-analysis.md": [..., "Four isolated runs"]`.

F8 (not blocking, same round) A5 class -- questions.md:37 price words "delivery ready / not ready / ready after your checks" and examples questions.md:68, :76 "the story: not ready."; report.md:15 "A first reason for "not ready"". Replace questions.md:37 words with "ready from the testing side / not ready from the testing side / ready from the testing side after your checks"; questions.md:68 and :76 "the story: not ready." -> "the story: not ready from the testing side."; report.md:15 "A first reason for "not ready"" -> "A first reason for "not ready from the testing side"".

F9 (not blocking) bug.md:47 -- "Different failures are different bugs until one cause is confirmed." repeats red-analysis "Merge only on a confirmed cause" while the same bullet says the red-analysis page decides. Delete that sentence; F3's text carries the reason on its home page.

F10 (not blocking) check-selection.md:44 -- "invalid values never share an input" -> "invalid values never share one attempt".

F11 (not blocking) levels.md:5 -- "Each check sits at the lowest level that can observe the behaviour" -> "Each check sits at the lowest level that can observe the behaviour through a stable interface".

F12 (not blocking) bug.md:15 -- in the carries list, after "the evidence and the repro;" insert " the build or version and the stand;".

F13 (not blocking) red-analysis.md:56 -- E3's rule on its twin: "is confirmed by reruns of the new bytes, not by one green" -> "is confirmed by a series of reruns of the new bytes long enough for the observed failure rate, with the count stated, not by one green".

## Seam and class notes

- C2 count of three: the spec's replacement text dropped it, but the same bullet ("replaces the number three") and the next ("Under the number in force") read it; the owner restricted who is rerun, not how often. Keeping it is the safe way and fits the consumers.
- report.md example rewording beyond the spec: required by A5 (the example showed the removed release call).
- RULES.md Delivery keeps `after_checks` (ready once the person finishes the checks): a code word, not page wording; same meaning; no change.
- Owners of the fix round: red-analysis.md, stand.md, test-code.md (batch C's pages: F1-F4, F6, F13); requirements.md (A: F5), check-selection.md (B: F5, F6, F10), questions.md (no batch owned it: F5, F8 -- the Lead assigns), bug.md (E: F9, F12), levels.md (B: F11).

## Spot-checks

- E7 sentence location: base bug.md 0 hits, base red-analysis.md 1 hit (git show 8bb1ed0) -- E report's claim holds.
- C report's sibling note (isolated example) and A report's note (requirements oracle line) hold; both are F4, F5.
- B report "no contradicting sentence": not reproduced for B3 (F6).
- Witness on the merge tree: A PASS, B PASS, C PASS, E PASS.

## Trail

- Read: edits spec; W-503PKP words; proposals items 2, 8, 16, 17, 34, 42; four reports; witness.py; RULES.md Universality and headings; full red-analysis.md, bug.md Craft and Examples, test-code.md Craft, check-selection.md 31-60 and 100-106, requirements.md 49-57, exploration.md, report.md 5-60, stand.md 10-25, questions.md 25-80, levels.md 3-15.
- `git diff -U0 8bb1ed0..29ae3aa -- factory/` (10 pages, 133+/18-).
- `python -B .../edits-1/witness.py /home/user/wt/merge-20261211-practice <A|B|C|E>` -> PASS x4. `git status --porcelain` -> empty.
- greps: flaky/rerun, oracle/precedent/earlier version, ready, contract/consumer, stack trace, source names, non-ASCII, CR (counts above).
