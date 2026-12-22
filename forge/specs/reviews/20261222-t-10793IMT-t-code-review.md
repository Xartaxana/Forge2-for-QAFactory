# Code review of node T and M3 (t-10793IMT, diff ef0fbea7..e5eb2cf6), critic t-10795IMT

- T: blocker -- the receipt is written only after the paid launch, so a killed start or an unwritable receipt pays again at every start; and a failed launch closes the launched road with no way back said. failure_class: spec (item 2 made the receipt the memory and was silent on a kill)
- Q1 money and permission: blocker -- no launch without a standing grant was found; a second paid launch for one package and version was measured on three inputs (findings 1, 6)
- Q2 a killed start: blocker -- lock explained, half request left with no road, the next start pays again (findings 1, 2)
- Q3 a failure for a passing reason: blocker -- no text names the command that repeats it; the second start says nothing at all (finding 3)
- Q4 the order inside startLocked: fit_with_fixes -- only the start row with no road is left wrong; move the launch up (finding 2)
- Q5 the fold: fit_with_fixes -- 59 code lines become 37 by my count, the early receipt included (finding 4)
- Q6 M3: fit_with_fixes -- the reasons are true, one comment does not earn its place (finding 7)
- Q7 tests: fit_with_fixes -- three mutants of three survived (finding 5)
- Q8 the texts: fit_with_fixes -- the printed line is false on a first launch, the consent text promises one launch (findings 3, 8)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- free.go::confirmedOrTried rewrites brief.go::maker.part; ConfirmedOrTried repeats probeLaunch's checks (finding 4)
- CODE QUALITY: fit_with_fixes -- finding 4; no function over 60 lines or 3 levels
- One road: fit -- no harness or project name in the code; the launch reads profile, grant, receipt
- A factory node: fit -- the spec carries `project differs`, `free agent`, `harness`; no profile, no launch, agent-led
- VARIETY: fit -- no outcome of the launch stops the start; an unreadable version launches nothing

class completeness: surface = the receipt as memory of a paid launch. Walked: receipt absent, stale, failed, a folder, read-only, its lock left; killed; two starts; version switched and back; grant none, absent. Not run: operator's `probe` racing a start (by reading: `probe` holds no lock during the launch, so both launch; the operator asked for one of them).

## Findings

1. **BLOCKS. The launch is paid before anything remembers it.** adapter.go::probe calls probeLaunch and writes the receipt afterwards.
   - `host-probe.lock` left by a crash: three starts, launches 1, 2, 3; each waits 10 s and prints "It did not work (record busy...)" though the launch worked. `host-probe.json` a folder: the same, 3 of 3. Read-only: launched, receipt refused.
   - Start killed during the launch: the receipt stays the old one; after the lock is deleted the next start launches again (hellos=2). The shipped cap is `hello_wall_s` 120, plus up to four version reads of 20 s each; an agent's command tool here has a default limit of 120 s. So a launch that hangs is killed at each start and paid at each start.
   - Fix: probe passes its writer to probeLaunch, which writes `UNPROVEN`, "the test launch was started and did not finish", with the harness version just before `l.Call`; an error there returns before the launch. +4 lines; adds one write, no new state. Tried: launches 0 of 3 with the lock or the folder; after a kill the next start makes no second launch and names the reason.
2. **Fix before merge. A killed start leaves half a request.** The record holds only the `start` row. `next` and `run`: `the road "" of this request is not known to run`; `status`: `state: running`, false. Only `resume --choice stop` works, and nothing names it. The gap existed before for milliseconds; now it is up to minutes.
   - Fix: in free.go::startLocked call the road decision right after `openOthers`, before `journal.Start`. No logic added. Tried: 0 request folders after the kill. What the comment there protects (a refused start launches nothing) still holds for the guard; a later refusal (ticket, disk) wastes nothing, since the receipt is kept.
3. **BLOCKS. No way back is said after a failure.** First start: "It did not work (<why>): the agent in your chat leads the stages." Second start: nothing printed about it, the reason stands only in the road row (`"why":"the test launch did not answer with its marker and a session id"`). The stale-receipt reason carried the `probe` command; failedTrial replaced it with a bare reason.
   - By her words (W-694IMT, agent-led when the launch by code did not work) one failure by a passing network fault should not decide every later request unseen. Not repeating by itself is the spec's choice and saves money; keep it, but say it each time.
   - Fix, text plus one return value: print the failed line also when the launch was made earlier, worded true for both: "The test launch for this package and this harness version did not work (%(why)s): the agent in your chat leads the stages. It is not repeated by itself; to repeat it, run in your own terminal, not in this chat: factory host_adapter probe --profile <id>". Tried. It changes the spec's "names it once" to "once per start": the Lead's decision.
