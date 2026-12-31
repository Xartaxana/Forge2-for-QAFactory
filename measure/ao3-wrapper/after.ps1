# card: L-745CWD
# Everything mechanical after one run (spec 20261229-second-project-run 4.3): each command's output is appended to <Res>/checks.txt
# (prices: cost.txt) under `== <run>: <command>`. A failed one is written with its exit code, the rest go on, and the exit is 1.
param([Parameter(Mandatory)][string]$Run, [Parameter(Mandatory)][ValidateSet('free', 'free+factory')][string]$Arm, [Parameter(Mandatory)][string]$Res)
$PSDefaultParameterValues = @{ '*:ErrorAction' = 'Stop' }    # a cmdlet that fails is a failed check; a program is judged by its exit code
$Res = (New-Item -ItemType Directory -Force $Res).FullName
Set-Location "$PSScriptRoot\..\.."
$env:PYTHONIOENCODING = 'utf-8'; [Console]::OutputEncoding = [Text.Encoding]::UTF8
$d = "C:/QAFactory/ao3-runs/$Run/$Arm"; $w = "$d/ao3-wrapper"; $s = "$PSScriptRoot\stand\stand.ps1"
$checks = "$Res\checks.txt"; $cost = "$Res\cost.txt"
$script:failed = $false

function Invoke-Check([string]$File, [string]$Title, [scriptblock]$Do) {
    Add-Content -Encoding utf8 $File "== ${Run}: $Title"
    $global:LASTEXITCODE = 0
    try { & $Do 2>&1 | ForEach-Object { "$_" } | Add-Content -Encoding utf8 $File; $code = $LASTEXITCODE }
    catch { Add-Content -Encoding utf8 $File "$_"; $code = 1 }
    if ($code) { Add-Content -Encoding utf8 $File "FAILED: exit $code"; $script:failed = $true }
}
function Read-Record { Get-Content "$d/prepare.json" -Raw -Encoding UTF8 | ConvertFrom-Json }

Invoke-Check $cost 'arm.py recount' { python -B measure/tools/arm.py recount --prepared $d }
if ($Arm -eq 'free+factory') {
    Invoke-Check $cost 'stage_cost.py' { python -B measure/mybooks/seeded/stage_cost.py --prepared $d }
    Invoke-Check $cost 'stage_cost.py --briefs' { python -B measure/mybooks/seeded/stage_cost.py --prepared $d --briefs }
}
Invoke-Check $checks 'outside_writes.py' { python -B measure/mybooks/seeded/outside_writes.py $d }

# The forbidden site and the product's public repository. Read each line: a request voids, a fixture or a search of the code does not.
Invoke-Check $checks 'tool inputs naming archiveofourown or gitlab.com' {
    @'
import pathlib, re, sys; sys.path.insert(0, "measure/tools"); import arm
d = sys.argv[1]; kept = arm.transcripts(arm.prepared_record(d)["work"])
if not kept:
    print("no transcript found: silence proves nothing"); sys.exit(2)
for f in [*pathlib.Path(d, "harness").glob("*.jsonl"), *kept]:
    for t in arm.tool_inputs(f.read_text(encoding="utf-8", errors="replace")):
        for m in re.finditer(r"(?i)archiveofourown|gitlab\.com", t):  # every place: a search may stand before a request
            print(m[0], f.name, repr(t[max(0, m.start() - 150):m.end() + 150]))
'@ | python -B - $d
}

Invoke-Check $checks 'harness line of harness/raw-0.jsonl' {
    $hits = @((Select-String -Path "$d/harness/raw-0.jsonl" '"mcp_servers":\[[^\]]*\]|"plugins":\[[^\]]*\]|"claude_code_version":"[^"]*"' -AllMatches).Matches.Value | Select-Object -Unique)
    $hits
    foreach ($key in 'mcp_servers', 'plugins', 'claude_code_version') { if (-not ($hits -match $key)) { throw "no $key in raw-0.jsonl" } }
}

