# Review: pass-3 carries r4 draft (t-9967JGZ critic, node L-203HOU, 09.12.2026)

draft: forge/specs/drafts/20261209-carries-r4-draft.md at 36637233 (P4C-1..P4C-19 and the Lead's P4C-20..22, rulings Q1-Q6); scratch tree /tmp/claude-0/s/162320899550/scratchpad/c4-lead-2. Plan gate on spec text.

verdict: blocker -- failure_class: recon (P4C-1's override covers B18 (e) only; the same card still states the dispatch-first road in its amends line, (a) and edges; finding F1)

- (1) Old uniqueness: fit -- 22 of 22 Olds count exactly 1 across all 18 live parts on HEAD, each in its own target part.
- (2) no rule dropped: fit -- the word diff scratch vs HEAD shows only citations, removed stale eval/wait words and B18 (g). P31's removal from part4b's invariant list follows its only toucher (B1's eval) leaving.
- (3) W-ids say what is claimed: fit -- W-438JGZ, W-432JGZ, W-82, W-245, W-210 and D-4 read; each matches its passage.
- (4) closed lines measured: fit_with_fixes -- carry 9, 10 and 15 counts reproduce and so do their controls; carry 10's count line understates (F4, non-blocking).
- (5) P4C-1 one road: blocker -- inside (e) the override is clear, but outside (e) B18 now states two roads (F1).
- (6) class completeness in touched cards/sections: fit_with_fixes -- three cheap siblings in touched files have no passage and no executor (F2), and one residual in A27 has no node (F3).
- one road (Q12): blocker -- this is F1. No language/project branch involved.
- factory node: n/a -- forge spec text only, no factory node added.
- VARIETY: n/a -- no producer/reader of a value changes; (g) adds no unknown-value path.
- probe: none -- plan gate on spec text, no new behaviour to mutate.
- class completeness: walked B18 (amends line, (a)-(g), edges, keys), B21, B15, A25, A27, part4b section 1, part4b-2 sections 5-6, B2 event-list line, B9 status line; eval and "after her yes" greps over all live parts after apply.

## Findings

**F1 (blocking; P4C-1; part9 B18).** (g) says "Where (e) above differs (its ORDER, a refused `check` that leaves a `dispatch` line), D-4 stands". The same card, outside (e), states AS BUILT a road that D-4 and the built code do not have:
- amends line: "fields `owns` and `dod` on `dispatch`" and "Not changed: ... B2's event list (no event added)". Built: `forge/tools/journal.py` `extra_fields` writes role/owns/dod only `if a.event == "prepare"`, and EVENTS ends with `"prepare")  # B14 D-4`. So an event was added, and owns/dod sit on `prepare`.
- (a) DOD MATCH: "`--event dispatch --dod "<cmd>"` stores ... the `dod` of the task's latest builder dispatch". Built `scan()` docstring: "dod: the latest builder prepare's dod". (a) WHEN REQUIRED counts `dispatch` notes only. Built `prep_line` also opens the window on a builder `prepare` with no dispatch ("the hook did not fire -> role unknown -> --run required").
- edges: "`--owns` with 201+ paths -> stored whole ... (the line is written first, B14 rule 1; the Lead returns it)".

So a reader of (a) or the amends line meets the old road, and nothing in the card points them to D-4. That is two roads in one card. Input -> wrong output: a builder reads (a) and passes `--dod` on `journal.py --event dispatch`. Built `extra_fields` drops it. The DoD-match line then reads the prepare's dod, which the card never mentions. Surface: the card's statements of where `owns`/`dod` live. Its neighbours walked: the amends line, (a), (e), edges, K5/K7 and the test rows. The keys and test rows name behaviours (held, run differs) without naming the event, so they need no change.

Fix (the Lead edits P4C-1's New). Old: «Where (e) above differs (its ORDER, a refused `check` that leaves a `dispatch` line), D-4 stands; the rewrite of (e) is D-4's open item.» New: «Where this card differs from D-4, D-4 stands. The preflight line is `prepare` (task id, role, owns, DoD), written by `dispatch.py new` only on success. This covers the amends line (fields `owns` and `dod` on `dispatch`; "no event added"), (a) (the `dod` and the builder window read from `dispatch` lines), (e) (its ORDER; a refused `check` that leaves a `dispatch` line) and the edge that writes the line first. The rewrite of these lines is D-4's open item.» D-4's `open` names only "B18 (e)". Widening it to "B18 amends line, (a), (e) and edges" is the Lead's write through the registry tool, not a hand edit.

**F2 (non-blocking; class of P4C-7..19 and P4C-17..19; touched files).** Section 4a leaves the B9 status line and B2's event-list line uncited because "their Olds would hold « » (B9)". Plain Olds exist. I measured each with `grep -o -F` over all live parts: count 1 each. The draft names the stale plan-copy reader line in part4b-2 section 6 (the section P4C-17..19 edit) only as an analog. The section-6 ruling leaves all three with no executor. The plan now sits at forge/archive/20261125-forge2-light-factory-plan.md (ls), and there is no forge/specs copy. Add these passages:
- P4C-23 part4b, B2 event list. Old: «the owner's yes 25.11 ~21:38» New: «the owner's yes W-82 (25.11 ~21:38)»
- P4C-24 part4b-2, B9 status. Old: «accepted by the owner's word 25.11 ~21:38» New: «accepted by the owner's word W-82 (25.11 ~21:38)»
- P4C-25 part4b-2, section 6 readers. Old: «plan copy under `forge/specs/` (C0-1)» New: «plan copy under `forge/archive/` (C0-1)»

W-82's `asked` is "carry the retro in a light form (question 11)", dated 2026-11-25~21:38, with the words "да переноси ...". These are the same words B9's status quotes. The B10 status (~21:38, "добавь в скилл ...") is another word with no registry hit, so it goes to Q5's scout, not here.

**F3 (non-blocking; residual; part7 A27).** A27 (2) and A27 "project differs" read "Project: MyBooks -- the OWNER'S word" and "project MyBooks by the owner's word". This is the citation class of P4C-3..5 in the same card. The draft says "which one is canonical is the Lead's call" (W-4 vs W-107). The registry answers it: W-107 has `"supersedes": "W-4"`. But W-107's words name both main projects (ao3-wrapper and MyBooks), not MyBooks for the measuring run, so citing it would claim more than the record holds. The section-6 ruling gives this residual no executor. Fix: in the draft's section 6 Q5 ruling, Old: «then one passage set citing the W-ids (its own task).» New: «then one passage set citing the W-ids (its own task, a node the Lead opens with its id; it also carries A27's two "MyBooks -- the owner's word" citations, W-107 superseding W-4 but not naming the run's project).» Scout t-9971JGZ was dispatched under L-203HOU after 36637233 (journal `prepare` line, DoD "every hit of the draft's two class greps has a row"). If it is that node, the Lead names it there.

**F4 (non-blocking; draft section 3, carry 10).** "Grep `W-432JGZ|W-433JGZ` counts part8 1 and part10 1" reads as a whole-set count. Over the live parts, `grep -c -E` gives 7 lines in 6 files: frame 1, part2 1, part3b 1, part4-2 2, part8 1, part10 1. The closure still holds (A30 and A33 L19 read verbatim). Old: «Grep `W-432JGZ|W-433JGZ` counts part8 1 and part10 1.» New: «Grep `W-432JGZ|W-433JGZ` over the live parts counts 7 lines in 6 files, among them part8 1 (A30) and part10 1 (A33 L19).»

**F5 (non-blocking; draft section 6 head).** The forks are in section 4, but the ruling line says "section 3's forks". Old: «Rulings on section 3's forks (decided by the Lead)» New: «Rulings on section 4's forks (decided by the Lead)». The draft also has two "## 6." headings and a title/handoff of "P4C-1..P4C-19" while P4C-22 is the last passage. These are record form only; nothing applies them.

## Seam and class notes
- The fold round 4 brief says the carries draft "touches part3, part4-2, part4b, part6-10, not part2 or part4". It also touches part5 (P4C-6, A25), which is H4 and waits for the apply anyway, so there is no clash. H1 folds C0-4 now. B1's own amends line (part4b) names only `stand: none`, so H1 does not pick up the `eval: boot` that P4C-11 removes.
- D-4's carrier field still names forge/specs/reviews/20261130-architect-queue.md. The file is under forge/archive/reviews (ls), and (g) uses the archive path. The record's stale carrier is a registry analog for the Lead's tool.
- W-245's `open` still says "card B1 ... still states the EVAL". B1 now reads "withdrawn ... (W-245)". This is a stale registry `open` (the Lead's tool).
- The C1-5 half of F117's W-210 text (dispatch_line.py registration, first live launch leaves one row) has no live home either. C1-5 left by 2 (b) (4d271ce, L-209JGZ). Its truth is forge/hooks/dispatch_line.py and forge/tests/test_dispatch_line.py (both exist), the same reasoning as carry 17's Q4 ruling, so this is not a finding.
- Out of the touched cards, B14 rule 1 and the B2 event list differ from D-4 too. They are named in D-4's `open` (executor: Lead), so they have an executor.

## Spot-checks
- Old uniqueness: my script (scratchpad/t-9967JGZ-c1/olds.py) found every Old once, each in its own target part. That positive find is the control.
- Applied tree: only the 6 named parts differ from the forge tree on HEAD. `python -B forge/tools/refs.py check` in the scratch tree: `refs: green`.
- After apply: `B1's eval|B1 eval|boot eval|boot-eval|FORGE_EVAL|eval: boot|after her yes|waits for the owner` over the live parts leaves only B1's and B2's "withdrawn (W-245)" lines and three factory "after her yes at G6.P" (other meaning). part9 `eval` is 1 hit ("evaluated read-only"), down from 3 B1-eval lines on HEAD.
- carry 15: the phrase counts 1 (part10). Control: "an observation is what is seen, not the action" counts 1.
- carry 10: live 0; control over archive/spec-history 2 (part4-3, part8).
- carry 9: `\b[QREN][0-9]+\b` gives part3 41, part4-2 8, part8 1, with control part3b 28. The S-shape gives 0, 0, 14. All as the draft says.
- carry 17: budget.py has `LONG_RUN|4 x hung` 4 and the w211 draft 0. budget.py has `B17 (f)` 4 times. plan.json B17 `in_work`.
- Readers: base 36637233 is origin/main: no. origin/main d19be45e is its ancestor, and the branch carries the folds. The spec parts are unchanged from 36637233 to HEAD 092f625 (diff --name-only: brief, H2 draft, journal). SOURCES.md has 10 lines naming the touched parts: the Lead's re-pin at apply.

## Trail
- Read: c4.hdr; the draft whole; carries file items 1-22, Closed, L-209JGZ; scratch B18 whole; W-282 AMENDED sentence; archived part6 F117 (W-210 paragraphs); A27 (2).
- Records (json load of forge/owner-words.yaml): W-438JGZ, W-432JGZ, W-82, W-245, W-210, D-4, W-81, W-433JGZ, W-179, W-437JGZ, W-4, W-107; dates 19:20/21:22/21:38.
- Code: journal.py EVENTS, prep_line, scan, judge, extra_fields, write; dispatch.py `prepare` hits.
- Commands: word diffs of the 6 parts, HEAD vs scratch; olds.py; the greps and counts above; refs.py check (green); git rev-parse, merge-base, diff --name-only; plan.json state greps.
