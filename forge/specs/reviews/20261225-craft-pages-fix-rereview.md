reviewed:1632b8ed re-review: blocker -- 2 blocking (F1 only partly fixed: a line for the average has no road; F3 fixed as written but sends an agent to press Enter on every control), 0 not blocking
failure_class: spec -- both blocking texts are the earlier verdict's replacement texts, applied word for word by the builder

# Re-review: the fix of the last wording round of the craft pages (t-11021JHC)

Scope: `git diff 1632b8ed~1 1632b8ed`, seven pages under `factory/craft/`, against the eight findings and replacement texts of `20261225-craft-pages-last-round-review.md` (worktree arch-1224). L = line of the page at 1632b8ed.

## Verdict lines

- F1 performance L39-40: not fixed in full -- the text is the replacement word for word and the 60 s every-run case now reads right, but the new list of line kinds (median, percentile, every run) is closed: a line for the average is bent into the median (finding 1). Replacement sentence below.
- F2 security L44, L119: fixed -- word for word; the bullet and the worked example now both point at the signature.
- F3 accessibility L69: not fixed -- word for word, but "Press Tab and Enter too; assert focus and effect" makes a false bug on a checkbox, radio group or slider and contradicts L53 of the same page (finding 2). Replacement below.
- F4 privacy L39: fixed -- word for word; an empty optional phone is now said as not measured, and a demanded phone no longer stops the walk.
- F5 event-driven L88: fixed -- word for word; the dry run is now conditional, group and range are named either way.
- F6 command-line L69: fixed -- word for word; now as wide as L81 and the criterion at L113 (overwrite, real account or service).
- F7 data-migrations L46: fixed -- word for word; the reason sits after the write, and the read has an expected result.
- F8 data-migrations L50: fixed -- word for word; the control no longer depends on a step most databases refuse on a table with records.
- F1 mean/total gap ruling: the gap leaves an agent able to judge an average target falsely (a false pass); a total is not a new kind of line and needs no sentence. Replacement sentence in finding 1.
- performance: blocker -- finding 1
- security: fit
- accessibility: blocker -- finding 2
- privacy: fit
- event-driven: fit
- command-line: fit
- data-migrations: fit
- size: fit -- before generation (page minus the generated critic block): performance 14,598, security 14,556, accessibility 14,996, privacy 14,376, event-driven 14,988, command-line 14,162, data-migrations 13,593; all under 15,000. With both replacements in: performance 14,805, accessibility 14,997. Whole files with the block are 15,320 to 16,728, as they were before this diff (the brief's cap is "before generation"). My count is one byte under the earlier critic's (it gave 14,997 for accessibility with F3, I get 14,996); either way under.
- one road: fit -- no fixed sentence makes a tool, language or project a condition; F5 removed the one that did.
- factory node: n/a -- a text-only fix round of shipped craft pages; no new node, mechanism or form.
- variety: fit_with_fixes -- an average target is a value the F1 list does not name; finding 1 gives it its road.
- otherwise: blocker -- cases tried: a line for the average (F1: bent into the median, finding 1), a total over a whole job (F1: judged as any duration, held), a token joined by `--` or with no parts (F2: "usually" and "the whole value" carry it), a checkbox (F3: false bug, finding 2), an optional phone left empty (F4: held), a broker tool with no dry run (F5: held), an old call writing to a shared path (F6: held), an old insert refused outright (F7: no record to read, the fault is found; held), SQLite with no ALTER COLUMN and MySQL in non-strict mode (F8: the control fails to show the fault, so the check stays not measured, the safe side; held).
- duplication and consistency: fit_with_fixes -- F3's text against L53 of the same page (finding 2); none found elsewhere: grepped "held", "overwrit", "real account", "token", "signature", "offset", "dry run", "phone", "average", "mean", "total" on the seven pages.
- code quality, tests: n/a -- text only; `go test ./tools/pages_check/` green.
- probe: none -- text pages, no new code behaviour.
- class completeness: the class "a sentence that makes an agent claim a result it did not measure" walked over the eight fixed sentences and their neighbours on the same page (performance L25, L28, L38, L80-83, L88, L111; security L41, L45, L119, L124; accessibility L46, L53, L77, L126; privacy L39, L75, L115-119; event-driven L87-88; command-line L81, L113; data-migrations L23, L46-50); two instances, findings 1 and 2. Within the non-goals, no sentence outside the fixed ones was opened as a finding.

## Findings

**1. Blocking. performance L40 (F1).** "Say before the run whether the line is for the median, a percentile or every run; where the target does not say, ask, and meanwhile give the values as not judged."
Scenario: the project's service level says "the export takes 60 s on average". Five runs: 41, 44, 43, 45, 140 s. The target does say what kind of line it is, so the "ask" door does not open; the list has no slot for the average. Everything else on the page points to the median (L38 "give the median and the spread", L83 "<value> at <percentile>", the result example L125), so the agent takes the nearest kind and writes "held, median 44 s over 5 runs". The average is 62.6 s, past the line: a false pass. This is the case factory/RULES.md (Every choice has an otherwise) forbids: a case the list does not name, bent into the nearest known one. L111 ("an average alone ... is a finding") does not help: it bars reporting an average without a median and says nothing about judging against an average line.
Ruling on the total: a total (an import, a report, a whole flow) is what is timed, not a way of reading the runs; its runs fall under the median, a percentile or every run like any other duration, and where the target does not say which, the bullet already asks. Adding up steps timed apart is guarded by L11 ("where the waiting starts and ends ... one request can be quick while the whole flow is slow"). No false verdict found there; no sentence owed.
Replacement: add this one sentence at the end of the bullet at L40, after "A limit every run must meet is broken by one successful run past it." (+207 bytes, page 14,805 before generation):
`A line of another kind, such as the average, is judged on that value over all the runs, given beside the median and spread; with a handful of runs on both sides of the line it is not measured, too few runs.`
It names the average and also carries any kind nobody listed, so the list is no longer closed.

**2. Blocking. accessibility L69 (F3).** "Press Tab and Enter too; assert focus and effect."
Scenario: the story changes a "Send me reminders" checkbox. The agent writes the browser test as told: Tab to the checkbox, assert focus, press Enter, assert it is ticked. A native checkbox is ticked by Space, not Enter (L53 of the same page: "any other key its kind takes (Space ticks a checkbox)"); a radio group moves by arrows, a slider by arrows. The test goes red and the agent files "checkbox cannot be operated by keyboard" (2.1.1): a false bug. The earlier critic's fix closed the script-focus hole but fixed one key for every control.
Replacement, the whole sentence (+1 byte, page 14,997 before generation; "above" points to the keyboard bullet at L53, the only one on the page that lists the keys):
`Press the keys above too; assert focus and effect.`

## Seam and class notes

- No fixed sentence touches a generated block or an index row; the diff is 10 insertions and 9 deletions in the seven handwritten parts.
- The F1 replacement adds a sentence to the bullet the earlier critic split off; the bullet stays at four sentences, inside the brief's one to four.
- All seven pages: 0 non-ASCII bytes, LF endings as before (no CRLF on any of them before or after).
- Residual of the one-road class: none.

## Spot-checks

- Each of the eight replacement texts was compared with the diff line by line: all eight are applied word for word, nothing added or dropped (F5 drops "waiting and in-flight" and "the" before "environment" exactly as its replacement did).
- The builder's named gap (F1 speaks of a median, a percentile and every run, not of a mean or total) is real for the mean and not for the total; see finding 1.
- The size cap: the brief (`forge/specs/20261224-craft-pages-brief.md`, the size line of the writing rules) says "Before generation 8,000 to 13,000 bytes, never over 15,000"; the earlier sizes at 1632b8ed~1 were already 15,105 to 16,730 whole, so the whole-file count is not the cap.
- Negative searches had positive controls of the same shape: "average" matched L25 and L111 of performance; "held" matched the item-word line on all seven pages; "above" was 0 on accessibility (checked so the replacement's pointer is not ambiguous) where "Enter too" matched 1.

## Trail

- Read: the earlier verdict (arch-1224 `forge/specs/reviews/20261225-craft-pages-last-round-review.md`, whole); the fix diff, whole; `factory/RULES.md` (search: "otherwise", the rule Every choice has an otherwise read whole); the brief's size rule and page DoD (lines around "15,000" and "wc -c P"); performance L5-L125 by search ("mean|average|total|every run|median|percentile|not judged|limit") and its How checked block (L92-116); accessibility by search for keys and focus; security, event-driven, privacy, command-line by search for the terms in the class line above; `factory/tools/pages_check/run_test.go` by search for the generated block. Not read: `forge/FACTORY.md` (no frame invariant is touched by a text fix of this kind), the pages whole.
- `git status --porcelain` in t-11020CWD: empty; HEAD 1632b8ed on w/t-11020CWD.
- `git diff --stat 1632b8ed~1 1632b8ed`: 7 files changed, 10 insertions(+), 9 deletions(-).
- Sizes: a scratch script (scratchpad t-11021JHC-1/size.py) printed whole size, size without the generated critic block, CRLF and non-ASCII counts: performance 16298/14598, security 16302/14556, accessibility 16603/14996, privacy 16003/14376, event-driven 16728/14988, command-line 15764/14162, data-migrations 15320/13593; crlf 0 and nonascii 0 on all seven.
- `git show 1632b8ed~1:factory/craft/<page>.md | wc -c`: 16027, 16177, 16584, 15929, 16730, 15721, 15105.
- Byte counts of the two replacements (python): 207 bytes added (performance 14,805); 49 -> 50 bytes (accessibility 14,997).
- `go -C .../t-11020CWD/factory test ./tools/pages_check/`: `ok factory/tools/pages_check (cached)`; again with `-count=1`: `ok factory/tools/pages_check 1.977s`.
- Nothing written in a worktree but this file; the scratch script is in the session scratchpad.
