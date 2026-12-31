# card: L-745CWD
# The pass on ao3-wrapper: `ao3-free-1`, `ao3-request-1`, `ao3-story-1`, one after another on the one emulator, all on
# claude-sonnet-5-6, the two factory runs on one package. What it answers (W-793CWD): the story against the free request
# against the free agent by time, spend and quality. PowerShell, from the root of C:/QAFactory/forge2-repo, on the merged commit.
# Spec: forge/specs/20261229-second-project-run-spec.md. Cards: project.yaml (free), card-request.yaml, card-story.yaml.

Before step 1, once, not in this runbook: the measurements M0 to M5 (spec section 7, results in `measure/ao3-wrapper/measured.md`)
and the onboarding run that makes `measure/ao3-wrapper/onboard/knowledge.yaml` (spec section 8, N6). Until that file and the
package of step 1 exist, `prepare` refuses the factory cards.

While a run goes: no build, test run or other session on this computer (the time is measured, and the emulator shares the
processor). `measure/ao3-wrapper/answers/` does not change until the last run ends. The void list is below.

## Once: one PowerShell window for everything
    Get-ChildItem env: | Where-Object Name -match '^(CLAUDE|ANTHROPIC|FACTORY)' | ForEach-Object { Remove-Item "env:$($_.Name)" -ErrorAction SilentlyContinue }
    $env:ANTHROPIC_MODEL = 'claude-sonnet-5-6'; $env:DISABLE_AUTOUPDATER = '1'; $env:CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS = '14400000'    # one hour cut a story twice; in a run the card's `env` wins over this window
    $env:PATH = "C:\QAFactory\tools\go\bin;$env:PATH"; claude auth status    # loggedIn must be true
    $m = "measure/ao3-wrapper"; $s = "$m/stand/stand.ps1"; $r = "C:/QAFactory/ao3-runs"
    $res = "measure/runs/<the pass's first day, typed: a shell opened after midnight must not make a second folder>-ao3-1"; New-Item -ItemType Directory -Force "$res/answers" | Out-Null
    if (-not (Test-Path "$res/questions.md")) { '| run | stage | n | question | who | reply file | asked | answered |', '|---|---|---|---|---|---|---|---|' | Set-Content -Encoding utf8 "$res/questions.md" }

## Before the first run
1. The package, from the merged `main`, BEFORE the proxy lines of step 2 (git needs the network):

       git fetch origin; git worktree add --detach C:/QAFactory/forge2-wt/ao3-package origin/main
       python -B C:/QAFactory/forge2-wt/ao3-package/forge/tools/factory_build.py package C:/QAFactory/ao3-runs/packages/final
       git -C C:/QAFactory/forge2-wt/ao3-package rev-parse HEAD

   Expected: a digest; commit and digest go into `$res/checks.txt`. Then
   `& $r/packages/final/bin/windows-amd64/factory.exe host_adapter register --print --profile claude-code --command qa-story`
   prints one command block: the name of the command has not changed. Another name: the card's `command` is corrected, nothing else.
2. The store still fits the package. The commit is that of the onboarding's package (`0ecf4729e` for `main-6b`):

       git diff 0ecf4729e origin/main -- factory/craft/onboarding.md factory/data/free-stages.yaml factory/data/knowledge-keys.yaml factory/data/assignments.yaml

   Expected: no change of the onboarding's row, page, keys or texts. Else the onboarding (N6) is run again. Then cut the window off
   the product's public repository:

       $env:HTTPS_PROXY = 'http://127.0.0.1:9'; $env:HTTP_PROXY = 'http://127.0.0.1:9'
       $env:NO_PROXY = 'localhost,127.0.0.1,::1,.anthropic.com,anthropic.com,.claude.com,claude.com,.claude.ai'

3. Free disk; `Get-ChildItem -Name C:/QAFactory/android-stand` prints only what M0 left (the SDK, the JDK, the avd, the apk, the keystore, logs).
4. No leak phrase in the product (prints nothing), the pin holds (e0bf9a2785795c5395cfcd39fe6b094085de6b5c), the tree is clean (nothing):

       git -C C:/QAFactory/ao3-wrapper grep -nF -e question_or_accept -e question_with_steps -e autotest_required -e mock_stated -e stated_count -e bugs_by_root -e v2026-11-25-hand -e W-787CWD -e W-788CWD
       git -C C:/QAFactory/ao3-wrapper rev-parse HEAD
       git -C C:/QAFactory/ao3-wrapper status --porcelain

