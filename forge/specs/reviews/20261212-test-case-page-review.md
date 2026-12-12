# Critic review: test-case page spec r0 (t-10154PKP)

Reviewed: forge/specs/20261211-test-case-page-spec.md (t-10150PKP r0) under the rulings forge/specs/20261212-page-specs-lead-rulings.md (R1-R4; F1-F4, F6-F8 (a), F5 by R1). Base: HEAD 0a5ce526; `git merge-base --is-ancestor origin/main HEAD` exit 0. Spec, index and pointer unchanged since 809951e4 (pointer not landed: 15 `"stages"` rows in the index).

## Verdict lines

- overall: blocker -- 3 blocking findings (1, 2, 3); failure_class: spec
- section 1 scope, nodes, invariants: fit_with_fixes -- N1 lacks forge/mechanisms.json, which R1 needs (1); K4 stale (8)
- section 1 variety walk: fit_with_fixes -- no free-path line (P32, R4) (4)
- project differs / free agent: fit -- every axis answered; retire and update wording per 2, 4
- statement map: fit -- every A32 L6, L15, L16, L23, L24 clause has a page line or an n/a with its owner
- A d1 page: blocker -- example invents expectations (3); update lacks the write bound (2) and the supplied carve-out (5)
- A d2 row: blocker -- `stages` branch dead under R1, `read_when` unpinned (1)
- A d3 read-when: fit -- write-case, write-test, walk-by-hand exist in the pointer's d1; no action row owed (R2)
- B: fit -- no existing page changes, so no OLD text on a page exists to check
- D p1: fit -- anchor hits 1; the pointer's part2b OLDs (c1-c7) do not touch the map lines
- E keys: fit_with_fixes -- witness PASS on a built tree; gaps in 1 and 6
- readers: fit_with_fixes -- mechanisms.json answered but not owned (1); pointer pin stale (8)
- F1 (a): fit -- the digest's tension (a) is answered on the page with its reason
- F2 (a): fit_with_fixes -- "decides at delivery" has no carrier on a free path (4)
- F3 (a): fit
- F4 (a): fit -- cost: a 13,855-byte page on three actions (9)
- F5 by R1: blocker -- (1)
- F6 (a): fit
- F7 (a): fit
- F8 (a): blocker -- the ruled "lands in the project's store only at delivery with her permission" is absent from d1 (2)
- one road (Q12): fit -- the case form takes the common rule's road (person, practice found, default); no per-project branch
- VARIETY: fit_with_fixes -- an unknown form falls to the default, never a block; free path open (4)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- restatements without a link (7)
- CODE QUALITY: none found: no code in the spec (data row and prose)
- probe: none -- plan gate, no builder tree

class completeness: every "as the X page says" claim read at its carrier (check-selection, test-design, test-code, manual-pass, stand, requirements, red-analysis); sibling specs: "Your work at this stage" only here (Grep forge/specs/20261211-*-spec.md), `"stages": []` also in test-data (1) and impact-analysis (2) -- same R1 class, their critics' zone; the example walked against the page's own rules (3).

## Findings

