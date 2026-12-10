# Plan re-review 2, t-9987JGZ: draft r2 (t-9986JGZ), one work tracker phases 1-3

Fix diff: git diff 4a7f6ff..90f8b4e of forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (scratchpad tq1-1/fix-r2.diff). Verdict answered: forge/specs/reviews/20261209-one-tracker-p1-3-plan-rereview.md (t-9985JGZ, A blocking, B-G not). Rulings: W-476JGZ (F3 (b)), W-477JGZ (F8 (b)), W-478JGZ (F4 (a)) in forge/owner-words.yaml. Draft at 90f8b4e: 39533 bytes (`wc -c`, worktree and `git show 90f8b4e:` agree), under 40,000.

## Verdict lines

- plan r2 (whole): blocker -- failure_class: capability. A-G, F4 and F8 are fixed. One new defect blocks: the designer's s7 rule turns a drop into an EARLIER group into an addition, not a change (finding H). The fix is one sentence in s7 plus a walk item in N5's DoD, so the Lead can apply it in place; whether to apply it or send it back is the Lead's call. I, J and K are text fixes.
- A (renumber stamps her source): fixed -- N2: "a renumbered record keeps its road: owner_source.number takes the mover's source (only her move reaches one), agent_source stays". Traced through worklist.py::base_problems (752-765). It loops `b.get("owner_source")` only. A record whose owner_source.number was there at the base and now holds the mover's new source gives `mine != was`, so it stays green. An agent-sourced record is never read there, so it is green too. The agent refusal ("an agent move on her number or renumbering one") still keeps agents off her numbers. Row: test_owner_set_moves ("`pane <ts>` on the mover only, the rest keep agent_source, `check --base` green, an agent `set --after` on one allowed"). The box world runs `check --base HEAD` already (test_worklist.py:141).
- B (N1 add used N2's group): fixed -- N1 add: "no number (N2 adds it)". N2's group_of bullet: "add writes number = top of the group + GAP", and the duplicate info moved with it. N1's record_problems keeps only the title_ru info line. No N1 row expects a number from add (read the N1 test list). Residue: the number's source is not stated (finding K).
- C (doc "under forge/"): fixed -- s2 doc row and N4 verify both say "relative to forge/". Re-measured: plan.json sources starting `forge/` 0, control `"source": "` 386.
- D (finding-2 row values): fixed -- "m1 1024, m2 1025, m3 2048, a task at 1024 (put): `owner-set m3 --after m1` renumbers milestones only". The m1/m2 gap is 0, so the milestones renumber and the task is untouched. The `--word W-1` road was lost in the rewrite (finding J).
- E (K-g reach): fixed -- K-g and N3 name owner_source, agent_source, repeats[].source and probe.action as intended.
- F (card_of `*_by`): fixed -- N6: "`<f>_by` over OWNER_FIELDS replaces the hard-coded `priority_by`/`release_by` (same values)". New row test_list_card_owner_flags. The readers row keeps register.tsx and index.d.ts `priority_by` (grep: index.d.ts:4, register.tsx:141), so the new keys are inert.
- G (residues): fixed -- F3 is one line with no "one flag serves". The s2 number row says "info within a group", and N2's info reads `duplicate number in <group>`.
- F4 ruling W-478JGZ (one global rank): fixed -- s6 says RULED (a). N5 has "rows with the global rank (W-478JGZ)", the payload `rank` comes from queue_rank, and N6 has ranks = queue_rank. Grep `per-area|OWNER)` finds only s6's "(b) not taken".
- F8 ruling W-477JGZ: fixed, apart from s7 (H). One owner write: N2 "alone or with --milestones: then the group is the new milestones', both fields in one save, one source". N5 serve sends "plus `milestones` ..., one argv", and board.js sends `none` for `Без вехи`. The board refusal is gone: grep `Другая веха` gives 0 hits, and the only remaining "other group" text is the CLI's, which names the door ("pass --milestones B too"). E11 and s7 are updated. Rows: test_owner_set_moves (`--milestones B --after y`, `--milestones none --before z`) and test_change_goes_through_owner_set (one argv for `B` / `none`).
- s7 designer choice ("target key plus the card's later keys"): blocker -- finding H.
- one road (Q12) / siblings axis 1: fit -- the board's drop and an agent's cross-group move both go through owner-set/set with `--milestones` and `--before/--after` as one argv. No second writer of number or milestones.
- VARIETY: fit_with_fixes -- a card key of a closed milestone has no place in s7's "later" comparison or serve's "known" check (finding I).
- tests (Q5, plan reading): fit_with_fixes -- A and F8 each name their row. J: three owner-set calls in the row carry no road. s7 has no row and no walk item (H).
- factory node: n/a -- forge only, no factory/ path.
- class completeness: I walked the renumber sources against base_problems and change_field, and the cross-group drop through N2, N5 serve, N5 board.js, E11 and s7. I ran s7 over every milestone-count class in plan.json: 0 keys (184 cards), 1 (168), 2 (11), 3 (4). I checked the owner-set roads of every owner-set call in the touched rows, and the `*_by` readers. Gaps: H, I, J, K.
- probe: none -- plan gate, no code.

## Findings (new in r2)

H. **s7 adds a milestone on a drop into an earlier group (blocks).** s7: "F8's milestones: the target key plus the card's later keys". Input: a card with milestones `[phase-3]` (168 of 367 cards hold exactly one) dropped into the phase-1 group. "Later than phase-1" includes phase-3, so board.js sends `--milestones phase-1,phase-3`. Wrong output: the card now belongs to two milestones. Today's board shows both tags (board.js:141, `milestoneNames` over `includes`) and still lists the card under the phase-3 filter (board.js:157, `t.milestones?.includes(selected)`). N5 keeps a milestone select, so the next filter does the same. W-477JGZ asked "change the card's milestone too and place it where dropped", and her answer was "Менять и фазу". She changed the milestone; the rule kept the old one. Drops into later groups are right (`[phase-1, phase-5]` -> phase-7 gives `[phase-7]`), so only the earlier direction is wrong.
Fix (draft s7, the "F8's milestones" bullet; blocks): "F8's milestones: the card's keys, less its earliest live key (the group it leaves) and less every key earlier than the target, plus the target; keys of milestones not in milestone_order stay." Results: `[phase-3]` -> phase-1: `[phase-1]`. `[phase-1, phase-5]` -> phase-3: `[phase-3, phase-5]`. `[phase-1, phase-5]` -> phase-0: `[phase-0, phase-5]`. `[precode, phase-1]` -> compare: `[compare, phase-1]`. `[]` -> B: `[B]`. Also add to N5's DoD walk of check 1: "a one-milestone card dropped into an earlier group carries the target only". The rule lives in board.js, which has no JS rows.

I. **Closed-milestone keys in s7 and serve's check (non-blocking).** s2 lets a card hold the key of a done milestone. Only a dropped one is red. But the payload's milestones are milestone_order (non-closed), so board.js cannot rank such a key as "later". And serve's "at most len(order) known str keys" does not say whether "known" includes it. If "known" means the payload order, a drop on a card holding `phase-0` (done) is refused by serve, or the key is silently lost. Fix: H's sentence keeps such keys ("keys of milestones not in milestone_order stay"). In N5 serve, write "known = keys of milestone records not dropped (s2)".

J. **owner-set rows with no road (non-blocking).** cmd_owner_set refuses unless exactly one of `--word`/`--by` is given (worklist.py:547-548), and box injects only `--session`/`--title-ru` (test_worklist.py:68). r2 dropped r1's `--word W-1` from `owner-set m3 --after m1`. The new `owner-set x --milestones B --after y` and `--milestones none --before z` carry no road either. As written, all three are refused before they test anything. Fix: add `--by pane` to all three in N2's test_owner_set_moves.

K. **add's number source unstated (non-blocking).** N2: "add writes number = top of the group + GAP" gives no source. N1 states "milestones agent_source" for add's milestones. A sourceless number falls outside A's "keeps its road" sentence. Fix: append "agent_source session (change_field, owner false)".

## Seam and class notes

H touches s7 and N5's DoD only. I touches s7 and N5's serve check. J and K touch N2. N2/N5's split (tool decides the group, board computes the list) is unchanged. The siblings axis 1 road is intact.

## Spot-checks

- W-476JGZ..W-478JGZ read as whole records: kind word, scope forge, open none. Words: "Нет, пусть двигают", "Менять и фазу (Рекомендую)", "Одна общая (Рекомендую)".
- base_problems reads owner_source only (worklist.py:752-765, read). change_field writes `mine` and pops `other` (worklist.py:313-332), so a renumber that keeps agent_source must not call it with owner true. The draft's "agent_source stays" says so.
- plan.json milestone counts per task (python): 0: 184, 1: 168, 2: 11, 3: 4. Only 1 of 15 multi-key lists is contiguous in timeline order, so the lists are memberships, not spans.
- `Другая веха` in the draft: 0. Control: `F8` gives 4 lines (r2 log, E11, s6, s7).
- Base: HEAD 90f8b4e. `git status --porcelain`: only a journal log modified (not mine).

## Trail

Read: CLAUDE.md; .claude/agents/critic.md (from the dispatch rules); hdr9.txt; re-review t-9985JGZ (whole); fix-r2.diff (whole); draft at 90f8b4e (N1 tests, N2, N5 serve and board.js); owner-words.yaml W-476JGZ..W-478JGZ; worklist.py (change_field, agent_fields, cmd_owner_set's road check, card_of, base_problems); serve.py::change (grep `action|known`); board.js (grep `milestones|selectedPhase`); test_worklist.py (grep `box|--base|--session`); register.tsx and index.d.ts (grep `_by`).
Scenarios traced: her gap-0 renumber over agent and owner sources through base_problems (A). `owner-set m3 --after m1` at 1024/1025/2048 (D). s7 over the earlier, later and multi-key drops and an empty list (H). A done-milestone key through s7 and serve (I). The three owner-set rows through cmd_owner_set's road check (J).
Commands: `wc -c` on the draft (39533, both copies); `git log --oneline -3`; `git status --porcelain`; python counts over forge/board/plan.json as quoted; grep as listed.
