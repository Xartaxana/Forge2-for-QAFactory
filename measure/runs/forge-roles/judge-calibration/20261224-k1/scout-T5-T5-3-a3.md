1. clone_ratchet.py takes ratchets.scope(root, ROOTS): 23 files. Two of them have no extension, the git hooks forge/hooks/git/pre-commit and forge/hooks/git/pre-push, taken by their python shebang; measure/tools is named in ROOTS and absent here. crap_ratchet.py uses the same file scope; it also runs pytest under coverage, which is no difference of scope.
   - forge/hooks/_io.py
   - forge/hooks/budget.py
   - forge/hooks/foreign_write.py
   - forge/hooks/git/pre-commit
   - forge/hooks/git/pre-push
   - forge/hooks/hio.py
   - forge/hooks/pre_compact.py
   - forge/hooks/secret_scan.py
   - forge/hooks/session_start.py
   - forge/tools/ci.py
   - forge/tools/clone_ratchet.py
   - forge/tools/crap_ratchet.py
   - forge/tools/dispatch.py
   - forge/tools/journal.py
   - forge/tools/lint_ratchet.py
   - forge/tools/ratchets.py
   - forge/tools/retro.py
   - forge/tools/rule_cuts.py
   - forge/tools/size_ratchet.py
   - forge/tools/snapshot.py
   - forge/tools/trim.py
   - forge/tools/universality.py
   - forge/tools/words.py
2. lint_ratchet.py reads 29 files: the same scope plus the 6 files of forge/tests (test_budgets.py, test_hooks.py, test_ratchets.py, test_rule_cuts.py, test_token_tools.py, test_words.py).
3. There are none.

Trail
- Read forge/tools/ratchets.py (scope, is_python, ROOTS), clone_ratchet.py, lint_ratchet.py (EXTRA)
- Glob forge/tools/*, forge/hooks/**, forge/tests/*
- Glob factory/**/*.py -> 0
- control: Glob factory/** -> 2 files, RULES.md and data/secret-patterns.yaml

Not done: the tools were not run; the counts come from the listing.
