# Basket control rehearsal (C4-4 local slice)

This optional operator command runs a **bundled synthetic fixture only**.
Use the approved installed package in a sanitized copy, outside a launch,
after the checks in START.md. It takes no executable, project test, input
file, verdict, environment target or output path.

For a fresh example, run `factory story local start --story QA-BASKET`.
Save each of the following packets separately and feed it to
`factory story local advance --story QA-BASKET --stage <stage> < <stage>.json`
in this order. The source, requirement, source expectation and check are
an exact fixture protocol. Do not adapt an unrelated project to fit it.

**sources.json**

```json
{"rows":[
  {"section":"sources","fields":{"text":"The basket total is five times the item count."}},
  {"section":"requirements","from":["SRC-1"],"fields":{"source":"SRC-1","text":"Empty costs zero; two cost ten."}},
  {"section":"understanding","from":["REQ-1"],"fields":{"goal":"Check the total","checking":["REQ-1"]}},
  {"section":"questions","empty":"no_questions"}
]}
```

**product.json**

```json
{"rows":[
  {"section":"runs","empty":"no_runs"},
  {"section":"evidence","empty":"no_evidence"},
  {"section":"findings","from":["REQ-1"],"fields":{"text":"Only zero and one item are available in this fixture."}}
]}
```

**plan.json**

```json
{"rows":[
  {"section":"expectations","fields":{"requirement":"REQ-1","kind":"source"}},
  {"section":"checks","from":["EXP-1"],"fields":{"requirement":"REQ-1","then":["zero","ten"]}},
  {"section":"diff_hunks","empty":"no_diff_hunks"}
]}
```

```sh
factory run_fixture --story QA-BASKET --obligation CHK-1.1
factory docs_build facts --story QA-BASKET --doc test_report
```

Exit 0 from `run_fixture` means the receipt was written. It does **not**
mean both assertions passed. At five per item, an empty basket should cost
zero and one item should cost five. The clean implementation returns 0 and
5 (passed); the seeded minimum charge returns 5 and 5 (failed). Two items
are not tested. No project code or service is called.

The JSON response names the size and SHA-256 of the current private file
`.light-factory/stories/QA-BASKET/facts/basket-receipt.json`. The two
results have their own digest over their compact JSON array. Only this
file is replaced on rerun, not the story or its reported outcomes.
A report can use the separate synthetic observation only if the receipt
matches the live binding, package and control key byte for byte. Missing,
edited or stale receipts add no observation. A local digest authenticates
neither an operator nor a run. It cannot grant approval, satisfy X7, prove
project behavior, establish spend or authorize delivery.
