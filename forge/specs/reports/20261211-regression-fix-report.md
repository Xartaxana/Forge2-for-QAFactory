# Regression page fix round 1 (t-10089PKP)

F1: fixed factory/craft/regression.md Craft "Order the list by risk" (critic's first replacement, Lead ruling)
F2: fixed factory/craft/regression.md Examples, first paragraph (replacement as written)
F3: fixed Craft "Each place on the list says" ("how it may suffer from this change")
F4: fixed Craft "Work in this order" (replacement as written)
F5: fixed Outcome (quoted sentence replaced)
F6: fixed Craft "An uncovered place of high priority" bullet
F7: fixed Craft "The covered part of the list" bullet
F8: fixed Craft impact bullet ("older app versions" removed) and schema bullet
F9: not fixed: concerns the previous builder's report forge/specs/reports/20261211-regression-rewrite-report.md, outside owns; not blocking
S1: fixed factory/craft/requirements.md "Linked bugs" sentence only

dispatch check: clean
similar: grep -n -i "regression" factory/craft/*.md -> automate, report, check-selection, questions, requirements, regression; each: differs: only requirements.md clashed (S1, changed too); the others use "regression" as the suite or as a report note
friction: Edit x10, no refusals | n/a for other tools
