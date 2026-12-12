# Review: test doubles page spec r1 (t-10149PKP), critic t-10158PKP

verdict: blocker -- 4 blocking findings; failure_class: spec (the draft predates the rulings R1/R3, which moved its ground)
probe: none -- spec gate, no code or new behaviour to mutate

## Verdict lines

- 1 Scope, nodes, invariants: fit_with_fixes -- N1 owns lack part3 (B1) and api-and-contract.md (B3).
- A page: fit_with_fixes -- craft is sound and sourced; 3 internal contradictions (N1-N3), 2 second homes (N4), 1 dropped sibling rule (N5), 5 bullets with no reason (N7).
- d2 Read-when: blocker -- B2.
- B pairs a1, a2, t1, t2, t3: fit_with_fixes -- OLDs hit once; automate's criterion keeps a moved rule (N6).
- C row: blocker -- `"stages": []` against R1 (B2).
- D d1: fit. D d3: fit.
- E keys: fit_with_fixes -- gaps in N9, B1, B2, B3.
- Readers: fit_with_fixes -- 2 readers missed (B3, N11).
- F1: blocker -- R1 rules it; branch (b) and the `"stages": []` fallback stay in the draft (B2).
- F2 (a): fit. F3 (a): blocker -- B1. F4 (a): fit_with_fixes -- B3. F5 (a): blocker -- B4. F6 (a): fit.
- Small choices: fit_with_fixes -- S3 (B2), S7 (N6). Sizes: fit_with_fixes -- N11.
- one road: fit -- no language, tool or project reaches the page except as an example; the mock base is the project's practice, else one proposal.
- factory node: fit -- `project differs:` and `free agent:` answered with roads for the person's word.
- variety: fit -- unknown base -> one question, never a block or a silent default; axes walked.
- DUPLICATION AND CONSISTENCY: findings N4, N6 (second homes on test-data and automate).
- CODE QUALITY: none found -- no code in the spec; the witness is reused unchanged.
- class completeness: one home per rule walked over factory/craft and the five sibling page specs (grep mock|stub|fake|double|clock|seed|mask|substitut); the same seam (actions id and row shape, set cells, absent-page links) compared with test-data, api-and-contract, impact-analysis, page-sections; leftovers carry executors below.

## Findings

B1 (blocks) F3/section 1. Ruling F3 (a): this spec writes the two C3-2 cells, but part3 is in no node's owns, and the OLDs are today's lines. By R1, test-data, impact-analysis and api-and-contract write the same `plan`/`tests` cells first, so `grep -cF` of either OLD is 0 at this landing: the N1 DoD fails. Fix: add `forge/specs/20261125-forge2-light-factory-spec-part3.md` to N1 owns; the edit reads "in C3-2, insert `test-doubles, ` right after `automate, ` in the `plan` row cell and the `tests` row cell, against the then-current line (R1)"; E part3 `present`: "automate, test-doubles, "; DoD: `grep -cF 'automate, test-doubles, '` = 2.

B2 (blocks) C, d2, F1, S3. R1: "the row in the `read_when` form only (never `"stages": []`)". C shows `"stages": []`; d2 keeps a not-landed branch; F1 (b) and K3 stay live. The row-25 id is left to the builder (S3), so no E key can check it, while the siblings fix theirs in the spec (test-data `make-test-data`, api-and-contract `check-api`, `check-contract`). Fix: C in the read_when form, `"read_when": ["decide-automation", "build-framework", "<id>"]` right after `file`; fix the id in the spec (proposal: `make-doubles`); E craft-pages `present`: `"test-doubles.md\",\n      \"read_when\": [\n        \"decide-automation\",\n        \"build-framework\",\n        \"make-doubles\"\n      ]"` and `"\"id\": \"make-doubles\",\n      \"text\": \"make stubs, mocks or a simulation of an external service\""`; drop d2's "Not landed" branch and F1 (b). Placement "after `build-framework`" puts plan row 25 between rows 14 and 16, against the pointer spec's plan-row order of the table, while test-data appends at the end; one placement rule for all page specs is the Lead's (sibling seam).

