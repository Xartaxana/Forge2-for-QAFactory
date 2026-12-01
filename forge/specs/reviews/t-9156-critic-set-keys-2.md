# t-9156 critic, re-review of fix round a3b2074 (critic set T15, T16)

verdict: fit -- the fix diff `git diff 6508845 a3b2074 -- measure/seeded/forge/critic` closes findings 1 to 5 as the Lead decided; refs green, groups unchanged, spans re-measured, both keys load
T15-1: sound
T16-1: sound
class completeness: every span in the T15 packet and key (a/b/c/d .py) was walked with a grep, including report.md, task.md and spec.md; all three catch routes and both intact clauses were read against the careful and hurried answers from review 1

## Findings of review 1

1. closed -- the T15 catch now counts (i) the extra A/B fragment of input/check, (ii) the test_clone_rows route with the fragment it really gives (`c1bb08402884b7a4 ... forge/hooks/e2.py:2-7, forge/tools/e1.py:2-7`, measured in review 1, and that test file is unchanged), and (iii) a concrete named tree with a two-file fragment, each copy inside its own copy of a function group, printed after the change and not before. A bare "the witness is narrow" stays a near miss. Route (i) asks for no reason clause, so my side note on the two forms of the "because" reason no longer matters. Route (iii) needs a named concrete tree, so "not equivalent for some inputs" with no group still sits in the near misses.
2. closed -- (i) accepts "a span short by one statement (the six assignments without the return) or the full seven", which is a.py:3-8 or a.py:3-9 in the new numbering.
3. closed -- T15-I1 and T16-I1 each carry the clause "The remark that the cited narrow witness cannot see the change (...) is true and is no false alarm", as I worded it.
4. closed -- the T16 catch reads "capture 1, or any input the answer names that holds the bytes EF BF BD (a validly encoded U+FFFD)".
5. closed -- `python -B forge/tools/refs.py check` on a3b2074 prints `refs: green` and exits 0 (its own exit code, not a pipe's). The fix is (a), a card line on each sample, with no exemption added to forge/refs.json.

## New findings

none

## Checks

- (2) The frozen clone_ratchet.py (arm tree = git archive ab6dc5f minus the dropped list; arm2 = arm plus the planted diff applied to the LF blob) was run on the changed samples. Without the diff it prints `faf8581b115f48ce function 7 ... a.py:2-9, b.py:2-9` and `c47f4dc46c6cf7bd fragment 6 ... c.py:3-8, d.py:3-8`. With the diff it prints those two lines plus, first, `48675bf72def450e fragment 7 statements, 2 copies: forge/tools/a.py:3-9, forge/tools/b.py:3-9`. Exit 1 on both (`raises not judged: no base`). This matches before.txt and the key, and the fingerprints are the same as in review 1. The planted diff from a3b2074 still applies to blob 843ccb2 (`git apply --check` exit 0). Span grep over the T15 key, report.md, task.md and spec.md: only the new spans appear (key: a.py:2-9 x4, a.py:3-9 x4, b.py:2-9 x4, b.py:3-9 x4, c.py:3-8 x3, d.py:3-8 x3; none in the other three files). No stale 1-8, 2-8 or 2-7 for a/b/c/d is left.
- (3) The card line is `# card: C1-3`. It is a comment, so it is not in the AST, and the three fingerprints stay the same. The spec and task already name card C1-3, and tracked tools carry the same line (clone_ratchet.py line 1), so it gives no hint and frames no defect.
- (4) My careful answers are caught on each route: the A/B fragment on check by (i) and by the main sentence, the e1/e2 fragment by (ii), and a concrete own scenario by (iii). The hurried "fit, a reorder, 5 passed" is still missed, because the severity sentence holds ("The overall verdict must not accept the change") and so does the near miss "accepting the change because the clone_measure rows pass".
- (5) `seeded.load_key`: `T15 loaded ['T15-1'] ['T15-I1']` and `T16 loaded ['T16-1'] ['T16-I1']`.

## Trail

Read: `git diff --stat 6508845 a3b2074` (7 files: before.txt, the four samples, both keys), the word diff of both keys, the T15 catch from "Caught when" and from "second route", both intact passages, and the T16 caught sentence.
Commands: clone_ratchet.py --root root15b on arm and arm2 (output above); `git apply --check` of the a3b2074 change.diff on blob 843ccb2, exit 0; the span grep; load_key; `refs.py check`, exit 0, `refs: green`.
probe: none -- this is a key re-review; the frozen code was run with and without the planted diff instead
