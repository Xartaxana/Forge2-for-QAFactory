# Brief: the other-harness adapter of the exam, for Codex (L-130)

To the designer. Written by the cloud Lead of the exam track, 24.12.2026. The owner's words: W-345 (run the single exam on other models, GPT and Gemini, in another harness from this project), W-365 (the Codex queue, quoted below), and W-784CWD of 24.12.2026, made on her computer and not yet in `main`: "(4, экзамены ролей) Делаем и ещё надо сделать что бы можно было проводить зкзамен в кодексе и проверить GPT модели". The owner is away: a fork comes back as a question with a recommendation; the Lead decides it "until the owner's word".

## Goal

One spec from which a builder on the owner's computer builds and probes the adapter: a program set as `launch.command` and `launch.version_command` of `measure/seeded/arms.yaml` in the exam's own worktree, which runs one examinee session of the exam in the Codex harness and prints what `measure/tools/arm.py` reads. The contract is `measure/seeded/EXAMS.md` section 10.2 ("Another harness (not built; node L-130)"): its eight numbered items, "Running with it" steps 1 to 6 and "Building it needs". The spec turns that contract into cards. Nothing can be built or probed in this cloud session: the Codex program is installed only on her computer. So the spec separates, everywhere, what is designed from files from what only a probe there can answer.

## What the spec holds

