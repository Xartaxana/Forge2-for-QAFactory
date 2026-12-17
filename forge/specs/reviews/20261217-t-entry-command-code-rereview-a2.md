# Re-review A2: entry command fix round 3 (t-10414LOQ, critic)

Diff: `git -C /home/user/wt/t-10405LOQ diff 79fe1015 44d716e9` (6 files, commit 44d716e9). Verdict checked: re-review A (t-10412LOQ).

## Verdict

- verdict: blocker -- 1 blocking finding (F1 refusal names the wrong carrier); failure_class: capability. All five re-review A findings are fixed.
- A1: fixed: `.gitattributes` row `factory/**/testdata/**/*.golden text eol=lf`; `git check-attr eol` on the golden now prints `lf`.
- A2: fixed: `pages_check.go::HeldMark`, called by `validateCommand` (2 sites) and `adapter.go` `commandFormProblem` and `commandBlock`; no pasted loop remains (grep below).
- A3: fixed: `pages_check_test.go::TestRun` row "command about mark"; the mutant that survived before is now killed (M3).
- A4: fixed: `project_test.go::checkRegisterGolden` comment now reads "kept for N5's test_score.py REG to read". The residual node "N5 REG from golden" (owner: the N5 builder, by the Lead's dispatch) stands as re-review A proposed it.
- A5: fixed: `adapter.go::commandFormProblem` compares `path.Clean` of both places (row "entry place dotted"); `commandBlock` checks the filled head lines (row in `TestRegisterName`).
- new logic beyond the verdict: the refusal text of the filled-head check (F1). Nothing else.
- Tests (Q5): fit -- one row per finding (A3, A5 x2); each load-bearing new behaviour has a kill (M1-M3); no duplicate row.
- DUPLICATION AND CONSISTENCY: none found: grep `CommandMarks|HeldMark` over factory/*.go (non-test): one loop in `HeldMark`, four callers; `*.py`: 0 hits.
- CODE QUALITY: F1. `HeldMark` is 8 lines; no function over 60 lines or 3 levels.
- one road / VARIETY: unchanged -- fit; no new branch reads a host or project name.
- class completeness: siblings walked: every mark-check caller (4, above); every testdata kind (`find factory -path '*testdata*'`: golden 1, json 23, md 12, png 1, txt 1): every text kind has an eol=lf row, png is binary. Place forms: `./E.md` (fixed); case fold, see F2.

## Findings

1. BLOCKS (lying refusal) -- `adapter.go:804-806` (commandBlock). The new refusal always says `data/craft-pages.yaml: command_default head lines must hold no block mark`, but `form` is the host's `*p.Command` whenever the profile has one (`adapter.go`, start of commandBlock). Input: the builder's own row in `TestRegisterName`: host `fixture-one` with command head `(light-factory %(name)s)`, `--name entry` -> the refusal names craft-pages.yaml, which holds no such head; the owner edits the wrong file. (The older refusal at `adapter.go:776` uses the same words, but only the default reaches it: `load` already rejects a bad host form through `profile.check`.) Fix: name the form's carrier, `data/hosts/<profile>.yaml: command` when `p.Command != nil`, otherwise the craft-pages text; the test row asserts the host file.
2. fix, does not block -- `adapter.go:261`: on a case-insensitive file system (`go-windows`, macOS) place `e.md` with entry place `E.md` is one file and passes E10. No shipped data reaches it; not in re-review A's prescription. Fix: compare with `strings.EqualFold` after `path.Clean`.

## Seam and class notes

- `HeldMark` is exported from pages_check, the table's owner; the host adapter already imported that package. No seam reordered.

## Spot-checks

- Shipped head (`data/hosts/claude-code.yaml` command.head) fills `name: %(name)s`; `validID` (`^[a-z0-9][a-z0-9-]{0,63}$`) admits no parenthesis, so no valid `--name` reaches a mark through shipped data.

## Probe

- control: `git status --porcelain` empty at HEAD 44d716e9; `go test -count=1 ./tools/pages_check/ ./tools/host_adapter/` -> ok 0.220s, ok 0.496s.
- M1 adapter.go filled-head refusal -> `nil`, TestRegisterName: outcome: killed (`filled head mark: <nil>`).
- M2 adapter.go `path.Clean(f.Place) == path.Clean(entryPlace)` -> `f.Place == entryPlace`, TestCommandRowShape: outcome: killed (`entry place dotted: <nil>`).
- M3 pages_check.go `fail("common %s holds the mark %q", field.name, mark)` -> `_ = mark`, TestRun: outcome: killed.
- runner: `mutate_once.py --root /home/user/wt/t-10405LOQ` (scratchpad t-10378LOQ-2 copy); status empty after.

## Trail

- Read: re-review A (whole); the fix diff (whole); adapter.go commandBlock (form choice, fill, refusals), validID; claude-code.yaml command; `.gitattributes`.
- Ran: `git diff --stat`; grep mark callers (`*.go` 6 lines, `*.py` 0); testdata kinds count; `git check-attr eol text <golden>` -> `eol: lf`; three mutants above; DoD `go test -count=1 ./tools/pages_check/... ./tools/host_adapter/... ./cmd/factory/...` -> ok 0.164s, ok 0.501s, ok 0.758s; `git status --porcelain` empty.
