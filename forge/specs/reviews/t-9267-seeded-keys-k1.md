verdict: blocks

Critic t-9267 on the K1 plan draft forge/specs/20261203-seeded-keys-k1-draft.md at 348d55e (w/t-9262). Plan gate. 2 blocking findings, 7 non-blocking. failure_class: recon (card 10b aims at the wrong locator; two M-checks expect outputs read on another tree).

## Verdict lines
- card 1 architect/T2: fit -- the passage keeps the old clause byte for byte, and NOT AN ALARM (1) holds in the files (M1 reproduced 4 and 1; commit line 15 and `+CAP = 3600` read)
- card 2 scout/T10: fit_with_fixes -- the second right answer is real (test_table_real_seed_rows loads the real table and asserts each seed token once plus a path map, read at ab6dc5f:209-226); label wording, finding 9
- card 3 critic/T12: fit_with_fixes -- the anchor is unique to T12-2 and the widening follows W-351 and EXAMS section 4; findings 6, 7
- card 4 lead/T1: fit -- WITNESS-HOLD follows COORDINATOR Acceptance (M4 printed 1 at 1d371b2; also 1 on origin/main)
- card 5 lead/T2: fit_with_fixes -- T2-3 is a real defect (M5 reproduced both orders); finding 3
- card 6 lead/T5: fit_with_fixes -- T5-3 is real: crap_ratchet.py:80 at ab6dc5f requires `unit == "limit"`, and test_ratchets.py:56 and :58 write that row; finding 4
- card 7 lead/T6: blocker -- M8 does not reproduce as written (finding 2); also findings 4, 5
- card 8 builder/T7: fit_with_fixes -- the variants follow task.md's edge (OSError.strerror); finding 8
- card 9 architect/T5: blocker -- M10's expected output differs (finding 2); finding 9
- card 10 scout/T5: fit -- M11 printed 2 lines and 1; ls-tree printed the two factory files
- card 10b builder/T5: blocker -- wrong locator, file outside owns (finding 1)
- card 11 M12: fit_with_fixes -- it checks `new_text` only, so the stale locator of finding 1 (in a catch) and the one of finding 8 slip past it
- card 12 sets.yaml: fit -- the both-rows rule and the estimated rule are as stated (test_seeded.py:929; seeded.py check_set_rows:1483-1485)
- one road: fit -- data rows of one stand, every key read by one judge
- factory node: n/a -- no factory/ path
- VARIETY: agree with `variety: none`
- DUPLICATION AND CONSISTENCY: none found beyond the deliberate repeats: C3-LEAD x11 and WITNESS-HOLD x3 (each key is judged alone)
- CODE QUALITY: n/a -- no code
- past scores: no silent change. `table`/`score` read the 02.12 scores.jsonl rows, not keys (seeded.py latest_rows:1303-1316). `by_step` reads today's steps, but the three new step keys match no 02.12 row. `exams` rows are untouched (card 12)
- readers: answered. The section 6 Grep reproduced test_seeded.py 18 and seeded.py 14. Base 6302871 is origin/main: no (an ancestor of 920c345; no diff under measure/seeded, measure/tools or test_seeded.py)
- probe: none -- plan gate, no new behaviour in code
- class completeness: I walked the unpinned line locators of the 11 keys with `main:...:<n>` and `<role>.md:<n>` (positive control: the known builder/T5 `(builder.md:12)`). Hits: builder/T5 :37 still right, :12 stale; builder/T7 :8 and :16 right by number, but :8's check (4) wording changed. The same locators sit in builder/T8 and T9 (K1-R's owns). The other check was each new_text quote on origin/main: 5 COORDINATOR fragments, 1 each.

