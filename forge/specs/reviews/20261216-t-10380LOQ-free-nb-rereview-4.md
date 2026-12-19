# t-10380LOQ free NB -- re-review 4 (fourth and last fix round, f6377db9..1eaa7518)

Gate: diff gate on the fix diff only (`git diff f6377db9 1eaa7518`: brief.go +22/-14, assignments.yaml 1 line). It answers re-review 3's F17 and F15. Out of scope by the dispatch's non-goals: F16 and the residuals P-NB1 (NS), P-NB2 (NE) and P-NB3 (NQ).

## Verdict lines

- F17 (knowledge over the function bound): fixed. `knowledge` now runs brief.go:291-344, 54 lines (it was 291-357, 67 lines, at f6377db9; awk over both trees). Nesting is unchanged at 2. The copy-state block moved into `(f *fill) copyState() (bool, string)` at brief.go:349-365 (17 lines). The move is verbatim: `diff` of f6377db9 brief.go:314-327 against 1eaa7518 brief.go:350-363 prints nothing. The calls and their order are the same (`f.rec.read`, `f.part("part_knowledge_nocopy")`, PathError unwrap, ErrReadLimit/other switch). The call site is `copied, noCopy := f.copyState()` (brief.go:314).
- F15 (no-copy row states a false cause): fixed. assignments.yaml:259 now reads "This request's record holds no copy of the project knowledge." The cause clause is gone. The text is true on both branches. On the no-copy branch, Open wrote no knowledge.md (record.go:92-95). On the broken-copy branch, the probe's FAIL output shows the row, and the unmutated tree appends `` `<rel>/knowledge.md`: <err> `` (brief_test.go:241 asserts it). grep over the clone for `empty or unreadable when it opened` finds 0 hits. Control: the same grep for `holds no copy of the project` finds 1 hit (assignments.yaml:259). No test pinned the removed clause. The F11 row (brief_test.go:232) asserts `no copy`, and the new text still contains it.
- behaviour-preservation (edge "moved verbatim, same calls, same order"): fit. In the old code `_, copied, err :=` reused `knowledge`'s named return `err`. That value was overwritten at the `knowledge.Selected` call before any return (brief.go:324). Every later return passes an explicit `nil` or the re-read err. So making `err` local to copyState changes nothing.
- tests (Q5): fit. The diff changes no tests. The existing rows cover all three branches of copyState: F11/no copy (brief_test.go:224-235), F14/broken copy (:236-242), T11/over the bound (:243-246). Probe: 1 run, killed (see Trail). The builder's own probe (`copied = true` -> `false`, reported killed by TestSlotsRefusalsAndBrokenKnowledge) hits the other load-bearing site of the same helper.
- DUPLICATION AND CONSISTENCY: fit. The diff adds no new reader, writer or classifier. It moves the existing ladder, and F16's second classifier (vs gates.go `readRecord`) stays as it was, P-NB3's per the dispatch. None found: `git diff f6377db9 1eaa7518 | grep '^+'` shows only the helper header, its doc comment, the return and the call site.
- CODE QUALITY: fit for the diff. copyState has 17 lines and nesting 1. knowledge has 54 lines. Siblings in brief.go: slots 53 (brief.go:107-159), final 23, checker 21, roleOf 20, executor 17. None is over 60. Its returns are unnamed `(bool, string)`, but the doc comment states the order and the one call site names them, so this is not a lying name. One analog outside the diff and outside brief.go -> F18.
- one road: fit. There is no branch on a language, project or case. The no-copy phrasing stays one data row read by `rows.FindAssignment` through `f.part`.
- factory node: fit. The commit carries `project differs:` and `free agent:` answers. The diff is a move plus one phrasing row, so neither answer changes.
- VARIETY: fit. Unknown or broken copy states are still named or kept and never block (probe output: the brief is built, the row is printed).
- architecture: fit. The commit names Closed variety, One artifact one writer, Open variety, Contracts and Continuity. Producer (Open, record.go:92-95) and readers (part_knowledge, part_pointer, part_knowledge_nocopy) still agree on presence. The no-copy row now states no cause the producer did not record.
- ratchets: none raised. CI run of 1eaa7518 was not attached and not read (critic does not re-run).
- hygiene: fit. CR count in the diff is 0. The commit message has 0 Cyrillic characters (control `Яx` -> 1).
- class completeness: walked the record-copy surface: absent (F11 row), broken (F14 row and probe), over the bound (T11 row and the builder's probe), and PathError unwrap (unchanged; equivalent in the tested world, as in re-review 3). Also walked the function-length axis over every function of free/*.go non-test: brief.go is clean, and record.go `Open` is over the bound -> F18.
- failure_class: none (no blocker in this diff)
- probe: 1 run -- 1 killed
- final verdict: fit -- 0 blocking findings in this diff. F18 is outside the diff and goes to a named node (below). The Lead decides it.

## Findings

F18 (outside this diff; CODE QUALITY; by the critic rule this would be fix-before-merge of the card, routed by the dispatch's non-goal to a later node). record.go:34-102 `Open` has 69 lines, over the ~60-line bound. Nesting is 3 (for/for/if at :64-70), which is at the bound, not over it. `Open` is new with this card. It was 63 lines at ba04d011, 68 at e1347a8f and 69 at f6377db9 (awk over `git show`), and it is unchanged in this round. All four earlier verdicts missed it, me included: re-review 3 walked brief.go only. Smallest fix: move the index build (record.go:62-89, the action and page lines and the page files) into a helper that returns `files` and `lines`. That brings `Open` to about 40 lines without changing behaviour. TestOpenWritesRecord's golden `want` already covers it. Proposed node: P-NB4 "split free.Open under the function bound". Proposed owner: NQ, because P-NB3 already owns Open's knowledge.md copy (F12) and touches the same function. Alternatively, fold it into P-NB3. The decision is the Lead's; a fifth round was not granted.

## Seam and class notes

- copyState is the natural home for F16's shared classifier and for P-NB3's content check. P-NB3 should extend it rather than add a third ladder.
- The no-copy row's text is now cause-free. If P-NB3 adds a "stale copy" state, it should get its own row, not a clause in this one.

## Spot-checks

- Commit claim "knowledge falls from 67 to 54 lines": reproduced (f6377db9 291-357 = 67; 1eaa7518 291-344 = 54).
- Commit claim "same calls in the same order": reproduced by the empty `diff` of the two 14-line blocks.
- Builder's probe (`copied = true` -> `false`, killed): not re-run, because of the 3-mutant cap. My probe took the other branch.

## Trail

- Read: re-review 3 (verdict lines, F15-F17); the diff; the commit message; brief.go:286-365; record.go:34-102; brief_test.go (grep for knowledge.md, no copy, maxRecord).
- `diff <(git show f6377db9:factory/tools/free/brief.go | sed -n 314,327p) <(sed -n 350,363p factory/tools/free/brief.go)` -> empty, `VERBATIM-14-lines`.
- awk per file over free/*.go, functions over 50 lines: brief.go slots 53 (107-159), knowledge 54 (291-344); gates.go checkPlan 55; record.go Open 69 (34-102); plus two tests. Open history: ba04d011 63, e1347a8f 68, f6377db9 69.
- `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/pages_check/ ./tools/rows/` -> `ok factory/tools/free 0.262s`, `ok factory/tools/pages_check 0.181s`, `ok factory/tools/rows 0.532s`.
- `git status --porcelain` before the probe -> empty. Control: `go test -count=1 -run '^TestSlotsRefusalsAndBrokenKnowledge$' ./tools/free/` -> `ok`.
- Probe 1: `python3 -B forge/tools/mutate_once.py --root <clone> --target factory/tools/free/brief.go --old 'case err != nil: // F14' --new 'case false: // F14' --package tools/free --test TestSlotsRefusalsAndBrokenKnowledge` (unique site, grep -c = 1). Control PASS. Mutant: `brief_test.go:242: a folder in place of the copy: <nil> "...knowledge_given: [\"KN-1\"]\n\n\nThis request's record holds no copy of the project knowledge."` `--- FAIL`. `outcome: killed`. After the probe: status empty, and sha256 of brief.go = HEAD's (984cfa3e...0822990 both).
- grep `empty or unreadable when it opened` over the clone -> 0 hits; grep `holds no copy of the project` -> 1 (assignments.yaml:259).
- Commit Cyrillic: python `[\u0400-\u04ff]` -> 0 (control 1). CR in diff: 0.
