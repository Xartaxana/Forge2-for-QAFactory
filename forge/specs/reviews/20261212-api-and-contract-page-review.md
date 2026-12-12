# Review: API and contract page spec r0 (t-10147PKP), critic t-10157PKP

Spec: forge/specs/20261211-api-and-contract-page-spec.md, judged under forge/specs/20261212-page-specs-lead-rulings.md (R1-R4; F1 a, F2 by R1, F3 a with this spec writing the `plan` and `tests` cells, F4-F6 a).

## Verdict

- spec section 1 (scope, nodes, invariants, variety): fit_with_fixes -- no node owns part3 C3-2 (F3 ruling); K1/F2 premise stale (finding 5); no P32 line (finding 9).
- spec section 2 (read-when): fit_with_fixes -- texts sound and stage-free (R4); no `actions` rows or position (finding 2).
- section A (the page): fit_with_fixes -- findings 6, 7, 8.
- section B b1: fit -- OLD once, NEW keeps the rule by link.
- section B b2: fit_with_fixes -- finding 10.
- section C (row): blocker -- findings 1, 3, 4.
- section D (map line): fit -- anchor once; impact-analysis inserts after the same anchor, the adjacency key still holds.
- section E (keys): blocker -- finding 2.
- Readers: fit_with_fixes -- part3 and `actions` readers unanswered; stale base answered in Spot-checks.
- Small choices S1-S7: fit. Sizes: fit_with_fixes -- finding 11.
- F1: fit. F2: fit_with_fixes -- R1 decides; finding 5. F3: blocker -- ruling (a) has no node, pair or key (finding 2). F4: fit_with_fixes -- reverse link has no executor (S4). F5: fit_with_fixes -- finding 10. F6: fit.
- class completeness: one home per rule walked over levels, automate, test-design, test-code, regression, check-selection and the in-flight sibling page texts (test-data, impact-analysis, test-doubles, page sections); seams S1-S4 with files.
- one road: fit -- one list for every interface style, styles and tools as examples, a by-hand road.
- factory node: fit -- `project differs:` and `free agent:` answered, each form with its road.
- VARIETY: fit -- axes 2, 3, 12 held by role; an unknown style or no tool: same list, no block, no silent default.
- tests (Q5): fit_with_fixes -- witness over E is the right door; E misses changes (finding 2).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 7, S1-S3.
- CODE QUALITY: none found: no code in the diff (page text, data row, spec lines).
- probe: none -- spec gate, no code, no tree named.
- overall: blocker, 3 blocking findings (1, 2, 3); failure_class: spec for 1-2 (rulings R1, R2, F3 postdate r0), capability for 3.

## Findings

1. BLOCKING. spec:159-174 (C) writes `"stages": []`; R1: "never `\"stages\": []`". A builder following r0 writes a row the pointer's K7 rejects. Replacement: `"id"`, `"file"`, `"read_when": ["check-api", "check-contract"]`, `"title"`, `"statements": []`, `"critic_criteria"`, `"seeded_set": null`; drop "on a base with t-10139PKP".

2. BLOCKING. E (spec:186-282) cannot catch (a) the R1 row form, (b) the two `actions` rows (R2), (c) the C3-2 cells (F3 ruling; no node owns part3), (d) most page bullets: dropping Limits, Across calls or Error answer passes the witness. Add:
   - N2 owns part3 C3-2; pairs against the then-current line (R1), local anchors as test-data's x3: plan OLD `levels, automate,` NEW `levels, automate, api-and-contract,`; tests OLD `test-code, manual-pass` NEW `test-code, api-and-contract, manual-pass` (each once in part3 today).
   - craft-pages.yaml `present`: `"factory/craft/api-and-contract.md\",\n      \"read_when\": [\n        \"check-api\",\n        \"check-contract\"\n      ],\n      \"title\"`; `"\"id\": \"check-api\",\n      \"text\": \"check an api: its requests, answers and errors\""` and `check-contract` likewise; `gone`: `"stages"`.
   - part3 `present`: `levels, automate, api-and-contract`, `test-code, api-and-contract, manual-pass`.
   - page `present` (each found once in the draft block): `the documented one and the most specific one`, `the body against the published schema`, `one machine-readable shape the project documents`, `the "not authenticated" answer`, `"too many requests"`, `reads back at once through the read operation and the list`, `a validator stricter than its description`, `breaking, unless the project's policy says otherwise`, `a new value of a returned enum`, `how the project versions its interface`, `compare the description before the change with the one after it`, `a deploy waits for that where the project gates on it`, `what it calls downstream is replaced only after the request is parsed and validated`, `contracts fit services inside one organisation`, `a remote procedure call (grpc and the like)`, `a consumer given the same message twice`, `accounts a and b`, `breaking: the two released app versions read`, `45 permits, page size 20`, `` `errors` is empty ``.
   - Section 2: the rows as JSON (`{"id": "check-api", "text": "check an API: its requests, answers and errors"}`, `check-contract` likewise), appended after the last `actions` row at landing.

3. BLOCKING. spec:169, criterion 3: "a breaking change with no new version, no notice, or no check ... is a finding". Page spec:98: "one with neither a new version nor a notice is a finding". Input: a breaking change shipped with a deprecation notice and no new version, the project's road -> the critic files a finding the page allows. Replacement: `each change to an interface others consume is named compatible or breaking with its consumers; a breaking change with neither a new version nor a notice, or with no check against the consumers' contracts where the project keeps them, is a finding` (E key spec:243 holds).

4. spec:170, criterion 4 "(a GraphQL response, a batch)": the page names no batch; the critic would judge by a rule the performer never read. Replacement `(a GraphQL response)`; E key spec:244 starts `(a graphql response) is a finding`. Fix before merge.

5. spec:44 (K1), spec:301 (F2) rest on "t-10139PKP ... pins \"15 pages, 20 actions\" (K7) and `\"pages\": 15`". Pointer r1, section 1: "no count pinned: c4 NEW drops \"(15 pages, 20 actions)\"". Premise does not reproduce. Replace both by: `F2: by R1 -- read_when form only; the landing re-counts what the pointer's keys pin then and re-measures the mechanisms.json cost`. Fix before merge.

