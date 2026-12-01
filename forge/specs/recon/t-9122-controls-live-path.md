# Scout digest t-9122: forge controls on the live path and their CI rows at e554cf6 (the check on main of W-217)

Saved verbatim by the Lead (session 0e4776ae, 01.12.2026) from the scout's final message; accepted by its trail (journal, accept of t-9122).

DIGEST t-9122 (scout; read only, nothing run; main checkout HEAD e554cf6 as read).

Prose. CI: forge/ci-jobs.json has 14 rows, 12 built. .github/workflows/ci.yml runs ALL built rows by a loop: job `list` runs `ci.py matrix`, job `matrix` is `fromJSON(include)` and runs `ci.py --only <id>`. It names no row, runs on push and pull_request, and `all-green` is the one required check. not_built rows (pages C2-1, w1 C3-2) are factory cards and out of scope. All three rows the owner names are enabled and run: worklist (B11), rates (B4), words. The carry row (B15) does NOT exist in main: ci-jobs.json has no `carry` row and forge/tools/carry.py is absent (it is on w/t-2123). Harness: .claude/settings.json wires 5 hooks (foreign_write, budget, dispatch_line, session_start, pre_compact). .codex/hooks.json wires session_start, codex_hook and pre_compact. .git/config has core.hooksPath = forge/hooks/git, so the pre-commit and pre-push git hooks are live. FACTS for the Lead: (1) pre-push step_ci runs `ci.py` with no --base/--head, so rows with {base}/{range} (worklist, rates, secrets) print "not judged here" locally; secrets is covered by the scan step, worklist and rates are judged only on Actions. (2) forge/baselines/ has no file (Glob `forge/baselines/**`: none; control `forge/ci-requirements.txt` found); the ratchets name forge/baselines/*.json. I did not read how a missing baseline is judged. (3) B22 has no `### B22` card in forge/specs (only 3 mentions: reports/20261128-forge-lead-handoff.md, reviews/t-2104-*). (4) B16's commit-msg gate: COORDINATOR.md says `tool: none yet`; no hook file. (5) The B11 mod is not registered in the project settings.json (no enabledPlugins). The card (part4b-3 line 44) names `enabledPlugins worklist@forge2-mods`; ~/.claude/settings.json has an enabledPlugins key but no `forge2-mods` text.

| card | control | meant to run | in fact | verdict |
|---|---|---|---|---|
| C1-6 | forge/tools/ci.py; .github/workflows/ci.yml | Actions, pre-push | ci.yml (list, matrix, all-green); pre-push step ci | live |
| C1-6 | row tests | CI | ci-jobs.json::tests, matrix loop | live |
| C1-3 | lint_ratchet.py, clone_ratchet.py, crap_ratchet.py (ratchets.py is the library) | CI rows lint, clone, crap | the same three rows | live (baselines absent, see 2) |
| C1-2 | size_ratchet.py; universality.py | CI rows size, universality | those rows | live |
| C1-5 | hooks/foreign_write.py | PreToolUse | settings.json PreToolUse (Write/Edit/Bash matcher) | live |
| C1-5 | hooks/pre_compact.py | PreCompact | settings.json PreCompact | live |
| C1-5 | hooks/secret_scan.py | pre-commit, pre-push, CI row secrets | git/pre-commit, git/pre-push scan step, row secrets | live |
| C1-5/B8/B9 | hooks/git/pre-commit, git/pre-push | git hooks | core.hooksPath | live |
| C1-5/B17 | hooks/_io.py, hio.py | library | imported by hooks | live (library) |
| C1-5/B5 | hooks/codex_hook.py | Codex PreToolUse | .codex/hooks.json | live (under another harness) |
| C1-5/W-210 | hooks/dispatch_line.py | PostToolUse Agent | settings.json PostToolUse `Agent|Task` | live |
| B2/B17 | hooks/session_start.py | SessionStart | settings.json SessionStart | live |
| B5 | hooks/budget.py | PreToolUse | settings.json PreToolUse (no matcher) | live |
| C1-4 | tools/journal.py, snapshot.py, trim.py | the Lead by hand | no hook | by hand only (and the card says so) |
| C1-4/B5 | tools/dispatch.py | the Lead by hand | no hook | by hand only (and the card says so); COORDINATOR line 175 says "no hook runs it" (tool: none yet) |
| B3 | tools/words.py | CI row words | row words | live |
| B4 | measure/tools/price.py | CI row rates | row rates (named by owner; needs {base}) | live |
| B9 | tools/retro.py | the Lead by hand | no hook | by hand only (and the card says so) |
| B11 | tools/worklist.py | CI row worklist (named by owner) | row worklist | live |
| B11 | forge/mods/worklist plugin | app plugin enabledPlugins worklist@forge2-mods | not in project settings.json | hook not wired (see 5) |
| B13 | tools/refs.py | CI row refs | row refs | live |
| B16 | size_ratchet.py (mechanisms count) | CI row size | row size | live |
| B22 | tools/rule_cuts.py | CI row rule-cuts | row rule-cuts | live (no card found) |
| B15 | carry.py, row carry (named by owner) | CI row carry | not in main | on a branch |
| B1, B7, B10, B20, B21 | BOOT.md, carriers.json, skills, budgets.json, refs.json, rule-cuts.json | data and text | read by tools above | no separate control to wire |
| S11-1 | measure/tools/arm.py, seeded.py | the Lead by hand | none | by hand only (not a B or C1 card) |

gaps:
1. carry (B15): add the row `{"id":"carry","command":"python -B forge/tools/carry.py check --base {base}","card":"B15","state":"built"}` to forge/ci-jobs.json together with carry.py (w/t-2123).
2. B11 mod: add `enabledPlugins` `worklist@forge2-mods: true` and the marketplace entry to the settings.json that holds the registration (the card does not say which file).
3. worklist and rates at pre-push: in forge/hooks/git/pre-push::run_ci pass `--base-fallback origin/main --head <sha>` (only if the card wants them judged there; the card text was not found).
4. forge/baselines/: verify the ratchet rows against a missing baseline (not checked).

on a branch: B12 band.py (w/t-2122); B15 carry.py and row carry (w/t-2123); B18 journal.py --run/--cause/rejects and dispatch.py paths/held owns/duties (w/t-9118, w/t-9119); B19 pre-push refusals (not started); W-211 hung-call check in budget.py and _io.py (w/t-9117); measure/tools/seeded.py repeat and cleanup (w/t-2126).

marks: CLAUDE.md: `tool: none yet` 4 (lines 6, 17, 29, 30; none names a card); `not built` 2 (both in line 3, the generic `B<n>` legend). forge/COORDINATOR.md: `tool: none yet` 24 marks on 23 lines (line 175 holds two). Only line 148 names a card: B16, the commit-msg gate. `not built` 11 marks: line 3 legend; lines 14, 17, 23, 54, 57 B18; line 87 B14 (rest); line 128 B17 (old-process sweep); line 136 C0-2/C0-3; line 149 B15 carry.py; line 168 B15 and B18.

Trail. Read: owner-words.yaml (Grep only; W-217 and W-244 text lines come back "Omitted long matching line", so W-217 is taken from the dispatch quote; the W-244 `asked` field lists B4 rate rows, B12, rest of B17, W-211, B14, B18, B15, B16, B19), settings.json, ci-jobs.json, ci.yml, git/pre-commit, git/pre-push, ci.py (1-150, 205-242), spec part4b lines 51-125, marketplace.json. Greps: `^# card|^"""` over forge/tools, forge/hooks, measure/tools; `^### (B|C1-)` over specs (22 hits; B22 absent, `B22` over specs gives 6 hits in 3 non-card files); `commit-msg` over spec parts: 0 hits (control: `pre-push` 58 hits, same tool and flags); `hooksPath` in .git/config: line 8; `enabledPlugins` in ~/.claude/settings.json: line 2 only; codex_hook in repo: 4 files; `tool: none yet` and `not built` in both rule files, -o and count modes. Globs: forge/{tools,hooks,tests,mods}/**, .github/workflows/* (one file), forge/baselines/** (none; control ci-requirements.txt found).

Not done: forge/tests rows per tool; whether the git hooks are tracked executable (git ls-files not available); the `hooks: harness 5 of 5` start print; each card's own wording for CI placement for B7, B9, B14, B17, B20, B21 (only partly sampled); the W-217 and W-244 `text`/`open` fields in full; what a ratchet does with an absent baseline; budget.py's reading of limits.json vs caps.json.
