# Spec: craft-page pointers every holding set can follow (t-10130PKP r0; t-10133PKP r1)

Intent: L-412PKP; factory/RULES.md Contracts "A path a role needs is given to it -- in its known paths or in the dispatch's own lines -- never searched for". Sweep: forge/specs/recon/20261211-l412-pointer-sweep.md (13 pointers after the Lead's reading). Form: forge/specs/20261211-bug-investigation-spec.md. Review: forge/specs/reviews/20261211-pointer-sets-spec-review.md (critic t-10131PKP). Text in sections A-C is English ASCII, LF. Every OLD below hits once in its file (trail).

designer: this file (r1, for Lead acceptance; both Lead's rulings sections at the end bind, the second over the first)
manifest-skip: readers list -- the dispatch attached none; the designer's own Grep over READER_ROOTS less RECORDS stands in (Readers).

## Revision r1 (full rewrite: section 1 changes)

Changes in r1, one line per critic finding or ruling, `<id> -> change -> section`:
- 1 (blocking, F3 move left three spec texts naming stand) -> F3 re-ruled (b): b2, f1, p8-2, p8-3 withdrawn; frame 2a, part2b C2-3/C2-6 and A29 stay true, answered in Readers -> A, B, D, E, Readers.
- 2 (blocking, order duty with no home at `plan`) -> stand joins `plan` (p3-4, p6-1), so the grouping rule, its run order and its example are read where groups are made -> B, D, E.
- 3 (blocking, pointers on the named road) -> p3-5: test-design.md and automate.md join the "plan did not run" named pages; keys -> 1 (sets table), B, D, E.
- 4 (witness cannot read E) -> E takes td-1/witness.py's key names (`present`, `gone`, `absent_re` per file, `global_counts`); `unchanged` moves to the DoD's `git diff --stat` -> 1 (DoD), E.
- 5 (stale costs) -> section F and F1's figures from the Lead's `wc -c` and the critic's simulated set sizes, adjusted for f1's withdrawal; p8-1 states the `product` pointer cost -> B, F, Forks.
- 6 (b1 decides a mode) -> b1 NEW as the critic wrote it -> A, E.
- 7 (id regex too narrow) -> card, gate and principle id regex added to each page's `absent_re` -> E.
- 8 (per-id clause has no carrier) -> p8-1 puts the clause in the `craft_ref` cell beside its id -> B, E.
- 9 (row names collide with principle keys) -> pointer rows renamed PT1-PT15 -> everywhere.
- 10 (K5) -> K5 cites "has no cap but is added tersely" with the byte figures; no reading asked -> 1.
- ruling F2 (a) "c1 and c3 not applied" -> c1, c3 removed from A with their notes -> A, E.

## 1. Scope, nodes, invariants, variety

Goal: every page pointer on a craft page resolves in every set that holds the page -- the target is loaded in that set, named by path in that set's context, or the pointer gives way to the sentence the reader needs there; no rule gains a second home.

Effective sets before this spec (part3 C3-2 craft column, part6 A26 amends as the brief reads them, part8 A28 `craft_ref`, part3 C3-2's "plan did not run" context line -- K1):

| set | loaded | named by path, not loaded |
|---|---|---|
| sources | requirements, questions-to-person, test-design | - |
| product | stand, exploration | bug (A28 `craft_ref`) |
| plan | requirements, check-selection, test-design, levels, automate, regression, questions-to-person | - |
| tests | test-case, test-design, test-code, manual-pass, exploration, red-analysis, automate, questions-to-person, stand, deep-look | bug (A28); requirements, check-selection, levels while `plan` has no `exits` row |
| reds | red-analysis, bug, test-design, test-case, questions-to-person, stand, exploration, deep-look | requirements, check-selection, levels while `plan` has no `exits` row |
| explore (launch at `reds`) | exploration, deep-look, test-design, red-analysis | - |
| report | report | as `reds` while `plan` has no `exits` row |

Nodes (disjoint owns; one PR; ORDER: a set addition lands with its page edit or before it, so no commit leaves a pointer its set cannot follow):
- N1 pages. owns: /home/user/Forge2-for-QAFactory/factory/craft/automate.md, check-selection.md, deep-look.md, questions-to-person.md, red-analysis.md, stand.md, requirements.md (same folder). Text: A.
- N2 sets. owns: /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-2 `product`, `plan`, `reds` rows, the note under the table, the "plan did not run" context line), /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part6.md (A26 craft sets, STAGE 2, STAGE 5 test-case phrase), /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part8.md (A28 `craft_ref` only). Text: B.
- N3 witness. The one witness is /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py, run as `python3 -I <witness.py> <root> forge/specs/20261211-pointer-sets-spec.md`; it reads section E as written; no second reader is written.

DoD (each node): each OLD hits once with `grep -F` before the edit and 0 times after; the witness prints PASS; no byte > 0x7F and no CR in a touched factory file (the witness checks both for every factory/ key); headings of each touched page byte-identical to before; `wc -c` of the seven pages before and after, and of each set's loaded pages before and after (section F), in the report; `git diff --stat` shows no line for factory/data/craft-pages.yaml, factory/craft/manual-pass.md, exploration.md, bug.md, and none for the frame spec or part2b.

Invariants -> check:
- a path a role needs is given to it (RULES Contracts) -> section D pointer map; E part3/part6/part8 keys and `global_counts`.
- one home per rule (forge/BOOT.md "one home"; RULES "one home") -> no inline sentence restates its target's rule (b1 routes, g1 names what sources writes); the `check_group` rule stays on stand (F3 (b)); E `global_counts` "without proven isolation".
- text read at every stage "has no cap but is added tersely: every run pays for it" (RULES Writing factory code) -> K5; section F; each set addition carries its measured cost.
- a producer and its readers change in one commit (RULES Continuity; Changing the factory) -> a page's pointer and its set change in one PR (ORDER).
- a change finds its twins (RULES One action, one way) -> stand's flaky sentence and its twin in test-code: test-code keeps its pointer (`tests` loads red-analysis and stand), stand drops the clause (pointer PT13).
- every form is a default (RULES Universality) -> no form is touched.
- no id and no forge reference inside a page; English ASCII -> E `absent_re` per page; the witness's byte checks.
- the oracle phrase "the requirements and the other named sources" -> d1, E key.

test: (strongest first) td-1/witness.py over E, all touched files (N3) | expected from: this spec E. A live run of a stage on the new sets is outside this spec.

Checks added: E keys -- owner data (the witness), class presence and xref. No critic criterion is added or changed. Direction of error (existing pages take a wider role: questions-to-person read at `product` and `explore`, manual-pass at `reds` and `explore`, stand at `plan`): toward a larger context and more questions asked, never toward a pass; no code reads page text. Adversarial inputs: the explore launch reads manual-pass's Outcome ("every check the plan gives to a hand walk") and believes it owes a manual-pass report -> it walks no plan check; its context line "you are the deep look" and its exit (A36) owe none; the `product` performer reads questions-to-person and asks about everything -> the page's own "Ask only what a person owns" binds it; the planner reads stand's run rules and starts running checks -> stand is read for what a check needs from the stand and for groups; running is stage 4's; a planner reads b1 and walks every message Then by hand -> b1 keeps "its presence may still be automated".

Variety walk (frame spec section 1):
- axes 1-13: variety: none -- which page a stage loads and how a page points to another are the factory's own route (P31, one for all); no axis value is read; a project's practice for asking, grouping checks or drafting bugs reaches the role as before (the pages' common rule).

project differs: craft sets, `craft_ref` ids and clauses, named pages, page pointers -> n/a -- package-internal (the route is the factory's own, P31); how a question is written, how checks are grouped, how a bug is drafted -> unchanged roads: the person's word, then the project's practice found by the performer, then the page's default (the index's common rule).
free agent: no -- a free agent reads what it needs as it goes; a factory role reads what its set hands, so a pointer to a page its set lacks is a dead end a free agent never meets; the change gives the role the page, its path, or the sentence it needs at that spot. Cost: larger `product`, `plan`, `reds` and `explore` launches (section F).

Contradictions noticed in the brief:
- K1 the brief's effective sets omit two roads that already give a path: A28's `craft_ref` (`product`, `tests`: `bug`, "ids named, not loaded") and part3 C3-2's line naming requirements.md, check-selection.md, levels.md at `tests`, `reds`, `report` while `plan` has no `exits` row. The brief's options (i)-(iii) omit that road: added as option (iv), a named path. A page named on that line brings its own pointers (critic finding 3): p3-5.
- K2 the sweep's pattern misses two pointers of the class: requirements "the damage classes are defined on `check-selection`" (`sources` lacks check-selection) and bug's three pointers to red-analysis read at `product`, where bug is only named. Added as PT14, PT15.
- K3 A29 (part8) homes the `check_group` rule on stand and has check-selection point the stage-3 performer and its critic to it, while `plan` did not hand stand: pointer PT3, closed by F3 (b), stand in `plan`.
- K4 A26 STAGE 5 says the analyst reads test-case.md "named, not loaded"; part3 C3-2's note loads `test-case` in `reds` (W-506PKP). -> p6-3.
- K5 RULES Writing factory code: a craft page "has no cap but is added tersely: every run pays for it". Byte figures of this spec (section F, `wc -c`): +13728 B questions-to-person at `product` and `explore`, +8735 B manual-pass at `reds` and `explore`, +6217 B stand at `plan`; the page edits remove about 0.4 KB in all.
- K6 questions-to-person says it is the "Craft page for every stage that has to ask a person"; `report` and `onboard` ask too and their sets lack it -> F7 (b): L-413PKP, outside this round.
- K7 factory/craft/test-case.md does not exist; `tests` and `reds` name it; pointer PT11's cost is unknown; the page is outside this round.

## 2. The pointers

Options: (i) add the target to the sets missing it (loaded every launch); (ii) an inline sentence with only what the reader needs at that spot, never the target's rule; (iii) drop the pointer; (iv) name the target by path in the set's `craft_ref` (A28's road: one line, read when needed). Costs: page bytes per launch, `wc -c` (Lead's rulings). The `rec` column is as ruled (F0, F3 (b)).

| PT | page, section: pointer | target | missing in | (i) cost per launch | rec | reason |
|---|---|---|---|---|---|---|
| PT1 | automate, What to automate: "The level itself is judged on the levels page." | levels | tests (named there only on direct entry) | 3852 B | (iii) a1 | the check reaches `tests` with its level (G3.3); `plan` loads levels whole; on direct entry `tests` is named levels.md already |
| PT2 | check-selection, What the expected result may rest on: "What a person must read is judged on the manual-pass page." | manual-pass | plan | 8735 B | (ii) b1 | the planner writes the Then and judges no perception; it routes the perception part to a hand walk, where manual-pass is loaded (`tests`) |
| PT3 | check-selection, Reuse: "share one `check_group` by the rule on the stand page, which you and the plan's critic read for it." | stand | plan | 6217 B | (i) p3-4, p6-1 | ruled F3 (b): the grouping rule, its run order and its example stay on stand, as frame 2a, part2b and A29 say; `plan`, where groups are made and judged, now loads it |
| PT4 | deep-look, Outcome: "as the manual-pass Outcome says." | manual-pass | reds, explore | 8735 B | (i) F2 (a), no page edit | follows PT6 |
| PT5 | deep-look, Craft: "the requirements page says where to look" | requirements | tests, reds (named on direct entry), explore | 21009 B | (iii) c2 | the parentheses already list where an oracle comes from; how sources are collected is stage 1's work |
| PT6 | deep-look, Where bugs hide: "by the manual-pass rule on what a person must perceive." | manual-pass | reds, explore | 8735 B | (i) F2 (a) | the deep look brings up error messages and judges each as a person perceives it; the rule and its method keep one home |
| PT7 | exploration, Craft: "ask through the `questions-to-person` page" | questions-to-person | product, explore | 13728 B | (i) F1 (a) | both ask (`product`: `critical` and the beyond section; explore: a suspected bug is asked); every question needs the page's form, prices and vocabulary rules |
| PT8 | questions-to-person, Questions about requirements: "(the requirements page says where to look)" | requirements | tests, reds (named on direct entry) | 21009 B | (iii) d1 | at that spot the asker needs only that the sources are silent |
| PT9 | red-analysis, Root cause: "still a bug (the bug page says whose)" | bug | tests (named, A28), explore | 10396 B | (iii) e1 | no duty at that spot; the origin is written while drafting, from the bug page every drafting set holds; explore drafts no bug |
| PT10 | red-analysis, Look around: "(the bug page says how the search is named)" | bug | tests (named), explore | 10396 B | (iii) e2 | how the search is recorded is read when drafting; explore drafts none |
| PT11 | red-analysis, Cases found missing: "Read the `test-case` page before your first case." | test-case | explore | unknown (page absent, K7) | (iii) e3 + p6-3 | `reds` loads test-case (W-506PKP), so the sentence carries no path; explore writes no case |
| PT12 | stand, Craft: "ask the person through the `questions-to-person` page" | questions-to-person | product | 13728 B | (i) F1 (a), no page edit | as PT7 (`plan` holds it too) |
| PT13 | stand, Craft: "whether it is flaky is decided on the red-analysis page." | red-analysis | product, plan (after p3-4) | 20512 B | (iii) f2 | the reader's duty, hand it on as a suspected flaky test, stays; `tests` and `reds` load red-analysis; the twin in test-code stays |
| PT14 | requirements, The register: "(the damage classes are defined on `check-selection`; ...)" (found, K2) | check-selection | sources | 16791 B | (ii) g1, F6 (a) | `sources` writes in words what breaks for the user; check-selection keeps no class list |
| PT15 | bug, Steps and evidence, Origin, Manifestations: three pointers to the `red-analysis` page (found, K2) | red-analysis | product (bug only named) | 20512 B | (iv) p8-1, F5 (a) | `product` drafts a bug only for a breach with no test (A28 (d)): a named path, as A28 does for bug |

Not pointers (the Lead's reading, kept): automate's "on the stand that has the clock", red-analysis's "on the stand" (twice): an environment; exploration's "they belong to the `test-design` and `deep-look` pages": a disclaimer (S5).

## A. Page edits (N1)

Form: OLD is verbatim inside one line; NEW replaces it; untouched text stays byte-identical.

### a1 automate.md, What to automate (PT1)

OLD:
```
 climbs the ladder again. The level itself is judged on the levels page.
```
NEW:
```
 climbs the ladder again.
```

### b1 check-selection.md, What the expected result may rest on (PT2; critic finding 6)

OLD:
```
What a person must read is judged on the manual-pass page.
```
NEW:
```
Whether a person can read and act on what a Then shows is walked by hand, where it is judged as a person perceives it; its presence may still be automated.
```

### c2 deep-look.md, Craft (PT5)

OLD:
```
an earlier version, its docs, a standard; the requirements page says where to look), quoted.
```
NEW:
```
an earlier version, its docs, a standard), quoted.
```

### d1 questions-to-person.md, Questions about requirements (PT8)

OLD:
```
When requirements and the other named sources (the requirements page says where to look) are silent
```
NEW:
```
When the requirements and the other named sources are silent
```

### e1 red-analysis.md, Root cause (PT9)

OLD:
```
a defect older than this story is still a bug (the bug page says whose).
```
NEW:
```
a defect older than this story is still a bug.
```

### e2 red-analysis.md, Look around (PT10)

OLD:
```
- Before drafting, search for a duplicate (the bug page says how the search is named).
```
NEW:
```
- Before drafting, search for a duplicate.
```

### e3 red-analysis.md, Cases found missing (PT11)

OLD:
```
Take the case form from the earlier stage's road. Read the `test-case` page before your first case.
```
NEW:
```
Take the case form from the earlier stage's road.
```

### f2 stand.md, Craft (PT13)

OLD:
```
hand it on as a suspected flaky test; whether it is flaky is decided on the red-analysis page.
```
NEW:
```
hand it on as a suspected flaky test.
```

### g1 requirements.md, The register of requirements (PT14, F6 (a))

OLD:
```
(the damage classes are defined on `check-selection`; no answer is a question, never a guess)
```
NEW:
```
(who loses what, in words, for example data, money or access; no answer is a question, never a guess)
```

Unchanged, answered: exploration (PT7) and stand's question sentence (PT12) stay under F1 (a); deep-look's two manual-pass pointers stay under F2 (a); check-selection's `check_group` line and stand's grouping line and example stay under F3 (b); bug's three red-analysis pointers stay (PT15); test-code's "whether it is flaky is decided on the red-analysis page" and "the stand page keeps its own rule" stay (`tests` loads both).

## B. Set edits (N2)

### p3-1 part3, C3-2 `product` row, craft cell (F1 (a))

OLD:
```
| stand, exploration |
```
NEW:
```
| stand, exploration, questions-to-person |
```

### p3-2 part3, C3-2 `reds` row, craft cell (F2 (a))

OLD:
```
| red-analysis, bug, test-design, test-case, questions-to-person, stand |
```
NEW:
```
| red-analysis, bug, test-design, test-case, questions-to-person, stand, manual-pass |
```

### p3-4 part3, C3-2 `plan` row, craft cell (F3 (b))

OLD:
```
| requirements, check-selection, test-design, levels, automate, regression, questions-to-person |
```
NEW:
```
| requirements, check-selection, test-design, levels, automate, regression, questions-to-person, stand |
```

### p3-5 part3, C3-2 "plan did not run" context line (critic finding 3)

OLD:
```
check-selection.md, levels.md -- read them before your first such row
```
NEW:
```
check-selection.md, levels.md, test-design.md, automate.md -- read them before your first such row
```

### p3-3 part3, the note under the C3-2 table

OLD:
```
where manual-pass and deep-look point to it for narrowing a failure down: W-509PKP.
```
NEW:
```
where manual-pass and deep-look point to it for narrowing a failure down: W-509PKP; `questions-to-person` in `product` and in A26's `explore` row, where exploration and stand send a question through it, `manual-pass` in `reds` and in that row, where deep-look points to its rule on what a person must perceive, and `stand` in `plan`, where check-selection points to its `check_group` rule; test-design.md and automate.md among the pages named while `plan` has no `exits` row, since the named pages point to them: L-412PKP (forge/specs/20261211-pointer-sets-spec.md).
```

### p6-1 part6, A26 C3-2 craft sets (F1 (a), F2 (a), F3 (b))

OLD:
```
red-analysis (W-509PKP); `tests` + deep-look (F111 (a)); `product` unchanged (stand, exploration; never deep-look).
```
NEW:
```
red-analysis (W-509PKP), questions-to-person, manual-pass (L-412PKP); `tests` + deep-look (F111 (a)); `product` = stand, exploration, questions-to-person (L-412PKP); never deep-look; `plan` + stand (L-412PKP).
```

### p6-2 part6, A26 STAGE 2 (F1 (a))

OLD:
```
STAGE 2 (`product`; pages stand, exploration).
```
NEW:
```
STAGE 2 (`product`; pages stand, exploration, questions-to-person).
```

### p6-3 part6, A26 STAGE 5 (PT11, K4)

OLD:
```
read factory/craft/test-case.md before your first case row (its self-check A32 L23; named, not loaded)
```
NEW:
```
the `test-case` page is in the `reds` set (W-506PKP; its self-check A32 L23)
```

### p8-1 part8, A28 `craft_ref` (F5 (a); critic findings 5, 8)

OLD:
```
new column `craft_ref` (`product`, `tests`: `bug`; W1 reads it as it reads `craft`)
```
NEW:
```
new column `craft_ref` (`product`: `bug`, `red-analysis`; `tests`: `bug`; W1 reads it as it reads `craft`; each entry is a page id with its own "read it before ..." clause in the same cell, one data row per id, which `context.py` prints after the id's path, and code holds no clause; `red-analysis` at `product`: "read it before you cut a breach down for a bug draft", since the bug page points to it; the two `product` pointer lines cost about 210 B per launch: L-412PKP)
```

## D. Pointer map after the change

Every remaining page pointer, by the sets holding or naming its page: automate -> none; bug -> red-analysis x3: `reds`, `tests` loaded, `product` named (p8-1); check-selection -> test-design x3, levels, stand: `plan` loads all three (stand by p3-4); on the named line test-design is loaded or named (p3-5); deep-look -> manual-pass x2: `tests` loaded, `reds` (p3-2), `explore` (p6-1); deep-look -> red-analysis x2, test-design x3: `tests`, `reds`, `explore` load them; exploration -> questions-to-person: `tests`, `reds` loaded, `product` (p3-1), `explore` (p6-1); levels -> automate: `plan` loaded, named line (p3-5); manual-pass -> red-analysis x2: `tests`, `reds`, `explore`; questions-to-person -> none; red-analysis -> none; regression -> automate: `plan`; requirements -> test-design: `sources`, `plan`, named line (p3-5); stand -> questions-to-person: `product` (p3-1), `plan`, `tests`, `reds`; test-code -> red-analysis, stand: `tests`. The one exception is exploration's disclaimer (S5).

## E. Acceptance keys (witness, N3)

Read by td-1/witness.py: per file, `present` (case-insensitive substring), `gone` (exact case-sensitive substring absent), `absent_re` (Python regex, no match); for every factory/ key the witness also refuses a byte > 0x7F and a CR; `global_counts`: lines matching, case-insensitive (`grep -ciE`), per file of factory/craft/*.md, `others` = every other file there. `\n` in a `present` entry is a newline (the sentence ends its line). Run the id regexes on the base first: a hit already on the base is reported to the Lead, not fixed here.

```json
{
 "factory/craft/automate.md": {
  "present": ["a case that becomes automatable after a person's answer climbs the ladder again.\n"],
  "gone": ["levels page"],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "factory/craft/check-selection.md": {
  "present": [
   "whether a person can read and act on what a then shows is walked by hand, where it is judged as a person perceives it; its presence may still be automated.",
   "share one `check_group` by the rule on the stand page, which you and the plan's critic read for it."
  ],
  "gone": ["manual-pass page"],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "factory/craft/deep-look.md": {
  "present": [
   "an earlier version, its docs, a standard), quoted.",
   "as the manual-pass outcome says.",
   "by the manual-pass rule on what a person must perceive."
  ],
  "gone": ["requirements page"],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "factory/craft/questions-to-person.md": {
  "present": ["when the requirements and the other named sources are silent on an expected value"],
  "gone": ["requirements page"],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "factory/craft/red-analysis.md": {
  "present": [
   "a defect older than this story is still a bug.\n",
   "- before drafting, search for a duplicate. a story draft",
   "take the case form from the earlier stage's road. a supplied case"
  ],
  "gone": ["bug page", "`test-case` page"],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "factory/craft/stand.md": {
  "present": [
   "hand it on as a suspected flaky test. the rerun after",
   "without proven isolation get one `check_group` and run in the order of its check list. the plan's critic judges this.",
   "ask the person through the `questions-to-person` page"
  ],
  "gone": ["red-analysis page"],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "factory/craft/requirements.md": {
  "present": ["(who loses what, in words, for example data, money or access; no answer is a question, never a guess)"],
  "gone": ["defined on `check-selection`"],
  "absent_re": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b", "forge/"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": [
   "| stand, exploration, questions-to-person |",
   "| red-analysis, bug, test-design, test-case, questions-to-person, stand, manual-pass |",
   "| requirements, check-selection, test-design, levels, automate, regression, questions-to-person, stand |",
   "check-selection.md, levels.md, test-design.md, automate.md -- read them before your first such row",
   "and `stand` in `plan`, where check-selection points to its `check_group` rule"
  ],
  "gone": [
   "| stand, exploration |",
   "questions-to-person, stand | G5.1",
   "regression, questions-to-person |",
   "check-selection.md, levels.md -- read them"
  ]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part6.md": {
  "present": [
   "red-analysis (w-509pkp), questions-to-person, manual-pass (l-412pkp);",
   "`product` = stand, exploration, questions-to-person (l-412pkp); never deep-look; `plan` + stand (l-412pkp).",
   "stage 2 (`product`; pages stand, exploration, questions-to-person).",
   "the `test-case` page is in the `reds` set (w-506pkp; its self-check a32 l23)"
  ],
  "gone": [
   "`product` unchanged (stand, exploration; never deep-look)",
   "named, not loaded); a supplied case"
  ]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part8.md": {
  "present": [
   "`craft_ref` (`product`: `bug`, `red-analysis`; `tests`: `bug`;",
   "one data row per id",
   "the two `product` pointer lines cost about 210 b per launch",
   "without proven isolation get one `check_group`, run in the order of its check list (frame 2a), judged by the g3.c critic;",
   "one line pointing the stage-3 performer and its critic to that rule"
  ],
  "gone": ["(`product`, `tests`: `bug`; W1"]
 },
 "global_counts": {
  "levels page": {"levels.md": 1, "check-selection.md": 1, "others": 0},
  "manual-pass (page|outcome|rule)": {"deep-look.md": 2, "others": 0},
  "requirements page": {"others": 0},
  "bug page": {"others": 0},
  "test-case.? page": {"others": 0},
  "stand page": {"check-selection.md": 1, "test-code.md": 1, "others": 0},
  "red-analysis.? page": {"bug.md": 3, "deep-look.md": 2, "manual-pass.md": 2, "test-code.md": 1, "others": 0},
  "questions-to-person.? page": {"exploration.md": 1, "stand.md": 1, "others": 0},
  "on .check-selection.": {"others": 0},
  "without proven isolation": {"check-selection.md": 1, "stand.md": 1, "others": 0},
  "check_group": {"check-selection.md": 1, "stand.md": 2, "others": 0}
 }
}
```

Key notes: the check-selection, stand and part8 `present` lines on `check_group` pin the withdrawn edits as not applied (F3 (b)); the part3 `gone` "regression, questions-to-person |" holds only once the `plan` cell gains stand. Files that must stay untouched are the DoD's `git diff --stat` line, not keys (the witness has no `unchanged`).

## Readers (no list attached by the Lead; designer's Grep, each answered)

- the seven pages -> factory/data/craft-pages.yaml: ids, files, titles, `statements`, `critic_criteria` unchanged; every row's `"stages": []` is empty (Grep `"stages": \[` 15 hits, `"stages": \[[^\]]` 0). Unchanged.
- the seven pages -> their How checked ("Not generated yet" on every page): A21's `pages_check.py --write-how-checked` (factory/tools absent: Glob none; positive control Glob `factory/craft/*.md` 15) regenerates the How checked of questions-to-person, manual-pass and stand with the rows due at the new stages when built: changes in its card, never by hand.
- the pages -> forge/BOOT.md ("manual-pass evidence", a code example): unchanged.
- the pages -> forge/archive, forge/specs reviews and drafts: history, never edited. Unchanged.
- part3, part6, part8 -> forge/refs.json 2, forge/worklist-rows.yaml 1 (Grep `spec-part(3|6|8)\b` outside records and archive: 3 hits in 2 files): names only, unchanged. C3-2's builders (`stages.yaml`, `rows.py` W1, `context.py`; factory/data holds only craft-pages.yaml and secret-patterns.yaml): change in their card by p3-1, p3-2, p3-4, p3-5, p6-1, p8-1; W1 finds each new id's page present (questions-to-person.md, manual-pass.md, stand.md, red-analysis.md, test-design.md, automate.md exist).
- frame spec 2a `check_group` ("C2-4 `stand.md`, A29; judged at G3.C"), part2b C2-3 Delivers ("A29: `check-selection` points to the `stand` page's rule"), part2b C2-6 and A29's seeded set `measure/seeded/stand/shared-resource/` and its test (critic finding 1): true after r1 (the rule stays on stand, now loaded at `plan`). Unchanged.
- part8 A29 K13 (a G3.C finding on two groups sharing one account): the plan critic reads check-selection's pointer and the stand page, both in `plan`. Unchanged.
- part8 A28 CHOICE ("pointer -- about 80 B per `product` launch"): the Lead's choice for the bug line, unchanged text; p8-1 states the two-line cost (about 210 B).
- part10 A31 (Delivers "questions-to-person to sources, plan, tests and reds"; K5): still true; the widening is stated in C3-2's note and A26 (p3-3, p6-1). Unchanged.
- part6 A26 K6 ("the `product` context holds neither" deep-look nor the reds line): unchanged and true.
- Blind spots (critic readers line): Grep `(?i)questions-to-person|red-analysis|deep-look|check-selection|levels page|manual-pass|requirements page|bug page|stand page|test-case` over the repo less forge/specs, forge/archive, logs, owner-words, worklist: 38 hits in 15 files -- factory/RULES.md 1, craft automate 1, bug 3, check-selection 3, deep-look 5, exploration 2, levels 1, manual-pass 2, questions-to-person 1, red-analysis 3, requirements 1, stand 2, test-code 1, craft-pages.yaml 11, forge/BOOT.md 1. Answers: pages per section D; RULES.md (the page named as a home of question rules) unchanged; craft-pages.yaml and BOOT.md above. Transitive readers: a page added or named brings its own pointers -- questions-to-person after d1 none; manual-pass -> red-analysis (held by `reds`, `explore`); stand at `plan` -> questions-to-person (held), red-analysis dropped by f2; red-analysis named at `product` none after e1-e3; levels, check-selection, requirements on the named line -> automate, test-design (p3-5). Built path or name: none renamed. Pinned value: the `product`, `plan` and `explore` page lists -- Grep `stand, exploration|pages stand|exploration, deep-look, test-design` outside archive: part3 1, part6 2 (edited here), the rest records (history); the `plan` cell is pinned in part3 only (Grep, 1 hit). Short stem: `stand` searched as `stand page` and `stand.md`. Prose out of scope: forge/specs drafts and reviews, history. Stale base: environment check is outside this role's tools -- a tier with Bash is needed (the critic: base bbe45b0 is origin/main: no).

## Forks (all ruled; options kept for the record)

- F0 the table's per-pointer options: ruled, every recommendation taken.
- F1 questions-to-person in `product` and `explore` (PT7, PT12): (a) add to both [ruled]; (b) a named path in both `craft_ref` cells; (c) no set change. Cost of (a): +13728 B per launch of each; `product` 10445 -> about 24077 B (+130%), `explore` 45250 -> 67512 B (+49%, with F2).
- F2 manual-pass in `reds` and `explore` (PT4, PT6): (a) add to both [ruled]; (b) named path plus an inline Outcome clause; (c) inline sentences (a second home of the perception rule). Cost of (a): +8735 B per launch of each.
- F3 the `check_group` rule's home (PT3): (a) move the grouping to check-selection [withdrawn after critic t-10131PKP: three spec texts and a seeded set name stand]; (b) add stand to `plan` [ruled: +6217 B per `plan` launch]; (c) a named path to stand.md in `plan`.
- F5 bug's pointers to red-analysis read at `product` (PT15): (a) named in `product`'s `craft_ref` [ruled; about 130 B more per launch, 210 B for both lines]; (b) add red-analysis to `product` (+20512 B); (c) nothing.
- F6 the found pointer in requirements (PT14): (a) g1 [ruled]; (b) add check-selection to `sources` (+16791 B).
- F7 questions-to-person at `report` and `onboard` (K6): (b) its own worklist node [ruled: L-413PKP, outside this round].

## Small choices closed

- S1 OLD form: inside one line, each unique in its file (trail); fences, since several OLDs hold backticks.
- S2 the set additions cite L-412PKP until the owner's word gives an id; the Lead replaces it then.
- S3 new ids go at the end of each set list (no order meaning).
- S4 b1 takes the critic's wording (finding 6).
- S5 exploration's disclaimer kept, the Lead's reading.
- S6 test-code's twin flaky pointer kept (`tests` loads red-analysis).
- S7 p6-3 keeps the A32 L23 citation, drops "named, not loaded".
- S8 the witness is td-1/witness.py, so E uses its key names; the critic's ekeys.py stays the critic's scratch.

## F. Sizes (`wc -c`; the builder re-measures before and after)

Page bytes, measured (Lead's rulings): stand 6217, levels 3852, automate 8300, questions-to-person 13728, manual-pass 8735, red-analysis 20512, deep-look 7784, bug 10396, requirements 21009, check-selection 16791; derived from the critic's measured set sums: exploration 4228 (`product` 10445 less stand), test-design 12726 (`explore` 45250 less exploration, deep-look, red-analysis); regression not measured; test-case 0 (absent).

Page deltas (designer's count of OLD/NEW, `estimate` until `wc -c`): automate -47, check-selection +97 (b1), deep-look -42, questions-to-person -39, red-analysis -120, stand -57 (f2), requirements +10.

Per set, loaded pages, before -> after (the critic's simulated `wc -c` sums at r0, plus 134 B where r0's f1 was counted; `plan` and `sources` from the page bytes above):
- sources: 47463 -> 47434 (-29).
- product: 10445 -> about 24077 (+130%), plus about 210 B of `craft_ref` lines.
- plan: 76406 + regression -> about 82587 + regression (+6181: stand 6160 after f2, check-selection +97, requirements +10, automate -47, questions-to-person -39).
- tests: 100075 -> about 99770.
- reds: 75591 -> about 84068 (+11%).
- explore: 45250 -> 67512 (+49%).
- report: unchanged loaded pages; on direct entry two more paths named (p3-5, tens of bytes).

## Reading trail

r0: read whole the sweep, the form spec, factory/craft automate, check-selection, deep-look, exploration, questions-to-person, red-analysis, stand, manual-pass, levels, bug, factory/RULES.md Contracts to Changing the factory; in part part6 A26, part8 A28 (a)-(d), part3 C3-2 rows and note, requirements.md, craft-pages.yaml head, critic.md readers lines; Greps as listed in Readers and the OLD checks. r1: read the review whole, both Lead's rulings sections, td-1/witness.py and t-10131PKP-1/ekeys.py; Grep part3 for the `plan` row cell and "check-selection.md, levels.md -- read them before your first such row" (1 hit each, lines of one file). Every OLD of sections A and B: one hit in its file (the critic's apply.py on copies for the r0 ones; Grep for p3-4, p3-5). Not run: `wc -c`, git, the witness (no shell).

## Edits with the rulings

N1: a1, b1, c2, d1, e1-e3, f2, g1. N2: p3-1 to p3-5, p6-1 to p6-3, p8-1. Withdrawn: b2, f1, p8-2, p8-3 (F3 (b)); c1, c3 not applied (F2 (a)).

## Lead's rulings (11.12.2026)

- F0: every row's recommendation is taken.
- F1 (a): questions-to-person joins `product` and the explore row. Measured `wc -c factory/craft/questions-to-person.md` = 13728 B (not ~15.4 KB), so about +13.7 KB per launch of each; a question in factory words with no prices costs the person more than the bytes (P27).
- F2 (a): manual-pass joins `reds` and the explore row; `wc -c` 8735 B. c1 and c3 not applied.
- F3 (a): the `check_group` grouping lives on check-selection, stand keeps the run order.
- F5 (a): red-analysis named in `product`'s `craft_ref`.
- F6 (a): g1.
- F7 (b): not this round; recorded as its own worklist node with an executor and a witness.
- Sizes in section F that are `estimate` are re-measured by the builder with `wc -c` before and after (measured now: stand 6217, levels 3852, automate 8300, questions-to-person 13728, manual-pass 8735, red-analysis 20512, deep-look 7784, bug 10396, requirements 21009, check-selection 16791). test-case.md is absent in the repo (K7): e3 and p6-3 stand as drafted, the page itself is outside this round.

## Lead's rulings after critic t-10131PKP (verdict blocker, forge/specs/reviews/20261211-pointer-sets-spec-review.md)

- F3 re-ruled (b): stand joins the `plan` set (+6217 B per `plan` launch, `wc -c`); the grouping rule stays on stand, as frame 2a, part2b C2-3/C2-6 and A29 already say. b2, f1, p8-2, p8-3 are withdrawn; P3 closes by the set addition. This removes findings 1 and 2.
- Finding 3: add test-design.md and automate.md to the part3 "plan did not run" line's named pages, with a key each.
- Finding 4: section E takes the key names the witness reads (`present`, `gone`, `absent_re`, per file), or the builder runs the critic's evaluator `/tmp/claude-0/s/677096537136/scratchpad/t-10131PKP-1/ekeys.py` as the one witness; the spec names which.
- Finding 5: section F and F1's percentages restated from the measured sizes; p8-1 states the `product` pointer cost.
- Finding 6: b1 NEW as the critic wrote it (presence may still be automated).
- Finding 7: the id regex added to `absent_re_each_touched_page`.
- Finding 8: p8-1 says the per-id clause lives in the `craft_ref` cell beside its id.
- Finding 9: pointer rows are named PT1-PT15.
- Finding 10: K5 cites the "added tersely" sentence of factory/RULES.md and states the byte figures; no reading is asked.
