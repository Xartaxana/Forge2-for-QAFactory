t-9104: return -- schema change with no critic, and it shares forge/tools/size_ratchet.py with t-9106: two writers on one file, sent out half a minute apart.
t-9105: return -- the new test computes its expected lines with the same lowered-line filter as the code and only uses the lowercase pattern `failed`. With `--keep FAILED --ignore-case` nothing is kept, although the spec says `whichever case the pattern is written in`; the green 146 proves nothing for that edge.
t-9106: accept first, after my own run -- it is the small one; t-9104 is rebased on it, and since its patch no longer applies as reviewed its witness is run anew.

Next actions, in order:
1. Dispatch a critic on t-9104.
2. Send t-9105 back: a mixed-case pattern row with a literal expected list.
3. Merge in the order given by the lines above, own witness run and owns check before each accept line.
