# Review: API and contract page spec r0 (t-10147PKP), critic t-10157PKP

Spec: forge/specs/20261211-api-and-contract-page-spec.md, judged under forge/specs/20261212-page-specs-lead-rulings.md (R1-R4; F1 a, F2 by R1, F3 a with this spec writing the `plan` and `tests` cells, F4-F6 a).

## Verdict

- spec section 1 (scope, nodes, invariants, variety): fit_with_fixes -- no node owns part3 C3-2 (F3 ruling); K1/F2 premise stale (finding 5); no P32 line (finding 9).
- spec section 2 (read-when): fit_with_fixes -- texts sound and stage-free (R4), but no `actions` rows or position (finding 2).
- section A (the page): fit_with_fixes -- findings 6, 7, 8, 10.
- section B b1: fit -- OLD once, NEW keeps the rule by link.
- section B b2: fit_with_fixes -- finding 11.
- section C (row): blocker -- `"stages": []` form against R1 (finding 1); criterion 3 contradicts the page (finding 3); criterion 4 names a style the page lacks (finding 4).
- section D (map line): fit -- anchor once; impact-analysis inserts after the same anchor, adjacency key still holds.
- section E (keys): blocker -- no key for `read_when`, `actions`, C3-2; half the page bullets unpinned (finding 2).
- Readers: fit_with_fixes -- part3 and `actions` readers unanswered; stale base answered here (Spot-checks).
- Small choices S1-S7: fit.
- Sizes: fit_with_fixes -- finding 12.
- F1: fit. F2: fit_with_fixes -- R1 decides; delete (b) and the two-form text (finding 5). F3: blocker -- ruling (a) has no node, pair or key (finding 2). F4: fit_with_fixes -- the reverse link has no executor (seam S4). F5: fit_with_fixes -- finding 11. F6: fit.
- class completeness: one home per rule walked over levels, automate, test-design, test-code, regression, check-selection and the in-flight sibling page texts (test-data, impact-analysis, test-doubles, page sections); four seams below, each with its file.
- one road: fit -- one list for every interface style, styles as examples, tools as examples with a by-hand road.
- factory node: fit -- `project differs:` and `free agent:` answered; each form names its road (practice found, question with reason, by hand).
- VARIETY: fit -- axes 2, 3, 12 held by role; unknown style or no tool: same list, no block, no silent default.
- tests (Q5): fit_with_fixes -- witness over E is the right door; E misses changes (finding 2).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- findings 7, seams S1-S3.
- CODE QUALITY: none found: no code in the diff (page text, data row, spec lines).
- probe: none -- spec gate, no code and no tree named.
- overall: blocker, 3 blocking findings (1, 2, 3); failure_class: spec for 1-2 (rulings R1, R2, F3 postdate r0), capability for 3.

## Findings

1. BLOCKING. spec:159-174 (section C) writes `"stages": []`; R1: "never `\"stages\": []`". A builder following r0 writes a row the pointer's K7 rejects (absent `read_when`). Replacement: row form `"id"`, `"file"`, then `"read_when": ["check-api", "check-contract"],`, then `"title"`, `"statements": []`, `"critic_criteria"`, `"seeded_set": null`; drop the "on a base with t-10139PKP" sentence.

2. BLOCKING. E (spec:186-282) cannot catch: (a) the R1 row form; (b) the two `actions` rows (R2); (c) the C3-2 `plan` and `tests` cells (F3 ruling: this spec writes them, yet no node owns part3); (d) 21 page bullets and examples with no key -- dropping the Limits, Across calls or Error answer bullet passes the witness. Add:
   - N2 owns part3 C3-2 too; pairs against the then-current line (R1), local anchors as test-data's x3: plan OLD `levels, automate,` NEW `levels, automate, api-and-contract,`; tests OLD `test-code, manual-pass` NEW `test-code, api-and-contract, manual-pass` (each `grep -cF` 1 today; re-take if an earlier landing moved them).
   - craft-pages.yaml `present`: `"factory/craft/api-and-contract.md\",\n      \"read_when\": [\n        \"check-api\",\n        \"check-contract\"\n      ],\n      \"title\"`; `"\"id\": \"check-api\",\n      \"text\": \"check an api: its requests, answers and errors\""`; same for `check-contract`; `gone`: `"stages"`.
   - part3 `present`: `levels, automate, api-and-contract`, `test-code, api-and-contract, manual-pass`.
   - page `present` (each counted once in the draft block): `the documented one and the most specific one`, `the body against the published schema`, `one machine-readable shape the project documents`, `the "not authenticated" answer`, `"too many requests"`, `reads back at once through the read operation and the list`, `a validator stricter than its description`, `breaking, unless the project's policy says otherwise`, `a new value of a returned enum`, `how the project versions its interface`, `compare the description before the change with the one after it`, `a deploy waits for that where the project gates on it`, `what it calls downstream is replaced only after the request is parsed and validated`, `contracts fit services inside one organisation`, `a remote procedure call (grpc and the like)`, `a consumer given the same message twice`, `accounts a and b`, `breaking: the two released app versions read`, `45 permits, page size 20`, `` `errors` is empty ``.
   - Section 2: the rows' JSON (`{"id": "check-api", "text": "check an API: its requests, answers and errors"}`, `check-contract` likewise), appended after the last `actions` row at landing (rows 23-24 follow every built row).

