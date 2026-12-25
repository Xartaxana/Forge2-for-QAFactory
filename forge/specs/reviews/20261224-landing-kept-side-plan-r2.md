# Plan re-review t-10961HJZ: landing.py kept-side spec, revision 2 (L-513LOQ), diff 431c4d0e..fc6ec0fa

plan as a whole: fit_with_fixes -- both blockers (F1, F2) are closed and measured; five text fixes (N1-N5) go in before the builder starts, none reopens the design
F1: fit -- fixed as asked: `--ancestry-path` lists nothing where plain `X..b` lists main's `m2` (measured)
F2: fit -- fixed as asked: rule (c); an incidental edit no longer clears, an empty commit with `kept: k` descends from X and carries the line (measured)
F3: fit_with_fixes -- fixed as asked on a9273847 and on the cost; the new number "12 of them still hold the kept blob" is wrong (N4)
F4: fit_with_fixes -- all three points fixed as asked and reproduced; the added claim that the two `-c` settings keep local config out is false (N1)
F5: fit -- fixed as asked: entries are (mode, object id) in rules 2 and 3
F6: fit -- fixed as asked: the exception stands under Error direction
F7: fit_with_fixes -- fixed as asked: attributes at head, the note, the corrected `worklist.py` claim; the open gap needs a node (N5)
F8: fit_with_fixes -- fixed as asked, pair by pair; clearing was not carried to pairs (N2)
F9: fit -- fixed otherwise, and it holds: "each (merge, path) is cleared by itself" gives the same reds as "descend from every merge"; `kept()`, the third item, `mechanisms.json`, the docstring and the door text are as asked
F10: fit_with_fixes -- rows 2a-2d, the other checkout and the one world are as asked; the old mirror row (second parent kept) was dropped (N3)
rule 3, codable without a guess: fit_with_fixes -- yes for two parents, the git command decides; not for an octopus (N2), and one sentence contradicts the command (N2)
rule 4, codable without a guess: fit_with_fixes -- yes for the red; whether a cleared path prints the note is open (N5)
VARIETY: fit -- unrelated histories now have a verdict and a door; an unknown driver prints a note and stops nothing
otherwise: fit_with_fixes -- tried: worktree attributes unlike head's, `merge.default`, `merge.renameLimit`, `diff.renameLimit` (N1); an octopus with two dropped parents (N2); a restore on a side branch cut from X (N2)

## Findings (all fix before merge, none blocks the plan)

**N1. Rule 1 (spec:31) and "Local git config must not move the verdict" (spec:80).** `merge-tree` reads attributes from the checked-out tree, and other config moves it too. The scratch merge XX is clean: p1 edits line 30, main line 5.

| what differs locally | rule 1's call | effect |
|---|---|---|
| nothing | clean | the dropped edit is red |
| `.gitattributes` in the worktree has `k -merge`, head has none | `k` conflicted | wrong green |
| `merge.default=binary` | `k` conflicted | wrong green |
| `merge.renameLimit=1` or `diff.renameLimit=1`, three renamed and edited files | clean becomes three conflicts | rename results move |

This is F7's defect (whose attributes are read) in the call F7 did not name. A pinned form gave the clean result under all of these at once.

Replacement for the command: "`git --attr-source=<head> -c merge.renames=true -c merge.directoryRenames=conflict -c merge.renameLimit=0 -c merge.default=text merge-tree --write-tree --allow-unrelated-histories --name-only -z --no-messages Pi Pj`". Replacement for spec:80: "Local git config and the checked-out tree must not move the verdict: the global option and the four `-c` settings of rule 1. `.git/info/attributes` and a user-wide attributes file still apply; not covered." The version floor (spec:76) then becomes that of `--attr-source` (estimate, not verified: 2.41); state one floor.

**N2. Rule 3 (spec:37-42) and spec:84.**
- Octopus: A belongs to a pair, but clearing is keyed on (merge, path). Scratch `oct` = `-s ours` over m1 (line 5) and p1 (line 30). A(1,2) holds `k` 6f771131, A(1,3) holds 7c5308ba. If the coder keeps one A per path, restoring only m1's edit clears `k` while p1's edit is still gone: wrong green.
- "nor does a commit that came in through a later merge" contradicts the command. A branch cut from X that restores `k` and is merged back is listed by `--ancestry-path` (`ebe88da restore-side`), and rightly clears. The sentence came from the first verdict; it is wrong there too.

