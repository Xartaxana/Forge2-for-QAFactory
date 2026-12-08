# Plan review: the reference (etalon) replaces the before-state (t-9676, critic; draft t-9673, W-384)

Target: `forge/specs/20261208-spec-walk-reference-draft.md` at HEAD e2fdbfb (branch HEAD 486e7fc9 changes only the journal; the working tree adds one line to the draft's section 10, R3 decided by W-385, read too).

## Verdict lines

- part4-2 (P1-P7, A15): fit_with_fixes -- P3 carries finding 1 (blocking, fixed in the P10/P16/P21/P22 round with it), P4 finding 3, P7 finding 7.
- part3 (P8-P9, C3-8): fit -- Olds once, New keeps P20/FR-58, `other` and K3; the optional edge is in `project differs:`.
- part4-3 (P10, F76): blocker -- finding 1: the Lead's R4 person door is written as "Restated by W-384 (08.12, the owner's word)".
- part10 (P11-P13, A31): fit -- heading drops "demanded" (optional source), anchors `working base` and `before and now` kept; no anchor link to A31 or A15 exists (search below).
- plan (P14-P21): blocker -- finding 1 through P16 and P21 ("(F76, W-384)" on "или так, как назовёт человек"); finding 5 is a note.
- recon rulings (P22): blocker -- finding 1.
- forge/board/plan.json (P23): fit_with_fixes -- finding 2.
- overall: blocker, 1 blocking finding; failure_class: capability.
- tests (the draft's greps): fit -- all five reproduce on a scratch clone with the 23 passages applied (trail); expected values sourced (W-384, the measured counts); no duplicate row.
- one road: fit_with_fixes -- one kind, one field, one ladder for every reference (R2 folds `neighbour_stand`, whose only reader is A15: search below); the residue is finding 3, a write rule for references beside the general permission check.
- factory node: fit_with_fixes -- `project differs:` and `free agent:` in section 1, A15 (P6, P7), C3-8 (P9); the `free agent: no` holds only after finding 3.
- VARIETY: fit -- the walk names axes 4, 5, 7, 13 with an unknown-value move (next rung, then a question; no build), no block, no silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- no second field: identity and route stay in the existing `sources` row (frame AR-6: "Record the original material with provenance", read); naming drift in finding 7; homonym in finding 5. none found beyond: grep of the old literals repo-wide less logs, «эталон» over the plan and the spec parts.
- CODE QUALITY: none found -- no code in this node (factory/ holds no reader of the literals).
- readers: fit_with_fixes -- every reader line answered; finding 4 corrects one blind-spot premise; base line answered in Spot-checks.
- class completeness: the defect class of finding 1 (a Lead ruling carried by an owner-word id) walked over every passage citing W-384 (11 added lines carry it, read one by one): five carry the person door (P3, P10, P16, P21, P22), the rest cite W-384 for what it says. Sibling axis "the same defect in other records": section 10 itself is labelled correctly ("decided by the Lead, the owner may cancel").
- probe: none -- plan gate, no new behaviour in code.

## Findings

1. **Blocks the apply. A Lead ruling cited as the owner's word.** P3 ("only one the project already runs, or one the person names how to run (F76, W-384)"), P10 ("Restated by W-384 (08.12, the owner's word): ... used only where an environment already runs the reference or the person names how to run it"), P16 ("или так, как назовёт человек (F76, W-384)"), P21 ("F76, эталон (W-384): ... или так, как назовёт человек") and P22 ("restated by W-384 (08.12): ... or the person's word naming how to run it, opens rung 1"). W-384 verbatim (owner-words.yaml, read): «Делается, только если старая версия уже где-то запущена» -- no person door; the draft knows it (contradiction 2, fork R4, section 10 "decided by the Lead, the owner may cancel"). Failure: a later designer reading F76 or the rulings row takes the launch-at-the-person's-word clause as the owner's restatement and the literal "only if already running" as superseded by her; a Lead ruling becomes uncancellable in appearance (CLAUDE.md: a decision is never the owner's word). Fix: in each of the five passages tag the person-door clause "(R4 (a), the Lead's ruling 08.12, the owner may cancel; P13)" and keep W-384 for the reference concept and the no-compatibility clause. Proposal for the Lead (the decision is the Lead's): R4 rests on the same W-384 sentence as R3; R3 went to the owner (W-385), R4 may ride the same way.

2. **Fix in the apply commit, does not block. The board coverage check stays red.** `forge/board/check_coverage.py` at HEAD: `AssertionError: Unlinked decision records: {'W-384'}`; the same on the clone after the 23 passages. Every other open word has a board home in `ownerIds` (L-141 holds W-382, L-114 W-383, read); W-384 has none and W-385 (working tree) joins it; `executed_in` does not clear `open` (W-378 carries both). The draft owns plan.json and edits only A15's title. Fix: P23 also adds `"ownerIds": ["W-384", "W-385"]` to the A15 item; the readers table row for plan.json names it. Not in CI (`grep -c check_coverage forge/ci-jobs.json` 0; control `refs.py` 1).

3. **Fix before apply, does not block. P4's general invariant "a reference is read-only to the factory" is wider than the brief's edge.** The edge is "another product read through an authorized route, nothing written to it"; the invariant covers the project's own earlier build on a neighbour stand too. Input: "keep checkout totals as in v1; v1 runs on stand-old": reading v1's total needs an order placed on stand-old; under P4 the factory cannot, falls to a question or `none`, while a free agent with the same permissions places the order -- against P7's `free agent: no` and RULES (Universality: the factory is not worse than a free agent). It is also a second write rule beside the protected-action permission check (factory design, "Отчёт и доставка ... Безопасность": "Перед защищаемым действием код проверяет запреты и разрешение"). Fix: keep "nothing written to it" for another product; replace the invariant with "a write to a running reference passes the same permission check as any write".

4. **Does not block. A blind-spot premise is false.** Section 3 "transitive readers: none -- `factory/` holds only `RULES.md` (Glob `factory/*`)" and F5: `find factory -type f` gives `factory/RULES.md` and `factory/data/secret-patterns.yaml` (a non-recursive Glob). Not load-bearing: the repo-wide literal search finds no hit there. Fix the F5 line and the blind spot.

5. **Does not block. A homonym of «эталон» unnamed.** The short-stem blind spot answers "reference" but not the Russian word: the plan's section «3. Фордж-2» says «запускалка тестов сверяется с эталоном — запуском свободного агента» -- the free-agent baseline, another concept. Fix: one readers row, "other sense, unchanged".

6. **Does not block. W-385 not cited.** R3 is now (a) by W-385 (section 10, working tree); P3, P10, P16, P22 carry "keeps no compatibility with its own earlier versions" on W-384 alone, and fork R3 (b) still reads "the owner's word is needed". Fix: cite "W-384, W-385" on that clause; W-385 `executed_in` with W-384's by `words.py`.

7. **Does not block. The concept named two ways inside A15.** P7 New: "builds no old version unasked"; P3 New: "builds or launches no reference itself". Fix P7: "builds or launches no reference unasked".

## Seam and class notes

- Siblings: the five-projects draft (untracked) touches C3-1, C2-3, A32, A35, not one Old here (grep of its passages for A15, C3-8, A31, F76, plan.json, rulings: only its seam note); the L-14 draft has no A31 row or A15 passage (grep `working base|before and now|keep_as_before|A15`: 0). p1c and p2e, whose texts overlap C3-8 and A15, are applied (log: 8025dda, a36b70a) and stay history.
- Ratchets and exclusions: none raised or kept by this node.

## Spot-checks

- Every Old once at HEAD: a script splitting section 2 counts each Old in its target at `git show HEAD:<file>`: P1-P23 each `count= 1`.
- Applied on a scratch clone (`git clone` of the repo, the 23 passages replaced in 7 files, 22 lines changed): test 1 -> 0 in every spec part; test 3 -> 3; test 4 -> part4-2 3, part3 1; test 5 -> part3 2, part3b 1, part5 1, part6 2, part7 1, part8 2 (9); `refs.py check --base HEAD` -> `refs: green`.
- Premises F1 and F3 reproduced at HEAD: per-part counts equal the draft's; the plan's Russian count 9.
- Readers, negative with control: `grep -rIl -i -E 'keep_as_before|before_from|earlier_commit_env|neighbour_stand|before-state|как раньше'` less .git and logs, on the applied clone -> owner-words.yaml, the plan (3 history lines), this draft, the applied p2e draft, recon, carry, a report, a review: records only; control, same call at HEAD -> 21 files (adds the spec parts and plan.json).
- Anchor readers: `grep -rn -o -i -E '#(a15|a31)[a-z0-9-]*'` -> 0; control `#(c3-2)` -> 2 (factory-design.md).
- Base: `base e2fdbfb is origin/main: no` -- origin/main 4b12a8e1 is an ancestor, the branch carries 181 commits; the Olds are judged at branch HEAD, where they hold.
- Factory design read first (minimum code, the free agent as the measure; the safety line cited in finding 3).

## Trail

- Read: the draft whole (and its working-tree diff); W-384, W-385 records; factory-design.md head through "Что проверить до реализации"; PRINCIPLES P13, P20; RULES Universality lines; frame AR-6; C3-8 whole on the clone; A15 remaining lines; F76 and the rulings row on the clone; the plan's В3 and В6 rows applied and «Ответы владельца» В6; refs.py header and legacy logic; refs.json legacy rows; check_coverage.py.
- Commands (output above, verbatim where quoted): the Old-count and apply script in `/tmp/claude-0/s/162320899550/scratchpad/t-9676-1/olds.py`; the five test greps on the applied tree; `python -B forge/tools/refs.py check` at HEAD -> `refs: green`; on the clone `--base HEAD` -> `refs: green`; `python -B forge/board/check_coverage.py` at HEAD and on the clone -> the AssertionError of finding 2; `git rev-parse`, `merge-base --is-ancestor`, `rev-list --count` for the base.
