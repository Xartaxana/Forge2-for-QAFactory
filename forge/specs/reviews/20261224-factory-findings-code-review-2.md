# Re-review: stores of the Factory page (t-10966IMT)

Fix diff `f5e2bf11` against the first verdict (t-10960IMT, F1-F9) and spec section 3b. Everything below marked "run" was run in a clone.

## Verdict

- code against the spec: blocker -- N1 (a key met once at an unknown stand can never be set by a request again), N2 (`Project` with a capital turns a key into text)
- tests: fit -- three of three probes killed, the two that survived last time among them; N1 and N2 need a row each
- one road: fit -- no language, project or runner name; `universality.py` prints only `default:` rows the diff did not add
- factory node: fit -- spec section 0 answers `project differs:`, `free agent:`, `harness:`; nothing here changes them
- otherwise: blocker -- N1, N2; the cases tried are listed below
- VARIETY: fit_with_fixes -- nothing stops a stage; N1 and N2 lose a value without a stop
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N7; no second implementation found (grep of `ReadDir(`, `FEFF`, `ReadText(`, `SourceForm`, `ScopeForm` over `factory/`, each with hits)
- CODE QUALITY: fit_with_fixes -- size audit; no function over 60 lines or 3 levels
- texts: fit_with_fixes -- N5, N6
- architecture: fit -- AR-27, AR-28 named; every reader of scope and source walked
- class completeness: axes walked: letter case, blanks, repeat, order in time (unknown, then known), empty, encoding, secret, look-alike; leftovers are N1 to N4

failure_class: capability (N1, N3), spec (N2: 3b does not say how the letter case of a scope is read; N8).

## The first verdict's findings

| | State | What was run |
|---|---|---|
| F1 | closed | A stopped plan, own words by `resume --choice retry --file`: they stand in the next planner brief. The command file and the dead-end line now agree, "retry, do not stop" included |
| F2 | closed | `--task` with a token is stored as `<secret>`, with a mail address as `[masked]`; a refused form does not echo it |
| F3 | closed | `mobile app`, `area:web: checkout`, `stand:`, `*`, `story:S`: kept at project with the place in front, by `add`, `set` and the saver |
| F4 | closed | `request`, `Request `, `this request`: refused for a fact, a key and a need, at the gate and at the store |
| F5 | closed | probes 1 and 2 |
| F6 | closed, and opened N1 | "kept at project: ... is not known"; the saver's row has `as_text` |
| F7 | closed | gap `None `, weight ` Main`, results "skipped" and "blocked", `until` too long, retry words kept over later empty retries, a pattern at a known stand refused |
| F8 | closed | A file with the mark: `collect finding`, `collect words`, `free resume`. `start`, `start --onboard`, `ask` and `said` use the same reader (read). A file of the mark alone is "empty" |
| F9 | closed | Texts read. The `.` refusal now says "the task"; one neighbour is left, N6 |

Section 3b, the lines not in the table: `page:` as a source is closed but for N4; it sets no key that needs their answer (run: `areas`, `secret_patterns` refused) and ends a stale row. `until` with no `need` is closed; see N8.

## New findings

**N1, blocks. A key first met at an unknown stand is never set again.** `save.go:506`, `knowledge.go:622`. Run through the saver:
1. `{key: commands.run, value: npm start, scope: stand:phone}`, stand unknown: kept as text. Right.
2. `{key: stand.name, value: phone}`: the stand is known now.
3. Row 1 again: `knowledge_not_written`, "the same text is a live row of the knowledge store".

The head before (`46d38917`) stored step 3 as a key. `Holds` finds the text with its place in front and takes the key for a copy. No tool will ever read that command. Fix: for a key row, look for the copy only while its place is not known (`ScopeForm` or `ScopeKnown` gives an error). Tried in a clone: step 3 is a key again, step 1 written twice is still refused, `TestNeedSaved` is green.
Same class, same round: within one list the loss happens at once when the `commands.run` row stands before the `stand.name` row, since `turn()` (`save.go:78`) gives both one turn. Let turn 1 take only keys at scope project; the rest go with the facts. The saver tests I ran stay green with it.

**N2, blocks. A known scope word in another letter case is read as an unknown place.** Run: `{key: commands.build, value: make, scope: Project}` passes the gate and is stored as the text `Project: commands.build: make`; the command line prints "kept at project: Project is not known". The head before returned the row to the agent, who wrote it right. By command line `" project"` and `"project "` end the same way; by the form check `Stand:local` does too, though `local` is known. Section 3b reads the factory's own words trimmed and without case; a scope word is one. Fix: at the head of `add` (`knowledge.go:564`), bring `project`, `stand:` and `area:` to their own spelling and trim; the name after the colon keeps its case. Tried: 8 lines, `commands.build` is a key again, the tests of `knowledge` are green.

**N3, fix before merge. The secret check runs before the place is put in front.** `knowledge.go`, `validateNew`, then `filed`. Run with the shipped patterns: `add --text "'<20 letters and digits>'" --scope password` is stored in `knowledge.yaml` as `password: '<20 letters and digits>'`; that whole text is what `Check` refuses. Lists mask it, the file holds it. Rare, but one line: `s.Check(e.Text)` at the end of `filed`.

