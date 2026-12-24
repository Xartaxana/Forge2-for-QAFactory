# Critic t-10920EVD: re-review of t-10913EVD, fix commit 3d976ded

## Verdict lines
overall: fit_with_fixes -- both blockers (F1, F2) are closed; two one-sentence fixes below (R1, R2), neither blocks
F1: fit_with_fixes -- the rule closes all four ways past the critic (no edges, doubt, tier, the money reading); two readers still hold the old exemption (R1)
F2: fit -- the `tool:` now claims only the DoD; run: no DoD -> `missing: DoD`, empty `given:` -> not named
F3: fit -- "(an empty `given:` passes)" stands in the bullet; same run
F4: fit -- both role files say "no detector: calibration row K2 cannot be read as written"; the K2 rewording is live in L-633EVD (open, for the architect)
F5: fit -- the three texts are as wide as `calibration.py` (`acceptances`: builder tasks only, all sessions; `git_part`: over 100 code lines)
F6: fit -- the journal promise is gone from COORDINATOR and calibration row 4; no other reader of it found
F7: fit -- no new gate without a leak, "as above" points at the bullet directly above, the skill page is named
F8: fit -- all three claims now match `refs.py`, `journal.py rejects` with the `node` condition, and row 33(h)
F10: fit_with_fixes -- the input scope is right; the "otherwise" half misdirects a settled edge (R2)
F11: fit -- "no new function over about 60 lines"
Tests: n/a -- rule texts
probe: none -- rule texts only, no executable behaviour
One road: fit -- no language, project or host name enters a shared mechanism
Factory node: n/a -- nothing under factory/
VARIETY: fit -- the unknown case has a direction now: a doubt owes the critic
Duplication and consistency: fit_with_fixes -- R1
Code quality: n/a -- no code
class completeness: walked the readers of the reworded critic exemption, the K2 citations and the model promise in CLAUDE.md, AGENTS.md, .claude, .codex, forge/*.md; leftover: R1

## Findings

**R1. fix before merge, does not block. forge/calibration.md:8 (row 2) and .claude/skills/session-handoff/SKILL.md:32.** The fix changed the rule and left its two readers. Input: a builder accept whose dispatch says `edges: none`, or a money diff with a covering check. COORDINATOR Acceptance: a critic is owed. Row 2: "each needs a critic entry, a check from outside the builder in its dispatch's DoD that covers every named edge, or ..." is satisfied (zero edges are all covered), so the weekly reading passes what the rule forbids. The handoff list ("no check from outside the builder that covers their named edges") drops the same commit. The rule itself is right, so nothing is accepted wrongly by the text; its detector is weaker.
Fix, row 2: after "covers every named edge" add "(at least one named; never for a schema, money or a core)". Fix, SKILL.md: "no check from outside the builder that covers their named edges (none named: a candidate)".

**R2. fix before merge, does not block. .claude/agents/builder.md:8.** "A silent edge needs a decision when no spec line or reader settles it and its possible outcomes differ ...; otherwise take the safe outcome". "Otherwise" also holds when a spec line settles the edge. Input: a spec line says an empty list passes; read literally, the builder takes the safe outcome and refuses. Answer (2) of the same bullet points the other way ("the spec line or reader that settles it"), so the likely harm is small. The wording came from the first verdict (F10); the defect is the critic's, not the Lead's.
Fix: "A silent edge needs a decision when no spec line or reader settles it and its possible outcomes differ for a caller or a store; a settled edge follows what settles it, and one whose outcomes do not differ takes the simplest; name it in answer (2), and the check is still `clean`."

## Spot-checks
- `python -B forge/tools/rule_cuts.py --base claude/adoring-ritchie-kaucjl`: "cuts: 7 fragments, 0 ids gone, 7 covered", exit 0.
- `python -B forge/tools/refs.py check`: "refs: green".
- `dispatch.py check -` in a scratch copy, one header three ways: empty `given:` -> `given` not named; line removed -> `missing: given`; DoD removed -> `missing: DoD`. All three exit 1, because the test header also had other faults; the first verdict's `new` run is the exit-0 case.
- Negative "no other reader of the journal's model promise or of K2": one grep for all the phrases; it hit the K2 lines of critic.md and designer.md and the edge lines of COORDINATOR and row 2 (control).
- L-633EVD: read in forge/worklist.yaml of the main checkout, state `open`; that file is modified and not committed yet.

## Not done
- The CI run of the branch was not read.

## Trail
- Read: the first verdict whole; the word diff of 3d976ded whole; every changed line in full after the fix, with the bullet above F7's; calibration.md rows 2, 4, 33(h), K2; `calibration.py` (tries, acceptances, journal_part, transcripts_part; the 100-line filter of git_part); refs.py (head).
- Scratch copy: /tmp/claude-0/s/687701159048/scratchpad/t-10920EVD-1.
- The reviewed tree is clean after the review (`git status --porcelain`: 0 lines), HEAD 3d976ded.
