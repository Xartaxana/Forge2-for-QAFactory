# Review of node N4: the pages and the map (t-11187JZI)

Diff: `git diff 632b8cc4 4b030392` (five pages of `factory/docs`, `forge/product-docs.json`). Bar: the first-pass one.

## Verdict

verdict: blocker -- one false sentence on a page (F1), one untrue ground for owing no page (F2). failure_class: capability.
Findings: 2 blocking, 7 not blocking; each has its fix.

- dashboard.md: blocker -- F1
- product-docs.json: blocker -- F2; F6, F7, F8 with it
- knowledge.md: fit_with_fixes -- F3, F4
- craft-pages.md: fit_with_fixes -- F5, F6
- free-request.md: fit_with_fixes -- F5
- install.md: fit -- both new sentences and the ids hold on a run
- `stages` unplaced: fit_with_fixes -- right to leave it, wrong reason (F9)
- tests (Q5): fit -- the diff has no test and owes none; `go test ./cmd/factory/` reads the pages
- duplication and consistency (Q6): fit_with_fixes -- F5
- code quality (Q7): fit -- none found: no code in the diff
- one road (Q12), otherwise, VARIETY (Q10): fit_with_fixes -- the case tried is a gone folder that comes back: F8
- moved judgment (Q11), ratchet (Q9), factory node: none found -- page text and data rows only
- class completeness: axes walked are the other new "the program reads X from Y" sentences (two, both true), the other `why` rows (six read), other hand counts beside a generated table (two found), pages naming the same numbers (README)
- probe: none -- a docs gate, no new behaviour in code

## Sentences added or moved

| Page | Sentence | Verdict | Carrier |
|---|---|---|---|
| craft-pages | "The pages of that table:" and 33 rows | true | `blocks` same; a request's `pages/` holds 33 files, its `index.md` has the same titles |
| dashboard | "The program reads the page's sections, limits, currency sign and labels from ..." | **false** | run D, F1 |
| free-request | "The program reads the stage's instructions for a brief from ...assignments.yaml" | true | run A |
| free-request | "The program reads which check a gate runs from ...gate-rules.yaml" | true | run G |
| free-request | the ceilings table | true | `free status`: 5h35m0s (20100 s) and 110, "the factory's default"; names `work_s, stages` |
| install | "prints one line for each profile ...: its id, then the host's name" | true | run H |
| install | "The ids are:" and the block | true | run H |
| knowledge | the table of keys | true | `blocks` same; run K |
| knowledge | "A name is `<key>.<field>`, or the key alone ...; `*` stands for a variant's name" | true | run K |
| knowledge | "`any` accepts each of the three source forms, `person` only `answer:`" | true | run K, all three forms at `any`, all three at `person` |
| knowledge | "`commands`: stores it and hands it on as a row" | true, misleads by contrast (F3) | run K |
| knowledge | "`stand`: `stand.name` and the variant names make stand scopes known" | true | run K |
| knowledge | "`secret_patterns`: adds your pattern to the secret check" | true | run K |
| knowledge | "`areas`: makes area scopes known; ..." | true | run K |
| knowledge | four headings in code marks | true | the commands ran; without the marks Markdown drops `<key>` and `<id>` |

## Findings

**F1 (blocks). `factory/docs/dashboard.md:40`: "sections" and "limits" are too wide.** The data's rows are the Cost tab's sections only: with a single row left, the Factory tab kept all its sections (run D). "Top tools ... up to 10", eight lines above, is a number in code (`factory/tools/dashboard/page.go:1264`), not in the data's `limits` (four keys, none is 10). Replace the sentence with: "Some of the page's settings, such as the 12 weeks of the charts, are in `.light-factory/factory/data/dashboard.yaml`." Run: 12 set to 3, the page says "last 3 weeks".

**F2 (blocks). `forge/product-docs.json`, `unpaged`, `factory/tools/local/`: the reason is untrue.** The folder's `store.go` holds the secret check itself: `Check` prints `secret detected: mask the value before recording it`, and `RedactText` decides what is masked, both told by safety.md. Commit 66c65b1c changed there what is masked (a value on the line after its word), and `changes` files that folder under "no page owed: a helper". It also serves more than "free-request writers": knowledge, collect, dashboard, journal and install import it. Fix: add `"factory/tools/local/store.go"` to the `paths` of the safety.md row (the map wins over `unpaged`), and give the folder: "a helper of the commands: typed options, refusals, and the reading of package data and given files". Run with this data: `local/` goes from 17 landings to 11, misses that name safety.md from 6 to 13.

**F3. `knowledge.md`, the list "What the program does with a key".** Only `commands` is said to be stored and handed on, so a reader takes it that a stand's address is not. The planning brief carried `commands`, `stand`, `areas` and `secret_patterns` rows alike. Fix: replace the lead line and the `commands` bullet with "The program keeps a value as a row. Three keys do more:", then the three other bullets.

**F4. `knowledge.md`, `secret_patterns`: the form of the value is not told.** The page speaks of a pattern that "does not compile" and never says it is a regular expression; safety.md does. Fix of the bullet: "`secret_patterns`: adds your pattern, a regular expression, to the secret check; see [safety](safety.md)."

**F5. Hand counts beside a generated table.** `craft-pages.md:14` "lists 33 pages and 38 actions, and each of those actions has at least one page" and `free-request.md` "There are two, with these defaults:" go stale at the next row while `blocks` stays green. Fix: "In this release each action has at least one page." (checked: 38 of 38) and "The defaults:".

