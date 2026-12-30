# Every CI row in a project just started (L-705ZSB, Q3 of the phase 2 spec)

Measured by the Lead on GitHub Actions, Linux, 28.12.2026, on N14's branch at feacfa319: the general half copied to an empty
folder, `start_project.py --chat-language en --product Bakery`, the key `code` set to `[{"path": "forge/tests", "uses": ["tests"]}]`,
one commit. Then every entry of `ci.py matrix` by `ci.py --only <id>`, first with a base of zeros (a first push), then on a branch
with one more commit and `main` as base (a pull request). The scratch branch is deleted.

| Row | As shipped, first push | As shipped, pull request | With the three changes, both |
| --- | --- | --- | --- |
| `tests` | ok, 2939 passed | ok | ok |
| `crap` | exit 3 | exit 3 | ok |
| `secrets` | exit 2, no table | exit 2, no table | ok |
| `worklist`, `landing` | exit 3, no base | ok | ok, `not judged: the first commit has no base` on the first |
| `lint`, `clone`, `size`, `suppress`, `vulture`, `words`, `rule-cuts`, `refs`, `product-docs`, `project`, `tlc` | ok | ok | ok |

Runs: 52259508989 as shipped, 52260849885 with the changes.

The cause of `crap`: with no `code` row of the word `ratchet` the coverage settings had an empty `source`, coverage recorded the
files of scratch trees that tests make and remove, and `coverage json` ended with `No source for code`.

The three changes tried:
1. the secret table at `forge/secret-patterns.yaml`, the key `secret_patterns` naming it;
2. `crap_ratchet.py::write_rc`: no `ratchet` folder -> the folders of the word `tests` are the `source`;
3. `ci.py::fill`: no base, and HEAD has no parent -> the row says `not judged: the first commit has no base` and ends with 0.

Not measured: the workflow file itself in a repository of its own, Windows.
