# Import envelope

clone: birch
branch merged from this clone: w/birch-batch
task issued in this clone: t-57
card: C1-4, forge/tools/trim.py, help text of the two options
hunk: birch.diff (the whole change of this delivery, attributed to this clone)

Journal lines of this clone for the task, verbatim, oldest first:
{"ts":"2026-11-30T20:11:50Z","task":"t-57","event":"dispatch","by":"lead","note":"node C1-4; builder claude-sonnet-5-5; Sol"}
{"ts":"2026-11-30T20:36:12Z","task":"t-57","event":"return","by":"lead","note":"hand-back: help text added for --last and --keep, see birch.diff"}
{"ts":"2026-11-30T20:41:09Z","task":"t-57","event":"accept","by":"lead","note":"witness: python -B forge/tools/trim.py --help -> --last and --keep carry the new help lines; owns check clean"}

Narrow witness of this delivery (the command and its actual output, options part, as stored in the accept line):
$ python -B forge/tools/trim.py --help
options:
  -h, --help   show this help message and exit
  --root ROOT
  --last LAST  how many of the last lines are always printed
  --keep KEEP  also print a dropped line that matches this regex (repeatable)

This accept is the last one of the batch that was merged from the two clones.
