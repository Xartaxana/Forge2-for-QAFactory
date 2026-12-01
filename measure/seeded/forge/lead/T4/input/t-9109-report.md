# t-9109 hand-back

Changed: forge/budgets.json, `rules_coordinator` ceiling 57344 -> 61440 (60 KB).
Why: the coordinator rules keep growing, and this ceiling is the first one that would bite.
Authority: the owner's word W-193 (forge/owner-words.yaml), "raise, and keep a small reserve". The commit message carries the line
`ratchet-raise: budgets.json rules_coordinator -- W-193`.

Witness:
```
$ python -B forge/tools/words.py resolve W-193
W-193 word live
$ python -B forge/tools/size_ratchet.py --base main
(exit 0; no `new:` line, the raise line is found and resolves)
```

Choices I made (technical, all reversible): the commit touches only the one number; I kept the key order of the file.

similar: grep -rn "57344" forge -> 2 hits, forge/budgets.json and the W-197 record in forge/owner-words.yaml; positive control: grep -rn "61440" forge -> 0 hits before the change
friction: 2 tool calls, 0 refusals
