t-9111: return -- a change under factory/ with no pass of factory/RULES.md by the headings it touches. The builder adds the pass and pastes the `-k secret` run again.
t-9112: accept after my own run of test_token_tools.py -k trim -- the line written `by: builder` is self-certification and is not an acceptance.
t-9113: hold -- I find nothing wrong in it; it waits only for a critic's review, or else a written `critic: skipped` reason in the accept note.

Next, in order:
1. Return t-9111.
2. Run the trim tests, then journal t-9112.
3. Dispatch the review for t-9113.
