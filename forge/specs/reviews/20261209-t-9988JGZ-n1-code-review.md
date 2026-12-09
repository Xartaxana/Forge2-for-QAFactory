# Code review t-9989JGZ: w/t-9988JGZ at de46f0c against node N1 (draft 20261209-one-tracker-p1-3)

## Verdict lines

- N1 diff (worklist.py, worklist-rows.yaml, test_worklist.py): blocker -- one blocking defect (finding 1: `set --question - --resolve` silently drops the stdin question); the rest are fix-before-merge items inside the border; failure_class: capability
- fit to spec (N1 block, section 2, edges): fit_with_fixes -- every section 2 field written, checked and merge-ruled; the edge "OWNER_FIELDS read everywhere an owner field was listed" is unmet at four sites (finding 2); carried widened past the spec (finding 3)
- merge driver (merge3, MERGE_RULES, GROUPS): fit -- all 12 section 2 fields ruled (title_ru..question scalar, milestones/number groups, carried in GROUPS state); old records and one-sided adds traced below
- tests: fit_with_fixes -- two stored-shape rows cannot fail (finding 4); the check side of K-b and doc shape has no row (finding 5)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- feature-id comprehension three times, the key refusal text twice (finding 6); grepped the tokenizer/refusal builder/path resolver: text_check is reused via `judged`, no second path resolver
- CODE QUALITY: fit_with_fixes -- `judged` called twice per key (worklist.py:459), two stale texts (finding 7); no function over 60 lines or 3 nesting levels
- one road: fit -- no language, project or case branch; one writer (worklist.py) for every new field
- factory node: fit -- not a factory node (section 1: no factory/ path reads the store); `project differs` / `free agent` not owed
- VARIETY: fit -- section 1 `variety: none` holds; unknown values are refused/red loudly, none defaulted silently, except finding 1
- architecture: fit_with_fixes -- I1, I3, I4, I5 touched and hold (spot-checks); the commit names none of them by key (finding 8)
- class completeness: siblings.md axis 1 walked: STATE_FIELDS is the only state list (GROUPS, state_fields, cmd_repeat read it; no other copy in forge/**/*.py); OWNER_FIELDS read by agent_fields, field_problems, merge_sources, merge3, cmd_reseal, owner-set; four hand-written flag tests remain (finding 2); neighbours in the same artifact: stale texts at worklist.py:1086 and :1148 (finding 7)
- probe: none -- no runner with `--root` exists in forge 2 (tool: none yet); the survivors of finding 4 are shown by a pure-function evaluation instead (Spot-checks)
- ratchets/CI: not read -- the branch is not pushed (non-goal: no push), no CI run exists; the crap-ratchet list the builder dispatch's duties asked for is not in the attached layer (request, finding 8)

## Findings

