# t-10301PGG -- re-review of fix round 3 of the piece 2 integration (t-10297PGG attempt 3)

Tree /home/user/wt/review-p2, `git diff d4da9758 73a4bda4` (7 files, factory/ only; one commit df931474 and its merge). This answers forge/specs/reviews/20261215-pr101-piece2-integration-rereview.md (G1 to G7). G2, G5 and G6 are read against the Lead's rulings in the p2I1g.head edges.

## Verdict lines

- tier: fit -- the escalation is recorded as journal event `escalated` (2026-12-15T02:34:57Z, "two rejects at the sonnet builder tier ... fix round 3 runs on the Lead's model (opus)"). df931474 carries the Opus 5.5 trailer. The diff stays inside the dispatch's owns (host_adapter, journal, knowledge, pages_check) and touches no mechanism path. It adds no door beyond what each G names, except the snag, which is reported and not built (H1).
- G1: fit -- fixed: knowledge_test.go::TestScopedValues, the place-outside loop. The builder's claim holds: the previous verdict's G1 pointed at knowledge_test.go:208, and that line is in TestScopedValues (func at :185, base and head), not TestDoorTexts. The previous verdict misnamed the function. Traced: under the old probe-1 mutant, `docs_place ../external` reaches notTaken, gets the general text and fails the new Contains check.
- G2: fit -- fixed: knowledge/cli.go::notTaken, called by ::runSet. The texts match the Lead's words. Witness: `linter.x` gives `linter takes no field: set linter --value <value>` and `accept_target md:../x` gives `the place after md: must be a folder inside the project: set accept_target --value md:<folder>`. The general text stays for `commands.bogus`. Probe 1 killed. Builder claim "<value> is a literal placeholder because a value may be a secret": this is the safe reading. runGet redacts values (cli.go::runGet, s.Redact), and no refusal in runSet echoes a value. It also matches the Lead's text.
- snag (docs_place/evidence_place with a local path through a file): fit_with_fixes -- confirmed, finding H1 (non-blocking, fix in this round). The `set one of them` half is a dead door. The note half is a live move that no reader of the key sees.
- G3: fit -- fixed: host_adapter/adapter.go::profileArg reuses ::receiptProfile for an id read from the receipt. An explicit `--profile` id stays raw. Witness and probe 2 below. Builder claim "the witness used a receipt naming gone-profile because removing a yaml changes the digest": this is an equivalent input. selected() checks only validID, and `gone-profile` passes it. load then returns notShipped, the same branch a removed yaml takes. My scratch witness reproduces it.
- G4: fit -- fixed: adapter.go::envProfile, read by ::Session and ::sameHost. `os.Getenv("FACTORY_HOST_PROFILE")` 2->1 and validID.MatchString 8->7 (:57, :114, :162, :187, :284, :356, :404). Traced both callers: empty gives nil/none, invalid gives errBadSessionProfile, equal gives nil, different gives the probe door. Probe 3 killed.
- G5: fit -- fixed: the three F8 Run calls and the F6 loop are gone. `git diff --numstat 6edd3c1a 73a4bda4 -- factory` gives test +120 vs code +159, within the rule. The builder's figure is H4.
- G6: fit_with_fixes -- fixed: pages_check.go::Run sets `pageChecker{out: errs}`, and TestWriteValidationAndWarning reads errs and asserts stdout `pages check: ok\n`. Witness for a failing run with a warning page: `code 1 stdout "" stderr "warning: page one: missing section: Examples\nerror: page one generated How checked is stale; ..."`. The field name is H2 (fix before merge).
- G7: fit -- fixed: the df931474 message names AR-9, AR-3, AR-15 and the script-output contract for this round and the earlier ones. It contains 0 Cyrillic characters (python count over the message).
- tests (Q5): fit_with_fixes -- 3 probes, 3 killed. There is one row per fix: G1 loop, G2 two rows plus door controls, G3 two map entries, G6 the row rewritten. G4 is a refactor with existing rows (probe 3). One duplicate row: H3. File budget: no new file. Deleted rows: F8's Run calls are covered because one parser serves Run and CheckArgs (the Lead's ruling G5). The F6 loop's behaviour holds because Usage is built from `shapes` (the Lead's ruling).
- one road (Q12): fit -- notTaken branches only on `row.Fields`, `row.PlacePrefix` and `key != row.Key`, which are data columns of knowledge-keys.yaml read by key. envProfile and profileArg have no host or project name. H1's fix branches on `row.Source`, also a column.
- factory node: fit -- no form a project holds changes. The diff changes refusal texts, a stream, and one helper.
- DUPLICATION AND CONSISTENCY: fit -- the diff removes one duplicate (G4) and reuses receiptProfile instead of repeating the notShipped wrap (G3). Grep of `folder inside the project|takes no field` over factory/*.go: 2 hits, both in notTaken. Positive control: `inside the project` gives 2, paths.go:41 and cli.go:226. Grep of `os.Getenv("FACTORY_HOST_PROFILE")`: 1 hit, adapter.go:186. The refusal builder (local.Usage) does not apply, since these are state refusals. Tokenizer and path resolver are untouched.
- CODE QUALITY: fit_with_fixes -- notTaken is 12 lines, envProfile 7, Session 7, sameHost 7, profileArg 16. Nesting is at most 1. There is no dead branch. One lying name: H2. In profileArg, `_, err = receiptProfile` discards the hash. The caller (register, probe) loads the profile a second time. I judge this not a finding: the call exists for its refusal, the dispatch's G3 edge puts the load in profileArg, and both loads return the same errors.
- architecture: fit -- touched: AR-9 (G2 and G3 doors), the RULES "Contracts between code and roles" script-output line (G6), and AR-3 (the person-only text, unchanged and pinned by G1). All are named in df931474. Twins: the producers of pages_check warnings now write to errs. No reader parses the stdout warnings: git grep `warning: page|missing section` outside pages_check finds only docs and specs. Spec part2b K3 requires "a warning line ..., exit 0" and names no stream. The CI `pages` job reads the exit status. No reader is starved.
- VARIETY: fit -- an unknown source cannot reach notTaken (keyRule.valid admits three values). An unshipped receipt id now gets the probe door instead of a bare list door.
- stream contract: fit -- on a failing run stdout is empty (G6 witness), and on success it holds only `pages check: ok`.
- ratchets: none touched (no forge/ or baseline file). CI 49448853319 on 73a4bda4: go-windows, go-crap, go-cognitive, go-dead and go-clone are success; the whole run completed with conclusion success.
- class completeness: I walked every refusal path to notTaken (four reaches, see Seam). Exactly one more reaches the general text with `fields: none`: H1. Every load of a receipt id (receiptProfile callers :293 Checked, :359 state, :451 profileArg; load at :333 probe and :465 register come after profileArg; :205 is the env id; :422 is list over shipped ids) has the door. Every write in pages_check.go goes to errs (:93, :97, :107, :139, :293) except :142 `pages check: ok`.
- overall: fit_with_fixes -- 0 blocking findings. H1 to H4 are below. H1 is failure_class spec: the G2 ruling covered field misses, not a place miss.

## Findings

H1 (non-blocking, fix in this round; RULES Refusals and doors: "the door a refusal names is one the refused party can use"; AR-9; failure_class spec). The builder's snag is confirmed. knowledge/cli.go::notTaken :227 is reached for a person_outside_roots key under its own name when the value passes localPlace but fails projectPlace (a part is a file or a link). It falls to the general text. Witness (scratch copy, a file `afile` in the project):
- `set docs_place --value afile/sub` and `set evidence_place --value afile` give `docs_place is not a field or value that docs_place takes (fields: none); set one of them, or knowledge add it as a note`.

`set one of them` names nothing, so that half is a dead door. `knowledge add` stores a note that no reader of docs_place reads. It is the only remaining reach of `fields: none`. Every other route has its own text, by my enumeration of permits (keys.go:128-148) against the yaml rows. Smallest fix (the Lead rules the words): one case before the general return, `case row.Source == "person_outside_roots": return fmt.Errorf("%s must be a folder inside the project: set %s --value <folder>", row.Key, row.Key)`. This adds +2 code lines. Add one TestDoorTexts row: write a file into s.Project, then `{"docs_place", "<file>", "must be a folder inside the project"}`, for +2 test lines. Volume stays within the rule.

H2 (fix before merge, not blocking; CODE QUALITY, lying name). pages_check.go:130 `pageChecker{..., out: errs, ...}`, with the field at :221 and its use at :293. In Run's own signature `out` is stdout (:90). The same file now names the stderr writer `out`. If the checker ever writes an answer line to `c.out`, that line goes to stderr unseen. Smallest fix: rename the field to `warn` (3 sites).

H3 (fix before merge, not blocking; Q5 duplicate row). knowledge_test.go:519 `{"accept_target", "md:docs", ""}` duplicates TestPlacePrefixRow knowledge_test.go:397 (`"md:docs": true`, same command and source). The `md:<folder>` door is also opened at :215 (`md:qa/cases`). Cut the :519 entry. Keep `{"linter", "x", ""}`, because it is the only row that opens the `set linter --value` door.

H4 (non-blocking; claim not reproduced). The builder reported "volume ce7fda41..HEAD test +120 code +157". Counts:
- ce7fda41..73a4bda4 gives test +141, code +164.
- 6edd3c1a..73a4bda4 gives +120 vs +159.
- 6edd3c1a..df931474 gives +120 vs +161.

+157 matches 6edd3c1a..HEAD less secret_rows/decode.go (+2, the sibling node's file). The base label is wrong and the file filter was not stated. The rule holds by every count. Fix: the acceptance record quotes `6edd3c1a..73a4bda4 test +120 code +159`.

## Seam and class notes

- notTaken has four reaches. They are field miss with no fields (case 1), prefix value refused (case 2), field miss with fields (general text, live door), and person_outside_roots local non-folder (H1). For case order, `accept_target.x --value md:docs` gives `accept_target takes no field ...`, so the field is named before the place. This is correct.
- profileArg now runs load twice for a receipt id (see CODE QUALITY). If load ever gains a side effect, that becomes a seam. Today it is pure (read, decode, hash).
- The errBadSessionProfile comment (adapter.go:168) still says "read by Session and Checked". This is still true through envProfile and sameHost.

## Spot-checks

- "G1 rows live in TestScopedValues": holds (see G1).
- "G2 prints <value> as a literal placeholder": holds (see G2).
- "G3 witness used gone-profile": equivalent input. My witness: `register --print` and `probe` give `profile gone-profile is not shipped; factory host_adapter list names the shipped ones; run factory host_adapter probe --profile <id>`. `probe --profile gone-profile` and `register --print --profile gone-profile` keep the raw text with no probe door, as the edge requires. probe_state gives the same door.
- "go test ./... ok, GOOS=windows vet ok": I reran test for knowledge, host_adapter, pages_check and journal, all ok, and windows vet for the four, ok. I did not rerun go_checks or ci.py rows, which are CI's. CI go-windows passed.
- "go-crap 0 with 2004/2219": not rerun. CI go-crap is success.
- Commit claim "G1 pins ... keep the person-only text and its default": the row asserts only the person-only sentence. The default clause comes from the same fmt line, pinned by the work_root row in TestDoorTexts. Not a finding.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/review-p2; `git status --porcelain` empty before and after each; the runner's control passed each time)

1. cli.go notTaken `case key != row.Key && len(row.Fields) == 0:` -> `case len(row.Fields) == 0:`, TestDoorTexts: outcome killed (`set accept_target: accept_target takes no field: set accept_target --value <value>`).
2. adapter.go profileArg `if _, err = receiptProfile(s, id); err != nil {` -> `if _, _, err = load(s, id); err != nil {`, TestReceiptDoorsF3F4: outcome killed (`register: profile fixture-one is not shipped; factory host_adapter list names the shipped ones`, the same for probe).
3. adapter.go envProfile `if id != "" && !validID.MatchString(id) {` -> `if false {`, TestReceiptDoorsF3F4: outcome killed (`checked: probe profile differs from the selected host; ...`).

## Trail

Read:
- the previous verdict (rereview.md)
- p2I1g.head and the start of p2I1g.txt (dispatch only; the builder's hand-back was not in my given, and its claims come from the edges)
- factory/RULES.md: Refusals and doors, Contracts, headings
- the whole diff and the df931474 and 413e845d messages
- adapter.go:100-135, 150-200, 270-320, 325-372, 430-540
- cli.go:150-262
- keys.go:94-148
- knowledge-keys.yaml (all rows)
- pages_check.go:85-150, 210-300
- pages_check_test.go:178-222
- knowledge_test.go:185-215, 390-405, 507-525
- adapter_test.go:20-35, 523-560
- spec part2b K3
- COORDINATOR skip and tier lines
- journal b7dfdfe3 events 176-196 for t-10297PGG and t-10301PGG

Runs (GOTOOLCHAIN=go1.26.12):
- `go -C factory test -count=1` for tools/knowledge, host_adapter, pages_check and journal: all `ok`.
- `GOOS=windows go -C factory vet` for the four: ok.
- numstat counts as in H4.
- Scratch copy /tmp/claude-0/s/994208489731/scratchpad/t-10301PGG-1/factory (git archive HEAD) with zz_witness tests in knowledge (H1, G2), host_adapter (G3) and pages_check (G6). Outputs are quoted above.
- Greps as in DUPLICATION and architecture.
- `gh run list --branch w/review-p2`; `gh run view 49448853319 --json jobs`. At the last read (after the verdict was written) the run was completed, conclusion success, go-windows included.
- Three mutate_once probes, above.
