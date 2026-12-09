# Pass 3 carries, round 4: carries 2, 3, 8, 9, 10, 15, 17, 18, 21 measured; passages P4C-1..P4C-19 (t-9967JGZ, designer draft r0, node L-203HOU step 3, 09.12.2026)

source: forge/specs/20261209-pass3-carries.md (items 2, 3, 8, 9, 10, 15, 17, 18, 21); rulings forge/specs/20261209-slimming-pass-3-rulings.md (2 (b), 2 (c)); fold round 2 brief (C3-3 group R3, applied 718498e); forge/owner-words.yaml; the live parts named per passage; form: forge/specs/drafts/20261209-clash-K2-draft.md.
handoff: this file, whole. owns: this file only. The Lead applies P4C-1..P4C-19 (one Old each, no range form) to part4b, part4b-2, part5, part6, part7 and part9.
designer: forge/specs/drafts/20261209-carries-r4-draft.md (on the Lead's acceptance)
manifest-skip: the DoD scratch apply (`apply2.py <draft> --write`, then `refs.py check` on a tree under scratchpad/t-9967JGZ-1) -- no shell in this role (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both (section 6). The scratch folder was not created.
manifest-skip: readers list attached by the Lead -- the brief's three readers are answered in section 5, plus a Grep over READER_ROOTS less RECORDS.
No shell: every count below is a Grep over the working tree of the main checkout. `.git/HEAD` names branch `ccr-8f3f01ea-yyf9dt` at e218306 (Read of the ref file), not the Lead's 07bccf4: working tree vs HEAD not measured (estimate, not verified).

## 1. Outcome per carry
- carry 2 (F117's W-210 B14/B18 paragraph -> B18): DRAFTED, P4C-1 (B18 gains Delivers (g)). Fork Q2 (B18 (e) states the opposite of the built D-4 road).
- carry 3 (A27's two `origin` values stay until the C3-3 fold): WAITS -- A27's own round. The C3-3 fold ran (round 2, group R3, applied 718498e) and kept A27 on C3-3's `amended by:` line as a whole mechanism, so the two values stay in A27, once each. Fork Q3 (re-target).
- carry 8 (part4b: B9 "waits", B1 eval lines in sections 5 and 6): DRAFTED, P4C-7..P4C-19. The word was given: W-82 (25.11 ~21:38, plan question 11, executed_in `forge/tools/retro.py`, which exists by Glob). B1's eval was withdrawn by W-245.
- carry 9 (draft-local ids in part3, part4-2, part8, LQ3-2 (a)): CLOSED for the LQ3-2 shapes, carriers resolved (section 3). The four owner-question tokens left (`owner 20:50 Q3`, `Q6` x2, `Q2`) are owner words with no registry record: fork Q5.
- carry 10 (two owner words without registry id): CLOSED. part8 A30 now cites W-432JGZ, and part10 A33 L19 now cites W-433JGZ (section 3).
- carry 15 (A32 L23 gets a pointer to `check-selection`): CLOSED. L23 already reads "each step with its expected result (an observation as `check-selection` says, A32 L4)" (section 3).
- carry 17 (B17 (f) hung-call check has no text in part9): WAITS -- B17's 2 (c) fold, or B17 leaving by 2 (b). (f) is built in `forge/hooks/budget.py` and the code differs from the w211 draft. Fork Q4.
- carry 18 (two A25 owner words without W-id, part6 and part7): DRAFTED, P4C-2 and P4C-3. Both cite W-438JGZ. The siblings in the same card A27 are P4C-4 (W-438JGZ) and P4C-5 (W-432JGZ).
- carry 21 (W-438JGZ is the A25 word; cite it): DRAFTED, the same passages P4C-2 and P4C-3, plus P4C-6 (A25's own STATUS line, part5). Fork Q6 (timing).

## 2. Passages
Form: **P4C-n** <part>, <card, section>. Old: «...» New: «...».

### 2a. Carry 2

**P4C-1** part9, B18 Delivers, after (f) DUTIES LINE. The new (g) is the W-210 B14/B18 paragraph. It stood only in part6 F117 (now in forge/archive/spec-history/20261126-forge2-light-factory-spec-part6.md, under F117), and no live part holds it: Grep `W-210` over the live parts finds 0. The paragraph's D-4 path is rewritten to the archive path, which Glob finds. The last sentence is fork Q2's option (a). Old: «(fr:A7 also bars the Lead from certifying its own edit).» New: «(fr:A7 also bars the Lead from certifying its own edit).
  - (g) LAUNCH AND ITS DISPATCH LINE (W-210; D-4): the task id, owns and DoD are available to the preflight before the launch. A successful launch writes exactly one `dispatch` event with its returned handle. A failed launch writes no `dispatch`; what the preflight keeps held for it is decided by D-4 (`forge/archive/reviews/20261130-architect-queue.md`, wl-23): the prepared owns stay held until a relaunch or a tooling reject. The B14/B18 integration demonstrates both cases before acceptance. Where this card differs from D-4, D-4 stands. The preflight line is `prepare` (task id, role, owns, DoD), written by `dispatch.py new` only on success. This covers the amends line (fields `owns` and `dod` on `dispatch`; "no event added"), (a) (the `dod` and the builder window read from `dispatch` lines), (e) (its ORDER; a refused `check` that leaves a `dispatch` line) and the edge that writes the line first. The rewrite of these lines is D-4's open item.»

### 2b. Carries 18 and 21 (W-438JGZ: "...идею откладываем в последнюю фазу", 2026-11-26~01:38, asked "A25, the replay of a manual pass"; W-432JGZ: "пусть с расходами, это же скорее метрика чем реальные деньги", 2026-11-26)

**P4C-2** part6, B15 FIDELITY, the deferred-card example. Old: «(e.g. A25, deferred to the last phase by the owner's word)» New: «(e.g. A25, deferred to the last phase by the owner's word W-438JGZ)»

**P4C-3** part7, A27 (4) THE PORTIONES, A25's portion. Old: «until then no portion, key or edge here leans on it (the owner's word).» New: «until then no portion, key or edge here leans on it (the owner's word W-438JGZ).»

**P4C-4** part7, A27 amends, the C4-4 clause. This is a sibling in the same card: the same A25 word. Old: «the whole card is deferred to the plan's last phase (the owner's word; no evidence kind» New: «the whole card is deferred to the plan's last phase (the owner's word W-438JGZ; no evidence kind»

**P4C-5** part7, A27, the result folder clause. This is a sibling in the same card. The word is W-432JGZ, whose `open` reads "spend figures are a metric in forge 2 and may stand in files". Old: «spend stays as a metric (the owner's word; no money-in-files check» New: «spend stays as a metric (the owner's word W-432JGZ; no money-in-files check»

**P4C-6** part5, A25 STATUS. This is carry 21 on the card itself: W-438JGZ's `executed_in` names "part5.md, A25 (deferred to the last phase)". Old: «deferred to the last phase by the owner's word of 26.11.2026» New: «deferred to the last phase by the owner's word W-438JGZ (26.11.2026)»

### 2c. Carry 8 (W-82 given; B1's eval withdrawn by W-245)

**P4C-7** part4b, section 1 Adds. B9's word was given (W-82); its card's status line already reads "accepted by the owner's word". Old: «B9 waits for the owner's word (plan question 11); no card depends on it.» New: «B9 by the owner's word W-82 (plan question 11); no card depends on it.»

**P4C-8** part4b, section 1 frame invariants, P31. This sibling of the B1 eval lines is in the same file: B1's eval was withdrawn by W-245, and B1's card already says "No `measure/boot-eval/` ... are built". Old: «P31 one launcher (B1's eval only through `arm.py`); » New: «»

**P4C-9** part4b, section 1 checks table. The eval row leaves (as P4C-8); the Old spans the row and the next row's head. Old: «| boot eval: answers vs key, blind, margin | B1 | judgment (critic) | - |
| registry shape;» New: «| registry shape;»

**P4C-10** part4b, section 1 Order (as P4C-7). Old: «B9 after C1-4, C1-7 and the owner's word.» New: «B9 after C1-4 and C1-7 (the owner's word W-82 given).»

**P4C-11** part4b-2, section 5, the C0-4 line. B1's amends still hold `stand: none`; `eval: boot` and `FORGE_EVAL_ARM` left with the eval (B2's edge: "the exception for `FORGE_EVAL_ARM` is withdrawn"). Old: «`stand: none`, `eval: boot`, `launch` sets `FORGE_EVAL_ARM` (B1)» New: «`stand: none` (B1; its eval withdrawn, W-245)»

**P4C-12** part4b-2, section 5, C1-1 line. Old: «B9 `ask_owner` rule (after her yes)» New: «B9 `ask_owner` rule (W-82)»

**P4C-13** part4b-2, section 5, C1-4 line. Old: «`logs/journal/git-hooks.jsonl` (after her yes)» New: «`logs/journal/git-hooks.jsonl` (W-82)»

**P4C-14** part4b-2, section 5, C1-5 line. Old: «B9 `refuse` lines (after her yes)» New: «B9 `refuse` lines (W-82)»

**P4C-15** part4b-2, section 5, C1-7 line. Old: «row "retro reading" (B9, after her yes)» New: «row "retro reading" (B9; W-82)»

**P4C-16** part4b-2, section 5, B7 line. Old: «- B7 gains the retro step only after her yes (B9).» New: «- B7 gains the retro step (B9; W-82).»

**P4C-17** part4b-2, section 6, `forge/BOOT.md` readers (the eval reader left with W-245). Old: «B1 eval (fingerprint), » New: «»

**P4C-18** part4b-2, section 6, journal event list readers. Old: «B9 `retro.py` (reads, after her yes)» New: «B9 `retro.py` (reads)»

**P4C-19** part4b-2, section 6, `logs/journal/*.jsonl` readers. Old: «written by C1-5's git hooks only after her yes on B9» New: «written by C1-5's git hooks (B9)»

### 2d. Old uniqueness (DoD: every Old once)
- One Grep -o per alternation of escaped Olds, over glob `*light-factory-spec*` in forge/specs (all live parts at once), content mode:
  - P4C-1: 1, part9 line of B18 (f).
  - P4C-2, -3, -6: 1 each (part6 B15 FIDELITY line, part7 A27 (4) line, part5 A25 STATUS line).
  - P4C-4, -5: 1 each (part7, two lines of A27).
  - P4C-7, -8, -10: 1 each (part4b lines of section 1). P4C-9's first line: 1 (the table row); its second line follows it (Read).
  - P4C-11..-19: 1 each (part4b-2 sections 5 and 6), each on its own line.
- So every Old counts 1 across all live parts, not only in its target part. Olds are pairwise disjoint (no two on one line), no New holds another Old, no Old or New holds « or » inside, and no head holds "Old: ".
- apply2's hint: every head starts with its part (`part9`, `part6`, `part7`, `part5`, `part4b`, `part4b-2`); no head names another part before its own.
- Key phrases now -> after apply (estimate):
  - `after her yes` in part4b-2: 7 -> 0.
  - `FORGE_EVAL_ARM|eval: boot|boot eval|B1's eval|B1 eval` in part4b and part4b-2: 4 lines -> 0, except B2's K6 and edge in part4b (the "withdrawn" mentions), which stay.
  - `W-438JGZ` in the live parts: 0 -> 4. `W-82` in the live parts: 0 -> 7 (Grep `W-438JGZ|W-82\b|W-245`: part4b 4 hits, all W-245 lines).
  - `W-210` in the live parts: 0 -> 1.
  - `(the owner's word)` in part7: 1 -> 0.
  - `B9 waits` in the live parts: 1 -> 0.

## 3. Measurements behind the closed and waiting carries
- carry 9, LQ3-2's two shapes (the review's counts were at 813477a; now counted in lines):
  - `\b[QREN][0-9]+\b`: part3 41, part4-2 8, part8 1 (control: part3b 28 in the same call).
  - `\bS([1-9]|1[0-2])\b`: part3 0, part4-2 0, part8 14 (control: the part8 hits found by the same call).
  - Carriers resolved by Grep -o of every token:
    - part3: the frame contract N1..N9 (defined in part3 section 4, lines `N1.`..`N9.` read), E5 (part10's own E5: "the order part10 E5 gives") and Q3 (`A6 (owner 20:50 Q3)`).
    - part4-2: N1, N9 (frame), R5 (`C4-14 R5`, card-defined), and Q6 x2 and Q2 (`owner's 20:50 Q6`, `owner 20:50 Q6`, `owner (20:50 Q2 "da")`).
    - part8: N9 (frame), and S1..S5 (A29's own lock steps, defined in A29: `- S1. Take L1.` .. `- S5. Decide`).
  - So no seams-brief or review id is left. The other draft-tag shapes (`t-<n> F<n>`, `P3<X><n>-<n>`, `LI-<n>`, `R<n>-<n>`, `F1-<n>`, `(r<n>)`) found 0 hits in the three parts (control: the same call over all live parts found 1, part7 A27's `t-1965 F12`, which is carry 3).
  - The four `20:50 Q<n>` tokens are plan question numbers of the owner's answers of 25.11 ~20:50. The registry holds only Q5 of them (W-179, asked "Вопрос 5"; Grep `"asked": "Вопрос \d` gives 1 hit, the control for its absence) and W-437JGZ (the late requirement, 20:50). They are owner words, not draft-local ids, so they go to fork Q5.
- carry 10:
  - Grep `owner's word 26\.11|25\.11 ~21:01` over the live parts: 0. Control, the same pattern over forge/archive/spec-history: 2 (part8 1: "spend is a metric in forge 2 (the owner's word 26.11; ...)"; part4-3 1).
  - part8 A30 amends now reads "spend figures are a metric in forge 2 and may stand in files (W-432JGZ)", and part10 A33 L19 reads "(E3, A26 L14's form; W-433JGZ)". Grep `W-432JGZ|W-433JGZ` over the live parts counts 7 lines in 6 files, among them part8 1 (A30) and part10 1 (A33 L19).
  - W-433JGZ's `asked` reads "How the red probe is made (25.11.2026 21:01 ...)", and W-432JGZ is dated 2026-11-26.
- carry 15: Grep -o over the live parts finds `an observation as \`check-selection\` says, A32 L4` 1 (part10 A32 L23). Control, same call: `an observation is what is seen, not the action` 1 (part10 A32 L4).
- carry 3:
  - Grep `t-1965|plan record` over the live parts: 1 line, part7 A27 amends C3-3: `origin` "frame 3 X1; plan record 26.11 01:00" and "frame 3 W1; t-1965 F12".
  - part3 C3-3 `amended by:` still names A27 (Read). The fold round 2 brief puts C3-3 in group R3, applied 718498e. The brief's lessons keep a whole mechanism as its own card, and A27 is one (A27 is a whole-mechanism card, its own subject).
  - These values are data the C3-3 builder writes, and A27 (4) ORDER (ii) counts distinct `origin` runs: p3a-g3 Q1 (a), archived.
- carry 17:
  - part9 Grep -i `B17 \(f\)|\(f\) HUNG|hung-call|hung call`: 1, the LIMITS pointer in B17 (a) ("`hung_after_s`, `hung_check_period_s` of the hung-call check in `forge/hooks/budget.py` (W-211)"). Control, the same call shape with `B17 \(d\)|hung`: 2 lines in part9. B17 has Delivers (a)..(e) only (Read).
  - Built: `forge/hooks/budget.py` holds `# card: B5, B17` and the docstring "B17 (f), hung tool calls (W-211)". `limits.json` holds `hung_after_s` 3600 and `hung_check_period_s` 420.
  - The code adds L-104's declared long run (`forge-long-run`, `long run:` line until 4 x hung_after_s): Grep `LONG_RUN|4 x hung` finds budget.py 4 and forge/specs/20261201-w211-hung-process-draft.md 0. So a fold from the draft would be stale against the code.
  - forge/board/plan.json row B17: `"state": "in_work"`.
- carry 2:
  - D-4 (kind decision, forge/owner-words.yaml) splits preflight `prepare` (written by `dispatch.py new` only on success) from `dispatch` (one per confirmed launch, by the W-210 hook or the Lead).
  - Its `open` reads "the amendment of B14 rule 1, B18 (e), the B2 event list and the COORDINATOR line ... drafted by a designer and read by a critic as a plan; executor: Lead".
  - B18 (e) still reads "the Lead writes `journal.py --event dispatch --owns <paths> --dod "<cmd>"` FIRST" and "A refused `check` leaves the new dispatch line written" (Read).
  - The built tools hold `prepare` (Grep `prepare`: journal.py 41, dispatch.py 10).
  - The built hook is `forge/hooks/dispatch_line.py` ("PostToolUse hook on the Agent tool (owner's word W-210)").

## 4. Forks (questions for the Lead; recommendation first)
- **Q1** (snag, the DoD's test line): apply2.py's passage pattern `(?:P2[A-D]|P3[A-Z]\d|LI\d?|F\d|R\d|M)-\d+` does not match the dispatched ids `P4C-<n>` (Read of the script). As it stands, the test line applies 0 passages.
  - (a) Recommended: the Lead adds `P4C` to the alternation (one token) before the run.
  - (b) A fix round renames the ids to a matching form (e.g. `P3C4-n`, which matches `P3[A-Z]\d`). The cost is an r1 of this draft and ids that differ from the dispatch.
- **Q2** (carry 2, B18 (e) vs D-4): (g) carries D-4's road, while (e) states the opposite (dispatch first, a refused `check` leaves a line).
  - (a) Recommended: P4C-1 as drafted, with its last sentence ("Where (e) above differs ..., D-4 stands; the rewrite of (e) is D-4's open item"). The cost is one override sentence of the W-282 kind until D-4's amendment rewrites (e).
  - (b) P4C-1 without that sentence: the card states both roads.
  - (c) Carry 2 waits and rides with D-4's open B18 (e) amendment (a designer plan with a critic). The cost is that the W-210 half has no live home until then (the p3a-g3-g4 review's g3 Q2 note: part6's Forks should not move before that half has a home; they have moved).
- **Q3** (carry 3, its trigger passed): the C3-3 fold ran and the values stayed in A27.
  - (a) Recommended: re-target carry 3 to A27's own round (2 (c), a whole mechanism), with p3a-g3 Q1 (a) kept: the values stay as data.
  - (b) Rewrite now to "frame 3 X1; A27" and "frame 3 W1; C3-2". This changes the distinct-`origin` count that ORDER (ii) reads.
  - Note for that round: a factory data file would carry a forge task tag (`t-1965 F12`).
- **Q4** (carry 17, which road): 2 (b) moves built forge cards to the archive, and B17 is `in_work` with (f) built.
  - (a) Recommended: the Lead's built list decides first. If B17 leaves, (f) needs no card text (its truth is budget.py and its tests). If B17 stays, its fold writes (f) from budget.py's docstring and tests, not from the w211 draft (L-104's long run is in the code only).
  - (b) Fold (f) now from the w211 draft section 3. That is a whole-card fold, and the text is stale against the code.
- **Q5** (carry 9 residual, and the class): the owner's answers of 25.11 ~20:50 to plan questions 1-9 are cited by `Q<n>` with no registry record. Except Q5 (W-179) and the late requirement (W-437JGZ), the class stands in 23 hits (22 lines) over parts 3, 3b, 4, 4-2, 4-3, 4b and 6, some of them Q8, the late requirement (W-437JGZ) (Grep `.{0,150}20:50.{0,80}` over the live parts, read).
  - (a) Recommended: one registry scout (as t-9939JGZ) enters the rule-bearing answers from the archived plan heading "25.11.2026 ≈ 20:50 — ответы владельца на вопросы 1–9", then one passage set cites the W-ids.
  - (b) Keep the dated plan citations (the plan is readable in the archive).
  - The same class in A27: "project MyBooks by the owner's word". The registry holds two records with the same `asked` (W-4 and W-107, 2026-11-25~01:30, "На каких проектах мерить успех"). Not cited here: which one is canonical is the Lead's call.
- **Q6** (carry 21, timing of P4C-6): the carry says "cite it at A25's fold". A25 is a whole mechanism deferred to the last phase, so its fold may be far off.
  - (a) Recommended: apply P4C-6 now. It changes one citation and no rule, and W-438JGZ's `executed_in` already names this line.
  - (b) Drop P4C-6, and the STATUS line keeps "the owner's word of 26.11.2026" until A25's fold.

## 4a. Small choices closed (no design weight; the Lead may reopen)
- The citation form "the owner's word W-<n>" follows part7's header ("the owner's word W-426JGZ") and part8's ("The owner's word W-426JGZ").
- P4C-8, P4C-9 and P4C-17 drop the eval words rather than mark them "withdrawn". B1's card, B2's K6 and B2's edge already carry the withdrawal with W-245, so the reason stands once.
- P4C-11 keeps `stand: none`: B1's amends still name it (the eval was its first reader; whether it still has one is not this pass's decision).
- B9's own status line and B2's event-list line cite "25.11 ~21:38" without W-82. They are listed as analogs (4b), not drafted: their Olds would hold « » (B9) and they are no part of carry 8's sections.
- In P4C-1 the paragraph is kept as accepted under F117. Only "must be available"/"must demonstrate" became the card's present tense, and the review path became the archive path.

## 4b. Analogs (same class, other zones; not drafted)
- Dated owner citations without W-id elsewhere in the live parts (Grep -i `owner(?:'s)? (?:word|words)?\s?(?:of )?\d\d?\.\d\d`):
  - 19 lines in 8 files: part3 2, part3b 2, part4-2 2, part4 2, part4b-2 6, part4b 2, part5 1 (P4C-6), frame 2.
  - Among them: B9 status "25.11 ~21:38" -> W-82; B2 "the owner's yes 25.11 ~21:38" -> W-82; B7 K1 "the owner's word 25.11 ~19:20"; B10 status "25.11 ~21:38" (another word, not looked up); part4b header "~19:20, ~20:50, ~20:56 and ~21:22" (~20:56 is W-81; the others not looked up).
- part9 B21 (lines on BOOT): "a BOOT rule line reruns B1's eval", "No B1 eval rerun", "(no B1 eval rerun)". This is the class of P4C-8 (the eval is withdrawn, W-245), in B21's zone.
- part4b-2 section 6: "plan copy under `forge/specs/` (C0-1): `words.py check` reads ..." -- the plan is archived (B1 Delivers now says "the archived plan copy under `forge/archive/`").
- part5 B14 rule 1 and the B2 event list are named in D-4's `open` beside B18 (e) (fork Q2).
- part8 "A25, deferred to the last phase -- nothing here leans on it" and "waits with A25 (deferred to the last phase)": not owner citations (no word cited), left.

## 5. Readers of the touched files (part4b, part4b-2, part5, part6, part7, part9)
- `forge/tools/refs.py` (`check` scans the parts; forge/refs.json rows).
  - The News add card words with one heading each: B1, B7, B9, B14, B18. They add no L token, no `plan <n>` key and no `<file>:<n>` form. W-438JGZ, W-432JGZ, W-82, W-245, W-210 and D-4 are store ids of forms the parts already carry.
  - refs.json holds legacy rows for part4b, part4b-2 and part6 with empty tokens and no line rows (Read), so P4C-9's removed line shifts no row.
  - Unchanged; the Lead's `refs.py check` judges it (section 6).
- `forge/tools/carry.py` (the ledgers under forge/specs/recon/carry resolve cards by headings): no heading line is in any Old (every Old is a body line), and no card id is renamed. Unchanged.
- The spec parts that cross-cite one another:
  - part6 B15's example still names A25 (now with its W-id).
  - part8's two A25 mentions are unchanged and agree.
  - part4b B7 ("This rule stands whole without B9") is unchanged.
  - part9 B18 (e) against (g): fork Q2.
  - The `amended by:` lines are unchanged (no `amends:` line edited).
- `forge/board/check_coverage.py` reads `^### ([AB]\d+|C\d+-\d+) ` headings only: none changes.
- apply2.py reads the parts (the apply tool): fork Q1.
- Grep -i `light-factory-spec-part(4b|4b-2|5|6|7|9)\b` over forge/ less forge/specs and forge/archive: forge/board/plan.json 24 (file names), forge/owner-words.yaml 9 (RECORDS), forge/refs.json 5 (legacy rows, above).
- The same Grep over factory/, .claude/, measure/tools/, .github/, CLAUDE.md and AGENTS.md: 0. Control, the same glob with `worker` -i: 21 lines in 8 files.
- Grep -i of the rewritten words (`\(after her yes\)|B9 waits|boot eval|FORGE_EVAL_ARM|leans on it \(the owner's word\)|deferred to the last phase by the owner's word`) outside forge/specs, forge/archive and logs: 1, forge/worklist.yaml (RECORDS). Unchanged.
- Records named, unchanged:
  - W-432JGZ's `open` says "part8 A30 cites it" (after P4C-5, part7 A27 cites it too).
  - W-82's and W-438JGZ's `executed_in` agree with P4C-6/-7.
  - D-4's `open` still names B18 (e).
  - forge/specs/SOURCES.md pins the parts by sha256 (10 lines name these parts): the Lead's, as at every apply.
- Blind spots (critic.md readers line):
  - transitive -- refs.py and apply2.py (above).
  - pinned -- SOURCES.md (above); no count of these lines is pinned.
  - built name -- `dispatch_line.py`, `budget.py` and `retro.py` are named, not changed.
  - prose -- COORDINATOR's W-210 line (the hook writes the `dispatch` after a launch) agrees with P4C-1.

## 6. Test (not run: no shell)
The Lead runs the DoD:
`mkdir -p /tmp/claude-0/s/162320899550/scratchpad/t-9967JGZ-1 && git archive HEAD | tar -x -C /tmp/claude-0/s/162320899550/scratchpad/t-9967JGZ-1`
Then from that folder, after Q1 (a):
`python3 /tmp/claude-0/s/162320899550/scratchpad/apply-7/apply2.py <path of this draft> --write`
Then: `python -B forge/tools/refs.py check`

Expected (estimate, not verified):
- apply2 prints `passages 19 applied 19 bad []` and `New not present after all: []` (P4C-8 and P4C-17 have an empty New and are skipped by that check by design).
- It prints byte deltas for six files: part4b, part4b-2, part5, part6, part7, part9.
- `refs.py check` is green.

Outputs: none -- environment check is outside this role's tools -- a tier with Bash is needed.

## 7. Trail
- Read:
  - the dispatch header file (d4.hdr), the carries file whole, the rulings whole, the fold round 2 brief whole, and the K2 draft whole (the form);
  - apply2.py whole and refs.py (forms, `check` head); refs.json (allow and legacy rows);
  - dispatch.py READER_ROOTS and RECORDS; `.git/HEAD` and its ref;
  - owner-words.yaml records W-82, W-180, W-210, D-4, W-245, W-430..W-441JGZ;
  - part4b whole; part4b-2 B7, B9, B10 and sections 5-6;
  - part5 A25 head and STATUS; part6 B15 FIDELITY; part7 A27 head to C3-3 clause, and (4); part8 A28 (a), A29 (c), A30 whole;
  - part9 B17 and B18 whole; part10 A32 whole, A33 head and table; part3 C3-3 head;
  - archived part6 F117 (both paragraphs);
  - the w211 draft whole; budget.py docstring (lines 30-44); dispatch_line.py header; COORDINATOR's W-210 lines;
  - t-9116 digest (B18 vs D-4); p3a-g3 draft Q1, Q2; the local-ids-3 draft whole; worklist L-196JGZ.
- Grep:
  - every count of sections 2d, 3 and 5;
  - `W-210` over forge;
  - `20:50` over the live parts and in the registry; `"asked": "Вопрос \d`; `MyBooks` in the registry;
  - `owner's (word|words)` in part6 and part7; `prepare` in forge/tools; `hung` in forge/hooks;
  - `^### B\d` over all part files; `^## |eval` in part4b-*; `C3-3|A27` in the fold briefs.
- Glob: the part files (live and spec-history), `forge/tools/retro.py`, `forge/archive/reviews/20261130-architect-queue.md`, apply-7.
- similar (another zone, for the Lead): part9 B21's three B1-eval lines; B9/B2/B7/B10 dated citations (4b); the 20:50 answers class (Q5); part5 B14 rule 1 with D-4 (Q2).

## 6. The Lead's passages and rulings (09.12.2026)
Rulings on section 4's forks (decided by the Lead): Q1 (a), done in apply2.py before the run. Q2 (a): P4C-1 as drafted, with its D-4 sentence. Q3 (a): carry 3 goes to A27's own round, fold round 4 group H4 (forge/specs/20261209-fold-round4-brief.md); the values stay as data. Q4 (a): B17 stays `in_work` (4d271ce); when it is built it leaves by 2 (b) and (f)'s truth is budget.py and its tests, so carry 17 closes with no card text (dropped: writing (f) into a card that will leave -- waste, the Architect's H5 reasoning). Q5 (a): a registry scout for the 25.11 ~20:50 answers, then one passage set citing the W-ids (its own task). Q6 (a): P4C-6 applies now.
Fix the class in the same artifact (designer's similar line): part9 B21's three B1-eval lines, the class of P4C-8 (the eval is withdrawn, W-245):

**P4C-20** part9, B21, the BOOT-line sentence. Old: «No BOOT line (B1's line classes are closed and a BOOT rule line reruns B1's eval; line 4 already holds» New: «No BOOT line (B1's line classes are closed; line 4 already holds»

**P4C-21** part9, B21 cost. Old: «pays: every session's start load (bytes read). No B1 eval rerun: no BOOT line.» New: «pays: every session's start load (bytes read). No BOOT line.»

**P4C-22** part9, section 6 readers. Old: «no line from this part any more (no B1 eval rerun).» New: «no line from this part any more.»

## 7. Fix round (critic t-9967JGZ, forge/specs/reviews/20261209-carries-r4-review.md: blocker F1, F2-F5 non-blocking; all taken by the Lead)
F1 taken in P4C-1 (one road: D-4 named over every B18 line it overrides; checked against forge/tools/journal.py::extra_fields, which writes role, owns, dod only on `prepare`). D-4's `open` names "B18 (e)" only; not widened -- words.py has no edit of a record (show, check, resolve, add); P4C-1's sentence names the lines, so the scope stands in the card. F2 taken: P4C-23..25 below. F3: A27's two "MyBooks -- the owner's word" citations stay dated -- W-107 supersedes W-4 but names both projects, not the measuring run's project; no record says it. F4, F5 taken.

**P4C-23** part4b, B2 event list. Old: «the owner's yes 25.11 ~21:38» New: «the owner's yes W-82 (25.11 ~21:38)»

**P4C-24** part4b-2, B9 status. Old: «accepted by the owner's word 25.11 ~21:38» New: «accepted by the owner's word W-82 (25.11 ~21:38)»

**P4C-25** part4b-2, section 6 readers. Old: «plan copy under `forge/specs/` (C0-1)» New: «plan copy under `forge/archive/` (C0-1)»
