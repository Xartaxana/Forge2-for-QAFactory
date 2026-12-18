# Plan review: spec 20261218-autotest-request (L-502LOQ), task t-10430LOQ

Critic, 18.12.2026. Subject: forge/specs/20261218-autotest-request-spec.md at 240a985b.

## Verdict lines

- plan: blocker -- two spec fixes block the build (F1, F2): the tie sentence keeps the old meaning, and one DoD item checks nothing. Both are small spec edits. failure_class: spec.
- meaning text (Q1): fit_with_fixes -- universal; product-test and mixed requests stay true; the two-clause form leaves gaps (F3); the T1 message differs from the field text (F6).
- siblings (Q2): fit_with_fixes -- the list misses carriers of the same meaning under another wording (F4).
- DoD and owns (Q3): blocker -- see F2; golden.json has no regeneration path; the expected-value comment is outside owns (F5).
- tie sentence (Q4): blocker -- F1.
- one road: fit -- one meaning, still read by the planner, and the T1 gate unchanged; no project or language branch.
- factory node: fit -- `project differs:` the text names no product, screen or defect; `free agent:` a free agent writing an autotest would not take a deep product look either, which is what W-633LOQ asks.
- VARIETY: fit -- an unknown or absent field still returns T1's message to the planner (gates.go testingProblems, `!p.TestsProductOK`). Nothing blocks, nothing defaults silently.
- probe: none -- plan gate, no new behaviour in a tree.
- class completeness: I walked the meaning carriers (field line, tie sentence, T1 message, code comments, data-row message, mechanisms rows, K18 columns, golden wants, test pins) and the request classes (autotest only, product test, mixed, test-code review, test selection).

## Findings

**F1 (blocks the build). The tie sentence restates the old meaning and contradicts the new one.** Carrier: factory/data/assignments.yaml row free_plan (the single text line), quote: "A request that asks to test or check a product (`tests_product` true) always has the page `%(test_page)s` in two places, whatever else you choose". In plain words, a request to write an autotest does "ask to test a product". The new field text admits this itself: "even though those tests run the product". So a planner that answers `false` still reads a sentence saying that a request that tests a product *always* has deep-look, with the executor and in a checker group. The gate stops requiring the page, but the planner is still told to add it. That is the behaviour W-633LOQ («Не нужно») rejects; its `open` reads "does not make the deep-look page required". The spec's §2 reason ("its parenthesis already points at the field") does not fix the problem, because the sentence's subject is a second statement of the meaning in the old words. Fix: make the field the only carrier of the meaning, e.g. "A plan that answers `tests_product` true always has the page `%(test_page)s` in two places, ...". Alternatively, reuse the new words: "A request that asks to test or check how a product behaves (`tests_product` true) ...". Then add this sentence to §2 and to the DoD. golden.json changes in the same three places (F5).

**F2 (blocks the build). The DoD item "`git diff` of assignments.yaml touches only the field line" checks nothing.** Carrier: factory/data/assignments.yaml. The whole free_plan text is one YAML line (line 84 at 240a985b; `grep -n '"text"'` shows the row starts and ends there). Any edit anywhere in the planner text shows as that one line changed. Fix: replace the item with a byte check. The new text must equal the old text with exactly the named substrings replaced: the field phrase, plus the tie phrase if F1 is taken. Each old substring occurs once in the row: I counted 1 for "does the request ask to test or check a product" and 1 for "asks to test or check a product (`tests_product` true)". A builder can show this with `git diff --word-diff`, or with a two-line Python check whose output goes in the hand-back.

**F3 (fix in the spec before build). The new field text has two clauses and leaves gaps.** Carrier: spec §2 item 1 and the §3 table. The old text was a total yes/no question. The new one says "true when A; false when B". Row "review our autotests for gaps" expects false, but reviewing is neither "write" nor "fix", and it is not "check how a product behaves", so neither clause fits. "Refactor / migrate / speed up the autotest suite" and c6 ("which regression tests to run", false in measure/runs/20261217-plan-test-field/notes.md) fall in the same gap. The planner then guesses, and a guess of `true` brings back the needless deep-look. Fix: make it total, with the exception named: `<true or false: true when the request asks to test or check how a product behaves, otherwise false; a request only to write or fix automated tests is false, even though those tests run the product>`. The error direction stays right. Every product-behaviour request is still caught by the first clause, so "only" still decides the mixed rows (table rows 4 and 5 stay true).

