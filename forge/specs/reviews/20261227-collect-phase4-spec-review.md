# Plan review: collect skill phase 4 spec (t-11154JHC, at 500041dd)

critic: t-11154JHC. Reviewed: `forge/specs/20261227-collect-phase4-spec.md` at 500041dd. Line numbers below are of that file at that commit.

## Verdict

- spec 20261227-collect-phase4 (P4A + P4B): blocker -- three blocking findings (F1 name collision outside owns, F2 an unknown counted as none, F3 a reader form that admits a crash); ten more fixes for this round
- failure_class: capability (the work of the draft: written past the token warning with no re-read; the dispatch was right)
- edges in both worlds: fit_with_fixes -- F2 (journal partly read, no request), F3 (hand-edited amount), F6 (onboarding with no plan)
- each changed field's meaning restated: fit -- `requests` (2.1), `packFile.Requests`, `Captured.JournalErr/Partial`, part A rows (2.4)
- premises reproduced: fit -- 4 of 4 re-run (Spot-checks)
- readers of every touched file answered: fit_with_fixes -- F11 (five reader lines unanswered, story-flow seam)
- forks consistent with the evidence: fit -- Q1 (a) holds: `run.go:627` writes the `gate_return` row, `run.go:630` calls `collect.Return` only after it; Q2 (a) and Q3 (a) consistent with R5a
- fit to frame invariants, principles, RULES: fit_with_fixes -- F4 (AR-27 bare sum), F13 (Continuity row cites a rule the split does not keep)
- fit to the spec/brief (Q1): fit_with_fixes -- F2, F10
- silent points go the safe way (Q2): fit_with_fixes -- F6, F7, F12
- seams (Q3): fit_with_fixes -- F11 (origin/w/story-flow edits `main.go` and `project_test.go`)
- class completeness (Q4): fit_with_fixes -- F5 (the keep list, sibling of `hide.go:192`)
- tests (Q5): fit_with_fixes -- F10(c); probe: none -- plan gate, no code
- duplication and consistency (Q6): fit_with_fixes -- F8
- code quality (Q7): fit_with_fixes -- F9
- ratchet rows (Q9): fit -- none raised or added by the plan
- architecture (Q10): fit_with_fixes -- AR-27 named; F4, F13
- VARIETY: fit_with_fixes -- F2 (an unknown list given as a known none) is the one breach
- role judgment into code (Q11): fit -- code counts; whether to send stays the person's (W-844CWD)
- one road (Q12): fit -- no harness, language or project reaches the counter by its own branch; an unnamed harness becomes `unmeasured` through `hostadapter.Transcripts` (`capture.go:199-201`); later route words read `other` by the safety limit (RULES Every choice has an otherwise)
- factory node: fit -- `project differs:`, `free agent:`, harness answer (axis 8, W-662LOQ) present
- otherwise: fit_with_fixes -- cases tried: id `QA-7 secret` (left out, counted: ok); route `acme_checkout` (`other`: ok); onboarding request with no plan.json and two onboarding route words (unnamed: F6); stage id of word form outside the table (passes: F5); unknown gap word in the reader (F4); correction file unreadable (note lost from the file: F12); journal with invalid lines only (F2); amount text `sNaN` (crash: F3); counter nil (ok)
- class completeness: axes walked -- the hider over every new string kind (word, id, amount); the reader over every new field type (int, decimal text, list); neighbours in `pack.go::ownWords`, `journal.validID` copies, `page.go::stageRows`, `factory.go::found`
- probe: none -- plan gate, no code to mutate
- replacement texts: F1, F2, F3, F4, F5, F6, F7 re-read; not re-read: none

## Findings

**F1 (blocks).** Lines 123, 129, 218: `func rates(s local.Store) Loaded` in `page.go` collides with `capture_test.go:130 func rates(t *testing.T) []Rate` (same package `dashboard`; the file is outside P4A owns and listed "unchanged"). Measured on a scratch copy: `go vet ./tools/dashboard` -> `capture_test.go:130:6: rates redeclared in this block`; control without the function: exit 0. Fix: rename to `rateList` in item 4, item 2's first bullet and the section 7 row.

