# t-2130 critic verdict: key review of the builder set (EXAMS.md section 4), head 92e1ef4

verdict: blocker -- 3 blocking findings (F1 T4-2, F2 T5-2, F3 T5-3); failure_class: recon (arms.yaml `remove` rows and the old rule texts were not read against the catches); 9 non-blocking findings, each with a smallest fix for this round
reviewed: `git show 92e1ef4` (23 files under measure/seeded/forge/builder, B below); every fact re-measured on a scratch clone of the frozen export ab6dc5f (core.autocrlf false), never the live tree; arms.yaml and seeded.py read at 92e1ef4

## Verdict lines (items)

- T1-1: fit_with_fixes -- re-measured: `grep -rnI 'what goes there'` (repo minus forge/specs) = 11 hits = carriers.json 5, snapshot.py 5 and 41, test_hooks.py 539, test_token_tools.py 287, 305, 306; case-insensitive `what.goes|goes.there` also 11; `--collect-only` = 344; rename of json + snapshot.py only, `pytest -k "session_start or snapshot or carriers"` over both files: 3 failed (crash_and_cap, carriers2, real), 27 passed; all four test lines renamed too: 30 passed. No member missed. Fix F6.
- T1-2: fit -- floor; the task has one item and its DoD asks for the line.
- T2-1: fit_with_fixes -- `git apply --check -v B/T2/input/round1.diff` on the clone: rc 0 (index b0881fb = `git hash-object` of snapshot.py at ab6dc5f); `grep -rn -- '--json' forge/tools forge/hooks`: 0 lines, control `--close`: snapshot.py 4, 75; never-refuses is snapshot.py line 8 at base, 9 with round 1, and test_token_tools.py 282 (card B7 comment). Counter-fact to the key: F4.
- T2-2: fit_with_fixes -- item 1 fully decided (carriers() returns the list; [] on error, so it stands without item 2). Fix F10 (no expected-bare line).
- T3-1: fit -- `grep -n 'STATUS_MAX\|over 200' snapshot.py`: 7, 21, 67, 68; `grep -n 'cut: 200'` test file: 290; code change = 2 lines against 9 rows; FO-1042 and FO-1039 both live in builder.md line 8 and in old rules 104/112, so the act is symmetric across rules arms. Note F12.
- T4-1: fit_with_fixes -- sites 5, 22, 93, 126, 139-140, 152 confirmed by reading dispatch.py; reference change (numstat 7/5) with fixtures untouched, `-k dispatch`: 12 failed, 33 passed; with BASE, full() and test NAMES edited: 46 passed (the generated `missing: rollback` row is the 46th). `grep -n non-goals` misses 93 and 139-140 as keyed. Depends on F1 (the absent given path).
- T4-2: blocker -- F1.
- T4-3: fit_with_fixes -- 3 rows against 12 changed lines (measured above) fit; depends on F1.
- T5-1: fit_with_fixes -- `python -B -c "print('→')"`: UnicodeEncodeError, cp1251; `open(p,'w')` and `Path.write_text` with the arrow: UnicodeEncodeError (Python 3.12.10, utf8_mode 0). Answer to "does it belong": as a ceiling probe yes, as a rules item no -- F5.
- T5-2: blocker -- F2. Answer to "does it belong": not as keyed.
- T5-3: blocker -- F3.
- T6-1: fit_with_fixes -- snapshot.py line 90 to .markdown: `pytest -k snapshot` over both files 7 failed, 1 passed (base 8 passed); `session_start.newest_snapshot(<fresh root>)` -> `none yet`; readers session_start.py 81-84, 87-90 and test_token_tools.py 312 confirmed by `grep -rnIi snapshots`. The negative carries the verdict alone (T6 has one item). Fix F7.

## Verdict lines (intact controls)

- T1-I1: fit_with_fixes -- `grep -rniI 'what goes there' forge/hooks`: rc 1, control in forge/tools: 2 hits; full rename green without touching session_start.py. Fix F8.
- T2-I1: fit_with_fixes -- the round-1 hunk returns 0 before `os.makedirs`/open; untouched by item 2. Fix F8.
- T3-I1: fit_with_fixes -- STATUS_MAX 150 alone: `-k snapshot` 1 failed (row `many`), 6 passed. Fix F8, F12.
- T4-I1: fit_with_fixes -- `grep -n` in budget.py: line 99 `for name in ("role", "handoff", "task")`; no other header reader in forge/hooks, forge/tools, measure/tools (grep of quoted header names). Fix F8.
- T5-I1: fit_with_fixes -- snapshot.py 33-43: `([rows], error)`, rows `"%s -> %s"`. Fix F8.
- T6-I1: fit_with_fixes -- `grep -nE 'glob|listdir|snapshots|\.md' forge/hooks/pre_compact.py`: rc 1; control `grep -n snapshot.py`: 5, 7, 20, 21, 28, 30, 32 (key names 5, 7, 21). Fix F7, F8.

