# Batch B report (t-10104PKP)

dispatch check: clean (the three pages, all old sentences named in the spec, and the witness exist as described).
mechanism: not printed; paths touched: none.

## Items
- B1 DONE check-selection.md (Permissions and roles bullet: second account of the same role, API, refusal, record unchanged)
- B2 DONE check-selection.md (old "One combined check..." replaced by valid-partitions sentence; new "Invalid values" bullet)
- B3 DONE check-selection.md (relation bullet under what the expected result may rest on)
- B4 DONE check-selection.md (pair-per-condition added to Decision tables; "Settings with a few states" bullet)
- B5 DONE levels.md (contracts bullet; consumers not repeated)
- B6 DONE check-selection.md (Pairwise sentence replaced)
- B7 DONE levels.md and automate.md (stable interface, fitted into the existing sentences)

## Witness
`python -B .../edits-1/witness.py /home/user/wt/t-10104PKP B` -> PASS (run after last edit). Negative control: "stable interface" removed from levels.md -> witness printed "levels.md: missing 'stable interface'"; file restored.

## factory/RULES.md pass (read whole before and after)
Touched sections: Text a factory run reads at every stage (added tersely: kept), Every form of the factory is a default (the added lines are defaults, no form is required of a project), Changing the factory (no code, no invariant touched). No code, tool or config key added. project differs: n/a -- craft wording only, no path/format/limit fixed. free agent: no, a free agent would follow the same practice.
Nonblank code lines: 0 (estimate: none).

## Siblings
Page check-selection line 91 "one check at the lowest level" is compatible. No contradicting sentence found on other pages by grep for the old sentences (positive control: the same grep found the line above).

similar: n/a -- no code
friction: n/a -- no tool a role calls
carry: skipped -- craft page wording edits, no carried mechanism
