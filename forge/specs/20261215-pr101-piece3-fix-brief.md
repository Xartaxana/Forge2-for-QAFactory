# Brief: fix round of piece 3 of the PR 101 split (story kernel: record, rows, exit_check, gate table)

Lead brief, 15.12.2026, for the designer. Plan: `forge/specs/20261214-pr101-split-plan.md`. Owner's words: W-564PGG (three paths, evidence kept on each, work continued the next day; split only without losing work), W-550CZK (free request first), W-570PGG and W-572PGG (the factory writes its documents and evidence to its default place; only the person changes it).

## What is under review

The piece 3 tree is `/home/user/wt/t-10312PGG` (branch `w/t-10312PGG`, head `895ce1a0`, accepted cut t-10312PGG). It adds `factory/tools/rows`, `record`, `exit_check`, `pages_check/due.go`, the data files gate-rules, record-schema, empty-outcomes, routes, stages, launches and hook-points, and the cmd commands rows, record and exit_check. The cut's trim list (what went to pieces 4-7) is in the journal accept of t-10312PGG and in the builder hand-back: record.go (Record, Entry, Row, Commit, Read, checkBatch) and local_route.go (StartLocal, ResumeLocal, AdvanceLocal) went to piece 6, record.go keeps only `present`; LocalPrefix went to piece 4; WithLive went to piece 5; the rates.yaml check went to piece 7.

The map of the piece is `forge/specs/recon/20261215-t-10311PGG-piece3-map.md` (section 7 lists every finding that names a piece 3 path; section 9 is the W-564PGG table; section 10 the forks). The verdicts: `forge/specs/reviews/20261214-pr101-g3-story-kernel.md` (findings 1-8 and the seam notes), `...-g4-story-run-cli.md` (findings 1, 3, 8, 11, 12), `...-g2-free-path.md` (finding 7 and the test notes on TestGateTable), `...-g1-safety-install.md` (finding 15). go-crap at the cut head: 9 reds (recordQuestion, CheckHookTable, valid, validShape, ReadBounded, checkItem, derivedFrom, checkRoute, checkHeader).

## Rulings already made (decided by the Lead, until the owner's word)

1. g3-F1: the route-none record becomes stage-free: its rows name no stage, its sections come from record-schema only, and it can hold what START.md asks a free request to leave (plan, evidence, changes, open questions, next step). The other option of the verdict (dropping the free record) is not taken: W-564PGG asks for kept evidence and a next-day resume on the free path, and the free record is that carrier.
2. g3-F2 and g4-1 left this piece with record.go and local_route.go (piece 6). Not in this round.
3. g3-F3: one reader of record-schema.yaml (record exports it; rows walks the result; recordSchema and recordSection go) and one semantic validator of gate-rules.yaml (in pages_check; rows/walk.go calls it). g2-F7 (dueHead, SupportedPilot, knownRule holding the gate table in code) is fixed in the same node.
4. g3-F5 and g4-3: stage roles and reader status move to data columns (stages.yaml, knowledge-keys.yaml, record-schema header); no stage or route literal stays in record, rows or exit_check code except as a test input.
5. g1-F15: hook-point floors read from the table; DecodeJSON; the write keeps only profile, sha and marker.
6. Every fix carries its tests; crap reds go to 0 by tests or by the fix removing the function; mutation probes M1 and M2 of the g3 verdict get killing rows.

## Forks for the designer (return each as a question with a recommendation; do not decide)

- F-a (g3-F4): X7 from the shipped CLI and the person's door. Options from the verdict: a data row door and routing X7's unknown by its `on_unknown`, or no X7 branch until an issued list exists. Name what the trusted person-answer writer (record L-450PGG, open) changes in each option.
- F-b: how a free request opens its stage-free record in pieces 3-4 when `story start` (cmd story.go) arrives only with piece 6: a `record` subcommand in piece 3, or the record opened by `context --free` in piece 4, or another road. Each with its cost in nonblank code lines.
- F-c (g3-F6): which of pause.go, local_late.go and history.go's late derivation stay. The verdict counts about 600 lines as rehearsal machinery; W-564PGG needs pause and resume on every path. Say per file: kept (which path uses it) or moved to piece 6 (which caller).
- F-d (seam note): empty-outcomes.yaml lets a story with no sources and no requirements reach complete; a data question against P23.
- F-e: g4-11 (storyFile.read re-validates every field on every command): fix here or a node of its own.

## What the draft holds

- Nodes by disjoint owns, each with: findings it closes (by verdict key), file and function, expected behaviour, a test per item, edges (limits, empty and absent inputs, conflicting requirement pairs, artifacts it creates), `project differs:` and `free agent:` answers, and an estimate of nonblank code lines added and removed.
- For each W-564PGG path (story flow, agent-led fallback, free request): what this piece makes keep evidence and resume the next day, and what waits for which piece.
- Seams between nodes (one writer per shared file).
- Size: at most 40,000 bytes.

## Readers of the touched files (dispatch.py context --all --owns, run in /home/user/wt/t-10312PGG at 895ce1a0; archive hits left out)

- factory/data/record-schema.yaml: 42 outside owns; live: factory/craft/exploration.md, factory/craft/levels.md, factory/tools/record/contract.go, fields.go, factory/tools/rows/package.go, rows_test.go, walk_test.go, forge/mechanisms.json.
- factory/data/stages.yaml: 45; live: record/fields.go, rows/package.go, rows.go, walk.go, forge/FACTORY.md, forge/mechanisms.json.
- factory/data/gate-rules.yaml: 52; live: exit_check/contract_test.go, rows/package.go, rows_test.go, walk.go, walk_test.go, forge/budgets.json, forge/mechanisms.json, forge/tests/test_budgets.py, forge/tools/size_ratchet.py.
- factory/START.md (piece 4 file, not in this tree): 46; live: cmd/factory/project_test.go, data/craft-pages.yaml, tools/install (install_test.go, state.go, tree.go).
- record/storage.go, edit.go, pause.go, rows/walk_data.go, pages_check/due.go: 0 outside owns.

## Facts

- The cut head 895ce1a0: go_checks fmt, vet, test, dead, staticcheck, errcheck, clone, cognitive rc 0; crap rc 1 with 9 findings (Lead run, journal accept of t-10312PGG).
- `rows walk` exits 1 in this tree: readers of pieces 4-7 are absent (builder hand-back t-10312PGG).
