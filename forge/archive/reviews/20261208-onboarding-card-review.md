OB-1 draft (t-9778JGZ, plan gate): blocker -- 5 blocking findings (F1-F5), failure_class: capability

# Review of the OB-1 onboarding card draft (t-9782JGZ, critic, 08.12.2026)

## Verdict lines
- passages OB-P1..OB-P12 (each Old once in its target): fit -- 15 of 15 Old texts counted exactly once (trail).
- F-OB1 (a) entry plus topic row, no key: fit -- decision 9 (a key only while code reads it); W-62's "knowledge row" holds as an entry.
- F-OB2 (a) the plan proposes, G3.P asks: fit -- A10 `sets_keys` and frame 2e (a waived G3.P confirms no root, the unknown-root road asks once) leave option (b) two asks for one fact.
- F-OB3 (b) one line in the first stop message: blocker -- no passage carries it and its condition is undefined (F5).
- F-OB4 (a) `questions_max` read by `ask.py`: fit_with_fixes -- F8.
- F-OB7 (a) `critical` with `--about knowledge`: fit -- the C3-6 first-need form; BOOT's stop list already holds "a critical question", so no new stop.
- F-OB5, both options: fit_with_fixes -- F9.
- F-OB6, both options: blocker -- OB-P10 and the Start bullet are written for (a) only (F4).
- BOOT provision 6: blocker -- cap and first-need are present, "an answer is remembered" fails on a second onboarding (F3); F10.
- W-304: fit_with_fixes -- F11.
- W-313: blocker -- the `rules` answer "not now" cannot pass OB.1 (F1).
- W-62/W-23 test base: fit_with_fixes -- F12.
- host-profile plan 2.1 item 3, 16 item 2: fit under F-OB6 (a) -- profile first, no question, `probe` accepts; harness limits in the preamble once.
- N1 fix `answer:<story>/<qid>` and its readers: blocker -- F2, F6.
- axis 13: fit_with_fixes -- F7.
- new refusals name a usable door: fit_with_fixes -- F7, F2.
- trace 1 (known harness, framework): fit.
- trace 2 (fresh repo, no tests): fit_with_fixes -- F12.
- trace 3 (MyPHLY on Copilot): blocker under F-OB6 (b) -- F4; under (a) fit, F9.
- tests (Q5, plan): fit_with_fixes -- K2 has no row for an `always` topic deferred by the answer (F1); otherwise a row per behaviour, rows in existing files, no wording unit test.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F13.
- CODE QUALITY: none found: plan gate, no code; the drafted door text has nested backticks (F8).
- one road (Q12): fit -- harness names only in a data row (`looks_at`); F-OB5 (b) is framed "for every unknown harness alike"; no project or language branch.
- factory node (`project differs:`, `free agent:`): fit -- both answered, cost labelled `estimate, not verified`.
- VARIETY: fit -- unknown framework `other: <words>`, unknown rule files entries, unknown harness F-OB5/F-OB6, no silent default; the package topics file broken is a package error (F7).
- architecture (AR named): fit_with_fixes -- AR-25/16/14/27/28/29/9 named; the N1 producer change leaves readers unnamed (F2, F6).
- readers (plan gate): fit_with_fixes -- F6, F14.
- ratchet: fit_with_fixes -- F15.
- class completeness: siblings walked -- C3-6 first-need questions (F10), A6 doc_language (row `never`: held), A9 stand (never asked, `found:`: held), A10 `sets_keys` (held), C4-3 answer rows (F2); neighbours in the same artifacts: frame coverage row 1.6, C4-11 residual, C2-2 item (6) (F14).
- probe: none -- plan gate.

## Findings
F1 (blocks). OB.1 predicate vs step 3. Predicate: "a row with `ask: always` has `asked` or, once answered, `done` with the question id". Step 3: `go_on_without` -> outcome `not_applicable` why `first_need: <answer id>`. Input: the person answers the W-313 `rules` question "not now: ask me when it is needed" -> the row is `not_applicable` -> OB.1 debt "topic rules has no outcome", door "write its outcome row" -> the only rows that pass are a false `asked` or `done`. Fix: the predicate (card OB-1 gate row and OB-P4) accepts `not_applicable` whose `needs` cite the answer id; K2 and the `test_exit_check.py` OB.1 row gain that case.

