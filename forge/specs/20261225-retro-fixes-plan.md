# Retro fixes track of 25.12.2026: plan and state (one-task plan)

Session 26fa1600-13ca-5175-a88e-96244a352b2c, a cloud coordinator on the Architect's model, briefed as the Lead of the track.
Source: REASONS and QUESTIONS of the retros of 24.12.2026: 8de61ba2 (branch claude/gifted-hypatia-flfxos), 810d6a4b (main),
0d704ee3 (branch claude/laughing-albattani-8rwdu5), bbaf1360 (branch claude/zen-franklin-x6aiab), a97e646a (main).
Three of the five retros are not in main: they were read from their session branches.
Rules of the track: no merge of a pull request, no push of main; no change to measure/tools/arm.py and seeded.py; no ceiling raised;
the owner is away: forks decided by the Lead stand in forge/specs/20261225-retro-fixes-lead-decisions.md.

## Environment of this session (needed after a compaction)
- Python 3.12 with the CI requirements: prefix every python command with
  `PATH=/tmp/claude-0/s/045743435767/scratchpad/cloud/venv312/bin:$PATH`.
- Helper that issues a header and adds a builder's worktree: `/tmp/claude-0/s/045743435767/scratchpad/d.sh <name> <dispatch.py new args>`;
  the whole print is kept in scratchpad/disp/<name>.txt, the header in <name>.header.txt.
- Worktrees: /home/user/wt/<task> on branch w/<task>. Accepts are written `--by architect`.
- Measured outputs for the pull request texts: scratchpad/cloud/before.txt, setup.txt, verify.txt (the cloud start script on a
  fresh shallow clone of origin: 620 commits before, 3295 after, both runs exit 0, Python 3.12.3, ci.py --local green).

## Items and tasks
| item | what | task | state at the last edit of this file |
|---|---|---|---|
| A1 | worklist.py check: one `door:` line after base findings | t-10993AQF builder, commit 57ed0268 | returned; waits for the tools critic; analog carry.py base finding not yet done |
| A2 | foreign_write.py judges the repository really targeted (L-642XKW) | t-10994AQF builder, commit 53a1a4a2 | rejected once (cause spec: a failed cd; the letter in an absent tree); critic reads the code and the fix plan F1-F5 (review file forge/specs/reviews/20261225-t-10994AQF-foreign-write-review.md); then ONE fresh fix round (header re-prepared: scratchpad/disp/a2r.txt) |
| A3 | --no-show-signature in four git log readers (L-643HJZ) | t-10995AQF builder, commit bd795a55 | returned; fifth reader forge/hooks/git/pre-push message() is outside its owns: small batch; waits for the tools critic |
| A4+B4 | dispatch.py: `header <task>` verb, requirements block in form and new --help, a fact line in the held refusal, the signing clause of a builder's duties line | t-10996AQF builder | running |
| A5 | journal.py note limit | none | nothing to build: the refusal already names the length and the limit (journal.py: "the note is %d characters, over %d") |
| B1-B3 | rule texts: critic.md, builder.md, COORDINATOR.md | t-10998AQF designer, draft forge/specs/20261225-retro-rule-texts-draft.md | running; then a critic, then the Lead applies |
| C1 | forge/CLOUD.md | the Lead | to write after C2; a critic reads it with C2 |
| C2 | forge/tools/cloud_start.sh, the pointer line of session_start.py, the mechanisms row | t-10997AQF builder, commit b087edd8 | returned; verified on a fresh shallow clone; finding: size_ratchet.MECH has no *.sh so the row is ignored; waits for the critic |
| D | spec of the store revert check (L-642HJZ) | t-10999AQF designer, spec forge/specs/20261225-store-revert-check-spec.md | running; then a critic; build only if small |

## Pull requests planned
- tools: A1 + A3 + the small batch (pre-push flag, carry.py door) on one integration branch.
- foreign_write: A2 alone (a safety hook).
- dispatch: A4 + B4.
- rule texts: B1-B3.
- cloud and records, from the session branch claude/jolly-brown-3s9u4k: C1 + C2 merged in, the journal, the reviews, this plan,
  the decisions file, the work-list changes (close L-642XKW, L-643HJZ, L-644XKW, L-642HJZ if built; one record for the owner), the retro.
  It is the ONE pull request that touches forge/worklist.yaml; it lands last.
- D: its own pull request if built.
