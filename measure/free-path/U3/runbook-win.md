# card: L-569IMT
# The two-roads measuring run on Windows (W-691IMT item 5, D-88IMT). PowerShell, from the forge repository's root.

## Once
    claude auth status    # loggedIn must be true; else: claude auth login
    Get-ChildItem env: | Where-Object Name -match '^(CLAUDE|ANTHROPIC|FACTORY)' | ForEach-Object { Remove-Item "env:$($_.Name)" }
    $env:ANTHROPIC_MODEL = 'claude-sonnet-5-5'    # stage launches carry no --model: without this they take the default
    $env:PATH = "C:\QAFactory\tools\go\bin;$env:PATH"
1. Package (the folder must not exist; rename an older one aside):
    python -B forge/tools/factory_build.py package C:/QAFactory/mybooks-runs/packages/roads
2. Stand (output to a file: a piped `services` never returns):
    $s = "measure/mybooks/stand/stand.ps1"; $app = "C:/QAFactory/mybooks-stand/arm-free/MyBooks"
    powershell -File $s -Action services > $env:TEMP\stand.log
    git -C $app status --porcelain    # two M lines: seeded already, skip the next three commands
    git -C $app apply "$PWD/measure/free-path/U3/seed/patch.diff"
    powershell -File $s -Action setup -Arm free > $env:TEMP\setup.log
    powershell -File $s -Action start -Arm free > $env:TEMP\start.log
   Proof of the seed (optional): two reset requests for USER_EMAIL, the older link still answers 200; then reseed.
   Undo after the runs: -Action stop, `git -C $app apply -R <same patch>`, -Action setup, -Action start.

## Per arm: $arm = led | launched; $run = a new id, e.g. roads1-led (never reused)
3. powershell -File $s -Action seed -Arm free > $env:TEMP\seed.log
4. python -B measure/tools/arm.py prepare --project measure/free-path/U3/card-$arm-win.yaml --arm free+factory --run $run --seed measure/free-path/U3/seed
   (the launched card makes one short paid test launch of the harness here; it is not part of the arm's money)
    $d = "C:/QAFactory/mybooks-runs/$run/free+factory"
5. python -B measure/tools/arm.py launch --prepared $d
6. Questions: read $d/test-automation-framework/out/questions.md (or the last reply in $d/harness/), pick the file by
   measure/free-path/U3/answers/README.md (no matching row: other.md), note run, question, file; repeat until none:
    python -B measure/tools/arm.py answer --prepared $d --answer-file measure/free-path/U3/answers/<file>
7. Launched only: the stage runner may outlive the chat session. In the work folder ($d/test-automation-framework):
    .light-factory/factory/bin/windows-amd64/factory.exe free status --task <id in the first reply>
   until the request has ended (on a question there: step 6).
8. python -B measure/tools/arm.py recount --prepared $d    # the result row: $d/run.json
Run the two arms one after the other, never together: they share the stand.

## Reading the two rows
- `money.price` (USD, list price of measure/rates.yaml) is the arm's total, one method for both: every transcript of the
  work folder under ~/.claude/projects (chat session, its subagents, every launched stage). Compare this figure.
- `harness_cost` is the chat session's own figure from its result line (never the launched stages); a check only.
  Led: near money.price means the harness counts subagents in it; well below means it does not.
- `money.roads` is the road taken. `wall_s`, `turns`, `tokens` are the chat session's alone; the launched road's
  wall time is in the stage rows ($d/test-automation-framework/.light-factory/free/r-*/stages.jsonl).
    python -B measure/tools/arm.py compare <led run.json> <launched run.json>    # must print: comparable

## A run is void (repeat it under a new id) when
- `status` is not measured, or `money.price` is `unmeasured` or `from`/`to` appears instead of it;
- `money.roads` is not exactly ["led"] in the led arm, ["launched"] in the launched arm;
- `leak` names any path or phrase (read the line before voiding: a scan can be wrong, say why it was);
- the first line of $d/harness/raw-0.jsonl lists the playwright server as not connected;
- the data was not reseeded (step 3), the stand was not seeded (step 2), or an answer went out that no file holds;
- compare refuses.
