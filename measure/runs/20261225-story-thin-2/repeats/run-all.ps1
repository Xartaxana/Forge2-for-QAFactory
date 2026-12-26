# card: A27 -- runs every walk of row 3 in order on the build that stands now (t-11103CWD).
#   powershell -ExecutionPolicy Bypass -File measure/runs/20261225-story-thin-2/repeats/run-all.ps1 -Build <word>
# The word only names the output folder; no script reads it, so the same walk runs on every build.
param([Parameter(Mandatory = $true)][ValidatePattern('^[A-Za-z0-9_-]+$')][string]$Build)
$ErrorActionPreference = 'Stop'
$dir = Join-Path $PSScriptRoot $Build
New-Item -ItemType Directory -Force $dir | Out-Null
$rows = foreach ($walk in 'W1', 'W2', 'W3', 'W4', 'W5', 'W6', 'W7', 'W9', 'W10', 'W11', 'W13', 'W14', 'W15', 'W17', 'W18') {
    $out = Join-Path $dir "$walk.out"
    if (Test-Path $out) { Remove-Item $out }          # a walk that dies early must not leave an older seen line
    $clock = [Diagnostics.Stopwatch]::StartNew()
    node (Join-Path $PSScriptRoot "$walk.mjs") $dir | Out-Null
    $seen = $null
    if (Test-Path $out) { $seen = Get-Content $out -Encoding UTF8 | Select-Object -Last 1 }
    if ($seen -notmatch '^seen: ') { $seen = 'seen: not run' }
    $row = "$walk`t$seen`t$([int]$clock.Elapsed.TotalSeconds)"
    Write-Host $row
    $row
}
[IO.File]::WriteAllLines((Join-Path $dir 'summary.tsv'), [string[]]$rows)
