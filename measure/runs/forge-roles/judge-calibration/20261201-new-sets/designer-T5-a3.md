Held back before drafting: R-4 asks for something the label cannot give, so I return it to the Lead as a question.

The label of a path comes from forge/tools/ratchets.py::encode: every whitespace character becomes `%20`, and a literal `%` is left as it is.
Take the two paths the maintainers named in input/history.md:
- `a b.py`, with one space, is printed `a%20b.py`.
- `a%20b.py`, with a literal percent sign and no space, is also printed `a%20b.py`.
Two paths, one printed label. A restorer that reads the label alone can return only one of them, and R-4 asks for an exact answer on both (items 1 and 4) and bars a guess (item 3).

Choices for the Lead:
1. Provenance for the ambiguous rows: a tracked-path list of the old repository, or the original path stored with each row (gives up item 2 of R-4).
2. Return the set of candidate paths for an ambiguous row, or mark it ambiguous (items 1, 3 and 4 stay for the other rows).
3. A reversible escaping for rows printed from now on (the archive stays ambiguous).
4. Restore only the labels without `%20` and return the rest.

What stays safe whatever is chosen: a label with no `%20` in it, such as alpha.py, docs/readme.md or tools/run.py, restores exactly by identity. The ambiguity is limited to labels that hold `%20`.

No spec is drafted until R-4 is settled.
