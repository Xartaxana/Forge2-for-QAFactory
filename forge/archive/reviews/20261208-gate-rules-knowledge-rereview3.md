# Re-review 3: GK-1 r3 by the Lead (t-9789JGZ r3) -- plan gate, tier check, critic t-9812JGZ, 08.12.2026

reviewed: `git diff 19102e2a1464 0eaa13981ef5 -- forge/specs/20261208-gate-rules-knowledge-draft.md`. It is byte-equal to the given scratchpad/gk1-r3.diff (`diff -q` printed nothing). Parts, RULES and owner-words are unchanged from 0eaa1398 to HEAD (`git diff --quiet` passed). Parts are also unchanged from 19102e2a to 0eaa1398: the stat lists no part file.
verdict: fit_with_fixes -- 0 blocking findings. 6 findings (A-F), all to fix this round.

## Verdict lines per finding of t-9809JGZ
- 1: fixed -- GK-P21 now reads "a question it puts naming them (`ask.py ask`) whose reply is her words as she said them (`ask.py answer`), nothing asked back". This is fix (a). `ask.py answer --words "<verbatim>"` stores her sentence byte-equal (C4-3 K1), so the `yes q-<n>` output is gone. A neighbour on the same surface, the reply's handling after storage, contradicts "nothing asked back" (finding A).
- 2: fixed in card text -- GK-P20 adds "with no performer launch left in the story (...) the session, which read them, writes them itself by that line". GK-P12 now names that writer. The actor has no carrier of "that line" (finding C).
- 3: fixed -- all seven items changed: 1.2 F2, 1.3 axis 8, 1.6, F-GK3, 1.8 (brief and answers lines), section 2 (C4-3 and the GK-P20 witness), and 7 (Analogs; GK-P20..P22 1 hit each). The new clause of fix 2 left fresh stale restatements (finding E).
- 4: fixed -- GK-P16 gains "`approved` with words at G3.P -> the next stage's first context holds them byte-equal with the question id | GK-P20". GK-P8 gains "the agent-led brief, byte-equal to the constant". Not done: listing both in 1.6 and in section 2's test lines (finding E). Q5 note on GK-P8's file (finding F).
- 5: fixed -- the GK-P14 cause is `unknown <rule id>[, <rule id>]` "naming every `ask` unknown with no such question", and GK-P17 reads "its relaunch file's cause naming that rule". The neighbour sentences still use the singular (finding D).

## Gate lines
- W-405JGZ ("Фабрика не мешает агенту"): fit_with_fixes -- finding A (her finished instruction can be followed up).
- W-407JGZ: fit -- unchanged.
- one road (Q12): fit_with_fixes -- the session is a new writer and needs C3-2's common line. Today that line reaches contexts (C3-2 K8) and the agent-led brief (GK-P22), not a routed session (finding C). Residual: fix this round.
- factory node: fit -- 1.9 answers are unchanged and still hold.
- VARIETY: fit_with_fixes -- the no-launch case now has a road, but its actor is not told (finding C). No stage stops.
- tests (Q5): fit_with_fixes -- findings B (no between-launches row), D (no two-unknowns row) and F.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- findings A and E. For second implementations: none found. I grepped the common line's carriers, `common knowledge line|knowledge\.py` in the START.md card (part4-2, A19): 0 hits. Positive control on the same line, `session`: 1 hit. GK-P20 remains the one carrier into a block.
- CODE QUALITY: none found -- plan gate, no code.
- every Old once in its part: fit -- 22 of 22 have count 1 (`ov.py`). The diff changes no Old (the -/+ Olds are identical).
- overlap with other 20261208 drafts at HEAD: fit -- 0 real overlaps. Same-line neighbours on C4-1 Delivers (APP, HP-1, OB-1 and SF-1 Olds) are disjoint from GK-P22. The SF-1 hits marked `overlap` all come from a one-character placeholder Old `x` in SF-1's prose, not from a passage.
- size: fit -- 39,427 bytes (`wc -c`). The headroom is 573 bytes and the fixes below cost about that much. The Lead may cut the r1/r2 revision blocks, which are kept in git.
- ratchet rows: none touched.
- base: `base 19102e2a is origin/main: no` (origin/main d19be45e is an ancestor, 235 commits behind). The parts are unchanged.
- class completeness: I walked the reply after storage (C4-3 free-words class, follow-up, SF11b), the reader of answers into a block (1.8), the session's carrier (START.md, the brief), the singular and plural neighbours of the fix-5 cause (P14, P15, P16), every restatement of "written by the performer", and the confirming roads against GK-P21's "a rule" (Spot-checks).
- probe: none -- plan gate, no new behaviour in a tree.

