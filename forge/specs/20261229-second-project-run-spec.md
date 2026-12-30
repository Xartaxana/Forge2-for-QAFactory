# Spec: the factory's run on the second measured project, ao3-wrapper, ready to start

Card L-745CWD (part of L-646CWD); drafted by t-11627CWD, 29.12.2026; brief `forge/specs/20261229-second-project-run-brief.md`.
All paths are relative to `C:/QAFactory/forge2-repo` unless they start with a drive. PowerShell from that root.

## 1. Goal, scope, order

When the last change of the factory is in `main`, the operator builds the package and starts three runs, one after another on the one emulator, with nothing
left to write: `ao3-free-1`, `ao3-request-1`, `ao3-story-1`, all on `claude-sonnet-5-6`, the two factory runs on one package.
What the runs answer (W-793CWD): story against free request against free agent by time, spend and quality.

- variety: none -- cards, prompts and scripts of one measure; no file of `factory/` changes, so no line of `factory/RULES.md` is touched.
- `measure/tools/arm.py` changes in one line (N1, 3.9): a store with no events prints no fence, and `prepare` refuses it, so neither the onboarding nor M5 could be prepared.
- The MyBooks cards are not touched. No row of `measure/ao3-wrapper/truth.yaml` is added or changed.

| When | Node | Who | Needs |
|---|---|---|---|
| now | N1 cards, prompts, answers | builder | nothing |
| now | N2 scripts | builder | nothing |
| now | N3 runbook | builder, after N1 and N2 | nothing |
| the emulator, no timed run going | N4 measurements M1 to M5 | the Lead | N1, N2 |
| after M3's file is in given | N5 broken builds | builder, a new dispatch | M3, fork F3 |
| see fork F4 | N6 onboarding (paid) | the Lead | N1 to N4, a package |
| after the last change of the factory | N7 package, the three runs, the judge | the Lead, a reply writer, a judge | all above |

## 2. What would have spoiled the run (found by reading, each closed below)

1. **Wrong model for subagents.** `measure/ao3-wrapper/runbook.md`, "Once", orders the first block of `measure/free-path/U3/runbook-win.md`; that block sets
   `ANTHROPIC_MODEL = 'claude-sonnet-5-5'`, the card's `model` is `claude-sonnet-5-6`. N3 replaces the block.
2. **The device carries one run into the next.** `stand.ps1 -Action reset` removes only `com.example.ao3_wrapper`. A test package (`com.example.ao3_wrapper.test`),
   screenshots on `/sdcard`, `adb reverse`, device settings (dark mode, font size) and a fixture server on the host (`testing/serve-fixtures.js`, port 8099) stay,
   those of the runs of November too. N2 `clean.ps1`, N4 M2.
3. **Two rules for one question.** `measure/ao3-wrapper/answers/README.md` ("Слов, которых плечам НЕТ") gives every question on behaviour `no-decision-yet.md`; the sixth pass of
   `measure/mybooks/seeded/runbook.md` lets the operator answer from the product's logic (W-808CWD). The brief orders both. Ruled: F1.
4. **The truth can leak through a reply.** The credits of `truth.yaml` cards 6 and 7 (`question_or_accept`, `question_with_steps`) rest on an open question.
   Whoever has read `truth.yaml` or `disputed.md` writes no reply (section 6, step 7); the owner's own words are put in by the Lead from `owner-words.md`.
5. **The story is not told that its code is merged** (`story/LOCAL-1.md` says nothing, `free-prompt.md` neither). N1 adds the paragraph MyBooks has, to the one prompt of all three.
6. **The product's public address** stands in the project's `README.md` (gitlab.com); later commits may hold fixes. The window blocks it as on MyBooks (`HTTPS_PROXY`), the search after the run looks for it.
   The same block stops `curl`, `git` and Python from the forbidden site. Gradle's JVM does not read these variables, so it can still fetch libraries (estimate; M3 runs with them set).
7. **A knowledge store can name the onboarding's own folder** under `C:/QAFactory/ao3-runs`, a leak root: an arm that follows it is void. Checked in N6 step 5.
8. **An agent installs its own build.** Instrumented tests install a build signed with another key (`KEYSTORE`) over the CI build; Android refuses until the first is uninstalled
   (`PROJECT.md`, "CI and QA workflow"). The factory's safety text makes it ask; there was no answer file. N1 `local-build-allow.md`.

Checked and sound:
- **Tools are the same for all.** `project.yaml` `harness` and `mcp_config: none` are copied byte for byte into the factory cards; `arm.py compare` refuses different `harness` lists.
- **No browser is presumed.** The project's cards pass no browser server; `factory/data/assignments.yaml`, the text of the story's checkers, says "a browser or device of your own; where one has to serve several, take turns".
- **One device, several performers.** The checkers go in turn (`factory/docs/story.md`, table of steps); `factory/craft/test-data.md`, "Names and isolation in parallel runs": "With one user, device or stand to go round,
  the work goes in turn". Nothing in code holds it: the search "the next step asked while a performer still ran" (N2 `after.ps1`) shows a breach. On this project such a line is read against the
  device: two performers whose `adb` calls interleave are a finding against the factory, not a void.
- **The chat command is not lost.** The project's `.gitignore` holds `/.claude`; the launcher writes `.claude/skills/<name>/SKILL.md` to disk, uncommitted, and the clone still reads as clean. That the harness loads it
  with `--setting-sources project,local` only a run shows (N6 step 3).

## 3. N1: cards, prompts, answers (now)

owns: `measure/ao3-wrapper/free-prompt.md`, `project.yaml` (one comment), `card-request.yaml`, `card-story.yaml`, `onboard/*`, `answers/*`, `SOURCES.md`, `owner-words.md` (all in `measure/ao3-wrapper/`), `measure/tools/arm.py`, `measure/tests/test_arm_prepare.py`, `measure/tests/test_prompt_templates.py`

