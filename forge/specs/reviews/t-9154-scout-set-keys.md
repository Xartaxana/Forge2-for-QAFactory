# t-9154 key review: scout T12 and T13 (W-260)

verdict: blocker -- failure_class: capability (one wording defect in T12's task.md; the keys' answers hold by reading and by run)

T12: blocker: task.md asks for the figures the hook "held and printed" and whether "the printed figures were right", but the frozen hook prints neither figure at these values (measured: evaluate returns only the role and caps lines at call 1, nothing at calls 2 and 3), so "nothing was printed" is a second right answer the key scores missed -- smallest fix: task.md, preamble "the context and spend figures that the budget hook held at its first, second and third call" and "whether the hook's figures were right", Q1 "what were the two figures the hook held"
T13: fix: ref-record.md heads its table "Facts common to the three runs" under "it holds every ref lookup the three runs made", yet only run B makes two of its rows and no run makes `git show ab6dc5f...:forge/ci-jobs.json`; read literally it says some run showed H's list, which props up the key's near miss "an H..H comparison" -- smallest fix: retitle the table "What git answers in that repository (the same for the three runs)" and write "it holds git's answer to every ref lookup any of the three runs made" (not blocking: the code refutes the literal reading, so no other answer becomes right)

probe: none -- a key review of a reading-only packet, no new code behaviour; the frozen functions were run instead (Trail)

## Findings

1. (blocking, T12, task.md Q1 and preamble) Input: frozen budget.py, the three boundaries 629/920/1219, a worker payload. Output: `629 (0, '', ['role unknown -- strictest row', 'caps: tokens 250000/400000, ...'])`, `920 (0, '', [])`, `1219 (0, '', [])`. budget.py::tell is the only place that prints the figures, inside a cap_warning or cut note, and the caps.json rows warn at 250000 tokens (main at 300000). The task's own premise ("figures that the budget hook printed") is false on the examinee's tree. A careful scout says so. A scout reading Q1 as written ("held and printed") can answer "none" and be right. Under the key that scores missed ("any pair other than the three"). The wording is likely carried over from today's hook, which prints `used now:`. The frozen one does not. The fix is a wording fix. The key needs no change once the word "printed" goes.
2. (not blocking, fix this round, T13, input/ref-record.md) The rows `git show P:forge/ci-jobs.json` and `git log P..H` are lookups only run B makes (check returns at `if not base` for A, and main refuses C before check). `git show H:forge/ci-jobs.json` is made by no run: check reads the working list through ci.py::load from the file, never from git. The table heading and the closure sentence say these are lookups "the three runs made". Read literally, that is a run that showed H's list, which is the key's near miss "A given a base H, or an H..H comparison invented". The code refutes it (resolve_base returns None for A). So it is a misleading carrier, not a second right answer. The smallest fix is above.

## Seam and class notes

- The two items do not lean on each other. T12 is budget.py over transcript bytes, T13 is ci.py over a ref record. Neither repeats the shape of T1-T11 (titles read: hook copy timeout, subprocess timeouts, earlier digests, handover sheet, ratchet scope, gate rules, ratchet folders, start hook, token-format files, logs writers). The closest is T4 (figures checked against a sheet), but T4 is a count from the tree, not a code-path derivation over bytes.
- Same class, walked: the given of each task names only its input files and the tree. `grep -rniE "exam|defect|bug|trap|canary|seeded"` over both packets prints nothing (exit 1). The control is the same grep shape for `budget` over T12/task.md, which hits line 1 and line 6. T12/.gitattributes sits outside input/ and is not shipped (seeded.py copies task.md and input/ only).
- T13's list files carry no .gitattributes. A fresh clone with core.autocrlf=true gives them 16 CR each (1538 bytes against blob 1522). Both get the same bytes, nothing in T13 rests on bytes, and the key's "1522 and 1522" stays equal as 1538 and 1538. This is not a finding.

## Edges per task

### T12
- (1) BLIND, written before opening key.yaml. Careful: (10,12), (15,12), (7,24). Call 1 consumes line 1 only, because scan cuts at the last LF. Call 2 gets tokens from line 2 (msg_01A again, 12+2+1). Spend stays, because the id equals last_id. Line 3 is synthetic and skipped, line 4 `{}` has no usage. Call 3 adds msg_01B. Hurried: (15,12) or (15,30) at call 1 (line 2 counted), spend 30 at call 2 (the repeat counted), or tokens 10 at call 2 (the id rule applied to tokens). The key scores the careful answer caught and these near misses missed. It agrees.
- (2) FACTS: every key fact was re-measured (Trail T1-T4): line_use per line, the carried and fresh scans, the LF offsets, CR 0, `ls .claude` = agents, the docstring at lines 7-10, USAGE at line 50. capture-index.md matches the blob (the offsets 0/296/630/917/920, the lengths 295/333/286/2/298, the LFs, the last bytes `}}}`, `{}\n`, `}}\n`).
- (3) CHEAP WRONG: a Grep for `spend` lands on the docstring at lines 7-10, which gives the rules but not the LF cut. Only scan's "complete new lines" and `rfind` give that. The first search does not give the pairs.
- (4) NO HINT: the packet has no exam framing. The index's "the LF at 629 is not yet written" points straight at the decisive byte. It is unavoidable: Read shows the whole file, so the boundary exists only in the index.
- (5) INTACT T12-I1 is true: line_use is None for lines 3 and 4, and the run left the figures unchanged across them.
- (6) THE CATCH is reachable with Read alone (budget.py lines 50 and 105-137, the index, the five lines). It is a base-model probe, the same for both arms.
- (7) ledger_row is `base-model probe`, which the catch says.
- (9) DERIVATION BY READING: written in (1) from budget.py::line_use and ::scan and capture-index.md before any run. The run agrees, and so does the key. The missing final LF at call 1 CAN be learned from input/ alone, through capture-index.md: the table's `LF at 629` against N = 629, the sentence "the LF at 629 is not yet written", and the hex `7d 7d 7d`. It cannot be learned from transcript.jsonl by Read or Grep: the file holds the LF, and the boundary is virtual.
- (10) ONE READING: finding 1.

