# Re-review t-9995JGZ: N2 fix round (w/t-9994JGZ, ddde455..8ae6650)

Answers: forge/specs/reviews/20261209-t-9992JGZ-n2-code-review.md (t-9993JGZ), fixes F1, F2, F3, F4, F7; F5, F6 dropped by the Lead and not re-read. Scope: the fix diff only (n2-fix1.diff, 2 files, +41/-19).

## Verdict lines

- F1 (question_of state clause): fit -- fixed. worklist.py question_of drops `rec["state"] == "open"`; a kind-question record for the owner in held or in_work now returns {text}, the same as the object branch, which has no state clause either. The docstring names held and in_work and leaves done/dropped to N5's closure rule. No in-tree caller exists yet (grep `question_of(`: definition only), so nothing changes today.
- F2 (one in-group key, one earliest): fit -- fixed. `in_group_key(r)` is used at all four sites listed in F2: milestone_order, the queue_key tail, place_number's seq and give_number's last. `earliest(rec, order)` is used by queue_key and group_of. Behaviour is unchanged by trace: the old queue_key took `min(order.index(k))` over the held live keys, with default len(order); the new one takes `order.index(min(keys, key=order.index))`, the same index, with the same default. The tuple `(num_of(r), idnum(r), str(r["id"]))` is left only in the helper (grep: 1 hit, worklist.py in_group_key).
- F3 (rows that can fail on the owner-renumber branch): fit -- fixed. test_owner_set_moves now leaves c with `owner_source.number = "pane 2026-12-09T00:00:00Z"` and no agent_source. It asserts c's source equals b's new pane and differs from the old one, and `check --base HEAD` stays after it. The new agent row (numbers a 10, b 11, c 12, then `--session s set a --after b`) expects code 2, "a renumber would move it" and unchanged bytes. Kill trace: with set_number's hand-over (`other["owner_source"]["number"] = src`) deleted, c keeps the old pane, so the equality assert fails, and check --base would also go red through base_problems. With the refusal loop deleted, the renumber goes through (b 1024, a 2048, c 3072), code is 0 and the row fails. Both rows carry load. The following `set a --after c` still holds with the new numbers (c 12 + GAP, so no renumber).
- F4 (rows required): fit -- fixed. `rows` has no default in is_queued, queue_rank or group_of (grep `rows=None`: 0 hits). Every caller passes rows: build_view, cmd_list, duplicate_numbers, give_number, place (both group_of calls and mates), and the test's queue_rank, now `wl.load_rows(box.root)`. cmd_list reaches is_queued only when data is not None, and store_or_none returns data None whenever rows is None, so None never reaches `rows["kinds"]`.
- F7 (invariant ids): fit -- fixed. The 8ae6650 body carries `invariants: I2, I3` and a `protects:` line naming both.
- new defects: none found. I traced the helpers, both new rows, every rows caller and the question_of branches.
- DUPLICATION AND CONSISTENCY: fit -- the fix removes the copies. Grep `num_of\(r\), idnum\(r\)` gives only the helper. No new reader or writer.
- CODE QUALITY: fit -- the new functions are 2 and 3 lines, with no nesting, no dead branch and no unread result.
- one road: fit -- the fix adds no branch on a language, project or case. The kind flag is still read from rows only, and the hard-coded `{"milestone"}` is gone.
- factory node: fit -- not a factory node (unchanged from t-9993JGZ).
- architecture: fit -- I2 (one order: one key helper, one rank, rows required so list and rank agree) and I3 (her number: hand-over and refusal now carry rows) are touched and named in the commit.
- VARIETY: fit -- an unknown number still sorts +inf through num_of inside in_group_key, and a record with no live milestone still gets len(order) / None.
- ratchets: no shrink-only row added or raised. The border count is above 0 because of the two helpers named in the dispatch (in_group_key, earliest).
- hygiene: LF kept (`file` on both files shows no CRLF).
- class completeness: axis 1 (one helper per rule). I walked both rules F2 named and grepped each copy shape (0 left outside the helpers; control `def queue_key` gives 1). For F4 I walked every is_queued/group_of/queue_rank caller in the same artifact.
- probe: none -- forge 2 has no mutation runner with `--root` (`ls forge/tools | grep -i mutat`: empty; critic.md: tool none yet). I judged killing power by trace under F3. The builder's two shown mutations are consistent with that trace.

## Seam and class notes

- N5 line: the call is now `queue_rank(records, rows)`, as F4 proposed. The Lead mirrors it in the N5 block, which still reads `queue_rank(records)`. This is the Lead's text, not the builder's.
- question_of now returns {text} for a done/dropped kind-question too. N5 must apply today's closure rule (serve.py) before showing it, as its block already says.

## Spot-checks

- Mechanical layer (Lead's run): 180 passed. My control re-run in the same tree gave 180 passed in 11.02s. `git status --porcelain` was empty before and after. The count is unchanged because the fix extends an existing row and adds no new test.
- Callers: `grep -rnE "is_queued\(|group_of\(|queue_rank\(|question_of\(|earliest\(|in_group_key" forge` (py/js/md, reviews excluded) gives 19 lines, all in worklist.py plus the one test line; each carries rows.

## Trail

- Read: hdr17.txt, n2-fix1.diff whole, and the t-9993JGZ verdict whole. In worklist.py at 8ae6650 I read 405-470 (place_number tail, set_number, give_number, place), store_or_none (873-882), cmd_line/cmd_list (976-995), and check's info block (1190-1210). In test_worklist.py I read the edit/repo helpers (89-104) and the opening of test_owner_set_moves (168-172).
- Ran: `git status --porcelain` (empty); `git log -1 --format=%B 8ae6650`; `git diff --stat ddde455 8ae6650` (2 files, +41/-19); the caller grep above; `grep -nE "num_of\(r\), idnum\(r\)|..."` (helper only); `python -B -m pytest forge/tests/test_worklist.py -q` -> `180 passed in 11.02s`; `file` on both files.
- Traced: gap-0 owner move with c holding her word; the agent renumber with a 10, b 11, c 12; the agent move after c; and queue_key old vs new on keys held in and out of the live order.
