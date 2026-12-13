# Lead's rulings on the page-spec drafts of idea L-415PKP (2026-12-12)

Drafts ruled here (each r0 or its size/heading fix):
- forge/specs/20261211-test-case-page-spec.md (t-10150PKP)
- forge/specs/20261211-test-data-page-spec.md (t-10146PKP)
- forge/specs/20261211-impact-analysis-page-spec.md (t-10148PKP)
- forge/specs/20261211-api-and-contract-page-spec.md (t-10147PKP)
- forge/specs/20261211-test-doubles-page-spec.md (t-10149PKP)
- forge/specs/20261211-page-sections-spec.md (t-10151PKP)

The pointer spec forge/specs/20261211-stage-task-pointer-spec.md (t-10139PKP) is ruled in its own file; its r2 carries its
review and the audit fixes. The owner's words W-521PKP and W-522PKP land in forge/specs/20261212-free-path-blocks-spec.md
(t-10160PKP), not in the pointer spec (corrected 12.12.2026).

## Common rulings

- R1 landing order. The pointer spec lands first (its N1). The page specs land after it, one at a time, in this order:
  test-case, test-data, impact-analysis, api-and-contract, test-doubles, page sections. Each landing writes its
  craft-pages.yaml row in the `read_when` form only (never `"stages": []`), adds its own `actions` rows, writes its own
  stage-set cells in part3 C3-2 against the then-current line, re-counts the page and action counts the pointer's
  witness keys pin, and re-measures the craft-pages `cost` in forge/mechanisms.json. Every fork about landing order or
  counts resolves to this rule.
- R2 content brings its own pointer line. A spec that brings new content adds the action rows and `read_when` ids that
  reach it; the pointer spec is not reopened for them.
- R3 seams. A change to a page that another spec owns is handed to that spec as an OLD/NEW pair and applied in that
  spec's r2, after its critic. No spec writes another spec's page. The pairs handed now are listed under each spec.
