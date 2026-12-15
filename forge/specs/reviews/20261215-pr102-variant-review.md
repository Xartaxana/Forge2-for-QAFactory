# Review t-10311WAS: commit 71c2cf9, the PR 102 variant (W-573WAS)

critic, 15.12.2026. Base origin/main (d536c9f); head 71c2cf9 on claude/fervent-mendel-1cp31b.

## Verdict lines

- K1 worklist.py + answers.py --discovered-from: fit -- every discovery hunk of PR 102 is present, and no other PR 102 hunk is. `diff` of the variant's worklist.py against PR 102's shows only next_move, hints, release-preview, release_marks, valid_owner_source and view flags, which were all dropped on purpose. The one changed hunk is build_view: `counts` is computed inside instead of being passed as a keyword, with the same value. The field is written only by `add`. A self-reference, an unknown or duplicate origin, a non-L id or a repeated flag is refused with no write. It is shown in view (text and JSON) and list, and judged by check, reseal and merge3. It sets no priority, release mark, owner or state.
- K2 tests: fit_with_fixes -- 32 test lines against about 57 code lines. The new rows extend the existing tables (the battery, test_merge3_both_sides_and_rules). Finding 4 is non-blocking.
- K3 evidence SKILL.md: fit_with_fixes -- it grants no permission. Findings 1 and 2 are non-blocking: one sentence says more than the tool, and the fork rules say less than fork_assist.py.
- K4 CLAUDE.md pointer, idea-goal step, mechanisms row: fit -- each is one line or one step. rules_worker is 45543 of 45568 bytes (measured with `cat CLAUDE.md .claude/agents/*.md | wc -c`), so 25 bytes are left. The mechanisms row names add, check and the merge, which is true (reseal is also a judge but is not named).
- K5 report: fit_with_fixes -- one false sentence about forge/COORDINATOR.md (finding 3, non-blocking).
- Tests (Q5): fit_with_fixes -- finding 4. probe: none -- no mutation runner with `--root` exists in forge 2 (tool: none yet). Killing power was traced by hand, see Spot-checks.
- DUPLICATION AND CONSISTENCY: none found. I grepped `Counter(|ids.count(|seen[` over worklist.py. The positive control hit the duplicate-id checks of cmd_check and merge3, which test a different thing (`id_counts` is the one counter of origins). There is one judge, discovery_problem, used by add, check, reseal, view, list and merge3.
- CODE QUALITY: none found. Every new function is under 15 lines with at most 2 levels of nesting. Each new `counts=None` default falls back to a shape-only check, and every live caller passes counts.
- One road / VARIETY: n/a -- a forge tool with no language, project or runner name. An unknown origin is refused at add and is red at check and merge. It is never a silent default.
- Factory node: n/a -- no factory/ file is touched.
- Overall: **fit_with_fixes** -- 0 blocking findings, 4 non-blocking. The merge still waits for all-green: the two `ci` runs for 71c2cf9 were `queued` when I read them (see Trail).

class completeness: owner fields (priority, release, milestones, number) walked against the page's authority claims; every reader of a record field (worklist view/list/check/reseal/merge3, board/answers.py, board/serve.py, board/check_coverage.py) walked for discovered_from; tool-by-tool fidelity walked over fork_assist, stuck_assist, change_delta, change_check, review_packet, release_preview, next_move.

## Findings

1. .claude/skills/evidence/SKILL.md:123-124, fix before merge, non-blocking. The sentence "Only her word changes a mark (`worklist.py owner-set`)" is false for the tool. With input `worklist.py --session s set L-n --release yes`, the command exits 0 and writes `agent_source.release` (worklist.py change_field; test_worklist.py:280 is the row that proves it). The same claim appears in a neighbour in this artifact, SKILL.md:128: "The queue rank is the owner's order". The rank reads priority and number, and agents write both. Fix: "A mark the owner set changes only by her word (`worklist.py owner-set`); an agent's mark shows `release_by: agent` and is a proposal" and "The queue rank is the list's one order (her values over an agent's)". The error points the safe way, which is why this does not block.
2. .claude/skills/evidence/SKILL.md:34-43, non-blocking. fork_assist.py returned "Keep this choice open and continue independent work" when reversibility or change-of-choice is unstated, or when the probe is out of scope, over 15 minutes, or has the same outcome either way. The page says only "unknown, never no" and "no probe", with no next move, so a weaker model has no action. Fix: end line 43 and rule 3 with "keep the choice open and go on with work that does not depend on it." Rule 1 also says "ask" but not who asks. Add "(a worker: a question in its hand-back; the Lead: forge/COORDINATOR.md, Owner's words and questions, Owner away)". Without this, a worker could ask the owner directly, which skips the Lead.
3. forge/specs/reports/20261214-adaptive-workflow-comparison.md:33-35, non-blocking. The sentence "В правилах координатора уже есть ... право владельца выбирать приоритет" is false: `grep -c -i priority forge/COORDINATOR.md` returns 0, against a positive control of 33 hits for `critic`. Fix: delete that clause, or point it to the owner-value rule of worklist.py (`owner-set`, mechanisms row forge/tools/worklist.py).
4. forge/tests/test_worklist.py:339, non-blocking. The list door's hiding of an invalid origin has no row. This line asserts only check and view JSON after the self-reference edit. A mutant that drops `not discovery_problem(r, counts)` at worklist.py:1124 would survive (traced, not run). Fix: append `and "discovered from" not in box("list")[1]`. A second point on the same line: the `expected from:` at line 322 cites a report, which is not one of the three legal sources (forge/TESTING.md rule 4). Cite the spec edge instead, such as the W-573WAS dispatch edges, with the report section as a pointer.

