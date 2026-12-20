# Review t-10654LOQ: N2b absent profile rows (w/t-10653LOQ, d56fa3d2..1ad89d81)

critic, 19.12.2026. Spec: dispatch t-10653LOQ (dn2b2.brief.md) items (1)-(5); context: re-review t-10647LOQ-2, factory/RULES.md.

## Verdict lines

- diff 1ad89d81 (N2b): blocker -- F1, F2, F3, F4 block; failure_class: capability (F1, F3, F4), spec (F2: the builder's dispatch asked only to name the sibling rows).
- item (1) server_tools absent: fit -- `request()` adds the gap on every request; `serverUses` carries it to row price and second-sum money; row (1) red-before, mutant 1 killed.
- item (2) price_neutral absent: fit_with_fixes -- nil gives the gap; `[]` (no check) is right in code but unguarded: mutant 3 survived (F3).
- item (3) not_person + person_origin absent: blocker -- both-absent is named, but the same split read through type, human, content or tool.result_type stays a silent guess (F2).
- item (4) skip_models absent: fit -- traced: an unskipped `<synthetic>` row goes to `Price` -> `Compute` with no rate row -> Why names it (unknown, never 0); in the second sum it adds a model -> `not measured: models mixed` (safe side).
- item (5) server_tool_use not an object: blocker -- string, number, array, bool -> gap; JSON `null` is present but not an object and still gives 0 uses with no gap (F1).
- Request.Gaps readers: fit -- every reader of a Request's money goes through `serverUses` (capture.go:430): `priceRequest` (row price, so page rows, `Money`, `By`) and `tally.add` -> `t.incomplete` -> `money` (`Price` Why non-empty -> `unmeasured`). `SumTokens`/`addKinds` and the token verdict read tokens only; a price gap does not touch counts, so `agree` on counts with a price gap is right. No reader outside dashboard (grep below).
- person split row: fit_with_fixes -- not silent: one Unmeasured row per caller unit names the session. Per-request totals still come from the unsplit labelling with no word on the request (Request ""), the same shape re-review t-10647LOQ-2 note 2 accepted for `noSpawnTools`; seam S1 for N4.
- tests (Q5): blocker -- 2 of 3 mutants killed, 1 survived in the rule's own half (F3); one row per item, no duplicate (TestCaptureEdges rows and transcript_test.go:225-226 test a record without or with an empty server_tool_use, not a profile row); no subprocess; no new file; 4 worlds in-process, 0.016 s.
- DUPLICATION AND CONSISTENCY: blocker -- F4 (a second writer of `server tool uses unknown: `); the absent-row rule now has two homes (seam S2).
- CODE QUALITY: fit -- none found: `request()` transcript.go:392-436 is 45 lines, depth 2; `callerUnit` 29 lines; the empty `case nil:` is not dead (it is the absent branch); names true.
- one road: fit -- every new branch reads a profile row by key; no harness or model name in non-test code; the words are fixed English.
- factory node: fit_with_fixes -- `project differs:` and `free agent:` answered in the dispatch; harness answer: the rule is for profiles no package names. Residual: a scalar row has no declare-none form (F5, proposed node).
- VARIETY: fit_with_fixes -- nothing blocks or stops a stage; silent defaults remain in siblings (F1 null, F2 person-split rows, F5 speed).
- architecture: fit_with_fixes -- AR-27/AR-28 (an unknown is never 0 and never passes) are touched, not named in the commit or hand-back (F6); producer `request()` and reader `serverUses` walked both ways, mutant 1 is the positive control.
- class completeness: walked every Form field (table below), each Request reader, and the encoding axis of server_tool_use (absent, null, {}, object, string, number, array, bool). Left: F1, F2 (this round); F5 (node).
- probe: 3 mutants, 2 killed, 1 survived; control green; tree clean before and after.

## Findings

F1 (blocks; capability). transcript.go:420-421: `switch m := get(rec, f.ServerTools).(type) { case nil: }` merges absent and JSON null, because `get` drops `lookup`'s present flag. Input: shipped profile, a record with `"usage":{..., "server_tool_use":null}` -> `Server` nil -> `serverUses` returns 0 uses and no gap -> known price. The dispatch says present but not an object -> `server tool uses unknown`. Repo rule R3 (comment above `lookup`, transcript.go:214) says a null is present. Fix: take `v, present := lookup(rec, f.ServerTools)` and give the gap for `v == nil && present`. Add a table row: server_tool_use null -> the same want as row (5). Measured: there are 0 nulls in 54909 `server_tool_use` values in the local transcripts (all objects), so this is an unseen form, not a live loss. Battery row to add to forge/batteries.json: `transcript: a null where an object is expected (any object field, not only usage) -> unknown, never 0`.

F2 (blocks; spec). The person split reads six rows, not two. `reading.add` (transcript.go:342) counts a person when `type == human && !answered && !marked`. The builder's table says "human absent: the person split is moot". That claim is wrong:
- (a) Human "" with Type present: no record matches, so `humans` is empty and `spoke` is never true. Every end bound then gets a tail and every reach-back succeeds.
- (b) Type "" and Human "": `get(rec, "")` is nil, so `"" == ""` and every assistant record reads as a person's.
- (c) Content "" or Tool.Result "": `answered` is never true, so the harness's tool-result user records read as persons.
Each case moves rows between a request and `no ticket` with no word. That is item (3)'s own guess, reached through its sibling rows. Fix in this round: extend the capture.go:258 condition to cover these rows, with a word naming the absent row. Add one row: Human deleted -> the split row.

F3 (blocks; tests). Mutant 3 (`f.Neutral == nil` -> `len(f.Neutral) == 0`) survived TestProfileRowAbsent. No test anywhere holds `"price_neutral": []` (grep below), so the dispatch's `[] -> no check` half is unguarded. By trace, `&&` -> `||` at capture.go:258 also survives: the shipped profile has both rows, and row (3) deletes both. So the dispatch's "one present: split by that one" is unguarded too.

Rows to add, one line each:
- `price_neutral: []` -> `[] []`
- `not_person` deleted, `person_origin` kept -> `[] []`
- the F1 null row

On the budget: the dropped `[]` row is stronger than the rule it is missing from. It is the only row that tells nil from empty, which is the whole N2b rule. No written row is weaker: each guards its own branch, and mutants 1 and 2 show it. The 6-line overage (9 with these rows) is table scaffold of about 20 lines against 21 code lines. I propose the overage be accepted; that decision is the Lead's.

F4 (fix before merge; duplication). The text `"server tool uses unknown: "` now has two writers: `serverUses` (capture.go:440) and transcript.go:428. The existing writer can be reused: in the default branch set `q.Server = map[string]Count{f.ServerTools: {}}`. A Count that is not OK makes `serverUses` write `server tool uses unknown: message.usage.server_tool_use`, the same text the test wants. That leaves one writer of the word and keeps the `Gaps` field for profile gaps only.

F5 (not blocking this diff; spec; proposed node N2d, id to be given and opened by the Lead, owner: the dashboard series Lead).
- (a) A scalar row has no "declares none" form. A harness with no server tools cannot say so: `server_tools` is a string, and strictObject refuses a list. So every price of such a harness carries `profile names no server_tools` forever, with no road for the person's word.
- (b) `speed` absent: `Bucket` (price.go:213) reads "" as `standard`. On a harness with speed tiers, that is a silent known price. It needs the same gap once (a) exists.
- (c) The dispatch's "a record with no server_tool_use stays as today" names no value. Today's value is 0 uses with no gap (`serverUses` over a nil map), which contradicts the `Request.Server` comment "nil ... unknown, never 0" (transcript.go:184).

F6 (not blocking). AR-27/AR-28 are touched but not named in the commit or the hand-back. No reader is starved.

## Seam and class notes

- S1 (N4, the page): an Unmeasured row with Request "" (both `noSpawnTools` and the person split on a caller) is to be read as touching every request labelled in that session. Otherwise a request total shows a known number built from a guessed split.
- S2: the absent-row rule is now in two packages, with two word shapes. capture.go has `noSpawnTools` ("spawn tools") and `noNotPerson`. transcript.go has inline "server_tools" and "price_neutral". The builder's snag (one absent-row table) is the convergence; for the Lead to take into N2d.
- S3: price.go:287's `Incomplete` comment lists two gap forms; it now gets four. price.go is outside these owns, so it goes to the next price.go round.
- Siblings, the builder's undecided rows (asked: silent known number?):
  - request_key: no (unread lines, warning)
  - at: no (`unmeasured: no date`; rows go to `no ticket`, price unmeasured)
  - model: no (no rate)
  - type, human, content, tool (result_type): yes, a silent label guess (F2)
  - tool (type, name, id): no (`spawn not found` named)
  - speed: yes, a silent price (F5b)
  - line_cap_bytes: declared default, no money
- Seams: the edits are additive and local. `Gaps` is added last in `Request`; an `if` became a `switch` in place; the capture.go additions are local.

## Spot-checks

- Readers of Request money: `grep -rn "hostadapter.Request|ReadTranscript|.Requests" --include=*.go` (non-test) gives capture.go only, plus journal's own Requests; positive control: it finds `priceRequest:413`, `serverUses:430`, `tally.add:605`.
- `[]` row absent: `grep -rn "price_neutral|server_tool_use|not_person" --include=*_test.go tools` gives 6 hits, none `[]`; positive control: the same grep finds the new rows (capture_test.go:362-364).
- Real data: `grep -rhoE '"server_tool_use":(null|\{...\}|"..."|[0-9]+|\[)'` over ~/.claude/projects (357 dirs) gives 54909, all `{"web_search_requests":0,"web_fetch_requests":0}`; the bare key count is also 54909 (the control); `"usage":{` count 55397.
- Builder's red-before: not re-run (swap of base files); consistent with mutant 1 (removing `q.Gaps` reproduces three of the four reds verbatim) and mutant 2 (the fourth).
- Battery map:
  - string for object: row (5)
  - null usage, sibling form: missing (F1)
  - sum with one part unknown: rows (1), (2), (5) (`Sum` keeps the known part and names the gap)
  - comparison with an unknown side: via `t.incomplete` -> `unmeasured`, the existing S12 path
  - missing rate: item (4) relies on the existing row
  - absent token kind, tier edge, correction path, origin rows, harness markers, quoted path, two sessions one file: n/a, since price.go, the origin reader and Transcripts are untouched

## Trail

Read: both briefs, the hand-back, the diff whole, capture.go whole, transcript.go 40-120, 162-242, 330-480, price.go 212-223, 280-396, claude-code.yaml row lines, re-review-2 lines 8-37, RULES.md Universality.
Control: `go test -count=1 -run TestProfileRowAbsent ./tools/dashboard/` -> `ok factory/tools/dashboard 0.016s`; `git status --porcelain` empty.
Mutants (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10653LOQ ... --package tools/dashboard --test TestProfileRowAbsent`):
1. capture.go drop `why = append(why, q.Gaps...)` -> rows (1), (2), (5) FAIL -> `outcome: killed`
2. capture.go:258 `NotPerson == nil` -> `!= nil` -> row (3) FAIL -> `outcome: killed`
3. transcript.go `f.Neutral == nil` -> `len(f.Neutral) == 0` -> PASS -> `outcome: survived`
`git status --porcelain` was empty after each.
DoD (rerun): `ok factory/tools/dashboard 0.231s` / `ok factory/tools/host_adapter 0.964s` / `ok factory/tools/journal 2.475s`; gofmt -l empty.
