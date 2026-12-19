# Re-review 2, critic t-10581LOQ: node N3 PRICE fix round 3 (w/t-10572LOQ, diff 61c3041b..b722ce6d)

Money gate, empirics first. Judged against re-review t-10576LOQ (`20261219-t-10572LOQ-dashboard-price-rereview.md`) N1, N2 and the Architect ruling L-430PKP (`20261219-architect-queue-2.md`). N3 (root handle) is not this round's.

## Verdict lines

- verdict: blocker -- 1 blocking finding (U1: the branch's `universality.py` is red, so CI cannot go green; the round adds 2 of its 45 hits). failure_class: spec (the card asked for the real model ids "verbatim" in a name-scanned root and gave no door in the owns). The fix diff's own items are fit. U1 is a test-data rename with no product code, so it needs no Architect read (COORDINATOR second-reject exception: read the fixes).
- N1 (empty correction path): fit -- `withCorrection` returns `Loaded{Rates: list}` for `""`. Control: `Load(list,"")` gives rates=3, no Why, no notes. A non-empty absent path is unchanged (rates=3, no note). A folder path keeps its note. The dead check is replaced by `l.Why != "" || len(l.Notes) != 0 || len(l.Rates) != 1`, and mutant M1 is killed by it.
- N2 (a) tier edge: fit -- the row expects money `{}` and `[in unknown, prompt tier unknown]`. The hand trace matches the live code. Mutant M2 (`>=` -> `>`) is killed with USD 0.0015, which equals the hand figure 1000*0.5/1e6 + 100000*0.01/1e6.
- N2 (b) write side of the guard: fit -- the row expects money `{}` and `[cache_write_1h unknown, prompt tier unknown]`. Mutant M3 (write side disabled) is killed with USD 0.000725, which equals the hand figure 1000*0.1/1e6 + 5000*0.125/1e6.
- unknown never zero: fit -- an absent `in`, `out`, 5m or 1h write is named in every control below. Without a total, no absent prompt kind gives money under a tier. Over the tier edge, the known part is priced at the over-tier rate and the gap is named.
- tests (Q5): fit -- 2 rows added to the existing one-world table, plus one edge assertion rewritten in place. No new file and no duplicate: (a) is the edge twin of the `cache_read 60000` row, not a copy of it. Each new row kills its mutant. The builder's red-before figures (0.0015, 0.000725) are reproduced by the probe.
- empirics: fit -- 9 Price/Sum controls and 5 Load controls (Trail), each equal to the hand figure.
- DUPLICATION AND CONSISTENCY: none found -- the diff adds 3 lines of product code and reuses `Loaded`. `grep -rn "dashboard\.Load(" --include=*.go` gives 0 callers outside the package. Positive control: the same grep finds the 2 calls in my scratch program.
- CODE QUALITY: fit -- no new function. The `withCorrection` guard is one level deep and its comment says why (`"."` would be opened).
- architecture: fit -- AR-27 (absent kind -> unknown) is walked over in/out/5m/1h, with and without a total. No new reader, writer or form.
- VARIETY: fit -- every unknown is named. Nothing blocks a stage, and no silent default is added. The `""` branch is a stated meaning ("no correction file") from the ruling, not a default.
- one road: fit -- rates still come only from the list and the correction rows. No name branch: `grep -in claude` over price.go and price_test.go gives 0 hits. Positive control: the same grep over price_cases.json gives 45 lines.
- factory node: fit -- unchanged by this round.
- seams: fit -- additive, inside owns. Nothing reordered.
- similar / friction: `similar:` (0 outside callers) is verified above. There is no `friction:` line, which is not a finding for 7 lines.
- ratchet rows: none added or raised.
- probe: 3 mutant runs, 3 killed, 0 survived, 0 invalid. Restored: status empty, price.go sha256 4da1a55d... before and after.
- class completeness: surface 1 = path string -> correction file. Walked: `""` (fixed), `" "` (absent, list alone, no note), a folder (note kept), an absent file (no note), and the list path `""` (work list W1). Surface 2 = presence of a prompt kind -> tier guard. Walked: `in` absent at edge-1, the edge and edge+1; `out` absent (not a prompt kind, so the tier is known); 5m absent and 1h absent without a total; one write absent with a total; both writes absent with a total (range).

## Findings

**U1 (blocking merge, fix before merge: test data) -- `universality.py` is red on the branch, and the right fix is test data without the word.** `python3.12 -B forge/tools/universality.py` exits 1 here with 45 `new:` lines, all `price_cases.json::claude` (harness kind). Lines 28-29 of this round add two of them. On main it exits 0. Failure: CI's universality job is red, so the branch cannot merge.

Fix route: rename the model ids in `factory/tools/dashboard/testdata/price_cases.json` to neutral ids, keeping the rates and every expected figure. For example: `claude-opus-5-5` -> `big-m`, `claude-haiku-5-5` -> `small-m` (and the bucket id `small-m>100000`), `claude-sonnet-5-5` -> `mid-m`, `claude-mystery-1` -> `mystery-m`. Rewrite the three `source` strings neutrally, for example "copy of the measure/rates.yaml row, read 2026-12-01". Then the scan exits 0. I do not recommend an allow row, for these reasons:

1. An allow row is the door for a name that is present by design. The existing rows show this: the CLAUDE.md rule in pages_check, and the golden of the shipped claude-code host row. Here the word carries nothing the test checks. price.go and measure/tools/price.py have no name logic: `grep -in claude` gives 0 hits in each. Positive control: `grep -c "claude-" measure/rates.yaml` gives 6.
2. Neutral ids prove the one road: any model reaches the same bucket, pick and compute. The file already uses neutral ids (`tier-m`, `dated-m`, `x-no1h`).
3. The fix stays inside this node's owns. `forge/universality-names.json` is held by t-10571LOQ.

Cost, which is the Lead's call: the card's "1b N3 cases verbatim (Opus 5.5 ...)" asked for the real ids. The figures stay verbatim and only the labels change. N7b's Python test reads this file and must not key on ids; no reader does today, because `grep -rn price_cases` finds only spec and review prose.

## Seam and class notes

- The `""` meaning ("no correction file") is now part of Load's contract. N4, Load's only future caller, may pass `""` when it has no correction file. The root-handle form (old N3) will replace path strings and must keep that meaning: no file means the list alone, with no note.

## Spot-checks

- Hand-back "N1: branch disabled -> fails at :139 with note `... .: expected a regular file`": reproduced by M1.
- Hand-back "`_ = n` kept": not in the diff. `grep -n "_ = n"` matches only price.go:105 `_ = new(...)`, and `fill` is unchanged.
- Commit b722ce6d message: 0 Cyrillic characters (python count). gofmt prints nothing and go vet is ok.

## Trail

- Read: both briefs and the hand-back; re-review t-10576LOQ in full; ruling L-430PKP; the diff in full; price.go `readRegular`/`Load`/`withCorrection` (155-207) and `Price`/`fill`/`cacheSplit`/`Sum` (279-395); price_test.go TestLoadEdges; price_cases.json list rows 1-4 and rows 27-29; universality.py docstring; forge/universality-names.json `allow` (rows naming claude: 4); draft-b N3/N7b lines.
- Control run: `git status --porcelain` printed nothing. `go test -count=1 ./tools/dashboard/` gave `ok factory/tools/dashboard 0.018s`.
- Controls: scratchpad/t-10581-1 (module `ctl`, `replace factory => /home/user/wt/t-10572LOQ/factory`, so the live code runs). The list is the 3 list rows of price_cases.json, at 2026-12-10, Haiku unless named. Format: input -> live output (hand figure):
  - `Load(list,"")` -> rates=3 why="" notes=[]
  - `Load(list,absent)` -> rates=3, no note
  - `Load(list,<folder>)` -> rates=3, note `correction unreadable ... expected a regular file`
  - `Load(list," ")` -> rates=3, no note
  - `Load("","")` -> rates=0, why `no rate list: .: expected a regular file`
  - in?, cr 100000 -> `{}` [in unknown, prompt tier unknown]
  - in?, cr 99999 -> `{}` [in unknown, prompt tier unknown]
  - in?, cr 100001 -> 0.0075001 [in unknown] (over-tier: 1000*2.5/1e6 + 100001*0.05/1e6 = 0.00750005)
  - all known, prompt 100000 -> 0.0015 [] (base tier)
  - out?, prompt 6000 -> 0.000725 [out unknown]
  - 1h?, no total -> `{}` [cache_write_1h unknown, prompt tier unknown]
  - 1h?, total 5000 -> 0.000725 [] (1h = rest 0)
  - 5m?, no total -> `{}` [cache_write unknown, prompt tier unknown]
  - both writes absent, total 5000 -> 0.000725..0.0011 [] (all 5m vs 0.0001 + 5000*0.2/1e6)
- Probes, each `python3 -B forge/tools/mutate_once.py --root /home/user/wt/t-10572LOQ --target factory/tools/dashboard/price.go --package tools/dashboard --test <T>`:
  - M1 `if path == "" { // no correction` -> `if false { // no correction`, T=TestLoadEdges: `outcome: killed` (`price_test.go:139: list alone: ... Notes:[correction unreadable, the list alone: .: expected a regular file]`)
  - M2 `x.PromptOver >= prompt` -> `x.PromptOver > prompt`, T=TestPriceCases: `outcome: killed` (`unknown in, known prompt EQUAL to the tier edge: no tier guessed: got map[USD:[0.0015 0.0015]] [in unknown]`)
  - M3 `open || len(why) > n` -> `open || len(why) < n`, T=TestPriceCases: `outcome: killed` (`write unknown, no total, under a tier: no tier guessed: got map[USD:[0.000725 0.000725]] [cache_write_1h unknown]`)
  - After the probes: status empty, sha256 4da1a55d08b1f171... equal to the value before the probes.
- Universality: worktree `exit 1`, 45 `new:` lines, all `price_cases.json::claude`. /home/user/Forge2-for-QAFactory (main) `exit 0`.
- Final run: `go test -count=1 ./tools/dashboard/` gave `ok factory/tools/dashboard 0.015s`.
- CI: the branch is not pushed, so there is no run to read.

work list: W1 (non-blocking, outside the fix diff, node N4 owns Load's caller and the root-handle form): `Load("", x)` gives `no rate list: .: expected a regular file`, which is the right direction (no money) but tells a person about a folder `.`. With the root-handle form, an empty list path should read `no rate list: absent`. Carrier: the control line above. U1 is also on the work list as the Lead's routing choice: a rename in this node's owns (recommended) or an allow row through t-10571LOQ.
