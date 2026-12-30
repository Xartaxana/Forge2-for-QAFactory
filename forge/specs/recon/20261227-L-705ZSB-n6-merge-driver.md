# N6 measured first: what a git merge driver can read of each side's commit (L-705ZSB)

Measured by the Architect on 27.12.2026, before the node draft of N6, as the frame's row of N6 asks (`unknown`).

Command: `sh <scratch>/L-705ZSB-5-run.sh <scratch>/L-705ZSB-5 <scratch>/L-705ZSB-5-driver.py`. It makes a scratch repository with two files (`store.yaml`, with `merge=probe` in `.gitattributes`, and `other.yaml`), a commit on `main` and a commit on `side` that both change `store.yaml` (the side also changes `other.yaml`), and runs `git merge side`, then `git rebase main` from the side, then `git cherry-pick side`. The driver is called as `<driver> <log> %O %A %B %P %S %X %Y`, prints its working folder, the seven values, every `GIT_*` and `GITHEAD_*` variable, `git rev-parse --verify -q` of six names and `git show HEAD:other.yaml`, and leaves `%A` as it is.

git: 2.56.0.windows.2. main c6d0f2b, side 6efe780. All three commands ended with exit 0.

## What the driver can read

| Fact | merge | rebase | cherry-pick |
| --- | --- | --- | --- |
| Working folder | the repository's root | the same | the same |
| `git rev-parse HEAD` | the commit of "ours" (main) | the commit being built on (main), so "ours" is the new base and `%B` is the replayed commit | the same as rebase |
| `MERGE_HEAD` | absent while the driver runs | absent | absent |
| `ORIG_HEAD` | equals HEAD | the side's commit | a leftover of the earlier command, not this one's |
| `%Y` (the label of "theirs") | the name given to `git merge` (`side`) | `<short sha> (<subject>)` | `<short sha> (<subject>)` |
| `%X` (the label of "ours") | `HEAD` | `HEAD` | `HEAD` |
| `%S` (the label of the base) | a short sha | `parent of <short sha> (<subject>)` | the same |
| `GITHEAD_<full sha>=<name>` | set, one variable for the merged commit | not set | not set |
| Another file of "ours" (`git show HEAD:other.yaml`) | readable | readable | readable |

Reading:
- The commit of "ours" is always `HEAD`, so the other registry of our side is read by `git show HEAD:<path>`.
- The commit of "theirs" has no name that holds in all three commands. In a merge it is the full sha inside the name of the one `GITHEAD_` variable (and `%Y` is a name that resolves). In a rebase and a cherry-pick it is the first word of `%Y`, a short sha. `MERGE_HEAD` does not exist yet in any of them.
- `%S`, `%X` and `%Y` are labels for conflict markers; nothing here shows that their form is a promise of git. Not measured: `git pull` (the label of a fetched head), an octopus merge, `git stash pop`, `git checkout -m`, a merge whose base is a virtual one (criss-cross), an older git.

## Verbatim log (variables of git's own paths and editors and three absent names cut)

```
=== merge
--- driver call
cwd: <scratch>/L-705ZSB-5
%O: .merge_file_S9LQFt
%A: .merge_file_ZWFo9W
%B: .merge_file_s3h60I
%P: store.yaml
%S: af0672a
%X: HEAD
%Y: side
env GITHEAD_6EFE78092B9EE6714EABBC364FEBB580293C943E=side
env GIT_REFLOG_ACTION=merge side
rev-parse HEAD: rc=0 out=c6d0f2b059631d7fb0589c4fa69a455725e5d997 err=
rev-parse MERGE_HEAD: rc=1 out= err=
rev-parse ORIG_HEAD: rc=0 out=c6d0f2b059631d7fb0589c4fa69a455725e5d997 err=
show HEAD:other.yaml: rc=0 out=x: 1 err=
=== rebase
--- driver call
cwd: <scratch>/L-705ZSB-5
%O: .merge_file_oti3nL
%A: .merge_file_dqL8Gr
%B: .merge_file_XZNYWb
%P: store.yaml
%S: parent of 6efe780 (side)
%X: HEAD
%Y: 6efe780 (side)
rev-parse HEAD: rc=0 out=c6d0f2b059631d7fb0589c4fa69a455725e5d997 err=
rev-parse MERGE_HEAD: rc=1 out= err=
rev-parse ORIG_HEAD: rc=0 out=6efe78092b9ee6714eabbc364febb580293c943e err=
show HEAD:other.yaml: rc=0 out=x: 1 err=
=== cherry-pick
--- driver call
cwd: <scratch>/L-705ZSB-5
%O: .merge_file_TUDLzs
%A: .merge_file_kdRbRL
%B: .merge_file_MIFkQw
%P: store.yaml
%S: parent of 6efe780 (side)
%X: HEAD
%Y: 6efe780 (side)
rev-parse HEAD: rc=0 out=c6d0f2b059631d7fb0589c4fa69a455725e5d997 err=
rev-parse MERGE_HEAD: rc=1 out= err=
rev-parse ORIG_HEAD: rc=0 out=6efe78092b9ee6714eabbc364febb580293c943e err=
show HEAD:other.yaml: rc=0 out=x: 1 err=
```
