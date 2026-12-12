# t-10198PKP build report (page self-check)

dispatch check: clean (apply.py run as given; every OLD hit once; mechanisms row existed as described)

DONE: pairs p1-p20, y1, c1-c7 applied by apply.py (output: all "applied", c3a 281->1746 chars, y1 at line 471, stand criteria 4). Files: factory/craft/*.md (20), factory/data/craft-pages.yaml, forge/specs/20261125-forge2-light-factory-spec-part2b.md.
DONE: craft-pages cost in forge/mechanisms.json: 581 lines, 26390 bytes -> 582 nonblank lines (grep -c .), 26754 bytes (wc -c). Only those two numbers changed.

Witnesses (verbatim tails):
- page-self-check-spec: PASS. Negative control (tree at 70bd536f state, before apply): `count 'Self-check before you finish' check-selection.md: 1, want 2` / test-case.md same.
- stand-substitution-spec: PASS.
- test-design-page-spec: NOT PASS, and identical on untouched 70bd536f (checked in a detached worktree): `craft-pages.yaml: row stages=None`; part3 missing '| requirements, questions, test-design |' and 2 more; part6 missing '= exploration, deep-look, test-design (w-505pkp);'. Pre-existing, not from this diff. snag: test-design witness red at base -> the dispatch DoD "still PASS" cannot hold -> Lead decides (fix witness or specs).
- refs.py check: refs: green. size_ratchet.py: tests 8658 / product 12667 lines (ratio 0.68), no base rows judged.
- ASCII/LF: grep -lP '\r|[^\x00-\x7f]' over craft pages and craft-pages.yaml: no file. craft-pages.yaml and mechanisms.json load as JSON.

RULES.md pass: touched headings are craft page text and one index data file; no RULES.md heading is changed beyond text pairs of the spec; no new rule, no counts added.
Mechanism path: forge/mechanisms.json (commit: axes: not a mechanism (re-measured cost numbers of an existing row); tier: builder).
similar: grep -rn 'nonblank lines, ' forge/mechanisms.json -> 1 row of craft-pages (other rows use other forms); control: same grep hit it; differs: only this row measured.
friction: apply.py/witness: 1 call each, 0 refusals.
estimate: none; factory code lines: 0 (text only).
config keys: none. decomposable: no.
