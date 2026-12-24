# The run metrics of the Testing page (L-626IMT, W-753IMT)

Three cards of the old Testing page that a free request has no data for: "First-attempt pass rate", "Duplicate execution", "Flaky evidence rate". Formulas: the old factory's `references/metrics/automation.md`, the rows of these names. The old factory computed them from machine receipts of every launch; here nobody but the agent that ran the tests knows what a launch was, so it writes one line at the launch, and the page counts.

## R1. One line per launch: `runs.jsonl`

- One shared brief row `part_runs` (`factory/data/assignments.yaml`), printed once in the briefs of the doer, the checker and the last stage (the way `part_language` is printed). It says: after each launch of autotests that gave a pass or a fail for at least one test, before you change anything, add one line to `%(task)s/runs.jsonl`:

`{"by": "<your stage>", "run": "<the file with the launch's output, or null>", "why": "first | after a change | repeat on purpose | repeat", "ran": <tests that passed or failed in it>, "failed": <n of them>, "first": <n of ran that this request had not run before>, "first_passed": <n of first that passed>, "again": <n of ran that had passed before with nothing changed since: product, test, data, environment>, "both": ["<file and test name of a test that has now both passed and failed with nothing changed between>"]}`

- `why`: `repeat on purpose` is a repeat to learn something (is it unstable, does the test fail when the product is wrong); its `again` is not a duplicate. A test counts once with its parameters set (each data row the runner reports as a test is a test). A launch that broke before any test (a build error, no stand) is no line.
- Nothing is run to fill the file, and no number is guessed: what is not known is null.

## R2. The cards

On a request's tab, beside "Current pass rate", in the old order: First-attempt pass rate, Current pass rate, Duplicate execution, Flaky evidence rate.

- First-attempt pass rate: 100 * sum(first_passed) / sum(first); second line "<a> of <b> tests".
- Duplicate execution: 100 * sum(again of the lines whose `why` is not `repeat on purpose`) / sum(ran); second line "<a> of <b> test runs".
- Flaky evidence rate: 100 * number of different names in all `both` / sum(first); second line "<a> of <b> tests".
- A line counts for a card only when the numbers that card needs are whole, not negative and possible (`first_passed` <= `first` <= `ran`, `again` <= `ran`). When some lines do not count, the second line of the card adds ", <n> of <m> launches not counted".
- No file, no line that counts, or a divisor of 0: "not recorded", never 0 %.
- The rounding of "Current pass rate" holds for all four: 100 % only when it is all, 0 % only when it is none.
- Labels stand in `factory/data/dashboard.yaml`. The file is read by the page's one reader of a request's files, with its limits (size, secrets, escaping).

## Edges

- Checkers may run at the same time on two stands: each adds a whole line at the end of the file; a torn or unreadable line is one that does not count.
- A repeated line (the same launch written twice) is not recognised: the page cannot tell it, no code for it.
- An old request without the file: "not recorded" in the three new cards, everything else as before.
- Names in `both` are compared trimmed; the same test named in two lines is one.
- A request that runs no tests: "not recorded".
- The answers' round goes on in the same file.
- A project's text in the file is data: escaped on the page, a secret-looking value hidden like in the other fields.

## Not done

No check at a gate and no return to the agent for this file: a metric is no reason to hold a request. No trend over days. No copy in save.json.

## Proof

Table tests of the page's counts (the edges above), the golden briefs, and a live run of the doer on the MyBooks stand that writes and runs tests: the file has one line per launch and its numbers agree with the outputs of the runs.

estimate: 60 nonblank Go lines without tests
