# Code review: the Testing page after the owner's review (t-10913IMT, L-625IMT)

N1 the record and the briefs: fit_with_fixes -- the fields have one writer and one reader each; two sentences of the last stage's brief need work (8, 9).
N2 the page: blocker -- a recorded number of failed tests can vanish from the page (1), and the rule "closed only when everything passed" has no test for a record without a list (2).
failure_class: spec (1), capability (2)
Tests: fit_with_fixes -- probe below; finding 2.
ONE ROAD: fit -- no language, project or harness name in code; the order lists are data.
FACTORY NODE: fit -- the spec carries `project differs:`, `harness:`, `free agent:`; an unknown word is grey and never refused.
VARIETY: fit_with_fixes -- nothing blocks on an unknown value; a word that only contains a known one takes its colour (3).
DUPLICATION AND CONSISTENCY: fit_with_fixes -- 10.
CODE QUALITY: fit -- longest new function about 35 lines, no nesting over 3.
RATCHET: fit -- 7 raises, named below.
class completeness: walked wrong type, null, contradiction, zero, huge, long, Cyrillic, blank text, substring, case, script and secret; neighbours: both bug tables, both question readers, the All tab.

T = `factory/tools/dashboard/testing.go`, P = `factory/tools/dashboard/page.go`, B = `factory/data/assignments.yaml` (`free_final`). Records were built by hand and rendered by the code of `a218f2be` in a scratch copy.

## Findings

### Blocking

**1. Known failures disappear when another row of the level has no count (T:366-371, 415-422).** Input: `web existing 4 / null / 0` and `web new 1 / 7 / 0`, no list. The page says "web -- not recorded: 5 passed, failed not recorded". The 7 is nowhere. The page before this diff had a row per entry and showed it. The spec's words ("not recorded" for that count) were followed; merging the rows is what loses the number.
Fix: in `fold`, when the count is unknown and `n > 0`, say "7 failed, the rest not recorded" (one label, one case).

**2. The closing rule is not tested where it matters (T:410).** With `|| l.n[1]+l.n[2] > 0` removed, `TestTestingRecords` stays green: a level with failed tests and no `list` would be closed. That is every record of 1.2.0. In the tests each open level is open for another reason (a listed failure, a null count).
Fix: in the row "1 beside 5000" ask also for `<details class="lvl" open><summary>ui`.

### Not blocking, fix in this round

**3. A word inside a word counts as the step (T:309).** With no `scale`: "slow page" is blue as `low`, "submedium" amber, "community" and "unitary" stand as `unit`; "graphical-api" is right. "not critical" is red and first in the list. The word itself is always shown as written, so colour and order are wrong, not the text. The new brief always asks for `scale`, so this meets old records and forgotten fields. The spec says "contains", so its line changes too.
Fix: compare whole words (`strings.FieldsFunc` on anything but letters and digits). "low to medium" and "e2e and api" keep their step. "not critical" stays red after it; the Lead may choose the first whole word only, which makes it grey but turns "low to medium" blue.

**4. A `scale` outside the four words hides a known severity (T:304-307).** `severity: critical, scale: S1` gives grey, last, below `low`. The spec's "else the shown word" can be read either way.
Fix: use the shown word when `scale` holds no step.

**5. One word, two steps, one colour (T:335).** `high`/`critical` and `High`/`low`: the card says red "high 2", while the table shows the second in blue.
Fix: join words only when the step is the same too.

**6. The counts and the list can contradict each other in silence (T:423-429).** `api 3 / 0 / 0` with a listed failed test: the level is open, but its summary, the light and the All tab say 3 passed, 0 failed. Next to it the note is miscounted: `unit 10 / 1 / 0` with the failed test listed twice and one entry that is a text says "8 more passed, not listed"; none of the 10 is listed.
Fix: when the list holds more failed or not run than the count, add the note "the list and the counts differ". For "more passed" use `n[0] - listed[0]`.

**7. Questions (T:285-296).** (a) `{"title":" ","text":"real text"}` shows "not recorded": the text is lost. `free::entryText` trims, the page does not. (b) `["", "q"]`: the chat numbers q as 1, the page as 2, because `openEntries` skips a blank entry. (c) A numbered entry beside one without a number gives two rows "4"; the test asserts it.
Fix: (a) `strings.TrimSpace(s) != ""`; (b) skip what `OneLine` gives as empty. (c) is the spec's rule: leave it, or show "not recorded" when other entries have numbers.

**8. The brief gives two places for open questions (B, step 2).** Old: they stand "in the place the request names, or in the answer when it names none". New, a few lines later: the answer also holds them "whole". For a request that names a file for questions these disagree.
Fix: end the new sentence at "what was not checked and why", and make the old one "...or, whole, in the answer when it names none".

**9. `list` has no bound (B).** It asks for every test that did not pass, "not run" included. A project with some thousands of skipped tests gives a `save.json` near the 1 MiB read limit (`journal.MaxRecord`); beyond it the page says "exceeds read limit" for verdict, bugs and tests alike. Size per row is an estimate, not measured. The page can already say "more, not listed".
Fix: "tests not run for one reason are one entry".

