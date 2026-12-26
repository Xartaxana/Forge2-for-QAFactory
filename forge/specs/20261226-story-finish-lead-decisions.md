# Story finish for release 2.0.0: decisions of the track's Lead (26.12.2026)

Track: cards L-672CWD, L-359JGZ, L-673CWD and L-335JGZ (its critic part), pull request 309 against `w/story-flow`. The session leads the track on the Architect's model from a cloud host; its journal is `logs/journal/a47139c6-1fa9-5e1a-9975-c72b0bf9ded1.jsonl`. The Architect on the owner's computer checks this list (the owner's word of 25.12.2026 on decision lists).

Everything below is **decided by the Lead, until the owner's word**. Each item names the option taken and the one left, so it can be undone.

## Base and scope

- **LD-1. The work branch is the session's own branch `claude/nifty-newton-eadiml`.** The host lets this session push that branch alone. It stood at `main`; `origin/w/story-flow` was merged into it, which gives the same tree as merging `main` into a branch cut from the story branch. Left: a branch named `w/story-finish-1226`.
- **LD-2. The merge of `main`: the reply count of D-136CWD holds on both roads.** `main` counts, per brief, the replies that brief held (`replies` of its `stage_start` row) and prints "reply used" only of those. The story branch had rebuilt the brief maker. Taken: the count starts in the one brief maker (`run.go::brief`) for a story too, so a story's last print follows D-136CWD; a bug-or-not question keeps the story's own print (`bugEnd`). Left: a story's rows carry no `replies` field and print as before the fix. Reason: one way on both roads (factory/RULES.md, One action, one way, everywhere); `go test ./tools/free` passed unchanged on the merged tree.
- **LD-3. Item 4 (the critic, node N8) came after the start, by a message from the Architect's session**, citing the owner's word W-837CWD and decision D-142CWD. Neither record stands in this branch; both are cited by id and were not read by this session. The item is built as its own node, in the same pull request.

## Seams between the items (ruled before the drafts)

- **LD-4. One writer at a time** for `factory/data/stages.yaml`, `factory/data/assignments.yaml` and `factory/tools/free/story*.go`: items 2 and 3 first (one builder), then item 1, then item 4.
- **LD-5. The tests critic's unit is the launch, never the requirement group.** After item 1 a `tests` launch may lead several groups of checks. The critic of `tests` is handed once per launch, after that launch's gates are met; its brief lists the planned checks of every group the launch led, under each group's name; a finding names the group it is about. Left: one critic per group, which would bring back the launches item 1 removes.
- **LD-6. Item 1 builds the first half of the cost node only.** `sources`, `product` and `plan` stay three launches (the owner's word W-834CWD); nothing of the second half is designed.
