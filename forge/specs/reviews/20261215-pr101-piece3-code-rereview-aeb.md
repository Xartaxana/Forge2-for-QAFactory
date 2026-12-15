# Code re-review: PR 101 piece 3 fix round, nodes A, E, B (t-10327PGG)

critic: t-10327PGG. Diff: `git diff 93489af5 020dca16` in /home/user/wt/piece3-int over the topic paths named in notes.md (A 449a4ef2, E fc079616, B 73059735 + 6b486d56, Lead 020dca16). Checked against the previous verdict 20261215-pr101-piece3-code-review-aeb.md and spec rulings Q1 and Q2 (20261215-pr101-piece3-fix-draft.md section 13).

## Verdict

overall: fit_with_fixes -- every previous finding is fixed; the 2 new findings and 1 residual are low and do not block the merge
node A: fit -- A2 and A3 are fixed; the predicate constants are an accepted extra
node E: fit -- E1 through E5 are fixed; N2 is low and does not block
node B: fit_with_fixes -- B1 through B9 are fixed; N1 is low and does not block
tests: fit -- 3 probes, 3 killed; each new refusal has a row; the 6 dropped rows are restored; the duplicate row is cut; TestWalkStory is now 35 lines
class completeness: walked all readers of assignments.yaml and launch_at (rows/assignments.go::ReadAssignments, which has 2 callers: rows.go::checkPlanData and walk.go::Walk; walk_test::renameReport; exit_check/check_test::TestLocalCoverage), both callers of PackageReaders (package.go::loadOtherData, walk.go::Walk), and the raw package reads in host_adapter (load now goes through readHost; HookTable uses os.Root; collectIDs is a directory listing; ReadIndex). None is left. C's reported sibling (record/fields.go validation.about) is out of this topic: it belongs to the C/D topic's critic.
one road: fit -- launch pairs are now a data row (`launch_at`, where `*` means every stage). validPair and its 4 stage literals are gone. The added non-test lines carry no stage, route or rule-ID literal (Spot-checks).
factory node: fit -- no project-held form was added. The launch pairing moved from code to the package table.
VARIETY: fit -- an undefined launch_at stage, a stale pending mark, a free-only tool section and a non-regular host profile are package defects, each refused with a door (`restore the trusted package`, PackageDefect `factory install`). None is a silent default. N1 is the one silently ignored value; it fails closed.
DUPLICATION AND CONSISTENCY: N2 (readHost repeats the Lstat, regular-file and ReadFile steps of local/package_data.go::PackageData). The A extra removes a duplicate: exit_check's predicate constants now come from pages_check (RowOrEmpty, KnowledgeOutcome). clone: 0 findings (go-clone.txt).
CODE QUALITY: none found: go-cognitive 0, go-crap 0, go-errcheck 0 on 020dca16 (files given). New functions are all under 60 lines. walkReaders' field loop still nests for/for/for/if, but those are the same lines as before, moved, and the prescribed walkPending extraction was done.
ratchets: none raised in this diff
AR-n: 73059735 names AR-1. A (449a4ef2) and E (fc079616) name no AR-n, although spec section 1 touches AR-1. This residual from the previous verdict is still open and low: name AR-1 in the squash commit.
probe: 3 run through forge/tools/mutate_once.py --root /home/user/wt/piece3-int; the control passed in each; 3 killed (Trail)

## Previous findings

- A1: no fix was asked; the judgment stands.
- A2: fixed. due.go::GateRule.problems holds the per-rule checks. The errchecks are fixed in package_data_test.go (t.Cleanup) and pages_check_test.go (the Marshal and DueRuleLines errors). go-cognitive and go-errcheck now report 0.
- A3: fixed. The TestGateRules row "empty over" was added. Traced: with `< 0`, the "over is empty" text is never produced, so the row fails.
- E1: fixed. secret_rows.go::readTable joins the close error into err.
- E2: fixed. The TestHookTable row "optional refuse open" was added. Probe P3 killed the old surviving mutant.
- E3: fixed. One comment line was added on PackageData.
- E4: fixed. adapter.go::readHost does an os.Root Lstat, refuses a non-regular file, and returns the bytes. TestProfileNotRegular covers a link and a directory. load wraps the error in PackageDefect.
- E5: fixed. adapter_test.go::store builds from testpkg.Package.
- B1: fixed per Q1. walk_data.go::validPair is deleted. assignments.go::Launchable admits the exact row or the null-stage row's launch_at. Rows: "free launch at a stage" and "wrong case author" (refusals) and "launch_at is data" (a positive row). Probe P1 killed. On the shipped data the result equals the old switch: performer has an exact row on every stage, critic on plan/tests/report, delivery on report, explore on reds, cases launches at tests and report, and fix_round at `*`.
- B2: fixed per Q2. PackageReaders returns `named`, and walkPending refuses a mark that no key and no field names (row "stale pending mark"). Both halves are pinned by shipped data: grounding is the only reader named by a field alone, and the other 11 are named only by keys (Spot-checks). Probe P2 killed.
- B3: fixed. schema.go::checkSection refuses `writer: tool` when every field starts on FreeRoute (TestReadSchema row "writer tool on the free route").
- B4: fixed. Done as named: stageIndex, checkRouteStages, walkPending, the emptyRows/checkHomes split and the RemoveAll check. The builder also split out bindRoutes and addEmpty (judged below).
- B5: fixed. The row "repeated never row" was added. Traced: without `never[...]`, the second never row is accepted and err is nil, so the row fails.
- B6: fixed. One row each restores what was dropped: "required table gone" (packageFiles), "no usable page", "no stop form", "before on a performer", plus "wrong outcomes schema" and "required section not in the schema" in schema_test.
- B7: fixed. The walkCases table is a package-level var.
- B8: fixed in production. knowledge/keys.go::loadTable now gives the read error, then "missing", then the version check (judged below).
- B9: fixed. The rows_test copy of "writer other" is cut.

