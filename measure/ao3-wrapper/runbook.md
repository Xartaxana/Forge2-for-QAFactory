# card: L-642CWD
# The first ao3-wrapper run, arm `free`. PowerShell, from the root of C:/QAFactory/forge2-repo, on the merged commit.
Arm `free+factory` waits for a knowledge store of this project (made by an onboarding run); until then `prepare` refuses it.

## Once: one PowerShell window for everything
Run only the first code block of "Once" of `measure/free-path/U3/runbook-win.md` (the lines before its step 1), without its
`$s` and `$app` line. Its other steps seed the MyBooks stand: not for ao3. Then:

    $s = "measure/ao3-wrapper/stand/stand.ps1"

## Before money is spent
1. The stand's real status. Start it when no device is up:
    Start-Process powershell -WindowStyle Hidden "-ExecutionPolicy Bypass -File $s -Action start" -PassThru | Wait-Process
    powershell -NoProfile -ExecutionPolicy Bypass -File $s -Action status; $LASTEXITCODE
   Expected: the four strings of `precheck_expect` and `0`. If only `dev-27` is missing, compare the installed version with the apk and correct the card.
2. No leak phrase in the product (prints nothing), the pin holds (e0bf9a2785795c5395cfcd39fe6b094085de6b5c), the tree is clean (nothing):
    git -C C:/QAFactory/ao3-wrapper grep -nF -e question_or_accept -e question_with_steps -e autotest_required -e mock_stated -e stated_count -e bugs_by_root -e v2026-11-25-hand -e W-787CWD -e W-788CWD
    git -C C:/QAFactory/ao3-wrapper rev-parse HEAD
    git -C C:/QAFactory/ao3-wrapper status --porcelain
3. Both dry runs, exit 0:
    python -B measure/tools/arm.py prepare --project measure/ao3-wrapper/project.yaml --arm free --run x --dry-run
    python -B measure/tools/arm.py prepare --project measure/mybooks/project.yaml --arm free --run x --dry-run
4. The real prepare, after a reset, and the task file the prompt names (the last command prints nothing):
    powershell -NoProfile -ExecutionPolicy Bypass -File $s -Action reset
    python -B measure/tools/arm.py prepare --project measure/ao3-wrapper/project.yaml --arm free --run ao3-1
    $d = "C:/QAFactory/ao3-runs/ao3-1/free"; $w = "$d/ao3-wrapper"
    New-Item -ItemType Directory -Force $w/task; Copy-Item measure/ao3-wrapper/story/LOCAL-1.md $w/task/LOCAL-1.md
    git -C $w add task; git -C $w -c user.name=prepare -c user.email=prepare@local commit -q --amend --no-edit; git -C $w status --porcelain
5. The command and the environment, no session:
    python -B measure/tools/arm.py launch --prepared $d --dry-run
   Expected: no `--mcp-config` in `command`; `ADB`, `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_SDK_ROOT`, `KEYSTORE` in `env_names`.
6. The two neutral scripts on the real stand (launch writes the same bytes again). `Test-Path` must print True:
    python -B -c "import json,sys; sys.path.insert(0,'measure/tools'); import arm; d=sys.argv[1]; arm.write_reset(d, json.load(open(d+'/prepare.json',encoding='utf-8')))" $d
    $bash = Join-Path (Split-Path (Split-Path (Get-Command git).Source)) 'bin\bash.exe'; Test-Path $bash
    Push-Location $w; & $bash ../reset-stand.sh; $LASTEXITCODE; & $bash ../status-stand.sh; $LASTEXITCODE; Pop-Location
   Expected: `reset on emulator-...: install Success`, `0`, the status lines, `0`.
   Your choice, costs a little money: one short session with the flags of step 5's `command` in an empty folder; read its `init` line for servers and plugins.

## The paid run, then its checks
7. The paid run:
    python -B measure/tools/arm.py launch --prepared $d
   No server and none of the plugins qa-factory, backlog, cost-band:
    (Select-String -Path $d/harness/raw-0.jsonl '"mcp_servers":\[[^\]]*\]|"plugins":\[[^\]]*\]' -AllMatches).Matches.Value
   Every tool input that names the forbidden host, subagents included (paste from column 0, without the ``` lines):
```
@'
import pathlib, sys; sys.path.insert(0, "measure/tools"); import arm
d = sys.argv[1]; files = [*pathlib.Path(d, "harness").glob("*.jsonl"), *arm.transcripts(arm.prepared_record(d)["work"])]
assert len(files) > 1, "no transcript found"
for f in files:
    for t in arm.tool_inputs(f.read_text(encoding="utf-8", errors="replace")):
        if "archiveofourown" in t: print(f.name, repr(t[:300]))
'@ | python -B - $d
```
   Read each line; a request to the host voids the run, a fixture or a search of the code does not.
8. Reading the row and voiding: "Reading the two rows" and "A run is void" of `measure/free-path/U3/runbook-win.md`.