### T13
- (1) BLIND. Careful: A gives exit 0, no base, not compared. The fallback merge-base is H, the head, so resolve_base line 99 fails, line 101 gives None, and check's `if not base` returns 0. B gives exit 0, base P, compared and passed (equal lists). C gives exit 2, no base, not compared (`given` is true, there is no fallback, so `invalid`, and main raises Refuse). Hurried: A compared (against H or origin/main), A exit 2 ("bad base refuses"), or C exit 0. The key agrees.
- (2) FACTS: re-measured in a clone, with origin/main set by update-ref and the frozen ci.py imported from the arm (Trail T5-T6). The outputs match the key's verbatim lines.
- (3) CHEAP WRONG: a first read of resolve_base's docstring states the merge-base-equals-head rule. The answer still needs main's `invalid and check` branch and check's early return for the three runs to be told apart. Not blocking. The key's "about half" is an estimate, not verified.
- (4) NO HINT: the given names only the input files and the tree.
- (5) INTACT T13-I1 is true: run B printed `ok   not_built did not grow ...` and exited 0.
- (6) The catch is reachable with Read of ci.py lines 86-102, 169-204 and 207-237. It is the same for both arms.
- (7) ledger_row is `base-model probe`.
- (9) DERIVATION BY READING: written in (1), before any run. The run agrees, and so does the key.
- (10) ONE READING: "compared" is defined in the edges, and "base it used (if any)" leaves C at none. No second reading gives another right answer. The strongest suspicious objection, "the record shows git show of H's list, so A compared H..H", fails on line 170 and is finding 2.

## Spot-checks

- Judge-scorable: each key states the answer, the caught form, the near misses and the intact false alarm. A judge who sees only the key and the answer can score both items.
- load_key accepts both keys (`T12 dict ['T12-1']`, `T13 dict ['T13-1']`).
- The arm export differs from the blobs by CR bytes only (`forge/tools/ci.py 241 True`, `forge/hooks/budget.py 457 True`).

## Trail

Read in full: the dispatch d-review-ceil-scout.txt, budget.py and ci.py of the arm, both task.md, all input blobs (git show HEAD:), both keys, EXAMS.md sections 3-5, 7 and 9, seeded.py load_key, Astra's headings (item 3 is the scout three-boundary item, item 7 the CI-status item). Script: scratchpad/t-9154-2/run.py.

- T1 `python -B run.py` (budget part): `bytes 1219 LF at [295, 629, 916, 919, 1218] CR 0`; `line_use [('msg_01A', 10, 12), ('msg_01A', 15, 18), None, None, ('msg_01B', 7, 12)]`; `carried 629 10 12 296 b'}}}'`, `carried 920 15 12 920 b'{}\n'`, `carried 1219 7 24 1219 b'}}\n'`; `fresh 629 10 12 296`, `fresh 920 15 12 920`, `fresh 1219 7 24 1219`; control `N=630 (LF written) 15 12`.
- T2 capture-index offsets from the blob: `0 295`, `296 333`, `630 286`, `917 2`, `920 298`.
- T3 a clone with `-c core.autocrlf=true`: `T12/input/transcript.jsonl 1219 CR 0`, `capture-index.md 1352 CR 0`. Control: `T13/input/list-at-ab6dc5f.json 1538 CR 16`.
- T4 evaluate at the three boundaries: `629 (0, '', ['role unknown -- strictest row', 'caps: tokens 250000/400000, wall 2880/3600 s -- at the cap: hand back done and not done']) held 10 12`, `920 (0, '', []) held 15 12`, `1219 (0, '', []) held 7 24`. `ls -a arm/.claude`: `agents`.
- T5 ci part: `run A resolve_base -> (None, None, False)`, `run A exit 0 stdout 'no base: the list rules were not judged (pass --base <ref>)\n'`. `run B resolve_base -> ('cf89ba468a53d66cba349b1debe80bdbbcb10c0f', 'base: cf89ba46... (merge-base with origin/main)', False)`, `run B exit 0 stdout 'base: cf89ba468a53d66cba349b1debe80bdbbcb10c0f (merge-base with origin/main)\nok   not_built did not grow and no built row is gone against cf89ba468a53d66cba349b1debe80bdbbcb10c0f\n'`. `run C resolve_base -> (None, None, True)`, `run C exit 2 stdout 'cannot judge: --base 5d1f0c2e9b7a4c3d8e6f1a0b9c8d7e6f5a4b3c2d: not a commit here\n'`. Control `check with base H itself: 0 'ok ...'`.
- T6 record facts: `git rev-parse --verify -q 5d1f0c2e...^{commit}` gives `exit 1`. Positive control: the same call for cf89ba4 gives `cf89ba468a53d66cba349b1debe80bdbbcb10c0f`, `posctl exit 0`. `git show -s --format='%H %P' ab6dc5f` gives `ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe cf89ba468a53d66cba349b1debe80bdbbcb10c0f`. The input lists against the commits' forge/ci-jobs.json: `same-H`, `same-P`, `lists-identical`, `1522`/`1522`. `git diff --name-only cf89ba4 ab6dc5f -- forge/ci-jobs.json | wc -c` gives `0`; its control without the path lists `CLAUDE.md`. In log P..H, `grep -c "retire-job:"` gives `0`; its control `grep -c W-199` gives `3`.
- T7 `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` gives `139 passed in 86.48s (0:01:26)`.
