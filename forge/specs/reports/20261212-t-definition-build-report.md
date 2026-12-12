# t-10186PKP N1 build report (definition-and-mechanism-question spec)

dispatch check: clean (OLD/anchors all counted 1 before via apply2.py count; positive control "## What we build and why" 1, variant 0; mechanism: not printed; mechanism paths touched: forge/budgets.json)

Items (all DONE, files: README.md, forge/BOOT.md, forge/FACTORY.md, factory/RULES.md, visual/README.md, forge/budgets.json): r1-r4, b1-b3, f1-f5, q1, q2, v1, g1, g2.
- Applied by critic's apply2.py (apply, then ceil 5976 62081). After: each OLD count 0 (spot-checked README r1, BOOT b2, RULES q2, FACTORY f4 head); v1 stays 1.
- `ls factory/tools`: absent, matches NEW text of r1/f1; no measured-value change.
- Byte check Q: [True, True].
- Witness (td-1) on worktree: PASS. Negative control on base 4419b1c0 (git archive): reports missing/still-there rows, red.
- size_ratchet.py green before N1. After b1-b3: boot_page 5976 (ceiling 6104), rules_coordinator 62081 (ceiling 62209). `--base 4419b1c0` asks only for the two ratchet-raise lines, carried in the commit message.
- wc -c forge/BOOT.md: 4815 before, 5976 after.
- words.py check: green (only listed scope-mismatch lines, no red). rule_cuts.py --base: 0 fragments, 0 ids gone. refs.py check: green.
- factory/RULES.md: 0 CR, 0 non-ASCII. Headings touched: "Universality across projects" (q1) and "Writing factory code" (q2) walked: q2 narrows free-request vs agent-led path wording, no project-specific term added.
- No line cut to fit.
- Config keys: none new (two ceilings raised: boot_page 6104, rules_coordinator 62209).

similar: grep -rn "ceiling" forge/budgets.json -> 2 rows changed, the same two rows the dispatch names; each: changed too (g1, g2). Control: grep finds boot_page row.
friction: size_ratchet/words/rule_cuts/refs/witness: 1 call each, 0 refusals (size_ratchet needs the raise lines in the commit message, as designed).
unproven: CI not run (builder does not start it).
