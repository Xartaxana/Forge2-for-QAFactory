# Spec walk phase 5: rulings 4 -- inventory t-9214 (cards A28-A35, factory/RULES.md, universality names), t-9665, 08.12.2026

Inventory: forge/specs/recon/20261202-t-9214-fixed-things-a28-a35-rules.md (its TABLE). Applied text at HEAD d860a4a (worktree HEAD 52b895e adds only journal lines). Spec files: 20261125-forge2-light-factory-spec*.md, 20261126-forge2-light-factory-spec-part*.md, factory/RULES.md. Plan classes A-L (Cyrillic A-L, Zh = the Cyrillic Zh class) per forge/specs/20261208-spec-walk-light-plan.md; where a row says ruling D it is class D (Cyrillic De).

## Counts
- row count line: inventory table rows = 70, rows ruled below = 70
- Quote presence in spec files + RULES.md (script: scratchpad t-9665-1/check.py; every double-quoted fragment per Quote cell, whitespace and backticks normalised, case-insensitive; control: a quote known present found in part8, a made-up quote not found): present 55, partial 2, gone 13
- Verdicts: changed 29, default-with-door 10, kept-hard 27, not-applicable 3, open 1
- A present quote does not mean unchanged: a quote may survive inside a changed passage; the verdict reads the passage, not the match.
- The inventory scout wrote A30 9 rows; its table holds 10 (so the total is 70).
- Short names: part8 = 20261126-forge2-light-factory-spec-part8.md (A28-A30); part10 = ...-part10.md (A31-A35).

## Per-row table

