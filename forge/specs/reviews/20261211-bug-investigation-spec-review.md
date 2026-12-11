# Plan review: bug investigation spec (critic t-10128PKP)

Spec: forge/specs/20261211-bug-investigation-spec.md (designer t-10126PKP, c1fcf90; Lead rulings F1-F5 (a), F6 (b)). Gate: plan, before any build. Base: HEAD ccfca000; spec, pages, part3 and part6 are unchanged since c1fcf90 (`git diff --stat c1fcf90 HEAD`: worklist and journal only). `base 4b44fcb0 is origin/main: no` (session branch, origin/main an ancestor, 213 ahead).

## Verdict lines

- 1 OLD texts and anchors once: fit -- all 13 page OLDs/anchors hit 1 each (`grep -cF`), the 3 N4 OLDs 1 each; the full spec applied cleanly to copies (scratchpad apply.py, every replace asserted count 1).
- 2 one home per rule: fit_with_fixes -- F7 (two duplicate clauses); test-design "Where bugs hide", bug "Manifestations ... look around", Flaky and Look around: no restated rule (Spot-checks).
- 3 page voice: fit_with_fixes -- F5; ASCII, no CR, no ids or forge refs (witness `absent_re` green on the applied page).
- 4 recon fidelity: fit -- every technique traced to recon section 1/2 (Spot-checks); nothing beyond it but examples.
- 5 acceptance keys: fit_with_fixes -- F3 (one vacuous key); applied pages 0 fails, old pages 50 fails.
- 6 rulings F1-F6 and N4: fit_with_fixes -- F1, F2, F6, F8, F9.
- 7 sizes: fit_with_fixes -- F8 (before-sizes wrong, relative cost unstated).
- one road: fit -- no language, runner or tracker reaches a mechanism: git bisect and nightly builds are examples, "where older versions can be run" is the exit; the project's flaky policy and the common forms rule (craft-pages.yaml `common.rule`) carry project difference.
- factory node: fit -- `project differs:` and `free agent:` present and answered; the log's form has a road (common forms rule, read in every context).
- VARIETY: fit -- walk present; no unknown value blocks or defaults silently (a version that cannot be run -> marked and skipped; runs that do not fit -> said).
- readers: fit_with_fixes -- F1 (red-analysis's own pointers answered for `reds` only), F9 (A26 G3.C line).
- class completeness: walked the K1 class (pointers vs C3-2/A26 sets) over every craft page pointer (grep below) -> F1 adds three pointers this spec creates and three pre-existing analogs for L-412PKP; walked second carriers of the sets N4 edits (`grep "test-code, manual-pass"` over the repo, A26 text) -> F2; walked "start" over factory/craft/*.md -> no further start-variation home.
- probe: none -- plan gate, no code.

Overall: **fit_with_fixes**, 0 blocking findings (all fixes are spec text before the build dispatch).

## Findings

F1 (medium; fix in the spec before build; not blocking). F1 (a) puts red-analysis into `tests` and `explore`, where red-analysis's own pointers dangle: "the bug page says whose" (Root cause), "the bug page says how the search is named" (Look around) -- bug is in neither set -- and "Read the `test-case` page" (Cases found missing) -- test-case is not in `explore` (and has no file yet). The Readers line answers only "bug is in `reds`", and the spec's own ORDER ("no page points to a page its set does not hand") is broken by its own N4. Fix: (a) Readers line, replace "red-analysis 2 (bug page, stays: bug is in `reds`)" with "red-analysis -> bug 2, test-case 1: after N4 also read in `tests` and `explore`, which hand neither bug nor (in `explore`) test-case; both pointers serve drafting and case work done at `reds`; carried by L-412PKP"; (b) the Lead adds these three pointers to L-412PKP (open, `for: lead`); (c) ORDER reads "no pointer this spec adds names a page its set does not hand". Analogs outside the owns for the same node, with files: factory/craft/deep-look.md Outcome "as the manual-pass Outcome says" (`reds`, `explore`); factory/craft/exploration.md "ask through the `questions-to-person` page" (`product`, `explore`); factory/craft/stand.md the same (`product`).

F2 (medium; fix in round, N4 owns the file). part6 A26 STAGE 5 restates the sets c3 edits: "with pages red-analysis, bug, exploration, deep-look; and its `explore` launch with pages exploration, deep-look and the axes)" -- a second carrier, stale since W-505PKP (no test-design) and more so after c3. Fix, add c4: OLD (1 hit) `` with pages red-analysis, bug, exploration, deep-look; and its `explore` launch with pages exploration, deep-look and the axes) `` NEW `` with the pages of its craft set above; and its `explore` launch with the pages of the `explore` row above and the axes) ``; E part6 must_contain "launch with the pages of the `explore` row above".

F3 (low; fix before build). E part3 `must_not_contain` "| manual-pass, exploration, automate, questions-to-person, stand |" is vacuous: the old row reads "..., test-code, manual-pass, ..." (no "| manual-pass"), so the key passes on the old page (my witness on old pages: no FAIL for it). Fix: replace with "test-code, manual-pass, exploration, automate,".

F4 (low; fix before build). a5's example contradicts itself. (i) "payment shows 90.00 where 89.99 is due" and "stores 89.995" fit no price the example names, and "The first try used a price of 99999.99" cannot yield 89.99 due. (ii) The log concludes "So: a saved cart and a discount code together" while the first-bad-step bullet puts the cause in the discount step's rounding, and the log speaks of an "error" where the failure is a wrong amount. Fix: header "(a booking at 99.99 with a discount code of 10%; the requirement: prices are rounded down to whole cents; payment shows 90.00 where 89.99 is due):" (the E key "narrowing a failure down (a booking" changes to match); "stores 89.995" -> "stores 89.991" (99.99 x 0.9 = 89.991); in Worse and ordinary, "The first try used a price of 99999.99; a plain 19.99 with the same code fails too, and the bug gives both." -> "It was first seen on the largest price the form takes, 99999.99; the ordinary 99.99 fails the same way, and the bug gives both."; the log -> `- The log: "1. Changed: no discount code. Expected: 99.99 paid. Saw: 99.99 paid. 2. Changed: the code on a price of 50.00 (45.00 exactly). Expected: 45.00 paid. Saw: 45.00 paid. So: only a discount that leaves part of a cent fails."`

F5 (low; fix before build). The timing example's oracle is "Whether the list must show the booking at once is for the requirements to say" -- the page voice is "the requirements and the other named sources". Fix: "... is for the requirements and the other named sources to say; if they say it must, ...".

F6 (low; Lead's ruling before build). The duty before a breach is handed on widens unannounced: OLD manual-pass "say the worst effect on a person you saw"; a1, b2, b4 "look for its worst effect" (a4: follow the failure further, with more data, into dependent flows). K3 and F3 restate it as "look for the worst effect" as if unchanged -- a restatement that contradicts the OLD text. Fix (recommended): a1 "... cut its steps, repeat it once from a clean start and say the worst effect on a person you saw; the search for a worse one is the analysis's, as below."; b2/b4 "cut it, repeat it, say its worst effect."; E keys follow. Alternative: keep the widening and say so in F3 with its cost to stage 4. The choice is the Lead's.

F7 (low; fix before build). Two duplicate clauses. (i) One change at a time is stated three times on red-analysis after a2 (vary bullet "change one thing", surroundings bullet "one thing at a time", log bullet "Change one thing per run"). Fix: surroundings bullet opens "- Vary what surrounds the failure the same way: the settings ..." (drop ", one thing at a time"). (ii) b5 "; every step left is needed to show it" restates a2's stop rule ("Stop when every step and every part left is needed") on the pointing page, against S8. Fix: b5 ends "... cut down as the `red-analysis` page says."; E bug must_contain "cut down as the `red-analysis` page says."

F8 (low; fix before build; F1 re-confirmation is the Lead's). Section F's before-sizes are wrong; measured (`wc -c`, current pages -> spec applied to copies): red-analysis 14324 -> 20411, manual-pass 8884 -> 8740, deep-look 7869 -> 7789, bug 10464 -> 10434 (spec: 16.6, 11.9, 8.4, 9.9 KB before). F1's cost is stated only absolute ("+22 KB"); relative: the `explore` launch's pages 24823 -> 45234 bytes (+82%), the `tests` pages that exist 79797 -> 100208 (+26%). Fix: replace section F with the measured numbers and add the relatives to F1 (a); the W-510PKP precedent covered test-design (12726 bytes), not a near doubling of `explore`.

F9 (low; answer before build). Unanswered reader: part6 A26 C2-4 line "the critic criteria of `check-selection` and of the `tests` pages: G3.C's questions about assumptions" defines its pages by `tests` membership; after c1 red-analysis is a `tests` page with 0 assumption criteria (craft-pages.yaml; analog: test-design, also 0 after it joined `tests`), and a `tests` critic reading the set's How checked would meet red-analysis's reds criteria. Fix: a Readers line "A26 G3.C line: red-analysis is read in `tests` for narrowing only; its criteria stay `reds` work: unchanged, <why>", or a Lead ruling; test-design goes into the same answer.

## Seam and class notes

- N4 edits are additive and localized; c2 would keep the note's form better placed before its closing ORDER clause (not a finding).
- `reds` already holds red-analysis and bug; craft-pages.yaml `stages` is empty for every row and no stages.yaml is built (`ls factory/data`), so N4 has no code carrier to follow.
- L-412PKP (fields read: state open, for lead) is the F6 (b) exit; F1 adds rows to it.

## Spot-checks

- One home: test-design "Where bugs hide" names design places; a2's surroundings bullet is the follow-up of one failure with its own examples ("records an older version wrote" sits near the migrations item: an example of another use, not a second rule). bug's look-around section records, a4 says how to look; a3's count bullet says how to size the series that Flaky's repair bullet and bug's verify bullet already ask for (S7).
- Recon fidelity: a2 = items 3, 4, 6, 7, 11 and the mistakes list (dirty tree, probes); a3 = item 13 (record/replay included); a4 = items 8, 9 and the lacking list; counts check: 0.95^20 = 0.358, recon "over 1,000 runs", 0.75^20 = 0.003. Beyond the recon only examples (cache, session expiry, counter rollover) and "the first bad version ... not yet the cause", which restates the page's Origin distinction.
- Keys discriminate: witness over the applied copies 0 fails; over the old pages 50 fails, every file failing at least one key; only F3's key passes on both.
- Owner words (forge/owner-words.yaml rows): W-509PKP option (a); W-510PKP confirms the test-design F1-F7 (a).

## Trail

- Read: the spec, the recon, the four pages whole; test-design "Where bugs hide"; RULES Contracts; part3 C3-2 table and note; part6 A26 craft-sets, STAGE 5 and G3.C lines; craft-pages.yaml (`common.rule`, `stages`, criteria); worklist L-411PKP, L-412PKP; owner words W-505PKP, W-508PKP-W-510PKP.
- `grep -cF` each OLD/anchor: 13 page hits, 1 each; part3 `tests` row 1, note 1; part6 `explore` row 1; A26 STAGE 5 OLD (F2) 1. CR and non-ASCII in the four pages: 0 each.
- scratchpad/t-10128PKP-1/apply.py (applies A-C to copies) and witness.py (section E): `new fails 0`; `old fails 50`.
- `grep -ci start factory/craft/*.md`: 11 files with hits (deep-look 7, bug 5); the start-variation grep hit only manual-pass, deep-look and red-analysis lines the spec touches or answers.
- Page-pointer grep over red-analysis, manual-pass, deep-look, bug, exploration, test-code, stand: 15 hits (positive control: the known manual-pass "the bug page says" line hit); plus deep-look "manual-pass Outcome" by its own grep.
- `grep "manual-pass, exploration|test-code, manual-pass"` over the repo less archive: part3 row the only live carrier of `tests`.
- `wc -c`: figures in F8.