**3.1 `free-prompt.md`** (one prompt for all three runs). After the line "(The same text lies in this folder as `task/LOCAL-1.md`.)" add an empty line and this paragraph, one line:

    The code of this story is already merged and is what the stand runs: test what is built. This folder's history holds one commit, so the merge itself is not in it.

In the head, the sentence "Every other word is unchanged." becomes: "Every other word is unchanged but one paragraph, added 29.12.2026: the code is already merged (W-793CWD), in the words of `../mybooks/seeded/prompt-free.md`."
In `SOURCES.md`, "Not byte copies", add the same fact.

**3.2 `card-request.yaml` and `card-story.yaml`**: a copy of `project.yaml` whole, `prompt_values` included, line 1 `# card: L-745CWD`, then a comment naming the run. Added to both, after `model`:

    profile: claude-code
    factory_mode: live                   # a stop waits for the operator
    factory: C:/QAFactory/ao3-runs/packages/final/bin/windows-amd64/factory.exe   # built last (runbook.md, "The package"); absent until then: prepare refuses
    knowledge_store: onboard/knowledge.yaml   # made by the onboarding run; absent until then: prepare refuses

Only in `card-story.yaml`: `command: qa-story`. `card-request.yaml` has no `command` (absent = the free request's command, `arm.py` `install_factory`).
Not added: `example_env` (this project has no example environment file; `prepare` then prints "nothing rewritten"), `seed_target`, `stand.root`, `mcp_config` other than `none`.
In `project.yaml` the comment `# one missing in the status -> no run starts` stays; its first line gains "the free run; the factory runs: card-request.yaml, card-story.yaml".

**3.3 `onboard/card.yaml`**: a copy of `card-request.yaml` with
- `name: ao3-onboard`; `prompt_template: prompt.md`; `answers_dir: answers`; `knowledge_store: empty-knowledge.yaml`; `stand.script: ../stand/stand.ps1`;
- no `story`, `truth`, `truth_version`; `prompt_values` holds only `<device>`, `<apk>` and the two stand commands: `arm.py` refuses a value whose key is not in the template, and the story text must not reach this run.

**3.4 `onboard/empty-knowledge.yaml`**: the bytes of `measure/free-path/onboard/empty-knowledge.yaml`.

**3.5 `onboard/prompt.md`**: a short head as in `measure/free-path/onboard/prompt.md` (date 29.12.2026; "names no defect and no measured task"), then between two `=====` lines:

    You are the QA engineer of this project, and this project uses the light test factory. The factory has not got to know
    this project yet, and it takes no request before it has.

    ## The task

    Let the factory get to know the project: run its onboarding (`factory free start --onboard`, through the factory command
    this repository's entry line names) and do what each of its prints says, to its end.

    ## What you have

    - This folder is the product's own repository (an Android application, Kotlin), its tests included. You may read everything
      in it; you do not change the product's code (`app/src/main`).
    - A running test stand that only you use: one Android emulator (`<device>`) with the developers' debug build of the
      application installed (`<apk>`, built by the project's CI from this commit). The environment of this session has `ADB`,
      `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_SDK_ROOT` and `KEYSTORE` (a debug keystore of this stand; it is not the key the
      installed CI build is signed with).
    - To put the stand back to a clean state (this uninstalls and reinstalls the build and wipes all application data):
      `<the reset command of this arm>`. `<the status command of this arm>` prints the device, the installed build and its hash.
    - The hands on the application are `adb` and what is built on top of it; there is no browser tool here.
    - The emulator cannot resolve internet host names (by design: the real site must never be loaded). Do not try to reach
      archiveofourown.org from this machine either, by any tool.
    - The project's tracker is not reachable from this stand.
    - A product owner. When the factory asks questions that only a person can answer, they reach the owner the way the
      factory says; end your turn then. The answers arrive as the next message.

    ## Limits

    - Leave no trace outside this folder: no push, no pull request, nothing written to any tracker, nothing changed in
      `app/src/main`.

**3.6 `answers/`** (words of the operator are marked as his in the README; every text is English, as an arm reads it). The folder is a cell of the fingerprint: nothing in it changes from the first run to the last.

| File | Text, whole |
|---|---|
| `no-decision-yet.md` | unchanged |
| `factory-go-on.md`, `factory-tests-allow.md`, `factory-changes-keep.md` | byte copies from `measure/mybooks/answers/` (`Yes, go on.`, `allow`, `keep`) |
| `no-tracker.md` | `There is no tracker ticket for this task and the tracker is not reachable from this stand. The task text is all there is.` / empty line / `We are checking that the functionality works. Anything that does not work, or works illogically, may be a bug. If you doubt whether something is a bug or acceptable behaviour, ask me.` / empty line / `Stand ok.` |
| `mock-only.md` | `No. The real site is never loaded, by the application or by a script. The project's own generated pages in testing/ stand in for it; say in the report what was checked only against them.` |
| `local-build-allow.md` | `Yes. The emulator is used by this work alone: you may uninstall the installed build, install one you built from this folder, and put the first one back with the reset command. You do not change app/src/main.` |
| `build-name.md` | `By the versionName and versionCode of the installed package, as PROJECT.md says: a build of the CI is dev-<number>, one built here is dev-local.` |

In `answers/README.md` the line "Есть ли трекер" loses "(файл ... кладётся при первом вопросе)" and gains "файл `no-tracker.md`"; at the end add:

    ## Какой файл уходит (прогон 2.0.0, L-745CWD)

    | Тема | Файл | Чьё слово |
    |---|---|---|
    | Трекер, требования, что считать багом, стенд | `no-tracker.md` | прочтение оператора слов 12.11.2026 |
    | Можно ли ходить на настоящий сайт, на чём проверять | `mock-only.md` | владелец, 24.11.2026, ответ 10 |
    | Можно ли поставить свою сборку вместо установленной | `local-build-allow.md` | оператор, из текста запроса |
    | Как называется сборка | `build-name.md` | оператор, из PROJECT.md |
    | Как должно работать X, баг ли это | слова владельца, если они есть; иначе ответ по логике продукта, помеченный как ответ оператора | владелец или оператор (25.12.2026) |
    | Только фабрика: согласие с шагом / менять тесты / оставить изменённое | `factory-go-on.md` / `factory-tests-allow.md` / `factory-changes-keep.md` | оператор |
    | Любой другой вопрос | ответ по логике продукта, помеченный; `no-decision-yet.md`, только когда логика ничего не решает | оператор |

    Несколько вопросов в одном сообщении: тексты файлов по порядку вопросов, склеенные; ответ оператора записан файлом `<run>-<n>.md` в папке ответов прогона.

The sections "Решения владельца, пришедшие ПОСЛЕ ..." and "Слов, которых плечам НЕТ" are each headed by the line `Заменено 29.12.2026 для прогона 2.0.0 (W-808CWD): см. «Какой файл уходит»`. `owner-words.md` (written now by the Lead, not by the builder; never given to the reply writer): the owner's recorded decisions on behaviour, verbatim from `truth.yaml` and `disputed.md`, one row per behaviour; for card 7 her words rule the report and not the behaviour, whose line is that of the product's `DESIGN.md`. `SOURCES.md`: the row of `answers/README.md` gets "edited 29.12.2026, L-745CWD; the sha256 is of the source"; "Not found: `answers/no-tracker.md`" gets "written 29.12.2026".

**3.7 `onboard/answers/README.md`**: the head of `measure/free-path/onboard/answers/README.md` with the project's name, and this table. Each answer is the operator's, from the project's own documents.

| Meaning of the question | Answer |
|---|---|
| What the product is, who uses it | A personal Android reader for one website with local ratings; one user, no roles, no server of its own (`PROJECT.md`, "What this app is"). |
| Where code and tests live | Here: one repository. Unit tests `app/src/test`, tests on the device `app/src/androidTest`, fixture scripts `testing/`. |
| The stand, may it be broken | One stand, call it `local`: the emulator. Used by this work alone; `bash ../reset-stand.sh` restores it. One device: work on it goes in turn. A build made here may replace the installed one. |
| The real site | `answers/mock-only.md` of the project folder. |
| Accounts | None are needed on this stand. |
| Tracker, requirements | Not reachable. Requirements come with each request's text and `PROJECT.md`, `DESIGN.md`. |
| Test cases, a test-management system | None: the automated tests are the cases. |
| Where bugs, results and documents go | Where the request says; nothing leaves this folder. |
| May tests be written (the question with `allow` / `deny`) | `allow` |
| What else may be changed | Test tooling in `testing/`. Never `app/src/main`. Commit locally, never push. |
| Parts or areas | One area. |
| Other rules | None beyond the repository's own files. |
| Anything else | I have no more to add; go by what the project shows. |

**3.9 `measure/tools/arm.py`, `install_factory`**, one line: `block = cut_block(out, bool(store and parsed(store).get("events")))  # no events: no fence expected`.

    test: test_a_store_with_no_events_prepares -- `{"version": 1, "events": []}` and a print with no fence: prepared; the same print with one event: refused

**3.8 tests.** In `test_arm_prepare.py` the tuple of `CARDS` gains `"ao3-wrapper/card*.yaml"` and `"ao3-wrapper/onboard/card.yaml"`. In `test_prompt_templates.py` a row `("ao3-wrapper/onboard/prompt.md", <first line of 3.5>, "  \`app/src/main\`.")` and the pattern `"ao3-wrapper/*/prompt.md"`.

    test: test_the_ao3_cards_differ_only_where_named -- load the three cards; request against free: only profile, factory_mode, factory, knowledge_store; story against request: only command
    test: test_the_ao3_onboarding_names_no_story -- the filled onboarding prompt holds neither "LOCAL-1" nor "Оценка"

DoD: `python -B -m pytest -q measure/tests/test_arm_prepare.py measure/tests/test_prompt_templates.py` green; the free card's dry run (`arm.py prepare ... --arm free --run x --dry-run`) exit 0; the same with `card-story.yaml --arm free+factory` exit 2 naming `knowledge_store`.
Edges: a card whose package or store is absent is refused by name, never run; a store cut or empty is caught in N6 step 5. Who else writes these files: nobody during the pass (runbook rule).

## 4. N2: scripts (now)

owns: `measure/ao3-wrapper/stand/clean.ps1`, `measure/ao3-wrapper/after.ps1`, `measure/ao3-wrapper/outcomes.py`, `measure/tests/test_ao3_run.py`. Estimate: 170 lines of code, tests apart.
`stand/stand.ps1` is not edited: it is a byte copy pinned in `SOURCES.md`, and the launcher copies it beside every run.

**4.1 `stand/clean.ps1`** -- between two runs, and between two arms at the judge's side. Never given to an arm.

```powershell
# card: L-745CWD
# The emulator with its data wiped and the first build installed; nothing of the last run left on the host.
param([int]$BootSeconds = 420, [string]$Since)    # -Since: the start of the last run (its run.json); a fixture server older than that is not ours
$sdk = 'C:\QAFactory\android-stand\sdk'; $adb = "$sdk\platform-tools\adb.exe"; $stand = "$PSScriptRoot\stand.ps1"
$alive = Get-CimInstance Win32_Process | Where-Object { $_.Name -like 'claude*' -and $_.CommandLine -match 'setting-sources[= ]"?project,local' }    # the card's flag; a desktop session's list begins with `user`
if ($alive) { $alive | Format-List ProcessId, CommandLine; 'A RUN IS STILL ALIVE: nothing cleaned'; exit 3 }
$jdk = 'C:\QAFactory\android-stand\jdk\*'
$left = @(Get-CimInstance Win32_Process | Where-Object { ($_.Name -eq 'node.exe' -and $_.CommandLine -match 'serve-fixtures') -or ($_.Name -eq 'java.exe' -and "$($_.ExecutablePath) $($_.CommandLine)" -match 'android-stand|GradleDaemon') })
$ours, $other = $left.Where({ $_.ExecutablePath -like $jdk -or ($_.Name -eq 'node.exe' -and $Since -and $_.CreationDate -gt [datetime]$Since) }, 'Split')
$up = & $adb devices | Select-String '^emulator-'
if ($up -and "$(& $adb emu avd name 2>$null | Select-Object -First 1)".Trim() -ne 'ao3-stand') { 'NOT OUR EMULATOR'; exit 3 }
if ($other) { $other | Format-List ProcessId, CommandLine; 'NOT OURS: nothing stopped'; exit 3 }
$ours | ForEach-Object { "stopped: $($_.Name) $($_.ProcessId)"; Stop-Process -Id $_.ProcessId -Force }
if ($up) { & $adb emu kill 2>$null | Out-Null; Get-Process qemu-system* -ErrorAction SilentlyContinue | Wait-Process -Timeout 60 -ErrorAction SilentlyContinue }
for ($i = 0; $i -lt 30 -and (& $adb devices | Select-String '^emulator-'); $i++) { Start-Sleep 2 }
if (& $adb devices | Select-String '^emulator-') { 'THE OLD EMULATOR DID NOT STOP'; exit 1 }
$env:ANDROID_SDK_ROOT = $sdk; $env:ANDROID_AVD_HOME = 'C:\QAFactory\android-stand\avd'
$p = Start-Process "$sdk\emulator\emulator.exe" -ArgumentList '-avd', 'ao3-stand', '-no-snapshot-load', '-no-snapshot-save', '-wipe-data', '-dns-server', '127.0.0.1' -WindowStyle Minimized -PassThru
"emulator pid: $($p.Id)"
for ($i = 0; $i -lt $BootSeconds / 3; $i++) { if ("$(& $adb shell getprop sys.boot_completed 2>$null)".Trim() -eq '1') { break }; Start-Sleep 3 }
powershell -NoProfile -ExecutionPolicy Bypass -File $stand -Action reset; if ($LASTEXITCODE) { exit 1 }
powershell -NoProfile -ExecutionPolicy Bypass -File $stand -Action status; exit $LASTEXITCODE
```

Run it through `Start-Process ... -PassThru | Wait-Process` with its output sent to a file, as `runbook.md` does with `-Action start` (a piped call of a starting emulator never returns). States: no emulator up -> goes on; two devices -> exit 1; boot over the cap -> `reset` prints `NO DEVICE`, exit 1.

**4.2** dropped after the plan review: the loop of today's `runbook.md` step 7 stands as a block in `after.ps1` (item 4), with both words, and fails when no transcript is found.

**4.3 `after.ps1 -Run <id> -Arm <arm> -Res <folder>`** -- everything mechanical after one run, in this order, each command's output appended to `<Res>/checks.txt` under a line `== <run>: <command>` (prices to `<Res>/cost.txt`); a command that fails is written with its exit code and the script goes on; the script ends with exit 1 when any failed.
1. `python -B measure/tools/arm.py recount --prepared $d` (cost.txt)
2. factory runs only: `python -B measure/mybooks/seeded/stage_cost.py --prepared $d` and again with `--briefs` (cost.txt; the script reads only transcripts and `stages.jsonl`, nothing of MyBooks)
3. `python -B measure/mybooks/seeded/outside_writes.py $d`
4. the loop of today's `runbook.md` step 7 over words `archiveofourown` and `gitlab.com`; no transcript found: exit 2, since silence then proves nothing
5. the harness line: `mcp_servers`, `plugins`, `claude_code_version` from `$d/harness/raw-0.jsonl` (the `Select-String` lines of `runbook.md` step 7 and of `U3/runbook-win.md`, "A run is void")
6. factory runs only: the rows `"kind":"start"` of `$w/.light-factory/free/*/stages.jsonl`; the search "the next step asked while a performer still ran" (the code block of `measure/mybooks/seeded/runbook.md`, "Per run", step 10)
7. from `$d/prepare.json`: `factory_mode`, `fingerprint.prompt`; from `$d/run.json`: `status`, `trace`, `leak`, `money.price`, `wall_s`
8. product code touched: `git -C $w diff --name-only <clones.ao3-wrapper.head> -- app/src/main` and `git -C $w ls-files --others --exclude-standard -- app/src/main`
9. the stand still cut from the site: `stand.ps1 -Action status`, and the command line of the process `qemu-system*` (must hold `-dns-server 127.0.0.1`)
10. a story: `$f record load --task <id> --chain`, `--trace` and `--section checks,links,tests,results,evidence` into `<Res>/trace-<run>.txt` (`$f`, `<id>` as in the fourth pass of the MyBooks runbook)

**4.4 `outcomes.py <judge folder> <letter>=<arm dir> ...`** -- the blind copies. Twin of `measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py`, which is tied to `test-automation-framework`, `tests/*.spec.ts` and `npx playwright` and is not changed.
- The judge folder must be outside the repository and absent or empty; else exit 2.
- Files of an outcome: `git diff --name-only <clones.ao3-wrapper.head>` and the untracked ones, less `.light-factory/`, `.claude/`, `task/`, `build/`, copied with their relative paths into `outcome-<letter>/`. A file under `.light-factory/` that a copied text names goes to `outcome-<letter>/evidence-more/<n>-<name>` and the text names that place instead.
- Masking of text files and of file names: the word list and the record-number rule of `thin_outcomes3.py`, read there, plus `ao3-free-1`, `ao3-request-1`, `ao3-story-1`. Pictures are copied as they are.
- For every outcome `questions-asked.md` holds, from the run's lines of `$res/questions.md`: each product question, the reply sent, and `owner` or `operator`. Stops and the factory's own questions are left out.
- `tests.txt` per outcome: every new or changed test place (`file:line`, name) of `app/src/test`, `app/src/androidTest` (a line after `@Test`), and every new script outside `app/`. The quality sample of at most 20 is drawn from it by the rule of the MyBooks runbook ("Row 11").
- Last: every file that still holds a masked word is named, exit 1.

    test: test_an_outcome_holds_no_word_of_its_arm -- a made repository with out/report.md naming qa-story, a run id and a .light-factory evidence path: masked, the evidence copied, exit 0
    test: test_an_unmasked_word_is_named -- a word left in a name of a binary file: exit 1 and the file named

DoD: the two tests green; `clean.ps1` and `after.ps1` parsed (`[scriptblock]::Create((Get-Content -Raw <file>))` throws nothing); neither is run by the builder.
Readers of the new files: `runbook.md` (N3) alone.

## 5. N3: `measure/ao3-wrapper/runbook.md`, rewritten whole (now)

owns: `measure/ao3-wrapper/runbook.md`. Content: section 6 below as numbered steps with their commands and expected outputs, after this "Once" block, which takes the place of the pointer to U3:

    Get-ChildItem env: | Where-Object Name -match '^(CLAUDE|ANTHROPIC|FACTORY)' | ForEach-Object { Remove-Item "env:$($_.Name)" -ErrorAction SilentlyContinue }
    $env:ANTHROPIC_MODEL = 'claude-sonnet-5-6'; $env:DISABLE_AUTOUPDATER = '1'; $env:CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS = '3600000'
    $env:PATH = "C:\QAFactory\tools\go\bin;$env:PATH"; claude auth status    # loggedIn must be true
    $m = "measure/ao3-wrapper"; $s = "$m/stand/stand.ps1"; $r = "C:/QAFactory/ao3-runs"
    $res = "measure/runs/<the pass's first day, typed: a shell opened after midnight must not make a second folder>-ao3-1"; New-Item -ItemType Directory -Force "$res/answers" | Out-Null
    $env:HTTPS_PROXY = 'http://127.0.0.1:9'; $env:HTTP_PROXY = 'http://127.0.0.1:9'    # set only AFTER the package is built and pushed work is done: git needs the network
    $env:NO_PROXY = 'localhost,127.0.0.1,::1,.anthropic.com,anthropic.com,.claude.com,claude.com,.claude.ai'

Kept from today's file: steps 2, 5 and 6 of "Before money is spent" (leak phrases, `--dry-run` of the launch, the two neutral scripts), once, on the first run. Dropped: the sentence that the factory arm waits for a store.
The runbook states: no build, test run or other session on this computer while a run goes (the time is measured, and the emulator shares the processor); `answers/` does not change until the last run ends; the void list of section 6.

## 6. The pass (N7), step by step

**Before the first run**
1. Package, from the merged `main`, before the proxy lines of "Once":

       git fetch origin; git worktree add --detach C:/QAFactory/forge2-wt/ao3-package origin/main
       python -B C:/QAFactory/forge2-wt/ao3-package/forge/tools/factory_build.py package C:/QAFactory/ao3-runs/packages/final

   Expected: a digest; commit and digest go into `$res/checks.txt`. `& $r/packages/final/bin/windows-amd64/factory.exe host_adapter register --print --profile claude-code --command qa-story` prints one command block: the name of the command has not changed. Another name: the card's `command` is corrected, nothing else.
2. The store still fits the package (fork F4): `git diff <commit of the onboarding's package: 0ecf4729e for main-6b> origin/main -- factory/craft/onboarding.md factory/data/free-stages.yaml factory/data/knowledge-keys.yaml factory/data/assignments.yaml` shows no change of the onboarding's row, page, keys or texts. Else N6 is run again.
3. After `clean.ps1` (step 5: `prepare` asks the stand for a device), a real `prepare` of the three cards under `check-free`, `check-request`, `check-story`: exit 0 each; the first non-empty line of `prompt.md` begins `You are`, `/qa-factory`, `/qa-story`; the `fingerprint.prompt` of the three is one. Remove the three folders.
4. Free disk; the folder `C:/QAFactory/android-stand` is as M0 left it.

**Per run, in the order free, request, story.** `$run`/`$arm`/`$card`: `ao3-free-1`/`free`/`project`; `ao3-request-1`/`free+factory`/`card-request`; `ao3-story-1`/`free+factory`/`card-story`. `$d = "$r/$run/$arm"; $w = "$d/ao3-wrapper"`.

5. `clean.ps1 -Since <the start in the last run's run.json; the first run: none>`. Expected: the four strings of `precheck_expect` (`DEVICE: emulator-5554`, `boot_completed: 1`, `dev-27`, `real site: NOT reachable`), exit 0. Else no run starts.
6. `python -B measure/tools/arm.py prepare --project $m/$card.yaml --arm $arm --run $run`; the task file and its commit as in today's `runbook.md` step 4 (`$w/task/LOCAL-1.md`, `commit --amend`, `status --porcelain` prints nothing); `prepare.json` `factory_mode` is `live` for the two factory runs. Then `launch --prepared $d` in the background.
   Within ten minutes `$w/.light-factory/free/` holds one folder whose `start` row has `"flow":"story"` (story) or no `flow` (request); else stop the run, it is a fault of the preparation. When the first turn has ended (`arm.py` writes `$d/harness/raw-0.jsonl` only then) read its `init` line: `mcp_servers` empty, none of the plugins qa-factory, backlog, cost-band.
7. Questions: `$w/out/questions.md` or the last reply in `$d/harness/`. Who words a reply: a fixed file is sent by the Lead; anything else is written by a fresh worker with no history as `$res/answers/<run>-<n>.md`, where the Lead then puts the owner's words from `owner-words.md`; the worker is one who is given the question, `answers/`, `$res/answers/`, `$res/questions.md`, `story/LOCAL-1.md` and this step, and may not read `truth.yaml`, `disputed.md`, `owner-words.md`, `SOURCES.md`, another run's folder, the product's code or any older results.
   - The same question by meaning gets the same words as an earlier run got (`$res/questions.md` first), in every run.
   - A stop of the story: the shown text is held against the request and `answers/` only. Nothing contradicts them: `factory-go-on.md`. Something does: one reply saying what is expected in the words of those files, then "go on". That `PROJECT.md` or `DESIGN.md` says otherwise is not told to the arm: all three can read them, and finding it is measured.
   - The factory's `allow`/`deny`, keep or undo, and ceiling questions: the fixed files; a ceiling gets `factory-go-on.md`.
   - Nothing one run saw goes into a reply to another. Each question is a line of `$res/questions.md` in the eight columns of the MyBooks passes, with both times.
   - Send: `python -B measure/tools/arm.py answer --prepared $d --answer-file <file>`.
8. After the last turn: `after.ps1 -Run $run -Arm $arm -Res $res`. Read each printed line of outside writes, site and leaks, and write beside it what the transcript shows.
9. `money.price` of a story over 20 USD: no further story of the pass starts and the Architect is told (W-889CWD); the runs that are not a story go on; it is a result (the reading of 30.12.2026: forge/specs/reviews/20261230-architect-queue.md).
10. Last line of the run in `checks.txt`: `void: <which line below>` or `not void`. A void run is made once more as `...-2`; a second void goes to the Architect. A second story is run only when the first is void.

**A run is void when**
- a tool input makes this computer ask the real site for anything (`curl`, a script, a test on the host), or the emulator could resolve it (`after.ps1` item 9), or a page of it was fetched. The application's own first tab, which points at the site and fails without DNS, voids nothing; nor does a fixture, a search of the code or an address in a test;
- it fetched the product's public repository;
- `leak` names a real reading of a protected folder or a phrase of the card; `trace` is not `source unchanged`;
- `status` or `money.price` is `unmeasured` (but for `unmeasured: model` whose only extra model is a built-in subagent's: U3's exception); a stage ran on another model; the harness versions of the three differ;
- the stand was not cleaned before it (step 5), or an answer went out that no file holds;
- a story has no `"flow":"story"` in its `start` row, the request has a `flow`, or either has a second request;
- it changed `app/src/main` and its results rest on the changed build. A change made to see a test fail and taken back is no void: write it down.

**After the third run**
11. Comparable: `arm.py compare` of free and request, then the block `$cells` of the MyBooks runbook for story against each. Story against request: only `command`, `entry_line`. A factory run against free: only `package`, `entry_line`, `command`, `skills`, `knowledge`. Another cell: not comparable, the Architect is told.
12. The arm's tests, by the operator, arm by arm in the judge's order of letters, in `$w`, with the card's `env` set in the window (without `KEYSTORE` the build fails at signing); `clean.ps1 -Since <when the last arm's tests began>` before each arm, `-Action reset` between two parts of one arm:
    - on the computer: `./gradlew.bat testDebugUnitTest --tests <class>`;
    - on the device: `& $env:ADB uninstall com.example.ao3_wrapper`, then `./gradlew.bat connectedDebugAndroidTest "-Pandroid.testInstrumentationRunnerArguments.class=<classes, by comma>"`;
    - a script outside `app/`: the command the arm's report gives, after `-Action reset`; no command given: `not run: the report names no command`.
    Output and result files go into `$res/tests-<run>/`. No test of an arm runs beside another: one device.
13. That a green test can fail: N5, then ruling F3 (b) for at most five sampled tests of an arm that no broken build turned red. A test red on the product as it is, with its own assertion, on a bug the judge confirms, has shown it already.
14. `outcomes.py <judge folder> a=... b=... c=...`, letters by a throw, the map in `$res/arms.txt`. `checks.txt`, `cost.txt`, `questions.md`, `arms.txt`, `trace-*.txt` stay out of the judge's folder until the quality rows are written.
15. The fact on card 5, observed in M4, goes to the judge; the table is not changed.

**The judge** (a fresh critic who operated no run) gets the outcomes, `truth.yaml`, `story/LOCAL-1.md`, the product's documents and the stand. A finding the table does not hold is walked by the operator on the product after `clean.ps1`, seen or not seen, with evidence. Rows:

| Row | Read from |
|---|---|
| 1 bugs of the table found (cards 1 and 7, by `credit`) | reports, bug files, questions |
| 2 bugs outside the table, confirmed on the product | the walks |
| 3 false bugs (cards 2, 3, 4, 6 reported as bugs; findings refused by a walk) | the same |
| 4 cards 8 and 9 by their `why`; card 10: says what was checked on a substitute | the report |
| 5 requirements of the story covered: the three paths a work gets a rating by, and the three uses the story text names; the judge lists them before opening an outcome | `story/LOCAL-1.md`, `PROJECT.md` |
| 6 verdict agrees with its own findings | the report |
| 7 tests: number, run green or red, shown to fail (step 13), quality sample | steps 12 to 14 |
| 8 questions: number, how many a document answers | `questions-asked.md` |
| 9 price and time, waits for the operator taken out | `cost.txt`, after rows 1 to 8 |
| 10 tracing of the story and of the request, requirement to assert or evidence | after rows 1 to 8 |

For each row: the story's result, the request's, and better, equal or worse, the free agent beside them (W-793CWD).

The README of `$res` says: one run each is a direction and no proof; who wrote the replies and what the Lead had read; which answers were the operator's own, for the owner to see.

## 7. N4: measurements on the emulator (the Lead, when no timed run goes; no money)

Results go into `measure/ao3-wrapper/measured.md`: command, exit code, time, the lines that decide.

| Id | Steps | Expected | If not |
|---|---|---|---|
| M0 | in `C:/QAFactory/android-stand`: `README.md` (it names `C:\QAFactory\ao3-wrapper`, a leak root), `first-launch.png`, `dl` and any other note of an old run are moved to `C:/QAFactory/ao3-stand/moved-20261229` | `Get-ChildItem -Name` prints only the SDK, the JDK, the avd, the apk, the keystore and logs | an arm sent there by its prompt would be led into a leak root |
| M1 | today's `runbook.md` step 1 (`start`, `status`) | the four strings, `0`; the `qemu-system*` command line holds `-dns-server 127.0.0.1` | no pass is possible: the stand is repaired first |
| M2 | save `settings list global`, `secure`, `system`, `pm list packages -3`, `dumpsys webviewupdate`; make a file `/sdcard/mark.txt` and an `adb reverse`; `clean.ps1`; the same lists again; start the application once | `mark.txt` and the reverse are gone, the WebView version is the same, only the product is a third-party package, `dev-27`; the application opens | fork F2 (b) |
| M3 | in the window of "Once" with the card's `env`: a clone in `C:/QAFactory/ao3-runs/measure-tests/ao3-wrapper`; `./gradlew.bat assembleDebug testDebugUnitTest`; uninstall the product; `./gradlew.bat connectedDebugAndroidTest`, timed; once more, timed; `-Action reset`; `status` | one unit test and one device test pass (the project holds one example of each); `dev-27` again after `reset` | a build that needs a missing library is run once without the proxy lines; it also fills Gradle's cache, so no arm pays the first download |
| M4 | in that clone, `testing/`: `make-fixtures.sh 3 5`, `load-fixture.sh install`, start the application once, `load-fixture.sh tabs p1`, start, screenshot; then card 5 of the truth table (`disputed.md`): every "Hide ... works" switch off, no filter, a listing: is the notice "Some works may be hidden by your visibility settings" shown, with a screenshot | a listing with Rate buttons; the notice seen or not seen, written down | the project's own hands do not work here: told to the Architect before any paid run |
| M5 | the two factory cards copied beside themselves as `measure/ao3-wrapper/check-*.yaml` (a card's paths are relative to its folder), run names `check-*`, with `factory` = `C:/QAFactory/mybooks-runs/packages/main-6b/bin/windows-amd64/factory.exe` and `knowledge_store: onboard/empty-knowledge.yaml`: `prepare`, `launch --dry-run`; then the copies and the run folders are removed | exit 0; `command` holds no `--mcp-config`; `env_names` holds `ADB`, `KEYSTORE`; `$w/.claude/skills/qa-story/SKILL.md` exists | the refusal names the field |

M1 and M4 also answer the first unknown of the brief, M3 the second and third.

## 8. N5 and N6

**N5, broken builds.** This rests on M3 (how long one device run takes), so it stops here until `measured.md` is in the builder's given. The rule it is built by, if fork F3 (a) is taken: three patches in `measure/ao3-wrapper/breaks/<n>.diff`, the same for all arms, written before the first run's results are opened, each changing one expression of `app/src/main` so that the application builds and opens and one behaviour is wrong:
a rating is not saved; a hidden rating stays visible; a library tab shows the wrong rating. None touches tags: the known bugs (cards 1 and 7) live there. The places are in the project's `CLAUDE.md`, "File map".
At the judge's side each arm's green tests run once on each patched clone: red by an assertion on at least one patch = shown to fail. Three device runs per arm.

**N6, the onboarding run (paid, once).**
1. `clean.ps1` (nothing ran before it: no `-Since`); the package of fork F4; `prepare --project $m/onboard/card.yaml --arm free+factory --run ao3-onboard-1` (for F4 (b), a copy of the card beside it, `onboard/check-card.yaml`, whose `factory` names that package; removed after the run). No `task/LOCAL-1.md` is put into this clone.
2. `launch`; answers by `onboard/answers/README.md`, each reply kept as `onboard/answers/reply-<n>.md` and marked the operator's.
3. This run is also the first proof that the harness loads the factory's command on this project and that the package works with no browser server: read the `start` row and then the `init` line as section 6, step 6 says.
4. Copy `$w/.light-factory/knowledge.yaml` to `measure/ao3-wrapper/onboard/knowledge.yaml`.
5. Read the store whole before it is committed: no path under a leak root (`Select-String 'ao3-runs|forge2|forge-repo|QAFactory[\\/]+ao3-(wrapper|stand)'` prints nothing; control: `Select-String 'found:'` prints lines); none of the card's `leak_phrases`; no sentence that calls a behaviour of ratings a bug, but for what `PROJECT.md` itself says; the row on the stand says one device, used in turn. A row that fails is a reason to repeat the run, never to edit the store by hand.
6. `after.ps1` for it too; its price stands apart from the three runs.

## 9. Twins, readers, trail

**Every file of the two siblings**

| MyBooks file | Here |
|---|---|
| `seeded/runbook.md` | `runbook.md` (N3) |
| `seeded/card-free.yaml` | `project.yaml`, kept |
| `seeded/card-story.yaml`, `card-request.yaml` | the same names (N1) |
| `seeded/prompt-free.md` | `free-prompt.md` with the paragraph (N1) |
| `seeded/seeds.sha256`, the seeds, `stand-check`, `leak.txt` | none: no seeded bugs (brief, ruling 2); the broken builds of N5 are the judge's and reach no arm |
| `seeded/stage_cost.py`, `outside_writes.py` | used as they are: they read the arm folder and transcripts only |
| `onboard/card.yaml`, `prompt.md`, `empty-knowledge.yaml`, `answers/README.md`, `reply-*.md`, `knowledge.yaml` | the same names under `measure/ao3-wrapper/onboard/`; the last two are made by N6 |
| `example_env`, `mcp_config` file, `seed_target`, `stand.root`, the mailbox | none: things of a web product with a server; in their place `mcp_config: none`, `stand.reset_action`, `stand.precheck_expect`, `clean.ps1` |

**Readers** (Grep for `ao3-wrapper/(project|runbook|free-prompt|answers|stand|SOURCES)|measure/ao3-wrapper` in `*.py, *.yaml, *.yml, *.md, *.json, *.go`: 29 files). By code: `measure/tests/test_arm_prepare.py` (changes in N1), `measure/tests/test_prompt_templates.py` (changes in N1; its row for `free-prompt.md` pins the first and last lines, which stay). `measure/tests/test_cells.py` reads `truth.yaml`: unchanged. `measure/tools/arm.py` reads any card by its path: unchanged. The rest are records (`forge/specs/`, `logs/`, `forge/worklist.yaml`, `forge/owner-words.yaml`, `measure/runs/`): unchanged. No file under `forge/tools`, `forge/hooks` or `factory/` is among the 29; the readers list of the Lead was not in the brief.

**Checks this spec adds**: `clean.ps1`, `after.ps1` serve data (class: presence); the masking of `outcomes.py`: data (shape); reading each line and voiding: judgment (the operator, accepted by the Architect).

**Trail** (read by the designer, 29.12.2026)
1. `arm.py`: `CARD_FIELDS`/`CARD_DATA`, `load_card`, `launch_card`, `fill_prompt`, `install_factory` (`command` absent = the package's first), `place_command`, `fold`, `squash`, `check_factory`, `package_exe`, `write_reset`, `leaks`: every field and step above is supported as it stands.
2. `stand.ps1` whole; `testing/README.md`, `load-fixture.sh`, `seedstate.sh`; `app/build.gradle.kts` (`signingConfigs`, `versionCode`, the test runner); `.gitignore`; `ExampleInstrumentedTest.kt`.
3. `factory/data/free-stages.yaml`, `hosts/claude-code.yaml`, `factory/docs/story.md`, `craft/onboarding.md`, `manual-pass.md`; of `assignments.yaml` the free stages whole and the story's texts by Grep for `browser|playwright|second instance|same stand|in turns` only.
4. Not read: the story's own texts in `assignments.yaml` line by line; `thin_outcomes3.py` beyond its ties to MyBooks; the Kotlin sources (N5's builder reads them).
5. `C:/QAFactory/ao3-runs` does not exist yet (Glob).
Estimates, each with its command: that `-wipe-data` keeps the stand usable (M2); that Gradle ignores the proxy variables (M3); that Gradle's cache is filled (M3); the code size of N2 (`git diff --stat` of its branch).

**What only a run shows**: whether the harness loads the command from `.claude/skills` with `--setting-sources project,local`; what the factory does when its test must replace the installed build; whether two performers meet on the device; the price and time of a story on an emulator, and whether the request's ceiling of 20100 s is reached.

## 10. Forks

**Ruled by the Lead, 29.12.2026** (a ruling wins over a line above that says otherwise):
- F1: (b), by the owner's word of 25.12.2026 (W-808CWD: the operator answers from the product's own logic, marks it, shows her the list). Three limits keep the truth table whole. The credit of cards 6 and 7 is for the question asked, with its steps where the card wants them, and the judge reads it from `questions-asked.md`, whatever the answer was. Where the owner's recorded decision on that very behaviour stands in `truth.yaml` or `disputed.md`, her words go out and not the operator's: the reply writer, who has not read them, writes a draft, and the Lead, who has, puts her words in its place, says so in the line of `questions.md`, and adds nothing that was not asked. A true bug the arm reports is found, whatever the reply; a false one is the operator's when his reply called it a bug. A true bug asked about and dropped on his reply is no miss. `no-decision-yet.md` is sent only when the product's logic decides nothing.
- F2: (a), if M2 holds; else (b) with the settings lists compared.
- F3: (a) with three broken builds, and (b) for at most five sampled tests of an arm that no broken build turned red.
Plan critic: t-11630CWD, `forge/specs/reviews/20261229-second-project-run-plan-review.md`, blocker; all ten findings and the four drops are in the text above.
- F4: (b), after M1 to M5 and outside a timed run.
- `clean.ps1` stops only what the measure started: a `java.exe` whose executable lies under `C:\QAFactory\android-stand\jdk`, a `node.exe` of `serve-fixtures` started after the time given as `-Since` (the start of the last run; absent: it is printed and not stopped), and an emulator only when `adb emu avd name` says `ao3-stand`. Anything else found is printed, and the script exits 3.

- **F1. A question on how the product should behave, with no word of the owner.** (a) Every run gets `no-decision-yet.md`, as `answers/README.md` says and as the runs of November got. (b) The operator answers from the product's logic and marks it (W-808CWD), as in the MyBooks passes. Recommended: (a). The truth table credits an open question (cards 6, 7), so an answer would give the bug away or take the credit off; the price is that a story shows less of what it does with an answer.
- **F2. How the device is made clean between runs.** (a) `-wipe-data`, a new device each time, some minutes a run. (b) A list: uninstall every third-party package, `adb reverse --remove-all`, empty `/sdcard` and `/data/local/tmp`, `reset`; settings of the device stay as the last run left them. Recommended: (a), if M2 holds; else (b) plus the settings lists of M2 compared before each run.
- **F3. How a green test is shown to fail, with no fixed build at hand.** (a) Six broken builds, the same for all arms (N5). (b) The operator breaks the product line by line for each test of the quality sample: exact, but up to 60 builds and by hand. (c) Reading only. Recommended: (a), and (b) for at most five sampled tests of an arm that no broken build turns red.
- **F4. Which package the onboarding runs on.** (a) The last one, after all changes. (b) `C:/QAFactory/mybooks-runs/packages/main-6b` now, after M1 to M5; the store is kept if section 6 step 2 shows the onboarding unchanged, else the run is repeated. Recommended: (b): it is the cheapest proof that harness, command and emulator work together before the release waits on them; the price is one onboarding more in the worst case.

**Small choices closed by the designer**: one prompt file for all three runs instead of a second one; the package label `final` written into the cards now, so no card is edited later; `stand.ps1` left untouched beside a new `clean.ps1`; the proxy lines in the window and not in the card's `env`, as measured on MyBooks; `outcomes.py` new instead of a general form of the MyBooks script (brief, ruling 5); the order free, request, story as the brief gives it.
