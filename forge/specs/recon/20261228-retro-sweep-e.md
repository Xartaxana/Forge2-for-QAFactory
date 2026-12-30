# Retro items since 2026-12-23, group E: the scout's digest verbatim (t-11274CWD)

t-11274CWD: retro entries, state today (2026-12-28). Paths are under C:/QAFactory/forge2-repo/. No edits were made, so no verification run was owed. No journal.py accept or reject was run; this handoff is the verdict.

Counts: 70 points that name a fix place (8de61ba2 8, a97e646a 8, 26fa1600 16, 01ef0c08 10, 0d704ee3 1, bbaf1360 0, 810d6a4b 5, 81c55668 2, ca8be048 11, fb76fde5 9). Totals: still there 13, partly 20, unknown 7, gone 1, fixed 26, dropped 3. Rows equal points per file.

| file | the problem (entry's number) | fix place | state | evidence |
|---|---|---|---|---|
| 8de61ba2 | refuse worklist.py: no road in CLOUD for closing a record from a cloud branch (clone, set, commit, fetch, 4 times) | tool / rule text, no record | still there | forge/CLOUD.md::"A record whose history holds": take and landing only; grep `close\|--state done\|state done` in CLOUD.md: no match (control: `worklist\|record` in the same file matches) |
| 8de61ba2 | Q1(1): same missing close road, asked as a question | rule text, no record | still there | same search as above |
| a97e646a | dispatch: parts sized too big (estimate 2.4, cut finer than spec) | spec (part estimate), no record | still there | forge/COORDINATOR.md::"A task that turns out to be decomposable" (hand-back only); .claude/agents/designer.md: "estimate" lines only |
| 26fa1600 | refuse pre-push: a cited id not on the branch; `worklist.py set --note` does not check it | tool, no record | still there | forge/tools/worklist.py::text_check (length only), used by set --note; id check only for --link |
| 01ef0c08 | refuse worklist.py: `set --state done` on a question answered by a spec (no number) has no door | tool / rule, no record | still there | forge/tools/worklist.py::"done on a question needs --answer W-<n> or D-<n> that resolves" |
| 01ef0c08 | estimate: node line counts 2-3x low (neighbours not counted) | spec (node estimate), no record | still there | .claude/agents/designer.md: "estimate" lines only; grep `neighbour\|minute\|wait`: no match (control: "estimate" in the same file matches) |
| 81c55668 | Q3: pre-push lacks the quick local cognitive check | pre-push | still there | forge/hooks/git/pre-push: grep `cognitive`: no match (control: `jsonl\|append\|open(` matches the same file) |
| ca8be048 | accept: verdict read by a blind operator; the rule returns verdicts with no readable lines | rule text (COORDINATOR Acceptance) or run spec, no record | still there | forge/COORDINATOR.md::"A critic verdict whose verdict lines are missing or unreadable": unchanged; grep `blind\|слеп`: no hit |
| ca8be048 | Q1(2): traps run, long leg from a tool with a 10-min wait not described; scripts outside repo | measure/mybooks/traps (L-667CWD) | still there | forge/worklist.yaml, record L-667CWD: open, history 25.12 12:42 says the runbook does not say it; grep `minute` in measure/mybooks/traps/runbook.md: no match |
| fb76fde5 | dispatch: scout role has no web tool; a world-practice scout ran as general-purpose | tool (scout role) | still there | .claude/agents/scout.md front matter: `tools: Read, Glob, Grep` |
| fb76fde5 | ask_owner: a question asked through the app window leaves no journal line | rule text (COORDINATOR) or tool | still there | forge/COORDINATOR.md::"Every question to the owner is journaled `ask_owner`": unchanged, no window clause |
| fb76fde5 | Q1(б): no tool shows a spec overlapping a branch in work; learnt from the Lead's message | tool | still there | grep `intersect\|overlap\|spec.*branch\|branch.*spec` in forge/tools: only product_docs.py, replay.py, clone_ratchet.py |
| fb76fde5 | Q1(г): scout final message cap 2,000 characters vs a 700-word digest; both scouts hit it | rule text | still there | CLAUDE.md::"Size caps": "final message 2,000 characters" |
| 8de61ba2 | retried tasks, t-10962HJZ (L-513LOQ): `git log` broke under log.showSignature=true; the task form lacks the local-git-settings edge | spec / rule text (edge in task form) -> L-643HJZ | partly | L-643HJZ done (worklist.yaml record L-643HJZ, commit 44006fcf); flag in forge/tools/ci.py, ratchets.py, rule_cuts.py, landing.py, worklist.py, dispatch.py, measure/tools/calibration.py (grep `no-show-signature`). No showSignature text in .claude/ or forge/COORDINATOR.md |
| 8de61ba2 | reject (2): same as retried | spec / rule text -> L-643HJZ | partly | same evidence |
| 8de61ba2 | refuse foreign_write: git in a clean clone or drafts folder read as aimed at main | code, no record | partly | L-642XKW open, reopened 27.12 (record history): a clone without a working tree is still taken for main; forge/hooks/foreign_write.py, docstring "a repository other than the main checkout" |
| a97e646a | accept: dispatch holds state.go for a task whose work is already in main | tool, no record | partly | forge/tools/dispatch.py::"The fact line a held: refusal gains": built (O1); freeing the hold (O2) not built (forge/specs/20261225-retro-fixes-lead-decisions.md item 7) |
| a97e646a | Q3: dispatch.py held refusal, same case | tool, no record | partly | same as the accept row |
| a97e646a | refuse foreign_write -> L-642XKW | code, L-642XKW | partly | same as 8de61ba2 foreign row |
| a97e646a | Q3: foreign_write -> L-642XKW | code, L-642XKW | partly | same as above |
| 26fa1600 | reject: rule for a parser of a foreign language (invariant and differential fuzz from round 1) | rule text, no record | partly | .claude/agents/designer.md: direction-of-error and adversarial inputs line only; grep `statement\|invariant\|model of the shell\|differential` in .claude/agents: no designer hit |
| 26fa1600 | retried tasks: same as reject | rule text, no record | partly | same evidence |
| 26fa1600 | refuse foreign_write, code: L-642XKW (done per entry) | code, L-642XKW | partly | L-642XKW reopened 27.12, still open |
| 26fa1600 | Q3: foreign_write -> L-642XKW | code, L-642XKW | partly | same as above |
| 26fa1600 | refuse worklist.py: `add --help` names no text limit | tool, no record | partly | forge/tools/worklist.py usage: `--feature` named; the 500-char limit (TEXT_MAX) not in usage |
| 01ef0c08 | reject: critic reads role texts only after three code rounds; a dispatch's error condition not named | spec and rule text, no record | partly | .claude/agents/critic.md::"On a plan gate" (role words read per stage) fixed; the error-naming half not searched |
| 01ef0c08 | cap: 19-21 edges cut two builders at their cap; rule works only after the cut | rule text (COORDINATOR Dispatch form), no record | partly | forge/tools/dispatch.py: "at most 18 edges" printed; forge/COORDINATOR.md: hand-back only; no count (D30) |
| 810d6a4b | Q1: dispatch forms only learnt by refusal | tool (dispatch.py form) | partly | forge/tools/dispatch.py: the print "what a first `new` trips on" names (new), absolute given, --otherwise, --carry-skip, --cause, 300-char note; the worklist 500-char limit and --feature are not in the dispatch print |
| 81c55668 | Q3: worklist help does not print the known source kinds | tool (help) | partly | forge/tools/worklist.py::UNKNOWN_KIND_TEXT prints known kinds in a refusal; the usage text lists none |
| ca8be048 | cap: a judge seat exceeds 250K reading one run | run spec (split by seams) or role ceiling, no record | partly | measure/mybooks/traps/runbook.md: judging is two dispatches, two critics; no ceiling change found |
| ca8be048 | refuse worklist.py: 500-char limit learnt only after writing; `run:` source path | tool (help), no record | partly | usage text does not name 500 (TEXT_MAX only); L-458WAS done for multi-error reports; the run: path part not checked |
| ca8be048 | refuse words.py: no example decision record in help | tool (help) | partly | forge/tools/words.py: field help only (executed_in), no sample |
| fb76fde5 | Q1(а): start print cut to "N live neighbours" hid a held file | tool (session start) | partly | forge/hooks/session_start.py::neighbours: cut marker gives the count and `journal.py open`, not the holder |
| 26fa1600 | Q1(1): journal note 300-char limit named nowhere before refusal | tool / launch text | dropped | tools-round4 decisions file, friction table row (no D-number); forge/tools/journal.py usage: "at most 300 characters" |
| 26fa1600 | Q1(2): one builder on three tasks of one topic needs three headers | tool | dropped | tools-round4 decisions file, friction table row (no D-number) |
| 26fa1600 | reject, dispatch: foreign_write residual parser forms | spec -> L-650AQF | dropped | forge/worklist.yaml, record L-650AQF: state dropped, "Tools round 3, D16 of forge/specs/20261225-tools-round3-lead-decisions.md" |
| 26fa1600 | Q1(5): mutate_once.py needs a clean tree; probes put before commit | Lead's launch text (not in repo) | unknown | place is outside the repo |
| ca8be048 | Q1(3): rule "final question list gets no answer" vs "factory question always answered", both in one message | run spec, questions section -> L-667CWD | unknown | L-667CWD text does not name it; run spec section not read |
| ca8be048 | Q1(4): connection string with password in the env example of a measured project | measure/mybooks card (prepare) | unknown | credential-shaped URL matches measure/mybooks/stand/stand.sh and stand.ps1 (values not read); measure/mybooks/example-env.yaml: no match |
| fb76fde5 | accept: scout transcript file 0 bytes | tool (subagent transcript) | unknown | writer not located; grep `transcript` in forge/hooks: session_start.py, git/pre-push, usage_line.py, budget.py (not read in full) |
| fb76fde5 | reject: journal reject of another session's task without --session closes nothing | tool | unknown | forge/tools/journal.py requires a session (B14); the silent wrong-key case not measured |
| fb76fde5 | cap_warning: brief named the tree, not the files | brief (session text, not in repo) | unknown | not in repo |
| 810d6a4b | reject: brief lacks a control and own-copy condition per state-changing step | spec (brief, not in repo) | unknown | not in repo; forge/COORDINATOR.md: no "own copy"; "control" on 4 lines, not read |
| 01ef0c08 | return: scratch helper j.sh cut output and hid the exit code | tool (scratch helper) | gone | scratch helper outside the repo; entry says not committed |
| 8de61ba2 | Q1(2): cloud shell runs Python 3.13, suppress judged on 3.12 "not judged here" | tool (cloud env) | fixed | forge/tools/cloud_start.sh: readies Python 3.12 with ci-requirements |
| 8de61ba2 | Q1(3): header printed once; re-issue after compaction | tool | fixed | forge/tools/dispatch.py docstring: `dispatch.py header <task>`; REQUIREMENTS line "the header prints once" |
| 8de61ba2 | Q1(4): test lines vs code lines, three conflicting readings | rule text (builder.md) | fixed | .claude/agents/builder.md: counted on the whole branch from main; L-644XKW done |
| a97e646a | reject: builder volume rule unit | rule text (builder.md) -> L-644XKW | fixed | same as above |
| a97e646a | Q1(1): same volume-unit rule | rule text -> L-644XKW | fixed | same as above |
| a97e646a | refuse pre-push: text does not say merge origin/main | tool text | fixed | forge/tools/worklist.py::BASE_DOOR, used as `found[-1] += "\n" + BASE_DOOR`: "merge the base in (git fetch origin ...)" |
| 26fa1600 | return: journal "no dispatch line" text does not name the order | tool text | fixed | forge/tools/journal.py::LATE_RETURN: "the line is stored and changes no state" |
| 26fa1600 | refuse foreign_write rule (c): door for a merge in progress | tool door text | fixed | forge/hooks/foreign_write.py: names `git merge --continue` and `git cherry-pick --continue` |
| 26fa1600 | refuse pre-push: stale branch gives foreign findings on size and rule-cuts | tool | fixed | forge/tools/rule_cuts.py, size_ratchet.py, ratchets.py print the one BASE_DOOR. Entry cites commit 44006fcf, which the record lists against L-643HJZ; the link is not verified |
| 26fa1600 | refuse pre-push: shared git-hooks.jsonl dirtied by refusals | tool | fixed | record L-650BVV done (commit d31bd07b); forge/hooks/git/pre-push: refusals journaled "into the session's own journal" |
| 26fa1600 | Q1(3): DoD with -k misses rows the builder adds | tool (dispatch.py text) | fixed | forge/tools/dispatch.py: "warning: wide test run ... narrow it by -k (an expression that the rows ...)" |
| 26fa1600 | Q3: pre-push -> 44006fcf | tool | fixed | as the row above |
| 01ef0c08 | critic: a fix that passed before is not replayed on inputs | rule text (critic) | fixed | .claude/agents/critic.md::"A replacement text you hand back" (trace on one input of each kind) |
| 01ef0c08 | refuse foreign_write: no door for finishing a merge | tool door text | fixed | as 26fa1600 merge door |
| 01ef0c08 | refuse pre-push: worklist red on a branch behind main | tool | fixed | record L-649EEQ done (fixed by L-654BVV, commit fcf865d0); forge/tools/ci.py::branch_base takes the merge base |
| 01ef0c08 | Q1(a): open task holds its owns; a newer prepare does not release them | tool | fixed | forge/tools/dispatch.py: "supersedes" / "dropped = the earlier lists a newer line of the same role superseded" |
| 01ef0c08 | Q1(в): dispatch DoD prints ci.py --local as a builder's own command | tool text | fixed | forge/tools/dispatch.py: "the checks a push runs, no test set" |
| 0d704ee3 | Q3: shallow clone refused at push; cloud start could unshallow or say so | cloud start | fixed | forge/tools/cloud_start.sh: `git fetch --unshallow origin`; forge/hooks/session_start.py::CLOUD_START names unshallow |
| 810d6a4b | accept: no reject line for a designer task the Lead fixes itself | rule text (COORDINATOR) | fixed | forge/COORDINATOR.md::"When the Lead itself applies the fixes of a blocker verdict" |
| 810d6a4b | retried: a critic's ready replacement text was itself unreviewed | rule text (critic) | fixed | .claude/agents/critic.md::"A replacement text you hand back" |
| 810d6a4b | refuse pre-push: text does not say merge main | tool text | fixed | as a97e646a BASE_DOOR row |
| 81c55668 | (no further points) | | | |
| ca8be048 | accept/git hooks: retro counts the shared git-hooks file | tool (retro.py) | fixed | record L-650BVV done; forge/tools/retro.py: "refusal is read from the session's own file"; not re-measured |
| ca8be048 | refuse compound: journal note 300 chars learnt by refusal | tool | fixed | forge/tools/journal.py usage: "at most 300 characters" (same fact as 26fa1600 Q1(1), dropped there) |
| ca8be048 | Q1(1): owns outside the repo need the file:// form | tool text | fixed | forge/tools/dispatch.py: "a file outside it: file://%s (new)"; record L-90 done |
| ca8be048 | Q2: snapshot git status list too long | tool (snapshot) | fixed | forge/tools/snapshot.py docstring: "git status --short ... over 200 lines cut with a marker" |
| fb76fde5 | Q1(в): --input values refused twice | tool | fixed | forge/tools/dispatch.py: refusal "is no known kind; known kinds: ..." |

Count per file (points against rows):
- 8de61ba2: 8 points, 8 rows
- a97e646a: 8 points, 8 rows
- 26fa1600: 16 points, 16 rows
- 01ef0c08: 10 points, 10 rows
- 0d704ee3: 1 point, 1 row
- bbaf1360: 0 points (no item names a fix place), 0 rows
- 810d6a4b: 5 points, 5 rows (the empty worklist.py refusal item left out, counted as 0 text)
- 81c55668: 2 points, 2 rows
- ca8be048: 11 points, 11 rows
- fb76fde5: 9 points, 9 rows

Trail:
- Read in full: forge/specs/20261225-retro-fixes-lead-decisions.md, forge/specs/20261225-forge-fixes-lead-decisions.md, forge/specs/20261225-tools-round4-lead-decisions.md; the 10 retro files under scratchpad/retro-sweep (8de61ba2, a97e646a, 26fa1600, 01ef0c08, 0d704ee3, bbaf1360, 810d6a4b, 81c55668, ca8be048, fb76fde5).
- forge/worklist.yaml: records read by line (one record per line): L-643HJZ, L-642XKW, L-644XKW, L-650AQF, L-650BVV, L-649EEQ, L-90, L-458WAS, L-584NRG, L-656EEQ, L-667CWD (state field read at line end).
- .claude/agents/builder.md line 9; .claude/agents/critic.md line 84; forge/tools/dispatch.py, worklist.py, journal.py, ci.py, cloud_start.sh, snapshot.py, retro.py, words.py, foreign_write.py (targeted greps, not full reads); forge/hooks/git/pre-push, forge/hooks/session_start.py (greps).
- Searches (Grep, each with a control from the same file or a matching pattern): no-show-signature / showSignature (repo); scratch|clone in foreign_write.py; clone in CLAUDE.md and forge/CLOUD.md; "not judged here" (forge); "no dispatch line" (forge/tools); unshallow|shallow (forge/hooks, forge/tools/cloud_start.sh); worklist|record in CLOUD.md; supersed|file://|held:|--input|edges|-k in dispatch.py; 500|kinds|cited|answer in worklist.py; 300|already closed|--session in journal.py; cognitive in pre-push; merge origin|git merge in ci.py and pre-push; played|passed|replacement in critic.md; volume|test rows in builder.md; header in dispatch.py; executed_in in words.py; jsonl|append in pre-push; transcript in forge/hooks; estimate|decomposable in designer.md and COORDINATOR.md; BASE_DOOR across forge/tools; "(new)" and "absolute" in dispatch.py; text_check in worklist.py; "own copy|control" in COORDINATOR.md and designer.md; neighbour|minute|wait in designer.md and runbook.md; password and credential-shaped URL in measure/mybooks (file names only, values not printed); intersect|overlap in forge/tools; "2,000" in CLAUDE.md; ask_owner in COORDINATOR.md; git status in forge/tools.

Not done:
- No git commands were run (no Bash tool here): commit 44006fcf, the branches, and the merged state of pull requests were not checked.
- "fixed" rows rest on the text or code found by grep and on the record state; no live run of any tool or role was done.
- Points without a fix place (entry says "nothing", or only a decision or owner question) were not enumerated one by one; they are left out as the edges clause allows.
- Brief texts and session-only artifacts are not in the repo; those rows are unknown.
- The stand's credential-shaped lines were not read; the verdict on them is unknown.
- I did not run journal.py accept or reject; the verdicts above are the handoff.