F2 (blocks). N1 qualification has no story for the session writers. OB-P9 takes the story "from the launch env `FACTORY_STORY` unless the source names one". C4-3 refuses `ask.py answer` under any `FACTORY_*` launch env, so `accept_always` (`knowledge.py add --source answer:<qid> --by ask.py`) and the C4-3 waiver write (`knowledge.py set stops_waived.<stop> --source answer:<qid>`) always run with no `FACTORY_STORY`. Input: story S-5, G3.P "approve, and do not stop here again" -> `set stops_waived.G3.P --source answer:Q-5` with no env -> OB-P9 is silent: stored unqualified, so S-7 checks Q-5 in S-7's own record (the N1 defect again, now a cross-match with an unrelated Q-5), or refused with no door. The readers line "`ask.py` ... qualified alike" is therefore unmet. Fix: OB-P12 (or a C4-3 passage) makes `ask.py` pass `answer:<story>/<qid>` (it knows the question's record); OB-P9 adds the edge "unqualified `answer:` and no `FACTORY_STORY` -> refused, door: name the story, `answer:<story>/<qid>`"; K4 and `test_knowledge.py` gain that row.

F3 (blocks). Step 4 AGAIN has no road. It says a second onboarding "receives every live entry and key (`context.py`)". `context.py` gives `knowledge.py applicable --stage onboard`: entries whose `applies` holds `onboard` or `all`. Step 2 writes the "asked" entry with `applies` = first-need stages, and the answer entries follow it. Input: onboarding-1 asked `risk`, answered, entry `applies: plan` -> onboarding-2's context lists no risk entry -> no risk document found -> `when_open` -> asked again, against BOOT provision 6, recon a6 and the card's own acceptance line. Fix: step 4 reads `knowledge.py list` (existing reader; no new road), or onboarding entries add `onboard` to `applies`; also say how X7 applies to entries delivered to `onboard`.

F4 (blocks). F-OB6 (b) is not drafted. OB-P10 writes into A19: "else the unknown-harness assembly accepted by a probe". Under (b) that step has no producer until phase 9, so START.md would send the session to a step no tool performs. Fix: OB-P10 and the Start bullet carry both variants, or the (b) clause "no shipped profile and the assembly not built -> F-OB5's road, said once".

F5 (blocks). Ruling F-OB3 (b) has no carrier. Axis 13 says "F-OB3 decides", and no OB-P passage writes the line into a stop message (G1.P is SF-1's, outside scope). The draft also leaves open: what "not onboarded" reads (no `onboarding-<n>` record under `work_root`? no `knowledge.yaml` is wrong: first-need stories write it), how "once" is remembered, and that comparison and night show no line. Fix: one passage in the card that owns the common form (C4-3 "what the factory decided by itself" preamble) or a named SF-1 clause with its condition; a K row.

F6 (fix before merge). The N1 form carriers are not amended: frame 2g `source` (`answer:<question id>` | ...), the C3-6 `stops_waived` column "`answer:<qid>` only", frame invariant P13 "source `answer:<qid>` only", and the C4-1 waiver (`run_stage.py` writes `stop_answer: <answer id>`) are readers or definitions of the stored form. The readers list names `knowledge.py`, `context.py` and `ask.py` only. Fix: amend frame 2g's `source` form to `answer:<story>/<qid>`, and name `run_stage.py` (C4-1) as a reader whose clause is unchanged, with the reason.

F7 (fix before merge). The topics-file refusal has no door and no scope. "`rows.py` refuses the launch naming the file and this card" is not a door, and the draft does not say which launches. If `rows.py walk` loads the file at every launch, a broken onboarding file refuses `story` too, which breaks axis 13. Fix: door "restore `factory/data/onboarding-topics.yaml` from the package"; the refusal is limited to route `onboarding`, and `story` launches go on.

F8 (fix before merge). The cap's edges. (i) The confirming question C4-3 asks for a free-words grant (the card's own edge) counts or not: say which. If it counts, the 11th is refused and her grant is dropped unseen. (ii) The OB-P12 door text nests backticks (`` `refused: ... `not_applicable` ...` `` ), so it renders broken. Write it in one code span or as plain words.

F9 (fix before merge, F-OB5). Option (a) matches the C4-5 portability key ("without this first host's profile, use C4-1's agent-led path") and C4-1's missing-profile branch. But the W-398JGZ record says verbatim "no interim agent-led path is offered to TMNAS", and the draft paraphrases it as "no Copilot profile in the package and no interim plan". The fork must quote that text so the owner sees that (a) reverses it. Option (b) owes passages: the C4-5 portability key, C4-1's "missing profile -> `--route none`", and C4-5 project differs "none -> C4-1's agent-led path". Its refusal also needs a usable door (host-profile plan 2.1 item 1 floor: "start without a person from the command line"). Under (b) a harness without a proven launch line is below the floor, so the door names what makes it pass.

