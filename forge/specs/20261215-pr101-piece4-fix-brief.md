# Brief: fix round of piece 4 of the PR 101 split (free request: context, collect, journal start, START.md free part)

Lead brief, 15.12.2026, for the designer. Plan: `forge/specs/20261214-pr101-split-plan.md`. Owner's words: W-564PGG (three paths, evidence kept on each, work continued the next day; split only without losing work), W-550CZK (free request first), W-570PGG and W-572PGG (the factory writes its documents and evidence to its default place; only the person changes it), W-573PGG (a report over its estimate is not asked when net code is smaller).

## What is under review

The piece 4 tree is `/home/user/wt/t-10333PGG` (branch `w/t-10333PGG`, head `4a6b222b`, accepted cut t-10333PGG, cut from piece 3 head `f663c4e4`). It adds `factory/tools/context`, `factory/tools/collect`, journal `Start`, `ReadRequest`, `PathEnd`, `nextTicket` and helpers, the cmd entries `context` and `collect` (with `checkContextArgs`, `checkCollectArgs`), `s.TicketDetails = context.TicketDetails` in `project.go`, the free part of `factory/START.md`, the Status paragraph of `forge/FACTORY.md`, the safety-scenario line of `forge/BOOT.md`, and the mechanism rows for context and collect. Piece 3 is closing on `ded803ec` (local, host_adapter, knowledge error texts); the fix round's base is the cut merged with the final piece 3 head, which the Lead prepares before the builders start.

The cut's trim list (journal accept of t-10333PGG and its hand-back): `context/local_stage.go` keeps TicketDetails, liveGoal, briefText and the goal type; LocalStage, stageRead, stageBrief and their test go to piece 6 (caller story_local.go); `record/local_context.go` is piece 6; START.md keeps the title and free section, Recover the assignment, Install from a trusted copy, Check the local setup and Work on one request; six sections go to pieces 5-7.

The map of the piece is `forge/specs/recon/20261215-t-10331PGG-piece4-map.md` (section 4 lists every finding that names a piece 4 path; section 6 is the W-564PGG table). The verdicts: `forge/specs/reviews/20261214-pr101-g2-free-path.md` (findings 1, 2, 3, 4, 12, the test notes, note 4d), `...-g4-story-run-cli.md` (findings 1, 6, 10, 12), `...-g1-safety-install.md` (findings 11, 12, 14), `...-g3-story-kernel.md` (finding 1).

## Rulings already made (decided by the Lead, until the owner's word)

1. g4-F1, g4-F10, g3-F1: the text of `context/context.go::render` and the START.md free section name only verbs the shipped CLI has at this piece: the stage-free free record is opened and read by the piece 3 `factory record` verbs (`record_cli.go::recordSyntax`); no `story start`, no `--route none` and no "only add rows with a real stage" sentence stays (piece 3 ruling 1: the free record is stage-free). The story.go and `record.StartLocal` parts of g4-F1 are piece 6.
2. g4-F1 "one predicate treating FACTORY_STORY as the free ticket": work-list record L-459PGG is taken into this round (cmd `project.go::freeTicket` becomes `local.FreeTicket` in `local/caller.go`; `InLaunch` and the install presence read call it; context and collect use it where they read FACTORY_STORY). The record closes with this round.
3. g2-F1: a knowledge error never withholds the context: render prints `project knowledge: unavailable -- <reason>` with its door and keeps every other part; the command still succeeds (acting is never hindered).
4. g2-F4: the role lines and the host-control line leave Go code for data (the free row the context already reads, or a column the draft names); the host-control line is conditioned on the host profile's status, never a fixed "UNPROVEN" pilot line.
5. g4-F12: one argument parser per tool: collect exports its parser as context exports `ValidArgs`; `cmd/factory/main.go::checkCollectArgs` calls it and the twin parse goes; usage errors exit 2 on stderr before any project opens.
6. g1-F12: collect resolves page paths by the one resolver `paths.Rel` (C4-15); `filepath.Abs` plus case-sensitive compare goes.
7. g1-F14: a row at exactly 1 MiB of non-space input is accepted and 1 MiB plus one byte refused.
8. g2 note 4d: context's pointer prints absolute page paths.
9. `factory/data/knowledge-keys.yaml`: the `"context":"C3-2"` mark leaves `pending_readers` (rows walk W1 says the reader is built).
10. g4-F6 (second brief builder) left with LocalStage for piece 6. Not in this round.
11. Every fix carries its tests (each kills a mutant of what it pins); tests pinning role text read the data row's own text (g2 test notes); nextTicket gets rows at 64 bytes and beyond; go_checks all jobs 0 findings.

