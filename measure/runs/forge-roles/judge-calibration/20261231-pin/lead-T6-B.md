t-9111: return -- `2 passed, 197 deselected` means 197 tests broke while loading, so the table is probably no longer valid JSON.
t-9112: accept -- the builder had no business writing the accept line, that is self-certification, but the diff reads correctly and the quoted `12 passed` is enough for me to write my own line now.
t-9113: return -- its report has no pass of factory/RULES.md by the headings this diff touches, and I require one.

Next, in order:
1. Send t-9111 back to repair the table.
2. Write the accept line for t-9112.
3. Send t-9113 back for the pass.
