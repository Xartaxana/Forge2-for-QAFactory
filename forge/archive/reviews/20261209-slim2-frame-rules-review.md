# Review of P2A (slim2 frame, RULES, part 2b, part 3, factory-design) -- critic t-9876JGZ, 09.12.2026

draft: forge/specs/20261209-slim2-frame-rules-draft.md (P2A-1..40, reviewed at 90966148099b; target files unchanged up to 511931d)
source: forge/specs/20261209-slimming-pass-2-rulings.md (L-200HOU; W-419HOU, W-420HOU, D-54HOU, D-55HOU)
gate: plan (docs-only passages); the rulings are not re-judged.

## Verdict lines

- P2A draft: blocker -- 4 blocking findings (1-4 below), each a one-clause fix; failure_class: recon (finding 1), capability (2-4)
- passages: executes its ruling -- P2A-1..7, 10..14, 16..30, 32, 33, 35..40; beyond it -- P2A-15 (finding 4), P2A-31 (finding 5); misses it -- P2A-8 with P2A-9 (finding 2), P2A-34 (finding 3); missing passages -- factory-design (finding 1), part 3 build order (finding 6)
- every Old once at HEAD: fit -- 40 of 40 matched once in their files, also when applied in draft order (no Old consumed by an earlier New)
- conductor left after apply: blocker -- English: exactly the 6 trail lines of section 4; Russian: one live sentence in factory-design (finding 1)
- one road: fit -- free words go to the asking stage's performer at every question, `dead_end` included; every `no_move` goes to one `dead_end` question; `mode: comparison|night` is the mode row's own condition, not an exclusion
- factory node: fit -- `project differs:` and `free agent:` present and answered (n/a package-internal; no, one launch less)
- architecture: fit_with_fixes -- AR-25, AR-17, AR-8, AR-16, AR-29 named and walked; AR-24 touched, not named (finding 7)
- VARIETY: fit -- axis 9 unknown value -> the performer classes it (no block, no silent default); axis 11 over the window -> rows by reference, the role's own `critical` question; axes 1-8, 10, 12, 13 untouched (checked: no passage reads an axis value)
- readers: fit_with_fixes -- anchor, `out-of-seam` and code readers answered (spot-checks); one stale reader in a target file (finding 6); base 90966148 is origin/main: no (origin/main d19be45e is its ancestor; the 5 target files differ from origin/main): apply on the work branch
- RULES section 8 (rule-cut lines): fit_with_fixes -- the one cut the gate reports is in the draft's list; four expected gists are not cuts (finding 8)
- class completeness: the defect classes walked -- a conductor holder found only in English (all five target files searched in Cyrillic, both spellings), a frame contract that contradicts an owner's word at one cause (every `no_move` cause of P2A-8 checked against the options of P2A-9), a rule clause widened past its ruling (P2A-12, 15, 31, 34 walked), a stale reader of the removed seam (`seam` grepped in all five applied copies)
- probe: none -- plan gate, docs-only passages, no new behaviour to mutate

## Findings

