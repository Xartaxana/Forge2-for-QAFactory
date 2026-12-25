# Review: main merged into the story flow's branch (t-10954JUP)

Commit `d09a35b9` in `/home/user/wt/story-flow-sync`; parents `779925c7` (story) and `c6b645a1` (`origin/main`, still its head); merge base `e9601175`.

merge resolution: fit_with_fixes -- the three conflicts are resolved as the spec asks and no main line is lost; the fix is in the PR text, not in code (F1); blocking findings: 0

## Findings

1. **F1, fix before the PR opens, does not block the push.** Rows T1 to T5 of `factory/data/gate-rules.yaml` are not byte-equal to main's: each has three more fields, `implied`, `debt` and `door`. Every field main has is equal, in all five rows. The step 2 text and Q5 both say T1 to T5 stay as on main.
   - Origin: story commit `42c0174b`, not this merge. The merged table equals the story parent's row for row.
   - It cannot simply be put back: `factory/tools/pages_check/due.go::GateRule.problems` on the branch refuses a rule whose `debt` or `door` is blank, so main's rows would fail the story's reader.
   - No effect on the free request: only `exit_check/result.go` reads `Debt` and `Door` to print them, `due.go` only checks they are filled, and only a walk test reads `Implied`. `factory/tools/free` is main's byte for byte.
   - Exact change: add to the PR text, under "story code adapted or dropped": "`factory/data/gate-rules.yaml` rows T1 to T5 keep the story's three extra fields (`implied`, `debt`, `door`), required by `pages_check/due.go::GateRule.problems`; every field main ships is unchanged."
2. **F2, same PR text, not blocking.** Shipped files still carry story behaviour that main does not have. All of it is older than the merge and merged with no conflict, but "as on main" is not true of these files, so the PR should name them:
   - `factory/tools/install/swap.go::holdStories` and `checkStories`: an install of another release is refused while `stories/` is not empty.
   - `factory/tools/journal/tickets.go::held` and `storyFolders`, `factory/tools/journal/commands.go::OpenTickets` and `mergeStory`: story folders count as held tickets.
   - `factory/tools/local/store.go::Store.TicketDetails`, set in `factory/cmd/factory/project.go::prepare`.
   - `factory/tools/host_adapter/adapter.go::CheckProfile` and `transcript.go::Transcript.check`, `checkUnknown`: program code here, test-only on main.
3. **F3, evidence gap, not blocking the draft PR.** `verify-ci.txt` ends with exit 0, but `crap`, `universality`, `suppress`, `secrets` and `landing` print "not judged here". The first three name the cause: python 3.13 was found, basis 3.12, although the run is described as started with python3.12. The PR must not call these green from the local run. `.github/workflows/ci.yml` runs on every pull request whatever its base, so the PR's own CI run judges what the local run could not; quote that run.

Two edge sentences of the dispatch are inexact (Q2, Q5); the tree is right in both cases.

## Answers

**Q1: yes.** 107 lines on each side, one differs. Taking the inserted clause out of the merged line gives main's line exactly, and the clause, with its leading semicolon, is a substring of the `779925c7` file. "A new factory subcommand is registered" occurs 0 times on the merge and on main; control: 1 time on `779925c7`.

**Q2: the resolved row is right; the "only this row differs" sentence holds for neither parent.**
- Counted on the merged `factory/data/assignments.yaml`: 68 rows, 72535 bytes, 392 nonblank lines, as the row says. Main: 54 / 64710 / 322. Story: 68 / 69979 / 392.
- Against the story, a second row differs: `forge/tools/dispatch.py`, equal to main's.
- Against main, 16 more rows differ: `gate-rules.yaml`, `factory/tools/install`, `factory/tools/rows` and `gate:T1` to `gate:T5` in text; `empty-outcomes.yaml`, `record-schema.yaml`, `routes.yaml`, `stages.yaml`, `exit_check`, `record`, `gate:X1` and `gate:X7` are story-only. All equal the story's.
- A three-way comparison by id shows every row except the assignments row is what a clean merge gives; no id is doubled.

**Q3: yes.** The file is absent from the tree. The merged `Transcript.check` has the same body as main's test-only one, in the same order: string row, place without `{session}`, kinds key, `in_includes` name, root beside children, children pattern. `CheckProfile` (`adapter.go`) and `checkUnknown` (`transcript.go`) are each declared once.

**Q4: no gap.** `rows_test.go::TestLoadShippedStory` calls `Routes("../..")`, which goes through `checkPlanData` and `loadOtherData` to `package.go::walkProfiles`. That globs `data/hosts/*.yaml` and calls `CheckProfile` on each, `claude-code` and `codex` both; any miss makes `Routes` fail and the test is fatal. The regular-file check of main's `TestShippedProfiles` is there too, and so is its refusal of an empty glob. One loss: the finding says only "invalid host description" and drops the reason. That is the story's design, older than the merge (`42c0174b` deleted the file and added this road).