**F4 (fix before merge). The sibling list misses carriers of the same meaning under other wordings.** Grep `tests? a product|test or check|testing request|calls testing` over factory/ and forge/ (specs excluded). The same grep found the spec's known carriers in assignments.yaml and golden.json, so it works as a positive control. It also hits:
- factory/tools/free/gates.go:50 and :259, comments: "the planner's answer whether the request tests a product". The file is already in owns; reword to "the planner's `tests_product` answer (meaning in free_plan)".
- factory/tools/rows/free_stages.go:19 and :61. :61 is a returned message: "the craft page a plan holds when the request tests a product". Add the file to owns, or add a `no edit: <why>` line. I suggest "when the plan answers `tests_product` true".
- forge/mechanisms.json, row factory/data/free-stages.yaml ("when the request tests a product") and row gate:T1 ("so a request to test a product is not checked without that look"). The spec's "no edit" covers only the phrase "answers tests_product true". The closing clause now also reads as covering autotest requests. Add a short edit, or a no-edit line that says why.
- forge/calibration.md K18 column 3: "a free request the planner calls testing ... a testing request answered `false` is the leak". The spec's §4 edit names only the detector column; "testing request" in column 3 needs the same narrowing.
- Not siblings (checked): factory/data/craft-pages.yaml:23 and register-claude-code.golden:19 ("A new testing request of hers" means a QA request in general); factory/data/gate-rules.yaml T1 (no meaning text); the stub plans and gates_test.go (values, and a pinned prefix "`tests_product` must be true or false" that survives the new message); forge/worklist.yaml L-497LOQ and the 20261217 specs and reviews (history; no edit is right).

**F5 (fix before merge). golden.json has no regeneration path, and its expected-value comment will be wrong.** Carrier: factory/tools/rows/brief_test.go:25-29. It says golden.json was "written by a one-off script and not kept", and "the free_plan cases are the mock's text with W-630LOQ's two edits (spec 20261217-plan-test-field)". No regeneration tool exists: I grepped factory/tools/rows and forge/tools for golden/-update and found only ratchets. So "regenerate" in spec §4 is not an available road. Fix: (a) say "edit": the three `want` strings of the free_plan cases (golden.json:171, :228, :278) get the same byte replacement as the YAML. The new text has no quote, backslash or `%`, so a plain substring replace is safe in the JSON escape. (b) Add factory/tools/rows/brief_test.go to owns, and extend the comment with "and L-502LOQ's edit (spec 20261218-autotest-request)", so the source of the expected value stays true.

**F6 (non-blocking). The two carriers do not say the same.** Carrier: spec §2 line "two carriers that must say the same", against item 2. The T1 message drops "even though those tests run the product". A planner sent back by T1 re-answers from the shorter text. Fix: use the identical text in both carriers (with F3's totalised wording), or state that the message is a deliberate shortening.

**F7 (non-blocking, after-merge check). The behaviour-check inputs are not all on file.** c1, c3, c5 and w7 are in measure/free-path/route-set/set.json. bugtest1 appears only in measure/runs/20261218-whole-scope/notes.md, truncated with "...". c2b has the same text as set.json's c2. Fix: name the carrier of bugtest1's full request, or call c2b "c2", and add c6 as a `false` control.

## Seam and class notes

- The gate code path does not change (testingProblems keeps its switch). The 19-21 messages other than the absent-field one keep their text.
- Universality: the new words ("automated tests", "how a product behaves") name no project, screen or defect. The U3 product-test requests (c1, c3, c5, w7) stay on the true clause.

## Spot-checks

- Premise reproduced: notes.md section "Planner alone on two autotest requests" lists bugtest1 and c2b as `tests_product true, executor deep-look`.
- Owner word W-633LOQ: forge/owner-words.yaml, kind word, scope both; `open` as quoted in F1.
- DoD commands exist: forge/ci-jobs.json has rows `words` and `refs`; forge/tools/ci.py usage has `--only`, `--base` and `--head`.
- Base: 240a985b is not origin/main as last fetched (6037c68a), but origin/main is its ancestor. local main is d536c9f5.

## Trail

- Read: the spec (whole); assignments.yaml line 84 (contexts of tests_product, test_page); gates.go:255-280; gates_test.go:109, 219-220 (grep); brief_test.go:15-70; calibration.md:80; mechanisms.json:105-106; owner-words.yaml:683; gate-rules.yaml:44-60; free-stages.yaml:4; notes.md:23-30 of both run folders; planonly.py:35-50, 93-110; set.json ids.
- Grep 1, case-insensitive, `does the request ask to test or check a product` over the tree: assignments.yaml:84, gates.go:267, golden.json:171/228/278, the three 20261217 specs/brief, the new spec, worklist.yaml:506.
- Grep 2 (F4) as quoted, with its hits; `tests_product` file list over factory/ and forge/ (29 files, stubs and history included).
- Counts (python, str.count): assignments.yaml has 1 field phrase and 1 tie phrase; golden.json has 3 and 3.
