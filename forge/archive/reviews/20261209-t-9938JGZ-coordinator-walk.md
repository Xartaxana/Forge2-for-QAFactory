# Scout t-9938JGZ: COORDINATOR walk for room (hand-back as given)

Lead's note: bytes measured by the Lead: M1 132, M2 81, M3 112, M4 24, M5 26. Only M5 was moved (a duplicate of CLAUDE.md's size cap); the archive line rewrote the stale `forge/specs/archive/` line in place; F88 needed no line (W-196).

---

Digest, t-9938JGZ (scout, Haiku 5.5). No edits, nothing written.

Summary: Every bullet of forge/COORDINATOR.md has a verdict. Five movable pieces total about 369 B (estimate, not verified). That meets the 300 B DoD only if the duplicate in M1 moves. Without M1 the total is about 237 B, a shortfall of about 63 B. Entering about 300 B of rule lines needs about 266 B freed (60382 + 300 - 60416). The byte counts are by eye; the Lead must measure them.

Movable entries (verbatim, for the Lead's recompute):

M1, preamble, COORDINATOR (non-bullet). Verdict: duplicate-of forge/BOOT.md (line "For factory work, read ... before applying a card (plan 8)") and CLAUDE.md Worker duties (test-factory line). Fork: the clause "routing, designing or accepting a card" has no other home. First 8 words: "For test-factory work, follow the factory design". Last 8 words: "designing or accepting a card (case: plan 8)." Text: `For test-factory work, follow the factory design link in forge/BOOT.md before routing, designing or accepting a card (case: plan 8).` Est. 132 B.

M2, Owner's words and questions. Verdict: moves-to forge/owner-words.yaml (dated owner fact). First 8: "Usage limits roll back on Monday evening. (case:". Last 8: "Monday evening. (case: owner 16.11.2026, old rule 2068)". Text: `Usage limits roll back on Monday evening. (case: owner 16.11.2026, old rule 2068)`. Est. 81 B.

M3, Release. Verdict: moves-to forge/BOOT.md "Decisions and state" (dated state fact). First 8: "The old repository is frozen since 25.11.2026 and". Last 8: "more. (case: owner, "v novyj", old rule 254)". Text: `The old repository is frozen since 25.11.2026 and is not pushed any more. (case: owner, "v novyj", old rule 254)`. Est. 106 B.

M4, Measuring runs, partial. Verdict: moves-to forge/BOOT.md state line. Removes the parenthetical " (now the MyBooks stand)" from the entry that begins "The factory is run in the target project". Est. 24 B.

M5, Delegation and roles, partial. Verdict: duplicate-of CLAUDE.md Worker duties "Size caps" (designer draft 40,000 bytes). Removes ", and at most 40,000 bytes" from the entry that begins "A designer's draft is accepted against the dispatch form". Fork: both files carry the number. Est. 26 B.

Totals (estimate, not verified):
- Whole-entry and partial movables, M1 included: 132 + 81 + 106 + 24 + 26 = 369 B.
- Without M1: 237 B.

Stays (all other entries), by section, count and verdict:
- Acceptance (18): stays. The worker-side "done and not done" clause duplicates CLAUDE.md Worker duties; the acceptor side stays.
- Tiers and roles (15), Critic gate (5), Escalation and delegation (9), Parallel writers (4), Owner's words (16, less M2), Journal (19), Measuring runs (4, less M4), Cost of a mechanism (7), Package changes (5), Release (2, less M3), Dispatch form (12): stays.
- Delegation and roles (19): stays, with M5 removed.
- Grep count of "^- " gives 134 bullets. My hand count of the read text gave 135. I did not locate the one-bullet gap.

Case tags: grep "\(case:" gives 112 occurrences. Their bytes are not measured. Fork: boot-diet step 2 treats history as non-boot content, while the CLAUDE.md legend treats case tags as provenance. Reported as a fork, not decided.

Trail:
- Read: /tmp/claude-0/s/162320899550/scratchpad/tq1-1/t10.hdr, .claude/agents/scout.md, .claude/skills/boot-diet/SKILL.md, forge/COORDINATOR.md (whole).
- Grep (COORDINATOR): "^#+ " (headings); "^- " (count); "\(case:" (count).
- Grep (CLAUDE.md, .claude/agents/*.md, forge/BOOT.md, COORDINATOR, case-insensitive): "test-factory work|40,000 bytes|done and not done|Usage limits|frozen since|MyBooks|Monday|Fix the class". Positive control: hits at CLAUDE.md:15 and COORDINATOR:4.
- Grep "factory design|old repository|state" on forge/BOOT.md (hit at line 47).
- Grep "COORDINATOR|movable|boot-diet|ruling" on forge/specs/20261209-slimming-pass-3-rulings.md.

Not done:
- Bytes were not measured by command; no Bash in this role. The Lead recomputes from M1 to M5 and the stays-entry text.
- The recompute python command was not run.
- Per-entry 8/8-word quotes for the 134 stays entries are not listed. The CLAUDE.md 2,000-character final-message cap conflicts with the dispatch's 800-word budget; I kept the tighter cap and grouped stays by section.
- The rulings file was checked by grep only, not read in full.
- The two rule lines to enter were not checked against the ceiling beyond the arithmetic above.
- No verification run: no edits were made.
