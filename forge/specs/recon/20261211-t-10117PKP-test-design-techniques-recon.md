Digest t-10117PKP (scout, read-only; repo /home/user/Forge2-for-QAFactory). Owner premise: boundary rule is on 3 pages, not only deep-look. manual-pass has none (control: "boundar" there hits only "completion boundary").

Q1 technique homes (path::heading):
- boundary: deep-look.md::Craft; check-selection.md::Craft>Techniques; requirements.md::Craft>Techniques; check-selection.md::Self-check.
- equivalence: check-selection.md::Techniques; requirements.md::Techniques.
- pairs: check-selection.md::Techniques only.
- state transitions: check-selection.md::Techniques; requirements.md::Techniques; test-code.md::Craft (catalogue).
- decision tables: check-selection.md::Techniques; requirements.md::Techniques.
- error guessing: check-selection.md::Techniques; requirements.md::Techniques for sources.
- use-case flows: check-selection.md::Techniques.
- scenario routes: deep-look.md::Examples.
- others: requirements.md::Techniques (CRUD, cause-effect, negation, user story); check-selection.md::Techniques (negative twin, invalid values, mutation in Where bugs); red-analysis.md::Look around; bug.md::Steps and evidence.
- dangling: red-analysis.md::Cases found missing cites `test-case`, which has no file and no craft-pages.yaml row.

Q2 rules vs examples: rules in check-selection.md::Techniques and requirements.md::Techniques; deep-look.md::Examples are examples.
Contradictions: boundary value sets differ (deep-look: inside/at/beyond; check-selection: below/at/above; requirements: at/beyond). Decision tables: requirements says every column is a branch; check-selection says the plan keeps some columns. Invalid values: check-selection says never share one attempt; deep-look example bundles several.
Duplicates: the "where bugs hide" list is near-verbatim in check-selection.md::Where bugs hide and deep-look.md::Craft. State transitions and error guessing each appear in 3-4 homes.

Q3 stages (spec part3, C3-2 table; no stages.yaml here, all craft-pages rows have stages: []): sources uses requirements; plan uses check-selection and requirements; tests uses test-code and manual-pass; reds uses red-analysis and bug; report names techniques only; product uses none. deep-look is in no stage craft set. test-case and onboarding pages are absent.

Q4 new page: craft-pages.yaml row needs id, file, title, stages, statements, critic_criteria, seeded_set. All 14 rows have seeded_set null (C2-6 K1 wants a set or "none -- <why>"). No digest id names a technique, so the page needs an amend id; pages_check accepts amend only for A1-A35 and A37. Page text may not carry ids or forge references (0 in the 14 pages; control 68 in the yaml). How checked is generated from gate-rules.yaml, absent here. Each stage that uses the page must list it in its craft column.

Not done: pages_check and rows.py not run (absent here; spec paths point to C:/QAFactory/forge2-repo). The proposals doc and factory/RULES.md were checked by grep only. The full line-level inventory exceeds the 2,000-character final-message cap; available on request.

Trail: read all 14 files in factory/craft; factory/data/craft-pages.yaml; forge/specs/20261211-test-design-page-plan.md; part2b (C2-1, C2-5, C2-6); part3 (C3-2); forge/owner-words.yaml lines 536-543. Greps, case-insensitive: boundar, equivalen|partition|classes, pairwise|pairs?|combinat, transition|mutation|negative twin, decision table|error guess|use-case|scenario, Not generated yet (14), "seeded_set": null (14), forbidden-id pattern (0 in craft; control 68 in yaml), Cyrillic [А-Яа-яЁё] (0 in craft; control граничн 1 in owner-words). Globs factory/**/*, and stages/gate-rules/pages_check (none found).
