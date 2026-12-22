# Re-review of node T's fix round (t-10793IMT, diff f617d414..25a525bb), critic t-10798IMT

- T fix: fit_with_fixes -- both blockers are closed; the early receipt opened one new hole (finding 1): the operator's probe takes a running request off its runner
- Finding 1 (paid before remembered): fit -- closed, adapter.go::probeLaunch writes before `l.Call`. Rerun: lock left over, three starts, 0 launches (were 3); host-probe.json a folder, 0 of 3 (were 3); read-only, 0; killed in the launch, the next start makes no second one (1 in all)
- Finding 2 (half a request): fit -- closed, free.go::startLocked; 0 request folders after the kill. The order has no test (finding 3)
- Finding 3 (no way back said): fit -- closed, free.go::startLocked with `part_trial_failed`; printed at the first, second and post-kill start, with the command
- Finding 4 (the fold): fit -- closed, launch.go::Confirmed, ConfirmedOrTried; failedTrial, free.go::confirmedOrTried and both FreeLine names are gone
- Finding 5 (edges with no test): fit -- closed, free_test.go rows `failed old harness`, `lock left`, `killed start`; launch_test.go::TestConfirmedOrTried
- Finding 6 (two versions in turn): fit -- closed by the Lead's words; versions 1, 2, 1, 2 still make 4 launches, as ruled
- Finding 7 (M3 comments): fit -- closed, launch.go::readCapped one line, adapter.go::readHost none
- Finding 8 (texts): fit -- closed, assignments.yaml `part_trial_ok`, `part_grant`; START.md
- Q1 decision before record: fit -- see notes
- Q2 the failed line: fit_with_fixes -- the version corner misleads at a cost (finding 2); the lock and no-wall corners do not; a folder loses its door (finding 4)
- Q3 readers of the receipt: fit_with_fixes -- the runner and a start take a probe in progress for a failed one (finding 1)
- Q4 ConfirmedOrTried: fit_with_fixes -- three mutants of three survived (finding 3)
- DUPLICATION AND CONSISTENCY: fit -- none found: grep `checkedReceipt|probeLaunch(|host-probe` over factory
- CODE QUALITY, One road, VARIETY: fit -- no long function, no harness name in code, no launch outcome stops a start

class completeness: surface = the receipt's "started and did not finish" state and the line printed from it. Walked: the probes named in the trail.

## Findings

1. **Fix before merge; not a blocker (needs two actions at once, no money lost). The operator's `probe` overwrites a good receipt while it runs.** Measured: a request on road `launched`, the operator repeats `probe` (up to 120 s); at the next stage boundary the runner reads "did not finish" and writes `road led ... led by the session from planning`. The probe then confirms; the request stays agent-led. A start made meanwhile also goes `led` and is told the launch "did not work" while it is still running. Before this fix the old receipt stood until the result.
   - Fix: write the early receipt only when the current one is not `confirmed` for this package and version. Adds logic: one condition and one small helper, `testedState`, shared with finding 2. Tried: the runner goes through all stages, the start is `launched`.
2. **Fix before merge; not a blocker. A version read that fails once, on a confirmed receipt.** Measured: the start prints "did not work (harness version changed)"; both parts are false. The request goes agent-led for good, and the command named pays for a needless launch. A cold harness start over the 20 s limit is enough (`estimate, not verified`).
   - Fix, in launch.go::ConfirmedOrTried: when the receipt matches the version just read and says `confirmed`, return confirmed and print nothing. Adds logic: one branch. Tried: `launched`, no line.
3. **Fix before merge, tests only.** Survivors:
   - free.go: `journal.Start` moved above the road decision (TestStartRepeatsTheTestLaunch). Row: a start whose output is a closed pipe leaves `journal.Requests` empty.
   - launch.go: `version == ""` never true (TestConfirmedOrTried; its body has no coverage there). Row: `LAUNCH_VERSION` empty, nothing told, no launch.
   - launch.go: `Hello == ""` dropped. No shipped profile has argv without hello; weakest, may be left out with that reason.
4. **Not blocking, one line, no logic.** With host-probe.json a folder and FACTORY_HOST_PROFILE set, the line says "work path requires ordinary directories and a regular file": no file is named, and the printed command fails the same way. Fix, in adapter.go::probe's `write`: wrap the error, "host-probe.json in the work root cannot be written: %w". Not tried.

Findings 1 to 3 (without the hello row) as one diff: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10798IMT-fix.diff`. Both narrow tests are green with it. The new rows were not run against their mutants: the limit of three runs was used.

## Notes

- Q1. A refusal after a paid launch is possible in journal.Start (ticket, disk, busy journal); the receipt is kept, so the next start does not pay. Measured in-package with FACTORY_KIND set: 1 launch, the "It worked" line, then the refusal. A real launched stage cannot get there: cmd/factory/project.go::launchedFree refuses `start` first. The lock wait is unchanged; the trial line now comes first and reads well there.
- Q2, lock left over: "not repeated by itself" is untrue, since each start tries again after 10 s. The reason names the lock and says to delete it; then either road costs one launch. No fix. No wall: no launch is made, no shipped profile is so. No fix.
- Q3: `selected` reads the profile only; `list` and free status do not read the file.

## Spot-checks

- Control: TestStartRepeatsTheTestLaunch and TestConfirmedOrTried green on 25a525bb before the mutants.
- AR-5, named in the commit: kept; probeLaunch still reads the grant before the launch.
- Not attached: test output for the new head. The builder's test-*.txt files are from 03:59, before the fix; its later log holds only static checks. CI not read (non-goal).

## Trail

- Read: the diff whole; launch.go, adapter.go, free.go around it; run.go::granted; entry.go; journal.go::Start; store.go::Locked; project.go; the rulings; f617d414's three texts.
- Copies in the scratchpad: `t-10798IMT-1` (probes, output `z.log`), `-2` (fix tried), `-3` (mutants, its own scratch git repository tracking two files).
- Probes, stub only: the first review's TestZKill, TestZTwo, TestZUnwritable, TestZFlip, TestZNoReceipt; new TestZOperator, TestYRunner, TestZVersionOnce, TestZNoWall, TestZInsideLaunch, TestZTicket, TestZNoReceiptOK. TestZKill is red only on the temp folder held by the orphan stub; TestZTicket's "bad" ticket was accepted, so it proves nothing.
- mutate_once.py, 3 runs: `outcome: survived` three times; status clean after.
- With the fix, host_adapter whole: red only on TestProfileNotRegular (link privilege, red before too).

## The Lead's walk of the last round (22.12.2026, 25a525bb..bdff9be0)

- fixed 1: adapter.go::probe, the closure `begin` keeps a standing confirmation; launch.go::testedState. The early write moved out of probeLaunch, which was at complexity 16 in CI against the bound 15; crypto/rand.Read lost its error branch, which it never takes.
- fixed 2: launch.go::ConfirmedOrTried. The branch itself has no test: the stub answers one version per process, and a second answer would need a new stub form for one branch.
- fixed 3: launch_test.go::TestConfirmedOrTried (empty version); free_test.go::TestStartRepeatsTheTestLaunch (the order). The order row of the proposed diff proved nothing: it was refused for a missing ticket before the launch line. It now names a ticket and asserts the closed pipe. Three mutants run by the Lead: early write always, empty version not asked, the record before the road: all three caught.
- fixed 4: adapter.go::probe, the write error names host-probe.json.
- The logic of findings 1 and 2 was written and tried by the critic and applied by the Lead; the one shift by the Lead is the closure.
