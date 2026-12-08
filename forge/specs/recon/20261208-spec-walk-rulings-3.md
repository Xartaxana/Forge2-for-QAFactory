# Spec walk phase 5: rulings for t-9213 (A24-A27 fixed things)

Task t-9664, builder. Inventory: `forge/specs/recon/20261202-t-9213-fixed-things-a24-a27.md`. Applied text read at HEAD d860a4a (the worktree differs only by journal commits; `git diff d860a4a --stat -- forge/specs factory` is empty). Plan classes A-L and the kept-hard table: `forge/specs/20261208-spec-walk-light-plan.md`.

## Header counts

- rows: 50 (table rows of the inventory; row count line equal to the inventory's table, checked by script)
- quote presence, strict (script `check.py` in the scratchpad, `t-9664-1`; each quote normalised without backticks and double quotes, `...` splits fragments, searched in `forge/specs/20261125-forge2-light-factory-spec*.md`, `20261126-forge2-light-factory-spec-part*.md` and `factory/RULES.md`): present 28, partial 2, gone 20
- control: the quote of row 1 (known present) is found in part4, part4-3 and part5; the script printed the hit list before the table
- reading of "gone": a gone or partial quote means the exact words changed; the pieces count in the table (found/total of the quote cut at commas, semicolons, brackets and `->`) shows where only the scout's joining or gloss differs (rows 28, 31, 44, 47, 49, 50 are the same text, joined differently); a really replaced quote is ruled `changed` with the New words
- verdicts: changed 19, default-with-door 5, kept-hard 24, not-applicable 2, open 0

## Rulings, one row per inventory row, in its order

Columns: row, card / item, quote at HEAD (strict, pieces found/total), verdict, target and reason or New words (at most 15 words quoted).

| # | card / item | quote at HEAD | verdict | target / reason / New words |
|---|---|---|---|---|
| 1 | A24 Delivers | present (1/1) | kept-hard | class I: the record's own enum; free words stay in `reason` |
| 2 | A24 Delivers | present (1/1) | kept-hard | class I: the question road; body form is the person's word, then the project's, then default `q-bug-or-not.md` (part5 A24 edges) |
| 3 | A24 Delivers EXIT / K2 | present (2/2) | kept-hard | kept-hard table row 3 (gates): presence only, door a beyond row or `nothing_beyond` with reason, plus `passes` |
| 4 | A24 K1 | present (1/1) | kept-hard | kept-hard table row 1 (stage order, P31); the route is a data row |
| 5 | A24 amends C3-3 | present (1/1) | kept-hard | class I: internal launcher call; the refusal names the door `reds` |
| 6 | A24 goal row | present (1/1) | kept-hard | class I: internal goal row |
| 7 | A24 Delivers STAGE 5 | present (1/1) | changed | part5 A24 REPORT, K7: the fact `not done at stage 5: no goal named` now sits in the `test_report` facts list (unknown named, AR-27) |
| 8 | A24 BOUND | present (2/2) | default-with-door | class K: A1 caps are defaults, door the person's raise per stage or key `caps`; a cut keeps written rows (part4 A1 Raise) |
| 9 | A24 Delivers REPORT | gone (0/1) | changed | part5 A24 REPORT: facts list and default-form item "Looked at beyond the requirements", the performer writes it "in the form taken" |
| 10 | A24 edges | present (1/1) | default-with-door | `not_done` row "stand unavailable" with the attempt, free words; no refusal (part5 A24 edges) |
| 11 | A25 amends | gone (1/1) | changed | part5 A25 amends: the row gains `stored` (`copy|reference`) and `undecoded_at`; `command` stays free |
| 12 | A25 Delivers | gone (0/1) | changed | part5 A25 Delivers: copy goes to "`<evidence place>/<evidence id>/`", key `evidence_place`, default `<story>/evidence/` |
| 13 | A25 K8 | gone (0/3) | changed | part5 A25 K8: "262144 bytes copied, 262145 kept by reference"; non-UTF-8 stored with `undecoded_at`; empty refused, door `no_replay` |
| 14 | A25 Delivers | present (2/2) | changed | part5 A25 Delivers: runner form "a helper, never a condition"; exit code only when no form matches, said on the run row; critic judges (G4.C) |
| 15 | A25 edges | present (1/1) | kept-hard | kept-hard table row 4 (secrets, safety, AR-15): refused with door `--needs-env` and key `stand` secret names |
| 16 | A25 G4.2 | present (1/1) | kept-hard | kept-hard table row 3 (gates): G4.2 debt, door `no_replay: <why>` in free words, never judged, plus `passes` |
| 17 | A25 amends | gone (0/1) | kept-hard | class I: red-cause and question-option language is the factory's record; `other` and own words stay free (part5 A25 NO REPLAY) |
| 18 | A25 Delivers | present (1/1) | default-with-door | door `--command` with `{file}`: language and form of the script are the performer's |
| 19 | A25 Delivers | gone (0/1) | changed | part5 A25 HANDOVER: facts list gains "Replays to keep as regression"; the default form's Left to you item holds it |
| 20 | A25 amends | gone (1/2) | changed | part5 A25 frame 8: `replay_max_bytes` "the copy threshold: over it ... kept whole by reference, never refused"; `replay_rewrites_max` a loop threshold with a door |
| 21 | A25 edges | present (1/1) | changed | part5 A25 K5/edges: third rewrite "refused naming `replay_rewrites_max`", work kept, door `no_replay: <why>` or `--word <answer id>` |
| 22 | A26 amends C3-1 | present (1/1) | kept-hard | class I: optional `seen` word of the record; the contradiction refusal names its door (part6 A26 amends C3-1) |
| 23 | A26 amends C3-1 | present (1/1) | kept-hard | class I: record states; refusal names doors `asked` or hand to `reds` (part6 A26 amends C3-1) |
| 24 | A26 EXIT (1) | present (2/2) | kept-hard | kept-hard table row 3 (gates): presence of `tried`, free words in any language and size; door `--tried` or findings rows |
| 25 | A26 EXIT (3), (4) | present (3/3) | kept-hard | class K (own-loop threshold): after `refusal_relaunch_max` "NO gate debt", route goes on, facts list `left open: handed, not answered` (part6 EXIT 5) |
| 26 | A26 amends C3-2 | present (1/1) | kept-hard | kept-hard table row 1 (P31): stage craft pages are one for all; a project's order inside a stage is an entry (C3-2) |
| 27 | A26 amends C3-6 | gone (0/3) | changed | part6 A26 amends C3-6: project axes are entries, `applies` = `tests`, `reds`; no key, no tool reads them (decision 9) |
| 28 | A26 NEW data | gone (1/1) | default-with-door | part6 A26 NEW data: factory rows `f/data/perturbations.yaml` in English; door: the project's axes as entries beside them |
| 29 | A26 OLD LIMITS | gone (1/1) | default-with-door | part6 A26 OLD LIMITS: "a DEFAULT (ruling К)"; door: the project's flaky policy entry `applies: reds`, else 3 |
| 30 | A26 OLD LIMITS | present (1/1) | kept-hard | kept-hard table row 4 (safety): a stand is unsafe unless marked safe; the rights live in A29's `stand` fields (outside this inventory) |
| 31 | A26 amends C3-5 | gone (1/2) | changed | part6 A26: "no row budget (decision 2)"; `left open: handed, not answered` is a facts item and a default-form item |
| 32 | A26 L42 | gone (1/1) | changed | part6 A26 C3-1 line: "the project's level word mapped onto the rung `exploratory` (C3-1 `levels`, ruling Д)" |
| 33 | A26 L53 | present (1/1) | not-applicable | no fixed thing: code search is the performer's own, any tool (part6 carry table L53) |
| 34 | A26 edges | present (1/1) | changed | part6 A26 edges: refusal now carries door "reinstall the package, or the agent-led path" (AR-9) |
| 35 | A26 edges | gone (0/2) | changed | part6 A26: entry of any size or encoding "stored by C3-6 whole"; "a context over the window -> rows by reference, the stage runs, nothing cut" |
| 36 | A27 amends C3-5 | partial (2/3) | changed | part7 A27 C3-5 node: "the report in the form taken (the person's word, a project form found, else the default)"; no section list |
| 37 | A27 amends C3-5 | gone (0/1) | changed | part7 A27 C3-5 node: "Product bugs carry the record's `bugs` fields in the project's bug form found, else the `export-bugs.md` items" |
| 38 | A27 C4-8 row | gone (0/1) | changed | part3b C4-8: "no tool ... `export_md.py` leaves"; the report is written in the form taken at `docs_place` (part7 A27) |
| 39 | A27 amends C4-4 | gone (0/1) | changed | part7 A27 C4-4 node: "`runner-forms.yaml` rows as a parse helper only, never a condition" (ruling Е); key `test_timeout_s` |
| 40 | A27 amends C4-5 | gone (0/1) | changed | part7 A27 C4-5 node: no write under a `product` root "outside its test-file globs, A2 `test_form`"; in comparison the roots written by `arm.py prepare` (S12) |
| 41 | A27 edges | present (2/2) | kept-hard | kept-hard table row 10 (comparison and night): "every test write refused in comparison mode", door the owner's words in `answers/tests-root.md` |
| 42 | A27 amends C4-5 | present (1/1) | kept-hard | class I: the measuring run's harness profile; another harness, another profile |
| 43 | A27 amends C0-2 | present (1/1) | kept-hard | class I: forge measuring (C0-2); the spec walk leaves C0 cards (part7 A27 project differs) |
| 44 | A27 amends C0-4 | partial (2/2) | kept-hard | class I: forge measuring (C0-4); a non-applying patch is refused, a new seed is the door (part7 edges Seed) |
| 45 | A27 K3 / edges | present (2/2) | kept-hard | class K (own-loop threshold `refusal_relaunch_max`) and kept-hard table row 10: door row, `empty:` or `passes`; none in comparison |
| 46 | A27 edges | present (1/1) | not-applicable | no refusal, nothing fixed on the project: unreadable story is named with the attempt and the pass goes on (part7 edges SOURCES) |
| 47 | A27 edges | gone (2/2) | kept-hard | kept-hard table row 10 (comparison and night): "silence is no answer (V8)"; the performer goes on "with an assumption row" |
| 48 | A27 (4) | present (2/2) | kept-hard | class I: the Lead's measuring procedure; "at most 8 rows per portion (data row `portion_rows_max`, temporary)" |
| 49 | A27 (3) | gone (0/1) | kept-hard | class I: the plan's measuring bars "target 2, ceiling 5" and `thin_spread_max_share` 0.25, temporary data rows |
| 50 | A27 (2) | gone (2/3) | kept-hard | class I: "Project: MyBooks -- the OWNER'S word"; forge measuring folders |

## Open list

none. No row is left without a draft or a landing: rows whose quote is gone were found at their replacement by the targets above.

## Notes (not rulings)

- Row 25: the p3b draft rules it `kept` as a door-bearing loop threshold; the applied part6 EXIT (5) goes further: the unanswered handed place after `refusal_relaunch_max` is "NO gate debt" and the facts carry `left open`. Ruled kept-hard (class K) because the threshold stays; the change of debt to a named remainder is in part6.
- Rows 8 and 29 are default-with-door rather than changed: the number stays, the door is the person's raise (A1) and the project's flaky-policy entry.
- Rows touched by the apply critics t-9659 and t-9660 are ruled against d860a4a as dispatched.