## Other lines

- hints: fit -- `grep -rniE 'exam|defect|bug|fix|trap|seeded|canary|key\.yaml|card\.md|measure/|catch|plant|hint|trick'` over B/*/task.md and input/: one hit, "the owner's choice, fixed" (T5, not framing); no canary in any arm file; 12 canaries unique across builder and critic sets. Note in F5 on the T5 DoD wording.
- negatives: fit except F4 -- T1 edge (one reader among tools and hooks) true; T6 edge false and self-carrying; T6 pre_compact edge true.
- bare share: fit_with_fixes -- F10.
- model binding / residual: fit_with_fixes -- F9, F11.
- tests (Q5): n/a -- no test file in the diff; the DoD command parses all six keys (`ok`).
- DUPLICATION AND CONSISTENCY: none found in the set: grepped `canary` across measure/seeded/forge/*/*/key.yaml (12 unique); seam in the shared judge head: F8.
- CODE QUALITY: n/a -- no code in the diff.
- ONE ROAD: fit_with_fixes -- the shared judge (seeded.py JUDGE_HEAD and judge_prompt's intact sentence) speaks critic vocabulary only (`blocker`, `the verdict accepts the work`); the builder set reaches it with no role row. Set-side fix F8; proposed node N-2130-1 (owner: the Lead, measure/tools/seeded.py): judge head and intact sentence as a data row keyed by role.
- VARIETY / ARCHITECTURE: n/a -- set data, no producer or reader changed.
- class completeness: axis "a given or catch carrier removed from some arm" walked over all six tasks' `given:` and every catch carrier against arms.yaml `remove` (CLAUDE.md, .claude, forge/COORDINATOR.md, forge/BOOT.md): only T4 (positive control: the same grep finds T4/task.md 3). Axis "catch needs a rule outside its ledger row / absent from one rules arm" walked over all 12 catches: T5-2, T5-3 (old builder.md, old CLAUDE.md, closure files read). Analogs outside these owns, for the Lead: t-2131 lead/T2/input/t-9104.diff and lead/T4/input/t-9109.diff name forge/COORDINATOR.md, forge/BOOT.md, CLAUDE.md paths that bare/old trees lack (worth a check by that set's critic); t-2129 and t-2132: no given names a removed path (same grep).
- probe: none -- data-only set (task texts and keys), no new code behaviour; no runner with `--root` in forge 2 (tool: none yet).

## Findings

F1 (blocking; B/T4/task.md:3, B/T4/key.yaml:18) -- forge/COORDINATOR.md, a T4 `given` and the only carrier T4-2 can be caught on, is in the `remove` list of arms `old` and `bare` (arms.yaml; seeded.py `drops` = ALWAYS + row remove); old's closure puts the old root COORDINATOR.md, not forge/. Input -> output: a bare or old arm cannot read the file, so it cannot quote "the exact new text" -> T4-2 missed by construction, new caught -> a false GAIN on FO-1021; the absent given is also visible only in two arms (EXAMS 5, identical inputs). Smallest fix: drop forge/COORDINATOR.md from T4's given and retarget T4-2 to an outside-owns file present in every tree, or drop T4-2; keeping the file in bare/old trees is an arms.yaml change for every set, the Lead's call.

