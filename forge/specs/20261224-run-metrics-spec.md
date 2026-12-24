# The run metrics of the Testing page (L-626IMT, W-753IMT)

Three cards of the old Testing page that a free request has no data for: "First-attempt pass rate", "Duplicate execution", "Flaky evidence rate". Formulas: the old factory's `references/metrics/automation.md`, the rows of these names. The old factory computed them from machine receipts of every launch; here nobody but the agent that ran the tests knows what a launch was, so it writes one line at the launch, and the page counts.

## R1. One line per launch: `runs.jsonl`

- One shared brief row `part_runs` (`factory/data/assignments.yaml`), printed in the briefs of the doer, the checker and the last stage of a request whose plan says `tests_product` true (no other request has a tab). It says: after each launch of autotests the stage makes that gave a pass or a fail for at least one test, before you change anything, append one line to `%(task)s/runs.jsonl` (UTF-8, the lines already there left as they are):

`{"run": "<the file with this launch's output, a file of its own for each launch, or null>", "on_purpose": <true for a repeat made to learn whether a test is unstable, else false>, "ran": <tests that passed or failed in it>, "first": <n of ran launched for the first time in this request, tests older than the request included, a test you only changed not>, "first_passed": <n of first that passed>, "again": <n of ran that had already passed in an earlier launch of this request, with nothing changed since: product, test, data, environment>, "both": ["<name, as the runner prints it, of a test that has now both passed and failed with nothing changed between>"]}`

- Only this request's launches count; a later stage finds those of the earlier ones in the file, with the output each `run` names, and adds only its own. The suite run again to be sure before handing over is not on purpose. A test counts once with its parameters set (each data row the runner reports as a test is a test). A test the runner itself repeated in one launch counts once, by its first try, and stands in `both` when a later try differed. A launch that broke before any test (a build error, no stand), or of a copy broken on purpose to see it fail, is no line.
- Nothing is run to fill the file, and no number is guessed: what is not known is null.
- Any harness: appending a line to a text file is all it takes; one that cannot leaves no file, and the cards say "not recorded".

## R2. The cards

On a request's tab, beside "Current pass rate", in the old order: First-attempt pass rate, Current pass rate, Duplicate execution, Flaky evidence rate.

- First-attempt pass rate: 100 * sum(first_passed) / sum(first); second line "<a> of <b> tests".
- Duplicate execution: 100 * sum(again of the lines whose `on_purpose` is false) / sum(ran); second line "<a> of <b> test runs".
- Flaky evidence rate: 100 * number of different names in all `both` / sum(first); second line "<a> of <b> tests".
- A line counts for a card only when the numbers that card needs are whole, not negative and possible (`first_passed` <= `first` <= `ran`, `again` <= `ran`). `on_purpose` that is no true or false does not count for Duplicate execution; the names in `both` count whether or not the line's `first` is known. A byte order mark at the start of the file is skipped. When some lines do not count, the second line of the card adds ", <n> of <m> launches not counted".
- No file, no line that counts, a divisor of 0, or a part above the whole: "not recorded".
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

No check at a gate and no return to the agent for this file: a metric is no reason to hold a request. A request only to write or fix autotests (`tests_product` false) has no tab, so it is asked for no line. No trend over days. No copy in save.json.

## Proof

Table tests of the page's counts (the edges above), the golden briefs, and a live run of the doer on the MyBooks stand that writes and runs tests: the file has one line per launch and its numbers agree with the outputs of the runs.

estimate: 60 nonblank Go lines without tests