**Q5: yes for the shipped paths, no for the byte-equality of T1 to T5 (F1).** The diff against main is empty for all six paths. Each path exists on main (49, 1, 18, 1, 21 and 1 files). Control: the same command against the story parent is not empty for `tools/free`, `tools/dashboard`, `dashboard.yaml` and `craft`. `free-stages.yaml` and `craft-pages.yaml` are equal on both parents, so they have no control of their own. `gate-rules.yaml` has 43 added lines and no removed line.

**Q6: yes, no fourth place.** Files changed on both sides, by the two name lists: the three conflicted ones, `assignments.yaml`, `adapter.go`, `transcript.go` and `journal/commands.go`.
- `assignments.yaml`, `adapter.go`, `commands.go`: the changed lines from story to merge are the same as from base to main, and from main to merge the same as from base to story. Nothing lost, nothing added.
- `assignments.yaml`: no doubled row and no doubled kind and stage pair.
- `transcript.go`: the same, plus only the eight carried lines of Q3.
- Main moved option parsing to `local.Options`, whose keys have no dashes. An old `opts["--x"]` would compile and read empty, so I searched for it: no story call uses one. The search does find `knowledge/cli.go`'s own `m["--all"]`, which is main's code.
- `git diff --diff-filter=DR` from the story parent to the merge is empty, so no story file was dropped.

**Q7: yes.** Both verbs stand in `main.go::commands`. `TestShippedVerbsAreNamed` holds by two allow rows, `exit_check` and `record`, reason "W-691IMT item 3: the story flow's idle code stays until trial operation"; main's allow map is empty. `TestNamedVerbsAreShipped` holds because no instruction names a missing verb. The merge changed nothing under `tools/record`, `tools/exit_check`, `factory/cmd`, the Go files of `tools/rows` or the four story tables, against the story parent.

## Verdict lines

- factory/RULES.md: fit -- main's line plus the story's clause, nothing else
- forge/mechanisms.json: fit -- the numbers are measured, the other rows are a clean three-way merge
- factory/tools/host_adapter/profile_check_test.go: fit -- deleted, its two new refusals carried, the shipped check has another home
- factory/tools/host_adapter/transcript.go: fit -- main's order and texts
- factory/data/gate-rules.yaml: fit_with_fixes -- F1, a line in the PR text
- tests: fit -- main's rows "N1 8: in_includes name" and "N1 8: root beside children" in `transcript_test.go` expect the exact texts; without the carried lines `CheckProfile` returns nil and both fail. No test was added, none is owed
- one road: fit -- the merge adds no branch on a name; story and free differences are the PR's own list (task step 6)
- factory node: none -- a merge, no new node
- DUPLICATION AND CONSISTENCY: none found: grepped `func CheckProfile` and `func checkUnknown` over `factory/`, one hit each; the clone row in `verify-ci.txt` is ok, raises not judged there
- CODE QUALITY: none found: read the eight added lines and the merged function, 30 lines, no dead branch
- VARIETY: fit -- an unknown kind name or a double road is refused when the package loads, as on main
- otherwise: none -- the resolution adds no choice of its own; the carried refusals are main's
- standing exclusions: the allow rows `exit_check` and `record` (`verbs_test.go`, W-691IMT item 3) and the RULES.md route-loading exception (same word); no ratchet row raised by the resolution
- AR invariants: none named in the commit; the resolution adds no producer or reader beyond the profile check, walked in Q4
- class completeness: axes walked: lost main line, lost story line, doubled row, renamed call that still compiles, deleted test's behaviour; neighbours: all seven files both sides changed
- probe: none -- the dispatch forbids any edit in the named tree, and the runner mutates the tree it is given

## Trail

- Read: the dispatch header; `verify-go.txt` (build, vet, tests exit 0, gofmt list empty); `verify-ci.txt`, all but its listed and L- lines; `adapter.go`, `transcript.go`, `rows/package.go`, `rows/rows.go`, `rows_test.go`, `pages_check/due.go`, `main.go`, `verbs_test.go` in the parts named above; `ci.yml` triggers.
- Ran: `git merge-tree --write-tree` on the two parents: the same three conflicts. `git diff` against each parent and the base; a Python comparison of the JSON tables by row id, reading git blobs only.
- Ran, uncached: `go -C factory test ./tools/host_adapter/ ./cmd/factory/ ./tools/rows/`: `ok factory/tools/host_adapter 0.243s`, `ok factory/cmd/factory 0.532s`, `ok factory/tools/rows 0.249s`.
- `git status --porcelain` in the worktree printed nothing before and after. No scratch file was made.
- Not run here: the full test set, race, Windows and the ratchets; they belong to the PR's CI run.