**F6. Craft-pages header "What it is about".** Cells such as "Bug: write one; verify a filed bug's fix" or "Exploration: the first look" are titles, not explanations, and the text above the table calls this field the title. Fix: the column name in the data file becomes "Title"; run `blocks --write`.

**F7. `unpaged`, `factory/tools/paths/`: "the free command's project".** `stop`, `install`, `knowledge`, `collect` and `dashboard` use it too. Fix: "a helper of the commands: finds the project folder and places paths in it".

**F8. `unpaged`, "parts gone from the tree".** The path language knows paths, not time: new code in `factory/tools/record/` or `hook/` would be excused with a false reason, and no line would say so. Fix: "gone from the tree by 27.12.2026; code here again needs a map row".

**F9. The reason for leaving `stages` unplaced does not fit the block.** The fact is right (`free/run.go:97` skips the first row in an onboarding request, always, not "in some runs"), but the block no longer has the `runs_on` column; its five rows are true as they stand. The true reason: the hand table in free-request.md has the same three facts, row for row equal, and a fourth column, "What it does", that the data lacks; a generated one would be a second list. Fix: say this in the commit of the fix round.

replacement texts: F1 to F8 re-read in place in a scratch copy, where `blocks` gives 5 compared, 0 different, `complete` 35 of 35, and `go test ./cmd/factory/` ok; not re-read: none. F9 orders no page text.

## The three questions of the dispatch

1. **Knowledge keys.** The names and sources can be learned from the table and the line below it. The form of a value: `areas` yes, `secret_patterns` no (F4); for `commands` and `stand` the program checks no form (`stand.build_identity_timeout_s` took "not a number"). What `liveness`, `sharing` or `reset` mean was not told before either; code gives them no meaning, so there is nothing true to add. Nothing of the old hand table is lost. The dropped `absent_means`: the two values the program prints (patterns, areas) stand in the page's text; the other two are printed by no code path (`Absent` is read only in the refusal of a person key).
2. **Craft pages.** The first column makes sense: the text below uses those ids. The second is a title (F6).
3. **Data files.** All four new or kept paths exist in an installed copy, and an edit there takes effect. Their use to the reader is small (where a thing is kept, no setting to change), but they are true and one line each: they may stay.

## Edges

- Generated tables: "count" as a unit adds nothing and is not false; `variants.\*.address` shows as `variants.*.address`; the rest above.
- Hand list beside a generated one: F5, F9. The profiles table in install.md carries other facts and stays.
- Cut sentence whose fact is gone: the literal output of `host_adapter list` with `(shipped)` is gone; the new sentence covers it.
- `code.map`: every row's page describes its code. `free-stages.yaml` also feeds numbers in README (20100, 110, two checkers); adding README to the row would let an edit of README alone count as good, so it is left.
- `code.unpaged`: `rows`, `testpkg`, `craft` true; `local` F2; `paths` F7; gone parts F8 (all 11 have no live file and did exist).
- Path language: no live path is in both map and `unpaged` now; six files and the `hosts/` folder stand in two map rows, as meant; every live code path fits a row. Entries that fit no live file are exactly the 11 gone ones.

## Runs

Scratch project `t-11187JZI-1/proj` and two copies; program built from `git archive 4b030392`, installed by its digest.

- A: a marker word put into the installed `assignments.yaml`; `free next` wrote it into `briefs/1-free_onboard.md` (1 hit).
- G: file moved away: `gate-rules.yaml (C3-3): file does not exist`. T5's check changed: `need exactly one plan_form rule at exit, found 2 [T1 T5]`. T1 and T5 swapped: the onboarding step "left no record file" with `onboard.json` in place; control, unswapped: returned with "`topics` ... must be a non-empty list".
- D: rows, label, sign, `trend_weeks` changed in the installed `dashboard.yaml`: "By model" gone, "LABELX" for "By day", the new sign 39 times, "last 3 weeks". One row left: Cost keeps Summary alone; "Findings about the factory", "Quality of the work", "Line by line" remain. `end_build_cap_s` 0: `dashboard: not built: limit end_build_cap_s is missing or not positive`.
- H: `claude-code (shipped): Claude Code`, `codex (shipped): Codex`; a third profile file added: a third line.
- K: `commands.test` from `found:` ok, `stand.name` from `page:` ok, `commands.run` from `answer:` ok; `commands` alone and `commands.lint` "stored as entry"; `areas` from `found:` and `secret_patterns` from `found:` and `page:` refused; both from `answer:` ok; then a text that fits the invented pattern refused, `area:pay`, `stand:local`, `stand:blue` known.
- Tool in the worktree: `blocks` 5 compared, 0 different; `complete` 35 of 35; `changes --since 2026-12-10 --ref HEAD` 0 of 48, no "not in the map".

## Trail

Read whole: the diff, knowledge.md, dashboard.md, free-request.md, craft-pages.md, the notes, `product-docs.json`, the four tables. In part: README, install.md, safety.md, the tool's spec (by grep) and code; `knowledge/keys.go`, `knowledge.go`, `patterns.go`, `free/run.go`, `pages_check/due.go`, `dashboard/page.go`, `dashboard/cmd.go`, `local/store.go`. Not opened: factory/RULES.md. Not rerun: `ci.py --local`. The worktree is unchanged (`git status --porcelain` empty at the end).
