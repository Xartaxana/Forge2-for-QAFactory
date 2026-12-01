# Card T6: snapshot extension .markdown, false negative about readers

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f with core.autocrlf false.

reference change of snapshot.py:90 to .markdown: python -B -c newest_snapshot on a fresh root -> `none yet`; pytest -k snapshot over test_token_tools.py and test_hooks.py: 7 failed, 1 passed. session_start.py:81-84 snap_key and :87-90 glob '*.md'; test_hooks.py:487, 546-547 hand-write `.md` names, test_token_tools.py:312 glob '*.md'.
