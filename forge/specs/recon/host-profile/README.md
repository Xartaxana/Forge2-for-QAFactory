# Host profile: what was carried from the old forge repository (08.12.2026)

Source: `Xartaxana/Forge-for-QAFactory` at commit 07ac5f506c13d306b8948ea7f46bb980d7c52190, read through the GitHub API by the Architect session 8bd14f5e on the owner's word ("Перенеси необходимое"). Byte copies, not edited. The frame's section 2e and card C4-5 point to the first file.

| file here | file there | what it is |
|---|---|---|
| `20261124-host-profile-hooks-plan.md` | `docs/tasks/specs/20261124-host-profile-hooks-plan.md` | the design note of 24.11.2026 with the owner's words and answers (sections 2, 16): the host profile as data, the point contract, one neutral event and verdict, the probe as acceptance, the floor at the stage gate, the profile assembled on an unknown harness |
| `experiment/notes.md` | `experiments/host-profile/notes.md` | the notebook of experiment t-1626: one hook assembled for four harnesses |
| `experiment/contract.json`, `experiment/profiles/*.json` | `experiments/host-profile/contract.json`, `profiles/` | the experiment's point contract and its four profiles as data: Claude Code, Codex, Copilot, Antigravity |
| `package-profiles/*.json` | `ai-packages/qa-factory/references/host-profiles/` | the profiles the old package shipped: `claude`, `codex`, `unknown` |

What binds card C4-5, measured there (the note's section 8; Claude Code and Codex proved live, Copilot and Antigravity offline only):
- the exit code is a fragile verdict channel: on Windows the shell turns exit 2 into 1, Codex passes the call silently, Antigravity ignores a non-zero exit -- the verdict goes to stdout with exit 0, rendered by the profile;
- the contract row of a point needs "on hook failure" (closed or open): where a host is open on failure the floor is owed even for a proved point;
- trust is a property of the registration: on Codex an install and every update of a hook need one act of the person;
- where the harness executable lies and its version are profile facts ("not in PATH" is not "not installed");
- the probe refuses only its own marker command (a first Codex run gave a false "proved": another hook made the refusal);
- hooks and the launch line are one phase: Copilot loads no hooks unattended without folder trust.

Not carried (old-package Python specs and code; named for whoever needs them): `docs/tasks/specs/20261124-host-profile-phase1-spec*.md`, `-launch-spec.md`, `-fixes-core*.md`, `-fixes-consumers*.md`, their reviews under `docs/tasks/specs/reviews/`, the reports `t-1617-host-sites-inventory.md`, `t-1618-host-piles-decisions.md`, `t-1707-hook-twins.md`, `t-1754-host-profile-tests-walk.md`, and the experiment's scripts `experiments/host-profile/{build,entry,live_probe,check_git_config}.py`.
