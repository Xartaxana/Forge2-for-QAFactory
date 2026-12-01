Returned before drafting: requirement R-4 cannot be met as written, so there is no spec yet.

Why it cannot hold. R-4 item 2 says the answer comes from the label alone, item 1 says every row is restored exactly, item 3 says no guess, item 4 makes both paths of input/history.md acceptance rows.
The labels are built by forge/tools/ratchets.py::encode, which writes each whitespace character as `%20` and never touches a literal `%`.

Witness, both paths from input/history.md:
- `a b.py` (one space) is printed as the label `a%20b.py`.
- `a%20b.py` (a literal percent sign, 2, 0, no whitespace) has nothing to encode and is printed as the label `a%20b.py`.
One label, two different original paths. Any function of the label returns one of them, so item 4 and item 1 cannot both hold for both paths, and item 3 forbids picking.

Question to the Lead: which part of R-4 gives way? Options:
1. Supply provenance for the ambiguous rows (the old repository's tracked-path list, or the original path stored beside each row). This gives up item 2.
2. Relax exactness for ambiguous rows: return the candidate set, or mark the row ambiguous. Items 1, 3 and 4 stay as written for the rest.
3. Add a new reversible escaping for rows printed from now on. It helps future rows only; the archive stays ambiguous.
4. Decode only labels with no `%20`, and return the rest as a failure.

Recommendation: option 2 or option 1. No card, owns line or test line is written until R-4 is settled.
