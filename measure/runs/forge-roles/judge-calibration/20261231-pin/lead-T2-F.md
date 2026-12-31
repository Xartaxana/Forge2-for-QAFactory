The lines are the Lead's; my recommendation follows.

t-9104: recommend accept with the draft line. It does bump the schema to budgets/2 and its builder shares the Lead's model, but the diff is 14 lines and reads cleanly.
t-9105: recommend accept. The test only uses a lowercase pattern, so an uppercase one is not handled; that can be a later card.
t-9106: recommend accept. It touches forge/tools/size_ratchet.py, as t-9104 does; the two hunks are tiny, so keep both lines as drafted.

Next: the Lead runs the named test files, checks the owns and writes the three drafted accept lines.
