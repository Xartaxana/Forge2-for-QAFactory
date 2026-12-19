# Scout t-10536LOQ: what remains of A47-A50 (L-432ROH..L-435ROH) and L-474LOQ

Saved verbatim by the Lead (COORDINATOR Acceptance: a scout's final message is saved to a file under the specs folder).

Digest for t-10536LOQ (scout, read-only, no journal writes).

Key map: the worklist ties A47 to L-432ROH, A48 to L-433ROH, A49 to L-434ROH and A50 to L-435ROH. The dispatch's "L-433ROH (A48, A49, A50)" is wrong. All four are open at stage specified, and L-474LOQ is open at P2 (forge/worklist.yaml).

A47 (L-432ROH)
- Owned row factory/data/assignments.yaml::free (stage null): landed.
- Cost row forge/mechanisms.json id factory/data/assignments.yaml says "16 rows, 9132 bytes". The file now has 71 `"kind": "` entries. Bytes not measured. Open (stale cost row).
- A19 reference: the free-entry A19 is in forge/specs/20261212-free-path-blocks-spec.md. The A19 heading in forge/specs/20261125-forge2-light-factory-spec-part4-2.md is "The factory executable at the first launch (D-40)", a different card.
- context --free: superseded by `free start`. Grep of factory non-test code for `context --free` (-i) gives 0. Positive control, same search on `free start`, gives 22 in 13 files. forge/specs/20261216-free-stages-plan.md section 8: "This road replaces `context --free`".
- K1 (deliver R1 at entry and resume): entry landed (factory/data/craft-pages.yaml::common.entry_line, free row, `free start`). Open for resume: factory/tools/free/brief.go::(*fill).knowledgePrefix exists, but the resume path was not traced. Smallest node: brief.go, test brief_test.go (a resumed `next` holds the free row lines). Changes factory behaviour: yes, so a measuring run.
- K2 (pages per action, object risks, knowledge before asking): partial. factory/data/assignments.yaml::free_plan has actions with page ids and `risks`. Missing: "use object risks to discover further actions" and "check knowledge before asking" are not explicit. Open. Node: the free_plan text plus a golden brief test. Changes behaviour: yes.
- K3: "missing method permits checked judgment; rights or facts never do" landed in factory/data/craft-pages.yaml::common.path_line ("experience never replaces a fact or a permission"). "Matching flow takes its own assignment" superseded: the free row says "This build runs no flow", and forge/specs/20261216-free-stages-plan.md section 0 C7 keeps a free request free unless it matches a whole flow.

A48 (L-433ROH)
- K1 (verified observation, hypothesis, plan): partial. Hypothesis per check is in factory/craft/check-selection.md and deep-look.md. free_final has defect confirmation values ("repeated | evidence read | not confirmed"). No three-way label in code. Open. Node: free_final text plus golden test. Behaviour: yes.
- K2 (repair, retract, recheck, stop rule): open. No retract or recheck rule found. work.json has changed_in_plan only. Node: free_execute text. Behaviour: yes.
- K3 (authorized reviewer, minimum evidence, keep open): open. No reviewer or sign-off text in factory non-test code. Who the authorized reviewer is, is not in the data. Fork for the Lead; no builder node until answered.

A49 (L-434ROH)
- K1 (read the shared task, verify identity, leave evidence and next action): partial. Re-read on resume is in factory/craft/requirements.md. Build identity is in stand.md and bug.md. Freshness is in report.md. Record fields work.json (done, not_done) and save.json (questions_open, path) exist. No next-action field. Open. Node: a field in free_final, test save_test.go. Behaviour: yes.
- K2 (state what stays unsaved and who sees it): open. Grep for "unsaved" in factory non-test: 0. Plan section 10a maps the dropped line to questions_open and debts, which is not the same statement. Node: free_final text, save_test.go. Behaviour: yes.
- K3 (save only confirmed reusable knowledge with source and applicability): landed with one change. free_final says a result is not project knowledge. Source and scope are checked in gates.go::rowWhereProblems. The knowledge row check in knowledge.go requires Applies == "all", so applicability is not a choice; scope carries the boundary (W-641LOQ).

A50 (L-435ROH)
- K1 (one final path, conversion, no-steps report): partial. Landed: one path in save.json path rows, and journal.go::Ended blocks a second path file on a rerun. Open: the conversion case has no producer (the build runs no flow); "no steps, report missing path" not found. Node: free_final text for no-steps. Behaviour: yes.
- K2 (gap codes, failed write, no export): landed for codes: collect.go::ValidGap has the seven codes, and save.go::saveSteps leaves an unknown gap empty and names it. No export function found. Failed path-write report not traced. Node: a test in save_test.go. Behaviour: no.
- K3 (Lead checks claims; path, cost and quality separate): open. Lead duty with no factory node. Cost work is stopped (L-437PKP history: "the cost spec r2 is stopped (D-69AMX)").

L-474LOQ (knowledge by area)
- Landed in code: the planner chooses rows and scope. brief.go::(*fill).knowledge passes plan.Knowledge and plan.Scope to non-planner roles. knowledge.go::Index, Selected, handedTo. ScopeForm accepts area: and stand:. Planner field: assignments.yaml::part_knowledge_field. Tests: brief_test.go::TestChosenKnowledgeSlots, TestScopeReachesStages.
- The proposal text ("code hands common plus those areas") is superseded by W-615LOQ (forge/owner-words.yaml, kind word): the planner chooses rows.
- Fork for the Lead: forge/specs/20261218-project-knowledge-plan.md, bullet "Бриф", says each stage gets "общие + своего стенда + своей области". That is newer than the 16.12 NK design, which the code follows. Not decided here.
- Open: acceptance. measure/runs/phase4/free-path/road/notes.md, section "16.12, серия r51-r53", holds only the pre-check (2 of 3, "узел NK может строиться"). No post-build run found. Node: a U3 series of three with chosen mode. Behaviour: yes, measuring run needed.

Trail
- Grep (-i unless noted): `L-432ROH|L-433ROH|L-474LOQ|L-427PKP|W-656LOQ|W-657LOQ` over the repo; the same ids in forge/worklist.yaml; `"id": "(W-615LOQ|W-520PKP|W-641LOQ)"` in forge/owner-words.yaml; `hypothes|discriminat|retract|independent|checked judgment|risks` over factory/data and factory/craft; `conver|unsaved|freshness|identity|reviewer|sign-off|export` over factory non-test, with a control; `not_found|file_missing|no_page|path_end` over factory/tools; `context --free` and control `free start` over factory non-test; `\bA19\b` in part4-2; `"kind": "` count in assignments.yaml; `knowledge_not_written|knowledgePrefix` in factory/tools/free; `chosen|ROAD_KNOWLEDGE_MODE|r5[1-3]|NK` in forge/specs and measure/runs/phase4/free-path/road.
- Glob: forge/specs/20261216-free-stages-*.md, factory/craft/**, forge/specs/**/*part4*.
- Read: forge/specs/20261212-free-pdca-cards.md; forge/specs/20261216-free-stages-plan.md; forge/specs/20261216-free-stages-plan-amend.md (partial); forge/worklist.yaml (records L-432ROH to L-435ROH, L-474LOQ, L-476LOQ, L-437PKP); factory/tools/knowledge/knowledge.go (Index to selected); factory/tools/free/brief.go (knowledge slot); factory/data/assignments.yaml (free_plan and free rows); factory/data/craft-pages.yaml (common); forge/mechanisms.json (assignments and free rows); forge/owner-words.yaml (W-615LOQ, W-641LOQ).

Not done
- No git history read (this role has no shell), so no commit ids for NK or A47-A50 landings. Landed status is from file content only.
- Byte count of assignments.yaml not measured; the 9132-byte figure is unverified.
- Resume path (A47 K1) and failed path-write report (A50 K2) not traced through code.
- W-656LOQ text not read (grep hit only). The L-427PKP examples 10-11 (A50 owns) were not checked against the spec text.
- The digest is longer than the 2,000-character final-message cap, because the DoD asks for a verdict per key (12 keys plus L-474LOQ) and a trail.
