# Batch E report (bug.md), t-10106PKP

dispatch check: (1) claim "Three bugs would be fixed once and leave two open." is on bug.md: false: it is on factory/craft/red-analysis.md (grep -rn over factory/craft, one hit); positive control: the E6 old text matched in bug.md. (2) fit. (3) needed outside owns: red-analysis.md, the reason sentence (see Needed). (4) mechanism: not printed; none touched.

Witness: `python -B .../edits-1/witness.py /home/user/wt/t-10106PKP E` -> PASS (run after the last edit).

Items (file factory/craft/bug.md):
- E1 DONE: steps-and-evidence bullet + `Build:` line in the default form example.
- E2 DONE: evidence bullet quoting the product's own error.
- E3 DONE: in the Confirmed bullet (series of green runs, count stated).
- E4 DONE: appended to the fewest-steps bullet.
- E5 DONE: title clause in the "Whatever the form" bullet.
- E6 DONE: default severity words replaced (Examples).
- E7 PARTIAL: manifestations bullet rewritten (different failures = different bugs, every reproduction path). The reason sentence is not on bug.md.

Needed from integration: factory/craft/red-analysis.md, "Three bugs would be fixed once and leave two open." -> e.g. "Fixing one path would leave the other two reproduction paths open unseen." (owner decides; not in my owns).
Siblings: none contradicting found beyond the sentence above.

factory/RULES.md pass: read whole. Touched sections: Universality (Every form is a default: the project's bug template stays first; severity words still yield to the project's scale), Continuity (no field added or removed). project differs: the title, Build line and severity words are defaults; the project's form and scale win (performer finds it). free agent: not worse.
Code lines: n/a (text only). estimate: none.
similar: n/a -- no code
friction: n/a -- no tool a role calls
carry: skipped -- craft page wording edits, no carried mechanism
