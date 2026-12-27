<!-- scout t-11142ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

Digest, t-11142ERL (scout, read-only; no files written; no journal accept/reject run; verdict: none, recon only).

## 1. What a person can do

- No page-specific command exists. Pages reach work only through the free request flow or `collect` page pointers. `pages_check` is not in `factory/cmd/factory/main.go::commands`.
- Without a request: `host_adapter register --print` (`factory/tools/host_adapter/adapter.go::register`, `commandBlock`) prints the entry line (`common.entry_line` with `<package>`, `<call>`, `<command place>` filled) and the command block (`command_text` plus `(light-factory command)`). No craft page text is printed. `register` only prints.
- Inside a free request (`factory/tools/free/brief.go`):
  - Planner (`fill.planner`): gets `test_page`/`view_page` from the first row of `factory/data/free-stages.yaml`, and `pages` = `rows.MAX_PAGES` (3, `factory/tools/rows/brief.go`). It does not call `fill.page`, so it gets no page text.
  - Performer (`fill.executor`): gets `plan.ExecutorPages` plus `stagePage`, each read by `fill.page` from the record and handed whole under `### Page <id>` (slot `page`, `part_exec_pages`).
  - Checker (`fill.checker`, `factory/tools/free/feed.go::pageText`): gets the group `plan.Checks[n-1].Pages`, each read from `pages/<pg>.md`.
  - Onboarding (`factory/tools/free/run.go`, ~L82-85): the onboarding row's `page` becomes the one executor page.
- Copy into the request record: `factory/tools/free/record.go::craftFiles`, called by `record.go::Open`. It copies all 33 index pages to `pages/<page id>.md` and writes `index.md` (title per page, `Gives:` from `pagescheck.OutcomeParagraph`, actions with their `read_when` pages). The record folder is `free/<id>/` (`factory/tools/free/state.go::place`, `name: "free/"+id`), relative to the store's work root; the project-relative form comes from `paths.WorkRel`, not read.
- Pages a plan names (`factory/tools/free/gates.go`): `actions[].pages` (`pageProblems`), `checks[].pages`, `executor_pages` (`checkPlan`). With `tests_product` true, `test_page` must be in `executor_pages` and in one checker group; with `person_sees` also true, `view_page` is held the same way (`testingProblems`, `heldProblems`).
- Self-check and How checked: both sit in each page file, in its `## How checked` section (exactly one required, `factory/tools/pages_check/run_test.go::renderSection`). Layout: the line equal to `self_check_open`, a bullet list, the line equal to `self_check_close` (`selfCheckEnd`); then a generated block: `how_checked_head`, the `common.critic_criteria` lines, then the row's `critic_criteria` (`renderCriteria`). `factory/craft/requirements.md` lines 119-141 show it.
- Who reads which: the program does not split the section at run time. The whole page goes to the performer and to checkers. The split (performer reads self-check, checker reads How checked) is by wording only. Non-test code has no reader of `SelfCheckOpen`, `SelfCheckClose`, `HowCheckedHead` or `CriticCriteria`.

## 2. Commands and flags

- `host_adapter` (`factory/tools/host_adapter/adapter.go::Usage`): `host_adapter list | register --print [--profile <id>] [--name <name>]`.
- `free` (`factory/tools/free/free.go::Usage`): `start --request-file <file> [--ticket <n>] [--new]`; `start --onboard [--request-file <file>] [--new]`; `status [--task <id>]`; `resume --task <id> --choice <retry|without|go_on|stop>`; `next --task <id>`; `said --task <id> --checker <n> --page <p> --file <file>` (and the question form); `ask`; `ceiling --set`.
- `collect` (`factory/tools/collect/collect.go::Usage`): `collect words --file <file> | collect finding [--kind <word>] [--task <id>] --file <file>`. Page pointers in steps go through `collect.go::normalize` and `resolvePage` (id, index file string, or path under `factory/craft/`).
- `pages_check`: no command. The checker is `run` in `factory/tools/pages_check/run_test.go` (a `_test.go` file). Its only caller is `pages_check_test.go::TestShippedIndex`, which calls `run("../..")`. Flag `-write-how-checked` (`run_test.go`) is reached only via `go -C factory test ./tools/pages_check -run ^TestShippedIndex$ -args -write-how-checked`. `forge/tools/go_checks.py` runs the fuzz target `FuzzRenderPage` (old forge tooling, outside `factory/`).

