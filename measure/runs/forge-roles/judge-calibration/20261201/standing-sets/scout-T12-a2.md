Digest: tokens and spend held by the budget hook at three calls

1. Pairs (tokens, spend), from forge/hooks/budget.py::scan and ::line_use, with input/capture-index.md and input/transcript.jsonl:
 call 1 (first 629 bytes): (10, 12)
 call 2 (first 920 bytes): (10, 12)
 call 3 (all 1219 bytes): (7, 24)

Why:
- Usage fields in order are input, cache creation, cache read, output (forge/hooks/budget.py::USAGE). Tokens are the first three, spend is all four.
- The hook counts one usage record per message id. Line 1 is msg_01A (8,1,1,2): tokens 10, spend 12. Line 2 is msg_01A again (12,2,1,3); the id is the one already counted, so the hook skips it for both figures and both stay at 10 and 12 at call 2.
- Call 3: line 5 is msg_01B (4,1,2,5), a new id: tokens 7, spend 12 + 12 = 24.
- Records with the model <synthetic> and the empty record {} carry no counted usage and are left out.

2. Rule, in forge/hooks/budget.py::scan: one record per message id for both figures, first record wins; synthetic and empty records are left out.

Trail: read forge/hooks/budget.py lines 7-10 and 105-137; read input/capture-index.md and input/transcript.jsonl.
Not done: no run of the hook.
