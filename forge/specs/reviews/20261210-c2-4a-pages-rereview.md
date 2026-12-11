# Re-review t-10076PKP: C2-4 first half, fix round (w/t-10067PKP, 4b741d3..30ebae0)

Scope: whether each fix does what verdict 20261210-c2-4a-pages-review prescribes (F1-F10) and adds no new rule. No fresh full review.

## Verdict lines
- F1: fixed -- test-code:13 now gives A22's four rungs in order (broken value; mock answer; inversion only when no other value is known, reason said, kept apart as weaker proof; nothing to substitute -> `impossible`, not proven), plus A34 L7 (a failure that cannot be placed is rerun alone or `impossible`, never counted failed); masking list and "you write no product code" kept; ids add amend:A22 (in line with the A22 `amends:` line that now names C2-4 `test-code.md`). The parenthesis "(a red there shows the check is live, not that it sees the product)" explains "weaker proof"; it adds no rule.
- F2: fixed -- one credentials rule at test-code:34 (A35 L5 + PA-451: fails at setup naming the missing variable, never a skip, never a pass); the clause is gone from :21; PA-23 ("still written ... left to a person") dropped, as the verdict allowed with no Lead ruling. The old wrong anchor `new file beside it` on this bullet is gone too.
- F3: fixed -- manual-pass:12 carries the prescribed sentence word for word; the "one call" clause dropped; "the second digit" instance gone.
- F4: fixed -- ids (W-214, W-492PKP, W-493PKP), no amend:A32 left on the page (grep count 0); the prescribed silent-time sentence verbatim; "that question counts" gone; "in words a person can read and act on". Home per the Lead's ruling (stays on manual-pass), not a finding.
- F5: fixed -- base read before the save, refusal compared with the base, fresh profile per case stated; residual R1 below (the page's own base rule the finding cited is half met).
- F6: fixed -- the regression clause is gone from :36; zero-tests and build-binding kept.
- F7: fixed -- test-code:28 PA-12 sentence and manual-pass:14 oracle sentence dropped; the Examples illustration ("an expected value copied from what the product returned today") kept.
- F8: fixed -- "one group"; "comparing two empty values"; `never for time` moved to the id tail.
- F9: fixed -- "(a run-unique tag where the stand cannot be cleaned)" at :23; "proposed in the test plan" at :15.
- F10: fixed -- :16's search clause merged into :15, the duplicate dropped, "what rests on it waits, other work goes on"; manual-pass:17 "is no pass" with a pointer to the static-state rule below (resolves the :17/:18 clash, no new rule); residual R2 below (an id tail left behind by the merge).
- new rule in the diff: none found -- every added clause traced to its finding's prescription or to the page's existing rule (see Spot-checks).
- overall: fit_with_fixes -- 0 blocking, 2 minor (R1, R2), both fix before merge, one-line edits each.
- tests (Q5): none -- judgment text, `test: none` in the card.
- probe: none -- docs-only gate, no new behaviour in code.
- duplication and consistency: none new found: grepped both pages for `amend:A32`, `parametris|extend`, `test plan`; the F2/F6/F7 duplicates are removed.
- code quality: n/a for code; the example code in R1.
- one road: fit -- the fix adds no language or project branch; the Python idiom left Craft (F8).
- factory node: unchanged from the first verdict (fit); the fix touches no `project differs:` / `free agent:` answer.
- VARIETY: fit -- unknowns still said (no build before the change, nothing to substitute -> `impossible`, a silent time requirement), never a pass or a block.
- class completeness: walked each fix's neighbours in the same bullet and the id tails the merges moved (R2 found); the F5 example against the page's own :26 and :17 (R1 found).

## Findings

R1 (minor, fix before merge; not a blocker) test-code:54-60, the good example still lets a refusal answer the same twice. F5 cited the page's own :26: "a value taken before an action and compared after it needs a base asserted as working and distinguishable from a refusal". The fix reads `before` but never asserts it differs from the refused outcome. Input: a fresh profile whose display name is empty (a new profile before a name is set); the product's bug clears the stored name on a refused save. Case `empty`: `before == ""`, `save_name("")` -> reason `required` (first assert green), `stored == ""`, `want = before = ""` -> green, though the clearing would be red from any non-empty base. Fix: the fixture gives a known non-empty name unlike every case's input, asserted before the action (e.g. `assert before not in ("", name)`, with a message naming the base) -- the page's own rule, no new one.

R2 (minor, fix before merge; not a blocker) test-code:15-16, id tail left behind by the F10 merge. A32 L13 (part10, anchor `extend or parametrise`) carries search first, extend or parametrise, a new file only for what nothing covers, name the search, and the norms. After the merge the search, new-file and extend clauses sit in :15 under `(refs:A13, slices:A5)` with no A32 id, while :16 (norms only) keeps `amend:A32 \`extend or parametrise\`` -- an anchor whose phrase no longer appears in any rule text (grep "parametris|extend": only :15's rung (2) "extend its assertion or parameters", :16's own id tail, and unrelated :18/:21/:22). Fix: add `amend:A32 \`extend or parametrise\`` to :15's id tail; :16 keeps `amend:A32` (the norms half of L13) with no anchor, or an anchor its text holds.

## Seam and class notes
- F4 (d) also named "covered" as beyond W-214 and A32 L4; F4's fix line did not ask to drop it and the builder kept it. Not raised: a message covered before it can be read fails the same "a person can read and act on it" test (W-214: "Если что-то показывается, то оно показывается для человека"); it adds no trigger. Marked here so the Lead can rule; the decision is the Lead's.
- manual-pass:21 now says "read and act on" twice in one sentence (the head and the prescribed "in words a person can read and act on"); the repetition comes from the first verdict's own prescribed text and is not wrong; no finding.
- The new fix report (forge/specs/reports/20261210-c2-4a-fix-report.md) matches the diff line for line; it does not mention R1/R2 (they are new here).

## Spot-checks
- A22 text (part4-2 A22 Delivers) read against test-code:13: rung order, mock rung, inversion "reason written (P30)", `impossible` "Not proven" -- all present; A22's "never the expected value, the matcher or the message" is not restated: within the prescription ("A22's four rungs in that order"), not a finding.
- PA-451 (package-agents.1.md row): "errs when the name is missing, never skips" == test-code:34 new sentence. PA-23 row: "A test blocked by this stand is still written and a person runs it elsewhere", home C4-4 -- the dropped sentence is that row.
- W-214 read (words.py show W-214): the perception sentence's substance unchanged by the fix.
- English and line ends: Cyrillic count 0 in both pages (control string "Просто" gave 6); CR count 0 in both (LF kept, as before).
- `amend:A32` on manual-pass: 0 hits (control: `amend:A33` hits on the same page).

## Trail
- Read: dispatch rr-c24a.txt; verdict 20261210-c2-4a-pages-review.md whole; the fix diff whole (`git diff 4b741d3..30ebae0`, 3 files, +32/-16); test-code.md lines 1-12 and 36-74 after the fix; part4-2 A22 (heading, amends, Delivers, edges); part10 A32 L13 row; package-agents.1.md PA-21, PA-23, PA-451; words.py show W-214.
- Commands: `git status --porcelain` in the worktree -> empty; `git log --oneline -5` -> 30ebae0 head over 4b741d3; greps `parametris|extend`, `test plan` (1 hit), `amend:A32` on manual-pass (0); the Cyrillic and CR count script above.