**N4, fix before merge. An address that only looks like the factory's records is refused.** `knowledge.go:440`. Run: `page:https://wiki/.LIGHT-FACTORY/x`, `page:https://w/?p=/.light-factory/x` and a file of another repository on a code host are all returned as "in the factory's records", and past the gate the fact is lost. Such a page is outside the folder. Fix: skip `inRecords` when the page holds `://` and does not begin with `file:`. A plain path into the records (`.light-factory/...`, `./`, `C:\...`) stays refused, as run.

**N5, fix before merge. Three texts still say the old thing.**
- `assignments.yaml:172`, the onboarding words: where they say where a rule lives, "record what you find with its source found:<place>". When they name a wiki, this is the wrong form. Add "or page:<its address or name>".
- `state.go:466`: "kept as text: no factory tool reads commands.run" is now printed for a key every tool reads, when only its place is unknown. Say "kept as text, so no factory tool reads it: %s"; true in both cases.
- `gates.go:829`, comment: "its source a place or their answer, its scope a form". Neither holds now.

**N6, fix before merge.** `collect.go:64` replaces "the number" only, so a task of 65 bytes is still refused with "number at most 64 bytes". Replace "number" with "task"; the same line covers both.

**N7, fix before merge.** `TestReadTextByteOrderMark` builds a second folder for what is one row of the table in `TestReadText`, just above. Move it there; about 10 lines go.

**N8, for the Lead, does not block.** A fact that has both a source and an `until` becomes a need and loses the source. Run: `{text: the stand is down, until: use local, source: answer:zz/1}` is stored as "(not known yet) the stand is down ... (request ...)". If the source is the person's answer, their fact now reads as unknown, is no longer protected as theirs, and is missing from "kept from your answer". The spec says so and the test holds it. Proposal: only a row with no source becomes a need; with a source, `until` goes to the end of the text.

## otherwise: cases tried

- scope, by command line and saver: the forms above, a line break in the name, a list instead of a word: kept or refused as 3b says, but for N2.
- same text at `mobile app` twice: the second refused. At another unknown place, or at project after it: both kept. At an unknown place when project already has the text: refused as a copy, as for a known place.
- source: `page:` empty or blank: refused. A query, a `#`, a name with spaces and a comma: kept as written. `Page:`: returned with the three forms.
- a token in a `page:` address: refused by name, as `found:` is.
- stale row with an odd scope or `request`: ended; an id needs no scope.
- `until` alone, with no text: returned. On a key row: dropped, the value itself is known; harmless.

## Edges asked

- Findings written by the head before: read, in order, before the new ones (run).
- A knowledge file with no need row: no `need`, `until` or `at` appears after new writes (run; the byte test is green).

## Size audit

Code without tests, by `git show --numstat`: 187 added, 165 removed, net 22. Can go:

| What | Saves |
|---|---|
| `Add`/`add` and `Set`/`set`: two pairs so the command line can see the stored row. The saver is the only other caller. Return the `Entry` from the two exported ones; `keyed` is then `row.Key != ""`. About 34 test calls change, so do it only if the Lead wants it | 10 |
| `mixedForms`: with `fact := hasText \|\| need != ""` the case is `fact && keyed \|\| hasStale && (fact \|\| keyed)`, in place | 4 |
| `put` into `writeFact`: the error branch is gone; by hand count the folded function has cognitive complexity 14, the limit is 15 (`forge/budgets.json`); an estimate, the CI job measures it | 5 |
| `weightMain`: one use left; write the word there | 2 |

About 11 lines without the first row, enough to pay for N1 to N3. The rest of the growth is `tellPlace`, `RowScope`, `needOf` and the `page:` form, each asked for by 3b.

## Seam and class notes

- `dashboard/factory.go:349` takes `found:` and `answer:` values out of a returned problem, not `page:`. I found no refusal that prints a page outside backticks, so nothing is wrong today; add `page` when the page card touches the file.
- `page:docs/none.md` is accepted where `found:docs/none.md` is refused, and the refusal itself names the `page:` form. Code cannot tell a name from a path; the refusal's words "outside the folder" are the only guard.
- `knowledge add --text -` reads the standard input, not `ReadText`; a mark from a shell pipe would stay. Read, not run.
- The two release-note lines of the first verdict are still the Lead's to place.

## Trail

- Read: the whole fix diff; `knowledge.go`, `cli.go`, `save.go`, `gates.go`, `run.go`, `collect.go` around it; spec 3b; the changed rows of `assignments.yaml` and `craft-pages.yaml`; the golden command file.
- Control in a clean clone at `f5e2bf11`: `go test ./tools/collect ./tools/knowledge ./tools/local` ok (1.3, 2.9, 0.8 s); of `./tools/free` `TestNeedSaved`, `TestRowScopeAndSource`, `TestRetryWithTheirWords`, `TestWordProblems` ok; `go vet` clean. CI run 51668930338 on `f5e2bf11`: success.
- Edges: throwaway tests in the clone, removed before the probes; the same saver test run at `46d38917` for N1 and N2; the fixes of N1 and N2 tried in a second clone.
- Probe 1, `knowledge.go`, `case secretPatternKey(e.Key)` never true, `TestOneScopeRoad`: `outcome: killed`.
- Probe 2, `run.go::withWords`, the stage filter removed, `TestNeedSaved`: `outcome: killed`.
- Probe 3, `knowledge.go::Holds`, the text with its place no longer looked for, `TestNeedSaved`: `outcome: killed`. Status after: empty.
- Not done: the whole `free` package; the golden briefs beyond the changed slots.
