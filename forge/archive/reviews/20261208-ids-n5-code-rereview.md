task: t-9749 (critic) -- re-review of the N5 fix round on w/t-9741 (worktree /home/user/wt-t-9741), fix diff 935510cd..e9bf53dd, against verdict forge/specs/reviews/20261208-ids-n5-code-review.md (t-9743, F1-F6) and the Lead's F6 ruling in forge/specs/20261208-parallel-sessions-ids-draft.md section 5b.

## Verdict lines

- F1 (first-issue rows dropped the closing quote): fit -- the three rows now expect `'"task": "t-71%s"' % TAG1` (and t-91, t-82), and the `again` assert expects `'task": "t-%d%s"' % (n + 1, TAG1)`, with the closing quote kept. TAG1 is `tag_of("s1")`, BASE's session. Kill by trace: drop `tag` from journal.py::issue's seed-path return, and the output holds `"task": "t-71"`, which does not contain `"task": "t-71<TAG1>"`, so the row goes red.
- F2 (odd-files rows lost the id): fit -- both rows expect `"t-9" + TAGK + "@k"`, with TAGK = `tag_of("k")`. A plain `t-9@k` or a `t-1<tag>@k` no longer passes.
- F3 (tag text three times in journal.py): fit -- TID and the review-name regex are now built from `TAG_RE.pattern`, and `[A-Z]{3}` appears once in journal.py (Grep: one hit, at TAG_RE itself). If someone changes the width in TAG_RE, TID.pattern changes too, and test_task_is_the_issuers_id_pattern goes red against the literal TASK. The pin is now load-bearing for TAG_RE as well. One side effect of moving TID: F7.
- F4 (launch copied): fit -- `launch(root, data, prepared=True, task="t-2109")`. test_a_tagged_id_launches calls it, and the copied body is gone.
- F5 (I1 not named): fit -- the commit names "AR I1, I3, I5".
- F6 (right-hand guard, the Lead's ruling): fit_with_fixes -- both copies end with `(?![A-Za-z0-9])` after the optional tag, as the ruling says. TID.pattern == TASK.pattern (the pin is green). Hook plan(), evaluated in memory: `t-2109KQ` and `t-2109KQZW` give no id, while `t-2109KQZ-plan` and `t-2109KQZ@k` match. Fixes: F8 (one hook row cannot fail), and F9 does not block (a residual against the ruling).
- ids_in('t-77abc') 77 -> 0: fit -- this follows directly from the ruled regex. Neither the tag branch nor the untagged branch can end before `a`, and backtracking the digits leaves `7` ahead, so there is no match. The ruling's words are "a malformed tag ... is read as no id, never as another id", and a lowercase 3-letter tag is a malformed tag. Error direction on the issuer: the guard can only under-count, and under-counting is the unsafe direction for an issuer. It is safe here because every issued id sits whole in its own journal line as `"task": "t-<n><tag>"`, with a quote after it, so the journal maximum still sees it. Measured on the main checkout (scratch script, old vs new pattern): 8 journals, forge/worklist.yaml and forge/owner-words.yaml all keep the same maximum. The one id lost is the dispatch note's own `t-77abc')` (positive control: the script fires on it). The first-issue tracked-files read goes through `git grep -o ... t-[0-9]+`, which prints only `t-<digits>`, so the guard sees a newline there and still counts the id. That over-counts, which is the safe direction.
- border (the fix diff does only what the findings prescribe): fit -- 4 files. Each hunk maps to F1-F6. The only additions are the `_tag`/TAG1/TAGK constants that F1 and F2 need, and two new rows for F6. Nothing outside the findings was touched. Moving TID below TAG_RE is what F3 prescribed.
- tests (Q5): fit_with_fixes -- F8. Expected values come from tag_of and the ruling, and test_tid_has_a_right_hand_guard cites the ruling. No pin on role text and no receipt. Speed: the new hook rows run at about 0.12 s each, and test_dispatch_line.py takes 3.51 s in total.
- DUPLICATION AND CONSISTENCY: fit -- F3 and F4 removed the copies. none found beyond them: grepped `\[A-Z\]{3}` in journal.py (1 hit, TAG_RE) and `tag_of(` in test_token_tools.py (7 hits, one helper). There is no second launch helper in test_dispatch_line.py.
- CODE QUALITY: fit_with_fixes -- F7 (a comment detached from TID). Nothing added over 60 lines or 3 nesting levels.
- one road: fit -- no branch on a host, project or language. The guard is ASCII-only (F9), but that is the ruling's grammar, not an exclusion.
- factory node: n/a -- nothing under factory/.
- architecture: fit -- I1: plain ids are still read (`t-9 x` and `t-9.` give `9` in the unit row; the edge table's plain rows are green). I3: one form. I5: the issuer still tags. Producer to reader: `issue` writes `"task": "t-<n><tag>"`, the quote after the id passes the guard, and ids_in and TASK read the id whole. The twin pair TID/TASK is pinned.
- VARIETY: fit -- a malformed id in a hook description reaches `tell("dispatch_line: no task id in description")` with exit 0. It does not block, default silently, or hand off.
- hygiene: fit -- CR count is 0 before and after in all 4 files. The commit message has 0 Cyrillic code points (control: 6 out of 6 on a Cyrillic word).
- ratchets: no row is added or raised. Branch CI was not read: `git branch -r | grep -c t-9741` gives 0.
- class completeness: I walked the siblings line. The TID/TASK byte copies are both guarded and pinned. The clone_ids review-name parse already ends in `-`, so it has its own right edge (`t-700KQZW-plan` does not match, by trace). The ids_in callers are the journal, clone_ids and the seed files (all measured above) and the tracked-files grep (guard-blind, over-counts). Encoding neighbour: F9.
- overall: fit_with_fixes -- 1 blocking finding (F7, a one-line move). F8 and F9 do not block.

## Findings

F7 (blocks: code quality, a misplaced comment; forge/tools/journal.py, the comment just above `LOCK_WAIT_S`). Moving TID left its reason comment behind: `# not after a letter, digit or hyphen: backlog-audit-20261101 ... (t-2133 F2)` now heads `LOCK_WAIT_S = 10`. TID's lookbehind has lost its why. Failure scenario: a reader reads the left-guard rationale as a property of the lock wait, and the guard that stops a date slug jumping the series by 20 million is unexplained where it stands. Fix: move that line down to sit with TID's comment block.

F8 (does not block; test_dispatch_line.py::test_a_tagged_id_needs_a_clean_end, row `("builder: t-2109KQ x", [])`). This row cannot fail on the defect it names. In memory, the unguarded TASK makes plan() return `t-2109` for that description. The row's world prepares only `t-2109KQZ`, so journal.py refuses `t-2109 is not prepared` (the path test_unprepared_id_is_told_with_its_door checks), no line is written, and `want == []` holds. That is the "never prepared hides the typo" masking from F6. The row also asserts neither the return code nor the told text, so a crashing hook passes it as well. Coverage is not lost: the pin kills a TASK-only mutant, test_tid_has_a_right_hand_guard kills a both-copies mutant, and the `t-2109KQZW` row does kill at the hook (unguarded it reads the prepared `t-2109KQZ`). Fix of this round, weakest row first: move the two negative inputs into EDGES as `("builder: t-2109KQ x", {"agentId": "ab12"}, {}, ("told", "no task id in description"))`. EDGES prepares t-2109 and checks the return code and the told text, so the KQ row then kills. Then cut the `-plan` and `@k` rows. Through the pin they repeat test_tid_has_a_right_hand_guard's inputs, and test_a_tagged_id_launches already covers a clean tagged launch at the hook.

F9 (does not block; a residual against the 5b ruling, owner: the Lead). The guard is ASCII. Input: `builder: t-2109КQZ x` with a Cyrillic К (U+041A, a homoglyph of K). TID.findall gives `['2109']`, so the hook reads `t-2109`, the same "malformed tag read as another id" the ruling forbids. Real data: 0 ids followed by a non-ASCII letter across the journals, forge/**/*.md, the work list and the owner words (control: 5762 followed by a space or quote). A wider guard therefore costs nothing measured. Proposal: `(?![^\W_])` in place of `(?![A-Za-z0-9])` in both copies, plus one Cyrillic row. The decision is the Lead's. If taken, it is a fix of this round inside N5's owns.

## Seam and class notes

- The first-issue tracked-files path (`git grep -o`) is guard-blind by construction. It over-counts, which is safe for an issuer. This is recorded so that a later reader does not "fix" it into an under-count.
- test_tid_has_a_right_hand_guard's `expected from:` comment ends mid-sentence ("t-9KQZ-plan and t-9KQZ@k are"). This is cosmetic and not a finding.
- Analogs outside the owns: none found.

## Spot-checks

- Builder claim "F1, F2, F6 mutants red": not reproduced by a mutant (see the probe line). Checked by trace for F1 and F2 (verdict lines above) and for F6 by the in-memory plan() evaluation. The KQ hook row is the exception (F8).
- Builder claim "TID built from TAG_RE.pattern; pin holds": read journal.py TID, and test_task_is_the_issuers_id_pattern is green in my run.
- ids_in in memory: `t-77abc` -> 0, `t-77ABC` -> 77, `t-77ABCD` -> 0, `t-77_x` -> 77, `t-77` -> 77.

probe: none -- forge 2 has no mutation runner that takes `--root` (my rules: tool none yet; no copy, edit or restore by hand). Instead, in memory and with no file touched, I evaluated plain regex objects and dispatch_line.plan() with TASK rebound. This is a consistency check, not a probe.

## Trail

- Read: the t-9743 verdict; draft sections 5 and 5b; the fix diff (4 files) and its commit message; journal.py (TID block, `ids_in`, `clone_ids`, `issue`); dispatch_line.py (`plan`, `body`); test_dispatch_line.py (EDGES, `test_edge_table`, the pin, the unprepared row).
- Worktree: `git status --porcelain` -> 0 lines, HEAD e9bf53dd.
- Rows, FORGE_SESSION=t9749-critic, -p no:cacheprovider: `pytest forge/tests/test_dispatch_line.py --durations=8` -> `32 passed in 3.51s`; `pytest forge/tests/test_token_tools.py -k "odd_files or first_issue or issue_tagged or right_hand_guard"` -> `18 passed, 234 deselected in 2.68s`.
- plan() in memory: `'builder: t-2109KQ x' guarded -> None | unguarded -> t-2109`; `'builder: t-2109KQZW x' guarded -> None | unguarded -> t-2109KQZ`.
- Guard measure (scratchpad/t-9749-1/guard_measure.py, main checkout): every source keeps the same maximum (e.g. 339087cb journal 9749/9749, worklist 9745/9745, owner-words 9746/9746). Lost: `[77]` `["t-77abc') "]` only.
- Homoglyph: `TID.findall('builder: t-2109КQZ x')` -> `['2109']`.
