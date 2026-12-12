# Review: page sections spec r1 (t-10151PKP), critic t-10159PKP

Verdict: blocker -- 6 blocking findings; failure_class: spec (finding 1, the rulings postdate the draft), capability (2-6).

## Verdict lines

- section 1 (scope, nodes, invariants, variety): blocker -- N1 owns and ORDER contradict R1/F1 (b)/F5 (1); the project-differs line claims B covers stale-bug verdict words, the text does not (6).
- A regression.md: fit_with_fixes -- 6 (person's word), 9, 11.
- B bug.md: blocker -- 4, 6; 8 non-blocking.
- C test-design.md: blocker -- 2, 3, 5; 7, 9 non-blocking.
- D craft-pages.yaml: blocker -- 1; 10 non-blocking.
- E keys: blocker -- 1, 5; each of the 14 changes is caught (trail); 12 non-blocking.
- Readers: fit_with_fixes -- 1 (pointer E keys as readers); premises reproduced.
- Forks: F1 blocker (ruled (b), not written: 1); F2 fit; F3 fit_with_fixes (10); F4 fit_with_fixes (7); F5 blocker (ruled by R2, not written: 1); F6 fit; F7 fit.
- Small choices: fit_with_fixes -- S3 (9); S1, S2, S4-S8 fit.
- Sizes: fit -- measured on an applied copy: regression 9491, bug 14907, test-design 18394, craft-pages.yaml 15427 (estimate was 10000/15300/17700/+330).
- Contradictions K1-K6: fit.
- one road: fit -- no language, project or case reaches a mechanism.
- factory node: fit_with_fixes -- `project differs:` and `free agent:` present; the B claim needs 6.
- VARIETY: fit -- axes walked; nothing read, no tool named.
- class completeness: one home over the 15 pages and five sibling specs (idempotency, clock, older clients, baseline, deny cell, attempt matrix, rounding, role matrix); P20 over every new Rule; project clause over every new section; link form over every new link.
- probe: none -- spec gate, no diff and no runner with `--root`.

## Findings

1. BLOCKING (spec). The rulings are not carried. Ruling F1 (b), F5 by R2, and R1 make this spec write, in craft-pages.yaml after the pointer's N1: the `actions` row `reproduce-report` (text `reproduce a report from outside or re-check stale open bugs`, its place in the actions order named), `reproduce-report` in the `read_when` of `bug` and `red-analysis`, `run-regression` in the `read_when` of `stand`; the action count the pointer's witness pins re-counted; the craft-pages `cost` in forge/mechanisms.json re-measured. The draft's N1 owns only "the two criterion lines of D", has no E key for any of it, and ORDER says "either order holds". The pointer spec says a spec "changing an existing page's `read_when` lists this E key as a reader": its `present` keys pin the `bug.md`, `red-analysis.md` and `stand.md` `read_when` bytes, and Readers does not list them. The received pairs are also missing: impact-analysis F1 (regression.md radius) and test-data F5 (bug.md masking pointer). Their anchors do not collide with a1-a4 or b1-b3; checked against the impact-analysis spec's F1 text. Replacement ORDER: `ORDER (R1): the pointer spec's N1, then test-case, test-data, impact-analysis, api-and-contract, test-doubles, then this N1; E exists holds at landing.` Also widen N1 owns (forge/mechanisms.json, the named craft-pages lines) and add E `json` keys for the action row and the three `read_when` lists.

2. BLOCKING. c4 Permission matrix: "an action the matrix lacks is a question, and its safe answer is a refusal" fixes an expected value that no source gives. P20 says the expectation "stays open (`unresolved`), never a literal"; Decision tables says "an empty cell is a question, never a guess". Here the digest (OWASP deny by default) disagrees with the page, and the draft sided with the digest. NEW: `an action the matrix lacks is a question, its expected result open until answered; meanwhile an access the product grants there is reported as a risk, never as a pass.`

3. BLOCKING. c4 older version: "every other difference judged: a defect, or one more intended difference the person confirms" makes every unconfirmed difference a defect. That contradicts P20 ("with no answer it is a GAP ... neither green nor red"), check-selection ("The story's requirement outranks a reference") and the section's own Mistake ("the old version's bug kept as expected"). NEW for the clause from `and every other difference judged`: `and every other difference judged against the requirements: a defect of the new version, an old defect the new one fixed, or one more intended difference the person confirms; one the requirements do not settle goes to the person, before and now shown, and unanswered stays a gap.`

4. BLOCKING. b2 Stale open bugs contradicts itself. Bullet 1 says "a source changed since the bug was filed is a question, never a verdict". Bullet 2 makes "obsolete: the feature changed or was removed, its source quoted" a verdict. A changed feature means a changed source, so an agent gets two instructions. NEW for bullet 1's second sentence: `The expectation comes from the requirement source as it stands today; a source that changed since the bug was filed gives the verdict obsolete when it removed or replaced the behaviour, quoted, and is a question when it leaves unclear whether the bug still breaks it.` (E `present` `the requirement source as it stands today` holds.)

5. BLOCKING (one home). c4 Concurrent: "A retry with the same idempotency key does the work once and answers as the first time" restates the api-and-contract page's repeated-call rule ("the same key and body give the first result and create nothing"; that spec, Craft). That spec's E pins `"idempotency key": {"api-and-contract.md": ">=1", "others": 0}`. This E counts "others" over the 15 base files only, so it is blind to the five pages that land before it under R1. NEW for the two sentences from `A retry with the same idempotency key`: `A retry is checked as the `api-and-contract` page says for a repeated call.` E: `"idempotency key": {"test-design.md": 0, "api-and-contract.md": ">=1", "others": 0}`. Every `global_counts` "others" becomes every factory/craft/*.md of the landing tree less the named.

6. BLOCKING (edge: the project's own practice). Stale open bugs has no project clause. Its verdict words, its "how long" and its order read as fixed, while section 1 says B follows "its tracker's verdict words for stale bugs". a3's intro also omits the person's word, which RULES Universality and bug.md's Form and place put first. NEW intro of Stale open bugs: `A request to re-check open bugs that have stood a long time. The person's word comes first; the project's own words for these verdicts and its rule for when a bug counts as stale are its way and are followed.` NEW a3 intro, second sentence: `The person's word comes first; then the project's own regression practice (its suite or tags, a known-failure list, the run it compares with, its report form) is its way and is followed; what follows are the defaults where both are silent.` E `present`: `the project's own words for these verdicts`.

7. Non-blocking, fix in r2. c2: "Combine flags only where they act on the same behaviour, by pairs as Combinations of options below says". Combinations pays for "three or more" and its Mistake is "pairs used with two factors". Two interacting flags would be paired. NEW: `Flags that act on the same behaviour are combined: two in all their joint states, three or more as Combinations of options below says; never every combination of every flag.` (E present `never every combination of every flag` holds.)

8. Non-blocking. b3: "Verdict: not reproduced under these four conditions on build 3.2.0 ... the verdict waits for 3.2.1" gives the verdict that b2's rule says waits. NEW: `Verdict: none yet. Not reproduced so far under these four conditions on build 3.2.0; untried: the reporter's browser version (not given yet) and a real phone on a mobile network (none at hand). Production runs 3.2.1, newer than the stand: "not reproduced" waits for 3.2.1.` (E key `production runs 3.2.1, newer than the stand` holds.)

9. Non-blocking (one seam two ways). S3 links the three in-flight pages by path ("the `factory/craft/test-doubles.md` page"), because they are "not built yet". Under R1 all three exist at landing. The siblings link them as the `<id>` page: the impact-analysis F1 pair puts "as the `impact-analysis` page says" on this same regression.md, and test-doubles t3 does the same. NEW in a3 and c4: `the `impact-analysis` page`, `the `test-doubles` page`, `the `api-and-contract` page` (the last goes with 5), with the E `present` keys renamed to match.

10. Non-blocking. D regression criterion "names its build and its baseline run" would flag a run that follows a3 ("With no baseline run, say so"). NEW: `"a regression run on request names its build and its baseline run or says there is none, sorts every red against that run, and counts a red as known only with its bug"`, with E `row_criteria_contains` to match.

11. Non-blocking. a2 puts "### Find the places at risk and hand them over" above Craft bullet 1, which carries P24's direct-request rule ("On a person's direct request ... do the work"). Under the hand-over heading, that rule reads as part of the hand-over. NEW anchor: INSERT BEFORE the line starting `- Work in this order.`. The impact-analysis pair keeps that line start. E headings order holds.

12. Non-blocking (a check that claims more than it checks). The invariant "no id or forge reference in a page -> E absent_re" is wider than its regexes. A line `see t-10139PKP and P27, card C2-5` matches none of the regression or test-design patterns, and bug's patterns miss AR-29 and D-0060 (trail). Add `\bt-[0-9]{4,}`, `\bP[0-9]+\b` and `\b[A-Z][0-9]+-[0-9]+\b` to all three pages, and `[A-Z]{2,}-[0-9]+` to bug. Each was run over the applied pages: 0 hits. The same regexes are in the test-doubles, impact-analysis, test-data and api-and-contract specs' E. The class's home is C2-1's page check (part2b; `pages_check.py`, not built). For the siblings this is a proposed node, owner the Lead: the five sibling specs' `absent_re`, in their r2.

## Seam and class notes

- Links checked to hold their rule: red-analysis (one thing per run, halving versions, runs sized to the rate, quarantine), stand (build identity), test-code (judged by what it ran), check-selection (refusal, working base, reference), questions-to-person; Time links test-doubles, no restatement. Concurrent's "record two people edit" vs State transitions' "two writers": a pointer to who wins, accepted.

## Spot-checks

- 16 OLDs and anchors: each `occ=1` in its file; control `ZZQ-no-such-anchor` 0; Grep tool: b1 OLD at bug.md:7, control `the `red-analysis` page` at bug.md:31.
- D's OLD lines end each `critic_criteria` list: json.load passes on the applied copy.
- Premises re-run: base counts (red-analysis 1, test-design 2; control known-failure test-code 2) and readers (craft-pages.yaml; worklist.yaml and owner-words.yaml are dispatch.py RECORDS) reproduce.
- Stale base: no `origin/main` ref in this clone; HEAD b8c9b69c, 809951e4 an ancestor, no factory/ change between.
- Examples: 10.05 x 0.85 = 8.5425 -> 8.54, x3 = 25.62; 30.15 x 0.85 = 25.6275 -> 25.63; 18+20+8+2 = 48. Correct.

## Trail

- Read: spec, rulings, the three pages whole; red-analysis, stand, test-code, check-selection by grep; digest (a)-(c); P20, P24, P27, P32; RULES Universality and terse lines; plan row 38; pointer spec E and actions; sibling specs' F1, F5, repeated-call rule, counts, clock lines.
- /tmp/claude-0/s/677096537136/scratchpad/t-10159PKP-1: `anchors.py`; `apply.py` (A-D applied to a copy, every E key run): `skip [] fails 0`; one pair skipped: a1 1, a2 1, a3 12, a4 1, b1 1, b2 11, b3 1, c1 1, c2 raised, c3 1, c4 raised, c5 3, c6 1, d 2. absent_re probe: `see t-10139PKP and P27, card C2-5` matches none of the five; `AR-29 D-0060` matches none of bug's.
- Grep: key phrases over the five sibling specs; `production` over RULES and pages (only "reproduction"); `W-496` over forge/tools, forge/tests, factory: 0.
