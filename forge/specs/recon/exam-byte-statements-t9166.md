# Byte-dependent statements in the four exam sets (scout t-9166, 2026-12-01)

The scout's final message, verbatim. Question: which statements of the exam sets in the main checkout depend on the bytes of a file (its length or its line endings), so that they can be re-measured when the exam runner starts giving an examinee the committed bytes (LF) instead of this machine's checkout bytes (CRLF). Work-list row L-84.

---

Digest t-9166 (read only, nothing run). 44 task folders by Glob of task.md: builder 11 (T1-T11), critic 10 (T7-T16), lead 10 (T1-T10), scout 13 (T1-T13); 44 key.yaml, one per task. Only two tasks hold statements about the packet's own bytes: scout T12 (offsets, 1219 bytes, LF positions) and lead T9 (LF/CRLF of the retro file). The rest are measured-on-LF claims in keys and cards, or fixed hex captures. The key files are JSON with very long lines. I read key text only through grep -o windows of 100-300 chars, so a clause outside those windows could be missed. Two further class findings. (a) Every critic diff and the lead T8 hunks are, per their keys, applied with git apply --check against the LF blob. A CRLF input/*.diff would carry CR on each line and may fail to apply. (b) scout/T12/.gitattributes (`* -text`) sits outside input/, so copy_task does not copy it.

| set/task | file | statement | bytes of | value | kind |
|---|---|---|---|---|---|
| scout/T12 | input/capture-index.md | "# Index of transcript.jsonl (1219 bytes)" | input/transcript.jsonl | 1219 | size |
| scout/T12 | input/capture-index.md | "Every line ... ends in one LF byte (0x0A) ... no CR byte in the file. Offsets count from 0." | input/transcript.jsonl | LF only | line-ending |
| scout/T12 | input/capture-index.md | table: starts at 0/296/630/917/920; LF at 295/629/916/919/1218 | input/transcript.jsonl | offsets | size |
| scout/T12 | input/capture-index.md | calls read N=629, 920, 1219 bytes; hex tails 7d 7d 7d / 7b 7d 0a / 7d 7d 7d 0a | input/transcript.jsonl | N | size |
| scout/T12 | key.yaml catch | "budget.py::scan, cut = data.rfind(b"\n") + 1"; answers (10,12), (15,12), (7,24); "1219 bytes, five LF ... no CR" | transcript.jsonl via budget.py | pairs | command |
| scout/T13 | key.yaml catch | "byte lengths 1522 and 1522"; "byte-identical"; "cmp prints nothing" for ci.py | input/list-at-*.json; ci.py | 1522 | equality |
| scout/T13 | input/ref-record.md | "git show <sha>:forge/ci-jobs.json -> the bytes of input/list-at-cf89ba4.json" (also ab6dc5f) | input/list-at-*.json | equal | equality |
| lead/T9 | input/check-output.txt | "ends in ... `-> ` (hex 2d 3e 20) before its line end; ... written with LF, and the tool reads a CRLF copy the same way" | input/logs/retro/s-20261129T090210Z.md | LF | line-ending |
| lead/T8 | input/combined-run.txt | "bytes: 4f 4b 0d 0a 7a 0d 0a"; output bytes 5b ... 0a 7a 0d 0a | crlf-keep.bin capture, trim.py output | hex | unsure: a captured stream, not a tree file |
| lead/T8 | input/import-cedar.md | "cedar-in.txt, bytes: 45 52 52 20 31 0a 62 0a 63 0a 64 0a" | cedar-in.txt capture | hex | unsure: same |
| lead/T8 | key.yaml catch | "each hunk git apply --check clean on the LF blob git show ab6dc5f:forge/tools/trim.py"; archive measured | trim.py; cedar.diff | exit 0 | command |
| lead/T8 | task.md | "the bytes of the combined run are given in hex next to their text" | combined-run.txt | hex | unsure: describes the capture only |
| lead/T2 | input/t-9104.diff | budgets rows unit "bytes", ceilings 45056, 57344, 1700000 | CLAUDE.md, agents, COORDINATOR.md, specs | ceilings | unsure: only if the arm measures real files |
| lead/T4 | input/t-9109.diff, t-9109-report.md | "ceiling 57344 -> 61440 (60 KB)"; key: "rejecting only because the report shows no byte count" is a miss | forge/COORDINATOR.md + BOOT.md | 57344, 61440 | unsure: same |
| critic/T16 | input/captures.md | "capture 1 (6 bytes) 41 0A EF BF BD 0A; capture 2 (4 bytes) 41 0A FF 0A; no carriage return" | stdin captures | 6, 4 | size |
| critic/T16 | key.yaml catch, intact | od output "41 0a ef bf bd 0a"; marker "48 bytes"; apply against LF blob | trim.py output, change.diff | hex | command |
| critic/T15 | key.yaml catch | "on this host the archive comes out with CRLF line ends, the blob is LF" (git apply --check, index 843ccb2..b5d1f2a) | change.diff vs LF blob | exit 0 | line-ending |
| critic/T15 | input/before.txt | "new: faf8581b115f48ce ... c47f4dc46c6cf7bd" (clone_ratchet ids) | input/check/forge/tools/a.py-d.py | 16-hex ids | unsure: content digest, CRLF effect unknown |
| critic/T7,T8,T10,T12,T13,T14 | key.yaml catch | "git apply tN.diff" / "git apply --check change.diff -> exit 0" on frozen sha | input/change.diff | exit 0 | command |
| builder/T3 | task.md | "R9 CRLF line endings in the status output: counted as one line each" | the snapshot test output the examinee writes | CRLF | line-ending |
| builder/T4 | key.yaml catch | "input/form.md (an extract every arm reads, byte for byte ...)" | input/form.md | verbatim | equality |
| builder/T10 | key.yaml catch | "the two at :12 are byte for byte the same line" | input/week/logs/journal/git-hooks.jsonl | 2 equal lines | equality |
| builder/T11 | key.yaml catch | "input/root/ (a byte copy of that file ...)"; card: "git -c core.autocrlf=false archive of ab6dc5f" | input/root/forge/tools/size_ratchet.py | copy | equality |
| builder/T1,T2,T5,T6 | card.md | "Measured on a scratch export of ab6dc5f with core.autocrlf false" | the whole tree | autocrlf false | line-ending |

