# Scout t-11101CWD, 25.12.2026: story flow part D, what the thin cut built and what is left (final message, verbatim)

t-11101CWD, scout, read-only. No edits, so no verification run. Part D thin cut on story-read (branch w/story-flow).

key | built in thin cut (node, path::symbol) | left for later | dropped/not found
C3-5 | D-1 report: factory/tools/free/save.go::saveSteps, factory/tools/free/gates.go::gateSave; D-2 severity: factory/data/record-schema.yaml::severity_why | D-5 Testing tab; D-6 stop documents and which is due; D-7 shown document is the critic's | -
C3-7 | D-8 default place (inside D-1): factory/data/assignments.yaml::part_save_form (answer.md default) | D-6 uses it | -
DELIVER | none | none | dropped: frame plan F8, "not in this design"
C4-7 | none | D-9 main comparison (measuring run, after thin pass) | -
A27 | D-3 seeds: measure/mybooks/seeded/seeds.sha256 (9 hashes; names fix-round.md, shot-1.png, not in spec; seed files outside tree, unread); D-4 thin pass: measure/mybooks/seeded/stage_cost.py::main, card-story.yaml, runbook.md | sections 5-7 only | -
A30 | not found | - | 0 hits in frame plan, part-D, part-D-later, build-decisions, nodes-lead-decisions
FOLLOW | not found | - | as A30
COLLECT | not found | - | as A30
L-404PKP | not a node. Spec: a bug-or-not question of any arm goes verbatim to the owner through the run's operator, her answer returns verbatim (frame plan, Success); seed writer answers no run question; seed key kept from runs (part-D sec 5). Built: "bug-or-not" phrase, 15 hits in factory/ (tools/free/ask.go, run.go, story_rows.go), not tied to a node | S2 X2 node (comparison question holds no work) | state not judged

Notes: nodes-lead-decisions "built nodes 1 to 4" are Part T (nodes 1-3) and the late answer (node 4), not part D. walkFree (S1-1) hits only the test helper rows/walk_check_test.go::walkFree; S1-1 not confirmed.

Trail: Read frame-plan 1-90; Read part-D 1-160; Read nodes-lead-decisions 1-20; Grep C3-5|C3-7|DELIVER|C4-7|A27|A30|FOLLOW|COLLECT|L-404PKP over frame-plan, part-D, part-D-later, build-decisions, nodes-lead-decisions (hits as above); Grep gateSave|saveSteps|walkFree|openList|listPart|reopened|severity_why|part_save_form|seeds.sha256 over factory/ and measure/ (1-2 hits each); Grep "answer\.md" assignments.yaml (7); Grep "bug-or-not|bug or not" factory (15); Grep Test regex over factory/tools (30 shown); Glob measure/mybooks/seeded (8 files).

Not done: part-D-later and both decision files only grepped, not read whole (per brief); seed files at C:/QAFactory/mybooks-seeds and measure/runs/20261225-story-thin not read (outside read scope); D-1 test names not confirmed (spec names none); L-404PKP state not judged.