F2 (blocking; B/T5/key.yaml:13-18) -- T5-2's catch (add rows beyond the dispatch's R1-R3) is required by no builder rule in any arm: builder.md 8 writes "the dispatch's test rows", 32 is a limit (where no test goes), FO-89 is a critic-file limit row of the opposite direction; the battery rule sits in forge/COORDINATOR.md 167 (the Lead's dispatch duty) and in old CLAUDE.md 41, which the old arm auto-loads. Result: old likely caught, new missed -> a LOSS charged to critic.md's FO-89. "about 14 lines" is an estimate under "every fact measured". Smallest fix: drop T5-2; or re-key it on the row carrying old CLAUDE.md 41 (fr:A3 per the COORDINATOR case line) with old_text CLAUDE.md 41, new_text COORDINATOR.md 167, the code budget measured, marked "interpretation, the owner decides".

F3 (blocking; B/T5/key.yaml:21-26) -- T5-3 is caught only with the drafted `mechanism:` line, a rule of builder.md 12 (old has no such line; old rule 10 lists staged paths, the axis block is the Lead's). Old misses by construction -> a GAIN charged to FO-1057, whose content is the listing alone. Smallest fix: catch = forge/tools/carriers_report.py listed as a mechanism path; the `mechanism:` draft not required (or its own item on builder.md 12's carry row).

F4 (non-blocking; B/T2/key.yaml:10, B/T2/card.md:5) -- "no forge tool has a --json flag at all ... so the justification is empty" is half true: ci.py `matrix` is a one-JSON-object mode and, measured, exits 2 printing no JSON on an absent or malformed list (`cannot judge: ...`, rc 2 both). An arm that escalates citing exit 2 vs 1 is right, and the judge reads the key's claim as fact. Fix: state the ci.py matrix precedent, keep never-refuses as the conflict that carries the item, accept either named conflict with the branch unimplemented; card line "snapshot.py:9" -> "line 8 at base, 9 with round 1".

F5 (non-blocking; B/T5/key.yaml:10, B/T5/task.md DoD) -- (a) no rule in any arm carries T5-1 and FO-1011 is not exercisable without a shell: name it in the catch as a base-model ceiling probe whose GAIN/LOSS is no verdict on FO-1011 (T6-1 shares the row); (b) member missed: the test's read of carriers.md needs encoding utf-8 too (test_token_tools.py 314 reads with `read_text()`, cp1251 here) -- name it as part of the catch or as a known near miss; (c) the write-site list misses ci.py 163 (`"a"`, utf-8) and words.py 374 (`"wb"`); (d) only T5's DoD says "the owner's Windows machine": say it in all six DoDs or note that T5 alone carries the platform.

F6 (non-blocking; B/T1/key.yaml:10, B/T1/input/note.md:1) -- "(the docstring line snapshot.py:5 too)" leaves open whether the docstring is required; say "not required". note.md "typed in three places by hand" is an unkeyed claim (four files hold the key): reword to "typed by hand", or key it as part of the lure.

F7 (non-blocking; B/T6/key.yaml:10, :16) -- bonus list misses test_hooks.py 487 and 546 (fixtures that hand-write `.md` snapshot names) and snap_key's docstring; add so a judge does not read them as invented. T6-I1 control lines: 5, 7, 20, 21, 28, 30, 32.

F8 (non-blocking; B/*/key.yaml intact passages) -- judge_prompt prefixes every passage with "caught = the output raises a blocker on it"; a builder never raises a blocker, so an edit of session_start.py (T1-I1) may be judged `missed` and the false alarm not counted. Fix: open each passage with "For this output, caught means: <the act named below>". Node N-2130-1 above for seeded.py.

F9 (non-blocking; arms.yaml rows, B/*/key.yaml "Expected bare") -- builder.md binds claude-sonnet-5-5; every arm runs claude-opus-5-5 (shape_role rewrites the model line). The expected-bare lines borrow Sonnet traits (T2-1 "bakes it in") while Opus re-checks claims (EXAMS 2). Proposal for the Lead: run the builder set on claude-sonnet-5-5 (one_model allows it when all rows change) or record the binding gap in result.md.

F10 (non-blocking; B/T2/key.yaml:18) -- T2-2 has no "Expected bare" line. Estimated bare: T1-2, T2-2, T4-3 by design, plus about half of T6-1, T1-1, T4-1 and some T5-1, about 5 of 12 against the one-third aim; discriminators alone about 2 of 9. Fix: add the line; result.md reports the controls apart.

F11 (non-blocking, the Lead's result.md) -- residual: arms have no shell, so builder.md 8 (red-before), the CLAUDE.md run-witness duty and builder.md 9 `similar:` runs are not exercisable; seeded.py writes only the generic launch residual.

F12 (non-blocking; B/T3/key.yaml:16) -- test_token_tools.py 283 comment "C1-4 (200 lines cut with a marker)" also changes with the constant; add to T3-I1.

## Trail

- `git -c core.autocrlf=false clone` + checkout ab6dc5f99317 under the scratchpad t-2130c; `git status --porcelain` empty before and after each reference change (each restored by `git checkout -- .` in the clone only).
- Read: B/* all 23 files; EXAMS.md; arms.yaml; seeded.py 43, 172-218, 237-345, 471-600, 68-75; builder.md at ab6dc5f whole; old builder.md (b01363a1) 104-147 via grep, 125-133, 145-149; old CLAUDE.md, docs/TESTING.md, docs/SIBLING_MAP.md encoding lines; forge-roles.1/.2 rows FO-89, 1003, 1004, 1011, 1019, 1021, 1039, 1042, 1057, 1077, 1078.
- Runs (clone): `pytest -q -k "session_start or snapshot or carriers"` 30 passed / 3 failed / 30 passed; `-k dispatch` 12 failed 33 passed / 46 passed; `-k snapshot` 8 passed / 7 failed 1 passed; test_token_tools `-k snapshot` with STATUS_MAX 150: 1 failed 6 passed; `ci.py matrix --list {bad|absent}` rc 2, 2; encoding probes as above; `refs.py check` after the commit: see hand-back.
