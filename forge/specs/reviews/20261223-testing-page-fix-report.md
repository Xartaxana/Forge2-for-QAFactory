# t-10900IMT fix round: Testing page after the code review (L-608IMT)

Commit `4be81e3a` on `w/t-10900IMT`, not pushed.

dispatch check: (1) false: `journal.StageRows` is in `journal.go`, not `account.go`; `FirstWords` went to `account.go` (owned). (2) conflict: the Size cuts against the fixes, the file grew. (3) outside owns: none. (4) `mechanism: factory/data/dashboard.yaml (MECH)`, commit `4be81e3a`; others: none.

## For the Lead to decide
The first words of both real runs look bad: a multi-line request comes out as `free` prints it, in quotes with literal `\n`. I kept "one function, no behaviour change for free". Smallest fix: collapse line ends inside `FirstWords`, which changes `free`'s list too.

## Findings (`dashboard/testing.go` unless named)
- 1: notes start from the warnings, always.
- 2: `bugTable` returns card and table; unread lists are counted.
- 3, 9: `jsonFile` holds the error; `list` returns read / absent / bad; a missing file is "not recorded".
- 4, 5: `placed` and `add`: path below the project by `paths.Same`, plus anchor.
- 6: first entry `journal.Looked` accepts. 7: `seen`, two `min-width`s. 8: broken `targets`, `checks` are noted.
- 10: rows for 1, 2, 4, 5, 6, 7, 8, 11; "save a list" and the one-element loop cut.
- 11: only not-exist is gone. 12, 13: verdict card keeps the title; `fmt.Sprint`. 14: only non-zero groups, count-neutral.
- (a) two cards; questions in normal colour (`tbl.Text`). (b) `.beside`. (c) `slices.Backward`. (d) `journal.FirstWords`, column "Request" then "Id". (e) as 14.

## Differs from the review
- Size: `testing.go` 455 -> 499 nonblank non-comment lines. Cuts made; fixes added more. The early return stays (else cards say 0 with no journal).
- One CSS line: legend under its donut, long `why` readable in the card.
- A folder named as a bug file joins no other row (spec: no usable file).
- All bug files gone, all lists read: the card still says 0, beside "N more: the file is gone".
- Commit co-author is Sonnet 5.6, the model that wrote it, not Opus.

## Verification
Red before: `TestTestingRecords`, `JoinKey`, `JournalWarning` failed. Mutants: `known[i] = ok` killed by Records; `x.finders` by JoinKey, RunShapes; `>= 1` by CellsAndJoin, JoinKey, RunShapes.

Final run:
```
vet ok; dashboard ok, free ok 105s, cmd/factory ok
journal FAIL: TestStoriesAndUnwritable only (symlink, red on base)
cognitive 0, errcheck 0, dead 0; universality, size_ratchet exit 0
```
crap not run (CI).

Factory code: +253 / -192 nonblank (`git diff HEAD~1 -- factory/tools ':!*_test.go' | grep -c '^+[[:space:]]*[^[:space:]+-]'`, `^-` alike); tests +43 / -18. estimate: none.

## Pages
`.../scratchpad/t-10900IMT-1/view/{story-1b,story-2,hand}.html`, not seen in a browser. Story-2: looks 34, 13, 8, found by 2 and 6; story-1b: 6 bugs, 2 requests, 1 gone. To build them I replaced the binary and `dashboard.yaml` in the copies' own installs.

similar: `grep -rnE "request\.md\"|FirstWords|paths\.Place\(|func .*(tally|seen|placed|why)\(" factory/tools` -> `entry.go` reused; `brief.go` differs (whole request); `gates.go`, `knowledge.placed` differ (other fields).
friction: n/a -- no tool a role calls.
carry: L-608IMT -- none.