4. **Fix before merge. The fold.** Tried whole, findings 1 to 3 included: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10795IMT-fold.diff`. Code lines over base: 59 as built, 37 folded (non-blank, non-comment; the dispatch counts 63 its own way).
   - `failedTrial` goes: Confirmed returns the receipt's own `Why` when the launch is not confirmed (`cmp.Or` with today's words); ConfirmedOrTried asks checkedReceipt once whether the version matches.
   - `len(l.Argv) == 0` goes: grantCmd refuses to record a grant for such a profile, and probeLaunch checks it again. `HelloWallS <= 0` goes: probeLaunch checks it; the one loss is a profile with a hello and no wall, which would be told a launch failed that was not made (no shipped profile is so). Keep `Hello == ""` and `version == ""`: without them a line about a launch nobody made is printed.
   - free.go::confirmedOrTried goes: the two texts become rows `part_trial_ok` and `part_trial_failed` read by `m.part`, as every other print of start. `FreeLineTrialOK/Failed` go; rows/brief_test.go's list gains two names and assignments_test.go's hash returns to its old value.
   - Adds logic: only finding 1's write.
5. **Fix before merge. Edges with no test.** Survivors of TestStartRepeatsTheTestLaunch:
   - failedTrial without the version comparison: a launch that failed on the old harness version would never be tried on the new one. Also the ordinary order probe, grant, start (that receipt has an empty version). Add the row: failed receipt of `v0` -> one launch.
   - probe's error answered as success. Add the row: `host-probe.lock` present -> agent-led, 0 launches.
   - `version == ""` dropped: a false "was repeated" line. Row optional, weakest of the three.
   - Also add: a receipt left by a killed start -> no launch, line printed. Four rows at most in the existing table, no new world. If time is needed, `hangs` (5.7 s) is the weakest written row: Call's cap has its own test.
6. **Not blocking, no code.** Harness version 1, 2, 1, 2 (two installs, two terminals) makes four launches: the receipt remembers only the last pair. That is the spec's item 2 as written, but the dispatch's edge "one paid launch per package digest and harness version" is wider. Remembering a set costs more code than it is worth; correct the edge's words.
7. **Fix before merge. M3 comments.** readCapped: true (package local's readers refuse a link by Lstat and need a root; a linked config is ordinary); keep one line: "Follows a link, which package local's readers refuse: a person's config may be one." readHost: true but answers a question no reader of the code has; delete both lines, the reason belongs in the commit, where it is. Not reported: free.go::readRequestFile has readCapped's same steps (open, joined close, limit+1, over). One capped read in package local could serve both; `estimate, not verified`, not tried. Name it in M3's record or merge it now.
8. **Fix before merge, text only.** (a) "The package or your harness changed since the last test launch" is false when there was none (measured with no receipt; the same after probe, grant, start). Use: "This package with this harness version had no test launch yet, so the factory made one now. It worked: each stage is started as its own agent." (b) `part_grant` tells the person "a short test launch"; she is now agreeing to one after each update: "a short test launch now and after each new package or harness version". (c) START.md's sentence is true; add "If it fails, the agent in the chat leads until you run the probe command again."

## Seam and class notes

- Two starts at once: one launch. The second waits 10 s and is told the lock is held, "no factory command running? delete ...". True, but now met during a healthy launch; if the lock is deleted, finding 1's fix still prevents a second payment.
- A line before the launch: not worth its row once findings 1 and 2 are fixed; the next start names the unfinished launch.
- A killed start does not stop the harness it launched (the stub kept its folder open afterwards): one hello, ends by itself; the runner's launches share this, older than the diff.
- The launch's cost is not shown at start: ConfirmedOrTried drops the text the operator's command prints. Tokens stay in the receipt. No fix asked.
- Permission: probeLaunch reads the grant again just before the launch. The grant file holds one profile and its hash, so a profile switched away and back needs a new answer.
- Invariants: AR-5 named and kept; one launch point, one receipt writer kept.

## Spot-checks

- "One launch point": grep `probeLaunch(` and `.Call(` over factory/tools: only probe reaches the hello. Confirmed.
- "readHost already reads through local.RegularFile": confirmed. "RegularFile refuses a link": package_data.go, Lstat then IsRegular, confirmed by reading (links cannot be created on this machine).
- Control: the narrow test green in the clean copy, 7 of 7, before the mutants.
- Not attached: the builder's red-before line and check tails; request them. CI not read (non-goal).

## Trail

- Read: launch.go whole; adapter.go from commandFormProblem to register; grant.go; free.go start to launch; entry.go; local/store.go Locked, readLimited; package_data.go RegularFile; both host profiles' launch rows; the spec's Node T, M3 item; W-694IMT, W-695IMT.
- Copies in the scratchpad: `t-10795IMT-1` (as built, probes), `-2` (fold), `-3` (mutants). For the runner, `-3` is its own scratch git repository tracking only launch.go, the rest ignored: a hook refused `git add -A`, so the one file was named.
- Probes in `-1`, TestZKill, TestZTwo, TestZUnwritable, TestZFlip, TestZNoReceipt, stub only: numbers above. TestZKill's own red mark is the temp folder held by the orphan stub.
- mutate_once.py, 3 runs, target launch.go: `outcome: survived` three times; status clean after.
- Fold: 10 start and road tests of free green (the `fails` and `hangs` rows' text count adapted to finding 3); cmd/factory ok; host_adapter red only on TestProfileNotRegular (link privilege, named red before the change in the builder's DoD); rows red only on the list finding 4 names.