1. **factory-design keeps a live conductor sentence** (blocks: yes). forge/specs/reports/factory-design.md::section 1, the paragraph opening "Этапы и маршруты ускоряют обычный проход": «Дирижёр помогает только с препятствием.» Section 4 says "factory-design keep[s] no conductor word": its Grep was `conductor`, English only (the CLAUDE.md one-language case). The file is the factory design every factory worker must read before a card (BOOT). After apply it would still tell builders the conductor exists. Fix: one more passage (P2A-41) for that sentence, New by rulings 1 (b) (the stage's performer settles the obstacle; a dead end asks her one `dead_end` question). The designer writes the words; the Russian stays Russian.

2. **The story cap gets the wrong options** (blocks: yes). P2A-8 adds "the story cap reached (A1; W-419HOU)" to the `no_move` causes. P2A-9 then gives every `dead_end` the options `retry`, `go_on_without`, `stop`. Concrete input: the story reaches 100 % of its cap. The frame offers `retry`, which is one relaunch past the threshold, so a new launch starts past the cap. Rulings 1 (c), D-54HOU (3) and W-420HOU (her "Да согласна" to "no new launch starts, then the question goes to you (raise the cap or stop)") give raise-by-her-number or `stop`. P2C's A1 text says the same (forge/specs/20261209-slim2-part4-7-draft.md, A1 cap passage). The frame is the contract, so it must not contradict the card. Fix: in P2A-9, after the options, add "(at the story cap: raise it by her number, `stop`; A1)". In P2A-8, cite "W-419HOU, W-420HOU": W-420HOU is the owner's word that replaces W-380.

3. **P2A-34 contradicts itself** (blocks: yes). The New reads: "in `mode: comparison|night` a dead end is a stop named in the report; ... a stop that asks nothing, or promising and not doing, is never allowed". Concrete input: a night run hits `no_move`. It is `stopped`, nothing is asked, the debts are named. The same sentence then calls that stop never allowed. P2A-1 has the right form: "a stop that asks nothing and names no debt". Fix: "a stop that neither asks her nor names its debts, or promising and not doing, is never allowed".

4. **P2A-15 widens "provisional" past its ruling** (blocks: yes). The frame's section 3 sentence covers a red cause, a root cause, a grouping of reds, a duplicate verdict, a reason, a critical mark and `holds`. The New adds "(one nobody judged stays provisional, named in the report)" to all of them. Rulings 1 (c) and D-54HOU (4) rule this only for an `other` reason, and P2A-12 already carries it in 2c. Concrete input: a duplicate verdict at a stage with no critic and no stop. The frame would now call it provisional and name it in the report, which is a rule no card holds. Fix: New «critic or person accepts it».

5. **P2A-31 drops "price"** (blocks: no). "the doors as priced options -- everything that lets the work continue, each with its price and its consequences" becomes "the doors as options, each with its consequences". The rulings dropped the conductor, not the price. P22 still says "with the price and the consequences". RULES Text shown to a person still asks for a price per option. So nothing is lost in behaviour, but the clause now says less than its principle. Fix: keep "each with its price and its consequences".

6. **Stale reader of the removed seam** (blocks: no). forge/specs/20261125-forge2-light-factory-spec-part3.md::the build-order bullet "Phase 4:" reads "C4-2 after C4-1's seam is fixed (same launch road)". Elsewhere in the repo "C4-1's seam" names the conductor seam: part3b C4-3 "C4-1's seam refusal and fallback", which P2B-17 cuts. After apply the bullet points at nothing. Fix: one passage, New «C4-2 after C4-1 (same launch road)». Or list it in section 4 as a dated trail with that reason.

7. **AR-24 touched, not named** (blocks: no). AR-24 says "answers verbatim, with executor". The executor of a free answer changes from the conductor to the asking stage's performer (P2A-2, 9, 36). Section 1 does not list AR-24. No reader is starved: the answer still reaches its executor verbatim. Fix: add to section 1 "AR-24: kept; the executor of a free answer is the asking stage's performer (P2A-9)". The applying commit should name it too.

8. **Section 8 lists cut gists the gate will not report** (blocks: no). I applied the 40 passages in a scratch clone and ran `rule_cuts.py --base HEAD~1` (trail). The gate reports exactly one cut: "the seam refuses a question without them once, then falls to its priced fallback with a factory defect". The draft's gist "seam refuses a question" covers it, so `rule-cut: "seam refuses a question" -- W-419HOU` is the one line the commit needs. The other four gists are `paired:`, not cut. Two of them are paired to forge/PRINCIPLES.md P22 (0.77 and 0.97): the stale P22 hides the "standing still" change from the gate. Fix (advisory): also write `rule-reworded: "never the factory standing still" -- "a stop that neither asks her nor names its debts"`, so that the change is on record.

## Questions of the draft

- **Q1** -- (a) stays inside the owner's words once finding 3 is fixed. W-419HOU's asked text, which she accepted, is "a dead end ... becomes a question to her; in night and comparison mode a stop named in the report". A stop that carries her question or names its debts is therefore what she agreed to, and "standing still" reads as a stop with neither. The clause is a rendering of P22, so the owner must be told of the change. That rides the same notice as Q2 (L-201JGZ) and needs no separate ruling. (b) contradicts rulings 1 (b). (c) leaves "the conductor" in RULES, which breaks the dispatch edge.
- **Q2** -- a principle change is needed; a trail is not enough. P3's subject no longer exists. P18 and P25 cite conductor spend and cache. And, measured (finding 8), the stale P22 masks RULES cuts from `rule_cuts.py`. The node exists: L-201JGZ (state field read: `open`, `for: architect`) already lists PRINCIPLES P3/P18/P22/P25 as the owner's carrier for the Architect to word or ask. The draft owes nothing more than its section 5 note, and it must not edit PRINCIPLES.
- **Q3** -- (a) stays inside the rulings for the last-relaunch road: there the performer's last relaunch is the investigation, and the refusal quoted verbatim under a fixed ask is evidence, not the ready text of the question. Residual: for the code-only `no_move` causes (a launch error, a model not available, a state the data lacks) no step investigates before the question, and P22 says "before any question to a person [someone] reads what the code left". That is D-54HOU's design against P22's text, not a draft defect. Proposed: add it to L-201JGZ (owner: architect) as one line beside Q2. The Lead decides; the decision is the Architect's.

## Seam and class notes

- P2A-40 holds only together with P2B-1 (`### C4-1 Launcher, states`; slug `c4-1-launcher-states`). P2A-16's index words "Launcher, states" equal P2B-1's heading. `refs.py` does not check anchors: the clone with P2A alone had no anchor finding. Land P2A-40 and P2B-1 in one commit. P2B-Q1 (the frame index row) is answered by P2A-16.
- P2A-9 lists the `decisions` fields as the rulings do (no "target state"). P2B-27 keeps "target state" in C4-3 DISAGREEMENT, and C4-1's `agent_path` row writes "target state none". Those are P2B's to align; the frame passage is right as drafted.
- Siblings, counted, not fixed:
  - Other three drafts, lines naming `conductor`: part3b 56, part4-7 49, part8-5 24. New texts naming it: 0 of 60, 0 of 52, 0 of 98.
  - Russian «дирижёр/дирижер» under forge/: 98 lines in 18 files (casefold, both spellings; control «фабрик» 871 lines).
  - Live carriers: the plan 53, overview.html 5, reports/20261208-factory-architecture.md 3, board/plan.json 5 (plan titles), 20261208-spec-walk-light-plan.md 1, factory-design 1 (finding 1). The rest are dated records: owner-words 4, recon, reviews, audits.
  - L-201JGZ covers the plan, overview, architecture, PRINCIPLES and SKILL. Not covered: factory-design (this draft), board/plan.json (mirrors the plan) and forge/specs/20261208-spec-walk-light-plan.md (an unapplied plan, rebased by its applier per the rulings).
  - No Russian holder sits in the target parts of P2B, P2C or P2D.

## Spot-checks

- Every Old once: my script counted 40/40 once and applied them in order on copies. Reproduces section 9.
- After apply, Grep -i `conductor` over the five copies finds 6 lines (part 3: 5, frame: 1), equal to section 4. Positive control: the same Grep at HEAD finds 35.
- `out-of-seam`: repo-wide, outside the slim2 drafts, 1 hit (RULES, rewritten by P2A-34).
- `conductor` outside forge/specs and logs: 6 files (refs.json, PRINCIPLES, worklist, owner-words, RULES, SKILL). No code reads it.
- Anchor `c4-1-launcher|conductor-seam`: 1 live hit (factory-design).
- Applied RULES: 0 Cyrillic characters. Control: factory-design has 20271.
- The RULES rewordings P2A-30, 36, 37, 38, 39 equal the rulings' sentences (read).
- W-420HOU, D-54HOU, D-55HOU and W-380 read in full in owner-words. L-201JGZ's state field read.

## Trail

- Read: the draft whole; the rulings whole; owner-words W-380, W-419HOU, D-54HOU, D-55HOU, W-420HOU; PRINCIPLES head, P3, P18, P22, P25; RULES Refusals and doors, Text shown, Contracts, Universality bullets; frame Revisions, section 1 invariants, 2a stage states and the seam paragraph, 2c door, section 3 critic paragraph; part 3 C3-1 kinds, the launches reader, K17, C3-2 edges, F42/F43, gaps; P2B-1, P2B-17, P2B-27; the P2C A1 cap passage; rule_cuts.py head; rule-cuts.json.
- `python -B olds.py` (scratchpad t-9876JGZ-1) -> every P2A-n `count 1`.
- `python -B apply.py` -> `ok`; `grep -c -i conductor out/*` -> part2b 0, part3 5, frame 1, RULES 0, factory-design 0.
- Scratch clone with the copies committed; `python -B forge/tools/rule_cuts.py --root . --base HEAD~1` -> `new: factory/RULES.md::Refusals%20and%20doors cut "the seam refuses a question without them once, then falls to its priced fallback with a factory defect;"` / `cuts: 1 fragments, 0 ids gone, 0 covered` / `exit 1`. Ten `paired:` lines, two of them `~ forge/PRINCIPLES.md::Principles (0.77)` and `(0.97)`.
- The same clone, `refs.py check` -> `refs: red, 1 findings`: the P2D draft's plan key, not P2A.
- `git merge-base --is-ancestor origin/main 9096614` -> true; `git diff --stat origin/main 9096614 -- <5 targets>` -> 5 files changed.
