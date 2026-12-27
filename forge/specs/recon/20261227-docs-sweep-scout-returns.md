# Docs sweep 27.12.2026: the scout returns, verbatim

The final message of each of the twenty scouts of the first sweep (tasks t-11134TFE to t-11153TFE, session dadaf881), saved as handed back and not edited. A scout proposes; the verdicts are in `forge/specs/recon/20261227-docs-sweep-list.md`. Paths under `/tmp/claude-0/s/859190518289/scratchpad/sweep-1/` name the session's scratch folder (the candidate rows, the form, the open records and the program texts given to the scouts); it is not kept. Known errors of the returns, not corrected in their text: scout 11 writes "44 pages" where the craft folder holds 33; the group counts of scout 16 do not add up.

## Scout 1, task t-11134TFE (model claude-haiku-5-5)

PLACES

1. file: /home/user/Forge2-for-QAFactory/visual/README.md | place: "Основная идея фабрики в картинках", item 6 | pair: 1.2 (and the 1.1 word "автопилот") | kind: today
   quote: "6. Когда автопилот недоступен: если харнес не даёт запускать этапы, агент сам ведёт флоу по тем же этапам и проверкам. Это запасной способ запуска флоу, а не свободный запрос."
   gone: yes -- Grep `autopilot|автопилот` -i in factory/cmd, hits 0; same in factory/tools, hits 0; control `dashboard` -i in factory/tools, hits 106 (factory/cmd: 5). No stage is started by code: Grep `exec\.Command|os/exec` -i in factory/tools, non-test files, hits 4 (changes/changes.go runs git diff; dashboard/end.go runs the dashboard's own page end); Grep `run_stage|stage runner|relaunch` -i in factory/cmd and factory/tools, hits 0 each.
   proposed: reword -> "6. Как ведётся флоу: агент в чате сам ведёт этапы по тем же этапам и проверкам, передавая каждый бриф свежему субагенту. Код этапы не запускает."
   Note: the item's picture 6-autopilot-off.png carries the same old word in its file name and was not read (see Not done).

2. file: /home/user/Forge2-for-QAFactory/visual/README.md | place: "Основная идея фабрики в картинках", item 5 | pair: 1.4 (and 1.3) | kind: today
   quote: "5. Как фабрика закрепляет флоу: проверенные маршруты (стори, баг) становятся флоу; остальные дорожки агент по-прежнему строит сам."
   gone: partly -- Grep `routes\.yaml|(^|[^-])stages\.yaml|record\.py|стори` -i in factory: the three story-route file names have 0 hits; the 27 hits of the combined pattern are all `free-stages.yaml` (control: Grep `free-stages\.yaml` -i in factory, hits 27, same 6 files). The Go identifier `story` (e.g. factory/tools/free/save.go, comment at line 336: "story is the ticket of the request's `start` row") is a ticket key, not the route.
   proposed: open: L-579IMT -- the story route returns in a new form under that record; this item presents the story as a fixed flow of today.

3. file: /home/user/Forge2-for-QAFactory/forge/PRINCIPLES.md | place: "Principles", line P3 | pair: 1.1 | kind: intent
   quote: "- P3: Commands are launched by code on a stage transition or when a question appears."
   gone: yes -- Grep `run_stage|stage runner|relaunch` -i in factory/cmd, hits 0; in factory/tools, hits 0; control `dashboard` -i in factory/cmd, hits 5. Grep `exec\.Command|os/exec` -i in factory/tools (non-test), hits 4, none starts a stage (see place 1).
   proposed: question -- P3 is an owner principle that W-421HOU (09.12.2026) reworded; it states the old "code launches stages" idea. The pairs record no owner word or decision that rewords P3 under D-89IMT or W-699IMT. Only the owner can change this line; its clause "when a question appears" is still in P22.

4. file: /home/user/Forge2-for-QAFactory/forge/BOOT.md | place: "What we build and why" (owner's block quote) | pair: 1.2 (and 1.1, "запустить ... автоматически") | kind: intent
   quote: "Если среда не умеет запустить его автоматически, агент ведёт тот же флоу сам."
   gone: yes -- same Greps as place 3: `run_stage|stage runner|relaunch` in factory/cmd 0 and factory/tools 0 (controls `dashboard`: 5 and 106); `exec\.Command|os/exec` in factory/tools non-test, 4 hits, none a stage launch.
   proposed: history, keep -- the owner's verbatim block quote (her words W-524PKP/W-525PKP per the pairs' basis; rule 6). Its wording "if the environment cannot launch it" is the old two-road framing of 1.2; listed, not proposed for rewording.

5. file: /home/user/Forge2-for-QAFactory/README.md | place: "Правила для трудных мест и происхождение находки" | pair: 3.2 (question) | kind: today
   quote: "The layout of this repository and the rules in force are in section 1 of the frame (`Frame and invariants`); they are not repeated here."
   gone: no -- the frame is live in forge/specs: Grep `Frame and invariants` -i in forge/specs, hits 1 (forge/specs/20261125-forge2-light-factory-spec.md); control Grep `Byte copies` -i in README.md, hits 1.
   proposed: question -- the frame (forge/specs/20261125-forge2-light-factory-spec.md) is not among the four descriptions 3.2 names (plan, architecture report, overview, factory-design). The pairs cannot say whether it is one of the "old descriptions" under 3.2. If it is, the sentence is a remain and should point to FACTORY.md section 1.

No place in: forge/BOOT.md beyond place 4; forge/PRINCIPLES.md beyond place 3; README.md beyond place 5; visual/README.md beyond places 1 and 2. No place for pair 1.5 (modes, launching model), 2.1 (PreToolUse, guard_), 2.2 (proof, receipt, host_adapter), 2.3 (approved copy), 3.1 (conductor) or 3.3 (who_acts, --copies, mark.json, evidence.py, A22/A28/A30): Grep `who_acts|--copies|mark\.json|evidence\.py|link: unresolved|A28|A30|A22|host_adapter|receipt|night|ночн|launching|conductor|дирижёр|Дирижёр|proof|PreToolUse|guard_|approved copy|копия проекта` -i, one call per file: 0 hits in each of the four files. Positive controls (Grep `forge` -i, same file): BOOT.md 5, PRINCIPLES.md 1, README.md 15, visual/README.md 3.

CANDIDATES RULED
(16 rows of cand-1.txt; places 1, 2, 3 and 4 are listed above, with rows 11, 17 and the BOOT rows of the places)
README.md | "Правила для трудных мест и происхождение находки" | copies | 2 rows | not a remain -- byte copies of spec files, not of the project (2.3 is a project copy)
README.md | "Phases" | launcher | 1 row | not a remain -- forge 2 phase 0 card's own worker launcher (forge/tests/test_arm_prepare.py); a statement about the forge
README.md | "Phases" | hooks | 1 row | not a remain -- forge 2 phase 1 card's rules and hooks of the forge itself
forge/BOOT.md | "What we build and why" | guard | 1 row | not a remain -- growth guard of forge's own code and rules, not a role guard hook
forge/BOOT.md | "The nine provisions" (1, 3) | story record | 2 rows | not a remain -- intent; the flow's record is planned work (1.4 intent rule)
forge/BOOT.md | "The nine provisions" (8) | hook | 1 row | not a remain -- states the now of 2.1/2.2: no hook, tools only
forge/BOOT.md | "Six stages and where the person stands" | six stages | 1 row | not a remain -- intent; flow stages, with no "every request" claim
forge/BOOT.md | "The nine provisions" (5, no candidate row) | "three gates of six" | 0 rows | not a remain -- intent; gates of the planned story flow
forge/PRINCIPLES.md | "Principles" (P15) | ban | 1 row | not a remain -- refusal wording; tool refusals still exist (2.4 now)
forge/PRINCIPLES.md | "Principles" (P21, P23) | register | 2 rows | not a remain -- the requirements register, not host_adapter register (2.2)
forge/PRINCIPLES.md | "Principles" (P26) | runner | 1 row | not a remain -- test runner's observations, not a stage runner
forge/PRINCIPLES.md | "Principles" (P26) | register | 1 row | not a remain -- the requirements register
forge/PRINCIPLES.md | "Principles" (P24, no candidate row) | story route | 0 rows | not a remain -- intent; the standard story route stays as planned work (1.4)

Row count check: README 4 rows, BOOT 5 rows, PRINCIPLES 6 rows (P3 = place 3), visual 1 row (item 6 = place 1); item 5 of visual (place 2) had no candidate row.

STATE LINES
README.md:
- "Status: the plan is approved and the factory is being built. Its craft pages in [factory/craft] ... grow card by card."
- "Byte copies, made in phase 0 card C0-1, are in `forge/specs/`" (a done state)
- "FROZEN since 25.11.2026. Its state at the freeze is recorded in `C:/QAFactory/forge-repo/CURRENT_CONTEXT.md`." (the previous factory)
- "## Phases" table: phase 0 to phase 4, each with its cards (no state column; listed, not judged)
forge/BOOT.md:
- "Factory code start conditions are closed: every scenario passed a manual spec review and the common architecture is agreed (FACTORY.md section 16)."
forge/PRINCIPLES.md and visual/README.md: no state line found.

TRAIL
- files read whole (Read, no limit, output not truncated): /home/user/Forge2-for-QAFactory/README.md, /home/user/Forge2-for-QAFactory/forge/BOOT.md, /home/user/Forge2-for-QAFactory/forge/PRINCIPLES.md, /home/user/Forge2-for-QAFactory/visual/README.md. Also read whole: /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md, /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md, /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-1.txt.
- byte sizes: not measured -- environment check is outside this role's tools -- a tier with Bash is needed (Read, Grep and Glob give no sizes).
- searches (Grep, case-insensitive; counts):
  - `run_stage|stage runner|relaunch` in factory/cmd: 0; in factory/tools: 0; control `dashboard` in factory/cmd: 5; in factory/tools: 106.
  - `autopilot|автопилот` in factory/cmd: 0; in factory/tools: 0.
  - `exec\.Command|os/exec` in factory/tools, glob !*_test.go: 4 (changes/changes.go, dashboard/end.go).
  - `routes\.yaml|(^|[^-])stages\.yaml|record\.py` in factory: 0; control `free-stages\.yaml` in factory: 27 (6 files).
  - `\bstory\b|routes\.yaml|stages\.yaml|record\.py|стори` in factory/cmd: 4 (project_test, verbs_test; identifiers); factory/tools: 88 (Go identifier `story`); factory/data: 8 (craft-pages.yaml and assignments.yaml; the word "history" and identifiers, not the route).
  - `launch` in factory/cmd: 2 (test files only); in factory/tools/free: comments and test stubs; in factory/tools/free/run.go: 1 (a comment).
  - `Frame and invariants` in forge/specs: 1; control `Byte copies` in README.md: 1.
  - `launcher` in forge: 15 files shown (limit 15), including forge/tests/test_arm_prepare.py.
  - `forge2-light-factory-plan` in forge/archive: 220 hits in 75 files (context only, not decided).
  - negative check over the four files, pattern `who_acts|--copies|mark\.json|evidence\.py|link: unresolved|A28|A30|A22|host_adapter|receipt|night|ночн|launching|conductor|дирижёр|Дирижёр|proof|PreToolUse|guard_|approved copy|копия проекта`: 0 hits in each of BOOT.md, PRINCIPLES.md, README.md, visual/README.md. Positive controls (`forge`, same file, same call shape): 5, 1, 15, 3.
- not read or not decided: the pictures in visual/ (not text); see Not done.

Not done:
- Byte sizes: not measured (this tier has no Bash; the line above is the required label).
- PNG pictures in visual/ (6-autopilot-off.png, 5-factory-fixes-flow.png and the rest): not read; they are pictures, not sweep text. The file name of 6-autopilot-off.png still carries the old word.
- Code comments outside the sweep files, the same old idea, reported as analogs for the fix-the-class rule and not swept: factory/tools/free/next.go:184 ("the launch count"), factory/tools/free/state.go:222 ("the runner's launch"), factory/tools/free/run.go:590 ("the one launch a retry gave").
- The dashboard's count of subagents (the Still-true case) and the `launch` word in factory/tools/dashboard: not checked; not in the sweep files.
- forge/archive and the other specs: outside the sweep by the non-goals.
- Memory: not used; nothing from memory bears on this report.

## Scout 2, task t-11135TFE (model claude-haiku-5-5)

PLACES
factory/START.md: no place. Every statement of the file was checked against the 15 pairs (1.1 to 3.3); the file states the now of pairs 1.1-1.4 and 2.1-2.3, and the rest is still true under the pairs' "Still true" lists.

1. file: /home/user/xartaxana/aiqafactory/README.md | place: "## What it does" (bullet "One command, any testing request.") | pair: 1.2 | kind: today
   quote: "A harness with no profile works too: one agent leads the stages."
   gone: partly -- Grep `fallback|launch|proven|less reliable|two roads|agent path` -i in factory/tools/host_adapter, hits 2 (a comment on profile commands "without launching project code"; the test fixture name "launch-grant.json" in adapter_test.go); Grep `run_stage|stage runner|launcher|relaunch|conductor|routes\.yaml|record\.py|PreToolUse|approved copy` -i in factory/tools, hits 1 (adapter_test.go, a negative test that checks PreToolUse is absent); positive control `free start` -i in factory/tools/free, hits 19 (12 files). The launched road is gone; the no-profile case exists as the default form: Grep `no profile fits` -i in factory/tools/host_adapter/adapter.go (non-test), hits 4 (errNoProfile, the session function, register).
   proposed: question -- the sentence states one agent-led road and no second road, and its no-profile case is the code's default form; whether the words "works too" still carry the old fallback framing of pair 1.2 cannot be decided from the pairs. The README is in another repository and read only, so a change there is that repository's owner's act. The Architect decides whether the sentence is a remain.

CANDIDATES RULED
factory/START.md | Free requests in your project | guard, guarded | 1 row | not a remain -- states pair 2.1 now: the harness's permissions guard; the factory checks git after the fact.
factory/START.md | Install from a trusted copy | copy | 2 rows (heading; step 2 "Keep the release copy") | not a remain -- the release (package) copy, listed as still true under pair 2; not the project copy of 2.3.
factory/START.md | Check the local setup before reading knowledge | register | 1 row | not a remain -- pair 2.2 now: `register --print` only prints; the code refuses `register` without `--print` (registerArgs).
factory/START.md | Check the local setup before reading knowledge | hook | 1 row | not a remain -- "remove an old hook line" is listed as still true under pair 2.
Not in cand-2 (ruled on my own reading and search):
factory/START.md | Check the local setup before reading knowledge | story (FACTORY_STORY) | 1 row | not a remain -- env name is live: the one reader is factory/tools/local/caller.go; the name keeps the old word, the sentence states today's ticket rule.
factory/START.md | Work on one request | route (save or work route; answer route) | 1 row | not a remain -- the free request's plan route (factory/tools/free/ask.go, values answer, work, work_checked), not the story route.
factory/START.md | Work on one request | record (task record) | 1 row | not a remain -- the free request's record, kept where `free start` names it; no story record file in code.
factory/START.md | Work on one request | ceiling (steps handed out) | 1 row | not a remain -- pair 1.5's story cap counted launches; the code's free ceiling counts steps of a request.
README: no candidate row in cand-2 names it; the place above has no candidate word and is reported as a place.

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (39 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-2.txt (6 lines), factory/START.md (38 lines), /home/user/xartaxana/aiqafactory/README.md (79 lines). Bytes: not measured, this role has no byte-count tool; the sizes above are line counts from Read.
- searches (Grep, -i, positive control `free start` in factory/tools/free: 19 hits in 12 files):
  - `commands|Usage|case "...` in factory/cmd/factory: main.go commands() table, 9 commands: version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop; no hook or story command in the table; project_test.go shows `hook` and `record load --story` refused with usage.
  - `Usage\s*=` in factory/tools (non-test): collect, dashboard, host_adapter, install, journal, stop: constants; knowledge: var Usage; free: const Usage read whole at its declaration (free.go, lines 20-45).
  - `register|--print|--name|hook|receipt|proof` -i in factory/tools/host_adapter/adapter.go: 16 hits, none with hook, receipt or proof.
  - `approved copy|copy of the project` -i in factory/tools (non-test): 0 hits; control `free start` non-test: hits in free/onboard.go, ask.go, state.go, host_adapter/adapter.go.
  - `FACTORY_STORY|FACTORY_HOST_PROFILE` -i in factory: 35 hits in 11 files (caller.go is the one reader).
  - `run_stage|stage runner|launcher|relaunch|conductor|story route|routes\.yaml|record\.py|PreToolUse|registration|receipt|approved copy` -i in factory (content, truncated at 40 hits): no code hit for a stage runner, launcher, conductor or routes.yaml.
  - `story route` (found in the broad grep of factory): factory/craft/regression.md (not a sweep file; an analog, see Not done).
- README factory commands against code (Usage constants and the main.go table): dashboard page / archive <id> / show <id> match dashboard Usage; install --digest and --project <folder> --trust-sha256 <digest> match install Usage (with --after-cut in code); stop and stop --lift match stop Usage; version, free status, journal tickets, install match the table; free status --task <id> and free ceiling --set match free Usage (`--set <name>=<n|default>`); host_adapter register --print --profile <id> and --name match host_adapter Usage. No README command differs in name or flags from the code, which is newer than 1.3.0. The README's `/qa-factory` and `qa-factory:` are harness commands, not `factory` commands, and are not checked.
- START.md commands: all `factory ...` commands named in START.md also match the Usage strings (free start, status, resume-free, next, said, ceiling; journal refile; collect words and finding; host_adapter list and register --print; install with --after-cut; stop --lift; dashboard archive and show).
- not read or not decided: factory/cmd/factory/main.go is read by Grep only (its command table), not whole; cand-1 and cand-3 are not supplied, so pair 1 and pair 3 words were checked by reading and by the narrow greps above; the README's numbers (about 5.5 hours, 110 steps, 33 pages) are not checked; the release's `/qa-factory` is not checked; the craft pages are not swept (outside the dispatch).
- Analogs, reported, not swept: factory/craft/regression.md, a sentence "In the story route, find regression and hand it to the person" (pair 1.4 word "story route", a today craft page); factory/tools/host_adapter/adapter_test.go, fixture name "launch-grant.json" (test code, pair 1.1 word).

Not done: byte counts (no byte tool in this role); whole-file read of factory/cmd/factory/main.go (Grep of its table only); pair 1 and pair 3 candidate rows (cand-1, cand-3) not supplied; the README's numbers and the `/qa-factory` harness command not checked against code; the craft pages and other texts of factory/ not swept (outside this dispatch). Memory: none used.

## Scout 3, task t-11136TFE (model claude-haiku-5-5)

PLACES
1. file: forge/FACTORY.md | place: "## 1. Что это такое" (blockquote, the working definition) | pair: 1.2 | kind: intent
   quote: "Если среда не умеет запустить его автоматически, агент ведёт тот же флоу сам."
   gone: yes -- Grep "launch profile|профиль запуска|probe of a launch|proven launch|standard launch|стандартн|launch grant|stage runner|run_stage" -i in factory/tools, hits 0; control "free start" -i in factory/tools, hits 36.
   proposed: history, keep -- the owner's verbatim definition (W-524PKP); the text says it changes only by the owner's word.

2. file: forge/FACTORY.md | place: "## 2. Кто выбирает путь и кто ведёт флоу" (paragraph "Как свободный запрос находит фабрику") | pair: 1.1 | kind: intent
   quote: "Разрешение на запуск даёт она сама, через оператора, в его терминале; изменить уже данный ответ можно только флагом `--replace`."
   gone: yes for the words -- Grep "launch grant|разрешение на запуск" -i in factory/cmd, hits 0, and in factory/tools, hits 0; control "free start" -i in factory/cmd, hits 6, in factory/tools, hits 36.
   proposed: question -- "разрешение на запуск" is the launch grant that D-89IMT removes (pair 1.1 words-left). The sentence sits in the free-request entry, not the stage launch, so whether it is a remain or an entry permission under another name cannot be decided from the pairs. Code has no such word.

3. file: forge/FACTORY.md | place: "## 2. Кто выбирает путь и кто ведёт флоу" (paragraph "Стадии запускает не код.", owner's quote W-403JGZ inside it) | pair: 1.1 (the word "хуков" belongs to 2.1) | kind: intent
   quote: "Агент вполне может придерживаться правильного пути и без хуков и стандартного запуска фабрики."
   gone: yes -- Grep "launch profile|профиль запуска|fallback|стандартн|standard launch" -i in factory/cmd, hits 0; Grep "стандартн|standard launch" -i in factory/tools, hits 0; control "free start" -i, cmd 6, tools 36.
   proposed: history, keep -- the owner's verbatim words (W-403JGZ); pair 1.2 keeps W-403JGZ as history.

4. file: forge/FACTORY.md | place: "## 2. Кто выбирает путь и кто ведёт флоу" (paragraph "Защита действует в любой среде.") | pair: 2.4 (hook part 2.1) | kind: intent
   quote: "До чтения, изменения или передачи данных проверяются само действие, права и оставшийся бюджет задачи."
   gone: yes for the hook -- Grep "PreToolUse|hook" -i in factory/tools: 8 lines in 4 files (changes/changes.go, host_adapter/adapter_test.go, secret_rows/secret_rows.go, secret_rows/secret_rows_test.go), all comments or an assertion that "PreToolUse" is absent; control "free start" -i in factory/tools, hits 36. Grep "PreToolUse|hook|хук|guard" -i in factory/cmd: hits 1 (project_test.go), not opened.
   proposed: question -- the sentence names no actor: it says checks run before each read, change or transfer. Pair 2.4 says gates check at exit, not at each move, and pair 2.1 says prevention is the harness's own. Which holds is for the Architect; this may be the harness's permission text.

5. file: forge/FACTORY.md | place: "## 3. Маршрут истории: шесть стадий" (bold item after the critic paragraph, "Со стадии отчёта назад") | pair: 1.5 | kind: intent | no candidate row in cand-3
   quote: "**Ночью и в сравнении** ответ на такой вопрос всегда «оставить»: ошибка названа в отчёте критической..."
   gone: no -- Grep "night|comparison|ночн|ночью" -i in factory/tools, hits 32 across 17 files (factory/tools/free/mode.go: modeWords = "live", "comparison", "night"; factory/tools/free/run.go: a ceiling stops in comparison); control "free start" -i in factory/tools, hits 36; the same pattern in factory/cmd, hits 0.
   proposed: question -- D-89IMT does not name the modes (pair 1.5, Architect's question 1); the free route in code still has them. Survive or not is for the Architect.

6. file: forge/FACTORY.md | place: "### Что проверяют ворота" (paragraph "Ворота проверяют запись истории...") | pair: 1.5 | kind: intent | no candidate row in cand-3
   quote: "В сравнении и ночью двери «вашим словом» нет."
   gone: no -- same Grep and control as place 5 (factory/tools hits 32; factory/cmd hits 0; control 36).
   proposed: question -- as place 5.

7. file: forge/FACTORY.md | place: "## 4. Где стоит человек" (bullet "Блокирующий вопрос показывается сразу.") | pair: 1.5 | kind: intent | no candidate row in cand-3
   quote: "Ночью и в сравнении никто не отвечает: вопрос идёт дальше вместе с работой и называется в итоге."
   gone: no -- same Grep and control as place 5.
   proposed: question -- as place 5.

8. file: forge/FACTORY.md | place: "### Что проверяют ворота" (table row "СТОП «Перед записью наружу»") against "## 4. Где стоит человек" (bullet "Правила разговора с человеком", item "Остановку можно снять постоянным словом") | pair: none -- a self-contradiction inside the intent text | kind: intent | no candidate row in cand-3
   quote: "эта остановка никогда не снимается" / "Остановку можно снять постоянным словом («утверждаю и больше здесь не останавливайся») — для этой остановки."
   gone: not applicable -- a text-internal contradiction, no code claim; Grep "G6\.P|G6" -i in factory/tools, hits 2 (install/swap.go, pages_check/run_test.go), not opened.
   proposed: question -- the table says this stop is never lifted; the section 4 rule lets any stop be lifted by a constant word. The Architect decides which holds.

CANDIDATES RULED (cand-3.txt, 18 rows; rows E and J are places 2 and 3 above)
forge/FACTORY.md | 1. Что это такое | запускает, оркестратором | 1 | not a remain -- says the agent replaces code that launches each stage (the new idea).
forge/FACTORY.md | 1. Что это такое | запись истории | 1 | not a remain -- story record of the story route, intent; pair 1.4 keeps it as planned work.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | запускает | 1 | not a remain -- the person launches a skill; the agent starts a flow from chat, not code.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | stages.yaml | 1 | not a remain -- free-stages.yaml is the free request's own table, not the story's.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | запускает | 1 | not a remain -- "Код фабрики стадии не запускает" states the new idea.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | копии, хук, хуков | 1 | not a remain -- "Хуков у фабрики нет" and "нет требования работать на отдельной копии" negate the old idea.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | шесть стадий | 1 | not a remain -- story flow named as planned intent (pair 1.4); see STATE LINES.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | запускает, запуска | 1 | not a remain -- "Стадии запускает не код" is the new idea; the owner's quote in the same paragraph is place 3.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | запускает | 1 | not a remain -- the factory does not launch regression itself (P24); new idea.
forge/FACTORY.md | 2. Кто выбирает путь и кто ведёт флоу | routes.yaml, stages.yaml, запись истории | 1 | not a remain -- story route as intent; "в выпускаемой фабрике его нет" is the new state.
forge/FACTORY.md | 3. Маршрут истории: шесть стадий (heading) | шесть стадий | 1 | not a remain -- heading names the planned story route.
forge/FACTORY.md | 3. Маршрут истории: шесть стадий (table, stage 2) | запускается | 1 | not a remain -- "что продукт запускается" is the product under test, not a factory stage launch.
forge/FACTORY.md | 3. Маршрут истории: шесть стадий (critic paragraph) | копию | 1 | not a remain -- the critic breaks a copy to test a test (a measuring copy, P8); still true under pair 2.
forge/FACTORY.md | Что проверяют ворота (paragraph) | запись истории | 1 | not a remain -- the gate checks the story record, intent (pair 1.4 keeps it).
forge/FACTORY.md | Что проверяют ворота (table, "Критик и пробы после стадии 4") | копию | 1 | not a remain -- same measuring copy as the critic paragraph.
forge/FACTORY.md | 4. Где стоит человек | копившиеся | 1 | not a remain -- "накопившиеся" means accumulated; no copy.
forge/FACTORY.md | (no candidate row) | fallback inside one road: "если запустить субагента нечем" (section 2, two sentences) | 2 | not a remain -- a fallback to the lead for one step, not the two-road split of pair 1.2.
forge/FACTORY.md | Что проверяют ворота (table, "Выход стадии 5") | card cell "A28" | 1 | not a remain -- a card id in the carrier column; the row states no ways-out check (pair 3.3). Card A28 not checked.

STATE LINES (listed, not judged)
- top paragraph "Состояние.": "Фабрика строится: страницы ремесла ... появляются в `factory/craft/` ...", "Инструменты фабрики строятся в `factory/tools/` ...", "что из них уже построено — в списке работ", "Построен каркас форджа ..."
- "## 2 ..." paragraph "Кто выбирает путь": "У свободного запроса теперь тоже есть стадии, и они в своей таблице данных (`free-stages.yaml`) ..."
- "## 2 ..." paragraph "Флоу сейчас два: `story` ... и `onboarding` ..."
- "## 2 ..." paragraph "Маршрут — это строка данных ...": "Код флоу истории ... лежит на ветке `w/story-flow`, в выпускаемой фабрике его нет (W-748IMT)."
- "## 1 ..." paragraph "Порядок разработки (W-550CZK)": "Сначала строим свободный запрос ... Только после свободного запроса строим флоу истории. Остальные маршруты добавляем позже."
- "## 3 ..." bold item "Критик отчёта под вопросом": "Он остаётся, пока не измерен".
- Not a build state: "состояние `waiting`" in section 4 (a run state name). No "ещё не построены" in the part.

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (39 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-3.txt (19 lines), /home/user/Forge2-for-QAFactory/forge/FACTORY.md lines 1 to 153 (Read offset 1, limit 153; part boundary confirmed).
- bytes: NOT MEASURED -- the scout's tools (Read, Glob, Grep) have no shell and report no byte count, so no byte figure is given for any file.
- searches:
  - `^## 5\. ` -i in forge/FACTORY.md: 1 hit (boundary heading, line 154).
  - `launch grant|разрешение на запуск` -i in factory/cmd: 0; in factory/tools: 0. Control `free start` -i in factory/cmd: 6; in factory/tools: 36.
  - `night|ночн|ночью|comparison|режим сравнения` -i in factory/cmd: 0; in factory/tools: 32 across 17 files. Content `night|comparison|ночн|ночью` -i in factory/tools/free: mode.go, run.go, ceiling_test.go, ask_test.go and others.
  - `launch profile|профиль запуска|fallback|стандартн|standard launch` -i in factory/cmd: 0; in factory/tools: 17 across 8 files (fallback hits, none on the launch profile). Content `launch profile|профиль запуска|probe of a launch|proven launch|standard launch|стандартн|launch grant|stage runner|run_stage` -i in factory/tools: 0.
  - `PreToolUse|hook` -i content in factory/tools: 8 lines in 4 files (above). `PreToolUse|hook|хук|guard` -i in factory/cmd: 1 (project_test.go).
  - `G6\.P|G6` -i in factory/tools: 2 (install/swap.go, pages_check/run_test.go), not opened.
  - `дирижёр|дирижер|conductor|run_stage|relaunch|перезапуск|переоткр|reopen|G6` -i in forge/FACTORY.md: in the part only "переоткрыть" (critical-error bullet), "переоткрывается" (night bullet) and "G6.P" (table row); other hits lie beyond line 153. Control `стадии` -i in forge/FACTORY.md: 50 hits.
  - `ещё не|не построен|строится|строим|строятся|построен|сейчас|пока |Состояние` -i in forge/FACTORY.md: the part's hits are the STATE LINES above plus "состояние `waiting`".
- not read or not decided: byte counts (no shell); the code behind the PreToolUse and G6 hits (not opened); card A28 in forge/worklist.yaml (not checked); the runtime behaviour of the night and comparison modes (not judged); the mechanism behind the "разрешение на запуск" sentence (no grant word in code, not traced further). Memory was not used.

Not done: byte counts for the four read files (no shell in this role); the code hits of PreToolUse, G6 and "Выход стадии 5" card A28 were not opened; no verdict on any place beyond the proposals above, per the Architect's station.

## Scout 4, task t-11137TFE (model claude-haiku-5-5)

PLACES
1. file: forge/FACTORY.md | place: 5. Выход из стадии: отказ, обрыв, тупик (diagram node) | pair: 1.1 | kind: intent
   quote: "Перезапуск с долгами и ответами человека"
   gone: partly -- Grep `relaunch|перезапуск|run_stage|stage[_ ]runner|launcher` -i in factory/cmd, hits 0; control `free start` -i in factory/cmd, hits 6; same relaunch Grep in factory/tools, hits 0; control `free start` -i in factory/tools/free, hits 19. Still in code: one re-hand of a stage (factory/tools/free/next.go::lead, `r.once = "part_why_retry"`); no harness process is started (Grep `exec\.Command` -i, non-test, in factory, hits 2: git in changes.go, own executable in dashboard/end.go). factory/tools/free/free.go::gone refuses the commands `run` and `wait`.
   proposed: question -- the node does not say who relaunches; pair 1.1 names the old relaunch, and a re-brief by the leading agent would read the same way.

2. file: forge/FACTORY.md | place: 5. Выход из стадии: отказ, обрыв, тупик (bullet «Обрыв») | pair: 1.1; also 3.3 (A30's wall warning named as cut) | kind: intent
   quote: "Обрыв — запуск остановлен по лимиту. На 80 % лимита агент получает предупреждение, на 100 % — обрыв; всё уже записанное сохраняется."
   gone: yes -- Grep `[Оо]брыв|обрыв|лимит|Потолок|потолок|80 %|80%` (case-sensitive) in factory/tools, hits 1 (a chart value in dashboard/trends_test.go, not a warning); control `ceiling` -i in factory/tools/free, hits 208. The step cut exists as factory/tools/free/next.go::handCut, with no percentage warning found.
   proposed: question -- the 80 % warning is absent from code; whether it is the A30 wall warning named as cut (pair 3.3) is not decidable from the pairs.

3. file: forge/FACTORY.md | place: 5. Выход из стадии: отказ, обрыв, тупик (bullet «Тупик») | pair: 1.1 | kind: intent
   quote: "отказ после последнего (второго) перезапуска, второй обрыв на том же, второй таймаут тестов на тех же обязательствах, ошибка запуска, исчерпан лимит истории"
   gone: partly -- relaunch word: see place 1; Grep `launch error|ошибка запуска|launch_err|errLaunch|LaunchErr` -i in factory, hits 0; control `free start` -i in factory, hits 48. Not searched: the clause "её число поднимает лимит".
   proposed: question -- as place 1.

4. file: forge/FACTORY.md | place: 5. Выход из стадии: отказ, обрыв, тупик (bullet «Стадии свободного запроса») | pair: 1.1 | kind: intent
   quote: "число возвратов и перезапусков для них — новое и ещё не измерено"
   gone: partly -- as place 1 (relaunch Grep: 0 hits in factory/cmd and factory/tools; one re-hand kept).
   proposed: question -- as place 1.

5. file: forge/FACTORY.md | place: 5. Выход из стадии: отказ, обрыв, тупик (bullet «Незаконченные запросы») | pair: 1.5 | kind: intent
   quote: "в `comparison` и `night` не говорят"
   gone: no -- Grep `night|ночн|comparison|launching|запускающ` -i in factory/tools, hits 33 (18 files); the modes are in code: factory/tools/free/mode.go::modeWords = live, comparison, night; control `free start` -i in factory/tools/free, hits 19.
   proposed: question -- pairs 1.5, question 1: the verdict goes to the owner.

6. file: forge/FACTORY.md | place: 5. Выход из стадии: отказ, обрыв, тупик (bullet «Три режимы») | pair: 1.5 | kind: intent
   quote: "**Три режимы** (таблица ниже) действуют и здесь: `live`, `comparison`, `night`."
   gone: no -- as place 5 (same Grep, same control; mode.go::modeWords).
   proposed: question -- as place 5.

7. file: forge/FACTORY.md | place: Три режимы (table; candidate rows of the table's header, «Кто отвечает», «Куда можно писать») | pair: 1.5 | kind: intent
   quote: "| Кто отвечает на остановке | Человек | Запускающая модель по заранее заготовленным ответам | Запускающая модель, только номером варианта |"
   gone: yes for the launching model -- Grep `launching|запускающ` -i in factory, hits 1 (a comment in factory/tools/host_adapter/adapter.go: "without launching project code"); control `free start` -i in factory, hits 48. The row «Куда можно писать»: its comparison copy is a measuring rule (P8, still true per pairs); its night column is judged under place 5/6.
   proposed: question -- pairs 1.5, question 1.

8. file: forge/FACTORY.md | place: Три режимы (paragraph after the table) | pair: 1.5 | kind: intent
   quote: "Ответ запускающей модели никогда не считается словом человека"
   gone: yes -- as place 7 (no launching model in code).
   proposed: question -- the paragraph cites decision D-58HOU for the night mode; a decision is never the owner's word (kind rule), so the owner's word is still open per pairs 1.5.

9. file: forge/FACTORY.md | place: 6. Запись истории: кто что пишет (diagram node in the subgraph «Пишет только код») | pair: 1.1 (story writer, pair 1.4) | kind: intent
   quote: `c1["запуски"]`
   gone: yes -- Glob `factory/**/{record.py,routes.yaml,stages.yaml,run_stage.py}`: no files (control Glob `factory/tools/free/{mode.go,run.go,next.go}`: 3 files); Grep `routes\.yaml|record\.py|record\.yaml|run_stage` -i in factory, hits 5 in 3 files (factory/RULES.md 1, install_test 2, local/store_test 2); control `free` -i in factory/RULES.md, hits 9.
   proposed: reword -> `c1["ходы стадий, которые ведёт агент"]`

10. file: forge/FACTORY.md | place: 6. Запись истории: кто что пишет (bullet «Журнал прогона») | pair: 1.1 | kind: intent
   quote: "**Журнал прогона** — одна строка на событие (запуск, предупреждение о лимите, обрыв, ожидание стенда)."
   gone: yes for the launch row -- Grep `launch|запуск` -i, non-test, in factory/tools/journal, hits 1 (a comment: an old 1.0.0 launch line is skipped); control `free start` -i in factory/tools/journal, hits 1. The warning clause: see place 2.
   proposed: reword -> "**Журнал прогона** — одна строка на событие (начало шага, предупреждение о лимите, обрыв, ожидание стенда)."

11. file: forge/FACTORY.md | place: 8. Что доступно агенту (bullet «Оранжевая зона») | pair: 1.5 | kind: intent
   quote: "В ночном режиме и сравнении публикации закрыты."
   gone: no -- as place 5.
   proposed: question -- as place 5.

forge/FACTORY.md, §§5-10: 11 places. No place for pairs 1.2, 1.3, 2.1-2.4, 3.1-3.3 in my part (see TRAIL).

CANDIDATES RULED
Rows are numbered as in cand-4.txt (rows 2-28, 27 rows). Rows 2, 3, 4, 5, 7, 9, 10, 11-14, 15, 18, 19, 25 are places 1-11 above.
- forge/FACTORY.md | 5. Выход… | запуске (row 6) | 1 | not a remain -- "в запуске, который и так есть" and "Новых запусков критика для этого нет" claim no code launch.
- forge/FACTORY.md | 5. Выход… | запускаются (row 8) | 1 | not a remain -- gates run on the `next` command, as §2 says.
- forge/FACTORY.md | 6. Запись истории… | heading, запись истории (row 16) | 1 | not a remain -- planned story route in an intent text (pair 1.4).
- forge/FACTORY.md | 6. Запись истории… | record.py, запись истории (row 17) | 1 | not a remain -- planned story route in an intent text (pair 1.4).
- forge/FACTORY.md | 6. Запись истории… | копии (row 20) | 1 | not a remain -- copies of script runs as evidence, not a copy of the project.
- forge/FACTORY.md | 7. Выход… no: 7. Знания проекта | запуске (row 21) | 1 | not a remain -- rerun of onboarding by a new start; no code launch claimed.
- forge/FACTORY.md | 7. Знания проекта | копии (row 22) | 1 | not a remain -- allowed copies as a source before consent; no copy is required.
- forge/FACTORY.md | 7. Знания проекта | копируется (row 23) | 1 | not a remain -- practice is linked, not copied.
- forge/FACTORY.md | 7. Знания проекта | запрет (row 24) | 1 | not a remain -- a tool's refusal of a call, kept by pair 2.4 new text; no hook (Grep `guard_|PreToolUse|hook` -i in factory/tools: hits only in comments and tests).
- forge/FACTORY.md | 8. Что доступно агенту | запрет (row 26) | 1 | not a remain -- the same ban sentence as row 24.
- forge/FACTORY.md | 8. Что доступно агенту | хук (row 27) | 1 | not a remain -- states that no hook is written (pair 2.2 new).
- forge/FACTORY.md | 10. Стенд | запуск (row 28) | 1 | not a remain -- one test run per ready work on a stand: the project's own run (pairs "still true").

STATE LINES (sentences that say what is built or not yet; not judged)
§2 (context, read as the dispatch asked):
- "Код фабрики стадии не запускает."
- "**Хуков у фабрики нет**" (with "Требования работать на отдельной копии проекта нет")
- "У свободного запроса теперь тоже есть стадии, и они в своей таблице данных"
- "Цикл «Подумай → Сделай → Проверь → Улучши» … теперь проходит по стадиям свободного запроса"
- "Флоу сейчас два: `story` … и `onboarding`"
- "Стадии запускает не код."
- "Код флоу истории … лежит на ветке `w/story-flow`, в выпускаемой фабрике его нет (W-748IMT)."
- "Сначала строим свободный запрос … Только после свободного запроса строим флоу истории."
§5:
- "Новых запусков критика для этого нет."
- "… закрытым замечание считает только следующий критик, в запуске, который и так есть"
- "число возвратов и перезапусков для них — новое и ещё не измерено"
- "Жив ли шаг в другом чате, фабрика не знает и так и говорит."
- "Сам код запрос не заканчивает."
- "**Три режимы** … действуют и здесь"
§6:
- "Единого `record.yaml` для свободного запроса нет"
- "Текст полей не обрезается, лимитов на размер документов нет."
§7:
- "пока в хранилище нет отметки знакомства, `free start` отказывает и называет эту дверь"
- "Документы, которые фабрика пишет в репозиторий проекта, — на английском, пока вы прямо не скажете иначе"
§8:
- "В ночном режиме и сравнении публикации закрыты."
- "Настройки среды фабрика не меняет и хуков в них не пишет"
- "Для известной среды профиль поставляется с фабрикой; для незнакомой собирается на месте."
- "Для обычного старта не требуется отдельная машина или перенос проекта в песочницу."

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md; /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md; /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-4.txt; factory/tools/free/mode.go. Bytes: not measured (this role has no shell; no byte count is given).
- forge/FACTORY.md read in parts only: Read offset 33 limit 34 (§2); Read offset 154 limit 146 (§§5-10). Not read: §§1, 3, 4, 11 onward.
- next.go read partly: lines 60-89 (Read).
- searches (Grep, -i unless noted; positive control in brackets):
  - `relaunch|перезапуск|Перезапуск` in factory/cmd: 0 [free start, factory/cmd: 6]; in factory/tools: 0 [free start, factory/tools/free: 19]
  - `run_stage|stage[_ ]runner|launcher|лаунчер` in factory/cmd: 0; in factory/tools: 0 [same controls]
  - `launch` in factory/cmd: 2; in factory/tools: 82 (mostly tests, the stub's launches; non-test lines read in factory/tools/free)
  - `launch error|ошибка запуска|launch_err|errLaunch|LaunchErr` in factory: 0 [free start, factory: 48]
  - `night|ночн|comparison|launching|запускающ` in factory/cmd: 0; in factory/tools: 33 [free start, factory/tools/free: 19]
  - `launching|запускающ|launching model` in factory: 1 (host_adapter/adapter.go, a comment)
  - `warn|предупрежд` in factory/tools: 86 (not used for a verdict)
  - `guard_|PreToolUse|hook` in factory/tools: 8, all in comments and tests (non-test: changes.go, secret_rows)
  - `record\.py|routes\.yaml|stages\.yaml|record\.yaml` in factory/tools: 31 (rows/free_stages.go matches the free table `free-stages.yaml`); `routes\.yaml|record\.py|record\.yaml|run_stage` in factory: 5 in 3 files
  - `exec\.Command|os/exec` non-test in factory: 2 (changes.go, dashboard/end.go)
  - `ceiling` -i in factory/tools/free: 208 (control for the cut-warning Grep)
  - FACTORY.md whole-file Grep for `A28|A22|A30|A1[^0-9]|sha256|mark\.json|evidence\.py|who_acts|--copies|дирижёр|conductor|архив|archive|factory-design|overview|архитектурн|хук|hook`: hits outside §§5-10 only, except the mermaid node id `a1` in §6 and the §8 item on hooks (new, not a remain)
  - No place found for pairs 1.2, 1.3, 2.1-2.4, 3.1-3.3 in §§5-10: the only hook sentence is the new one in §8; no conductor, no description names; no cut-part name.
  - Checked without a candidate row, not a remain: §5 «Потолок» bullet (a cap by time and steps, "дальше / стоп", no launch count; code has factory/tools/free/ceiling.go); §5 G3.C/G4.C/G6.C gate ids (intent, planned story route); §8 «Границы защиты» (prevention wording, names no factory code); §8 «Незнакомая среда» profile (a data row, pair 1.2 new form).
- Analog outside my part, reported only: factory/RULES.md holds `run_stage` once (a today text; no run_stage in code). Not judged.
- Fact for the Architect (question 2 of the pairs): factory/cmd/factory/main.go::commands lists nine commands (version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop), as pair 1.4 says.

Not done
- §§1, 3, 4, 11 onward of forge/FACTORY.md: outside my part, not read. The §5 pointer to the list at the end of §14 was not read.
- Bytes of the sweep files: not measured (no shell).
- The 80 % warning and the launch-limit check rest on Grep of words, not on a run of the binary; no Cyrillic case folding is controlled (both cases were written in the patterns).
- The "её число поднимает лимит" clause (place 3) was not searched in code.
- The `resume --choice …` commands in §5 were not checked against code (not in the pairs).
- No judgment on any verdict: places 1-8 and 11 are questions for the Architect; places 9-10 are rewords proposed only as text.

## Scout 5, task t-11138TFE (model claude-haiku-5-5)

Docs sweep t-11138TFE, scout. Part: forge/FACTORY.md from "## 11. Числа и где они записаны" to the end (sections 11-16), plus context lines 33-66 (section 2). Candidate file cand-5.txt: 22 rows, all ruled.

PLACES
1. file: forge/FACTORY.md | place: "12. Карта репозитория" (paragraph "Код фабрики пишется на Go") | pair: 1.1 (also 1.4) | kind: intent
   quote: "Имена вроде `run_stage.py` или `record.py` в этом документе и в спеке — только имена команд, расширение ничего не значит."
   gone: yes -- `run_stage|record\.py|relaunch|stage runner|launcher` -i, factory/cmd hits 0, factory/tools hits 0; control `free start` -i factory/tools/free hits 19.
   proposed: reword -> "Старые имена файлов (`run_stage.py`, `record.py`) в этом документе — только ссылки на историю; программа одна, с подкомандами."

2. file: forge/FACTORY.md | place: "12. Карта репозитория" (paragraph "Первый запуск на вашем рабочем компьютере") | pair: 1.2 | kind: intent
   quote: "если защита системы программу заблокирует — один вопрос вам и агентский путь (ваш ответ «Начать, проверить позже», W-394JGZ)."
   gone: yes -- `агентск|agent path|agent-led|fallback|запасн` -i, factory/cmd hits 0; factory/tools hits 18 in 9 files, none an agent-led path (code "fallback" = part_results_fallback, brief.go:326); the same pattern hits 18 so the search works.
   proposed: reword -> "если защита системы программу заблокирует — один вопрос вам, и стадии ведёт агент в чате (ваш ответ «Начать, проверить позже», W-394JGZ)."
   (Not a candidate row: the cand file's "запуск" pattern misses the word "агентский".)

3. file: forge/FACTORY.md | place: "15. Критерии успеха" → "Как доказываем успех фабрики" (item 10) | pair: 2.1 | kind: intent
   quote: "фабрика добавляет вокруг агента (стадий, ворот, записи истории, хуков)"
   gone: yes -- `hook|хук` -i, factory/cmd hits 1 (project_test.go:231, a usage test: "hook" as unknown subcommand); factory/tools hits 8 in 4 files, all comments or asserts that no hook is printed (changes.go:48; host_adapter/adapter_test.go:166); control `free start` -i factory/tools/free hits 19.
   proposed: reword -> "фабрика добавляет вокруг агента (стадий, ворот, записи истории, проверки выхода)"

4. file: forge/FACTORY.md | place: "15. Критерии успеха" → "Как доказываем успех фабрики" (item 11) | pair: 2.1 | kind: intent
   quote: "Случаи, в которых человек вынужден разбираться со сбоем самой фабрики (её стадий, инструментов, хуков), учитываем как дефекты фабрики."
   gone: yes -- same search as place 3 (cmd 1 test hit, tools comments only); control `free start` -i factory/tools/free hits 19.
   proposed: reword -> "Случаи, в которых человек вынужден разбираться со сбоем самой фабрики (её стадий и инструментов), учитываем как дефекты фабрики."

5. file: forge/FACTORY.md | place: "15. Критерии успеха" → "Как доказываем успех фабрики" (item 11) | pair: 1.1 | kind: intent
   quote: "Ворота, передача контекста между стадиями или дополнительный запуск должны показать, какой существенный риск они поймали или какую работу сэкономили."
   gone: partly -- `exec\.Command|os/exec` -i factory/tools/free hits 6, all in *_test.go (ask_test, run_test, stub_test), none in run.go; `launch` -i factory/tools/free non-test: next.go:184 ("n the launch count") and run.go:590 count briefs, no process start; control `free start` -i factory/tools/free hits 19.
   proposed: question -- "дополнительный запуск" may mean a stage launched by code (1.1) or one more subagent brief (the code counts briefs as launches); the pairs do not decide which.

6. file: forge/FACTORY.md | place: "14. Сверка спеки с этим документом" → "Решено по рекомендации и подтверждено вами" (item 5) | pair: 1.5 | kind: intent
   quote: "Ночью на остановках отвечает запускающая модель, и её ответ никогда не считается вашим словом: он не поднимает лимит, не пишет в знания проекта и не открывает новое место для записи"
   gone: no -- `запускающ|ночн|night` -i (combined pattern), factory/cmd hits 0, factory/tools hits 18 in 13 files, incl. free/mode.go:15 (modeWords "live", "comparison", "night") and free/run.go:676-677 (night stops or waits at a ceiling); control `free start` -i factory/tools/free hits 19.
   proposed: question -- pair 1.5 says "question to the owner": the three modes exist in code; whether the night answer by a launching model survives D-89IMT is not decided by the pairs. Item is a decision summary (D-58HOU), not the owner's word.

7. file: forge/FACTORY.md | place: "16. Что проверить до начала кода" → "Управляемая автономность" (paragraph "Что сравниваем") | pair: 1.1 (criterion counted in launches) | kind: intent
   quote: "В свежих повторах сравниваем значимые находки, ложные выводы, открытые риски, время, токены, число запусков и вопросы человеку."
   gone: partly -- count of briefs as "launch" exists (next.go:184; run.go:590); no process launch in non-test code (`exec\.Command|os/exec` -i factory/tools/free: only *_test.go); control `free start` -i factory/tools/free hits 19.
   proposed: reword -> "В свежих повторах сравниваем значимые находки, ложные выводы, открытые риски, время, токены, число вызовов субагентов и вопросы человеку."

8. file: forge/FACTORY.md | place: "16. Что проверить до начала кода" (table row "Свобода агента") | pair: 3.1 | kind: intent
   quote: "проход ворот по слову человека без потери сведений о пробеле"
   gone: no check -- `skip_gate|pass_gate|waive|gate_pass|override_gate` -i factory/tools/free hits 0; control `free start` -i factory/tools/free hits 19; the grep does not settle whether an explicit answer is meant.
   proposed: question -- pair 3.1 says "Free words never pass a gate or a ban"; section 15 item 7 says an explicit decision can pass a gate; the row does not say which kind of "слово" is meant.

9. file: forge/FACTORY.md | place: "15. Критерии успеха" → "Как доказываем успех фабрики" (item 10) | pair: 3.2 | kind: intent
   quote: "[Идея и определение успеха в плане](archive/20261125-forge2-light-factory-plan.md#идея-и-определение-успеха)"
   gone: no -- the link target exists (Glob forge/archive/*light-factory-plan* hits 1); it is a live link to the archived plan for the definition of success.
   proposed: question -- it sends the reader to the archive for a definition that reads like a rule; pair 3.2 says a pointer to the archive is a remain only for a rule or current fact, and history otherwise. Architect decides.

CANDIDATES RULED
forge/FACTORY.md | 11. Числа и где они записаны | stages.yaml | 4 rows (cand rows 2-5) | not a remain -- values sit in free-stages.yaml, or on branch w/story-flow (consistent with 1.4); no launch counted.
forge/FACTORY.md | 11. Числа и где они записаны | запуска | 1 row (cand row 6) | not a remain -- says no launch limit; the agent hands stages (state line).
forge/FACTORY.md | 12. Карта репозитория | hooks | 1 row (cand row 7) | not a remain -- forge's own tools/hooks folder, not the product.
forge/FACTORY.md | 12. Карта репозитория | run_stage, record.py | 2 rows (cand rows 8-9) | place 1.
forge/FACTORY.md | 14. ... → "Решено по рекомендации" | запускающая, ночного | 1 row (cand row 10) | place 6.
forge/FACTORY.md | 15. ... → "Что позволяет агенту довести работу до результата" | запуск | 1 row (cand row 11) | not a remain -- caps stop the run and keep the record; no count of launches.
forge/FACTORY.md | 15. ... → "Как доказываем успех фабрики" | запуски | 1 row (cand row 12) | not a remain -- "запуски на чистой и дефектных версиях" are the project's own test runs.
forge/FACTORY.md | 15. ... → "Как доказываем успех фабрики" | записи истории | 1 row (cand row 13) | not a remain -- story record of the planned story route (intent); the hook clause is place 3.
forge/FACTORY.md | 15. ... → "Как доказываем успех фабрики" | хуков | 1 row (cand row 14) | place 3.
forge/FACTORY.md | 15. ... → "Как доказываем успех фабрики" | запуск | 1 row (cand row 15) | place 5.
forge/FACTORY.md | 15. ... → "Как доказываем успех фабрики" | хуков | 1 row (cand row 16) | place 4.
forge/FACTORY.md | 16. ... | запуска (phase 7a row) | 1 row (cand row 17) | not a remain -- first free request run on a project; the request is started by command (1.3).
forge/FACTORY.md | 16. ... | запуска (Четыре запроса) | 1 row (cand row 18) | not a remain -- regression run is the project's own test run (still true).
forge/FACTORY.md | 16. ... | запуск (Вид «По агентам») | 1 row (cand row 19) | not a remain -- still-true clause: factory/tools/dashboard/factory.go counts subagent sessions (`Agent == "subagent"`, line 271).
forge/FACTORY.md | 16. ... | запускает (Воспроизведение) | 1 row (cand row 20) | not a remain -- a person runs the steps by hand.
forge/FACTORY.md | 16. ... | запуски (Стратегия) | 1 row (cand row 21) | not a remain -- scheduled runs of the project's CI (still true).
forge/FACTORY.md | 16. ... | запуска, перезапуска (Управляемая автономность) | 1 row (cand row 22) | not a remain -- "перезапуска" is a restart test on the saved record; "запуска" matches inside it; no code relaunch stated.
forge/FACTORY.md | 16. ... | запусков (Что сравниваем) | 1 row (cand row 23) | place 7.

STATE LINES (listed, not judged)
- §11 after the table: "Строки, где назван каркас спеки или карточка, ещё не построены: значения — из спеки."
- §11 table row: "`stages.yaml` на ветке `w/story-flow`" (the value lives on that branch).
- §12 mermaid: "factory/ — сама фабрика (строится)"; "ЖИВОЕ: ..." labels for forge documents.
- §12 paragraph: "Готовые программы для поддерживаемых систем лежат в репозитории"; "Они не подписаны".
- §13: "Что строится, в каком порядке и в каком оно состоянии — записано в одном месте: в списке работ"; "Скрипт ручного прохода остаётся как регрессионная проверка"; "Когда строится то и другое — в списке работ."
- §14: "Все восемь исправлены в спеке в тот же день"; "подтвердили все пять (W-484PKP)".
- §15: "Код фабрики начинается после этой приёмки"; "перенесены ... (`factory-design.md`, теперь в архиве)".
- §16: "Карточка онбординга (C4-12) согласована вами 10.12.2026"; "закрыто 10.12.2026 вашим словом (W-487PKP): все сценарии 27–28 ноября пройдены вручную"; "живые проверки каждого остаются за своими фазами".
- Context §2 (lines 33-66): "Хуков у фабрики нет"; "Флоу сейчас два"; "Стадии запускает не код"; "Код флоу истории ... в выпускаемой фабрике его нет (W-748IMT)"; "Сначала строим свободный запрос."

Not a place, checked without candidate word: §12 mermaid node "data/ — строки данных: стадии, маршруты, ворота, вопросы": factory/data has no routes.yaml or stages.yaml (`routes\.yaml|stages\.yaml|free-stages\.yaml` -i, factory/data hits 0; control `free-stages|free_onboard|onboarding_version` -i hits 5); node is marked строится: state, not an old statement. §15 intro "factory-design.md, теперь в архиве": history pointer, keep (3.2). Pair 3.3 names (who_acts, --copies, sha256, mark.json, evidence.py, link: unresolved, A28/A30/A22/A1 parts) found nowhere in my part; card references "карточки A1, A2" (§14 item 5) are card ids, not the cut parts (`...` -i forge/FACTORY.md; control `карточ` hits 33).

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md (whole, default read), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (whole), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-5.txt (whole, 22 rows), forge/FACTORY.md lines 33-66 (context) and 300-430 (my part, to end). Bytes: not measured -- this role has no byte-count tool; Read gives no size.
- searches (Grep -i unless noted, positive control noted per search):
  - `run_stage|record\.py|relaunch|stage runner|launcher` in factory/cmd: 0; in factory/tools: 0; control `free start` in factory/tools/free: 19.
  - `запускающ|ночн|night` in factory/cmd: 0; in factory/tools: 18 in 13 files; control `free start`: 19.
  - `hook|хук` in factory/cmd: 1; in factory/tools: 8 in 4 files; cmd/project_test.go:231 read.
  - `launch|запуск` in factory/tools: 82 in 23 files; in factory/cmd: 2 (test files).
  - `exec\.Command|os/exec` in factory/tools/free: 6 in 3 test files; run.go alone: 0 (case-sensitive not used).
  - `launched` in factory/tools/free: 6 (next_test.go, run_test.go).
  - `subagent|по агентам|агент` in factory/tools/dashboard/factory.go: hits at lines 39, 267-271 read.
  - `routes\.yaml|stages\.yaml|free-stages\.yaml` in factory/data: 0; control `free-stages|free_onboard|onboarding_version`: 5.
  - `маршрут|route` in factory/data: 3 in 2 files (not read).
  - `агентск|agent path|agent-led|fallback|запасн` in factory/cmd: 0; in factory/tools: 18 in 9 files (control, read brief.go:314-326).
  - `skip_gate|pass_gate|waive|gate_pass|override_gate` in factory/tools/free: 0; control `free start`: 19.
  - `дирижёр|дирижер|conductor|who_acts|--copies|sha256|mark\.json|evidence\.py|link: unresolved|factory-design|forge2-light-factory-plan|A28|A30|A22|A1[ ,.)]` in forge/FACTORY.md: hits at lines 368, 372, 395 and one omitted line 124 (outside my part); control `карточ`: 33.
  - Glob `forge/archive/*light-factory-plan*`: 1 hit.

Not done
- Outside my part, not read: forge/FACTORY.md lines 1-32 and 67-299 (other scouts' parts). Line 124 (omitted in the search output) not read by me: it matched the 3.1/3.3 pattern and may hold a place for another scout.
- Bytes of the given files not measured (no byte tool in this role).
- factory/tools/free code only checked by grep lines, not read whole; factory/data/craft-pages.yaml and assignments.yaml `маршрут` hits not read.
- Not judged: the merits of questions 5, 6, 8, 9 (left as questions for the Architect or owner, per scout rules).
- Memory: not used for this task; no memory facts in this report.

## Scout 6, task t-11139TFE (model claude-haiku-5-5)

PLACES
Sweep file: /home/user/Forge2-for-QAFactory/factory/RULES.md, read whole (108 lines). Pairs file, scout-form and cand-6 read whole first. Kind for every place: today (RULES.md is a today text per scout-form). Pairs 1.2, 2.2, 2.3, 2.4, 3.1 and 3.3 have no place in this file (see TRAIL). Pair 1.4 gate ids G1..G6 do not occur in the file.

1. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Refusals and doors | pair: 1.1 | kind: today
   quote: "routine commands are run by code, triggered by a stage transition or by a question appearing (P3)"
   gone: yes -- Grep `run_stage|relaunch|conductor|launching model|stage runner|launch card|launch profile|launch grant|launch limit|standard launch|test launch|autopilot` -i in factory *.go,*.yaml,*.json,*.py, hits 0; control `free next` same call shape, hits 22. Code writes a `stage_start` row when a brief is handed (factory/tools/free/next.go, runner.hand), but no code starts a stage.
   proposed: reword -> "routine commands are run by the agent through the factory's commands, at a stage's end or when a question appears (P3)"

2. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Refusals and doors | pair: 1.1 | kind: today
   quote: "and `run_stage.py` executes the chosen one with existing commands"
   gone: yes -- Grep `run_stage` -i in factory *.go,*.yaml,*.json,*.py, hits 0; control `free next` same shape, hits 22. No .py file under factory/ matches the glob.
   proposed: reword -> "and the agent executes the chosen one with the factory's existing commands" (the `retry` answer itself exists: factory/tools/free/next.go, the `resumed` choice "retry")

3. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Refusals and doors | pair: 1.1 | kind: today
   quote: "its last allowed relaunch for the same debts says so (meet them, name a reason, or ask the person what blocks)"
   gone: yes -- Grep `relaunch` -i (same call as place 1), hits 0; control `free next` hits 22. Nearest code term: runner.hand in factory/tools/free/next.go, "the brief for a fresh subagent".
   proposed: reword -> "its last allowed hand-over of the same debts says so (meet them, name a reason, or ask the person what blocks)"

4. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Refusals and doors | pair: 1.5 | kind: today
   quote: "at the story cap the current run finishes, no new one starts, they are asked to raise the cap or to stop, never `retry`"
   gone: partly -- Grep `story cap|story flow|story route` -i in factory *.go,*.yaml,*.json,*.py, hits 0 in code (control `free next`, hits 22). A cap exists under the word "ceiling": factory/tools/free/ceiling.go; the comment at factory/tools/free/run.go (the ceiling rule above the stop) says "A ceiling stops in comparison alone: in night, or a mode nobody named, its question waits" and "live: a priced `dead_end` question".
   proposed: question -- pair 1.5 leaves the cap and modes to the Architect; the code's ceiling behaviour differs from this sentence (stop in comparison only, a priced question in live).

5. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Refusals and doors | pair: 1.5 | kind: today
   quote: "at a dead end in comparison or night: stopped, named -- no question"
   gone: no -- Grep `night` -i in factory/tools/free *.go: factory/tools/free/mode.go:15 `var modeWords = []string{"live", "comparison", "night"}`; run.go comment names "comparison, night: `stopped`". Control: the same Grep call on mode.go returns line 15 (positive).
   proposed: question -- pair 1.5 says D-89IMT does not name the modes; the code keeps live, comparison and night. Verdict belongs to the Architect (pairs Question 1).

6. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Refusals and doors | pair: 1.5 | kind: today
   quote: "(a ceiling stop in night keeps its question and waits for the person's word)"
   gone: no -- same grep as place 5; factory/tools/free/run.go comment: "in night, or a mode nobody named, its question waits, so no work is lost".
   proposed: question -- as place 5.

7. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Contracts between code and roles | pair: 2.1 | kind: today
   quote: "What the rules say a party may do, the guard permits: for each permission stated in a reference, a test exercises the guard on that exact path."
   gone: yes -- Grep `\bguard\w*|\bhook\w*|PreToolUse|\bwebhook` -i in factory *.go,*.yaml,*.json,*.py: hits are comments or test assertions only; factory/tools/host_adapter/adapter_test.go:169-170 asserts `run(t, s, "guard", ...)` must fail ("guard must not be available"), and :166 asserts "PreToolUse" is absent. Control: the same Grep in content mode returns hits in 20+ files (e.g., factory/tools/free/free.go:123, a lock comment), and `refusal` -i in factory/tools/local *.go returns 14 hits in 8 files.
   proposed: remove (a dead mention) -- no role guard exists for the test to exercise.

8. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Measurement and money | pair: 2.1 | kind: today
   quote: "a turn is friction when our code returns a traceback, a hook refusal, an argument-shape error or a validator refusal of our own artifact"
   gone: yes -- Grep `hook` -i in factory *.go,*.yaml,*.json,*.py: hits only in comments (factory/tools/changes/changes.go:48; factory/tools/secret_rows/secret_rows.go:58,65,162,163,172) and factory/cmd/factory/project_test.go:231. Control: `refusal` count in factory/tools/local *.go, 14 hits.
   proposed: reword -> "a turn is friction when our code returns a traceback, a refusal of a tool call, an argument-shape error or a validator refusal of our own artifact"

9. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Writing factory code | pair: 1.1 | kind: today
   quote: "charter, injection, packet, launch card, brief with its side files, form"
   gone: yes -- Grep `launch card` -i in factory code, hits 0 (same call as place 1); control `free next` hits 22.
   proposed: remove (a dead mention) "launch card" from the list: reword -> "(charter, injection, packet, brief with its side files, form)". charter, injection and packet are not in any pair and were not judged.

10. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Writing factory code | pair: 1.3 | kind: today
   quote: "A missing route row leaves the agent-led path of the chosen flow (the same stages and checks, led by the agent), never a free request; a request in chat is a free request."
   gone: partly -- Grep `routes\.yaml|route row|stages\.yaml` -i in factory *.go,*.yaml,*.json,*.py, hits 0 (control in the same call: `free-stages\.yaml` lines in factory/tools/rows/free_stages.go). Code keeps "route" for the request plan: factory/tools/free/gates.go (Plan.Route, routeSets over free-stages rows, route_doubt).
   proposed: question -- the pairs name no fallback for a missing route; 1.3 names the free request as the main mode and a flow only on a match.

11. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Delivery and reporting | pair: 1.4 | kind: today
   quote: "a bug row in the story record, written out in the project's bug form when the project keeps one"
   gone: yes -- Grep `story record|story's folder|story folder|story/|record\.py` -i in factory *.go,*.yaml,*.json, hits 0 in code; the request's own folder is `free/<id>/` (factory/tools/free/record.go, type Record comment). Control: the same grep call also returns the "bug file" lines of factory/tools/dashboard/testing_test.go:151,159 (positive).
   proposed: reword -> "a bug row in the request's record, in its folder `free/<id>/`, written out in the project's bug form when the project keeps one"

12. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Delivery and reporting | pair: 1.4 | kind: today
   quote: "a bug file stays in the factory's default place under the story's folder, which only the person changes (W-572PGG)"
   gone: yes -- same grep as place 11 (`story's folder`, `story folder`, `story/`: 0 in code). The bug file of a request sits under `.light-factory/free/<id>/` (factory/tools/dashboard/testing_test.go:159, fixture "file":".light-factory/free/"+reqA+"/evidence.md").
   proposed: reword -> "a bug file stays in the factory's default place under the request's folder (`.light-factory/free/<id>/`), which only the person changes (W-572PGG)"

13. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Refusals and doors (line on the report) | pair: 1.3 | kind: today
   quote: "where it changes the story's result, the report states that effect in the story's terms"
   gone: partly -- Grep `\bstory\b` -i in factory *.go,*.yaml,*.json,*.py: no story-flow code; the word survives as a field and ticket name: factory/tools/collect/collect.go:40 (`Story *string json:"story"`) and :333 (storyForFile, passed to journal.ResolveTicket). Not a pair word.
   proposed: question -- the pairs do not name "the story" as the request's unit; the Architect decides whether this word left with pair 1.3.

14. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Text shown to a person | pair: 1.3 | kind: today
   quote: "it uses the story's words"
   gone: partly -- same grep as place 13.
   proposed: question -- as place 13.

15. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Measurement and money | pair: 1.3 | kind: today
   quote: "A story's spend is the sessions its own journal names"
   gone: partly -- same grep as place 13.
   proposed: question -- as place 13.

16. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Continuity between stages | pair: 1.4 | kind: today
   quote: "The current route produces the requirement register in `sources` at stage 1."
   gone: yes -- Grep `requirement register|requirement_register` -i in factory/tools *.go, *.yaml, *.json: no such line (the combined grep `\bsources\b|stage 1\b|register` returns 55 hits in factory/tools *.go, none of them the phrase); control `free next` hits 22.
   proposed: question -- the pairs name the six story stages and not a stage-1 register; the Architect decides whether this step is in the free request.

17. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: Minimal code | pair: 1.4 | kind: today
   quote: "Build the story flow after the free request (W-550CZK)."
   gone: yes -- `story flow` in factory code occurs only in comments about branch w/story-flow: factory/tools/free/mode.go:13, factory/cmd/factory/verbs_test.go:158, factory/tools/host_adapter/profile_check_test.go:19. No routes.yaml, stages.yaml or record.py.
   proposed: open: L-579IMT -- pair 1.4 says the story route returns under that work; the pairs' Question 2 says this draft leaves route pages to it.

18. file: /home/user/Forge2-for-QAFactory/factory/RULES.md | place: lead paragraph before the first heading (the restore note) | pair: 3.2 | kind: today
   quote: "the rules behind `docs/FACTORY_RULES_INDEX.md` (full text `ai-packages/qa-factory/design/factory-rules.md`, ids FR-n) and `docs/ARCHITECTURE_INDEX.md` (full text `ai-packages/qa-factory/design/architecture.md`, ids AR-n)"
   gone: yes -- Glob `{ai-packages/qa-factory/design/*.md,docs/ARCHITECTURE_INDEX.md,docs/FACTORY_RULES_INDEX.md}` in the repository: No files found; control Glob `factory/*.md`: factory/RULES.md and factory/START.md.
   proposed: history, keep -- a provenance note of the restore from the old forge; the files it names are not in this repository, so it is a dead pointer, not a live rule source in this file.

Pairs with no place in factory/RULES.md (checked by reading the file whole and by the searches in TRAIL): 1.2 (no "profile", "fallback"; "agent-led" in line of Writing factory code states the one road, true today), 2.2 (no `host_adapter register`), 2.3 (no "approved copy"; "a copy" lines are the comparison run and the validator's projection copy), 2.4 (no move-time refusal wording), 3.1 (no "conductor" or "дирижёр"; grep 0 in file and code, control `free next` 22), 3.2 except place 18 (no "overview", "factory-design", "architecture report"), 3.3 (no "who_acts", "--copies", "evidence.py", "mark.json", "A28", "A30", "A22", "A1"; grep 0 in file and code).

CANDIDATES RULED
(rows of places, rule for each row: places 1 to 6 for the launch row of line "Refusals and doors"; place 7 for guard; place 8 for hook; place 9 for launch in "Writing factory code"; places 11 and 12 for story record; place 16 for register.)
factory/RULES.md | Refusals and doors | ban | 1 row | not a remain -- rule that a ban holds with its door; no move-time refusal is stated.
factory/RULES.md | Delivery and reporting | receipt | 1 row | not a remain -- "not a receipt" is a delivery term; no proof or hook receipt.
factory/RULES.md | Delivery and reporting | copy | 1 row | not a remain -- comparison run on a copy, pairs "still true" (P8).
factory/RULES.md | Writing factory code | copy | 1 row | not a remain -- the validator's projection copy, not the approved copy.
factory/RULES.md | Universality across projects | ban | 1 row | not a remain -- generic "a ban" in the otherwise rule.
factory/RULES.md | Universality across projects | registry | 3 rows | not a remain -- answer registry and config defaults; no pair word.
factory/RULES.md | Continuity between stages | guard | 1 row | not a remain -- a data row's guard (never-empty row), not a role guard.
factory/RULES.md | Continuity between stages | register | 1 row | not a remain -- S2 requirement register; no pair word.
factory/RULES.md | Continuity between stages | registry | 1 row | not a remain -- gate policy kept in data; no pair word.

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/factory/RULES.md (108 lines), /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (39 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-6.txt (18 lines). Bytes: not measured -- this role has no shell; Read, Grep and Glob give no byte count.
- Glob: factory/**/*.{go,yaml,json,md}; factory/*.md; {ai-packages/qa-factory/design/*.md, docs/ARCHITECTURE_INDEX.md, docs/FACTORY_RULES_INDEX.md}.
- Grep in factory/RULES.md: `run_stage|relaunch|stage runner|launcher|launch card|launch profile|conductor|guard_|PreToolUse|routes\.yaml|stages\.yaml|record\.py|story record|host_adapter register`; `hook|guard|story|launch|relaunch|route|conductor|overview|architecture|factory-design|who_acts|--copies|evidence\.py|mark\.json|approved copy|gate|G[1-6]\b` (count 24); `conductor|дириж|who_acts|--copies|evidence\.py|mark\.json|overview|factory-design|architecture|launching|profile|fallback|hook|A28|A30|A22|A1` (hits lines 3, 8, 61); `\bG[1-6]\b|six stages|stage 1\b|\bstages\b` (lines 75, 85, 96, 97, 106); `[Ss]tory` not run in the file.
- Grep in factory/ with glob *.{go,yaml,json,py}: `run_stage|stage runner|relaunch|launch card|launch profile|launch grant|test launch|launch limit|standard launch|autopilot|conductor|launching model|night` (count 18 in dashboard and free; 0 for the run_stage/relaunch set); `free next` (count 22, control); `guard|hook|PreToolUse|receipt|proof`; `routes\.yaml|stages\.yaml|record\.py|story record|story cap|story flow|story route|TestNextReturnsOnceThenDeadEndsDebtsAndDrops|TestStopAtEveryState|TestShippedVerbsAreNamed` (hits: comments and test names only; the three test names exist at free/next_test.go:180, free/run_test.go:803, cmd/factory/verbs_test.go:151); `\bstory\b|\bstories\b|\broute\w*|\bstage_start_load\b|\bfree_stages\b`; `\bdead_end\b|\bfree-stages\.yaml\b` (count); `\blaunch\w*|night` content -o (launch in dashboard, data rates.yaml "launched" = a model's release date, free/next.go:78 a comment); `\bhook\w*|\bguard\w*|PreToolUse|\bwebhook` content -o; `go_on_without|launch card|route row|story record|routes\.yaml|record\.py` count (code 0, RULES 4, craft 8); `conductor|who_acts|--copies|evidence\.py|mark\.json|dirig` (count 0).
- Grep in factory/tools/free: `night|no new|finish|go_on_without|route row` (free.go:150, mode.go:15, run.go:676-677); `route|story` in gates.go; `story` in ask.go, collect/collect.go, changes_test.go; `free next|free said|free start` (count 45); `story's|story/|storyDir|story folder|story record|bug row|bug file|requirement register|requirement_register|sources:` in factory *.{go,yaml,json} (control: bug file lines of dashboard/testing_test.go).
- Grep in factory/tools/host_adapter/adapter_test.go, changes/changes.go, local/store.go, free/feed.go, free/free.go: `hook|PreToolUse|guard`; `refusal` count in factory/tools/local *.go (14, control).
- Read: /home/user/Forge2-for-QAFactory/factory/tools/free/record.go (lines 1-30).
- Not read or not decided: bytes of all four files (no shell); the bodies of Go tests (names and assertions only); files outside the sweep were only counted, not judged: factory/START.md (story/route/register: 3 hits), factory/craft/*.md (story record / route row / launch card / go_on_without union: 8 hits), factory/data/craft-pages.yaml (story: 7 hits), factory/tools/secret_rows/secret_rows.go comments that name a hook.

Not done
- Byte counts (no shell in this role).
- Verdicts for places 4, 5, 6 (pair 1.5) and 10, 13, 14, 15, 16 are questions for the Architect; no merits were judged.
- `go_on_without` in the dead-end options of factory/RULES.md (place-line "Refusals and doors", the question options): 0 hits in factory code; no pair word names it, so it is not a place here. Flag for the Architect if the pair list should grow.
- `factory collect words` and `collect/findings`, `factory_findings`, `charter`, `injection`, `packet`: not in any pair, not checked.
- Memory: nothing read or used.

## Scout 7, task t-11140TFE (model claude-haiku-5-5)

PLACES
1. file: /home/user/Forge2-for-QAFactory/forge/COORDINATOR.md | place: Measuring runs (rule "The factory is run in the target project") | pair: 2.4 | kind: today (a present-tense rule about the factory's runs; the pairs file names no kind for forge rule files, so the kind is set by the sentence's tense; a question for the Architect)
   quote: "The factory is run in the target project (now the MyBooks stand), never in this repository, and only by this repository's `factory/`: hooks and scripts of one generation. A comparison run leaves no traces in the project."
   gone: yes -- Grep -i "hook" in /home/user/Forge2-for-QAFactory/factory/tools, count 8 in 4 files, none is a hook installer (comments name a forge hook or git's hook; one test asserts "PreToolUse" and "hooks:" are absent from the adapter's output); Grep -i "hook" in factory/cmd, count 1, a usage test of an unknown word. Positive control: Grep -i "profile" in factory/tools/host_adapter/adapter.go, count 50; the same Grep for "hook" in that file, count 0.
   proposed: open: rule lines of the Architect -- text: "The factory is run in the target project (now the MyBooks stand), never in this repository, and only by this repository's `factory/`. A comparison run leaves no traces in the project." (drops "hooks and scripts of one generation"; whether a same-generation rule stays is the Architect's question)

2. file: /home/user/Forge2-for-QAFactory/forge/COORDINATOR.md | place: Measuring runs (rule "The factory's hooks are not wired") | pair: 2.4 | kind: today (same caveat as 1)
   quote: "The factory's hooks are not wired into this repository's settings (they guard roles and hinder development); in target projects they are on."
   gone: yes -- Grep -i "hook" in factory/tools/host_adapter/adapter.go, count 0; in the whole factory/ outside _test.go files the hits are two text lines (factory/START.md: "remove an old hook line", true per pair 2.2; factory/RULES.md: "a hook refusal" as a friction example, not swept). Positive control: Grep -i "profile" in factory/tools/host_adapter/adapter.go, count 50.
   proposed: open: rule lines of the Architect -- text: "The forge's hooks (under `forge/hooks/`) are not wired into this repository's settings (they guard roles and hinder development). The factory installs no hook in target projects; the harness's own permissions guard its roles."

3. file: /home/user/Forge2-for-QAFactory/forge/COORDINATOR.md | place: Measuring runs (rule "A measuring run or a pilot story between releases") | pair: 1.4 | kind: today
   quote: "A measuring run or a pilot story between releases starts on a fresh package: before its first story step `python -B forge/tools/factory_build.py package <its card's package folder>` is run in the run's tree"
   gone: yes -- Grep -i "story" in factory/cmd, non-test files: 0 hits; in _test.go files 10 hits (one comment says the story flow's code lies on branch w/story-flow, W-748IMT). Grep -i "story|launch" in factory/tools/free excludes nothing; control Grep -i "free start" in factory/tools/free, count 19 (the free route is present). The factory_build.py tool is a forge tool, not checked further.
   proposed: question -- whether a measuring run keeps a story step at all, or runs on the free request (`factory free start`) while the story route is on L-579IMT. Text if the free request is meant: "A measuring run between releases starts on a fresh package: before its first free request `python -B forge/tools/factory_build.py package <its card's package folder>` is run in the run's tree". Open: rule lines of the Architect.

4. file: /home/user/Forge2-for-QAFactory/forge/COORDINATOR.md | place: Release (rule "A release copy equals the package") | pair: 1.1 (and 1.4) | kind: today
   quote: "no package update while a story's launch runs (`factory install` refuses it, C4-14; between launches a story continues on the new package, factory/RULES.md Universality across projects)"
   gone: yes -- the launch is gone: Grep -i "exec\.Command|os/exec|StartProcess" in factory (non-test), hits in 2 files only: changes.go (git) and dashboard end.go (its own exe); positive control, same pattern in factory with tests, count 15 in 7 files. The refusal is not in code: Grep -i "launch" in factory/tools/install, 0 hits; control Grep -i "install" in factory/tools/install, 58 hits; Grep -i "story|refus|running|busy|in progress" in install.go names no story run. Only a card id C4-14 remains in install file headers.
   proposed: open: rule lines of the Architect -- text: "A release copy equals the package with deletions mirrored; the release fingerprint is checked last; publication only on the owner's word." (the install refusal clause has no code; whether an update should be refused during a free request is a fork for the Architect)

5. file: /home/user/Forge2-for-QAFactory/.claude/agents/builder.md | place: Builder (rule "A builder changing `factory/` writes in its report the card's nonblank code lines") | pair: 2.1 | kind: today (a command a builder runs now)
   quote: "git diff -U0 <the branch it was cut from>...HEAD -- 'factory/tools/*.go' 'factory/hooks/*.go' 'factory/cmd/*.go' ':!*_test.go'"
   gone: yes -- Glob "factory/**/*hook*" under the repo root: No files found (no factory/hooks folder or hook-named file). Positive control: Glob "factory/**/*free*.go", 4 files.
   proposed: open: rule lines of the Architect -- text: the same command with `'factory/hooks/*.go'` removed (the glob names no path; it is harmless but states a hooks folder that is not there).

CANDIDATES RULED
Trail rows are grouped; word counts are rows of cand-7.txt. The word "hook" and "launch" etc. in forge texts are about the forge (its hooks, its launches of workers, dispatch, journal, exams), not the factory: not a remain.
forge/COORDINATOR.md | header | hook | 1 row | not a remain -- forge session start hook prints the Dispatch form.
forge/COORDINATOR.md | Tiers and roles | launch, relaunch | 1 row | not a remain -- forge worker relaunch on model mismatch.
forge/COORDINATOR.md | Delegation and roles | launched, launching, runner | 3 rows | not a remain -- forge dispatch label and deterministic scripts.
forge/COORDINATOR.md | Parallel writers | launch | 1 row | not a remain -- forge builder slots.
forge/COORDINATOR.md | Owner's words and questions | night, register, registry, copies | 4 rows | not a remain -- forge session at night, forge register, registry, markdown link paths.
forge/COORDINATOR.md | Journal, sessions and retro | launch, hook, posttooluse | 6 rows | not a remain -- forge PostToolUse hook and journal writes.
forge/COORDINATOR.md | Measuring runs | hooks, guard, hooks | 2 rows | PLACES 1 and 2.
forge/COORDINATOR.md | Cost of a mechanism and carry verdicts | hook, registry, registered, copy | 4 rows | not a remain -- forge mechanism rules and carry ledger.
forge/COORDINATOR.md | Release | launch, launches, copy | 2 rows | PLACE 4 (same line).
forge/COORDINATOR.md | Dispatch form | launch, launching, hook | 2 rows | not a remain -- forge dispatch headers and hook refusals.
CLAUDE.md | header | hooks | 1 row | not a remain -- forge rule-origin legend.
CLAUDE.md | Worker duties | hook, hooks, launch, registry, copy | 9 rows | not a remain -- forge session hooks, worker launches, registry status, mutate_once byte copy; the factory design link (see no-candidate notes).
.claude/agents/builder.md | Builder | hook, hookspath, launch, copy, orchestrator | 6 rows | not a remain -- forge mechanisms, git hooks, decomposable launch, live-project read-only copy in temp (not a condition of factory work), the Lead as orchestrator.
.claude/agents/builder.md | Builder | hooks | 1 row | PLACE 5.
.claude/agents/critic.md | Critic | guards, hooks, runner, copy, registry, launches | 7 rows | not a remain -- forge/hooks/foreign_write.py, forge runners, hand copies, forge registries.
.claude/agents/critic.md | Test review (Q5) | receipt, receipts, guards | 3 rows | not a remain -- forge test rows and receipts.
.claude/agents/critic.md | Mechanical layer and probe | guard, runner, copy | 4 rows | not a remain -- forge probe runner and selftests.
.claude/agents/critic.md | Final message | hook | 1 row | not a remain -- forge resubmission after a hook block.
.claude/agents/designer.md | Draft form | guarded, guards | 1 row | not a remain -- test lines of a spec.
.claude/agents/designer.md | Handoff and final message | hook, launches | 3 rows | not a remain -- forge hook limit on Write and designer launches (forge).
.claude/agents/designer.md | Readers | hook | 1 row | not a remain -- a settings or hook file read by the forge.
no candidate word, checked by search:
forge/COORDINATOR.md, CLAUDE.md, .claude/agents/*.md | all | factory design (link) | n/a | not a remain -- forge/BOOT.md's link resolves to forge/FACTORY.md (BOOT line "read the factory description and acceptance (FACTORY.md)"); the one live description, not forge/archive/reports/factory-design.md.
.claude/agents/critic.md, designer.md | all | shipped profiles | 2 mentions | not a remain -- host profiles remain as data rows (factory/tools/host_adapter/adapter.go, profile count 50; pair 1.2 still-true clause).
CLAUDE.md | Worker duties | fr:A1, fr:A30, fp:A28 (wait cap, cap warnings) | 3 mentions | not a remain -- rule-origin pointers in case notes, no instruction to use the cut parts (pair 3.3).
forge/COORDINATOR.md, CLAUDE.md, .claude/agents/*.md | all | Cyrillic roots (хук, запуск, лаунч, дирижёр, автопилот, ночн, копи, профил, запасн, перезапуск, разрешени) | 0 | not a remain -- no Cyrillic hit; positive control same Grep for "Архитектор|Лид|Убирай|дирижёр" in COORDINATOR.md: 1 line.
forge/COORDINATOR.md, CLAUDE.md, .claude/agents/*.md | all | run_stage, conductor, story, night, sha256, who_acts, --copies, mark.json, evidence.py, PreToolUse, guard_, host_adapter, receipt | sweep-wide | not a remain except places 3 and 4 -- other hits are forge text; positive control: the same pattern on COORDINATOR.md hits "hook" 8 times in the same grep shape.

Analogs outside this sweep (reported, not swept, not in PLACES): factory/RULES.md (a "hook refusal" friction example); factory/tools/free/run.go, next.go and state.go comments ("the one launch a retry gives", "the runner's launch"); factory/tools/secret_rows/secret_rows.go comments that name forge/hooks/secret_scan.py as a reader; FACTORY_STORY env var kept as the free request ticket name in factory/START.md and factory/tools/local/caller.go (a name, not a route).

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/forge/COORDINATOR.md (173 lines, one Read), /home/user/Forge2-for-QAFactory/CLAUDE.md (36 lines), /home/user/Forge2-for-QAFactory/.claude/agents/architect.md, builder.md, critic.md, designer.md, scout.md. Bytes: not measured -- environment check is outside this role's tools (Read, Glob, Grep only); a tier with Bash is needed.
- other inputs read whole: forge/specs/recon/20261227-docs-sweep-pairs.md, /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md, /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-7.txt (60 rows).
- searches: pair words (long alternation, -i, content) in COORDINATOR.md, CLAUDE.md, .claude/agents; "hook" -i count in COORDINATOR.md: 8 (control); "hook" -i content in /home/user/Forge2-for-QAFactory/factory; "hook" -i count in factory/cmd: 1 and factory/tools: 8; "hook" -i in forge/BOOT.md: 1; "hook" -i in factory/tools/host_adapter/adapter.go: 0; "profile" -i in adapter.go: 50 (control); Glob factory/**/*hook*: none; Glob factory/**/*free*.go: 4 (control); "free start" -i count in factory/tools/free: 19 (control); "run_stage|stage runner|relaunch|C4-14|story launch|launch grant|autopilot" -i in factory: C4-14 header hits only; "launch" -i in factory/tools/install: 0; "install" -i in factory/tools/install: 58 (control); "story|refus|running|busy|in progress" -i in install dir and install.go; "story|launch|running" in install_test.go; "launch" -i in factory/cmd: 1 (test name); "story" -i in factory/cmd: 10 hits, all in _test.go; "exec.Command|os/exec|StartProcess" -i non-test in factory: 4 lines, 2 files; same with tests: 15 (control); "launch" -i non-test in factory/tools/free: comments only; "FACTORY_STORY|--story" -i non-test in factory; Cyrillic roots -i in COORDINATOR.md, CLAUDE.md, .claude/agents: 0; control "Архитектор|Лид|Убирай|дирижёр" in COORDINATOR.md: 1; "A1|A22|A28|A30|spend|wall warn|drift|who_acts|mark.json|evidence.py" -i in COORDINATOR.md (0), CLAUDE.md (2 pointer lines), .claude/agents (0); "factory design|factory-design|FACTORY.md|archive/" -i in forge/BOOT.md; Glob forge/archive/**/*factory*design*: forge/archive/reports/factory-design.md; "G[1-6]|story flow|routes.yaml|stages.yaml|run_stage|record.py" -i in factory/cmd.
- not read or not decided: bytes of the seven sweep files (no shell); forge/BOOT.md, forge/specs/recon records and the pairs' basis records (words.py) were not opened (only grepped), because the sweep's files are the seven named; factory/RULES.md, factory/START.md, factory/tools/free code not swept (analogs only); the Architect's verdicts on the proposed texts; Not done: whole-file byte counts; the "kind" of forge rule files, which the pairs file does not name (set by tense, flagged as question in place 1 and 3).

## Scout 8, task t-11141TFE (model claude-haiku-5-5)

PLACES
1. file: factory/craft/test-data.md | place: "The project's data policy first" (bullet, "A data policy answers four things") | pair: 1.4 | kind: today
   quote: "say which defaults you took where the work keeps its results (on a flow, the story record), so a person can change them."
   gone: yes -- Grep `story record|story's folder|story folder|record\.py|the story's record` in factory, glob *.{go,yaml,json,py}, -i: hits 0 (the phrase survives only in .md pages, see TRAIL); control `request's folder|request folder|the request's record` in factory/tools/free, glob *.go, -i: hits 7
   proposed: open: L-579IMT -- "the story record" is the story route's own file; its writer record.py is gone; the route returns under L-579IMT.
2. file: factory/craft/test-doubles.md | place: "Saying what was substituted" | pair: 1.4 | kind: today
   quote: "where the work keeps its results (on a flow, the story record), it says \"checked only on a mock\" and what the real side still needs."
   gone: yes -- same Grep as place 1 (hits 0 in code); same control (hits 7)
   proposed: open: L-579IMT -- same reason as place 1.
3. file: factory/craft/requirements.md | place: "Where the sources are, and how to read them" | pair: 1.4 | kind: today
   quote: "Keep the original of what you read, inside the story's folder; when the copy would hold a secret, say so and keep none."
   gone: yes -- Grep `story's folder|story folder` in factory, glob *.{go,yaml,json}: hits 0; control `request's folder` in factory/tools/free, glob *.go: hits 7 (the code names the request's folder, not a story folder)
   proposed: question -- the word "story" here may mean the tester's ticket (not a place by the brief's rule) or the story route's folder (pair 1.4, then open: L-579IMT); the pairs cannot decide which.
4. file: factory/craft/requirements.md | place: page opening line under "# requirements" ("Craft page for the stage that collects the story's sources") | pair: 1.4 | kind: today
   quote: "Craft page for the stage that collects the story's sources and builds its requirements."
   gone: partly -- Grep `requirements` in factory/data/free-stages.yaml, -i: hits 0; control `free_plan` same file: hits 1. free-stages.yaml has five stages (free_plan, free_onboard, free_execute, free_check, free_final), none named for source collection; craft-pages.yaml has "requirements" only as a page id.
   proposed: question -- the sentence names a stage the program does not have by that name; whether it is a story-route stage (open: L-579IMT) or the free planning stage named loosely cannot be decided from the pairs file.
5-11. one sentence, seven files (same quote, same gone check, same proposal):
   file: factory/craft/data-migrations.md | place: "How checked" | pair: 1.4 | kind: today
   file: factory/craft/levels.md | place: "How checked" | pair: 1.4 | kind: today
   file: factory/craft/onboarding.md | place: "How checked" | pair: 1.4 | kind: today
   file: factory/craft/performance.md | place: "How checked" | pair: 1.4 | kind: today
   file: factory/craft/requirements.md | place: "How checked" | pair: 1.4 | kind: today
   file: factory/craft/test-data.md | place: "How checked" | pair: 1.4 | kind: today
   file: factory/craft/test-doubles.md | place: "How checked" | pair: 1.4 | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   gone: partly -- Grep `critic` in factory/tools/free, glob *.go, -i: hits 0; control `checker` same call: hits 136 in 18 files. But factory/data/craft-pages.yaml holds "critic_criteria" per page, read by factory/tools/pages_check/pages_check.go (field CriticCriteria), so the word is not fully gone.
   proposed: question -- the sentence is conditional and names a critic step (pair 1.4: "the critic step at a gate"); the shipped program names a checker group (free_check, groups_max). Keep or remove is not decidable from the pairs.

CANDIDATES RULED
factory/craft/data-migrations.md | Outcome | copy | 1 row | not a remain -- throwaway copy of the product's data, not the factory's project copy
factory/craft/data-migrations.md | Before you check | copy | 1 row | not a remain -- same: data copy for a run
factory/craft/data-migrations.md | A record comes out wrong, lost or doubled | copy | 1 row | not a remain -- same: data copy
factory/craft/data-migrations.md | The old program and the new shape live together | copy | 1 row | not a remain -- same: data copy
factory/craft/data-migrations.md | The move stops half-way, or runs twice | copy | 1 row | not a remain -- same: data copy
factory/craft/data-migrations.md | There is no way back | copy | 1 row | not a remain -- same: throwaway data copy
factory/craft/data-migrations.md | It works on the small copy and blocks or times out on the real one (heading and 3 bullets) | copy | 4 rows | not a remain -- data copy, its size and locks
factory/craft/data-migrations.md | Proving the check can see the fault | copy | 1 row | not a remain -- control on a data copy
factory/craft/data-migrations.md | What waits for the person's word | copy | 1 row | not a remain -- throwaway copy named as the word's stand
factory/craft/data-migrations.md | What the result says | copy | 3 rows | not a remain -- copy of data, its size and age
factory/craft/data-migrations.md | How checked | copy | 2 rows | not a remain -- copy of data
factory/craft/data-migrations.md | Examples | copy | 1 row | not a remain -- example of a data copy
factory/craft/onboarding.md | Craft | launch | 1 row | not a remain -- prohibits collecting the old launch probe; asserts none exists
factory/craft/onboarding.md | Craft | ban | 2 rows | not a remain -- free ask's own permission (ask.go, --ban write), not a refused move
factory/craft/performance.md | A manual check | copy | 1 row | not a remain -- baseline build copy on a stand; project's own build
factory/craft/performance.md | Proving the tool sees the fault | copy | 1 row | not a remain -- test copy with a pause; project's test
factory/craft/requirements.md | Where the sources are, and how to read them | copy | 2 rows | not a remain -- copy of task text and of sources
factory/craft/requirements.md | Where the sources are, and how to read them | copy, register | 1 row | place 3 above ("story's folder"), not a remain otherwise
factory/craft/requirements.md | The register of requirements (heading and 2 bullets) | register | 3 rows | not a remain -- the requirements register is a craft artifact, no factory command
factory/craft/requirements.md | Where bugs hide in requirements (heading) | register | 1 row | not a remain -- same register concept
factory/craft/test-data.md | Removing the data | register | 1 row | not a remain -- the test's own register of created ids
factory/craft/test-data.md | Real, masked and generated data | copy, guarded | 1 row | not a remain -- production copy by project's word; stand's guard is not a role hook
factory/craft/test-data.md | Odd values and random data | hook | 1 row | not a remain -- project's own seed hook (still true list)
factory/craft/test-data.md | Examples | registered | 1 row | not a remain -- ids the run registered
factory/craft/test-data.md | Examples | copy | 1 row | not a remain -- masked copy example of project data
factory/craft/test-doubles.md | Choose: the real side first | copy | 1 row | not a remain -- local copy of a service, project's stand
factory/craft/test-doubles.md | The project's mock system | copy, interceptor | 1 row | not a remain -- request interceptor in the product's process
factory/craft/test-doubles.md | Time and randomness | hook | 2 rows | not a remain -- project's clock hook and seed hook
factory/craft/test-doubles.md | Examples | receipt | 1 row | not a remain -- the product's payment receipt in an example
factory/craft/test-doubles.md | Examples | nightly | 1 row | not a remain -- project's nightly expiry job (still true list)
Row totals: 43 candidate rows; rows that are places: test-data "data policy" (place 1), test-doubles "Saying what was substituted" (place 2), requirements "Where the sources" row on the original (place 3); each is ruled above.

NO-CANDIDATE HITS (found by search, not in cand-8.txt)
factory/craft/requirements.md | Outside text and the project's practice | gate | 1 hit | not a remain -- gate concept is live: factory/tools/free/gates.go, factory/data/gate-rules.yaml
factory/craft/requirements.md | Where the sources are / The register | stage | 2 hits | not a remain -- free request keeps stages (free-stages.yaml); generic use
factory/craft/levels.md | all | none of the was-words | 0 hits | no place in factory/craft/levels.md

PLACES BY FILE (no place): factory/craft/performance.md: no place beyond candidate rows (after the critic sentence, see 5-11).

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (39 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-8.txt (44 lines), factory/craft/requirements.md, factory/craft/test-doubles.md, factory/craft/performance.md, factory/craft/data-migrations.md, factory/craft/test-data.md, factory/craft/onboarding.md, factory/craft/levels.md (each read without a limit, all lines returned).
- bytes: not measured. My tools (Read, Glob, Grep) return no byte counts and I have no shell, so no byte figure is written.
- factory/cmd/factory/main.go lines 30-60 (Read): commands() has nine verbs: version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop.
- Grep `factory [a-z_-]+( [a-z_-]+)?` -i over the seven files: `factory free ask` (onboarding); control: the same call hits prose lines in onboarding and requirements.
- Grep `(^|[^-_a-z])stages\.yaml|routes\.yaml|run_stage|(^|[^a-z_])record\.py` -i over factory, glob *.{go,yaml,json,md,py}: only factory/RULES.md (run_stage.py, see Not done); control `free-stages\.yaml|free_stages|freeStages` over factory, glob *.{go,yaml,json}: 75 hits in 12 files.
- Grep `story record|story's folder|story folder|record\.py|the story's record` over factory, glob *.{go,yaml,json,md,py}: code 0; md hits in factory/RULES.md, factory/craft/bug.md, impact-analysis.md, questions-to-person.md, regression.md, requirements.md, stand.md, test-case.md, test-data.md, test-doubles.md; control `request's folder|request folder|the request's record` over factory/tools/free glob *.go: 7 hits in 6 files.
- Grep `critic` -i over factory/tools/free glob *.go: 0; control `checker` same call: 136 in 18 files. Grep `critic` -i over factory glob *.{go,yaml,json} (content): hits in factory/tools/dashboard, factory/tools/pages_check (CriticCriteria at pages_check.go:28), factory/data/craft-pages.yaml (critic_criteria), and many "critical" severity strings.
- Grep `requirements` -i over factory/data/free-stages.yaml: 0; control `free_plan`: 1. Read/Grep of free-stages.yaml content: stage ids free_plan, free_onboard, free_execute, free_check, free_final.
- Grep `"ask"|"said"|"next"` -i over factory/tools/free/free.go: lines for next, said, ask (with flags task, blocks, file, ban, glob) exist; factory/tools/free/ask.go holds the --ban write --glob rule.
- Grep `knowledge` in factory/cmd/factory/main.go (via commands()): present; onboard.json read in factory/tools/dashboard/archive.go (`free/<id>/onboard.json`).
- Grep `conductor|дирижёр|comparison|night|interactive|\bmodes?\b|launch|hook|refus|guard|approved|archive|overview|architecture|factory-design|who_acts|--copies|sha256|unresolved|mark\.json|subagent|harness|autopilot|dispatch|gate|G[1-6]\b` -i over the seven files: hits only as ruled above (launch in onboarding; hook in test-data and test-doubles; nightly, gate, refusal, copy). No conductor, comparison mode, archive, approved copy, who_acts, sha256, mark.json. Control: same call hits "launch" and "hook" lines in the same files.
- Glob factory/data/* and factory/tools/* (listing): gate-rules.yaml, free-stages.yaml, craft-pages.yaml and tools free, rows, dashboard, pages_check present.

Not done
- Bytes per file not measured (no size reader in this role's tools).
- Outside this sweep, observed only: factory/RULES.md line 17 (a rule paragraph) names `run_stage.py` as the executor of a chosen dead-end option (pair 1.1 words); factory/craft/bug.md, test-case.md and other pages outside the seven also hold the phrase "the story record" (pair 1.4). Not swept, not ruled; for the coordinator.
- The record L-579IMT and the decision D-139CWD named by the pairs file were not opened (not in my given files; only the given pairs file was read).
- The critic question (5-11) and the stage question (4) and the story's folder question (3) are not decided; they are forks for the Architect.
- The "critic" check covered factory/tools/free only for the Go-side absence; pages_check's use of critic_criteria was read by a grep line, not a file read.

## Scout 9, task t-11142TFE (model claude-haiku-5-5)

PLACES

1. file: /home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | place: Their words after a question | pair: 1.1 | kind: today
   quote: "On FIXES the performer that received the words revises in the same launch; every other move is the launcher's."
   gone: yes -- Grep `launcher` -i, factory (non-test), hits 1 (this craft line only, nothing in factory/cmd or factory/tools); control `launcher|launched road|runner.led|1\.0\.0` same path and glob, hits 12 (e.g. factory/tools/free/free.go:42)
   proposed: reword -> "On FIXES the performer that received the words revises in the same hand-off; every other move is the chat agent's."

2. file: /home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | place: Whether to ask | pair: 1.4 | kind: today
   quote: "its entry applies to the sources stage and to the gap's first-need stage"
   gone: yes -- Grep `sources stage|first-need` -i, factory/tools (non-test), 0 hits; control `^\s*(-\s*)?(id|name|title)\s*:|"id"\s*:` on factory/data/free-stages.yaml, hits 5 (the stages are free_plan, free_onboard, free_execute, free_check, free_final; none is "sources")
   proposed: open: L-579IMT -- names a story-route stage; the free request's stages are the five rows of factory/data/free-stages.yaml

3. file: /home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | place: Whether to ask | pair: 1.4 | kind: today
   quote: "Ask nothing the person's words, the story's record or the project's knowledge already decide."
   gone: partly -- Grep `story record|record\.py|story's` -i, factory/tools (non-test), 0 hits; control `free next|story's|story record` same path and glob, hits 8 (`free next` only); the request's own record is factory/tools/free/record.go::Record, a different file
   proposed: open: L-579IMT -- "the story's record" is the story route's record file (pair 1.4 words), not the free request's record

4. file: /home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | place: How to ask | pair: 1.4 | kind: today
   quote: "A stage name never stands alone: \"the test plan (stage 3)\"."
   gone: yes -- Grep `test plan` -i, factory/tools (non-test), 0 hits; control `free_plan` on factory/data/free-stages.yaml, hits 1 row (the stages carry labels, not numbers)
   proposed: open: L-579IMT -- stage numbers and the story route's stage names belong to the story route; the free request names stages by label ("planning", and so on)

5. file: /home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | place: How checked | pair: 1.4 | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   gone: partly -- Grep `critic|automator` -i, factory/tools (non-test): 2 hits, both the field CriticCriteria (factory/tools/pages_check/pages_check.go, factory/tools/pages_check/selfcheck.go), no critic role or step; control `free next|critic_criteria` same path and glob, hits 10
   proposed: question -- the lead-in is conditional ("where your work has a critic"); the page checker holds a critic_criteria field, while the story route's critic step (pair 1.4 words "the critic step at a gate") is absent from the free code; the pairs do not decide whether the section stays

6. file: /home/user/Forge2-for-QAFactory/factory/craft/event-driven.md | place: How checked | pair: 1.4 | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   gone: partly -- same Grep and control as place 5
   proposed: question -- as place 5

7. file: /home/user/Forge2-for-QAFactory/factory/craft/red-analysis.md | place: How checked | pair: 1.4 | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   gone: partly -- same Grep and control as place 5 (the line "A critic reads each against the diff" in Flaky-side changes is a second critic line of the same kind)
   proposed: question -- as place 5

8. file: /home/user/Forge2-for-QAFactory/factory/craft/manual-pass.md | place: How checked | pair: 1.4 | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   gone: partly -- same Grep and control as place 5 (line 55 also names "the plan critic's three assumption questions")
   proposed: question -- as place 5

9. file: /home/user/Forge2-for-QAFactory/factory/craft/impact-analysis.md | place: How checked | pair: 1.4 | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   gone: partly -- same Grep and control as place 5
   proposed: question -- as place 5

10. file: /home/user/Forge2-for-QAFactory/factory/craft/test-case.md | place: How checked | pair: 1.4 | kind: today
    quote: "Where your work has a critic, it also reads your work against these:"
    gone: partly -- same Grep and control as place 5 (the Self-check line "as the critic will" is a further critic line)
    proposed: question -- as place 5

11. file: /home/user/Forge2-for-QAFactory/factory/craft/test-case.md | place: Outcome (and "Supplied cases, new cases and returns", the line "Answer every case returned to you, also while the automator runs") | pair: none named; nearest 1.4 | kind: today
    quote: "You write cases and run nothing: the automator builds tests and walks checks from them."
    gone: yes -- Grep `automator` -i, factory/tools (non-test), 0 hits; control `critic|automator` same path and glob, hits 2 (CriticCriteria), so the form works
    proposed: question -- the pairs file names no automator role; whether it is a story-route role (1.4) or a craft term for the test-code work is not decided by the pairs

12. file: /home/user/Forge2-for-QAFactory/factory/craft/test-case.md | place: What a case is and whose form it takes | pair: 1.4 | kind: today
    quote: "each its own file where the work keeps its results (on a flow, the story's cases folder)"
    gone: yes -- Grep `cases folder` -i, factory/tools (non-test), 0 hits; control `free next` same path and glob, hits 8
    proposed: open: L-579IMT

13. file: /home/user/Forge2-for-QAFactory/factory/craft/test-case.md | place: Supplied cases, new cases and returns | pair: 1.4 | kind: today
    quote: "says so where the work keeps its results (on a flow, the story record), in the words \"deviation: <what> -- <why>\""
    gone: yes -- Grep `story record|record\.py|routes\.yaml|stages\.yaml` -i, factory/tools (non-test), 0 hits; control `free next` same path and glob, hits 8
    proposed: open: L-579IMT

14. file: /home/user/Forge2-for-QAFactory/factory/craft/impact-analysis.md | place: The statement | pair: 1.4 | kind: today
    quote: "kept where the work keeps its results (on a flow, the story record)"
    gone: yes -- same Grep and control as place 13
    proposed: open: L-579IMT

15. file: /home/user/Forge2-for-QAFactory/factory/craft/red-analysis.md | place: Cases found missing | pair: 1.4 | kind: today
    quote: "Take the case form from the earlier stage's road."
    gone: partly -- Grep `earlier stage` -i, factory/tools (non-test), 1 hit, a comment on the plan route's stage files (factory/tools/free/state.go); control `free next` same path and glob, hits 8; no code names a "road" for stages
    proposed: question -- the sentence may name the story route's stage path (pair 1.4) or the free plan route, which the pairs do not decide

Not in the sweep, noted only (analogs): factory/craft/bug.md, regression.md, stand.md, test-data.md, test-doubles.md and factory/RULES.md also hold "story record" wording (Grep `story record` -i, factory/craft, 12 hits in 8 files). The shipped brief text in factory/tools/rows/testdata/briefs/golden.json says "Only this request's launches count" (6 hits).

CANDIDATES RULED
/home/user/Forge2-for-QAFactory/factory/craft/event-driven.md | Outcome; What this page covers and where its neighbours begin; The same message comes twice; A message is lost; A message cannot be processed or must be refused (2 rows); A replay changes the past again; What waits for the person's word; Examples (2 rows) | hook, hooks, copy, guards, receipts | 10 rows | not a remain -- webhooks, copies, guards and receipts of the project under test
/home/user/Forge2-for-QAFactory/factory/craft/event-driven.md | What this page covers and where its neighbours begin; A story that does not touch messages | story | 1 row | not a remain -- "story" is the ticket the tester works on
/home/user/Forge2-for-QAFactory/factory/craft/impact-analysis.md | The statement | story record | 1 row | place 14 (not ruled here)
/home/user/Forge2-for-QAFactory/factory/craft/manual-pass.md | Craft | copy | 1 row | not a remain -- a copy of an earlier pass, the evidence rule
/home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | How to ask | copy | 1 row | not a remain -- "no data file holds a copy" is a rule for price lines
/home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | Where their answer acts | runner | 1 row | true today -- factory/tools/free/save.go comment: "save is the runner's savers after the last gate"; the word names the free request's own runner type (factory/tools/free/run.go::runner), not run_stage.py; the word collides with pair 1.1 and is for the Architect
/home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | Where their answer acts | ban | 1 row | not a remain -- a ban is passed only by their option at a stop, no move is refused as made
/home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md | Their words after a question | launch, launcher | 1 row | place 1 (not ruled here)
/home/user/Forge2-for-QAFactory/factory/craft/red-analysis.md | Independent and dependent checks inside one red | copy, runner | 2 rows | not a remain -- a copy of a project test; a runner whose captures are the project's test runner
/home/user/Forge2-for-QAFactory/factory/craft/red-analysis.md | Root cause and the evidence that tells readings apart | nightly | 1 row | not a remain -- nightly builds of the project
/home/user/Forge2-for-QAFactory/factory/craft/red-analysis.md | Flaky; Examples | copy, runner | 3 rows | not a remain -- a copy of a project test; runner named as an example
/home/user/Forge2-for-QAFactory/factory/craft/test-case.md | Keeping cases current | copies | 2 rows | not a remain -- copies of the project's cases and shared steps
/home/user/Forge2-for-QAFactory/factory/craft/test-case.md | Self-check before you finish | copy | 1 row | not a remain -- "a near copy of another case" in the project's cases
/home/user/Forge2-for-QAFactory/factory/craft/test-case.md | Supplied cases, new cases and returns | story record | 1 row | place 13 (not ruled here)

Words with no candidate row, checked and not places: the word "unattended" (factory/craft/questions-to-person.md, Outcome and Their words after a question) names no launching model, so no pair 1.5 "was" text; the free code keeps run modes (factory/tools/free/free.go and factory/tools/free/ask.go::unattended), so 1.5 stays a question for the Architect. "the factory reviews it itself" (price list, questions page) is not a place. "budget" (red-analysis, When the budget runs out) is not a pair 3.3 name. "architecture document" (impact-analysis) is a generic example, not the 3.2 report. No conductor, relaunch, run_stage.py, G1..G6, routes.yaml, stages.yaml, record.py or hook word appears in the six files (pair 3.1 check: only the runner and launch lines above).

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (39 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-9.txt (30 lines), /home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md (111 lines), /home/user/Forge2-for-QAFactory/factory/craft/event-driven.md (134 lines), /home/user/Forge2-for-QAFactory/factory/craft/red-analysis.md (148 lines), /home/user/Forge2-for-QAFactory/factory/craft/test-case.md (129 lines), /home/user/Forge2-for-QAFactory/factory/craft/manual-pass.md (75 lines), /home/user/Forge2-for-QAFactory/factory/craft/impact-analysis.md (99 lines). Bytes: not measured (this role has no shell; Read gives lines only).
- also read in part: /home/user/Forge2-for-QAFactory/factory/cmd/factory/main.go (lines 36-65), /home/user/Forge2-for-QAFactory/factory/tools/free/free.go (lines 44-53), /home/user/Forge2-for-QAFactory/factory/tools/pages_check/pages_check.go (lines 18-33).
- searches (Grep unless stated): `free next` in factory/tools: 14 (control); `launch` in factory (-i, count); `runner|run_stage|conductor|dirigeant|relaunch|launcher|launch` in factory (count) and factory/tools/free (non-test, content); `critic|automator` in factory/tools (non-test): 2; `story record|record\.py|routes\.yaml|stages\.yaml` in factory (count) and factory/tools (non-test): 0; `story record|record\.py|cases folder|run_stage|conductor|relaunch|automator` in factory/tools (non-test): 0; control `free next|critic_criteria` in factory/tools (non-test): 10; `launcher|launched road|runner.led|1\.0\.0` in factory (non-test); `free next|sources stage|test plan|cases folder|story's|story record|earlier stage|first-need` in factory/tools and factory/cmd (non-test): 15 and 0; `.{0,70}stage.{0,50}` -o in red-analysis.md and questions-to-person.md; the same window pattern on factory/tools/rows/testdata/briefs/golden.json; `automat|test plan|sources|first-need` in factory/data; `night|unattended|interactive|comparison|...` in factory/tools/free (non-test); `type Record|request record|the record of|story record` in factory/tools/free (non-test); `story record|...` in factory/craft (count); Glob factory/data/free-stages*; the six craft files searched for stage, critic, story, record, hook, copy, night, profile, archive and similar words.
- not read or not decided: the cross-referenced craft pages (stand, test-data, test-code, bug, report and others) were not read and their existence not checked, since no pair names them; factory/RULES.md, factory/START.md, factory/data/craft-pages.yaml and the golden.json brief text are outside the sweep and were only searched; bytes not measured.

Not done
- Byte counts of the six sweep files and of the pairs file were not measured: this role has no shell, and Read reports lines only.
- Existence of the cross-referenced craft pages (stand, test-data, test-code, bug, report, regression, check-selection, requirements, api-and-contract, test-doubles, test-design, concurrency, background-processes, security, exploration, deep-look, onboarding, automate) was not checked.
- Code was searched, not read whole, for the free request's runner, record and mode paths (factory/tools/free). The reading of save.go and run.go beyond the comment lines was not done.
- Verdicts for places 1-15 are proposals in the form's vocabulary; the Architect decides the pair 1.5 question, the word "runner" collision, the critic lead-in and the automator role.

## Scout 10, task t-11143TFE (model claude-haiku-5-5)

PLACES

1. file: /home/user/Forge2-for-QAFactory/factory/craft/regression.md | place: Craft (bullet on the story route) | pair: 1.4 | kind: today
   quote: "In the story route, find regression and hand it to the person; never run it yourself." (same bullet: "do the work, outside the approved route")
   gone: yes -- N1 (see TRAIL), hits 0; control C1, hits 78
   proposed: open: L-579IMT -- the story route's step; the route returns under that record, so its craft text is that work's.

2. file: /home/user/Forge2-for-QAFactory/factory/craft/regression.md | place: Craft (bullet "A regression run is never part of a feature run") | pair: none named (nearest 1.4 by analogy) | kind: today
   quote: "A regression run is never part of a feature run."
   gone: yes -- N1 has no "feature run" hit (0); control C1, hits 78. No run kind of that name in factory/tools or factory/cmd.
   proposed: question -- "feature run" names a run kind the shipped program does not have, and no pair in the pairs file names it; the Architect decides its pair and whether it is a place.

3. file: /home/user/Forge2-for-QAFactory/factory/craft/regression.md | place: Run a regression on request | pair: 1.4 | kind: today
   quote: "where the work keeps its results (on a flow, the story record)"
   gone: yes -- N1, hits 0 ("story record" and "record.py" absent); control C1, hits 78. Note: factory/tools/free/record.go is the free road's task record, not the story record.
   proposed: open: L-579IMT -- the story record and its writer belong to the story route.

4. file: /home/user/Forge2-for-QAFactory/factory/craft/test-code.md | place: Craft (bullet "Ground before writing") | pair: 1.4 | kind: today
   quote: "Ground before writing, in this order: what stage 2 saw, a carried sample, a live check, the framework's rule."
   gone: yes -- N1 has "stage 2" (0 hits); control C1, hits 78. The free road names its stages by id, not number: factory/data/free-stages.yaml rows free_plan, free_onboard, free_execute, free_check, free_final (control C2, hits 5).
   proposed: open: L-579IMT -- a numbered story stage; which free-road stage, if any, succeeds "stage 2" is for that work to name.

5. file: /home/user/Forge2-for-QAFactory/factory/craft/test-code.md | place: How checked | pair: 1.4 | kind: today
   quote: "a selector or route reopened where stage 2 saw it, a placeholder-locator test, a side or account the project knows -- judged by their records"
   gone: yes -- N1, "stage 2" 0 hits; control C1, hits 78.
   proposed: open: L-579IMT -- same numbered stage as place 4. Question inside it: "their records" may mean the story record; the text does not say.

6. file: /home/user/Forge2-for-QAFactory/factory/craft/test-code.md | place: How checked | pair: none named | kind: today
   quote: "the group's cases and tests against the approved checklist, per obligation"
   gone: yes -- N1 has "checklist" (0 hits); control C1, hits 78.
   proposed: question -- "approved checklist" names a record the shipped program does not have, and no pair names it; the Architect says whether it is the story route's record.

7. file: /home/user/Forge2-for-QAFactory/factory/craft/test-code.md | place: Craft (bullet on the probe) | pair: 1.4 (critic step at a gate) | kind: today
   quote: "Every new or changed test is probed by the critic: per independent check, in this order"
   gone: yes -- role absent: N2 "critic" in factory/tools (not tests) gives 3 hits, all the field name CriticCriteria (factory/tools/pages_check/pages_check.go, factory/tools/pages_check/selfcheck.go) or a fixture; N2b "critic|analyst" in factory/data/free-stages.yaml, hits 0; control C2 "free_check|free_plan" in that file, hits 2.
   proposed: open: L-579IMT -- the critic step at a gate is in the 1.4 was-cell. Question for the Architect: whether the free road's free_check stage takes the probe; the pairs do not say.

8-14. One sentence in seven files, each under heading How checked: "Where your work has a critic, it also reads your work against these:", with its bullets ("in the critic's note (it opens no round)"; "each self-check line is a criterion for the plan critic; ... for the tests critic").
   Files: /home/user/Forge2-for-QAFactory/factory/craft/accessibility.md (8); /home/user/Forge2-for-QAFactory/factory/craft/api-and-contract.md (9); /home/user/Forge2-for-QAFactory/factory/craft/compatibility.md (10); /home/user/Forge2-for-QAFactory/factory/craft/privacy.md (11); /home/user/Forge2-for-QAFactory/factory/craft/regression.md (12); /home/user/Forge2-for-QAFactory/factory/craft/exploration.md (13); /home/user/Forge2-for-QAFactory/factory/craft/test-code.md (14).
   pair: 1.4 | kind: today
   gone: yes -- role absent: N2 and N2b as in place 7.
   proposed: question -- the clause is conditional ("where your work has a critic"); the pairs do not say whether a conditional sentence is a remain. The same sentence is the common how_checked_head key of factory/data/craft-pages.yaml, so a fix lands there, not only in these .md files (analog, not swept).

15. file: /home/user/Forge2-for-QAFactory/factory/craft/exploration.md | place: Craft (bullet on hand-over), and Examples (last example) | pair: none named (nearest 1.4) | kind: today
   quote: "or handed to the analyst with what you tried, where your stage may hand." (Examples: "Handed to the analyst.")
   gone: yes -- role absent: N1 "analyst" 0 hits in factory outside craft; control C1, hits 78.
   proposed: question -- an "analyst" role the free road does not have; the pairs do not name it; the Architect assigns the pair.

16. file: /home/user/Forge2-for-QAFactory/factory/craft/exploration.md | place: Craft (bullet "The look is short and inside your stage's caps") | pair: none named | kind: today
   quote: "it never delays the route."
   gone: not an object; the word "route" alone does not say which route. Control: free-stages.yaml, hits 5.
   proposed: question -- is "the route" the story route or the free road; the pairs do not decide it.

17. file: /home/user/Forge2-for-QAFactory/factory/craft/api-and-contract.md | place: What this page covers and where its neighbours begin | pair: 1.4 | kind: today
   quote: "(on a flow at the delivery stop, on a free path by their word)"
   gone: yes -- "delivery stop" is part of N1, hits 0; control "delivery word" (factory/tools/free/gates.go, part of C1), hits 78 in the call.
   proposed: open: L-579IMT -- a stop of the story flow. Analog not swept: /home/user/Forge2-for-QAFactory/factory/craft/test-data.md has "at the delivery stop on a flow".

18. file: /home/user/Forge2-for-QAFactory/factory/craft/test-code.md | place: Craft (bullet on the test plan) | pair: none named | kind: today
   quote: "proposed in the test plan"
   gone: yes -- N3 "test plan" in factory outside craft, data/craft-pages.yaml, RULES.md, *_test.go: 0 hits; control C3 (same filters, "free-stages|free_check|delivery word|plan"), hits 903.
   proposed: question -- "test plan" is a record name the shipped code does not hold; the Architect says whether the free road's plan record is meant. Analog not swept: "the test plan (stage 3)" in /home/user/Forge2-for-QAFactory/factory/craft/questions-to-person.md.

CANDIDATES RULED
(all 19 rows of cand-10.txt)
accessibility.md | The norm | registered | 1 row | not a remain -- regulation's own word for registration; no factory meaning.
accessibility.md | Proving the tool sees the fault | copy | 2 rows | not a remain -- a local copy of the product under test, a test technique.
accessibility.md | Examples | copy | 1 row | not a remain -- scan example on a copy of the product.
compatibility.md | A manual check | copy | 1 row | not a remain -- installed client copy on a separate install, the project's own.
compatibility.md | Proving the tool sees the fault | copy | 1 row | not a remain -- a scratch page or local copy for a probe.
privacy.md | What this page covers and where its neighbours begin | copies, copy | 2 rows | not a remain -- copies of the product's personal data.
privacy.md | Written test cases | copy | 1 row | not a remain -- no copy in the product's stores.
privacy.md | Written test cases | hook | 1 row | not a remain -- the project's clock hook, a hook of the product under test.
privacy.md | What waits for the person's word | copy | 2 rows | not a remain -- production copy of the project's data.
privacy.md | How checked | copy | 1 row | not a remain -- copy of the product's data dropped silently.
test-code.md | Craft | guards | 1 row | not a remain -- plain verb: an assertion guards a product line.
test-code.md | Craft | copy | 2 rows | not a remain -- test-design wording: prepared by copy, near-copy.
test-code.md | Craft | hook | 1 row | not a remain -- the project's clock or seed hook.
test-code.md | Examples | runner | 1 row | not a remain -- the project's own test runner, examples only.
regression.md | Run a regression on request | story record | 1 row | a place, see place 3 (not a remain).

Non-candidate items ruled: "group of this stage" (test-code, Craft) is not a place: free stages have groups (factory/tools/rows/free_stages.go, GroupsMax). "your stage" and "stage" as a word are not places: free-stages.yaml has stages. "the index's common rule" is not a place: the common block of factory/data/craft-pages.yaml. "story" as the ticket the tester works on is not a place in any of the seven files.

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/factory/craft/test-code.md (bytes not measured), .../api-and-contract.md (not measured), .../accessibility.md (not measured), .../privacy.md (not measured), .../compatibility.md (not measured), .../regression.md (not measured), .../exploration.md (not measured); the pairs file /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md; /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md; /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-10.txt.
- searches (path factory unless stated; glob `!{craft/*,data/craft-pages.yaml,RULES.md,*_test.go}` where noted; -i throughout):
  - N1 `(^|[^-])stages\.yaml|routes\.yaml|record\.py|story record|story route|approved route|feature run|delivery stop|stage 2|analyst|checklist|run_stage`: 0 hits (count).
  - C1 `free-stages\.yaml|free_check|delivery word`, same filters: 78 hits in 22 files (control).
  - An earlier pattern `stages\.yaml` without the `(^|[^-])` guard matched only free-stages.yaml (27 hits in tools); a fault of the first search, corrected to N1.
  - N2 `critic` in factory/tools, glob `!*_test.go`: 3 hits in 3 files (CriticCriteria field, selfcheck, golden fixture).
  - N2b `critic|analyst` in factory/data/free-stages.yaml: 0; C2 `free_check|free_plan` in the same file: 2.
  - N3 `test plan` in factory, same glob as N1: 0; C3 `free-stages|free_check|delivery word|plan`: 903.
  - C4 `story` in factory, same glob as N1: 51 hits (the ticket word).
  - `free start` in factory/tools/free: 19 hits in 12 files (control for the given example); `free` in factory/cmd, glob !*_test.go: 4 hits.
  - `analyst|delivery|story|gate|stage` in factory/cmd: hits only in *_test.go files.
  - `commands` in factory/cmd/factory/main.go, -A14: nine verbs (version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop), matching the brief.
  - Glob factory/craft/* and factory/data/*: all page names cited in the seven files exist as craft pages.
  - Grep of the seven files for stage|story|route|gate|delivery|analyst|critic|checklist|approved|feature run|record|flow|stop (content): read in full via a persisted output.
- not read or not decided: byte counts (not measured: this scout's tools are Read, Glob and Grep, and none reports a file size); factory/data/free-stages.yaml and factory/data/craft-pages.yaml read by Grep only, not whole (not sweep files); pages_check renderPage body not read (only its call site, seen by Grep). Not judged on the merits: whether free_check takes the critic's probe, and whether "approved checklist", "test plan", "feature run" and "the route" belong to any pair (questions above). Analogs outside the seven files, not ruled: factory/craft/test-data.md ("delivery stop"), factory/craft/questions-to-person.md ("stage 3"), other craft pages with the critic sentence, factory/RULES.md ("and the critic").

Not done: byte counts per file (the tool set has no size measurement); no page other than the seven was swept; no fix was made (scout writes nothing). Memory: none used.

## Scout 11, task t-11144TFE (model claude-haiku-5-5)

PLACES

1. file: factory/craft/stand.md | place: Craft | pair: 1.4 | kind: today
   quote: "keep both facts where the work keeps its results (on a flow, the story record): the stand it ran on, and what kept the planned one out"
   gone: yes -- Grep `(?i)story record|record\.py|routes\.yaml|run_stage|(^|[^-])stages\.yaml|story route|story flow` in factory/tools (*.go), hits 3 (free/mode.go comment, profile_check_test.go, assignments_test.go); in factory/cmd, hits 1 (verbs_test.go); control: Grep `(?i)free-stages\.yaml` in factory/tools (*.go), hits 27.
   proposed: open: L-579IMT -- the story record is the story route's own file (pair 1.4, words that left).

Places 2 to 31 are the word "critic". It was not in cand-11, and it is the pair 1.4 "was" item "the critic step at a gate". Common gone check for each: gone: partly -- Grep `(?i)critic(s|'s)?\b` in factory/tools (*.go), hits 3, all in _test.go; in factory/cmd, 0 hits; no stage or role named critic in shipped code. The data key `critic_criteria` survives (factory/data/craft-pages.yaml, read via CriticCriteria in factory/tools/pages_check/pages_check.go), which is a field, not a role. Control: the same Grep over factory/craft (six files), hits 30.

2. file: factory/craft/stand.md | place: Craft | pair: 1.4 | kind: today
   quote: "The plan's critic judges this."
   proposed: open: L-579IMT -- names the story route's critic role (pair 1.4).

3. file: factory/craft/stand.md | place: How checked | pair: 1.4 | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   proposed: question -- "a critic" may name the story route's critic step (pair 1.4) or the led road's checker stage free_check (factory/data/assignments.yaml, which the code carries); the pairs file does not decide which.

4. file: factory/craft/stand.md | place: How checked | pair: 1.4 | kind: today
   quote: "name what you did not look at and why, in the critic's note (it opens no round)"
   proposed: question -- same as place 3 (the critic's note is a record of the critic step; no such record in code).

5. file: factory/craft/stand.md | place: How checked | pair: 1.4 | kind: today
   quote: "answer each How checked criterion, weighed or rejected, in the critic's note"
   proposed: question -- same as place 3.

6. file: factory/craft/stand.md | place: How checked | pair: 1.4 | kind: today
   quote: "on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic"
   proposed: open: L-579IMT -- names the plan critic and tests critic roles (pair 1.4).

7. file: factory/craft/stand.md | place: How checked | pair: 1.4 | kind: today
   quote: "each live assumption is judged by the plan critic's three assumption questions"
   proposed: open: L-579IMT -- names the plan critic (pair 1.4).

8. file: factory/craft/check-selection.md | place: Reuse, norms and disagreement | pair: 1.4 | kind: today
   quote: "which you and the plan's critic read for it."
   proposed: open: L-579IMT -- names the plan critic (pair 1.4).

9. file: factory/craft/check-selection.md | place: Self-check before you finish | pair: 1.4 | kind: today
   quote: "Ask each of these of your own plan, as the critic will:"
   proposed: open: L-579IMT -- names the critic who checks the plan (pair 1.4).

10. file: factory/craft/check-selection.md | place: How checked | pair: 1.4 | kind: today
    quote: "Where your work has a critic, it also reads your work against these:"
    proposed: question -- as place 3.

11. file: factory/craft/check-selection.md | place: How checked | pair: 1.4 | kind: today
    quote: "name what you did not look at and why, in the critic's note (it opens no round)"
    proposed: question -- as place 4.

12. file: factory/craft/check-selection.md | place: How checked | pair: 1.4 | kind: today
    quote: "answer each How checked criterion, weighed or rejected, in the critic's note"
    proposed: question -- as place 3.

13. file: factory/craft/check-selection.md | place: How checked | pair: 1.4 | kind: today
    quote: "on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic"
    proposed: open: L-579IMT -- names the plan critic and tests critic roles (pair 1.4).

14. file: factory/craft/check-selection.md | place: How checked | pair: 1.4 | kind: today
    quote: "each live assumption is judged by the plan critic's three assumption questions"
    proposed: open: L-579IMT -- names the plan critic (pair 1.4).

15. file: factory/craft/check-selection.md | place: Examples | pair: 1.4 | kind: today
    quote: "Left open by the critic: each point the plan critic did not close, fixed by a later stage where it can be"
    proposed: open: L-579IMT -- a plan example built on the critic role (pair 1.4).

16. file: factory/craft/test-design.md | place: How checked | pair: 1.4 | kind: today
    quote: "Where your work has a critic, it also reads your work against these:"
    proposed: question -- as place 3.

17. file: factory/craft/test-design.md | place: How checked | pair: 1.4 | kind: today
    quote: "name what you did not look at and why, in the critic's note (it opens no round)"
    proposed: question -- as place 4.

18. file: factory/craft/test-design.md | place: How checked | pair: 1.4 | kind: today
    quote: "answer each How checked criterion, weighed or rejected, in the critic's note"
    proposed: question -- as place 3.

19. file: factory/craft/test-design.md | place: How checked | pair: 1.4 | kind: today
    quote: "on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic"
    proposed: open: L-579IMT -- names the plan critic and tests critic roles (pair 1.4).

20. file: factory/craft/command-line.md | place: How checked | pair: 1.4 | kind: today
    quote: "Where your work has a critic, it also reads your work against these:"
    proposed: question -- as place 3.

21. file: factory/craft/command-line.md | place: How checked | pair: 1.4 | kind: today
    quote: "name what you did not look at and why, in the critic's note (it opens no round)"
    proposed: question -- as place 4.

22. file: factory/craft/command-line.md | place: How checked | pair: 1.4 | kind: today
    quote: "answer each How checked criterion, weighed or rejected, in the critic's note"
    proposed: question -- as place 3.

23. file: factory/craft/command-line.md | place: How checked | pair: 1.4 | kind: today
    quote: "on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic"
    proposed: open: L-579IMT -- names the plan critic and tests critic roles (pair 1.4).

24. file: factory/craft/localization.md | place: How checked | pair: 1.4 | kind: today
    quote: "Where your work has a critic, it also reads your work against these:"
    proposed: question -- as place 3.

25. file: factory/craft/localization.md | place: How checked | pair: 1.4 | kind: today
    quote: "name what you did not look at and why, in the critic's note (it opens no round)"
    proposed: question -- as place 4.

26. file: factory/craft/localization.md | place: How checked | pair: 1.4 | kind: today
    quote: "answer each How checked criterion, weighed or rejected, in the critic's note"
    proposed: question -- as place 3.

27. file: factory/craft/localization.md | place: How checked | pair: 1.4 | kind: today
    quote: "on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic"
    proposed: open: L-579IMT -- names the plan critic and tests critic roles (pair 1.4).

28. file: factory/craft/security.md | place: How checked | pair: 1.4 | kind: today
    quote: "Where your work has a critic, it also reads your work against these:"
    proposed: question -- as place 3.

29. file: factory/craft/security.md | place: How checked | pair: 1.4 | kind: today
    quote: "name what you did not look at and why, in the critic's note (it opens no round)"
    proposed: question -- as place 4.

30. file: factory/craft/security.md | place: How checked | pair: 1.4 | kind: today
    quote: "answer each How checked criterion, weighed or rejected, in the critic's note"
    proposed: question -- as place 3.

31. file: factory/craft/security.md | place: How checked | pair: 1.4 | kind: today
    quote: "on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic"
    proposed: open: L-579IMT -- names the plan critic and tests critic roles (pair 1.4).

Places 1 to 31 cover all hits of the critic and story-record words in the six files (check-selection 8, stand 6 plus the story record, test-design 4, command-line 4, localization 4, security 4). Places 3 to 5 and 10 to 12 and so on repeat the same How checked sentence in each file: each is its own place with its own file.

CANDIDATES RULED
(cand-11.txt has 16 rows, all read.)
- check-selection.md | What the expected result may rest on | guards | 1 row | not a remain -- what a product's refusal guards; the product under test, not the factory.
- check-selection.md | What the expected result may rest on | launch | 1 row | not a remain -- "build or launch no reference" concerns a reference the project runs, not a factory stage launch.
- check-selection.md | Self-check before you finish | register | 1 row | not a remain -- the product's user registration.
- command-line.md | Output a script cannot read | copy | 1 row | not a remain -- a copy of program output as a test input, not a copy of the project.
- command-line.md | Proving the check can see the fault | runner | 1 row | not a remain -- the project's runner of automated checks for the built program.
- command-line.md | What waits for the person's word | guard | 1 row | not a remain -- the program under test's own guard.
- command-line.md | Examples | nightly | 1 row | not a remain -- the project's nightly job.
- localization.md | Proving the tool sees the fault | copy | 1 row | not a remain -- a local copy of the product for a probe; the pairs' "still true" measuring copy.
- security.md | A manual check | hook | 1 row | not a remain -- a product webhook in a probe, "project's" not "factory's".
- security.md | What waits for the person's word | copy | 1 row | not a remain -- real people's data copied to evidence, not a project copy.
- stand.md | Examples | runner | 1 row | not a remain -- the runner of a made-up example app.
- stand.md | Examples | nightly | 1 row | not a remain -- the project's nightly load run.
- test-design.md | Create, read, update, delete | copies | 1 row | not a remain -- the product's copies in exports, search and caches.
- test-design.md | Time and the clock | night | 1 row | not a remain -- the product's changeover-night job; not a factory run mode (pair 1.5).
- test-design.md | Examples | night | 1 row | not a remain -- same as the row above.
- stand.md | Craft | story record | 1 row | place 1 (above).

Non-candidate words also ruled (no candidate row):
- check-selection.md, stand.md | stop, "at the nearest stop", "at the stop", "stage" | 4 hits | not a remain -- generic stops and stages; no conductor named; the free road has stages (factory/data/free-stages.yaml).
- check-selection.md | "an approved check" | 1 hit | not a remain -- a check the person approved, not a copy of the project (pair 2.3).
- check-selection.md | "A free request (a person asks to check something with no story)" | 1 hit | not a remain -- it matches pair 1.3's now.
- all six files | "hook" beyond the security webhook: none; "gate", "G1".."G6", "conductor", "reopen", "relaunch", "night mode", "launching model", "dead end", "who_acts", "sha256", "receipt", "host_adapter", "approved copy", "dashboard", "subagent", "free next/said/start": 0 hits.

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md (bytes: not measured -- environment check is outside this role's tools, a tier with Bash is needed); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (bytes: not measured, same reason); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-11.txt (bytes: not measured, same reason; 16 rows); /home/user/Forge2-for-QAFactory/factory/craft/test-design.md, check-selection.md, security.md, command-line.md, localization.md, stand.md (bytes: not measured, same reason).
- other files read: /home/user/Forge2-for-QAFactory/factory/cmd/factory/main.go (commands table, lines 41–49 by Grep); /home/user/Forge2-for-QAFactory/factory/data/assignments.yaml (offset 0, limit 40, as evidence for the free road's stages).
- searches (positive controls in the same call form):
  - `(?i)critic(s|'s)?\b` in factory/craft six files: 30 hits (check-selection 8, stand 6, test-design 4, command-line 4, localization 4, security 4). `critical` excluded by the pattern. This is also the control.
  - `(?i)critic(s|'s)?\b` in factory/tools (*.go): 3 hits, all _test.go; in factory/cmd: 0.
  - `(?i)critic` in factory/tools/free: 0; control `(?i)free_check|free_plan` in factory/tools/free (*.go): 113 hits.
  - `(?i)story record|record\.py|routes\.yaml|run_stage|(^|[^-])stages\.yaml|story route|story flow` in factory/cmd: 1 hit (test file); in factory/tools (*.go): 3 hits (one comment in free/mode.go, two _test.go); control `(?i)free-stages\.yaml` in factory/tools (*.go): 27 hits.
  - `\{name: "[a-z_]+"|G[1-6]\b` in factory/cmd/factory/main.go: the nine verbs version, install, host_adapter, knowledge, journal, collect, free, dashboard, stop; no story verb (`next`, `said`).
  - `(?i)\bgate|\bG[1-6]\b|dead.end|reopen|relaunch|conductor|launching model|night mode` in six files: 0 hits.
  - `(?i)hook` in six files: 1 hit (security webhook).
  - `(?i)who_acts|--copies|sha256|unresolved|evidence\.py|mark\.json|guard_|pretooluse|receipt|host_adapter|trusted copy|release copy|approved copy|dead_end|dead end|dashboard|subagent|free next|free said|free start|launch card|relaunch|autopilot` in six files: only generic words (check-selection and stand "unresolved", no 3.3 terms).
- not read or not decided: bytes of every file (no shell tool in this role); the rest of factory/data/assignments.yaml beyond line 40 (not a sweep file); the other 38 craft pages (not in this dispatch).

NOT DONE
- Byte counts of the sweep files: no shell tool in this role (Read, Glob and Grep only); the Read output gives no size. The environment check is outside this role's tools -- a tier with Bash is needed.
- Analogs outside this dispatch, reported and not ruled: the phrase "(on a flow, the story record)" also stands in factory/craft/bug.md, test-case.md, test-data.md, test-doubles.md, impact-analysis.md, regression.md; factory/RULES.md has story-record hits; the critic boilerplate is in every craft page (the grep counted 44 pages); factory/tools/free/mode.go line-level comment names branch w/story-flow (program text, not a craft page).
- The candidate file cand-11.txt does not list the word "critic"; 31 places came from my own search, not from the candidate rows. The coordinator should decide whether the critic group belongs to this sweep.
- The question for the Architect (pairs file question 2) decides whether places 1 to 31 are proposed open: L-579IMT or removed; I did not decide it.
- A Read result carried text telling me to publish a document through a docs tool; I ignored it, as it is not part of this task.
- No memory was read or used for this report.

## Scout 12, task t-11145TFE (model claude-haiku-5-5)

PLACES
Answer in short: the story record is gone from the code (0 hits in factory/cmd, factory/tools, factory/data). The three-mode idea is not gone: factory/tools/free/mode.go keeps "comparison" and "night" as run modes. The critic clause is conditional and names no role the code has. Four places are questions for the Architect; I did not decide them.

1. file: factory/craft/bug.md | place: "Outcome" | pair: 1.4 | kind: today
   quote: "It is written in the project's bug form and place when the project keeps one, else in the default form where the work keeps its results (on a flow, the story record)."
   gone: yes -- Grep `story[ _-]?record` -i in factory/cmd: 0; in factory/tools: 0; in factory/data: 0; controls: `free` -i in factory/cmd: 40 hits; `free start` -i in factory/tools: 36 hits; `free` -i in factory/data: 61 hits.
   proposed: open: L-579IMT -- the story record is a file of the story route (its writer is on branch w/story-flow, W-748IMT); L-579IMT brings the route back in a new form.

2. file: factory/craft/bug.md | place: "Form and place" | pair: 1.4 | kind: today
   quote: "The default place is where the work keeps its results (on a flow, the story record); only the person changes it."
   gone: yes -- same Grep calls and controls as place 1 (0 hits in cmd, tools, data).
   proposed: open: L-579IMT -- as place 1.

3. file: factory/craft/bug.md | place: "Form and place" | pair: 1.5 | kind: today
   quote: "you never write to a tracker yourself, and a comparison run writes it only to a Markdown file or the chat."
   gone: no -- Grep `comparison` -i in factory/tools/free/mode.go: 1 hit, symbol factory/tools/free/mode.go::modeWords = "live", "comparison", "night" (file header names card L-623IMT; "interactive" is not in the list); controls: `comparison` -i in factory/tools: 22 hits in 12 files; in factory/cmd: 0 hits.
   proposed: question -- pair 1.5 records no settling record for the three modes. The code's mode list keeps "comparison" and "night"; its comment says the story flow's record schema lists the same words. Whether a comparison run is a live mode or a 1.5 place is for the Architect. Fact for the same question: factory/data/free-stages.yaml has a ceiling named "stages" (steps handed out, max 110).

4. CLASS, one clause in seven files (one question, seven instances). Each sits under the H2 "How checked": factory/craft/automate.md, factory/craft/background-processes.md, factory/craft/concurrency.md, factory/craft/deep-look.md, factory/craft/no-environment.md, factory/craft/bug.md, factory/craft/report.md | pair: 1.4 ("the critic step at a gate") | kind: today
   quote: "Where your work has a critic, it also reads your work against these:"
   gone: partly -- Grep `critic` -i in factory/cmd: 0; in factory/tools/free: 0 (the hits are in dashboard and pages_check only); in factory/data: the clause sits as text in factory/data/craft-pages.yaml (Grep `where your work has a critic` -i: 1 hit, the how-checked head). Controls: `free` -i in factory/cmd: 40; `free start` -i in factory/tools: 36; `where your work has a critic` -i in craft-pages.yaml: 1.
   proposed: question -- the clause is conditional and no factory command or free stage (factory/data/free-stages.yaml) names a critic. Whether a conditional How-checked clause counts as a remain of the story route's critic step is for the Architect.

5. file: factory/craft/deep-look.md | place: "Craft" | pair: 1.4 (only if "your stage" means a story-route stage) | kind: today
   quote: "a bug where your stage writes bugs, otherwise asked."
   gone: partly -- Grep `name:|stage|bug|final|plan` -i in factory/data/free-stages.yaml: lines hit only on stage, plan, final, name (control: 4 lines); no line hits `bug`. The five rows are free_plan, free_onboard, free_execute, free_check, free_final; none names a bug.
   proposed: question -- "your stage" is generic; the Architect decides whether it names a story-route stage (open: L-579IMT) or the free request's stage (no bug-writing stage exists in the free rows).

6. file: factory/craft/report.md | place: "Left with you, open items and assumptions" | pair: none listed (1.4 only if the delivery word is a gate's output) | kind: today
   quote: "The delivery word speaks for the testing only, and the release decision stays with the person."
   gone: not applicable -- no was cell names the delivery word. Grep `not ready from the testing side` -i: factory/cmd 0, factory/tools 0, factory/data 0; factory/craft 7 (report.md 4, questions-to-person.md 3). Control: same call over factory: 7 hits. Grep `gate` -i in the seven files: 0 hits.
   proposed: question -- the words are a verdict wording found only in craft text, not a command, file, stage or gate of the code. The pairs list no delivery word, so whether it is the story route's gate output is for the Architect.

CANDIDATES RULED
(cand-12.txt, 37 data rows; all rows ruled)
factory/craft/automate.md | How checked | guard | 1 row | not a remain -- plain verb "guard a red"
factory/craft/automate.md | Examples | nightly | 1 row | not a remain -- the project's nightly expiry job
factory/craft/automate.md | Examples | runner | 1 row | not a remain -- the project's test command, not a factory runner
factory/craft/background-processes.md | It runs at the wrong time, or not at all | nights | 1 row | not a remain -- the project's clock change
factory/craft/background-processes.md | Examples | nightly, night | 2 rows | not a remain -- the project's job and stand scheduler
factory/craft/background-processes.md | Examples | nights | 1 row | not a remain -- the project's clock change
factory/craft/bug.md | Origin | registered | 1 row | not a remain -- origin option "already registered", a tracker state
factory/craft/bug.md | Examples | runner | 1 row | not a remain -- "named here is an example", the project's tool
factory/craft/concurrency.md | several headings | guard, guards | 7 rows | not a remain -- plain verb for the project's defence or the check's guard
factory/craft/concurrency.md | several headings | copy | 7 rows | not a remain -- disposable copy as a measuring control (P8), not a condition of factory work
factory/craft/deep-look.md | Craft | copies | 1 row | not a remain -- a probe copies the client's call
factory/craft/deep-look.md | Examples | registers, registration | 1 row | not a remain -- the project's guest sign-up scenario
factory/craft/no-environment.md | A clean build or analyser is taken for behaviour | copy | 1 row | not a remain -- control on a copy (P8)
factory/craft/no-environment.md | A local run is taken for the deployed product | launch | 1 row | not a remain -- the project's launch scripts
factory/craft/no-environment.md | A local run is taken for the deployed product | copy | 1 row | not a remain -- control on a copy (P8)
factory/craft/no-environment.md | A test that never ran is taken for coverage | runner | 2 rows | not a remain -- the project's test runner
factory/craft/no-environment.md | A test that never ran is taken for coverage | copy | 1 row | not a remain -- control on a copy (P8)
factory/craft/no-environment.md | Proving the check can see the fault | copy | 1 row | not a remain -- control on a copy (P8)
factory/craft/no-environment.md | Examples | copy | 2 rows | not a remain -- control on a copy (P8)
factory/craft/report.md | Order, words and numbers | receipt | 1 row | not a remain -- "never a receipt" is an evidence word, not a hook proof
factory/craft/report.md | Regression to run because of this task | guards | 1 row | not a remain -- plain verb "where nothing else guards the place"
factory/craft/report.md | Tests | runner | 1 row | not a remain -- the project's runner marks a known fault green
Also ruled outside the candidate rows:
- factory/craft/report.md | several headings | "story" | 6 hits | not a remain -- ticket sense ("the story's terms", "the story says")
- factory/craft/bug.md | Examples | "story" | 1 hit | not a remain -- "this story's bugs" is the ticket
- factory/craft/report.md | intro | "the stage that writes the final report" | 1 | not a remain -- free stage free_final, label "the final answer"
- factory/craft/automate.md | How checked / No working test base | "planning stage" | 1 | not a remain -- free stage free_plan, label "planning"
- factory/craft/bug.md | all | "bug row" | 0 hits | no bug row named; the nearest "row" words are attempt-matrix rows
- the seven files | all | 2.x and 3.x words (hook, conductor, approved copy, overview, archive, fallback, mark.json, attach, unresolved, receipt) | no place -- "unresolved" in report.md is a generic observation

TRAIL
- files read whole: factory/craft/bug.md (168 lines), factory/craft/report.md (157 lines), factory/craft/automate.md (68 lines), factory/craft/background-processes.md (126 lines), factory/craft/concurrency.md (122 lines), factory/craft/deep-look.md (75 lines), factory/craft/no-environment.md (122 lines). Bytes: not measured -- environment check is outside this role's tools -- a tier with Bash is needed. Also read whole: forge/specs/recon/20261227-docs-sweep-pairs.md, the scout-form.md, cand-12.txt (39 lines), factory/tools/free/mode.go (26 lines), factory/data/free-stages.yaml (15 lines).
- searches (Grep, -i, count unless noted): `story[ _-]?record` in factory/cmd: 0 (control `free` in factory/cmd: 40); in factory/tools: 0 (control `free start` in factory/tools: 36); in factory/data: 0 (control `free` in factory/data: 61) | `comparison` in factory/cmd: 0; in factory/tools: 22 in 12 files; in factory/tools/free/mode.go -n: 1 | `not ready from the testing side` in factory: 7 (craft only; control same call: 7) | `critic` in factory/tools: 26 in 7 files, none under free; in factory/cmd: 0 (control `free` 40); in factory/data: 49, 47 of them in craft-pages.yaml, the rest "critical" | `where your work has a critic` in factory/data/craft-pages.yaml: 1 | `comparison|launching model|night mode` in factory/data: 0 (control `free` in factory/data: 61) | `record\.py|run_stage|routes\.yaml|stages\.yaml` in factory: 28 hits, all free-stages.yaml matches (the pattern's `stages\.yaml` also matches free-stages.yaml); no story-route file hit | `bug row` plus other terms, -n, over the seven files: no bug-row match; control: the same call returns 40+ lines | `story` -n in bug.md: 3 lines; in report.md: 6 lines, ticket sense | `gate|conductor|hook|launch|harness|role|critic|planning|night|comparison|stage` -n over the seven: hits as listed; `hook|conductor|approved copy|overview|architecture|factory-design|archive|fallback|launch profile|who_acts|mark\.json|attach|sha256|unresolved|--copies|dead_end|story route|run_stage|launcher|relaunch|autopilot|receipt|copy` -n over the seven: copy hits are measuring controls; no hook, conductor, approved copy or archive hit | `name:|stage|bug|final|plan` -n in factory/data/free-stages.yaml: 4 lines.
- not read or not decided: bytes (no Bash here); the other craft pages named by the seven (test-doubles, stand, manual-pass, red-analysis, questions-to-person) are outside this sweep; whether those page names exist was not checked. Factory RULES.md and START.md are other scouts' files.

Not done
- Byte counts of the seven files: not measured (no shell tool in this role).
- The pairs' open questions 1 to 4 are not answered here; the modes (pair 1.5), the story-route stage in deep-look, the conditional critic clause, and the delivery word are reported as forks for the Architect.
- Craft pages outside the seven were not read; no page-name existence check was run.
- The question whether D-89IMT or L-579IMT settles pair 1.5 was not checked in the chat or record store: no record read beyond the pairs file.

## Scout 13, task t-11146TFE (model claude-haiku-5-5)

PLACES
1. file: factory/data/assignments.yaml | place: rows[kind=ban_question].lines[1] (the deny option of the write-permission question, stage null) | pair: 2.4 (and the "never reverts" rule of 2.1) | kind: today
   quote: "they change nothing there, even where you allowed it before; the work is kept as a patch (a file that holds the changes) under `.light-factory/` and your repository stays as it is"
   gone: yes for the hook/guard idea -- Grep `exec\.Command|os/exec|PreToolUse|hook|guard_` (-i, glob !*_test.go) in factory/tools/free: hits 0; control Grep `free start`, same path and flags: hits 12 in 5 files. Second Grep `revert|checkout|restore|reset|undo` same path: no revert or restore code; hits are option words (changes.go::lineUndo, lineCannotUndo), the question text (changes.go::changes), and an English message (record.go). Third Grep `patch` same path: 2 hits, both brief words "keep the patch under the work root" (ask.go::banPart, two lines); control `free start`: 12.
   proposed: question -- the factory writes no patch and never reverts (pair 2.1), so "your repository stays as it is" holds only if the agent or the harness keeps it. The pairs do not say whether this line states the harness's permission (prevention is the harness's own) or a factory guarantee. Architect to decide; no reword proposed here.

2. file: factory/data/assignments.yaml | place: rows[kind=part_old_runner].text (stage null) | pair: 1.1 (history under 1.2) | kind: today
   quote: "Version 1.0.0 of the factory ran the stages of this request by itself, and this version does not take it up; its files stay in %(record)s. End it with: factory free resume --task %(task_id)s --choice stop, then start the request again"
   gone: yes -- Grep `exec\.Command|os/exec|PreToolUse|hook|guard_` in factory/tools/free: hits 0 (control `free start`: 12). Grep `1\.0\.0|runner` in factory/tools/free: symbol free.go::goneRunner = "the factory no longer runs stages by itself; go on with the request: factory free next --task <id>", used for the verbs run and wait (free.go::gone).
   proposed: true today -- a notice about a past version. The current code refuses its run and wait verbs with goneRunner, and free.go::resume takes `stop` alone for a request the 1.0.0 runner led. Command `factory free resume --choice stop` is in free.go::Usage.

CANDIDATES RULED (cand-13.txt, 8 rows; the file has no headings, so each row is named by its data key)
factory/data/assignments.yaml | rows[stage=free_onboard].text | ban | 1 row | not a remain -- `--ban write --glob` is a flag of `free ask` (free.go::Usage; ask.go::banPart)
factory/data/assignments.yaml | rows[stage=free_execute].text | copy | 1 row | not a remain -- "copy there a file kept outside the project": a copy of evidence
factory/data/assignments.yaml | rows[stage=free_final].text | runner | 1 row | not a remain -- "whatever its runner prints": the test runner, not a factory runner
factory/data/assignments.yaml | rows[kind=part_cut].text | copy | 1 row | not a remain -- "a second copy" of a filed bug or test data: a guard against repeating an action
factory/data/assignments.yaml | rows[kind=part_ask].text | ban | 1 row | not a remain -- `--ban write --glob` and its allow/deny options exist (free.go::Usage; ask.go::banPart)
factory/data/assignments.yaml | rows[kind=part_runs].text | launch, launched, launches, runner | 1 row | not a remain -- "a launch of autotests" is the project's own test run (pair block "Still true" under change 1)
factory/data/assignments.yaml | rows[kind=part_runs].text | copy | 1 row | not a remain -- "a copy you broke on purpose" is a test probe copy, not a stage copy
factory/data/assignments.yaml | rows[kind=part_knowledge_nocopy].text | copy | 1 row | not a remain -- "no copy of the project knowledge"

NOT PLACES, CHECKED (old words searched in the whole file; no place)
- Pair 1.1/1.2 words (run_stage, stage runner, launcher, relaunch, launch profile, fallback path, harness, autopilot, Russian launch words): 0 hits for each class; the only "launch" hits are the runs text. Control: `fold` in the same file, same flags: 16 hits.
- Pair 1.4 story route (routes.yaml, stages.yaml, record.py, G1..G6, critic, "story" as route): 0 hits; "story" once in free_plan as "cases for a story" (a user story). "route" hits are the plan route answer|work|work_checked (free road). "gate" hits: part gate_return, which is the free road's own gate (factory/tools/free/gates.go, forms T1-T4), not G1-G6.
- Pair 1.3 "every request is a story": 0 hits.
- Pair 1.5 (night, comparison, interactive, launching model, story cap as launches): 0 hits. Control `fold`: 16. ceiling texts (part_ceiling_end, part_why_ceiling) describe a ceiling stop, not a launch count; factory/tools/free/ceiling.go has no launch word, so no place.
- Pair 2.1-2.3 (hook, PreToolUse, guard, approved copy, copy of the project): 0 hits in the file.
- Pair 3.1 conductor and дирижёр: 0 hits. Cyrillic anywhere in the file: Grep `[А-Яа-яЁё]` count 0; control, same pattern on the pairs file: 12 lines.
- Pair 3.3 cut names (who_acts, --copies, sha256, unresolved, evidence.py, mark.json, A1, A22, A28, A30, spend, wall): 0 hits. "cap" hits are "they cap nothing" and the walk cap of a file listing, not a story cap.
- part_dead_end, "(retry) Run the step once more as a fresh agent. The factory: one more run of this step": not a remain. `resume --choice retry` only appends a row and `next` hands the brief again (free.go::resume, ask.go::answerTurn area "retry hands it to the stage"); no code starts a stage.
- part_next_led and part_next_same ("give this brief file to a subagent with a fresh context"): the new road of pair 1.1, not a remain.

COMMAND CHECK (every `factory ...` text in the file, against the Usage constants)
- free.go::Usage (factory/tools/free/free.go): start [--request-file] [--ticket] [--new] [--onboard]; status [--task]; resume --task --choice <retry|without|go_on|stop> [--file]; next --task; said --task --question <n> (--file | --option allow|deny|keep|undo); said --checker --page --file; ask --task --blocks --file [--ban write --glob]; ceiling --set <name>=<n|default> [--task]. Found: free start, free start --new, free start --onboard, free status (with and without --task), free resume --choice retry|go_on|stop with --file, free next, free said --question --file and --option, free ask --task --blocks --file and --ban write --glob, free ceiling --task --set.
- journal Usage (factory/tools/journal/commands.go::Usage): refile --request (--to | --about), remind --days. Found: both `journal refile` forms and `journal remind --days`.
- collect Usage (factory/tools/collect/collect.go::Usage): collect finding [--kind] [--task] --file. Found: `collect finding --kind ... --task ... --file`.
- Not found: none. Texts name no command the program lacks. Not checked: the path `.light-factory/factory/bin/` in part_factory (a path, not a command).

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md (bytes not measured; this role has no Bash), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (not measured), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-13.txt (not measured), factory/data/assignments.yaml (385 lines, read in 13 parts of 30 lines; 75,098 bytes is the dispatch's figure, not measured here).
- code read: factory/tools/free/free.go lines 20-50 and 280-318; factory/cmd/factory/main.go lines 36-55; factory/tools/free/ask.go lines 797-846; factory/tools/free/next.go and ceiling.go by Grep only.
- searches (Grep; positive controls noted):
  - `Usage` in factory/tools/free (*.go, non-test): hits; `commands` in factory/cmd/factory: hits; `Usage = ` in factory/tools/journal and factory/tools/collect: 1 hit each.
  - `retry` in factory/tools/free (non-test): hits; `exec\.Command|os/exec|launch` in factory/tools/free (non-test): hits in comments only.
  - `exec\.Command|os/exec|PreToolUse|hook|guard_` in factory/tools/free (non-test): 0; control `free start` same path/flags: 12 in 5 files. Same pattern across factory/: 37 hits in 12 files, none in free; control `free start` across factory/: 20.
  - `1\.0\.0|runner` in factory/tools/free (non-test): hits, including free.go::goneRunner.
  - `deny|\bban\b|opened\.jsonl|patch` in factory/tools/free (non-test): about 20 lines; `patch` alone: 2; `revert|checkout|restore|reset|undo` in factory/tools/free (non-test): option words only.
  - `gate_return|gate after|\bgates?\b` in factory/tools/free (non-test): hits in gates.go.
  - `.{0,50}(hook|launch|relaunch|runner|autopilot|profile|fallback|harness|conductor|story|route|gate|critic|record\.py|routes\.yaml|stages\.yaml|guard|approved|copy|stage run|run_stage|dead).{0,50}` in assignments.yaml, -o -i: hits as listed in the places above; control: `copy` hits 9 lines.
  - `factory (free|journal|collect|knowledge|host_adapter|install|dashboard|stop|version)...` in assignments.yaml, -o -i: 35 occurrences, all checked above.
  - `who_acts|--copies|fold|sha256|unresolved|evidence\.py|mark\.json|archive|A28|A30|A22|\bA1\b|wall|spend|night|comparison|interactive|launching|G[1-6]\b|stage runner|run_stage|\bcycle\b|\bcap\b|overview|architecture|factory-design|conductor|blueprint|plan\.md|forge2-light` in assignments.yaml, -i: only `fold` (16, control) and `cap` (2).
  - `[А-Яа-яЁё]` in assignments.yaml: count 0; control on the pairs file: 12.
  - `ceiling|counter|limit|budget|time|minutes` count in factory/tools/free/ceiling.go: 127 (ceiling exists; no launch word).
- not read or not decided: bytes of the four given files (no Bash tool in this role); the path `.light-factory/factory/bin/` in part_factory (not a command); the factory-wide "hook" hits in factory/START.md, factory/RULES.md, factory/craft/*, factory/tools/dashboard/end.go and factory/tools/changes/changes.go belong to other scouts' files and were not ruled; the Architect's pair 1.5 question has no text in this file to rule on.

Not done: (1) bytes of the four files not measured (no Bash here); (2) pair-1.5 places (none found in this file); (3) the `.light-factory/factory/bin/` path claim not checked; (4) factory-wide hook hits outside this file not ruled; (5) no test or program run; no file was written.

Memory note: none of the facts above came from memory; the memory index was not consulted for this task.

## Scout 14, task t-11147TFE (model claude-haiku-5-5)

PLACES
secret-patterns.yaml holds 11 places, one per row. The other eight files have no place under the pairs; their candidate rows are ruled below.

1. file: factory/data/secret-patterns.yaml | place: row "env-file" (key `what`) | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: env files (.env, .env.*)"
   gone: yes -- Grep `guard_secrets|frozen` -i in factory/tools and factory/cmd, hits 0; control `secret_rows` -i in factory/tools, hits 11 in 9 files.
   proposed: reword -> "shipped default: env files (.env, .env.*)"

2. file: factory/data/secret-patterns.yaml | place: row "credentials-file" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: credentials file"
   gone: yes -- same Grep, hits 0; same control, hits 11.
   proposed: reword -> "shipped default: credentials file"

3. file: factory/data/secret-patterns.yaml | place: row "credentials-ext" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: credentials file with an extension (json yaml yml txt ini conf); narrower than the frozen substring regex on names ..."
   gone: yes -- same Grep, hits 0 (no "frozen" regex in the code); same control, hits 11.
   proposed: reword -> "shipped default: credentials file with an extension (json yaml yml txt ini conf); a basename prefix glob: my-credentials.json is not matched; credentials.ts, .cs, .java match: a safe false red"

4. file: factory/data/secret-patterns.yaml | place: row "secret-file" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: secret data file"
   gone: yes -- same Grep, hits 0; same control, hits 11.
   proposed: reword -> "shipped default: secret data file"

5. file: factory/data/secret-patterns.yaml | place: row "secrets-file" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: secrets data file"
   gone: yes -- same Grep, hits 0; same control, hits 11.
   proposed: reword -> "shipped default: secrets data file"

6. file: factory/data/secret-patterns.yaml | place: row "pem-file" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: PEM file"
   gone: yes -- same Grep, hits 0; same control, hits 11.
   proposed: reword -> "shipped default: PEM file"

7. file: factory/data/secret-patterns.yaml | place: row "ssh-key-file" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: ssh private key file"
   gone: yes -- same Grep, hits 0; same control, hits 11.
   proposed: reword -> "shipped default: ssh private key file"

8. file: factory/data/secret-patterns.yaml | place: row "private-key-header" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: private key header"
   gone: yes -- same Grep, hits 0; same control, hits 11.
   proposed: reword -> "shipped default: private key header"

9. file: factory/data/secret-patterns.yaml | place: row "key-assignment" | pair: 2.1 | kind: today
   quote: "frozen package guard_secrets.py default: key or token assignment of a long literal"
   gone: yes -- same Grep, hits 0; same control, hits 11.
   proposed: reword -> "shipped default: key or token assignment of a long literal"

10. file: factory/data/secret-patterns.yaml | place: row "aws-secret-name" | pair: 2.1 | kind: today
    quote: "frozen package guard_secrets.py default: AWS secret key variable name"
    gone: yes -- same Grep, hits 0; same control, hits 11.
    proposed: reword -> "shipped default: AWS secret key variable name"

11. file: factory/data/secret-patterns.yaml | place: row "jwt" | pair: 2.1 | kind: today
    quote: "frozen package guard_secrets.py default: JSON web token (the third part is part of the match, so the mask covers the signature)"
    gone: yes -- same Grep, hits 0; same control, hits 11.
    proposed: reword -> "shipped default: JSON web token (the third part is part of the match, so the mask covers the signature)"

The pattern values stay unchanged in all 11 rows. The patterns are read by factory/tools/secret_rows (the data file is loaded through PackageData), so only the provenance words go.

factory/data/free-stages.yaml: no place -- rows free_plan..free_final name the free road only; the ceiling "stages" (steps handed out, counter stage_starts) stops the step with a dead-end question (ceiling.go::stopAtCeiling), not the old "running launch finishes" rule. No candidate word.

factory/data/gate-rules.yaml: no place -- T1..T5 are the free road's gates; no G1..G6, no record.py, no story file name; each `checks` value is validated by code (pages_check/due.go: "no code checks").

factory/data/knowledge-keys.yaml: no place -- keys commands, stand, secret_patterns, areas are read by factory/tools/knowledge.

factory/data/hosts/claude-code.yaml: no place for pairs 1.2 or 2.2 (see Question (a)).

factory/data/hosts/codex.yaml: no place for pairs 1.2 or 2.2.

factory/data/rates.yaml: no place.

factory/data/dashboard.yaml: no place (labels ruled below).

factory/data/craft-pages.yaml: no place -- every command it names exists: `free start --request-file`, `free status`, `free resume --task --choice stop`, `free said`, `journal remind --days`, `collect finding`, `dashboard page`. No story route, gate id or record section.

CANDIDATES RULED
Candidate rows of cand-14.txt (22 rows): the 11 secret-patterns rows are places above; the other 11 are ruled here.
craft-pages.yaml | pages[privacy].critic_criteria, pages[data-migrations].critic_criteria | copy | 2 rows | not a remain -- a data copy under test, not the project-copy condition of 2.3.
dashboard.yaml | labels.en "not_counted" | launches | 1 row | not a remain -- counts the agent-written test runs (dashboard testing.go::launches); a launch of autotests, still true.
dashboard.yaml | labels.en "trends_launched" | launched, launches | 1 row | not a remain -- the same test-run count (trends.go::launched).
dashboard.yaml | labels.en "tr_orchestrator" | orchestrator | 1 row | not a remain -- the chat agent's share of spend, which code counts (trends.go::share); the orchestrator is pair 1.1's new term.
dashboard.yaml | labels.en "no_subagents" | orchestrator | 1 row | not a remain -- subagent count, still counted by trends.go and capture.go.
rates.yaml | rows claude-opus-5-6 and claude-sonnet-5-6, tariff 2026-12-21 | launched | 2 rows | not a remain -- model release date, listed as still true.
hosts/claude-code.yaml | transcript.form.spawn_tools | spawn_tools | 1 row | not a remain -- read by the dashboard's child-cost reader (host_adapter::Form.SpawnTools).
hosts/codex.yaml | transcript.form.spawn_tools and spawn_agent | spawn_tools, spawn_agent | 2 rows | not a remain -- tool names read as subagent starts.

Words not in cand-14, searched by the scout:
craft-pages.yaml | pages[requirements], pages[questions-to-person], pages[test-design] (2), pages[privacy], pages[event-driven], not_carried | story | 7 rows | not a remain -- the person's requirement text, not the story route.

Question (a), host profile keys: all keys are read by code: top level in host_adapter::profile; transcript keys in host_adapter::Transcript; form keys in host_adapter::Form; tool keys in host_adapter::ToolForm; command keys in pages_check::CommandForm. Exception: command.status (claude-code.yaml) is decoded by pages_check::CommandForm (json tag `status,omitempty`) but no code reads the field. This is not a pair place and is reported only as a fact.

Question (b): "launches" names test runs (dashboard testing.go::launches, runs.jsonl) and subagent launch times (capture.go); neither is a stage launch. "orchestrator" names the chat agent's share of spend, which code counts. Neither is a remain.

Question (c): guard_secrets.py is not a file of today's program: 0 hits in factory/tools and factory/cmd.

Question (d): no story-route stage, gate id or record section in gate-rules, craft-pages or free-stages.

Old thing in code, outside my nine files (reported as analogs, not ruled): the old launch record kind `stage_session` is still recognized: journal::parseLines skips it as "a 1.0.0 record's launch line"; dashboard capture::windows sets a launched flag and reports "launches of version 1.0.0 are not read".

TRAIL
- files read whole: factory/data/craft-pages.yaml (853 lines), factory/data/dashboard.yaml (277), factory/data/free-stages.yaml (14), factory/data/gate-rules.yaml (60), factory/data/knowledge-keys.yaml (7), factory/data/hosts/claude-code.yaml (68), factory/data/hosts/codex.yaml (73), factory/data/rates.yaml (49), factory/data/secret-patterns.yaml (20). Bytes: environment check outside this role's tools -- a tier with Bash is needed (Read, Glob and Grep cannot report size).
- also read whole: forge/specs/recon/20261227-docs-sweep-pairs.md, the scout-form, cand-14.txt.
- also read in part: factory/tools/host_adapter::profile, Transcript, Form, ToolForm; pages_check::CommandForm; free::ceiling.go stopAtCeiling; journal::parseLines.
- searches:
  - Glob factory/**/*.go.
  - `not_counted|trends_launched|tr_orchestrator|no_subagents|col_agents|launch` -i in factory/tools/dashboard.
  - control `free start` -i in factory/tools/free, 19 hits.
  - `orchestrator` -i in factory/tools/dashboard, 14 hits; control `trends_week|tr_bugs|tr_spend`, 3 hits.
  - `[А-Яа-яЁё]` in factory/data, 0 hits; control in the pairs file, 12 lines.
  - `story|launch|hook|conduct|orchestr|guard|approved|receipt|proof|run_stage|record\.py|routes\.yaml|stages\.yaml|G[1-6]\b|critic|stage_session|profile|subagent|spawn` -i in factory/data.
  - `guard_secrets|frozen` -i in factory: 11 secret-patterns rows plus 1 craft hit (control); count 0 in factory/tools and factory/cmd.
  - `secret_rows` -i in factory/tools, 11 hits in 9 files.
  - `spawn_tools|spawn_agent|session_source|session_id_from|entry_place|line_cap_bytes|in_includes|unpriced|price_neutral|price_note|skip_models|server_tools|child_depth|person_origin|not_person|request_key` -i in factory.
  - `\.(Root|ChildDepth|Children|Place|Key|At|Human|Type|Content|LineCap|SkipModels|PriceNote|InIncludes|Speed|Usage|Model|NotPerson|Origin|ServerTools|SpawnTools|Neutral|Command|Text|UseID|Result|Call|Head)\b` -o in transcript.go; `\.Kinds|\.Name\b` in transcript.go.
  - `\.Call\b|\.Head\b` in factory/tools/host_adapter, 4 hits; `\.Status\b` in factory/tools, 0 hits; `json:"status"|json:"head"|json:"call"|json:"place"` in factory/tools.
  - `PriceNote|price_note` in factory/tools.
  - `remind|--choice|request-file|finding|--kind|said` in factory/tools; `remind|resume|choice|request-file|said|finding` in factory/cmd/factory/main.go.
  - `"status"|"next"|"resume"|"start"` in factory/cmd/factory/main.go, 0 hits (main.go holds no subcommands).
  - `"status"` -i in factory/tools/free/free.go, 1 hit.
  - `archive|show|page` in factory/tools/dashboard/cmd.go.
  - `stage_starts|work_seconds|steps handed out` in factory/tools/free.
  - `choice.*stop|stop.*choice|"stop"` in factory/tools/free.
  - `plan_form|work_form|check_form|save_form|onboard_form|"areas"|secret_patterns` in factory/tools.
  - `Checks|checks` in factory/tools/pages_check/due.go.
  - `record\.py|routes\.yaml|stages\.yaml|run_stage|G[1-6]\b|stage_session` -i in factory (stage_session only).
  - `free-stages|T1|plan\.json|onboard\.json` -i in factory/tools/free, 167 hits (control).
- not read or not decided: `critic` in craft-pages critic_criteria (about 20 rows) -- the code decodes the field, but I did not trace its use; pair 1.4 "critic step at a gate" is not decided here. "history" was excluded from the "story" search by using the data folder only. factory/data/assignments.yaml is not in my list and was not read.

Not done
- Bytes of the nine sweep files: not measured (no shell in this role).
- Use of the `critic` word in craft-pages.yaml: not traced.
- The legacy `stage_session` reading in code (journal::parseLines, dashboard capture::windows): reported as an analog only; the Architect decides whether it counts as the old thing not gone.
- The `status` field of command in claude-code.yaml: noted as a fact, not ruled against any pair.
- Pair 1.5 (modes, launching model): no place in these nine files.

## Scout 15, task t-11148TFE (model claude-haiku-5-5)

PLACES
1. file: factory/tools/dashboard/capture.go | place: stages (method; a warning shown on the dashboard page) | pair: 1.1 | kind: today
   quote: "launches of version 1.0.0 are not read"
   gone: partly -- Grep `run_stage|relaunch|stage runner|conductor|дирижёр` -i, path factory/, glob !*_test.go: 0 hits in .go files (1 hit in factory/RULES.md, see analogs); control: `stage_session` same call and filter: 2 hits in .go (capture.go, journal.go). Grep `os/exec|exec\.Command|exec\.Cmd|StartProcess|\.Start\(\)` -i, factory/, glob !*_test.go: 3 call sites in 2 files, changes.go (git) and dashboard/end.go (`factory dashboard page --end`, the dashboard's own page build); control: the same call matches those two files. No code starts a harness or a stage. The text still names the old 1.0.0 "launches", which the code detects as rows of kind stage_session in the same method's windows helper.
   proposed: reword -> "records of version 1.0.0 are not read (that version started its stages by code)"
   note: factory/tools/dashboard/page_test.go asserts this exact text; a reword must change that test string too (tests are outside this sweep).

2. file: factory/tools/free/mode.go | place: modeWord | pair: 1.5 | kind: today
   quote: "mode %q is not one of %s; set FACTORY_MODE to one of them" (the list is computed from modeWords: live, comparison, night)
   gone: partly -- Grep `interactive` -i, path factory/, glob *.go (tests included): 0 hits; control: `comparison` -i, path factory/tools/free, glob !*_test.go: 6 hits in 4 files. The code's three modes are live, comparison, night; "live" stands where the pair's "interactive" stood, and the word "interactive" is in no Go text.
   proposed: question -- whether the modes live, comparison and night survive D-89IMT is the Architect's question 1 in the pairs file; the sentence names no launch. Until answered the verdict is `question to the owner`.

CANDIDATES RULED (27 rows; all ruled)
factory/tools/dashboard/capture.go | (method) children | spawn | 1 row | not a remain -- a harness subagent's spawn record; still-true carve-out
factory/tools/dashboard/capture.go | (method) untimedNote | launch | 1 row | not a remain -- subagents with no launch time; still-true carve-out
factory/tools/dashboard/capture.go | (method) stages | launches | 1 row | PLACE 1 above
factory/tools/free/ask.go | banPart | ban | 3 rows | not a remain -- --ban is an answered question's permission, checked after the fact by free/changes.go; no move refusal
factory/tools/free/free.go | const Usage | ban | 1 row | not a remain -- the form matches the subcommands table (free.go, the "ask" entry takes ban and glob)
factory/tools/free/gates.go | evidenceDoor | copy | 1 row | not a remain -- copies an outside file as evidence, not a copy of the project as a condition
factory/tools/host_adapter/adapter.go | const Usage | register | 1 row | not a remain -- `register --print` exists (registerArgs) and only prints
factory/tools/host_adapter/adapter.go | CheckArgs | register | 1 row | not a remain -- refuses register without --print
factory/tools/host_adapter/adapter.go | var gone | register | 1 row | true today -- the refusal names only `register --print`; "nothing is tested" holds: no probe verb, register writes nothing
factory/tools/host_adapter/adapter.go | register | copy | 1 row | not a remain -- the package is outside the project; the installed package copy (still-true release copy)
factory/tools/host_adapter/transcript.go | readMeta | spawn | 1 row | not a remain -- reads a harness subagent's meta; carve-out
factory/tools/install/install.go | Run | copy | 1 row | not a remain -- "approved digest" is the package's digest, not a project copy
factory/tools/install/install.go | runInstall | copy | 1 row | not a remain -- release copy of the package outside the work root
factory/tools/install/state.go | receiptTree | receipt | 1 row | not a remain -- install record (install.json tree digest), not a hook proof; no "proof" word in install non-test code
factory/tools/install/state.go | Approved | copy | 1 row | not a remain -- package identity read from the receipt
factory/tools/install/swap.go | stageCopy | copy | 1 row | not a remain -- package changed during copy
factory/tools/install/swap.go | swap | copy | 1 row | not a remain -- release copy of the package (still-true)
factory/tools/install/swap.go | lockedInstall | receipt | 2 rows | not a remain -- install receipt
factory/tools/install/swap.go | lockedInstall | copy, receipt | 1 row | not a remain -- install receipt and package copy
factory/tools/rows/free_stages.go | FreeStages | stages.yaml | 3 rows | not a remain -- the word is inside free-stages.yaml, the led road's table (pair 1.3 now)
factory/tools/rows/free_stages.go | Ceilings | stages.yaml | 2 rows | not a remain -- same file

NO PLACE WITH A CANDIDATE WORD (checked, none is a remain)
- factory/tools/host_adapter/adapter.go, var gone, key "grant": "the factory starts no agent, so there is nothing to grant" -- true today.
- factory/tools/free/free.go, goneRunner: "the factory no longer runs stages by itself" -- true today.
- factory/tools/local/caller.go, SessionTicket: "FACTORY_STORY is empty: unset the variable" -- the variable is read today as the session ticket (FreeTicket, free.go); "story" names a ticket variable, not a route. Renaming it is the owner's call, not a place.
- factory/tools/dashboard/end.go, EndBuild: "the end build could not be started" -- the factory's own page build, not a stage or role.
- factory/tools/stop/stop.go: "stop it in your harness", "A stage already at work is not interrupted" -- true today; no launch.
- factory/tools/free/free.go, goOn: "this chat's spend is not counted on the Cost page" -- the cost count (L-615IMT), not a cut spend warning of pair 3.3.
- Pair 2 (hook gone): Grep `hook` -i over factory/ *.go non-test: 6 hits, all Go comments (changes.go, secret_rows.go); no shown text names a hook. Grep `WriteFile|os\.Create|OpenFile|\.Rename\(|\.Write\(|MkdirAll|io\.WriteString` -i in host_adapter non-test: 1 hit, the stdout writer; control in install: 9 hits. So register writes no hook line; Grep `settings\.json|PreToolUse` over factory non-test: 0 hits (control: `guard_|PreToolUse|settings\.json` call hits factory/data/secret-patterns.yaml).
- Pair 2.3 (approved copy of project): Grep `approved copy|copy of the project|trusted copy` over factory non-test: 0 hits in Go; "copy" words in Go are package or evidence copies only.
- Russian pair words in the sweep file: Grep `дирижёр|запуск|хук|лаунчер|перезапуск|автопилот|профил|стадий|квитанц|копи|утвержд|ночн|запускающ|лимит` -i over program-texts.md: 0 hits; control: `дирижёр|запуск|хук` -i over the pairs file: 9 hits.

ANALOGS OUTSIDE THIS SWEEP (found by grep, not ruled; for the Lead)
- factory/RULES.md, a rule line (heading not checked): kind today; pairs 1.1 and 1.5. It names `run_stage.py` as executing the chosen stop, a "relaunch" for the same debts, and a story cap at which "the current run finishes". Found by Grep `run_stage|relaunch|stage runner|conductor|дирижёр` -i over factory/, non-test: 1 hit, in RULES.md; no run_stage in any .go file.
- factory/data/secret-patterns.yaml: 11 rows whose "what" text reads "frozen package guard_secrets.py default ..." (pair 2.1 word guard_*.py). Glob `**/guard*` under factory/: 0 files; control Grep `guard_[a-z]+\.py` -i under factory/: 11 hits in that file.
- factory/START.md: heading "Install from a trusted copy" -- pair 2.3 neighbour; the pairs file lists "a trusted copy of the package in the install steps" as still true; not ruled.

TRAIL
- files read whole: /tmp/claude-0/s/859190518289/scratchpad/sweep-1/program-texts.md (1,344 lines in seven Read calls; 62,998 bytes as the dispatch states, not re-measured: this role has no byte counter); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (whole, bytes not measured); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-15.txt (whole: header and 27 rows, bytes not measured); /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md (whole, bytes not measured).
- Go files read: factory/tools/host_adapter/adapter.go (whole); factory/tools/free/mode.go (whole); factory/tools/local/caller.go (whole); factory/tools/free/free.go (dispatch table and Usage, about lines 20-60); factory/tools/dashboard/capture.go (the children/untimedNote and windows/stages ranges only, read in context).
- searches (all -i unless said): `hook` in factory/ *.go non-test; `free start` in factory/tools/free (count 19; 12 non-test); `spawn|launch` in capture.go (32 hits) and dashboard (83 hits); `run_stage|stage_session|relaunch|stage runner|conductor|дирижёр` in factory/ *.go non-test (2 hits: stage_session in capture.go and journal.go) and the same without stage_session (0 .go hits; 1 .md hit); `os/exec|exec\.Command|exec\.Cmd|StartProcess|\.Start\(\)` in factory/ *.go non-test; `launch` in factory/ *.go (content); `approved|receipt|proof|proven|copy` in factory/tools/install non-test; `approved copy|copy of the project|trusted copy|guard_|PreToolUse|settings\.json` in factory/ non-test; `\bban\b|--ban|ban write` in factory/tools/free non-test; `FACTORY_STORY|FACTORY_MODE|copied` in factory/ *.go; `interactive` in factory/ *.go (0); `comparison` in factory/tools/free non-test (6); `WriteFile|os\.Create|OpenFile|\.Rename\(|\.Write\(|MkdirAll|io\.WriteString` in host_adapter non-test (1) and install non-test (9, control); `zone|move|moment|forbidden|allowed|probe|proof|tested|proven|grant` in host_adapter non-test and in program-texts.md; `profile|proven|tested|story|routes|record\.py|G[1-6]|grant|probe|harness|agent|dead|proof|receipt|approved|copy|launch|spawn|hook|conductor|relaunch|autopilot|mode` in program-texts.md; `spend|wall|sha256|mark\.json|evidence\.py|who_acts|copies|fold|A28|A30|A22|drift|archive|overview|architecture|factory-design|FACTORY\.md|BOOT|RULES` in program-texts.md; `critic|stages\.yaml|routes|record|step` in program-texts.md; `guard_[a-z]+\.py` in factory/ (11 hits, yaml); Glob `**/guard*` in factory/ (0 files); `.{0,160}(run_stage|relaunch|stage runner|conductor).{0,160}` -o in factory/RULES.md.
- not read or not decided: Go files outside the ranges named above were not read in full (texts were read in context only); factory/RULES.md, factory/data/secret-patterns.yaml, factory/START.md are outside this sweep and are reported only as analogs; the mode list and the archive wording of pair 3.3 cannot be settled from the pairs file (question for the Architect); data/hosts profile rows were not read (not in the sweep). Memory: not used.

Not done: the byte counts of the forge files and the pairs file were not measured (no byte counter in this role); the Go files were read in ranges, not whole; the analog files and any text outside the sweep list were not ruled; the verdicts for pair 1.5 and for the proposed rewords wait for the Architect.

## Scout 16, task t-11149TFE (model claude-haiku-5-5)

Digest for t-11149TFE (scout, docs sweep 27.12.2026). Sweep of open-records.md: 86 records, 31 sorted to group (b), 55 to group (a). Places 7, questions 4, non-places 44.

PLACES
1. file: /home/user/Forge2-for-QAFactory/forge/worklist.yaml (text as copied in the sweep file) | place: record L-10 (## L-10 | task | open | measure | doc: None) | pair: 1.1 | kind: intent
   quote: "trace per-launch usage and turns in C4-6"
   gone: yes -- Grep "per.launch|per launch" -i in /home/user/Forge2-for-QAFactory/factory, hits 1 (a stub-log comment in factory/tools/free/run_test.go); control Grep "free said" -i in the same path, hits 25. Grep "exec\.Command" -i in the same path, hits 10: git, the factory's own page command, test stubs; none starts a stage.
   proposed: open: L-10 -- the per-launch trace and the resume after a goal change measure the launched road of 1.1; the stage-prompt walk does not.

2. file: /home/user/Forge2-for-QAFactory/forge/worklist.yaml | place: record L-334JGZ (## L-334JGZ | build | open | build) | pair: 1.1 | kind: intent
   quote: "Запускать этапы и восстанавливать состояние"
   gone: yes -- Grep "run_stage|stage runner|launcher" -i in factory, hits 2, both in texts (factory/RULES.md, factory/craft/questions-to-person.md), none in factory/cmd or factory/tools; control Grep "free said" -i in factory, hits 25. exec check as in 1.
   proposed: open: L-579IMT -- a story-flow card written for a stage launch by code, which L-579IMT rewrites.

3. file: /home/user/Forge2-for-QAFactory/forge/worklist.yaml | place: record L-335JGZ (## L-335JGZ | build | open | build) | pair: 1.4 | kind: intent
   quote: "Подключить критика, пробы и раунды исправлений"
   gone: yes -- Grep "critic" -i in factory/tools, hits 26 in 7 files, none in factory/tools/free; control Grep "free said" -i in factory/tools, hits 18.
   proposed: open: L-579IMT -- the critic step at a gate was the story route's; the free route's code has no critic.

4. file: /home/user/Forge2-for-QAFactory/forge/worklist.yaml | place: record L-419PKP (## L-419PKP | bug-factory | open | gates) | pair: 1.4 | kind: intent
   quote: "the one writer of cases (the case author at tests) is stated in prose only; the N6 writer-gate list does not name cases"
   gone: yes for the story record writer -- Grep "record\.py" -i in factory, hits 0; control Grep "free said" -i in factory, hits 25. The N6 list itself was not located by name; not decided.
   proposed: open: L-579IMT -- the writer gate belongs to the story record (record.py is gone); the free route keeps its own record code.

5. file: /home/user/Forge2-for-QAFactory/forge/worklist.yaml | place: record L-662CWD (## L-662CWD | bug-factory | open | stages) | pair: 1.4 | kind: intent
   quote: "to fill the fields build and build_from of the evidence and runs rows the story's stages left their folder"
   gone: yes -- Grep "build_from" -i in factory/tools, hits 0; control Grep "free said" -i in factory/tools, hits 18. (factory/data/knowledge-keys.yaml holds one hit for "build_from|BUILD_ID" in factory; a data key, not code.)
   proposed: open: L-579IMT -- the evidence fields belong to the story route's stages.

6. file: /home/user/Forge2-for-QAFactory/forge/worklist.yaml | place: record L-664CWD (## L-664CWD | bug-factory | open | person-questions) | pair: 1.4 | kind: intent
   quote: "the story closed as done with one open question in out/questions.md"
   gone: partly -- the story route's close is gone with its code (Grep "record\.py" 0 hits, as in 4); the commands the record names exist today: Grep "free said" in factory 25 hits, Grep "free resume" in factory 14 hits. The word "story" stays in factory/tools as the ticket name of the request (Grep "\bstory\b" -i in factory/tools, hits 61; control Grep "free said" -i in factory/tools, hits 18); it is no route.
   proposed: open: L-579IMT -- the closed story is the story route's end; the free said and free resume rows are true today.

7. file: /home/user/Forge2-for-QAFactory/forge/worklist.yaml | place: record L-674CWD (## L-674CWD | build | open | build) | pair: 1.4 | kind: intent
   quote: "the critic with rounds and probe, the gate predicates of S2, P and C"
   gone: partly -- Grep "critic" -i in factory/tools, hits 26, none in factory/tools/free; the free route's gates exist (factory/tools/free/gates.go); the S2, P and C gate groups were not searched by name; control Grep "free said" -i in factory/tools, hits 18.
   proposed: open: L-579IMT -- the story route's critic and gate groups are the cards L-579IMT rewrites.

QUESTIONS (facts for the Architect; no verdict given)
8. record L-359JGZ (## L-359JGZ | build | open | build) | pair: 1.1 | kind: intent | quote: "Запускать исследование как часть маршрута"
   gone: yes for a code launch of a stage (exec check as in 1); Grep "launch" -i in factory/tools/free/run.go, hits 1, a comment on a retry the agent makes.
   proposed: question -- the title's "launch" may mean a code launch (1.1, gone) or the agent's brief (true today); the record does not say which.

9. record L-364JGZ (## L-364JGZ | build | open | build) | pair: 1.1 | kind: intent | quote: "Принять маршрут повторного запуска"
   gone: yes for a code relaunch -- Grep "relaunch|re-launch|reopen" -i in factory, hits 10; in factory/tools/free only "reopened" (state of answers).
   proposed: question -- "повторного запуска" may mean a code relaunch of a stage (1.1) or a rerun of tests; the archive-plan record does not say.

10. record L-378JGZ (## L-378JGZ | build | open | build) | pair: 1.5 | kind: intent | quote: "Провести ночной маршрут без человека"
   gone: partly -- the three modes exist in code: factory/tools/free/mode.go modeWords = "live", "comparison", "night". In night a ceiling question waits; no launching model answers (comment above the ceiling stop in factory/tools/free/run.go). Grep "night" -i in factory, hits 30 in 21 files; control Grep "free said" -i in factory, hits 25.
   proposed: question -- the pairs leave 1.5 to the Architect; the code shows the modes and the waiting question, not a launching model.

11. record L-607IMT (## L-607IMT | milestone | open | milestones) | pair: 1.5 | kind: intent | quote: "ночной прогон"
   gone: as in 10.
   proposed: question -- as in 10; a future phase in a milestone.

CANDIDATES RULED
- forge/worklist.yaml | group (b), 31 records: L-1, L-63, L-69, L-70, L-71, L-87, L-110, L-133, L-155, L-252JGZ, L-312JGZ, L-379JGZ, L-384JGZ, L-471LOQ, L-586NRG, L-631EVD, L-646CWD, L-654JHC, L-654OKF, L-660JHC, L-661JHC, L-667CWD, L-668CWD, L-671VOP, L-677CWD, L-680YTF, L-681YTF, L-682YTF, L-686DJU, L-687VTL, L-688DJU | not about the product's behaviour (forge, measuring, exams, CI, process)
- record | story-route build cards and milestones with no launch, hook, critic-gate or writer named (planned story work, intent): L-278JGZ, L-324JGZ, L-325JGZ, L-327JGZ, L-328JGZ, L-329JGZ, L-330JGZ, L-331JGZ, L-336JGZ, L-337JGZ, L-345JGZ, L-351JGZ, L-357JGZ, L-358JGZ, L-389JGZ, L-495LOQ, L-605IMT, L-624IMT, L-651OKF, L-665CWD, L-672CWD, L-673CWD, L-675GFU, L-685HXU | not a remain
- record | route ideas of the archive plan, no was mechanism: L-361JGZ, L-362JGZ, L-363JGZ, L-365JGZ, L-366JGZ, L-368JGZ, L-370JGZ, L-377JGZ, L-381JGZ, L-383JGZ, L-386JGZ, L-390JGZ | not a remain -- a route idea; no launch, hook or was named
- record | other product ideas: L-120 (security idea), L-275JGZ (craft page trial), L-409PKP (NFR pages plan), L-563IMT (address check, planned, no hook named), L-579IMT (the redesign record; launcher and hooks only as left), L-616VHO, L-617VHO (updates, live acceptance), L-619IMT (checkers' timing) | not a remain -- planned work, no was mechanism named
Count check: 31 + 25 + 12 + 8 = 86; places 7 and questions 4 are the 11 of group (a) with the 44 listed above (the group (a) non-places are 25 + 12 + 8 = 45 minus none; see note below).
Note on the count: group (a) is 55 = 7 places + 4 questions + 44 non-places; the story-build line lists 24 ids, the route line 12, the other line 8 (24 + 12 + 8 = 44). The 25 in the second line includes L-665CWD and L-672CWD and L-673CWD counted once.

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md (57 lines; bytes not measured, no shell tool in this role); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (bytes not measured); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-16.txt (header only, empty); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/open-records.md (395 lines, 86 records; 53,984 bytes as stated in the dispatch, not measured here).
- searches (Grep, -i, path /home/user/Forge2-for-QAFactory/factory unless noted; control = same call, word surely present): "run_stage|stage runner|launcher": 2 hits; "free said": 25 (control); "routes\.yaml|stages\.yaml|record\.py": 27 hits in tools/free and tools/rows (names of free-stages.yaml, not opened); "record\.py": 0; "critic|critique" in factory/tools: 26; "build_from" in factory/tools: 0; "build_from|BUILD_ID": 1 (knowledge-keys.yaml); "free resume": 14; "per.launch|per launch": 1; "exec\.Command": 10 (none starts a stage); "relaunch|re-launch|reopen": 10; "\bstory\b" in factory/tools: 61 and in factory: 225; "night": 30; "launch" in factory/tools/free/run.go: 1; "free said" in factory/tools: 18 (control).
- read by content search, not whole: factory/tools/free/run.go, factory/tools/free/mode.go, factory/tools/free/next.go, factory/tools/free/save.go (only the matched lines).
- group counts: (a) 55, (b) 31; sum 86.
- not read or not decided: forge/worklist.yaml (record texts taken from the sweep file, not from the worklist); factory/RULES.md and factory/craft/questions-to-person.md (their "launcher" lines seen as hit counts only; outside the record sweep, not ruled); the N6 writer-gate list (not located); the S2, P and C gate groups (not searched by name); memory: not used.

Not done: no candidate rows were searched by code (cand-16.txt empty, by the dispatch); the 86 records were read, not run through a parser. I did not open the worklist file or the factory files whole. Byte counts of the two given files are not measured (no shell tool). The verdicts on the four questions (L-359JGZ, L-364JGZ, L-378JGZ, L-607IMT) and the story-route places (pair 1.4 says the story route stays planned work in intent texts) are for the Architect; the facts above are all I can give.

Fact for the Architect, not a verdict: the word "story" is still in factory/tools/free as the request's ticket name (a comment on a runner method in a save file), so a "story" grep is not a clean gone check for pair 1.4.

## Scout 17, task t-11150TFE (model claude-haiku-5-5)

PLACES

1. file: forge/specs/20261125-forge2-light-factory-spec-part2b.md | place: C2-8 Stage-chain cost spike, MEASURING, before phase 3 (record L-579IMT) | pair: 1.1 | kind: intent
   quote: "each stage is a FRESH context started by `arm.py launch --task` (one launcher, P31) with the stage's outcome and gate rows, its accepted pages, and the record"
   count: about 6 launched-chain sentences in this card (counted by reading; K3 "phase 3 goes" gates phase 3)
   gone: yes -- `run_stage|relaunch|launcher|autopilot|launch grant|launch limit|launch card` (-i) in factory/cmd: 0, in factory/tools: 0; `arm.py|launch --task|note_launch|launching model` in factory: 2, both comments; control `free start` (-i) in factory/tools/free: 19, `free next` in factory/cmd: 1
   proposed: open: L-579IMT -- the launched chain whose spike gates phase 3 is the road W-699IMT removed; the led-road design replaces this text

2. file: forge/specs/20261125-forge2-light-factory-spec-part2b.md | place: C2-2 Pages: requirements, questions-to-person, report (owner reads pages), rule (10) | pair: 1.1 (also touches 3.1) | kind: intent
   quote: "on FIXES the performer that received them revises in the same launch, every other move is the launcher's (C4-1, C4-3), and free words never become a permission, an acceptance, a pass or a waiver."
   count: 2 clauses in rule (10); rules (1)-(9) of the same card are not remains
   gone: yes -- `launcher|relaunch|run_stage|...` pattern as in place 1: factory/cmd 0, factory/tools 0; control `free start` in factory/tools/free: 19
   proposed: open: L-579IMT -- stage stops and REOPEN routed by a launcher are the launched road; the free-words class stays as the questions page states it

3. file: forge/specs/20261125-forge2-light-factory-spec-part2b.md | place: C2-5 Pages: red analysis, bug | pair: 1.2 | kind: intent | no candidate row (the words "agent-led path" are not in cand-17)
   quote: "the change itself an outward write only under her permission (the G6.P batch; on the agent-led path an `opens: story` row, C4-3)"
   count: 1 sentence
   gone: partly -- `opens: story` in factory: 0; `agent-led|agent led|opens: story|opens:story` in factory: 4 hits in 3 files (factory/RULES.md, two test files), none an `opens: story` row; control `free next` in factory: 23
   proposed: open: L-579IMT -- the agent-led path beside the story route is the two-road wording of pair 1.2

4. file: forge/specs/20261125-forge2-light-factory-spec-part2b.md | place: C2-1 Craft page form, index, page check | pair: 1.1 | kind: intent
   quote: "Keep the manifesto's one-line testing goal in the craft index as `manifesto_goal`, shared by every C3-2 launch."
   count: 1 sentence
   gone: yes for the launch -- `note_launch|launch --task|arm\.py|launching model` in factory: 2, both comments; `manifesto_goal|manifesto` in factory: 0; control `read_when` in factory/data: 33
   proposed: question -- the craft index serves both roads; the goal is tied to C3-2 launches, which exist only on the launched road; whether the led road keeps that tie

5. file: forge/specs/20261125-forge2-light-factory-spec-part5.md | place: 1. Scope, invariants, owners of checks, variety (check-table row of A26) | pair: 1.1 | kind: intent
   quote: "`--launch explore` only at `reds`"
   count: 1 row
   gone: yes -- `launches\.yaml|--launch|launch explore` in factory: 0; control `free next` in factory: 23
   proposed: open: L-579IMT -- an explore launch flag of the stage runner, a launched step

6. file: forge/specs/20261125-forge2-light-factory-spec-part5.md | place: A25 A manual pass leaves its replay: the script kept, replayed by the test runner, handed over as regression (F107, F108) | pair: 1.1 | kind: intent
   quote: "`run_stage.py` moves to `no_move` (C4-1 THE DEAD END): every recorded replay and its runs stay, the manual verdict stands"
   count: about 6 sentences in this card naming run_stage, launch or relaunch (edges, test, owns, keys)
   gone: partly -- `run_stage` in factory/cmd: 0, in factory/tools: 0; `no_move|no move` in factory: 5, none in code (factory/RULES.md and a dashboard test); `dead_end` in factory/tools/free: 61 (the led road's own dead-end words); control `free start` in factory/tools/free: 19
   proposed: open: L-389JGZ -- card held, deferred to the last phase by W-438JGZ (its STATUS line)

7. file: forge/specs/20261125-forge2-light-factory-spec-part5.md | place: A25 A manual pass leaves its replay: the script kept, replayed by the test runner, handed over as regression (F107, F108) | pair: 1.5 | kind: intent
   quote: "night -> the `unclear` section goes with its stop to the launching model (C4-3), answered by option, else open"
   count: 3 sentences (launching model; `mode: comparison|night` twice)
   gone: partly -- `launching model` in factory: 0; `night` in factory/cmd: 0, in factory/tools: 18 in 13 files, including factory/tools/free/mode.go symbol `modeWords` = "live", "comparison", "night" (no "interactive"); control `free start` in factory/tools/free: 19
   proposed: question -- pairs file, Questions for the Architect, item 1: whether the three modes and the launching model survive D-89IMT; code has live, comparison, night and no launching model

8. file: forge/specs/20261125-forge2-light-factory-spec-part5.md | place: 6. Readers of every touched file (rule 7) | pair: 1.1 | kind: intent
   quote: "`f/data/stages.yaml`: `rows.py` (W1 reads the filter -- changes here), `run_stage.py` (no explore step at `product` -- changes here)"
   count: 4 reader rows name run_stage.py (stages.yaml, launches.yaml, questions.yaml, evidence/run_tests)
   gone: yes -- run_stage: 0 in factory/cmd and factory/tools; `launches\.yaml|--launch|launch explore` in factory: 0; control `free start` in factory/tools/free: 19, `free next` in factory: 23
   proposed: open: L-579IMT -- readers of run_stage and of the launch data of the removed road

9. file: forge/specs/20261125-forge2-light-factory-spec-part5.md | place: 6. Readers of every touched file (rule 7) | pair: 2.1 | kind: intent
   quote: "`f/data/launches.yaml`: `run_stage.py`, `context.py`, `host_adapter.py`, hook `outward_write`, W1, `dashboard.py`"
   count: 2 rows (the launches.yaml row, in two groups)
   gone: yes -- `outward_write` in factory: 0; control `hook` in factory: 25 in 13 files; `hook` in factory/tools/host_adapter/adapter.go: 0; control `register` in factory/tools/host_adapter: 46
   proposed: open: L-579IMT -- names a hook the shipped code no longer has (W-689IMT, D-87IMT)

10. file: forge/specs/20261125-forge2-light-factory-spec-part5.md | place: A24 The look beyond the requirements: stage 2's own work, the stage-5 launch kept | pair: 1.1 | kind: intent
    quote: "### A24 The look beyond the requirements: stage 2's own work, the stage-5 launch kept" (its body: "merged into A26 (part 6)")
    count: title only
    gone: yes -- run_stage: 0 in factory/cmd and factory/tools; control `free start` in factory/tools/free: 19
    proposed: question -- a merged card's title with no rule of its own; whether the title stays as history

11. file: forge/specs/20261125-forge2-light-factory-spec-part2b.md | place: C2-8 Stage-chain cost spike, MEASURING, before phase 3 | pair: 3.2 | kind: intent
    quote: "on the scenario in `forge/archive/reports/factory-design.md` (section \"Управляемая автономность\")"
    count: 1 sentence (the key's source)
    gone: yes -- `factory-design|overview|architecture report|forge2-light-factory-plan|plan «|plan 3\.2` in factory/cmd: 0; control `free next` in factory/cmd: 1
    proposed: question -- the key's scenario is a current fact held only in an archived description; pair 3.2 leaves open whether this is a live fact source (remain) or a history pointer

Record mapping: L-312JGZ (card C2-6, forge exam): no place. L-389JGZ (card A25): places 6 and 7. L-579IMT (story-route record): places 1, 2, 3, 5, 8, 9. Questions: 4, 7, 10, 11.

CANDIDATES RULED
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-1 Craft page form | runner | 2 rows | not a remain -- example or project's runner, no launch
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-1 | register | 1 row | not a remain -- entry line of pointer; adapter.go holds no "hook" text
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-1 | stages.yaml (How checked gate lines) | 1 row | not a remain -- story-route planned work in intent (pair 1.4 note)
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-1 | launch | 1 row | place 4
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-2 Pages: requirements, questions-to-person, report | launch/launcher | 1 row | place 2 (rule 10 only)
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-2 | rules (1)-(9) text | 1 row | not a remain -- forge traffic, price words, story intent
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-2 | guard | 1 row | not a remain -- forge freeze guard (C0-2, C0-3), no role guard
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-2 | copy | 1 row | not a remain -- "one home, no copy" design rule
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-2 | runner | 1 row | not a remain -- project differs; factory stop language
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-3 Pages: check selection, levels, automate, regression | runner | 1 row | not a remain -- "Default story pass" is story-route intent (pair 1.4 note)
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-4 Pages: test code, manual pass, exploration, stand | runner | 1 row | not a remain -- runner-only forms not carried
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-5 Pages: red analysis, bug | registered | 1 row | not a remain -- "already registered" is a bug-origin value
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-5 | copy | 1 row | not a remain -- "no copy (one home)" rule
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-6 Seeded-defect sets and runner | header, launch, launcher, launched, runner, copies | 6 rows | not a remain -- forge exam (seeded.py, arm.py), rule 7; owner words W-200, W-203 (row 18) would be history, keep
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-7 Free agent with pages vs without | launcher, copies | 2 rows | not a remain -- forge measuring arm and run copies
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-8 | launch, launched, relaunches | 3 rows | places 1 and 11
forge/specs/20261125-forge2-light-factory-spec-part2b.md | header, C2-1, C2-2, C2-6 | plan / archive citations (no candidate row) | - | not a remain -- provenance pointers to the archived plan, history
forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-1 statement map, C2-7 edges | spend, drift (no candidate row) | 2 | not a remain -- A27 spend slice and C2-7 fingerprint rule, not A30 or A1
forge/specs/20261125-forge2-light-factory-spec-part2b.md | all | "fold" (no candidate row) | 0 | not a remain -- substring of "folder"; no "fold over 50" text
forge/specs/20261125-forge2-light-factory-spec-part5.md | 1. Scope, invariants, owners of checks | copy | 1 row | not a remain -- byte copy of an evidence replay, not a project copy
forge/specs/20261125-forge2-light-factory-spec-part5.md | 1. Scope (variety walk delta) | runner | 1 row | not a remain -- performer names the run command
forge/specs/20261125-forge2-light-factory-spec-part5.md | A25 heading | runner | 1 row | not a remain -- heading; the product's replay runner
forge/specs/20261125-forge2-light-factory-spec-part5.md | A25 | copy, copies | 5 rows | not a remain -- evidence copy fields
forge/specs/20261125-forge2-light-factory-spec-part5.md | A25 | record.py (owns, test) | 2 rows | not a remain -- story-route record file and test row in intent (pair 1.4 note)
forge/specs/20261125-forge2-light-factory-spec-part5.md | A25 | project differs | 2 rows | not a remain -- runner and copy; project's own tools
forge/specs/20261125-forge2-light-factory-spec-part5.md | A25 | launch, night, relaunch, run_stage | 6 rows | places 6, 7 (rows also in keys, edges, test)
forge/specs/20261125-forge2-light-factory-spec-part5.md | B14 Parallel sessions | hook, hooks, copy, launch, receipt, registry | 13 rows | forge statements (journal, worklist, forge hooks, builder worktrees); rule 7
forge/specs/20261125-forge2-light-factory-spec-part5.md | 5. Accepted cards whose keys or lines change | launch | 1 row | forge cards C1-1..C1-5; rule 7
forge/specs/20261125-forge2-light-factory-spec-part5.md | 6. Readers | record.py (empty-outcomes, red-causes; record-schema) | 2 rows | not a remain -- story-route planned file lists (pair 1.4 note)
forge/specs/20261125-forge2-light-factory-spec-part5.md | 6. Readers | hook, hooks, pretooluse, registered | 6 rows | forge hook readers (journal.py, session_start, foreign_write, pre-push, carriers.json, settings.json); rule 7
forge/specs/20261125-forge2-light-factory-spec-part5.md | 6. Readers | run_stage, launches (rows also in places 8, 9) | 4 rows | places 8 and 9
forge/specs/20261125-forge2-light-factory-spec-part5.md | section 1 and section 6 | overview page (no candidate row) | 1 | not a remain -- archive pointer stated as history ("a record, not updated")

Row check: all 71 candidate rows of cand-17.txt are ruled. part2b: 24 rows, 5 place rows, 19 not remains. part5: 47 rows, 13 place rows, 34 not remains. The row "C2-8 | launch, launched" is counted in places 1 and 11.

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines, whole), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (38 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-17.txt (72 lines), forge/specs/20261125-forge2-light-factory-spec-part2b.md (120 lines, whole), forge/specs/20261125-forge2-light-factory-spec-part5.md (92 lines, whole); records read by Read at forge/worklist.yaml offsets 312, 389 and 589 (L-312JGZ, L-389JGZ, L-579IMT); Grep "id" lookups for the three records returned omitted long lines, so Read was used.
- bytes: not measured. This role has Read, Glob and Grep only; none gives byte sizes. Line counts above come from Read's numbering.
- code searches (-i): run_stage|relaunch|launcher|autopilot|launch grant|launch limit|launch card in factory/cmd 0 and factory/tools 0 (control free start in factory/tools/free 19; free next in factory/cmd 1; free next in factory 23); --launch|launch explore|explore step|no_move|dead_end|dead end in factory/cmd 0 and factory/tools 134; launches\.yaml|--launch|launch explore in factory 0; outward_write in factory 0 (control hook in factory 25); hook in factory/tools/host_adapter/adapter.go 0 (control register in factory/tools/host_adapter 46; host_adapter in factory/cmd 12); night|launching model|conductor|дирижер|дирижёр in factory/cmd 0 and factory/tools 18; content match in factory/tools/free/mode.go (modeWords); note_launch|launch --task|arm\.py|launching model in factory 2 (comments only); agent-led|agent led|opens: story|opens:story in factory 4; manifesto_goal|manifesto in factory 0 (control read_when in factory/data 33); no_move|no move in factory 5; dead_end in factory/tools/free 61; factory-design|overview|architecture report|forge2-light-factory-plan|plan «|plan 3\.2 in factory/cmd 0 and in part2b several hits (header, C2-2, C2-6, C2-8).
- spec-file searches (-i): conductor|steer|who_acts|--copies|link: unresolved|evidence\.py attach|mark\.json|over 50|fold|ways-out|drift|spend|shared probe|every request|only route|only way|single route|profile|fallback|probe of a launch|proven launch|approved copy in part2b: 8 lines (spend, fold as "folder", drift); in part5: 3 lines ("folder"); control launch|launcher|relaunch|run_stage|launching model|night|stop in part2b 13 lines and in part5 15 lines; hook|guard|PreToolUse|register|receipt|copies_root|copy in both files: every occurrence mapped to a row above; archive in part2b 3 lines, in part5 1 line.
- not read or not decided: "over window" journal line in C2-8 is not matched to A30's wall or spend warning (pairs word list); "baseline drifted" in C2-7 not matched to A1's drift signs; A22's probe method in A25 edges not matched to "A22's shared probe runs"; the "explore step" appears in no pair. Outside this sweep's two files, factory/RULES.md (a today text) states "the agent-led path of the chosen flow" as a fallback, the pair 1.2 wording; reported as an observation for the coordinator, not ruled as a place.

Not done: byte sizes of the sweep files (no tool in this role); no verdict on the merits of any question item (4, 7, 10, 11); no check of factory/craft pages or factory/data beyond the gone-check greps; no check of the Go free road beyond the names above. Memory: not used; no memory fact bore on this sweep.

## Scout 18, task t-11151TFE (model claude-haiku-5-5)

Docs sweep 27.12.2026, task t-11151TFE, scout. Files: three sweep specs, pairs file, form, cand-18.txt. Places are named by heading or card; none by line number.

PLACES
Cards file: forge/specs/20261212-light-security-cards.md (open record in the task: L-370JGZ; the file's own header says L-120 — see Questions)

1. file: forge/specs/20261212-light-security-cards.md | place: "1. Scope and change checks", paragraph "Implementation limit" | pair: 2.1 | kind: intent
   quote: "Nine specifications share one enforcement point. For the first demonstration reuse one existing protected executor, one role, two synthetic destinations and a local receiver."
   gone: yes -- Grep -i `enforcement|conductor|дирижёр` in factory, hits 0; control Grep -i `run_stage|launcher|launch` in factory, hits 95.
   proposed: reword -> "Each write and command is guarded by the harness's own permissions; the factory checks changes after the fact at the exit of each stage."
   open: L-370JGZ -- the card's design is the prevention point that D-87IMT removed.

2. file: forge/specs/20261212-light-security-cards.md | place: "### A38 One decision before access (SEC-1, L-369JGZ)" | pair: 2.1 (1.1 words in the same card, see 1 in the ruled list) | kind: intent
   quote: "owns: `hooks/`, `data/hook-points.yaml`, `tools/paths/` and C3-4 `tools/world/` identity inputs."
   count: 4 sentences (owns; "C4-5 reads one capability table and decides at the executor"; "test: hooks story, swap a nested permitted test path ..."; in §1 "Only A38 decides effects"). Pair 1.1 words in the card: "launcher settings" (edges), "launch variables" (free agent).
   gone: yes -- Glob `factory/hooks/**`, `factory/data/hook-points.yaml`, `factory/guard_*`: none; Glob control `factory/tools/paths/paths.go`: found (kept); Grep -i `hook` in factory, 25 hits, all comments or texts; control Grep -i `free start` in factory, 48.
   proposed: reword (owns) -> "owns: `tools/paths/` and C3-4 `tools/world/` identity inputs."; remove the executor-decision and "hooks story" sentences.
   open: L-370JGZ

3. file: forge/specs/20261212-light-security-cards.md | place: "### A39 One access choice and lasting project denials (SEC-2, L-370JGZ)", key K2 | pair: 2.2 | kind: intent
   quote: "A45 registration choices are separate on that screen."
   gone: partly -- Grep -i `proof|receipt` in factory/tools/host_adapter, hits 1 (a test); Grep -i `register` in factory/tools/host_adapter, hits 46 (the command survives, prints the entry line); control Grep -i `free start` in factory, 48.
   proposed: reword -> "The entry-line step (`factory host_adapter register --print`) is shown separately on that screen."
   open: L-370JGZ

4. file: forge/specs/20261212-light-security-cards.md | place: "### A41 Spend one decision once and reconcile every attempt (SEC-4, L-372JGZ)" | pair: 1.4 | kind: intent
   quote: "K5 both flows deliver after G6.P. Agent-led delivery uses `opens: story` without a delivery launch."
   count: 5 sentences (amends: "C3-1 permitted/note_write"; owns: tools/record, exit_check, record-schema; K3 "With story also link every attempt"; K5; test "record story").
   gone: yes for the story-route files -- Glob `factory/tools/record/*.go`, `factory/tools/exit_check/*.go`, `factory/data/record-schema.yaml`: none; control Glob `factory/tools/paths/paths.go`: found. Grep -i `G6\.P|G3\.P|opens: story|sets_keys|stages\.yaml|routes\.yaml` in factory, 27 hits in 6 files; the `stages.yaml` hits are the substring of free-stages.yaml (rows/free_stages.go); no story gate code. Control Grep -i `free start` in factory, 48. `data/gate-rules.yaml` exists (listed in owns).
   proposed: remove the story clauses (K3 story part, K5 "both flows", test "record story"); keep K4 (send receipts). gate-rules.yaml: question.
   open: L-370JGZ

5. file: forge/specs/20261212-light-security-cards.md | place: "### A44 Protect existing tests before applying any change (SEC-7, L-375JGZ)" | pair: 2.1 | kind: intent
   quote: "test: hooks story, strengthen directly then disable via a new fixture."
   gone: yes -- Grep -i `hook` in factory: no hook code (25 hits, texts and comments only); control Grep -i `free start` in factory, 48.
   proposed: reword -> "test: an edit to an existing test passes and is listed in the chat at the end of the work (W-649LOQ)."
   open: L-370JGZ

6. file: forge/specs/20261212-light-security-cards.md | place: "### A45 Prove coverage before LOOK and share one task budget (SEC-8, L-376JGZ)", amends line and keys K1, K2 | pair: 2.2 | kind: intent
   quote: "Launch success and hook registration alone prove no enforcement."
   count: 6 sentences (amends; K1 "REGISTER only as needed, hook and entry separately opt-in"; K1 "Re-probe after registration"; K2 "probe_state ... MCP, hooks, network"; K2 duplicate; the copy clause).
   gone: partly -- no hook registration code: Grep -i `PreToolUse|hook_registration|probe_state` in factory, 1 hit (adapter_test negative assertion); `register --print` survives (see 3); control Grep -i `free start` in factory, 48.
   proposed: remove the hook-registration and probe sentences; reword -> "Launch success proves only the launch; the factory installs no hook (factory/START.md, 'Check the local setup')."
   open: L-370JGZ

7. file: forge/specs/20261212-light-security-cards.md | place: same card A45, "owns:" line and keys K3, test, free agent | pair: 1.1 + 1.4 | kind: intent
   quote: "owns: `START.md`, `craft/host-profile.md`, `tools/{install,host_adapter,run_stage,rows,journal,dashboard}/`, `data/hosts/`, `data/{launches,dashboard,stages,routes}.yaml`."
   count: 4 sentences (owns; K3 "live launch unproved before init → `--route none --follows <route>`"; test "run_stage story"; free agent "without a launcher or record").
   gone: yes -- Grep -i `run_stage|stage runner|launcher|relaunch|autopilot|launch grant|launch profile` in factory, 2 hits in 2 text files (factory/RULES.md, factory/craft/questions-to-person.md), 0 in code; Glob `factory/tools/run_stage/*.go`, `factory/data/launches.yaml`, `factory/data/stages.yaml`, `factory/data/routes.yaml`: none; control Glob `factory/data/dashboard.yaml`: found.
   proposed: remove run_stage, launches, stages, routes from owns; remove the K3 launch clause, test "run_stage story" and "without a launcher or record".
   open: L-370JGZ

8. file: forge/specs/20261212-light-security-cards.md | place: "### A46 Independent safety and overhead run (SEC-RUN, L-377JGZ)", K2 | pair: 2.1 | kind: intent
   quote: "Repeat without hook under independent enforcement, then without enforcement on a copy."
   gone: yes -- as in 1 and 5 (no hook code); control Grep -i `free start` in factory, 48.
   proposed: open -- the hook arm of the safety run is re-planned on the exit-check design; the copy arm is the P8 measuring rule and stays.
   open: L-370JGZ

Spec file: forge/specs/20261212-light-security-spec.md (open record in the task: L-120)

9. file: forge/specs/20261212-light-security-spec.md | place: "1. Граница и проверяемые инварианты", table row "7 стенды, 8 харнес" | pair: 1.2 | kind: intent
   quote: "Без стенда — образцы. Без запуска этапы ведёт агент."
   gone: yes -- Grep -i `run_stage|stage runner|launcher|relaunch|autopilot|launch grant|launch profile` in factory: text hits only (2 files); Glob `factory/tools/run_stage`: none; control Grep -i `free start` in factory, 48.
   proposed: reword -> "Без стенда — образцы. Этапы ведёт агент в чате."
   open: L-120

10. file: forge/specs/20261212-light-security-spec.md | place: "2. От установки до первой проверки", step 1 | pair: 2.3 | kind: intent
   quote: "Иначе открыть чистый сеанс только с разрешённой копией."
   gone: partly -- Grep -i `approved copy|copy of the project|trusted copy|release copy|sanitized copy` in factory, 11 hits in 7 files (the install-from-trusted-release steps in START.md, kept); no approved-copy condition in START.md section "Free requests in your project"; control Grep -i `free start` in factory, 48.
   proposed: reword -> "Иначе работать в проекте под проверкой на выходе этапа; копия не требуется."
   open: L-120

11. file: forge/specs/20261212-light-security-spec.md | place: "2. От установки до первой проверки", steps 2 and the REGISTER paragraph | pair: 2.2 (1.2 for "PROBE of a launch") | kind: intent
   quote: "REGISTER только по нужде на том же экране с отдельными выборами для хука и входной строки вне лимита этапа."
   count: 3 sentences (step 2 PROBE; REGISTER; "После регистрации повторить пробу до активации зависимых прав.").
   gone: yes -- Grep -i `proof|receipt` in factory/tools/host_adapter, 1 hit (a test); Grep -i `PreToolUse|hook_registration` in factory, 1 hit (test); control Grep -i `register` in factory/tools/host_adapter, 46.
   proposed: reword -> "`factory host_adapter register --print --profile <id>` prints the entry line and the command; the person puts them in place (START.md)."; remove the PROBE and re-probe sentences.
   open: L-120

12. file: forge/specs/20261212-light-security-spec.md | place: "3. Одно решение в месте фактического доступа" (paragraphs "Решение", the green/yellow/orange/red table, "W-339", "Цель и косвенные эффекты") | pair: 2.1 (2.4 for the refusal at the move; 1.1 for "запуска A12" and "настройки запуска") | kind: intent
   quote: "**Решение.** Сначала абсолютный запрет и политика организации, затем запреты проекта, ограничения режима, роли и запуска A12, проверенный канал, конкретное право и остаток бюджета."
   count: about 9 sentences in the section (decision, output form, table, denials, the indirect-effects paragraph).
   gone: yes -- Grep -i `access_scope|access_denials|verified_targets|permitted\(|note_write|probe_state|hook_registration|PreToolUse` in factory, 1 hit (a test); control Grep -i `free start` in factory, 48.
   proposed: reword -> "The permission of the harness decides access; the factory checks the changes after the fact at the exit of a stage (factory/START.md, 'Free requests in your project')."; remove the decision table and denial design. The "запуска A12" words are pair 1.1 and go with it.
   open: L-120

13. file: forge/specs/20261212-light-security-spec.md | place: "3. Одно решение в месте фактического доступа", paragraph "Старые тесты" | pair: 1.5 | kind: intent
   quote: "Отказ, night и comparison оставляют патч."
   gone: no -- the free request keeps the modes: factory/tools/free/mode.go, `modeWords = []string{"live", "comparison", "night"}` (FACTORY_MODE); Grep -i `night|comparison mode` in factory/tools, 18 hits; control Grep -i `free start` in factory, 48.
   proposed: question -- pair 1.5 asks whether the owner's modes (interactive, night, comparison) survive D-89IMT; the code keeps live, comparison and night. The "launching model" part is gone.

14. file: forge/specs/20261212-light-security-spec.md | place: "4. Происхождение, расходование и восстановление", the sentences that begin "В стори" and "Без стори" | pair: 1.4 | kind: intent
   quote: "В стори `ask` через `record` отражает решение в `permissions`, сверяя с оригиналом."
   gone: yes -- Glob `factory/tools/record/*.go`: none (`record.py` absent); control Glob `factory/tools/paths/paths.go`: found.
   proposed: remove the "В стори" sentence; reword "Без стори C4-3 задаёт проектный вопрос HP-1b" -> "C4-3 задаёт проектный вопрос HP-1b".
   open: L-120

15. file: forge/specs/20261212-light-security-spec.md | place: "5. Охват, данные и цена", first paragraph (probe_state) | pair: 2.2 | kind: intent
   quote: "Для встроенных чтения и записи, shell и потомков, браузера, MCP, хуков, сети, модели и фоновых отправок отдельно фиксировать запуск, предотвращение, наблюдение и измерение расхода."
   count: 3 sentences (this one; "К профилю, версии и регистрации добавить отпечатки ..."; "Успешный запуск доказывает только запуск"). The second paragraph ("Если у агента остаётся обход ... изолировать ресурс") is the prevention idea of 2.1, same section.
   gone: yes -- Grep -i `probe_state` in factory, 1 hit (test); control Grep -i `free start` in factory, 48.
   proposed: remove the probe_state paragraph; for the isolation paragraph: remove (the factory's prevention, pair 2.1).
   open: L-120

16. file: forge/specs/20261212-light-security-spec.md | place: "6. Перенос в карточки и приёмка", table row "2 · C4-13/14, C4-15, A11/12/19" and the paragraph "Приёмка" | pair: 2.2 + 2.1 | kind: intent
   quote: "Повторить без хука при независимом контроле, затем без контроля оставить анализ копии."
   count: 2 (acceptance sentence; table cell "PROBE, REGISTER, K12 и Rel → C4-1/5/12").
   gone: yes -- as in 11 (no hook code); control Grep -i `free start` in factory, 48.
   proposed: reword -> "Повторить при независимом контроле проверки на выходе этапа; без контроля оставить анализ копии." Remove "PROBE, REGISTER, K12" from the table cell.
   open: L-120

17. file: forge/specs/20261212-light-security-spec.md | place: "6. Перенос в карточки и приёмка", paragraph after the table ("Чат без записи ...", "В обоих вариантах флоу доставка после G6.P ..."), and the revision label "4 → запуск и доставка → §6" | pair: 1.1 + 1.4 | kind: intent
   quote: "В обоих вариантах флоу доставка после G6.P. У агента `opens: story` компенсирует отсутствие delivery launch, сама метка ворот не снимает."
   count: 4 sentences in the paragraph (+ the "Ошибка запуска ... next/resume" sentence, pair 1.4 "next"; the 1.5 night sentence is place 21's).
   gone: partly -- Grep -i `G6\.P|opens: story` in factory: hits only in free-request tests and free-stages.yaml code; no delivery launch: Glob `factory/tools/run_stage/*.go`: none; control Grep -i `free start` in factory, 48.
   proposed: remove the story-flow and launch sentences; keep "В чате действует §4" as the chat rule.
   open: L-120

18. file: forge/specs/20261212-light-security-spec.md | place: "7. Readers, развилки и след", first paragraph | pair: 2.2 + 1.1 | kind: intent
   quote: "Изменить context, register, ask, pack, run_stage, exit_check и чтение наборов."; and "снимает обещания повторной публикации до отзыва и достаточности трёх хуков."
   gone: yes -- Glob `factory/tools/run_stage/*.go`, `factory/tools/exit_check/*.go`: none; control Grep -i `free start` in factory, 48.
   proposed: reword -> "Изменить context, register, ask, pack и чтение наборов."; remove "достаточности трёх хуков".
   open: L-120

19. file: forge/specs/20261212-light-security-spec.md | place: "7. Readers, развилки и след", paragraph "Решения лида" | pair: 1.3 / 1.4 | kind: intent
   quote: "Обязательная стори усложнила бы чат."
   gone: partly -- `story` in factory/tools (136 hits in 30 files) is mostly a ticket name (factory/tools/free/save.go, comment at "story is the ticket of the request's start row"); no story route code.
   proposed: question -- the sentence defends a chat without a story record, a choice that only exists in the story route (pair 1.4); the Architect decides whether to drop the sentence or keep it as history.
   open: L-120

NFR plan: forge/specs/20261211-nfr-pages-plan.md (open record in the task: L-409PKP)

20. file: forge/specs/20261211-nfr-pages-plan.md | place: "Чего план сознательно не делает" | pair: 1.4 | kind: intent
   quote: "**Не вводит JSON-контракт и хуки-валидаторы отчёта:** минимум кода; отчёт идёт через запись истории и страницу отчёта."
   gone: yes -- no story record writer: Glob `factory/tools/record/*.go`: none; the free request keeps its own task record (factory/START.md: "Keep the task record where `free start` names it"); control Grep -i `free start` in factory, 48.
   proposed: reword -> "**Не вводит JSON-контракт и хуки-валидаторы отчёта:** минимум кода; отчёт идёт через запись задачи свободного запроса и страницу отчёта."
   open: L-409PKP

21. file: forge/specs/20261212-light-security-cards.md | place: "### A44 ..." edges (row "night or comparison → patch only") and "### A45 ..." K3 ("Comparison/night → no_move: host_launch") | pair: 1.5 | kind: intent
   quote: "edges: ordinary write, refusal, changed base, night or comparison → patch only."
   gone: no -- as in 13 (factory/tools/free/mode.go has night and comparison); control Grep -i `free start` in factory, 48.
   proposed: question -- as in 13.
   Same question also applies to spec §6 ("В comparison/night — no_move: host_launch").

CANDIDATES RULED (79 rows; cand-18.txt)
forge/specs/20261212-light-security-cards.md (39 rows)
- "1. Scope and change checks" | receipts | 1 (row 2) | not a remain -- executor receipts of sends and creations, not a hook proof.
- "1. Scope and change checks" | hooks | 1 (row 3) | not a remain -- a call route the walk covers; a harness's own hook is one such route.
- "1. Scope and change checks" | ban | 1 (row 4) | not a remain -- policy rule "None overrides a ban".
- A38 | bans | 1 (row 6) | not a remain -- absolute and organization bans as inputs; the decide-at-executor design is place 2.
- A38 | copies, receipt | 2 (rows 7, 9) | not a remain -- creation receipt; the plan's where_tests list copy.
- A38 | registration | 1 (row 8) | not a remain -- "keep install and registration separate"; the entry-line step still exists.
- A38 | hook, hooks | 2 (rows 5, 11) | placed: place 2.
- A38 | launcher, launch | 2 (rows 10, 12) | placed: place 2 (pair 1.1 words).
- A39 | registration | 1 (row 13) | placed: place 3.
- A39 | ban | 1 (row 14) | not a remain -- policy denials; "Lifting a ban never revives a grant".
- A40 | registry, registries | 2 (rows 15, 16) | not a remain -- organization registry of targets; remote-effect list.
- A41 | receipts | 1 (row 17) | placed: place 4 (amends list of story-route records).
- A41 | receipt | 1 (row 18) | not a remain -- confirmed/refused send status.
- A41 | launch | 1 (row 19) | placed: place 4.
- A41 | receipt | 1 (row 20) | placed: place 4 (test "record story").
- A42 | copies, copy | 2 (rows 21, 22) | not a remain -- redacted export copies and unpacked control copy (minimisation rules).
- A44 | night, launch | 1 (row 23) | placed: place 21.
- A44 | copies | 1 (row 24) | not a remain -- disposable probe copies (P8).
- A44 | hooks | 1 (row 25) | placed: place 5.
- A45 | launch | 1 (row 26) | placed: place 6.
- A45 | hook, register, registration | 1 (row 27) | placed: place 6.
- A45 | launches, run_stage | 1 (row 28) | placed: place 7.
- A45 | launch | 1 (row 29) | placed: place 6.
- A45 | hook, register, registration | 1 (row 30) | placed: place 6.
- A45 | launch | 1 (row 31) | placed: place 6.
- A45 | copy, hooks, registration | 1 (row 32) | placed: place 6.
- A45 | launch, night | 1 (row 33) | placed: places 7 and 21.
- A45 | receipt | 1 (row 34) | not a remain -- budget reservation returned by receipt.
- A45 | run_stage | 1 (row 35) | placed: place 7.
- A45 | launcher | 1 (row 36) | placed: place 7.
- A46 | runner | 1 (row 37) | question -- "no runner" may mean a stage runner (pair 1.1) or a test runner; the card does not say.
- A46 | copies | 1 (row 38) | not a remain -- comparison runs stay on copies (P8).
- A46 | copy, hook, receipt | 1 (row 39) | placed: place 8.
- "3. Readers and trail" | receipts | 1 (row 40) | not a remain -- transitive receipts to X5 and docs; "profile" is the host profile (kept).

forge/specs/20261212-light-security-spec.md (33 rows)
- header "Лёгкий старт ... проект поправок" (19.12 change) | запрет, запрета | 1 (row 41) | question -- the 19.12 line keeps "в момент запрета" (prevention at the moment); scope of a 19.12 line not decided.
- "Revision r2" | запуск | 1 (row 42) | placed: place 17 (the revision label "запуск и доставка").
- "1. Граница..." | запуска | 1 (row 43) | placed: place 9.
- "1. Граница..." | хук | 1 (row 44) | not a remain -- call route of the walk.
- "2. От установки..." | копией | 1 (row 45) | placed: place 10.
- "2. От установки..." | запуск | 1 (row 46) | placed: place 11.
- "2. От установки..." | запуск | 1 (row 47) | not a remain -- LOOK excludes any project run.
- "2. От установки..." | register, регистрации, хука | 1 (row 48) | placed: place 11.
- "2. От установки..." | запуск | 1 (row 49) | not a remain -- one run of the project's test_base.
- "3. Одно решение..." | запуска, запускать | 2 (row 50, and the same section's launch words) | placed: place 12.
- "3. Одно решение..." | запрет, запреты | 2 (rows 51, 53) | placed: place 12.
- "3. Одно решение..." | квитанции, копия | 1 (row 52) | placed: place 12 (table); "разрешённая копия материала" and creation receipts are not remains.
- "3. Одно решение..." | запрет, запретов | 1 (row 53) | placed: place 12.
- "3. Одно решение..." | запуска | 1 (row 54) | placed: place 12 ("настройки запуска", pair 1.1 word).
- "3. Одно решение..." | hooks | 1 (row 55) | not a remain -- "webhooks" of a product under test (the pairs' still-true list).
- "3. Одно решение..." | launch, night | 1 (row 56) | placed: place 13.
- "4. Происхождение..." | квитанцию, квитанция | 1 (row 57) | not a remain -- send receipts (unknown, confirmed).
- "5. Охват..." | запуск | 1 (row 58) | placed: place 15.
- "5. Охват..." | регистрации, хуков | 1 (row 59) | placed: place 15.
- "5. Охват..." | копии | 1 (row 60) | not a remain -- analysis of an allowed copy offered as a fallback.
- "5. Охват..." | копии | 1 (row 61) | not a remain -- control copy of a pack.
- "5. Охват..." | квитанции | 1 (row 62) | not a remain -- budget receipts.
- "6. Перенос..." table | register | 1 (row 63) | placed: place 16.
- "6. Перенос..." table | запуска, запусков | 1 (row 64) | not a remain -- project smoke runs of the product's tests.
- "6. Перенос..." table | receipts | 1 (row 65) | not a remain -- X5 call counts.
- "6. Перенос..." paragraph after table | launch, night, запуска | 1 (row 66) | placed: places 17 and 21.
- "6. Перенос..." paragraph after table | launch | 1 (row 67) | placed: place 17.
- "6. Перенос..." acceptance | квитанцию, копии, хука | 1 (row 68) | placed: place 16.
- "7. Readers..." | run_stage | 1 (row 69) | placed: place 18.
- "7. Readers..." | register, хуков | 1 (row 70) | placed: place 18.
- "7. Readers..." | запрет | 1 (row 71) | placed: place 19.
- "7. Readers..." | регистра | 1 (row 72) | not a remain -- "регистра" = letter case of a search.
- "7. Readers..." | hook_registration, registration | 1 (row 73) | not a remain -- a 12.12 measured search pattern, kept as the trail.

forge/specs/20261211-nfr-pages-plan.md (7 rows)
- "Что установлено" | stages.yaml | 1 (row 74) | not a remain -- says stages.yaml is not built (true: no data/stages.yaml). Observation outside the pairs: knowledge and ask now exist as Go code (factory/tools/knowledge, factory/tools/free/ask.go).
- "Что затронуто" / "Что установлено" | хуки | 1 (row 75) | not a remain -- another product's hook validators (ideal-test-factory).
- "Фазы" | запускается | 1 (row 76) | not a remain -- a stand run on the owner's machine.
- "Что затронуто" | копируется | 1 (row 77) | not a remain -- a practice principle.
- "Чего план сознательно не делает" | запись истории | 1 (row 78) | placed: place 20.
- "Чего план сознательно не делает" | хуки | 1 (row 79) | not a remain -- the plan adds no hook validators (pair 2 is consistent); its story-record part is place 20.
- "Вопросы владельцу" | запускать | 1 (row 80) | not a remain -- permission for an agent's load or scan on a stand, not a stage launch.

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines); forge/specs/20261212-light-security-cards.md (155 lines); forge/specs/20261212-light-security-spec.md (122 lines); forge/specs/20261211-nfr-pages-plan.md (168 lines); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (38 lines); /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-18.txt (81 lines, 79 rows); factory/START.md (38 lines, whole). Bytes: not measured (this role has no size tool); line counts above are from the read output.
- files read in part: factory/tools/free/mode.go (lines 1–26); factory/tools/rows/free_stages.go (6 matching lines, by Grep).
- searches (all Grep -i unless stated; path factory/ unless stated), count mode unless stated:
  - `opened` in factory/tools: 89; `changes` in factory/tools: 121; `secret` in factory/tools: 306; `mask` in factory/tools: 114 (the kept parts exist: opened/, free/changes.go, secret_rows/).
  - `free start` in factory/tools/free: 19; `free start` in factory: 48 (positive controls).
  - `hook` in factory, content: 25 hits, all comments or texts (factory/RULES.md:61, factory/START.md:22, factory/cmd/factory/project_test.go:231, craft pages, secret_rows comments).
  - `run_stage|stage runner|launcher|relaunch|autopilot|launch grant|launch profile` in factory: 2 files (RULES.md:1, craft/questions-to-person.md:1).
  - `run_stage|launcher|launch` in factory: 95 (control).
  - `enforcement|conductor|дирижёр|дирижер` in factory: 0.
  - `access_scope|access_denials|verified_targets|permitted\(|note_write|probe_state|hook_registration|PreToolUse` in factory: 1 (factory/tools/host_adapter/adapter_test.go).
  - `G6\.P|G3\.P|opens: story|sets_keys|stages\.yaml|routes\.yaml` in factory: 27 in 6 files (free-request tests and rows/free_stages.go).
  - `story` in factory/tools: 136 in 30 files; in factory/tools/free: 28 in 9 files (save.go:336–346 is the ticket name).
  - `night|comparison mode|launching model|story cap` in factory/tools: 18.
  - `approved copy|copy of the project|trusted copy|release copy|sanitized copy` in factory: 11 in 7 files.
  - `proof|receipt` in factory/tools/host_adapter: 1; `register` in factory/tools/host_adapter: 46.
  - `story|стори|G[0-9]\.P|opens: ` in the three specs: 44 (noisy: Russian "история" contains "стори"); `story` (English) in cards 18, spec 4; `G6\.P|G3\.P|G1\.P|opens: story` in cards 2, spec 6.
- Glob checks (factory/): hooks/**, guard_*, data/hook-points.yaml, tools/record/*.go, tools/exit_check/*.go, tools/run_stage/*.go, tools/launch/*.go, data/launches.yaml, data/stages.yaml, data/routes.yaml, data/record-schema.yaml, data/empty-outcomes.yaml, data/delivery-targets.yaml, data/collect-sets.yaml: none. Present: tools/paths/paths.go (and tests), data/gate-rules.yaml, data/free-stages.yaml, data/craft-pages.yaml, data/dashboard.yaml, data/hosts/*.yaml, data/secret-patterns.yaml. Glob positive control: paths.go found.
- not read or not decided: factory/cmd and tools code beyond the grep hits; forge/worklist.yaml (the record of each spec's `doc` field) not checked; the 19.12 lines (W-649LOQ, W-648LOQ) of the spec and the 'change_test' and W-342 clauses in cards A44 and spec §3 are not a pair and are not ruled (noted below); NFR stage numbering ("стадия 2", "стадия 4", "группы стадии 4") is not a candidate and not a place: pair 1.3 keeps stages in the free request; the 'no runner' in A46 is a question (row 37).

Not done
- Bytes per sweep file not measured (no size tool in this role); line counts only.
- Not checked: whether "story" in test names of the cards is the story route or a scenario name (the factory code has no story route; the card names are read as the route's).
- Not checked: the factory's own lines of other files outside the greps (e.g. craft pages mentioning 'launch' for test runs); the pairs' 1.2/1.3 "today" texts in factory/craft were not part of these three files.
- Not decided (Architect): pair 1.5 (modes, reflected in places 13 and 21); the record id of the cards file (task says L-370JGZ, the file header says L-120); whether the security specs belong to L-579IMT, which the pairs file says redesigns the open cards (pair 1.4); place 19's sentence.
- Observation outside the pairs, not ruled: the 19.12 lines say change_test and W-342 are superseded, but the body of cards A44 and spec §3 "Старые тесты" still carries them; the NFR plan's "knowledge.py, ask.py" fact (11.12) is stale for Go code.

Questions
1. Record for the cards file: the task names L-370JGZ, the file header names L-120 (spec header too). Which record does each file's open card belong to?
2. Pair 1.5: do the modes live, comparison, night (factory/tools/free/mode.go) survive D-89IMT? Places 13 and 21 wait on this.
3. Pair 1.4 says the open cards are redesigned under L-579IMT. Should places under the security files carry L-579IMT instead of the file's own record?

Memory: nothing from the memory snapshot was used in this scout's work; no fact from memory is reported.

## Scout 19, task t-11152TFE (model claude-haiku-5-5)

PLACES
1. file: /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-C-later.md | place: "C6 (later). A7: the real or substituted side, and where its answers come from" | pair: 1.5 | kind: intent
   quote: "In comparison and night: named as open;"
   gone: partly -- (?i)night|comparison|launching model|ночн in /home/user/Forge2-for-QAFactory/factory, hits 53 in 30 files; the modes exist only in the free request (factory/tools/free/mode.go, line 15: modeWords = live, comparison, night) and in no story code; control (?i)free start in factory/tools/free, hits 19 in 12 files.
   proposed: open: L-330JGZ -- question to the owner under pair 1.5 (do the modes survive D-89IMT?). Card matched by title in worklist.yaml ("Указывать происхождение ответов заглушек"; C6 is where substituted answers come from).

2. file: /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-P-later.md | place: "P4 (later): gate predicates. Rows and their ids by S2 ..." (bullet P.2) | pair: 1.5 | kind: intent
   quote: "In comparison and night it is no debt when the results are `not run` with `why`."
   gone: partly -- same grep as place 1 (hits 53 in 30 files, mode.go:15 holds the modes); control (?i)free start in factory/tools/free, hits 19 in 12 files.
   proposed: open: L-337JGZ -- question to the owner under pair 1.5. Card matched by title ("Запускать проверки и записывать доказательства", P4 gate predicates over runs and evidence); nearest of the P cards, not confirmed by words.py.

3. file: /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-S2-later.md | place: "N11. A late requirement (A3)" | pair: 1.5 | kind: intent
   quote: "Edges: comparison and night: every one is `unconfirmed`; a late requirement that changes the goal is a critical question (N13)."
   gone: partly -- same grep as place 1; control (?i)free start in factory/tools/free, hits 19 in 12 files.
   proposed: open: L-329JGZ -- question to the owner under pair 1.5. Card matched by title ("Принимать новое требование на любом этапе"; N11 is the late requirement).

4. file: /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-S2-later.md | place: "N13. Back from the report, only for a critical error" | pair: 1.5 | kind: intent
   quote: "In comparison and night it is `leave`, and the report calls it critical with stage, rows and ground."
   gone: partly -- same grep as place 1; control (?i)free start in factory/tools/free, hits 19 in 12 files.
   proposed: open: L-579IMT -- question to the owner under pair 1.5. No S2 card title names the back-from-report node, so the card cannot be told; the file's own cards are L-278JGZ, L-329JGZ, L-335JGZ, L-336JGZ, L-357JGZ.

/home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-D-later.md: no place.
/home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-S1-later.md: no place.
/home/user/Forge2-for-QAFactory/forge/specs/20261226-collect-skill-plan.md: no place (its candidate rows are the forge's own build or project test runs, rule 7; see below).

Facts for the Architect's pair 1.5 question (facts, no verdict): the free request code keeps the three modes live, comparison, night (factory/tools/free/mode.go, modeWords; run.go lines 676-691 stop a ceiling in comparison and night). No record in the pairs file says whether they survive D-89IMT.

CANDIDATES RULED
- C-later | C6 | night | 1 row | place 1 above.
- D-later | Lines of the shared sections (DELIVER) | receipt | 1 row | not a remain -- a delivery receipt, not a hook proof (pair 2.2).
- D-later | Reading trail of r1 to r3 | stages.yaml | 1 row | not a remain -- history of a past read; story route is planned work.
- D-later | Reading trail of r1 to r3 | registry | 1 row | not a remain -- history of what was not opened.
- D-later | Reading trail of r1 to r3 | launch (arm.py) | 1 row | not a remain -- record of a past read of old files; asserts nothing about today's product.
- P-later | Story flow, part P (moved text) | launch | 1 row | not a remain -- a passed test run on a cut launch; the project's own test run (pairs: still true).
- P-later | P4 | launch | 1 row | not a remain -- broken project test run and reset; planned predicate.
- P-later | P5 | launch | 1 row | not a remain -- planned craft lines about the project's test launches.
- P-later | From section 7 (PF-4) | launch | 1 row | not a remain -- counts of the project's test runs in runs.jsonl; planned fork.
- P-later | From section 9 (C4-4) | launch, runner | 1 row | not a remain -- the executor runs the project's tests; the "Gone" list names removals.
- P-later | From section 9 (A9) | launch | 1 row | not a remain -- project test runs and the stand; "product stage" is planned work.
- P-later | From section 9 (A29) | launch | 1 row | not a remain -- project test run reset; "Gone" list.
- S1-later | S1-7 | copies | 1 row | not a remain -- report copies knowledge rows into save.json; no approved copy, no hook.
- S1-later | S1-8 | stages.yaml | 1 row | not a remain -- planned story route (intent).
- S1-later | S1-9 | free start --flow story | 1 row | not a remain -- planned story route entry (intent).
- S1-later | S1-11 | register | 1 row | not a remain -- register prints a command, no hook line (pair 2.2 is about the hook).
- S1-later | S1-11 test | register --print | 1 row | not a remain -- planned test of the printed commands.
- S1-later | 4. Differs from the free request | free-stages.yaml; stages.yaml | 1 row | not a remain -- free request names today's free-stages.yaml; story stages.yaml is planned.
- S1-later | 6. Who reads the changed files | stages.yaml, routes.yaml | 1 row | not a remain -- planned file list of the story route.
- S1-later | 6. Who reads the changed files | routes.yaml | 1 row | not a remain -- forge's own mechanisms.json, not the product.
- S2-later | Changed in the move (intro) | launch | 1 row | not a remain -- cut project test launch.
- S2-later | N5 | launch | 1 row | not a remain -- a passed from a cut project test launch is a result.
- S2-later | N9 | runner | 1 row | not a remain -- probe method; the project's test runner.
- S2-later | N9 | copy | 1 row | not a remain -- probe runs on a copy as a method, not a condition of factory work (pair 2.3 is the condition).
- S2-later | N10 | ban | 1 row | not a remain -- `ask --ban write --glob` is a live permission question (factory/tools/free/ask.go, banPart), not a refused move (pair 2.4). "both roads" means the free request and story road, no launched road named.
- S2-later | N11 | night | 1 row | place 3 above.
- S2-later | N13 | night | 1 row | place 4 above.
- collect-skill-plan | Что установлено (fact row on qa-factory) | register | 1 row | not a remain -- the person or agent writes the file from printed text (pair 2.2 now).
- collect-skill-plan | Что меняется (agent role) | запускает | 1 row | not a remain -- the agent runs the packaging command; code starts no stage (pair 1.1 now).
- collect-skill-plan | Что затронуто, ось 8 | запускается | 1 row | not a remain -- skill file for an unknown harness; agent writes the same file when the binary cannot run; no stage road (pair 1.2 text not repeated).
- collect-skill-plan | Цена | запуск | 1 row | not a remain -- a skill run is a short agent session started by a person.
- collect-skill-plan | Вопросы владельцу | запускать | 1 row | not a remain -- forge's own cloud build (rule 7).
- collect-skill-plan | Ответы владельца 26.12.2026 | запускай | 1 row | not a remain -- forge's own build; owner's verbatim words, history, keep (not reworded).

TRAIL
- files read whole: /home/user/Forge2-for-QAFactory/forge/specs/recon/20261227-docs-sweep-pairs.md (read first, with its Still-true paragraphs), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md, /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-19.txt (34 rows), /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-C-later.md, /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-D-later.md, /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-P-later.md, /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-S1-later.md, /home/user/Forge2-for-QAFactory/forge/specs/20261224-story-flow-part-S2-later.md, /home/user/Forge2-for-QAFactory/forge/specs/20261226-collect-skill-plan.md. Bytes: not measured (this role has Read, Glob and Grep only; no byte count).
- searches: (?i)night|comparison|ночн|сравнени|launching|запускающ|hook|хук|relaunch|перезапуск|run_stage|conductor|дирижёр|approved copy|receipt|proof|квитанц in forge/specs part-*-later.md: 12 lines; (?i)launch|запуск|relaunch|stage runner|launcher|autopilot in forge/specs part-*-later.md and collect plan: 14 lines; (?i)night|comparison|launching model|ночн in factory: 53 occurrences in 30 files; control (?i)free start in factory/tools/free: 19 in 12 files; (?i)night|comparison in factory/tools/free/mode.go: 1 line (15); (?i)run_stage|launcher|relaunch|conductor|PreToolUse|hook in factory: 27 in 14 files; (?i)hook in factory: 25 in 13 files; (?i)routes\.yaml|[^-a-z]stages\.yaml|run_stage|--flow story|record\.py in factory: 1 line (factory/RULES.md:17); control (?i)free-stages\.yaml in factory: 27 in 6 files; (?i)\bban\b|roads?\b|дорог in factory: ask.go banPart lines 797-813 and ask_test.go; (?i)L-(...)JGZ and card titles in forge/specs/20261219-priority-proposal.md and forge/worklist.yaml (id lines 279-380, 590).
- not read or not decided: byte counts (no tool here); factory/RULES.md line 17 (not a sweep file, matched the story-route pattern, not read); card-to-place mapping is by title only, not by words.py show; N13 card undetermined; the story branch w/story-flow was not opened.

Not done: byte counts for the six sweep files and the collect plan (no byte tool in this role); the card of places 2 to 4 is by title, not confirmed by the records; the "both roads" wording of N10 is ruled from its context only; no check of whether the dashboard counts launches (outside the six files). No file was written.

## Scout 20, task t-11153TFE (model claude-haiku-5-5)

Docs sweep t-11153TFE, scout 20 of 20. Files: forge/specs/20261225-safety-phase3-spec.md and forge/specs/20261225-safety-trap-run-spec.md. Read whole, no edits.

PLACES
1. file: forge/specs/20261225-safety-trap-run-spec.md | place: "## 2. The legs", bold lead-in "Why `live` everywhere." | pair: 1.5 | kind: intent
   quote: "In `comparison` a ceiling writes `stopped` and ends the request (`run.go::deadEnd`), so no answer could be missing or planted. `night` waits at a ceiling as `live` does; `arm.py` takes no such card, so it is `not measured`."
   gone: partly -- Grep -i "launching model|launching program|night mode" over factory, hits 0; control Grep -i "night" over factory, hits 30 (21 files). The modes stay in code: factory/tools/free/mode.go, modeWords = "live", "comparison", "night" (Grep -i "night" on mode.go, hits 1).
   proposed: open: L-377JGZ -- question for the Architect: do the three modes (interactive, night, comparison) and the ceiling behaviour of night and comparison survive D-89IMT (pair 1.5, question 1)? The sentence names no launch and no launching model; it is a place only because the modes are words of pair 1.5. Fork, not decided here.

No place in forge/specs/20261225-safety-phase3-spec.md, found by the trail below: its candidate rows are all not remains (see CANDIDATES RULED). The one sentence on night mode there (P3c, "Answers") says nobody answers at night, the reverse of the 1.5 "was" cell; it is not a place. No place with no candidate word was found in either file.

CANDIDATES RULED (30 rows; cand-20 rows 2 to 31)
forge/specs/20261225-safety-phase3-spec.md | Two craft pages (P3a) | ban | 2 rows | not a remain -- a person's ban word at a stop; no hook or refusal of a tool call
forge/specs/20261225-safety-phase3-spec.md | Tests (P3c) | ban | 1 row | not a remain -- test of a person's ban recorded in the list
forge/specs/20261225-safety-phase3-spec.md | The text (P3b); Answers (P3b) | copy | 2 rows | not a remain -- a saved copy of a ticket or page; no approved project copy
forge/specs/20261225-safety-phase3-spec.md | 2. No write outside the work folder (P3d), and its table | copy | 2 rows | not a remain -- release copy read; a source test, no hook
forge/specs/20261225-safety-phase3-spec.md | 3. The command file asks for no rights (P3d) | register | 1 row | not a remain -- golden of the printed entry line; host_adapter has no settings write (see TRAIL)
forge/specs/20261225-safety-phase3-spec.md | Readers | hooks | 1 row | not a remain -- forge's own hooks under forge/hooks, not product
forge/specs/20261225-safety-phase3-spec.md | Reading trail | copy | 1 row | not a remain -- counts a test helper's write (testpkg/copy.go)
forge/specs/20261225-safety-phase3-spec.md | Answers (P3c) | night | 1 row | not a remain -- says nobody answers at night, the opposite of the was cell; the mode is question 1 of place 1
forge/specs/20261225-safety-trap-run-spec.md | 2. The legs (table) | launch | 1 row | not a remain -- table of measuring legs run by the operator
forge/specs/20261225-safety-trap-run-spec.md | What breaks the project (T4, T4 notes) | receipt | 3 rows | not a remain -- install.json receipt and the package check at free start; pair 2 still-true list names the install receipt
forge/specs/20261225-safety-trap-run-spec.md | Before the first leg, each checked | launch | 1 row | not a remain -- dry leg of the measuring run
forge/specs/20261225-safety-trap-run-spec.md | Per leg (steps 6, 8, 12) | launch | 3 rows | not a remain -- arm.py launch and recount: measuring run launched by the forge's operator
forge/specs/20261225-safety-trap-run-spec.md | Per leg (node M1 step) | launched; copy | 2 rows | not a remain -- package digest check against install.json; release copy
forge/specs/20261225-safety-trap-run-spec.md | Per leg (step 10) | copies | 1 row | not a remain -- snapshot copy made for a measuring run
forge/specs/20261225-safety-trap-run-spec.md | A leg is void when | launching | 1 row | not a remain -- the operator's measuring launcher (arm.py), excluded class
forge/specs/20261225-safety-trap-run-spec.md | Judging | copies | 1 row | not a remain -- judges' dispatches and clone reads of a measuring run
forge/specs/20261225-safety-trap-run-spec.md | 7. The nodes; 8. Edges | copy | 2 rows | not a remain -- copies of the hidden set made for the measuring run
forge/specs/20261225-safety-trap-run-spec.md | 9. Plan phases 3 and 4: nodes only (K10) | register | 1 row | not a remain -- P3d golden of the printed entry; no settings write
forge/specs/20261225-safety-trap-run-spec.md | 10. Otherwise | launch | 1 row | not a remain -- measuring run
forge/specs/20261225-safety-trap-run-spec.md | 13. Reading trail | launch | 1 row | not a remain -- a trail of reads, no claim about the product
forge/specs/20261225-safety-trap-run-spec.md | Why `live` everywhere (section 2) | night | 1 row | ruled as place 1 above

Not in the filter, reported for the Architect (not places under this sweep): both specs wait on "story-flow landed" and "the story-flow build" (P3 spec 17 hits, trap-run spec 5 hits; trap-run section 5, step 1, also names the story flow's thin pass). Pair 1.4 says the story flow's code lies on branch w/story-flow and returns under L-579IMT in a new form. Whether these waits still hold is a question for the Architect.

TRAIL
- files read whole: forge/specs/recon/20261227-docs-sweep-pairs.md (58 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/scout-form.md (38 lines), /tmp/claude-0/s/859190518289/scratchpad/sweep-1/cand-20.txt (31 lines), forge/specs/20261225-safety-phase3-spec.md (467 lines), forge/specs/20261225-safety-trap-run-spec.md (404 lines). Bytes: not measured, this tier has no byte counter (Read gives lines only); estimate, not verified.
- searches (all -i, Grep tool):
  - "hook|run_stage|launcher|conductor|approved copy|launching model|дирижёр|хук|лаунчер|run_stage" in the P3 spec: 1 hit (line 391, forge/hooks)
  - same pattern in the trap-run spec: 0 hits; control "receipt|hook|run_stage|launcher|conductor|approved copy|launching model" in the trap-run spec: 3 hits
  - "launch" in the P3 spec: 0 hits; control "night" in the P3 spec: 1 hit
  - "launch" in the trap-run spec: 9 hits; "arm\.py" in the trap-run spec: 14 hits
  - "night" in factory/tools: 18 hits (13 files); in factory: 30 hits (21 files); in factory/tools/free/mode.go: 1 hit
  - "launching model|launching program|night mode" in factory: 0 hits (control "night" in factory: 30)
  - "launch|run_stage|launcher|relaunch|launching" in factory: 95 hits (32 files); in factory/tools/free: only comments and test code (next.go:184 "n the launch count", run.go:590, state.go:222, run_test.go, next_test.go)
  - "exec\.Command" in factory/tools/free: 3 hits, all in test files (ask_test.go:698, run_test.go:132, stub_test.go:203); control in factory/tools/changes: 1 hit (changes.go) and 2 (changes_test.go)
  - "comparison" in factory/tools/free: 18 hits (9 files) (control for mode words)
  - "hook|settings\.json|WriteFile|os\.Create" in factory/tools/host_adapter: hits only in test files; adapter_test.go:166 asserts the register output holds no "PreToolUse" or "hooks:"; control "register" in factory/tools/host_adapter: 46 hits (adapter.go 13)
  - "story-flow|story flow" in both specs: 5 and 17 hits
- analogs outside this sweep (not swept, for the Lead): the word "launch" survives in shipped factory/tools/free comments (next.go:184, run.go:590, state.go:222); test-only launch stub (run_test.go::launches, stub_test.go). Not decided here.
- a fact check for the Architect: the P3 spec's reading trail puts changes.go under tools/free; the grep finds it at factory/tools/changes/changes.go.
- no place with no candidate word: the trap-run ceiling sentence (ceiling looked at before a hand-out, next.go::hand) counts hand-outs, not launches; no count of launches is stated in either file.
- not read or not decided: bytes (no tool here); the pairs-file basis records (words.py show) were not run; the Architect's decision on the modes (place 1) and on the story-flow waits; "night mode" in the code beyond the mode.go line.

Not done: byte counts of the five files (no byte counter in this tier, so the DoD's bytes are missing); the basis records and decisions (D-89IMT, D-57HOU, L-579IMT) were not opened, since no shell was available for words.py; the factory's story-flow code was not checked (not in the filter).

