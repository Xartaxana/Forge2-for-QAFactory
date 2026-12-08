# Critic re-review 4: HP-1 unknown-harness profile, the Lead's fix r4 (t-9817JGZ, plan gate, tier check)

Reviewed: `git diff eb7e178bbf17 6b4566fad350 -- forge/specs/20261208-unknown-harness-profile-draft.md`. It is byte-equal to the given `hp1-r4.diff` (`cmp` -> `same`). The question: does r4 close N1-N7 of review t-9811JGZ without new defects. base eb7e178bbf17 is origin/main: no (head is 243 commits ahead, base not an ancestor of origin/main).

## Verdict lines per finding

- N1 (her yes not bound to its place or option): fixed in the text. HP-P21 adds the clause: the question's `about` must be `knowledge:hook_registration.<place>`, and the value is the chosen option (`write|leave`). Step 4 asks `--about knowledge:hook_registration.<place>` and names the setter. K9 gains the row "another place, or the option not chosen -> refused". The error direction now cites HP-P21. Residual: T1 (blocking). The clause has no builder, because knowledge.py is in no owns line.
- N2 (agent-led entries without a stage list): fixed. HP-P9's switch passes `--follows <the route the start named>`, and the door reads `start --story <new id> --route none --follows <the story's route>`. PN2q has `record.py init` write `follows` to the header, and the switch runs before `init`, so the seam closes. K3 asserts `follows: story` with stages, and K5 asserts the brief lists the stages. Residual: T3, not blocking.
- N3 (no comparison|night branch): fixed. In comparison|night, HP-P9 says no `--stale` write and no switch. A launch error, or `launch` not PROVED at `start`, `next` or `resume`, gives `no_move` with `cause: host_launch`, and the run is unscored and named. K5 matches.
- N4 (marks with no field and no trigger): fixed. `mark` (`after_register` | `stale`, else absent) is in the field list, "each run writes" replaces `--read`, and the trigger is stated ("re-run because the registration binding moved (by `register --write` or by hand)"). `probe_state` reads both marks.
- N5 (never-firing row): fixed. The marker row adds "next step still no receipt -> UNPROVEN, no mark, `current`".
- N6 (HP-P22 read a text): fixed. HP-P22 reads `cause: host_launch`. Residual: T2, not blocking.
- N7 (two launch-env doors): fixed. There is one text in `register`'s refusals, "(here and for `profile set` and `probe`)". K6 points to it, and Checks added agrees.
- Olds once in target: fit. HP-P9: part 3b 1. HP-P22: part 2 1. HP-P21: part 4-2 0, OB-1 1 (applied after OB-P9b, as written). Olds were not edited by r4.
- size: fit. 39,985 bytes. Headroom is 15 bytes, which bears on T1's fix.
- one road: fit_with_fixes. One answer-row writer and one reader per carrier, as written. T1 is the risk that a builder without knowledge.py re-checks the binding in `host_adapter`, which would make a second reader of `project-answers/`.
- factory node (project differs, free agent): fit. Unchanged by r4. The group line is still written.
- VARIETY: fit. comparison|night now has its own branch. On an unknown value there is no block and no silent default. T3 is an edge of the switch, not a stage stop.
- DUPLICATION AND CONSISTENCY: fit_with_fixes. T2 (a field neither field list names), T3 (K5's door shorter than HP-P9's), T4 (F-HP4's stale `about`).
- CODE QUALITY: none found. Plan gate, no code.
- tests (Q5): fit_with_fixes. The N5 row is written. The K9 A10 row has no test file (T1).
- readers (plan gate): blocker. The line `knowledge.py -- unchanged, two rows more` was rewritten in r4 and is false, because HP-P21 changes `knowledge.py set` (T1).
- class completeness: I walked the following. The answer chain end to end (C4-3 ask and answer -> `project-answers/` -> A10 (3) after OB-P9b -> knowledge row -> `register --write`) against the owns, the readers and the test bullet. Every amended card against an owns clause (C4-5, C4-1, C4-9, A19, A11, C4-3, C3-6, A10, C0-4). The `no_move` producer and readers (field lists in C4-1 Delivers and `journal.py` Delivers, the dedupe, the `factory_problems` view, C0-4). The agent-led entries (switch, door, a start already on `none`, K3, K5). Every restatement of the registration `about` (step 4, HP-P21, F-HP4). The launch-env doors.
- probe: none -- plan gate, no new behaviour in a tree.

Overall: blocker, 1 blocking finding (T1); T2-T5 not blocking. failure_class: capability. Per the edges, a further blocker goes to the Architect, so this verdict proposes, and the routing decision is the tier above's.

## New findings

**T1 (blocking) -- the amended C4-3 and A10 behaviour has no builder and no test file. The readers line calls knowledge.py unchanged.** HP-P19 and HP-P23 make `ask.py answer` write `<work_root>/project-answers/<qid>.json`. HP-P21 makes `knowledge.py set` read that file and, since r4, check the place and the option. Owns names one clause each in `host_adapter.py`, `run_stage.py`, `outward_write.py`, `secrets.py` and `START.md`, and test rows only in `test_hooks.py` and `test_run_stage.py`. `ask.py`, `knowledge.py`, `test_ask.py` and `test_knowledge.py` are absent from owns (grep `test_ask` 0 and `test_knowledge` 0 in the draft; control `test_hooks` 5). In owns at c6fa08f, ec2a9b7 and eb7e178, `knowledge.py` counts 0 each. The precedent, OB-1, amends the same A10 (3) by OB-P9b and owns "one clause each: ... `ask.py`, `knowledge.py`" with rows in `test_ask.py` and `test_knowledge.py`.

Failure scenario: the C4-13 builder takes the manifest from owns. K9's "an answer to the question about another place -> refused (A10)" cannot go green without writing knowledge.py, which is foreign to that manifest. Either the build stalls, or the builder re-checks the binding inside `host_adapter register --write`. The second way makes a second reader of `project-answers/` and leaves `knowledge.py set hook_registration.B --source answer:Q1` accepted, which is the dispatch's trace 1. N1 is then closed in prose only.

Sibling: HP-P16 and HP-P22 amend C0-4, a forge tool (`measure/tools/arm.py`, a row of `forge/tests/test_score.py`). No executor is named for them: there is no owns line and no DN line. Their files are in this repo, outside the factory owns, so they need a forge node or a DN line with an executor.

This existed since r3 (when HP-P19..P23 were added), and my own review t-9811JGZ missed it. r4 rewrote the readers line and kept the false "unchanged".

Fix:
- owns gains "`factory/tools/ask.py` (project-scope `critical` answer file), `factory/tools/knowledge.py` (A10: answer file outside a launch, place and option binding); rows in `test_ask.py`, `test_knowledge.py`".
- The test bullet gains a C4-3/A10 row set: {project `critical` -> file; `answer:<qid>` outside a launch; another place; option against words}.
- The readers line becomes "`knowledge.py` -- changes here (HP-P21)".
- A DN line names C0-4's executor.

With 15 bytes of headroom, the Lead trims elsewhere or returns `decomposable`.

**T2 (not blocking) -- `cause` is a field no field list names.** HP-P9 writes `cause: host_launch` and HP-P22 reads it. The `no_move` journal line's fields are listed twice in part 3b: C4-1 Delivers ("fields `stage`, `group`, `error` text") and `journal.py` Delivers ("`no_move` (fields `stage`, `group`, `error`; writer `run_stage.py`)"). No HP passage amends either list. Two other 20261208 drafts restate those lists verbatim (`spec-walk-p2a1` and `spec-walk-p2c`), so a later walk can drop the field silently. A `no_move` at `start` (comparison|night, before `record.py init`) also has no defined `stage`.

Fix: one passage on `journal.py` Delivers: "`cause` (`host_launch`, C4-13; else absent)", and `stage` at `start` named, plus a DN line for the two walk drafts.

**T3 (not blocking) -- the switch on a start already on route `none`.** HP-P9: at `start` with launch not PROVED, "route `none`, `--follows <the route the start named>`, reason `launch not proven`". For `start --route none --follows story`, the route the start named is `none`. Read literally, the switch writes `follows: none`, which is not a `routes.yaml` row (PN2q: unknown -> refused, or no stage list). It also replaces the session's own reason. Fix: "a start already on route `none` keeps its own `--follows` and reason". In the same family, K5 restates the door as `start --story <new id> --route none`, without the `--follows` that HP-P9's door carries.

**T4 (not blocking) -- F-HP4 restates the old `about`.** Section 6 still reads `--about knowledge:hook_registration`, while step 4, which cites F-HP4, and HP-P21 read `knowledge:hook_registration.<place>`. A restatement contradicts another section. Fix: append `.<place>`.

**T5 (not blocking) -- the clause's seat, and K9's "option not chosen".** HP-P21's clause sits inside the "which record" parenthetical of A10 (3), not beside the `stops_waived` clause. The sentence still reads, and the override of "words copied verbatim" has the same shape as the precedent. K9's "the option not chosen -> refused" presumes a `--value`, but step 4's `knowledge.py set ... --source answer:<qid>` passes none, because the value is copied from the option. Fix: K9 names "a `--value` other than the chosen option -> refused", or the row is dropped.

## Seam and class notes

- T1 extends to OB-1's owns only by precedent. No OB-1 edit is needed. The C0-4 sibling is a forge-side executor, named by the Lead.
- T2 seams with the spec-walk drafts p2a1 and p2c (field-list restatements). That is a DN line, not an edit of theirs.
- PN-2 (accepted): DN5's claim "no Old spans HP-P4, P5 or P15" holds. In my run, none of 25 PN-2 Olds located in part 3b overlaps the three HP spans.

## Spot-checks (dispatch traces)

1. Q1 `write` for place A, then `registration_place` repointed to B, then `knowledge.py set hook_registration.B --source answer:Q1`. The text refuses it (about `...A` is not `...B`, HP-P21). In code, the refusal is unbuilt as owned (T1).
2. She picks `write` and says "yes go ahead". The value is the option `write` (HP-P21), so `register --write` finds a person-sourced `write`. This matches C4-3 K18's "free words 'yes, go' -> no row" rule for unprompted words.
3. MyPHLY `start --route story`, launch UNPROVEN. The switch runs before `init` with `--follows story`. `record.py init` writes `follows: story` (PN2q), and the brief lists the stages (K3).
4. A night run with a harness update. `probe_state` sees the version move, so `launch` is not PROVED. In night: no `--stale`, no switch, `no_move` `cause: host_launch`, unscored, named (HP-P9, HP-P22). The field shape is open (T2).
5. Stale-loop guard: after `register --write`, the stored sha differs from now, so the run marks `after_register`. The next step's sha is equal, so there is no mark and the result is `current` (N5 row).
6. A10 (3) after OB-P9b and HP-P21, part 4-2, read in place: "checks in that story's record (... ; for `hook_registration.<place>` also ...) that the answer row is tool-written by `ask.py` ... ; the answer's words are copied verbatim into the knowledge row" (T5).
7. CRLF 0. Cyrillic: only `К`, 3 times (a ruling id). Control: the same regex finds 1 in `abc К`.

## Trail

- Read: review t-9811JGZ; the r4 diff; the draft at 6b4566f (whole); OB-1's OB-P9b and owns; A10 (3) (part 4-2, Grep window); PN-2 PN2q; part 3b C4-1 Delivers and edges, `journal.py` Delivers, C4-3 launch-env lines; part 3 `knowledge.py set` keys.
- `git diff eb7e178bbf17 6b4566fad350 -- <draft> > scratchpad/t9817-own.diff; cmp ... hp1-r4.diff` -> `same`.
- Python: Olds HP-P9 3b 1, HP-P22 2 1, HP-P21 4-2 0 / onboarding 1; bytes 39985; crlf 0.
- `git show <rev>:<draft> | grep '^- owns:' | grep -c knowledge.py` at c6fa08f, ec2a9b7f774c, eb7e178bbf17 -> 0, 0, 0.
- `grep -o -i` counts at head: test_ask 0, test_knowledge 0, ask.py 8, knowledge.py 5, arm.py 4, test_score 1, test_hooks 5.
- `grep -l -E 'hook_registration|host_launch' forge/specs/*.md` -> this draft only. The no_move field-list restatements are in spec-walk-p2a1 and spec-walk-p2c.
- PN-2 Olds against the HP-P4/P5/P15 spans in part 3b: 25 located, 0 overlaps.
- `git rev-list --count origin/main..6b4566fad350` -> 243.
- DoD `python -B forge/tools/refs.py check`: in the hand-back.