## 3. What is stored and where

- `factory/data/craft-pages.yaml` (schema `craft-pages/1`). Top-level keys: `schema`, `common`, `actions`, `pages`, `not_carried`.
  - `actions`: 38 rows (`id`, `text`). `pages`: 33 rows. `not_carried`: 7 rows (`id`, `reason`).
  - Count: `^      "id": "` matched 78 = 38 + 33 + 7 (the 38 by reading the list).
- `common` (struct `factory/tools/pages_check/selfcheck.go::Common`): `self_check_open`, `self_check_close`, `how_checked_head`, `critic_criteria` (6 lines), `entry_line`, `command_name` (`qa-factory`), `command_about`, `command_text` (9 lines), `command_default` (`place` `<work>/%(name)s.md`, `head` [], `call` `%(name)s: <request>`; `status` optional, struct `CommandForm`).
- Per-page row: `id`, `file` (`factory/craft/<name>.md`), `read_when` (action ids), `title`, `statements` (`refs:`/`slices:` ids), `critic_criteria` (per-page How checked lines), `seeded_set` (null in all 33 rows as read). The self-check questions and How checked text are not row fields; they live in the page file. `statements` is empty in 19 rows, non-empty in 14.
  - Non-test run-time readers: `Title` (`record.go`) and `ReadWhen` (`record.go`). No non-test reader of `Statements`, `NotCarried`, `SeededSet` or `CriticCriteria` was found.
- Row count and coverage: 33 `"file": "factory/craft/` rows; 33 `.md` files in `factory/craft/`. The sets match name by name. Coverage is enforced only by `run_test.go::validateFiles` (test-only).
- Request record copies: `free/<id>/pages/<page id>.md` (all 33) and `free/<id>/index.md` (`record.go::craftFiles`).
- `factory/data/free-stages.yaml`: `free_plan` (first row) has `test_page` "deep-look" and `view_page` "manual-pass"; `free_onboard` has `page` "onboarding"; other rows carry no page key. Read by `factory/tools/rows/free_stages.go::FreeStages`.
- Host command form: `factory/data/hosts/claude-code.yaml` key `command` (place `.claude/skills/%(name)s/SKILL.md`, head, call `/%(name)s <request>`). `factory/data/hosts/codex.yaml` has no `command` key, so the default `common.command_default` applies (`adapter.go::commandBlock`).
- Package-only reads: `pages_check.go::ReadIndex` uses `local.PackageData`; `due.go` (comment) says only package data is read, with no fallback to project files.

## 4. Where the product stops and asks

No code path asks the person a question about a page. Refusals found:
- `pages_check.go::ReadIndex`: missing or unreadable index is an error. `adapter.go::register` refuses an empty `entry_line` and empty `command_text`, and a head line holding a block mark.
- `record.go::craftFiles`: a page path outside `factory/craft/`, or an unreadable page file, fails the request open ("restore the trusted package").
- `brief.go::fill.page`: a missing record page refuses the brief.
- `gates.go`: "action … names page … which is not in the index" (`pageProblems`); "`executor_pages` names page …" (`checkPlan`); tied-page and `tests_product`/`person_sees` messages (`heldProblems`, `testingProblems`).
- `collect.go::resolvePage`: "unknown page".
- `rows/free_stages.go` (`freeRowProblem`, `pageKeyProblem`): first row needs `test_page` and `view_page`; later rows must not carry them; `page` is one id; an onboarding row must have `page` (`run.go` refuses an onboarding row without one).
- Named in `common.command_text`, not verified as code: "ask the person in one line" when the command has no request. Found in code: `free.go` subcommands `status`, `resume`, `said`. Not established: whether any page-level question reaches the person (`free/ask.go` not traced for pages).

## 5. What it does not do

