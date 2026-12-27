# Plan re-review: collect skill phase 4 spec, revision r1 (t-11154JHC, at 7b62657c)

critic: t-11154JHC. Reviewed: `git diff 674b7502 7b62657c -- forge/specs/20261227-collect-phase4-spec.md` against the plan review `20261227-collect-phase4-spec-review.md`, and what the rewrite newly brings (section 1 whole, new owns `journal.go`, `transcript.go`, `factory.go`, Q4, the Q5 ruling). Line numbers are of the spec at 7b62657c.

## Verdict

- spec 20261227-collect-phase4 r1 (P4A + P4B): blocker -- one blocking finding (N1: the stage table is read from a wrong root, and its read fault is turned into `other` with `gaps: []`); F1-F13 settled; nine more fixes for this round
- failure_class: capability (the work; N1's root came word for word from the first review's F5 replacement text, a miss of that review too)
- F1 rates collision: fixed -- `rateList` (item 4); `freerows` alias for `factory_test.go:19 func rows` (reproduced)
- F2 partial journal counted as none: fixed -- 2.2 third bullet, item 2, E11, otherwise row `journal`
- F3 reader amount form: fixed -- P4B item 1, E14; a new error in E14 (N3)
- F4 gap list in the reader, bare sum: fixed -- P4B item 3, otherwise row `gap source`
- F5 keep list: fixed as written, but the written root is wrong (N1); the id kind is a residual (N6)
- F6 route order: fixed -- 2.1, item 2, E9; one case left (N5)
- F7 price_incomplete with no rates: fixed -- 2.1, E3
- F8 re-walks and the id copy: fixed -- `stageRows`, `found`, `journal.ValidRequest`, `printedID` replaced (item 8); one helper copy newly brought (N10)
- F9 split: fixed -- `Requests`, `requestRow`
- F10 counts and sides: fixed -- 166 = 75+75+4+3+2+3+3+1 (recounted); fixture on the test side; `records:` unchanged; table of section 1
- F11 readers and seam: fixed -- four reader lines answered, `init` outside `commands()`, T3 new; the new owns' seam is not walked (N9)
- F12 uncorrected rates: fixed -- Q4 (a), `rates_uncorrected`; its source misstated (N2)
- F13 producer and reader in one commit: fixed -- one branch, one merge, two builders in order (the Lead's choice); the interval on the branch starves no reader (review 1: `collect_rank.py:104-106` ignores the section)
- edges in both worlds: fit_with_fixes -- N3, N5
- each changed field's meaning restated: fit_with_fixes -- N2 (`rates_uncorrected`), N4 (`stages`)
- premises reproduced: blocker -- N1 (`FreeStages` over `<package>/data` does not reproduce)
- readers of every touched file answered: fit_with_fixes -- N8 (mechanisms row clause "as counts")
- forks consistent with the evidence: fit_with_fixes -- Q1-Q4 hold; Q5 option text contradicts the ruling line (N8)
- fit to frame invariants, principles, RULES: blocker -- N1 (RULES Every choice has an otherwise)
- fit to the spec/brief (Q1): fit_with_fixes -- N2, N4
- silent points go the safe way (Q2): blocker -- N1
- seams (Q3): fit_with_fixes -- N9
- class completeness (Q4): fit_with_fixes -- N6
- tests (Q5): fit_with_fixes -- N3, N7; probe: none -- plan gate, no code
- duplication and consistency (Q6): fit_with_fixes -- N10
- code quality (Q7): fit -- `numbers.go` 75 lines over two named functions; no function near 60 lines by the spec's figures
- ratchet rows (Q9): fit -- none added or raised (`forge/budgets.json` `factory_code` ceiling null)
- architecture (Q10): fit_with_fixes -- AR-27 named; N1 breaks it on the table fault
- VARIETY: blocker -- N1 (an unread table reads as known `other`, the row says whole)
- role judgment into code (Q11): fit -- code counts; sending stays the person's (W-844CWD)
- one road (Q12): fit -- route and stage words from the data row, gap words closed in the producer, no harness, language or project branch; an unnamed harness is `unmeasured` (axis 8)
- factory node: fit -- `project differs:`, `free agent:`, harness answer present
- otherwise: blocker -- cases tried: `free-stages.yaml` unreadable (all `other`, whole: N1); no dashboard folder (false gap by 2.1: N2); `"seconds": NaN` (whole pack `not JSON`, not a row: N3); plan.json with no `route` (`other`: N5); project folder `12345`, id `r-12345abc` (mangled: N6); currency `USD` with project `usd` (hidden, a person's data: ok); correction a link (note + gap: ok); counter nil (third form: ok)
- class completeness: axes walked -- the counter's inputs (journal, record, plan, table, rates, folder) for a fault each; the hider over every string kind of a row (id, route, stage, gap, currency, amount); the reader's input forms (bare constants, float, bool, string amounts); neighbours `rows/rows.go::read`, `free/brief.go::packageTable`, `capture.go::stageAt`, `collect_rank.py::read_pack`
- probe: none -- plan gate, no code to mutate
- replacement texts: N1, N2, N3, N4, N5, N6, N8 re-read; not re-read: none
- size: 39161 bytes (`wc -c`), under 40000; this round's fixes add about 1200 bytes (estimate, not verified): see Seam notes

## Findings

**N1 (blocks).** Item 1 (line 138) and item 2 (line 140) read the table by `freerows.FreeStages(<root of package/data>)`. `FreeStages` reads `data/free-stages.yaml` under the root it gets (`rows.go:30` `local.PackageData(r, "data/"+name+".yaml", into)`); its one caller opens the package root (`free/brief.go:301-305` `packageTable`: `os.OpenRoot(s.Package)`). Over `<package>/data` it reads `data/data/free-stages.yaml` (`ls factory/data/data`: no such file) -> error -> item 2's `table, _ :=` leaves it empty -> every request `"route": "other"` (or `unknown`), every stage `other`, `gaps: []`, and `ownWords` loses the table words. Apart from the root, the swallowed error itself bends a fault into a known case (`other` means "a planner's word outside the list"), with the row marked whole (AR-27, RULES Every choice has an otherwise). Fix, item 2: `r, err := os.OpenRoot(s.Package)`; `table, err := freerows.FreeStages(r)` (it reads `data/free-stages.yaml` under the package root), the root closed; an error -> return it (`free-stages.yaml: <cause>`): the section left out with its cause (2.2), never every route `other`; drop the parenthesis "(an error leaves it empty: routes `unknown` or `other`, stages `other`)". Item 1: "over the package root (`s.Package`)". 2.2 second bullet: "Journal unreadable, the stage table unreadable, a counter error ..."; E12 gains `stage table unreadable | section absent, the third print form`.

**N2 (fix before merge).** Line 102 gives `rates_uncorrected` also for "no folder"; item 4 (line 143) sets `corrected` false only when `folderState` errs, and `folderState` returns `(false, nil)` with no folder (`page.go:76-87`); `withCorrection` reads an absent file as no correction (`price.go:219-221`), as the page does. By 2.1, every pack of a project that never built a page gets the gap on every priced row and the note line. Fix, line 102: `(Loaded.Notes set, or the dashboard folder a link or not a folder: rateList's corrected false; Q4)`; no folder is no correction, never a gap.

**N3 (fix before merge).** E14 (line 211) expects `"seconds": NaN` -> `rows not read: 1`; the reader parses with `parse_constant=int` (`collect_rank.py:60`), so a bare `NaN` or `Infinity` refuses the whole file as `not JSON` (measured below; the existing `test_skips_and_goes_on` row `nan.json`). A builder following E14 gets a red row or weakens that refusal. Fix: E14 `"seconds": 1.5` in place of `"seconds": NaN`; item 1's parenthesis: `(true, a float, a negative fail; a bare NaN or Infinity never reaches a row: the file is not JSON)`.

**N4 (fix before merge).** Line 97: "a stage with priced rows and no hand-out has `handed` 0". `stageRows` names a stage only from windows (`page.go:905-919`, `stageNames` over `sp.Windows`), and a row's stage is set from its window (`capture.go:683` `stageAt(w, at)`): no such row exists. A T2 row for it is red, or a second walk is written (against F8). Fix: delete the clause.

**N5 (fix before merge).** Line 96: "a read plan: its route when in the first row's `runs_on`, else `other`". A plan read whole with no `route` string (a planner stopped before T1) is no word, but reads `other`. Fix: `a read plan: its route when a string in the first row's runs_on; a string outside it other; no route string unknown`; E9 gains `a plan with no route | unknown`.

**N6 (fix before merge; Q4, F5's class).** Item 1 sets aside `From`, `To` from `g.clean`, but the request id passes the hider. A project folder or person name of five characters or more has no border (`hide.go:151-158` `nameRule`), so project `12345` makes `r-12345abc` `r-<project>abc` (traced, not run); the id has already passed `ValidRequest`. Fix, item 1: `Request, From, To set aside and put back (an id of ValidRequest's form and an amount of the decimal form hold no name, path or secret)`; E10 gains `project folder 12345, id r-12345abc | kept`.

**N7 (fix before merge; Q5).** One branch: code 231 (166 + 65), tests about 224 (line 7), my count about 239 with the fixture (estimate, not verified). P4A writes first; the cut order (line 136) names only P4A rows, so P4A can eat the budget and P4B's R1, the reader's one door row, is the row cut. Fix, line 136: `P4A writes at most 166 test lines with the fixture, P4B at most 65`.

**N8 (fix before merge).** (a) Q5 (a) (line 256) still says the Lead or the Architect "writes in K23 that a summed price is a count"; the ruling (line 250) says K23 is not changed. Fix: strike that clause, `K23 unchanged by the ruling`. (b) The readers row of `collect_rank.py` (line 239) answers `mechanisms.json` "each record once" but not its "reaches the weekly reading as counts over projects" (`forge/mechanisms.json` row `measure/tools/collect_rank.py`): with sums printed, answer `unchanged: the sums stay on the reader's screen (Q5); what the reading writes stays counts`.

**N9 (fix before merge; Q3).** The blind-spot seam (line 244) names `main.go` and `project_test.go` only. r1's new owns are on `origin/w/story-flow` too: `transcript.go` +42 (hunks at `@@ -105` and `@@ -123`: `checkUnknown`, `Transcript.check`; item 8 edits `printedID`, `validSession` near line 580: no overlap; story-flow adds no `printedID` use), `journal/journal_test.go` +3 (item 8 edits `journal.go` alone), `rows/free_stages.go` refactored (`FreeStages(r *os.Root)`, `RunsOn`, `Onboarding` unchanged). Fix: the seam line names them.

**N10 (fix before merge; Q6).** N1's opener (open the package root, call a table reader, close) exists once, `free/brief.go:304 packageTable`, which `dashboard` and `collect` cannot import (free imports dashboard: `free/run.go`, `free/save.go`). `numbers.go` and `pack.go` would each write it again. Fix: one opener `func FreeStagesIn(pkg string) ([]FreeStage, error)` appended to `rows/free_stages.go` (P4A owns gain it), called by both; `free/brief.go::packageTable` is the analog, named with its file for the Lead.

## Seam and class notes

- N1 and N10 are one surface (the table read); N2, N5 are the rate and plan inputs' fault walk; N6 the hider's id kind; N3 the reader's parse layer under the row check.
- Size: the fixes may push the spec past 40000 bytes; the r1 change list (lines 9-24, 1464 bytes) can move to the fix round's report.
- Test budget: code 231, tests about 239 incl. the fixture 28 (estimate); fits after the named cuts.

## Spot-checks

- `rateList`, `onboarding`, `requestRow`, `RequestRow`, `StageTime`, `RequestGaps`, `ValidRequest`, `freerows`, `rows`: grep `^(func|var|const|type) ...` over `collect`, `dashboard`, `journal` `*.go`: hits only `capture.go:795 func Money`, `capture.go:551` method `rows`, `factory_test.go:19 func rows`, `journal/commands.go:193 func Requests` (positive control: they are found).
- `printedID` over `host_adapter`: 2 hits, `transcript.go:580, 590`; `validID(id,"r-")` and `^r-[0-9a-f]{8}$` agree (length 10, lower hex).
- `shownPart` copies the new fields with no code: `out = all` (`archive.go:154`).
- `Capture` journal branches: unreadable `capture.go:107-110`, absent 111-114, invalid 115-117: F2's three states are distinct.
- Base: `origin/main` 467757e8 is an ancestor of HEAD.
- `TestPackShape` round-trips the fixture (`pack_test.go:283-292`); `Requests *[]RequestRow` with `omitempty` keeps `[]` vs absent.

## Trail

Read: `.claude/agents/critic.md`; the plan review; the spec at 7b62657c whole; `page.go:70-104, 264-330, 500-600, 848-975`; `price.go:184-235`; `capture.go:70-160`; `archive.go:150-185`; `factory.go:120-252`; `testing.go:60-140, 226-228`; `transcript.go:570-610`; `journal.go:136-150`; `hide.go:107-260`; `pack.go:128-158`; `pack_test.go:283-292`; `rows/free_stages.go:128-140`, `rows.go:24-36`; `local/package_data.go:19-28`; `free/brief.go:301-311`; `free/onboard.go:275-305`; `data/free-stages.yaml`; `collect_rank.py:6-18, 55-70`; `test_collect_rank.py:97-122`; `forge/TESTING.md` item 5; `forge/calibration.md` K22, K23; `forge/mechanisms.json` row 149; `factory/RULES.md` (grep: one commit, Continuity).

Commands (verbatim tails):
- `wc -c` spec -> `39161`; `git diff --stat 674b7502 7b62657c` -> `1 file changed, 122 insertions(+), 99 deletions(-)`.
- `ls factory/data/free-stages.yaml factory/data/data` -> `cannot access 'data/data'`, `data/free-stages.yaml`.
- `python -c json.loads(..., parse_constant=int)` -> `{"s": NaN} -> EXC ValueError`; `{"s": Infinity} -> EXC ValueError`; `{"s": 1.5} -> {'s': 1.5}`.
- `git diff HEAD origin/w/story-flow -- transcript.go | grep ^@@` -> `@@ -105,6 +105,15 @@`, `@@ -123,6 +132,39 @@`; story-flow `printedID` lines 622, 632 only.
- `grep -rn "FreeStages(" factory --include=*.go | grep -v _test` -> `rows/free_stages.go:132` only; callers through `free/brief.go:301 freeTable`.
