# Review: impact analysis page spec r0 (t-10148PKP), critic t-10156PKP

Under forge/specs/20261212-page-specs-lead-rulings.md (R1-R4; F1 (a), F2 (a), F3 (a) by this spec, F4 by R1, F5 (a) its cell, F6 (a)).

## Verdict lines

- overall: blocker -- 6 blocking findings (1-6); failure_class: spec (1-5, rulings post-date r0), capability (6)
- 1 Scope, nodes, invariants, variety: fit_with_fixes -- part3 not owned (3); "16 rows" (4); stale pointer premises (12)
- A page: fit_with_fixes -- example (2) traced wrongly (6, blocking); restated rules (8); `depth` clash (9)
- B pairs: fit_with_fixes -- c1 "it found" (10); every OLD once
- C row: blocker -- `stages` form, R1 says `read_when` only (1); criterion 2 (7)
- D spec edits: fit -- OLDs once, witness PASS on copies
- E keys: blocker -- `pages` 16 (4); no key for read_when, F3, F5, F6 (1-3); weak `absent_re` (11)
- Readers: fit_with_fixes -- pointer E keys unlisted (2); base (12)
- F1: blocker -- R3 needs OLD/NEW pairs; F1 is prose with "..." (5)
- F2: fit -- D texts PASS
- F3: blocker -- r0 hands the edit to t-10139PKP; ruled to this spec; no text, no key (2)
- F4: fit_with_fixes -- resolved by R1; S2, K4, C's two-form note go (1)
- F5: blocker -- no cell text, part3 not owned (3)
- F6: fit_with_fixes -- step and key missing (4)
- S1, S3-S6: fit; S2: fit_with_fixes -- obsolete under R1 (1)
- tests: fit_with_fixes -- keys PASS on the draft's texts and catch every A-D change; miss F3/F5/F6/read_when (1-4) and five bullets (11)
- one road: fit -- every project reaches the page by the common rule (person, practice, default) and "The project's own way"; no exclusion
- factory node: fit -- `project differs:` and `free agent:` answered, the gap list concrete
- VARIETY: fit -- the page reads no variety axis; tools are examples; an unknown cost stays unknown
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- two restated rules (8); regression's radius lines stay until page sections lands (ruled R1 order)
- CODE QUALITY: none found: no code in the diff (page text, JSON row, spec edits)
- ratchets: none raised
- class completeness: one-home axis walked over check-selection, regression, requirements, test-design, levels; seams walked in the four sibling specs (map anchor, plan cell, page count); analogs in Seam notes
- probe: none -- spec gate, no builder tree; the spec's witness run over a scratch build of A-D instead (Trail)

## Findings

1. C, E, S2, F4 (blocking). R1: the row "in the `read_when` form only (never `"stages": []`)"; C shows `"stages": []`; the pointer's E has `gone` `"stages"`. C's row head NEW:
```
    {
      "id": "impact-analysis",
      "file": "factory/craft/impact-analysis.md",
      "read_when": [
        "impact",
        "verify-fix",
        "hand-regression",
        "run-regression"
      ],
      "title": "Impact analysis: what a change touches, by what evidence, and what it could break",
      "statements": [],
```
C's paragraph from "The line form is t-10139PKP's" NEW: "The ids are the pointer spec's `actions` rows, in their order; none is added." E: `json.row` gains `"read_when": ["impact", "verify-fix", "hand-regression", "run-regression"]`; craft-pages `"gone": ["\"stages\""]`. Drop S2's `stages` clause, K4, F4 (b).

2. F3, Readers, E (blocking). Ruled "written by this spec (R2)"; F3 says "Owner of the edit: t-10139PKP's next round or its builder". Add to N1: d-a OLD `"check-selection.md",\n      "read_when": [\n        "impact",\n        "choose-checks"` NEW `"check-selection.md",\n      "read_when": [\n        "choose-checks"`; d-b OLD `"regression.md",\n      "read_when": [\n        "impact",\n        "hand-regression",` NEW `"regression.md",\n      "read_when": [\n        "hand-regression",` (`\n` a newline, the pointer E's form). E: NEWs `present`, OLDs `gone`. The pointer spec says "one changing an existing page's `read_when` lists this E key as a reader"; Readers add: "t-10139PKP E keys `check-selection.md ... read_when`, `regression.md ... read_when` -> outdated by d-a, d-b; that spec has landed, its witness is not re-run." F3's owner line goes.

3. F5, section 1, E (blocking). Ruled "this spec writes the `plan` set cell"; no text, part3 not owned. Add part3 to N1's owns; edit OLD `| requirements, check-selection, test-design,` (1 hit; survives test-data's tail edit `questions-to-person, stand | G3.1`) NEW `| requirements, impact-analysis, check-selection, test-design,`. E: part3 `present` `"| requirements, impact-analysis, check-selection,"`.

4. E, DoD, F6 (blocking). R1 lands test-case and test-data first, each adding a row: 15 + 2 + 1 = 18. `"pages": 16` and DoD "16 rows" fail at landing -> 18. F6 (a) step, as test-doubles has: "re-measure the craft-pages `cost` after N1's edit and replace only the numbers: nonblank lines (`grep -c .`), bytes (`wc -c`), N in "all N pages'" (18), the pointer's size". E: `forge/mechanisms.json` `present` `"all 18 pages'"` if the phrase stands after the pointer's d3.

