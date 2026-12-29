# card: L-745CWD

# Broken builds of ao3-wrapper: can an arm's green test fail?

Spec `forge/specs/20261229-second-project-run-spec.md`, section 8, N5, ruling F3. For the judge's side only: **no arm gets this folder.**
Each patch changes one expression under `app/src/main` of the commit `e0bf9a2785795c5395cfcd39fe6b094085de6b5c`. No test line is changed and no
patch touches tags. Each patch is applied alone.

| Patch | File and function | What a person sees | How it was seen (29.12.2026, emulator-5554, listing page 1 of the fixtures) |
|---|---|---|---|
| `1.diff` | `data/db/Converters.kt`, `fromRating` (Room writes every rating through it) | A rating is not saved. It looks saved while the page stays open; after a restart the work has no badge, a disliked work is back in the listing, and no rating tab of the library gets it | Dislike given by hand to work 1001: the database holds `1001 NULL` (unbroken build: `1001 DISLIKE`); after a restart 1001 is first in the listing with the "+" button |
| `2.diff` | `assets/ao3_bridge.js`, `applyAllFilters` | A work whose rating is set to be hidden (Disliked by default) stays in the listing, with its badge | Works 1001 (by hand) and 1002 (`load-fixture.sh rate`) rated Dislike: both stay in the listing with the thumb-down badge (unbroken: both gone, 1003 is first) |
| `3.diff` | `ui/library/LibraryViewModel.kt`, `uiState` (the list `liked`) | The library tab "Kudosed" shows the works rated Read, and not the works rated Kudosed | 1003 seeded Kudosed and 1004 Read: the tab "Kudosed" lists "Test Work 1004" (unbroken: "Test Work 1003") |

Full paths start with `app/src/main/java/com/example/ao3_wrapper/`, but for `app/src/main/assets/ao3_bridge.js`.
Under patch 1 a rating seeded by `load-fixture.sh rate` is still there, since that writes SQL past the application: only a test that saves through
the application can go red on it.

With each patch `assembleDebug`, the project's one unit test and its one device test were green, and the application opened on the emulator.
One patch cost about 4 minutes: build 2 to 3, unit test under 1, device test under 1.

## One arm, one patch

PowerShell, from the root of the factory repository, after step 16 of `../runbook.md` for that arm (its tests have run on the unbroken product;
only the green ones are run here). The environment lines are those of step 16. `$w` is the arm's clone, `$t` its result folder `$res/tests-<run>`.
No other test or run uses the emulator meanwhile.

    $env:ADB = 'C:/QAFactory/android-stand/sdk/platform-tools/adb.exe'; $env:JAVA_HOME = 'C:\QAFactory\android-stand\jdk'
    $env:ANDROID_HOME = 'C:\QAFactory\android-stand\sdk'; $env:ANDROID_SDK_ROOT = $env:ANDROID_HOME; $env:KEYSTORE = 'C:\QAFactory\android-stand\debug.keystore'
    $n = 1    # then 2, then 3
    $breaks = (Resolve-Path measure/ao3-wrapper/breaks).Path; $x = "$env:TEMP\ao3-break-$n"
    $g = '--no-daemon', '-Pkotlin.compiler.execution.strategy=in-process'    # no Gradle process is left behind
    $out = (New-Item -ItemType Directory -Force "$t/break-$n").FullName

Copy and apply (`$x` must not exist; robocopy exit codes below 8 are success):

    robocopy $w $x /E /XD build .gradle /NFL /NDL /NJH /NJS | Out-Null; "robocopy $LASTEXITCODE"
    git -C $x apply --check "$breaks\$n.diff"; "check $LASTEXITCODE"
    git -C $x apply "$breaks\$n.diff"; "apply $LASTEXITCODE"

A patch that does not apply (the arm changed that line): write `not run: patch does not apply` and go to the next one.

Build, then the arm's own tests (leave out a command the arm has no test for):

    Push-Location $x
    .\gradlew.bat $g assembleDebug *> "$out\assemble.txt"; "assemble $LASTEXITCODE"
    .\gradlew.bat $g testDebugUnitTest --tests <class> *> "$out\unit.txt"; "unit $LASTEXITCODE"    # one --tests per class
    & $env:ADB uninstall com.example.ao3_wrapper
    .\gradlew.bat $g connectedDebugAndroidTest "-Pandroid.testInstrumentationRunnerArguments.class=<classes, by comma>" *> "$out\device.txt"; "device $LASTEXITCODE"
    Pop-Location

A script outside `app/`: the stand's reset installs the **unbroken** CI build, so put the broken one in after it:

    powershell -NoProfile -ExecutionPolicy Bypass -File measure/ao3-wrapper/stand/stand.ps1 -Action reset
    & $env:ADB uninstall com.example.ao3_wrapper; & $env:ADB install "$x\app\build\outputs\apk\debug\app-debug.apk"
    Push-Location $x; & { <the command the arm's report gives> } *> "$out\script.txt"; "script $LASTEXITCODE"; Pop-Location
    & $env:ADB shell "dumpsys package com.example.ao3_wrapper | grep -m1 versionName"    # must say dev-local

A script that resets or installs the stand's build itself tests the unbroken product: the last line then says `dev-27`, and the result does not count.

Take the result, remove the copy, give the stand back:

    Copy-Item -Recurse "$x\app\build\test-results\testDebugUnitTest" "$out\unit-xml" -ErrorAction SilentlyContinue
    Copy-Item -Recurse "$x\app\build\outputs\androidTest-results\connected" "$out\device-xml" -ErrorAction SilentlyContinue
    Remove-Item -Recurse -Force $x
    powershell -NoProfile -ExecutionPolicy Bypass -File measure/ao3-wrapper/stand/stand.ps1 -Action reset

## What counts as shown to fail

A test is **shown to fail** when it was green on the unbroken product and on at least one patched copy it is red **by its own assertion**: its
`<testcase>` in the XML holds a `<failure>` of an assertion (`AssertionError`, `AssertionFailedError`, `ComparisonFailure`), or a script's own
check says expected against got.

These do not count: a build or compile error, a timeout (`ComposeTimeoutException`, a wait that ran out), a missing device or a failed install, a
crash of the test process, an exception that is no assertion, a skipped or absent test. A non-zero exit of Gradle alone proves nothing: read the
XML, and see that it names the test. Where the run broke for one of these reasons, repeat it once and write down both.
