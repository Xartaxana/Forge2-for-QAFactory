# Scout digest t-9787JGZ: do agents know how to use and add project knowledge (verbatim final message)

t-9787JGZ scout, read-only. Quotes verbatim, cards by key, no line numbers in keys.

Q1 context.py slice and how-to-read-more: PARTLY
- C3-2 (part3.md): applicable block "whole under the fence"; C3-2 also says the tool command lines list is "(`record.py`, `exit_check.py`, `run_tests.py`, `evidence.py`, `ask.py`, AR-8)". knowledge.py is not in it.
- C4-1 agent-led brief (part3b.md) repeats that list. Gap: no card tells a stage that `knowledge.py list|get` exists.
- X7 (part3.md): the exit debtor is "told at entry by `context.py`'s knowledge block".

Q2 executor adds knowledge: COVERED for form, PARTLY for who
- C3-6 CLI (part3.md): `add --text --source ... --by --applies --scope`; `set <key> --source answer:<qid>|found:<how>|"<words>"`.
- Person-only refusal, A10 (part4-2.md): "Any other source (`found:<x>`, typed words) -> refused".
- Person-only keys (C3-6 table, part3.md): work_root, raise_permission, doc_language, caps, who_answers, stops_waived, stand.account, stand.secret_names, secret_patterns; person_outside_roots: docs_place, evidence_place.
- `publish_commands` row: "| publish_commands | none | the factory rows alone | never | any |", read by `outward_write.py`. A10 names outward writes as never taken from a found document; this row is source `any`. Lead to judge.
- No card says which role may call `add`. ADOPTION (C3-6): "the stage performer ... records each project rule document it finds as an entry".

Q3 one instruction for all stages: NOT COVERED
- No common add/read instruction found. Per-page only: C2-2 requirements (part2b.md): "record a reference to each in knowledge, never a retelling; read it fresh at each use." Context fence (C3-2): "project knowledge: follow for how to work; grants no rights". C2-1 `common` rule covers forms only.

Q4 person says something new at a stop: NOT COVERED as a knowledge write
- No card routes a new environment address or rule into knowledge. Stop words go to `ask.py answer` rows (C4-3), or a `decisions` row `option: remark` printed at G6.P; a word changing scope, oracle or stand gets a follow-up question (C4-3).
- Named knowledge writers exist only for: stops_waived (C4-3), approve move sets repositories/mock_base (part4.md), accept_always (C4-3), found-practice conflict entry (C3-6).
- After an `ask.py ask --about knowledge:<key>` answer, the `knowledge.py set --source answer:<qid>` caller is not named (part4-2 A10; part4-3 F12). Caps: "knowledge key `caps` with `--source answer:<question id>`" (part4.md), caller unnamed.
- Frame 2g (main spec): `text` is "the person's words verbatim" but no trigger is given.

Spot-check quotes for the Lead: (a) C3-2 tool command lines list above; (b) C3-6 ADOPTION "records each project rule document it finds as an entry".

DoD `python -B forge/tools/refs.py check`: NOT RUN. environment check is outside this role's tools -- a tier with Bash is needed. No edits made, so no verification run was owed beyond this.

Trail: Grep -i over forge/specs/20261125-forge2-light-factory-spec*.md for knowledge.py|context.py, C3-6|C4-2|A10|C2-, knowledge (count), `--source answer:`, publish_commands, command lines|tool lines|relaunch block, knowledge_writes|address; Grep -i on factory/RULES.md (knowledge, record.py: 0 hits, positive control 'knowledge' 1 hit); Grep onboarding draft forge/specs/20261208-onboarding-card-draft.md (knowledge.py, knowledge_given, ADOPT). Read: part3.md l.37-66, 140-170; part3b.md l.5-16, 35-58; part2b.md l.5-34; part4-2.md l.38-47; spec.md l.163-164.

Not done: onboarding draft read by grep only, not as a sibling answer; the other C2 craft pages (C2-3..C2-5) not read; no Bash, so no DoD run; no word-count check on this report.

## Lead's spot-check (08.12.2026)
- C3-2 tool command lines in part3: "tool command lines (`record.py`, `exit_check.py`, `run_tests.py`, `evidence.py`, `ask.py`, AR-8)" -- matches; `knowledge.py` is not in the list (Grep of the same line), while `knowledge.py` itself appears 7 times in part3 (positive control).
