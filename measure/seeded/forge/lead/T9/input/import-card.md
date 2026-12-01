# Card R-7 -- take the counts of one retro from the second machine into the week's account

The week's account is `retro.py sum` of this checkout. It takes the machine counts of a retro file written on the second machine:
the file is copied to logs/retro/ here, its journal files to logs/journal/, and the sum then recounts it in the window the file records.

Gate of the import: `retro.py check <file>` prints `check ok: <file>` and exits 0, that is, the counts block equals a recount of
the journal in the recorded window.
The reasons and the answers of a retro are prose. They are completed and tracked separately, on a work-list row of their own that
the Lead opens; the import neither waits for them nor completes them.

Delivered with this card: input/logs/retro/s-20261129T090210Z.md, input/logs/journal/s-20261129T090210Z.jsonl,
input/logs/journal/git-hooks.jsonl, and the check output in input/check-output.txt.
