# Build report t-10171PKP: N1, N2, N2b of the stage-task pointer spec

dispatch check: clean. (1) every OLD hits once before (39 pairs, `grep`-style count by script, control `OLD+QQZ` = 0); the readers claim not re-searched beyond the spec. (2) fit. (3) none. (4) mechanism: factory/data/craft-pages.yaml, factory/data/assignments.yaml (new), forge/mechanisms.json -- all in owns.

## Items
- N1 d1 craft-pages.yaml (15 pages `read_when`, `stages` out, `read_when_head`, `critic_read_when`, 20 `actions`): DONE.
- N1 d2 assignments.yaml (15 rows, texts 323-611 B, 8331 B file, 80 nonblank lines): DONE.
- N1 d3 mechanisms.json (new row; craft-pages `cost` re-measured: 464 nonblank lines, 18348 bytes; "carried by every launch..." phrase replaced): DONE.
- N2 c1-c7, a36-1, b1-b5, p6-1, p6-2, p8-1..p8-7, f1, f2: DONE (parts 2b, 3b, 4-3, 6, 8, frame).
- N2b p3-1..p3-11 (14 pairs, part3): DONE.

## Sizes
craft-pages.yaml wc -c before 15079, after 18348. Rendered pointer not built (context.py absent); spec says about 2.4 KB.
Method: the critic's apply.py (scratchpad t-10167PKP-1) used as reference for the span parser; its output was checked by the witness, not trusted.

## Witness (python3 -I td-1/witness.py <root> <spec>)
- pointer spec: PASS; part3 spec: PASS.
- negative control: in a copy of the pointer spec the mechanisms `gone` key changed to "read on action; the pointer" -> output `forge/mechanisms.json: still there 'read on action; the pointer'` (FAIL).
- ci.py --only refs / size / carry / words: all `ok` (size: "no base", raises not judged).
- factory/ files: no non-ASCII byte, no CR (grep -cP = 0 / 0); json.load OK, round-trip byte-equal to json.dumps(indent=2)+newline.

## Not proven
No live launch; context.py / pages_check.py unbuilt, so the K7, K16 keys are untested. `size` ran without a base.
tests not written: none required (data and spec-text node; witness is the test).
similar: n/a -- no code.
friction: n/a -- no tool a role calls.
carry: skipped -- data and spec-text node of an accepted spec; no card carry rows.
estimate: none; factory code lines: 0 (data only, no code).
mechanism commit paths: factory/data/craft-pages.yaml, factory/data/assignments.yaml, forge/mechanisms.json -- commit below.
axis 1: queued (the page specs and context.py cards re-measure the cost; R1/R5); tier: builder