| # | card / item | quote at HEAD | verdict | target / class / row | New words (<=15 quoted) or reason |
|---|---|---|---|---|---|
| 1 | A28 (a) follow-up limit | present | kept-hard | A28 (a); table row "Thresholds of the factory loops" (class K) | loop guard; door in text: "its written rows kept and what is unsettled named; her answer reopens it" |
| 2 | A28 (b) causes table | partial | changed | A28 (b); ruling D | an unknown cause -> asked as `other` |
| 3 | A28 (b) tried | present | kept-hard | A28 (b); class K | the factory spends its own ways before her time; door `not possible -- <why>` stands |
| 4 | A28 (b) options | present | kept-hard | A28 (b); class Zh | no pass in comparison/night (frame 2a): honest measured run |
| 5 | A28 (c) identity | present | kept-hard | A28 (c); class I | internal identity of a question; door `--follows ... --unsettled` |
| 6 | A28 (c)/edges encoding | gone | changed | A28 (c); class L | the message line `not UTF-8 at byte <offset>: kept as is`, never refused |
| 7 | A28 (d) bug draft | present | kept-hard | A28 (d); table row "manual-pass proof is written by a tool" (P26) | tool evidence or source quote kept; project capture command counts via C4-4 (seams U1) |
| 8 | A28 (d) bug fields | present | kept-hard | A28 (d); table row "record and its sections" | source_quote stays a record field; the shown form is the project template (class A) |
| 9 | A28 (d) acceptance | present | kept-hard | A28 (d); table row "stops for the person" | G5.P stop kept; waivable only by her word |
| 10 | A28 told at entry | present | kept-hard | A28; class I | internal `craft_ref` pointer |
| 11 | A28 hand to reds | present | kept-hard | A28; class I | internal outcome enum; the door is named in the text |
| 12 | A28 report | present | changed | A28 report; C3-5 default form (class A) | default-form items: "Product bugs" and `q-bug-or-not.md` show `no test: <why>` |
| 13 | A29 key `stand` | present | default-with-door | A29; C3-6 key `stand`; class K | key `stand.sharing`; absent -> `one`; `source_must_be: any` (found practice may set it) |
| 14 | A29 key `stand` | gone | changed | A29; class K | n any positive integer in ASCII digits, read as n: the project's sharing policy |
| 15 | A29 (b) reset | present | default-with-door | A29; key `stand.reset` | door: the project's reset command, else her words "I have reset it" / "it is fine as it is" |
| 16 | A29 frame-8 limits | gone | changed | A29; class K; frame 8 | `stand.reset_timeout_s` default 600 (a key field |
| 17 | A29 (c) torn run | present | kept-hard | A29 (c); table row "unknown never a pass" (AR-27) | code cannot tell a read-only run; door: reset key or her word |
| 18 | A29 S1-S7 order | present | kept-hard | A29; class I | internal step order |
| 19 | A29 (b) walk | present | kept-hard | A29; class I | internal `mode: manual` of the factory's own launch record (inventory class R, but the thing read is the factory's record) |
| 20 | A29 files | present | kept-hard | A29; class I | internal lease files under the `work_root` key |
| 21 | A29 launches column | present | kept-hard | A29; class I | internal launches column |
| 22 | A29 edges | present | kept-hard | A29; table row "secrets" (AR-15) | one factory table; project rows can be added (C4-10/C4-11, p2c) |
| 23 | A29 K8 | present | default-with-door | A29 K8; class K | door in text: "Confirm whether isolation or equivalent protection exists"; broken-lease run writes `unprotected` |
| 24 | A29 (b) torn mark | present | kept-hard | A29 (c); table row "unknown never a pass" (AR-27) | pointer kept ("`run_tests.py` marks its torn runs"); the runner's shape belongs to C4-4, outside this card |
| 25 | A30 (a) warn keys | present | default-with-door | A30 (a); class K | keys `story_spend_warn_tokens`, `story_wall_full_warn_s`: default none; any source (`source_must_be: any`) |
| 26 | A30 (a) Cost line | present | changed | A30; C3-5 default form (class A) | default-form item "Cost": `Cost: <n> launches, <spend> tokens |
| 27 | A30 (b) list cut | gone | changed | A30 (b); class A, owner decision 2 | no list, document or form is cut, no row budget |
| 28 | A30 (b) tail kinds | gone | changed | A30 (b); class A | `tail_by` left (spec walk A30) |
| 29 | A30 (b) D1 | gone | changed | A30 (b); class A | D1 judges presence and the critic's read version only |
| 30 | A30 (c) fix on unidentified build | present | default-with-door | A30 (c); class K | door in text: identify the build and rerun, "or her word (a `passes` row by `ask.py`)"; a project practice command counts (S10) |
| 31 | A30 (c) report line | present | changed | A30 (c); C3-5 facts | the facts' Not proven list carries `fix of <red> not proven: green on an unidentified b |
| 32 | A30 (c) causes | gone | changed | A30 (c); ruling D | every other cause of `red-causes.yaml`, its free `other` included |
| 33 | A30 (c) modes | present | kept-hard | A30 (c); class Zh | no pass in comparison/night; the stop is named in the report |
| 34 | A30 (d) bars | present | not-applicable | A30 (d) | the factory's own acceptance bars; not a project-facing text |
| 35 | A31 L1/L8 sources | present | changed | A31 L8; class B (W-359) | the person's standing instructions on where sources live |
| 36 | A31 edges | present | changed | A31 edges; class V | a requirement source outside L2's list -> read when the project keeps it |
| 37 | A31 L9 route | present | not-applicable | A31 L9 | already open: the performer finds the route (AR-6); nothing to change |
| 38 | A32 intro/L1 | present | default-with-door | A32 intro/L1; class V | door: the project's test-writing norms, an entry with its link, read fresh, come first |
| 39 | A32 L4 | present | kept-hard | A32 L4; class I | `deviation:` and `precondition:` words -> n/a -- package-internal |
| 40 | A32 L14 | present | changed | A32 L14; class V | within the project's norms (L13), one setup and action is one parametrised test |
| 41 | A32 L19 | present | changed | A32 L19; class V | the project's known-failure marker serves when its run still reports the test failed |
| 42 | A32 L20 | partial | changed | A32 L20; class D (P16, P19) | level words -> the project's, mapped to rungs, a missing level -> a question |
| 43 | A32 L11 | present | open | A32 L11 | no draft addressed it: the p4 draft rules class I citing P24, which is the A33 reasons passage; HEAD keeps the sentence unchanged (positive match in part10 L11) |
| 44 | A32 L15 | present | kept-hard | A32 L15; class I | `deviation:` words -> n/a -- package-internal |
| 45 | A32 L18 | gone | changed | A32 L18; class D | only an enum of states or modes outside its set is refused by `record.py add` |
| 46 | A33 L2 | present | kept-hard | A33 L2; class I | craft content of an observation, no form imposed |
| 47 | A33 L3 | gone | changed | A33 L3; class V | accounts and data the project's way first -- key `stand`'s account |
| 48 | A33 reasons | present | default-with-door | A33 reasons; class D | door: `other` with words beside the closed reason words, never refused |
| 49 | A33 reasons | present | default-with-door | A33 reasons; class D | door: `other` with words beside the closed reason words, never refused |
| 50 | A33 L14 | present | changed | A33 L14; class D | a stop none of them fits -> `other` with words, provisional and routed (X6), never refused |
| 51 | A33 L15 | present | kept-hard | A33 L15; table row "unknown never a pass" (AR-27/28) | results `not_reached`, summary `unknown`, never passed |
| 52 | A33 L16 | present | changed | A33 L16; class E | no build before the change -> said |
| 53 | A33 L20 | present | kept-hard | A33 L20; class K | factory loop threshold; "handed to `reds` with both attempts" keeps the work |
| 54 | A33 Not proven | present | changed | A33 Not proven; class A | written into the report by its performer in the form taken |
| 55 | A33 L21 | present | default-with-door | A33 L21; key `stand` (class B) | door: key `stand` for another stand or device, asked at first need |
| 56 | A34 common | present | not-applicable | A34 common | factory build check (`pages_check.py`), plan tool table: not run in a project |
| 57 | A34 L10 | present | kept-hard | A34 L10; table row "gates and the critic" | where a red failed is the critic's judgment (F218); probe stays owed |
| 58 | A34 L7 | present | changed | A34 L7; class V | the project's own markers (a quarantine or known-failure tag, by its norms |
| 59 | A34 L12 | present | kept-hard | A34 L12; class K | A13 `fix_rounds_max`, a factory loop threshold whose door keeps the work |
| 60 | A34 report | present | changed | A34 report; class A | the Not critiqued list + the notes (L3), written into the report by its performer |
| 61 | A35 export | present | changed | A35 export; class A | default-form items: C3-5 `export-bugs.md` + `severity: <word>` or `severity: not set` |
| 62 | A35 severity | present | changed | A35 severity; class D | the project's severity word when it keeps a scale |
| 63 | A35 edges | gone | changed | A35 edges; class D | no `severities.yaml`; a project bug template found is an entry with its link |
| 64 | A35 L10 | gone | default-with-door | A35 L10; AR-6 | door: the performer's route; a missing search is named "duplicates not searched: <why>" |
| 65 | A35 L15 | gone | changed | A35 L15; class A | one item per left entry of four kinds (L15), written whole into the report by its performer |
| 66 | A35 L5 | gone | changed | A35 L5; class V (safety kept) | credentials live where the project keeps them |
| 67 | A35 L5 | present | changed | A35 L5; class V | a new file beside it, named and placed by the project's norms |
| 68 | A35 L4 | present | kept-hard | A35 L4; table row "nothing outside the project roots" (safety) | never a branch switch in a shared tree; the project's branch rules are entries |
| 69 | A35 L11 | present | kept-hard | A35 L11; table row "secrets / nothing outward" (safety) | masking is advice, code cannot tell personal data; evidence outlives the run |
| 70 | A35 L17 | present | kept-hard | A35 L17; class I | the factory's own view line `cut where:` |

## Open list
- row 43 (A32 L11): no draft addressed it: the p4 draft rules class I citing P24, which is the A33 reasons passage; HEAD keeps the sentence unchanged (positive match in part10 L11)

Rows the applied text rules but the drafts rule differently or less firmly (for the Lead, not decided here): rows 19, 46 and 69 sit in classes whose inventory column is R or O; the drafts used class I or safety, this file follows them. Rows 34, 37, 56 are not-applicable, not changed.