Replacement for spec:42: "A commit that merely changes the path does not clear it, nor does a commit that does not descend from X, by whatever merge it arrived." Add to rule 3: "In an octopus a path is kept per pair, each with its own A; (i) clears only the pair whose A it equals, and the path stays red while any pair is uncleared. The row names the parent of the first uncleared pair. A restore that joins several parents' edits equals no single A and is declared by (ii)."

**N3. Test rows (spec:96-107).** Every row keeps parent 1. Code that tests only "X's entry equals the first parent's" passes all ten, although rule 2 says k = i or j. The first revision had the mirror as row 6. Add to row 1: "The mirror, a merge whose tree keeps the second parent's `k.txt` over the first parent's clean edit (built with `git commit-tree`): exit 1, `parent 2`." It ranks above row 6. Row 6 can also guard N1: the checked-out branch gives `k.txt` the attribute `-merge`, and row 1's head stays red.

**N4. Premise (spec:16-17) and result.md, the paragraph above "Answer".** "12 of them still hold the kept blob" misreads the first verdict, which said 12 of the 13 paths *wrongly cleared* by the old rule at 92dea137. Measured at `origin/ccr-31bbe3ed-ng613n`: 514b3e85 holds 15 of 15, 92dea137 16 of 17. The two merges share 5 paths, so they are 27 distinct files, and all 27 hold a kept entry. Replacement: "with 27 files (32 merge-and-path pairs) of main's edits still reverted; at the head of that branch all 27 still hold a kept blob." Change "the 32 reverted files" at spec:21 to 27. The coordinator's decision gets stronger, not weaker.

**N5. Rule 4 (spec:43-48), small.**
- Say which paths print: "Each such path that is not cleared prints one note, for its oldest merge."
- "A known gap named in the pull request" leaves a residual with no executor. Give it a work-list id, owner the coordinator: `worklist.py check --base` compares the text of owner-words records, not only ids.
- spec:79 ends in a broken sentence, "the Actions runner is."; finish it or drop it.

## Seam and class notes

class completeness: surface = "what outside the two parents can move the automatic merge, and what counts as evidence of clearing". Walked: attributes source, merge and diff config, driver output and driver failure, exit codes, unrelated histories, commit origin (main's, side branch, descendant), parent count, which parent was kept. Not run: symlink and submodule entries, criss-cross, `.git/info/attributes`.

Standing exclusion: the driver skip of rule 4, now printed as a note.

## Spot-checks

- F1 with its control: `--ancestry-path X..b` empty, plain `X..b` lists `m2`.
- F4: unrelated histories exit 128 without the flag, 0 with it; a tree id as parent exits 1 with empty stdout, so the "full object id" test catches it.
- Driver output: `noise\n<id>\0`; the id is the last line of the first field, as rule 1 says. A conflict adds `k\0`; there is a trailing empty field.
- `check-attr --source=XX` gives `unspecified` where the worktree gives `dd`; a bad source exits 128. `merge`, `-merge`, `binary` give `set`, `unset`, `unset`.
- Rule 3 on history: 27 paths red on the ccr branch, 4 on `origin/w/dash-int`; (i) clears none.

probe: none -- plan gate, no code exists

## Trail

- Read whole: spec revision 2, the first verdict, the result.md diff, landing.py, test_landing.py, measure.py, the first verdict's proto.py, .gitattributes; in part: mechanisms.json, ci-jobs.json, revision 1's test rows.
- git version 2.43.0 in this container; its release notes are not installed, so the two version floors stay estimates.
- Scratch repository: session scratchpad, `t-10961HJZ-1/r` (tags X, XX, m1, rb; branch oct).
- `held.py origin/ccr-31bbe3ed-ng613n 514b3e85 92dea137`: `kept 15 held at head 15`, `kept 17 held at head 16`, `distinct paths 27 held 27 red under rule 3 27`.
- `held.py origin/w/dash-int a9273847`: `kept 4 held at head 3 ... red under rule 3 4`.
- The foreign-write hook refused two scratch-setup commands as aimed at the main checkout, because the scratch folder did not exist yet; after creating it first, the same work ran. No git state of the main checkout was changed; `merge-tree` left loose objects there, no ref.
