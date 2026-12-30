# Phase 2 of the standalone forge: brief for the designer (L-705ZSB)

By the Lead, 28.12.2026. Goal document: `forge/specs/20261227-forge-standalone-plan.md`, sections "Что меняется" and "Фазы" (phase 2). Phase 1's frame: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md`. Base: main with N1 to N13 and N15, plus N14 as `forge/specs/20261228-forge-standalone-n14-close-spec.md` says.

Память: состав поставки форджа; сборка выпуска; подключаемые части; журнал изменений / release composition; release build; optional parts; changelog; manifest -- ничего о выпуске форджа (совпадения только о пакете фабрики)

## What phase 2 gives

One command here builds a folder that is the forge, version and all, ready to replace the whole content of `Xartaxana/Supervised-Delegation`. In an empty folder that release starts a project and passes its own tests. Nothing is sent by the command: a push to that repository, a tag and an install elsewhere wait for the owner's word each time.

Success, measured on Actions: the built release alone, `start_project.py`, one commit, the eight commands of the N14 spec (section 2) exit 0, and `pytest forge/tests` green on Linux.

## Measured

- `forge/specs/recon/20261228-L-705ZSB-release-tree-spike.md`: 175 general files stand alone; two causes give every red test on Linux (a general test that calls the project's `carry.py`; `replay.py::template` that copies the project's `worklist-rows.yaml`); about two minutes.
- What is general is computed today: every tracked file no glob of `project_files` covers (`project.py::covers`). There is no hand-written list.
- `Xartaxana/Supervised-Delegation`: public, MIT, tags v0.1.0 to v0.9.0, no GitHub releases; its content (rules, `PROCESS/`, `gateway/`, `tools/`) is replaced whole (W-872ZSB).
- The secret table a commit hook needs is `factory/data/secret-patterns.yaml`; `start_project.py` prints that it must be brought by hand.

## Ruled, not to be reopened

1. The list of a release is computed from `project_files`, never kept by hand beside it. What a release adds to it (the secret table, a license, a first page, a changelog, a version) is data with one row per file.
2. One road: `factory_build.py package` already assembles a folder, checks parts, prints a digest and refuses with a door. The forge's build uses the same form; code common to both is shared, not copied. Say what is shared and where it lives, given that `factory_build.py` is a project file.
3. The history of Supervised-Delegation and its tags stay; a release is one commit that replaces the content. The command makes the folder and prints what differs from a checkout of that repository when it is given one; the commit and the push are the Lead's act on the owner's word.
4. The version is one value in one file, read by the tools; `1.0.0` is set only with the owner's word in phase 5, so builds before it carry a pre-release mark.
5. The changelog is a new main document the owner approved with the plan; its row in the register of `forge/siblings.md` belongs to the spec.
6. Work through an API is a part that can be left out, taken from this forge's `chat_gateway.py`, not from the old `gateway/` (W-874ZSB). Its use must not need the measuring folder.
7. The 114 owner records in `forge/forge-words.yaml` ship. The Architect reads them before the first release: a step of the release page, not of the code.
8. The description of the forge's mechanisms (L-707ZSB) ships. It is written apart; the spec gives it a place, a check that it is there, and nothing of its content.
9. Install and update are phase 3. Phase 2 owes it one thing: a manifest inside the release, with the version and, per file, its path, digest and part. Its form must let phase 3 tell a file the project changed from one it did not.
10. Tests that need a project's tool leave the general tests; a new import or call of one is caught by the run of the release tree on Actions, no scanner is added.

## To be designed

- The parts: core, and which optional ones. Candidates: the API connection; the counting tool of the calibration (`measure/tools/calibration.py`, 289 lines, imports only forge tools); the other vendor's adapter (`codex_arm.py`, imports `arm.py`, 2,225 lines); the role exams; the model of the writers (`forge/models/`, `tlc.py`, `replay.py` and their test); the mod `cost-band`; the board. For each: what a project loses without it, what the general rules and tests assume about it, its files, its key in `project.json`.
- Where moved tools live, and what stays under `measure/` here.
- What a new project gets for its own CI, its secret table and `forge/remote.json`: shipped as files of the release, or written by `start_project.py`. The board's publishing workflow never arrives switched on (frame, section 2).
- The first page of the release and `docs/`: `product_docs.py readme` builds the factory's; say whether the forge takes the same command with a second data file.
- The CI rows here: build the release and run its tests. Which event, which systems. Measured price: two minutes on Linux; Windows has faults of its own, listed in the measurement, to be fixed or named.
- `.gitignore`, `.gitattributes`, `AGENTS.md`, the host settings `.claude/settings.json` and `.codex/`: what of them is the forge's and what is this repository's.
- The nodes: 4 to 6, each with owns, edges, tests, estimate and order. The first one is small: the two causes of the measurement.

## Edges the spec must answer

A dirty tree; an untracked general file; a tracked file missing on disk; a part switched off that another needs; a file named by two parts or by none; a link or a path outside; the output folder present; two builds of one commit differ or not, by system; a line end; a version equal to a tag that exists; a file of this project that a general file names (checked by `ties.py`); a name that differs only by case; a Cyrillic file name (`forge/board/Открыть доску.cmd`).

## Form

English, at most 40,000 bytes, `forge/specs/20261228-forge-standalone-phase2-spec.md`. If the parts or the shared build code do not fit, hand back `decomposable:` with the cut. Forks come back as questions with a recommendation. Head line for the outside review: `other-vendor: planned, one session, on the commit our plan critic reads`.

## Readers of the files this touches

`git grep -il <name>` without specs, archive, logs and runs, 28.12.2026:

- `factory_build.py`: `.github/workflows/release.yml`, `factory/cmd/factory/version.go`, `forge/project/{COORDINATOR.md,PAGES.md,ci-jobs.json,mechanisms.json,project.json}`, `forge/tools/{dispatch_go,install_smoke}.py`, `forge/tests/{test_factory_build,test_dispatch_go,test_home}.py`, cards of `measure/free-path/`
- `start_project.py`: `forge/mechanisms.json`, `forge/tools/project.py`, `forge/tests/{test_start_project,test_journal_dispatch}.py`
- `replay.py`: `forge/mechanisms.json`, `forge/tests/test_writers_model.py`
- `product_docs.py`: skill `product-docs`, `forge/COORDINATOR.md`, `forge/calibration.md`, `forge/ci-jobs.json`, `forge/hooks/git/pre-push`, `forge/mechanisms.json`, `forge/project/mechanisms.json`, `forge/tests/{test_product_docs,test_hooks,test_home}.py`
- `chat_gateway.py`: `forge/project/mechanisms.json`, `forge/baselines/vulture.json`, `measure/tools/seeded.py`, `measure/tests/test_seeded.py`, `measure/seeded/EXAMS.md`
- `calibration.py`: `forge/project/{mechanisms,project}.json`, `forge/tools/{dispatch,retro}.py`, `forge/tests/test_dispatch_checks.py`, `measure/tests/test_calibration.py`
- `codex_arm.py`: `forge/project/{mechanisms,project}.json`, `forge/tests/test_home.py`
