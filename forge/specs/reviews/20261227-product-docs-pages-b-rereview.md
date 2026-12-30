# Re-review: the fix round of dashboard.md and journal.md (t-11172ERL)

Read: `git diff 1ef61512..HEAD` of the two pages at head 5936a060, against `20261227-product-docs-pages-b-review.md`. The given fix diff is the same text.

## Verdict lines

- factory/docs/dashboard.md: blocker -- one added sentence is false for one kind of stop (N1); every other added sentence is true
- factory/docs/journal.md: fit_with_fixes -- J1 to J5 are in place; two added wordings need a small correction (N2, N3), neither blocks
- failure_class: capability (the wording of N1 came from the first verdict, the builder copied it faithfully)
- R2, findings matched to hunks: fit -- all 13 stand where the verdict put them; no neighbour sentence now repeats or contradicts one
- R3, added sentences as new ones: blocker -- N1; N2 and N3 do not block
- R4, nothing unasked: fit -- one change outside the findings, line 104 of dashboard.md, judged below
- R5, builders' remarks: fit -- answered below; remark 3 gives N3
- R6, language, secrets, spelling: fit -- no non-ASCII character and no secret-like string in the added lines; the commands are spelled as in the usage output
- one road, factory node, VARIETY: fit -- the fix adds no host name and changes no behaviour
- otherwise: blocker -- cases tried: a stop at the closing list with no session id (N1), a secret-shaped name (N2), an onboarding start (N3), a failed start, an unusable dashboard folder, a third spelling of a ticket
- tests, duplication, code quality: none -- docs only
- class completeness: axes walked: kind of stop (running, at the closing list, answer route, no plan) by session id (given, none); kind of bad name (slash, dot, space, device, length, empty, secret). Neighbour left: N4
- probe: none -- docs only, no new behaviour
- replacement texts: N1, N2, N3, N4 re-read; not re-read: none

## The findings of the first verdict

- fixed: D1
- fixed: D2
- not fixed: D3 -- the condition was added, but it is too wide: see N1
- fixed: D4
- fixed: D5 (both places)
- fixed: D6
- fixed: D7
- fixed: D8
- fixed: J1
- fixed: J2
- fixed: J3
- fixed: J4 (the slash case; the new clause is slightly too wide, N2)
- fixed: J5 (the onboarding form is named; the wording is N3)

## Findings

**N1 (blocks), factory/docs/dashboard.md line 80.** "That includes a request you stop, unless your agent host gave the chat that stops it no session id: then no end is recorded and the page is not rebuilt."
False for a stop at the list of open questions, once the work is finished. `docs/free-request.md` tells the person to close that list with `--choice stop`. There `free.go::closeList` goes through the savers; `save.go::pathLine` writes a `path_end` that has a path file, which `journal.go::PathEnd` accepts with no session id, and `dashboard.EndBuild` is called. Run with an empty session id: the stop added `"kind":"path_end","session":"printed:e-f9b347d9","request":"unknown: no session id"` with a path file, and one build was started. The sentence is true for a stop of a running request (run: journal and page unchanged after 3 s).
Replacement for that sentence: `That includes a request you stop. When your agent host gave the chat that stops it no session id, the stop can leave no end in the journal, and then the page is not rebuilt.`

**N2 (does not block), factory/docs/journal.md line 40.** "one that cannot be a ticket name, such as a name with a slash, is refused"
Line 16 of the page counts a match with a secret pattern among the reasons a name is refused. Run: `journal tickets --ticket` with a secret-shaped name printed nothing and ended with 0 (`tickets.go::resolve` makes no secret check). A slash, `..`, `CON`, a colon, a final dot or space, 65 bytes and an empty name were all refused.
Replacement for the sentence: `A name the journal does not hold prints nothing, one that matches a secret pattern included; one that breaks another rule for ticket names, such as a name with a slash, is refused.`

**N3 (does not block), factory/docs/journal.md line 82.** "The reminder is printed by `factory free start --request-file <file> [--ticket <n>] [--new]`, the onboarding form included, when these hold:"
The fact is true. The span is the form without `--onboard`, so "included" does not fit it: read literally, the sentence contradicts itself.
Replacement: "The reminder is printed by `factory free start --request-file <file> [--ticket <n>] [--new]` and by the onboarding form, `factory free start --onboard [--request-file <file>] [--new]`, when these hold:"

**N4 (does not block), factory/docs/free-request.md line 182, outside the diff.** "`dashboard/`, a page rebuilt in the background when a request ends."
The first verdict proposed this fix for the round; it still stands unchanged at HEAD. Replacement: "`dashboard/`, a page rebuilt in the background when a request's end is recorded in the journal." Proposed executor: the builder of N1, with this file added to its owns.

## The builders' remarks

1. dashboard.md line 104, "This is the form the program starts for itself when a request's end is recorded in the journal": true, and of the D3 class. All three calls of `EndBuild` stand behind a recorded end (`closeEnded`, `closeAnswer`, `pathLine`). Keep it.
2. `no ticket since` and `kept from` in code spans: fine. Both are the program's words (`dashboard.yaml`, `no_ticket_since` and `kept_from`), neither span begins with `factory `, and the verb test passes.
3. J5: the onboarding start does print the reminder (run). The sentence is understandable but contradicts itself as written; N3 has the smallest true wording.

## Spot-checks

- D1: `trends.go::count` and `share`: only requests with no gap, no work under `no ticket`.
- D2, run: after `dashboard archive r-00000001` the line read `no ticket since 2026-12-15`, 0 requests; the weekly spend stayed `$50.12 to $56.12`.
- D4: `archive.go::keepWords` and `movedLine` compare the split before and after this call. Read, not rerun.
- D5, run: with a file in the folder's place, `dashboard page --end` printed `dashboard: not built: dashboard is a link or not a folder`, ended with 1 and wrote no file.
- D6, run: `zzz` gave `no request or ticket "zzz"` and the usage line; `a/b` gave what is wrong in it. A third spelling of two names that differ by case is refused as ambiguous (read); the page need not name it.
- D8: `trends.go::costWeeks` puts `kept_from` only into the hover words. Read, not rerun.
- J1, run: one chat started two requests, then ran `next` twice on the first: one `free_on` row.
- J2, run: after a stop with no session id the listing still said `open`. "Can leave no row" also holds beside N1.
- J3, run: a start with a file in place of `.light-factory/free` failed and the journal grew from 4 to 5 lines.

## Trail

- Read: both pages, the first verdict, the fix diff; `tools/dashboard` archive.go, end.go, cmd.go, trends.go, part of page.go; `tools/journal` journal.go, commands.go, tickets.go; `tools/free` free.go, entry.go, and parts of save.go, next.go, ask.go, ask_test.go; `cmd/factory/verbs_test.go` in part; free-request.md by search. Not read: factory/RULES.md, so nothing here rests on it.
- Runs of the built package: under `scratchpad/t-11172ERL-1`, in a new project and in a copy of the first critic's third project.
- N1: a scratch test in a copy of `factory/` drove the package's own `listWorld` to the closing list, stopped it, and counted the starts of the end build. Empty id: 1 row, 1 build. Id `sess-x`: 1 row, 1 build.
- `go test ./cmd/factory -run 'Verb|Shipped'` in that copy, whose two pages are byte-equal to the checkout: `ok factory/cmd/factory 0.180s`.
- Non-ASCII search over the diff: no hit; positive control on a Cyrillic word: 1 hit.
