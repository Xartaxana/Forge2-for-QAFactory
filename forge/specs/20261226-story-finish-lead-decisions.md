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

## Item 1: one `tests` launch per stand (card L-672CWD), forks of the draft t-11112PEF

Spec: `forge/specs/20261226-story-finish-cost-spec.md`.

- **LD-7 (fork F1). The group of checks is the stand, by data and text; no Go statement changes.** The planner makes one group per stand (`groups_max` 2 -> 1 on the `tests` row, now "the most groups for one stand"); the leader already launches `tests` once per group name. Left: groups stay themes and one launch leads several groups of a stand (about 90 to 130 lines in `story.go`, `story_gate.go`, `next.go`, `run.go`, `record_cli.go`, the designer's estimate). What it changes against the track's brief: the brief said results stay written per requirement group; under the option taken the group word in the record is the stand, so two themes on one stand no longer carry two group names, while every result, run and evidence row stays tied to its check and requirement. Reason: W-794CWD (little code); the option is undone by one number and two sentences.
- **LD-8 (fork F2). No code holds the planner to one group per stand.** A plan that still splits a stand is led, never refused; the third pass shows whether the text is enough. Left: a debt at the plan's exit (about 25 lines and a new gate row).
- **LD-9 (fork F3). The gate of `tests` is left as it is.** A launch that ends with a row in every section but no result for some checks passes, as today; the report names those checks not proven; the tester's text ends with "go through this brief's list before you end". Left: G4 asks a result per obligation, which is node N6, not built now. For the third pass: count the checks left without a result.
- **LD-10 (fork F4). `forge/FACTORY.md` is corrected in the same pull request, three places**: section 11's row on groups at the tests stage (it names a field `parallel_max` that does not exist and the number 2) and the two mentions "by requirement groups" of section 3. This is a change of the owner's design document: it is listed here for the Architect and for her. Left: the document untouched until she reads it.
- **LD-11. LD-5 after LD-7.** A launch leads exactly one group, so "once per launch" and "once per group" are the same: the tests critic's brief lists the checks of the one group its launch led.

Question left for whoever holds the run (estimate, not verified): the carriers say pass2-story-2 had two `tests` conversations, not that they were two groups; a gate's return or a cut makes a second conversation too, and this node would not remove that one. Command, in the run's folder: `grep '"kind":"stage_start"' stages.jsonl | grep '"stage":"tests"'`, then read `group_name`, `returned`, `cut`. The design does not rest on the answer; the expected saving does.

## Items 2 and 3: the deep look in `product` and three text fixes (cards L-359JGZ, L-673CWD), forks of the draft t-11113PEF

Spec: `forge/specs/20261226-story-finish-texts-spec.md`.

- **LD-12. The deep look reaches the performer of `product` inside its own launch, by text; node S1-10's separate `explore` launch is not built.** The page's name comes through the slot `test_page`, as in `plan` and `tests`; no code. Left: S1-10 as written (about 40 code lines and one more launch per story, placed before the gate of `reds`, after the stages where eight of ten losses happened). The idle row `explore`/`reds` stays, read by no code.
- **LD-13 (fork F1). How deep: every target gets its first look, then the page is used on the main targets and on the later acts that take what the change made.** Left: the whole page on every target (dearest), or the page only named (the pass showed a page handed with no order gave two stories different norms).
- **LD-14 (fork F2). A question the work can go on without is asked at once through the existing door `factory free ask --bug`, whatever it is about; text only.** Known cost: the record's `questions` row says `form` `bug` for such a question, and the flag's name is narrower than its use. Left: a neutral flag beside `--bug` (about 10 code lines and tests), or a plain `ask`, which in live holds the next stage.
- **LD-15 (fork F3). The chat line `part_done_led` keeps the word "stages".** It is the chat, not the report or a bug file, and F5 did not name it. Left: reword it, which changes the free road's pinned prints.
- **LD-16. The spec also corrects `forge/FACTORY.md` sections 3 and 9** for the look at stage 2; the same class as LD-10, listed for the Architect and the owner.

Noted from the draft, for the Architect: the brief's case for fix 3 was wrong in one point. Card 18 of story 2 (RED-11) was asked, but after the report (`measure/runs/20261225-story-thin-2/questions.md`), too late to become a bug; so fixes 1 and 3 are one failure met twice.
