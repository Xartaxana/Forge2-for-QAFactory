# The Testing page after the owner's review (L-625IMT)

Owner's words: W-750IMT, W-751IMT (every point below is hers), W-557AMX and W-558AMX (the old page's look). It changes `forge/specs/20261223-testing-page-spec.md`; what is not named here stays as built. The old form: `C:/QAFactory/QAFactory/qa-factory/scripts/factory_dashboard.py`, functions `pyramid_svg`, `pyramid_rows`, `pill`, `level_group_html`, `story_bugs_table` and the `wcard` markup of `tab_automation` (read, take the look, not the code).

project differs: severity and level words are the project's and are shown as written; the `scale` fields below carry the common step for order and colour only; with no `scale` and an unknown word the row stands after the known ones, grey.
harness: only the record is read, nothing here knows a harness.
free agent: it leaves prose only; no page.

## N1. The record (`factory/data/assignments.yaml`, `tools/free`)

1. Planner (`free_plan`), a field of plan.json before `goal`: `"title": "<the request's short name, three to eight words, as a person would call it in a list: what is tested or done>"`.
2. Last stage (`free_final`), save.json:
   - a defect gets `"id": "<its number in the answer, BUG-<n>, or the tracker's key>"` first, and `"scale": "critical | major | medium | low"` after `severity`: the step on this common scale the project's word stands for. `severity` is one word of the project's scale, never a range ("low to medium"). The defects are listed gravest first.
   - a `tests` row gets `"scale": "unit | component | api | integration | e2e"` after `level`, and `"list": [{"what": "<what the test checks, as a person would say it>", "test": "<file and test name>", "result": "passed | failed | not run", "why": "<for one that did not pass or is marked as a known fault: BUG-<n>, the test's own fault, the environment, not known; else null>"}]`. `list` holds every test written in this request, so a `new` row lists as many as it counts, and every test that did not pass (tests not run for one reason are one entry); an existing test that passed stands in the counts only. A run that mixes levels is split by level, by where its tests lie or how they are tagged.
   - an entry of `questions_open` is an object: `{"title": "<three to eight words>", "text": "<the question as the brief describes it today>", "waits_for": "<why it is not closed: whose word or what it waits for>"}`.
   - `not_checked` leaves save.json: its place is the answer (item 3), and nothing else reads it. Its form check in `gates.go::shownProblems` goes too.
3. Last stage, the answer's file. When the request asks to test the product it also holds, unless the request itself sets the contents otherwise: what was checked, a row per target of the plan and per target a tester added, with what was looked at and what came out; what was not checked and why. The questions still open stand where the request names a place for them, else whole in the answer.
4. The last stage of the answers' round (the row that begins "You closed this request with an answer once"): each entry still open keeps its number of the list as `"number": <n>`, and `waits_for` says what the person's reply left it waiting for.
5. The executor's and the planner's `questions_open` stay texts.
6. Readers in `tools/free` (`ask.go::openEntries`, `state.go::openQuestions`): an entry that is an object with a non-empty `text` is read as that text; any other entry as today. One function for both. Nothing is lost: an object without `text` prints as today.
7. `factory/craft/bug.md`, the line "Severity is your call…": add that it is one word of the scale, never a range between two.

`rows/testdata/briefs/golden.json`, `amend-rows.txt`, the `assignments.yaml` row of `forge/mechanisms.json` (row count, bytes) and whatever pins the craft page follow. Keep the texts short: every word is paid at every run.

## N2. The page (`tools/dashboard/testing.go`, `page.go`, `data/dashboard.yaml`)

**The look is the old page's, value by value** (W-752IMT): the boxes (`.wcards.mini`, `.wcard`, `.wleg`), the ring (`donut`, size 110, thick 16), the pyramid (`pyramid_svg`, width 300, bar 22, gap 8), the level blocks (`details.lvl`, `.pill`, `.case`), bugs in the same open block. It differs only where this spec names a difference, and in one fault of the old one: a level's name never runs under its tier. The pictures of both pages are compared before acceptance.

