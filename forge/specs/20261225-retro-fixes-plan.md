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
State at 25.12.2026 03:15 UTC, the end of the track. Verdicts stand under forge/specs/reviews/20261225-<task>-*.md.
| item | what | task | state |
|---|---|---|---|
| A1 | one `door:` line after base findings of a branch behind its base: worklist, carry, refs, price, ratchets, size_ratchet, rule_cuts, ci check | t-10993AQF, topic branch w/t-11000AQF | accepted; pull request 214 |
| A2 | foreign_write.py judges the repository really targeted (L-642XKW) | t-10994AQF, branch w/t-10994AQF | accepted on re-review 4 after five fix rounds (decisions 26, 30, 31); pull request 220 |
| A3 | --no-show-signature in every git log reader (L-643HJZ) | t-10995AQF, topic branch w/t-11000AQF | accepted; pull request 214 |
| A4+B4 | dispatch.py: `header <task>`, the requirements block, the fact line of the held refusal, the signing clause | t-10996AQF | accepted; pull request 205, on main (merge 4fd13cce) |
| A5 | journal.py note limit | none | nothing to build: the refusal already names the length and the limit |
| B1-B3 | rule texts: critic.md, builder.md (and the designer.md twin), COORDINATOR.md | t-10998AQF | accepted; pull request 204, on main |
| C1+C2 | forge/CLOUD.md, forge/tools/cloud_start.sh, the pointer line, the mechanisms rows | t-10997AQF | accepted; pull request 206, on main |
| D | the store revert check (L-642HJZ): spec, node N1 built in landing.py | t-10999AQF designer, t-11001AQF builder | accepted; pull request 209, on main; the nodes left: L-647AQF |

## Pull requests
- 204, 205, 206, 209: landed by the Architect session in pull request 212 (merge 4fd13cce).
- 214 tools (w/t-11000AQF): A1 + A3 and their classes; green, ready, waits for the Architect.
- 220 foreign_write (w/t-10994AQF): A2 alone (a safety hook); waits for the Architect.
- 211 records, from the session branch claude/jolly-brown-3s9u4k: the journal, the reviews, this plan, the decisions file, the
  specs, the work-list changes (L-642XKW, L-643HJZ, L-644XKW, L-642HJZ closed; L-646AQF for the owner; L-647AQF and L-650AQF for
  work left), the retro. It is the ONE pull request that touches forge/worklist.yaml; it lands last.
