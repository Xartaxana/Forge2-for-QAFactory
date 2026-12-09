# History taken out of 20261125-forge2-light-factory-spec.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revisions
- r1 (t-1916): 22 fixes of t-1915, card bodies moved out -- see commit 12a00c2c8
- r2 fix 1 -> due at first `exit`; debtor leaves the missing part; `group`; D2 G1-only -> 2a, 2b, 2c, 3
- r2 fix 2 -> section `expectations` keyed by requirement id; ids kept -> 2a, 2b, 3
- r2 fix 3 -> preview before the critic; D1, G6.1 `after_critic` -> 2c, 3
- r2 fix 4 -> moves: `after_critic` debts, G4.5, conductor target, no-critic fixes; F60 -> 2a, 3, 7
- r2 fix 5 -> `passes` only by `ask.py`, `probes` only by `critic.py` -> 2a, 2c
- r2 fix 6 -> section `reason_verdicts` for X6, `dashboard.py` -> 2a, 2c, 2f, 3
- r2 fix 7 -> named reason "executed by agent, no evidence" -> 1, 2c
- r2 fix 8 -> comparison|night roots only from launch-time knowledge -> 2e
- Lead at r2 acceptance -> part forks F41 (`when` values), F42 (`check_group`), F43 (`decisions`), F60: option (a); bodies in P2b, P3b -> 2a, 2c, 4, 7


## 9. Trail
- r1 read: verdict whole; r0 whole; plan v1.2 523-900, 1076-1092, 1224-1283, 1337-1563; `architecture.md` 66-72, AR-6/8/9/11/15/16/18/20/22 (Grep -A3), 176, 191; P5, P15, P18 (Grep); part 2 headings, F15-F23, 182-197.
- `facts:` used: r0 39683 bytes (8cc6b5192); 22 fixes; plan 479074d60; part 2 forks from F15 -> mine from F30.
- Size: measured by the Lead at each acceptance (journal `accepted` lines of t-1916, t-1920).
- Not read: the original plan's established-facts sections and the unread transition into its caps section.
- r2 read: t-1919, r1 whole. Closed small: one live `expectations` row per requirement; latest verdict decides.

## Forks and small choices, moved after their choices were stated in the cards (pass 3, L-203HOU)

## 8. Small choices closed
- Only `factory/` ships, copied into a project's `<work_root>/factory/` by `factory install` (C4-14), the same for every harness; first harness Claude Code (Codex phase 9). Ids `<PREFIX>-<n>`, obligations `<CHK-n>.<k>`; global `seq`.
- `work_root` default `.light-factory`, out of X3; G4.4 on the stage's files only.
- Data rows: `marathon_minutes` 20, `refusal_relaunch_max` 2, `case_returns_max` 2 (author launches naming a case chain, never `returns` rows; a return of a spent chain is not open, C4-1 `open`; W-415JGZ, R18).
- Secret table owned by C1-5 (first reader in phase 1); `ci.yml` runs `ci.py <job>` per `ci-jobs.json` entry.
- `q-bug-or-not.md`, `export-cases.md`, `export-bugs.md` and one per document: default forms in `factory/templates/` (C3-5), never filled by code.
- Forge documents may be Russian; `factory/` English-only (C1-2). 37 cards vs about 45 plan nodes.