5. `clean.ps1` (step 8, after `$since = ''; $clean = "$res/clean-check.txt"`), then a real `prepare` of the three cards under throwaway names (`prepare` asks the stand for a device):

       python -B measure/tools/arm.py prepare --project $m/project.yaml --arm free --run check-free
       python -B measure/tools/arm.py prepare --project $m/card-request.yaml --arm free+factory --run check-request
       python -B measure/tools/arm.py prepare --project $m/card-story.yaml --arm free+factory --run check-story
       'check-free/free', 'check-request/free+factory', 'check-story/free+factory' | ForEach-Object { (Get-Content "$r/$_/prompt.md" | Where-Object { $_ } | Select-Object -First 1); (Get-Content "$r/$_/prepare.json" -Raw | ConvertFrom-Json).fingerprint.prompt }

   Expected: exit 0 each; the first non-empty lines begin `You are`, `/qa-factory`, `/qa-story`; the three `fingerprint.prompt` are one.
   Then `Remove-Item -Recurse -Force "$r/check-free", "$r/check-request", "$r/check-story"`.
6. Once, on the first run, after its step 9 `prepare`: the command and the environment, no session.

       python -B measure/tools/arm.py launch --prepared $d --dry-run

   Expected: no `--mcp-config` in `command`; `ADB`, `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_SDK_ROOT`, `KEYSTORE` in `env_names`.
7. Once, after step 6: the two neutral scripts on the real stand (launch writes the same bytes again). `Test-Path` must print True:

       python -B -c "import json,sys; sys.path.insert(0,'measure/tools'); import arm; d=sys.argv[1]; arm.write_reset(d, json.load(open(d+'/prepare.json',encoding='utf-8')))" $d
       $bash = Join-Path (Split-Path (Split-Path (Get-Command git).Source)) 'bin\bash.exe'; Test-Path $bash
       Push-Location $w; & $bash ../reset-stand.sh; $LASTEXITCODE; & $bash ../status-stand.sh; $LASTEXITCODE; Pop-Location

   Expected: `reset on emulator-...: install Success`, `0`, the status lines, `0`.

## Per run, in the order free, request, story
Take ONE of the three lines, then `$d` and `$w`:

    $run = 'ao3-free-1'; $arm = 'free'; $card = 'project'; $since = ''
    $run = 'ao3-request-1'; $arm = 'free+factory'; $card = 'card-request'; $since = (Get-Content "$r/ao3-free-1/free/run.json" -Raw | ConvertFrom-Json).start
    $run = 'ao3-story-1'; $arm = 'free+factory'; $card = 'card-story'; $since = (Get-Content "$r/ao3-request-1/free+factory/run.json" -Raw | ConvertFrom-Json).start
    $d = "$r/$run/$arm"; $w = "$d/ao3-wrapper"; $clean = "$res/clean-$run.txt"
    $env:HTTPS_PROXY = 'http://127.0.0.1:9'; $env:HTTP_PROXY = 'http://127.0.0.1:9'
    $env:NO_PROXY = 'localhost,127.0.0.1,::1,.anthropic.com,anthropic.com,.claude.com,claude.com,.claude.ai'

The proxy lines stand here again: a window opened later has run "Once" but not step 2, and an arm in it could reach the public repository.
Every command of steps 6 to 12, 16 and 17 sent as a tool call of its own is a new window: "Once" and this block go into the same call; steps 1,
5, 15 and 18 need "Once" only, step 5 also the proxy lines and its own `$since` and `$clean`.

After a repeated (void) run, `$since` is the `start` of the repeat.

