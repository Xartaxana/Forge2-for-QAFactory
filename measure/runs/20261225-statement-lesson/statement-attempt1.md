# Statement, attempt 1: which pushed files carry a local merge driver

Node of `forge/tools/landing.py` (one new pure function and its caller's line).

## Need

GitHub cannot run a merge driver that is set only in a local git config (`forge/CLOUD.md`, Work list and pull
requests): a pull request that touches such a file turns conflicting as soon as `main` moves it. The landing tool
should name those files of a branch before the pull request is opened.

## The function

`driver_paths(attributes_text, paths)` returns `{path: driver}` for every path of `paths` that carries a merge
driver by the text of the repository's `.gitattributes`.

How a line is read:

1. A blank line and a line that begins with `#` are skipped.
2. Any other line is `<pattern> <attribute>...`, split on spaces.
3. A path matches a pattern when the two are equal, or when `fnmatch.fnmatch(path, pattern)` is true.
4. A pattern that holds `**` matches across directories.
5. The attribute `merge=<name>` gives the driver `<name>`.
6. The attribute `-merge` or `!merge` on a later matching line takes the driver away.
7. Of two matching lines the later one decides.

## Test rows

| path | attributes text | expected |
|---|---|---|
| `forge/worklist.yaml` | this repository's `.gitattributes` | `forge-store` |
| `forge/owner-words.yaml` | the same | `forge-store` |
| `forge/BOOT.md` | the same | no entry |
| `factory/tools/x.go` | the same | no entry |
| `a.txt` | `*.txt merge=union` then `a.txt -merge` | no entry |
| `a.txt` | `# *.txt merge=union` | no entry |

## DoD

`python -B -m pytest forge/tests/test_landing.py -q -p no:cacheprovider` passes with the six rows above.