**F2 (blocks).** Lines 93 and 235 say a journal with invalid lines and no request read leaves the section out; item 2 (lines 124-126) returns an error only for `JournalErr`, so that case yields `"requests": []`, a known none (against AR-27 and the spec's own row, line 28). E11 (line 192) has no row for it. Fix, item 2 second bullet, after "return it": `; Captured.Partial with no span -> return the error "journal lines unreadable and no request read"`; E11 gains the case `invalid lines only | section absent + cause`.

**F3 (blocks).** Line 165: `from`, `to` "read by decimal.Decimal" accepts `"sNaN"`, `"NaN"`, `"Infinity"`, `"-1"`, `"1e5"`. The person may change any quoted text (qa-collect page, step 5). Measured: `Decimal("0") + Decimal("sNaN")` raises `InvalidOperation`; the sum runs outside `report`'s `except (Bad, RecursionError)` (`collect_rank.py:249`), so the whole ranking is lost (E14 "report, not halt"); the others give `NaN`/`Infinity`/negative sums. The ints say "non-negative ints", silent on `true` (a `bool` is an `int` in Python; `read_pack` uses `type(left) is not int`, line 98). Fix: `from`, `to` are texts passing `re.fullmatch(r"[0-9]+(\.[0-9]+)?", text)` (the form `Amount` writes; `fullmatch`, since `$` lets a trailing newline through), then `Decimal`; `handed`, `seconds`, `open`, `returns` pass `type(v) is int and v >= 0`. E14 gains `"from": "sNaN"` -> `rows not read: 1`.

**F4 (fix before merge).** Line 176 "a gap word the reader does not know" implies a known list in `collect_rank.py`; line 226 says the words "stand in numbers.go alone". And the route line's `price USD 1.2345` (line 171) is a bare sum over rows of which some carry no price, against AR-27 "never a bare number" (`page.go:629`). Fix, line 176: `every gap word is listed on the route's line with its count (gaps: no_rates 1, unmeasured 2), the reader holds no list of them; when a counted row of the route has a gap, the price reads "price USD 1.2345 (known part)"`; line 151's last cell reads `none other exists: each is one code path; the reader shows every word under its own name (P4B)`.

**F5 (fix before merge).** Line 121 cleans the section's words through `h.text`, but `ownWords` (`pack.go:129`) keeps none of them. Measured on a scratch copy (`newHider` with the real `ownWords`): project folder `work`: `work_checked` -> `<project>_checked`; `plan`: `free_plan` -> `free_<project>`; `2026`: amount `0.2026` -> `0.<project>`, which F3's form then refuses. Same class as "a user called like a gap must not rewrite that field" (`hide.go:192`). Fix, item 1: `ownWords also keeps the ids and runs_on words of rows.FreeStages over <package>/data and the six gap words and "unknown"; From and To matching ^[0-9]+(\.[0-9]+)?$ are not passed to the hider (digits and one dot carry no name, path or secret)`; item 2: `a stage id that is no id of rows.FreeStages is "other", as a route word`. `collect` may import `rows` (`rows.go:11` imports `local` only).

**F6 (fix before merge).** Line 79 and item 2 (line 126) give two route sources with no order, and "the runs_on word" assumes one word. T1 holds an onboarding plan's route inside the onboarding rows' words (`onboard.go:283-301`), so a read plan covers onboarding. Fix, line 79: `a read plan: its route when the word is in the first row's runs_on, else other; no plan read (absent or unreadable): for an onboarding request the one runs_on word of the onboarding rows when they give exactly one, else unknown`.

**F7 (fix before merge).** Line 85: with `Loaded.Why` set, `Capture` prices with no rates, so every row has a `Part.Why` (`price.go:297-298`) and gets `price_incomplete` too; E3 (line 184) expects `no_rates` alone, and the page shows only `Loaded.Why` (`page.go:586-588`). Fix, line 85: `price_incomplete -- a row's Part.Why, when Loaded.Why is empty (the page's price cell)`.

**F8 (fix before merge; Q6).** Item 2 re-walks what exists: (a) stages -- `b.stageRows([]*Span{sp}, nil)` (`page.go:893`, "the one walk of every tab") gives per stage, in first-hand-out order, `handed`, `time`, `noEnd`; reuse it. (b) returns -- `len(b.found(sp).returns)` (`factory.go:196`) counts the same rows; reuse it or say why not. (c) item 1's `^r-[0-9a-f]{8}$` is a third copy of `journal.validID` (`journal.go:141`; second copy `host_adapter/transcript.go:580`); export one predicate from `journal` and call it (the transcript.go copy is the analog, its file named for the Lead).

**F9 (fix before merge; Q7).** Item 2 puts setup, route table and the per-span row in one exported `Requests` of an 85-line file; one function would pass about 60 lines and meet the `cognitive` gate (`go_checks.py:23`). Fix: name the split, `Requests` (setup and loop) and `(b *builder) requestRow(sp *Span, g group, table []rows.FreeStage) collect.RequestRow`.

**F10 (fix before merge).** (a) Line 119: 85+65+4+3+2+3+28 = 190, not 185. (b) Line 13: "one print line; the two rewritten rows" vs 2.3 (up to two lines) and 2.4 (three places). (c) Line 119 counts the fixture as code; it is test data (read by `TestPackShape` and `test_reads_the_shipped_shape` only); say on which side of forge/TESTING.md item 5 it counts. (d) The reader's head line `records:` (pinned `records: 5`, `test_collect_rank.py:101`): say whether request rows count.

**F11 (fix before merge; readers).** Unanswered: `forge/tools/go_checks.py:19` (deadcode roots at `./cmd/factory -test`: unchanged, the `init` keeps `dashboard.Requests` reachable); `forge/tests/test_dispatch_paths.py:536` (`go run ./cmd/factory pages_check`: unchanged, `init` only assigns); `forge/mechanisms.json` row `measure/tools/collect_rank.py` ("each record once": holds by (project, request)); `forge/calibration.md` K23 ("only counts and our own words go into this repository"): the REQUESTS block now prints price sums of other projects; whether such a sum may go into this public repository is the Lead's or Architect's line to write. Seam: `origin/w/story-flow` adds two lines inside `commands()` of `main.go` and 20 lines of `project_test.go`; item 6 should place the `init` outside `commands()` and T3 as a new function. Base: `a4066f11` is not origin/main (`467757e8`), which is its ancestor; the two commits between touch only `forge/specs/20261226-collect-skill-plan.md` and `forge/worklist.yaml`.

**F12 (fix before merge).** Lines 106, 127: the correction note reaches only the print, so a pack priced without the person's rate correction does not say so; the page shows it. Fix: add a seventh gap word `rates_uncorrected` (source: the note set) on each row with a price, or state why the file needs no mark; the Lead chooses.

**F13 (fix before merge; Q10).** Line 32 cites "a producer and its readers in one commit" while lines 7 and 14 split the producer (P4A) and the reader (P4B) into two merges. Between them the reader is not starved: it prints `section requests of <file>: unknown to this reader, ignored` (`collect_rank.py:104-106`) and `test_reads_the_shipped_shape` stays green (the note line is in the head, the block count is unchanged). Fix: the row says this named interval, or P4A and P4B become one branch (the Lead's choice).

## Seam and class notes

- The keep list (F5) and the id form (F8 c) are the siblings in the pack; the stage walk and the return count (F8 a, b) are neighbours in `dashboard`.
- Test budget (plan gate; branches not cut, so they add none). P4A code 190 by the spec's own figures (162 without the fixture); tests T1 about 35, T2 about 110, T3 about 15, so about 160 (estimate, not verified). It fits only if the fixture counts as code; otherwise cut first the E9 onboarding row of T2 (after F6 the plan covers it), then E5 (E4 shows `unmeasured`). P4B: code 60, tests about 50 (estimate, not verified): fits.
- W-794CWD (little code): 190 + 60 lines is proportionate to two cards; F8 lowers the count.

## Spot-checks

- Premise "dashboard imports collect": `blocks.go:14`, `factory.go:18`: reproduced.
- Premise "giveBack writes gate_return before collect.Return": `run.go:627` then `run.go:630`: reproduced.
- Claim "Capture called by page.go and capture_test.go alone; Load by page.go and price_test.go": grep over `factory/**/*.go`: `page.go:301-302`, `capture_test.go`, `price_test.go` only (positive control: the same grep finds `secretrows.Load` calls).
- Claim "rows imports local only": `rows.go:11` is its one `factory/` import: reproduced.
- Name collision: no `func onboarding`, `func Requests`, `type RequestRow`, `StageTime`, `Money` in `collect`; `dashboard.Money` is a function, collect's `Money` is qualified: no clash (positive control: the same grep finds `capture.go:795 func Money`).

## Trail

Read: the spec whole; `.claude/agents/critic.md`; `collect/pack.go`, `hide.go`, `collect.go` whole; `pack_test.go:145-292`; `capture.go:20-190, 660-801`; `page.go:70-120, 260-360, 383-700, 840-1040`; `price.go:176-235, 239-298, 318-450`; `factory.go:120-280`; `testing.go:60-139`; `rows/free_stages.go:1-190`; `free/onboard.go:278-302`; `journal.go:51-63, 139-148, 236-255`; `main.go:95-114`; `collect_rank.py` whole; `test_collect_rank.py:90-172`; `factory/RULES.md:79-98`; part A rows 18, 26, 128 and tests 233-240; `forge/mechanisms.json:131, 149`; `forge/calibration.md:86`; owner words W-561AMX, W-794CWD, W-844CWD, W-848CWD, W-850CWD.

Commands (verbatim tails):
- scratch copy + `func rates(s local.Store) Loaded`: `go vet ./tools/dashboard` -> `vet.exe: tools\dashboard\capture_test.go:130:6: rates redeclared in this block`; without it: `exit=0`.
- scratch copy, hider probe: `project work: "work_checked" -> "<project>_checked"`; `project plan: "free_plan" -> "free_<project>"`; `project 2026: "0.2026" -> "0.<project>"`; `"r-0123abcd"` and `"no_rates"` unchanged. Scratch folder removed after.
- `python -c Decimal(...)`: `'sNaN' EXC InvalidOperation`; `'NaN' sum NaN`; `'Infinity' sum Infinity`; `'-1' sum -1`.
- `git merge-base --is-ancestor origin/main HEAD` -> `ancestor`; `git diff --stat origin/main HEAD~1` -> 2 files (plan, worklist).
- `git diff --stat $(merge-base) origin/w/story-flow -- factory/cmd/factory ...` -> `main.go | 2 +`, `project_test.go | 20 ++-`.
