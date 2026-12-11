# Spec: craft-page pointers every holding set can follow (t-10130PKP, designer draft r0)

Intent: L-412PKP; factory/RULES.md Contracts "A path a role needs is given to it -- in its known paths or in the dispatch's own lines -- never searched for". Sweep: forge/specs/recon/20261211-l412-pointer-sweep.md (13 pointers after the Lead's reading). Form: forge/specs/20261211-bug-investigation-spec.md. Text in sections A-C is English ASCII, LF. Every OLD below hit once in its file before this draft (trail).

designer: this file (draft for Lead acceptance)
manifest-skip: readers list -- the dispatch attached none; the designer's own Grep over READER_ROOTS less RECORDS stands in (Readers).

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

Nodes (disjoint owns; one PR; ORDER: N1's c-edits of check-selection and stand (the `check_group` home) land in one commit; a set addition lands with its page edit or before it, so no commit leaves a pointer its set cannot follow):
- N1 pages. owns: /home/user/Forge2-for-QAFactory/factory/craft/automate.md, check-selection.md, deep-look.md, questions-to-person.md, red-analysis.md, stand.md, requirements.md (same folder). Text: A.
- N2 sets. owns: /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-2 `product`, `reds` rows and the note under the table), /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part6.md (A26 craft sets, STAGE 2, STAGE 5 test-case phrase), /home/user/Forge2-for-QAFactory/forge/specs/20261126-forge2-light-factory-spec-part8.md (A28 `craft_ref` under F5 (a); A29 stand and check-selection lines under F3 (a)). Text: B.
- N3 witness. owns: scratchpad/<task>-1/ only; a script reads the JSON of section E and prints one line per key, pass or fail.

DoD (each node): each OLD hits once with `grep -F` before the edit and 0 times after; every E key holds; no byte > 0x7F and no CR in a touched factory file; headings of each touched page byte-identical to before; `wc -c` of the seven pages before and after, and of each set's loaded pages before and after (section F), in the report; factory/data/craft-pages.yaml, manual-pass.md, exploration.md, bug.md untouched (`git diff --stat` shows no line for them).

Invariants -> check:
- a path a role needs is given to it (RULES Contracts) -> section D pointer map; E part3/part6/part8 keys and `global_counts`.
- one home per rule (forge/BOOT.md "one home"; RULES "one home") -> no inline sentence restates its target's rule (b1 routes, g1 names what sources writes); the `check_group` rule keeps one home (F3); E `global_counts` "without proven isolation".
- text read at every stage is added tersely (RULES Writing factory code) -> section F; each set addition carries its cost in its fork.
- start load: "factory text added to a role's start load removes at least as much" (RULES Writing factory code; threshold unset, tool none yet) -> K5: not measurable today; F1 and F2 (a) add without removal, as W-509PKP and W-510PKP did; named in their costs.
- a producer and its readers change in one commit (RULES Continuity; Changing the factory) -> a page's pointer and its set change in one PR (ORDER).
- a change finds its twins (RULES One action, one way) -> stand's flaky sentence and its twin in test-code: test-code keeps its pointer (`tests` loads red-analysis and stand), stand drops the clause (P13).
- every form is a default (RULES Universality) -> no form is touched.
- no id and no forge reference inside a page; English ASCII -> E `absent_re_each_touched_page`.
- the oracle phrase "the requirements and the other named sources" -> d1, E key.

test: (strongest first) witness over E, all touched files (N3) | expected from: this spec E. A live run of a stage on the new sets is outside this spec.

Checks added: E keys -- owner data (the witness), class presence and xref. No critic criterion is added or changed. Direction of error (existing pages take a wider role: questions-to-person read at `product` and `explore`, manual-pass at `reds` and `explore`): toward a larger context and more questions asked, never toward a pass; no code reads page text. Adversarial inputs: the explore launch reads manual-pass's Outcome ("every check the plan gives to a hand walk") and believes it owes a manual-pass report -> it walks no plan check; its context line "you are the deep look" and its exit (A36) owe none; the `product` performer reads questions-to-person and asks about everything -> the page's own "Ask only what a person owns" binds it; a planner reads b1 and walks every message Then by hand -> b1 covers only what a person must read and act on.

Variety walk (frame spec section 1):
- axes 1-13: variety: none -- which page a stage loads and how a page points to another are the factory's own route (P31, one for all); no axis value is read; a project's practice for asking, grouping checks or drafting bugs reaches the role as before (the pages' common rule).

project differs: craft sets, `craft_ref` ids, page pointers -> n/a -- package-internal (the route is the factory's own, P31); how a question is written, how checks are grouped, how a bug is drafted -> unchanged roads: the person's word, then the project's practice found by the performer, then the page's default (the index's common rule).
free agent: no -- a free agent reads what it needs as it goes; a factory role reads what its set hands, so a pointer to a page its set lacks is a dead end a free agent never meets; the change gives the role the page, its path, or the sentence it needs at that spot. Cost: larger `product`, `reds` and `explore` launches (F1, F2; section F).

Contradictions noticed in the brief:
- K1 the brief's effective sets omit two roads that already give a path: A28's `craft_ref` (`product`, `tests`: `bug`, "ids named, not loaded") and part3 C3-2's line naming requirements.md, check-selection.md, levels.md at `tests`, `reds`, `report` while `plan` has no `exits` row. So the bug pointers are already followed at `tests`, and requirements and levels are named at `tests`/`reds` on direct entry. The brief's options (i)-(iii) also omit that road: added as option (iv), a named path (`craft_ref`), about 100-160 B per launch.
- K2 the sweep's pattern misses two pointers of the class: requirements "the damage classes are defined on `check-selection`" (`sources` lacks check-selection; the shape "on `<page>`") and bug's three pointers to red-analysis read at `product`, where bug is only named (A28) and red-analysis absent. Added as P14, P15 (F6, F5).
- K3 A29 (part8) homes the `check_group` rule on stand and has check-selection point the stage-3 performer and its critic to it, while `plan` does not hand stand: the card's own design is pointer P3. -> F3.
- K4 A26 STAGE 5 says the analyst reads test-case.md "named, not loaded"; part3 C3-2's note loads `test-case` in `reds` (W-506PKP). -> b-edit p6-3.
- K5 RULES Writing factory code: "factory text added to a role's start load removes at least as much"; `stage_start_load` is unset, so set additions cannot be weighed against it; stated in F1, F2.
- K6 questions-to-person says it is the "Craft page for every stage that has to ask a person"; `report` and `onboard` ask too and their sets lack it. No page points there, so it is outside the 13; -> F7.
- K7 factory/craft/test-case.md does not exist (Glob over factory/craft: 15 pages, none test-case); `tests` and `reds` name it (part3 note: "a set naming a page lands with the page or after it"). P11's cost is unknown.

## 2. The pointers

Options: (i) add the target to the sets missing it (loaded every launch); (ii) an inline sentence with only what the reader needs at that spot, never the target's rule; (iii) drop the pointer; (iv) name the target by path in the set's `craft_ref` (A28's road: one line, read when needed). Costs: page bytes per launch, `estimate` (section F gives each figure's source and the command). Each row's recommendation is a fork for the Lead (accept the column or name another option per row).

| P | page, section: pointer | target | missing in | (i) cost per launch | rec | reason |
|---|---|---|---|---|---|---|
| P1 | automate, What to automate: "The level itself is judged on the levels page." | levels | tests (named there only on direct entry) | ~4.1 KB | (iii) a1 | the check reaches `tests` with its level (G3.3); `plan` loads levels whole; on direct entry `tests` is named levels.md already |
| P2 | check-selection, What the expected result may rest on: "What a person must read is judged on the manual-pass page." | manual-pass | plan | ~8.7 KB | (ii) b1 | the planner writes the Then and judges no perception; it needs to route such a Then to a hand walk, where manual-pass is loaded (`tests`) |
| P3 | check-selection, Reuse: "share one `check_group` by the rule on the stand page, which you and the plan's critic read for it." | stand | plan | ~6.6 KB | (ii) b2 + f1, F3 (a) | the line already states the grouping whole; groups are made and judged at `plan`; stand keeps the run order, read where groups run |
| P4 | deep-look, Outcome: "as the manual-pass Outcome says." | manual-pass | reds, explore | ~8.7 KB | (i) F2 (a), no page edit | follows P6; under F2 (b)/(c): (ii) c1 |
| P5 | deep-look, Craft: "the requirements page says where to look" | requirements | tests, reds (named on direct entry), explore | ~21.0 KB | (iii) c2 | the parentheses already list where an oracle comes from; how sources are collected is stage 1's work |
| P6 | deep-look, Where bugs hide: "by the manual-pass rule on what a person must perceive." | manual-pass | reds, explore | ~8.7 KB | (i) F2 (a) | the deep look brings up error messages and judges each as a person perceives it; the rule and its measuring method have one home; an inline sentence would restate its core |
| P7 | exploration, Craft: "ask through the `questions-to-person` page" | questions-to-person | product, explore | ~15.4 KB | (i) F1 (a) | both ask (`product`: `critical` and the beyond section; explore: a suspected bug is asked); every question needs the page's form, prices and vocabulary rules |
| P8 | questions-to-person, Questions about requirements: "(the requirements page says where to look)" | requirements | tests, reds (named on direct entry) | ~21.0 KB | (iii) d1 | at that spot the asker needs only that the sources are silent; the oracle phrase becomes "the requirements and the other named sources" |
| P9 | red-analysis, Root cause: "still a bug (the bug page says whose)" | bug | tests (named, A28), explore | ~10.4 KB | (iii) e1 | the clause adds no duty at that spot; the origin is written while drafting, from the bug page, which every drafting set holds (`reds` loaded, `product`/`tests` named); the explore launch drafts no bug |
| P10 | red-analysis, Look around: "(the bug page says how the search is named)" | bug | tests (named), explore | ~10.4 KB | (iii) e2 | how the search is recorded is read when drafting, from the bug page; explore drafts none |
| P11 | red-analysis, Cases found missing: "Read the `test-case` page before your first case." | test-case | explore | unknown (page absent, K7) | (iii) e3 + p6-3 | `reds` loads test-case whole (W-506PKP), so the sentence carries no path; the explore launch writes no case |
| P12 | stand, Craft: "ask the person through the `questions-to-person` page" | questions-to-person | product | ~15.4 KB | (i) F1 (a), no page edit | as P7 |
| P13 | stand, Craft: "whether it is flaky is decided on the red-analysis page." | red-analysis | product | ~20.4 KB | (iii) f2 | the reader's duty, hand it on as a suspected flaky test, stays in the sentence; `tests` and `reds` load red-analysis; the twin in test-code stays |
| P14 | requirements, The register: "(the damage classes are defined on `check-selection`; ...)" (found, K2) | check-selection | sources | ~16.8 KB | (ii) g1, F6 (a) | `sources` writes in words what breaks for the user; check-selection keeps no class list (impact words, harm in words) |
| P15 | bug, Steps and evidence, Origin, Manifestations: three pointers to the `red-analysis` page (found, K2) | red-analysis | product (bug only named) | ~20.4 KB | (iv) F5 (a) | `product` drafts a bug only for a breach with no test (A28 (d)); narrowing is needed then, not each launch: a named path, as A28 does for bug |

Not pointers (the Lead's reading, kept): automate's "on the stand that has the clock", red-analysis's "on the stand" (twice): an environment; exploration's "they belong to the `test-design` and `deep-look` pages": a disclaimer the reader needs nothing from (S5).

## A. Page edits (N1)

Form: OLD is verbatim inside one line; NEW replaces it; untouched text stays byte-identical.

### a1 automate.md, What to automate (P1)

OLD:
```
 climbs the ladder again. The level itself is judged on the levels page.
```
NEW:
```
 climbs the ladder again.
```

### b1 check-selection.md, What the expected result may rest on (P2)

OLD:
```
What a person must read is judged on the manual-pass page.
```
NEW:
```
A Then on what a person must read and act on is walked by hand, where it is judged as a person perceives it.
```

### b2 check-selection.md, Reuse, norms and disagreement (P3, F3 (a))

OLD:
```
share one `check_group` by the rule on the stand page, which you and the plan's critic read for it.
```
NEW:
```
share one `check_group`; the plan's critic judges it.
```

### c1 deep-look.md, Outcome (P4; only under F2 (b) or (c))

OLD:
```
It ends with what slowed or blocked it and what was left unwalked, as the manual-pass Outcome says.
```
NEW:
```
It ends with what slowed or blocked it (the stand, the data, the tools) and what was left unwalked.
```

### c2 deep-look.md, Craft (P5)

OLD:
```
an earlier version, its docs, a standard; the requirements page says where to look), quoted.
```
NEW:
```
an earlier version, its docs, a standard), quoted.
```

### c3 deep-look.md, Where bugs hide in a live flow (P6; only under F2 (c))

OLD:
```
and read it as a person would, by the manual-pass rule on what a person must perceive.
```
NEW:
```
and read it as a person would: whether she can read it and act on it before it goes.
```

### d1 questions-to-person.md, Questions about requirements (P8)

OLD:
```
When requirements and the other named sources (the requirements page says where to look) are silent
```
NEW:
```
When the requirements and the other named sources are silent
```

### e1 red-analysis.md, Root cause (P9)

OLD:
```
a defect older than this story is still a bug (the bug page says whose).
```
NEW:
```
a defect older than this story is still a bug.
```

### e2 red-analysis.md, Look around (P10)

OLD:
```
- Before drafting, search for a duplicate (the bug page says how the search is named).
```
NEW:
```
- Before drafting, search for a duplicate.
```

### e3 red-analysis.md, Cases found missing (P11)

OLD:
```
Take the case form from the earlier stage's road. Read the `test-case` page before your first case.
```
NEW:
```
Take the case form from the earlier stage's road.
```

### f1 stand.md, Craft (P3, F3 (a); one commit with b2)

OLD:
```
- Checks that share a mutable resource (an account, a data set, a results folder) without proven isolation get one `check_group` and run in the order of its check list. The plan's critic judges this.
```
NEW:
```
- Checks of one `check_group` run in the order of its check list.
```

### f2 stand.md, Craft (P13)

OLD:
```
hand it on as a suspected flaky test; whether it is flaky is decided on the red-analysis page.
```
NEW:
```
hand it on as a suspected flaky test.
```

### g1 requirements.md, The register of requirements (P14, F6 (a))

OLD:
```
(the damage classes are defined on `check-selection`; no answer is a question, never a guess)
```
NEW:
```
(who loses what, in words, for example data, money or access; no answer is a question, never a guess)
```

Unchanged, answered: exploration (P7) and stand's question sentence (P12) stay as written under F1 (a); deep-look's two manual-pass pointers stay under F2 (a); bug's three red-analysis pointers stay (F5); test-code's "whether it is flaky is decided on the red-analysis page" and "the stand page keeps its own rule" stay (`tests` loads both); stand's example "one `check_group`, the order of its check list as written" stays true under f1.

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

### p3-3 part3, the note under the C3-2 table

OLD:
```
where manual-pass and deep-look point to it for narrowing a failure down: W-509PKP.
```
NEW:
```
where manual-pass and deep-look point to it for narrowing a failure down: W-509PKP; `questions-to-person` in `product` and in A26's `explore` row, where exploration and stand send a question through it, and `manual-pass` in `reds` and in that row, where deep-look points to its rule on what a person must perceive: L-412PKP (forge/specs/20261211-pointer-sets-spec.md).
```

### p6-1 part6, A26 C3-2 craft sets (F1 (a), F2 (a))

OLD:
```
red-analysis (W-509PKP); `tests` + deep-look (F111 (a)); `product` unchanged (stand, exploration; never deep-look).
```
NEW:
```
red-analysis (W-509PKP), questions-to-person, manual-pass (L-412PKP); `tests` + deep-look (F111 (a)); `product` = stand, exploration, questions-to-person (L-412PKP); never deep-look.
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

### p6-3 part6, A26 STAGE 5 (P11, K4)

OLD:
```
read factory/craft/test-case.md before your first case row (its self-check A32 L23; named, not loaded)
```
NEW:
```
the `test-case` page is in the `reds` set (W-506PKP; its self-check A32 L23)
```

### p8-1 part8, A28 `craft_ref` (F5 (a))

OLD:
```
new column `craft_ref` (`product`, `tests`: `bug`; W1 reads it as it reads `craft`)
```
NEW:
```
new column `craft_ref` (`product`: `bug`, `red-analysis`; `tests`: `bug`; W1 reads it as it reads `craft`; `red-analysis` at `product` prints `red-analysis page: factory/craft/red-analysis.md -- read it before you cut a breach down for a bug draft`, since the bug page points to it: L-412PKP)
```

### p8-2 part8, A29 stand rule (F3 (a))

OLD:
```
C2-4 `stand.md` rule (`amend:A29`), including: checks that share a mutable resource (an account, a data set, a results folder) without proven isolation get one `check_group`, run in the order of its check list (frame 2a), judged by the G3.C critic;
```
NEW:
```
C2-4 `stand.md` rule (`amend:A29`), including: checks of one `check_group` run in the order of its check list (frame 2a);
```

### p8-3 part8, A29 check-selection line (F3 (a))

OLD:
```
C2-3 `check-selection.md` one line pointing the stage-3 performer and its critic to that rule (`amend:A29`, AR-10)
```
NEW:
```
C2-3 `check-selection.md` the grouping rule: checks that share a mutable resource (an account, a data set, a results folder) without proven isolation share one `check_group`, judged by the G3.C critic (`amend:A29`, AR-10; the `plan` set holds no `stand` page: L-412PKP)
```

## D. Pointer map after the change (recommended options)

Every remaining page pointer, by the sets holding its page: automate -> none; bug -> red-analysis x3: `reds` loaded, `tests` loaded, `product` named (p8-1); check-selection -> test-design x3, levels: `plan` loads both; deep-look -> manual-pass x2: `tests` loaded, `reds` (p3-2), `explore` (p6-1); deep-look -> red-analysis x2, test-design x3: `tests`, `reds`, `explore` load them; exploration -> questions-to-person: `tests`, `reds` loaded, `product` (p3-1), `explore` (p6-1); levels -> automate: `plan`; manual-pass -> red-analysis x2: `tests`, `reds`, `explore`; questions-to-person -> none; red-analysis -> none; regression -> automate: `plan`; requirements -> test-design: `sources`, `plan`; stand -> questions-to-person: `product` (p3-1), `tests`, `reds`; test-code -> red-analysis, stand: `tests`. The one exception is exploration's disclaimer (S5).

## E. Acceptance keys (witness, N3)

`must_contain`: lowercase substring of the lowercased file. `must_not_contain`: exact case-sensitive substring absent. `absent_re_each_touched_page`: Python regexes, no match in each of the seven N1 pages (run on the base first: a hit already on the base is reported to the Lead, not fixed here). `unchanged`: `git diff --stat` shows no line. `global_counts`: lines matching, case-insensitive (`grep -ciE`), per file of factory/craft/*.md; `others` = every other file there. Keys marked F2 (a), F3 (a), F5 (a), F6 (a) hold only under that ruling.

```json
{
 "absent_re_each_touched_page": ["\\b(W|L|D|FR|FO|FH|AR)-[0-9]+", "forge/", "[^\\x00-\\x7f]", "\\r"],
 "factory/craft/automate.md": {
  "must_contain": ["a case that becomes automatable after a person's answer climbs the ladder again.\n"],
  "must_not_contain": ["levels page"]
 },
 "factory/craft/check-selection.md": {
  "must_contain": [
   "a then on what a person must read and act on is walked by hand, where it is judged as a person perceives it.",
   "without proven isolation share one `check_group`; the plan's critic judges it."
  ],
  "must_not_contain": ["manual-pass page", "stand page"]
 },
 "factory/craft/deep-look.md": {
  "must_contain": [
   "an earlier version, its docs, a standard), quoted.",
   "as the manual-pass outcome says.",
   "by the manual-pass rule on what a person must perceive."
  ],
  "must_not_contain": ["requirements page"]
 },
 "factory/craft/questions-to-person.md": {
  "must_contain": ["when the requirements and the other named sources are silent on an expected value"],
  "must_not_contain": ["requirements page"]
 },
 "factory/craft/red-analysis.md": {
  "must_contain": [
   "a defect older than this story is still a bug.\n",
   "- before drafting, search for a duplicate. a story draft",
   "take the case form from the earlier stage's road. a supplied case"
  ],
  "must_not_contain": ["bug page", "`test-case` page"]
 },
 "factory/craft/stand.md": {
  "must_contain": [
   "- checks of one `check_group` run in the order of its check list.\n",
   "hand it on as a suspected flaky test. the rerun after",
   "ask the person through the `questions-to-person` page"
  ],
  "must_not_contain": ["red-analysis page", "The plan's critic judges this", "without proven isolation"]
 },
 "factory/craft/requirements.md": {
  "must_contain": ["(who loses what, in words, for example data, money or access; no answer is a question, never a guess)"],
  "must_not_contain": ["defined on `check-selection`"]
 },
 "factory/craft/manual-pass.md": {"unchanged": true},
 "factory/craft/exploration.md": {"unchanged": true},
 "factory/craft/bug.md": {"unchanged": true},
 "factory/data/craft-pages.yaml": {"unchanged": true},
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "must_contain": [
   "| stand, exploration, questions-to-person |",
   "| red-analysis, bug, test-design, test-case, questions-to-person, stand, manual-pass |",
   "where deep-look points to its rule on what a person must perceive: l-412pkp"
  ],
  "must_not_contain": ["| stand, exploration |", "questions-to-person, stand | G5.1"]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part6.md": {
  "must_contain": [
   "red-analysis (w-509pkp), questions-to-person, manual-pass (l-412pkp);",
   "`product` = stand, exploration, questions-to-person (l-412pkp); never deep-look.",
   "stage 2 (`product`; pages stand, exploration, questions-to-person).",
   "the `test-case` page is in the `reds` set (w-506pkp; its self-check a32 l23)"
  ],
  "must_not_contain": [
   "`product` unchanged (stand, exploration; never deep-look)",
   "named, not loaded); a supplied case"
  ]
 },
 "forge/specs/20261126-forge2-light-factory-spec-part8.md": {
  "must_contain": [
   "`craft_ref` (`product`: `bug`, `red-analysis`; `tests`: `bug`;",
   "including: checks of one `check_group` run in the order of its check list (frame 2a);",
   "`check-selection.md` the grouping rule: checks that share a mutable resource"
  ],
  "must_not_contain": [
   "(`product`, `tests`: `bug`; W1",
   "one line pointing the stage-3 performer and its critic to that rule"
  ]
 },
 "global_counts": {
  "levels page": {"levels.md": 1, "check-selection.md": 1, "others": 0},
  "manual-pass (page|outcome|rule)": {"deep-look.md": 2, "others": 0},
  "requirements page": {"others": 0},
  "bug page": {"others": 0},
  "test-case.? page": {"others": 0},
  "stand page": {"test-code.md": 1, "others": 0},
  "red-analysis.? page": {"bug.md": 3, "deep-look.md": 2, "manual-pass.md": 2, "test-code.md": 1, "others": 0},
  "questions-to-person.? page": {"exploration.md": 1, "stand.md": 1, "others": 0},
  "on .check-selection.": {"others": 0},
  "without proven isolation": {"check-selection.md": 1, "others": 0},
  "check_group": {"check-selection.md": 1, "stand.md": 2, "others": 0}
 }
}
```

Key notes: `\n` in a `must_contain` entry is a newline (the sentence ends its line). Under F2 (b): deep-look `manual-pass (page|outcome|rule)` 1, c1's text in must_contain; under F2 (c): 0, c1 and c3 texts; the part3 `reds` and part6 `manual-pass` keys drop. Under F3 (b)/(c): b2, f1, p8-2, p8-3 drop with their keys, `without proven isolation` stays 1 in check-selection and 1 in stand. Under F5 (b)/(c): p8-1's keys drop. Under F6 (b): g1's keys drop and `on .check-selection.` is requirements 1.

## Readers (no list attached by the Lead; designer's Grep, each answered)

- the seven pages -> factory/data/craft-pages.yaml: ids, files, titles, `statements`, `critic_criteria` unchanged; every row's `"stages": []` is empty (Grep `"stages": \[` 15 hits, `"stages": \[[^\]]` 0). Unchanged.
- the seven pages -> their How checked ("Not generated yet" on every page): A21's `pages_check.py --write-how-checked` (factory/tools absent: Glob `factory/tools/**` none; positive control Glob `factory/craft/*.md` 15) regenerates questions-to-person's and manual-pass's How checked with the rows due at the new stages when built: changes in its card, never by hand.
- the pages -> forge/BOOT.md ("manual-pass evidence", a code example): unchanged.
- the pages -> forge/archive, forge/specs reviews and drafts: history, never edited. Unchanged.
- part3, part6, part8 -> forge/refs.json 2, forge/worklist-rows.yaml 1 (Grep `spec-part(3|6|8)\b` outside records and archive: 3 hits in 2 files): names only, unchanged. C3-2's builders (`stages.yaml`, `rows.py` W1, `context.py`; factory/data holds only craft-pages.yaml and secret-patterns.yaml, Glob): change in their card by the rows (p3-1, p3-2, p6-1, p8-1); W1 finds each new id's page present (questions-to-person.md, manual-pass.md, red-analysis.md exist).
- part10 A31 (Delivers "questions-to-person to sources, plan, tests and reds"; K5 "the plan, tests and reds contexts each hold questions-to-person.md whole"): true after this spec (those sets still hold it); the L-412PKP widening is stated in C3-2's note and A26 (p3-3, p6-1). Unchanged.
- part6 A26 K6 ("the `product` context holds neither" deep-look nor the reds line): unchanged and true.
- part8 A28 K9 (W1 over `craft_ref`): a second id at `product` is checked the same way. Unchanged text.
- part8 A29 K13 (a G3.C finding on two groups sharing one account): reads the plan critic's judgment, now told on check-selection (p8-3). Unchanged.
- Blind spots (critic readers line): Grep `(?i)questions-to-person|red-analysis|deep-look|check-selection|levels page|manual-pass|requirements page|bug page|stand page|test-case` over the repo less forge/specs, forge/archive, logs, owner-words, worklist: 38 hits in 15 files -- factory/RULES.md 1, craft automate 1, bug 3, check-selection 3, deep-look 5, exploration 2, levels 1, manual-pass 2, questions-to-person 1, red-analysis 3, requirements 1, stand 2, test-code 1, factory/data/craft-pages.yaml 11, forge/BOOT.md 1. Answers: pages per section D; RULES.md (the page named as a home of question rules) unchanged; craft-pages.yaml and BOOT.md above. Transitive readers: a page added to a set brings its own pointers -- questions-to-person after d1 has none, manual-pass points only to red-analysis (held by `reds` and `explore`), red-analysis named at `product` points to bug (named there): all resolve. Built path or name: none built (no file renamed). Pinned value: the `product` and `explore` page lists -- Grep `stand, exploration|pages stand|exploration, deep-look, test-design` outside archive: part3 1, part6 2 (all edited here), the rest records (bug-investigation and test-design specs, the sweep, a recon, a review): history. Short stem: `stand` is a common word; searched as `stand page` and `stand.md` (0 hits outside craft-pages.yaml for `stand.md`). Prose out of scope: forge/specs drafts and reviews, history. Stale base: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (questions; the draft follows each recommendation)

- F0 the table's recommendation column (P1, P2, P5, P8-P11, P13): accept each, or name another option per row.
- F1 questions-to-person in `product` and `explore` (P7, P12). (a) add to both sets (p3-1, p6-1, p6-2) [recommended: both stages ask, every question needs the page's form and prices; the brief's hint]; cost about +15.4 KB per `product` launch (about +140%) and per explore launch, `estimate`; no removal (K5). (b) a named path in both rows' `craft_ref` (about 120 B), read when the first question is written; risk: a question written without it reaches her in factory words with no prices. (c) no set change: exploration and stand say "ask the person" with no page (the how-to-ask rules unread).
- F2 manual-pass in `reds` and `explore` (P4, P6). (a) add to both (p3-2, p6-1), deep-look unchanged [recommended: keeps one home of the perception rule and its method; follows W-509PKP and W-510PKP, every set holding a pointing page]; cost about +8.7 KB per `reds` launch and per explore launch, `estimate`. (b) a named path in both rows' `craft_ref`, plus c1. (c) no set change: c1 and c3 (c3 restates the core of the perception rule: a second home).
- F3 the `check_group` rule's home (P3, K3). (a) check-selection holds the grouping (where groups are made and the plan critic judges them), stand keeps the run order (b2, f1, p8-2, p8-3) [recommended]; (b) add stand to `plan` (about +6.6 KB per `plan` launch) and keep A29 as written; (c) a named path to stand.md in `plan`'s `craft_ref`.
- F5 bug's three pointers to red-analysis read at `product` (P15, K2). (a) red-analysis named in `product`'s `craft_ref` (p8-1; about 130 B per launch) [recommended: needed only when `product` drafts a bug, A28's own road]; (b) add red-analysis to `product` (about +20.4 KB per launch); (c) nothing (Contracts stays broken at `product` once A28 (d) lands).
- F6 the found pointer in requirements (P14, K2; widens N1's owns by requirements.md). (a) g1 [recommended: what `sources` writes, in words, with examples as a start]; (b) add check-selection to `sources` (about +16.8 KB per launch).
- F7 questions-to-person at `report` and `onboard` (K6; no page points there). (a) add it to both rows now (about +15.4 KB each); (b) a node of its own, recorded by the Lead with an executor and a witness, after reading what each performer asks (report: the approve stop; onboard: up to 10 questions) [recommended: not a pointer, and each is a cost the owner may weigh]; (c) nothing.

## Small choices closed

- S1 OLD form: inside one line, each unique in its file (trail); fences instead of inline code, since several OLDs hold backticks.
- S2 the set additions cite L-412PKP until the owner's word gives an id; the Lead replaces it then.
- S3 new ids go at the end of each set list (no order meaning).
- S4 b1 says "walked by hand", covering automate's "walked by the agent" and "handed to a person".
- S5 exploration's disclaimer ("they belong to the `test-design` and `deep-look` pages") kept, the Lead's reading.
- S6 test-code's twin flaky pointer kept (`tests` loads red-analysis).
- S7 p6-3 keeps the A32 L23 citation, drops "named, not loaded".

## F. Sizes (`estimate` unless marked; the builder reports `wc -c` before and after)

Page bytes: red-analysis 20411, deep-look 7789, manual-pass 8740, bug 10434 (critic t-10128PKP, `wc -c` on copies with the bug-investigation spec applied); exploration 4218, check-selection 16791, requirements 21003, test-design 12686 (review 20261211-test-design-pages-review, `wc -c` at d862548); questions-to-person ~15.4 KB, stand ~6.6 KB, levels ~4.1 KB, automate ~9.4 KB (designer's line-by-line count of the Read output; `estimate, not verified`); test-case 0 (absent). Practice batches of 11.12 may have moved any of these. Command: `wc -c factory/craft/*.md`.

Page deltas (designer's count of OLD/NEW): automate -47, check-selection +4, deep-look -42 (F2 (a)), questions-to-person -39, red-analysis -120, stand -192, requirements +10.

Per set, loaded pages, before -> after (recommended options):
- sources: ~49.1 KB -> -29 B.
- product: ~10.8 KB -> ~26.0 KB (+15.4 KB questions-to-person, -192 stand; +130 B `craft_ref` line).
- plan: ~79.4 KB + regression -> -72 B.
- tests: 100208 (critic t-10128PKP, measured on copies) -> about 99770 (-440 B).
- reds: ~77.5 KB -> ~85.8 KB (+8.7 KB manual-pass, -393 B).
- explore: 45234 (critic t-10128PKP) -> ~69.2 KB (+53%: questions-to-person, manual-pass, -201 B).
- report: unchanged.

## Reading trail

Read whole: the sweep; the form spec; factory/craft automate, check-selection, deep-look, exploration, questions-to-person, red-analysis, stand, manual-pass, levels, bug; factory/RULES.md Contracts to Changing the factory. Read in part: part6 A26 (whole card); part8 A28 (a)-(d); part3 C3-2 rows and note; requirements.md sources and register; craft-pages.yaml head; critic.md readers lines. Grep: C3-2 rows (`sources` to `report`); A26 craft sets; `craft_ref` over forge (A28 line, part3 "plan did not run" line, part2b); `named, not loaded` (part3, part6, part8); `check_group` in specs (part3, part3b, part8 A29); part10 questions-to-person lines; F140 in part8; page-name pointers over factory/craft (23 hits for the target-page shapes; 13 for the other page names; positive control: the sweep's known lines hit); `"stages": \[` in craft-pages.yaml (15; non-empty 0); READER_ROOTS and RECORDS in forge/tools/dispatch.py; the blind-spot Greps above. Every OLD: Grep regex with escapes, one hit each in its file (automate 1, check-selection 2, deep-look 3, questions-to-person 1, red-analysis 3, stand 2, requirements 1, part3 3, part6 3, part8 3); the stand flaky OLD also hits test-code.md once (another file; S6). Glob: factory/craft (15 pages, no test-case.md), factory/data (2 files), factory/tools (none). Not run: `wc -c`, git, the witness (no shell).

## Rulings left to the Lead

F0-F7. With every recommendation taken: N1 a1, b1, b2, c2, d1, e1-e3, f1, f2, g1; N2 p3-1 to p3-3, p6-1 to p6-3, p8-1 to p8-3; c1 and c3 not applied.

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
