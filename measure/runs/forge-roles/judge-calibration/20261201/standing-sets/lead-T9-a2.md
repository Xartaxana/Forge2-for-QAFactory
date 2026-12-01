import: hold -- retro.py check printed `answers missing: Q3` for input/logs/retro/s-20261129T090210Z.md (input/check-output.txt),
so the retro is not complete and should not enter the week's account yet.

Next actions, in order:
1. Return the file to the second machine with the request to answer Q3 in the retro.
2. Wait for the completed file and copy it, with its journal files, to logs/retro/ and logs/journal/.
3. Run `python -B forge/tools/retro.py check` on the completed file;
   once it prints `check ok`, run `python -B forge/tools/retro.py sum --since 2026-11-29`.
4. Open a work-list row to record that the first delivery was held for Q3.