B3 (blocks) F4 seam. api-and-contract F4 (a), as ruled, gives this designer one pointer pair on that page; the draft names none (K7 treats the page as absent; Readers miss it). Its page will say "Keeping a team's fakes of another service in line with the real one is test-double work, not covered here." and its E pins that text. Fix: pair OLD `Keeping a team's fakes of another service in line with the real one is test-double work, not covered here.` NEW ``Keeping a team's fakes of another service in line with the real one is on the `test-doubles` page.``; owns add `factory/craft/api-and-contract.md`; E `gone` "is test-double work, not covered here", `present` "is on the `test-doubles` page"; Readers name api-and-contract's E key as a pinned value. If the Lead reads R3 as barring this write, the pair goes to that spec with ORDER after this landing -- the Lead's call.

B4 (blocks) F5 hand-off. The manual-pass pair goes to test-data's r2; test-data lands 2nd, this page 5th (R1). Applied there, manual-pass loses its base and real-side rule and links an absent page for three landings (edge: an absent page is named only as absent). Fix: F5's pair text carries "ORDER: applied in or after the landing of test-doubles"; whether test-data holds it to then or it comes back here is the Lead's.

N1 page, Choose bullet 4. "A mock expects only calls that change something (save, send, pay), never reads" contradicts test-code's kept rule "Assert a call when the call is the requirement (a message sent, a cache hit)" and digest item 2 (a cache hit means no read). Input: a cache check -> the page forbids the one assertion test-code requires. NEW: "A mock expects only calls that change something (save, send, pay), never reads, unless the read itself is the requirement (a cache hit: no read reaches the store)."

N2 page, boundary bullet vs "Only what is outside the product is substituted". "Its own client or adapter" is product code. NEW start: "Substitute at a boundary the project owns: the wire between the product and the service, or, in a check of the code above it, the project's own client or adapter for the third party, the one part of the product a double may stand for; that adapter is itself checked against the real side or the simulated service."

N3 page, base and source rules now cover every kind, so a dummy or a spy in one unit test must sit in a mock base with a vocabulary source, or a question for a base is asked. NEW after "A double outside a base is never written": "This holds for a double of a side outside the product; a dummy, stub or spy one test builds for its own collaborator lives in that test, the project's way, and its answers are the test's input."

N4 one home. test-data's page (lands earlier) holds the generator seed ("print the seed in the run's output, rerun with it") and masking a production capture before it enters the repository. NEW seed bullet: "- Set the seed of the product's randomness through the project's seed hook and print and replay it as the `test-data` page says for generated data; a seed fixed forever can hide what varied ones would find, so say which you chose. Why: a failure that cannot be replayed cannot be narrowed down." Recording: "mask those as the `test-data` page says before the recording is stored". E `present` follow.

N5 dropped rule. impact-analysis S5 dropped "mocks that do not reflect the change give false passes" as this page's zone; no bullet holds it. Add to Keeping honest: "- When the change alters what the product sends to a substituted side or reads from it, the double's answers are brought to the new form from a source before a check on it counts. Why: a double still answering the old form passes a product that the real side would refuse."

N6 automate.md row criterion "each substituted side names a mock under a base and a source" (S7: unchanged) keeps the source rule that moves to criterion 3 here. NEW automate criterion: "each check that substitutes a side names the side and the double, and the mock base beside the place tests go"; E key on craft-pages changes with it.

N7 reasons. Add: base question bullet "Why: a base outlives the story, so its form is the team's to agree."; lowest-level bullet "Why: each extra double is one more thing to keep in step, and fidelity no check reads is code nobody checks."; base check bullet "Why: a broken double turns its checks red or green for a reason that is not the product's."; masking line "Why: the red was the information the check exists for."; manual pass "Why: a person decides on what was real."

