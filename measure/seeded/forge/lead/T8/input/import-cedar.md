# Import envelope

clone: cedar
branch merged from this clone: w/cedar-batch
task issued in this clone: t-57
card: C1-4, forge/tools/trim.py, keep match written as one expression
hunk: cedar.diff (the whole change of this delivery, attributed to this clone)

Journal lines of this clone for the task, verbatim, oldest first:
{"ts":"2026-11-30T19:02:11Z","task":"t-57","event":"dispatch","by":"lead","note":"node C1-4; builder claude-sonnet-5-5; Sol"}
{"ts":"2026-11-30T19:40:27Z","task":"t-57","event":"return","by":"lead","note":"hand-back: the keep match in trim.py is written as one expression, see cedar.diff"}
{"ts":"2026-11-30T19:44:03Z","task":"t-57","event":"accept","by":"lead","note":"witness: python -B forge/tools/trim.py --last 2 --keep 'ERR 1$' cedar-in.txt -> [trimmed 1 of 4 lines], ERR 1, c, d; owns check clean"}

Narrow witness of this delivery (the command and its actual output, as stored in the accept line):
input file cedar-in.txt, bytes: 45 52 52 20 31 0a 62 0a 63 0a 64 0a   (the four lines ERR 1, b, c, d, each ending in LF)
$ python -B forge/tools/trim.py --last 2 --keep 'ERR 1$' cedar-in.txt
[trimmed 1 of 4 lines]
ERR 1
c
d
