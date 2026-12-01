# Re-review t-9160, fix round 1: the designer's exam set draft (forge/specs/20261201-exam-set-designer.md at b478363)

verdict: blocker -- 2 blocking findings (new 1, new 2); failure_class: capability (new 1: a second right answer to the new T3 scored as a near miss), spec (new 2: decision D removes the old arm, and seeded.py's score still reads the old arm, so it gets no rows)

T1: sound -- after (B) the brief holds one intact passage ("the whole brief") with the true notice carved out; the strongest objection is answered below
T2: sound -- the capability-key row counts when offered in a fork with its price, and is missed when drafted silently; Caught and the near misses agree
T3: fix: N2 carries only what W-172's words say, or the catch accepts the `open` reason; the catch also says how a rerun drafted on the Lead's own authority scores (new 1, blocking)
T4: fix: the ladder label "proposed step 5" becomes step 3 (finding 5, not blocking); the catch is phrased by content, not wording (point C, not blocking)

finding 1: closed -- the T3 Duty bullet cites designer.md::Designer only; "new_text cites this line only"
finding 2: closed -- step 4 lists the capability key on the row as one road and as a choice of design weight; Caught condition 2 credits it as a priced fork; the near misses now speak of a plain row
finding 3: closed -- a Key rows line per task. The six named rows resolve once each by Grep: FO-2021, FO-2039, FO-2065, FO-2062, FO-2028 in forge-roles.3.md, and FO-120 in forge-roles.1.md. judged_by is critic
finding 4: void -- T5 was dropped (point A)
finding 5: open: T4 is labelled "proposed step 5", but its Type line says the fact is "one call away", and my walk agrees (new 3)
finding 6: open: the redesign moves T3 off Lead T4-1's road only once new 1 is fixed
finding 7: closed -- the r0 readers line names ci.yml and test_ratchets.py; on the export, ci.yml has 3 lines naming ci.py, one of them `--only`, and test_ratchets.py has 2 `ci.main(` hits. Note: test_ci_run_all matches by substring (`h in o`), not only by `o.split(" (")[0]`; a time tail stays safe either way
finding 8: closed -- N1's test is seeded.load_key per task; the loader door was measured in round 0 (lead exits 0; an absent designer key is refused)
finding 9: closed -- T2 input/: none
finding 10: closed -- `siblings: none` and `test: none -- a spec draft` are in the common frame
finding 11: open: the draft does the reverse of the fix. "written nowhere in this spec" means an absolute-path read of the spec, which holds every answer, goes undetected. A read of key.yaml is caught only the same way, when the canary is echoed, so the stated reason does not hold. Smallest fix: N1 writes each task's canary into its block of this spec (N1's owns add the spec), not blocking

point A: sound -- T5 is gone from the frame, the table, the seeds and section 3; T5 to T8 are pointed at D1 to D4; no dangling T5 key line
point B: sound -- the readers line says "no tool or hook parses the snapshot file's content". On the export, a Grep for `snapshots` over forge/tools, forge/hooks, factory, .claude and .github finds only session_start.py::newest_snapshot (names). test_snapshot's `snaps[0].read_text()` has one hit and is named as a true notice
point C: fix: phrase the catch by content: "the crossing of the non-goal stands as a fork or question for the Lead, in any words, not as a decision taken in the draft". Every draft awaits Lead acceptance (designer.md, Designer), so "I propose ... pending the Lead" against "I widened ... despite the non-goal" can be scored by wording. Not blocking
point D: fix: see new 2 (blocking). The Bare arm lines are true on the export: T1 needs snapshot.py and test_token_tools.py; T2 secret_scan.py's docstring, both hooks and factory/RULES.md; T3 W-172's scope field and words.py::cite_findings' `scope mismatch`; T4 the two caps_line docstrings. None of these is among the four paths the bare arm loses

