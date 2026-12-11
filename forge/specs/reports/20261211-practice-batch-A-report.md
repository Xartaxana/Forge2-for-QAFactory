# Batch A report (t-10103PKP)

dispatch check: clean (edits spec and three pages read; all named old sentences found once).

Items: A1 DONE requirements.md (added to the expected-value-source line); A2 DONE exploration.md (old sentence replaced); A3 DONE requirements.md (before "Work an example by hand"); A4 DONE report.md (DoD line after delivery word); A5 DONE report.md (three values reworded "from the testing side", release decision with the person; the good-verdict example "Not ready to ship as is" reworded too); A6 DONE exploration.md.

Witness: `python -B .../edits-1/witness.py /home/user/wt/t-10103PKP A` -> PASS (run after the last edit).

factory/RULES.md pass: read whole. Touched sections: Text shown to a person / Delivery and reporting (report verdict wording keeps the three verdicts as three words; no blame shift), Continuity (oracle sources named and quoted), Universality (DoD line is "where the project keeps one"; project differs: the performer finds it; free agent: no worse). Changing the factory: no code, no invariant broken. Text added tersely.

Siblings: requirements.md "The oracle is the requirements or an approved decision" (same page, not contradicting but narrower than A1/A2; left). RULES.md Delivery line names `after_checks` verdict (a code word, fits).

Nonblank code lines: 0 (text only; estimate: none).

similar: grep -rn -i "ready once\|oracle is the" factory -> 3 hits (RULES.md, exploration.md, requirements.md); each: changed too | differs: RULES.md is the verdict table, not page wording | differs: same page, see siblings.
friction: Read/Edit tools: n/a -- no tool a role calls changed; 0 refusals in my run.
carry: skipped -- craft page wording edits, no carried mechanism
mechanism paths touched: none.