- R4 the free path (owner's words W-521PKP, now principle P32 in forge/PRINCIPLES.md). The factory supplies blocks to
  any path the agent builds; a flow is a fixed path of them. The same pointer reaches a free path (pointer r2). So a
  page's actions are worded as tester actions that make sense outside any stage ("prepare test data", not "stage 4
  step 2").

## Per spec

- test-case (t-10150PKP): F1-F4 (a); F5 by R1; F6-F8 (a). Its edit id renamed `p1` stands.
- test-data (t-10146PKP): F1 by R1; F2 (a), this spec writes the four set cells; F3 (a); F4 (a); F5 (a): the pointer
  pairs go to their owners in r2 -- bug.md to t-10151PKP, test-code.md to t-10149PKP, check-selection.md to t-10148PKP;
  F6 (a). Received for its r2: test-doubles F5, the manual-pass mock line pair.
- impact-analysis (t-10148PKP): F1 (a), the regression.md pair goes to t-10151PKP's r2; F2 (a); F3 (a), written by this
  spec (R2); F4 by R1; F5 (a), this spec writes the `plan` set cell; F6 (a). Received for its r2: test-data F5, the
  check-selection pointer pair.
- api-and-contract (t-10147PKP): F1 (a); F2 by R1; F3 (a), this spec writes the `plan` and `tests` cells; F4 (a); F5 (a);
  F6 (a).
- test-doubles (t-10149PKP): F1 by R1; F2 (a); F3 (a), this spec writes the two C3-2 cells; F4 (a), lands after
  api-and-contract (R1 order); F5 (a), the pair goes to t-10146PKP's r2; F6 (a). Received for its r2: test-data F5, the
  test-code pointer pair.
- page sections (t-10151PKP): F1 (b) by R2, this spec adds the `reproduce-report` action and both `read_when` ids;
  F2 (a); F3 (a); F4 (a); F5 by R2, this spec adds `stand` to `run-regression`; F6 (a); F7 (a). Received for its r2:
  impact-analysis F1, the regression.md radius pairs; test-data F5, the bug.md masking pointer pair.

## Next

One critic per spec (blind to the other critics), then one r2 per spec carrying its critic's findings and the pairs
received above, then the builders in the R1 order.

## Rulings after the critics (2026-12-12, second pass)

Reviews read: forge/specs/reviews/20261212-test-case-page-review.md, -test-data-page-review.md,
-api-and-contract-page-review.md, -test-doubles-page-review.md, -page-sections-review.md, -impact-analysis-page-review.md. Every r2 takes its own critic's findings and these rulings.

- R5 no pinned counts. No E key pins an absolute page count, action count or the craft-pages byte `cost`: a key checks
  the row's presence, its `read_when` ids, its own `actions` rows and its set cells. The landing node of every page
  spec owns forge/mechanisms.json and re-measures the `cost` by command in its commit; a node that writes set cells
  owns the part3 file. A set cell edit is written as an insertion ("add `<page>` to the cell of set `<set>`, after
  `<neighbour>`"), never as a whole-line OLD, so the R1 order cannot stale it.
- R6 a link lands with the page it points to. A pair whose NEW text links a page lands in the spec of the page it
  links, whichever page it edits; the earlier ruling R3 is narrowed to this. So: the manual-pass mock pair stays in
  test-doubles (lands 5th), not test-data; the pointer pair on api-and-contract.md toward test-doubles (OLD "Keeping a
  team's fakes of another service in line with the real one is test-double work, not covered here.") goes to
  test-doubles, and the api-and-contract E key on "not covered here" leaves; the real-data link on test-case.md toward
  test-data goes to test-data; test-data's pairs on bug.md, test-code.md and check-selection.md stay with test-data;
  impact-analysis's regression.md pairs stay with impact-analysis. A page edited by several specs takes them in the R1
  order, each OLD re-grepped against the page as the earlier landings left it. Where R6 contradicts a "Received for its
  r2" line under Per spec, R6 decides.
- R7 one home per seam the critics found.
  - Idempotency key: home on api-and-contract (what a retry with the same key must do); test-design's "Concurrent and
    repeated actions" links it, and the sections spec's witness key on "idempotency key" changes to that link.
  - An older version as the oracle: method home on test-design (sections spec); api-and-contract keeps only what the
    comparison proves for consumers and links test-design.
  - Refusal control: check-selection holds the check design (a refusal is two Thens), test-code holds the control that
    passes without the violated condition; every page that touches refusals (api-and-contract, the permission matrix
    in test-design) links both, in that order.
- R8 the free path (P32, owner's words W-521PKP, W-523PKP). A page never assumes a story record: where it says where
  results go, it says "where the work keeps its results (on a flow, the story record)". A free request has no stage;
  the agent-led path is the fallback launch of a flow and keeps its stages.
- R9 store writes. A case, a bug or any project artifact reaches the project's store only after the person approves
  (the delivery stop on a flow, her word on a free path); every page that updates a project artifact says so.
- R10 new `actions` rows (asked by test-doubles r2, S3). A spec that adds an action appends its row at the end of
  `actions` in craft-pages.yaml; specs land in the R1 order, so the rows end up in that order. No spec inserts in the
  middle or reorders existing rows; a later spec's OLD for the list tail is re-grepped as the earlier landings left it.

## Free-path spec (t-10160PKP r0), Lead's rulings 12.12.2026

- F1 (a) the entry is one line in the harness's instruction file, placed by `register --write` on her `write`.
- F2 (a) `start --route none` with no `--follows` stays, as an optional record for a free request.
- F3 (a) every context prints the path line; one form.
- F4 (a) `collect.py path` writes path files under `<work_root>/collect/paths/`.
- F5 (a) the forge-side reading of packs is its own node on L-422PKP, opened after this spec lands.
- F6 (a) the Lead amends forge/FACTORY.md section 2 in the landing round.
- F7 (a) a free request gets every live project entry with its `applies`; areas are L-420PKP's round.
- F8 (a) `exit_check.py --story <id> --outward`, X5 alone, no stage rule; the part3 C3-3 pair goes in this spec's N2.
- F9 (a) the audit's scenarios go to C4-7's measuring run as variant C (audit fixes plan, item 15).
- Size: the spec splits or cuts to 40,000 B; the OLDs that quote the pointer spec's NEW text are re-grepped against
  the pointer spec r2 and its split part, where that text now lives.

## Definition spec (t-10166PKP), Lead's rulings 12.12.2026

- F1 (a) the Russian definition once, verbatim, in FACTORY section 1; BOOT links it in English. Asked of the owner to
  confirm, since her answer W-524PKP names BOOT too; (b) on her word.
- F1 re-ruled (b) on the owner's word W-525PKP ("Вариант б", 12.12.2026): the definition verbatim in BOOT "What we
  build" and in FACTORY section 1; the boot_page and rules_coordinator ceilings rise by the measured need (about 1 KB
  each), the raise a `ratchet-raise: budgets.json <row> -- W-525PKP` commit line in the landing.
- F7 (a) (r2, t-10181PKP) no code check keeps the BOOT and FACTORY copies equal: Q at landing, FACTORY's carrier line
  binds a change to both; c8 measured size + 128 B kept (rules_coordinator +1281 B is "about 1 KB" of W-525PKP).
- F2 (a) this spec lands first; the free-path N4 writes into the new section 2 paragraph.
- F3 (a) stages scoped to a flow. F4 (a) README state column goes, a line points to forge/worklist.yaml.
- F5 (a) the outside-a-flow question inside RULES `free agent:`. F6 (a) q2 rewords the missing-route line (W-523PKP).

## Audit wave 2 seams (items 12, 15, 16; owner's word W-526PKP), Lead's rulings 12.12.2026

- S1 one writer per passage. Item 12 (self-check spec) owns the `How checked` section of every factory/craft page and
  the C2-1 page-form passage on `How checked`. Item 16 (stand-substitution spec) owns the body of
  factory/craft/stand.md outside `How checked`, A9 (part4-2) and A29 (part8). Item 15 (comparison spec) owns C2-7 and
  C2-8 (part2b), C4-7 (part3b) and the measure/ files it names. The definition spec (items 10-11) owns README, BOOT,
  FACTORY sections 1-2 head, RULES and visual/README.md.
- S2 a need in another's passage is written in the drafter's spec as `for <item n>: <need>`, never as a pair; the
  Lead relays it.
- S3 landing order: definition, then 16, then 12, then 15. Each spec's OLDs are read on the tree as the earlier
  landings leave it; a spec drafted now quotes HEAD and its builder re-reads.
- S4 a run (a measuring run, a hand assembly) is an action, not a pair: its spec names the moment it runs and its
  carrier under measure/runs/, and the Lead records it in forge/specs/20261212-audit-fixes-plan.md, Actions.

## Comparison spec (t-10184PKP r0, audit item 15), Lead's rulings 12.12.2026

- Q1 (a) task U is a new free request on MyBooks outside LOCAL-1, keyed by the Lead before any run; the
  `generality not measured` line stays. Q2 (a) at least two fresh runs per arm. Q3 (a) the Lead opens one node on
  part2 C0-4 for the new arms, landing before C4-7 runs (one launcher, P31). Q4 (a) a chosen fallback arm
  `factory-led` on a proven launch, scored. Q5 (a) phase 4 closes with rows 09-12 `not run: item 13 not built`; the
  first free launch on a real project waits for item 13. Q6 (a) the Lead adds the FACTORY lines in the landing round.
  Q7 (a) three training packs by the Lead (two measuring projects and one fixture), redaction checked on planted
  secrets. All taken by the Lead; the owner may cancel any.
- r1 (t-10190PKP, after the r0 review blocker): Q8 (a) the row-13 clause dropped, phase 4 waits for row 13 (errs
  toward not claiming). Q9 (a) U per row of its C2-6-form key, the story per row of C0-4's table; NO FLOWS gets its
  own `free` and `factory` arms (K6 holds). Q2 story projects (a) MyBooks and ao3-wrapper, as K1. All recommended
  options; taken by the Lead; the owner may cancel any.
- r1 re-review (t-10194PKP, fit_with_fixes): R1 recommended NEW taken by the Lead -- the story bar pairs KNOWLEDGE's
  `free+factory` runs with NO FLOWS's own `free` runs, per project; applied by the Lead in the spec (m1 and E).

## Stand-substitution spec (t-10183PKP r0, audit item 16), Lead's rulings 12.12.2026

- F1 (a) substitutes listed before the run, `in_place_of` and `obstacle` kept on the run row, A29 takes a listed free
  substitute. F2 (a) her word or a project knowledge entry allows; an account only her word. F3 (a) a prose knowledge
  entry, no key field. F4 (a) A9's `amends:` names C3-1, C3-3, C3-5 and x1 adds the three back-links (S1 widened by
  those three lines only). F5 (a) no read_when change. F6 (a) the Lead adds the FACTORY section 10 sentence in the
  landing round. F7 (a) a stand is declared as a variant of key `stand` first. All taken by the Lead; the owner may
  cancel any.
- r1 re-review (t-10195PKP, fit_with_fixes): R-1..R-3 applied by the Lead (c2, c5, c6, new pair a8, E keys). S1 widened
  by one more line: Edit y1 writes part3b C4-6's journal kinds list (`stand_substitute`); no other item owns C4-6.

## Self-check spec (t-10182PKP r0, audit item 12), Lead's rulings 12.12.2026

- F1 (a) How checked holds the page's self-check (page text), then the generated block with the critic criteria only;
  gate rows and X1-X7 print only in the stage's context (plan item 12; BOOT provision 2 kept: the page still says how
  the critic judges). F2 (a) one reading line in C2-1 for the cards that say "told at entry: <page> How checked".
  F3 (a) How checked points to the existing Craft self-checks of check-selection, impact-analysis and test-case.
  F4 (a) the stage words in the index's critic criteria stay. All taken by the Lead; the owner may cancel any; the plan
  critic checks F1 against provision 2 and W-81.
- After the r0 review (blocker, forge/specs/reviews/20261212-page-self-check-review.md): finding 2's open call is
  taken by the Lead -- item 12 widens its scope to the stand row's `critic_criteria` in `factory/data/craft-pages.yaml`
  (the same class as p17: item 16's "for item 12" line asks both; one writer, S1 kept, stand.md body stays item 16's).
  Finding 7 (W-81 `open`) is the Lead's at landing, through the words tool.
- r1 (t-10193PKP): F5 (a) N1 owns the craft-pages `cost` in forge/mechanisms.json and re-measures it by command in
  its commit (one road for an index edit). The r1 file (41,969 B) is kept whole: the 40,000 B cap is per draft of one
  dispatch and a spec part may hold several (CLAUDE.md size caps); the same for the stand spec r1 (41,739 B).

## C0-4 new arms spec (t-10200PKP r0, L-428PKP), Lead's rulings 12.12.2026

- Q1 (a) `skills: none` refused while no flow skill ships; NO FLOWS waits, recorded `not run: no flow skill shipped`.
  Q2 (a) the record keeps its mode, a `passes` row in any record of the clone unscores the run. Q3 (a) a `knowledge:`
  key in each `project.yaml`, written before C4-7's runs. Q4 (a) the bytes `context --free` printed, cut at the fence.
  Q5 (a) `arm.py launch` runs `start --route none --follows story`. Q6 (a) and Q7 (a): this spec writes the two pairs
  itself (C4-1 chosen-cause clause; C4-7 K6 "but those C0-4's ARMS cells let differ"), S1 widened by those two lines;
  item 15 and its passages are landed, no other owner. All recommended; taken by the Lead; the owner may cancel any.

## Doc-only wave seams (12.12.2026, owner's word "доделываем всё что можно в облаке без написания кода")

- K1 two parallel designers, one writer per passage. Knowledge spec (L-418PKP, L-419PKP, L-420PKP): C3-6 whole, C3-1
  N6 writer-bound list, C3-2's knowledge-block sentences only, C4-1's brief knowledge clause, C4-12's onboarding
  areas question. Launch-text spec (L-415PKP, pointer spec F7 gaps 7, 9, 10, 13-18, 20): C3-2's other passages,
  assignments.yaml rows, launch template and printed keys. A need in the other's passage is a `for <spec>:` line.
- K2 landing order: knowledge spec first (part3 C3-6 and C3-1 first), then launch-text.
- K3 L-409PKP (non-functional pages) waits for the first working version (W-505PKP); L-404PKP waits for a person-portion
  design; L-150, L-12 need code or an app action: not in this wave.

## Launch-text form spec (t-10203PKP r0, L-415PKP), Lead's rulings 12.12.2026

- Q1 (a) the spec owns the frame passages (f1-f3) and the C4-1 and C4-5 passages for gaps 9, 13, 16, 17, 18 (m1-m6):
  no other wave spec writes them. K1 seam: m3 edits the C4-1 brief's caps-and-write-scope phrase, the knowledge spec
  owns the brief's knowledge clause; by K2 the knowledge spec lands first and m3's OLD is re-hit on that HEAD at
  landing (a miss is a stop, not a rewrite).
- Q2 (a) line forms as `context.py` constants quoted in C3-2. Q3 (a) the frame rule `factory <x>`, one `factory =`
  line; C1-8's pending C4-1 `PATH` sentence is applied in the same landing (0 hits in part3b at HEAD: the builder
  writes it from part2 C1-8 verbatim). Q4 (a). Q5 (a) no `after_critic` field. Q6 (a). Q7 (a) whole text as the first
  message, `prompt_via`. Q8 (a) one counter. Q9 (a) printed keys by C3-6 `readers`. Q10 (a). Q11 (a) load line on
  stdout alone. All recommended; taken by the Lead; the owner may cancel any.
