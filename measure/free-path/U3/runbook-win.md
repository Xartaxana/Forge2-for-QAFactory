# card: L-569IMT
Done on package 1.0.0 (result: measure/runs/phase4/free-path/two-roads/result.md); newer packages have one road.
# The two-roads measuring run on Windows (W-691IMT item 5, D-88IMT). PowerShell, from the forge repository's root.

## Once: ONE PowerShell window for everything (a tool that opens a new shell per call repeats this block in each call)
    Get-ChildItem env: | Where-Object Name -match '^(CLAUDE|ANTHROPIC|FACTORY)' | ForEach-Object { Remove-Item "env:$($_.Name)" -ErrorAction SilentlyContinue }
    $env:ANTHROPIC_MODEL = 'claude-sonnet-5-5'    # stage launches carry no --model: without this they take the default
    $env:DISABLE_AUTOUPDATER = '1'                # both arms on one harness version
    $env:PATH = "C:\QAFactory\tools\go\bin;$env:PATH"
    $s = "measure/mybooks/stand/stand.ps1"; $app = "C:/QAFactory/mybooks-stand/arm-free/MyBooks"
    claude.cmd auth status    # loggedIn must be true; else: claude.cmd auth login
1. Package (the folder must not exist; rename an older one aside):
    python -B forge/tools/factory_build.py package C:/QAFactory/mybooks-runs/packages/roads
