# Re-review: craft pages, group B, fix round (t-10984SDF)

Fix diff 1dd2bcbd..aaf37273 (1dd2bcbd equals c1b71fdd for the four pages). First review: t-10981SDF, findings F1-F25. `P:n` = line n of the page at aaf37273.

## Verdicts

- accessibility: fit_with_fixes -- F1-F9 closed; one cut leaves autotests with a scanner only (N1), one added fact has no source (N2)
- localization: fit -- F10-F13 closed, nothing new
- command-line: fit_with_fixes -- F14-F21 closed; two sentences the first review itself proposed need a word each (N3, N4)
- no-environment: fit_with_fixes -- F21-F25 closed; the new guard is silent on a side that cannot be told (N5)
- group: fit_with_fixes -- all five blockers closed; N1-N5 do not block the merge, each is a few words and belongs to this round

## Findings of the first review

accessibility
- F1 (blocking): closed -- lines 28 and 117; "not judged" carries the ruling's wording, the assumed target is named a candidate, browser and zoom are said.
- F2 (blocking): closed -- line 53, "any other key its kind takes (Space ticks a checkbox)".
- F3: closed -- line 52. The fixer left the ready text ("set it to ten times the default") for "adjust it over a range of at least ten times the default" and added "before meeting it" and "with no alternative". Better than asked: it is what the Lead's section of the norms study says.
- F4: closed -- clause dropped from line 11; line 27 asks for the list.
- F5: closed -- line 53, "(2.4.11, AA, new in 2.2)".
- F6: closed -- line 58.
- F7: closed -- line 104.
- F8: closed -- lines 35 and 37, both as the norms study has them.
- F9: closed -- 14,970 bytes. The four proposed cuts were made, plus two more sentences and a swapped mistake (see Cuts, N1, N2).

localization
- F10: closed -- line 32, formats are judged in a real locale.
- F11: closed -- line 105, Polish listed, the areas left are named.
- F12: closed -- lines 25 and 102.
- F13: closed -- line 40 (time zone), line 79 (pointer; `test-design` line 101 does hold the rule).

command-line
- F14 (blocking): closed -- line 29, partial failure has its own expectation and leaves the rest to the project's rule.
- F15 (blocking): closed -- line 54 and the word list, line 81.
- F16: closed -- line 69; its wording gives N3.
- F17: closed -- line 19; its wording gives N4.
- F18: closed -- line 57.
- F19: closed -- line 13.
- F20: closed -- row, criteria 2 and 4.
- F21: closed -- here line 24, no-environment line 23.

no-environment
- F22 (blocking): closed -- line 19, and it names the local start too; one gap left, N5.
- F23: closed -- line 55, Google and configuration changes only, as the study's practice 16.
- F24: closed -- line 14; the copied sentence is intact.
- F25: closed -- line 32; both bullets now lead with `- `.

## New findings

N1. accessibility, Autotests (lines 68-71). Not blocking, fix before merge. The cut sentence "Assert keyboard operation and where focus lands too." was the only one there that is not about a scanner (second study, Autotests, `synthesis`). An agent asked for autotests now adds a scan and stops; the page's own example breach (line 115, a control Tab skips) then has no guard. `automate` says nothing of keyboard or focus. Fix, at the end of line 69: ` Assert keyboard use and focus.` Room: line 27, `Also ask which browsers` becomes `Ask which browsers`. Measured in memory: 14,996 bytes.

N2. accessibility, line 95: "Clicking before a keyboard walk: Tab starts there and skips what comes before." Not blocking, fix before merge. Neither accessibility study nor the norms study holds it, and the brief (section 9, item 1) says source or cut. It matches my general knowledge of browsers, so nobody is misled. Fix: put back the sourced one it replaced, which is shorter: `- Taking "the keyboard works" to mean the screen reader works.` The first review proposed cutting that line; restoring it is the cheaper way to keep three mistakes.

N3. command-line, line 69: "run it on scratch data, and one that deletes, sends or deploys waits for the word." Not blocking, fix before merge. Line 81 holds back a delete only "outside a scratch folder", and the example `stockbed remove rose` is such a run. As written, a delete on scratch data waits here and not there. The wording was the first review's. Fix: `run it on scratch data; one that would delete or send outside it, or deploy, waits for the word.`

N4. command-line, line 19: "Conventions on this page come from the POSIX utility conventions, ...". Not blocking, fix before merge. The shell's codes (line 31) and the `LC_ALL` order (line 40) stand in other parts of POSIX (study sources [posixsh], [posixenv]), so a reader citing this line names the wrong document. Also the first review's wording. Fix: `come from POSIX, the Command Line Interface Guidelines and no-color.org.`

N5. no-environment, line 19: "read where its settings point ...: one that reaches a shared or production side waits for the word." Not blocking: the look is ordered and line 77 holds back shared services. But an address that comes from a variable or a secret store cannot be read in the files, and the sentence does not say what then; an unknown can pass as safe. Fix: `one that reaches a shared or production side, or whose side you cannot tell, waits for the word.` Only that run waits; the rest goes on.

## Cuts on the accessibility page

Read against the brief's section "Accessibility: norms and legislation": nothing it needs was removed. The norm order (24-26), standards with versions and levels (29-30), each law with whom it binds, its standard and date (32-40), an unlisted market (31), what stays the organisation's (41) and the ban on conformance and law claims (89, 104) all stand.
- ISO/IEC 40500: only restated WCAG 2.2; no law on the page points at it. Fine.
- "These are quick and not exhaustive ...": the Outcome and line 89 still bar the false verdict. Fine.
- ACT sentence, the example "A name": fine; four examples stand, a result line among them.
- "Assert keyboard operation ...": N1.

## Seam and class notes

- norms ruling: held on accessibility 28, 117 and localization 25; no conformance or law claim added.
- one road, factory node: fit -- the fixes add no project, language or harness condition.
- otherwise: a fault kind not listed (kept, F21); a key not listed (kept, F2); a side that cannot be told (N5).
- variety: fit -- no unknown stops a stage.
- DUPLICATION AND CONSISTENCY: none found in the added text but N3; `library the product` was grepped in the `test-*` pages (one home, `test-design`, now pointed at).
- tests, CODE QUALITY, architecture: not applicable, text only.
- class completeness: N3-N5 were looked for in the other added sentences of the four pages; no more found. The other groups' pages were not read.

probe: none -- text pages, no new code behaviour.

## Trail

- Read: the dispatch header; the first review; the fix diff, whole; accessibility at head, whole; command-line, no-environment and localization at head in the parts around the fixes; the brief, sections 1-4, 6 and 9 (its first half); the norms study from its last sources to the end; the command-line study to its pitfalls; the accessibility part of the second study (conclusions; the rest by grep); no-environment study by grep (practice 16).
- `git status --porcelain`: empty before writing. `git diff --quiet c1b71fdd 1dd2bcbd` on the four pages: same.
- `check_page.sh` on the four pages: `page check: ok` each; sizes 14,970, 13,285, 14,130, 13,461.
- N1's size: replacement applied to the text in memory, no page edited; N2's restore makes it smaller.
- N2's negative: `click` and `starting point` grepped, case-insensitive, in both accessibility studies, no hit on this fact (one unrelated hit of the second word); control: `keyboard` hits in both. The norms study was read, not grepped.
- `keyboard|focus` in `automate.md`: no hit; control: the same pattern hits in the studies.
- Not looked at: web sources behind the studies; the pages in use by an agent.
