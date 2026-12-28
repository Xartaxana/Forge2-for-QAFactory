# card: L-698CWD -- runs every walk of row 3 in order on the build that stands now (t-11331CWD).
#   powershell -ExecutionPolicy Bypass -File measure/runs/20261228-story-thin-4/repeats/run-all.ps1 -Build <word>
# The word only names the output folder; no script reads it, so the same walk runs on every build.
param([Parameter(Mandatory = $true)][ValidatePattern('^[A-Za-z0-9_-]+$')][string]$Build)
$ErrorActionPreference = 'Stop'
$dir = Join-Path $PSScriptRoot $Build
New-Item -ItemType Directory -Force $dir | Out-Null
# The bug files of each walk (repeats-list.md): a walk that dies still gets its lines.
$walks = [ordered]@{
    P1  = 'a 03-huge-book-id-500.md', 'd 16-too-large-id-gives-500.md'
    P2  = 'a 07-cart-page-silent-on-shortage.md', 'd 07-cart-page-ignores-short-stock.md'
    P3  = @('a 09-cart-quantity-zero-silent.md')
    P4  = 'a 10-sign-in-merge-silent.md', 'd 02-merge-changes-silently.md'
    P5  = 'a 11-stuck-on-login-after-checkout.md', 'd 03-checkout-sign-in-stays-on-login.md'
    P6  = 'a 17-place-order-charges-total-never-shown.md', 'd 11-order-includes-books-added-after-quote.md'
    P7  = @('a 18-deleted-book-leaves-cart-silently.md')
    P8  = 'a 19-deactivated-shopper-still-shown-signed-in.md', 'b BUG-12-deactivated-account-adds-as-guest.md'
    P9  = @('a 20-phone-notices-cover-cart-link.md')
    P10 = @('d 18-registration-loses-return-to-checkout.md')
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
