# Batch D report (t-10109PKP)

dispatch check: (1) false: the spec says the boundary bullet "stands on both pages"; manual-pass.md has no boundary bullet (search `oundary|-1 and` over factory/craft: deep-look.md:13 only; positive control hit there). (2) conflict: D7 says "replace" on manual-pass, the witness demands "ordered range" there, yet there is nothing to replace; adding a bullet is a design decision. (3) none. (4) mechanism: not printed; none touched.

Items
- D1 DONE deep-look.md (oracle bullet)
- D2 DONE deep-look.md (mission bullet; usage scenarios block after the guest example in the where-bugs-hide list, four scenarios, one "what must hold" line). Note: spec said "Examples section"; the scenarios are placed after the list of ways, which sits in Craft, since the page's Examples section holds a different four-item list with the same guest example -- QUESTION: move the scenarios into Examples?  Actually placed in Craft; owner/Lead to say.
- D3 DONE manual-pass.md (new bullet before the breach bullet); deep-look.md last Craft bullet points to it.
- D4 DONE deep-look.md (bugs-hide list)
- D5 DONE manual-pass.md (first sentence of the perception bullet widened); deep-look.md error-message bullet.
- D6 DONE both Outcomes.
- D7 PARTIAL: deep-look.md done (last sentence kept); manual-pass.md NOT DONE -- no bullet there. Question: add the new bullet to manual-pass Craft (one rule on a page that had none), or drop it from the manual-pass witness? Witness result: only "manual-pass.md: missing 'ordered range'" remains.

Verification run (after last edit): witness prints `manual-pass.md: missing 'ordered range'` (exit 1); deep-look.md passes all keys.

factory/RULES.md pass: Minimal code (text-only craft lines, no code); Text a factory run reads (terse additions, no cap); Universality (project differs: the pages fix no path or format; free agent: n/a, wording only); Requirements unit (D1 oracle names a named source, quoted -- matches Continuity: "a new expectation names its oracle"). No invariant touched.

Siblings (not edited): check-selection.md:63 "Edges of input: empty, one character, the maximum, one past it, spaces only..." lists classes unconditionally while D7 says take those that fit the field's type -- mild tension. manual-pass.md "Never send the same steps again unchanged" (stopped step) vs D3 "repeat it once from a clean start" (a confirmation of a found breach): different cases, no edit.

similar: grep -ri "clean start|fewest" factory/craft -> none beyond the edits; each: n/a. friction: Read/Edit/Bash: 0 refusals, ~14 calls | not measured otherwise.
carry: skipped -- craft page wording edits, no carried mechanism
Size: factory code lines n/a (no code); estimate: none