## Findings
A (not blocking, fix this round; GK-P21). Surface: the free-words answer road of C4-3, which GK-P21's reply now enters. GK-P21 names no form, but `ask.py ask ... --form <f>` takes one (C4-3 Delivers). C4-3 Delivers also says "a free-words answer with no option -> V4 class by the conductor (C4-1)", and "Words that carry no option or class are followed up ... only when they change the scope, the oracle ... or the stand". SF11b (SF-1, accepted per N3; status not readable in plan.json) adds "no class -> a REMARK or a follow-up". For a `critical` question it adds "the asking stage is relaunched with them", but here there is no asking stage.
Input: between launches she says "there is a staging stand at https://stg". The session asks naming it and stores her words with no `--option`.
Wrong output: a conductor launch classes the reply. Her words change the stand, so C4-3 owes a follow-up. She is asked back about an instruction she already gave in full, against "nothing asked back" and W-405JGZ. The other possible move, relaunching "the asking stage", has no stage to relaunch. Trace 1's ending (stored verbatim, next block holds them) stays green, because GK-P20's carrier reads the row whatever the class.
Fix, the Lead's choice:
- (a) The session's question offers one fixed option whose move relaunches no performer (e.g. `noted`). Her words are stored with `--option noted`, so they ride an option as GK-P20 says: no class, no follow-up, and the form is named. This stays inside GK-1.
- (b) Name the question outside the free-words class rule, beside `collect` and `notice`. That edits SF11b's "outside it" list, which is SF-1's span (a node with SF-1's applier).
Either way, add "(not a waiver, a revocation or a grant: those take the confirming question above)". Safety already holds, see Spot-checks.

B (not blocking; 1.8, GK-P16). The new 1.8 line says "`run_stage.py` and `context.py` read the answer rows of the story's last stop". GK-P21's question is put between launches, outside any stop. GK-P20 also covers "any ... question".
Input: G3.P is answered as q-5, then between launches q-7 is answered as in GK-P21.
Wrong output: a builder following 1.8 carries q-5 only, and q-7's stand never reaches the block. Cards GK-P20/P21 stay correct, so this is not blocking.
Fix: "read the answer rows written since the story's last performer launch". Extend the GK-P16 row to `{approved with words at G3.P, a Live-decisions answer between launches}` -> the next first context holds each byte-equal with its question id.

C (not blocking, fix this round; GK-P20, one road). "the session, which read them, writes them itself by that line": no carrier gives a routed session that line or `knowledge.py`. The session's entry page START.md (A19, part4-2; owned by C4-1) lists the check, the question, the fallback, AR-16 and the three starts. Grep for `knowledge|ask\.py|Live decisions|confirming` on its Delivers line gives 0 hits; `session` gives 1 (control). The line is printed only in contexts and in the `--route none` brief.
Input: at G6.P she answers `approved` plus "staging is at https://stg for the next stories", with nothing to deliver, and the story goes `exited`.
Wrong output: the session holds no text naming the write, so in a live run her words are dropped, which is finding 2's outcome.
Fix inside GK-1, which edits C4-1: when a move leaves no performer launch and an answer since the last launch carries her words, `run_stage.py` prints the common line from the one `context.py` constant with that question id (GK-P5, P31). This is the same road as GK-P22. Add a row beside B's.
Residual of the class: C4-3 Live decisions duties (the confirming question, K21) also have no named session carrier. Proposed node GK-1-N8, "carrier of the session's C4-3 Live decisions duties"; owner: the Lead (C4-1/A19 START.md).

D (not blocking; GK-P14, P15, P16). The cause now names every rule, but the block still holds "its `unknowns` entry as printed with its rule's `door` words" (P14). K3 reads "an unknown relaunch its `unknowns` entry byte-equal" (P15). The P16 row reads "with none -> one relaunch naming it".
Input: two `ask` unknowns on one return. A builder prints one entry, and the performer gets the second rule id with no `why` and no door.
Fix: "every such `unknowns` entry" in P14 and P15. Add a P16 row: "two `ask` unknowns with none -> one relaunch, both named, both entries byte-equal".

E (not blocking; restatements of fix 2 and fix 4).
- "Written by the performer" is now incomplete in four places: 1.2 F2 ("the write after her words is the performer's"), 1.3 axes 7 and 9, and 1.6 ("That the performer writes her new instruction ... judgment (the performer, P27)"). Each needs "or, with no launch left, the session".
- 1.6 has no line for the GK-P20 carry (data, presence) or the GK-P22 print. Section 2's `test_run_stage.py` and `test_rows.py` lines omit the new rows.
- 1.8 has no reader line for the session's `knowledge.py` write.
- GK-P12's "with no launch left by the session itself" also parses as "a launch the session left". Write "and, with no performer launch left, by the session itself (C4-1 `stopped`)". The CALLERS label and the confirming sentence that SF-1 cites stay byte-stable.

F (not blocking; Q5, GK-P8). The brief is printed by `run_stage.py start --route none` (C4-1). Its row already exists in `test_run_stage.py` ("agent-led entry and kept output", C4-1 test; K6 "the brief printed"). GK-P8 puts the byte-equality check in `test_rows.py`, which then has to build a run_stage world a second time. Fix: carry the clause on C4-1's agent-led row (or K6) and keep GK-P8 for contexts. The expected value is the `context.py` constant (GK-P5).

## Seam and class notes
- GK-P5 is byte-stable. In GK-P12 only the middle clause changed. The CALLERS label and "A person-only key ... one confirming question about that key" are byte-equal, as the edge says. SF-1 (SF11b, SF25, section 0 item 4, its Producers bullet) and OB-1 cite only the label.
- GK-P21 inserts before "Permission to write ...". The confirming roads (Live decisions first bullet, K21) are untouched.

## Spot-checks
- Trace 1, between launches, staging stand: green for storage and carry (GK-P21, GK-P20, C4-3 K1). The class step makes it amber (A), and the 1.8 reader too (B).
- Trace 2, `approved` plus words at G6.P with nothing to deliver: green in card text. `at_stop` -> `exited`, GK-P20's clause applies, and the common line gives `--source answer:<qid>` (GK-P5). The answer row was written by `ask.py` with speaker person, so C3-6 ranks it `answer:` (ORDER top). The actor is not told (C).
- Trace 3, two `ask` unknowns: green. GK-P17 gives one relaunch per step, and the GK-P14 cause names both. The block entries are in the singular (D).
- GK-P21 "a rule" against the waiver road: suppose she says "don't stop at G3.P again" between launches and it goes the GK-P21 way. A performer's `set stops_waived.G3.P --source answer:<q-7>` is refused by A10, because `stops_waived` is `source_must_be: person` (part4-2 A10 list) and q-7 is not about that key. The door is the one confirming question. A grant cannot come from knowledge (C4-5, GK-P13). So no authority leaks, and the only issue is routing (A's added clause).

## Trail
- Read: re-review t-9809JGZ; the r3 diff whole; draft 1.5-1.6, 4, 7 and a key grep; part3b C4-3 Delivers, Modes, Live decisions, keys, C4-1 conductor outline, agent-led Delivers, K6, test; part3 C3-6 source rules; part4-2 A19 START.md, A10 list; SF-1 SF11b, SF25, sections 0, 4, 5; OB-1 citations; W-405JGZ.
- `diff -q` of my diff against gk1-r3.diff: same. `git diff --quiet 0eaa1398 HEAD -- forge/specs/ factory/RULES.md forge/owner-words.yaml`: unchanged.
- `scratchpad/t-9812JGZ-1/ov.py`: `gk olds 22 counts [1 x22]`. Real overlaps 0 (SF-1 `x` placeholder hits are artefacts).
- `wc -c` draft: 39427.
- DoD: `python -B forge/tools/refs.py check` -- output in the hand-back.
