<!-- card: C4-4, A8, C3-5, A27 -->
# Local basket control, change grounding, and two private drafts

Use an independently trusted installed package in a fresh approved
synthetic copy as described in [START](../../../factory/START.md). The
commands below use the installed executable as `factory`. They do not
run project code or a real stand, authorize a launch, or measure Cost.

## Prepare the bundled basket story

```sh
factory story local start --story QA-FIXTURE
factory story local advance --story QA-FIXTURE --stage sources <<'JSON'
{"rows":[
  {"section":"sources","fields":{"text":"The basket total is five times the item count."}},
  {"section":"requirements","from":["SRC-1"],"fields":{"source":"SRC-1","text":"Empty costs zero; two cost ten."}},
  {"section":"understanding","from":["REQ-1"],"fields":{"goal":"Check the total","checking":["REQ-1"]}},
  {"section":"questions","empty":"no_questions"}
]}
JSON
factory story local advance --story QA-FIXTURE --stage product <<'JSON'
{"rows":[
  {"section":"runs","empty":"no_runs"},
  {"section":"evidence","empty":"no_evidence"}
]}
JSON
factory story local advance --story QA-FIXTURE --stage plan <<'JSON'
{"rows":[
  {"section":"expectations","fields":{"requirement":"REQ-1","kind":"source"}},
  {"section":"checks","from":["EXP-1"],"fields":{"requirement":"REQ-1","then":["zero","ten"]}},
  {"section":"diff_hunks","empty":"no_diff_hunks"}
]}
JSON
```

## Observe the two functional controls

Run `factory run_fixture --story QA-FIXTURE --obligation CHK-1.1`.
The clean control returns 0 for an empty basket and 5 for one item.
The seeded minimum-charge defect returns 5 for an empty basket, so
that control fails, while its one-item value is still 5. The receipt is
a private observation of the bundled fixture, not a result on real
project code. Command exit 0 means the receipt was recorded, not that
the seeded control passed. The second obligation remains untested.

Run `factory docs_build facts --story QA-FIXTURE --doc test_report`
to see the synthetic receipt separately from project claims, then run
`factory docs_build draft --story QA-FIXTURE --doc test_report`. No
fixture observation can establish ordinary results or independent review.

## Check the shape of the plan against a declared diff

```sh
factory grounding preview --story QA-FIXTURE <<'JSON'
{"base":"basket-before","source":"synthetic","complete":true,
 "hunks":[{"path":"basket/total.go","line":4,
           "removed":"old total","added":"new total"}],
 "links":[]}
JSON
```

The hunk is uncovered (exit 1). Copy its ID into
`"links":[{"ids":["<hunk-id>"],"requirement":"REQ-1","checks":["CHK-1"]}]`.
The mapping becomes mechanically covered (`mechanical: mapped`); the
preview still reports `gate: unknown` and exits 2 because it has no
trusted project diff. Each hunk ID is `H-` followed by the first
12 lowercase hex digits of SHA-256 over `path + NUL + removed + NUL + added`
in UTF-8. A file ID is `F-` followed by the first 12 hex digits of
SHA-256 over its UTF-8 path. Repeated identical hunks get suffixes
`#2`, `#3`, and so on in supplied file order. The preview refuses the
replacement character (U+FFFD) because it cannot distinguish literal
input from an invalid escaped value normalized by the JSON reader. Change only the
hunk's line number and its ID stays the same. Change the removed or
added text and the previous hunk ID cannot ground it. No link is saved.

## Read the two early drafts

```sh
factory docs_build facts --story QA-FIXTURE --doc understanding
factory docs_build draft --story QA-FIXTURE --doc understanding
factory docs_build facts --story QA-FIXTURE --doc test_plan
factory docs_build draft --story QA-FIXTURE --doc test_plan
```

The files are private. SHA-256 printed by `facts` should match the hash
inside the corresponding draft; SHA-256 printed by `draft` is the hash
of the Markdown itself. To check changes, withdraw the synthetic source
with `factory record stale --story QA-FIXTURE --id SRC-1 --reason "fixture reference withdrawn"`
and run the four commands again. The old links disappear, and both
draft hashes change. A rebuilt report no longer lists the withdrawn
fixture observation. No document is approved or delivered.

## Installed verification

A separate Linux/amd64 process per command used one approved synthetic
copy and one story. The clean and seeded observations were retained
separately from an authored `passed` result: the project's result
still read `could not verify`. The grounding preview gave the same
hunk ID after a line move and did not change record bytes. After the
source withdrawal, both early drafts had new facts and file digests,
the grounding link was refused, and the synthetic observation
disappeared from report facts. The final gate before withdrawal still
returned 3 for X7 unknown.

```sh
go -C factory test ./cmd/factory ./tools/docs_build ./tools/run_fixture ./tools/grounding   -run '^(TestInstalledBasketControls|TestPrivateBasketReceipt|TestGroundingPreview|TestSuppliedChange|TestEarlyDraft|TestOneLocalStoryToDraft)$'   -count=1 -v
```
