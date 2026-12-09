# Clean-spec clashes after fold round 3 (Lead brief, 09.12.2026, L-203HOU)

Source: ten scouts' digests of the clean spec, `forge/specs/reviews/20261209-clean-spec-digests.md` (section 7 of each digest lists clashes still in the text). The Architect's message to the Lead of 09.12.2026 14:04 names the clashes that change behaviour. Its text, verbatim:

> Ten scouts' digests of the clean spec are saved verbatim in forge/specs/reviews/20261209-clean-spec-digests.md; section 7 of each lists clashes still in the text. The ones that change behaviour, for a reader pass or a fork to me:
> 1) C4-1: a launch error in live mode is a dead end with the dead_end question in one paragraph and plain `stopped` (door "run the profile step") in the edges.
> 2) C4-1: fix rounds spent -> `to_report`, go on (fix round) vs "rounds spent -> no_move" (after_critic).
> 3) A36 still says the explore launch runs after product; A26 K28 says no explore after product. A26 wins (my reading, used in the description): A36's text follows.
> 4) knowledge.yaml place: C4-14 R8 `<work_root>/knowledge.yaml` vs C4-15 / frame 2g `.light-factory/knowledge.yaml`.
> 5) C3-3 gate table has no rows for G3.5, G4.6, G5.4, G6.4, D4 that the stage rows name; `empty: no_bugs` has no row in the empty-outcome kinds.
> 6) A5 "waivable by her standing word" vs A10 "a stop is waived only by her answer": by D-57 R3 3 an explicit option, never free words; one wording.
> 7) Stale: part headers (2, 2b, 3, 3b) name the plan at its old path as a live pointer; frame section 6 seams call night mode and the agent-led path future; C2-1 K5 amend range "A1-A35 and A37" leaves A36 out; C4-9/10/11/15 cite drafts now under forge/archive; part3 section 4 gap notes still say "conductor"; A26 "F74 status: stage-2 half withdrawn" beside the full stage-2 look.
> 8) Money: part2 "no money figure in any file" vs C2-7/C2-8 writing price per run into measure/runs: by D-59HOU a price in measure/ is the measure side, but C0-4 "keys matching cost|usd|price are dropped before any repo write" contradicts C2-7: needs one sentence.

## Two drafts in parallel (disjoint passages)

| draft | scope |
|---|---|
| K1 behaviour | items 1-6 and 8. Each item: which text is later or holds the owner's or a decision's word (W-, D- ids read in `forge/owner-words.yaml` through `python -B forge/tools/words.py`), then either Old/New passages where one reading is settled by a later text or a decision, or a fork to the Architect with options and a recommendation. Item 3: the Architect's reading (A26 wins) is given; write A36's passages. |
| K2 stale | item 7, plus every other clash in section 7 of the ten digests that the Architect did not list and that a reader pass can settle (a stale pointer, a count, a dead path, a word left from a removed mechanism). A clash that changes behaviour goes to section 3 as a fork for K1's round, never decided. |

A passage of K1 never touches a sentence K2 rewrites: K2 leaves C4-1, A36, A26 K28, C4-14 R8, C4-15, frame 2g, C3-3's gate table, A5, A10, part2's money sentence, C0-4, C2-7, C2-8 to K1 (it lists any stale words it sees there for K1).

## Draft form
- The file is `forge/specs/drafts/20261209-clash-<K1|K2>-draft.md`, at most 40,000 bytes.
- Passages **P3K1-<n>** (K1) or **P3K2-<n>** (K2), `<part>, <card, section>`. Old: «...» New: «...». One Old per passage, byte-exact and unique in its live part.
- Sections: 1 scope and checks (variety walk, factory/RULES.md headings touched, checks altered: expected none); 2 passages; 3 forks (options, what each costs, a recommendation); 4 for the Lead (amended-by lines, shared sentences); 5 trail.
- Applied by the Lead with `python3 /tmp/claude-0/s/162320899550/scratchpad/apply-7/apply2.py <draft> [--write]` (its id pattern takes `P3K1-<n>`, `P3K2-<n>`).

## Rulings (Lead, 09.12.2026)
- K1 Q3 (P18 "(the report)" vs prices in measure/): (a), P18 unchanged -- W-432JGZ (her word, forge scope: spend figures are a metric in forge 2 and may stand in files) with D-59HOU. K1 Q1 (after_critic counter) and Q2 (critic launch failure in live): sent to the Architect.
- K2 Q1 (C2-1 `amend:` range without A36): (b), decided by the Lead -- A36 carries no page rule (`amend:A36` 0 hits), so the range stays and its reason is written beside it (P3K2-8); no check altered. The Architect is told.
- K2 Q2 (A27 section 5 card list): (a), left as is -- a section-5 record; naming C2-6's or A21's change would invent it.
- Seams: K1 and K2 apply together on one scratch tree (34 + 35 passages, refs green), in either draft's order K1 then K2.
- K1 Q1, Q2 (Architect, 09.12 14:22, cross-session message, verbatim): "Q1: (a). After_critic relaunches of an unmet data rule count in F8 `fix_rounds_max`; frame 2a's `refused` row gains the pointer. One counter for everything after the critic; `refusal_relaunch_max` stays the counter of exit refusals before the critic. Keep the two outcomes distinct in the text: critic FINDINGS left when rounds are spent -> `to_report`, work goes on; an unmet DATA rule left when rounds are spent -> `no_move` and the dead_end question. That is what read as a clash in my item 2. Q2: (a). A failed critic launch is the same host launch error with the same door as item 1 settled for a stage launch: one pointer in C4-2, no second road. The designer checks in C4-2's own text how critic.py starts; if the card gives it another start than launch_line, he says so in one line and the pointer names what the card has, not a guess." K2 Q1 (b) confirmed by the Architect (14:24). The Q1/Q2 passages join K1's fix round with the critic's fixes.
- K1 F1 (Architect, 09.12 14:32, verbatim): "K1 F1: (a). A live launch error is `stopped` plus one `dead_end` question; its text carries the error and the door "run the profile step". D-54HOU (2) is the later ruling and "no stop without a question" (D-57HOU R3 4) covers it; C4-13's edge is reworded to point at that question, no A28 edit. "Never another launch" stays true in the sense that code does not relaunch by itself: `retry` in her answer is the one relaunch, after the profile step. Comparison and night: `no_move`, cause host_launch, stopped and named, as the text has. The critic-launch failure (Q2) follows the same road. F2 and F3 as you set them."
- K2 Q3 (attempt 2; B15's owns path forge/specs/recon/ideas-lessons/, now under forge/archive): (a), decided by the Lead -- left as a record of a built card's owns; no passage.
- K1 Q4, Q5 (Architect, 09.12 14:42, verbatim): "Q4: (a). A live story stopped because `launch` reads not PROVED gets the same dead_end question with the door "run the profile step". One road for every live stop on the launch. Q5: (a). `retry` is an answer option of the dead_end form (C4-1 THE DEAD END: retry / go_on_without / stop), not a command. The door she reads names what she does: run the profile step, then answer `retry`. `resume --story` is the command the session runs after her answer (A28 already has "her answer, or resume with words, reopens the target"); it stays in the text as the session's move, never as the person's door. For this stop `go_on_without` is not offered: no rule allows a pass over a launch that cannot start; options are retry and stop." These passages join K1's next fix round with the re-review's fixes, or a Lead-drafted closing round if the re-review is fit.
