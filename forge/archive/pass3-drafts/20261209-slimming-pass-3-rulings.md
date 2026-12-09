# Slimming pass 3: the clean copy, the archive, the fixes (rulings)

Architect, 09.12.2026. Owner's words: W-422JGZ (continue cleaning), W-423HOU (history out, only the clean copy with the final picture; are all documents needed?), W-424HOU (the plan to the archive whole once nothing of it is lost; one clear current description with diagrams). Work list: L-202JGZ.
Facts: forge/specs/reviews/20261209-consistency-scouts.md (ten scouts) and the reports of scouts t-9894HOU..t-9904HOU (plan coverage, parts 6-10, the small candidates), summarised in sections 4-6 below. Scouts' rows were not re-read by the Architect unless a ruling says `read`. A designer who finds a ruling false against the text returns it as a question, never applies it.
This file is the hand-over. No further draft comes from the Architect.

## 1. The live set and the archive (R1)
Live, kept consistent, read by workers:
- forge/BOOT.md, forge/PRINCIPLES.md, forge/owner-words.yaml, forge/COORDINATOR.md, CLAUDE.md, .claude/agents, factory/RULES.md;
- the factory spec as a clean copy (section 2);
- ONE description of the factory for the owner (section 7);
- forge/worklist.yaml, forge/TESTING.md, data files.
Archive (`forge/archive/`, moved with `git mv`, never edited again, never owed consistency, outside every check of refs.py and words.py except "the path exists"):
- the plan `20261125-forge2-light-factory-plan.md`, whole, after section 5 is applied;
- every applied draft, seams file, brief and rulings file under forge/specs (pass 1, 2 and this file once applied);
- forge/specs/reviews (all), forge/specs/recon (all), forge/specs/reports except what section 7 keeps;
- the overview HTML and reports/factory-design.md once section 7's document exists;
- the history taken out of the spec parts (section 2).
Rule for every reader: a search for a rule runs over the live set; the archive answers only "why", by an id cited from the registry.
Pointers: BOOT's `(plan N)` keys and the BOOT link to factory-design.md are rewritten in the same commit that moves their target: a BOOT line carries its own text and cites a W-id or P-id where one exists, else nothing. Registry `carrier` fields that name the plan are not edited (append-only store); one line at the top of the registry file's home in COORDINATOR names the archive path as where old carriers now live.

## 2. The clean copy of the spec (R2)
(a) History out, first and mechanically, no meaning change: every section named Revision, Trail, Fix round, STATUS; every "fixed at" line; every fork whose option was chosen (the chosen text is already in the card; a fork still open stays, as a question in the card); every "Small choices closed" list whose items the cards already state; inline dated tags inside card text (`t-<n> F<n>`, `(r1)`, `verdict T`, `plan record`). Scouts' estimate, not verified: 19-33 % of parts 6-10 by lines; the Lead's measure: 94.5 KB of sections plus 177 lines. A cited W-id, D-id or P-id stays: it is the reason, not history.
(b) Built cards leave. A card whose code is built and accepted (forge cards of the C0, C1 and B series) goes to the archive: its truth is the code and its tests. The Lead lists which are built by the acceptance records; an unbuilt forge card stays. Reason: W-423HOU asks which documents are needed to build the factory; a spec of built code is maintained twice.
(c) One home per card. An amendment (A-number) that changes a card is folded into that card's text; the amendment text leaves. After the fold a rule stands once (BOOT provision 2). Order: the cards of the first factory build portion first; a card is folded before its code node is dispatched, never after. Each fold is one designer dispatch per card group with one critic pass that checks one thing: every rule of the card and of its amendments stands in the folded text once, and nothing new appeared. An amendment that is itself a whole mechanism (A1, A22, A25, A28, A29, A30 and the like) becomes a card of its own with an id kept.
(d) Header pointers: every `docs/tasks/specs/...` path becomes the live path; line-number references become card ids (CLAUDE.md rule).
Signal of done: the spec's bytes after (a)-(c), by the Lead's same measure, against 1,514,300 today. No target number is set; the number is reported to the owner.

