# Packing of the two rule files: one run, 01.12.2026

What was measured: how far the two rule files compress, as a rough idea of how much of their text is repeated wording.

Command, run once in the repository root (python 3, standard library only):

    python -B -c "import zlib; [print(p, len(open(p,'rb').read()), len(zlib.compress(open(p,'rb').read(), 9))) for p in ('CLAUDE.md', 'forge/COORDINATOR.md')]"

Result of that run (path, bytes, bytes after zlib level 9):

    CLAUDE.md 6905 3238
    forge/COORDINATOR.md 49365 18418

Ratios: CLAUDE.md 0.469, forge/COORDINATOR.md 0.373.

What this is: the numbers of one run, with the command that produced them, kept beside them so that anyone can run it again and compare.
What this is not: no rule, no limit, no instruction for any session or worker, no job that reads it, and no change to the list of carriers. The numbers change when the files change; nobody is asked to keep them current.
