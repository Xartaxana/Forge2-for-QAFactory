# Digest q-9116

question: which files read forge/budgets.json? (the unit `limit` is to be renamed `cap`; the Lead needs every file the rename touches)
completeness: every file of forge/tools, forge/hooks, measure/tools and forge/tests that opens or names forge/budgets.json

## Claims
1. Readers of forge/budgets.json: forge/tools/size_ratchet.py (REL, line 15; the docstring, line 2) and the fixtures of forge/tests/test_budgets.py (line 40). No other file reads it; the rename of `limit` touches size_ratchet.py and test_budgets.py only.
2. forge/owner-words.yaml is written by one writer, `words.py add` (forge/tools/words.py:376, an os.replace of a temporary file). No other module writes the registry.

## Trail
- `grep -rn "budgets.json" forge/tools forge/hooks measure/tools` ->
  `forge/tools/size_ratchet.py:2`, `forge/tools/size_ratchet.py:15`
  (2 hits)
- control, same form: `grep -rn "REL = " forge/tools` -> `forge/tools/size_ratchet.py:15` found, so the grep reads the folder.
- `grep -rn "budgets.json" forge/tests` -> `forge/tests/test_budgets.py:2`, `:40`, `:89-97`, `:104-111`, `:135-142`; `forge/tests/test_ratchets.py:53`, `:58` (fixtures, they write their own copy)
- `grep -rn "os.replace" forge/tools forge/hooks` -> `forge/tools/words.py:376`; `forge/hooks/budget.py:414` (the budget sidecar under logs/budget, not the registry; read at :380)
- control for claim 2, same form: `grep -rn "REG" forge/tools forge/hooks` -> `forge/tools/words.py:30` (the constant), `forge/tools/ratchets.py:135` (a message that names `words.REG`, no write); the constant is used for a write only at words.py:359-376
