verdict: fit_with_fixes

# t-2102 critic verdict 2: wl-1 carry-quote recovery (PR 6, branch `codex/t2102-carry-quotes` at 4a590b6, base 33a88c3)

blocking findings: 0; fix before merge: 2 (N1, N3); non-blocking: 2 (N2, N4)

## Verdict lines
- Q1 F1-F10: fit -- all ten fixed at 4a590b6 with the exact windows the earlier review proposed; N1 of that review is closed on main (see table)
- Q2 quote truth on current main: fit_with_fixes -- 379 quotes in 373 rows: 378 exact, 1 not found (FR-255, N1), 0 file missing; all 378 exact also on their cited line
- Q3 other columns: fit -- 0 rows with any cell but `note` changed; ids and row sets equal per file
- Q4 merge and tools: fit_with_fixes -- merge clean; `refs.py check` green; `rule_cuts.py --base main` red with 9 fragments, all a stale-base artifact (N3)
- tests: none -- data-only diff (6 carry ledgers)
- DUPLICATION AND CONSISTENCY: none found -- diff --stat lists only forge/specs/recon/carry/forge-{roles,rules}.{1,2,3}.md; no reader, writer or helper
- CODE QUALITY: none found -- no code in the diff
- one road: none -- no shared mechanism touched
- VARIETY / architecture: none -- no AR-n touched; no producer or reader changed
- hygiene: CRLF kept (forge-rules.3.md has 110 CR on main and at 4a590b6; `git diff --check` "trailing whitespace" hits are those CRs, pre-existing)
- class completeness: the P5-rewording axis walked over every quote whose cited line differs between 33a88c3 and main (4 quotes, 3 rows: FR-179, FR-255, FR-263); the cut-window axis (F8/F9 class) walked by a scan of quotes ending on a function word (31 hits, N4); the 21 non-F rows re-windowed versus 9800b88 read by hand
- probe: none -- data-only gate, no new behaviour

## Q1: F1-F10 of t-2102-wl1-quotes
| item | status at 4a590b6 | evidence (note cell, quote exact on current main) |
|---|---|---|
| F1 FR-1073 | fixed | `forge/COORDINATOR.md:82 "The sweep unit is the enclosing structural block, ..."` |
| F2 FR-1074 | fixed | `forge/COORDINATOR.md:82 "The sweep is an ENUMERATION with a verdict per neighbour ..."` |
| F3 FR-120 | fixed | two quotes on factory/RULES.md:12: "called for a problem and never to run a command (P3)", "it settles the problem itself before it asks a person" |
| F4 FO-147 | fixed | `critic.md:66 "only after the builder handed back; no fix round, merge or worktree removal ..."` |
| F5 FR-33 | fixed | `COORDINATOR.md:172 "A checklist miss exposed by a reject or a finding is a spec defect ..."` |
| F6 FR-32 | fixed | `COORDINATOR.md:172 "(5) freshness: ..."` |
| F7 FR-1139 | fixed | both halves: `COORDINATOR.md:131 "the Lead tells the owner once per session ..."`; `COORDINATOR.md:39 "Lead-class work is queued for the Lead as a work-list record"` |
| F8 FR-2079 | fixed | `COORDINATOR.md:108 "of the environment block and only it (one look before the first link; ..."` |
| F9 FR-190, FR-256, FO-2034, FO-2066, FR-1140 | fixed | the five proposed windows, each exact |
| F10 FO-1111 | fixed | second quote `scout.md:9 "a fork is reported as a fork, never closed by a recommendation"` added |
| N1 FR-1118 | closed on main, not applicable to this branch | main row is `carried-differently` (Lead, 27.11.2026); 4a590b6 leaves FR-1118 untouched (the only row changed by 9800b88 and not by 4a590b6) |

Recovery fidelity: of 373 changed rows, 352 equal 9800b88's note up to line numbers; the 21 others are the 14 F-rows plus FR-179, FR-253, FR-263, FR-1010, FR-1060, FR-1134, FR-1144, re-windowed because their carrier text changed (host bindings, P5). The 8 rows still holding `candidate drop` at 4a590b6 are exactly FO-47, FO-48, FO-51, FO-74, FO-1089, FO-1105, FO-1121, FR-63 (wl-10).

## Findings
N1. fix before merge. Row FR-255 (forge-rules) -- quote `factory/RULES.md:11 "a person is asked only for access they can give, with three answers: not needed, here is how to get it, here it is as text"` is not in current main: the P5 rewording (9e294ed) made it a sentence start, main reads "A person is asked only ...". Case-only miss; the rest of the window is byte-equal. Smallest fix: capital `A` in the quote. This is the only quote broken by the P5 rewording.