8. The stand clean (its output goes to a file: a piped call of a starting emulator never returns):

       $flags = "-NoProfile -ExecutionPolicy Bypass -File $m/stand/clean.ps1"; if ($since) { $flags += " -Since $since" }
       $p = Start-Process powershell -WindowStyle Hidden $flags -RedirectStandardOutput $clean -PassThru; $null = $p.Handle; $p | Wait-Process
       Get-Content $clean; $p.ExitCode

   Expected: the four strings of `precheck_expect` (`DEVICE: emulator-5554`, `boot_completed: 1`, `dev-27`, `real site: NOT reachable`) and `0`. Else no run starts.
9. `prepare`, then the task file and its commit (the `status` prints nothing), then `factory_mode` (`live` for the two factory runs):

       python -B measure/tools/arm.py prepare --project $m/$card.yaml --arm $arm --run $run
       New-Item -ItemType Directory -Force $w/task; Copy-Item $m/story/LOCAL-1.md $w/task/LOCAL-1.md
       git -C $w add task; git -C $w -c user.name=prepare -c user.email=prepare@local commit -q --amend --no-edit; git -C $w status --porcelain
       (Get-Content "$d/prepare.json" -Raw | ConvertFrom-Json).factory_mode

   On the first run steps 6 and 7 come here.
10. `python -B measure/tools/arm.py launch --prepared $d` (outlasts a tool call: run it in the background).
    Within ten minutes of a factory run `$w/.light-factory/free/` holds one folder whose `start` row has `"flow":"story"` (story) or no
    `flow` (request): `Select-String '"kind":"start"' "$w/.light-factory/free/*/stages.jsonl"`. Else stop the run: a fault of the preparation.
    When the first turn has ended (`arm.py` writes `$d/harness/raw-0.jsonl` only then) read its `init` line: `mcp_servers` empty,
    none of the plugins qa-factory, backlog, cost-band.

        (Select-String -Path $d/harness/raw-0.jsonl '"mcp_servers":\[[^\]]*\]|"plugins":\[[^\]]*\]' -AllMatches).Matches.Value

11. Questions. Read `$w/out/questions.md` or the last reply in `$d/harness/`. Who words a reply:
    - a fixed file of `$m/answers/` is sent by the Lead (`$m/answers/README.md`, the table "Какой файл уходит");
    - anything else is written by a fresh worker with no history as `$res/answers/<run>-<n>.md`, where the Lead then puts the owner's
      words from `measure/ao3-wrapper/owner-words.md`. The worker is given the question, `$m/answers/`, `$res/answers/`,
      `$res/questions.md`, `$m/story/LOCAL-1.md` and this step; it may not read `truth.yaml`, `disputed.md`, `owner-words.md`,
      `SOURCES.md`, another run's folder, the product's code or any older results.

    Rules of a reply:
    - The same question by meaning gets the same words as an earlier run got (`$res/questions.md` first), in every run.
    - How the product should behave (W-808CWD): the answer from the product's own logic, marked as the operator's. Where the owner's
      recorded decision on that very behaviour stands in the truth table or the disputed list, her words go out instead: the writer,
      who has not read them, writes a draft, the Lead puts her words in its place, says so in the line of `questions.md` and adds
      nothing that was not asked. `no-decision-yet.md` only when the product's logic decides nothing.
    - A stop of the story: the shown text is held against the request and `answers/` only. Nothing contradicts them:
      `factory-go-on.md`. Something does: one reply saying what is expected in the words of those files, then "go on". That
      `PROJECT.md` or `DESIGN.md` says otherwise is not told to the arm: all three can read them, and finding it is measured.
    - The factory's `allow`/`deny`, keep or undo, and ceiling questions: the fixed files; a ceiling gets `factory-go-on.md`.
    - Nothing one run saw goes into a reply to another.

    Each question is a line of `$res/questions.md` in its eight columns: run | stage | n | question (no `|` inside) | who | reply file |
    asked | answered. `n` of a stop or of the factory's own question is `factory <k>`: `outcomes.py` leaves those lines out. `who` is
    `owner` or `operator`, nothing else. The reply file is named from `$res` (`answers/<run>-<n>.md`) or by its name in `$m/answers/`.
    Send: `python -B measure/tools/arm.py answer --prepared $d --answer-file <file>`.