- Pair form, read by the Lead's scratch build: "NEW: OLD + ``x``" = OLD, one space, x; the plan critic checks that
  reading against every such pair.

## Knowledge-area spec (t-10202PKP r0, L-418PKP, L-419PKP, L-420PKP), Lead's rulings 12.12.2026

- Q1 (a) a story's area is an `area` field on its live `understanding` row. Q2 (a) K1 widened by the two clauses
  (frame 2g `area` field and retire row; C3-1 `understanding.area`): the fix round after the plan critic writes them
  as pairs. Q3 (a) supersede rights by rank (a found source never over a person row). Q4 (a) retire covers entries and
  key value rows. Q5 (a) no `areas` key. Q6 (a) narrower first. Q7 (a) the Lead adds two Russian lines to
  forge/FACTORY.md section 7 in the landing round. Q8 (a) a `cases` write with no launch env accepted, the residual
  named. All recommended; taken by the Lead; the owner may cancel any.
- Size: r0 is 46,544 B, over the 40,000 B draft cap by 6.5 KB (the designer hit its token cap at hand-back, the
  draft is whole: 33 pairs apply, witness PASS on a scratch build, FAIL on HEAD). Kept whole for the critic: a split
  costs a fresh designer round with no content gain. The fix round writes its pairs as a separate r1 draft section,
  under the cap on its own. Decided by the Lead; recorded here, not parked.
