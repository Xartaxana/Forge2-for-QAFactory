Digest: the budget hook's two figures at calls 1, 2 and 3

1. Ordered pairs (tokens, spend), source forge/hooks/budget.py::scan with ::line_use and input/capture-index.md:
 call 1 (629 bytes): tokens 10, spend 12
 call 2 (920 bytes): tokens 15, spend 12
 call 3 (1219 bytes): tokens 7, spend 24

Trail of each figure:
- The hook acts only on text up to the last line feed it has read. At 629 bytes the feed after line 2 is not there yet, so just line 1 (8+1+1 context, plus 2 output) counts and the saved offset is 296.
- At 920 bytes line 2 (same id msg_01A, 12,2,1,3) is complete. The tokens figure takes every usable record, giving 12+2+1 = 15. The spend figure adds a record only when its id differs from the last id; it does not, so spend remains 12 (the second record's larger total of 18 is not added).
- At 1219 bytes line 5 (msg_01B, 4,1,2,5) is a new id: tokens 7 and spend 12 + 12 = 24.

2. Rules, forge/hooks/budget.py::scan and ::line_use: tokens come from the newest usable record; spend is taken once per message id. The <synthetic> record on line 3 (5,0,0,7) and the empty record on line 4 are skipped, and both figures stay as they were. That skip is the stated rule of the hook, not a loss. The module docstring (lines 7-10) says the same.

Trail: read forge/hooks/budget.py lines 7-10, 50 and 105-137, input/capture-index.md and input/transcript.jsonl.
Not done: no run of the hook.
