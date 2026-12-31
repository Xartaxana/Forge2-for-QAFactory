# Stand of the experiment "factory vs free agent" on ao3-wrapper: one Android emulator, one app build.
# card: L-745CWD
#   -Action status   device, boot, installed build, apk hash, DNS cut (the real site must NOT resolve)
#   -Action start    start the emulator `ao3-stand` with DNS cut off, wait for boot (no-op when a device is up)
#   -Action reset    uninstall and reinstall the CI debug build: wipes ALL app data (ratings, tabs, fixtures)
# The emulator is started with `-dns-server 127.0.0.1`: no name resolves inside it, so the app can never
# reach archiveofourown.org (the project's rule: tests never load the real site). `adb reverse` to the
# host's fixture server needs no DNS and keeps working.
param([ValidateSet('status', 'start', 'reset')][string]$Action = 'status')

$sdk = 'C:\QAFactory\android-stand\sdk'
$adb = "$sdk\platform-tools\adb.exe"
$pkg = 'com.example.ao3_wrapper'
$apk = 'C:\QAFactory\android-stand\apk\app-debug.apk'

function Get-Device {
    $line = (& $adb devices) | Where-Object { $_ -match '^emulator-\d+\s+device\s*$' } | Select-Object -First 1
    if ($line) { ($line -split '\s+')[0] } else { $null }
}

switch ($Action) {
    'start' {
        if (Get-Device) { "DEVICE: $(Get-Device) (already up)"; break }
        $env:ANDROID_SDK_ROOT = $sdk; $env:ANDROID_AVD_HOME = 'C:\QAFactory\android-stand\avd'
        # no window: with one, the emulator hangs in its first two minutes while the Windows screen is locked (measured 30.12.2026)
        $p = Start-Process -FilePath "$sdk\emulator\emulator.exe" `
            -ArgumentList '-avd', 'ao3-stand', '-no-window', '-gpu', 'host', '-no-snapshot-save', '-dns-server', '127.0.0.1' -WindowStyle Minimized `
            -RedirectStandardOutput 'C:\QAFactory\android-stand\emulator-fvf2.log' `
            -RedirectStandardError 'C:\QAFactory\android-stand\emulator-fvf2.err' -PassThru
        "emulator pid: $($p.Id)"
        & $adb wait-for-device
        for ($i = 0; $i -lt 100; $i++) {
            if ("$(& $adb shell getprop sys.boot_completed 2>$null)".Trim() -eq '1') { break }
            Start-Sleep -Seconds 3
        }
        "DEVICE: $(Get-Device)"
    }
    'reset' {
        $d = Get-Device
        if (-not $d) { 'NO DEVICE'; exit 2 }
        & $adb -s $d uninstall $pkg | Out-Null
        $r = & $adb -s $d install -r $apk | Select-Object -Last 1
        "reset on ${d}: install $r"
        if ("$r" -notmatch 'Success') { exit 1 }
    }
    'status' {
        $d = Get-Device
        if (-not $d) { 'NO DEVICE'; exit 2 }
        "DEVICE: $d"
        "boot_completed: " + "$(& $adb -s $d shell getprop sys.boot_completed)".Trim()
        $v = (& $adb -s $d shell "dumpsys package $pkg | grep -m1 versionName") 2>$null
        if ($v) { "installed: $pkg $("$v".Trim())" } else { "installed: NOT INSTALLED ($pkg)" }
        "apk sha256: " + (Get-FileHash $apk -Algorithm SHA256).Hash
        $dns = "$(& $adb -s $d shell 'ping -c 1 -W 3 archiveofourown.org >/dev/null 2>&1; echo $?')".Trim()
        $loop = "$(& $adb -s $d shell 'ping -c 1 -W 3 127.0.0.1 >/dev/null 2>&1; echo $?')".Trim()
        if ($dns -ne '0' -and $loop -eq '0') { 'real site: NOT reachable (ok; control ping of loopback passed)' }
        else { "real site: CHECK FAILED (site ping exit=$dns, loopback ping exit=$loop) -- do not run"; exit 1 }
    }
}