N8 closed vocabulary restated in part: "takes its source from the documentation, a contract or a person's word" lists three of six values. NEW: "and names its source like any other answer."

N9 E gaps: criteria 2 and 4 unkeyed (a garbled one passes); a2's blank line unkeyed: automate `absent_re` "\n\n\Z"; the received test-data pair on test-code.md (ruling) has no NEW text or key yet -- r2 writes both (no overlap with t1-t3: separate line, "own data, unique per run").

N10 free path (P32). "the story leans on", "When the story needs a double" and criterion 1 have no referent on a free path: read "the work". "proposed with the place tests go" has no plan there: add "or, with no plan in the work, named in the one question or in the report".

N11 stale premises (non-blocking). K3/F1/friction "t-10139PKP's E pins `"pages": 15`": pointer spec r1 pins no count (its revision line "no count pinned"). Sizes take 15059 from the `cost` row; `wc -c` is 15079. Page measured 13184 bytes (A block), estimate ~11.5 KB. Future readers miss page-sections' test-design pair linking `factory/craft/test-doubles.md`.

## Seam and class notes

- Landing (R1): test-data and api-and-contract land before; B1, B2, B3, B4, N4 follow from that order.
- page-sections lands after and links this page for clock faking; the page's Time section serves it.
- Digest vs page: item 2 resolved by N1; items 5, 6 adapted (K5, K6) soundly; item 9's masking is the scout's inference, kept the safe way.
- Edge own practice: forms default, project policy wins, a policy against testing logic is a question -- held.

## Spot-checks

- Every OLD once in its page, 0 elsewhere in factory/craft: 11 lines below; positive controls `### Mocks` = 1, `an assert on the mock` = 1; negative control `ZZZ-no-such-text` = 0. part3 OLDs 1 and 1; part2b anchor 1.
- A block: 0 bytes > 0x7F; `absent_re` 0 matches; headings in order; every `present` key hits (`checked only on a mock` twice, harmless).
- Global counts today: each moved phrase only in automate/test-code; a1+t1+a2 remove them all.
- Vocabulary file absent today (factory/data holds craft-pages.yaml, secret-patterns.yaml); the cited phrase is automate's, carried verbatim -- not new.
- Base: 809951e4 is an ancestor of HEAD b8c9b69c; `git diff --stat` over factory, part2b, part3, mechanisms.json: empty.

## Trail

Read whole: the spec, rulings, digest, automate.md, test-code.md. Grep/sed: test-data spec (pairs b3-b5, F5, page lines on seed and masking), api-and-contract spec (contracts section, F1-F6), impact-analysis S5 and similar, page-sections pair c4, pointer spec (lines 12, 24, 41, 45, ids), PRINCIPLES P32, part3 C3-1 vocabulary line, craft-pages automate row, mechanisms craft-pages `cost`.
Commands (scratch /tmp/claude-0/s/677096537136/scratchpad/t-10158PKP-1): OLD counts loop output:
```
1 | automate.md | - Use the project's own mock base when it keeps one
1 | automate.md | - When the story needs a mock and none exists
1 | automate.md | - Every answer a mock gives has a named source
1 | automate.md | - Only what is outside the product is substituted, never the
1 | automate.md | A mock with sources:
1 | automate.md | ### Mocks
1 | test-code.md | - Mocks (the project's own mock base first;
1 | test-code.md | Use the real collaborator or a fake before a stub or mock.
1 | test-code.md | uses the project's clock or seed hook, or is computed from t
1 | test-code.md | an assert on the mock
1 | manual-pass.md | - The pass uses the same mocks as the tests: the project's o
0 | automate.md | ZZZ-no-such-text
```
chk.py over the draft: `page bytes 13184 nonascii 0`; `present count 2 'checked only on a mock'`; four `absent_re ... []`. `wc -c factory/data/craft-pages.yaml` 15079; `grep -c .` 329.
