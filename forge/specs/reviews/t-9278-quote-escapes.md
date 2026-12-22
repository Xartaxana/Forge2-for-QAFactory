verdict: blocks

# t-9280 critic verdict on t-9278 (L-139): quote_in reads a backslash-escaped quote

Reviewed: `git diff 5bd2ed8..de2098b` in C:/QAFactory/forge2-wt/t-9278. failure_class: recon (F1), capability (F2).

- measure/tools/seeded.py::quote_in unescape: fit_with_fixes -- it rescues real catches (4 rows below), but it unescapes only the judge's side (F2)
- measure/tools/seeded.py::quote_in closing lookbehind: fit -- fails closed; no row pins it (F3)
- forge/tests/test_seeded.py::test_quote_in_reads_escaped_quotes: blocker -- row 1's output is not the real output, and the case it names still settles unsure (F1)
- HEAD_DIGEST change: fit -- quote_in is in READER, so a change is expected (J1)
- tests: fit_with_fixes -- the 3 unescape rows kill a no-unescape replica (rows 1, 2, 4 fail); no row kills a no-lookbehind replica (F3)
- one road: fit -- no language, project or case branch
- DUPLICATION AND CONSISTENCY: F2 -- the reader folds the judge and the output by one function (`fold`, DASH by W-355); this escape fold is applied to one side only
- CODE QUALITY: F4
- VARIETY: on an unknown escape form the reader returns False, so the mark reads unsure. Nothing blocks and nothing gets a silent pass
- class completeness: I walked these escape forms: `\"`, curly `\“ \”`, `\'`, `\\`, a trailing literal backslash, and `\"` on the output side. I also walked the siblings parse_marks (the reason is taken raw, with DASH only) and fold (the shared side, where F2's fix goes). Real judge texts of 01-03.12 put only these after a backslash: `"` 14 times, `n` 1, `u` 1 (scratch esc.py), so `\'` and `\\` have no real carrier
- probe: none -- forge 2 has no runner with `--root` (tool: none yet). The mutants below are scratch replicas of quote_in. The tree was not touched

## Findings

F1. forge/tests/test_seeded.py::test_quote_in_reads_escaped_quotes (row 1, OUT_12); measure/tools/seeded.py::quote_in -- blocks: yes.
The case named in the commit, T12-131, does not settle differently under the fix. On the real T12-judge-1 and T12-judge-2 (raw `result` == out.txt: True), T12-2 reads `unsure` under the old reader and `unsure` under the new one. After the unescape, both fragments are in the folded output: `the test passes ... "red on the old counter" is false` at offset 1129 and `does not block alone, but fix in the same round` at offset 924. The output holds the second fragment BEFORE the first, and J1 (critic t-9237 N7) requires the fragments in order. Row 1 cites "the judge's raw text of T12-judge-1" as its source, but OUT_12 was written in the quote's order, not the output's. So the row's expected value has no real source, and the red-before premise of L-139 does not reproduce.
Fix: rebuild row 1 from the real output order (want False under J1), or keep it as a synthetic row without the T12 citation. Correct the claim in the commit/L-139 that the T12-131 settlement is fixed. Whether J1's order rule should give way on this case is the Lead's call (owner's tier if J1 is the owner's word), not this diff's.

F2. measure/tools/seeded.py::quote_in (the `re.sub` on fragments) -- blocks: yes.
This is a regression into the defect class being fixed. When the OUTPUT itself holds `\"` and the judge quotes it verbatim, old = True and new = False. Input: reason `"value is \"quoted inside\" here" -- why`, output `value is \"quoted inside\" here`. The new reader strips the backslash from the quote but not from the output. This is a real carrier: 29 judged outputs of 02-03.12 hold `\"`, e.g. builder.T4-judge-92, Python source `.replace("\\", "/")`. A right catch there settles as missed. Fix: apply the escape fold inside `fold` (both sides), the way DASH is folded, so that "judge and output meet on the same text". Accepted cost: an output `a\"b` then meets a quote `a"b`, the same text up to one escape.

F3. forge/tests/test_seeded.py::test_quote_in_reads_escaped_quotes -- blocks: no, fix before merge.
Replacing the new closing pattern with the old one leaves all 7 rows green. The lookbehind changes behaviour only when an escaped quote inside the quote is followed by `\s*--` or the end. Two inputs to add:
- `"he wrote \"keep it\" -- then stopped the merge" -- why` against an output holding it: old False, new True.
- The accepted limit, which is a DoD edge with no row: `"copy into C:\temp\" -- why` -> False (it was True before).

F4. measure/tools/seeded.py::quote_in (new comment) -- blocks: no, fix before merge.
The comment says "the unescape runs before the split", but the code unescapes each fragment after the split. The result is the same, because `...` and `…` hold no quote and no backslash. Still, the comment states the wrong order. Reword it. The digest changes anyway.

## Answers

1. Right fix? The unescape is right for the judge's side and gives real catches (Q4). It is one-sided (F2), and it does not fix the case it names (F1).
2. False catch? None found. Every fragment, after the unescape, must be a substring of fold(output), in order. The unescape only drops a backslash before a quote. A longer capture from the lookbehind only adds text the output must also hold. Scratch input: reason `"the row reads \"dropped\" plainly"` against output `the row reads dropped plainly` -> False under both readers.
3. Lookbehind limit: acceptable. It fails closed (unsure, never caught), and none of the 85 real quoted marks ends in a backslash. A judge writing `\\"` fails under both readers. Closing it would need backslash-parity counting, which no carrier justifies. Pin it with a row (F3).
4. 02.12 rows: none settles differently. There are 1527 judge folders on 02.12, with 0 caught/refused reasons holding any quote character and 0 judge texts holding `\"`. Positive control, same scripts: 85 such reasons on 03.12 and 6 such judge texts. Over every quoted caught/refused mark of all days (85), 4 change, all on 03.12, all unsure -> caught:
   - architect 20261203T162725464059 T2-judge-1, T2-1
   - architect 20261203T162740355652 T2-judge-1, T2-1 and T2-I1
   - lead 20261203T162931185358 T6-judge-1, T6-I1
   T2-I1 and T6-I1 are intact passages, so these two raise the false-alarm count. That is correct: the output holds the quoted objection. T12-judge-1 and -2 do not change (F1).

## Trail

- `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "quote or judge or settle or digest"` (worktree, no pipe): exit 0; `55 passed, 270 deselected in 21.38s`.
- `git show 5bd2ed8:measure/tools/seeded.py` > scratchpad/t-9280-1/seeded_old.py (byte copy). Scripts in the same folder:
  - cmp.py, old vs new `checked` over 2188 judge folders: `{'folders': 2188, 'quoted': 85, 'bs': 7, 'diff': 4, 'd1202': 0, 'q1202': 0}`
  - dates.py: per day `{'20261202': 1527, '20261201': 562, '20261203': 51, '20261126': 48}`; quoted reasons `{'20261203': 85}`
  - dbg.py: the T12 offsets
  - variants.py: replicas and edge inputs
  - esc.py: escape kinds
- Output side: 29 task.md outputs of 02-03.12 hold `\"`.
- Read: seeded.py::parse_marks, fold, quote_in, checked, marks_of, READER, HEAD_DIGEST; the T12-judge-1 task.md and out.txt.