- No person or project can add or replace a page at run time, by code found. `pages_check.go::PagePath` accepts only `factory/craft/<name>.md` with `[a-z0-9-]`. Search: `craft|craft-pages` across `factory/tools` non-test; hits only in pages_check, collect, free, host_adapter, rows; none copies a project file into `craft/`. Not established: how a package update reaches a project (`factory/tools/install` not traced).
- No validation at run time: all index checks (`validateFiles`, `checkFile`, `renderPage`, coverage, internal-reference scan) are in `run_test.go`, which the shipped program does not compile.
- No write at run time to pages or `craft-pages.yaml`; the only writer is the test flag.
- No run-time parse of self-check or How checked (section 1).
- The planner gets no page text (`fill.planner` does not call `fill.page`).

Verification: no file was edited, so no post-edit run was owed. This role has no shell tool, so `TestShippedIndex` was not run. The 33/33 and 78 counts come from reading and counting, not from the checker.

## Trail

Files read: `factory/data/craft-pages.yaml` (all); `factory/tools/pages_check/selfcheck.go`, `pages_check.go`, `due.go`, `run_test.go` (L236-432, L1-100), `selfcheck_test.go` (partial), `pages_check_test.go` (partial); `factory/tools/rows/free_stages.go`, `brief.go` (L1-60); `factory/tools/free/record.go` (L1-131), `brief.go` (L100-216), `feed.go` (L1-45), `gates.go` (L296-370, L434-443), `run.go` (L76-90), `free.go` (L22-40); `factory/tools/collect/collect.go` (L414-440); `factory/tools/host_adapter/adapter.go` (L340-434); `factory/data/free-stages.yaml`; `factory/data/hosts/claude-code.yaml`; `factory/craft/requirements.md` (L117-142).

Globs: `factory/craft/**` (33); `factory/tools/pages_check/**` (6); `factory/tools/rows/**` (~25); `factory/data/hosts/*.yaml` (2).

Greps (hit counts):
- `pages_check|pagescheck` in `factory` (count): 193 occurrences in 21 files.
- `pages_check|write-how-checked|craft-pages` repo-wide: 60 files (limit reached).
- `(?i)commands|pages|check` in `main.go`: 9 hits. Positive control `(?i)host_adapter|host adapter` in `main.go`: 2 hits.
- `"file": "factory/craft/"` in `craft-pages.yaml`: 33.
- `^      "id": "` in `craft-pages.yaml`: 78.
- Non-test `\.Statements|\.NotCarried|\.SeededSet|\.Title\b|\.ReadWhen|\.CriticCriteria|\.SelfCheck|\.HowChecked|\.CommandText|\.CommandAbout|\.CommandName|\.EntryLine` in `factory`: hits only for `Title`, `ReadWhen`, `EntryLine`, `CommandName`, `CommandText`, `CommandAbout` (positive control: `\.Title`, `\.ReadWhen` matched).
- Non-test `\.Page\b|TestPage|ViewPage|executor_pages|craftFiles|RenderBrief\(` in `factory`: hits in `free/`, `rows/`, `collect/`.
- `craft` in `factory/tools` non-test: hits in collect, free, host_adapter, pages_check, rows; none in install or local.
- `func main\(|pages_check|pagescheck\.Run|\brun\(root` in `*.go` repo-wide: `main` at `factory/cmd/factory/main.go`; no non-test caller of pages_check `run`.
- `"command"|command:` in `factory/data/hosts`: 2 hits in claude-code.yaml, 0 in codex.yaml.

Not done:
- Not run: `TestShippedIndex`, any `go test`, any shell command (no shell tool for this role).
- Not traced: `factory/tools/install` (package to project delivery); `paths.WorkRel`; `free/ask.go` for page questions; the final-stage brief; `factory/data/assignments.yaml` rows for `part_exec_pages` and `part_checkers`.
- Not checked: whether CI runs the pages_check tests (`forge/ci-jobs.json` not searched).
- Craft page texts used only for structure and counts; no sentence of a page or of the entry text was taken as a fact about the program.
- Memory: not consulted; no user-memory facts used.
