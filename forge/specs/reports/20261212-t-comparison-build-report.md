# t-10199PKP build report: comparison-run spec pairs c1-c3, m1-m8

Applied with apply.py on 3435017f content (11 pairs). Each OLD hit once before, NEW 0 before; after:
c1 OLD1 NEW1; c2 OLD1 NEW1; c3 OLD0 NEW1; m1 OLD1 NEW1; m2 OLD1 NEW1; m3 OLD0 NEW1; m4 OLD1 NEW1;
m5 OLD0 NEW1; m6 OLD0 NEW1; m7 OLD0 NEW1; m8 OLD0 NEW1. (OLD still 1 where the OLD text is a prefix of NEW.)

Witness (td-1/witness.py) on the tree: PASS. Negative control on 3435017f archive: reports missing/still-there lines (fails).
page-self-check spec witness: PASS. stand-substitution spec witness: PASS. refs.py check: refs: green.
