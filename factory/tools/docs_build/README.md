# Local document facts (C3-5 pilot)

In the approved operator session, use one of these commands:

```sh
factory docs_build facts --story QA-1 --doc understanding
factory docs_build facts --story QA-1 --doc test_plan
factory docs_build facts --story QA-1 --doc test_report
```

The only output on success is `ok <project-relative path> <sha256>`. It identifies the
exact bytes of `.light-factory/stories/QA-1/facts/<doc>.yaml` (JSON syntax).
The writer reads a validated `record/1` under the story lock and atomically replaces
only this derived file. Rerun after any change: `record_seq` counts added rows,
not changes in their state. The file is not proof of freshness or a delivery receipt.

The author uses these **internal** links to inspect live sources, then writes
the document separately. Do not copy row IDs into the person's report. A section
with no live rows reads `not recorded`; a controlled empty row supplies words
from the package. Superseded and stale rows do not count. The projection omits
raw text, evidence contents, monetary amounts and factory findings.

## Understanding and test plan

- `understanding-facts/1` links to the sources, requirements and understanding.
  `placement.checking` uses live, structured checking references only.
  Missing references go to `unplaced`, never to an inferred exclusion.
  There is no structured exclusion with a reason yet; a free-text placement
  does not stand in for one. This is not a D2 verdict or an approved baseline.
- `test-plan-facts/1` lists checks and their obligation IDs, requirements
  without obligations and findings tagged `plan:<section>` at the
  plan stage, not a later exploration goal. Unbuilt
  critic findings are distinct from an empty critic review. A planned
  obligation says nothing about whether it ran.
- Each view lists the assumptions for its own stop. The separate
  `local_questions` list names manual notes through that stop and their
  status only. A local answer never confirms a premise, approves a plan
  or changes the official questions section. Rebuild after a local answer
  even if the record sequence is unchanged.

## Test report

- `reported_outcomes` counts check obligations, not tests or file rows. Without
  obligations it is null. A single check can have several obligations.
- `traceability` links the requirement, obligation, tests, results, runs and
  evidence where present. Missing or conflicting witnesses never count as clean.
  `reported_failures` retains failure claims even if no witness supports them.
- `left_to_person` is limited to planned person-mode obligations; a pending
  judgment stays solely a debt, not a task handed to the person.
  `unconfirmed` names premises without confirmation; `gaps` lists missing links.
- `local_late_requirements` lists live requirements added after the local plan
  checkpoint. Their status remains unconfirmed even after a local check is
  added. A requirement first recorded at the report checkpoint stays visible
  here and in the gap list if it has no check. The draft uses numbered
  references for these rows, not their text or identifiers.

This slice has no trusted run/evidence writer, independent review, approval or
publication. Performer results alone cannot substantiate execution. Even a
consistent evidence fixture yields a claim, not proof: every obligation remains
`not_proven`, the whole story has not been reviewed independently and delivery readiness is not
assessed. No final document, dashboard amount or outward action is produced.

## Local test report draft

```sh
factory docs_build draft --story QA-1 --doc test_report
```

This optional Markdown **working view for the author** is not the person's
report. It atomically replaces only `facts/test_report.draft.md` under the
story lock, inside the reserved facts directory. The receipt hashes that
Markdown. The draft itself includes the SHA-256 of the matching report facts,
rebuilt in memory from the current record. It neither reads nor refreshes a
previous facts file. To inspect the links, run the report facts command too
and compare its receipt with the hash in the draft. Rebuild both if they differ.

Names such as “Result 2” refer to the second live row of that section in the
matching facts, not a stable ID. “Check 1.2” is the second planned outcome of
the first check. The table keeps each linked test and result. The counts
describe claims per planned outcome, not verified execution. Reported failures
are also listed separately, even when evidence or a current check is missing.
“Questions” covers the official section only, not local operator notes.
No raw prose, file paths or clickable evidence links appear in the draft.
It does not replace independent review, authorize a stop or record delivery.