**10. Leftovers.**
- `factory/data/dashboard.yaml`: `col_level` has no reader now.
- `factory/tools/journal/account.go:38, 43-44`: the comments still name the page as a reader of targets and accounts.
- `factory/tools/free/testdata/stub/onepage.json:5`: the stub last stage still writes `not_checked`.
- T:683: with every bug file gone the summary is "Bugs of the project -- " and nothing after it. Put `0` there.
- T:542: "inside when it fits" is tested as wider than 16; "101" in a 16 px segment runs over both edges (seen in the picture, 1200 passed and 101 failed). Compare with about 8 px a digit.

## Size (question 4)

Confirmed: 524 to 645 and 1244 to 1272, +149. About 20 to 25 lines can go; the estimate of 60 cannot be met with two pictures, folds and the spec's marks. Line savings are estimates.
- The empty tier (T:530-533) with `Ink`, `Size`, `Weight` of `segment`: about 6. The old page leaves an empty tier out (`pyramid_rows`: `if counts and any(counts)`), so this is also closer to it. The level stays in the list below.
- `bugFold` repeats the heading loop of `part`: 3. Build the fold from `part`'s result.
- `marks` in `requestTab` (T:250-256): 4, if `severities` answers "no bugs" for an empty list. `bugTable` calls `severities(defects)` twice (T:673-674): 1.
- `lines` (T:557-567): 4, with one pass over the spaces, as the old code does.
- `testWords` (T:36) is `testKeys` with a space: 1. `share.Color` repeats the CSS of `.ok/.warn/.skip`: no line, but one home for the colour (`currentColor`).
- CSS (P): only `.wcards.mini` is used, so `.wcards`, `.wcard` and their 760 px rules fold into it: 2.
`scale.DefaultOf` looks unread but must stay: the config reader refuses unknown fields.

## Seam and class notes

- `title`, `id`, `scale`, `list`, `waits_for`, `number`: writer in the briefs, reader in the page. `text`: read by `free` and the page. `not_checked`: no reader left.
- Ratchet raises, all `forge/universality-names.json`, carrier W-750IMT: `assignments.yaml` smoke; `golden.json` smoke, critical, major, unit, integration, e2e. Reason read: pinned prose of the shipped briefs; holds.
- `default_of: entry:team_rules` on `free_final` and on both lists of `dashboard.yaml`; the door exists (`factory/craft/onboarding.md`, topic `team_rules`). The page never reads that answer; the project's word reaches it through `scale`.
- Builder's `similar:` and `friction:` agree with the diff. His deviation "a segment is at least 3 wide" is right: 1 failed beside 5000 would be 0.04 px.
- CI: the branch is not on origin and has no pull request, so the ratchets have no run. Request: a draft PR.

## Spot-checks

- Edges driven and right: a Cyrillic level with `scale` (first), two run files in one title, wrong-type `scale`, `list` as an object, count 1e10, `tests` entry `3`, `defects` and `questions_open` of wrong type, a level with 0 tests (closed, "0 passed"), 5000 beside 1. The report names the first two as untested; they work.
- Script and secret: covered by the row "text is data", green in my run.
- The look: ring 110/16, radius 47, texts at 53 and 71, smallest part 1.2 percent; pyramid 300/22/8 with the axis at 186+40, outline +-16 and +-108, text offsets; `.lvl`, `.pill`, `.case`, `.wcard`: equal to the old functions and CSS. Lowest contrast 4.72 (red on the section).
- Names never run under a tier: measured in Edge, the longest realistic name ends at x = 110, the widest tier starts at 121. Only 18 letters "w" and "..." reach 139.
- `not_checked` search over `factory` and `docs`: hits only in two tests and the stub (control: the same search finds the test row). "What was checked", "What was asked": only the test that forbids them.
- `mechanisms.json` 59108 bytes: equals `wc -c`. `universality.py`: 0 `new` lines.

## Probe

- Mutant 1 and 2: `outcome: invalid`, my absolute `--target`; nothing was changed.
- Mutant 3, T:410 ` || l.n[1]+l.n[2] > 0` removed, `TestTestingRecords`: control PASS, mutant PASS, `outcome: survived` (finding 2). Tree clean before and after. The limit of 3 is used.

## Trail

Read: `forge/specs/20261224-testing-page-2-spec.md`, `forge/specs/reviews/20261224-testing-page-2-report.md`, `testing.go` whole, the diff of `page.go`, `dashboard.yaml`, `assignments.yaml`, `ask.go`, `gates.go`, `state.go`, `bug.md`, `testing_test.go`, `gates_test.go`, `run_test.go`, `universality-names.json`; `account.go` 35-80; `factory/RULES.md` 80-92; `factory_dashboard.py` 121-200, 1188-1250, 1380-1430, 1625-1670, 4070-4146.

Run in the tree:
- `go test ./tools/dashboard -run TestTesting -count=1`: `ok factory/tools/dashboard 2.703s`
- `go test ./tools/free -run 'TestQuestionEntriesReadAsText|TestGates' -count=1`: `ok factory/tools/free 5.689s`
- `python -B forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-10913IMT --target factory/tools/dashboard/testing.go --package tools/dashboard ... --test TestTestingRecords`: `outcome: survived`

Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10913IMT-crit` (`in/` the four hand-made records and pages; `real/` copies of three records of earlier runs, a made one, and pictures; I looked at `r2.png` and `z_level.png`). `page2` was not touched.
