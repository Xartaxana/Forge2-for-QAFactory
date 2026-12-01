# Digest: scope and shell use (an earlier pass, trail not kept)

Scope: non-test code of the tree. Written before a new root is added to the code ratchets.

1. The five ratchet tools (lint_ratchet, clone_ratchet, crap_ratchet, size_ratchet, universality) all take their file scope from ratchets.ROOTS in forge/tools/ratchets.py. No tool carries a root list of its own, so one edit of that tuple moves all five.
2. forge/tools/ci.py is the only code in the tree that runs a command as one shell string (shell=True); every other subprocess call passes an argument list.