- Stacking (K2): on a scratch build with this spec applied first, the launch-text spec's 18 pairs still apply (m3's
  OLD hits once) and both witnesses PASS; the landed siblings' witnesses are unchanged.

## C0-4 new arms spec, after the r0.1 review (blocker, forge/specs/reviews/20261212-c04-new-arms-review.md)

- F1 taken as the review's recommended fix: the factory entry line is the bytes the source's `register --print`
  prints, carried into the clone's entry place; never `register --write` (HP-1b keeps her `write`). Not taken: an
  operator-written `hook_registration` answer (P13).
- F2 taken as the review's alternative, which narrows ruling Q6: the caller names the agent-led path only in
  `mode: comparison` on a PROVED launch; in live and night the path stays the fallback of a flow the harness cannot
  launch (W-523PKP, FACTORY.md section 5). F10 then closes with both FACTORY.md lines true.
- F3, F4 and the non-blocking F5-F13 taken as written. F4's seam with the knowledge spec (K1): the free print keeps
  its fence line first and the common knowledge line right after the entries, so that spec's `areas:` line falls
  inside the cut; the knowledge spec's critic and fix round keep that order.
- The fix round is a fresh designer carrying the spec, the review and these lines; a critic re-review reads the fix
  diff and the verdict (`re-review: blocker`).

