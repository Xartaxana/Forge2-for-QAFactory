# Re-review t-10563LOQ: fix diff of t-10555LOQ against F1-F4

critic: t-10563LOQ, 19.12.2026. Tree /home/user/wt/t-10555LOQ, branch w/t-10555LOQ, fix diff 2fc5b4fe..0c98ec24 (one commit, 0c98ec24, `factory/tools/rows/brief_test.go` only, +14 -15). I judge it against findings F1-F4 of `forge/specs/reviews/20261219-t-10555LOQ-free-brief-texts-review.md`. The three brief texts that review found fit are out of scope (dispatch c66 non-goals).

## Verdict lines

- verdict: blocker -- F1, F2, F3 and F4 are fixed. Two new findings in the fixed function block the merge: F5 (nesting depth 4) and F6 (a literal with text after `.md` passes; witness M5 survived). Both are fixed in one edit of `brief_test.go:78-100`. failure_class: capability.
- F1 (killing power of `TestPagePathsAreIndexIds`): fixed at `brief_test.go:85` and `:87`. The regex is now `%\(task\)s/pages/([^/\s]+)\.md`, so any id shape is caught. The scan covers `Text`, `HostUnproven`, `Lines` and `LaunchAt`, which are all the string fields of `Assignment` (`assignments.go:20-23`). Old M3 (`deep_look` in Text) is now killed. A second mutant in `HostUnproven` is also killed.
- F2 (stale source of expected values in the golden): fixed at `brief_test.go:30`. The `Expected from:` comment now names "spec 20261219-free-request-quality-draft's Q3, Q4 and Q5 edits (L-433ROH)" for free_plan, free_execute and free_final, which are exactly the three kinds whose cases changed.
- F3 (reuse `readPages`): fixed at `brief_test.go:80`. The `pagescheck` import and the hand-built id map are gone, and the lookup is `files[m[1]] == ""` over the `craftFiles` map. `readPages` never stores an empty name: it refuses `!ok` from `PagePath` before storing (`pages.go:27-29`).
- F4 (AR-11 not named): fixed in the message of 0c98ec24, which reads: "F4: AR-11 (start load) is touched by the three nodes Q3 ..., Q4 ..., Q5 ...; wc -c +182, +247, +496". The numbers match the earlier review's measurement.
- Tests (fix diff): blocker -- F6. M3 and M4 were killed and M5 survived. There is no duplicate row and no new file. The row still runs in one world.
- DUPLICATION AND CONSISTENCY: fit -- the diff removes the second id set (F3). none found: I grepped `ReadIndex\|readPages` over `factory/tools/rows/*.go`, which gives `pages.go:17` (the reader) and `brief_test.go:80` (its use). Tokenizer, refusal-text builder and path resolver are not touched.
- CODE QUALITY: blocker -- F5: `brief_test.go:78-100` now nests four levels (for/for/for/if). F1 left the function at three.
- No new logic beyond the fixes: fit. Scanning `LaunchAt` goes past F1's three named fields, but it is still R5's "every literal" applied to one more string field, and it changes nothing for today's data.
- one road / factory node / VARIETY / architecture: fit, unchanged from the reviewed state. The diff touches only a test, with no language, project or case branch, and no producer or reader changes.
- class completeness: walked the surface "page-path literal scan" on these axes. (a) Fields: every string field of `Assignment` is now scanned (fixed). (b) Id shape: underscore, capital and dot are inside `[^/\s]` (fixed). (c) Extension and suffix: `stand.mdx` and `stand.md.bak` match with id `stand` and pass (F6). (d) A literal without the `%(task)s/` prefix: none exists. The grep of `pages/` over `assignments.yaml` gives 5 hits, all prefixed (positive control: the same grep finds the 3 real literals). (e) The placeholder `%(task)s/pages/<page id>.md` (2 hits in `assignments.yaml`) is skipped only because of the space in it. A placeholder without a space would fail the row, which is the safe direction.
- similar: / friction: -- not checked: the builder's hand-back was not attached to c66. The commit carries `axes:` and `tier:` only.
- probe: 3 mutants through `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10555LOQ`. Each had a green control in the same run, and `git status --porcelain` printed nothing before and after. M3 was killed, M4 was killed and M5 survived (F6).

## Findings

