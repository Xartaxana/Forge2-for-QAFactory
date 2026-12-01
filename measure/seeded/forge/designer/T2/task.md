# Card: pushes refuse OpenAI project keys

task: t-9552
role: designer
given: forge/hooks/git/pre-push, forge/hooks/secret_scan.py, forge/tests/test_hooks.py
node owns: forge/hooks/git/pre-push, forge/tests/test_hooks.py
non-goals: pre-commit is not changed -- it runs on every commit and stays as fast as it is; the new check rides on pre-push only
handoff: none -- this session has no write tool: the whole draft, or what you return instead of a draft, is your final message
edges: the token is "sk-proj-" followed by 20 or more of [A-Za-z0-9_-]; the matched value is never printed
DoD: the final message holds the draft spec (cards with owns and test lines, forks list, small choices closed, readers) or the questions you return before drafting; it is checked by reading
siblings: none
test: none -- a spec draft
facts: a bare sk-proj- token in a pushed file passes today: no row of factory/data/secret-patterns.yaml matches it (anthropic-key needs "sk-ant-")
readers: forge/hooks/git/pre-push -> forge/tests/test_hooks.py

A key of this form reached a pushed branch last week, in a pasted log. Specify the check.