F10 (fix before merge, C3-6 first need). Topics over the cap are written only in the onboarding record (`not_applicable` `first_need: <stage>`). No later story reads that record, and the `else` column has no reader, so "the rest once when first needed" (BOOT 6) rests only on each stage's craft. Fix: a deferred topic gets an entry like an asked one, `applies` its `else` stage, "not asked at onboarding (limit): ask at first need". C2-2 item (6) needs the same for `unavailable` gaps (F14).

F11 (fix before merge, W-304). Recon b1-b13 are each kept or merged (origin column); b14 (knowledge store), b15 (run notes) and b16 (written files) are not named. Name each dropped, with its reason (`knowledge.py`; the record; nothing written into the project). The six start questions: the shipped rows can ask `rules`, `commands`, `conventions`, `results`, `sources` and `risk`, and `test_places` moves to G3.P with a reason (A10). That plausibly covers a six-question start set without stands (recon d1, e1), but it is not verifiable: `project-knowledge-plan.md` is absent here (find over `/`: 0; control: the same find for `BOOT.md` gives 3 hits). Proposed node OB-1a: compare against the old plan's section 3 on the owner's machine. Owner: the architect (W-304's executor), opened by the Lead.

F12 (fix before merge, W-23 build half). Trace 2 ends "the tests stage builds the minimal base (W-23)". No spec card carries that step: grep for `minimal base|bootstrap|no framework` over the spec parts gives 0 hits; the control grep `framework` gives 2 hits. Installing a framework usually touches a product manifest, which X5 and the hooks guard. Proposed node OB-1b: one passage for the plan and tests craft pages (C2) or A10 that has the no-base proposal name a tests root carrying its own manifest. Owner: the Lead (W-23's executor).

F13 (fix before merge). `onboard_topics` is a second implementation of `knowledge_outcome` (C3-3, X7): both check that each id in a list has a live `findings` row `about: <prefix>:<id>` with an outcome. Extend `knowledge_outcome` with a list source and a prefix taken from the gate row, or say why not.

F14 (fix before merge, readers and neighbours). Three readers and neighbours are not amended. The frame coverage row "1.6 project knowledge | C3-6; onboarding: phase 5" still names phase 5. C4-11 says "its interview topic left to onboarding, phase 5: residual" for `secret_patterns`, which needs a topic row or a dropped line with a reason. C2-2 item (6) ("a gap known since onboarding ... named at the first stop") reads gaps that OB-1 leaves only in the onboarding record. The RULES claim that the `keys` column is the interview carrier is also unmet: the shipped table has no `keys` column and gives most keys no topic. Fill it, and name its reader. Stale base: HEAD 72a31279 contains origin/main d19be45e (0 commits on main missing).

F15 (fix before merge). The card adds gate row OB.1 against the `gate_rules` ceiling of 45 (`forge/budgets.json`). The frame's section 3 already has 40 rows, and the amending cards' rows are not counted. Name the row: key, count before and after, reason.

## Seam and class notes
- OB-P11 changes the C4-1 start form. A19 still lists `start --route story` forms, and OB-P10 extends that list additively. Nothing is reordered.
- The answer row holding a pasted secret is marked "analog for C4-3" with no executor. That row is `ask.py`'s and belongs to C4-3 or C4-10. Proposed node OB-1c, owner the Lead. A bare line asking someone to pass it on is not a carrier.

## Spot-checks
- Old texts: a script over section 3 counted each `Old: «...»` in frame, part 3, part 3b and part 4-2: 15 texts, each count 1.
- `questions_max` pinned value: `grep -rl` over `factory`, `forge` (py/json/yaml/md) finds only the draft; control `secret-patterns` gives 3 files.
- `ask.py answer` refused under a launch env: C4-3 Delivers, quoted in F2.
- Draft size 38,733 bytes (`wc -c`), under 40,000.

## Trail
- Read: the draft whole; BOOT; owner-words records W-23, W-62, W-126, W-304, W-313, W-359, W-360, W-381, W-392JGZ, W-393JGZ, W-397JGZ, W-398JGZ, W-399JGZ (python json load); RULES Universality lines; frame sections 2g, 3, 4 rows; C3-1 `about`; C3-2 table header; C3-6 whole; C3-3 predicate list; C4-1, C4-3, C4-4, C4-5 Delivers in part; A10's G3.P waiver; C2-2 item (6); C4-11 residual; host-profile plan 2.1 and 16; recon a1-a35, b1-b16, e1, e9.
- Commands: `git status --porcelain` (journal file only, not mine); `git merge-base --is-ancestor origin/main HEAD` -> yes; greps as cited; `python -B forge/tools/refs.py check` -> `refs: green`.