## 3. Fixes in what stays live (R3)
From the findings file, sections 1-4, and from parts 6-10. Each is applied in the card's one home during its fold (2c), or at once where the file is not folded (frame, RULES, PRINCIPLES).
Ruled now:
1. Dead end at the SECOND break (D-56HOU): the frame 2a and every "third break", "3rd cut rung" (A24 edges) follow C4-1.
2. Comparison and night are two different cases, both stand: at a STOP of the route (approve forms) the launching model answers (owner's word of 30.10, plan 1.7); at a DEAD END nothing is asked: stopped, named. C3-3's row, A37's edge and C4-3 are worded so; "waits for the night-mode card" (A24, A25) leaves.
3. The person's word and gates: an explicit answer to a factory question (an option, or the label alone) passes a gate (P13); free words never do (D-54HOU). `stops_waived` (C3-6) and A35's switch count only such an answer. P13's line is not edited; RULES and the description say it this way.
4. A stop with no question is not allowed for a debt the person can settle: A28 (a) "unsettled after 2 follow-ups", F142, A26 "handed place still unanswered" / "A36 r1" end in the dead_end question (live mode) or stopped, named (comparison, night). "stopped ... (the route goes on)" is one or the other: the designer reads A26 and returns which.
5. Leftovers of pass 2 go: "ways owed" (C4-3, A21), `--tried` refusal (A24 K3), A30's warn keys in C4-12, drift signs, the group split, shared probe runs (plan-side ones go with the archive), "orchestrator" in RULES "Refusals and doors".
6. Frame: 2d says the truth ("one form, `dead_end`, is filled by code"); D3 excludes dead_end's text; the `person_words` finding row is named in 2a; the card count in 8 is dropped; `questions` and `decisions` writers named.
7. Card-internal clashes, the key table wins over the prose: C3-6 (`who_answers`, `doc_language`, `work_root`); C3-2 and C3-3 on G2.P (frame: critical only, no stop row); C4-3 DISAGREEMENT follows Delivers; A2 F71 (a) follows A10 r3 M6; C2-2 (10) follows the frame (the performer revises); C2-8 names its caller of note_launch; C2-3's "root question" is a `critical` question and its K6 names the `permissions` section; part7 F125 follows C3-3 (three rows); part10 `severities.yaml` is not created; part9 B17's deadlines are made one set; part8 gate-row counts are dropped (the budget row is the carrier).
8. Probe and product code: the owner's word of 25.11 (the probe does not touch application code) wins; "product code or stub" in C4-2 and part4-2 becomes "a stub or a substituted value, never product code". `read`: not by the Architect; the designer confirms the word in the registry (W-id) before the edit and returns if absent.
9. Against the light ideas, cut: the overview's "40 lines" and mandatory-section rules (go with the overview); C2-1 K3 exit 1 on a missing page section becomes a warning line; C2-2 (8), (9) become examples, not counts; A34 L3 "in one line" leaves; A35 L17 `cut where:` leaves; RULES "capped per file" leaves.
10. Refusals of a move, each becomes a check at stage exit or leaves: C4-3 (fewer than two options; a notice with an option; a batch over questions_max: the batch cap stays as the count asked, the rest waits, nothing refused); frame 2c `when: at ask`; A7 K2 and A9 `record.py add` refusals (as A4 withdrew its own); A25 K5 third rewrite (becomes the dead_end road). Kept as record form, not moves: a write that would break the record's shape (A32, A33, A37 K8), a secret write, an outward write.
11. "One for all" lines in "project differs" (C4-1 route order, C4-2 critic gates, C4-3 question forms) are reworded: these are data rows the person's word changes; a project practice does not change them silently. Not a cut.
12. Stops for the person: the five of BOOT stand. Questions that are the owner's words and stay, each asked as a `critical` question or shown at the nearest stop, never a sixth stop: a significant scope mismatch (W-216); a late requirement confirmed by the person (her word of 25.11, section 5). "Under half implemented -> a question" leaves with the plan (covered by W-216).
13. Pointers to nothing (findings section 4 and parts 6-10): fixed or removed in the fold; `tools/owns_readers.py` lines leave (no such tool).
14. Forge-side numbers (part4b B1, F82, B13; part9 B17 "six keys"): the data file is the truth; with 2 (b) these cards leave.

## 4. The small candidates of pass 2 (L-202JGZ)
Facts: scout t-9904HOU. Cut = the code and its field leave; the rule in words stays where one exists.
| card | thing | ruling | reason |
|---|---|---|---|
| C3-2 | `start_load_bytes` | keep | a measure the agent cannot take of itself; feeds the budget row; W-353 |
| C3-3 | `--doc-presence` | keep | half of gate D1 |
| C3-3 | `who_acts` on red causes (11 rows) | cut | no reader; the cause's words name who acts |
| C3-4 | `touched` | keep | read before an outward publication |
| C3-4 | `--copies` | cut | byte copies of every file for a root with no VCS; there the check prints unknown, named in the report |
| C3-4 | the fold over 50 files | cut | hides what it lists; the list is printed as it is |
| C3-5 | per-group manual-pass files | keep | W-415JGZ, W-417JGZ |
| C3-5 | default form skeletons | bundle | the skeleton is an example on the craft page, not a thing code prints; W-353, W-314 |
| C3-5 | `sha256`, `form` on a document's delivery row | cut | no reader; D1 hashes the file itself |
| C3-6 | rank person/found | keep | the person's word over a found practice, two words |
| C3-6 | `applies`, `--supersedes` checks | keep | a typo silently hides an instruction: help the agent cannot give itself |
| C3-6 | `link: unresolved` | cut | the agent opens the link and says it is missing |
| C4-4 | `evidence.py attach` | cut | the gate does not count it; the reason closes the obligation; the evidence tool itself stays (W-353) |
| C4-4 | `test_timeout_s` | keep | no wait without a cap |
| C4-9 | `mark.json` | cut | pack takes everything, or `--since <date>` the person gives; no state file |
| C4-9 | transcripts by signals | keep | the owner's word of 30.10 (collector) |
| C4-9 | archive parts | cut | the packer's own cap; one file |
| C4-9 | `floor_unproven` rows | keep | the person learns what was not proven |

## 5. Nothing of the plan is lost (W-424HOU condition)
Seven scouts checked about 510 items of the plan against the live set (counts are the scouts' own, partly sampled: kinds (a) and (c) of lines 1962-2841 and the section 5 catalog were sampled only). Rules: nearly all found in the spec, BOOT, COORDINATOR or CLAUDE.md. Not found, to carry BEFORE the plan moves:
Rules, into the named home:
1. Bug origin field: introduced by this change / was there before / already registered / cannot be established (the plan's bug item 26) -> the bug form's card.
2. "Did not have time", "not my part", "it is obvious" are not reasons (1a rule 6) -> the reasons rule, frame 2c.
3. An observation is what is seen, not the action: "visible", "header", "address", "first record", "response 200" alone are not expected results (1v) -> the page of the plan/cases craft.
4. An edited understanding is delivered again as one whole document without change marks and approved again (1v) -> G1.5's card.
5. Success wording of 7.2: "no false bug" and "one delivery verdict" -> BOOT yardstick line, if the size row allows; else the description.
6. Two runs before a release give one delivery verdict and one bug set (W-30) -> stays an owner's word; the description names it; no card (phase later).
7. Before the first push of the measure folder: one question to the owner listing files not written by her (F88) -> COORDINATOR, outward writes.
8. `automation.selection` key (decision 10.11, not built) and accessibility/performance craft (phases 13-14) -> two work-list rows, state open, not lost, not built now.
9. The list of discarded old-factory items, "any can be returned" -> lives in recon (archive); one registry line says where.
Owner's verbatim words: about 100 quotes stand only in the plan (the registry was started later). The plan stays readable in the archive, so none is destroyed. Those that carry a rule still acting get a registry record (kind word, carrier: the archived plan and its heading): the Lead dispatches one scout to list them from the scouts' NOT FOUND rows (t-9894HOU, t-9895HOU, t-9896HOU, t-9898HOU, t-9899HOU, t-9900HOU) and enters only rule-bearing ones (estimate: 15-25); action words ("push", "yes, overwrite") are not entered.
Differences where the live carrier is right and the plan stale: budgets numbers, P7 (W-399JGZ), dashboard content (owner answered), gate rows 50.
Then: `git mv` of the plan, BOOT keys rewritten (section 1).

## 6. For the owner (asked in chat, not ruled here)
- P1's "does not stop the factory" beside `stopped`: proposed reading, independent work goes on and a dead end is a question; her wording if she wants the line changed.
- P24 "never runs regression itself" beside factory-design's "on a direct request runs it": which stands.

## 7. One description for the owner (W-424HOU)
One Markdown file, Russian, with Mermaid diagrams (the stage flow with gates and stops; what happens at a refusal, a cut and a dead end; who writes which part of the story record; the repository map: live set and archive). Written by the Architect from the CLEAN spec, after 2 (a) and section 3 are applied, so that it does not age on the day it is written; rewritten, not amended, when the spec changes a diagram. It replaces reports/20261208-factory-architecture.md, the overview HTML and factory-design.md; BOOT links to it. Its numbers each name their carrier or are not written.

## 8. Order
1. Lead: 2 (a) history out (mechanical; one critic pass on "no card sentence changed"), 2 (d), the list of built cards for 2 (b).
2. Lead: section 5 carries, the registry scout, then the plan and the rest of section 1 to the archive, BOOT pointers.
3. Designers: sections 3 and 4 by part, applied; then 2 (c) folds in build order.
4. Architect: section 7's document after step 3's first apply.
Factory code nodes wait for steps 1-3 of the cards they build, not for every fold.
