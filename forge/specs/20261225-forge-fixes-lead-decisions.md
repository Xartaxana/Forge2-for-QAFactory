# Forge fixes from the retros of 25.12.2026 (cloud track): decisions taken without the owner

Session 835fb781-a918-5e89-b2b0-bea3507683cd, branch `claude/wizardly-edison-j54heo`. The owner's word W-816CWD. The
session's actual model is the Architect's (`claude-fable-5-2`, read from the host's session data), so by COORDINATOR
(Tiers and roles) and `forge/CLOUD.md` it IS an Architect session doing a Lead's track: journal lines `--by architect`.
Every item is reversible and "decided by the Lead, until the owner's word". Nothing here was merged or pushed to `main`.

## State (kept current; the next context starts here)

| class | what | state on `main` b5327136 (measured) | task, branch | state |
|---|---|---|---|---|
| A | limits learnt only from a refusal | worklist `add`/`set` help: there (round 3). journal `--help` 300: there; event list and `next:` hint: not there. dispatch 200 of a requirements line, `file://` form: not there. `words.py add --help` fields: not there. `already closed`: there (`written; ...`, round 4). `owns check not judged` with a critic prepare: not there | t-11080RIL (journal.py, a1bedd41), t-11081RIL (worklist, words, dispatch, 175f924f) | builders returned; code critic running under t-11080RIL, verdict `forge/specs/reviews/20261225-forge-fixes-store-tools-review.md` |
| B | `worklist.py show <id>` | not there | t-11081RIL (175f924f) | with the critic of class A |
| C | `foreign_write.py` | merge door: there since c05c46a9. `-C <literal>`: read right (27 shapes). `-C $VAR` or `~`: refused with a door that does not say why. Caller in the journal note: not there | plan `forge/specs/20261225-forge-fixes-hook-plan.md` with its Amendments; plan critic t-11083RIL `fit_with_fixes`, accepted; builder t-11087RIL | builder running |
| D | `retro.py` git-hooks counter | own file since L-650BVV; the frozen shared file is still read by window as own | t-11082RIL | builder running |
| E | L-649EEQ | fixed by L-654BVV (fcf865d0: `ci.py::branch_base`, `pre-push::push_base`) | none | close the record with that commit |
| F | `forge/CLOUD.md` | the Go refusal names `GOTOOLCHAIN=<pin>` (round 4); the refs door names both exits (round 4); Python 3.12 in PATH: there (First command). Two short lines still added (D3) | branch `w/forge-fixes-texts`, commit feb310de (worktree `/home/user/wt-f/texts`); critic t-11088RIL | critic running |
| G | `critic.md` | staticcheck: not there (runs here in 33 s with `GOTOOLCHAIN=go1.26.12`); Q1 to Q12: there (round 4) | the same commit feb310de | critic running |
| H | re-prepare owns (L-658BVJ); edges number; estimate words | not there; the requirements line names 19 to 21 with no ceiling; not there | draft `...-reprepare-draft.md` (t-11077RIL); the number in t-11081RIL; estimate words on `w/forge-fixes-texts` | plan critic t-11084RIL running |
| I | snapshot's git status | not there | t-11082RIL | builder running |
| J | traps: mailbox snapshot, judging texts (L-667CWD part 1) | not there | draft `...-traps-draft.md` (t-11078RIL) | plan critic t-11085RIL running |
| K | example env rewrite (D-124CWD) | not there | draft `...-env-draft.md` (t-11079RIL) | plan critic t-11086RIL running |

Scratch (not committed): `/tmp/claude-0/s/850366463201/scratchpad/lead-probes/` (hook probes `fw_probe*.`, headers `hdr/`).
Builders' worktrees: `/home/user/wt-f/<task>`, branches `w/<task>`, cut from `origin/main`.

## Decisions

- **D1. The recon was done by the coordinator, with a `dispatch_skipped` line.** Each of the eleven classes was
  confirmed on `main` by one run of the tool's help or refusal, or by a probe; a scout has no shell. Undo: none needed.
- **D2. Class C got no designer: the plan is the coordinator's own file, read by a plan critic.** Measured: two of
  the three reported defects are not on `main` (the merge door since tools round 4; a literal `-C` is read right), the
  third (`-C` with a variable) stays a refusal with a clearer text, and the caller is named. No verdict of the hook
  changes. Resolving a shell variable in the hook was NOT done: it would make something pass that is refused today,
  on the evidence of one session. Undo: build the variable model as its own card, with a designer.
- **D3. Class F: two short lines go into `forge/CLOUD.md` although the tools already print both doors.** The task
  names them; the page is read only by a cloud coordinator; the refs line is a planning lesson (which card id a
  builder's new file may name) that the refusal meets too late, at the push. Undo: drop the two lines.
- **D4. The number of edges: 18.** Two builders were cut at 258K and 260K tokens with 19 to 21 edges (retro
  01ef0c08); the ceiling is the largest number below both cases. It stands in the one line `dispatch.py new`
  already prints (requirements), not in COORDINATOR: a rule stands once, and that line is met at the dispatch. `new`
  counts and refuses nothing (no gate without a leak). Undo: edit the number in that line.
- **D5. Class E is closed with no code.** `ci.py::default_base` and `pre-push::push_base` take the merge base since
  L-654BVV (pull request 238); the record L-649EEQ stayed open. Undo: none.

## Rulings on the drafts' forks (ruled once; the plan critics and the builders read them here)

- **H (draft `20261225-forge-fixes-reprepare-draft.md`).** F1: A, a newer prepare supersedes the earlier prepares OF
  THE SAME ROLE only. Measured in the journal of session 01ef0c08: 4 re-prepares that dropped owns (t-11034EEQ twice,
  t-11044EEQ, t-11046EEQ), each builder to builder. F2: A, the one clause of the `held:` door that becomes false is
  changed. F3: A, the accept's owns check keeps reading every prepare; `journal.py` is not touched by this node.
- **J (draft `20261225-forge-fixes-traps-draft.md`).** F1: (a), the second reader is two dispatches too. F2: (a),
  both words are shown and the later one counts: the open part reads more evidence than the blind words.
- **K (draft `20261225-forge-fixes-env-draft.md`).** F1: (a), a card that names no patterns gets no rewrite and one
  printed line; the card test covers MyBooks. F2: (a), all 23 cards that clone MyBooks get the line. F3: (a), local
  hosts and plain `http(s)` addresses stay; a password beside a local host is replaced.
