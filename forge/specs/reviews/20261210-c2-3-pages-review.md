# C2-3 pages review (task t-10073PKP, critic)

Reviewed: branch w/t-10066PKP at 9d64abb, worktree /home/user/wt/t-10066PKP (5 files, +316: the four pages and the builder report). Card C2-3 (part2b) with C2-1 (form, map) and the amending cards A7, A8, A15, A25, A26, A29, A31, A32, A33.

## Verdict lines

- factory/craft/check-selection.md: blocker -- the A31/A32 K1 anchors `control that writes` and `independent channel` are missing; the `test_plan` default form that C3-5 places on this page is absent; refs:A15 is tagged on the wrong rule; the self-check lacks PA-127; the impact rule points to a list that does not exist (F2, F3, F4, F5, F6)
- factory/craft/levels.md: blocker -- K5: the page keeps its own five-boundary level list. That list includes a rung (component) that record-schema lacks and leaves out two it has (manual, exploratory) (F1)
- factory/craft/automate.md: blocker -- the A32 L11 anchor `runs many times` is missing (F2); the mock-source list is copied from its data file (F11)
- factory/craft/regression.md: fit_with_fixes -- an invented rule (L13) and a double inside the page (F8, F9)
- tests: n/a -- the card says `test: none` (judgment text). The builder's witness checks headings, Cyrillic and ids, with a negative control. It does not run the A31/A32/A33 K1 anchor checks (F2)
- one road: fit -- no language, runner, tracker or project branch in any Craft section (my grep shows it, with a positive control); pytest appears only under automate `## Examples`
- factory node: fit -- C2-3 carries `project differs:` and `free agent:`; each page's Outcome states its forms as defaults under the common rule
- VARIETY: fit_with_fixes -- an unknown level word becomes `other` with words (check-selection L102), and an unknown boundary becomes a named gap (levels L9). F1 removes the page's own list, which would otherwise produce a word ("module-level") with no rung
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the doubles are listed in F8 and F9; automate L25 copies a closed vocabulary (F11)
- CODE QUALITY: n/a -- no code
- class completeness: walked the source sections that A31 L13-L17, A32 L1-L20 and A33 L17 cite whole (case-designer: Where bugs hide 14 and Techniques 13; strategist: Where bugs hide 15 and Techniques 16; case-critic: 6 bullets, the dimensions and PA-122/126/127). Walked the digest source ranges of refs:A8, A9, A10, A11, A12, A14, D4 and slices:A6, A23, A24, D1, and the neighbours on the same page (every bullet of all four pages). The leftovers are F4-F14, all fixable this round
- probe: none -- text-only pages, no new behaviour code to mutate
- failure_class: capability for F1 and F2; spec for F3 (the given basket left out the C3-5 line that places the form)

## Findings (all are fixed before merge; B = blocks)

F1 (B) levels.md L9 (with L26 in Examples). Rule: "Classify a check by what it really runs through: isolated code; a real module with its outside substituted; real collaborating parts or storage; a public service contract; a user path...". Source: coverage-design.md § Levels by execution boundary (refs:A11, slices:A6). Against it: card K5 ("holds no level list of its own ... cites the default rungs") and part3 C3-1 `levels: [unit, api, integration, e2e_ui, manual, exploratory]`. The sentence is the old five-level list (unit/component/integration/api/e2e-ui) with the names taken off. Failure: following the page's own example, "a router tested with its services mocked" becomes a "module-level" check, and no rung exists for it. Fix: keep the boundary rule ("from the execution boundary, not the directory, language, helper or page object; channel, runtime and framework kept apart; an unknown boundary is a named gap"). Drop the enumeration and the "module-level" wording. Add: "a boundary no default rung fits is written as other with words". In L26, name the rungs the way the data file names them, or just "the matching default rung".

F2 (B) A31 and A32 K1 (FORM KEYS, common). The builder report attaches no anchor run. Searching case-insensitively in the named pages (control: the same command found `working base` 2, `seed the defect` 1, `names its risk` 1):
- check-selection `control that writes` = 0 (A31 L13; L26 reads "a control that does write");
- check-selection `independent channel` = 0 (A32 L4; L32 reads "an independent observation");
- automate `runs many times` = 0 (A32 L11; L11 reads "will run many times").
Fix: reword the three rules to hold their anchors. Attach the K1 run (anchors quoted before the run, `zz no such rule` as the negative control) for A31, A32 and A33.

F3 (B) check-selection.md `## Examples`. C2-1 Delivers says Examples hold "the default forms C3-5 places on the page". Part3 C3-5 Delivers places "`test_plan` on `check-selection`" and gives its items in the `test_plan` table row (plus the amendment items: A26 "exploration: goal and time cap", Environment by A9, Where tests go by A2/A7). C3-5 owns no craft page, so the page's owner writes it. Fix: add the `test_plan` default-form example from those items, in the story's words, with no field names.

