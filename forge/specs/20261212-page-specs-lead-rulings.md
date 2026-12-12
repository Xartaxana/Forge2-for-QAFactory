# Lead's rulings on the page-spec drafts of idea L-415PKP (2026-12-12)

Drafts ruled here (each r0 or its size/heading fix):
- forge/specs/20261211-test-case-page-spec.md (t-10150PKP)
- forge/specs/20261211-test-data-page-spec.md (t-10146PKP)
- forge/specs/20261211-impact-analysis-page-spec.md (t-10148PKP)
- forge/specs/20261211-api-and-contract-page-spec.md (t-10147PKP)
- forge/specs/20261211-test-doubles-page-spec.md (t-10149PKP)
- forge/specs/20261211-page-sections-spec.md (t-10151PKP)

The pointer spec forge/specs/20261211-stage-task-pointer-spec.md (t-10139PKP) is ruled in its own file and gets an r2 for the
owner's words W-521PKP and W-522PKP (below).

## Common rulings

- R1 landing order. The pointer spec lands first (its N1). The page specs land after it, one at a time, in this order:
  test-case, test-data, impact-analysis, api-and-contract, test-doubles, page sections. Each landing writes its
  craft-pages.yaml row in the `read_when` form only (never `"stages": []`), adds its own `actions` rows, writes its own
  stage-set cells in part3 C3-2 against the then-current line, re-counts the page and action counts the pointer's
  witness keys pin, and re-measures the craft-pages `cost` in forge/mechanisms.json. Every fork about landing order or
  counts resolves to this rule.
- R2 content brings its own pointer line. A spec that brings new content adds the action rows and `read_when` ids that
  reach it; the pointer spec is not reopened for them.
- R3 seams. A change to a page that another spec owns is handed to that spec as an OLD/NEW pair and applied in that
  spec's r2, after its critic. No spec writes another spec's page. The pairs handed now are listed under each spec.
- R4 the free path (owner's words W-521PKP, now principle P32 in forge/PRINCIPLES.md). The factory supplies blocks to
  any path the agent builds; a flow is a fixed path of them. The same pointer reaches a free path (pointer r2). So a
  page's actions are worded as tester actions that make sense outside any stage ("prepare test data", not "stage 4
  step 2").

## Per spec

- test-case (t-10150PKP): F1-F4 (a); F5 by R1; F6-F8 (a). Its edit id renamed `p1` stands.
- test-data (t-10146PKP): F1 by R1; F2 (a), this spec writes the four set cells; F3 (a); F4 (a); F5 (a): the pointer
  pairs go to their owners in r2 -- bug.md to t-10151PKP, test-code.md to t-10149PKP, check-selection.md to t-10148PKP;
  F6 (a). Received for its r2: test-doubles F5, the manual-pass mock line pair.
- impact-analysis (t-10148PKP): F1 (a), the regression.md pair goes to t-10151PKP's r2; F2 (a); F3 (a), written by this
  spec (R2); F4 by R1; F5 (a), this spec writes the `plan` set cell; F6 (a). Received for its r2: test-data F5, the
  check-selection pointer pair.
- api-and-contract (t-10147PKP): F1 (a); F2 by R1; F3 (a), this spec writes the `plan` and `tests` cells; F4 (a); F5 (a);
  F6 (a).
- test-doubles (t-10149PKP): F1 by R1; F2 (a); F3 (a), this spec writes the two C3-2 cells; F4 (a), lands after
  api-and-contract (R1 order); F5 (a), the pair goes to t-10146PKP's r2; F6 (a). Received for its r2: test-data F5, the
  test-code pointer pair.
- page sections (t-10151PKP): F1 (b) by R2, this spec adds the `reproduce-report` action and both `read_when` ids;
  F2 (a); F3 (a); F4 (a); F5 by R2, this spec adds `stand` to `run-regression`; F6 (a); F7 (a). Received for its r2:
  impact-analysis F1, the regression.md radius pairs; test-data F5, the bug.md masking pointer pair.

## Next

One critic per spec (blind to the other critics), then one r2 per spec carrying its critic's findings and the pairs
received above, then the builders in the R1 order.