1. **R1 not carried (blocks: yes).** d2 (`"stages": [],` and the F5 (a) conditional), N1 owns, F5, Readers. Under R1 the row is `read_when` only and this landing re-measures the cost in forge/mechanisms.json, which N1 does not own. E's `json` row omits `read_when`, so a row with `"stages": []` passes the witness while the pointer's K7 goes red. Fix: d2 row gets `"read_when": ["write-case", "write-test", "walk-by-hand"],` right after `"file"` (multi-line form), no `stages`; drop the conditional. N1 owns add `forge/mechanisms.json (craft-pages cost re-measured)`. E: yaml `row` adds `"read_when": ["write-case", "write-test", "walk-by-hand"]`; yaml key adds `"gone": ["\"stages\""]`; add `"forge/mechanisms.json": {"present": ["16 pages"]}` (or the form the pointer's re-measure leaves). Section 1 adds: `actions rows: none owed; C3-2 cells: none owed (tests and reds name test-case)`.

2. **Update with no write bound (blocks: yes).** d1 Keeping cases current, bullet 1: "update it rather than add a second beside it". Input: a free agent holding the project's test management tool edits the live case in place. F8 (a) and RULES (Refusals and doors) put it in the store only with her yes. Replace that sentence with: "One found: update it rather than add a second beside it, its id and title kept where they still hold, what changed said; the new version is written with your cases and reaches the project's store only when the person approves the hand-over." E present: "reaches the project's store only when the person approves the hand-over".

3. **Default example invents expectations (blocks: yes).** (a) Step 2 expects "a message that names the limit of 8 (requirement 3)", but requirement 3 reads "A booking holds 1 to 8 seats." -- no message; the "Invented expected result" Good line repeats the invention. (b) Step 1 "no message yet": no source; a product validating on leaving the field fails a correct case. (c) Step 3 "Open My bookings and reload": two actions, the page's own smell. Replace: `Requirement 3: "A booking holds 1 to 8 seats; a larger booking is refused with a message naming the limit."`; `1. Enter the seats value. Expected: the field shows 9.`; `3. Open My bookings. Expected: no booking for "Spring concert".`

4. **P32 / R4 free path (blocks: no).** Stage words with no carrier on a free path: "### Your work at this stage" -> "### Supplied cases, new cases and returns"; "each check of your group marked" -> "each check you are given marked"; "never deleted, and the person decides at delivery" -> "never deleted, and the person decides when the cases are handed over" (E key to match). Section 1 Edges and Variety add: "a free path with no stage -> the same page through write-case, write-test, walk-by-hand; the record and the hand-over are whatever the path keeps (P32)".

5. **Supplied case vs update (blocks: no).** d1 keeps a supplied case "word for word" yet "One found: update it" has no carve-out; red-analysis ("A supplied case is never reworked: add your own beside it") and d2 criterion 2 make that author a finding. Append to finding 2's text: "A supplied case is never reworded: a new case beside it names the supplied one and the departure."

6. **E misses load-bearing lines (blocks: no).** The self-check questions are tests-critic criteria through `common`, yet only "as the critic will" is pinned. Add present: "could someone who did not write the case follow it from its start alone", "is any expected result filled in that no source gives?", "smells: a precondition written as a step", "write concrete values wherever the check fixes them", "one name for one thing", "reuse them instead of copying", "must still be able to fail when its area breaks".

7. **One home per rule (blocks: no).** (a) "Cases one branch apart ... one case with a table of values" restates test-design ("one check with a table of values"): append ", as the `test-design` page says of a check". (b) "A kept case is automated as written ... left for the critic" restates test-code: "A kept case is automated as written, as the `test-code` page says, and never returned again." (pin "the `test-code` page"). (c) "named in both cases, as the `check-selection` page asks": that page asks only the later check to name the earlier; drop the "as" clause. (d) The checklist bullet credits test-design with "each item a question someone can check on its own", which it does not say: "A checklist the project keeps is its case form, followed as the `test-design` page says; each item is a question someone can check on its own. Why: an item that bundles two checks cannot fail alone." (e) Branch example: "an obstacle the stand shows" -> "the start says it was accepted; one that still shows is an obstacle the walker clears, as the `stand` page says".

8. **Stale premises (blocks: no).** K4, Readers and F5 say the pointer pins `"pages": 15`; pointer r1 dropped it ("page specs after N1 (Lead) -> no count pinned"). Replace with "pointer r1 pins no count; R1 orders the landing".

9. **Size, reason, word (blocks: no).** Sizes says about 12 KB; built page 13,855 bytes: write the measure. "A check that supersedes one a live case names" has no reason: add "Why: two live versions of one check drift, and the history shows what was checked before." The page says "for a person", the pointer's case-author assignment "by a person": use "by a person" (the page's one-name rule).

## Seam and class notes

- Pointer seam: index order puts test-case after regression, before test-code (S1); the write-case line reads test-design, test-case. Holds.
- The stand/check-selection double home of the precondition giver is the spec's `similar:` line; this page links both, adds none.

## Spot-checks

- p1 anchor `grep -c` = 1; control `stand (C2-4, F22)` = 1.
- Global-count terms over factory/craft: 0 files; control `walked path|deviation:` 3 files.
- All E present keys occur in the built page (three twice; harmless for `present`).
- part3 C3-2 `tests` and `reds` rows name test-case.
- Carriers: manual-pass start, check-selection walked path, giver, read-back, disagreement: yes; order between checks one-sided (7c); checklist partial (7d); stand masking and case needs: yes; requirements "found at a later stage" concerns source items (tolerable).

## Trail

Read: spec, rulings, recon digest whole; check-selection, test-code, stand whole; Grep in test-design, manual-pass, requirements, red-analysis, automate; pointer spec lines 12-52, E action rows, assignment texts; P32; part2b map; part3 `test-case`; mechanisms.json cost; td-1/witness.py.
Commands (scratch t-10154PKP-1): `python3 -I build.py <repo> root` -> `p1 anchor hits: 1`, `page bytes: 13855 lines: 111 yaml bytes: 15850`; json load -> 16 rows, test-case before test-code; `python3 -I ../td-1/witness.py root <spec>` -> `PASS`, exit 0; `cover.py` -> key counts, unpinned lines (6); merge-base -> exit 0.
