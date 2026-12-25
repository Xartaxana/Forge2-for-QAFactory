# Scout t-11098CWD, 25.12.2026: story flow part S2, what the thin cut built and what is left (final message, verbatim)

Root F = C:/QAFactory/forge2-wt/story-read/factory/ (paths relative to F). Built state from the build-decisions file (steps 2-4 merged: PR 213, 232, 240; decisions 35, 58, 60), confirmed by code hits.

C4-2 | built N1: gate rows G1-G5, S2.1 presence (data/gate-rules.yaml; tools/exit_check/predicates.go::leavesFilled; tools/free/story_gate.go::storyProblems) | left: N5 limits (A13), N7 second return, N8 critic and notes (A34), N9 probe (A22) | dropped: none
C4-3 | named only in S2 header and frame group (2); no node text in the files | built: none attributed | left: none attributed | not found as a node
A3 | left: N11 late requirement; no hit for unconfirmed or openList; found_while is a schema field only | built: none
A28 | left: N12 group hold, ask --follows, handed | built: none; N4 (bug question holds no work) is adjacent, not A28
C3-3 | built N1: rows G1-G5 (no G6: S2 r2 item 1 "no G6") | left: N5 reasons and red causes (no hit for red_causes), N6, N10 reds stop
L-419PKP | not in S2 or S2-later (grep 0); frame R7 gives cases to S1 (leads) and C (fields) | built S2 node: none | code: no author check in a gate; record stamps author pair (tools/record/edit.go::author); exit_check/trace.go::executionGap checks cases links only

Built by step: N1, N3 (data/empty-outcomes.yaml change_unreadable), verb exit check (tools/free/story_gate.go::ExitCheck, cmd/factory/exit_cli.go): step 2, PR 213 (dec. 35). N2 (tools/record/edit.go::AddTool; writer tool in data/record-schema.yaml): step 3 (dec. 14). N4 (tools/free/ask.go::bugPart; story_rows.go::bugDoor; method bugReplies): step 3 rest, PR 232 (dec. 58).
Changed: mirror is mirror(s, rec) with error return, no out (dec. 38); bug door words moved to data/assignments.yaml (dec. 41); StoryPredicates deleted, 0 hits (dec. 26); exit check masks with knowledge.OneLine (dec. 31).
Not on w/story-flow: Q51 report exit, open PR 256 on w/story-flow-q51 (dec. 64); Q62 unbuilt (dec. 67).

Trail: Read frame-plan, part-S2, part-S2-later whole; build-decisions lines 1-32, 61-175 (33-60 not read); lead-decisions grep only (1 hit, the late-answer A3, not the card). Grep: card keys over story spec glob (42 hits, 12 files); 419PKP and C4-2/A28 control over frame, S2, S2-later (0 for 419PKP in S2); build-decisions card keys 0 (-i, control "S2" 2 hits); factory: ExitCheck, leavesFilled, storyProblems, AddTool, mirror, bugDoor, bugReplies, handCut, change_unreadable (1 each), G1-G5 ids (5), returns_max|stops_waived|follow_up_max|fix_rounds_max (0), StoryPredicates (0). No edits, so no verification run.

Not done: no git (branch state from the decisions file and working tree only); decisions lines 33-60 unread; Q51 and Q62 not read; no verdict on L-419PKP's record state (non-goal).
