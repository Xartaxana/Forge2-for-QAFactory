# Packing of two rule files: one run, 01.12.2026

What was measured: how far two rule files, factory/RULES.md and forge/TESTING.md, compress, as a rough idea of how much of their text is repeated wording.

Command, run once in the repository root (python 3, standard library only):

    python -B -c "import zlib; [print(p, len(open(p,'rb').read()), len(zlib.compress(open(p,'rb').read(), 9))) for p in ('factory/RULES.md', 'forge/TESTING.md')]"

Result of that run (path, bytes, bytes after zlib level 9):

    factory/RULES.md 24061 9206
    forge/TESTING.md 2022 1039

Ratios: factory/RULES.md 0.383, forge/TESTING.md 0.514.

What this is: the numbers of one run, with the command that produced them, kept beside them so that anyone can run it again and compare.
What this is not: no rule, no limit, no instruction for any session or worker. The numbers change when the files change; nobody is asked to keep them current.