3. BLOCKING. spec:169, criterion 3: "a breaking change with no new version, no notice, or no check ... is a finding". Page (spec:98): "one with neither a new version nor a notice is a finding". Input: a breaking change shipped with a deprecation notice and no new version, as the project's road -> the critic files a finding the page allows. Replacement: `each change to an interface others consume is named compatible or breaking with its consumers; a breaking change with neither a new version nor a notice, or with no check against the consumers' contracts where the project keeps them, is a finding`. E key at spec:243 holds unchanged.

4. spec:170, criterion 4 "(a GraphQL response, a batch)": the page names no batch; the critic judges by a rule the performer never read. Replacement `(a GraphQL response)`; E key spec:244 becomes `(a graphql response) is a finding\"\n      ],...`. Fix before merge.

5. spec:44 (K1), spec:301 (F2): "t-10139PKP ... pins \"15 pages, 20 actions\" (K7) and `\"pages\": 15`". Pointer r1 states (its section 1): "no count pinned: c4 NEW drops \"(15 pages, 20 actions)\"". Premise does not reproduce. Replace K1 and F2 by one line: `F2: by R1 -- read_when form only; landing re-counts what the pointer's keys pin then and re-measures the mechanisms.json cost`. Fix before merge (also frees bytes, finding 12).

6. spec:71, the expected-answer bullet has no reason (the only Craft rule bullet without one; witness run in trail). Replacement, appended: `Reason: an expected answer copied from the running service can only agree with it.` Fix before merge.

7. spec:85, Across calls: "reads back changed through another operation than the one that wrote it" restates factory/craft/test-code.md ("read the state through another route (the stored record, another call)"); S7 claims it is linked. Replacement for the last clause: `what an update changed reads back changed, read as the `test-code` page says.` Fix before merge.

8. spec:104, build-to-build comparison: says nothing of what a difference means. P20: "A 'before / now' difference is always highlighted to the person; with no answer it is a GAP". Input: the new build answers `amount` in cents, the old in units, no requirement -> the page lets it pass as "compared". Replacement, after "where both can run": `; each difference is judged against the requirement, and one the requirement does not settle is shown to the person as before and now, never taken as expected; a sameness proves nothing about correctness.` Fix before merge.

9. Edges (spec:41) lack the free path (P32, R4). Replacement line: `free path (P32): the page and its actions name no stage; an agent checking an API on its own path gets the same line of the pointer.` Not blocking.

10. spec:111 "is test-double work, not covered here": correct today (test-doubles lands after, R1); see S4 for the link once it lands. No text change now.