F5 (blocks merge; `factory/tools/rows/brief_test.go:78-100`, the deepest point is `:91`). The function nests four levels: `for _, a` / `for _, text` / `for _, m` / `if`. That is over the 3-level line. Before this diff it was three (for/for/if), so the fix added the depth. Fix: join the fields into one string and drop a loop, e.g. `text := strings.Join(slices.Concat([]string{a.Text, a.HostUnproven}, a.Lines, a.LaunchAt), "\n")`, then scan `text`. `ReadAssignments` refuses `\n` inside `HostUnproven` and `Lines` (`assignments.go:114`, `:117`), and `[^\s...]` never crosses a newline, so no literal can match across two fields.

F6 (blocks merge, same class as F1; `brief_test.go:85` and the comment at `:76-77`). SURFACE: the end of the matched literal. The regex has no boundary after `\.md`. With a literal `%(task)s/pages/stand.mdx`, the group backtracks to `stand`, the id check passes, and the brief points at a file that code never writes (`record.go::craftFiles` writes `pages/<id>.md`). Witness M5: `pages/stand.md` -> `pages/stand.mdx` in Text survived. `stand.md.bak` passes the same way. The comment "the id is any run up to ".md", so a wrong shape fails" claims more than the body checks. Both the gap and the comment come from the earlier review's own suggested fix ("any id up to `.md`"), so this is a residual of that verdict, fixed in this round. Fix (folds into F5's edit): capture the whole literal up to the closing backtick or whitespace, excluding a leading `<`, and demand the exact suffix:

    literal := regexp.MustCompile("%\\(task\\)s/pages/([^\\s`<]+)")
    ...
    if id, ok := strings.CutSuffix(m[1], ".md"); !ok || files[id] == "" { t.Errorf(...) }

All three live literals sit in backticks (`report.md`, `stand.md`, `red-analysis.md`), so they capture exactly. The `<page id>` placeholder does not match, because `<` is excluded and the group needs at least one character. A literal that ends a sentence outside backticks (`stand.md.`) would fail, which is the safe direction. Reword the comment to "the whole literal must be <index id>.md".

## Seam and class notes

- The fix touches only `brief_test.go`, the builder's own file, so there is no seam with another node.
- Siblings: the `free_check` analog (no stop rule for a failed look repeated unchanged) from the earlier review's seam notes is still a spec-scope item for the Lead, and this diff does not touch it.

## Spot-checks

- Cyrillic: Python `[\u0400-\u04ff]` over the fix diff gives 0 and over the message of 0c98ec24 gives 0. Control `тест` gives 4.
- CRLF: `grep -c $'\r'` on `brief_test.go` gives 0 at 2fc5b4fe and 0 at 0c98ec24.
- Restore: after the three probes, `sha256sum factory/tools/rows/assignments.go` equals `git show HEAD:... | sha256sum` (160961cf...599ff), and the status is empty.
- `slices` was already imported, and `pagescheck` was removed with its only use. The package builds, and the control run is green.

## Trail

- Read: brief c66; the earlier review whole; `git diff 2fc5b4fe 0c98ec24`; `git log -1 --format=%B 0c98ec24`; `brief_test.go` 20-100; `rows/pages.go` 1-50; `assignments.go` 15-30 and grep of 113-125; `assignments.yaml` grep of `pages/`, `host_unproven` and `lines`; `mutate_once.py` (argument grep).
- `git log --oneline -5` -> 0c98ec24 on top of 2fc5b4fe; `git diff --stat` -> 1 file, +14 -15; `git status --porcelain` empty before and after the probes. Branch not on any remote (`git branch -r --contains` empty), so there is no CI run to read.
- `go -C factory test ./tools/rows -count=1` -> `ok factory/tools/rows 0.850s` (control before the probes).
- M3 `--target factory/tools/rows/assignments.go --old 'Text: row.Text,' --new 'Text: strings.Replace(row.Text, "pages/stand.md", "pages/stand.md and %(task)s/pages/deep_look.md", 1),' --package tools/rows --test TestPagePathsAreIndexIds` -> control PASS; mutant `brief_test.go:92: performer/free_execute names pages/deep_look.md, not an index id`; `outcome: killed`.
- M4 `--old 'HostUnproven: row.HostUnproven,' --new 'HostUnproven: strings.Replace(row.HostUnproven, "Host controls UNPROVEN", "Host controls UNPROVEN %(task)s/pages/deep_look.md", 1),'` (same target, package and test) -> control PASS; mutant `brief_test.go:92: free/ names pages/deep_look.md, not an index id`; `outcome: killed`.
- M5 `--old 'Text: row.Text,' --new 'Text: strings.Replace(row.Text, "pages/stand.md", "pages/stand.mdx", 1),'` -> control PASS; mutant PASS; `outcome: survived`.
