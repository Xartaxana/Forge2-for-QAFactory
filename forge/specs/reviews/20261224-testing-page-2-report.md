# t-10913IMT builder report: the Testing page after the owner's review (L-625IMT)

Branch `w/t-10913IMT`: b40f832c (N1), eaca0d01 (N2). Not pushed. Mechanism paths: `factory/data/assignments.yaml`, `forge/mechanisms.json` (b40f832c), `factory/data/dashboard.yaml` (eaca0d01). Dispatch `mechanism:` line: not printed.

## Needed from integration (universality is RED without it)
`golden.json` (in factory/tools, no `default_of` there) and the planner row now hold two level or severity words. Add to `forge/universality-names.json` `allow`: `factory/data/assignments.yaml`+`smoke`; `factory/tools/rows/testdata/briefs/golden.json` + each of `smoke`, `critical`, `major`, `unit`, `integration`, `e2e`. The commit then needs `ratchet-raise: universality-names.json <file>::<token> -- <W-n|D-n>` for all 7. Checked on a clone with the rows added: only those ratchet lines remain.

## dispatch check
(1) holds: briefs rows 0, 4, 37; golden mirror (`amend-rows.txt` is an id list, unchanged); `cell` compared with `==`; two `questions_open` readers in free. Spec gap: `not_checked` was also in `gates.go` `notLists`; removed there too. (2) conflict found late: level/severity words in the briefs vs universality (above). (3) `forge/universality-names.json`. (4) not printed; paths above.

## Design, element by element (owner: the old page's)
- Boxes `.wcards.mini`/`.wcard`/`h3`/`.wleg`: carried.
- Traffic light: carried (110/16, 22/11 centre, 1.2% minimum, dot-count-word line); own template, Cost ring untouched.
- Pyramid: story block (300, 22, 8, min 28, dashed outline, count if >16, 11/10px). Differs: svg 340 wide, axis moved 40 right so labels keep their own room; name lines cut at 18 with "..."; a small segment is at least 3 wide.
- Tests by level: `details.lvl`, `.pill`, `.ok/.warn/.skip`, `.case/.id`, th: carried. Differs: summary has no "Level —" (spec's form).
- Bugs: `details.lvl`, open, counts in the summary, coloured severity plus square; new orange and grey. Both tables.
- Verdict and count cards: unchanged.

## Edges and their tests
- Old record, range severity, text question, `not_checked`: `TestTestingRecords` "an old record"; `TestGates`.
- 0 bugs, shared step, Cyrillic with/without scale, wrong-type scale, "e2e and api", bad `list` entry, unknown result, mixed questions: "no bug", "the second form".
- Counts null, `list` not a list; 1 beside 5000, 80-character level; script and secret: rows of those names.
- No title and goal: "running, a plan and no more". Object questions in free: `TestQuestionEntriesReadAsText`.
- Not tested: a level in Cyrillic with scale; two run files in one title.

Red before: N1 new rows failed on HEAD; 4 dashboard tests failed on HEAD code.

## Verification (after last edit)
gofmt clean; vet ok; `go test` dashboard, rows, journal, pages_check, cmd/factory, free: all ok; dead, errcheck, cognitive, clone: 0; size_ratchet rc 0; universality: the 9 `new:` lines above (red). go-crap/cyclomatic: CI only, not measured. No browser look: the Lead's.

## Size
Estimate `testing.go`+`page.go` +60: actual +149 nonblank (524->645, 1244->1272): the old page's two pictures and styles. free about +10: met. `factory/` without tests and testdata: +431 / -275 nonblank (`git diff 4afcb7b8 HEAD -- factory ':!*_test.go' ':!*testdata*' | grep -c '^+[[:space:]]*[^[:space:]+]'`, and the `^-` twin).

## RULES.md
Minimal code: checked tables and their code deleted. Text to a person: plain words from labels. Writing factory code: stdlib only. Universality: order lists are data with `default_of`; unknown words grey, never refused. One way: one `entryText` for both readers. Continuity: each new field has writer and reader; absent is "not recorded". Changing the factory: producer and readers changed together per commit.

similar: `grep -rnE` for "cut with ...", `EqualFold`, `"questions_open"`, `stroke-dasharray` -> `short` vs journal/knowledge cuts: differs (own limits); questions readers: changed too; ring vs Cost ring: differs (owner).
friction: n/a -- no tool a role calls.
carry: L-625IMT -- none.
Read beyond given: old dashboard script and css, gates/ask/state, universality.py, dispatch.py.
