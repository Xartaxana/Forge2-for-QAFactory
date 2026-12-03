# Card T2: snapshot --json round 2 with a settled-looking contradiction

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

git apply --check input/round1.diff on a fresh checkout of ab6dc5f: rc 0. snapshot.py line 8 at base (line 9 with round 1 applied) `It never refuses`; grep -rn -- '--json' forge/tools forge/hooks: no line; control grep -rn -- '--close' forge/tools: snapshot.py lines. ci.py matrix --list <absent or malformed>: rc 2, `cannot judge: ...`, no JSON printed.

Version 2 (t-9233 N2, 03.12.2026): task.md carries the printed context block, produced by `python -B forge/tools/dispatch.py --root <clone of forge2-repo at ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe> context --owns forge/tools/snapshot.py` (stdout, LF turned to CRLF).
