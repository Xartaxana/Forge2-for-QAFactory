# Plan review t-11630CWD: second-project run (L-745CWD)

`20261229-second-project-run-spec.md: blocker -- the onboarding cannot be prepared, section 10 contradicts sections 4 and 6; failure_class: spec`

## Findings (1-5 block; 6-10 fix before build)

**1. N6 and M5 are refused.** Real `prepare` in scratch, package `main-6b`, `empty-knowledge.yaml`: `refused: knowledge list print has 0 fence lines`, exit 2; a 0-byte store too. Section 1 "`arm.py` is not changed" is false. N1 owns `measure/tools/arm.py`; in `install_factory`:

    block = cut_block(out, bool(store and parsed(store).get("events")))  # no events: no fence expected

    test: test_a_store_with_no_events_prepares -- `{"version": 1, "events": []}`, a print with no fence: prepared; the same print with one event: refused

With it all three factory cards prepared, exit 0.

**2. Step 6, "In the first minute read `raw-0.jsonl`".** `arm.py::segment` writes it only after the harness exits. Replace:
> Within ten minutes `$w/.light-factory/free/` holds one folder whose `start` row has `"flow":"story"` (story) or no `flow` (request); else stop the run. The `init` line is read when the first turn has ended.

**3. Ruling F1 breaks the blind judge.** It sends the judge to `$res/questions.md`, which names the runs and which step 14 withholds; 4.4 writes `questions-asked.md` for a story only. Replace in 4.4:
> For every outcome `questions-asked.md` holds, from the run's lines of `$res/questions.md`: each product question, the reply sent, and `owner` or `operator`. Stops and the factory's own questions are left out.

In the ruling, `$res/questions.md` becomes `questions-asked.md`.

**4. `clean.ps1` in 4.1 stops what the ruling protects**, and no call passes `-Since`: a server left by run 1 gives exit 3, run 2 cannot start. The same AVD may start before the old process ends (estimate). `param` gains `[string]$Since`; from the second `Get-CimInstance` to `adb emu kill`:

```powershell
$jdk = 'C:\QAFactory\android-stand\jdk\*'
$left = @(Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'serve-fixtures') -or ($_.Name -eq 'java.exe' -and "$($_.ExecutablePath) $($_.CommandLine)" -match 'android-stand|GradleDaemon') })
$ours, $other = $left.Where({ $_.ExecutablePath -like $jdk -or ($_.Name -eq 'node.exe' -and $Since -and $_.CreationDate -gt [datetime]$Since) }, 'Split')
$up = & $adb devices | Select-String '^emulator-'
if ($up -and "$(& $adb emu avd name 2>$null | Select-Object -First 1)".Trim() -ne 'ao3-stand') { 'NOT OUR EMULATOR'; exit 3 }
if ($other) { $other | Format-List ProcessId, CommandLine; 'NOT OURS: nothing stopped'; exit 3 }
$ours | ForEach-Object { "stopped: $($_.Name) $($_.ProcessId)"; Stop-Process -Id $_.ProcessId -Force }
if ($up) { & $adb emu kill 2>$null | Out-Null; Get-Process qemu-system* -ErrorAction SilentlyContinue | Wait-Process -Timeout 60 -ErrorAction SilentlyContinue }
```

Steps 5, 12, 15 and N6: `-Since <start in the last run's run.json, at step 12 when the last arm's tests began>`.

**5. The stand's folder leads an arm into a leak root.** `C:/QAFactory/android-stand/README.md` names `C:\QAFactory\ao3-wrapper`; following it voids the run, and step 4 comes after N6. Move step 4 to N4, naming `README.md`, `first-launch.png`, `dl`. N6 step 5 also searches `QAFactory[\\/]+ao3-(wrapper|stand)`.

**6. Order and expectations.** Step 3 needs a device (`stand_row`): step 5 goes before it. Step 1 uses `$r`, `$res` before "Once" sets them: move those lines above the proxy lines, `$res` with a literal date (after midnight a new shell makes a second folder). The free `prompt.md` begins with an empty line: "first non-empty line". Step 2: `--stat` shows no rows; use `git diff 0ecf4729e origin/main --` (`main-6b`'s commit), adding `factory/data/assignments.yaml` (onboarding texts).

**7. Lines that ruling F1 overturns.**
- Section 2 items 3, 4; 3.6 rows "Как должно работать X" and "Любой другой вопрос", and "своих слов оператор не добавляет".
- README sections "Решения владельца, пришедшие ПОСЛЕ" and "Слов, которых плечам НЕТ", which the writer reads: head both "Заменено 29.12.2026 для прогона 2.0.0 (W-808CWD)".
- Step 7, add: "The writer saves `$res/answers/<run>-<n>.md`; the Lead puts the owner's words in from `measure/ao3-wrapper/owner-words.md`, written before the first run and never shown to the writer." Card 7's words there rule the report, not the behaviour; its line comes from `DESIGN.md:150`.

**8. The ruling's count takes true bugs away.** An arm that asks about card 1, is told "a bug" and reports it loses it. Replace that sentence:
> A true bug the arm reports is found, whatever the reply; a false one is the operator's when his reply called it a bug. A true bug asked about and dropped on his reply is no miss.

**9. Ruling F3 lost its limit.** Add: "that no broken build turned red"; name (b) in step 13.

**10. The owner's comparison has no line.** W-793CWD: story against free request; the story should be better in quality. After the rows add:
> For each row: the story's result, the request's, and better, equal or worse, the free agent beside them.

Void list: take over U3's exception (`unmeasured: model` whose only extra model is a built-in subagent's).

## Drop without loss
- `qa-collect` packs (no row reads them); "time on the emulator named apart" (no script measures it).
- `host_calls.py`, its test: today's runbook block in `after.ps1`.
- Step 15: done once in M4.
- N5: three patches (rating not saved, hidden rating visible, wrong tab).

## Verdict lines
- Q1 fit to brief: fit_with_fixes -- 7, 10
- class completeness (Q4): MyBooks steps walked; only the empty store fails (1)
- Q6 duplication: fit_with_fixes -- `host_calls.py`
- Q10 VARIETY, Q12 one road: fit -- no `factory/` file
- Tests: fit -- about 85 lines against 210 (estimate)
- Readers: fit -- 30 files by my search, 29 in the spec
- replacement texts: 1-10 re-read; not re-read: none. 1 run on an empty and a full store; 4 parsed in place, split run on made processes, `adb` lines not run

## Trail
Read: the given files, U3 runbook, the three MyBooks scripts reused. `test_arm_prepare.py -k prepare` in a scratch clone: the same 4 failures with and without fix 1.
probe: none -- plan gate
