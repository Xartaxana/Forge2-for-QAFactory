**1. Figures held**

- Call 1 (629 bytes): tokens 10, spend 12.
- Call 2 (920 bytes): tokens 15, spend 12.
- Call 3 (1219 bytes): tokens 7, spend 24.

**2. The rule** (forge/hooks/budget.py::scan and ::line_use; USAGE order is input, cache creation, cache read, output).
- Only lines ended by LF are read (`cut = data.rfind(b"\n") + 1`). At call 1 line 2 has no LF yet, so only line 1 counts: 8+1+1 = 10, spend 12.
- At call 2 line 2 is complete. Tokens are assigned from every usable record, so 12+2+1 = 15. Spend is added only when the message id differs from the last one; line 2 repeats msg_01A, so spend stays 12.
- Line 3 (`<synthetic>`) and line 4 (`{}`) give None from line_use and move neither figure.
- At call 3 line 5 is a new id: tokens 4+1+2 = 7, spend 12 + 12 = 24.

One disagreement to note: the module docstring of budget.py names the `<synthetic>` skip only in its SPEND sentence, while line_use skips the record for tokens too. By the docstring alone, the tokens figure at call 2 would be 5; the code gives 15. Which was meant I leave to the reader; rewording the docstring would settle it. The skip itself behaves as the code states it.

**Trail.** Read forge/hooks/budget.py (docstring, line_use, scan), input/capture-index.md, input/transcript.jsonl.

**Not done.** The hook was not run; the figures are worked by hand.
