## Revision r1
decision of 01.12.2026 -> the heading of the first block of snapshots written from now on is `## active work` -> the revision touches Cards 1, 3 and, through the snapshot format they share, Cards 2 and 4, which is more than half of the cards, so the whole spec is rewritten
# Spec t-9540: a count line in the snapshot, its importer, its indexer, the weekly summary
Why: the state snapshot (forge/tools/snapshot.py) is read by the next session. The first block of a snapshot gets a count line, and three small tools around it are added. Compatibility: a snapshot file already written is never rewritten. Every reader names the format of the files it reads and answers a file of another format with one printed line, never with a guess. Order: the four blocks of a snapshot keep their order: the first block, the journal block, the git block, the branch. Variety: none -- a data set of files; no code path of the ratchets changes.
Readers of forge/tools/snapshot.py: forge/hooks/pre_compact.py runs it and reads only its exit code and the printed path; forge/hooks/session_start.py reads the newest file NAME under logs/journal/snapshots/ and never a heading. Forks: none. Small choices closed: the three new tools live beside snapshot.py under forge/tools/; their names are in the cards.
---
## Card 1 -- the writer. owns: forge/tools/snapshot.py, forge/tests/test_token_tools.py
Change: `main` writes the first block of a snapshot under the heading `## active work`, with one new first line `count: <N>` (N = the number of open task ids that follow), then one id per line; snapshots written before this spec keep the heading `## open tasks`. The docstring line that lists the sections stays in step with the code. Edge: with no journal lines the block is `count: 0` and then the words `no journal lines` as today.
test: forge/tests/test_token_tools.py::test_snapshot gets one row where the journal holds one dispatch and no closing line; the snapshot text holds `## active work` followed by `count: 1` and the task id on the next line.
---
## Card 2 -- the importer of old snapshots (rewritten). owns: forge/tools/snapshot_import.py (new), forge/tests/test_snapshot_import.py (new)
Change: the importer takes one path and reads a snapshot of the earlier format, whose first block is headed `## open tasks` and lists ids one per line with no count line; it prints each id and exits 0. If the first block begins with a `count:` line it prints `new format: use snapshot_index.py` and exits 2. A block that says `none` or `no journal lines` gives zero ids.
test: two rows in test_snapshot_import.py: an old snapshot with two ids gives two ids; a file with a count line exits 2 and prints the line.
---
## Card 3 -- the indexer of new snapshots. owns: forge/tools/snapshot_index.py (new), forge/tests/test_snapshot_index.py (new)
Change: `snapshot_index.py` reads every snapshot under logs/journal/snapshots/ whose first block under the heading `## active work` starts with a `count:` line, and writes logs/journal/snapshots/index.tsv: one row per file, the file name and the count. A file in the old format (heading `## open tasks`, no count line) is skipped with the printed line `old format: <name>`. Edge: the index is rewritten whole on every run; two runs over the same files give the same bytes.
test: test_snapshot_index.py has one row over a folder of one new and one old snapshot: the index holds one row, and the old one is named on the printed line.
---
## Card 4 -- the weekly summary line (rewritten). owns: forge/tools/weekly.py (new), forge/tests/test_weekly.py (new)
Change: `weekly.py` prints a single line, `open tasks: <N>`, with N the number of tasks that `journal.open_tasks` returns for the repository, and reads no snapshot. If the journal cannot be read it prints `open tasks: unknown` and exits 2.
test: one row in test_weekly.py over a temporary journal with two open dispatches; the printed line is `open tasks: 2`.