## Knowledge-area spec, after the r0 review (blocker, forge/specs/reviews/20261212-knowledge-area-review.md)

- F1, F2, F5 taken as the review's fixes: the fix-round relaunch at `reds` (A1 kind `fix_round`) and the case
  author's `fix_round` launch named in n1, n3 and n4; a story reads its area row only once its G1.P closed
  `answered` with that `understanding` row live (her confirmation, so a found judgment never selects her rights:
  frame 2g ADOPTION, P27), before that or waived the common row; `load(story=None)` takes the caller's story, then
  `FACTORY_STORY`, then none.
- F3, F4, F7-F11 taken as written; F6 gives the Q2 pairs (frame 2g, C3-1 `understanding.area`) the fix round writes.
- From the arms review F4 (K1 seam): the free print keeps its fence line first and the common knowledge line right
  after the entries, so the `areas:` line falls inside the cut; the r1 keeps that order and says so in c1.
- The review runs about 2,400 words against the critic's 1,800-word cap, most of it OLD/NEW pairs the DoD asked for:
  taken, not returned.
- The fix round is a fresh designer carrying the spec, the review and these lines; a critic re-review reads the fix
  diff and the verdict (`re-review: blocker`).

## Launch-text form spec, after the r0 review (blocker, forge/specs/reviews/20261212-launch-text-form-review.md)

- F1 taken: C1-8's anchor misses part3b at HEAD (0 hits, checked by the Lead), so Q3 is applied by the spec's own
  pairs m7 and m8, not by a builder writing C1-8 verbatim; Q3's line in these rulings reads "m7, m8 write it".
- F2 taken, widening Q1 by one clause: the spec owns the C4-2 critic-launch clause (pair c1 in the review) so
  `critic.py` launches take the same env, `FACTORY_AGENT`, `PATH` and load lines (one launcher road, P31); no other
  wave spec writes C4-2 (the arms and knowledge specs hold no C4-2 pair, checked by the Lead).
- F3, F4 and the non-blocking F5-F13 taken as written.
- The fix round is a fresh designer carrying the spec, the review and these lines; a critic re-review reads the fix
  diff and the verdict (`re-review: blocker`).

## C0-4 new arms spec, after the r1 re-review (blocker, forge/specs/reviews/20261212-c04-new-arms-r1-review.md)

- R1 (a): every `knowledge:` row is a prose entry written by `add --applies all --scope project`, never `set`, so
  every row lands in the block `context --free` prints and in its sha256 (one road for the knowledge bytes; no row
  sets a key or a right, P13). The `for the knowledge spec (K1)` line names the `--by` value of an operator writer.
- R2 taken: a `--follows` call that meets none of b1's causes is refused, door "start the flow by its route"; one E
  key and one section 4 row. R3 taken as written.
- R4: r1 (54,967 B) kept whole as the knowledge spec was; r2 writes only its own delta section, under the cap.
- Count (COORDINATOR, Escalation): this is the card's second fix round; the r1 blocker came from the review's own
  r0.1 fix text (R1) and its other findings closed, so the round is converging; a third blocker goes to the
  Architect.

## Launch-text form spec r1 (t-10209PKP), Lead's notes 12.12.2026

- Scratch build: 22 pairs apply on HEAD alone and on top of the knowledge spec r0; witness PASS on both, FAIL on
  HEAD (55 lines). The file is 45,214 B, rewritten whole; the r1 section is its own delta, kept as for the other two.
