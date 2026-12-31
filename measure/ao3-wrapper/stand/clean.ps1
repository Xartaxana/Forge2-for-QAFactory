# card: L-745CWD
# The emulator with its data wiped and the first build installed; nothing of the last run left on the host.
# Between two runs, and between two arms at the judge's side. Never given to an arm.
param([int]$BootSeconds = 420, [string]$Since)    # -Since: the start of the last run (its run.json); a fixture server older than that is not ours
$sdk = 'C:\QAFactory\android-stand\sdk'; $adb = "$sdk\platform-tools\adb.exe"; $stand = "$PSScriptRoot\stand.ps1"
$alive = Get-CimInstance Win32_Process | Where-Object { $_.Name -like 'claude*' -and $_.CommandLine -match 'setting-sources[= ]"?project,local' }    # the card's flag; a desktop session's list begins with `user`
if ($alive) { $alive | Format-List ProcessId, CommandLine; 'A RUN IS STILL ALIVE: nothing cleaned'; exit 3 }
$jdk = 'C:\QAFactory\android-stand\jdk\*'
$left = @(Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'serve-fixtures') -or ($_.Name -eq 'java.exe' -and "$($_.ExecutablePath) $($_.CommandLine)" -match 'android-stand|GradleDaemon') })
$ours, $other = $left.Where({ $_.ExecutablePath -like $jdk -or ($_.Name -eq 'node.exe' -and $Since -and $_.CreationDate -gt [datetime]$Since) }, 'Split')
$up = & $adb devices | Select-String '^emulator-'
if ($up -and "$(& $adb emu avd name 2>$null | Select-Object -First 1)".Trim() -ne 'ao3-stand') { $up | ForEach-Object Line; 'NOT OUR EMULATOR'; exit 3 }
if ($other) { $other | Format-List ProcessId, CommandLine; 'NOT OURS: nothing stopped'; exit 3 }
$ours | ForEach-Object { "stopped: $($_.Name) $($_.ProcessId)"; Stop-Process -Id $_.ProcessId -Force }
if ($up) { & $adb emu kill 2>$null | Out-Null; Get-Process qemu-system* -ErrorAction SilentlyContinue | Wait-Process -Timeout 60 -ErrorAction SilentlyContinue }
for ($i = 0; $i -lt 30 -and (& $adb devices | Select-String '^emulator-'); $i++) { Start-Sleep 2 }
if (& $adb devices | Select-String '^emulator-') { 'THE OLD EMULATOR DID NOT STOP'; exit 1 }
$env:ANDROID_SDK_ROOT = $sdk; $env:ANDROID_AVD_HOME = 'C:\QAFactory\android-stand\avd'
# no window: with one, the emulator hangs in its first two minutes while the Windows screen is locked (measured 30.12.2026)
$p = Start-Process "$sdk\emulator\emulator.exe" -ArgumentList '-avd', 'ao3-stand', '-no-window', '-gpu', 'host', '-no-snapshot-load', '-no-snapshot-save', '-wipe-data', '-dns-server', '127.0.0.1' -WindowStyle Minimized -PassThru
"emulator pid: $($p.Id)"
for ($i = 0; $i -lt $BootSeconds / 3; $i++) { if ("$(& $adb shell getprop sys.boot_completed 2>$null)".Trim() -eq '1') { break }; Start-Sleep 3 }
powershell -NoProfile -ExecutionPolicy Bypass -File $stand -Action reset; if ($LASTEXITCODE) { exit 1 }
powershell -NoProfile -ExecutionPolicy Bypass -File $stand -Action status; exit $LASTEXITCODE
