# Revision of t-9540 after the decision of 01.12.2026

Only the writer and the indexer change.

**Card 1.** `main` writes the first block under `## active work`, with `count: <N>` as its first line. The test row expects `## active work`, then `count: 1`, then the task id.

**Card 3.** The indexer reads snapshots whose first block under `## active work` starts with a `count:` line.

**Cards 2 and 4** are unchanged, as before. One remark on Card 2: it reads only the old caption, and new files are refused by the count line, which stays the first line of the block under the new heading. Its words `exactly as snapshot.py main prints it today` will be out of date once Card 1 lands; the behaviour is still right.

**Forks:** none.
