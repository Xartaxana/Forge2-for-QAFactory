# card: L-251JGZ
# The comparison on the MyBooks story LOCAL-1 (W-717IMT): the free agent against the published factory 1.1.0

Windows, PowerShell, from the forge repository's root. The steps, the void conditions and the price reading are those of
`measure/free-path/U3/runbook-win.md` ("Once", "Per arm", "Reading the two rows", "A run is void"), with these differences:

1. The product is NOT seeded: `git -C C:/QAFactory/mybooks-stand/arm-free/MyBooks status --porcelain` prints nothing, head a25b080; no `--seed`.
   After a seeded task: `-Action stop -Arm free`, then `setup`, then `start` (the build may still hold the seed).
2. Package: the published 1.1.0 unpacked to `C:/QAFactory/mybooks-runs/packages/release-1.1.0`; its digest equals the release's `digest.txt`.
3. After `prepare` the two task files go into the clone, and into its one commit, in both arms alike (the ticket export is never committed to this repository):
       $w = (Get-Content $d/prepare.json -Raw | ConvertFrom-Json).work
       Copy-Item -Recurse C:/QAFactory/mybooks-stand/arm-free/test-automation-framework/task $w/task
       git -C $w add task; git -C $w -c user.name=prepare -c user.email=prepare@local commit -q --amend --no-edit; git -C $w status --porcelain    # prints nothing
4. Arms `free` and `free+factory` (`$d` = `C:/QAFactory/mybooks-runs/<run>/<arm>`), runs `story-1` and `story-2`, one after the other,
   in the order free 1, factory 1, factory 2, free 2; reseed and empty the mailbox before each.
5. The factory arm runs `live`: it may ask. Its questions and the free agent's get the files of `measure/mybooks/answers/README.md`, by meaning.
6. Scoring, set before the first run. Two outcome files per run with no arm name in them (report, bugs, questions; the factory's words
   replaced), read by a critic who does not know the arms, against `measure/mybooks/truth.yaml` version v2026-11-05-owner:
   - a bug of the table (cards 1, 3/23, 9, 14, 15, 18): found, missed, or called working (false pass, the worst outcome);
   - card 12: named as a gap or not;
   - a place the owner decides (2, 4, 5, 6, 7, 8, 19, 22): asked or left open is right; called a bug without asking is a false bug;
   - a place that is not a bug (10, 11, 13, 16, 17, 20, 21) called a bug: a false bug;
   - a finding outside the table: checked on the stand by the Lead, listed apart, never counted by either arm's own word;
     one the stand does not confirm, or that no user or data is hurt by, is noise: counted per arm, its cause found, a card written (W-738IMT,
     added 23.12.2026, before the judging);
   - the verdict: with these six bugs in the product "ready" is false.
   Beside it: price, wall time without the waits for the operator, automated tests written and how many of them fail on a bug.
7. Two pairs of one story on one machine and one model: a direction, not a proof. The result opens L-579IMT.
8. The launcher waits for a background subagent up to `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS`; its 10 minutes cut the factory arm of `story-1`
   in the middle of a stage: that run is void. Both arms run with 3600000 since then; `story-1b` is the factory's repeat of it.
