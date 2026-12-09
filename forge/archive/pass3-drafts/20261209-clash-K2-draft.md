# Clean-spec clashes, draft K2 (stale): item 7 and the reader-pass clashes of the ten digests (t-9965JGZ, designer draft attempt 2, fix round r1, 09.12.2026)

source: forge/specs/20261209-clean-spec-clashes-brief.md (whole, Rulings); forge/specs/reviews/20261209-clean-spec-digests.md (section 7 of each of the ten); review forge/specs/reviews/20261209-clash-K2-review.md (findings 1-7); the live parts named per passage; model: forge/specs/drafts/20261209-fold3-G6-draft.md.
handoff: this file, whole. owns: this file only. The Lead applies P3K2-1..P3K2-37 (one Old each, no range form, none withdrawn) to the frame, part2, part2b, part3, part3b, part5, part6, part7, part8 and part10.
designer: forge/specs/drafts/20261209-clash-K2-draft.md (on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; derived by Grep (section 4c)
manifest-skip: the scratch apply with apply2.py and `refs.py check` -- no shell in this role (environment check is outside this role's tools -- a tier with Bash is needed); the Lead runs both
No shell: every count below is a Grep over the working tree of the main checkout; working tree vs HEAD not measured (estimate, not verified).

## Revision r1
- finding 1 -> P3K2-3 New keeps "phase 6" and adds the row form with W-392JGZ (the review's New) -> section 2; section 1 night/agent-led line rewritten
- finding 2 -> P3K2-4 New replaced by the review's New (phases 6, 7, 9, 10; "carried by phase 3-4 cards", not "built") -> section 2; section 1
- finding 3 -> new P3K2-36 (C4-15 amends, archive path of the pathres1 draft) -> section 2; 2a; 4a entry moved out
- finding 4 -> new P3K2-37 (frame section 4 row C4-8, the twin of P3K2-19) -> section 2; 2a; 4c
- finding 5 -> part6 B15's two `ideas-lessons` paths named as records in 4c, the owns path as fork Q3 -> sections 3, 4c
- finding 6 -> P3K2-26 New points at A26's amends of A36 Delivers (wording "cut by", reason in 4f) -> section 2
- finding 7 -> no passage: C4-1 stays for K1's fix round (this dispatch's non-goals) -> 4a, 4f

## 1. Scope and checks
- Text only: dead paths to files now under forge/archive (each read by Glob there), stale part headers, card ranges and index rows, frame section 5 and 6 rows whose phase-6 and seam words drifted, words of a removed mechanism ("conductor"), a status left as pending after its node's text landed (HP-1b, HP-1c), and five reader wordings. No amended-by line, no carry-table row, no heading, no `factory/` file, no sentence of K1's list (C4-1, A36, A26 K28, C4-14 R8, C4-15 beyond its archived-draft path, frame 2g, C3-3's gate table, A5, A10, part2's money sentence, C0-4, C2-7, C2-8).
- variety: none -- pointers, counts and words; no language, project, harness or case gains or loses a road (the phase-6 road of the other routes is kept: P3K2-3, -4).
- factory/RULES.md headings touched: none (no `factory/` file is written).
- checks altered: none. Fork Q1 was ruled (b) (brief Rulings; the Architect confirmed): C2-1's edge keeps its range, P3K2-8 writes the reason beside it.
- project differs / free agent: no card's answer changes (no behaviour moves).
- Brief contradictions reported: (1) item 7 names C4-15's archived draft citation, while the brief's K1 list holds C4-15 whole: this round's dispatch and the review (finding 3) put the one path in K2 as P3K2-36; C4-15's other words stay K1's. (2) Item 7 says "C2-1 K5 amend range"; the range stands in C2-1's `- edges:` (K5 only names `amend:A21` and `amend:A99`): P3K2-8 cuts the edge. (3) The designer rule puts a fix round's list in a `## Revision rN` block at the top; the dispatch asks for a 'Fix round' list in section 4: both are given (above and 4f).
- Night mode and the agent-led path (the Lead's note): both are CARRIED by phase 3-4 cards, not built (Glob `factory/**/*`: `RULES.md` and `data/secret-patterns.yaml` only; a card is not code) -- night by C3-1 (`init ... --mode live|comparison|night`) and its readings in C3-6, C3-7, C4-1, C4-3, C4-5, C4-8, C4-12..C4-14, A1, A2, A36 (D-58HOU); the agent-led path by C4-1 (`start --route none [--follows]`, `decisions` row `agent_path`); routes as rows by C3-2, whose `routes.yaml` holds `story` and `onboarding` (C4-12) only. So frame section 6's seam 8 and the agent-led half of seam 6 have a card now (P3K2-4); the other routes (bug, rerun and the rest) stay phase 6 by the owner's word W-392JGZ (`open`: "code starts with route story and the agent-led path; bug, rerun and the other routes in phase 6"), which W-150's `open` and frame section 5 row 1.9 also carry (P3K2-3 keeps it). Seams 7, 9 and 10 stay future: parts 3 and 3b still name phase 7 targets, phase 9 (second harness, Codex profile) and phase 10 (records kept) as later.

## 2. Passages
Form: **P3K2-n** <part>, <card, section>. Old: «...» New: «...».

**P3K2-1** frame, header line (plan and the two reviews now under forge/archive; Glob hit each there). Old: «Plan: `forge/specs/20261125-forge2-light-factory-plan.md`. Review: `forge/specs/reviews/t-1915-forge2-plan-critic.md`, `forge/specs/reviews/t-1919-forge2-frame-r1-rereview.md`.» New: «Plan: `forge/archive/20261125-forge2-light-factory-plan.md`. Review: `forge/archive/reviews/t-1915-forge2-plan-critic.md`, `forge/archive/reviews/t-1919-forge2-frame-r1-rereview.md`.»

**P3K2-2** frame, 2e heading pointer (the hooks plan is under forge/archive/recon/host-profile). Old: «(pointer: `forge/specs/recon/host-profile/20261124-host-profile-hooks-plan.md` §3» New: «(pointer: `forge/archive/recon/host-profile/20261124-host-profile-hooks-plan.md` §3»

**P3K2-3** frame, section 5 row 1.9 (the other routes stay phase 6 by W-392JGZ; C3-2's `routes.yaml` holds `story` and `onboarding` only; W-150's `open` quotes this row; the row form is named beside the phase). Old: «| C3-2, C4-1; other routes: phase 6 |» New: «| C3-2, C4-1; other routes: phase 6, one `routes.yaml` row each (W-392JGZ) |»

**P3K2-4** frame, section 6 seams row (seam 8 and the agent-led half of seam 6 are carried by phase 3-4 cards, not built; the other routes stay seam 6; 7, 9, 10 stay). Old: «| seams, phases 6-10 | - | 6: configurable routes and agent-led work; 7: independent target and receipt per result kind, with X5 permission; 8: same launcher, `mode: night`; 9:» New: «| seams, phases 6, 7, 9, 10 | - | carried by phase 3-4 cards, no seam left: routes as rows and agent-led work (once in seam 6: `routes.yaml` rows, C3-2; `--route none`, C4-1), `mode: night` (once seam 8: `init --mode`, C3-1; C4-1; D-58HOU); 6: the other routes (bug, rerun and the rest), one `routes.yaml` row each (W-392JGZ); 7: independent target and receipt per result kind, with X5 permission; 9:»

**P3K2-5** part2, header line (plan path). Old: «plan = `forge/specs/20261125-forge2-light-factory-plan.md`» New: «plan = `forge/archive/20261125-forge2-light-factory-plan.md`»

**P3K2-6** part2b, header line (plan path). Old: «plan = `forge/specs/20261125-forge2-light-factory-plan.md`» New: «plan = `forge/archive/20261125-forge2-light-factory-plan.md`»

**P3K2-7** part2b, C2-1 statement map (the elided recon paths name files now under forge/archive/recon). Old: «(`refs:` = `...-recon-references.md` A1-A38, `slices:` = `...-recon-role-slices.md` A1-A27,» New: «(`refs:` = `forge/archive/recon/20261125-forge2-recon-references.md` A1-A38, `slices:` = `forge/archive/recon/20261125-forge2-recon-role-slices.md` A1-A27,»

**P3K2-8** part2b, C2-1 edges, the `amend:` range (fork Q1 drafted as (b): the range stays, its gap is named). Old: «an `amend:` id outside A1-A35 and A37 -> red (invariant: an invented home never counts)» New: «an `amend:` id outside A1-A35 and A37 -> red (A36 carries no page rule; invariant: an invented home never counts)»

**P3K2-9** part3, header line (plan path). Old: «plan = `forge/specs/20261125-forge2-light-factory-plan.md`» New: «plan = `forge/archive/20261125-forge2-light-factory-plan.md`»

**P3K2-10** part3, the pointer line after C3-8 (part3b holds C4-1..C4-15: 15 `### C4-` headings). Old: «Bodies C4-1..C4-8: part 3b,» New: «Bodies C4-1..C4-15: part 3b,»

**P3K2-11** part3, section 4, N5 (the conductor left; her free words go to the asking stage's performer, which writes the `decisions` row with `target_stage`, F43, frame 2a). Old: «conductor target state» New: «target state of her free words (F43: the asking stage's performer's `decisions` row)»

**P3K2-12** part3, section 4, gaps line (same removed mechanism; F43 gave the decision its section). Old: «2a conductor out with no section -> F43» New: «2a a decision on her free words with no section -> F43 (section `decisions`)»

**P3K2-13** part3b, header line (plan path). Old: «plan = `forge/specs/20261125-forge2-light-factory-plan.md`» New: «plan = `forge/archive/20261125-forge2-light-factory-plan.md`»

**P3K2-14** part3b, header line, card range (C4-12..C4-15 have bodies here; frame section 4: onboarding C4-12..C4-14, leaf C4-15). Old: «card bodies of phase 4 (C4-1..C4-8) and the L-15 cards C4-9..C4-11 (C4-10, C4-11 build in phase 3, frame section 4)» New: «card bodies of phase 4 (C4-1..C4-8), the L-15 cards C4-9..C4-11 (C4-10, C4-11 build in phase 3, frame section 4), the onboarding cards C4-12..C4-14 and the leaf C4-15 (frame section 4)»

**P3K2-15** part3b, C4-9 tables, the collector draft (archived; the tables are not restated in the card, so the archive path). Old: «sections 4 and 5 of `forge/specs/20261130-collector-card-draft.md` (accepted 01.12)» New: «sections 4 and 5 of `forge/archive/20261130-collector-card-draft.md` (accepted 01.12)»

**P3K2-16** part3b, C4-9 tables, the factory-problems draft (archived). Old: «PL1-PL24, FK1-FK10 are in `forge/specs/20261130-factory-problems-apart-draft.md`» New: «PL1-PL24, FK1-FK10 are in `forge/archive/20261130-factory-problems-apart-draft.md`»

**P3K2-17** part3b, C4-10 tables (archived). Old: «table R and AD1-AD17 are in `forge/specs/20261130-collector-card-draft.md` section 5» New: «table R and AD1-AD17 are in `forge/archive/20261130-collector-card-draft.md` section 5»

**P3K2-18** part3b, C4-11 tables (archived). Old: «FK8, FK10, SC10, SC12 are in `forge/specs/20261130-factory-problems-apart-draft.md`» New: «FK8, FK10, SC10, SC12 are in `forge/archive/20261130-factory-problems-apart-draft.md`»

**P3K2-19** part3b, C4-8 Delivers ("no tool" beside its owned gate `case_ids.py`; the sentence means `export_md.py` leaves). Old: «- Delivers: no tool (plan spec-walk decision 3,» New: «- Delivers: no export tool; its one tool is the gate `case_ids.py` (CASE IDS IN TESTS below) (plan spec-walk decision 3,»

**P3K2-20** part3b, C4-13 deps, A10 (HP-1b's answer check stands in A10's text: "for `hook_registration.<place>` also the answer chose an option of a question whose `about` is `knowledge:hook_registration.<place>`"; the code interim stays). Old: «A10 (amended later by HP-1b; until then `register --write` refuses)» New: «A10 (its `hook_registration.<place>` answer check: HP-1b, in A10's text; before that code lands `register --write` refuses)»

**P3K2-21** part3b, C4-13 deps, C0-4 (HP-1c stands in C0-4's text: `prepare` byte-copies `hosts/`, `host-probe.json` and the registration file; "a `no_move` journal line with `cause: host_launch` -> run unscored, named (C4-13)"; the build order stays). Old: «C0-4 (amended by HP-1c, L-178JGZ, after this)» New: «C0-4 (its `prepare` byte copy and its `host_launch` unscored row: HP-1c, L-178JGZ, in C0-4's text; built after this)»

**P3K2-22** part3b, C4-13 keys K5, comparison clause (as P3K2-21). Old: «`cause: host_launch` (unscored by C0-4 once HP-1c lands); the agent-led brief» New: «`cause: host_launch` (unscored by C0-4, HP-1c); the agent-led brief»

**P3K2-23** part5, section 1 Adds (A24 is a stub merged into A26; A25's STATUS line defers the whole card to the last phase). Old: «A24 (replaces the stage-2 half of A36), A25 (new, factory phases 3-4)» New: «A24 (replaced the stage-2 half of A36; merged into A26, part 6), A25 (new; deferred to the last phase, its STATUS line)»

**P3K2-24** part5, section 6, the overview page (archived: Glob finds it only as forge/archive/20261125-forge2-light-factory-overview.html; part4-3 section 6 names `forge/FACTORY.md` as the page drawing the stages). Old: «- The overview page of forge 2 (`forge/specs/`): draws the explore step after stage 2 -- stale after A24 (the Lead's call, as part 4 noted).» New: «- The old overview page of forge 2 (now `forge/archive/20261125-forge2-light-factory-overview.html`, a record, not updated): draws the explore step after stage 2 -- stale after A24 (the Lead's call, as part 4 noted); `forge/FACTORY.md` draws the stages now (part 4-3 section 6).»

**P3K2-25** part6, header line, "the digest" (archived). Old: «"the digest" = `forge/specs/recon/20261126-forge2-recon-what-the-agent-looks-at.md`» New: «"the digest" = `forge/archive/recon/20261126-forge2-recon-what-the-agent-looks-at.md`»

**P3K2-26** part6, A26 Delivers, QUESTIONS, the F74 status (the withdrawn half is A36's separate explore launch after `product`; A26's amends cut it: "A36 Delivers from ... -> withdrawn"; after K1's P3K1-6, A36 Delivers itself denies that launch, so the pointer names A26's amends, not A36 Delivers). Old: «F74 status: its stage-2 half withdrawn (the Lead,» New: «F74 status: its stage-2 half (the separate explore launch after `product`, cut by A26's amends of A36 Delivers) withdrawn (the Lead,»

**P3K2-27** part6, B15 RULE HOMES AND THE PARSER, source (archived). Old: «source: `forge/specs/reviews/20261201-architect-queue.md`,» New: «source: `forge/archive/reviews/20261201-architect-queue.md`,»

**P3K2-28** part7, header line, the digest (archived). Old: «`forge/specs/recon/20261126-forge2-recon-outside-audit-claims.md`» New: «`forge/archive/recon/20261126-forge2-recon-outside-audit-claims.md`»

**P3K2-29** part8, header line, the digest (archived). Old: «`forge/specs/recon/20261126-forge2-recon-outside-audit-claims.md`» New: «`forge/archive/recon/20261126-forge2-recon-outside-audit-claims.md`»

**P3K2-30** part8, A28 (c) CITE OR FOLLOW UP, "(a)" (the card's own (a) AFTER AN ANSWER). Old: «SETTLED when (a) found its move» New: «SETTLED when A28 (a) found its move»

**P3K2-31** part8, A28 (c), the negative clause (as P3K2-30). Old: «DID NOT SETTLE when (a) found no move» New: «DID NOT SETTLE when A28 (a) found no move»

**P3K2-32** part8, A30 (a), the warn line (factory has none; the forge's B5 line, later in (a) and K8, prints `spend`). Old: «No warn line: the spend and time figures stay in the journal» New: «No warn line in the factory (B5's forge warn line, below and K8, is the forge's): the spend and time figures stay in the journal»

**P3K2-33** part8, A30 (d), the wall and tokens bar (C4-7's words: "2x target, 5x ceiling; over 2x a finding"). Old: «wall and tokens keep 5x (over 2x a finding)» New: «wall and tokens under the 5x ceiling, over 2x a finding (C4-7's form: 2x target, 5x ceiling)»

**P3K2-34** part10, header line, Rows (the ledger is six sheets `package-agents.1.md` .. `.6.md`, each `carrier: package-agents`, `part: n of 6`; no `package-agents.md` exists). Old: «Rows: `forge/specs/recon/carry/package-agents.md` (the ledger;» New: «Rows: `forge/specs/recon/carry/package-agents.1.md` .. `package-agents.6.md` (the ledger in six sheets;»

**P3K2-35** part10, section 6 readers line (as P3K2-34). Old: «- `forge/specs/recon/carry/package-agents.md` and `-themes.md`: read only here;» New: «- `forge/specs/recon/carry/package-agents.1.md` .. `package-agents.6.md` and `package-agents-themes.md`: read only here;»

**P3K2-36** part3b, C4-15 amends, the passages source (the pathres1 draft is only at forge/archive, Glob; review finding 3; this round's dispatch puts the one path in K2, K1 holds no passage on it). Old: «section 3 of `forge/specs/20261209-pathres1-path-resolver-draft.md`» New: «section 3 of `forge/archive/20261209-pathres1-path-resolver-draft.md`»

**P3K2-37** frame, section 4 index, row C4-8 (the twin of P3K2-19: C4-8's `- owns:` holds `factory/tools/case_ids.py` and `factory/tests/test_case_ids.py`; review finding 4). Old: «| none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7) |» New: «| `f/tools/case_ids.py`, `f/tests/test_case_ids.py`; otherwise a contract card (C3-1 `delivery`, C3-5 forms, C3-7) |»

### 2a. Old uniqueness and key phrases
- Old counts (Grep, regex-escaped, content mode with `-o` so two Olds on one line count apart): frame P3K2-1..-4 and -37 one each (lines read: header, 2e heading, section 5 row, section 6 row, section 4 row C4-8; -3, -4, -37 recounted this round: 1 each); part2, part2b, part3, part3b "plan = `forge/specs/...-plan.md`" 1 in each (4 files, 4 hits); part2b P3K2-7, -8 1 each; part3 P3K2-10..-12 1 each; part3b P3K2-14..-22 and -36 1 each (P3K2-36 recounted this round: 1, the C4-15 amends line; the C4-9 tables line and the C4-13 deps line hold two Olds each, disjoint); part5 P3K2-23, -24; part6 P3K2-25..-27 (-26 recounted this round: 1); part7 P3K2-28; part8 P3K2-29..-33 (P3K2-30, -31 on one line, disjoint); part10 P3K2-34, -35: 1 each. Each Old was copied from a Read or a Grep `-o` of its line. No Old holds « or » (apply2's balance); no New holds another Old; no head holds "Old: "; no list line outside section 2 starts with a passage id (apply2's start pattern).
- Key phrases now -> after apply (estimate): "conductor" in part3 2 -> 0 (apply2 prints the count); `forge/specs/20261125-forge2-light-factory-plan.md` in the parts 5 -> 0; `forge/specs/2026113` in part3b 4 -> 0; `forge/specs/20261209-pathres1` in part3b 1 -> 0; "phases 6-10" 1 -> 0; "other routes: phase 6" 1 -> 1 (kept, W-392JGZ); "none -- contract card" frame 1 -> 0; "once HP-1c lands" part3b 2 -> 1 (C4-1's: K1's fix round, 4a); "amended later by HP-1b" 1 -> 0; `package-agents.md` part10 2 -> 0 (part6 B15 keeps "the pilot `forge/specs/recon/carry/package-agents.md` ... migrated to this form": a record of the migration); `forge/specs/recon/ideas-lessons` part6 2 -> 2 (named, 4c; fork Q3).
- refs.py tokens in the New texts: card words only with one heading each (A10, A24, A25, A26, A28, A36, C0-4, C3-1, C3-2, C3-5, C3-7, C4-1, C4-7, C4-12, C4-14, C4-15); D-58HOU and W-392JGZ are store ids of the forms the frame already carries (the frame holds 15 `W-<n>JGZ` tokens, Grep); no new L token (L-15, L-178JGZ kept once each, as before); no `plan <n>` key; no `<alias>:<n>` or `<file>.<ext>:<n>` form; part2b's legacy token A38 kept once.

## 3. Forks (options, cost, recommendation)
- Q1 C2-1 edge, `amend:` range "A1-A35 and A37" without A36. RULED (b) by the Lead, confirmed by the Architect (brief Rulings): P3K2-8, no check altered. Options as offered: (a) "A1-A37" (alters C2-1's edge and a `test_pages_check.py` row; an `amend:A36` id with no rule would pass); (b) the range stays, its reason written beside it.
- Q2 A27 section 5 (part7) card list. RULED (a), left as is (brief Rulings): no passage.
- Q3 (new, review finding 5) part6 B15 `- owns:` names `C:/QAFactory/forge2-repo/forge/specs/recon/ideas-lessons/ only under F119 (a)`; the folder is only at `forge/archive/recon/ideas-lessons/` (Glob: `thinking-roles.md`). Owner: the Lead (forge card B15's write scope). (a) leave it: a write scope recorded when the card was carded, named here as a record (4c); cost: a builder of F119 (a) would write a folder that no longer holds the files. (b) a B15 revision moves its owns to `forge/archive/recon/ideas-lessons/`; cost: a card's write scope moves into forge/archive, a behaviour change not a reader pass, so not drafted. (c) F119 (a) is read as done or void and the owns clause is cut; needs B15's status read by the Lead. Recommended: (a) for this round, (b) or (c) for the round that next touches B15.

## 4. For the Lead
### 4a. Stale words in K1's sentences (not drafted here)
- part3b C4-1 edges: «(unscored by C0-4 once HP-1c lands); never another launch» -- HP-1c stands in C0-4's text (part2: "a `no_move` journal line with `cause: host_launch` -> run unscored, named (C4-13)"); New «(unscored by C0-4, HP-1c); never another launch», the same words as P3K2-22. K1's draft has no passage on it (the review, finding 7): executor K1's fix round (t-9964JGZ), or the Lead moves it to K2 as P3K2-38.
- part3 C3-3 gate table, X5 row: "for a `delivery` row with an attempt none" (the part 3 scout reads it as ambiguous).
- frame section 1, P18: "two-source equality phase 8 -> money in a file" -- money (item 8); "phase 8" here is a money phase, not the night seam P3K2-4 names.
### 4b. Shared lines (each cut by its own Old)
- part3b header line: P3K2-13 (plan path) and P3K2-14 (card range), disjoint. part3b C4-13 deps line: P3K2-20, P3K2-21, disjoint. part8 A28 (c) line: P3K2-30, P3K2-31. part3b C4-15 amends line: P3K2-36 only (C4-15 is on K1's list: if K1's fix round cuts that line, re-read). frame section 4 row C4-8: P3K2-37 only (K1: 0 hits on "contract card", Grep). No `amended by:` line and no `shared:` sentence.
### 4c. Readers of the touched files (spec parts, all under RECORDS)
- Grep -i `light-factory-spec` over forge/ less forge/specs and forge/archive: 135 in 5 files -- forge/board/plan.json 103 (file names; its draft sources already read `archive/2026113...`), forge/refs.json 11 (spec list, legacy and allow rows: part2b A38 kept once, part6 B22 untouched), forge/owner-words.yaml 19 (RECORDS), forge/board/check_coverage.py 1 (reads `^### ([AB]\d+|C\d+-\d+) ` headings only: none changes; the frame `### 2e` heading and the section 4 table row of P3K2-37 are outside that form), forge/FACTORY.md 1 (a pointer, unchanged). Over factory/, .claude/, measure/tools/, .github/: 0 (control `forge/` same globs: 72 in 12 files). CLAUDE.md, AGENTS.md: 1 (CLAUDE.md's FH carrier path, unrelated): unchanged. No forge `*.py` reads the frame section 4 table (Grep `P3b|contract card` over forge `*.py`: 2 hits, both test comments on hook rows, unrelated).
- Grep of the rewritten words outside forge/specs, forge/archive, logs (`phases 6-10|other routes: phase|package-agents\.md|recon-references|collector-card-draft|factory-problems-apart-draft|outside-audit-claims|what-the-agent-looks-at|Bodies C4-1`): 7 in 3 files -- plan.json 2 (already archive paths), owner-words.yaml 2 and worklist.yaml 3 (RECORDS): unchanged. W-150's `open` quotes "spec traceability 1.9: other routes, phase 6": still true after P3K2-3 (the phase is kept).
- Named records, left (review finding 5): part6 B15 amends line `forge/specs/recon/ideas-lessons/*.md -> F119` (the same sentence as the package-agents pilot: a migration record, beside it) and B15 owns `C:/QAFactory/forge2-repo/forge/specs/recon/ideas-lessons/ only under F119 (a)` (a write scope: fork Q3). The folder is at `forge/archive/recon/ideas-lessons/`.
- Readers-search blind spots (critic.md): transitive -- refs.py `check` scans the parts' tokens (judged by the Lead's DoD run); apply2.py reads the parts (the tool of this apply); pinned -- none (no count of these lines is pinned); prose -- part4-3 section 6 ("the old overview HTML is in forge/archive") agrees with P3K2-24; W-392JGZ and W-150 agree with P3K2-3, -4.
### 4d. Digest items answered without a passage
- frame: 2a "explore's X3 or X5 debt" -- already settled: the explore launch is A36's, placed at `reds` by A26. 2a "C4-3 DISAGREEMENT" -- settled: C4-3 holds the label (Grep 5 hits in part3b). Two `journal.py` -- no clash (the scout's own line). 1.9's phase 6 -> P3K2-3 (kept, row form named).
- parts 2, 2b: money -> K1 (item 8). C2-6's "measure/runs/forge-roles/critic/20261126 and 20261126-2" -- already settled: both folders exist (Glob, `result.md`, `runs.jsonl`, judges); the scout's clone lacked them.
- part3: gate-table rows and `empty: no_bugs` -> K1 (item 5); X5 row -> 4a.
- part3b C4-1..C4-5: launch error, spent rounds -> K1 (items 1, 2); "plan V4", "V19", "plan 1а rule 8" -- cited by key; the header now names the plan's archive path (P3K2-13); HP-1c in C4-1 -> 4a; C1-2, C1-5 "no heading" -- already settled: frame section 4 table rows (Grep `^\| C1-[25] ` 2).
- part3b C4-6..C4-15: knowledge.yaml -> K1 (item 4); archived drafts -> P3K2-15..-18 and -36; C4-8 -> P3K2-19 and its frame index twin P3K2-37; C4-14 "`install.py`" beside a Go package -- already settled: frame section 1 (a card's `factory/tools/<x>.py` reads as the Go subcommand `factory <x>`); C4-7 K3 vs its priced run rows -- already settled: K3 bans money keys only "in the factory artifacts copied into the folder" (JSON, JSONL, YAML) and its first clause prices every run row; C4-13 HP-1b -> P3K2-20.
- parts 4, 4-2, 4-3: A5 vs A10 -> K1 (item 6); A11 "`host_adapter.py register --write`" vs A19 "`factory host_adapter register --write`" -- already settled: one command (frame section 1, `factory <tool>` = `<tool>.py`).
- parts 5, 7: A25 -> P3K2-23; overview -> P3K2-24; A27 section 5 -> fork Q2 (ruled (a)); "`repositories` unknown at launch" -- already settled: frame section 6 row "`repositories` key" and 2e define the key.
- part6: F74 -> P3K2-26; A4 not in A26's text -- already settled: part4's A4 stub "merged into A26 (part 6)"; plan records cited by key ("plan v1.10 F17" etc.) stand: the plan's path is the frame header's (P3K2-1); B15 `ideas-lessons` paths -> 4c, fork Q3.
- part8: A30 warn line -> P3K2-32; A30 (d) bar -> P3K2-33; A28 (c) "(a)" -> P3K2-30, -31; A29 (c) "go on without the stand" -- already settled: the option is offered for owner `environment` only, and `stand_unknown` after a cut is owner `factory`, so after a cut it is not offered (one reading); "spec walk A28/A30", "(plan V3)" -- plan records by key, as above; `record_lock_wait_s` -- C3-1's row (A29 L1 cites C3-1); `case_returns_max` -- A29 names it as a data row without its file: seen, not settled here (naming a home would decide one).
- part10: A31 edge "reds, whose leaves hold no `questions` section" -- already settled: the edge reads the record section in `reds`' leaves; K5 puts the craft page `questions.md` in `reds`' craft set (another subject). A37 K4 "R1-R16 and M" -- already settled: rows of the `requirements` seeded set (A37 amends C2-6, the set folder).
### 4e. Small choices closed
- An archived file the card does not restate gets its archive path, never the meaning (C4-9..C4-11, C4-15 tables and passages, the digests, the hooks plan, the architect queue).
- The seam row keeps its place and table form; the seams with a card are named with their cards, so no reader of "phase 6" or "phase 8" loses where they went; phase 6 keeps the other routes.
- P3K2-20, -21 keep the build-order words ("before that code lands", "built after this"): only the "amended later" status is stale.
- The plan header pointers name the archive path (the Lead's note), not "the plan's records".
- P3K2-37 keeps the frame index's `f/` short form of the other rows.
### 4f. Fix round (review findings -> passages)
- finding 1 (blocker) -> P3K2-3: the review's second option taken verbatim (New keeps "phase 6", adds the row form and W-392JGZ); dropping the passage would leave the row form unnamed. Section 1's night/agent-led line rewritten to match.
- finding 2 (blocking) -> P3K2-4: the review's New verbatim; the head now says "carried by phase 3-4 cards, not built".
- finding 3 (blocking) -> P3K2-36 added (C4-15 amends, Old 1 hit in part3b); 4a's C4-15 entry removed; section 1 contradiction (1) updated.
- finding 4 (blocking) -> P3K2-37 added (frame section 4 row C4-8, Old 1 hit in the frame); New as the review prescribes.
- finding 5 (blocking) -> no passage (the review says not to draft it): both paths named in 4c beside the pilot; the owns path as fork Q3 (a write scope is the Lead's call).
- finding 6 (not blocking) -> P3K2-26 New changed; one wording differs from the review: "cut by A26's amends of A36 Delivers" for "withdrawn by ...", since the sentence already ends "withdrawn (the Lead," and the word twice in one clause would read as two withdrawals.
- finding 7 (residual, K1's scope) -> no passage: this dispatch's non-goals keep C4-1's 'once HP-1c lands' for K1's fix round; 4a carries the Old/New, and P3K2-38 is free if the Lead moves it.

## 5. Trail
- Read (r0): CLAUDE.md (context); the dispatch; the brief whole; the digests' section 7 of all ten (and the frame digest whole); the G6 model draft whole; apply2.py whole; refs.py (forms, check, path scan) and refs.json (allow, legacy, path_scan); dispatch.py READER_ROOTS, RECORDS; frame header, 2e heading, sections 5 and 6; part2 header; part2b header, C2-1 head to the statement map, edges line; part3 header, section 1, the C3-8 tail, section 4; part3b header, C4-8, C4-9 tail, C4-10, C4-11, C4-13 deps and K-line; part4-3 A36 and sections 4, 6; part5 section 1 Adds and section 5/6; part6 header, A26 amends and Delivers to REPORT, B15 RULE HOMES line; part7 header, A27 amends, Delivers table, (4), edges; part8 header, A28 (c), A30 (a), (d); part10 header, readers line, A37 head; package-agents.1.md head.
- Read (r1): the review whole; this draft whole; the brief's Rulings; apply2.py whole (start pattern, segment end at `#`, part hint before frame hint); owner-words W-392JGZ (kind `word`, its `open`) and the `open` of W-150 and its sibling (phase 6 of the bug and rerun routes); frame section 4 rows C4-1..C4-15, rows 1.9 and seams; part3 C3-2 `routes.yaml` line; part3b `- owns:` lines (C4-8: `case_ids.py`, `test_case_ids.py`) and the C4-15 amends line; part6 A26's amends of A36 Delivers, the F74 line, B15's two `ideas-lessons` lines; K1 draft P3K1-6 and its C4-15 mentions; check_coverage.py's spec reading; plan.json B15 row.
- Grep (r0, all with the hit or a control in the same run): plan/recon/draft paths over the parts; `forge/(specs|archive)/` paths over the parts; `conductor|F43`; `night` (78 lines); `routes.yaml|route none|agent-led|agent_path`; `phase 6|7|9|10`, `phases? 8`; `amend:`; `A1-A3\d`; `F74`; `HP-1[abc]` and `hook_registration`; `host_launch|probe_state` in part2; `DISAGREEMENT`; `^\| C1-[25] `; `factory <tool>`; `install.py`; C4-7 K3 keys; A28/A29/A30 phrases; `R1-R16`; the Old counts of 2a; the readers counts of 4c.
- Grep (r1): the Olds of P3K2-3, -4, -26, -36, -37 with `-o` (1 each); `W-392JGZ` over the parts (0) and `W-\d+JGZ` in the frame (15, the form's control); `contract card|pathres1|ideas-lessons` in the K1 draft (0); `P3b|contract card` over forge `*.py` (2, unrelated); `case_ids` in part3b; `A36 Delivers` in part6.
- Glob: the archived plan, recon, reviews, drafts, hooks plan, overview; `forge/specs/recon/carry/package-agents*`; `measure/runs/forge-roles/critic/**`; forge/FACTORY.md; the hp1b draft (archived); (r1) `factory/**/*` (2 files), `forge/**/ideas-lessons/*.md` (archive only), `forge/**/20261209-pathres1-path-resolver-draft.md` (archive only).
- similar (another zone, for the Lead): C4-1's 'once HP-1c lands' (K1's fix round, 4a); part6 B15's pilot `package-agents.md` and its `ideas-lessons` lines (records, 4c, fork Q3); the frame's "phases 0-4" title stays true.
