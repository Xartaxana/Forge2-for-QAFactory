# card: L-698CWD -- runs the row 3 walks Q* of the fifth thin pass on the build that stands now (t-11523CWD).
#   powershell -ExecutionPolicy Bypass -File measure/runs/20261228-story-thin-5/repeats/run-all.ps1 -Build <word> [-Only Q1,Q4]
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
    Q1  = 'b BUG-10-guest-stuck-on-sign-in.md', 'c 11-checkout-signin-stays.md'
    Q2  = 'b BUG-18-register-loses-checkout.md', 'd BUG-24-registration-loses-way-to-checkout.md'
    Q3  = 'b BUG-11-order-costs-more-than-shown.md', 'c 18-checkout-charges-unshown-sum.md', 'd BUG-21-checkout-charges-another-total.md'
    Q4  = 'b BUG-13-add-during-order-lost.md', 'd BUG-05-book-added-during-checkout-is-lost.md'
    Q5  = @('b BUG-14-two-buyers-checkout-500.md')
    Q6  = 'b BUG-15-double-merge-drops-items.md', 'c 02-simultaneous-merges-lose-line.md', 'd BUG-26-two-merges-at-once-delete-guest-books.md'
    Q7  = 'b BUG-16-wishlist-move-adds-two.md', 'c 19-wishlist-double-click-two-copies.md', 'd BUG-25-double-press-move-to-cart-adds-two.md'
    Q8  = @('b BUG-19-huge-ids-500.md')
    Q9  = @('b BUG-20-huge-total-500.md')
    Q10 = 'b BUG-21-line-above-999-stuck.md', 'c 05-line-exceeds-999.md', 'd BUG-11-cart-line-passes-999.md'
    Q11 = 'b BUG-23-refusal-does-not-say-how-many-left.md', 'b BUG-24-refused-checkout-summary-blank.md', 'c 15-short-stock-no-count.md', 'd BUG-09-checkout-refusal-omits-books-and-counts.md', 'd BUG-17-checkout-summary-stays-loading.md'
    Q12 = 'b BUG-25-deleted-book-leaves-cart-silently.md', 'c 16-deleted-book-silent.md'
    Q13 = 'b BUG-26-sign-in-changes-cart-silently.md', 'c 12-merge-changes-silently.md', 'd BUG-19-sign-in-changes-cart-silently.md'
    Q14 = @('b BUG-27-free-shipping-at-exactly-50.md')
    Q15 = @('b BUG-28-cart-responses-carry-session-id.md')
    Q16 = 'b BUG-29-book-page-add-drops-keyboard-focus.md', 'b BUG-30-wishlist-move-drops-keyboard-focus.md', 'c 22-keyboard-focus-lost.md', 'd BUG-27-book-page-add-drops-keyboard-focus.md', 'd BUG-28-wishlist-move-drops-keyboard-focus.md'
    Q17 = 'c 10-cart-quantity-silent-reject.md', 'd BUG-20-cart-quantity-zero-silently-ignored.md'
    Q18 = 'c 23-notice-covers-cart-counter.md', 'd BUG-23-notice-covers-cart-link-on-phone.md'
    Q19 = @('d BUG-18-checkout-lists-no-books.md')
    Q20 = @('d BUG-29-server-error-shown-as-technical-text.md')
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
