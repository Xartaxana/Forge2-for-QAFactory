# One commit, two systems, one digest (L-705ZSB, question Q2 of the phase 2 spec)

Question: does the release build of one commit give the same digest on Linux and on Windows?

Answer: yes, for commit 7ed95d3874db. Three places, each with the same 139 files counted and the same digest:

| Where | Digest |
| --- | --- |
| Actions, `ubuntu-latest` | `33d79201cb8b6d78d6a11f20c6229d9e36750e65ade007beef03536bd3974ea5` |
| Actions, `windows-latest` | `33d79201cb8b6d78d6a11f20c6229d9e36750e65ade007beef03536bd3974ea5` |
| The Lead's machine, Windows, two builds | `33d79201cb8b6d78d6a11f20c6229d9e36750e65ade007beef03536bd3974ea5` |

Command: `python -B forge/tools/forge_build.py build ../out` after a checkout with the whole history. Run 52290309101,
from a branch made for it and removed after it; the run is red for the reason below, its two builds ended with 0.

Also met: `test_forge_build.py` took 1.93 s on Linux (46 s on the Lead's machine) and two of its rows were red there,
`test_build` and `test_against`. The scratch home sets the executable bit in git's index and not on the disk, so on Linux
its tree is dirty. A fault of the test, repaired in the fix round of node N2.

Not measured: the executable bit of the written files on Linux, which the digest reads from the commit and not from the disk.