- Sibling of F1 (the designer's similar line): C1-8's other pending sentence, the C4-5 hook-command one, has 0 hits
  in part3b either. Same class (C1-8's Lead-applied sentences never applied), same owner: this spec owns C4-5 (m4-m6),
  so the re-review judges a pair for it and the next round of this spec writes it; no new record.
- For the knowledge spec (K1): the `--by` value of a writer with no launch (the agent-led brief, `--free`, the
  measuring operator's `prepare`) is C3-6's to name; the arms r1 re-review R1 asks the same.

## Knowledge-area spec r1 (t-10208PKP), Lead's notes 12.12.2026

- Scratch build (apply.py extended to g = frame spec, u = part3, inserts indented as the anchor line): 43 pairs
  apply on HEAD, witness PASS, FAIL on HEAD (92 lines); stacked with the launch-text r1 (22 pairs) and the arms r1
  (12 pairs) all apply, knowledge and launch-text witnesses PASS, landed siblings PASS. File 66,603 B, edited in
  place; kept whole as ruled for the other two.
- F11 read by the designer as one verb `stale` (C3-1's), `retire` renamed: taken.
- F2's `for C3-5` clause: K1 widened by it (no other wave spec writes C3-5): the re-review gives its OLD/NEW pair
  and the spec carries it in its next round or by the Lead's fix at fit_with_fixes.

## C0-4 new arms spec r2 (t-10211PKP), Lead's notes 12.12.2026

- Scratch build: 12 pairs apply on HEAD, witness PASS, FAIL on HEAD (41 lines); on the full stack (knowledge r1 ->
  launch-text r1 -> arms r2) all three witnesses PASS and the four landed siblings PASS.
- The designer's sibling of R2 (`start --route none` with no `--follows` on a PROVED launch, meeting none of the
  causes) is the same class and inside b1's line: the re-review gives its clause and it is closed in this spec, not
  parked. The designer's small choice (a `knowledge:` row that is a YAML map refused, door "quote the row as one
  string") is judged by the re-review.

## Launch-text form spec, after the r1 re-review (fit_with_fixes, forge/specs/reviews/20261212-launch-text-form-r1-review.md)

- R1-R4 applied by the Lead as r1.1 (the review's OLD/NEW, R1's prose lines included); 24 pairs apply on HEAD
  alone and on the knowledge r1 build, witness PASS on both, FAIL on HEAD (58 lines); refs green. The spec is ready
  to land after the knowledge spec (K2).
- R5 (an empty `command_root` and C0-4's byte carry run the source's package from a clone): same class as the arms
  spec's F1 (what the clone's entry and hook lines are), inside C0-4's passage, so the arms spec closes it with one
  clause: "an empty `command_root`: the clone's entry and hook lines are the clone's own `register --print` output,
  never the source's bytes"; no new record.

## Owner's word on the free+pages arm (W-530PKP, 12.12.2026)

- "free+pages убираем, проверяем сразу со страницами и знаниями проекта": a new node, L-429PKP, its own spec
  (forge/specs/20261212-drop-free-pages-arm-spec.md, designer t-10215PKP) landing after the arms spec, so the
  running arms review is not changed under it (COORDINATOR: a new owner decision opens a new node).
- Refined the same day by W-531PKP ("Любое плечо должна быть возможность не прогонять в этот или другой
  эксперимент"): no card edit removes an arm. The designer t-10215PKP was stopped and rejected, no spec written.
  Arms stay a catalogue in C0-4; an experiment names the arms it runs. Carriers: a line under the comparison spec's
  arms table (B not run here, C2-7's runs take `free+pages+knowledge`); and at the arms spec's landing the Lead adds
  one sentence to its ARMS passage: "an experiment names the arms it runs; any arm may be left out, named in its
  `result.md` as `not run: <why>`". L-429PKP closes with that landing.

## C0-4 new arms spec, after the r2 re-review (fit_with_fixes, forge/specs/reviews/20261212-c04-new-arms-r2-review.md)

- N1, N2, S applied by the Lead as r2.1; N3 taken: S1 widened by one C4-1 test line (pair b3), as Q6 widened it for
  the clause. Added in the same round: the launch-text r1 review R5 clause and W-531PKP's sentence (arms optional per
  experiment) in a2, each with an E key. 13 pairs apply on HEAD and on the full stack (knowledge r1 -> launch-text
  r1.1 -> arms r2.1); all three witnesses PASS; FAIL on HEAD (46 lines); refs green. Ready to land after the other two.

## Knowledge-area spec, after the r1 re-review (fit_with_fixes, forge/specs/reviews/20261212-knowledge-area-r1-review.md)

- R1-R5 applied by the Lead as r1.1 (the critic's own fix script for k1, g5, K14, k5, u1, u4 and E, read before it
  ran; the prose lines by hand). R2: the `--by` of a writer with no launch is `session` for an agent and the tool's
  own name for a tool (k5); not the C4-4 literal. R6 taken: k15, `mock_base` readers include `context.py` (closes the
  launch-text spec's gap 20 half).
- Full stack on HEAD: knowledge r1.1 (45 pairs) -> launch-text r1.1 (24) -> arms r2.1 (13); all three witnesses and
  the four landed ones PASS; knowledge FAIL on HEAD (96 lines); refs green. All three specs are ready to land as one
  card-edit node (no code), in that order.

## Launch-text gaps r2 spec, the draft's six forks (forge/specs/20261212-launch-text-gaps-r2-spec.md, t-10219PKP)

- Source of the gaps: the hand walk r2 (measure/runs/20261212-l10-tests-stage-prompt-r2/prompt.md, N1-N12, N14) and
  the three-modes r3 (measure/runs/20261212-three-modes-hand-assembly/r3-story.md, B1-B3); Lead ruling at the walk's
  accept: same-class residuals are open gaps, not passes.
- F1 (a): the `debt` words are a build value by the card's word, one home (frame 3 and the amending card).
- F2 (a): `record.py show <ids>` through `load`. The brief's non-goal "no new mechanism" is ruled not breached: a
  read verb over the one existing reader is a small helper of the record form (FACTORY.md, minimum code), and option
  (b) would open a second road to the record that errs toward a dead row read as live.
- F3 (a): the brief tells what is: no measured caps on the agent-led path, write scope by A12's no-env clause.
- F4 (b), against r3's (a): `FACTORY_STORY=<id>` on every factory command of the brief, one road for every tool
  (the env a launch gives), closing the same gap in `record.py`; `get` gains no `--story` flag.
- F5 (a): every launch but a critic's writes knowledge, the case author included.
- F6 (a): `stale` printed beside `set` and `add`.
- Lead build: 28 pairs applied on a scratch copy of HEAD; its witness PASS on the build, FAIL on HEAD; the seven
  earlier witnesses (knowledge-area, launch-text-form, c04-new-arms, comparison-run, stand-substitution,
  page-self-check, free-path-blocks) PASS on the build. Next: the plan critic.
- Plan review fit_with_fixes (forge/specs/reviews/20261212-launch-text-gaps-r2-review.md, t-10220PKP): the six
  findings and the variety clause applied by the Lead as r0.1 (t21, t22, t37, t38, t40, t42, t44, m24); each fix
  grepped once in the rebuilt cards; 28 pairs apply on HEAD; the spec's witness and the seven earlier witnesses PASS
  on the build, the spec's FAIL on HEAD. fixes checked by Lead: forge/specs/reviews/20261212-launch-text-gaps-r2-review.md,
  border 0 (pair text only, no new logic). Ready to land as one card-edit node.

## Hardcode guard spec, the draft's eight forks (forge/specs/20261212-hardcode-guard-spec.md, t-10221PKP; plan W-540PKP)

- F1-F8 all (a), the designer's recommendations: the `default_of` marker counts in `factory/data` only (F1); a level or
  severity token counts paired per file (F2; a lone branch is missed, real projects will show it, W-539PKP); names
  stay out of `factory/data` (F3); test files under the code roots are scanned (F4); `craft-pages.yaml` is scanned
  as data code reads (F5; the plan excludes the craft pages, not their index); code checks the marker's form only,
  the door is the critic's (F6); the nightly base is main 24 hours back (F7); `api` and `manual` stay out (F8).
- Lead check of the pinned OLDs: E1, E2, E4, E5 (protects row), E6, E7 hit once each in their files; E8's OLD hits
  9 times in forge/mechanisms.json, so it is applied only inside the row `ci:universality` (a finding for the plan
  critic to confirm the scoping words). E1 and E2 are applied by the Lead when the spec lands; E3-E8 by the builder.
- Plan review fit_with_fixes (forge/specs/reviews/20261212-hardcode-guard-review.md, t-10224PKP): the seven fixes
  applied by the Lead as r0.1 (section 2 and S9 marker shape; K1 three adversarial rows; K7 one run; E8 count and
  row scope; E9 new, C3-2 loader and W1, its OLD hits once in part3; E5 cost re-measure and N2 skip neighbours;
  case-folding in check_names and the paired rule); 38686 B, 0 non-ASCII. fixes checked by Lead:
  forge/specs/reviews/20261212-hardcode-guard-review.md, border 0 (spec text only, no new logic). The spec is ready
  for its N1 builder once the owner says when forge code is written.

## Cost per ticket spec, the draft's seven forks and the Lead edits (forge/specs/20261212-cost-per-ticket-spec.md, t-10223PKP; plan W-545PKP)

- F1-F7 all (a), the designer's recommendations, each following an owner word: the number is taken at the one
  `context --free` call and a later match or her correction refiles by `journal.py request --to` (F1; W-542PKP:
  no request without a ticket); `entry_line` names `--story`/`--about` through node N-E (F2); profile
  `session_from` with values in data, claude-code's value measured at C4-5's build (F3); the unsure question goes
  inside the agent's chat line, no `ask.py` (F4; W-543PKP: it stops nothing); the Lead's package-change round adds
  the marks to RULES Measurement and money (F5); start-load growth recorded on the `context.py` mechanisms row (F6);
  `--new` on any start (F7; W-542PKP one numbering road).
- Hand-back over the cap (41,433 B, `decomposable:` part A t51-t61 and f31-f33, part B m31-m46; journaled as a
  `decomposable` event). Ruled: kept whole, trimmed by the Lead to 39,997 B. Every DoD item was drafted and the
  30 pairs build; a split would redraft the same pairs at twice the price. Trimmed: readers and trail prose only,
  one small choice that contradicted m39 (the counter's guard: m39's journal lock stands). No pair text cut.
- Lead fix of a pair: m38 wrote its marks inside `(A29))` and broke the landed stand-substitution text (its
  witness failed on the build). m38 now inserts the mark lines after `(A29));`, its E key changed to match, the
  `gone` key on `(A29));` dropped. Build g5: apply.py "applied 30"; this spec's witness PASS on the build, FAIL on
  HEAD; the eight landed witnesses (gaps r2, knowledge area, launch-text form, c04 arms, comparison, stand
  substitution, page self-check, free-path blocks) PASS on the build. Next: the plan critic.
- Plan review blocker (forge/specs/reviews/20261212-cost-per-ticket-review.md, t-10225PKP): 8 blocking findings of
  12. Fix round r1 by a fresh designer (`defect_found` on t-10223PKP). Rulings for r1: findings 1-10 take the
  critic's replacement texts unless the designer returns a fork with a reason; finding 8 is the Lead's own trim,
  ruled: the counter has its own lock `<work_root>/counters.json.lock` with C3-1's wait. Finding 11 (the LOCAL-1
  clash) is fixed in this round, not parked: a pair in C4-7 makes the unfamiliar arm name its own ticket by
  `--story` (part3b is already this spec's file). Finding 12 is fixed in this round: a node N-R with the exact NEW
  text for factory/RULES.md Measurement and money, first line (builder; before C4-6's build). Size: the spec stays
  under 40,000 B; sections 3 (readers) and 6 (trail) move whole to forge/specs/recon/20261212-cost-per-ticket-trail.md,
  the spec keeping a pointer line. F6's start-load estimate is restated with the critic's open-list figure.
- Re-review r1 blocker (forge/specs/reviews/20261212-cost-per-ticket-review-r1.md, t-10227PKP): r0 findings 1, 2, 4
  partly fixed and blocking; 3 and 5-12 fixed; N1-N3 new, non-blocking. Second blocker at the Lead's tier: escalated
  to the Architect (a work-list record --for architect); only this card waits. Lead measurement for the Architect:
  Claude Code cloud 2.1.42 gives the shell `CLAUDE_CODE_SESSION_ID`, which names the transcript
  (measure/runs/20261212-claude-code-session-env/notes.md). Lead proposal, not applied: drop `printed_token` from this
  spec (machinery for an unmeasured host; CLAUDE.md one experiment before machinery), `session_from` takes
  `env:<var>|unknown`; take the critic's texts for findings 2 and 4 and N1-N3; then one re-review.
- Owner 12.12.2026 evening (W-546PKP): the mechanism works on any harness; what Claude's harness shows decides
  nothing. The Lead's earlier proposal (drop `printed_token`, lean on `CLAUDE_CODE_SESSION_ID`) is withdrawn: it
  made a Claude value the road. Revised proposal for the Architect (L-431PKP), not applied: (1) time is paired by
  id, not by session -- every start prints its id (`FREE-<n>`, the path's id), the agent names it on its later
  commands as it names `FACTORY_STORY`, and each end or stage mark carries it, so a piece is bounded by its own
  marks on any harness and two sessions on one ticket never mix (removes r0 findings 1 and 2 at the root); (2)
  tokens: each mark prints one unique line, and the profile's usage reader finds the transcript holding that line
  (any harness with a readable transcript); an env variable naming the session is only a profile shortcut where a
  harness has one; no readable transcript -> tokens `unmeasured`, time still measured; (3) finding 4 by the
  critic's text (the number rule before `record.py init`), N1-N3 by the critic's texts. Intersection to rule: the
  free PDCA spec (forge/specs/20261212-free-pdca-spec.md, another session, landed on main) also edits C3-2 FREE
  PATH and names this spec in its readers.
- Owner 12.12.2026 night (W-552PKP): the counting scheme suits; spec r2 and its cards, no Architect round (L-431PKP
  closed by her word). r2 takes the revised proposal (1)-(3) above and two more: (4) an independent review the free
  PDCA spec allows (its R6: by request, policy or before high-impact sign-off) is a launch of its own and its tokens
  count into the same request and ticket; the reviewer is named on the request's marks like any executor; (5) the
  transcript reader (find the transcript holding a printed line, sum its usage) is one function a later trail check
  (FO-1121 trail_unbacked, offered to the owner) can reuse, so it is named as such and not buried in one command.
- r2 (designer t-10240PKP, 44,755 B over the 40,000 cap; trail file 25,042 B): kept whole as with r0, no trim (the
  split A/B offered splits one mechanism; the plan critic reads it whole). Forks ruled (a): F8 this spec's card edits
  land first, the PDCA cards L-432ROH..L-435ROH are open and their builders re-read the cards; F9 no edit of the
  PDCA spec (R10 defers to t52, one carrier); F10 the mark line on stderr. Build: applied 31, witness PASS on the
  build. Left to the Lead after the plan critic: FACTORY.md section 2, one sentence on the reviewer's tokens. W-552PKP
  is recorded with scope forge though it decides a factory scheme; the store is append-only, so this line is its note.

## L-4 carried rows dropped (owner W-551PKP, 12.12.2026)

- FO-47, FO-48, FO-74, FO-51, FO-1089, FO-1105, FR-63: verdict `dropped`, carrier none, removed from the `carry:` lines
  of CLAUDE.md, forge/COORDINATOR.md, .claude/agents/critic.md and .claude/agents/scout.md. The rule-cuts gate reads the
  `rule-cut:` lines of the commit that records this section. FO-1121 stays carried and goes to L-437PKP (W-553PKP).