6. spec:71, the expected-answer bullet is the only Craft rule with no reason. Append: `Reason: an expected answer copied from the running service can only agree with it.` Fix before merge.

7. spec:85, Across calls: "reads back changed through another operation than the one that wrote it" restates factory/craft/test-code.md ("read the state through another route (the stored record, another call)"); S7 claims a link. Replacement for that clause: ``what an update changed reads back changed, read as the `test-code` page says.`` Fix before merge.

8. spec:104, build-to-build comparison: silent on what a difference means. P20: "A 'before / now' difference is always highlighted to the person; with no answer it is a GAP". Input: the new build answers an amount in cents, the old in units, no requirement -> the page lets it pass as compared. Append after "where both can run": `; each difference is judged against the requirement, and one the requirement does not settle is shown to the person as before and now, never taken as expected; a sameness proves nothing about correctness`. Fix before merge.

9. Edges (spec:41) lack the free path (P32, R4). Add: `free path (P32): the page and its actions name no stage; an agent checking an API on its own path gets the same pointer line.` Not blocking.

10. b2 (spec:152): "a lower check is missing: add it" is false where the high rung is the lowest that shows the behaviour (levels: "higher only when nothing lower sees it"). Input: a payment-redirect check fails and no lower rung can see the redirect -> the rule orders an impossible check. NEW: `... a level with no reason is a finding. When a check at a high rung fails and no lower check fails with it, look for a lower rung that shows the cause; where one does, add the check there, so the next failure points at the cause and not only at the path.` E key spec:229 ends `... fails with it, look for a lower rung`. Fix before merge.

11. spec:319 "about 13 KB": the section A block measures 15,534 bytes (chk.py, Trail); the fifth largest page. The spec is 39,691 bytes against the 40,000 draft cap; finding 2 needs the bytes finding 5 and a shorter Readers free. Not blocking.

## Seam and class notes

- S1 idempotency key, two homes: forge/specs/20261211-page-sections-spec.md, test-design "Concurrent and repeated actions", restates "A retry with the same idempotency key does the work once and answers as the first time" and pins `"idempotency key": {"test-design.md": 1, "others": 0}`. R1 lands this page first, so that witness fails: `count 'idempotency key' api-and-contract.md: 1, want 0`. Proposed: t-10151PKP r2 links the key rule here; owner the Lead.
- S2 the same file's "An older version as the oracle" holds the comparison method; this page's spec:104 bullet is its interface case. Proposed: method home test-design, this bullet keeps what it proves for consumers plus finding 8; the pair goes to whichever r2 lands second; owner the Lead.
- S3 refusal control, two homes: factory/craft/test-code.md ("a control that passes without the violated condition") and factory/craft/check-selection.md ("a permission refusal is two Thens"); this page links test-code, page sections' "Permission matrix" links check-selection. Same seam ruled two ways; owner the Lead.
- S4 F4 (a) promises the test-doubles designer a pointer pair on this page; the rulings hand none. Proposed: t-10149PKP r2 carries OLD `Keeping a team's fakes of another service in line with the real one is test-double work, not covered here.` NEW ``Keeping a team's fakes of another service in line with the real one is on the `test-doubles` page.``; this spec's E key `is test-double work, not covered here` then leaves; owner the Lead.
- Named seams: levels one line and one in-line append, part2b one line, mechanisms.json `cost` only; nothing reordered.

## Spot-checks

- OLDs, `grep -cF` at HEAD: b1 1, b2 1, d1 anchor 1. Positive control: levels H1 1; negative control (b1 with final `.` -> `!`) 0.
- Global-count keys today (grep -ciE, factory/craft/*.md): idempotency key, compatible or breaking, consumer contract, paging 0 everywhere; consumer pacts levels 1; same credentials test-code 1; just below, at and just above test-design 1 -- as E says. In-flight sibling specs: `idempotency key` 3 lines in page sections (S1), others 0.
- Witness simulation on the section A block: 22 `present` keys once each; `absent_re` no match on page and row; headings in order; ASCII only.
- Digest vs page: RFC 9110 401 header and idempotent methods, Pact rules, AIP-180 list, GraphQL 200-with-errors carried faithfully; "delete high-level tests" not carried (K5, right); messages and events have no digest section (S3 says so).
- Stale base: `git diff --stat 809951e4 HEAD` over factory/, mechanisms.json, part2b, part3 empty; origin/main b4b75cff is an ancestor of HEAD.

## Trail

Read whole: the spec, the rulings, recon t-10142PKP, levels.md, td-1/witness.py. In part: pointer spec sections 1, 2, d1, E action rows; page-sections C; test-data x3; test-doubles F3 and drift line; impact-analysis F5, d1; PRINCIPLES P20, P27, P31, P32; RULES Universality; part3 C3-2; craft-pages.yaml ids; overlap lines of test-code, test-design, automate, regression, check-selection; mechanisms.json cost. Scripts: scratchpad/t-10157PKP-1/chk.py (page 15534 bytes, keys found, absent_re empty), keys.py (20 candidate keys, each 1); part3 anchors `levels, automate,` 1, `test-code, manual-pass` 1.
