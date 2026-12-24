# t-10907IMT: review of the story flow's code leaving (L-623IMT), 29264f90..ae7b6960

**Verdict: fit_with_fixes** (0 blocking, 3 should fix, 4 small)

Nothing the shipped factory does is lost. What is left: texts that name removed things, two of them read by an agent or a person in a project.

## Findings

Should fix (before merge; none blocks)

1. `factory/START.md:26`: "`FACTORY_STORY` may name the free request's ticket for free start, record and collect; an empty one is refused." `factory record` now answers with the usage table, exit 2. The builder's report does not name this line. The `collect` half was already false at the base: the only caller of `local.SessionTicket` left is `free.go::start`, and `FACTORY_STORY= factory collect words --file req.md` exits 0. Fix: "... for `factory free start`; an empty one is refused there."
2. `factory/tools/journal/tickets.go:123` (comment at :114): the refusal "ticket number exhausted; name a ticket with --story". `record` and `exit_check` were the last commands with that option; no command takes it now. The refusal comes out of `free start`, whose option is `--ticket`, so the door was wrong for this caller at the base too; now it is wrong everywhere. Rare (two tickets of 64 characters). Fix: `--ticket` in the text, the comment, `journal_test.go:448` and the comment `local/caller.go:20`.
3. `forge/mechanisms.json:131-132`: `gate:X1` and `gate:X7` are still listed, with "Exit tests ..." as detector; rules and tests are gone. Fix: delete both rows (the revert must then bring them back: put the deletion where the branch plan wants it, see item 5).

Small

4. `factory/tools/local/store.go:22-23`: the comment "Optional checked story reader for the open ticket list ..." lost its field and now stands over `ApprovedDigest`. Delete it. Same kind: `store.go:165` and `journal_test.go:119` speak of "the story folder rule".
5. `forge/mechanisms.json:16` (`assignments.yaml`): "72 rows, 43757 bytes (373 nonblank lines)"; measured 51 rows, 57260 bytes, 308 lines. The report names it stale and leaves it; this diff changes the number. Line 103 (`tools/install`) still says the receipt is the identity of "the story records". Rows `gate:T1`-`T5` say 12 lines; each lost its `implied` line.
6. `gate-rules.yaml` fields `debt` and `door`: their one reader was `exit_check/result.go:101`; now only the validator checks they are not blank, and nobody shows them. `mechanisms.json` still promises "refusal guidance". Smallest fix: drop those words from the row. Cutting the fields is a separate decision for the Lead.
7. The report says FACTORY.md line 309 "still names `stages.yaml`"; ae7b6960 has fixed it. Report only.

## Questions

**1. Lost or changed behaviour: no fifth harmful change.** I built both packages with `factory_build.py package` and ran them on the same throwaway projects, comparing exit codes, prints and files. Equal: install new and over itself, onboarding start, four `free next`, stop, status, tickets, refile, `FACTORY_STORY` set, empty and differing, `--ticket` with case twins, `a/b`, `CON`, LOCAL numbers after `local-07`, all six `FACTORY_MODE` values, dashboard, `host_adapter list` and `register`, `knowledge list`, `collect words`. The only difference in a project without a `stories` entry: two lines fewer in the usage table.

- With `stories/LOCAL-7` and `stories/Abc`: LOCAL-8 becomes LOCAL-1, `Abc` becomes `abc`. As named.
- A file called `stories` used to stop `free start` and `journal tickets`; now both work, as the spec asks. The report's four changes do not list it; harmless.
- Harmless for 1.0.0 and 1.1.0: at 5e57d2cf and 81d98702 no line of START.md, `craft/` or `data/` gives a `factory record` or `exit_check` command or names `stories`; only the usage table and the START.md line of finding 1 show the word. I did not search private notes of projects.
- Upgrade: packages built from 5e57d2cf and 81d98702, a request started, then this head installed. The four data files are gone, the request goes on, its ticket is held.

**2. Package checks: none lost on a shipped path.** I broke ten data files four ways (deleted, wrong schema, unknown field, unknown row), plus a missing craft page and START.md: 42 cases, eleven commands each. Old and new gave the same exit codes and texts in all of them. In five "unknown row" cases (craft pages, rates, knowledge keys, both hosts) my edit found no place to land, so 37 are real. The transcript shape check ran only behind `record` and `exit_check`; it is now `TestShippedProfiles`.

**3. Left with no reader:** findings 1-6. No needed row went: every kind in `assignments.yaml` is named in non-test code, and both walks are green. Control: the same name search over the old tree does find `Implied`; the text grep finds `free-stages.yaml` 19 times.

**4. Tests: no lost promise.** The unsafe-name rows deleted from `TestUntrustedJournalCannotLeak` are still covered there by forged events (secret, newline). Ambiguous names now run on Windows, where they used to be skipped. `TestTicketGoals`, `TestTicketDetailsFallback` and `TestOpenTicketsStories` tested only story folders. The install hold went by the spec.

**5. Branch plan: works.** `git revert 943cbf12` on ae7b6960 is clean; the result differs from 2e2d66c3 only in `forge/FACTORY.md`. Build and vet are clean, the four packages pass. The branch also merges with local main (f2c761fe) with no conflict. After the fixes, repeat the revert: a fix commit that touches the two mechanism rows or `store.go` near `TicketDetails` can make it conflict.

**6. mechanisms.json:** findings 3, 5, 6. The rows for `record`, `exit_check` and the four data files are gone; the detectors named in the new `tools/rows` and `gate-rules.yaml` rows exist.

## Role lines

- Tests: fit. Both probes killed; expected values come from the spec's Edges.
- DUPLICATION AND CONSISTENCY: none found: grepped `FACTORY_MODE`, `CheckProfile`, `readerFile`; one reader each. The mode words stand in code, as the spec says.
- CODE QUALITY: fit but for the stale comments (4); no new long function.
- One road: fit; no branch on a project, language or host.
- Factory node: fit; `project differs` and `free agent` are answered; nothing here depends on the harness.
- VARIETY: fit; an unknown mode is refused with its door, as before.
- Architecture: one reader per table holds; each removed producer went with its reader, except `debt`/`door` (6).
- Ratchets: no raise in the diff. There is no CI run: the branch is not pushed, so the ratchets rest on the builder's word.
- class completeness: axes walked: Go symbols, struct fields, data rows, comments, agent texts, mechanism rows, tests, CI and hook files. Craft pages' "the story record" and RULES.md stay as design, by the spec.

## Trail

- Read: the diff's added and changed lines whole; deleted tests by name and row.
- Tests on this head: rows, pages_check, install, journal, local, collect, cmd/factory pass; `free -run 'ModeWord|Start'` passes; host_adapter red only at `TestProfileNotRegular` (known).
- Probe 1: `mutate_once.py`, `tickets.go`, `len(matches) > 1` -> `> 2`, `TestTicketNamesAndRefileEdges`: control pass, outcome: killed.
- Probe 2: `tickets.go`, `<= 64` -> `<= 65`, `TestTicketNumbersAtLimit`: control pass, outcome: killed.
- Not run: the whole `tools/free` tests; a request through plan, work and check to its end on the two binaries.
- Scripts and outputs (`cmp.py`, `cmp2.py`, `up.py`): C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10907IMT-1/

story-code-out: fit_with_fixes -- shipped behaviour is unchanged on every compared run; three texts still name removed things
