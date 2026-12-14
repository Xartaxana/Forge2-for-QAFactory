# Local test-report facts (C3-5 pilot)

In the approved operator session, run `factory docs_build facts --story QA-1 --doc test_report`.
The only output on success is `ok <project-relative path> <sha256>`. It identifies the
exact bytes of `.light-factory/stories/QA-1/facts/test_report.yaml` (JSON syntax).
The writer reads a validated `record/1` under the story lock and atomically replaces
only this derived file. Rerun after any change: `record_seq` counts added rows,
not changes in their state. The file is not proof of freshness or a delivery receipt.

The author uses these **internal** links to inspect live sources, then writes
the report separately. Do not copy row IDs into the person's report. A section
with no live rows reads `not recorded`; a controlled empty row supplies words
from the package. Superseded and stale rows do not count. The projection omits
raw text, evidence contents, monetary amounts and factory findings.

- `reported_outcomes` counts check obligations, not tests or file rows. Without
  obligations it is null. A single check can have several obligations.
- `traceability` links the requirement, obligation, tests, results, runs and
  evidence where present. Missing or conflicting witnesses never count as clean.
  `reported_failures` retains failure claims even if no witness supports them.
- `left_to_person` is limited to planned person-mode obligations; a pending
  judgment stays solely a debt, not a task handed to the person.
  `unconfirmed` names premises without confirmation; `gaps` lists missing links.

This slice has no trusted run/evidence writer, independent review, approval or
publication. Performer results alone cannot substantiate execution. Even a
consistent evidence fixture yields a claim, not proof: every obligation remains
`not_proven`, the whole story has not been reviewed independently and delivery readiness is not
assessed. No document, dashboard amount or outward action is produced.