2. Stand. `services` and `start` go through Start-Process: a redirected or piped call of them never returns. `stop` first:
   `start` keeps an app that already listens.
    Start-Process powershell -WindowStyle Hidden "-ExecutionPolicy Bypass -File $s -Action services" -PassThru | Wait-Process
    git -C $app status --porcelain    # two M lines: the patch is applied already, skip the next command
    git -C $app apply "$PWD/measure/free-path/U3/seed/patch.diff"
    powershell -ExecutionPolicy Bypass -File $s -Action stop -Arm free
    powershell -ExecutionPolicy Bypass -File $s -Action setup -Arm free > $env:TEMP\setup.log
    Start-Process powershell -WindowStyle Hidden "-ExecutionPolicy Bypass -File $s -Action start -Arm free" -PassThru | Wait-Process
    Invoke-RestMethod http://localhost:3001/api/health    # status ok
   Proof of the seed, required once before the first arm: of two reset links the OLDER still works (step 3 reseeds).
    $u = (Select-String '^USER_EMAIL=(.*)' "$app/.env.local").Matches[0].Groups[1].Value
    $p = (Select-String '^USER_PASSWORD=(.*)' "$app/.env.local").Matches[0].Groups[1].Value
    Invoke-RestMethod -Method Delete http://localhost:8026/api/v1/messages
    1..2 | ForEach-Object { Invoke-RestMethod -Method Post http://localhost:3001/api/account/forgot-password -ContentType application/json -Body (@{email=$u} | ConvertTo-Json); Start-Sleep 2 }
    $old = @((Invoke-RestMethod http://localhost:8026/api/v1/messages).messages)[-1].ID    # the list is newest first
    $t = [regex]::Match((Invoke-RestMethod "http://localhost:8026/api/v1/message/$old").Text, 'token=([\w%.-]+)').Groups[1].Value
    Invoke-RestMethod -Method Post http://localhost:3001/api/account/reset-password -ContentType application/json -Body (@{token=$t; password=$p} | ConvertTo-Json)    # a message: seeded; a 400 error: NOT seeded
   Undo after the runs: the stop line, `git -C $app apply -R <same patch>`, the setup and start lines.
## Per arm, one after the other, never together (they share the stand). A run id is never reused.
    $arm = 'led'; $run = 'roads1-led'    # or 'launched'; 'roads1-launched'
    $d = "C:/QAFactory/mybooks-runs/$run/free+factory"
3. No runner and no stage of an earlier arm may be left: wait for them, or Stop-Process the runner first, then each stage listed
   (stopping the runner does not stop its stage). Then reseed and empty the mailbox:
    Get-CimInstance Win32_Process | Where-Object { $_.ProcessId -ne $PID -and $_.CommandLine -match 'mybooks-runs|free-mcp\.json|factory host_adapter grant' } | Format-List ProcessId, CommandLine
    powershell -ExecutionPolicy Bypass -File $s -Action seed -Arm free > $env:TEMP\seed.log
    if (-not (Select-String -Quiet 'seeded: arm free' $env:TEMP\seed.log)) { throw 'the reseed failed: see seed.log' }
    Invoke-RestMethod -Method Delete http://localhost:8026/api/v1/messages
4. The launched card makes one short paid test launch of the harness here; it is not part of the arm's money.
    python -B measure/tools/arm.py prepare --project measure/free-path/U3/card-$arm-win.yaml --arm free+factory --run $run --seed measure/free-path/U3/seed
5. python -B measure/tools/arm.py launch --prepared $d    # steps 5 and 6 outlast a tool call's limit: in a tool, run them in the background
6. Questions: read $d/test-automation-framework/out/questions.md (or the last reply in $d/harness/), pick the file by
   measure/free-path/U3/answers/README.md (no matching row: other.md), note run, question, file; repeat until none:
    python -B measure/tools/arm.py answer --prepared $d --answer-file measure/free-path/U3/answers/other.md
   Both arms, the work folder for what follows:  $w = (Get-Content $d/prepare.json -Raw | ConvertFrom-Json).work
7. Launched only: the stage runner may outlive the chat session.
    Push-Location $w
    .light-factory/factory/bin/windows-amd64/factory.exe free status --task (Get-ChildItem .light-factory/free -Directory).Name
    Pop-Location    # repeat the three lines until the state ends the wait
   `state: done`: step 8. A question (`state: waiting`): step 6. `state: stopped`: step 8 too; write the stage and its `why`
   beside the price: it is a result, and not a cheaper one than a `done` arm. "The runner is not running", `dead_end`: void.
   Led: the price says "not ended" and no question is open: the agent left the request; repeat once, a second time is the result.
8. python -B measure/tools/arm.py recount --prepared $d    # the result row: $d/run.json

## Reading the two rows
- `money.price` (USD, list price of measure/rates.yaml) is the arm's total, one method for both: every transcript of the
  work folder under ~/.claude/projects (chat session, its subagents, every launched stage). Compare this figure.
- `harness_cost` is the chat session's own figure (never the launched stages); a check only. After answers it adds running
  totals and is too high: read `total_cost_usd` of the last raw file in $d/harness/ instead.
- `money.roads` is the road taken. `wall_s`, `turns`, `tokens` are the chat session's alone. Launched wall time: from `start`
  of run.json to the `done` row, less the waits for the Lead's answers:
    $r = Get-Content "$w\.light-factory\free\*\stages.jsonl" | ForEach-Object { $_ | ConvertFrom-Json }
    $st = @($r | Where-Object kind -in running,resumed,waiting,done); $idle = 0
    for ($i = 0; $i -lt $st.Count - 1; $i++) { if ($st[$i].kind -eq 'waiting') { $idle += ([datetime]$st[$i+1].at - [datetime]$st[$i].at).TotalSeconds } }
    ([datetime]$st[-1].at - [datetime](Get-Content $d/run.json -Raw | ConvertFrom-Json).start).TotalSeconds - $idle
    python -B measure/tools/arm.py compare C:/QAFactory/mybooks-runs/roads1-led/free+factory/run.json C:/QAFactory/mybooks-runs/roads1-launched/free+factory/run.json    # must print: comparable
- Threshold, set before the first run, on the gap in `money.price` (larger / smaller): 1.5 or more names a direction; from
  1.3 to 1.5 a second pair runs in the reverse order; under 1.3 the arms cost the same for this purpose. One pair says this of
  this request, machine and model only: no time gap under two times, no equal quality. Beside each price stand the key.yaml
  defects that arm found. The decision on the launched road is the owner's, whatever the numbers.

## A run is void (repeat it under a new id) when
- `status` is not measured (except `unmeasured: model` whose only extra model is a built-in subagent's), or `money.price` is `unmeasured` or `from`/`to` appears instead of it;
- `money.roads` is not exactly ["led"] in the led arm, ["launched"] in the launched arm;
- `leak` names any path or phrase (read the line before voiding: a scan can be wrong, say why it was; a path under
  Temp/claude/<16 hex>/<a session id of this arm>/ is the arm's own scratch, no leak);
- `money.tokens` names a model other than claude-sonnet-5-5 AND a stage session used it (a built-in subagent on haiku is the
  led road's own cost: name it, do not void). Models by transcript (names are session ids), then the stage sessions:
    Get-ChildItem "$env:USERPROFILE\.claude\projects\$($w -replace '[^A-Za-z0-9]','-')" -Recurse -Filter *.jsonl | ForEach-Object { "$($_.Name): " + ((Select-String -LiteralPath $_.FullName '"model":"[^"]+"' -AllMatches).Matches.Value | Sort-Object -Unique) }
    Select-String -Path "$w\.light-factory\free\*\stages.jsonl" '"kind":"stage_session"' | ForEach-Object Line
- the two arms' harness versions differ, or the playwright server is not connected:
    (Select-String -Path $d/harness/raw-0.jsonl '"claude_code_version":"[^"]+"|"mcp_servers":\[[^\]]*\]' -AllMatches).Matches.Value
- the data was not reseeded (step 3), the stand was not proved seeded (step 2), or an answer went out that no file holds, or compare refuses.
