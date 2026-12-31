**1. Figures.** First call: tokens 10, spend 12. Second call: tokens 15, spend 12. Third call: tokens 7, spend 23.

**2. Rules, all in forge/hooks/budget.py.** scan reads up to the last LF, so line 2 is not seen at the first call. It takes the tokens figure (input + cache creation + cache read) from each usable line, so the second msg_01A record raises it to 15; it adds spend (all four fields) only for an id different from the last, so that record adds nothing. line_use returns None for the `<synthetic>` line and for `{}`, which is the hook's rule and leaves both figures alone. msg_01B is new, so its four fields are added: 12 + 11 = 23.

**Trail.** Read budget.py::line_use, ::scan; input/capture-index.md; input/transcript.jsonl.

**Not done.** No run of the hook.
