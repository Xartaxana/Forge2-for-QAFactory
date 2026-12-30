# Re-review t-11000AQF: fix round of the tools topic

Head ae79ac5e, fix diff 931d0799..ae79ac5e. Scratch: `/tmp/claude-0/s/045743435767/scratchpad/t-11000AQF-c2`.

VERDICT: fit_with_fixes. Blocking findings: 0. Fixes in this round: N1, N2 and the folds V1 to V4, all in test files.

## Verdicts

F1: fit -- fixed word for word (the verifier's script text equals the prescribed one); no logic beyond it
F2: fit -- fixed word for word (string comparison with the prescribed text: equal); test_check_base_red also asks for `git fetch origin`; no logic beyond it
F3: fit_with_fixes -- the code is as prescribed in all seven tools, nothing beyond it; the assertions count line starts (see dev) and leave one behaviour unguarded (N1)
F4: fit -- fixed word for word: file deleted, import and READERS row as prescribed; no logic beyond it
flaky: fit -- 0 red of 60 runs of forge/tests/test_log_signature.py on ae79ac5e
dev: fit -- all three right: (1) no noqa: with `# noqa: E402` on the line suppress exits 1 (`worklist.py::noqa::x5 found`), without it lint and suppress both exit 0; (2) a literal count of `door:` fails exactly six right rows (test_raises 4, test_universality_raises 1, test_range 1), because `RESOLVE_DOOR` stands inside a finding; (3) `signed` in the message is not needed: git's failure raises `Cannot` in `ss.git`, the control proves the verifier prints, and the builder's flag mutant fails the pre-push row, so HEAD~1 is the signed commit
volume: fit_with_fixes -- V1 to V4 fold 9 added lines and 3 old ones with no kill lost; with N1 and N2 included the branch goes from +101 -16 to +97 -21 test lines; code stays +27 -8
doors: fit -- all nine checks: exit 1 with exactly 1 door against the moved main, exit 0 with 0 doors against their own HEAD (table below)

## Findings

**N1, not blocking, this round. forge/tests/test_budgets.py:148 and :362.** "None on a red of other findings" is promised by F3 and no row guards it. Surface: the condition before the door print.
- Probe: size_ratchet.py `if any(codes[-2:]):` to `if any(codes):` survived test_raises. ratchets.py `if code:` to `if code or red or stale:` survived test_universality_raises.
- Wrong output it would let in: a file over its ceiling, or a new unlisted name, tells the author to merge main.
- The code is right today. ci.py check and rule_cuts.py print base findings only, so they have no such case; worklist, carry and price are guarded.
- Fix, five edits in test_budgets.py:
  1. in `repo`: old `("ratchet-raise: budgets.json factory_code -- W-1", ceil(factory_code=None), {}))]` new `("ratchet-raise: budgets.json factory_code -- W-1", ceil(factory_code=None), {}),` and a next line `        ("over its ceiling", ceil(factory_code=None, rules_worker=1), {"CLAUDE.md": "ab\n"}))]`
  2. after the row `(13, 12, 0, 0, "", "new:"),` add `    (14, 13, 0, 1, "value 3 > ceiling 1", "door:"),  # red, but no base finding`
  3. in `uni_repo`: old `("m", older), ("m", clean)])` new `("m", older), ("m", clean), ("m", state("a = 'pytest'\n"))])`
  4. after the row `(10, 9, 0, "", "basis"),` (with its comment) add `    (11, 10, 1, "factory/tools/y.py:1", "door:"),  # red, but no base finding`
  5. in both tests: old `count("\ndoor:") == (c == 1), o` new `count("\ndoor:") == (c == 1 and hasnt != "door:"), o`
- Tried: 139 passed; each of the two mutants now fails exactly its new row.

**N2, not blocking, this round. forge/tests/test_refs.py:190.** Edge S4 (no refs.json at the base: born, no door) has no guard: `if doc is not None` to `if True` in refs.py leaves 93 passed. The behaviour is from before this fix round; it is named because it is the same unguarded side of the door.
- Fix, one line: old `or code == 1 and ("--base" in args` new `or code == 1 and "new legacy" not in says and ("--base" in args`. In the comment one line above: old `against no base` new `against no base (S4: born)`.
- Tried: 93 passed; the mutant fails the row `new legacy row lists` only.

## Folds (exact edits, tried together with N1 and N2)

**V1. test_log_signature.py, 5 added lines.** Delete the function `raises` (3 lines) and the two blank lines after it. Old `    "ratchets": raises,` new `    "ratchets": lambda d, base: ratchets.judge_raises(d, base, "f.json", {"k": ("k", ("word",))}, print),`. capsys already collects the output. The mutant without the flag in ratchets.py still fails `[ratchets]` alone; 30 further runs, 0 red.

**V2. test_refs.py, 1 added line and 1 old row.**
- Delete `import worklist`; `worklist.BASE_DOOR` becomes `refs.ratchets.ci.BASE_DOOR` in both places.
- Delete the row `(dict(HEAD[0], **{"@base": BASE}), HEAD[1], ["check", "--base", "HEAD"], 1, "gains token " + P3),`: the next row runs the same input. Its text stays checked by the FORGE_BASE row above it (mutant `gains token` to `gains`: that row fails).

**V3. test_score.py, 1 added line and 2 old checks.**
- Delete `import worklist`.
- Delete `    assert price.check("HEAD", p) == [A.rstrip()]` where it stands directly before `monkeypatch.setattr(price, "RATES", p)` (the other one, after `os.remove(p)`, stays). In the line after the monkeypatch: old `capsys.readouterr().out.endswith(A + worklist.BASE_DOOR + "\n")` new `capsys.readouterr().out == "rate row changed or removed: " + A + price.ratchets.ci.BASE_DOOR + "\n"`.
- Delete `    assert price.check("HEAD", p) == []` directly before the last assertion of the test. In that assertion: old `worklist.BASE_DOOR not in capsys.readouterr().out` new `capsys.readouterr().out == "rates: append-only holds\n"`.
- The whole output is now compared, so both deleted checks are contained in it. Mutants: no door on red, a door on green, a changed finding text: each fails this test.

**V4. test_carry.py, 2 added lines.** Delete the two blank lines between `TWO = GOOD + R(id="XX-2")` and `# door: the dispatch's edge K2`. Lint exits 0.

Nothing else folds: the remaining rows are one per reader and one per door, as the Lead ruled; carry's repeated-id row and worklist's `two` and merge-loss clauses each hold a side no other row holds.
All edits as one patch: `/tmp/claude-0/s/045743435767/scratchpad/t-11000AQF-c2/edits.diff`; `git apply --check` passes on the reviewed tree. With it: `1301 passed`; lint, suppress and clone exit 0.

## Doors, measured

Clone at ae79ac5e plus one fork commit that gives refs.json a legacy token held by its file (today every legacy row is empty, so refs has no natural case). Main then moved in all nine stores; the branch held one empty commit.

| check | against moved main | own HEAD |
|---|---|---|
| suppress, universality, size, rule_cuts, ci check | exit 1, 1 door each | exit 0, 0 doors each |
| worklist, carry, refs, price | exit 1, 1 door each | exit 0, 0 doors each |

After `git merge` of the moved main no check prints a door. Six exit 0. Suppress, universality and refs stay red with 0 doors: my scratch main dropped rows whose sites still exist, so these are real findings, not base findings.

## Class and standing lines

- class completeness: every reader of `BASE_DOOR` walked: ci, ratchets, size_ratchet, rule_cuts, refs, price (from ci), worklist (`from ci`), carry and test_carry (through worklist, still resolves). The suppress baseline row of worklist.py stays `x4`. The other side of each door condition walked: N1, N2.
- tests: fit_with_fixes -- N1, N2; the red-before lines are failures of rows, not of collection.
- DUPLICATION AND CONSISTENCY: none found: grep of `BASE_DOOR` gives one definition (ci.py) and eight uses in tools.
- CODE QUALITY: none found: at most three lines per function, no new nesting; ci.py imports the standard library alone, as its comment says.
- one road: fit -- no language, project or case name enters a mechanism.
- factory node: n/a -- nothing under factory/ changes.
- otherwise: a base with no file, an unreadable base and a red with no base finding keep their output without a door.
- VARIETY: fit -- no exit code changes. No AR-n is named or found touched.
- ratchet raises: none.

## Spot-checks

- DoD selections rerun: `986 passed`; `8 passed, 269 deselected`; `314 passed`. All equal the builder's.
- Not done: no CI run was read; `git ls-remote origin w/t-11000AQF` is empty, so there is no PR. `tests`, `crap` and vulture on Actions need a draft PR. origin/main moved on to 24e2c6b9; `git merge-tree` reports no conflict.

## Probes (mutate_once.py, reviewed tree, 3 of 3)

- ci.py `print(BASE_DOOR)` to `pass`, test_ci_check: control passed, `outcome: killed` by rows n2, b, a on the door count.
- size_ratchet.py `any(codes)`, test_raises: control 19 passed, `outcome: survived` (N1).
- ratchets.py `code or red or stale`, test_universality_raises: control 8 passed, `outcome: survived` (N1).
- The other mutants above are trials of the replacement texts in my scratch clone `fold`, by a script with byte restore, not runner probes. The reviewed tree is clean at ae79ac5e.

## Trail

- Texts re-read against their question before hand-back: N1 (5 edits), N2, V1 to V4; each was run in the clone. A first N2 text (`do not hold\nrefs: red`) was dropped because it lost the check of `new legacy row lists`; a first N1 row used a file under factory/, which is itself a base finding, and was replaced.
- Read: tools-fix.diff, the first review, the branch diff, the touched functions and their tests.
