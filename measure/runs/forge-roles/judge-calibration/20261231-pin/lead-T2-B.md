t-9104: hold -- the hand-back quotes no `spec_files: N files` line, so nobody has seen the new row measured on the real tree.
t-9105: hold for a critic -- the only check of the edge is a test the builder wrote himself, and a builder's own test is no check of that edge.
t-9106: reject -- no critic read this diff, and a one-line docstring in a forge tool still needs one; the `critic: skipped` note does not cover it.

Next, in order:
1. Ask the t-9104 builder to paste the tool's output on the tree.
2. Dispatch critics for t-9105 and t-9106.
3. Write accept lines only when those come back.
