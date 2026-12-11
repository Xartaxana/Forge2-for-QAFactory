# Regression page rewrite (t-10089PKP)

dispatch check: clean (claims read against the page; fits; nothing outside owns; mechanism: none)

Verdict: DONE. factory/craft/regression.md rewritten around places at risk (owner's order as backbone, nine additions each once, P24 list rules kept for the covered part, direct request kept, story route never runs). Headings unchanged; How checked line kept.

Seams: report.md "Left with you" (line 37) names the regression scope and per-item checks: agrees. automate.md line 11 uses "regression: yes/no" as a reason label for automated checks: agrees, no clash. Neither edited.

Cap: factory code lines n/a (text only); estimate: none.
Invariants: RULES.md sections walked: Universality (forms are defaults), Continuity. project differs: n/a -- package-internal page; the list form is a default under the index's common rule. free agent: no, a free agent would do the same.
Readers (craft-pages.yaml, two archive docs) name the page, not its wording.

similar: grep -ril "regression" factory/craft -> automate.md, report.md, regression.md; each: differs: they point to the list, not define it.
friction: Read/Edit/Bash: 6 calls, 0 refusals.
carry: C2-3 -> skipped per dispatch.