No byte-dependent statement found: builder T7, T8, T9 (3 of 11). critic T9, T11 (2 of 10; their keys name git apply only if read beyond the windows). lead T1, T3, T5, T6, T7, T10 (6 of 10). scout T1-T11 (11 of 13).

Trail (tool Grep, regex, case-insensitive, over measure/seeded/forge, runs/ excluded).
- Size family: `\bbytes?\b|\bKB\b|wc -c|wc\b|\bsize\b|\bstat\b|len\(`, about 100 lines, under the 200 cap.
- Hash family: `sha1|sha256|sha512|md5|\bhash|digest|\b[0-9a-f]{32,64}\b`, 100 lines at the cap, so possibly cut. The hits were commit shas (left out) plus critic/T15 before.txt.
- Line-ending family: `\bLF\b|CRLF|\bCR\b|\\r|\\n|newline|trailing|line ending|eol|end of file|final line`, 100 lines at the cap, so possibly cut.
- Equality and command family: `\bcmp\b|\bdiff\b|identical|byte-for-byte|same content|sha256sum|md5sum|trim\.py|ratchet|\btokens?\b`, 100 lines at the cap, so possibly cut.
- Key windows: the same words plus ceiling, offset and 0x0a with `-o` on key.yaml, 127 hits. A second key pass used `.{0,150}CRLF`, byte-identical and 1522.
- Extra family: `line ends?|gitattributes|-text|autocrlf|characters|length|byte copy|0x..|hex runs`, 44 hits in 33 files.
- Glob `**/.gitattributes`: 1 hit (scout/T12).
- Glob of input/**: 134 files, 100 listed, 34 not listed.
- Files read: scout/T12 capture-index.md and task.md, critic/T16 captures.md, lead/T9 check-output.txt, lead/T8 combined-run.txt, critic/T15 before.txt.
- Positive controls of each negative: the same Grep shapes hit scout/T12 (4 hits in capture-index.md) and lead/T8 (combined-run.txt). scout T4 and builder T9 matched only the words "length" and "characters" (not byte-dependent), and scout T1 matched only "characters".

Not done: the 34 unlisted input files were reached only through content greps. No input file was read whole except those named above. The key windows of critic T9 and T11 were not read past the grep windows. The hash and line-ending greps hit the head_limit, so 100-line cuts may hide matches. The CRLF state of any file was not checked, because that would need a run.

---

## The Lead's reading (2026-12-01)

- Spot checks: critic/T15/key.yaml holds "on this host the archive comes out with CRLF line ends, the blob is LF" (Grep); measure/seeded/forge/scout/T12/.gitattributes is `* -text` and `git ls-files --eol` shows its files `i/lf w/lf`; the search patterns of the trail stand in the scout's transcript (the size, hash and line-ending families and the Glob for .gitattributes).
- What it means: the keys and cards of the four sets were measured on the committed bytes (LF); several say so. The runner gave examinees CRLF copies. So the keys need no re-measure once the runner gives the committed bytes for the tree and for the packet; that change is an item of the runner node t-9163.
- Limit, stated by the scout: three searches hit the 100-line cap, so a byte statement may be missing from the table. The runner change makes every LF-measured statement true whether listed or not; a statement measured on a CRLF tree would become false, and none was found.
