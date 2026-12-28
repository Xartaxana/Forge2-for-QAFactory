# Brief to the designer: phase 3 of L-705ZSB, install and update

By the Lead, 28.12.2026, session 3ddd721b. The goal document is `forge/specs/20261227-forge-standalone-plan.md`
(sections "World practice", "What the old kit knows", "What changes", "Phases", in Russian). The base is phase 2:
`forge/specs/20261228-forge-standalone-phase2-spec.md`, its section 4 above all (the manifest and how this phase reads it).
The draft goes to `forge/specs/20261228-forge-standalone-phase3-spec.md`, one draft, at most 40,000 bytes.

## What the person gets

1. The forge is put into a project, new or one that has files of its own, by one command, with a dry run before it.
2. A project may change any rule of the forge at home. An update neither loses that edit nor rolls a new text back (W-875ZSB).
3. The person learns before anything is written what will come, what stays theirs, and where a decision is theirs.

The measure of the phase, in a scratch project with three planted cases: a rule line the project changed; the same line
changed by the new version; a line both changed. The update keeps the first, brings the second, stops at the third and
names the line. A tool file the project edited is not touched and its difference is shown.

What phase 5 owns and this phase does not: the move from v0.9.0, whose files stand in other places and have no manifest;
the first real install in the second project; the tag. Every install outside this repository waits for the owner's word at
that moment, so the proof here is a scratch project.

## Measured, 28.12.2026

- The full release is 150 files, 2,670,770 bytes; a zip of all of it 903,572. The 25 pages (`.md`) are 235,481 bytes.
  Outside `forge/` stand 26 files: `.claude/` 13, `.codex/` 7, `.gitattributes`, `.gitignore`, `AGENTS.md`, `CLAUDE.md`,
  and `LICENSE` and `README.md` of the part `page`, which is never installed.
- `git merge-file` merges three texts, but two changed lines that stand next to each other give a conflict (exit 1). In a
  rule file nearly every line is a rule and neighbours are common. With a separator line put after each line of all three
  texts and taken out afterwards, the same case merges clean (exit 0) and gives the wanted text. So git's own merge can
  carry the comparison by rule lines; no matcher of ours is needed.
- That merge with separators, `git merge-file -p --diff3 <project> <base> <release>`, on sixteen planted cases of ten rules:

| Case | What came out |
| --- | --- |
| changed lines next to each other; the same change on both sides; the first and the last line; an own line added after a rule the release rewords; a rule deleted by nobody but moved by the release; a rule split in two beside an edit; no last line end in the project | clean, the wanted text |
| both changed one line; both added at one place, the end of the file too; one deleted what the other changed, either way; the release moved a rule the project had changed | stops, exit 1 |
| the project deleted a rule and the release reworded the NEXT one; own lines on top and the release rewords the very first line; an own edit right after a paragraph the release added between repeated blank lines | stops although a person would see no clash |

  So it errs to the safe side only: it stops too often, never joins wrongly. 300 random trials on the release's `CLAUDE.md` and
  `forge/COORDINATOR.md` (six lines changed by each side, 140 trials with a line both changed): the exit was the number of
  such lines each time, and each clean text was the wanted one. Whether the third row is worth code is the draft's question.
- Pages with one rule on one line (no indented continuation): the five `.claude/agents/*.md`, `CLAUDE.md`, `AGENTS.md`,
  `forge/COORDINATOR.md`, `forge/PRINCIPLES.md`, `forge/calibration.md`, `forge/CLOUD.md`, `forge/siblings.md`,
  `forge/CHANGELOG.md`, `.claude/skills/boot-diet/SKILL.md`. In the other skill pages, `forge/TESTING.md`, `forge/api.md`
  and `forge/docs/` a sentence runs over several lines, so a merge by lines could join halves of two sentences.
- An update was tried by hand: a project started from the release of phase 2's first nodes, then every file replaced by
  the release of today, one commit. 12 files came, 21 changed, none left. In the project `project.py check`, `ci.py check`
  and the CI entry `quick-a`, with the commit before as base, are green. The CI entry `suite` was not run.
- In the same project an edit of `CLAUDE.md` (own lines on top, one rule deleted, one changed) passed `quick-a`.
- The ceiling of the worker rules is 50,000 bytes (`forge/budgets.json`); the release's own take 43,196. A project that
  brings a `CLAUDE.md` of its own has about 6,800 bytes before the row `size` is red on its first pull request.

Память: `обновление форджа; правка правила в проекте; трёхстороннее слияние; установка в проект` / `forge update; three-way
merge; install into a project; project's own rule` -- found: W-872ZSB, W-875ZSB, D-43 (one three-way judge of a store, as a
pure function; the merge driver), the factory's package installed over an older one (L-577IMT); nothing against the brief.

## Rulings of the Lead (a ruling proved wrong is a finding, not a thing to work around)

1. **One tool, one road.** One command puts the forge into a project and brings a newer version; an install is the same
   comparison with nothing recorded before it. It runs from the folder of the incoming release, never from the copy in the
   project: a tool does not replace itself while it runs, and an old copy never judges a newer form. `start_project.py`
   stays the maker of the project's data and is called, not copied.
