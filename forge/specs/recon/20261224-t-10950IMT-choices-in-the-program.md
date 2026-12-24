Scout report t-10950IMT. Partial: the full read was not done, see Not done. Paths are relative to C:/QAFactory/forge2-wt/open-lists/factory/ (the folder root).

Choice places, refusals and drops first:

| file::function | choice and known cases | who gives it | other value | quote |
|---|---|---|---|---|
| tools/free/free.go::offeredAt, resume | request choice: dead_end -> retry, stop; waiting -> without, stop; none/running/resumed -> stop | agent or person (choice option) | refused, error lists offered choices, request unchanged | `"free: --choice %q is not offered here; the offered ones are: %s"` |
| tools/free/ask.go::optionOffered | option of a question: its Options list | person's reply | refused, names the words-file door | `!slices.Contains(q.Options, option)` |
| tools/free/ask.go::ask (ban glob switch) | ban word: only `write`, with a glob | agent or person | refused | `case a["ban"] != "write" \|\| glob == "":` |
| tools/free/mode.go::modeWord | FACTORY_MODE: live, comparison, night (unset = live) | environment set by harness | refused | `if !slices.Contains(modeWords, word) {` |
| tools/collect/collect.go::normalize, ValidGap | path step gap: "", no_page, partial, not_found, file_missing, fact_missing, permission_missing, tool | agent's plan | refused (`invalid gap %q`) | `return fmt.Errorf("invalid gap %q; use no_page, ...` |
| tools/free/save.go::saveSteps | gap of saved path rows: "" and "none" empty; closed set via ValidGap | agent's closing file | dropped to empty, named in a note (not refused) | `step %d: an unknown gap, left empty` |
| tools/free/onboard.go::topicProblems | outcome: done, asked (question must exist), unavailable (needs tried), not_applicable (needs why) | agent | returned once as problem | `` `outcome` is done, asked, not_applicable or unavailable `` |
| tools/free/gates.go::routeProblems | route: one of routes from the free stage table | agent's plan | returned as gate problem | ``"`route` must be one of %s"`` |
| tools/free/gates.go::shownProblems | verdict word: ready, ready after your checks, not ready, not decided | role's verdict record | returned as problem | `` `verdict` ... word one of `` |
| tools/knowledge/knowledge.go::unknownScope | scope kind stand: or area: | agent's row | unknown name refused listing known names; other kind (default branch) returns no problem, so passes unchecked | `return "", ""` (default) |
| tools/knowledge/keys.go::checkSet, keyRefusal | key row vs shipped key table: permitted key stored; person-only key without answer refused; other key kept as text | agent or person's set | kept as text | `d.asText[ev.Seq] = true` |
| tools/knowledge/knowledge.go::handedTo | row scope vs request scopes | scopes of request | not handed, returned as note | `not handed: its scope %s is not this request's` |
| tools/knowledge/knowledge.go::PlaceProblem | source ref: names no place / in records / not a file | agent | refused, reason returned | `"is in the factory's records: ..."` |
| tools/knowledge/cli.go::parseArgs, pairs | subcommand word: add, stale, set, list; option names | agent | refused with usage | `"unknown knowledge command"` |
| tools/host_adapter/adapter.go::CheckArgs | verb: list, register; retired verbs in `gone` | caller | refused with usage | `"unknown host_adapter command"` |
| cmd/factory/main.go::run | verb: command table | caller | usage printed, exit 2 | `return usage()` |
| tools/dashboard/factory.go::row | record kind; unknown kinds fall through | journal writers | dropped silently, no row | `return 0, "", nil` |
| tools/dashboard/price.go::tokenWhy | token field: kinds list | rate table or transcript | not priced, reason shown, never zero | `unknown token field %s of %s` |
| tools/free/answers.go::AnswerOf | question number 1..len(questions) | agent | refused | `no question %d in request %s` |

Searches with no hit: cmd/factory, non-test files (pattern as above, control: `func |switch|case` in the same folder and glob gave 14 hits in 3 files). Dashboard cmd.go and end.go: no hit; unverified, not read.

Excluded as safety checks of paths and secrets: host_adapter/adapter.go validID and place checks; knowledge/patterns.go JoinSecretPatterns; knowledge/knowledge.go secret-pattern refusal.

Trail. Glob `**/*.go` in factory/. Read RULES.md; main.go, project.go, version.go, free/mode.go, free/answers.go, knowledge/patterns.go, cli.go, keys.go (full); collect/collect.go 240-296; knowledge/knowledge.go 388-407, 484-503, 660-729, 990-1019; free/ask.go 725-795; free/free.go 268-327; free/gates.go 170-200, 396-434, 676-720; free/onboard.go 55-84; free/save.go 360-388; free/state.go 600-612; host_adapter/adapter.go 28-52; dashboard/factory.go 122-155; dashboard/price.go 244-265. Grep (content, glob `!*_test.go`) for `switch |default:|map\[string\]bool|slices\.Contains|is not one of|known:|return fmt\.Errorf|regexp\.MustCompile|case "` over free, knowledge, collect, host_adapter, dashboard, cmd/factory; Grep count `.` for line counts.

Not done: (1) not read at all: free/brief.go, changes.go, entry.go, feed.go, next.go, record.go, run.go; dashboard/capture.go, cmd.go, end.go, page.go, testing.go; host_adapter/transcript.go (its switches at ~359, ~625, ~750 unread). (2) Partial windows only: free/ask.go, gates.go, save.go, onboard.go, state.go, knowledge.go, collect.go, dashboard/factory.go, price.go; the rest of these files is unread. (3) Not checked: collect.go emailRe and dashboard regexes (not read). Reason: a full read of the about 12,200 non-test lines (grep count) would exceed the 200,000-token cap; this is a hand back of done and not done. Continuing the unread files is the next step.