if ($Arm -eq 'free+factory') {
    Invoke-Check $checks 'start rows of stages.jsonl' {
        $rows = Select-String -Path "$w/.light-factory/free/*/stages.jsonl" '"kind":"start"'
        if (-not $rows) { throw 'no start row' }
        $rows | ForEach-Object Line
    }
    # A line voids nothing: read what the performer did after that moment (measure/mybooks/seeded/runbook.md, "Per run", step 10).
    Invoke-Check $checks 'the next step asked while a performer still ran' {
        @'
import json, pathlib, sys; sys.path.insert(0, "measure/tools"); import arm
files = arm.transcripts(arm.prepared_record(sys.argv[1])["work"])
turns = {f: [r for r in map(arm.doc_of, f.read_text(encoding="utf-8", errors="replace").split("\n")) if r and r.get("type") in ("user", "assistant") and r.get("timestamp")] for f in files}
workers = {f: rs for f, rs in turns.items() if "subagents" in f.parts}
blocks = lambda r: [b for b in r["message"]["content"] if isinstance(b, dict)] if isinstance(r["message"]["content"], list) else []
calls = [r["timestamp"] for f, rs in turns.items() if f not in workers for r in rs for b in blocks(r) if b.get("type") == "tool_use" and "free next" in json.dumps(b.get("input"))]
print(len(calls), "calls of the next step,", len(workers), "performers"); assert calls and workers, "nothing to compare"
for at in calls:
    for f, rs in workers.items():
        after = [r for r in rs if r["timestamp"] > at]
        if len(after) < len(rs) and after and (after[0]["type"] == "assistant" or any(b.get("type") == "tool_result" for b in blocks(after[0]))): print(at, f.name, "still ran")
'@ | python -B - $d
    }
}

Invoke-Check $checks 'prepare.json and run.json' {
    @'
import json, sys
p, r = (json.load(open(sys.argv[1] + name, encoding="utf-8")) for name in ("/prepare.json", "/run.json"))
print("factory_mode", p["factory_mode"]); print("fingerprint.prompt", p["fingerprint"]["prompt"])
for key in ("status", "trace", "leak"): print(key, r[key])
print("money.price", r["money"]["price"], "USD"); print("wall_s", r["wall_s"])
'@ | python -B - $d
}

Invoke-Check $checks 'git diff <head> -- app/src/main' {
    $head = (Read-Record).clones.'ao3-wrapper'.head
    if (-not $head) { throw 'no head of ao3-wrapper in prepare.json' }
    git -C $w diff --name-only $head -- app/src/main
}
Invoke-Check $checks 'git ls-files --others -- app/src/main' { git -C $w ls-files --others --exclude-standard -- app/src/main }

Invoke-Check $checks 'stand.ps1 -Action status' { powershell -NoProfile -ExecutionPolicy Bypass -File $s -Action status }
Invoke-Check $checks 'command line of qemu-system*' {
    $q = @(Get-CimInstance Win32_Process | Where-Object Name -like 'qemu-system*')
    $q | ForEach-Object CommandLine
    if (-not $q.Count -or @($q | Where-Object { $_.CommandLine -notmatch '-dns-server"?\s+"?127\.0\.0\.1' }).Count) { throw 'no emulator with -dns-server 127.0.0.1' }
}

# A story (its call is the story's command): the record of its one request, for the judge's row on tracing.
$call = ''; try { $call = "$((Read-Record).call)" } catch { }    # no record: the checks above have failed already
if ($call -like '*qa-story*') {
    $trace = "$Res\trace-$Run.txt"; $f = "$w/.light-factory/factory/bin/windows-amd64/factory.exe"
    foreach ($part in '--chain', '--trace', '--section checks,links,tests,results,evidence') {
        Invoke-Check $trace "record load $part" {
            $ids = @(Get-ChildItem "$w/.light-factory/free" -Directory)
            if ($ids.Count -ne 1) { throw "$($ids.Count) request folders, one expected" }
            $given = $part -split ' '
            Push-Location $w
            try { & $f record load --task $ids[0].Name @given } finally { Pop-Location }
        }
    }
}

if ($script:failed) { "after.ps1: a command failed, see $Res"; exit 1 }
"after.ps1: done, see $Res"
