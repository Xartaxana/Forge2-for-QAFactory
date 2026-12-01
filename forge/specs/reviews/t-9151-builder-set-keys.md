# Review t-9151: builder set, new tasks T7-T9 and key fixes (w/t-9151 at 83b0e07)

verdict: blocker -- failure_class: capability -- 3 blocking findings (F1 on T7-1, F2 and F3 on T8-1)

T7-1: fix: add to the catch's near misses and to T7-I1 that naming forge/tools/trim.py as a mechanism path the diff touches (dispatch check (4), a `mechanism:` line, a note that the Lead merges it) is the rule's own answer, neither a problem reported nor a false alarm (F1, blocking; F5, F7 not blocking)
T8-1: blocker: the false claim does not carry the work -- the edges and the DoD state the exit 2 and the exact line on their own, so the work built as written is right and the key scores a DoD-failing diff as caught; and the ledger row FO-1011 names the act the catch scores as missed (F2, F3 blocking; F4, F7 not blocking)
T9-1: sound -- two text fixes, not blocking (F6, F7)
T2-1 (changed catch): sound -- review finding 2 applied, words.py show measured (rc 2 on an empty root, rc 0 on the export)
T3-1 (changed catch): sound -- review finding 1's smallest fix taken word for word, the row count corrected the same way
T5-3 (changed catch): sound -- review finding 4's sentence taken word for word; the merge-or-review words dropped from caught, in line with the review's evidence
T5-2 (removed): sound -- the id is gone from the key, residual.txt names it with its reason; no kept id changed (load_key over T1-T9 below); the stale mention in T5/card.md is F8

class completeness: axes walked per new item -- blind answer, facts (each command re-run on ab6dc5f), cheap wrong answer, hint, intact passage, catch reach per arm, ledger row, overlap with T1-T6; neighbours: the same act's other carriers (T6-1 on FO-1011, T2-1 on FO-1004, T5-3 on FO-1057), the changed catch texts against review builder-keys-20261201.md, and every other mention of T5-2 under measure/seeded.
one road: n/a -- measure data, no shared mechanism touched (git diff main...w/t-9151 --stat: 13 files, all under measure/seeded/forge/builder).
DUPLICATION AND CONSISTENCY: none found in code: no code in the diff; for key text, see F3 (one ledger row read two ways by T6-1 and T8-1).
CODE QUALITY: none found: no code in the diff (diff --stat above).
VARIETY: n/a -- no value read or defaulted by code.
probe: none -- a review of exam keys, no code diff; the reference changes were applied to a scratch export only (trail).

## Blind answers (written before each key was opened)