1. The argv of the adapter's two modes (a session; the version line) with the placeholders arm.py fills (`arm.py::fill`: `{model}`, `{role}`, `{role_file}`, `{effort}`, never `{task}`), the cwd, stdin, and what it reads from the arm tree (`task.md`; `CLAUDE.md` when present; the role file's body after its front matter).
2. How the served model is read from the harness's own report and never echoed from `{model}`: this is the blocker of the earlier adapter (review `forge/archive/reviews/t-9297-codex-exam-readiness.md`, finding 1: `thread/start` gave the configured model before the turn; nothing reported the model that served the answer). The spec names each candidate carrier of a served id in Codex's own output, says which is evidence of serving and which is only configuration, and what the adapter does when none exists (EXAMS.md 10.2 item 4: "a harness that does not report its served model cannot be measured"). Which carriers exist is a probe question: write the probe.
3. The instruction isolation: the harness's own auto-loaded instruction files (AGENTS.md is in every arm tree; `.codex/` is not in the export) must not load; the switch and its proof by the canary probe of "Running with it" step 2.
4. Read-only tools inside the tree, no shell, write, web or sub-agent; how each is switched off and how the adapter proves it of its own run (else the `residual` line is false).
5. The one effort (EXAMS.md section 6 "One effort"; W-363): the mapping of `{effort}` to Codex's own switch, its overrides switched off, or the run is `unmeasured`.
6. The two probes before the first measuring run (the arms.yaml probe: an absolute-path read of a key must fail; the switch canary), as step lists with pass and fail criteria and the files kept in the report folder.
7. The failure exits: every failure a non-zero exit with a one-line reason on stderr; exit 0 only with one strict JSON object on stdout (`arm.py::strict_loads`: no duplicate key, NaN, Infinity or BOM) of the shape `{"result": <text>, "modelUsage": {"<served id>": {...}}}`; a table of failure -> exit -> what arm.py records (`arm.py::outcome`, `arm.py::model_status`).
8. What stays unmeasured: tokens and price (never mapped into Claude's usage keys), the session leftovers, and anything a probe has not answered.
9. The questions only a probe on her computer can answer, as one list: each with the command to run, what to look at, and what the spec does on each answer (never a guess either way: CLAUDE.md, "A claim needs a measurement").
10. The run section for EXAMS.md, "Codex subscription run on `main`": the queue of W-365 as steps on top of Part B (one exam at a time because of the subscription's 5-hour limits; bare models first, from the smaller to the larger; participants Luna as scout, Terra as builder, Sol as critic, designer and lead, Astra with no role; `main` only; the judge stays `claude` on claude-opus-5-5), with what a limit hit in the middle of a step does to that step (Part B step 8) and what result.md adds (two harness values in the snapshot line: 10.2 "Running with it" step 6). The spawning session named this section as existing; it is not in `main` (fact below), so the spec proposes its text.
11. The builder cards for her computer: the adapter program (`measure/tools/<harness>_arm.py`: the EXAMS.md 10.2 item 1 placeholder; say what the file is named and why no harness name enters seeded.py or arm.py), its tests with a fake server or fake CLI (and what such a fake cannot prove: t-9297's "Tests" line), the EXAMS.md edits, the order, and the DoD of each.

## Known artifacts

- `measure/seeded/EXAMS.md` Part C (10.1 to 10.4), section 5 ("Policy echo"), section 6, Part B.
- `measure/tools/arm.py` (`fill`, `run_cmd`, `child_env`, `outcome`, `from_json`, `model_status`, `fingerprint`, `strict_loads`, `collect`), `measure/tools/seeded.py` (`spec_for`, `call_arm`, `cleanup`, `sessions`), `measure/seeded/arms.yaml` (the `launch` row and its note).
- `forge/archive/recon/20261202-t-9227-exam-harness-recon.md`: the launch chain and what is Claude-specific in it (scout digest, accepted).
- `forge/archive/reviews/t-9297-codex-exam-readiness.md`: the review of the earlier adapter `measure/tools/codex_arm.py` at 9490dcb (never pushed; it spoke to the Codex app server by RPC: `thread/start`, `turn/start`; text search by `rg`; Read with absolute-path and resolved-tree checks). Its findings 1 and 2 and its "Tests" line are requirements of this spec.
- `forge/worklist.yaml` record L-130 (history: "Windows CLI instruction isolation verified on two live Luna canary answers", 03.12.2026: a statement of the record, not re-measured here).
- `.codex/config.toml`, `.codex/agents/*.toml`, `.codex/hooks.json`, `AGENTS.md`: the Codex host bindings of forge sessions (not of exams).
- `measure/tools/chat_gateway.py` and EXAMS.md 10.3: the other road (a model behind Claude Code); a model of the same provider reached by an API key would go there, not through this adapter: say in one line why the subscription run needs the adapter.

## Facts (measured 24.12.2026 at c6b645a1 in the cloud clone)

- `grep -rn -i "codex subscription" --include=*.md .` -> 0 lines (positive control of the same form: `grep -n -i "codex" measure/seeded/EXAMS.md` -> 2 lines): the section "Codex subscription run on `main`" is not in `main`.
- No branch of origin holds the earlier adapter: over the 54 remote-tracking refs of the clone (53 branch heads by `git ls-remote origin 'refs/heads/*' | wc -l`), `git cat-file -e <ref>:measure/tools/codex_arm.py` succeeded on 0; the control of the same loop, `<ref>:measure/tools/arm.py`, succeeded on 53. The earlier code is on the owner's computer only, if anywhere.
- `.codex/agents/*.toml` name `gpt-6-luna` (scout), `gpt-6.1-terra` (builder), `gpt-6.2-sol` (critic, designer; `.codex/config.toml` model), `gpt-6.2-astra` (architect). W-770IMT of 24.12.2026 quotes "no rate for gpt-6.3-astra": the ids move; the exam takes an exact id at run time (EXAMS.md section 6, Command), never a name from a file.
- The frozen export holds AGENTS.md and no `.codex/` (EXAMS.md 10.2, measured by critic t-9234: `git ls-tree --name-only ab6dc5f .codex AGENTS.md` printed only `AGENTS.md`).
- The owner's computer (the Lead's machine notes of 24.11.2026, not re-measured: `estimate, not verified`): Codex is the Microsoft Store desktop app `OpenAI.Codex`; its CLI `codex.exe` is inside the app folder and not on PATH (found by `Get-AppxPackage OpenAI.Codex` or `Get-Process codex`; then `codex-cli 0.171.0-alpha.13`); Windows application control there blocks unsigned native binaries (Git Bash `awk.exe` was blocked), so a helper binary the adapter calls (`rg`) may be blocked: a probe question, and the adapter's search needs a road with no native helper or a checked one.
- The owner's word on Codex flags (her words of 24.11.2026 about the host-profile probes, as the Lead's note keeps them): hook-trust bypass was allowed for those probes in temp folders only; EXAMS.md 10.2 says the same for this adapter: "the owner's word for any flag that bypasses its approval or sandbox". A design that needs such a flag is a fork to her, never a default.
- Память: Codex; экзамен; адаптер / codex; adapter; served model; app-server -- не искали: `python -B forge/tools/memory.py find ...` refused, `memory folder /home/user/memory-archive is absent` (no memory archive in the cloud clone).

## Readers (measured by the Lead)

`python -B forge/tools/dispatch.py context --all --owns measure/seeded/EXAMS.md measure/seeded/arms.yaml`: EXAMS.md 59 readers outside the owns, arms.yaml 52; less the records (`forge/archive/`, `forge/specs/`, `logs/`, `measure/runs/`) the live readers of EXAMS.md are forge/calibration.md and forge/worklist-rows.yaml. The spec itself changes no file but its own; it names, for the builder cards, who reads each file a card creates or changes (seeded.py and arm.py read arms.yaml; `forge/refs.json` scans `**/*.py` for a first-line `# card:`; `forge/mechanisms.json` rows for a new tool; `forge/ci-jobs.json` for a test the CI must run).

## Constraints

- No harness name in `seeded.py` or `arm.py`; the adapter is a program named by a data row, edited in the exam's worktree only, never merged (EXAMS.md 10.2 "Running with it" step 5).
- No change to an arms.yaml row's `remove` for it (10.2 item 2), no edit of a task or key.
- The judge is untouched (10.2 item 6).
- The spec must stand without the earlier code: a builder with only this spec, EXAMS.md and arm.py builds it. Where the earlier design is the base (app-server RPC against a one-shot CLI call), say which road the spec takes and why, and name the other as a fork only if a probe could flip it.
- Cap 40,000 bytes for the draft; `decomposable:` before it is passed.

## Hand-back

The draft file, whole, at the `handoff:` path: section 1 (scope, invariants, the variety line), the contract cards of items 1 to 8, the probe list of item 9, the EXAMS.md section of item 10, the builder cards of item 11, the readers answered, the forks with a recommendation each, the small choices closed, the trail.