One function gives a row its step: the index in a list of four or five words of the first of them that stands as a whole word (letters and digits, case-folded) in `scale`; when `scale` holds none, in the shown word; none in either: after all. Severity: critical, major, medium, low. Levels, top of the pyramid first: e2e, integration, api, component, unit. Rows are ordered by it, stable.

**Name.** The request's name is `title` of plan.json, else its `goal`; the start of the request's text is shown nowhere (the read of it goes, with its label). It stands in the first column of the Requests table and as the heading of the request's tab, whole; the tab's label is `<ticket> · <name>`, the name cut at 40 characters with "...". Under the heading one note line: the request's id.

**Cards of a request.**
- Verdict: the word; its `why` is only the hover title of the word. Under it the bugs by severity: a coloured square, the severity word as written, the count, in the form of the donut's legend ("[red] critical 1"), gravest first; words that differ only in case and share the step are one. No bug: "no bugs". Defects not recorded or unreadable: those words, as today.
- Questions open: the count.
- The card "Bugs of the project" on the All tab gets the same list by severity under its count.
- Colours: critical red, major orange (new), medium amber, low blue, unknown grey (new); text and background at least 4.5:1 where text is coloured.

**Traffic light and pyramid**: two framed boxes side by side with the titles "Test traffic light" and "Test pyramid", as the old page's `wcard`. The pyramid is the old one: inline SVG, the level's name on the left, a tier centred on one axis, highest level on top, width by count over the widest tier (never under 28), rounded segments green, amber, red with the count inside when it fits, the dashed outline behind. A name over 18 characters goes on two lines. A tier holds all rows of that level, new and existing. When it is drawn, and when it is not, stays as today.

**Bugs** (both tables): the first column is the number (`id`; the bug's file is its hover title), then title, severity (coloured square and word), found by, confirmed; on the All tab also the requests that name it. The file column goes. Gravest first.

**Tests by level**: a `<details>` per level in the pyramid's order, closed only when everything in it passed. Summary: "<level> — <n>: <p> passed · <f> failed · <k> not run", each in its colour, zeros of failed and not run left out; a count that some row of the level lacks and others have is "<n> failed, the rest not recorded"; the run's file is the summary's hover title. Inside, a table: what is checked (the test's name as hover title), new or existing, result as a pill, why. A list that holds more failed or not run tests than the count gets the note "the list and the counts differ". When the list is shorter than the count, a note under it: "<m> more passed, not listed" or, when the missing ones are not known to have passed, "<m> more, not listed". A record with no `list` shows the summary and that note.

**Questions open**: a table: number (`number`, else the place in the list), name (`title`; for a text entry the text as a cell, cut), waits for (`waits_for`, "not recorded" when absent).

**Gone from the page**: "What was checked", "What was not checked", with the code that only they use (`tester`, `testers`, `target`, `targets`, `looks`, `checked`), their labels and tests. `tools/journal`'s account functions stay where `free` uses them; what nobody uses any more goes.