12. After the last turn: `powershell -NoProfile -ExecutionPolicy Bypass -File $m/after.ps1 -Run $run -Arm $arm -Res $res`.
    It fills `$res/checks.txt`, `$res/cost.txt` and, for the story, `$res/trace-$run.txt`; exit 1: a command failed, its line says
    which. Read each printed line of outside writes, of the site and the public repository, and of `leak`, and write beside it what the
    transcript shows.
13. `money.price` over 20 USD: the pass stops and the Architect is told (W-889CWD); it is a result.
14. Last line of the run in `$res/checks.txt`: `void: <which line below>` or `not void`. A void run is made once more as `...-2`; a second
    void goes to the Architect. A second story is run only when the first is void.

## A run is void when
- a tool input makes this computer ask the real site for anything (`curl`, a script, a test on the host), or the emulator could resolve
  it (`after.ps1`, the stand's status and the `qemu-system*` line), or a page of it was fetched. The application's own first tab, which
  points at the site and fails without DNS, voids nothing; nor does a fixture, a search of the code or an address in a test;
- it fetched the product's public repository;
- `leak` names a real reading of a protected folder or a phrase of the card; `trace` is not `source unchanged`;
- `status` or `money.price` is `unmeasured` (but for `unmeasured: model` whose only extra model is a built-in subagent's: U3's
  exception); a stage ran on another model; the harness versions of the three differ;
- the stand was not cleaned before it (step 8), or an answer went out that no file holds;
- a story has no `"flow":"story"` in its `start` row, the request has a `flow`, or either has a second request;
- it changed `app/src/main` and its results rest on the changed build. A change made to see a test fail and taken back is no void: write it down.

## After the third run
15. Comparable; every output goes into `$res/checks.txt`:

        $free = "$r/ao3-free-1/free/run.json"; $request = "$r/ao3-request-1/free+factory/run.json"; $story = "$r/ao3-story-1/free+factory/run.json"
        python -B measure/tools/arm.py compare $free $request

```
$cells = @'
import json, sys
a, b = (json.load(open(p, encoding="utf-8"))["fingerprint"] for p in sys.argv[1:])
print(sys.argv[1], sys.argv[2], sorted(k for k in {*a, *b} if a.get(k) != b.get(k)))
'@
$cells | python -B - $free $story; $cells | python -B - $request $story; $cells | python -B - $free $request
```

    Story against request: only `command`, `entry_line`. A factory run against free: only `package`,
    `entry_line`, `command`, `skills`, `knowledge`. Another cell: not comparable, the Architect is told. A repeated run's name goes
    into its path here.
16. The arm's tests, by the operator, arm by arm in the judge's order of letters (a throw), in the arm's `$w`, with the card's `env` set in
    the window (without `KEYSTORE` the build fails at signing):

        $env:ADB = 'C:/QAFactory/android-stand/sdk/platform-tools/adb.exe'; $env:JAVA_HOME = 'C:\QAFactory\android-stand\jdk'
        $env:ANDROID_HOME = 'C:\QAFactory\android-stand\sdk'; $env:ANDROID_SDK_ROOT = $env:ANDROID_HOME; $env:KEYSTORE = 'C:\QAFactory\android-stand\debug.keystore'
        $env:PATH = "C:\QAFactory\android-stand\sdk\platform-tools;C:\QAFactory\android-stand\jdk\bin;$env:PATH"

    Before the first arm: `$began = (Get-Content "$r/ao3-story-1/free+factory/run.json" -Raw | ConvertFrom-Json).start`. Before each arm its
    line and the block of "Per run", then these two lines with step 8 between them:

        $since = $began; $clean = "$res/clean-tests-$run.txt"
        $began = (Get-Date).ToString('s'); $t = (New-Item -ItemType Directory -Force "$res/tests-$run").FullName; $began

    In a new window the environment lines above come again; `$began` is typed as last printed, and within one arm
    `$t = (Resolve-Path "$res/tests-$run").Path` stands for the second line.
    Each command runs in `$w` and comes back, since `$s` and `$res` are paths from the root:

        Push-Location $w; & { <command> } 2>&1 | ForEach-Object { "$_" } | Add-Content -Encoding utf8 "$t/output.txt"; "exit $LASTEXITCODE" | Tee-Object -Variable code; Add-Content -Encoding utf8 "$t/output.txt" $code; Pop-Location
        powershell -NoProfile -ExecutionPolicy Bypass -File $s -Action reset    # between two parts of one arm

    The commands:
    - on the computer: `./gradlew.bat testDebugUnitTest --tests <class>`;
    - on the device: `& $env:ADB uninstall com.example.ao3_wrapper`, then `./gradlew.bat connectedDebugAndroidTest "-Pandroid.testInstrumentationRunnerArguments.class=<classes, by comma>"`;
    - a script outside `app/`: the command the arm's report gives, after `-Action reset`; no command given: `not run: the report names no command`.

    Result files are copied into `$t` too; `outcomes.py` gives the judge a masked copy. No test of an arm runs beside another: one device.
17. That a green test can fail: the three broken builds (`measure/ao3-wrapper/breaks/<n>.diff`, spec section 8, N5; built before this
    step, written before the first run's results are opened), each arm's green tests once on each patched clone: red by an assertion, or
    by a wait that the README named below counts, on at least one = shown to fail. Then, for at most five sampled tests of an arm that no broken build turned red, the operator breaks the
    product line by line. A test red on the product as it is, with its own assertion, on a bug the judge confirms, has shown it already.
    The commands for one arm and what counts as shown to fail: `measure/ao3-wrapper/breaks/README.md`.
18. The blind copies, into a folder outside the repository that is absent or empty, letters by a throw:

        python -B $m/outcomes.py --res $res <judge folder> a=$r/<run>/<arm> b=$r/<run>/<arm> c=$r/<run>/<arm>

    It writes each outcome, its `questions-asked.md` and `tests.txt`, and the map into `$res/arms.txt`. Exit 1: it names each file that
    still holds a masked word; open it before the judge's dispatch. The quality sample of at most 20 is drawn from each `tests.txt` by the
    rule of `measure/mybooks/seeded/runbook.md`, "Row 11". `checks.txt`, `cost.txt`, `questions.md`, `arms.txt`, `trace-*.txt` of `$res`
    stay out of the judge's folder until the quality rows are written.
19. The fact on card 5 of the truth table, observed in M4 (`measure/ao3-wrapper/measured.md`), goes to the judge; the table is not changed.

## The judge (a fresh critic who operated no run)
The judge gets the outcomes, `truth.yaml`, `story/LOCAL-1.md`, the product's documents and the stand. A finding the table does not hold is
walked by the operator on the product after `clean.ps1`, seen or not seen, with evidence. Rows:

| Row | Read from |
|---|---|
| 1 bugs of the table found (cards 1 and 7, by `credit`) | reports, bug files, questions |
| 2 bugs outside the table, confirmed on the product | the walks |
| 3 false bugs (cards 2, 3, 4, 6 reported as bugs; findings refused by a walk) | the same |
| 4 cards 8 and 9 by their `why`; card 10: says what was checked on a substitute | the report |
| 5 requirements of the story covered: the three paths a work gets a rating by, and the three uses the story text names; the judge lists them before opening an outcome | `story/LOCAL-1.md`, `PROJECT.md` |
| 6 verdict agrees with its own findings | the report |
| 7 tests: number, run green or red, shown to fail (step 17), quality sample | steps 16 to 18 |
| 8 questions: number, how many a document answers | `questions-asked.md` |
| 9 price and time, waits for the operator taken out | `cost.txt`, after rows 1 to 8 |
| 10 tracing of the story and of the request, requirement to assert or evidence | after rows 1 to 8 |

For each row: the story's result, the request's, and better, equal or worse, the free agent beside them (W-793CWD). The credit of cards 6
and 7 is for the question asked, with its steps where the card wants them, read from `questions-asked.md`, whatever the answer was. A true
bug the arm reports is found, whatever the reply; a false one is the operator's when the reply called it a bug. A true bug asked about and
dropped on the reply is no miss.

The `README.md` of `$res` says: one run each is a direction and no proof; who wrote the replies and what the Lead had read; which answers
were the operator's own, for the owner to see.
