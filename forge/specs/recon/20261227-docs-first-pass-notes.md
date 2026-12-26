# Notes of the first description pass (the factory, 27.12.2026)

Phase 0 of `forge/specs/20261226-product-docs-plan.md` (v3), the procedure "the product is built, there is no description". Written by the coordinator of the cloud session 1e5c3234 (the Architect by its model) while the reasons were in context. The Architect of the plan writes the skill from it. The file has two parts: the state of the pass (what a session that continues it must know) and the lessons.

## State of the pass (kept current; the last edit is the truth)

- Branch `claude/gallant-faraday-nj568o`; `origin/w/merge-20261226-docs` merged twice (the second merge brought plan v3 and the plan review).
- Step 1, inventory: `forge/specs/recon/20261227-factory-inventory.md`. 24 commands and subcommands (section 6), 8 data tables and 2 host profiles: 34 items.
- Step 2, scouts: ten tasks t-11134ERL to t-11143ERL; digests saved verbatim under `forge/specs/recon/20261227-t-<task>-<slug>.md`. Accepted by trail with a spot check: t-11134ERL (README name), t-11135ERL (install and setup), t-11136ERL (free request: the road), t-11137ERL (free request: gates and stops), t-11138ERL (knowledge and onboarding), t-11139ERL (safety and stop), t-11140ERL (dashboard and cost), t-11141ERL (journal and collect), t-11142ERL (craft pages), t-11143ERL (story route).
- Decided by the Architect of this session (each can be undone):
  - The overview is `factory/README.md`: scout t-11134ERL found no code that reads a README.md and the one project walk skips `.light-factory`; plan v3 says the same after its critic. The remaining risk is an instruction that says "the README" to an agent whose current folder is inside `.light-factory/factory/`; no code guards it.
  - The builder's card is `L-686DJU`, not `L-325JGZ`: plan v3 ties the pages to the idea record and leaves L-325JGZ open with a note (the session's task named L-325JGZ before the plan review appeared).
  - The inventory counts every subcommand (plan v3).
  - The completeness count is given twice: named anywhere on a page, and named outside the generated block, because the block holds the whole usage output and names every command by itself.
  - No row was added to `forge/siblings.md` for the new main document: the file holds one axis born from a caught case and says an axis is never added by analogy; a register of main-document owners does not exist there. A question for the plan's Architect.
- Owed by plan v3 to the node that writes the first pages: the pages in `forge/factory-build.json::package`, and `factory/cmd/factory/verbs_test.go::verbSources` reading them.

## Lessons (filled at the end of the pass)