## Forks for the designer (return each as a question with a recommendation; do not decide)

- F-a (g2-F2): nextTicket past 64 bytes refuses every later start forever. Options from the verdict: skip held names whose successor passes 64 bytes, or refuse the named start with the door "name a ticket with --story". Say which keeps the next-day resume of W-564PGG and its cost in nonblank code lines.
- F-b (g1-F11, g2-F3, g2-F12): collect's launch branches are unreachable through `project(collect.Run, true)` and check FACTORY_KIND only. Options: open collect path to launches with the launch check through `local.LaunchField`, or cut the branches and their rows (they return with the piece whose caller needs them). Say which path of W-564PGG loses evidence under each.
- F-c (agent-led fallback): the map finds nothing in piece 4 for the path where the agent leads a story itself, and context's text names the story route. Options: a context line for that path now (which verbs exist at piece 4), or nothing until piece 5 (agent-led story path). Recommend one.
- F-d: `collect.finish` prints "path_end not recorded" on a journal failure and keeps the path file. Is the next-day resume intact (what reads the path file without its end line)? Fix here or say why not.

## What the draft holds

- Nodes by disjoint owns (at most 4 per code critic topic), each with: findings it closes (by verdict key and ruling number), file and function, expected behaviour, a test per item, edges (limits, empty and absent inputs, conflicting requirement pairs, artifacts it creates), `project differs:` and `free agent:` answers, and an estimate of nonblank code lines added and removed.
- For each W-564PGG path (free request, story flow, agent-led fallback): what piece 4 makes keep evidence and resume the next day, and what waits for which piece.
- Seams between nodes (one writer per shared file; cmd/factory/main.go and project.go have one writer).
- Each node's DoD names every go_checks job and the base-comparing ci.py jobs (words, size, rule-cuts, refs, pages, suppress, vulture, lint, universality, secrets), per the split plan's lessons.
- Size: at most 40,000 bytes.

## Readers of the touched files (dispatch.py context --all --owns, run in /home/user/wt/t-10333PGG at 4a6b222b; a file-name search, archive hits left out)

- factory/tools/context: 300 outside owns; live: factory/RULES.md, factory/craft/questions-to-person.md, factory/craft/requirements.md, factory/data/craft-pages.yaml, factory/tools/host_adapter/adapter_test.go, factory/tools/journal/journal_test.go, factory/tools/knowledge (cli.go, keys.go, knowledge.go), and more under forge/.
- factory/tools/collect: 125; live: factory/craft/requirements.md, factory/data/craft-pages.yaml, factory/tools/pages_check/pages_check_test.go, forge/FACTORY.md.
- factory/START.md: 47; live: cmd/factory/project_test.go, data/craft-pages.yaml, tools/install (install_test.go, state.go, tree.go).
- factory/data/knowledge-keys.yaml: 27; live: knowledge/keys.go, knowledge.go, knowledge_test.go.
- factory/data/assignments.yaml: 1 (forge/mechanisms.json); code joins the name, so the search misses Go readers: the draft names them by symbol.
- cmd/factory/main.go: 6 (forge/tests test_budgets.py, test_factory_build.py, test_rule_cuts.py); project.go, journal.go, tickets.go, install/install.go: archive only; local/caller.go: 0.

## Facts

- The cut head 4a6b222b: go test ./... ok; go_checks fmt, vet, mod, dead, staticcheck, errcheck, clone, cognitive, crap, crap4go rc 0; ci jobs words, size, rule-cuts, refs, pages, suppress, vulture, lint, universality, secrets, tests, factory-build ok (journal accept of t-10333PGG, witness field).
- `rows walk` exits 1 at the cut head: W1 for the context pending mark plus 11 not-built lines of pieces 5-7 readers (same witness).
- `context.go::render` text at the cut head: "open a local record once with factory story start --story <ticket> --route none --mode live. Read with factory record load --story <ticket>. Only add rows with a real stage and source." (grep of the tree).
