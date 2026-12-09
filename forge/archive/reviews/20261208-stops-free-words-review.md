SF-1 draft r1 (forge/specs/20261208-stops-free-words-draft.md, t-9777JGZ at a4b9210), plan review t-9780JGZ: blocker -- 5 blocking findings (1-5), 9 non-blocking (6-14); failure_class: capability (findings 1, 4, 5), recon (findings 2, 3: siblings A10, C3-6, A29 not walked)

Olds once in target: fit -- 40 of 40 passages found exactly once in their part (script, trail); no Old overlaps an unapplied draft (OB-1, PN-1: none; rewalk RF11c shares SF10's anchor but is applied, its New already stands in C4-1 test)
S1-S8 re-trace: fit_with_fixes -- S1 SF11 drop bullet + SF16 + SF18 + K14; S2 covered by frame 2e (unknown root asked at first need, proposed in the plan); S3 C4-4 K13; S4 SF17-SF30 (findings 2, 3, 4); S5 SF31; S6 SF31-SF33 + K17; S7 G3.2 + A3; S8 SF11 whole-plan bullet
W-401JGZ every asked stop: fit_with_fixes -- G1.P, G3.P, G5.P, G6.P, `critical`, `conductor` each get class, actor, reopen in SF11 (1)-(4); defects in findings 5, 6, 7, 9
W-402JGZ environments: blocker -- variant on a check (SF21), in the plan (SF30a), added by her word (SF11, SF25), account per variant (SF25-SF28); findings 2, 3, 4
W-395JGZ G1.P order: blocker -- the order is right (list in chat, understanding already written, approve on `agree`, update before showing); G1.5 as written fires far past G1.P (finding 1); carrier of "sources step not asked again" unnamed (finding 8)
free words by the conductor, never code: fit -- SF11, SF12, SF13, SF14 point to one DISAGREEMENT text; `agree` only from `--option` or its label alone; K23 "no option written by code"
refusals name a usable door: fit_with_fixes -- G1.5 (re-write + `delivery` row), reason xref (`ask.py ask` or another reason), undeclared `variant` (SF24) each name a door in the debtor's set; G1.5's door is wrong past stage 1 (finding 1)
A29 stand lease: blocker -- of the W-402JGZ class; enters this node's next round (finding 3)
closed choices of section 1: fit_with_fixes -- one stop of two steps: fit (finding 8); `stand` `variants` + check `variant`: fit (one carrier); per-variant account: fit in intent, carrier list not amended (finding 2); S8 by her words: fit
one road (Q12): blocker -- DISAGREEMENT is one rule for every form (fit); the A29 residual "not in this node's reach" leaves a several-environment project outside the lease with no executor (finding 3)
factory node (`project differs:`, `free agent:`): fit -- section 3 answers both per passage group; no `not said`; every free-agent answer `no` with its reason
VARIETY: fit -- a doubt between classes -> one follow-up; an unreachable variant -> `env_missing`; a check with no `variant` -> any declared variant, declared in `absent_means`, shown in facts by environment; nothing blocks or defaults silently
duplication and consistency (Q4): fit_with_fixes -- reuse is right: `said_in` (A37 L8), `stand.py`'s one resolver (C4-11), the one `variant` name; consistency breaks in findings 5, 6, 7, 9; grepped `V4 class|free.words.*class` over all parts (positive: 11 hits)
code quality (Q6): n/a -- no code
tests (Q5): fit_with_fixes -- C3-3 K14-K17, C4-3 K23, A9 K11 are code-level and good; SF10's DISAGREEMENT row pins performer and conductor fixture output (finding 12)
readers: fit -- section 4 answered; premise re-run reproduces 7 files and 0 new-name hits; control count 2, not 3 (finding 14); base a4b9210 is origin/main: no (no origin/main ref; HEAD fbe7b1d2, spec parts unchanged since a4b9210)
class completeness: axes walked -- G1.5 rows by stage (sources, plan N1, A3 late REQ, A37 found-late); person-only fields (A10 list (3), C3-6 source column, C3-6 K10); stand per key (lease, state, `reset`, `sharing`); variant readers (G4.2, G6.2, docs_build); V4 neighbours (C4-1 at_stop, A3, A28 (a), C2-8)
probe: none -- plan gate

## Findings

1. BLOCKING -- SF2, SF7, K16 (frame 3 G1.5, C3-3). Frame 2c SCOPE BY SECTION: a rule falls due at its stage, "then runs at later exits over live rows"; only new rows yield debts. G1.5 reads "every live `sources` and `requirements` row" with no stage bound. Trace: understanding `delivery` row seq 40, G1.P approved; `plan` writes REQ-4 (N1: "a later requirement is placed by G3.2") at seq 55; at `plan`'s exit G1.5 runs over the new row -> debt; debtor `sources` (K16) exited -> shortfall -> `sources` relaunched to re-write the understanding. The same fires on every A3 late REQ and every later `sources` row (G1.1 "any stage"; A37 L12 "Found late"). W-395JGZ asks for the update before G1.P only. Fix: bind G1.5 to rows whose `stage` is `sources` (or seq below the G1.P answer), and add to K16 "REQ written by `plan` after G1.P -> no G1.5 debt".

2. BLOCKING -- SF25, SF29, SF27b; siblings A10 (3), C3-6 `stand` source column, C3-6 K10. The draft makes a variant's `account` and `secret_names` person-only in A9's prose only. `knowledge.py` reads person-only fields from A10's list (3) (`stand.account`, `stand.secret_names`) and from the C3-6 column ("`account`, `secret_names`: person (S10)"). A9 gives `variants` `source_must_be: any`. Neither carrier is amended. Input: a found README "stage account svc-stage" -> `knowledge.py set stand.variants.stage.account --source found:README`. Nothing stops it, against A10's invariant that an account never comes from a found document. Second gap: A10's answer check needs a question `about: knowledge:<key>`. A variant account said in free words at G3.P (about the test plan) is therefore refused, and the draft names no confirming question. Fix: amend A10 (3), the C3-6 column and K10 for `stand.variants.<v>.account|secret_names`. Then state that her free-words account is confirmed by one question `about: knowledge:stand`, as A10 confirms a free-words grant.

3. BLOCKING -- section 4 residual "A29's lease reads the key unchanged ... one lease per key, not per variant -- named, not in this node's reach" (part8 A29 (b), (c)). It is of the W-402JGZ class: per key are the lease (`name`, `lease_place`), the stand state `known | unknown | resetting`, `reset` and `sharing`. Input: groups on variants `mock` and `stage` (own addresses) are serialised as BUSY. A torn run on `mock` marks the stand `unknown`, so a green on `stage` is `not proven` (A29 (c)). This is the "one environment per project" W-402JGZ rejects. A residual with no executor is itself a finding. Proposal (decision the Lead's): this node's next round amends A29. A variant with its own address takes its own lease and state, and one without (build variants `defective`/`clean` on one stand) shares the key's.

4. BLOCKING -- SF23, SF22 (frame 3 G4.2 bound, G6.2 not). Twin reader missing. Input: CHK-3 `variant: stage`, green R-5 on `test`. G4.2 debt -> her pass over it (C4-1: the pass lifts that debt only). At `report`, G6.2 `result_per_obligation` reads R-5's build by the build rule within `test` and counts it, so the facts show Proven for a check never run where she asked. That is an unknown becoming a pass (RULES Continuity). Fix: G6.2 and C3-3's G6.2 rows read the check's `variant` too ("green on another environment: <v>, check names <w>"), plus a K15 row.

5. BLOCKING -- SF11 "one `decisions` row (class, target stage, answer id)". F43 and frame 2a give `decisions` the fields decision, reason, option, target state. No passage adds class, target stage or answer id, and `run_stage.py` (the reader) moves on target state alone. REOPEN's "earliest such stage" has no field. Fix: map the row onto F43 (`decision: disagreement`, `option: option|fixes|reopen|stop`, `reason` naming the answer) and add a target-stage field through C3-1 and frame 2a. Or name an existing field that carries the stage.

6. non-blocking, fix in round -- SF11 vs SF12. SF11 says "intent changed = (3) at `sources`", and SF10 says "intent changed at G3.P -> G1.P from the sources step". SF12 keeps C4-1's "`sources` or `plan` reopened". One of the two says it wrong; align them.

7. non-blocking, fix in round -- SF11 (2) vs SF10. (2): "The same question is asked again" covers `critical`/`conductor`. SF10: "a `critical` answered with new instructions -> the asking stage relaunched with them". Input: "where do tests go?" answered "qa/tests, pytest" -> relaunch -> the same critical asked again. That breaks the C4-3 edge "already answered -> not asked". Fix: limit the re-ask to document stops; for `critical`/`conductor`, her words close the question (A28 (a)).

8. non-blocking, fix in round -- SF3, SF8a. "The sources step is not asked again" after `change`, while "a reopen of `sources` asks both steps again". No carrier tells `run_stage.py` which case it is in. `stages.since` moves at every state change, so a since-based derivation re-asks after `change`. Name the derivation (AR-10), for example an answered `sources_check` later than the stage's last move out of `exited`.

9. non-blocking, fix in round -- SF11 (3) "her answer is the source of the changed rows" vs A3 r4: "A requirement a PERFORMER writes is never confirmed by citing an answer as its `source` ... it is asked". The G6.P example "also check CHK-9 on dev" with a new REQ gets a `new_requirements` question. Say so in (3).

10. non-blocking -- SF11 placement. Paragraphs (1)-(4) and a "Further cases:" list go inside the one-line `- Delivers:` bullet. The base joins "code.Words". After the New, the REMARK rule, `passes`, PERMISSIONS and WRITTEN WITHOUT PERMISSION read as part of the last sub-bullet ("...its own road here.Words"). Make DISAGREEMENT its own bullet after Delivers.

11. non-blocking -- section 1 invariants. AR-1 (new `reasons.yaml` row), AR-15 (masking per variant, SF27) and AR-23 (`no_autotests_planned`, SF33) are touched but not named.

12. non-blocking -- SF10 (C4-1 test). In `test_run_stage.py`, "CHK-2 staled", "a `stand` variant `stage` written", "one follow-up" and the class itself are fixture output of the performer and the conductor: no code kills them. Cut them to `decisions` row x class -> move; the judgment is the conductor's (P27).

13. non-blocking -- SF8b. Open questions due at G1.P (`critical`, A2 places) are not placed in either message. Name it, for example with the first message.

14. non-blocking -- class neighbours. DISAGREEMENT says "every question put to her" without naming `collect` (C4-9, words stored, no class) and `notice` as outside. A28 (a) and C2-8 still say "V4 class" (consistent through "V4's five read so", but list them as unchanged with that reason). Section 4's control "3 hits" re-ran as 2 (owner-words.yaml, worklist.yaml, both RECORDS); the conclusion holds.

## Seam and class notes
- A9 "variants declared and none given -> refused": after her mid-story `stage`, later runs need `--variant default`; the refusal prints the list, a usable door, not a finding.
- Section 0 item 4 holds for `any` fields only; for person-only fields see finding 2.

## Spot-checks
- W-395JGZ, W-397JGZ, W-401JGZ, W-402JGZ: read by grep in owner-words.yaml. Kind `word`; `open` matches the draft.
- Scout quotes A3 and C4-4: found once each (script count 1 on SF14 and SF19 Olds).
- Negative "no non-record reader": `sources_check|q-sources|G1\.5` 0 hits outside forge/specs; positive control `bug_or_not` 2 hits, same tool and filters.
- `said_in` exists: A37 L8 ("request file or question id") and L7.
- C3-3 key numbers: C3-3 ends at K13, so K14-K17 are free; C4-3 ends at K22, A9 at K10.

## Trail
- Read: draft; scout digest; frame 2a, 2c, 3 G1-G6; part3 C3-2 table, C3-3, C3-6 `stand` + K10; part3b C4-1, C4-3; part4 A3; part4-2 A9, A10; part8 A28 (a), A29; part10 A37 L7, L8, L12; RULES (five sections); dispatch.py RECORDS.
- Commands: scratchpad/t-9780JGZ-1/olds.py -> 40 lines "1", "Old count in draft: 40", no OVERLAP; ovl.py -> one OVERLAP (RF11c, applied), one near (p2d, applied); `grep -ril light-factory-spec` less specs -> 7 files; `git diff --stat a4b9210 HEAD` -> only c45-door, onboarding drafts and a journal.
