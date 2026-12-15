# t-10300PGG -- re-review of the piece 2 integration fix round (P1 t-10297PGG, P2 t-10298PGG)

Tree /home/user/wt/review-p2, `git diff 6edd3c1a d4da9758` (11 files, factory/ only). It answers forge/specs/reviews/20261215-pr101-piece2-integration-review.md. N1 was dropped by the Lead. F5, F6 and S-a are read against the Lead's rulings in the p2I1f.head edges.

## Verdict lines

- F1: fit_with_fixes -- fixed at knowledge/cli.go::runSet (Source branch) and ::fieldList. The witness gives the new text for commands.bogus, and `commands.build` is accepted. The person_outside_roots half has no pin (G1, probe 1 survived), and the text for a key with no fields names a door that does not exist (G2).
- F2: fit -- fixed at host_adapter/adapter.go::probe and ::withProbeDoor (`move string`, 13 callers). TestDoorsAndActs asserts the door occurs exactly once.
- F3: fit -- fixed at adapter.go::errBadSessionProfile, read by ::Session and ::sameHost. ::Checked refuses before the comparison. TestReceiptDoorsF3F4 has the `../x` row and the `fixture-two` control. G4 is a duplication note on sameHost.
- F4: fit_with_fixes -- fixed for ::Checked and ::state via ::receiptProfile (probe 3 killed). The same class is left open in ::profileArg (register --print, and probe with no --profile): G3.
- F5: fit -- fixed at install/install.go::parse, as the Lead ruled. The binary gives `rc=2 out=0 use each option once; use factory install ...` for `--project a --project b --trust-sha256 <64 a>` and for `--digest --digest`. The one-`--project` row is accepted (probe 2 killed).
- F6: fit -- fixed at knowledge/cli.go::shapes (form and only columns), ::usageOf and ::Usage (now a var). `list [--all]` is a row of the table. The test is in TestCheckArgs (but see G5).
- F7: fit -- fixed at secret_rows/decode.go::percentRef comment. The reason given is now true, and the pin row `first digit 7 is an escape` exists at secret_rows_test.go.
- F8: fit_with_fixes -- fixed in TestCheckArgs of journal, knowledge and host_adapter. These are the weakest rows, so they are the first to cut under G5.
- F9: fit -- fixed at adapter_test.go::TestDoorsAndActs/list, which skips on Windows with the reason. CI 49446697094 on d4da9758: go-windows conclusion success.
- R1: fit -- fixed at journal_test.go::TestTicketNamesAndRefileEdges/ambiguous ticket, with ::foldsCase as a measured probe (Ab made, aB stat'ed). go-windows success.
- S-a: fit_with_fixes -- fixed at pages_check.go::Run(root, write, out, errs) and cmd/factory/main.go::checkPages(stderr). Run has one caller (grep). The binary on an unreadable index gives `rc=1 out=0`. On a failing run, warnings stay on stdout: G6.
- tests (Q5): fit_with_fixes -- probe 1 survived (G1); probes 2 and 3 killed. The branch is over the volume rule (G5). No duplicate rows were found.
- one road (Q12): fit -- the only new branch is on `row.Source`, a column of data/knowledge-keys.yaml read by key. No language, project or host name gets a branch.
- factory node: fit -- `project differs:` and `free agent:` stand in the node spec. The fix changes no form a project holds: refusal texts, a usage line and a stream, all package-internal.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- G4 (sameHost repeats Session's read and check of the variable). The install repeat text reuses journal's `use each option once` (count 1->2) through local.Usage, the one refusal builder. The detection differs by design (flag package), and N1 was dropped. Tokenizer and path resolver: untouched. localPlace is reused, not copied.
- CODE QUALITY: fit -- parse 36 lines (install.go:44-79), runSet 35, Checked 34, pages Run 57, all new helpers under 13 lines, nesting at most 2. No dead branch and no unread result. CI go-crap, go-cognitive, go-dead and go-clone are success.
- architecture: fit_with_fixes -- G7: the commits name no AR-n. The diff touches AR-9 (doors F1-F4), AR-3 (the personOnly default text), AR-15 (F7) and the RULES script-output contract (S-a). The producer/reader pairs are walked (withProbeDoor callers 13; pages_check.Run callers 1). No reader is starved.
- VARIETY: fit -- an unknown `source_must_be` cannot reach runSet, because keyRule.valid admits only the three values. An invalid FACTORY_HOST_PROFILE gets a named refusal with a working door.
- stream contract: fit_with_fixes -- every refusal checked had 0 stdout bytes (install x2, pages_check). G6 is the warning case.
- ratchets: none touched -- the diff has no forge/ or baseline file.
- class completeness: walked every permits-failure text in knowledge (personOnly and the new text), every withProbeDoor caller and probe-door literal (grep: 1 literal, inside withProbeDoor), every load() caller of a receipt-selected id (Checked, state, profileArg), every caller of pages_check.Run (1) and every `error:` write in pages_check.go. Leftovers: G3 (adapter.go::profileArg) and G6 (pages_check.go:292).
- overall: fit_with_fixes -- 0 blocking findings. G1 to G7 are listed below with their fixes. G2, G5 and G6 are failure_class spec: the Lead's text, rows or ruling.

## Findings

G1 (non-blocking, fix in this round; Q5; probe 1). knowledge_test.go:208. This half of the F1 edge is unpinned: person_outside_roots with a non-local place keeps personOnly. When `|| row.Source == "person_outside_roots" && !localPlace(e.Text)` is dropped, TestDoorTexts stays green. No other test in the package asserts runSet's personOnly text except work_root (:510; the :448 check is the history path). The loop at :208 only checks `err == nil`. Witness: `set docs_place --value ../x` gives `docs_place is set only by the person's authenticated answer ...`. With the mutant it would give the "not a field" text. Smallest fix: in the :208 loop, assert that the docs_place and evidence_place rows contain `is set only by the person's authenticated answer`. That costs 1-2 lines.

G2 (non-blocking; AR-9; failure_class spec, the edge's text). cli.go:240 with fieldList. For a key with no observed fields, the text says `(fields: none); set one of them`, which is a door that does not exist. Witness:
- `set linter.x` gives `linter.x is not a field or value that linter takes (fields: none); set one of them, or knowledge add it as a note`. The working move, `set linter --value x`, is accepted but not named.
- `set accept_target --value md:../x` gives the same form. The move that works is a place inside the project (`md:docs` is accepted), and the text does not name it.
- `docs_place.x` gives the same form.
`knowledge add` remains a move, so the door is not dead, but it stores a note no reader of the key sees. The builder's claim "(fields: none)" holds. Smallest fix (the Lead rules the words):
- No fields: `<key> takes no field: set <key> --value <value>`.
- A PlacePrefix value: `the place after <prefix> must be a folder inside the project`.

G3 (non-blocking; F4 class leftover; AR-9). adapter.go::profileArg (:436-447). `register --print` and `probe` with no `--profile` read the receipt's id and pass it to load raw. Scratch witness, with the receipt naming fixture-one and its yaml removed:
- `register --print` gives `profile fixture-one is not shipped; factory host_adapter list names the shipped ones`, with no act after it.
- The same input under Checked gives `...; run factory host_adapter probe --profile <id>`.
The F4 ruling "probe stays" covers an explicit id. It does not cover an id read from the receipt. Smallest fix: in profileArg, when the id comes from `selected`, wrap a notShipped error from load with withProbeDoor (one site covers both commands). Add one row.

G4 (non-blocking, fix in this round; DUPLICATION). adapter.go:259-265 ::sameHost repeats ::Session :185-191: the same `os.Getenv("FACTORY_HOST_PROFILE")`, the empty-means-none rule and the validID refusal. validID.MatchString in adapter.go goes 7->8 (git grep base and head). The F3 edge asked for one var, and this is now two functions holding one rule. Smallest fix: `func envProfile() (string, error)` returning `""`/errBadSessionProfile/id, read by Session and sameHost.

G5 (non-blocking; volume; failure_class spec, the edges asked for these rows). `git diff --numstat 6edd3c1a d4da9758` counts test +134 against code +121, which is over by 13. I could not reproduce the builder's figure of 132 vs 113 since ce7fda41: ce7fda41..78790627 gives 155 vs 126. The branch is over by either count. I agree with the builder's cut candidates, weakest first:
1. The three F8 Run calls in TestCheckArgs (journal_test.go, knowledge_test.go, adapter_test.go; about 12 lines). They are equivalent today, because Run and CheckArgs call one parser. The knowledge row `{"add","--text","-"}` under Run also reads the process stdin. I measured that `go test` hands it an empty stdin: an open pipe did not hang.
2. The F6 loop in knowledge TestCheckArgs (5 lines). Usage is built from the same map, so the loop kills only a usageOf that skips rows.
Cutting both leaves about 117 vs 121, which leaves room for G1. The builder should have reported these rows as `tests not written`. The Lead rules.

G6 (non-blocking; stream contract; failure_class spec, ruling a1 says nothing on warnings). pages_check.go:129/292: `warning:` lines go to `out`. If a run fails with a warning page, stdout is not empty. Scratch witness: `code 1 stdout "warning: page one: missing section: Examples\n" stderr "error: page one generated How checked is stale; ..."`. Smallest fix: the Lead rules whether warnings are findings. If they are, `pageChecker{out: errs}` at :129 (one field) and the TestWriteValidationAndWarning row reads errs.

G7 (non-blocking; architecture naming). Commits 024822c1 and 413e845d say `axis: n/a`, and 563abd57 says `axis: none`. None names AR-9, AR-3, AR-15 or the script-output contract, all of which the diff touches. The hand-backs were not in my given. If they name them, this closes. Fix: name them in the hand-back or the merge record.

## Seam and class notes

- The pages_check.Run signature changed. Its one caller (main.go:53) is updated. The CI `pages` job reads only the exit status (`forge/ci-jobs.json`).
- The knowledge Usage order changed (sorted). Readers of the old text: 0 outside the package at head. Positive control: the old text hits cli.go:17 at 6edd3c1a.
- withProbeDoor: all 13 callers pass a string. The probe-door literal appears once (inside withProbeDoor).

## Spot-checks

- Builder claim "F1 text for a key with no fields prints (fields: none)": holds (witness in G2). The door it names is G2.
- Builder claim "test exceeds code by 19 (132 vs 113)": not reproduced on this diff (G5). The branch is over either way.
- Builder claim "the combined run is green": go test ok for the six packages, and GOOS=windows vet ok for host_adapter, journal, knowledge and install (rerun). CI 49446697094 on d4da9758: completed, success (every job, go-windows included; read last at the end of the review). I did not rerun any ratchet.
- Stdin row: `sleep 40 | go test -run TestCheckArgs$ ./tools/knowledge/` finished in 0.006 s, with and without -v.

## Probes (forge/tools/mutate_once.py --root /home/user/wt/review-p2; `git status --porcelain` empty before and after each; the runner's control passed each time)

1. cli.go runSet `row.Source == "person" || row.Source == "person_outside_roots" && !localPlace(e.Text)` -> `row.Source == "person"`, TestDoorTexts: outcome survived (G1).
2. install.go text closure `repeated, seen[name] = repeated || seen[name], true` -> `= seen[name], true`, TestCheckArgs: outcome killed (`--project p --project q --trust-sha256 aaa...: check <nil>`).
3. adapter.go receiptProfile `if errors.As(err, &gone) {` -> `&& false`, TestReceiptDoorsF3F4: outcome killed (`checked: profile fixture-one is not shipped; factory host_adapter list names the shipped ones`).

## Trail

Read: the prior verdict; p2I1f.head, p2I2f.head; factory/RULES.md; the whole diff; adapter.go:30-475; cli.go:210-252; keys.go:60-160; knowledge-keys.yaml; the touched test functions; local/refusal.go; forge/TESTING.md item 5; the five commit messages; the node spec AR lines.

Runs (GOTOOLCHAIN=go1.26.12):
- `go -C factory test -count=1` for tools/knowledge, install, host_adapter, journal, pages_check and cmd/factory: all `ok`. `GOOS=windows go vet` for the four packages: ok.
- Binary /tmp/claude-0/s/994208489731/scratchpad/t-10300PGG-1/factory in an empty folder:
  - `install --project a --project b --trust-sha256 <64 a>`: rc=2, out=0.
  - `install --digest --digest`: rc=2, out=0.
  - `pages_check`: rc=1, out=0, `error: openat data/craft-pages.yaml: no such file or directory`.
- Scratch copy /tmp/claude-0/s/994208489731/scratchpad/t-10300PGG-1/fx with zz_witness tests: knowledge (G1, G2, Usage text), pages_check (G6), host_adapter (G3). Outputs are quoted above.
- Grep counts, base -> head: Getenv FACTORY_HOST_PROFILE 2->2; validID.MatchString 7->8; `use each option once` 1->2; old Usage text 1->0; numstat as in G5.
- `gh run list --branch w/review-p2`; `gh run view 49446697094 --json jobs`.
- Three mutate_once probes, above.
