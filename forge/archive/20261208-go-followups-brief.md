# Brief: the spec and the rules follow D-40 (factory code in Go) -- L-154 items 1, 2, 3 and the stale half of 5 (the Lead, 08.12.2026)

Intent brief for a designer (COORDINATOR, Delegation and roles). The decision is made (D-40, the owner's words W-386, W-387, W-389, the Architect's queue `forge/specs/reviews/20261208-architect-queue.md`, section Factory language); this draft turns it into passages the Lead applies, and returns forks as questions. Nothing here re-opens the language.

## What the draft delivers

Passages in the form of the spec walk drafts (target, Old, New; Old found exactly once at HEAD), plus at most two new cards, for:

1. **Frame** (`forge/specs/20261125-forge2-light-factory-spec.md`): fork F10 reads the decision (Go, standard library, D-40); one frame line: a tool name is a command name, its extension names no language, the tools are subcommands of one executable, invoked `factory <tool> ...` (the form named once); fork F31 (a host without Python 3) re-read under D-40 -- its lines in the frame and in parts 3b, 4-2, 4-3, 4b-4, 8 (9 lines in 6 files, `grep -c F31`) each get a verdict: moot, reworded, or kept with a reason; the one `PyYAML` line. The 98 `.py` names in the cards are NOT renamed (W-387, 2).
2. **Data syntax** (W-387, 9: JSON syntax only, no YAML library): the spec names 341 lines with `.yaml` file names (`record.yaml`, `gate-rules.yaml`, `secret-patterns.yaml`, ...). Say what a reader of a card must do differently now: whether any passage relies on a YAML-only feature (comments in a data file, anchors, multi-line strings, an unquoted key) and how each such place reads in JSON syntax; whether the file names keep `.yaml` (the extension as a name, like the tools) or change -- a fork, returned with a recommendation.
3. **Build and delivery**: who builds the executables (a CI job cross-builds), which targets (the probe built windows/amd64, darwin/arm64, linux/amd64 at 3.1-3.2 MB each: `measure/runs/20261208-language-probe/result.md`), where they are committed in the plugin repository, how a stale committed binary is caught (a rebuild compared by hash), and what install does with no network. A card or a row in an existing card (find the CI card by `forge/siblings.md` and the C1 cards), with keys and edges.
4. **Quality checks for Go** (W-388: ready tools where they exist, our own where none is good): `gofmt`, `go vet`, `go test -cover`; `go.mod` with no `require` as the no-dependency check; `//nolint` refused; dead code (`golang.org/x/tools/cmd/deadcode`: estimate, not verified -- it is a third-party tool run in CI, not a factory dependency: say whether that is allowed); `crap4go` tried on the pilot before trusted; import cycles are the compiler's. For each: the CI row (`forge/ci-jobs.json` form: id, command, card, state `not_built`), what it refuses, its cost per run. Mutation testing: no tool chosen -- a fork or a stated gap.
5. **The forge's own Python suppressions**: `# noqa`, `type: ignore`, `pragma: no cover` in `forge/**/*.py` and `measure/**/*.py` (32 files hit, the three kinds not told apart: `git grep -c -i -E "# *noqa|type: *ignore|pragma: no cover" -- 'forge/**/*.py' 'measure/**/*.py' | wc -l`) -- a baseline-and-shrink row like the other ratchets (`forge/tools/crap_ratchet.py` and its kin); vulture and deptry as candidates, each with whether it adds a dependency to the forge.
6. **Python-shaped lines in the rules** that D-40 makes wrong for factory code: `factory/RULES.md` (Writing factory code: "build the escape from `chr(92)`", "started with `-u`"), `.claude/agents/builder.md` ("run with `python -B`"), `forge/budgets.json::factory_code` paths (`factory/tools/**/*.py`, `factory/hooks/**/*.py`), `forge/ci-jobs.json` row `w1` (`python -B factory/tools/rows.py walk`) and its siblings. Each: the Go reading, or "stays (forge code)".
7. **The stale half of item 5**: `forge/COORDINATOR.md` (Owner's words and questions, the owner-away line: "The code ceiling `factory_code` ... goes up one step by the Lead ...") and plan 4 (`forge/specs/20261125-forge2-light-factory-plan.md`, the growth guard; and record S1) still speak of a `factory_code` ceiling the owner removed (W-389). Passages that drop the stale clauses only. What replaces the ceiling is NOT this draft (an idea for the Architect and the owner).

## Out of scope, with reasons

- L-154 item 4 (a critic line on workaround comments): a role-text change, the Lead's own commit with its live run.
- Item 5's design (what reads "the factory hinders"): kind idea, the Architect's.
- Item 6 (a Codex host profile; the old repository's host-profile design note): waits for a Codex host to measure; the frame's host-profile form already holds it.
- Item 7 (the pilot): the first build node, cut after the architecture is agreed (plan, step 6).
- Renaming the 98 tool names (W-387, 2).

## Invariants and checks

- One road (P31, AR-14): one executable, one writer per store; no second runtime.
- Universality (`factory/RULES.md`, Universality across projects): the project's language is not touched -- the factory's language is not the project's; answer `project differs:` and `free agent:` for each new card.
- No rule-file growth past its ceiling: rules_coordinator 60275 of 60416 bytes, rules_worker 45045 of 45056 (`python -B forge/tools/size_ratchet.py`): a COORDINATOR passage must not grow the file.
- Seams: the pre-start gaps drafts in flight own their passages (`forge/specs/20261208-spec-walk-prestart-gaps-draft.md`, `-part1b-draft.md`, `-part2-draft.md`, `-part2c-draft.md`, `forge/specs/20261208-spec-walk-r21-direct-entry-draft.md`): no Old shared with any of them (grep each of your Olds in them; name the result).

## Readers (COORDINATOR, Delegation and roles; `python -B forge/tools/dispatch.py context --all --owns <files>` at HEAD 5ba1ac1)

- the frame spec: 2 outside owns (`forge/board/plan.json`, `forge/refs.json`).
- `factory/RULES.md`: 10 (`.claude/agents/builder.md`, `critic.md`, `designer.md`, `.claude/skills/idea-goal/SKILL.md`, `forge/COORDINATOR.md`, `forge/PRINCIPLES.md`, `forge/rule-cuts.json`, `forge/tests/test_dispatch*`, ...).
- `forge/ci-jobs.json`: 12 (`.github/workflows/ci.yml`, `CLAUDE.md`, `forge/TESTING.md`, `forge/board/plan.json`, `forge/calibration.md`, `forge/mechanisms.json`, `forge/tests/test_budgets.py`, `test_hooks.py`, `test_ratchets*`, ...).
- `forge/budgets.json`: 8 (`.claude/skills/boot-diet/SKILL.md`, `forge/COORDINATOR.md`, `forge/board/plan.json`, `forge/mechanisms.json`, `forge/tests/test_budgets.py`, `test_ratchets.py`, `forge/tools/crap_ratchet.py`, `forge/tools/si*`).
- Changed names by hand: `F10`, `F31`, `factory_code`, `PyYAML`: the draft names each name's readers with its grep.
