# Re-review A3: entry command fix round 4 (t-10415LOQ, critic)

Diff: `git -C /home/user/wt/t-10405LOQ diff 44d716e9 55a7a1ed` (2 files, +11 -7, commit 55a7a1ed). Verdict checked: re-review A2 (t-10414LOQ).

## Verdict

- verdict: fit -- 0 blocking findings; both re-review A2 findings are fixed.
- A2-1: fixed: `adapter.go::commandBlock` picks `carrier` together with `form` (`data/craft-pages.yaml: command_default ` or `hostFile(p.ID)+": command "`); both form refusals (commandFormProblem result, filled-head mark) print `carrier + why`. Test row `TestRegisterName` "filled head mark" now asserts `data/hosts/fixture-one.yaml: command head lines must hold no block mark`; M1 kills it.
- A2-2: fixed: `adapter.go::commandFormProblem` E10 compares `strings.EqualFold(path.Clean(f.Place), path.Clean(entryPlace))`; row `TestCommandRowShape` "entry place case" (`e.md` against `E.md`); M2 kills it.
- new logic beyond the verdict: none. The carrier variable is the A2-1 fix itself; the case fold is the A2-2 prescription word for word.
- Tests (Q5): fit -- one row per finding (one rewritten assertion, one new table row); no duplicate row (the case row differs from "entry place" and "entry place dotted" in the one property under test).
- DUPLICATION AND CONSISTENCY: none found: the carrier reuses `hostFile` (adapter.go, the one host-path builder), the same prefix `profile.check` already prints for `command`.
- CODE QUALITY: none found: no new function; commandBlock grew 2 lines.
- one road / VARIETY: unchanged -- fit; no branch on a host or project name; the carrier comes from the profile id.
- class completeness: siblings (every refusal of commandBlock and commandFormProblem naming its source file): commandFormProblem returns bare reasons, its two callers prefix them -- `profile.check` with `hostFile(id)+": command "`, commandBlock with `carrier`; commandBlock's `no command name or text` names craft-pages.yaml, correct because a `--name` flag is checked by `validID` at parse (adapter.go, CheckArgs `case rest[0] == "--name" ... validID`), so only `command_name`/`command_text` of the index reach it; the `paths.WorkRel` errors are not package refusals. No sibling left.

## Probe

- control: `git status --porcelain` empty at 55a7a1ed; `go test -count=1 -run 'TestRegisterName|TestCommandRowShape' ./tools/host_adapter/` -> ok 0.013s.
- M1 `form, carrier = *p.Command, hostFile(p.ID)+": command "` -> `form = *p.Command`, TestRegisterName: outcome: killed (`filled head mark: ... data/craft-pages.yaml: command_default head lines ...`).
- M2 `strings.EqualFold(...)` -> `path.Clean(f.Place) == path.Clean(entryPlace)`, TestCommandRowShape: outcome: killed (`entry place case: <nil>`).
- runner: `mutate_once.py --root /home/user/wt/t-10405LOQ` (scratchpad t-10378LOQ-2 copy); status empty after.

## For the work list (not defects of this diff)

- When the host has no `command` and the index default's place equals the host's `entry_place`, the E10 refusal names `data/craft-pages.yaml: command_default` though the clash may be fixed in either file; pre-existing wording, no shipped data reaches it. Owner: the Lead's call whether it merits a node.

## Trail

- Read: re-review A2 (whole); the fix diff (whole); adapter.go `hostFile`, `profile.check`, `commandFormProblem`, `commandBlock`, `--name` parse; adapter_test.go `TestCommandRowShape`.
- Ran: `git diff --stat` (2 files); grep `craft-pages.yaml|hostFile(` over adapter.go (refusals 733, 768, 770, 776); control; M1, M2 above; DoD `go test -count=1 ./tools/pages_check/... ./tools/host_adapter/... ./cmd/factory/...` -> ok 0.171s, ok 0.549s, ok 0.794s; `git status --porcelain` empty.