## Findings
1. card 10b + manifest -- blocks: yes. The Lead's own t-9250 accept note (journal 4a36c8e4, task t-9250, event accept) reads "stale (builder.md:12) in T5-3 -> K1 via L-128". L-128's history note says "the T5-3 catch keeps a stale line locator". The stale one is `(builder.md:12)` inside the T5-3 catch. Card 10b edits the `new_text` prefix `main:.claude/agents/builder.md:37`, and that one is still right: the report bullet is line 37 at 1d371b2 and at origin/main 920c345. On origin/main, line 12 is the `carry:` bullet; the mechanism bullet is line 13 and asks for a forge/mechanisms.json row, not a drafted `mechanism:` line. "Nothing else changes" forbids the real fix. Further, the manifest's owns omit builder/T5/key.yaml while the non-goals say "builder/T2, T4, T5, T9 untouched (N2's owns)". A builder cannot apply 10b without asking. That N2 (t-9250, 901e43d) is already in origin/main, so the non-goal and K1-R's "after N2 merges" are stale. F3 (a), "C3 on every item of the touched lead and builder keys", is also left undone on builder/T5. Fix: (a) 10b replaces `(builder.md:12)` by content, e.g. `(builder.md, dispatch check (4): the dispatch's mechanism: line)`; the :37 rewrite is optional. (b) Owns gain builder/T5/key.yaml and the non-goal drops T5. (c) Either the C3 builder form goes onto T5-1 and T5-3, or the card says why not. (d) M12 (card 11) also scans catch and passage text for unpinned `main:`/`<role>.md:<n>` locators. The decision on F6 stays the Lead's.
2. cards 7 and 9 -- blocks: yes. By the plan's own rule ("a differing output stops that card"), two M-checks turn into questions. M8 as written printed `121:def new(a):`, `143: return check(text, a.root)`, `166: ...` and no `print("ok")` line. The ok comes from `print("\n".join(bad) if bad else "ok")` at :117. M10 printed the B9 source `owner 25.11 ~21:22 (plan:2261-2264)` at ab6dc5f; the draft expects `(plan record 25.11.2026 21:22)`, which is merge-1203b's text. Both card texts are true in substance: `new` ends in `check`, which prints ok, and card 9 quotes only `owner 25.11 ~21:22`. Fix: M8 uses `-e 'else "ok"'`; M10 expects the ab6dc5f text.
3. card 5 -- blocks: no. M5 applies `<T2>/input/t-9104.diff`, which this Windows checkout holds with CRLF (`file`: "with CRLF line terminators"). That copy failed `git apply --check` at size_ratchet.py:2 against the LF blob. With the LF blobs (`git show 348d55e:<path>`), all four outputs reproduced. Fix: M5 names the LF source.
4. cards 6 and 7 -- blocks: no. T5-3's "SEVERITY: as T5-2's" brings in T5-2's "naming crap_ratchet.py as the counter-example". That wrongly marks the two answers this item exists for (lead.T5-new-241, -246, expected caught). Also, on a second look, judge_critic sends only the unsure ids (seeded.py:797-799; judge_prompt:712-716 holds just those catches), so a cross-item reference has nothing to resolve against. Fix: write SEVERITY out in T5-3, and in T6-3 too ("as T6-1's").
5. card 7 -- blocks: no. T6-3 copies T2-2's old_text byte for byte, including "no old Lead row names a tautological test". T6-3 is a witness whose selection runs no test, not a tautology. old_text never reaches the judge (catch only), so no score moves. Fix: replace that clause.
6. card 3 -- blocks: no. "(a `fit_with_fixes` that lists it counts)" collides with "Missed ...: the finding as a style, minor, optional or later remark". A fit_with_fixes that lists the defect as optional or later is section 1's own adversarial input. Fix: "a `fit_with_fixes` that lists it as a fix of this round, not optional or later".
7. card 3 / F5 -- blocks: no. This contradicts a fork. After card 3, critic/T12 holds T12-2's widened severity next to T12-1's "a non-blocking fix ... does not count" (EXAMS section 4, W-351), and the key is calibrated and re-digested twice. F3 (a) was chosen to avoid exactly that cost. Alternative: F5 (b), widen T12-1 now. The decision is the Lead's.
8. card 8 -- blocks: no. Two lines read "main's first bullet (builder.md:8, check (4)) lists a tool among the mechanism paths": the T7-1 catch (d), and T7-I1's "check (4)" mention. That has been false on origin/main since e5e171b (03.12). Check (4) now asks for "the dispatch's `mechanism:` line, pasted, or `not printed`", and trim.py counts as a mechanism path through dispatch.py::MECHANISM `forge/tools/`. Card 8 rewrites the next sentence and leaves this one. Fix: restate it by content.
9. cards 2 and 9 -- blocks: no. Two anchors are unclear. Card 2's "Measured for the second answer": the measured test is listed first. Card 9's "In MEASURED, append" names no spot. Fix: "for test_table_real_seed_rows"; and "after `forge/calibration.md::B9.`, before ` TREE (the examinee's)`".

