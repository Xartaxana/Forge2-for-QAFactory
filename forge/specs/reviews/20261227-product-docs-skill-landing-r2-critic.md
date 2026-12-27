# Re-review: the landing as the unit, fix round (t-11189ZSW)

Reviewed: `38709b9d`, against the blocker of `20261227-product-docs-skill-landing-critic.md`. "Step 3" is step 3 of procedure C in `.claude/skills/product-docs/SKILL.md`; "N3" is section 6.4 of `n3-spec.md`, cases a to e.

## Verdict

- calibration K24 (a): fit -- F1 and F2 closed
- SKILL C step 3: fit -- F3 closed
- mechanisms row of the skill: fit -- F4 closed
- F5: out of scope (goal document, the Architect's); the commit body leaves it open
- E1 a miss with no commit to name: fit -- K24 excuses a miss only "when it has commits at fault", so this one stays a finding
- E2 old bare commit beside a new false line: fit -- both are at fault, the new one is not older than the merge, so it is a finding
- E3 page corrected in the fix round: fit -- today's tool prints a `miss:` line, step 3 calls the landing good, so K24 has no finding and no number 4; under N3 it is good by case c
- Siblings, step 3 against K24 (a) and (e): fit -- (a) points to step 3 and does not repeat it; (e) reads number 4, which does not exist while the tool says commits, so its 90 % limb cannot fire on a commit count
- Q1 fit to the task: fit
- Q2 silent points: fit -- the unclear cases fall to "finding", the loud side
- Q3 seams: fit -- three passages, nothing else moved
- Q4 class completeness: fit -- see the line below
- Q5 tests: n/a -- text only
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `number 4`, `changes`, `landing` over `.claude`, COORDINATOR, calibration, mechanisms, BOOT; the rule stands in step 3 alone
- Q7 CODE QUALITY: none found: no code in the diff
- Q8 hygiene: fit -- `mechanisms.json` parses
- Q9 ratchet raises: none
- Q10 architecture and VARIETY: fit -- no AR-n touched; nothing is stopped
- Q11 role's judgment in code: fit
- Q12 one road: fit -- no product, language or project named
- otherwise: tried at "good / miss": an owed page edited beside a false line (miss first, as N3 b before c); at "at fault": old bare beside new `docs: none -- why` (excused, rightly), a new `docs: none` with no reason (finding), no commit at all (finding); at "landing": a branch with no merge commit (named in the text)
- class completeness: tool now and after N3, commit before and after the merge, line absent, false or without a reason; neighbours K24 (e), steps 2 and 4, the `docs:` lines of builder, critic and COORDINATOR
- replacement texts: none
- probe: none -- text only, no new behaviour

## Findings

None. Blocking: 0.

## Seam and class notes, no change asked

- "Every commit of it on such code says `docs: none`" is empty when no commit's own files show the edit; N3 (d, e) then answers miss. By N3 this needs a merge of three or more parents (2 of 3164 commits by its count), the plan words it the same way, and K24 takes the tool's `miss:` line as the finding.
- N3 case a (a bare name that fits several pages) is a miss that "at fault" does not name. It cannot arise with today's data: the nine known pages have nine different names, and step 3 asks for the path.
- While the tool counts commits, a false line on a commit that touches no mapped code prints nothing. K24 gives no number then and does not claim the list is whole.

## Spot-checks

- The applied texts equal the replacement texts of F1/F2, F3 and F4 with line breaks normalised: a script compared all three, `True` each.
- The switch works: today's docstring says "commits merged since S" and `grep -i landing` on the tool finds nothing (control: the same file gives 1 for `commits merged since`); N3's docstring says "landings since S".
- "A space on each side of the dash" matches `DASH`; "begins a line" matches `DOCS` and `NONE` (anchored with `^`), both kept by N3.
- "Each commit apart" matches `history` (`--no-merges`) and `miss_of` (one commit's files).
- `changes --since 2026-12-26 --ref HEAD`: seven `miss:` lines, `good 0 of 7`, exit 0. K24 now takes no number from it.
- E1 to E3 were traced on the code and the N3 text; no sample repository was run, since this dispatch writes only this file.

## Trail

Read: the diff; the first verdict; step 3 with procedures B and C; K24; `product_docs.py` docstring and the `changes` half; `n3-spec.md` 6.4, 6A.2, 6A.3; success number 4 of the plan; the `docs:` lines of `builder.md`, `critic.md`, COORDINATOR. Run: the comparison script, `changes` as above, `python -B forge/tools/refs.py check` -> `refs: green`.
