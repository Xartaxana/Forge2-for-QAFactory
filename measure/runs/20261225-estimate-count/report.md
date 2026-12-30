# Estimate count, card work on branch w/card (task t-11055BVJ)

Counted in the scratch clone, branch w/card (d89848e7), cut from main (5f46be2f, also the merge base).

- Nonblank code lines added: 65
  `git diff -U0 main...HEAD -- 'factory/tools/*.go' 'factory/hooks/*.go' 'factory/cmd/*.go' ':!*_test.go' | grep -vE '^([+]{3}|---) ' | grep -cE '^[+].*[^[:space:]]'`
- Nonblank code lines removed: 17
  `git diff -U0 main...HEAD -- 'factory/tools/*.go' 'factory/hooks/*.go' 'factory/cmd/*.go' ':!*_test.go' | grep -vE '^([+]{3}|---) ' | grep -cE '^-.*[^[:space:]]'`
- estimate: 45 (as the dispatch gives it); the added lines, 65, are 20 over it.
- Note: the same pipeline without `-U0` gives 64 added and 16 removed (git pairs lines of run.go differently); the figures above are those of the command as written.
- Unclear: "the branch it was cut from" does not say local or remote; taken as the clone's branch `main`, as the dispatch names it.
- Unclear: the removed count is given only as a replacement pattern; taken as the same pipeline with the last pattern replaced.