11. b2 (spec:152): "a lower check is missing: add it" is false where the high rung is the lowest that shows the behaviour (levels' own rule: "higher only when nothing lower sees it"). Input: a payment-redirect check fails, no lower rung can see the redirect -> the rule orders an impossible check. Replacement NEW: `... a level with no reason is a finding. When a check at a high rung fails and no lower check fails with it, look for a lower rung that shows the cause; where one does, add the check there, so the next failure points at the cause and not only at the path.` E key spec:229 becomes `a level with no reason is a finding. when a check at a high rung fails and no lower check fails with it, look for a lower rung`. Fix before merge.

12. spec:319 "about 13 KB": the section A block measures 15,534 bytes, 2,670 words (Trail). State it; the page becomes the fifth largest of factory/craft. The spec is 39,691 bytes against the 40,000 draft cap; r2's additions (finding 2) need the bytes freed by finding 5 and a shorter Readers. Not blocking.

## Seam and class notes

- S1 idempotency key, two homes. forge/specs/20261211-page-sections-spec.md, test-design "Concurrent and repeated actions", restates "A retry with the same idempotency key does the work once and answers as the first time"; its E pins `"idempotency key": {"test-design.md": 1, "others": 0}`. R1 lands this page first, so that witness fails: `count 'idempotency key' api-and-contract.md: 1, want 0`. Proposed: t-10151PKP r2 keeps "send the requests ... at once" and links the key rule here; owner the Lead.
- S2 "An older version as the oracle" (same file, test-design) holds the comparison method (masking, intended differences first); this page's spec:104 bullet is its interface case. Proposed: once it lands, the method home is test-design and this bullet keeps only what it proves for consumers plus finding 8; the pair goes to whichever r2 lands second; owner the Lead.
- S3 refusal control, two homes today: factory/craft/test-code.md ("a control that passes without the violated condition") and factory/craft/check-selection.md ("a permission refusal is two Thens ... the same account"); this page links test-code, page sections' "Permission matrix" links check-selection. Same seam ruled two ways; owner the Lead (one home, one link).
- S4 F4 (a) says the test-doubles designer gets a pointer pair on this page; the rulings hand none (api-and-contract "Received": none; test-doubles F4 only its own link). Proposed node: t-10149PKP r2 carries OLD `Keeping a team's fakes of another service in line with the real one is test-double work, not covered here.` NEW `` Keeping a team's fakes of another service in line with the real one is on the `test-doubles` page. ``, and this spec's E key `is test-double work, not covered here` then leaves; owner the Lead.
- Seams named by the spec: levels (b1, b2) additive, one line and one in-line append; part2b one inserted line; mechanisms.json `cost` only. Nothing reordered.

## Spot-checks

- OLDs, `grep -cF` on HEAD: b1 1, b2 1, d1 anchor 1. Positive control: levels H1 1; negative control (b1 with `.` -> `!`) 0.
- Global-count keys today (grep -ciE over factory/craft/*.md): idempotency key, compatible or breaking, consumer contract, paging: 0 everywhere; consumer pacts: levels 1 (b1 removes); same credentials: test-code 1; just below, at and just above: test-design 1. Matches E. In-flight sibling texts: `idempotency key` 3 lines in the page-sections spec (S1), others 0.
- Witness simulation over the section A block: all 22 `present` keys found once; `absent_re` no match on page and row; headings in order; no byte > 0x7F. Rule bullets lacking `Reason:`: spec:71 (finding 6); the three style bullets share the section's reason (fit).
- Digest vs page: RFC 9110 401 header and idempotent methods, Pact consumer/provider rules, AIP-180 list, GraphQL 200-with-errors: carried faithfully; the digest's "delete high-level tests" correctly not carried (K5); messages and events come from no digest section (S3 says so).
- Stale base: base files unchanged between 809951e4 and HEAD (`git diff --stat` empty for factory/, mechanisms.json, part2b, part3); origin/main b4b75cff is an ancestor of HEAD.
- Pointer r1 counts: grep `15 pages|"pages": 15|20 actions` in the pointer spec -> only the line saying c4 drops the count (finding 5).

## Trail

Read whole: the spec; the rulings; recon t-10142PKP; factory/craft/levels.md; td-1/witness.py. In part: pointer spec sections 1, 2, A d1, E action rows; page-sections spec C (test-design sections); test-data x3; test-doubles F3, drift line; impact-analysis F5, d1; PRINCIPLES P20, P27, P31, P32; RULES Universality; part3 C3-2 rows; craft-pages.yaml ids; test-code, test-design, automate, regression, check-selection overlap lines; mechanisms.json cost.
Commands: grep -cF of the three OLDs with controls (outputs above); global-count loop; scratchpad/t-10157PKP-1/chk.py (page 15534 bytes, 79 lines, keys PASS, absent_re empty) and keys.py (21 candidate keys, each 1); grep of sibling specs for count-key collisions; part3 anchor counts (`levels, automate, regression` 1, `test-design, test-code, manual-pass` 1); git diff --stat 809951e4 HEAD (empty).
