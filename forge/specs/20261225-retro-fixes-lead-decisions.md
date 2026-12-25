# Retro fixes track of 25.12.2026: decided by the Lead, until the owner's word

The owner was away. Each decision below was taken by the recommended or the safest reversible option; each can be undone by
reverting its commit. The work-list record for the owner names this file. Plan and state: forge/specs/20261225-retro-fixes-plan.md.

## Role and form
1. The session ran on the Architect's model and was briefed as the Lead of the track: accepts are written `--by architect`,
   mechanism commits carry `tier: architect` (as sessions a97e646a and bbaf1360 did on 24.12.2026).
2. Several pull requests need several branches: the builders' branches `w/<task>` and integration branches `w/retro-<topic>` are
   pushed beside the session branch, as the cloud sessions of 24.12.2026 did. Nothing is merged and `main` is not pushed.

## A. Tools
3. A1: one `door:` line after the base findings of `worklist.py check`, not a door inside each finding. The same door covers the
   two sibling findings of `base_problems` (an id gone, an owner's value changed): a branch behind its base prints all three.
   The merge driver's own findings keep their own door (`git merge --abort`).
4. A2: no exemption by path name (the record's "exempt clones under the scratchpad" was not taken). The hook resolves a tree that
   does not exist yet to an existing directory and judges that. Named residual, errs to refusing: a repository created inside the
   main checkout by the same shell call.
5. A3: every `git log` reading gets the flag, also where the verdict was measured not to move with git's own verifier.
   `journal.py` reflog reading left unchanged: measured unmoved (it reads the last line).
6. A4 (a): the header of `dispatch.py new` is kept in a local cache `logs/journal/headers/<task>.txt` (not committed) and printed
   again by `dispatch.py header <task>`. Not taken: storing the header in the `prepare` journal line (every journal line would
   grow by 3 to 4 KB).
7. A4 (c), a file held by an open task of another session whose work stands in main. Options: (O1) the refusal stays and gains a
   fact line when a commit of main names the task id, with the door; (O2) `new` frees such a hold by itself and prints a note;
   (O3) the session start imports neighbours' journals from their origin branches. Built: O1, the smallest and reversible; the hold
   is not loosened. Recommended next, if the case repeats: O2 limited to a task of another session whose branch is an ancestor of main.
8. A5: nothing built. `journal.py` already names the length and the limit in its refusal.
9. B4 (attribution): no text of the repository gives a `Co-Authored-By` line (measured by grep with a positive control); the
   Leads typed it into the dispatch prose. The one home is the builder's `duties:` line printed by `dispatch.py new`
   ("sign a commit by your own session's reminder"), read by the Lead and the builder at every builder dispatch; no rule file gains bytes.

## C. Cloud start
10. `forge/CLOUD.md` is a new main document, written on the task's word; `forge/siblings.md` holds no register row of main-document
    owners to add to (it holds one axis). Its pointer is one line of the cloud block of the start print, not a line of
    `forge/BOOT.md` (36 bytes under its ceiling).
11. The script prints the PATH prefix and edits no profile: an export appended to `~/.bashrc` did not reach the next shell call
    (measured). It acts only on a cloud host unless `--anyway` is given.
12. The road to close a work-list record from a cloud session: no new code. The session's own branch is the main checkout, where
    `worklist.py` writes, and the track's ONE records pull request is opened from it.
