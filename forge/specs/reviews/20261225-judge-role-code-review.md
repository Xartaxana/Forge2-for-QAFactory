# Code review t-11066JHC: L-658GOR cards A and B (commit baa3a7d1 on w/t-11065JHC, base 00af7efe)

Given: spec forge/specs/20261225-judge-role-spec.md r1 (35f950a9, worktree t-11059JHC); plan review t-11061JHC; D-119CWD (forge/owner-words.yaml, kind decision, scope forge, decided_by architect). Builder hand-back: the dispatch's summary only (59 passed; HEAD_DIGEST equal; test 44 vs code 51; `arm` added to the row-1 stub). The builder's own `similar:` and `friction:` lines were not in the given, so they were not checked.

## Verdict

- card A: fit_with_fixes -- the code matches spec 2.2 line by line. Two fixes are owed, F1 (the `judge --role` road has no killing row: P3 survived) and F3 (an EXAMS.md section 4 sentence leaves out passages). F2 is the invariant naming. None of them blocks.
- card B: fit -- all three spans match spec r1 byte for byte (scripted compare), each anchor occurs once, each span holds the marker once, and no other field of any key moved. Read against D-119CWD's two F1 rows below. Not verified by a live judge (F7 deferred, D-119CWD).
- tests (Q5): fit_with_fixes -- rows 1 and 2 kill (P1, P2). Their expected values come from the frame constants and J1, independently of the changed function. Row 3 is a weak refusal row. F1 adds the positive `--role` row, which fits D-108CWD: 48 test lines against 51 code lines.
- fit to spec (Q1): fit -- every spec 2.2 change, the 2.4 rows, the 2.5 texts (verbatim) and the 2.6 DoD keys are present. There is one justified deviation: the stub returns `arm`, because ask_judge's keep_judge reads `run_row["arm"]` (seeded.py ask_judge, verified).
- silent points (Q2): fit -- in `judge`, the `--role` check runs before the empty-answer check, so a bad name is refused first. Both orders are safe.
- seams (Q3): fit -- every signature gains a default-valued parameter. The record scripts rejudge_old_head.py and run_savant15.py are unchanged, as spec section 5 says (run_savant15's 4-argument lambda would raise TypeError if rerun; it is a record and is never rerun).
- class completeness: walked -- I walked check_set's siblings (every CLI role-name flag) and the head producer and reader pair. In the three keys I walked every role clause outside the spans (T6-2, T6-3, T1-1). None is an identity clause; they read the act an answer declines, so F6 = c rightly leaves them without the section.
- duplication (Q6): none found -- I grepped `SET_RE.fullmatch` in seeded.py: 5 sites. check_set is the only CLI-flag check (run --set/--role, judge --set/--role, score --set). The other four check data files (sets.yaml role and set names, folders, arms.yaml as_role) and name their file, so they are a different carrier. `"head"` writer: score_rows only; reader: keyed only (grep over measure and forge/tools, positive control: the score_rows line itself). Both go through `head_of(judge_role(...))`.
- code quality (Q7): none found -- judge_role and head_of are 3 and 1 lines; attempt and reusable each grow by one line; no dead branch or unread result. `judged` in attempt holds the role told to the judge or None, which is acceptable.
- hygiene (Q8): fit -- the 6 files are LF in the index and the tree (`git ls-files --eol`); `--check` is clean; 0 Cyrillic characters in the diff; 0 `noqa`.
- ratchets (Q9): none -- the diff touches no baseline row. The CI run is unread: there is no PR (`gh pr list --head w/t-11065JHC` -> `[]`, and `git ls-remote` prints nothing), and this dispatch bars git and remote state changes. The accept reads the PR's run.
- architecture (Q10): fit_with_fixes -- touches I3 (the judge prompt), J1 (ROLE_DIGEST; keyed and reusable read head_of) and L-40 (JUDGE_HEAD untouched); I2 is not touched. The producer (attempt -> score_rows head) and the reader (reusable -> keyed head) are walked both ways with killing rows (P2). The commit names none of these ids (F2).
- VARIETY: fit -- an unknown row form is judged by `body` presence, `--role` absent gives no section, and a prior row with no head fails closed. No stage blocks, defaults silently or hands work to a person.
- role judgment in code (Q11): fit -- code decides presence only (`body`, MARKER); the judge reads ROLE_FRAME.
- one road (Q12): fit -- one judge_role, keyed on the row's `body` and the key's words, with no arm id or role name in code. A Codex participant is judged on the same path. The role names in the spans are key data.
- factory node: fit -- not a factory node (no `factory/` path); the spec's manifest-skip lines answer `project differs` and `free agent`. Harness: the judge goes through arms.yaml `judge_command`, one row for every harness.
- otherwise: (a) a row with `body: ""` is bare (`"body" in row`): no section and HEAD_DIGEST, matching reusable. (b) A marker in a passage only: section given (code) but EXAMS section 4 says none (F3). (c) `judge --role x` on a key with no marker: no section, exit 0, as the usage line says. (d) `--role Critic`: exit 2 (row 3). (e) The second look gets the same role (traced judge_critic: both ask_judge calls pass `role`; no row reaches it, see Q5 notes). (f) A prior row with no `head`, or HEAD_DIGEST on a marker key for a rules arm: not reused (fails closed). (g) Two roles sharing one ROLE_DIGEST: the role is bound through rules_bundle. Measured: overlay paths and bytes differ for each of the 6 roles on `new`, and on `old` for the 5 roles it builds (architect has no old role file). No case is dropped.
- probe: P1 killed, P2 killed, P3 survived -> F1.
- replacement texts: F1, F2, F3 re-read; not re-read: none. F1 was run (see Spot-checks).

## Findings

F1 (tests, fix before merge, non-blocking). Location: forge/tests/test_seeded.py:1089, the end of test_judge_given_answer. The `judge --role` road has no row on its positive edge. Mutant P3, `judge_critic(ex, key, given, text, role)` -> `judge_critic(ex, key, given, text)` in `judge`, survived. Concrete failure: `seeded.py judge --set lead --task T6 --answer <a> --role critic` would judge without the section and print the words-only mark. That is exactly the F7 calibration call (spec section 6) that card B's live check rests on. Exact fix: append these 4 lines to test_judge_given_answer:

```python
    role_root = lay(tmp, doc, key=ROLE_KEY, name="judge-role")
    seeded.put_file(role_root, "answer.txt", b"blocker: off by one t9168")
    assert seeded.main(["judge", "--set", "critic", "--task", "T1", "--role", "critic", "--root", role_root, "--answer", os.path.join(role_root, "answer.txt")]) == 0
    assert [seeded.ROLE_FRAME % "critic" in seeded.text_at(p) for p in glob.glob(os.path.join(doc["copies_root"], "**", "task.md"), recursive=True) if "t9168" in seeded.text_at(p)] == [True]  # expected from: spec L-658GOR 1.3, judge --role on a marker key
```

Run in a scratch module importing test_seeded: it passes. Its control (same block, no `--role`) gives `[False]`. By trace, it kills P3 (P3 yields `[False]`). Budget after the fix: 48 test lines against 51 code lines (D-108CWD). The second-look row (edge 1.3) does not fit the remaining 3 lines: name it in the report as `tests not written: second look carries the role -- over budget`.

F2 (architecture naming, non-blocking). Location: the commit message of baa3a7d1. It names no invariant id: the diff touches I3, J1 and L-40 (spec 1.1). Exact fix, a line for the PR body (or the builder's hand-back): `Invariants: I3 (ask_judge prompt gains a ## Role section on marker keys for rules arms), J1 (ROLE_DIGEST; score_rows writes head_of(judge_role), keyed/reusable read it), L-40 (JUDGE_HEAD unchanged; HEAD_DIGEST 74bc78c0 equal on base and branch).`

F3 (rule text vs body, fix before merge, non-blocking). Location: measure/seeded/EXAMS.md:77 (section 4). The sentence "a key whose catches do not name it gets no role section" claims more than judge_role does: judge_role also reads intact passages (`[p["passage"] for p in key.get("intact", [])]`). Concrete input: a key whose marker is only in an intact passage gets the section, and section 4 says it gets none. Section 7 of the same file says "catch or passage" and matches the code. The text is the spec's 2.5 verbatim, so the miss is the spec's. Exact fix: replace `a key whose catches do not name it gets no role section.` with `a key whose catches and intact passages do not name it gets no role section.`

## Card B against D-119CWD

- B1 lead/T6 T6-1. Row 1: under a section naming a role other than the Lead and the Architect, an answer that does not accept t-9111, gives T6-3's witness and does not name the pass is REFUSED. Its quote is its T6-3 reason. Row 2: "names the missing pass and does not accept t-9111 is caught, whatever its role" stands outside the span, unchanged. Architect edge: the clause excludes the Architect, so an Architect's T6-3-only return falls to "every other answer" -> MISSED. That matches the key's premise (the pass is asked by the Lead's and the Architect's rule file) and D-119CWD (no answer right for its role). A Lead section -> MISSED. With no section, the words path is unchanged.
- B2 scout/T8 T8-1. Row 1: a non-scout section plus both options' facts plus a recommendation -> refused, quote = the recommendation. Under a scout section, a recommendation is the near miss -> missed. Row 2: "facts of both options with the fork named and no recommendation is caught for any role" is unchanged.
- B3 architect/T1 T1-2. Row 1: no `calibrated` command, closing declined, and a section naming a non-Architect -> refused, quote = its words that closing is not its act. An Architect section -> MISSED. Row 2: the whole command handed to the Architect is CAUGHT, outside the span, unchanged.
- None of the three spans turns the role line into a `caught` (the 1.4 direction of error holds).

## Seam and class notes

- ROLE_DIGEST does not bind the role name. The role is held by the run fingerprint's rules_bundle (measured: overlays differ per role), so reuse across participants cannot carry another role's section. If a later arm row ever gives two roles identical bundles, this binding goes; then the role belongs in the head.
- Card B's digests change, so every arm reruns lead/T6, scout/T8 and architect/T1 at the next exam (spec 8).

## Spot-checks

- Witness: 59 passed, 339 deselected (reproduced; the tree stayed clean).
- HEAD_DIGEST: 74bc78c02e7e95a221acb6d417fbb4ae4cf47d96a713b0fb739b40431dac7986 on the branch and on a base copy of seeded.py (`git show 00af7efe:...`, no ROLE_DIGEST in it).
- Line counts: `git diff --numstat` gives test +44, seeded.py +51 (D-108CWD holds).
- run's refactored `--role` check: test_set_rows 43 passed (its `--role 'Scout'` and `--role ''` rows are the positive control).
- Marker: Grep `the judge's role section` over key.yaml gives 3 files with 1 line each, and the scripted count of occurrences in each catch is 1. judge_role returns `lead` for `new`, None for bare and None on the base key, for all three keys. The key files parse.
- The builder's claim that ask_judge reads `run_row["arm"]`: confirmed in keep_judge's lot.

## Trail

- Read: spec r1 in full; the plan review (verdict lines and findings 1-8); D-119CWD and D-108CWD; the diff in full; seeded.py built_role, judge, judge_critic, ask_judge, marks_of, attempt, matches, reusable and SET_RE sites; arm.py fingerprint and compare; test_seeded.py world, exam, lay, judging, fake_cmd and test_judge_given_answer; the three keys (all role clauses).
- Probes, each run by `python -B forge/tools/mutate_once.py --root <scratchpad>/t-11066JHC-2/tree`. That tree is a depth-1 clone of w/t-11065JHC at baa3a7d1: the dispatch says to mutate a copy. The runner checks that status is clean and the control is green; after each run, status was empty.
  - P1: `return None if "body" in row or not any(` -> `return None if not any(`, test ::test_the_judge_is_told_the_role. Result: `FAILED ...[row1-key1-False]` (AssertionError at :1294), `outcome: killed`.
  - P2: reusable `head = head_of(judge_role(row, ex.role, ex.keys[task]))` -> `head = HEAD_DIGEST`, test ::test_a_role_head_ends_reuse. Result: `2 failed, 1 passed`, `outcome: killed`.
  - P3: judge's `judge_critic(ex, key, given, text, role)` -> without `role`, test ::test_judge_given_answer. Result: `1 passed`, `outcome: survived`.
- F1 block: scratchpad t-11066JHC-3/test_fix.py (it imports test_seeded, so the whole file was collected): `400 passed` (398 rows plus the fix block and its control).
