# World practice: how four agent frameworks install and upgrade (web digest, first pass)

Saved verbatim from the hand-back by the Architect, session 3ddd721b, 27.12.2026, for the idea L-705ZSB
(goal document `forge/specs/20261227-forge-standalone-plan.md`). The Architect's check of it stands in the goal document.

Report: how four coding-agent frameworks install and upgrade (pages read 2026-12-27; none show a date or version)

1. Spec Kit (README; upgrade guide at github.github.io/spec-kit/upgrade.html, the published form of docs/upgrade.md)
- a) `uv tool install specify-cli`, then `specify init my-project --integration copilot`. Writes agent command/skill folders (e.g. `.claude/skills/`, `.github/skills/`), `.specify/scripts/`, `.specify/templates/`, `.specify/memory/constitution.md`, and `.specify/integration.json`.
- b) `specify self upgrade` (CLI), then `specify integration upgrade <key>` and `specify extension update`. Overwrites integration command/skill files, and scripts/templates only if unchanged from the recorded managed copy. Leaves `specs/`, the constitution, and source code alone.
- c) A manifest: `.specify/integration.json` (lists `installed_integrations`), used to detect local edits.
- d) If a managed integration file was edited, the upgrade stops and asks you to inspect it or rerun with `--force`. Customised templates and scripts are preserved unless forced. The guide tells you to back them up yourself with `cp -r`.
- e) Project-level Spec Kit version: not stated on the pages read. `.specify/integration.json` records integrations; `specify self check` reports the CLI version.
- f) No major-version migration guide. Behaviour change: `/constitution` no longer edits templates; opt-in via `specify preset add constitution-sync`. IDE agents may show duplicate commands that must be deleted by hand.

2. BMAD-METHOD (README; docs.bmad-method.org/start/install-bmad/ and /start/upgrade-from-v6/)
- a) `npx bmad-method` (interactive) or `npx bmad-method install -m method -t claude-code -y`. Alternatives: `npx skills add bmad-code-org/BMAD-METHOD/skills/core-tools --skill '*'`, or native plugin marketplaces. Then `/bmad setup` writes `_bmad/` (config and helper scripts). Planning output goes to `_bmad-output/`.
- b) `npx bmad-method update` or `/bmad setup`, then `/bmad setup` again. Plugin-managed copies are not overwritten by setup. Which `_bmad/` files are overwritten on update: not stated on the pages read.
- c) `_bmad/custom/` holds team and personal customisations; config is layered TOML (`_bmad/config.toml` plus `_bmad/custom/`). Marked blocks in AGENTS.md: not stated.
- d) Overwrite, backup, or merge of user edits to framework skills: not stated. Setup flags incompatible overrides (`custom_incompatible`) and asks before removing retired skills.
- e) `/bmad status` or `npx bmad-method status` shows versions. Where the version is stored in the project: not stated.
- f) v6 to v7: back up `_bmad/` and `_bmad-output/` first. Setup offers the migration; it copies to `.v6-v7-migration-backup-<datetime>/` and changes nothing until approved. Manual work: move older `_bmad/custom/bmad-build*.toml` overrides into `_bmad/custom/bmad-agent-dev.toml` with `bmad-customize`. Staying on v6: `npx bmad-method@6 install`.

3. Superpowers (README only; no separate install or upgrade doc linked)
- a) Plugin installs, not file copies: `/plugin install superpowers@claude-plugins-official` (Claude Code), `gemini extensions install https://github.com/obra/superpowers`, `pi install git:github.com/obra/superpowers`, and others per harness. Files written into the project: not stated.
- b) Per harness: `gemini extensions update superpowers`, `qwen extensions update superpowers`, `devin plugins update superpowers`. Antigravity: reinstall with the same command. Claude Code update command: not stated. The README says updates are "often automatic". Which files are overwritten: not stated.
- c) Not stated.
- d) Not stated.
- e) The only version file named is `.version-bump.json`, used by maintainers' `scripts/bump-version.sh`. It is not a per-project record.
- f) Not stated. The README says to install separately for each harness.

4. OpenSpec (README; openspec.dev/docs/setup and /docs/upgrade-to-2)
- a) `openspec init` at project root, after installing the CLI (`npm install -g @fission-ai/openspec@latest`, `brew install openspec`, or the install script). Writes `openspec/` (`config.yaml`, `specs/`, `changes/`). Skills go to `~/.agents/skills/` by default (machine-wide). `openspec init --scope project` writes `.agents/skills/` plus per-tool links such as `.claude/skills/`.
- b) Upgrade the CLI, then run `openspec update` in each project; `openspec update --dry-run` previews changes. `update` replaces each built-in skill folder in `.agents/skills/` whole. Custom skills with their own names are not touched. Whether `openspec/specs/` and `changes/` are touched: not stated.
- c) Custom content goes in `openspec/config.yaml` (`context` and `rules`) or in a skill with a different name. Marked blocks in CLAUDE.md or AGENTS.md appear only as legacy 1.x leftovers. No manifest documented on the pages read.
- d) Edits inside built-in skill folders are removed without a message on update, so the upgrade page says to save them first. Edited legacy command files are kept and listed for manual review. `--force` removes them without asking.
- e) Project-level version: not stated. Skill content follows the CLI version ("If you downgrade the CLI, update installs that version's instructions").
- f) 1.x to 2.0: run `openspec update` per project, commit first. Commands such as `/opsx:propose` become skills such as `openspec-propose`. Windows users need git symlinks and Developer Mode. Staying on 1.x: `npm install -g @fission-ai/openspec@1`.

Trail (URLs read)
- https://github.com/github/spec-kit (README; no date)
- https://github.github.io/spec-kit/upgrade.html (no date or version shown)
- https://github.com/bmad-code-org/BMAD-METHOD (README; v7 banner, no date)
- https://docs.bmad-method.org/start/install-bmad/ (no date)
- https://docs.bmad-method.org/start/upgrade-from-v6/ (cites 6.12.4 to 7.3; no date)
- https://github.com/obra/superpowers (README; no date)
- https://github.com/Fission-AI/OpenSpec (README; no date)
- https://openspec.dev/docs/setup (no date)
- https://openspec.dev/docs/upgrade-to-2 (no date; cites v1.17.0)

Not followed: Superpowers docs/README.*.md harness pages, the Spec Kit integrations/cli.html page, and the OpenSpec 2.1 upgrade page.

No text on these pages read as an instruction to an AI agent.
