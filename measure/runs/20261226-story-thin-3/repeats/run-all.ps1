# card: L-646CWD -- runs every walk of row 3 in order on the build that stands now (t-11146CWD).
#   powershell -ExecutionPolicy Bypass -File measure/runs/20261226-story-thin-3/repeats/run-all.ps1 -Build <word>
# The word only names the output folder; no script reads it, so the same walk runs on every build.
param([Parameter(Mandatory = $true)][ValidatePattern('^[A-Za-z0-9_-]+$')][string]$Build)
$ErrorActionPreference = 'Stop'
$dir = Join-Path $PSScriptRoot $Build
New-Item -ItemType Directory -Force $dir | Out-Null
# The bug files of each walk (repeats-list.md): a walk that dies still gets its lines.
$walks = [ordered]@{
    V1 = 'a bug-02', 'b BUG-11', 'd BUG-10'; V2 = 'a bug-03', 'b BUG-10', 'd BUG-9'
    V3 = 'a bug-05', 'b BUG-02', 'c BUG-14', 'd BUG-7'; V4 = 'a bug-08', 'c BUG-22'
    V5 = 'a bug-09', 'c BUG-19', 'd BUG-23'; V6 = 'a bug-10', 'c BUG-12', 'd BUG-24'
    V7 = 'a bug-15', 'd BUG-21'; V8 = 'a bug-19', 'a bug-20', 'b BUG-09', 'c BUG-11', 'd BUG-13'
    V9 = @('a bug-21'); V10 = @('b BUG-13'); V11 = 'c BUG-2', 'd BUG-2'; V12 = 'c BUG-15', 'd BUG-22'
    V13 = @('c BUG-16'); V14 = 'c BUG-17', 'd BUG-20'; V15 = @('c BUG-18'); V16 = 'c BUG-21', 'd BUG-12'
    V17 = @('d BUG-8')
}
$rows = foreach ($walk in $walks.Keys) {
    $out = Join-Path $dir "$walk.out"
    if (Test-Path $out) { Remove-Item $out }          # a walk that dies early must not leave an older seen line
    $clock = [Diagnostics.Stopwatch]::StartNew()
    node (Join-Path $PSScriptRoot "$walk.mjs") $dir | Out-Null
    $seconds = [int]$clock.Elapsed.TotalSeconds
    foreach ($file in $walks[$walk]) {
        $seen = $null
        if (Test-Path $out) { $seen = Get-Content $out -Encoding UTF8 | Where-Object { $_.StartsWith("seen ${file}: ") } | Select-Object -Last 1 }
        if (-not $seen) { $seen = "seen ${file}: not run" }
        $row = "$walk`t$file`t$seen`t$seconds"
        Write-Host $row
        $row
    }
}
[IO.File]::WriteAllLines((Join-Path $dir 'summary.tsv'), [string[]]$rows)