Everything else of the first spec holds: redaction, "not recorded" never 0, broken files said, no script (the page's CSP), `cell` texts cut at 200 with the whole in the title.

## Edges

An old record of 1.1.0 and of 1.2.0 (severity a range, no `scale`, no `list`, text questions, `not_checked` present: ignored, no gate problem); 0 bugs, 1 bug; two severities that share a step; a severity in Cyrillic with and without `scale`; `scale` of a wrong type; a level named "e2e and api"; a level in Cyrillic with `scale`; two rows of one level, new and existing, with different run files (both in the title); `list` not a list, an entry not an object, a result outside the three words (grey pill, as written); counts null (no pyramid, the summary says "not recorded" for that count, no "more" note); 1 test beside 5000; a level name of 80 characters; a name and a `why` with `<script>` and a secret, in cells, titles and SVG text; `questions_open` mixed text and object, `number` not a whole number (place is used); a plan with neither `title` nor `goal` ("not recorded").

## Tests

Table rows for the edges, in the existing test files; `free`: the list the person gets from object entries, from mixed ones, and from an object with no `text`. The page is driven in a browser on the run story-3 before acceptance (the Lead), and the last stage's new brief gets one live run (the Lead).

Estimate: `testing.go` and `page.go` together no larger than now by more than 60 nonblank lines (the checked tables leave about 120); `free` about 10.

## Fix round 1 (review `forge/specs/reviews/20261224-testing-page-2-review.md`, live run of 24.12.2026)

The review's findings 1-10 as it prescribes them, with these choices: 3 whole words ("not critical" stays red); 7c stays (the place is the number); 9 "tests not run for one reason are one entry"; its Size list taken whole, the empty tier left out of the pyramid as on the old page.

From the live run of the last stage's new brief on story-3 (all in `free_final`):
11. Two bugs written earlier kept "low to medium": step 2's list of what an already written bug is brought up to names a range of two words beside the severity with no reason.
12. 17 new api tests, one in `list`: the `list` sentence says that a `new` row lists as many tests as it counts, none left for "the rest".
13. An existing api test stood in the e2e row because one command ran both: each test counts at the level of its own file or tag, whatever command ran it.
14. The language (W-754IMT, W-453JGZ, W-381): what stands in a file is in English -- the report, bugs, questions file, test names, the record's fields, so the dashboard too -- whatever language the person writes in, until the person's own words or a knowledge row ask for another; what is said in the chat is in the person's language. No brief says so today and the run's report came in Russian. One sentence, the same in the planner's, the executor's, the checkers' and the last stage's briefs, in a part they share if there is one. Plan `title`: "in the person's language" goes. Only a question's `text` stays in the person's language: the chat shows it word for word; in the answer's file the question stands in English.

From the owner's look at the page (W-753IMT); a wording alone did not hold in the live run, so the record's form check says it (`tools/free/gates.go`, the last stage gets it back as any other problem of the form):
15. A severity that holds two different words of the common scale as whole words ("low to medium", "medium/low") is a problem: "one word of the project's scale, not a range". A `tests` row whose `level` holds two different words of the common level scale ("e2e and api") is a problem: "one row per level: split it by where each test lies". A `new` row that has a `list` shorter than its passed plus failed is a problem: "list every test written in this request". Words of no scale ("Очень высокая", "P1", "contract") are never a problem; one word twice is none. The two scales stay data with one home: `free` and the page read the same lists.
16. The card "Current pass rate" of the old page (`.card`, `.val`, `.lbl`, `.sub`) stands on a request's tab beside the two cards: 100 * passed / (passed + failed + not run), as the old page writes it ("80 %", "91.49 %"), under it "<p> of <n> tests". Any count not recorded, or no tests: "not recorded", never 0 %. The three other cards of the old page need the history of the runs, which the record does not hold: a card of their own.

17. The report's sample (W-755IMT, L-627IMT; the Lead, commit on `w/report-sample`): the old factory's `references/templates/test-report.md`, adapted, stands in the Examples of `factory/craft/report.md` in place of the line of 22 items. In `free_final` the sentence of N1.3 becomes: when the request asks to test the product, the answer is a report by `pages/report.md` and its sample, read before writing; the form the request or the project sets wins. What was checked, what was not and the open questions are sections of that sample, so the brief does not list them again.
18. L-353JGZ: `factory/START.md` asks the person once, in the system's own words, when the system refuses to run the program; the agent never lifts the block itself.
19. (after the third live run) A `tests` row whose `list` names fewer failed tests than the row counts is returned like the other form problems of item 15.
20. (review 4) The same return for a row that counts tests not run and lists none of them ("not run" entries; one entry for one reason is enough). A result word is compared trimmed and without case. One level the project names with two words of the scale passes with the second in round or square brackets, and the return says so. The question's `title` and `waits_for` and the request's name say in their own field: English unless files here are kept in another language ("the language of files" alone gave Russian titles in a live run). The page reads a result word without case, as the return does.