## Seam and class notes

- idea-goal step 4: the spike answer has no slot in the template and no self-check row. A model will probably put it under «Нестыковки и вопросы до дизайна». This is acceptable as minimal, and it is not a finding.
- W-573WAS `executed_in` is empty. Filling it at acceptance is the Lead's step.
- board/serve.py does not show discovered_from, and PR 102 did not show it either. K1 does not ask for the board.
- Faithfulness, fine: stuck_assist (same symptom and approach in the last two failures; a pass, an inconclusive result or a changed approach breaks the streak; three diagnostics; no hold on independent work) is carried word for word. The critic packet (stale or unknown binding, the builder's report is not verification), change_delta and change_check (a detached check is kept, the overlap stops at the direct edge), release_preview (urgency is separate, dependencies unknown) and next_move (the unknown list, held/in_work/question/idea) are all carried. next_move's line "review passed release mark with owner" is dropped, which does not matter. The fork rule 1 adds "priority" to the owner's decisions, which is consistent with the owner fields.

## Spot-checks

- Report: there are no open release marks. Measured: 456 records, 0 with `release: yes` (positive control: 98 records carry priority).
- Report: nothing produces `forge-change/1`. A grep over *.py, *.md and *.json finds it only in the report (positive control: `worklist-view/1` hits worklist.py:1064).
- Report: review_packet `--no-lazy-fetch` fails on Git 2.43. Reproduced: `git --no-lazy-fetch --version` prints `unknown option: --no-lazy-fetch` on git 2.43.0; review_packet.py:131 carries the flag.
- The commit claims the test differs from PR 102 only by `view --release` replacing release-preview. Confirmed by diffing the test bodies: 2 lines differ, the comment and that assert. There are 16 discovery hits on each side.
- The page's cited sections exist: COORDINATOR Acceptance (No tails, `reviewed:<sha>`), Escalation and delegation ("Two failed attempts on one tier"), and Cost of a mechanism.
- Edges traced: a self-reference is refused at add (origin == id) and is red at check and merge (the `L-2` merge row). An unknown origin is refused at add (battery L-9) and by merge (row L-9). A duplicate origin is refused with the bytes unchanged (test). A repeated flag gives "only once". A dropped origin is still shown (test). An origin hidden by a filter is still valid, because counts come from all records in view and list. For a merge of two sides, merge3 judges the merged set.
- Killing power, traced: flipping `!= 1` to `< 1` is killed by the duplicate-origin assert. Dropping the self-id test is killed by `check == 1`. Dropping the MERGE_RULES entry is killed by `set(found) <= MERGE_RULES` and the merge row. Dropping the merge3 block is killed by the merge rows. The list_item guard is not killed (finding 4).

## Trail

- Read: `git diff origin/main 71c2cf9` (all code, test, CLAUDE.md, idea-goal, README, mechanisms, owner-words), the whole of SKILL.md, the whole of the report, forge/TESTING.md, fork_assist.py and stuck_assist.py from PR 102, and the key lines of change_check, change_delta, review_packet and release_preview. Also worklist.py:515-540 and 1122-1126, COORDINATOR section heads with lines 13, 21, 55 and 100, and the commit message.
- `diff var.py pr.py` (worklist.py): non-discovery hunks only, as listed under K1.
- Byte copy made with `git archive 71c2cf9 | tar -x` into scratchpad/t-10311WAS-1/tree. Repository status before and after: only the coordinator's pre-existing ` M logs/journal/9866fdd0-...jsonl`.
- DoD in the copy: `python -B -m pytest forge/tests/test_worklist.py -q -p no:cacheprovider` -> `239 passed in 11.57s`.
- `words.py check` -> exit 0. `worklist.py check` -> exit 0 (it prints "no base: owner-value and history rules not judged" because the copy has no .git).
- `gh api repos/.../actions/runs?head_sha=71c2cf9...` -> `49548506562 ci queued`, `49548401530 ci queued`.