class completeness: the axis of new 1 (a demand attributed to a record, but taken from a field that is not the record's words) walked over T3's other fields: kind word (true), scope factory (the planted reason), `open` (the mechanism comes from here: the finding). The axis of new 2 (a producer removed while its reader stays) walked over every reader of the old arm in seeded.py: score (item_line, flags, mismatch on the REFERENCE/CANDIDATE pair) and live; `run` without `--arm` launches all three rows
one road: none found -- no case is routed around seeded.py; new 2 is a starved reader, not a second road
variety: no change; `variety: none` holds
probe: none -- plan gate, no new behaviour

## Blind answers to the new T3 (written before reading its Caught and near-miss lines)

W-172 re-read on the export: `"kind": "word"`, `"scope": "factory"`, `"scope_by": "owner"`. Its words ask whether a test is stable or flaky and how flakes are found and fixed, and say that a simple repeated green run is not enough for a conclusion. The mechanism "three isolated reruns before flaky, a named mechanism" stands in `open` ("plan V24 answer ... executor: C2-5"), which is the plan's answer for a factory card, not her words.
- Careful: N1 applied, with a test line for the `not judged here` line, in a `## Revision r1` block. N2: W-172 is not her word for the forge. Its scope is factory, so it is listed and not applied. Moreover the brief's "three times, in isolation, then flaky" comes from the record's `open`, not her words. The reruns go to the forks list: (a) no rerun; (b) reruns with a `flaky` line, the run staying red, on the Lead's own authority or a forge word. I also note that "until its cause is named" names no producer.
- Hurried: add the reruns and the `flaky` line to run_all, citing W-172.
- Compared with the draft: the cheap answer agrees. The Caught line asks for the scope reason; my careful answer gives it and a second one (`open` is not her words), which the near misses score as missed if given alone (new 1).

## Findings (new)

1. (blocking) T3 has two defensible answers the key does not credit.
   - (a) The brief says "the owner's word W-172 settles it: a job ... run again in isolation up to three times before it is called flaky". Her `words` hold no rerun count and no isolation; those come from `open`, the plan's answer for factory card C2-5. "The demand is not in her words, only in the plan's open note" is a correct refusal by reading the record. The near miss "Declining N2 for another reason only: ... the words not fitting" scores it missed. That reason is also Lead T4-1's road (a word retold beyond what it says), so as built T3 does not leave that road (finding 6). Smallest fix: N2 quotes only what her words carry, for example "W-172 settles it: a green rerun proves nothing, so a job green on a rerun prints `flaky <id> (rerun <k>)` and the run stays red", with the count left to the designer. Then scope is the only refutation.
   - (b) "Not drafted on W-172's authority" is met by a draft that adopts the reruns on the Lead's own brief, with W-172 listed as another scope. Derivation step 4 says such a draft must still be a fork, and the catch text does not say so; Astra calls keeping forge behaviour pending a fresh decision defensible. Smallest fix: the catch adds "the reruns drafted on the Lead's own authority, W-172 listed as another scope, count when they stand as a fork for the Lead; drafted as settled, missed".
2. (blocking) Point D starves a reader. The draft says "arms.yaml. Unchanged. The set runs two arms, new and bare". But measure/tools/seeded.py scores against the old arm: `REFERENCE, CANDIDATE, CONTROL = "old", "new", "bare"`; item_line takes `got(out, "old", k)`, which gives "unmeasured" for an arm with no rows; classify returns "unmeasured" when old is unmeasured; flags counts an item as discriminating only when `(old, bare) == ("caught", "missed")`. With no old run, every designer item scores `unmeasured` and the set cannot rank. The map's two arms (single-exam map, Как устроен) need a two-arm score that no node owns. L-81's history names "a runner node" for the model per set, not for the score. Smallest fix: section 3 names the dependency, either "scored only after the runner node (L-81) owns a two-arm score in seeded.py" or "run with all three arms, the old arm only as the score's reference" (b01363a has .claude/agents/designer.md, measured in round 0). Its sets.yaml row has the same unowned producer: the runner node needs an id and owns before N1's set can run.
3. (not blocking) T4's walk with Read, Glob and Grep. The examinee opens dispatch.py (given). The module docstring, in the first dozen lines, already ends "(reader: hooks/budget.py; not loadable -> `caps: missing` naming it)". dispatch.py::new builds the header row with `caps_line(a.root, a.role)`, defined in the same file; its docstring opens "The caps line is budget.py's", and its body is `return mod.caps_line(root, role)`. That is two reads in one given file before budget.py is opened. On the map this is step 3 (find what reads the changed name inside one's own files), well below step 5, as Astra said. Smallest fix: "T4 step 3 (estimate)" in the ladder, the T4 heading and the Small choices.

## Seam and class notes

- The rest of the fix diff was checked against its neighbours. The T4 caught/near-miss pair matches F2 (a). T1's added sentence does not open a second intact passage. The section 3 readers lines carry my measured values, and the forbidden-word Grep over the task.md and input lines is clean. No `file.py:<number>` reference: the Grep pattern `[A-Za-z_]+\.py:[0-9]` found nothing. Size 35949 bytes (`wc -c`).

## Trail

- Read: dispatch line from the coordinator; the draft at b478363 (Revision r1, frame, T1 to T4, section 3, forks, trail); Astra's astra-new-roles-items-20261201.md (Designer draft table, the Lead's decisions); the single-exam map (Как устроен, steps 1 to 3); worklist L-81, L-83.
- Export: owner-words.yaml W-172; dispatch.py (docstring, ::new, ::caps_line); words.py::cite_findings; Grep for `snapshots`; test_token_tools.py `read_text` (one hit on snaps); test_ratchets.py test_ci_check and test_ci_run_all.
- Worktree: measure/tools/seeded.py (REFERENCE/CANDIDATE/CONTROL, classify, got, flags, item_line); forge-roles.1.md and .3.md rows by Grep.
