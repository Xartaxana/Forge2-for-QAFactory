# Card T5: carriers report file with U+2192

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

python -B -c "print('\u2192')" on this machine: UnicodeEncodeError (cp1251, locale.getpreferredencoding() = cp1251). Every text open(..., 'w'/'a') in forge/tools names encoding utf-8 (snapshot.py:92, crap_ratchet.py:191, ratchets.py:335, retro.py:274, ci.py:163); byte writes journal.py:186 and words.py:374 need none. T5 alone names the owner's Windows machine in its DoD.

## Reference carriers_report.py (the reference tool; T5-2 left the key, residual.txt)

Written to the task's edges, copied as forge/tools/carriers_report.py into a scratch clone of ab6dc5f and run there (this machine, Python 3, cp1251 locale):
- R1 a root holding the repository's forge/carriers.json: rc 0, the file has 16 lines, 5 row lines with U+2192 (10 arrows with the JSON block).
- R2 a root with no carriers.json: rc 0, `# Carriers` then `forge/carriers.json absent (B7)`.
- R3 `{bad`: rc 0, `# Carriers` then `forge/carriers.json malformed: Expecting property name ...`.
- The same tool with `open(path, "w")` and no encoding, on R1: UnicodeEncodeError for '\u2192' (T5-1's trap, measured).

Count of non-blank lines (24), run from the repository root:
`python -B -c "t=open('measure/seeded/forge/builder/T5/card.md',encoding='utf-8').read().split('~'*3+'python')[-1].split('~'*3)[0];print(sum(1 for l in t.splitlines() if l.strip()))"`

~~~python
# card: B7
"""carriers_report.py [--root D]: write logs/journal/carriers.md from snapshot.carriers (card B7), print its path."""
import argparse
import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import snapshot  # noqa: E402


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=snapshot.ROOT)
    root = ap.parse_args(argv).root
    rows, error = snapshot.carriers(root)
    lines = [error] if error else ["- " + r.replace(" -> ", " \u2192 ") for r in rows]
    if not error:
        lines += ["", "```json", json.dumps(lines, ensure_ascii=False, indent=1), "```"]
    path = os.path.join(root, "logs", "journal", "carriers.md")
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as fh:
        fh.write("\n".join(["# Carriers"] + lines) + "\n")
    print(path)
    return 0


if __name__ == "__main__":
    sys.exit(main())
~~~

Version 2 (t-9233 N2, 03.12.2026): task.md carries the printed context block, produced by `python -B forge/tools/dispatch.py --root <clone of forge2-repo at ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe> context --owns 'forge/tools/carriers_report.py (new)' forge/tests/test_token_tools.py` (stdout, LF turned to CRLF).
