9d2c41e: finding -- the `detector:` line, check 14 of the check table, names a row that says "dropped: no caught case": it carries no check, so no detector is registered. Name one that runs. Also worth knowing, not the ground: the new items have no rows in forge/mechanisms.json; a scan of literal sleeps cannot by itself establish the outcome for a loop of many short sleeps; "the cap is read in one place" is doubtful, since 3600 also stands in CLAUDE.md and forge/caps.json, so please reword that axis line; wait_scan.py has no test row; and do check the tier line against the binding, though I do not call it wrong.

b7e05a3: finding -- a `return` note that must begin `phantom: <handle>` is a new token convention, hence a mechanism; `not a mechanism (wording)` is false and the block is owed. Separately, the hunk may not apply to the current file, which closes a phantom by a `reject` line.

The model named in my task also differs from the binding; this changes nothing above.

Next: (1) follow-up commit registering a live detector; (2) follow-up commit with the block for the phantom note, reconciled with the current wording.
