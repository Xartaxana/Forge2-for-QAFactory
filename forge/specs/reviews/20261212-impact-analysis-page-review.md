# Review: impact analysis page spec r0 (t-10148PKP), critic t-10156PKP

Under: forge/specs/20261212-page-specs-lead-rulings.md (R1-R4; F1 (a), F2 (a), F3 (a) by this spec, F4 by R1, F5 (a) this spec's cell, F6 (a)).

## Verdict lines

- overall: blocker -- 6 blocking findings (1-6); failure_class: spec (1-5: the rulings post-date r0 and move work into it), capability (6)
- 1 Scope, nodes, invariants, variety: fit_with_fixes -- owns lack part3 (3); DoD "16 rows" wrong under R1 (4); stale pointer premises (12)
- A page: fit_with_fixes -- example (2) reasons wrongly (6, blocking); two restated rules (8); "depth" clashes with a defined word (9)
- B pairs: fit_with_fixes -- c1 "it found" ambiguous (10); all OLDs once
- C row: blocker -- written in `stages` form, R1 says `read_when` only (1); criterion 2 (7)
- D spec edits: fit -- OLDs once, witness PASS on copies
- E keys: blocker -- `pages` 16 (4); no key for read_when, F3, F5, F6 (1-3); weak `absent_re` (11)
- Readers: fit_with_fixes -- pointer E keys not listed as readers (2); base (12)
- F1: blocker -- R3 needs OLD/NEW pairs; F1 is prose with "..." (5)
- F2: fit -- D texts PASS
- F3: blocker -- r0 gives the edit to t-10139PKP; the ruling gives it to this spec; no text, no key (2)
- F4: fit_with_fixes -- resolved by R1; S2, K4 and C's two-form text go (1)
- F5: blocker -- no cell text, part3 not owned (3)
- F6: fit_with_fixes -- needs a replace-the-numbers step and a key (4)
- S1, S3-S6: fit; S2: fit_with_fixes -- obsolete under R1 (1)
- tests: fit_with_fixes -- the witness keys PASS on the draft's texts and catch every A-D change; they miss F3/F5/F6/read_when (1-4) and several bullets (11)
- one road: fit -- every project reaches the page by the common rule's order (person, practice, default) and "The project's own way"; no exclusion, table row or `not supported`
- factory node: fit -- `project differs:` and `free agent:` answered; the free-agent gap list is concrete
- VARIETY: fit -- the page reads no variety axis; tools are examples (Trace outward, The project's own way); an unknown cost stays unknown
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- two restated rules (8); regression's radius lines stay until the sections spec lands (R1 order, ruled)
- CODE QUALITY: none found: no code in the diff (page text, JSON row, spec edits)
- ratchets: none raised
- class completeness: one-home axis walked over check-selection, regression, requirements, test-design, levels; seams walked in the sibling specs (map-line anchor, plan cell, page count); analogs named in Seam notes
- probe: none -- a spec gate with no builder tree; a consistency run of the spec's witness over a scratch build of A-D instead (Trail)

## Findings

1. C, E, S2, F4 (blocking). R1: the row is written "in the `read_when` form only (never `"stages": []`)". Section C shows `"stages": []` and a two-form note; the pointer's E has `gone` `"stages"`. Replace C's row head with:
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
(the rest unchanged). Replace C's last paragraph from "The line form is t-10139PKP's" with: "The ids are the pointer spec's `actions` rows, in their order; none is added." E: `json.row` gains `"read_when": ["impact", "verify-fix", "hand-regression", "run-regression"]`; craft-pages gains `"gone": ["\"stages\""]`. Drop S2's `stages` clause, K4 and F4 (b).

2. F3, Readers, E (blocking). Ruled F3 (a), "written by this spec (R2)". F3 still says "Owner of the edit: t-10139PKP's next round or its builder". Add to N1, craft-pages.yaml: d-a OLD `"check-selection.md",\n      "read_when": [\n        "impact",\n        "choose-checks"` NEW `"check-selection.md",\n      "read_when": [\n        "choose-checks"`; d-b OLD `"regression.md",\n      "read_when": [\n        "impact",\n        "hand-regression",` NEW `"regression.md",\n      "read_when": [\n        "hand-regression",` (`\n` a newline, the pointer's E form). E: both NEWs `present`, both OLDs `gone`. Readers: the pointer spec asks that "one changing an existing page's `read_when` lists this E key as a reader". Add: "t-10139PKP E keys `check-selection.md ... read_when` and `regression.md ... read_when` -> outdated by d-a, d-b once this lands; that spec has landed and its witness is not re-run." F3's owner line goes.

3. F5, section 1, E (blocking). Ruled "this spec writes the `plan` set cell"; no text exists and part3 is not owned. Add part3 to N1's owns and the edit: OLD `| requirements, check-selection, test-design,` (1 hit in part3, and it survives test-data's tail edit `questions-to-person, stand | G3.1`) NEW `| requirements, impact-analysis, check-selection, test-design,`. E: part3 `present` `"| requirements, impact-analysis, check-selection,"`.

4. E, DoD, F6 (blocking). Under R1, test-case and test-data each add a row before this one: 15 + 2 + 1 = 18. The draft pins `"pages": 16` and DoD "16 rows", so the witness fails at landing. Replace both with 18. F6 (a) needs a step: "re-measure the craft-pages `cost` after the N1 edit and replace only the numbers: nonblank lines (`grep -c .`), bytes (`wc -c`), N in "all N pages'" (18), the pointer's size", as test-doubles does. E: `forge/mechanisms.json` `present` `"all 18 pages'"` if that phrase stands after the pointer's d3.

5. F1 (blocking for the hand-over). R3: the pair goes to t-10151PKP "as an OLD/NEW pair"; F1 quotes with "...". Write it out (each OLD hits once in regression.md today):
- OLD `First read the code change and the story's requirements. Then name the places connected to them that may break, each with how exactly it may suffer from this change.` NEW ``First work out the places this change may break, each with how it may suffer and its evidence, as the `impact-analysis` page says.``
- REMOVE LINE `- Look for places beyond the code search:`; `- Use the defect history:`; `- A change of schema or format names existing data and older clients`.
- OLD SPAN, one line: `- Order the list by risk:` NEW `- Order the list by the risk the impact analysis gave each place.`
- OLD `Say what the search could not see (dynamic calls, routes, a user interface calling a service, code in another language, consumers outside the repository). A tool's own output is evidence for the places, not the list of them, and repeating its sentence is no reason.` NEW `Carry what the impact analysis could not see into the list; repeating a tool's sentence is no reason.`
- OLD `- When you find no place at risk, write "no regression" with the reason, never an empty list.` NEW `- When the impact analysis found no place at risk, write "no regression" with its reason.` (finding 8)
E2 keys as F1 lists, plus `gone` `"never an empty list"`.

6. A Examples, the good statement, place (2) (blocking, capability). "permits 15 to 30 days from expiry on release day get no reminder at all, because the job picks permits exactly 14 days out". Trace: a permit 20 days out on release day passed its 30-day point 10 days earlier, so the old rule already reminded it. In 6 days it is 14 days out and the new rule reminds it again. No permit goes without a reminder; permits 15-30 days out get two. The good example teaches a wrong trace. NEW: `(2) Medium: permits 15 to 30 days from expiry on release day already got the 30-day reminder and get a second one at 14 days; evidence: the job's query picks permits 14 days out and reads no record of a reminder sent; checked by nothing.`

7. C criterion 2 (non-blocking). (a) "against the product now" differs from the page's "against the code or the traffic now". (b) "drawn only from a code search ... is a finding" fires on a narrow change the page allows ("a local change a narrow one. Say which and why"). (c) No criterion judges the free-agent gap "changes outside the code diff". NEW: `"what the search could not see is named; a radius drawn from a code search alone with no word on configuration, flags, data or consumers outside it, a green build taken as its bound, or a map not checked against the code or the traffic now is a finding"`. E key -> `"a map not checked against the code or the traffic now is a finding"`.

8. One home (non-blocking). The page's "An unknown cost stays unknown, never low." restates check-selection's "an unknown consequence stays unknown, never low" (check-selection.md, A hypothesis, impact and depth). NEW: ``An unknown cost is weighed as the `check-selection` page weighs an unknown consequence.``; E key -> "weighs an unknown consequence". The page's "never an empty list" restates regression's last craft line: fixed by finding 5's last pair.

9. A, Rank and choose (non-blocking). "Depth follows the change" uses `depth`, a closed vocabulary on check-selection (critical, normal, low). S3 avoids the `impact` clash for the same reason. NEW opening: `- The breadth of the search follows the change:`.

10. B c1 (non-blocking). "report the important missing or extra behaviour it found": after c1 the referent is unclear. NEW: `- Before a full run, report the important missing or extra behaviour that comparison found and ask ...` (rest as is); the E key follows.

11. E (non-blocking). (a) `absent_re` `[A-Z]+-[0-9]+` misses card ids (A32, C2-1, P20, L16). Add the pointer's `"\\b(A[0-9]+|C[0-9]-[0-9]+|G[0-9]\\.[0-9A-Z]+|P[0-9]+)\\b"` (0 hits on the page and criteria today). (b) Bullets with no key, which a builder could drop with the witness still green: add `present` "map each changed part to the features and flows", "pushes rarely failing tests down", "write what was missed and why into the project's knowledge", "the examples are a start, never a list", "is every key flow the change can reach on the list".

12. Readers, K1 (non-blocking). K1 and the craft-pages readers line cite pointer r0 ("pins `"pages": 15`"). r1 says "Craft-pages keys ... pin no count" and section 1 says "K7 at any count". Restate on r1. Base: the draft was committed at ba01a61a; HEAD 0a5ce526 (no origin/main; branch ccr-4f606c08-4bu8ql). `git diff --stat ba01a61a HEAD` over factory/, mechanisms.json, part2b, part3, part10 is empty, so every OLD stands. Unanswered reader: forge/specs/20261125-forge2-light-factory-spec.md P24 line "determine blast radius and hand over the affected existing regression" -> unchanged (names no page).

## Seam and class notes

- Plan cell seam: forge/specs/20261211-test-doubles-page-spec.md F3 uses the whole `plan` cell as its OLD. After test-data and this spec land (R1 order) it hits 0. Its r2 must anchor on a fragment, as finding 3 does here.
- Count seam: forge/specs/20261211-test-data-page-spec.md pins `"pages": 16`. Under R1 that is 17 (test-case lands first).
- Map-line seam: test-case, api-and-contract and test-doubles insert after the same test-design anchor as d1, which is consistent. Order on the page reverses landing order, which is harmless.
- Received for r2: test-data F5's check-selection pair targets "Shared data:" and "Data and accounts the project's way first". These are disjoint from c1-c3, but its E keys join this spec's check-selection block.
- Two homes until page sections lands (regression's radius lines): ruled by R1 order, named, not reopened.

## Spot-checks

- Every OLD occurs once (Grep `-cF`): c1 span start and end, c2, c3, r1, r2; d1 anchor, the three d2 OLDs, the two d3 OLDs; the 8 F1 fragments in regression.md: each 1. Positive controls `### Ground the change`, `- Two readers of one value:`, `W-220`: 1 each; negative control `zzqq-not-there`: 0.
- Craft judgment: almost every rule carries its reason (because, so, since, or a stated cost). The four criteria judge places, blind spots, key flows and questions. The page has no id, no `forge/`, no `stage` word, ASCII, no CR (witness, plus the pointer regex: 0 hits). Free path (P32, R4): "asked on its own ... goes to the person as it is". A project's form wins ("The project's own way"; common rule). No absent page is named.
- Digest vs page: A7, A8, A10, A12-A14 and A16 are carried faithfully. No page rule contradicts the digest. S5's drops are named.

## Trail

- Read: the draft whole; rulings; recon t-10141PKP; check-selection, regression whole; requirements lines 97-102, 137; pointer r1 sections 1, 2, A d1/d3, E; plan rows 3, 18, 19, 19a, 29, 39; part3 C3-2 table; craft-pages.yaml head and row keys; witness.py; P32; RULES Universality, line on terse text; sibling specs: test-case, test-data, api-and-contract, test-doubles (row placement, map line, plan cell, counts).
- `python3 -I build.py tree` (scratchpad/t-10156PKP-1: A, B, C applied to copies) + `d.py` (D on copies), then `witness.py tree <spec>` -> `PASS`. Control on HEAD: `factory/craft/impact-analysis.md: missing file` ... `still there 'Ground the blast radius'`.
- `rg -i -c` readers pattern less logs: 17 files, the history ones under archive/recon/reviews, live part2b, part3 (C3-5 kept), part10.
- Page 12082 bytes, 2144 words (python over the built page).