F4 check-selection.md L36. The ladder rule is tagged `(refs:A15, amend:A15)`. But refs:A15 in the references digest is "Case form: numbered Then items ... per-Then oracle source; expected value from requirement, never from code" (artifact-contract.md:54-78). That is not the reference ladder, which is the A15 card. pages_check would count refs:A15 as homed on a rule that does not carry its content. Fix: move `refs:A15` to L31 ("Every Then is observable and has an oracle grounded in the requirements"), which carries it, and keep only `amend:A15` on L36.

F5 check-selection.md L22. Rule: the damage class has "its own list in the factory's data; priority is derived from the damage class". No spec card defines such a list (`grep -i "damage class|impact_class"` over the specs finds only A35's bug severity). C3-1 has no priority field and no damage field. Failure: the performer is sent to look up a list nobody wrote, and the critic would judge against it. Fix: define `impact` (refs:D4, the risk-policy reading, kept as written). Name the kind of harm in words inside the hypothesis. State refs:A8's point in craft terms: "the order of work comes from impact and likelihood, never from a priority typed by hand". Drop "its own list in the factory's data".

F6 check-selection.md self-check (L93-L103). A32 L17 carries "its § Techniques bullets of PA-122, 126, 127". PA-122 is at L95 and PA-126 at L98. PA-127/PA-491, "Follow one requirement end to end: register, check, Then; a hand-over that loses a word of it is a finding" (ledger: advice -> check-selection, A32 L17), is missing. The builder's report does not list it as dropped. Fix: add it as a self-question.

F7 check-selection.md L67 "Expected from the implementation ... A Then true before the change ...". A32 L2 excepts both of these designer bullets (PA-164 found -> C3-8; A33 L16 -> `test-code`). FORM: "cited there, not rewritten". Fix: drop L67. The Outcome's "never the code" and L21 already cover the plan-side meaning.

F8 Doubles inside a page (C2-1 "each rule once"). Fix each by merging into one rule, or turning the self-check line into a one-clause question that points to the rule:
- the walked path, three times: check-selection L33 "Reuse the path the first look walked", L53, and L102;
- a Then answers its own requirement, three times: L33, L51, L101;
- time tolerance and "cannot tell", twice: L63 and L101;
- a precondition with a giver, twice: L34 and L99;
- the radius beyond a text search, twice: L11's second sentence ("A text search of the code is evidence, not the radius", in no source line of A8) and L13 (W-220). Drop L11's sentence;
- levels L10 "lowest rung where the behaviour shows" and L11 "prefer the lowest level that observes";
- regression L11 "regression is the existing tests ... within that radius" and L12 "existing tests that defend the blast radius are the recommended regression". Keep from L12 only its "no regression with the reason, never an empty list".

F9 Doubles across pages (siblings: home by the C2-1 map):
- merge candidates and "whether a lower level is possible": check-selection L97 and levels L12. slices:A24 homes it on levels; check-selection L97 keeps a question that points to the levels page;
- regression L13 "A manual check that changes a record other checks read is named with the regression that depends on that record": A32 L10 puts this on `check-selection` (L86, already there). The words "named with the regression that depends on that record" are in no source line (strategist: "says which kind and whether it must be its own"). It is an invented rule; drop it;
- proposed tests: check-selection L37 "only an approved proposed test gets an autotest" and automate L15. A26 sends QUESTIONS to both pages, and `tests` reads only automate. Keep the asking on check-selection and the no-autotest rule on automate; drop that clause from L37.

F10 check-selection.md L63. "its upper bound is never the moment the call returned" leaves out the source's condition, "if the write follows the response" (case-critic 7g, PA-116). Failure: a stamp the server writes before it answers can rightly be checked against the moment the call returned, and the page forbids that check. Fix: restore the condition.

F11 automate.md L25. The list of mock answer sources ("a recording from the real product, a contract, documentation, a person's word, the project's own base, or another source named in words") copies the closed vocabulary `mock_answer_sources` of the expectation-source file (part3 C3-8; A7). C2-1 says such a list is "cited from its data file, never copied". Fix: cite the data file's mock answer sources (with `other` in words), keep "nothing from invention, common logic or the product's code", and drop the copied list.

F12 Source lines lost or changed (C2-2 K2 "nothing lost, nothing added"):
- refs:A12 (risk-policy.md L33-35): "Async negative checks need an action-completion or observation boundary" and "Limited list queries do not prove absence without complete search or a direct lookup". Both are missing from check-selection; add them to the depth rules;
- refs:A14 (test-code-patterns.md L24-25 of the range): "a relative result asserts both sides; cancelling actions assert after each action". Missing from automate, and the report names no home. Carry it, or name its home on `test-code` (C2-4 sibling);
- refs:A8 (automation-candidacy.md L12): "a check with no hypothesis is at most a smoke check, one per requirement". Missing;
- check-selection L79 changes "rarely earn e2e code" to "rarely earn automated code". That widens the rule (a unit check on a badge state is cheap). Restore "end-to-end".

F13 automate.md L32 "run one sample test". The card says this sample is "run by `run_tests.py run`" (evidence by tool, P26). Fix: "run one sample test through the factory's test runner" (no script name).

F14 Tag forms (all pages). The card-body rules carry three forms: `(no id: the owner's word W-402JGZ)`, `(the owner's word W-126, which replaced W-23)`, and no tag at all (check-selection L17, automate L31-L33). "which replaced W-23" is forge history and no craft. Fix: one form for every rule taken from the card's own body (see Q2), and drop the history clause.

## Seam and class notes

- Sibling pages (C2-4): F9's merge rule and F12's refs:A14 lines touch `test-code`; refs:A13's anti-patterns rightly stay there.
- A26 L41's "plan-only ones named as such": every Where bugs hide bullet sits on a plan-only page, so I raise no finding.
- W-216, W-220, W-314, W-402JGZ, W-126 and P24 are each carried as their words say (L12, L13, levels L13, L16, automate L30, regression L9-L10). A25 is deferred with no rule, which is right (W-438JGZ).

## Builder's questions

1. slices:A23/A20 on regression: agreed with the Lead's ruling, not a finding. regression carries no `slices:` token (checked).
2. Tags for rules with no map id: pages_check (C2-1) owns the grammar, and C2-1 defines no id for a card-body rule. Recommendation: the C2-1 builder accepts provenance tokens `W-<n>`, `P<n>` and `C2-3`, written in the same parenthesis form, for example `(W-402JGZ)` and `(C2-3)`. These are never map ids, so K1 does not count them. The decision is the Lead's; until then apply F14.
3. `impact`: C3-1 keeps it untyped, and refs:D4 makes this page its definition. No data file needs a damage list, because nothing reads one (closed variety needs a reader). Recommendation: F5. Do not open a C3-1 list.
4. K5: confirmed. It is a level list (F1), and it contradicts the data file.
5. Dropped readings: agreed for budget, anti-patterns, the D4 merge and "never raise". Not agreed for PA-127 (F6), the refs:A12/A14/A8 lines (F12), and the A32 L2 exceptions written anyway (F7).
6. Siblings: agreed. A33 L17 `mocked away` correctly sits on check-selection.
7. Default forms: C3-5 places `test_plan` on check-selection (F3). The other three pages get no C3-5 form.

## Spot-checks

- Lines and Cyrillic: `file` shows all four pages as ASCII and LF, matching factory/RULES.md (0 CR). My script found 0 Cyrillic characters, no runner, language or tracker word in any Craft section, and only `pages_check.py` (How checked placeholder) and `record-schema.yaml` (K5 citation) as file names.
- Positive control of the name grep: the same regex over the whole of automate finds `pytest` in Examples (verification run).
- The commit touches only the owns and the report (`git show --stat`).

## Trail

Read: dispatch r-c23.txt; part2b C2-1, C2-2, C2-3; part4-2 A7, A8, A15; part6 A26 (amends, Delivers QUESTIONS/NOT ONLY WHAT FAILED, L41-L49); part8 A29 (check-selection line); part5 A25 (lines naming C2-3); part10 head (FORM, KEYS, EDGES), A31 (L1-L21), A32 (L1-L24), A33 (L1-L22), A34 amends; part3 C3-1 `levels` line, C3-5 Delivers and the `test_plan` row; frame §1 line 50, G3.C, traceability rows 302-303; PRINCIPLES P16, P17, P19, P20, P24, P28; factory/RULES.md (Writing factory code, Universality, Continuity); owner-words entries of the seven W ids; references digest rows A1-A15, D1-D8; role-slices rows A6, A20, A23, A24, D1; sources: agents/qa-case-designer.md L14-83, qa-test-strategist.md L14-88, qa-case-critic.md L13-90; references/automation-candidacy.md L1-80, risk-policy.md L1-46, tester-manifesto.md (What to automate), test-code-patterns.md L13-28, coverage-design.md L45-100; ledger rows PA-100..127, 153, 160, 164, 166, 175, 424, 477-491; the four pages whole; the builder report.
Commands: `git show --stat 9d64abb` -> 5 files, 316 insertions; `grep -c $'\r'` -> 0 on all five; anchor grep (F2) -> 0/0/0 for the three anchors, with controls 2/1/1; `grep -i "damage class|impact_class"` over the specs -> part10 A35 only.
