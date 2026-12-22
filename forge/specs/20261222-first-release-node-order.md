# The nodes left before the first release: order, state, seams (the Architect, 22.12.2026)

One-task plan for whoever coordinates next (the Lead after the owner's switch). Source of each node: the owner's words W-688IMT to W-695IMT, decisions D-87IMT and D-88IMT. State is as of this file's commit; the journal and the work list are the live state.

## Order on shared files

| node | card | rulings | state |
|---|---|---|---|
| R1 the hook line leaves | forge/specs/20261222-safety-exit-check-draft.md section 2 | forge/specs/20261222-safety-exit-check-rulings.md | merged |
| R2 the approved copy leaves | same draft, section 3 | same | merged |
| M2 near-duplicates in journal, collect, paths | forge/specs/20261222-duplicates-merge-draft.md section 3 | forge/specs/20261222-duplicates-merge-rulings.md | merged |
| N3 the exit check by git | exit-check draft, section 4 | same rulings, block N3 | builder t-10783IMT running |
| G the digest is checked at install only | forge/specs/20261222-digest-and-selfcheck-out-draft.md section 2 | forge/specs/20261222-digest-and-selfcheck-out-rulings.md | builder t-10784IMT running |
| S the self-check verbs leave the shipped program; the rule | same draft, sections 3 and 4 | same rulings, S1 to S6, R1 to R4 | after G |
| K1 knowledge does what the idea says | forge/specs/20261222-knowledge-fix-draft.md section 2 | forge/specs/20261222-knowledge-fix-rulings.md | after N3 |
| K2a, K2b knowledge: less code, one way | same draft, section 3 | same rulings (the split is ruling 7) | after K1; K2a before K2b |
| M1 near-duplicates in free | merge draft, section 2 | merge rulings | after K2b |
| T the trial launch at start | this file, below | W-694IMT, W-695IMT | after N3 (shares free/free.go); may run beside K1 only if K1's owns leave free/free.go out |
| M3 host_adapter's two bounded readers read through local's | forge/specs/20261222-factory-code-review.md, the six packages' verdict, host_adapter item 1 | -- | with node T's builder or right after it (same files) |
| the measuring run of the two roads | work-list record L-569IMT | -- | after all of the above, on a fresh package |

S and K1 may run side by side (S: rows, pages_check, cmd/factory; K1: knowledge, free). S and K2b both touch rows/walk files: S first.

## Seams decided by the Architect

- N3 and G run side by side, so each gives up one shared file. N3 does not own factory/START.md: at N3's merge the coordinator adds the sentence the exit-check draft's section 5 gives ("N3 inserts after ... from your grant.") with the words of ruling F12. G does not own forge/mechanisms.json: at G's merge the coordinator re-words the row `factory/tools/install` as the digest draft's item 10 gives it (a mechanism commit: axis lines, `tier:`).
- The removal of the verb `collect path` (merge rulings, amendment) is built by the builder of node S.
- At N3's acceptance the row "an inherited GIT_LITERAL_PATHSPECS or a repository diff.relative config" joins the git-child battery of forge/batteries.json (ruling F3) if it is not there.

## What this session learned about running these nodes

- forge/tests/test_score.py and test_install_smoke.py cannot run on the owner's Windows machine (their fake factory is a shell script; about 37 reds on any base). A node that edits them is witnessed on CI before the accept: `git push origin w/<task>`, `gh workflow run ci.yml --ref w/<task>`, read the `tests` job, delete the remote branch after the merge. R1's card left these two files out of its owns and CI went red on main (defect_found on t-10774IMT): a node that changes what `host_adapter register --print` prints owns them.
- Every builder's DoD names `python -B forge/tools/go_checks.py fmt` and `staticcheck` (both ran red on CI after an accept that had not run them: defect_found on t-10770IMT).
- A code critic reads in the builder's worktree and runs every test, mutant or probe in a copy under its own scratch folder: a mutant left in the worktree made the Architect's witness of R1 fail.
- `journal.py accept --run` runs under cmd.exe: a `|` in the command stands inside double quotes.

## Node T -- the trial launch at free start (W-694IMT, W-695IMT; work-list record L-570IMT)

The owner's words: agent-led work is for the case where the launch by code did not work (W-694IMT); with a stale trial-launch receipt the factory repeats the trial itself (W-695IMT, «Да, сама»).

Today: free/free.go::startLocked asks host_adapter/launch.go::Confirmed and, on false, goes agent-led with Confirmed's reason in the road row. A receipt goes stale after every new package and every new harness version; only the operator's command `factory host_adapter probe --profile <id>` renews it.

The change (about 15 code lines):
1. host_adapter gets one exported function that start calls in place of Confirmed: it returns Confirmed's answer when true; when false, and a profile is selected, its launch row is set and the person's grant answers `grant` for this profile, it makes the trial launch once through the existing probe (the one launch point, adapter.go::probe and probeLaunch; the receipt is written by its one writer) and returns Confirmed's answer after it.
2. No second trial for the same state: a receipt written for the current package digest and the current harness version whose launch is not confirmed is not tried again at the next start; its reason is the road row's reason. Only the operator's `probe` command tries again.
3. Without the grant, with the answer `none`, with no selected profile or a profile with no launch row, nothing is launched: agent-led as today, the reason in the road row.
4. The start print says one plain line when a trial was made: that the test launch was repeated because the package or the harness changed, and its result. The text is a line of the free row in factory/data/assignments.yaml, not a string in code.
5. START.md, the setup section: "Run it again after changing the package, the profile or the harness" becomes: a free start repeats the test launch itself after a new package or harness version while your grant stands.

edges and invariants: no launch without the person's grant (AR-5 stays the host condition); one launch point; a failed or timed-out trial never fails the start: the request goes agent-led with the reason; the trial runs under the profile's own cap; `free start` on a harness with no profile is untouched.
direction of error: unsure whether the grant stands -> no launch.
project differs: n/a -- package-internal (the launch decision reads the profile, the grant and the receipt only).
free agent: not worse -- a free agent has no stage launch; the factory keeps its launched road without an operator's step after each update.
harness no package file names: works -- no profile, no trial, agent-led.
test rows: a receipt of another package digest with the grant standing -> one trial, start goes launched; the same with a trial that fails -> agent-led, reason in the road row, and the next start makes no second trial; grant `none` or absent -> no launch, agent-led; a confirmed current receipt -> no trial; the start print names the repeated trial once.
owns: factory/tools/host_adapter/{launch.go or adapter.go, adapter_test.go}; factory/tools/free/{free.go, free_test.go, stub_test.go}; factory/data/assignments.yaml (one line of the free row); factory/START.md (one sentence).
A critic reads the diff: it changes when a launch is started.

### After the code review of node T (t-10795IMT, 22.12.2026), by the Lead until the owner's word

- Findings 1 to 8 are taken; the critic's fold is the starting point of the fix round.
- The failed line is printed at every start on the agent-led road while the person's grant stands, not once: one failure for a passing reason must not decide every later request unseen. The launch itself is still never repeated for the same package and harness version; the line names the command that repeats it.
- The edge "one paid launch per package digest and harness version" means the last pair the receipt holds: two versions used in turn launch again at each change (finding 6), no code for that.
- The two printed texts are rows of their own, `part_trial_ok` and `part_trial_failed` (slots why, profile), written by the Lead together with the wider words of `part_grant`.
- M3 closes with one comment line at `readCapped`; `free.go::readRequestFile`, which has the same steps, stays apart: the merge was not tried, and its gain is a few lines (dropped).
