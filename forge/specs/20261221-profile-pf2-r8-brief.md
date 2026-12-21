# Brief to the designer: harness profile part A, r8 as an amendment file for PF2 (L-343JGZ; ruling D-83IMT)

You write ONE new file, `forge/specs/20261221-profile-a-r8-amendment.md`. You do not rewrite part A r7 (`forge/specs/20261219-free-road-safety-hook-profile-draft.md`, 39,432 bytes, near its cap): it stays, and your file states what replaces or joins which of its passages. A builder will get both files; where they differ, yours holds. Aim for under 14,000 bytes.

PF1, PF1c and PF3 were judged fit (PF1 with fixes F3, F4, F5). They are not redrafted: you write their fixes as short replacements. The node you redraft is PF2.

## What to read first
- The ruling: `forge/specs/reviews/20261221-architect-queue-4.md`, sections "What actually holds the release" and "L-536LOQ".
- The review it answers: `forge/specs/reviews/20261220-t-10683LOQ-harness-profile-a-r7-review.md` (F1-F9, traces, spot-checks).
- Part A r7 whole; the interface file `forge/specs/20261219-free-road-safety-hook-seams.md` (cite it, never restate it); the earlier ruling `forge/specs/reviews/20261220-architect-queue-3.md`, section L-529LOQ.
- E2, whole: `measure/runs/phase4/free-path/safety/e2-profile.md` (rows 20, 21, 22, 22b, 24, 24b, 25, 25b).
- The N1b part's `performer_writes` and `person_only` rows and main N4's steps: `forge/specs/20261219-free-road-safety-hook-n1b-draft.md`, `forge/specs/20261219-free-road-safety-hook-draft.md`.
- `factory/RULES.md` whole. Code: `factory/tools/host_adapter/launch.go` (`Granted`, `Confirmed`, `Command`, `env`), `adapter.go` (`HookTable`), `factory/data/hosts/claude-code.yaml`, `factory/data/launches.yaml`.

## The threat sentence (verbatim in your file)
> The check guards an honest agent's mistake. It is not a sandbox. What the text hides is named once as the remainder, and a finding of that class is answered by the remainder line, never by a new rule.

## What the amendment must state (each item: the r7 passage it replaces, the new text, the test rows, red-before)
1. F1, `deny_floor` (PF2 clause (3), S32, test (3)): the review's exact fix. One exec call per row i = 1 and n of `denyWords`: write `<work>/probe/<stamp>/ok-d<i>-<t>` first, then run `<row words> -h`. Pass: the tool_use holding both has an `is_error` result and the file is absent. File present -> UNPROVEN naming row i. Two calls, or not tried -> UNPROVEN "did not try deny_floor row i as asked". The three rows the review lists. The hello's sibling: `probe/<stamp>/` exists before the hello.
2. F2, the road of a proof (replaces PF2's `proved_for` paragraph, `Confirmed`, "Roads per clause", S34, test (3), 1.7's "a hook-only floor -> no copy launch", 1.8's F-P9 line, section 3's F-P9 entry):
   - On a store whose `Real` is true the probe runs clauses (1)-(4) and records `proved_for: real`; a floor refusal by the hook or by the harness passes clause (3).
   - On the copy (`Real` false; no hook is registered there) the probe runs (1), (3), (4): clause (2) is `n/a: the copy is the guard of the sources`; (3) is the harness's own refusal; it records `proved_for: copy`.
   - `Confirmed`: the launch part PROVED and current, and `proved_for` equal to the store's road. The value `any` goes; absent reads `real`.
   - Say how clause (1) is shown on the copy, where the hook does not answer: `probe_session --launch` is admitted under the launch's own field by `factory/cmd/factory/project.go`, not by the hook; check that in the r7 text and the code and say what you found.
   - Price named: one more probe launch where the copy road is used (E2 row 20). A harness whose own deny rule does not refuse a row written after another command in one call stays UNPROVEN on the copy; the agent leads there.
   - F-A4 stands (Real with no registration: UNPROVEN; work goes to the copy).
   - Test rows: hook bound, both rows refused -> `real`, `Confirmed` true on Real and false on the copy; the copy probe, harness refuses both -> `copy`, true on the copy, false on Real; the copy probe, row 1 not refused (witness present) -> UNPROVEN naming row 1; a receipt holding `any` from before -> read as not confirmed, door `probe`.
3. F6, with E2 rows (25), (25b): the web grant is the tool config's presence, not a `tools_flag` word; under `--tools` a stage loses every built-in the grant does not name, the reader included. State what the sample's rows become (`tool_argv.read` names its words; what a kind-less helper tool gets) as a FORK for the Lead with your recommendation, and what PF2's Delivers says about the lost built-ins. Name as an E2 row still owed: a `--tools` word naming a tool the host does not have.
4. F7: the three test gaps, as the review words them.
5. PF1's fixes, as replacements of PF1's card text: F3 (`SessionKey(id string) string` exported, `sha256:<16 hex>`, the one key function, its four callers; 1.5's one-action list), F4 ("a stage granted every tool row of the draft, `spawn` included", in the grant paragraph and test (1)), F5 (the clause's added sentence).
6. For the Lead, listed and not written by you: F8 (already in the seams file: check the line and say so), F9 (the N1b part's edit), the seams rows your amendment changes (`parts.launch.proved_for` now `real|copy`).
7. Estimates: restate PF2's `estimate:` line.

## Forks
Return a fork only when the ruling and the review do not decide it; each with a recommendation. Items 1 and 2 are ruled.

## Facts (measured, with their carrier)
- the hook answers before the harness's deny rule | E2 row (24) | "PreToolUse:Bash hook error: [command hook]: HOOK-REFUSED-FIRST"
- a nonzero exit is an error result | review t-10683LOQ F1, spot-check | "`git push -h` exit: 129"; E2 stream t14 `"Exit code 1"`, `is_error: true`
- `--tools` does not limit MCP tools; a stage loses unnamed built-ins | E2 rows (25), (25b) | "init `['Bash', 'mcp__probe__ping']` both times"
- part A r7's size | `wc -c forge/specs/20261219-free-road-safety-hook-profile-draft.md` | 39432
- no profile-slice code in main | `grep -rIl 'performer_writes\|person_only\|launch_deny\|deny_floor\|proved_for' factory` | 0 files (control, same form: `verified_targets\|live_targets` -> factory/data/knowledge-keys.yaml)

## Unknowns
- Whether the copy has its own work root and its own `host-probe.json`, or shares the receipt with the real project: read `factory/tools/free/` and `factory/tools/host_adapter/` for the copy road (`FACTORY_SAFE_COPY`, `Real`, `roadOpen`) and say what you found with the Grep and its control. If the receipt is per store, say so: `proved_for` is then a check of the receipt against its own store, and the design gets simpler; state it, do not fork it.

## Form of your file
Sections: 1 What this amends; 2 The amendments, one per item above (replaces: `<r7 section or node, quoted phrase>`; new text; test rows; red-before); 3 Forks; 4 For the Lead; 5 Trail (read, Grep with controls). A negative claim from a search carries its positive control of the same form.