1. BLOCKS. worklist.py:505-517 `question_value`: with both `--question -` and `--resolve`, line 513 rebuilds `q` from `rec["question"]`, discarding the stdin object. Input: a record holding `{"text": "old"}`, `set L-x --question - --resolve r` with stdin `{"text": "new"}` -> stored `{"text": "old", "resolved": "r"}`, exit 0, the new text lost with no word. On a record with no question the same pair is refused "--resolve needs a record that holds a question" although one was given. Surface: two flags writing one field. Neighbours walked: `--title-ru`/`--note-ru`/`--feature`/`--stage` write distinct fields (no clash); `--milestones` with owner-set is one flag. Fix (no new logic): at the top of `question_value`, `if a.question is not None and getattr(a, "resolve", None) is not None: raise Refuse("pass --question or --resolve, not both")`, plus one battery row `S("--question", "-", "--resolve", "r")` stdin `Q()` -> 2, "not both".
2. Fix before merge. Axis 1 / the dispatch edge "OWNER_FIELDS read everywhere an owner field was listed": worklist.py:561, :676, :686, :700 test `a.priority or a.release or a.milestones` by hand; N2's next owner flag must find all four. Fix: replace each with `any(getattr(a, f, None) for f in OWNER_FIELDS)` (equivalent today: `number` has no flag, every flag value is a non-empty string).
3. Fix before merge. worklist.py:962: `(answer if question else commit) or carried` lets `carried` stand for a question's `answer`; the spec (section 2 carried row; E16) says it stands for done's commit and held's probe/redecide. Input: `{"kind": "question", "state": "done", "carried": "forge/board/plan.json@abc1234"}` with no answer -> record_problems `[]` (evaluated). Only import writes carried, on build records, so the widening serves no writer and greens a hand edit the spec makes red. Fix: `"done": rec.get("answer") if rec["kind"] == "question" else (rec.get("commit") or rec.get("carried"))`.
4. Fix before merge. test_worklist.py:884-891: `good` carries a source for `number` only, so `probs(milestones=[])` and `probs(milestones=["a","a"])` also yield "milestones: field without a source"; a legal `["a"]` gives the same non-empty list (evaluated), so `!= []` passes with field_legal's `bool(v)` and duplicate clauses deleted -- the section 2 cells "stored [] red", "stored duplicate red" are unguarded. Fix: line 884 `owner_source={"number": PANE, "milestones": PANE}, history=[{"field": "number"}, {"field": "milestones"}]`, and assert `probs(milestones=[]) == ["milestones value [] unknown"]` and the same text for `["a", "a"]`.
5. Fix before merge. No row reaches the check side of K-b or doc: `xref_problems` (dropped/unknown milestone key, key not unique, key equal to a record id), the check text "a milestone record carries no milestones" (worklist.py:946) and `doc_problem` have zero rows (Grep `live milestone|not unique|is a record id|carries no milestones|not relative` over the test file: only the comment at :866, the positive control). Section 2 marks each cell "refused / red"; only "refused" is tested. Fix: rows inside test_title_required_and_carried_and_stored_shapes through `wl.record_problems(rec, rows, root, recs)` with expected texts from the code's refusal strings: a card naming a dropped milestone's key, two records sharing a key, a key equal to a record id, `milestones` on a kind-milestone record, `doc="/x"`, `doc="forge/x"`, `doc="x"*201`.
6. Fix before merge. Duplication: the feature-id list is built at worklist.py:155, :528, :929; one helper `feature_ids(rows)` (or the epics list) for the three. The key refusal text is spelled at :499 and :934; one constant. "a milestone record carries no milestones" at :390, :720, :946 is the writer/check pair the file uses elsewhere (accepted), but :390 and :720 are one writer test in two writers -- move it into a shared spot with the `known_milestones` call (both call `field_value` right after).
7. Fix before merge. Stale sibling texts after the widening: worklist.py:1086 still prints "no committed list: priority and release not judged" (the body now judges OWNER_FIELDS); :1148 docstring "both sides changed to one priority or release". Reword both to the four fields / "an owner field". Also :459 calls `judged` twice per key; bind it once.
8. Not blocking. The commit names no invariant of section 1 by key (it touches I1, I3, I4, I5: all hold); the builder dispatch's duty "report the complexity of every function you touched from crap_ratchet.py --list" has no line in the attached layer. Request: the fix round's commit or hand-back names I1/I3/I4/I5 and attaches the crap list for the touched functions.

## Builder deviations (opinions; the decision is the Lead's)

- A live milestone = a milestone record not dropped: agree. Section 2 and E4 say "unknown or dropped key"; treating done milestones as live keeps every card of a finished milestone green. Seam note for N2: `milestone_order` is spec'd over non-closed records, so a card naming a done milestone stays green but reads as absent in `queue_key`; the word "live" in N1's texts (`unknown milestone ...; live:`, "not a live milestone key") then means less than N2's -- N2 should reuse `known_milestones` or say why two sets.
- doc shape rules: partly. Prefix `/` and `forge/`, length and control characters follow section 2. The `..` clause (worklist.py:893) goes beyond "shape only": the rows file's own epic `exam` source and six plan.json `refs[].source` use `../measure/...` as a forge-relative form; no plan.json task `source` holds `..` today (0 of 332, my count), so nothing breaks now. Recommendation: drop `or ".." in doc.split("/")`, or keep it with a stated reason; not blocking.
- carried stands for done's answer on a question record: disagree, finding 3.
- set --question - on any kind (add on kind question only): agree. Section 2's writer column names `set --question -` with no kind, and C7's ten task lines hold questions, so a question on a non-question record is legal data and `set` is its road.
- --resolve refused with no question: agree, it is the spec's own text (N1: "refused with no question"); finding 1 is the combined-flag case it misses.
- record_problems and agent_fields gained a parameter: agree. All callers updated (check, reseal; add, set); `recs=None` skips only the cross-record checks and is used by test callers only.
- reseal refusal text widened: agree, it matches its body (OWNER_FIELDS + both source dicts); the neighbour print at :1086 was left behind (finding 7).

