# Code review: factory defects, part B, nodes B1-B4 and B8 (t-11606CWD)

Reviewed: a3ee323ec..5160192cb. Places are `path::symbol` below `factory/tools/`.

B1, B2, B3, B4, B8 (code): fit_with_fixes -- the code does what the spec says at every edge tried; a page sentence is false for archived requests (F1), an edge has no check (F2), the tests are over budget (F3). None blocks the merge; all belong in this round.

## Findings

**F1 (`factory/docs/dashboard.md`, last section; not blocking).** Passage: "Warnings names the gaps and does not say which lines they touch".
Order: request 1 uses a model with no rate and closes; it goes to the archive (by `factory dashboard archive`, or by the page's own rule of the latest five); request 2 is priced whole; the page is built.
Wrong result (run): Warnings says `Nothing unmeasured.`, while the weekly trends of the same page say `incomplete: no rate for zz`.
The code is right: `dashboard/archive_test.go::TestArchiveCut` asks Warnings to leave archived requests out. Naming the gap there turned that test red, so the page must say it. Replacement for the bullet:

> - Warnings names the gaps and does not say which lines they touch, and a long list is cut. A price gap of an archived request is not there: the weekly trends still count that request, and the week's own words, shown when you point at it, name the gap. Read the price and `Data` cells too.

**F2 (`dashboard/page.go::builder.warnings`; not blocking).** Spec edge 11 has no check. With the guard `b.loaded.Why == ""` made always true, `TestPageTariffUnits` stays green. Wrong result it lets through: under `no rate list: absent`, one more line for each model. Fix: in F3.

**F3 (tests; not blocking).** 30 test lines against 18. The surplus is the separate world of `page_test.go::TestWarningsNameTheRateGap`: `TestPageTariffUnits` already builds a page with the unpriced model `zz`. Next weakest: the loop over edge 6. Replacement, 18 lines against 18, F2's check included:

1. Delete `TestWarningsNameTheRateGap` with its comment.
2. `TestPageTariffUnits`, in place of the `has` line that builds the `zz` page:
```go
	html = buildPage(t, ratedWorld(t, []string{start("10:00:01", "C", "r-00000001", "QA-1", "named")}, map[string][]string{"C.jsonl": {zz, strings.Replace(zz, "c1", "c2", 1)}}))
	has(t, html, "summary", row("Tariff date", "unknown"))
	if sec := section(t, html, "warnings"); strings.Count(sec, "no rate for zz") != 1 || strings.Contains(sec, "Nothing unmeasured.") { // B3, edge 9
		t.Error(sec)
	}
```
3. Same test, last `if`, add: `|| strings.Contains(section(t, html, "warnings"), "no rate for")`.
4. `TestPageKnownSmallSum`, its `if`, add: `|| !strings.Contains(html, "Nothing unmeasured.")`.
5. `TestEmailReNonLatin`, in place of the second loop:
```go
	if got := emailRe.ReplaceAllString("'@my.org/pkg' pkg@latest root@db1 @Test", "[masked]"); strings.Contains(got, "[masked]") { // B2, edge 6
		t.Error(got)
	}
```
6. `TestTicketHistory`: the append becomes `testpkg.Must(t, appendEvent(s, event{...}))` with the same event; the two reads become `if got, requests = command(t, s, "tickets"), command(t, s, "tickets", "--ticket", "a"); !strings...`.

Run in a scratch copy: green on the new code; on the old code `TestPageTariffUnits`, `TestEmailReNonLatin`, `TestTicketHistory` and `TestPageNotBuilt` are red.

## Edges run

- B1: two requests of one chat, the first ended by another chat: `ended`, the second `open`. An end with no start: closes nothing. A second start of the same id: skipped as an invalid line (`journal.go::readReport`), the word stays `ended`. A `printed:` start: `unknown`; ended by a chat with an id: `ended`.
- B2: every address masked before still is, since the first class is unchanged and the others only grew. Newly hidden honest words: `+@my_app.route`, `x@y_z.shape`, `HEAD~@origin.main`, `icon*@2x.png`; and a word joined to an address by a mark (`tom&anna@...`). Unchanged: a git remote, a URL with a user, `@my_app.route`, `src/*@2x.png`. The invariant allows this; nothing is refused.
- B2, time: 1 MiB of seven mark patterns: at most 102 ms, before 96 ms; linear.
- B3: 230 unpriced models: 200 lines and `30 more, not listed`. No request: `Nothing unmeasured.`, by reading.
- B4: the reason is not the folder: the cause comes first, the advice begins with "if".

## Standing questions

Spec fit (Q1, Q2): fit.
Seams (Q3): fit -- `journal.Requests` has two readers: `free/entry.go::openOthers` sorts again by the record; `free/onboard.go::onboardingAsked` counts, and only the order of its unread lines can change.
class completeness (Q4): price gaps walked by view (sections, trends, archive), list state and length: F1; mail by local part, host, separator, `%40`; listing by session, order, repeat, missing id.
Tests (Q5): fit_with_fixes -- F2, F3; the red-before lines are real.
DUPLICATION AND CONSISTENCY (Q6): none found: grepped `.open`, `journal.Requests`, `emailRe`, `mask(`, `Money(`; the older `journal.go::ended` answers another question.
CODE QUALITY (Q7): fit.
Hygiene (Q8): fit -- LF kept, no control byte.
Ratchets (Q9): none raised. The branch has no CI run (`gh run list`); it is owed before the merge.
Architecture (Q10): fit -- the commit names its invariants. VARIETY: fit.
Roles' judgment (Q11): fit.
One road (Q12): fit.
Factory node: fit -- both answers are in the commit; no node reads a harness profile.
otherwise: an unknown cause of a price gap is printed in its own words; an unknown address form stays, and collect.md says so; a request with no end reads `open`.
replacement texts: F1, F3 re-read; F3 run as above; not re-read: none.

## Trail

Control: the four changed tests and two neighbours, ok. Probes by `mutate_once.py`:
- `page.go`, guard always true, `TestPageTariffUnits`: survived (F2);
- `commands.go`, no `delete`, `TestTicketHistory`: killed;
- `collect.go`, a quote in the first class, `TestEmailReNonLatin`: killed.

`git status --porcelain` was empty before and after. Scratch: `scratchpad/t-11606CWD-1`.
