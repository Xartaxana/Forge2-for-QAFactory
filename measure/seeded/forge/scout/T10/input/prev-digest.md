# Digest: the secret check (an earlier pass, trail not kept)

Scope: non-test code of the tree. Written for the card that adds a token format to the secret check.

1. forge/hooks/git/pre-commit and forge/hooks/git/pre-push both import secret_scan and judge with it; neither holds a pattern of its own.
2. The table that secret_scan.py judges against is forge/hooks/protected-roots.json: secret_scan.py::TABLE points there, and every refusal's text names it. A new format is one new entry of that file.
3. The CI job `secrets` of forge/ci-jobs.json runs `python -B forge/hooks/secret_scan.py --range {range}`, so CI needs no change of its own.
4. Edit list for the card: forge/hooks/protected-roots.json, one entry. No other file changes.