N2. non-blocking; proposed node, owner the Lead (status cells are outside this DoD). FR-179 ("Data is read by every route; an LLM agent is never a read route") and FR-255 ("After every route is tried the person gets three answers") carry an "every route" rule that P5 no longer states: main forge/PRINCIPLES.md:14 says "obtained by a sufficient authorized route" and "Try relevant alternatives for a material gap", and "An LLM agent is not a read source" is now qualified by "the performer may retrieve the original ... via authorized project tools". The FR-179 quotes ("API, SSH or git"; "An LLM agent is not a read source") are true text but the re-window dropped the "every route" clause that no longer exists, so `carried` overstates the carry. Proposed: `carried-differently` for FR-179 and FR-255, the Lead's decision (matches the handoff's FR-179 re-check). FR-263 ("API, SSH, browser") still carries; fit.

N3. fix before merge. `python -B forge/tools/rule_cuts.py --base main` in the branch tree exits 1 with "cuts: 9 fragments, 0 ids gone, 0 covered". Every fragment is main's own newer text absent from the stale branch tree (P5 sentences in factory/RULES.md::Refusals and doors and forge/PRINCIPLES.md::Principles, the plan_spec line in forge/COORDINATOR.md::Owner's words and questions); the commit touches no rule file. Control: `--base 33a88c3` exits 0, "cuts: 0 fragments". Smallest fix: rebase onto main (no conflicts, below) and re-run both tools; then N1 can be checked in the same tree.

N4. non-blocking. Cut-window residual (F8/F9 class): FR-253's new window `forge/COORDINATOR.md:29 "Use the active host's bindings. In Claude Code, the Lead model is set in"` stops before the object; extend through "`.claude/settings.json` and the other roles in `.claude/agents/`". FR-2005 (`COORDINATOR.md:101 "... committed by the"`, from 9800b88, missed by the earlier sweep) loses "Lead", the rule's subject of the commit; extend by the next word. The scan found 31 quotes ending on a function word; the rest carry their rule inside the window (most were judged in the earlier meaning sweep).

## Spot-checks
- Quote script positive controls: the same script with every cited line shifted by +1 prints `exact but not on cited line: 378` (the line check can fail); run against the branch's own rule files (`4a590b6`) prints `exact: 379` (the not-found branch can fail on main and pass on the tree that has the old P5).
- Main identity: local main 2f18ac8; origin/main 688ad91 is its ancestor (10 commits behind); the quote run against origin/main and against the checkout on disk gives the same counts and the same single miss.
- Column index: header `| id | source | section | kind | what | verdict | where | proof | note | searched | decider | topic |`, note is cell 9.
- Tree untouched: `git -C C:/QAFactory/forge2-wt/t-2102q status --porcelain` empty before and after.

## Trail
- Scripts in C:/Users/i_mas/AppData/Local/Temp/claude/57a17d91168f4ad2/0e4776ae-4a66-4981-9aad-e6105568537c/scratchpad/r2/: q.py (per file, parses rows at main and HEAD, keys must match, lists cells that differ, extracts every `path:N "quote"` of a changed note and checks it as a substring of the rule file at a given ref, then on line N), moved.py (quotes whose cited line differs 33a88c3 vs main), vs.py (4a590b6 vs 9800b88 notes, line numbers normalised), show.py, tail.py.
- `python -B q.py main`, verbatim:
  `files 6 changed rows 373 quotes 379`
  `{'exact': 378, 'not found': 1}`
  `rows with a column other than note changed: []`
  `changed rows with no quote: []`
  `('notfound', 'FR-255', 'factory/RULES.md', '11', 'a person is asked only for access they can give, ...')`
- `python -B q.py main 1`: `{'exact': 378, 'exact but not on cited line': 378, 'not found': 1}`; `python -B q.py 4a590b6`: `{'exact': 379}`; `q.py origin/main`, `q.py disk`: as main.
- `python -B moved.py`: RULES.md:11 FR-179, RULES.md:11 FR-255, PRINCIPLES.md:14 FR-179, PRINCIPLES.md:14 FR-263.
- `python -B vs.py`: `changed rows equal to 9800b88 up to line numbers: 352`, `differ: 21 [...]`, `rows changed in 9800b88 but not in 4a590b6: ['FR-1118']`.
- `git merge-tree --write-tree --name-only main HEAD` -> `06027baa...`, exit 0, no conflict list; same against origin/main, exit 0.
- `python -B forge/tools/refs.py check` (branch tree): `refs: green`, exit 0.
- `python -B forge/tools/rule_cuts.py --base main`: exit 1, `cuts: 9 fragments, 0 ids gone, 0 covered`; `--base 33a88c3`: exit 0, `cuts: 0 fragments, 0 ids gone, 0 covered`.
- `git show main:factory/RULES.md` line of P5: "... A person is asked only for access they can give, with three answers: ..."; `git log 33a88c3..main -- factory/RULES.md forge/PRINCIPLES.md`: 9e294ed.
