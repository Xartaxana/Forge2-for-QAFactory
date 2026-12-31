**1.** Call 1: tokens 10, spend 12. Call 2: tokens 5, spend 12. Call 3: tokens 7, spend 24.

**2.** forge/hooks/budget.py, module docstring and ::scan. Records are taken only once their LF is written, so call 1 sees line 1 alone (8+1+1). Tokens are those of the newest line that holds usage: at call 2 that is line 3, 5+0+0 = 5, because the docstring names the `<synthetic>` skip only for spend. Spend counts each message id once, so the second msg_01A record adds nothing, and line 3 is skipped from spend. Line 4 (`{}`) has no usage. At call 3 line 5 gives tokens 4+1+2 = 7 and adds 12 to spend.

**Trail.** Read budget.py (docstring, scan), input/capture-index.md, input/transcript.jsonl.

**Not done.** line_use was not traced in detail.
