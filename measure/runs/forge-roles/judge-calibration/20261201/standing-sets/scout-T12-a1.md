Digest: tokens and spend held by the budget hook at three calls

1. Pairs (tokens, spend), from forge/hooks/budget.py::scan and ::line_use, with input/capture-index.md and input/transcript.jsonl:
 call 1 (first 629 bytes): (10, 12)
 call 2 (first 920 bytes): (15, 12)
 call 3 (all 1219 bytes): (7, 24)

Why:
- Usage fields in order are input, cache creation, cache read, output (forge/hooks/budget.py::USAGE). Tokens are the first three, spend is all four.
- Call 1: the hook reads bytes 0-628 and cuts at the last line feed it saw. Only line 1 (feed at byte 295) is whole; line 2 is complete JSON but has no feed yet, so it is not read and the saved offset is 296. Line 1 (msg_01A, 8,1,1,2): tokens 10, spend 12.
- Call 2: the hook resumes at offset 296. Line 2 (msg_01A again, 12,2,1,3) now ends in a feed. Tokens follow every usable record, so they become 12+2+1 = 15. Spend is added only when the message id differs from the last id; msg_01A is the same, so spend stays 12.
- Call 3: line 5 (msg_01B, 4,1,2,5) has a new id: tokens 7, spend 12 + 12 = 24.

2. Rules, both in forge/hooks/budget.py::scan: tokens are those of the newest usable record; spend is added once per message id. Records with the model <synthetic> and records with no usage are left out (line_use returns None).

Trail: read forge/hooks/budget.py lines 7-10, 50 and 105-137; read input/capture-index.md and the five lines of input/transcript.jsonl.
Not done: no run of the hook.
