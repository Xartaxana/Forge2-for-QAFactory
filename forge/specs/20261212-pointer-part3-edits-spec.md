# Spec: the pointer spec's part3 edits, node N2b (t-10162PKP, split of t-10139PKP r2)

Parent: forge/specs/20261211-stage-task-pointer-spec.md (its r3; goal, invariants, readers, forks and rulings stand there). This file holds that spec's part3 edits p3-1..p3-11 and their E key, moved verbatim (t-10162PKP; the parent keeps a one-line pointer here). English ASCII, LF.

designer: this file (split of the parent r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer split of a spec draft, no card carry).

## Revision r4 (review forge/specs/reviews/20261212-stage-task-pointer-r3-review.md, t-10169PKP)

- 2 -> p3-5 "the agent-led path with `--follows` (C4-1)" -> B; 3 -> gone key "`reds` and in that row" -> E; 5 -> Parent line "its r3" -> head.

## 1. Scope

Node N2b part3 edits (B). owns: forge/specs/20261125-forge2-light-factory-spec-part3.md. Lands right after the parent's N1 and N2, in the same PR (RULES Continuity). Witness: the parent's N3 witness, `python3 -I <witness.py> <root> forge/specs/20261212-pointer-part3-edits-spec.md`. Every rule, invariant, edge, fork and reader of these edits is the parent's; nothing here changes their meaning.

DoD: N2b -- each OLD hits once (`grep -cF`) in part3 before, 0 after; witness PASS on this file's E; the `refs` job command green; no factory/ byte changed; `git diff --stat` shows only part3.

test: (strongest first) td-1/witness.py over this E | expected from: this spec E; `python -B forge/tools/refs.py check` | B13.

## B. Spec edits (N2b)

OLD verbatim inside one line (or the span `from ... through ...` inside one line); NEW replaces it; the rest byte-identical.

p3-1 part3 C3-2 two performers. OLD ``Both get the stage's craft set whole;`` NEW ``Each opens with its own assignment row and, as every context, the due lines and the pointer (POINTER below), never a page whole;``

p3-2 C3-2 context. OLD ```product` no list; its craft pages whole;`` NEW ```product` no list; no craft page whole (POINTER below);``

p3-3 C3-2 plan-did-not-run line. OLD ``; pages factory/craft/requirements.md, check-selection.md, levels.md, test-design.md, automate.md -- read them before your first such row" (paths named, not loaded, as A28's `craft_ref` line)`` NEW ``; before you write such a row, read the craft pages listed for choosing checks, deciding a check's level and deciding what to automate"``

p3-4 C3-2 W1. OLD ``each (kind, stage) row of `launches.yaml` has `tools` (A12);`` NEW ``each (kind, stage) row of `launches.yaml` has `tools` (A12) and an assignment row, its own or its kind's with `stage: null` (POINTER; W-514PKP);``

p3-5 C3-2 start of the prompt. OLD ``For a critic or other scoped launch, use its own assignment.`` NEW ``Next comes the launch's ASSIGNMENT, its one home the `factory/data/assignments.yaml` row of its (kind, stage), else its kind's row with `stage: null`: who the agent is in this launch, what it does, why, what it hands over and to whom (W-514PKP); every kind has one: the performer per stage, `cases`, `critic` per gated stage, `explore`, `delivery`, `fix_round` (after the row of the launch it re-runs) and the agent-led path with `--follows` (C4-1); neither row -> the line `assignment: none for <kind> at <stage>` and the launch goes on (never refused; W1 names it at build).``

