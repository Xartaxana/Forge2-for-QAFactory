# Measured on the emulator before the runs (node N4 of the second project's spec)

By the Lead, 29.12.2026, 20:50Z to 21:20Z; no paid run, no other timed run. Clone: `C:/QAFactory/ao3-runs/measure-tests/ao3-wrapper` at e0bf9a2785795c5395cfcd39fe6b094085de6b5c.

| step | what was done | what came out |
|---|---|---|
| M0 | the stand's folder cleaned of what tells of earlier runs | `README.md`, `first-launch.png` and `dl` moved out of `C:/QAFactory/android-stand` to `C:/QAFactory/ao3-stand/moved-20261229`; left: `apk`, `avd`, `jdk`, `sdk`, the keystore and the emulator's own logs, with no hit for the earlier runs' path |
| M1 | the emulator started by `stand.ps1`, then its status | exit 0; device emulator-5554, boot completed, build dev-27, the real site not reachable; the emulator's own command line holds `-dns-server 127.0.0.1`; sha256 of the application begins 2be609ca |
| M2 | `clean.ps1` | exit 0 in 87 s; a planted file gone, no port forwarded, the packages and the WebView unchanged, the application opens and shows its "Couldn't load this page" with Retry, as it must with no network |
| M3 | in the clone: `gradlew assembleDebug testDebugUnitTest`; then `connectedDebugAndroidTest` twice; then the stand's reset and status | first build and unit tests 370 s (one unit test, green); device tests 101 s the first time, 18 s the second (one test, green); **the device task removes the application at its end**: after it the reset puts it back (status exit 0) |
| M4 | the project's own means: `make-fixtures.sh 3 5`, `load-fixture.sh install`, one start, `load-fixture.sh tabs p1`, start | the listing of five works with a round "+" button on each: the rating is reachable by hand; about 95 s for three such rounds |
| M4, card 5 of the truth table | all five hide switches off, no filter, one work rated Dislike | the notice "Some works may be hidden by your visibility settings" is **not shown** and the rated work stays in the list; with `hide_disliked` on again the work is gone and the notice is there. The switches were set in the application's settings file before its start; a switch turned while a page is open was not tried |
| M5 | `prepare` and `launch --dry-run` of both factory cards on package main-6b with the empty knowledge store | exit 0 each, about 10 s each; no `--mcp-config` in the command; ADB, JAVA_HOME, ANDROID_HOME, ANDROID_SDK_ROOT, KEYSTORE in the environment; the command's page is in `.claude/skills`; the prompts begin `/qa-story` and `/qa-factory` and their common part has one fingerprint. The copied cards and the run folders are removed |

**The emulator runs without its window (30.12.2026).** With a window it hung in its first two minutes in 5 starts of 5 while the
Windows screen was locked (LogonUI running); the proxy variables were ruled out by a start without them. Without a window it booted
in 124 s with software graphics and in 128 s on the host's graphics card. `stand.ps1` and `clean.ps1` therefore start it with
`-no-window -gpu host`, alike for the onboarding, the three runs and the checks after them.

What the screen reader of the emulator (`uiautomator dump`) sees: the application's own controls only, not the page inside the WebView; the listing is judged by a screenshot.

For N5: one broken build costs one `assembleDebug` (much less than the first 370 s once the caches are warm; not measured apart) and one device run of 20 to 100 s plus the arm's own tests.