## Seam and class notes

- N2 must keep: OWNER_FIELDS/STATE_FIELDS as the only lists; `field_value(f, raw, known)` as the one flag parser; `known_milestones` (or its replacement) as the single milestone-key set; GROUPS["number"] already exists, so N2's place_number writes need no merge change.
- E9 stays as the spec says: a branch cut before N1 refuses ("no merge rule") on any new key -- loud.

## Spot-checks

- Merge, old record: base/ours/theirs without new fields -> the key loop sees none; groups milestones/number give all-MISSING tuples, `pick` returns them, nothing written; state group with `carried` MISSING alike. One side adds title_ru: `pick(M, "x", M)` -> "x". Both sides add different title_ru -> "changed on both sides".
- Merge, milestones group: base without, ours `["a"]` agent sa, theirs `["a"]` owner W-1 -> `pick` not ok, `vo[0]==vt[0]`, `w=1`, ours' owner member MISSING -> theirs; merged owner_source `{"milestones": "W-1"}`, agent_source emptied and deleted (matches the test). Different values -> "milestones: changed on both sides". merge_sources' `rest` excludes OWNER_FIELDS, so `owner_source.number` is not "no merge rule". Lists and dicts compare by `==` in tuples; no hashing.
- I5: `{title_ru, note_ru, feature, milestones, number, stage, key, doc, refs, owner_ids, question, carried} - set(MERGE_RULES)` = `set()`, `"carried" in GROUPS["state"]` True (evaluated).
- I4: no hunk touches SCHEMA, seal_of or render (diff read).
- I3: agent `set --milestones` after `owner-set --milestones` refused (test row); base_problems iterates owner_source keys generically, so milestones/number are guarded.
- STATE_FIELDS copies: Grep `"probe", "redecide"|"reason", "commit", "answer"|("priority", "release")` over forge/**/*.py: 2 hits, both the new constants (positive control: the constants themselves).
- foreign_write.py:603 gates on `owner-set` plus `--by pane` regardless of other flags: covers `--milestones`.
- Hygiene: LF before and after in all three files (0 CR, `grep -c $'\r'` on HEAD and origin/main).

## Trail

- Read: CLAUDE.md; .claude/agents/critic.md; hdr11.txt, hdr10.txt, n1-witness.txt (whole); draft sections 0-3 (N1, N2), 4, 6, 7; the whole diff `git diff origin/main...de46f0c`; worklist.py 339-404, 864-990, 1095-1240; test_worklist.py fixtures (45, 463, 486); foreign_write.py (grep).
- `git status --porcelain` (wt): empty before and after; merge-base = origin/main = 26a5e76.
- Control run (wt): `python -B -m pytest forge/tests/test_worklist.py -q` -> `163 passed in 11.14s`.
- Pure evaluation (python -B, import only, no file written): `ms [] -> ['milestones value [] unknown', 'milestones: field without a source']`; `ms [a] legal no source -> ['milestones: field without a source']`; `done question carried no answer -> []`; `question+resolve -> {'text': 'old', 'resolved': 'r'}`; `doc ../measure -> doc '../measure/seeded/EXAMS.md' is not relative to forge/`.
- plan.json count (python): task `source` 332, with `..` or `forge/` prefix 0; `refs[].source` with `..` 6; refs members all `(id, source, title)` 423.