p3-6 C3-2 new bullet. OLD ``- Keep sources and other permitted record sections reachable by reference.`` NEW: this bullet, then that line unchanged on the next line: ``- POINTER (W-515PKP option (c), due lines W-519PKP; forge/specs/20261211-stage-task-pointer-spec.md): after the assignment every context prints the DUE LINES of the exit its return is checked at -- the stage row's exit and after_critic rules, or for `explore` (A36) and `delivery` (C4-8) the launch row's own exit rules -- by C2-1's How checked generator, its head line once -- then the POINTER: the index's `read_when_head` (C2-1), then one line per `actions` row in index order, `before you <text>, read: <paths>`, the paths of the page rows whose `read_when` names it, in index row order, each as the resolver prints it (C4-15); the same bytes in every context and the agent-led brief (C4-1), one printer in `context.py`. A critic context adds one line of that form, `before you <critic_read_when>, read: <the stage's craft pages>` (C4-2). No craft page is loaded whole: the `craft` column names the pages a stage's work is judged by (How checked, C2-1; the critic, F12; W1); the agent reads a page when its action comes, or any page any time (AR-8). A page with no index row is in no line; a stage whose `craft` names an absent page stays W1-red. After the pointer the parts follow this card's sentence order, amending cards' parts last by card number. Head line, action texts and assignment rows are data; the code holds none of their words.``

p3-7 C3-2 K16. OLD ``the request and the unconfirmed-intent line, byte-equal to its constant.`` NEW: OLD + `` K16 ASSIGNMENT AND POINTER: every context opens with the goal header, its assignment row byte-equal (a fix round: the re-run kind's row, then `fix_round`), the due lines, then the pointer, byte-equal across a `sources`, a `tests` group, a relaunch and a critic context and the agent-led brief; a critic context adds its set line; an `explore` context's due lines are its own exit rows; no context holds a page body; the bug page's path is on the `write-bug` and `verify-fix` lines of the `product` and `tests` contexts (A28 K9).``

p3-8 C3-2 test. OLD ``a critic context -> its own assignment} (K15) | walk t-10049PKP F1, C3-2 goal delivery;`` NEW ``a critic context -> the goal header, then its assignment row} (K15) | walk t-10049PKP F1, C3-2 goal delivery; assignment and pointer {row per (kind, stage), `stage: null` fallback, fix round two rows, pointer byte-equal in four contexts and the brief, critic set line, due lines, explore due lines its own exit rows, no page body, a `launches.yaml` row with no assignment -> W1 miss} (K16) | W-514PKP, W-515PKP;``

p3-9 C3-2 K15. OLD ``a critic context opens with its own assignment;`` NEW ``a critic context opens with the goal header, then its own assignment row (K16);``

p3-10 C3-2 sets, four pieces of one line, each OLD once: OLD `` (with A26's `explore` row)`` NEW (empty); OLD ```red-analysis` in `tests` and in A26's `explore` row, where`` NEW ```red-analysis` in `tests`, where``; OLD ```questions-to-person` in `product` and in A26's `explore` row, where`` NEW ```questions-to-person` in `product`, where``; OLD ```manual-pass` in `reds` and in that row, where`` NEW ```manual-pass` in `reds`, where``.

p3-11 C3-2 AR-10. OLD ``so the debt is in the stage's page before work (AR-10)`` NEW ``so the debt is in the stage's context before work (AR-10)``

## E. Acceptance keys (witness, N3)

td-1/witness.py: `present` case-insensitive, `gone` exact, `absent_re` regex. The part3 key moved verbatim from the parent's E.

```json
{
"forge/specs/20261125-forge2-light-factory-spec-part3.md": {
"present": ["each opens with its own assignment row", "`product` no list; no craft page whole", "read the craft pages listed for choosing checks", "has `tools` (a12) and an assignment row", "next comes the launch's assignment, its one home", "`assignment: none for <kind> at <stage>`", "- pointer (w-515pkp option (c), due lines w-519pkp", "the due lines of the exit its return is checked at", "k16 assignment and pointer", "an `explore` context's due lines are its own exit rows", "} (k16) | w-514pkp, w-515pkp;", "opens with the goal header, then its own assignment row", "the stage's context before work (ar-10)"],
"gone": ["Both get the stage's craft set whole", "its craft pages whole;", "read them before your first such row", "use its own assignment.", "craft_ref", "opens with its own assignment;", "A26's `explore` row", "`reds` and in that row", "stage's page before work"]
}
}
```

## Reading trail

The parent r2 read whole once (t-10162PKP); free-path spec forge/specs/20261212-free-path-blocks-spec.md: its p1, p3, p4 are this file's p3-6, p3-7, p3-8 (Grep of its ids); every OLD here re-grepped once at HEAD after the write (hand-back). Not run (no shell): wc -c, git, witness.
