# t-9245 critic: re-review of the exam guide drafts t-9228 r6 (df64e0d; fix diff 28cb42d..df64e0d -- forge/specs)

verdict: fit_with_fixes -- 0 blocking findings; 2 new non-blocking findings (T1, T2), each fixed in this round (W-227)
probe: none -- plan gate, no new behaviour to mutate (only reads and greps; no file in the t-9228 tree touched)

## Verdict lines, S1-S4 of t-9243 (Lead rulings W-355 not re-opened)

- S1: fixed. Part 1 card G1 "test:" DoD now ends its flag list with "`--outages` only in section 7's outage bullet, marked NOT BUILT, node L-124". Both `--outages` commands in part 2 sit in that bullet (Grep `--outages` over part 2: only the bullet and the head). The G1 builder's check no longer fails on its own required text. The exception expires when L-124 work (5) builds the flag.
- S2: fixed. Part 2 step 2 now reads "at the first exam after J1 and K1 every bare step runs whole". That stays true at any date, so the "as of" stamp I proposed is not needed.
- S3: fixed. In the section 7 outage bullet, outage-runs.txt "also keeps earlier exams' outage ids of the same result base, since a reused bare run keeps its id and rows". Checked against seeded.py `reuse`: `record(ex, [ex.prior[0][rid] ...], kept)` copies the prior rows under their old ids, and `reusable` excludes only plain `unmeasured` catches. Part 3 L-124 work (5) refuses "a listed id found in no scores.jsonl of the set's base". The scope is the whole base, so carried ids are accepted under both `--date` and `--table`. A residual one layer down: T1.
- S4: fixed. The same bullet adds "per participant, `score --date <d> --outages <file>` (L-124)". A form residual: T2.

## New findings

T1. **The count k is defined as "the runs in outage-runs.txt", so it overcounts once the file carries earlier ids (does not block; fix in round; part 2 section 7 outage bullet "Until L-124 merges ... (k, the runs in outage-runs.txt)"; part 3 L-124 work (5) "outages read unmeasured: <k> runs").** Scenario: exam E1 on `main` lists run X. Then K1 changes X's key, so at E2 `keyed` fails and X is not reused. E2's file still carries X under S3's sentence. E2 has no outage of its own, yet the Lead writes "outages counted as misses: 1 runs" under a table where no miss is an outage. A reader then discounts one real miss, and the error leans toward credit. L-124's first line has the same gap: the builder must pick between "ids listed" and "listed runs read", which the spec leaves silent. Fix, the same clause in both places: "k, the listed runs found in the rows the table (or the `--date` folder) reads". Same class, walked: result.md "the outages" names this exam's runs (the bullet's "name the run in result.md"), so it is unaffected. The part 3 live check "runs with denials k of n" is a different k.

T2. **The per-participant command is not marked NOT BUILT and has no output file (does not block; fix in round; part 2 section 7 outage bullet, "per participant, `score --date <d> --outages <file>` (L-124)").** The G1 DoD reads "marked NOT BUILT". A builder who checks that phrase per command gets a red on this command, which is the S1 class again. Its output also has no name. Step 9 saves only `score.txt`, and step 10 lists only "the adjusted tables", so the adjusted per-participant lines are not kept anywhere. Fix: "per participant, `python -B measure/tools/seeded.py score --set <set> --date <its folder> --outages <report folder>/outage-runs.txt` (L-124, NOT BUILT), saved as `score-adjusted.txt` beside `score.txt`". L-124 work (5) then drops "NOT BUILT" from "the command's parenthesis". That should read "parentheses", or the node names both.

## Other verdict lines

- one road: fit. Outages still have one scoring road (`score --outages`). The carried ids reuse the existing per-exam file, and no new store is added.
- VARIETY: fit_with_fixes (T1). The count line must not overstate the outages.
- factory node: n/a (measure/ guide and nodes).
- duplication and consistency: fit_with_fixes (T1: k conflicts with S3's file content; T2: the command form differs from section 7's other `score --date` commands, which use `--set <set> --date <yyyymmdd>` / `<its folder>`). none found beyond these: Grep `--outages` and `outage-runs` over the three parts.
- code quality: n/a (no code).
- blocks a builder? G1: no (S1 fixed; T2 is a wording risk with a one-clause fix). J1: no (the diff touches no J1 line). L-124: no (T1 is a silent value with a safe reading). K1: no (untouched).
- sizes (wc -c): part 1 37889, part 2 39703, part 3 39555. Each is <= 40000 and matches the Lead's figures.
- Cyrillic: 0 added lines in the fix diff; control: the same regex on a Cyrillic string gives True.
- base: `merge-base --is-ancestor origin/main df64e0d` exit 0 (origin/main 8db8861), so the base is fresh.

class completeness: walked every reader of outage-runs.txt after S3: `score --outages` refusal (base scope, fine), the interim k line and L-124's k (T1), result.md's outages (fine), the step 10 list (T2). The S1 class was walked over every `--outages` occurrence that G1's DoD reads (T2).

## Spot-checks

- `score` refuses `--table` with `--date` (seeded.py `score`), so T2's per-participant command is a separate call. That matches L-124 test (4) "in `--date` and `--table`".
- `git status --porcelain` in the t-9228 tree printed nothing.

## Trail

Read: verdict t-9243 whole; `git diff 28cb42d df64e0d -- forge/specs` whole; seeded.py `reusable`, `once`, `reuse` (826-856), `score` (1351-1366). Grep: `outage` over parts 1-3 (part 3 L-124 work (5), test (4), Direction of error, Small choices). Commands: `git log --oneline -5` (df64e0d head); `git diff --stat` (3 files, +58 -3); `wc -c` (37889, 39703, 39555); Cyrillic scan of the added lines with control (0; True); `merge-base --is-ancestor` exit 0.
