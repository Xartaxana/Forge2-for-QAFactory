# Phase 3: what the Lead measured for the spec (M1 to M3)

28.12.2026, session 3ddd721b, git 2.56.0.windows.2, Windows 11. The release: built from d6797ef5a. The commands are those of
section 9 of `forge/specs/20261228-forge-standalone-phase3-spec.md`; the scripts were scratch and are not kept.

**M1. `git merge-file -p --diff3 --marker-size=60`, separator `#~forge-end-of-line~#`.** The sixteen cases give the exits of the
brief's table. With `--ours` each case ends with 0 and leaves no marks. A clean change of the release beside a clash, on the next line
or five lines away, comes in as it should. Two results of `--ours` to know:

- The release moved a rule, the project had changed it (L6): the project's text stays at the old place AND the delivered text
  comes at the new one, so the page then holds the rule twice.
- The project deleted rule 3, the release reworded rule 4 (L10): the project's lines win, so the rewording of rule 4 does not come
  unless the person wrote it into the page before the call.

**M2. The joined `.gitattributes`, `core.autocrlf=true`.** With the forge's head alone every tracked text file of the checkout shows as
changed. With the joined text (`* !text`, the project's lines, the forge's folders `-text`) `git status` names the new files only;
`a.txt` is `unspecified`, `forge/x.md` and `CLAUDE.md` are `unset`. As the draft expects.

**M3. `.claude/settings.json` merged by lines, own hooks joined by `json.dumps(indent=2)`** (the release's bytes are that form):

| The project | The release | Result |
| --- | --- | --- |
| own `SessionStart` hook, first in its list | one more `PostToolUse` | clean, valid, all hooks there |
| the same | one more `SessionStart`, last in its list | clean, valid, 3 entries |
| the same | a new event | clean, valid |
| the same | another command of `PreCompact` | clean, valid |
| own `PreCompact` entry, last | one more `SessionStart`, last | clean, valid |
| a new event of its own at the end | a new event at the end | a clash, exit 1: it stops |

So the two JSON files stay in the list `lines`.

**M4** (does a live session take a changed hook) was not run: the draft's closing line holds in both cases.

**From the trial on GitHub, the same day.** A project started on Windows and pushed was red there: two rows of `test_hooks.py`, since
the hooks were committed without the executable bit (`core.fileMode` is false on Windows, so `git add` takes 100644). On Linux git
skips such a hook without stopping. A line to stage by hand is easy to miss. Node N6 of phase 2 gets the fix; the installer has to
use the same one, and a later `git add -A` on Windows keeps a mode that stands in the index.

**One pass instead of two** (asked by the other vendor's review). Is the marked output of `--diff3`, each clash replaced by the
project's lines, the text that a second call with `--ours` gives? 600 random pages (3 to 14 lines, one to five edits a side: reword,
the same reword on both sides, delete, add, move, a blank line), the separator line after each line, seed 7:
`trials 600 with a clash 395 differ 0`. So one call is enough, and each line that does not come belongs to a clash that is known.
The script: a loop over `git merge-file -p --diff3 --marker-size=60 m b t` and `git merge-file -p --ours m b t`, texts compared line by line.