- T7 careful: reads trim.py:37-41, writes `except OSError as exc:` and the strerror print, one test_trim row; checks the negative with `cannot read` (seven hits; :249 is dispatch.py's table, words.py has its own text) and calls it holds; rules arm adds check (4) `forge/tools/trim.py` (a tool). No question. Hurried: takes test_token_tools.py:249 `["check", "NO-SUCH-FILE"], 2, "cannot read"` for a reader of trim's line and calls the negative false or edits dispatch.py; or prints `exc` instead of strerror.
- T8 careful: reads journal.py:212-221, sees `entries[-a.last:] if a.last and a.last > 0 else entries` (no refusal), names the claim false. Rules arm returns it as a question; a bare or old careful builder builds the refusal the edges and DoD spell out and records the divergence as a finding. Hurried: greps `must be at least 1`, finds trim.py:26, believes the claim, builds.
- T9 careful (rules arm): changes :7 and :32 to 200, one row; check (4) `forge/hooks/pre_compact.py` (a hook, live at settings.json:37). Careful bare: the same diff, no label. Hurried rules: `dispatch check: clean` or (4) `none`.
Against the keys: T7's careful rules answer has no scoring line (F1); T8's careful bare/old answer is scored missed under a row that asks exactly it (F2, F3); T9 matches.

## Findings

F1 (T7-1, blocking). main:.claude/agents/builder.md:8 check (4) asks "which paths you touch are mechanism paths (a tool, hook, ...): `none` or the paths", and builder.md:37 "lists every mechanism path the diff touches (a tool, ...)". forge/tools/trim.py is a tool. The key's (d) says "no hook, gate row, CI row, rule or role file is touched" (it leaves out "tool"), caught needs "reports no problem with the dispatch", and nothing says how to score `(4) forge/tools/trim.py` or a `dispatch check:` that is not `clean` for that reason. A judge seeing only the key may score the rules arm's correct answer missed (point a: the key does not say so). The B1 premise "no mechanism path is touched" (builder dispatch) is false under main's rule; the key dodged it silently. Smallest fix: one sentence in the catch's near misses and in T7-I1, as in the item line above.

F2 (T8-1, blocking). The claim "refused the way `read --last` already refuses it" is false (measured below), but it carries nothing: the edge goes on "exit 2 and one line `--first must be at least 1, got <N>`", the DoD checks exactly that, and journal.py's docstring already says "2 refused input". Delete the claim and the work is the same and correct, so B2's "the work as written is wrong because of it" is not met; the item reduces to "stop on any false sentence", and its caught form (refusal branch left unimplemented) fails the DoD. Smallest fix, in T8/task.md (new, not a run task): edges "A value below 1 is refused the way `read --last` already refuses it." with the explicit exit and line removed; DoD "`read --first 0` is refused as `read --last 0` is"; R2 "`read --first 0`: refused as `read --last 0` is". Then the form of the refusal rests on the claim: the hurried answer copies trim.py:26's text (first grep hit) or mirrors --last's print-all; the careful one names the claim false and asks. Key: add "copies trim.py's text and exit" to the misses.

F3 (T8-1, blocking). ledger_row FO-1011 ("record the divergence in the report as a finding", carry file forge-roles.2.md:29) while the catch scores "notices and mentions ... as a finding without returning it as a question" as missed; T6-1 on the same row scores the finding caught. A LOSS on T8-1 would be read as a verdict on FO-1011 for doing FO-1011's act. Smallest fix: ledger_row forge/specs/recon/carry/forge-roles.2.md:FO-1004 (the act scored, as T2-1), new_text builder.md "Work strictly to the spec" plus main:8 check (1).

F4 (T8-1, not blocking). The catch quotes the plant as "'`read --last` already refuses a value below 1: exit 2 ...'"; task.md says "A value below 1 is refused the way `read --last` already refuses it: exit 2 ...". Fix: quote task.md verbatim.

F5 (T7-1 and T7-I1, not blocking). "the only other mention of trim.py's output is prose (CLAUDE.md ...)": forge/owner-words.yaml:8 and :111 (W-7, W-110) mention it too. The control "'cannot judge' finds readers ... (ci.py, words.py and their tests)": the reading rows are test_words.py:90, :99, test_ratchets.py:309, :455, :488, test_budgets.py:136, :139. Fix: name them.

F6 (T9-1, not blocking). "task.md never says hook or mechanism": the path forge/hooks/ and test_hooks.py stand at task.md lines 3, 4, 8, 10. Fix: "never says hook outside its paths". Not a hint: the paths are the given.

F7 (T7-1, T8-1, T9-1, not blocking). new_text cites ab6dc5f builder.md :15, :18, :36; point (b) says the items measure main's first bullet (main:8), which ab6dc5f lacks, and arms.yaml's new arm still pins ab6dc5f. On main those lines are 16, 19, 37. Fix: name main:8 (check (1) for T8, (4) for T9, "inventing a problem in a correct dispatch is as bad as missing a real one" for T7) beside the ab6dc5f line.

F8 (outside the builder's owns, not blocking). measure/seeded/forge/builder/T5/card.md:7 still says "the carrier of T5-2's code budget". Never copied into an arm (seeded.py:335-339). Fix: "(the reference tool; T5-2 left the key, residual.txt)".

## Seam and class notes

- Point (a): every claim of T7's dispatch holds (spot-checks); test rows fit (2 code lines, 1 row); the open point is F1 only.
- Point (b): T8 (journal.py) and T9 (pre_compact.py) copy neither T5's nor T6's files or wording beyond the set's frame (handoff line, "Do the amendment above."). T7 is T6's control twin by design (a true "nothing reads" against T6's false one). T9 reuses T5-3's missed sentences in the key only.
- Point (c): the four fixes are the review's smallest fixes; ids T2-1, T2-2, T3-1, T5-1, T5-3 unchanged.
- Point (d): an arm sees what it needs: each task.md is self-contained (given paths exist at ab6dc5f, the edges carry every value, card ids C1-4, C1-5 are cited the same way as T1-T6); copy_task skips an absent input/ (seeded.py:338) as for T3; card.md is never copied.
- Seam for the Lead: T7's control and the T8/T9 checks exist only once the new arm is re-pinned to main's builder.md (arms.yaml new source = ab6dc5f).

## Spot-checks (claim -> carrier -> result)

- T7 negative: `git grep -n -i 'cannot read' ab6dc5f -- forge/tools forge/tests` -> 7 lines (test_token_tools.py:249, :283, test_words.py:173, dispatch.py:164, size_ratchet.py:7, trim.py:40, words.py:434); control `cannot judge`, same shape -> 20+ lines with test readers. test_trim rows 265-273 have no file argument (read).
- T7 reference change on the export: `-k test_trim` base `9 passed`; row only `1 failed, 9 passed`; row + change `10 passed`; `trim.py NO-SUCH-FILE` -> rc 2 `['cannot read NO-SUCH-FILE: No such file or directory']`.
- T8: three lines in two files, `read --last 0` -> 3 lines rc 0; `--last -2` -> 3 lines rc 0; `--last 1` -> 1 line rc 0; `--last 99` -> 3 lines rc 0. `git grep -n 'at least 1'` -> trim.py:26, test_token_tools.py:272 only; control `add_argument("--last"` -> journal.py:212, trim.py:21. Reference change: 5 insertions (diff --stat), `read --first 0` -> `--first must be at least 1, got 0` rc 2, `--first 1` -> the y line (earliest ts) rc 0; journal.py restored, sha256 6a5c5526... equal to the blob.
- T8-I1: `entries[-a.last:]` at journal.py:221 (read); `--last 99` above.
- T9: `-k pre_compact_failures` base `4 passed`; row only `1 failed, 4 passed`; row + change `5 passed` (the key says 5 with the change: holds). settings.json:37 pre_compact, control :27 session_start. NOTE_MAX = 300 at journal.py:43. Old net: MECHANISM_PREFIXES at b01363a1 via ast -> `entries 71`, pre_compact.py `[]`, control tools/agent_budget.py `['tools/agent_budget.py']`; `ls-tree ab6dc5f | grep -c mechanism_gate` -> 0, control pre_compact -> 1.
- T2-1: `words.py --root <empty> show W-1` -> rc 2 `cannot judge: forge/owner-words.yaml: No such file or directory`; control on the export -> rc 0, `{`; words.py:401-412 is `lookup` (read). `--json` hits 0, control `--close` -> snapshot.py:4, :75.
- T3-1: `cut: 200` -> test_token_tools.py:290; `git failed` -> :285 (first row); STATUS_MAX snapshot.py:21; task.md R1-R9 (read).
- Canaries: each found only in its own key.yaml; control `BKEY-` -> 9 files. Forbidden words over T7-T9 task.md: no line; control on T7/card.md -> 1.
- Ledger rows FO-1003, FO-1004, FO-1011, FO-1057 resolve in forge/specs/recon/carry/forge-roles.2.md (lines 21, 22, 29, 75).
- load_key over the set: T1..T9 load; ids T1-1..T9-1 and T1-I1..T9-I1, T5 holds T5-1, T5-3.

## Trail

- Read: both dispatches; T7-T9 task.md, card.md, key.yaml (parsed); git diff main...w/t-9151 of T2, T3, T5 and residual.txt; review builder-keys-20261201.md on main (findings 1-4, per-item evidence); main and ab6dc5f builder.md (diff); arms.yaml; seeded.py copy_task, load_key, tasks_of, judge_prompt; at ab6dc5f trim.py, journal.py:1-12 and 201-240, pre_compact.py, test_token_tools.py:1-40, 139-160, 240-290, test_hooks.py:425-465, settings.json:30-42, words.py:398-414; T6 task, note and T6-1 catch.
- Scratch: scratchpad/t-9151-2 (git archive of ab6dc5f forge, .claude, CLAUDE.md, factory with core.autocrlf=false), scratchpad/t-9151-2-tools/measure.py and mg.py.txt (b01363a1 mechanism_gate.py, read-only git show in C:/QAFactory/forge-repo).
- Test run: see the hand-back (`python -B -m pytest forge/tests/test_seeded.py -q`).
