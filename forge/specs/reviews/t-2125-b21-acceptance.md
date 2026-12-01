# t-2125 -- critic: acceptance of card B21 on main (origin/main 750ed8f3)

card B21 on main: blocker -- K5 red (line 7 cites no tempo record and is listed for nobody, though B3 has landed and her words stand verbatim at the carrier); K1/K3 red for line 1 (rule and case FH-3083 in two files) and line 4's designer half (one rule, two homes)
failure_class: capability (the landing skipped its first step, the tempo record; two duplicates left by the role-file restores)
K1 eleven lines present once with case: blocker -- 12 of 13 parts green; line 1's first part (FH-3083) is in two bullets, CLAUDE.md:23 and .claude/agents/scout.md:8 (F2)
K2 sizes within ceilings: fit -- rules_worker 42311 B of 45056; rules_coordinator 53893 B of 57344 (wc -c, budgets.json); CI run 46539858879 on 750ed8f green
K3 no line duplicates a carried rule: blocker -- line 1 (F2) and line 4's designer half (F3) stand twice; fr:B3 in one rows line (critic.md) holds; "verdict JSON" absent
K4 five records held: fit -- L-23..L-27 text and probe equal R1..R5 byte for byte, state held, probe who lead, source session:0e4776ae-..., R4 topic forge-rules
K5 tempo line cites a live W of kind word, or world-1 case listed for the owner: blocker -- cites W-84 only (13.11, another carrier, another point); no record with carrier PROJECT.md; no work-list record for the owner (F1)
line 4 (judged explicitly): fit_with_fixes -- 4a fit (COORDINATOR Acceptance, owns diff before the fast-forward, FH-4045/4046); 4b present in critic.md with FH-3021 but the designer clause duplicates designer.md:35 (F3)
line 7 (judged explicitly): blocker -- text carries her four points and the readers clause verbatim in meaning (checked against the carrier), door `seventh: <why>`, merged into fr:A11; its case fails K5 and drops "FH-6049's refusing code is not carried" (F1)
one road: fit -- rule text and records only; no language, project or case reaches a shared mechanism
VARIETY: fit -- an unknown (record absent) is not read as present: the key run below reports it red, nothing defaults
DUPLICATION AND CONSISTENCY: blocker -- F2, F3; sibling S1 of the same class named with its files
CODE QUALITY: none found: no code in the card; the key script is a scratch witness, not a deliverable
Tests: none owed -- `test: none` on the card; witness is the key run with its negative control (below)
class completeness: axis "one rule, two role files" walked over CLAUDE.md, COORDINATOR.md and all five .claude/agents/*.md by the key run's twin shapes and greps of `designer` in critic.md and `critic` in designer.md: F2, F3, S1; neighbours of line 7 (other Parallel writers clauses) unchanged by the fix
probe: none -- a review of rule text and records, no new behaviour; the key run on a byte copy carries a seeded negative control instead

## Findings

F1 (blocks; K5, line 7). forge/COORDINATOR.md:87 (Parallel writers, first bullet) ends `(case: W-84; plan 26.11.2026 about 02:24 item 3, her words of 16.11.2026 await their record; ...)`. The card's road (B21 Delivers, THE TEMPO RECORD) makes `words.py add` the FIRST landing step; the world-1 case is allowed only while B3 is not landed or the add is not made, and then K5 asks that it is listed for the owner. Measured: B3 has landed (forge/tools/words.py exists; forge/owner-words.yaml holds 248 records up to W-244); no record has a carrier naming PROJECT.md or the date 2026-11-16 with the tempo words; forge/worklist.yaml holds 27 records and none is `for: owner`. The edge "words not found verbatim at the carrier" does not apply: C:/QAFactory/forge-repo/PROJECT.md section «Командная работа», item 12 reads «Темп координатора (владелец, 13.11 и 16.11.2026): цель держать 6 пишущих билдеров ...». W-84 (kind word, 2026-11-13, carrier the 13.11 plan file :588) is her word on filling slots from knowledge-store nodes, not the four points; it may stay as a second case. Input -> wrong output: the K5 run returns `cited ['W-84'], tempo-shaped []` -> red. Fix (the Lead's road, decision the Lead's): `words.py add` with item 12 verbatim, kind word, date 2026-11-16, the carrier line the card names; then line 87's case names that W-id in place of "her words of 16.11.2026 await their record", and adds "FH-6049's refusing code is not carried" (card line 7's case text; FH-6049 is listed "carried differently" in B21 rows and is now named nowhere in the rule files -- grep FH-6049 over CLAUDE.md, COORDINATOR.md, .claude/agents/*.md: 0 hits, same-command control FH-5127: 1 hit).

F2 (blocks; K1, K3, line 1). One rule stands twice: CLAUDE.md:23 (Worker duties) "A negative claim from a content search ... of ANY role counts only after a positive control of the same shape ... empty output of a miscalled tool proves nothing. (case: B5, FH-3083)" and .claude/agents/scout.md:8 "A negative claim ... counts only with a positive control of the same shape (same tool, syntax, filters; case-insensitive); empty output of a miscalled tool proves nothing ... Every role's claim, a scout's above all. (case: ... FH-3083; fr:A4, fp:A10)". The card's home is "CLAUDE.md, fr:A4"; fr:A4 sits in scout.md's rows line, and the card's full case text sits in scout.md while CLAUDE.md carries a short one. Origin: CLAUDE.md fix round t-2059 (35f019c) added the worker-wide copy after the scout restore (1eac89f). Failure scenario: a later edit of the worker-wide rule changes one copy and the scout reads the other (W-97, one theme one place). Fix (proposed): CLAUDE.md:23 keeps the rule with the card's full case text and takes fr:A4 (and fp:A10 if it is the same rule) into CLAUDE.md's rows line; scout.md:8 keeps only its scout-only clauses (control attached to the trail; a narrowing filter listed as a scope boundary) as an extension, without restating the rule or the case.

F3 (blocks; K3, line 4b). .claude/agents/critic.md:8 "A critic or designer writes only its one handoff file ... (case: FH-3021, ...)" and .claude/agents/designer.md:35 "The designer writes nothing but the one draft file at `handoff:` ... (tool: none yet)" state the designer's rule twice; the designer reads designer.md, not critic.md, so the case lands where the designer never reads it. The card's home was "CLAUDE.md critic and designer sections", which the role-file split (72fe42a, a993481) turned into two files. Fix (proposed): critic.md:8 names the critic only; designer.md:35 gains `(case: FH-3021, a reviewer edited product files)`.

S1 (sibling of F3's class, outside B21's lines, same artifacts; for the Lead to put in the same fix round): .claude/agents/critic.md:41 "...; the designer does the same." and .claude/agents/designer.md:8 "... A critic does the same." -- one rule (read a cited record's kind and scope) in two files, each pointing at the other.

## Seam and class notes
- The fixes touch one clause of COORDINATOR.md Parallel writers (case only), CLAUDE.md Worker duties one bullet and its rows line, scout.md, critic.md and designer.md one bullet each; additive, nothing reordered. B15's pending COORDINATOR edit is not judged here (non-goal); F1 touches only the case of the Parallel writers bullet.
- Lines 2 and 5 differ from the card's table text, judged as extensions: line 2 merged into the carried fp:A28 rule (W-95, "at most 3600 s" is that rule's), correct under the amends' one-place rule; line 5 reads "run only through the runner with `--root` ... never a copy, edit or restore by hand" where the card says "made on a copy" -- the runner itself restores from a byte copy (critic.md Mechanical layer), so the card's protection holds; not a finding.
- K3's "fr:B3 sits in CLAUDE.md only": it sits in critic.md:47, the successor of CLAUDE.md's critic section (CLAUDE.md preamble: each role's rules in its own file); the key's intent (one file per id, the critic reads it) holds.

## Per line: present once, case, fr row extended, duplicate
1. a: CLAUDE.md:23 + scout.md:8, FH-3083 -- two homes (F2); fr:A4 (scout.md rows). b: COORDINATOR.md:8 Acceptance, FH-1042, FH-5016 -- once; new acceptor duty in the fr:A7 section; no duplicate.
2. CLAUDE.md:7, W-95 + plan 01:58 -- once; extends fp:A28; no duplicate.
3. CLAUDE.md:6, FH-2072, FH-2080 -- once; extends fr:A30; no duplicate.
4. a: COORDINATOR.md:9, FH-4045, FH-4046 -- once; Acceptance (fr:A7 section); no duplicate. b: critic.md:8, FH-3021 -- once by case; designer half duplicates designer.md:35 (F3).
5. critic.md:9, FH-4020, FH-4023, FH-4031 -- once; extends fr:B3; no duplicate.
6. COORDINATOR.md:7, FH-6111, FH-3055 -- once; extends fr:A7; no duplicate.
7. COORDINATOR.md:87, W-84 + world-1 case -- once; extends fr:A11; no duplicate; case fails K5 (F1).
8. COORDINATOR.md:12, FH-2093 -- once; new in Acceptance; no duplicate.
9. COORDINATOR.md:54, FH-1038, `journal.py rejects`, builder rejects -- once; extends fr:A13; no duplicate.
10. COORDINATOR.md:128, FH-5127 -- once; new start duty; no duplicate.
11. CLAUDE.md:14, FH-1007, FH-4151 -- once; new worker duty; no duplicate. No BOOT line (the same greps over forge/BOOT.md: 0 hits for every marker, controls hit in other files).

## Spot-checks
- Records' status read by field: L-23..L-27 `state: held`, `probe.who: lead` (python json read of forge/worklist.yaml); `worklist.py list --state held --all` lists the five.
- Tempo words at the carrier: Read C:/QAFactory/forge-repo/PROJECT.md item 12 -- present, signed «владелец, 13.11 и 16.11.2026»; the readers clause «дизайнеры, критики и скауты в счёт не идут и слота не ждут» is carried in line 7.
- Negative "no tempo record": python over all 248 owner-words records for `2026-11-16|PROJECT.md|Командная|tempo|seventh|шест|six`; positive control in the same run: W-84 and W-97 (2026-11-16) found.
- Negative "no owner record": python over 27 work-list records for `for == owner` or tempo words: 0; the same filter shape finds L-23..L-27 by `held`.
- Live files untouched: sha256 of the eight rule/record files equal before and after the key runs (8 OK, 8 OK); `git status --porcelain` empty.

## Key-presence run (K1/K3/K5, C1-1 K2/K3 form) on a byte copy
Script: scratchpad b21keys.py (13 line parts: a primary marker must sit in exactly one rule bullet, with the line's markers and `(case:`; two twin shapes; fr:B3 in one rows line; K5 tempo-shaped W-id). Control run on an unmutated copy (exit 1, 4 red):
```
K1 line 1a: RED -- primary hits 2 (CLAUDE.md:23, .claude/agents/scout.md:8), full with case 2
K1 line 1b..11: ok -- each primary hits 1, full with case 1 (12 lines)
K3 line 1a rule text once: RED -- 2 bullets (CLAUDE.md:23, .claude/agents/scout.md:8)
K3 line 4b rule text once: RED -- 2 bullets (.claude/agents/critic.md:8, .claude/agents/designer.md:35)
K3 fr:B3 in one rows line: ok -- [('.claude/agents/critic.md', 47)]
K5 line 7 cites the tempo record: RED -- cited ['W-84'], tempo-shaped []; any record with carrier PROJECT.md: []
exit 1 (4 red)
```
Negative control (second copy: line 8's bullet dropped, line 10's doubled, fr:B3 cut from critic.md's rows), exit 1, 7 red -- the three seeded keys flip:
```
K1 line 8: RED -- primary hits 0 (-), full with case 0
K1 line 10: RED -- primary hits 2 (forge/COORDINATOR.md:127, forge/COORDINATOR.md:128), full with case 2
K3 fr:B3 in one rows line: RED -- []
```

## Trail
- Read: d-2125 dispatch; spec part9 Revision r1, section 1, B21 whole; part2 C1-1 keys; forge/budgets.json; COORDINATOR.md Acceptance, Escalation, Parallel writers, Owner's words sections; CLAUDE.md; critic.md, designer.md, scout.md bullets named above; amended-by map B21 rows; PROJECT.md (old forge) items 12.
- Commands: `git rev-parse origin/main HEAD` -> 750ed8f3 both; `wc -c CLAUDE.md forge/COORDINATOR.md .claude/agents/*.md forge/BOOT.md` -> 7170, 49922, agents 35141, BOOT 3971; `git log -S` for FH-3083, "await their record", the two handoff rules (commits named above); `gh run list --branch main --limit 3` -> 46539858879 success on 750ed8f; `python -B forge/tools/worklist.py list --state held --all` -> L-23..L-27; `python -B forge/tools/refs.py check` -> `refs: green` (after commit: below in the hand-back).