5. F1 (blocking for the hand-over). R3 hands it to t-10151PKP "as an OLD/NEW pair"; F1 quotes with "...". Pairs (each OLD 1 hit in regression.md):
- OLD `First read the code change and the story's requirements. Then name the places connected to them that may break, each with how exactly it may suffer from this change.` NEW ``First work out the places this change may break, each with how it may suffer and its evidence, as the `impact-analysis` page says.``
- REMOVE LINE `- Look for places beyond the code search:`; `- Use the defect history:`; `- A change of schema or format names existing data and older clients`.
- OLD SPAN, one line: `- Order the list by risk:` NEW `- Order the list by the risk the impact analysis gave each place.`
- OLD `Say what the search could not see (dynamic calls, routes, a user interface calling a service, code in another language, consumers outside the repository). A tool's own output is evidence for the places, not the list of them, and repeating its sentence is no reason.` NEW `Carry what the impact analysis could not see into the list; repeating a tool's sentence is no reason.`
- OLD `- When you find no place at risk, write "no regression" with the reason, never an empty list.` NEW `- When the impact analysis found no place at risk, write "no regression" with its reason.` (finding 8)
E2 keys as F1 lists, plus `gone` `"never an empty list"`.

6. A Examples, good statement, place (2) (blocking, capability). "permits 15 to 30 days from expiry on release day get no reminder at all, because the job picks permits exactly 14 days out". Trace: a permit 20 days out on release day passed its 30-day point 10 days before, so it was reminded; in 6 days it is 14 out and is reminded again. No permit misses; 15-30 get two. NEW: `(2) Medium: permits 15 to 30 days from expiry on release day already got the 30-day reminder and get a second one at 14 days; evidence: the job's query picks permits 14 days out and reads no record of a reminder sent; checked by nothing.`

7. C criterion 2 (non-blocking). "against the product now" differs from the page's "against the code or the traffic now". "drawn only from a code search" fires on the narrow change the page allows ("a local change a narrow one"). No criterion judges "changes outside the code diff". NEW: `"what the search could not see is named; a radius drawn from a code search alone with no word on configuration, flags, data or consumers outside it, a green build taken as its bound, or a map not checked against the code or the traffic now is a finding"`; E key -> `"a map not checked against the code or the traffic now is a finding"`.

8. One home (non-blocking). The page's "An unknown cost stays unknown, never low." restates check-selection's "an unknown consequence stays unknown, never low". NEW ``An unknown cost is weighed as the `check-selection` page weighs an unknown consequence.``; E key -> "weighs an unknown consequence". "never an empty list" restates regression: finding 5's last pair.

9. A, Rank and choose (non-blocking). "Depth follows the change": `depth` is check-selection's closed word (critical, normal, low), the clash S3 avoids for `impact`. NEW opening `- The breadth of the search follows the change:`.

10. B c1 (non-blocking). "missing or extra behaviour it found": no referent after c1. NEW `... behaviour that comparison found ...`; the E key follows.

11. E (non-blocking). `absent_re` `[A-Z]+-[0-9]+` misses A32, C2-1, P20, L16: add the pointer's `"\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b"` (0 hits today). Bullets a builder could drop with the witness green: add `present` "map each changed part to the features and flows", "pushes rarely failing tests down", "write what was missed and why into the project's knowledge", "the examples are a start, never a list", "is every key flow the change can reach on the list".

12. Readers, K1 (non-blocking). K1 and the craft-pages reader line cite pointer r0 (`"pages": 15`); r1 "pin[s] no count" ("K7 at any count"): restate. Base: draft at ba01a61a, HEAD 0a5ce526 (no origin/main); `git diff --stat ba01a61a HEAD` over factory/, mechanisms.json, part2b, part3, part10 is empty, so every OLD stands. Unanswered reader: the main spec's P24 line "determine blast radius and hand over the affected existing regression" -> unchanged, names no page.

## Seam and class notes

- forge/specs/20261211-test-doubles-page-spec.md F3 takes the whole `plan` cell as OLD; after test-data and this spec land it hits 0: its r2 anchors on a fragment (as 3).
- forge/specs/20261211-test-data-page-spec.md pins `"pages": 16`; under R1 it is 17.
- The C2-1 map line: test-case, api-and-contract, test-doubles and d1 insert after one anchor, so the four spec lines read in reverse landing order; harmless.
- Received for r2: test-data F5's check-selection pair ("Shared data:", "Data and accounts the project's way first") is disjoint from c1-c3; its keys join this E block.

## Spot-checks

- OLDs (Grep `-cF`): c1 span ends, c2, c3, r1, r2, d1 anchor, three d2, two d3, eight F1 fragments: 1 each. Positive controls `### Ground the change`, `- Two readers of one value:`, `W-220`: 1; negative `zzqq-not-there`: 0.
- Craft: rules carry their reason; criteria judge places, blind spots, key flows, questions; no id, `forge/` or `stage` word, ASCII, no CR (witness and the pointer regex: 0 hits). Free path (P32, R4): "asked on its own ... goes to the person as it is". The project's form wins. No absent page named.
- Digest: A7, A8, A10, A12-A14, A16 carried; no page rule contradicts it; S5's drops named.

## Trail

- Read: the draft, rulings, recon, check-selection, regression whole; requirements 97-102, 137; pointer r1 sections 1, 2, A, E; plan rows 3, 18, 19, 19a, 29, 39; part3 C3-2; craft-pages.yaml; witness.py; P32; RULES Universality; four sibling specs (placement, map line, plan cell, counts).
- scratchpad/t-10156PKP-1 `build.py` (A-C on copies), `d.py` (D on copies), `witness.py tree <spec>` -> `PASS`; control on HEAD -> `factory/craft/impact-analysis.md: missing file` ... `still there 'Ground the blast radius'`.
- `rg -i -c` readers pattern less logs: 17 files; live: part2b, part3 (C3-5 kept), part10.
- Page 12082 bytes, 2144 words.