2. **The project's manifest says what stands, the incoming one says what comes.** The rows of phase 2, section 4 hold.
3. **The base text.** Only files compared by lines need their delivered text; every other file needs its digest alone. So
   the project keeps a copy of those pages only (under 240 KB), in one place, written by the tool alone.
4. **What is compared by lines** is a list in the build's data (`forge/forge-build.json`) and a mark in the manifest row,
   not a guess of the tool from the text. It starts with the pages named above that hold rules. Any other file the project
   edited stays as it is; the tool shows the difference and says each time that the new version of this file is not in.
5. **Three outcomes for a line, as the plan has them,** by `git merge-file`: only the release changed it, it comes; only the
   project did, it stays; both did, the update stops there and shows both texts and the base. Stopping means: nothing of the
   project is written by that run. The person decides in one place the draft names, and the next run takes the answer.
6. **Dry by default.** Without the word that says "write", the tool prints the plan and writes nothing. The plan and the
   writing are one computation: what is written is what was shown, or the run refuses.
7. **git is the way back.** A path the tool would write must be clean in git, else it refuses and names the paths. It makes
   no backup folder, no commit and no push. A write that fails half-way names what stands and the git command that undoes it.
8. **Files of the project's own that stand where the forge's go** (a `CLAUDE.md`, `.gitignore`, `.gitattributes`,
   `AGENTS.md`, settings of the host): nothing of theirs is lost and none is replaced silently. The forge's lines join the
   project's file, so that later updates see the project's lines as its additions. How each kind joins is a table in the
   draft. Settings that wire hooks are shown to the person before the writing, and the tool never turns off a hook of theirs.
9. **The closing check** is a part of the run: the digests of what was written, then `project.py check` in the project. It
   says what it did not judge. The old kit's lesson stands: its checks looked at files, and fourteen rule texts had silently
   gone back to the old wording. So the run counts the rule lines that came, that stayed the project's and that wait.
10. **Parts.** A project takes the parts it names. A part it does not have is not brought by an update; a part new in the
    release is told in one line. A file of a part the project deleted is not brought back.
11. **A version is not skipped silently.** An older incoming version is refused. The same version again changes nothing and
    says so. The changelog sections between the two versions are printed, since they are what the person decides by.
12. **No code for a case that has not come:** no second base for a third-party fork, no network, no plug-in of merge
    strategies, no migration engine. A changed schema of a store is a refusal with the names of both schemas until one
    really changes.

## Questions the draft must answer

- What the manifest and the kept base say after an update in which one file stayed the project's: the next update must
  neither take that file for unchanged nor lose from which version the project's edit was made.
- Where the person's answer on a stopped line is given, so that it is an edit of a file they already know, not a new
  language; and how the next run knows the line is settled, also when the answer is "keep mine" and the release changes the
  same line a third time.
- A rule moved within a file, moved to another file, split in two, or deleted by the release while the project had changed
  it; a rule the project deleted and the release rewords. For each: what comes, what is shown.
- The project's checks on the update's own commit: `rule_cuts.py`, `size_ratchet.py`, `project.py`, the commit and push
  hooks. A project must be able to land an update without writing a reason for each line that is not its own.
- A ceiling in `forge/budgets.json` for a project whose own rules stand in the same file: by which door it is the project's.
- New keys of `project.json` in a new release, and a part's keys when a part comes or goes.
- Line ends: a checkout with CR LF, a file of the project without a last line end, a UTF-8 mark, a file that is not UTF-8.
- Executable bits on Windows and Linux; a file that is a link; names that differ only in case.
- A project that has the forge but no manifest (a copy made from this repository by hand, or v0.9.0): what the tool says.
- A live session in the project while the update writes hooks and rules that this session has loaded.
- What a session started right after the update sees, and the one line that tells the person to start a new one.

## Edges the review will try

A row for each: an empty folder that is a git repository; a folder that is none; a dirty path; a detached head; a linked
worktree; a project nested in a larger repository (the two-repository workspace, a subfolder as root); a path with a space and
Cyrillic; no right to write; a release folder that is cut or edited by hand (its digests do not match its manifest); an
incoming release equal to a folder inside the project; the three planted cases together in one file, next to each other, in the
first and the last line; a line repeated in the file; an update over two versions at once.

## Form

- Nodes, 5 or 6, each with owns, edges, the DoD with commands, an estimate of code and test lines, and what the node before
  gives it. Between nodes `main` stays green. The estimate of the whole phase stands in one row.
- Tables of cases before prose. Each load-bearing claim about code names the function it was read in.
- Every new item (tool, data file, CI row) has its row for `forge/mechanisms.json`: what it protects, its origin, its cost,
  who pays, its detector, what stops a skip.
- A new main document needs the owner's word; a page under `forge/docs/` for the person who installs is allowed when the
  overview links it.
- Tests: rows in tables that stand, by `forge/TESTING.md`. `forge_build.py prove` gains the update as one of its steps when
  that costs seconds, not minutes.
- What cannot be settled without the owner comes back as a question with options; everything technical is settled in the draft
  with its reason.
- Simpler wins: when two forms do the job, the one with less code is taken, and the draft says what was left out.