## Findings (new)

N1. Low; does not block the merge. rows/assignments.go::validatedAssignment keeps `launch_at` on a row that has a stage. FindAssignment returns such a row only for an exact match, so that list is never read. checkLaunchAt still checks its stage names, which suggests the list means something. Input: `{"kind":"delivery","stage":"report","launch_at":["plan"]}` with a delivery/plan launch. Output: the walk reports "missing assignment" instead of naming the misplaced launch_at. It fails closed, but it is silent about the field. Smallest fix: in validatedAssignment, return false when `a.Stage != "" && len(row.LaunchAt) != 0`, and add one rows_test row.

N2. Low; does not block the merge. host_adapter/adapter.go::readHost repeats local/package_data.go::PackageData's first steps (Lstat, IsRegular, ReadFile). The previous verdict's E4 prescribed exactly this alternative, so it is sanctioned for this round. The convergence is a bytes-returning `local.PackageBytes(r, name) ([]byte, bool, error)` that both functions use. That needs A's file (local is A's), so it is a node for the Lead to open, with the owner of local/ as executor.

## Builder deviations and the extras

- A, gatePairs keeps the `"rows_walk"` literal: accepted. It is a predicate name that no other package reads (grep: due.go:77 is the only hit), so a constant would have no second reader.
- A extra, RowOrEmpty and KnowledgeOutcome exported from pages_check, with exit_check's own consts deleted: accepted. It gives one home to the predicate names (One action, one way).
- E, the E2 row is green on the old code: correct and expected. E2 was a surviving mutant, not a defect. The row kills that mutant (P3).
- B, the extra splits bindRoutes and addEmpty: accepted. They are moved lines with no new logic, and cognitive is 0.
- B, the B8 "missing" row was not written: accepted. The builder's reason is partly wrong: loadTable also serves Prefix and loadRules, where packageFiles never runs. But knowledge_test.go::TestPrefixTable "missing table" already refuses an absent table. A mutant that only changes the word still refuses, so it is equivalent in the direction of error.
- B, some B6 rows are not probed, and "wrong case author" is green on the old code: accepted. It replaces the validPair row and fails under P1.
- B extra, checkLaunchAt (undefined launch_at stage): accepted. It keeps a stage rename from leaving a dangling pair (RULES Continuity). Its row is rows_test "launch_at undefined stage". It costs a second `table[Stage]` read through the same reader, not a new reader.
- Lead 020dca16, check_test renames every quoted `"report"` in assignments.yaml: sound. The only quoted hits are 3 `"stage"` values and the launch_at entry. The row texts carry no quoted "report".

## RULES headings touched

- Minimal code: pass. validPair, the exit_check consts and the hand copy of hook-points.yaml in store are gone.
- Refusals and doors: pass. Each new refusal names its file, and goes through `restore the trusted package` or PackageDefect.
- Writing factory code: pass. Each new refusal has a row, and probes P1-P3 were killed.
- Universality across projects: pass. No stage literal is left in code.
- One action, one way: pass, with N2 as the remaining convergence.
- Continuity between stages: pass (B2, B3, checkLaunchAt).
- Changing the factory: the AR-1 naming residual is open and low.

## Spot-checks

- Added non-test lines, grep `(stage|route|kind)\w*\s*[!=]=\s*"..."` plus the stage-name and rule-ID literals: 2 hits. One is assignments.yaml data. The other is the moved `row.Kind == "never"`, which was not added. Control on the removed lines: 7.
- Pending readers by carrier (a python read of knowledge-keys.yaml and record-schema.yaml): grounding is field-only, context and docs_build are named by a key and a field, and the other 9 are key-only.
- launch_at readers in the factory: only rows/assignments.go. Non-Go mentions are only in factory/data/assignments.yaml.
- Cyrillic in the diff: 0 (control: 8). CR bytes: 0.
- `git status --porcelain` printed nothing before and after the probes.

## Trail

Read: the previous verdict; notes.md; go-crap, go-cognitive, go-errcheck and go-clone tails (all 0 findings); the topic diff whole; assignments.yaml rows; HookPoint.valid; walkPending; PackageData; load and collectIDs; knowledge_test::TestPrefixTable; spec Q1/Q2 lines; RULES headings.

Ran (GOTOOLCHAIN=go1.26.12):
- `go -C factory test -count=1 ./tools/rows ./tools/pages_check ./tools/host_adapter ./tools/knowledge ./tools/secret_rows ./tools/local ./tools/exit_check`: all 7 ok.
- P1: assignments.go `return ok && (a.Stage == stage || ...)` -> `return ok || ...`, TestWalkStory: control pass, outcome: killed ("free launch at a stage", "wrong case author").
- P2: walk_data.go `!named[name] && !field[name]:` -> `!named[name]:`, TestWalkStory: control pass, outcome: killed.
- P3: adapter.go `!*p.Required && p.Need == "observe")` -> `!*p.Required)`, TestHookTable: control pass, outcome: killed ("optional refuse open").

Decisions are the Lead's; this verdict proposes.
