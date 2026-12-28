# What `foreign_write.py` refused in the main checkout, 23.12 to 28.12.2026

Read from the local transcripts of this machine (cloud sessions are not in it), 111 files that hold a refusal of the main-checkout rule, each refused command once. The rule had 97 refusals.

| refused command | letter a | letter b | letter c | sum |
|---|---|---|---|---|
| goes to its folder through a variable whose value stands in the same command (`S=/c/...; cd $S/x; git ...`) | 7 | 34 | 37 | 78 |
| no variable before the git command | 0 | 3 | 16 | 19 |

So 78 of 97 refusals fell on commands the hook could not read, not on writes to main: the variable names a scratch folder or a linked worktree in each row read by eye (the 45 rows since 25.12). Of the 19 others some go by literal path to a scratch folder that the same command makes (`mkdir -p D; cd D; git clone X c; cd c; git checkout`): the second track, where a `cd` to an absent folder fails, stays in main and refuses. The rest are true refusals: `git add` and `git commit` with no paths.

## What reading the variable gives

The 97 commands were replayed on today's hook (`replay.py`): a scratch folder that is gone by now counts as there unless the command itself makes it, a tree counts as dirty, git's answers on one folder are asked once.

| variant | refused, of 97 |
|---|---|
| the hook as it is | 91 (6 trees are gone or differ today) |
| a variable whose literal value stands earlier in the same command is read | 21 |
| that, and a folder the command makes by `mkdir` counts as there | 22 |
| that, and a folder it makes by `git clone` too | 25 |

So the variable alone is the fix. The two further variants refuse no less (the count moves by the replay's own folders), and the clone one would open an accident: `git clone X D; cd D; git checkout <sha>` from main moves main's HEAD when the clone fails. The refusal there keeps its door (`join them by &&`).

Commands: `grep -rlF --include=*.jsonl "in the main checkout, rule (" <the project's transcript folder> > files.txt`; `python -B refusals.py files.txt`; `python -B replay.py <today | vars | vars+mkdir | vars+mkdir+clone> files.txt`.
