# t-10197PKP stand-substitution text build report

dispatch check: clean (apply.py output: every pair OLD hits 1 before; y1 NEW hits 0 before; x1 three lines found).
mechanism: not printed; touched none.
estimate: none; code lines: 0 (text only, no code).
similar: n/a -- no code
friction: n/a -- no tool a role calls

## Items
- p1-p4 (stand.md): DONE. a1-a8 (part4-2): DONE. c1-c7 (part8): DONE. x1 (part3, 3 amended-by lines): DONE. y1 (part3b): DONE.
- stand.md How checked untouched; no tool code.

## Verification
- Negative control on base 78ed181d (before apply), spec witness: not PASS, 8 failure lines (e.g. part8 "still there", part3 "missing 'amended by: ...'", stand.md "count ... 0, want 1").
- After apply: `python3 -I witness.py <wt> forge/specs/20261212-stand-substitution-spec.md` -> PASS
- Test-data spec witness (20261211-test-data-page-spec.md) -> PASS
- `refs.py check` -> refs: green
- stand.md: wc -c 5591 -> 7954; CR count 0; non-ASCII count 0.
- apply.py output (all pairs): p1-p4, a1-a8, c1-c7 "OLD hits 1"; x1 C3-1, C3-3, C3-5 applied; y1 "OLD hits 1; NEW hits before 0", applied. Notes: 5 "double-backtick span with no outer spaces" notes (a/c pairs), harmless, spans taken as inner text.
- git diff --stat: stand.md 12 lines, part3 6, part3b 2, part4-2 14, part8 14; only the five owns plus this report.

## factory/RULES.md pass (stand.md is craft text)
- Minimal code: no code, n/a.
- Refusals and doors: new rule says substitution needs the person's word or project knowledge; no new refusal code, ok.
- Text shown to a person: Weak/Good example added, plain words, ok.
- Contracts between code and roles: roles text only, ok.
- Identity and evidence: both facts kept (stand ran on, what kept the planned one), ok.
- Universality across projects: no project names/stand names hardcoded, ok.
- Remaining headings: not touched.

carry: skipped -- text node of an accepted spec; no card carry rows
