# Re-review t-11181TSQ: the fix diff against the first verdict (L-684YTF)

Reviewed: pages `git diff e477b4cf..b13b32a5` (three files); spec `git diff db0442d0..247f6062`; decisions file, line D17, as it stands uncommitted. Only the fix diff was reviewed.

overall: fit_with_fixes -- all eleven fixes are in place as worded and the three ways past the check are closed; four small points remain (F12 to F15), none blocks the merge

## The eleven fixes

F1: fixed -- `factory/craft/test-code.md:14`, "(for example the ticket or the person's word; the code's removal alone is no trace)"
F2: fixed -- `test-code.md:14`, end of the bullet, "(no leave to turn off a red of your own work)"
F3: fixed -- `test-code.md:15`, "while the logic under check still runs" now governs the flag and the seam alike
F4: fixed -- spec section 6, the `harness:` paragraph, as worded
F5: fixed -- `factory/craft/impact-analysis.md:14`, directly after the "Removed code" sentence; spec D1, section 5 and section 8 as worded
F6: fixed -- (a) and (b) in `test-code.md:14`, (c) in the first new self-check line; two consequences of (a) and (b) are F12 and F13
F7: fixed -- `test-code.md:15`, "go by the path real use takes"
F8: fixed -- all six cuts made: the critic row's second half (index and regenerated block), T2's first sentence, "you change no product code", "this page's own way", "Whoever judges a change", the "Not said" example
F9: fixed -- spec section 1, end of the sign 2 cell, as worded
F10: fixed -- decisions file D17; it says "about 4690 words (the critic's count)" where the text said "4690", same substance; see F15
F11: fixed -- spec section 7, last item, as worded

## New points, all from the fixes

F12: not blocking -- `test-code.md`, How checked, the line "Did the change take a test out of the run whole", and T3 in the spec. F6(a) added "skipped" to the Craft bullet and not to this line, whose list has no "for example" and is the criterion the tests critic judges by. Input: the change puts a skip on a green test; the critic answering this line literally says "none". The Craft bullet still holds it. Replace `(deleted, commented out, no longer collected, left out by the command)` with:
`(deleted, skipped, commented out, no longer collected, left out by the command)`

F13: not blocking -- `test-code.md:14` and T1 in the spec. The words of F6(b), mine in the first verdict, can be read too widely. Input: the change edits the project's CI command to leave out the billing tests and says "left out: billing", no reason. The bullet's first sentence makes it masking; "a run of a chosen scope that says what it left out" can be read as excusing it. It does not block: the left-out part is said, and a setting is not a run. Replace `a run of a chosen scope that says what it left out;` with:
`one run of a chosen scope that says what it left out, the project's own run command and settings unchanged;`

F14: not blocking -- spec, sentences the first verdict did not word. (a) The header says "its fixes F1 to F11 are applied here"; F10 is not in this file. Replace `its` (line end) `fixes F1 to F11 are applied here` with:
`its fixes F1 to F9 and F11 are applied here, F10 in the decisions file`
(b) D5's added clause ("the product-side signs reach the critic through the second self-check line, ..."): true, it follows from F8.1; keep. (c) T6's lead and "of both pages" in E2: needed to carry F5; keep. In the pages there is no sentence the verdict did not word.

F15: not blocking -- decisions file D17 omits the second page F5 made grow. Replace `test-code.md grows from 4103 to about 4690 words (the critic's count), and` with:
`test-code.md grows from 4103 to 4690 words and impact-analysis.md from 2608 to 2635 (wc -w), and`

## Inputs traced through the fixed text

| Input | Result |
|---|---|
| a feature deleted with its test, no ticket | the code's removal is no trace; no home for the asserts; a stated reason is weighed, none is a finding: right |
| a removal the ticket names | requirement gone, with its trace: no finding, right |
| merged tests, every assert kept | "Not this", and the new place is named: no finding, right |
| one's own red skipped with a bug | the exemption is refused by its own bracket, and line 16 says "not turned off": a finding, right |
| a known open bug marked by the project | exempt with its bug: no finding, right |
| a chosen regression scope, left-out part said | exempt: no finding, right; the wide reading is F13 |
| `auth_bypass`, true only on the test stand | the checked logic does not run, so the flag exemption falls: a sign, a finding, right |
| `payments_sandbox` | a deployment's setting, the fee logic runs: no sign, right |
| a clock seam | replaces what comes from outside, the logic runs: no sign, right |
| a boundary value | the requirement singles it out: no sign, right |

class completeness: the first verdict's line stands; two members of the class were opened by the fixes, both small: "skipped" missing in the self-check twin (F12) and a narrowed project command passing as a chosen scope (F13); neighbours walked: `test-code.md` lines 13, 16 and 34, `regression.md` on scope, the critic rows
probe: none -- page text only, and the dispatch forbids a probe
otherwise: a removal reason of a third kind -> weighed, now in the self-check too; a left-out part said with no reason -> F13; a flag set only on the test stand -> a sign
replacement texts: F12 to F15 re-read in place; not re-read: none. F13's text on two inputs: a one-off regression scope -> still no finding; a narrowed CI command -> needs a home, a trace or a reason, else a finding.

## Trail

- Page equals spec: a script compared every quoted line of the spec's section 3 with the pages. T1, T2, both T3 lines, T4, all three T5 lines: 1 hit each in `test-code.md`; T4 also 1 hit in `craft-pages.yaml`; T6: 1 hit in `impact-analysis.md`. Control, the same lines with a character added: 0 hits.
- `git diff --numstat db0442d0..b13b32a5`: impact-analysis.md 1/1, test-code.md 10/0, craft-pages.yaml 1/0. The one changed line of `impact-analysis.md` keeps its old words and only gains the sentence (word diff).
- Both pages: 0 non-ASCII characters, 0 CR.
- `wc -w`: test-code.md 4103 at db0442d0, 4760 at e477b4cf, 4690 at b13b32a5; impact-analysis.md 2608, 2608, 2635.
- `GOTOOLCHAIN=go1.26.12 go -C factory test -count=1 ./tools/pages_check` at b13b32a5: `ok factory/tools/pages_check 0.201s`.
- Worktree `git status --porcelain`: empty; head b13b32a5.
- Not looked at: `universality.py`, `rows`, CI (the builder's layer); decisions file lines other than D17 were read, not judged.
