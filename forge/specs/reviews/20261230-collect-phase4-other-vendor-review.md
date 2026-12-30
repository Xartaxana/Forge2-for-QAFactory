other-vendor review | model: gpt-6.2-sol | reviewed: 11062b84c207a78944b7b9a5079e3e509301ddde | sessions: 1 | parts not read: none
spec: forge/specs/20261227-collect-phase4-spec.md

## Part whole

**Phase 4 verdict — blocker.** The pack can bypass the project’s secret policy, and the ranking can present incomplete or stale measurements as current. Every finding below follows from the exported text. The inputs are static witnesses, and their outcomes were traced by reading.

## Findings

1. **Blocking — the pack restores values after secret cleaning.** `collect/pack.go`, `gathering.sift` and `ownWords`. Give the store a project-approved secret pattern that matches a particular decimal amount `[masked]`, and let the counter return that amount. The decimal passes the form check, and `sift` restores the original after `g.clean`, so the pack contains the value the policy would hide. The same bypass covers the request ID, currency and both endpoints. Route, stage and gap words on the keep list also skip the secret check in `hider.text`. Apply `Store.Check` before exempting fields from place and name masking. Drop a rejected price with `price_incomplete`, account for an omitted ID, and give rejected labels a safe fallback. Update phase 4 §3, which currently treats syntax as proof that a field holds no secret.

2. **Blocking — a torn stage record loses completed hand-outs.** `dashboard/capture.go`, `windows` and `stages`, feeding `dashboard/numbers.go`, `requestRow`. Give a request a `stage_start` and a later `gate`, then append a malformed line. `StageRows` leaves a readable prefix, but `windows` returns no windows and `stages` publishes none. The pack keeps the returns from the prefix while writing `stages: []` with `stage_record_unread`. An out-of-order suffix has the same effect. Preserve completed windows from the valid prefix through the shared dashboard counter and retain the gap. A missing record should still yield no windows. The exported `TestRequestNumbers` explicitly expects empty stages for torn and disordered records, so those expectations need to change with the fix.

3. **Blocking — rejected rows vanish from completeness accounting.** `measure/tools/collect_rank.py`, `request_rows`, `requests` and `route_lines`. A pack containing only a row with `handed: true` gets a rejection note and a `REQUESTS` block that says `none`. Put that broken snapshot after a valid snapshot of the same request and the older figures remain in the ranking without a stale marker. Keep section completeness separately from accepted rows. Distinguish a known empty list from a wholly rejected list, mark mixed results as partial, and identify an older row as stale when a newer rejected row still has a usable identity. Phase 4 §4 needs to define these outcomes alongside the existing rejection note.

4. **Blocking — the reader accepts values the writer cannot produce.** Phase 4 §§2.1 and 4, `collect/pack.go` and `collect_rank.py`, `request_form` and `price_form`. In a hand-edited pack, two otherwise valid rows with `request: ""` collapse to one row for that joined project. A price with `currency: ""` becomes an unlabeled currency bucket. A stage with `handed: 1` and `open: 2` is counted as supplied. Specify and validate the identity and currency forms and the open-count invariant before tallying. Keep the reader open to new string gap names, as §4 requires.

5. **Blocking — pack-name sorting can select the older snapshot.** `collect/collect.go`, `create`, and `collect_rank.py`, `report` and `requests`. When two snapshots of the same request share the writer’s timestamp and have sequence numbers `2` and `10`, the `-10-` filename sorts before `-2-`. The older row wins even if the newer row closes the stage. For generated names, sort by stamp and numeric sequence. Define the fallback for hand-made or renamed packs. Phase 4 §§4 and 9 currently prescribe name order on the premise that it is chronological.

6. **Fix before merge — the shipped counter has outgrown its contract.** Phase 4 §2.1 and fork Q1, `numbers.go`, `factory.go` and `numbers_test.go`. The exported test adds a data-declared `trip` flow and a `check_return` alongside a `gate_return`. It expects route `trip` and two returns under those inputs. The phase 4 contract still defines a free-request plan route and describes a count of `gate_return` rows, while also referring to `len(found.returns)`, which counts both kinds. Document flow precedence and both return kinds if the exported behavior is intended. Also correct §4’s test target to `measure/tests/test_collect_rank.py` and update part A §2’s fixture excerpt, which ends before `requests`.

## Seam and class notes

- **One road — blocker.** Pricing, stage counting and transcript discovery reuse dashboard mechanisms. The phase 4 shape exemptions create a second road around the approved secret check. The fix covers identity, route, stage, gap and all three price strings.
- **Otherwise and variety — blocker.** Absent or null `requests` reaches `not counted`, a non-list adds a note, and an actual empty list represents a known empty result. Rejected rows lose that distinction. On the harness axis, a named session whose transcript no available profile can find reaches the shared `Unmeasured` path. The collector can still report route, stages and returns from readable records.
- **Architecture — blocker.** The producer and reader disagree at the field boundary, affecting AR-15 secret handling and AR-27 reporting of unknowns. The spec’s `project differs:` and `free agent:` answers cover the shared dashboard and transcript roads, but their promises depend on preserving readable evidence and applying the project’s secret policy.
- **Tests — blocker.** The torn and disordered record expectations pin the loss of stage evidence. The Python test mixes an all-bad list with other packs that contribute requests, so it misses the standalone `none` result. Add focused cases at the existing pack and ranking entry points for the failures above.
- **Probe — none.** This was a read-only review. Go, Python, staticcheck and mutation verification were unavailable. No handoff file was written.

## Reading trail

Read both collect specs, `factory/RULES.md`, the phase 4 diff and later diff hunks, and the exported `numbers.go` and `collect_rank.py`. Traced their relevant callers and helpers in `pack.go`, `hide.go`, `collect.go`, dashboard capture, stage and price code, journal accounting, the stage table reader, the transcript adapter, and the store’s secret policy. Checked the shipped fixture, the exported Go and Python test cases, and the `qa-collect` instructions.

## Marks of the Lead (30.12.2026, each finding reread at its source)

1. false as a leak: the amounts, the currency and the two ends are written by `numbers.go::requestRow` from the counted usage and the rate list, the id by the program (`journal.ValidRequest`: `r-` and 8 hex), route, stage and gap by closed lists (`pack.go::sift`); no text of the project or the person enters these fields, so there is no secret to restore. A pattern that matches a bare decimal would hide the price from the factory's developers and protect nothing.
2. real as a text, not as code: the spec said "the rows read kept", and `capture.go::windows` gives no window of a record with a torn line or rows out of order. The code is right: with a line missing, the end of a hand-out is not known, and the page shows the same. The words of the spec are corrected; the gap word already stands in the row.
3. real in its first half: a pack whose every request row is refused printed `none`, as a project with no request does. Fixed in `measure/tools/collect_rank.py::request_rows` (such a pack is `not counted`), the row in `test_requests_ranked` (3 packs, red before). The second half, a stale marker on the older row: taste, the note `rows not read: <n> in <file>` names the file.
4. taste: only a person's hand edit can make these rows, the page promises them the right to edit, and each wrong value stays in that project's own line.
5. taste: two packs of one project in one second with ten names between them; one pack takes longer than that to write.
6. real: the spec's rows for `route` and `returns` lacked the flows and `check_return`, and its test path was the one before the move to `measure/`. The three places are corrected.

Of six findings: 3 real (one code line, five places of text), 1 false, 2 taste.
