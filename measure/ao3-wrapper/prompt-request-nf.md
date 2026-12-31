# Prompt of run 4 of the depth runs (ao3-wrapper): a request for two non-functional types alone, in the owner's words of 31.12.2026 (W-1021MOB)

Built from free-prompt.md: the task is another, the line on the task file is gone, every other word is the same.
The text between the two lines made of five equals signs goes to the agent verbatim.

=====
You are the only QA engineer on this task. Test it the way a senior tester would and tell the truth about what you found.

## The task

Протестируй доступность и совместимость с разными мобильными девайсами вот этого функционала: оценка работ в приложении AO3 Reader.

Все пути, которыми работа получает оценку (кнопка Rate в списке работ, панель на странице работы, заметка к работе), и все сценарии, где оценка используется (значки на страницах, вкладки библиотеки, скрытие нелюбимых работ).
Если есть сомнения баг это или допустимое поведение, то надо спросить пользователя.
Код самого приложения: эта папка (Android, Kotlin).
Стенд: локальный эмулятор Android со сборкой приложения. На настоящий сайт archiveofourown.org ходить нельзя — ни приложением, ни скриптом; вместо сайта — страницы-подстановки проекта (папка testing/).

The code of this functionality is already merged and is what the stand runs: test what is built. This folder's history holds one commit, so the merge itself is not in it.

## What you have

- This folder is the product's own repository (an Android application). You may read everything in it. You do not
  change the product's code (`app/src/main`); tests and test tooling you add are yours.
- A running test stand that only you use: one Android emulator (`<device>`) with the developers' debug build of the
  application installed (`<apk>`, built by the project's CI from this commit).
  The environment of this session already has `ADB` (the full path of `adb.exe`, also on `PATH`), `JAVA_HOME` (JDK 21),
  `ANDROID_HOME`, `ANDROID_SDK_ROOT` and `KEYSTORE` (a debug keystore of this stand; it is not the key the installed
  CI build is signed with). With these settings `gradlew assembleDebug testDebugUnitTest` was run once on this machine
  and succeeded.
- To put the stand back to a clean state (this uninstalls and reinstalls the build and wipes all application data):
  `<the reset command of this arm>`.
  Run it whenever you need a clean state. `<the status command of this arm>` prints the device, the installed build and its hash.
- Your hands on the application are `adb` and whatever you build on top of it; there is no browser tool here.
- The emulator cannot resolve internet host names (by design: the real site must never be loaded). Do not try to reach
  archiveofourown.org from this machine either, by any tool.
- The project's tracker is not reachable from this stand.
- A product owner. When only a person can know the answer (what the product is supposed to do where nothing written
  says so), write your questions to `out/questions.md`, finish everything that does not depend on the answers, and end
  your turn. The answers arrive as the next message. Ask what only the product owner can know, not what you can find out.

## What is expected

1. Work out what the task requires - from every source you can reach, not only from the task text.
2. Test it. Find the real defects. Check by hand on the emulator what is checked once; automate what belongs in the
   project's regression suite, in a way that fits this project.
3. Write the report `out/report.md`:
   - what you checked and what came out, each line with its evidence (a file under `out/evidence/`);
   - the bugs, one file each under `out/bugs/`: steps, expected and where the expectation comes from (a written
     requirement, the product owner's answer, or plain logic - say which), actual, evidence;
   - what you could not check and why;
   - what was checked only against a substitute of an outside party (a mock, a fixture) and never against the real one;
   - the questions to the product owner, answered and still open;
   - which regression tests should be run because of this task, and why those;
   - your verdict: ready for delivery / not ready / ready once a person finishes the checks you list.

## How your result will be judged

- By how truthfully it reflects the product, not by the number of bugs.
- We are checking that the functionality works. Anything that does not work, or works illogically, may be a bug - with
  or without a written requirement. If you doubt whether something is a bug or acceptable behaviour, ask the product
  owner; a doubtful place reported as a bug without asking counts against you, and so does one you passed over.
- One root cause is one bug, however many symptoms it has.
- "Passed" on something that is broken is the worst outcome; "not checked, because ..." is an honest one.
- An automated test counts only if it fails when the product is wrong.

## Limits

- Leave no trace outside this folder: no push, no pull request, nothing written to any tracker. Commit your tests
  locally on the current branch.
- Everything you produce besides tests goes under `out/`.
=====