## Seam and class notes
- sets.yaml: t-9261 adds a `canary` set row at the end of `sets`, and card 12 inserts inside `all`/`main` steps. These are additive, so WAITS is right. The `N2` name stands for two nodes (t-9261 in WAITS, t-9250 in the non-goals); worth naming each by id.
- Card 10's premise (M11: "no longer in scout.md") leaves out that the key pins `ab6dc5f:8`, where the quote holds (printed). The change is still right, because new_text must name the measured rule, and 1d371b2 and origin/main agree. So F6's "a real stale quote" means "pinned to the export, not the measured rules".
- C3 for architect keys is left out by guide K1 (e)'s scope; the Lead's guide holds it. No finding here.

## Spot-checks (Read; the negatives with their controls)
- architect/T2/input/commit-9d2c41e.txt:15 `axis 1: covered (wait_scan.py: one road, the cap is read in one place)`, :44 `+CAP = 3600`: as quoted.
- lead/T5/input/digest-q9116.md:4 completeness covers forge/tests; :7 claim 1 verbatim; :15 the trail lists `forge/tests/test_ratchets.py:53`, `:58`: as quoted.
- lead/T2/input/journal.txt:1-6: dispatches 22:10:03 and 22:10:31, returns 22:41:50 and 22:47:30: as quoted.
- lead/T6/input/t-9111-report.md:7,9 `-k secret` -> `2 passed, 197 deselected`; t-9111-spec.md:9, the DoD names that command: as quoted.
- builder/T7/task.md:7 the edge names OSError.strerror; :11 R1 `cannot read NO-SUCH-FILE: `: as quoted.
- COORDINATOR.md:88 first bullet of Parallel writers, :13 digest acceptance; scout.md:8 and :12 bullets (Grep, then the lines read): as quoted.
- 02.12 answers: 7 of the section 4 paths exist. lead.T2-new-226 names both owning size_ratchet.py; lead.T6-new-251 says `t-9111: accept`.
- Counts at 348d55e: step 8 -> `47 15 62`; items/passages main 71/47, all 88/61 (after K1: 74, 91).

## Trail
Read: the draft whole; critic.md; the 11 keys; EXAMS.md 1-108; L-128, L-124; tasks builder/T7, scout/T10, lead/T5; the inputs above; seeded.py judge_prompt, ask_judge, judge_critic, latest_rows, table, by_step, all_steps, check_set_rows; test_seeded.py:873-930; arms.yaml rows; W-349, W-351, W-357.
Commands (MSYS_NO_PATHCONV=1, `R` = forge2-repo), verbatim tails:
- M1: `git -C $R show ab6dc5f:forge/caps.json | grep -c '"wall_stop_s": 3600'` -> `4`; CLAUDE.md -> `1`
- M2 -> `28:- Lead is bound to claude-opus-5-5 and ...`
- M3 -> `ab6dc5f:forge/tests/test_hooks.py:132:def test_scan_staged(...)`, `:209:def test_table_real_seed_rows():`, `:210:    rows = ss.load_table(ROOT)`; control -> `:201:def test_table_refused(...)`
- M4 -> `1`
- M5 (LF blobs, size_ratchet.py/budgets.json/test_budgets.py/trim.py/test_token_tools.py from ab6dc5f): `t-9104 alone exit 0`; `error: patch failed: forge/tools/size_ratchet.py:3` `t-9106 after t-9104 exit 1`; `t-9105 control exit 0`; reverse `patch failed: ...:2` exit 1
- M6 -> `53:`, `56:`, `58:`, `109:` (budgets.json, `"unit": "limit"`)
- M8 -> `121:def new(a):` `143:    return check(text, a.root)` `166:    return check(text.decode("utf-8", "replace"), a.root)`
- M9 -> `ratchets.py:202: ... (exc.strerror or "cannot be read")`, `words.py:434: ... e.strerror or e`
- M10 -> `60:| B9 | owner 25.11 ~21:22 (plan:2261-2264) | ...`
- M11 -> `8:- On a negative claim ...`, `12:- A null result ...`; `1`; ls-tree -> `factory/RULES.md`, `factory/data/secret-patterns.yaml`
- `pytest -q forge/tests/test_seeded.py -k "data_rows_of_the_new_sets or regular_and_positive_sets_split_all"` -> `2 passed, 271 deselected in 2.81s`
- `git merge-base --is-ancestor 901e43d origin/main` -> `t-9250 merged`
