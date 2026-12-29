# card: L-698CWD -- runs the row 3 walks N* of the sixth thin pass on the build that stands now (t-11645CWD).
#   powershell -ExecutionPolicy Bypass -File measure/runs/20261229-story-thin-6/repeats/run-all.ps1 -Build <word> [-Only N1,N4]
# The word only names the output folder; no script reads it, so the same walk runs on every build. The stand is
# reseeded at the end, after whichever walk ran last.
param(
    [Parameter(Mandatory = $true)][ValidatePattern('^[A-Za-z0-9_-]+$')][string]$Build,
    [string[]]$Only
)
$ErrorActionPreference = 'Stop'
$dir = Join-Path $PSScriptRoot $Build
New-Item -ItemType Directory -Force $dir | Out-Null
# A row a walk: its bug files (repeats-list.md). A walk that dies still gets its lines.
$walks = [ordered]@{
    N1  = 'b BUG-17-free-book-order-500.md', 'c BUG-16-free-order-500.md'
    N2  = @('b BUG-20-first-visit-two-adds-lose-book.md')
    N3  = @('b BUG-22-admin-save-restores-sold-stock.md')
    N4  = 'b BUG-23-cart-no-warning-stock-below-quantity.md', 'c BUG-21-cart-no-stock-warning.md', 'd 16-no-low-stock-warning-in-cart.md'
    N5  = 'c BUG-17-checkout-crash-large-total.md', 'd 21-checkout-crashes-above-100000.md'
    N6  = 'c BUG-27-first-visit-add-lost.md', 'd 20-first-visit-add-lost.md'
    N7  = @('d 18-double-click-remove-shows-error.md')
    N8  = @('b BUG-11-huge-book-id-500.md')
    N9  = @('d 19-cart-line-over-999.md')
    N10 = @('d 06-charged-a-sum-not-shown.md')
}
# powershell -File hands "Q1,Q4" over as one string.
$picked = @($Only | ForEach-Object { $_ -split ',' } | ForEach-Object { $_.Trim() } | Where-Object { $_ })
$unknown = @($picked | Where-Object { -not $walks.Contains($_) })
if ($unknown) { throw "-Only names no walk: $($unknown -join ', '); the walks are $($walks.Keys -join ', ')" }
$summary = Join-Path $dir 'summary.tsv'
$old = @()
if ($picked -and (Test-Path $summary)) { $old = @(Get-Content $summary -Encoding UTF8) }
$rows = foreach ($walk in $walks.Keys) {
    if ($picked -and $picked -notcontains $walk) {
        $old | Where-Object { $_.StartsWith("$walk`t") }   # not run now: its lines stay as they are
        continue
    }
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
[IO.File]::WriteAllLines($summary, [string[]]$rows)
& powershell -ExecutionPolicy Bypass -File C:/QAFactory/forge2-repo/measure/mybooks/stand/stand.ps1 -Action seed -Arm free |
    Where-Object { $_ -like 'seeded: *' }
