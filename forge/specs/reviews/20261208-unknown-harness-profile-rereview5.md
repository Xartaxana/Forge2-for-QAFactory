# Critic re-review 5: HP-1a, the Lead's cut by D-50HOU (t-9818JGZ, plan gate, tier check)

Reviewed: `git diff 6b4566fad350 28bc4a4c9eed -- forge/specs/20261208-unknown-harness-profile-draft.md`. It is byte-equal to the given `hp1a-r5.diff` (`cmp` -> `same`). The new file forge/specs/20261208-hp1b-answer-chain-draft.md was read too. Bounds, set by the dispatch: the cut only (nothing of C4-13 lost except what moved to HP-1b or HP-1c, and no dangling reference), T2 and T3.

## Verdict lines

- cut, nothing lost: fit. HP-P19, P20, P21 and P23 sit byte-equal in the HP-1b draft (a Python comparison of each passage line against 6b4566f: True x4). K9's A10 clauses ("another place", "option not chosen") are now HP-1b K3, T5's form included. F-HP4 is HP-1b section 5, T4 fixed there (`.<place>`). DN7's "OB-2's redaction" is in HP-1b's readers. HP-P16, HP-P22 and K10's dropped clause ("nothing copied -> `prepare` refuses, never an arm on the agent-led path") are carried by L-178JGZ (state open, for lead), whose text names both passages and points to commit 6b4566fad350. HP-1a keeps HP-P1..P15, P17 and P18, which matches D-50HOU's list. owns, test, edges and project differs are byte-equal to base, apart from the residual in F4.
- cut, no dangling reference: fit_with_fixes. F1 is the interim route of the question. F4 covers the stated behaviour of HP-1c and the stale names. F5 is the deps order.
- T2 (`cause` in the field lists): fit_with_fixes. HP-P24's two Olds each occur once in part3b, and HP-P9's Old occurs once. `stage` absent before `record.py init` is named. F3: the readers of the new line shape are not walked, and DN8 omits p2c.
- T3 (a start already on route `none`): fit_with_fixes. HP-P9, the `run_stage` clause, K3 and K5's door agree. F2: the new branch has no test row.
- one road: fit. `register --write` still reads one knowledge row. The cut adds no second reader or writer.
- factory node (project differs, free agent): fit. Both answers are present in HP-1a and in HP-1b. The stale `project-answers/` item is F4.
- VARIETY: fit_with_fixes. In the interim, with no answer chain, the factory writes nothing and stops no stage. But the session is sent to a form that the package refuses (F1).
- DUPLICATION AND CONSISTENCY: fit_with_fixes (F3, F4, F5). none found of a second implementation: I grepped `hook_registration|host_launch` over forge/specs/*.md, and the hits are only these two drafts.
- CODE QUALITY: none found. This is a plan gate with no code.
- tests (Q5): fit_with_fixes (F2).
- size: fit. 37,700 bytes (Python `len(encode())`). CRLF 0. Cyrillic: only `К` x3, a ruling id. The control `abc К` -> 1. HP-1b: 7,414 bytes, Cyrillic 0.
- class completeness: I walked the following. Every moved passage, key clause and readers line against HP-1b, L-178JGZ and the commit. Every remaining mention in HP-1a of the moved items (grep `HP-P1[69]|HP-P2[0-3]|project-answers|ask.py|knowledge.py|unscored|C0-4`: 26 hits read). The interim of each node order (HP-1a before HP-1b; HP-1a before HP-1c). The `no_move` producer and its readers (C4-1 Delivers trigger and dedupe, the `journal.py` list, the `factory_problems` view, C0-4). The restatements of the field lists in the walk drafts (p2a1, p2c).
- probe: none -- plan gate, no new behaviour in a tree.

Overall: fit_with_fixes, 0 blocking findings. F1-F5 are fixes of this round, for the Lead to apply before the HP-1a apply. Whether to apply first is the Lead's decision.

## Findings

**F1 (not blocking; fix before apply) -- in the interim, the question is sent to a form that C4-3 refuses, and the "no person `write`" door cannot be used.**
- Where: step 4 (draft:66) and HP-P11's START.md sentence (draft:111) send the session to `ask.py ask --scope project --form critical`. The interim note at the end of step 4 covers `register --write` only. HP-P11, which the HP-1a builder writes into START.md, has no interim clause.
- Why it fails: part3b C4-3 today reads "`--scope project`: form `collect` only, no record row". The project-scope `critical` form is HP-P19, and that passage is now HP-1b's.
- `register`'s refusal "no person-sourced `write` -> door 'the profile step's question'" (draft:67) leads nowhere until HP-1b lands. The draft names this failure itself: AR-9 "a doorless refusal", and K6 "each door's command then succeeds" (draft:77).
- Input -> output: HP-1a applied, HP-1b not, Codex. The probe leaves hook points UNPROVEN. START.md says "the one registration question", so the session runs that `ask.py` call and is refused. `hook_registration.<place>` stays absent, so step 4 comes back at every START.md read. Nothing tells her that `register --print` and placing the lines by hand would serve, which is what D-50HOU means by "register --print serves". No harness file is written, so the safe side holds.
- Surface: a forward reference from one node into a later one. Neighbours walked: HP-1c's interim (F4) and the deps order (F5).
- Fix:
  - Step 4 and HP-P11: "until HP-1b is applied the question is not asked: the session shows `register --print`'s lines and place once (OB-1's message or the report), floors stand".
  - The door at draft:67: "the profile step's question (before HP-1b: `register --print`, place by hand)".

**F2 (not blocking) -- T3's branch has no test row.**
- K3 gains "`start --route none --follows story` -> `follows: story` and its own reason kept" (draft:77).
- The test bullet still lists `test_run_stage.py` start {PROVED, UNPROVEN, absent, stale} (draft:78).
- Input -> output: a build that overwrites `--follows` with the started route `none` passes all four rows. Its output is `follows: none`, which is not a `routes.yaml` row (PN2q).
- Fix: start {..., `route none` kept}.
- Also at draft:107: the new clause now sits before ", the brief's door ...". As written, the door seems to attach to a start that was already on `none` and keeps its own reason, which PN-2's brief for that reason (DN4) does not carry. Fix: move the clause after the door.

**F3 (not blocking) -- T2 named the field, but did not walk its readers.**
- Section 8 (draft:157-170) has no line for the `no_move` journal line, which now gains `cause` and an absent `stage`. Its readers in part3b are:
  - C4-1's dedupe: "the story's last journal line for this stage and group".
  - The C4-6 `factory_problems` view: "journal `no_move` per stage with its error text".
  - HP-1c's `arm.py` (`cause`).
- How an absent `stage` reads in the per-stage view is unsaid.
- C4-1 Delivers still triggers the line "when `next` computes `no_move`", while HP-P9 now writes it at `start` and `resume` too.
- Sibling: DN8 (draft:136) names p2a1 only. p2c restates HP-P24's second Old, the `journal.py` list ("`no_move` (fields `stage`, `group`, `error`; writer `run_stage.py`, C4-1)"). That text is present in part3b, count 1, so it is applied.
- Fix:
  - A readers line covering the three readers, with an absent `stage` read as `start` (named).
  - In HP-P24 or HP-P9: "computes or, in comparison|night, meets at `start`/`resume`".
  - DN8 adds p2c.

**F4 (not blocking) -- HP-1a still states HP-1c's behaviour as its own, and stale names remain.**
- K5 asserts "the run unscored" (draft:77). HP-P9's New writes "(the run unscored, named, C0-4)" (draft:107).
- Part 2 C0-4 has 0 `no_move` today. The control: part3b has 11. Until HP-1c lands, part3b would claim a C0-4 rule that part 2 lacks, and the HP-1a builder cannot test that rule from `test_run_stage.py`.
- project differs (draft:80) still lists `project-answers/` as package-internal, but that file is now HP-1b's.
- The title and header (draft:1, 3) still read "node HP-1" and "draft r4".
- Fix:
  - K5 and HP-P9: "(unscored by C0-4 once HP-1c lands)".
  - Drop `project-answers/` from draft:80.
  - Retitle as HP-1a, r5.

**F5 (not blocking) -- the deps line contradicts the node order.**
- deps (draft:76) lists HP-1b and HP-1c. D-50HOU says HP-1a's apply does not wait for HP-1b. DN7 and L-178JGZ apply HP-1c after HP-1a, because it reads `cause`.
- Read as order, HP-1a <-> HP-1c is a cycle, and HP-1a would wait for HP-1b.
- Fix: "C4-3, A10 (amended later by HP-1b; until then `register --write` refuses); C0-4 (amended by HP-1c, after this)".

## Seam and class notes

- HP-1b has a draft file and D-50HOU's `open` line, but no worklist row. HP-1c is L-178JGZ. HP-1b's critic pass is owed under D-50HOU's `open` line, and the coordinator opens the node. This is no finding against this cut.
- HP-1b's own edges already hold the interim door that F1 needs ("no answer file -> ... door 'ask the registration question'"). F1 is the HP-1a side of the same seam.
- HP-P15 keeps "carried into a clone as bytes by C0-4 `arm.py prepare`". Its Old already names `arm.py` in a clone, so this is not dangling.

## Spot-checks (dispatch traces)

1. `start --route none --follows story`, launch not proven. HP-P9 and the `run_stage` clause say: "a start already on route `none` keeps its own `--follows` and reason". `record.py init` writes `follows: story` (PN2q). K3 asserts it. Result: follows story is kept, but no test row checks it (F2).
2. Comparison, launch error at `next`. HP-P9: no `--stale` and no switch -> `no_move` with `cause: host_launch`. HP-P24 lists `cause` in C4-1 Delivers and in `journal.py` Delivers. At `start` before init, `stage` is absent. Result: the cause is in a listed field. Readers: F3.
3. `register --write`, no HP-1b row. `hook_registration.<place>` is absent -> refused, door "the profile step's question". `--print` prints the fragment and the place. Result: refused, yes. `--print` serves only if someone sends her there, and neither START.md nor this door does (F1).
4. Moved text: the passage lines are byte-equal x4. HP-P24's Olds count 1 and 1 in part3b. HP-P9's Old counts 1.

## Trail

- Read: the r5 diff (word diff), HP-1a at head (whole), HP-1b (whole), review t-9817JGZ, D-50HOU (owner-words.yaml), architect-queue section L-177JGZ, worklist rows L-170JGZ, L-177JGZ and L-178JGZ (state read by JSON), plan.json rows. Also part3b: C4-3 project scope, C4-1 Delivers `no_move`, `journal.py` list and `factory_problems` view. Also part 2 C0-4 (grep), and spec-walk p2a1 and p2c (restatements).
- `git diff 6b4566fad350 28bc4a4c9eed -- <draft> > scratchpad/t9818-own.diff; cmp ... hp1a-r5.diff` -> `same`.
- Python: moved passages equal True x4. Base K10 and K9 read. owns, test, edges and project differs are equal to base.
- Python counts in part3b: "fields `stage`, `group`, `error` text" 1; the `journal.py` Old 1; HP-P9 Old 1. Restatements: p2a1 1, p2c 1.
- `grep -c -i no_move`: part2 0, part3b 11 (the control). `host_launch` in part2: 0.
- Size 37700, CRLF 0, Cyrillic `К` x3 (the control fires).
- DoD `python -B forge/tools/refs.py check` -> `refs: green` (tail: three `not judged: outside the repository` lines in COORDINATOR.md, and "legacy rows not judged against a base").
