# Phase 3: install and update (L-705ZSB, t-11394ZSB)

designer: this file. Brief: `forge/specs/20261228-forge-standalone-phase3-brief.md`; none of its rulings was proved wrong. The critic's twelve findings (`forge/specs/reviews/20261228-forge-standalone-phase3-spec-review.md`) are in the text; seven nodes instead of the brief's 5 or 6: accepted by the Lead. Read in `C:/QAFactory/forge2-wt/read-ph3`. No shell: every number of lines or seconds is an estimate.
other-vendor: run on 28.12.2026, one session, `forge/specs/reviews/20261228-forge-standalone-phase3-spec-other-vendor-review.md`; what was real in it is in the text.
manifest-skip: line-level readers -- section 11 names the files; each builder greps again at its base.

## 1. Scope, invariants, checks

| # | Invariant | Held by |
| --- | --- | --- |
| U1 | No line and no file of the project is lost or replaced without being named before the writing. | Sections 3 to 5; `page_merge.py::lost` |
| U2 | No line the release changed is dropped silently. | `page_merge.py::lost`, before the writing |
| U3 | What is written is what was shown. | The plan code, section 2 |
| U4 | A run that stops before its writer has written nothing; one cut while writing names what stands and the undo. | The writer is called last, from one place |
| U5 | git can undo every write. | The clean check, section 2 step 7 |
| U6 | A row of the project's manifest names the delivered text its copy grew from, never a text that is not in it. | Section 6 |
| U7 | A project answers for its own changes only, never for the release's. | Section 7 |
| U8 | An old copy never judges a newer form. | The tool runs from the release folder |

variety: none -- the factory's package does not change; "a project built otherwise" is answered by the edges.
Siblings, axis 1: `start_project.py` is called; `forge_build.py` shares the manifest's one reader and writer (N1), but its staged rename makes a new folder, and here a tree stands; the stores' merge driver merges records, not lines; the factory's update replaces a folder it owns whole.
Checks added, owner, class: the release's and the project's manifest -- data (code), shape and xref; the clean check, the links, the plan code -- data, safety; a line both changed -- intent (the person); whether a joined page reads well -- judgment (the project's critic).

**Direction of error.** The tool may stop where a person sees no clash, never join where one exists. The manifest now also excuses cuts and raises (section 7); the error there is a project's cut told as the release's. Adversarial inputs: a hand edit of `forge/delivered/` (the next update refuses on its digest, and a range without a new version excuses nothing); a hand edit of the manifest (a digest alone excuses nothing; a version and digests forged together would, and stand in the diff of a file only the tool writes: discipline, detector: the review of the pull request).

## 2. The command

`python -B RELEASE/forge/tools/install.py PROJECT [--part ID]... [--keep-mine] [--write PLAN]`
and, where the project has no data file yet: `--session S --chat-language L --product NAME [--origin URL]`, handed to `start_project.py` as they are.

New files under `forge/tools/`, all core, so they ship: `install.py` (command, plan, writer), `install_joins.py` (first meeting of two files, parts, keys), `page_merge.py` (three texts of a page), `release_manifest.py`.

| Exit | Means |
| --- | --- |
| 0 | the plan is printed, or written and checked, or there is nothing to do |
| 1 | stopped: a line or a file waits for the person, a refusal, a write cut half-way, a red closing check |
| 2 | cannot judge: usage, a broken release or manifest, git absent |

Every refusal ends with `; door: <act>`; all are printed together (`words.refusal_text`).

**Steps of `install.py::main`.** Steps 1 to 8 only read; both forms of the call run them.

1. `release_of(folder)`: the incoming manifest, read once, and the bytes of each file of it. Each digest and the whole digest must match. `folder`: the root of the running copy.
2. `project_of(target)`: the target is the top of a git checkout; its manifest, kept texts and data file, each read once.
3. `versions(...)`: section 6, the table of versions.
4. `stores_fault(target)`: `worklist.read_store`, `words.read_halves` and `project.load` of the incoming tools on the project's files, those that stand; then each table of `project.TABLES`: the text that will stand after the run, joined with the project's half under `forge/project/`. An error is a refusal. For a store the line holds the schema the file names and the one the tool expects; for a table, the reader's own line (it names both files and the row or key), `door: change forge/project/<file> there, commit, run again`.
5. `rows_of(...)` -> one `Row(path, act, before, after, note)` for each path. A pure function of the bytes read; sections 3 to 5 are its cases.
6. `delivered`, `manifest`, data file: their new bytes, as rows like the others.
7. `place_faults(target, rows)`: links, folders, names, git's state (section 8). The clean check covers every path that the standing manifest names, every path of the incoming one that belongs to the core or to a part that is here or is named by `--part` (never the part `page`: `README.md` and `LICENSE` are the project's), `forge/delivered/`, the data file and the manifest, not only the paths to write: a run that was cut leaves files that F4 and F12 would take for text brought by hand. The same version with the same digest and no `--part` takes this check too: a run may have been cut after the manifest was written. Clean, the data file there and the bits set: `the same version, nothing changed`, exit 0. Else what is left is the plan: the start, or `mark_exec`.
8. The plan is printed. Its code: the first 12 hex digits of sha256 over the release's digest, the word `--keep-mine`, each clash shown (page, its three texts) and each writing row's path, act, digests before and after. The clashes are in it because a page kept as it is has no writing row: its text could change after the dry run and the code stay. On an install the plan also lists the files the start will make (`start_project.targets_of`), and its code covers them and the options handed to it.
9. With `--write PLAN`: another code -> exit 1, nothing written, the new plan printed. Else `write_rows`, the start where needed, the closing check.

**The plan, printed:**

```
forge 1.0.0 -> 1.1.0 in C:/work/bakery; <the changelog's sections above 1.0.0>
comes: 21 files changed, 12 new, 1 gone: <each path>
by lines: forge/COORDINATOR.md: 4 lines come, 3 are yours, 0 wait
yours, the new version is not in: forge/tools/words.py (yours since 1.0.0) <at most 40 lines of difference, the git diff --no-index command for all>
deleted by you, not brought back: <paths>
hooks the host will run: <event, matcher, command>, as before; one added or gone with its whole object
parts here: api; not here: other-vendor (<what it gives>): --part other-vendor
to write it: python -B ... --write 3f2a91c0d4e7
```

**The writer.** `write_rows(target, rows)`: folders, then for each row a new file beside the path (`<name>.forge-new`) and `os.replace`; deletions; the executable bit where the system has one. Order: general files, `forge/delivered/`, the data file, `forge/manifest.json` last. An `OSError` stops it: `not finished: <path>: <why>; written: <n> of <m>`, then the undo of what this run alone wrote: `git restore --source=HEAD --staged --worktree -- <the paths HEAD has>`, and for the new paths and each `<name>.forge-new` `git rm --cached`, then `git clean -f -x`. The manifest is still the old one. The next run finds the paths dirty and refuses; it cannot know whose they are, so its one command loses nothing: `git stash push --all -- <the paths, hidden ones left out>`, and `git stash pop --index` brings them back, the staged too (t-11461ZSB: the undo printed there took a person's own rule and untracked file).

**The closing check.** (a) every written path is read back and its digest compared; (b) `project.py check` of the project's own new copy, as a process; (c) dropped: the plan above it names each changed page with its counts, and no edge reads a sum; (d) `not judged: tests, CI rows, your own tools; run python -B forge/tools/ci.py --local`, and the command to stage: `git add -A -- <top names>`; (e) `end every session that is open in this project and start a new one: an open session keeps the rules it has read, and may keep its hooks`.

Before (d), after the start, `release_manifest.mark_exec(root, paths)` runs over the rows with `exec` whose files stand: `git add --chmod=+x -- <all of them>`, as the start does today. It stages these few files with their content (measured in N1, 28.12.2026: `git update-index --chmod=+x` stages the content too, so no shorter way leaves it out), line (d) says `staged already: <n> files with the right to run`, and a later `git add -A` keeps the mode on Windows too. What git refuses is printed with the command to run by hand.

Line (e) holds whether a host reloads hooks or not: rules that were read stay read. A session started after the update reads all from the disk. An open one's hook may meet a half-new tree for seconds, so the plan says: `let the sessions open here finish first`.

## 3. Files

D: the digest in the project's row. P: the project's bytes. N: the release's. Equal always means also "equal after CR LF is folded to LF".

| # | Case | Outcome | Row afterwards |
| --- | --- | --- | --- |
| F1 | P = D, N another | replaced | N |
| F2 | P = D = N | nothing | N |
| F3 | P differs from D by CR LF alone | as F1; `line ends of <path> were converted` | N |
| F4 | P = N, D another: the person took the new text by hand | nothing | N, no `from` |
| F5 | P edited, N = D | stays; counted as yours | N, no `from` |
| F6 | P edited, N another, compared by lines | section 4 | N, kept text N |
| F7 | P edited, N another, any other file | stays; the difference shown, on every update | D stays, `from` the version of D |
| F8 | absent in the project, D and N there | not brought back, named | D stays, `from` |
| F9 | P = D, gone from the release | deleted | none |
| F10 | P edited, gone from the release | stays, `yours now: <path>` | none |
| F11 | no D, nothing at the path, N of the core or of a part that is here | comes | N |
| F12 | no D, a file stands there | equal to N: recorded; equal but for CR LF: as F3. Else section 5 | N, or none when it stays the project's |
| F13 | `.gitignore`, `.gitattributes` (`until`) | the head is judged as a file by F1 to F7; the lines below the marker are copied byte for byte | digest of the head |
| F14 | edited, and compared by lines only from this release on | no delivered text exists: F7 | D stays, and the row gets no `by` until the project's file equals a delivered text |
| F15 | absent, no N | nothing | none. If a later release has the path again it is F11, a new file: it comes, named in the plan, and the person deletes it again |

- A line that leaves a page because the release moved it into a file that stays the project's (F7) or stays away (F8) is named: `leaves <page>; the release has it in <file>, which stays yours: put it there by hand if you want it`. Found by equal text (normal form) of each line that goes from a line page over the release's files that do not come.
- A renamed file is F9 (or F10) and F11; F10 and F11 of one base name are shown side by side.
- `.github/workflows/ci.yml` is written by the start and has no row. One extra pair in `rows_of`: where that file, or `forge-ci.yml`, equals the delivered `forge/start/ci.yml` (by D), it follows the new one; else, when the shipped text changed, the difference is shown.
- Digests of the kept texts are judged in step 2: for each row with `"by": "lines"` the file under `forge/delivered/` must have the row's digest. Absent, cut or edited: refused, `door: git restore --source=<commit> -- <path>, from the commit of the last update`.

## 4. Pages compared by lines

**The list** is the key `lines` of `forge/forge-build.json`: `CLAUDE.md`, `AGENTS.md`, `.claude/agents/{architect,builder,critic,designer,scout}.md` (five full paths), `.claude/skills/boot-diet/SKILL.md`, `forge/{COORDINATOR,PRINCIPLES,calibration,CLOUD,siblings}.md`, and `.claude/settings.json`, `.codex/hooks.json`. The JSON files are in, so that new hooks reach a project with hooks of its own; they are joined by key and hook, as the end of this section says.

**The merge.** `page_merge.merge(mine, base, theirs, keep_mine)` -> `Merged(text, clashes)`:

1. CR LF is folded; each text gets a last line end; a text that holds NUL or is not UTF-8 is `Cannot`, naming the page. A UTF-8 mark is part of the first line and stays the project's.
2. After each line of the three texts the constant line `SEPARATOR` is put (a printable text no page holds; one that does is `Cannot`). The three go into a temporary folder outside the project.
3. `git merge-file -p --diff3 --marker-size=60 mine base theirs`, with every `GIT_*` dropped. Exit 0: clean; 1 to 127: that many clashes; anything else: `Cannot` with git's line.
4. Separators go out. Clashes are read from the marked output: the base's, the project's and the release's lines of each.
5. With `keep_mine` each marked clash of this same output is replaced by its project lines; git is not run a second time, so every line that does not come is known by its clash. The text equals that of `--ours` (600 random pages with moves and repeated lines, 395 of them with a clash, no difference: the recon file).

Written files have LF ends; the plan says it when that changes a page.

**The guard.** `lost(mine, base, theirs, text)` counts each line in the whole result and does not take git's word. For a line that stands x times in the project's page, y in the base, z in the release's: it must stand at least max(x, z) times where both sides added it, else at least x + z - y (never below 0, and at least once where both pages hold it). It may stand at most min(x, z) times where both sides took it out, else at most x + z - y.

- Fewer: on a page with no clash the update stops, `cannot join <page>`; `door: put your lines into the release's file, commit, run again`. With `--keep-mine` a line of the release that belongs to a clash is expected here, and the plan names it: `does not come: <page>: <line>`; any other missing line stops the update.
- More, where a side had taken the line out: never a stop. The plan names it: `stands, though one side took it out: <page>: <line>`. This is a rule that one side deleted and the other moved, and a rule you changed and the release moved (L6): the page then holds both.
- More than either page holds it, a line both sides added at two places: never a stop either. The plan names it: `stands twice: <page>: <line>`.
- `lost` is called on every page, a clean join too (critic t-11435ZSB: `merge` alone does not see a line both sides came to by different roads).


| # | A rule line | Comes | Shown |
| --- | --- | --- | --- |
| L1 | only the release changed, added, deleted or split it | the release's | counted as come |
| L2 | only the project changed, added or deleted it | the project's | counted as yours |
| L3 | both changed it alike | that text | -- |
| L4 | both changed it | **stops** | page, line, the three texts |
| L5 | the project changed it, the release deleted it | stops | the release side `(deleted)` |
| L6 | the project changed it, the release moved it within the page or to another | stops | as L5, and `the release has the delivered text in <page>`, found by equal text over its line pages; `to keep one copy, move your line to that place first` |
| L7 | the project deleted it, the release reworded it | stops | the project side `(deleted)` |
| L8 | the project deleted it, the release moved it to another page | it comes there | `came to <page>, you had deleted it in <page>` |
| L8a | the project deleted it, the release moved it within the page, or the reverse | it stands at the new place | `stands, though one side took it out` |
| L9 | both added at one place, the end of the page too | stops | both |
| L10 | the project's deleted rule stands above a reworded one; own lines right above a reworded first line; an edit after a paragraph added between repeated blank lines | stops, though a person sees no clash | as L4 |
| L11 | a line that stands several times in the page | merged by place; `lost` counts it as often as it must stand | -- |

L10 is not worth code: it costs one answer, and a matcher of ours could join wrongly.

**The answer.** It is the text of the line in the project's own page. After a stop the person leaves the line (keep mine), writes the release's text, or a third one, and commits the page. The next run:

- the release's text taken, no other clash at that place: L3, nothing waits;
- a line kept or rewritten, or a clash of the kind L10: it stops again and says `to keep your pages as they are at these places, add --keep-mine`. With that word the plan shows every clash with its three texts, what does not come and what stands twice (the guard), and gives the plan code; `--keep-mine --write <code>` writes it. A page or a release that changed since gives another code, so nobody settles a line that was not shown.

After that run the kept text is the new release's, so the line is settled: the next update stops at it again only if the release changes it a third time, and shows as the base the text the person decided against. The page and the update's commit are the record.

The three planted cases are L2, L1 and L4: nothing is written until L4 is answered.

**The two JSON pages** (`page_merge.JSON_PAGES`) are not compared by lines: `merge`, `lost` and `counts` never see them. `merge_json(mine, base, theirs, keep_mine, page)` gives a `Merged`, the type as it is. They stay in the key `lines` and keep `by`, for the delivered text.

1. **Read.** Each page is parsed (no key twice, no NaN) and judged by `ratchets.hook_entries`, and must be writable as UTF-8.
2. **Keys.** Objects on both sides are joined key by key; the key `hooks` is step 3's alone. The lists `permissions.allow`, `deny` and `ask`, where both sides hold one, are joined by item: the project's items, less those the release took out, then the release's new ones; a clash when both took out one item and the release added one the project's list lacks; it holds the release's whole change of that list. Any other value, any other list too, is one unit: changed by one side, that side's; by both alike, that; by both differently, or changed here and deleted there, a clash.
3. **Hooks.** The unit is the hook's own object (command, type, timeout, all of it). Compared is the list of places it stands at: its event, and what its group says beside `hooks`, the matcher among it.
   - Another place: the same hook, moved. Rule 2 holds for the list of places.
   - Another command or timeout: one hook taken out and one added; the file says no more. Taken out: the release has it at fewer places than the delivered text; added: at more; a moved hook is neither. What the release took out **at one place** and what it added there is one change. It is a clash when one of its hooks clashes by rule 2; or the project too took one of those out there, while its page lacks an added one there; or the project took one of those out there and put its own there, while the release added none there.
   - A clash holds the whole change, and every change that shares a hook with it: an old hook never goes while its new wording waits.
4. **Clash.** Without `keep_mine` no text; with it the project's side stands there and all else is joined.
5. **Write.** The project's document is changed in place. A hook that comes goes to the end of the first group of its place, else into a new group at the end of its event; what comes stands in the release's order, each object as the release wrote it; new keys go last; a group or event the join empties goes, after the additions, so a reworded group keeps its position. The project's indent (2 where none is seen), non-ASCII as it is, LF, no UTF-8 mark. Where nothing comes and nothing goes, the project's bytes are returned.
6. **Read back.** The new text must hold each hook exactly where step 3 put it, and each key and item as step 2 left it, else `Cannot`.

A place is always taken from one page, so no hook stands where neither has it. A hook the release adds comes under the release's matcher, also where the project chose another for its neighbour.

**Shown.** Such a `Clash` has `line` 0 (the plan then prints no line number) and one line for each key, right, or hook and place; of keys and rights only what the three pages do not all say: `model: "opus"`, `PreToolUse {"matcher": "Bash"}: {"command": ...}`; an empty side prints `(deleted)`. A key, a right or a ban that comes or goes is named, `comes: <page>: <line>`, `goes: <page>: <line>`, on a page nobody changed and on a new page too. With `--keep-mine` each release line the project's side lacks is named: `does not come: <page>: <line>`. No count of what comes and what is the project's: each is named. Printed: `by key and hook: .claude/settings.json: 0 wait`, the clashes; the closing sum of rule lines leaves it out. A written page gets `written anew, line breaks and escapes may change: <page>`.

**A way through.** `--keep-mine` never refuses a clash; only a broken page stops it (B1 to B3). The kept text is then the new release's, so the clash returns only when the release changes that hook or key again. To have your matcher with the release's command (H3 as `Edit[a2]`), write it, commit, and run with `--keep-mine`.

**Can run twice.** (a) The release changes a hook's command and matcher at once: if the project had reworded or moved it, it stops, and with `--keep-mine` both run; if it had deleted it, the new one comes without a stop. (b) At the first meeting the project has the same script in other words. (c) The project put a reworded copy beside ours. The plan's hook lines show the new one as `added`; the door is to delete one.

**The decision table.**

`Bash[a t]`: one event, matcher Bash, hooks a and t; a1, a2: a reworded; keep: the page after `--keep-mine`. The first column is the id of the row in `test_json`; B rows are in `test_json_refused`.

| Id | Base | Project | Release | Outcome |
| --- | --- | --- | --- | --- |
| H1 | Bash[a] | Bash[a own] | Bash[a2 t] | Bash[own a2 t] |
| H2 | Bash[a] | Edit[a] | Bash[a t] | Edit[a] Bash[t] |
| H3 | Bash[a] | Edit[a] | Bash[a2], or none | stops; keep Edit[a] |
| H4 | Bash[a] | Edit[a] | Agent[a] | stops; keep Edit[a] |
| H5 | Bash[a] | Edit[a] | Edit[a] | nothing waits |
| H6 | Bash[a] | Bash[a own] | Agent[a] | Bash[own] Agent[a] |
| H7 | Bash[a] | none | Bash[a2], or Agent[a] | stops; keep none |
| H8 | Bash[a] | none | Bash[a t] | Bash[t] |
| H9 | Bash[a] | none | none | nothing waits |
| H10 | Bash[a] | Bash[a1] | Bash[a2], or none | stops; keep Bash[a1] |
| H11 | Bash[a b] | Bash[b] | Bash[a2 b2] | one stop; keep Bash[b], a2 and b2 named |
| H12 | none | Bash[t] | Bash[t] | once |
| H13 | none | Edit[t] | Bash[t] | stops; keep Edit[t] |
| H14 | Bash[a] | Bash[a2 own] | Bash[a2] | nothing waits: taken by hand |
| H15 | Bash[a] | none | Bash[t], no kin of a | stops, though a person sees no clash; keep none, t named |
| H16 | Bash[a] | Bash[a a] | Bash[a t] | Bash[a a t] |
| H17 | Bash[a] | Bash[a a] | none | stops; keep Bash[a a] |
| H18 | Bash[a b] | Bash[a b own] | Bash[a] | Bash[a own] |
| H19 | Bash[a] Edit[a] | Bash[a] | Bash[a] Edit[a2] | stops; keep Bash[a], a2 named |
| H20 | Bash[a] | Edit[a] | Agent[a] Bash[t] | stops; keep Edit[a] Bash[t] |
| H21 | Bash[a b] | Bash[b own] | Bash[b] | stops, though a person sees no clash; keep Bash[b own] |
| G1 | -- | an empty group | -- | stays where it is |
| G2 | -- | -- | an empty group, or hooks in a new order | does not come, not named: no hook in it |
| G3 | a third key in a group | -- | that key changed | its hooks moved: H4, H6 |
| K1 | `model` | changed | changed otherwise | stops; keep the project's |
| K2 | allow [x] | [x own] | [x2] | [own x2] |
| K2a | allow [x] | [x1] | [x2] | stops; keep [x1], x2 named |
| K2b | allow [x] | [ ] | [x y] | [y] |
| K2c | no `allow` | [p] | [r p] | [p r] |
| K2d | allow [x] | [ ] | [x2] | stops; keep [ ], x2 named |
| K2e | allow [x] | [x1] | [ ] | [x1] |
| K3 | a key | deleted | changed, or the reverse | stops; keep the project's |
| K4 | -- | -- | a new key | comes, last in its object |
| K5 | -- | an object | another kind of value | one unit, K1 |
| B1 | -- | a key twice, no JSON, empty, not UTF-8, wrong hook shape | -- | refused, exit 1; door: mend it, commit, run again |
| B2 | the same | -- | -- | refused; door: put the release's file in whole, commit, run again (F4), then your changes |
| B3 | -- | -- | the same | refused; door: take another release |
| W1 | -- | own order, tabs, Cyrillic | something comes | order, indent, letters stay |
| W2 | -- | CR LF, one-line lists | nothing comes, nothing goes | byte for byte |
| M1 | `{}` | own hooks and keys | any | first meeting, section 5 |

An absent page is F8, one nobody changed F2 or F5: not read here.

## 5. First meeting of two files (install, and F12)

| Kind | Join |
| --- | --- |
| `CLAUDE.md`, `AGENTS.md` | the project's text, an empty line, the forge's text. On top: releases add at the end (L9). A page that holds the forge's text whole stays as it is; one that ends inside an open code fence or comment is named |
| `.gitignore` | the forge's head to its marker, then the project's lines: the last match wins, so its exceptions hold |
| `.gitattributes` | head and marker; `* !text`; the project's lines; then `<path> text=auto eol=lf` for `forge/**`, `.claude/**`, `.codex/**`, `CLAUDE.md`, `AGENTS.md`, `logs/journal/**`: LF on every disk, and a new CR LF is folded before it is committed, in the project's own files beside them too. A file whose commits hold CR LF already keeps it, so git shows nothing as changed. The head's `* -text` alone would show every file of a Windows checkout as changed. So also where tracked files stand and no `.gitattributes`; a repository with no tracked file gets the head alone. Residual: the project's lines that keep a CR LF (`-text`, `binary`, `eol=crlf`) give way there. The plan names them, and the door: the line again at the end of the file, with the path of the project's file; an update leaves it |
| `.claude/settings.json`, `.codex/hooks.json` | `merge_json(mine, b"{}", theirs, True)`: all of the project stays, the keys and hooks it lacks come (section 4). No stop: what both have differently stays the project's and is named, `stays yours: <page>: <line>` and `does not come: <page>: <line>`. Every hook is in the plan. `disableAllHooks` stays, and is named |
| `.github/workflows/ci.yml` | not here: `start_project.targets_of` writes `forge-ci.yml` beside it |
| `LICENSE`, `README.md` (part `page`) | never installed |
| anything else, `.codex/config.toml` and a role page of the project's own among them | stays the project's and is shown, no row; each later update shows it again |

The kept text and the row are the release's alone, so the project's lines are its additions from the first day. A `.gitignore` or `.gitattributes` that holds the marker line, and a JSON file that does not parse: refused.

**A hand copy.** The project has no manifest and a path of the release under `forge/` stands: refused, `this copy of the forge has no manifest, so its edits cannot be told from its text`. When all such files equal the release, they are recorded instead (F12). The files that differ are listed. Door: delete the listed files of `forge/` alone in one commit, run again, then put your edits back; a listed file outside `forge/` is not deleted, the release's lines go out of it. `tools/install_parity.py` stands: `the kit v0.9.0 is here; its move is a step of its own, not in this version`, exit 1.

**Parts.**

| Case | Outcome |
| --- | --- |
| install without `--part` | the core alone; the parts of the release are named with what they give |
| `--part ID` | its files are F11 or F12; its id joins the manifest's `parts`; its keys that are null in the data file are set where their file stands |
| a part not here, or new in the release | not brought; the one line `not here:` |
| a part that is here | its files by section 3, new ones too |
| one or all of its files deleted | F8; `part <id> is not whole: <paths>`; a key of the data file that names one of them is named too, the person sets it to null |
| a part gone from the release | F9, F10; the id goes, and its keys that name its files become null |
| a word that is no part, `core`, `page` | refused, the known ones named |

**The data file.** A key of the new `project.KEYS` the project lacks: written `null` or `[]` where that is legal, before the closing brace, and told with its meaning; one that needs a value: refused, with the line to add (its value from `start_project.VALUES` where one stands). A key the release no longer knows stays and is named. The new text must parse to the old document with those changes, else the run refuses and prints the lines. All other bytes stay.

**Start.** Where `forge/project/project.json` is absent, `start_project.judge` runs in step 7 and its problems join the refusals; after the files stand, `start_project.main([... "--root", target])` runs from the release. It sees the manifest written, so its own `parts_of` sets the keys of the parts. With a data file there the start is not run and its options are refused. Its files are not shown by content: they follow from the release and the options, and the plan's code covers both.

**The project's own git hooks.** Where `core.hooksPath` is unset and `.git/hooks` holds a hook (a file with no dot in its name: git-lfs, pre-commit and people put them there), `session_start.py::set_hooks_path` leaves the setting alone, since setting it would silence them without a word, and its line says `unset (your own hooks stand in .git/hooks: <names>)`. The plan names them too, and how yours call the forge's: with `|| exit 1`, and in `pre-push` with one input given to both, nothing where git gave nothing (git-lfs pushed no object when the forge's hook had read the input first). Until then the forge's two hooks do not run there and CI alone judges.

## 6. What the project keeps

`forge/manifest.json` in a project is the release's, with these differences: no rows of the part `page` or of parts that are not here; `parts` lists those that are; a row that stayed behind has the old digest and `"from": "<version>"`; a row whose text is kept has `"by": "lines"` (the build writes that mark, from the key `lines`). The schema stays `forge-manifest/1`; `version`, `source`, `digest` are the last release brought.

`forge/delivered/`: one flat folder; the name is the path with `/` written `~`, and `.txt` after it (`.claude~agents~critic.md.txt`). Not the page's own name, which a host may read as rules in a subfolder too. Invariant: a row with `by` and its kept file have one digest.

| After an update in which | Row | Kept text | The next update |
| --- | --- | --- | --- |
| a file came, or a page was joined | new digest | new | measures the project's lines against the new text |
| a tool stayed the project's | old digest, `from` | -- | edited still; `yours since <from>`, though two releases passed; taken by hand meanwhile: F4; the old text put back: F1 |
| a deleted file stayed away | old digest, `from` | as it was | deleted by you |

**Versions.** `release_manifest.order(version)`: three numbers, then a version with a mark stands before the one without; marks part by part, a number before a word.

| Incoming | Outcome |
| --- | --- |
| newer, by one or by many | the plan, against the text delivered last; every changelog section above the installed version |
| the same, the same digest | as step 7 says: nothing changed, exit 0, or what a cut run left; with `--part` it brings the part; files that stayed behind are named |
| the same, another digest | refused: one version is one release; door: take the release again |
| older | refused, both named; door: git restores the older state |
| the installed version has no heading in the changelog | the sections down to the first not newer; said |

## 7. The project's own checks on the update's commit

By the code of today an update's commit is red when the release drops or rewords a rule (`rule_cuts.judge`), raises a ceiling or changes a key of `rule-cuts.json` (`size_ratchet.raised`, `rule_cuts.raised`), drops a CI row (`ci.check`) or adds a legacy row (`refs.base_findings`). The measured update was green, so it had none of these.

**One rule:** in a range that brings a new release, the general half of a table is the release's.

- `project.delivered(root, base, head, rel)`: true when both revisions hold a manifest, its `version` differs between them, both manifests have a row of `rel` with different digests, and the bytes of `rel` at `head` give the digest of the head's row. Anything else is false. No manifest at the base is false too: an install has no general half there to compare.
- `project.rows(root, table, rev, brought_to=None)`: with a head given and `delivered` true, the general half is read there, the project's half at `rev`. A ceiling of the project over a row the release dropped goes with that row. Where the two still do not join (`Broken`), both halves are read at `rev`, as today: a change is then asked for, and the check never ends with 2 because of the mix. No general file at `rev`: None, as today. Passed on by `ratchets.table` and `ci.jobs`; used by the base reads of `size_ratchet.run`, `rule_cuts.run`, `ci.check`, `refs.base_findings`. The project's own change of a twin, and a general table it edited, are judged as before.
- `rule_cuts.py::brought(root, base)`: empty when a manifest is absent at the base or at the head, or when both have one `version`: a commit without an update is judged as today. Else the delivered text of a page of the rule set at a revision is its kept text (a row with `by`) or the page itself (any other row), and only when those bytes give the digest of its row there. A page that has a row at the head but no such text there (edited, or deleted by the project) is left out on both sides, so its cuts are the project's. Lines (normal form, casefolded) and carry ids of the base's delivered texts that the head's lack are the release's own cuts, a line no more often than it left the project's copy of the page the release cut it from (a rule the project had moved to a page of its own is the project's cut): skipped, and counted in one line, `by the release: <n> lines, <m> ids`.
- `refs.py::agents_findings` judges `AGENTS.md` at the forge's home only. Elsewhere the page holds the project's own text beside the forge's pointers, and one line says `AGENTS.md not judged: a page of the project`.
- An answer to a clash that rewrites the project's own rule is the project's cut and needs its line.

The rest needs nothing: `words` gets the new `forge/forge-words.yaml` with the pages that cite it (`EXEMPT_DIRS` gains `forge/delivered`, a repeat of judged pages); `landing` meets no dropped record, since they are only added; the code ratchets judge the project's `code` rows; `project` is green once the keys are written; `pre-push` runs the new `ci.py` with the same base.

**The ceiling.** The door is the twin: `forge/project/budgets.json` may hold `"ceilings": {"rules_worker": 60000}`. `project.rows` lays each number over that key's row of the general table, so every reader sees one value; an unknown key, a row without a ceiling, or no whole number from 0 is `Broken`. `raised` compares joined tables, so a raise asks, as today, for `ratchet-raise: budgets.json rules_worker -- <W-n>` with a live word of the project's owner; on an install the base has no table and nothing is asked. The plan measures the byte rows on the texts it would write and says `rules_worker: 51200 of 50000: put a ceiling into forge/project/budgets.json before the first pull request`; the number is the owner's, so the tool does not write it.

## 8. Edges

| Edge | Outcome | Protects |
| --- | --- | --- |
| an empty folder that is a git repository, no commit yet | install; everything is new, undo is removing it | U5 |
| a folder that is no repository; one that does not exist | refused; door: `git init` | U5 |
| a subfolder of a larger repository | refused: hooks path, CI and the merge driver belong to the top; door: name the top, or make the folder a repository | U5 |
| two repositories side by side | each is a call of its own | -- |
| a linked worktree | an update runs there, and leaves the main checkout's sessions alone; an install is refused by `start_project.root_problem` | -- |
| a detached head; a bare repository | said in the closing: `make a branch before the commit`; refused | U5 |
| a merge or rebase half-way in the project | its paths are dirty, refused as such | U5 |
| a path of step 7 that is changed, staged, hidden from git, untracked or ignored by git, or a `<name>.forge-new` beside one | refused, all named. A path is clean when `git ls-files` has it and `git diff --name-only HEAD` does not name it, or when neither the disk nor git has it. A path git was told not to look at (assume-unchanged, a sparse checkout), or has and this system does not find (too long), is not clean | U1, U5 |
| a dirty path outside the list of step 7 | nothing | -- |
| a repository with no commit where a path of the release stands or is staged | refused; door: make the first commit of your files | U5 |
| a path the run will write that git ignores, `forge/delivered/` among them (`.claude/` or `*.txt` in the project's `.gitignore`) | the plan names it (`git check-ignore --no-index`): `not in your commits; change that line, or git add -f` | U2 |
| a path, or a folder on its way, that is a link | refused: the write would land elsewhere | U1 |
| a folder where a file goes, a file where a folder goes | refused, named | U1 |
| a name that differs from a release path in case only (`Claude.md`) | refused, both named, on every system | U1 |
| space, Cyrillic, a `[` in the path | paths go to git as arguments after `--`, with `--literal-pathspecs`; every printed command names the project's folder and is quoted: in single quotes where a shell would read a sign of the name; cmd then stops with an error | -- |
| no right to write, a file held open on Windows, a full disk | the half-way line and the undo of section 2 | U5 |
| the run is killed | the same state, told by the next run: dirty paths | U5 |
| a second run at the same time | both read; the later finds dirty paths or another plan code. In the seconds of writing nothing locks them: named, not held | U3 |
| a file changed between the plan and its own write | read again right before its write; other bytes: stop, half-way line | U1 |
| the release: a file absent, cut, edited; the manifest absent, empty, cut, not JSON, of another schema, naming a path outside, twice, or twice but for case | exit 2, the first path; door: take the release again. A file with no row is ignored | U2 |
| the release folder is the project, lies in it, or holds it | refused: `run the copy of the incoming release, from a folder outside the project` | U8 |
| the release folder is a git checkout with converted line ends | its digests do not match: exit 2, `the line ends were converted` when folding would match | U2 |
| the project's manifest absent | an install, or section 5, a hand copy | U1 |
| ... empty, cut, not JSON, another schema, edited by hand so that a row is malformed | exit 2; door: `git restore` | U6 |
| ... a digest in it edited by hand | the file counts as edited: it stays and is shown | U1 |
| a store absent; empty; cut; of another schema | absent: not judged, `project.py check` and the tools say it; else refused, both schemas named | U1 |
| the data file broken | exit 2, its reader's line | U1 |
| the project's page: empty; not UTF-8; NUL | empty: each line deleted, L2 or L7; refused, named | U1 |
| three planted cases in one page, as neighbours, in the first and the last line | L1, L2, L4 each | U1, U2 |
| 20 pages with clashes | all are shown in one run, one code | U3 |
| an update over two versions; over one the project never committed whole | one comparison with the last delivered text; a half-made one is dirty and refused | U6 |
| the project is the forge's home (`forge_home` true) | refused: a release is built there, not installed | U8 |
| the executable bit | set in the index by `mark_exec`, on every system, at the start, the install and each update, as the last act: a cut write leaves nothing in the index; so a bit lost earlier comes back. On Linux the writer sets it on the disk too | -- |

## 9. To measure before the critic (the Lead runs these)

| # | Command | What it changes |
| --- | --- | --- |
| M1 | the sixteen cases again with `git merge-file -p --diff3 --marker-size=60`, the separator `#~forge-end-of-line~#`, and each clash also with `--ours` | another exit than the table's: the option goes; `--ours` that drops a clean change of the release: step 5 of section 4 resolves clashes in the parsed output |
| M2 | a scratch repository on Windows, `core.autocrlf=true`, one committed text file; add the joined `.gitattributes` of section 5; `git status --porcelain`; `git check-attr text -- a.txt forge/x.md` | expected: clean, `unspecified`, `auto`. Else the project's lines alone stand below the marker and the plan warns |
| M3 | `.claude/settings.json` of the release; mine: the same with one own `SessionStart` hook joined by `json.dumps(indent=2)`; theirs: one more `PostToolUse` hook; the merge of M1 | not clean or not valid: the two JSON files leave the list `lines`, become F7, and the plan prints the hooks to add by hand |
| M4 | in a live session of a scratch project change `.claude/settings.json` and a hook's file, then use a tool | the wording of closing line (e) only |

Measured on 28.12.2026: `forge/specs/recon/20261228-L-705ZSB-phase3-merge-measured.md`. M1 to M3 came out as the draft expects; M4 was not run, the closing line (e) holds in both cases.

## 10. Tests

Strongest first. World: a scratch release of ten invented files, made through `release_manifest.rendered`, and a scratch project with one commit.

| File: test, rows | Expected | From |
| --- | --- | --- |
| `test_install.py::test_update`: the three planted cases in one page, apart, as neighbours, first and last line | dry and `--write` stop, exit 1, the page and line named, every byte of the project as before; after the answer and `--keep-mine` the three texts stand | brief, the measure |
| `::test_files`: F1 to F15, one row each | bytes, row, `from`, the word in the plan | section 3 |
| `::test_two_updates_later`: a tool edited, a line kept, a file deleted; two more releases, the second changes the kept line again | the tool stays, `from` the first version; the line stops again with the second text as base; the file stays away | section 6 |
| `::test_refused`: a table of the refusals of section 8 | exit, the name, a door, the tree unchanged | section 8 |
| `::test_plan_code`: a project file, the release, or a line of a clash that is kept, changed after the dry run | nothing written, a new code | U3 |
| `::test_cut_write`: `os.replace` fails at the n-th file; a run cut after the manifest, before the start | the undo lines, run by the test, give the first tree back; the next run finishes | U5 |
| `::test_versions`: the table of section 6 | outcome and sections printed | section 6 |
| `test_page_merge.py::test_lines`: L1 to L11 | text or clash | section 4 |
| `::test_random`: 60 seeded trials of invented pages, six changes a side | the clashes are the lines both changed; else the wanted text | brief, Measured |
| `::test_lost`: a result with one line taken out | named | U2 |
| `::test_json`: the decision table of section 4, each stop also with `keep_mine`; `::test_json_refused`: B1 to B3 | text, sides, counts; the refusal and its door | section 4 |
| `::test_json_random`: 300 seeded pages with `keep_mine` | never refused; what the project added or moved stands at its places; what the release added stands or is in a `Clash.theirs`; nothing where neither page has it; the same release again changes no byte | U1, U2 |
| `test_install_joins.py::test_join`: each kind of section 5, with a UTF-8 mark, CR LF, no last line end | the text; a second run of the same release changes nothing | section 5 |
| `::test_parts_and_keys`: the two tables | manifest, keys, all other bytes of the data file equal | section 5 |
| `test_hooks.py`: a repository with a hook of its own in `.git/hooks`; with samples alone | the setting stays unset and the hook is named; set as today | section 5 |
| `test_start_project.py`, `test_forge_build.py` | green after the move of the manifest's functions; a manifest with `by`; a `lines` path that is absent, twice, not general: exit 2 | N1 |
| `test_rule_cuts.py`, `test_budgets.py`, `test_project.py`, one table each: a release drops a rule, raises a ceiling, drops a CI row; the project does the same beside it; no manifest. With no update in the range, each red as today: a rule cut in a page that is not `by`; a rule cut in a page and in its kept text; a ceiling raised with its digest in the manifest edited; the manifest taken out at the base and brought back with a raise. A twin row dropped in the update's commit because the release took it over: not exit 2. | the first green, the second red, the third as today; the rest as said | section 7 |

`forge_build.py prove`: its first commit is made by `install.py` into an empty repository, with `--part` for each part the built release holds, so `release-tree` still runs the tests of all parts and `release-tree-core` those of the core; its second, today a file `product.txt`, becomes an update to a copy of the release with a raised version, a rule dropped, a ceiling raised and a line changed in a page the project also edited. `ci_rows` reads the entries of `ci.py matrix` at each commit anew, since an update may add or retire one. The CI rows of the second commit then judge a real update, for about 15 s more.

## 11. Readers

| Name | Readers | Outcome |
| --- | --- | --- |
| `start_project.py::manifest_fault`, `FILE_ROW`, `PARTS` | `parts_of`; `test_start_project.py` | N1: moved to `release_manifest.py`, the texts stay |
| `forge_build.py::digest_of`, `::manifest`, `SHAPE` | `build`; `test_forge_build.py` | N1: digest and rendering move; `SHAPE` gains `lines`, and with no default, so the data file changes in the same commit |
| `forge/forge-build.json` | `forge_build.py`, `forge/project/{mechanisms,project}.json` by name, the test | N1 |
| `forge/manifest.json` | `start_project.py`, now `install.py`, `project.py`, `rule_cuts.py` | N1, N3, N5; at the forge's home it is absent, and each of the last two reads that as today's behaviour |
| `project.py::rows` | `ratchets.table`, `ci.jobs`, `snapshot.py`, `carry.py` through `table`, `test_project.py`, `test_home.py` | N5: a new optional word, the old calls unchanged |
| `forge/budgets.json` and twin | `size_ratchet.py`, `crap_ratchet.py`, `go_checks.py` through `ratchets.table`; `test_budgets.py`, `test_go_checks.py`, `test_code_key.py`; `test_home.py` reads the general half alone | N5: they see the laid-over ceiling; the general file is unchanged |
| `rule_cuts.py::judge` | `run`, its tests; `carry.py` uses `walk` and `REL` | N5: a new optional argument |
| `words.py::EXEMPT_DIRS` | `words.py` alone (three uses) | N5: one more folder |
| `refs.py::agents_findings` | `refs.check`; `test_refs.py` | N5: outside the home a note, no red |
| `forge/docs/README.md`, two lines under "What it does not do" | people; `forge/forge-docs.json`; `test_forge_build.py` | N6: the lines go, a link to `install.md` comes |
| `forge/project/first-page.md` | the build | N6: the start in three commands becomes the install |
| `start_project.py` as the person's first command | first page, docs, `project.py` DOOR | N6: it stays callable by itself in a copied release; the pages name `install.py` |

Blind spots. Transitive: `ci.py` through `jobs` is run by `pre-push` and the workflow; both pass a base, no argument changes. Built paths: the names under `forge/delivered/` are made by one function, `release_manifest.kept_name`. Pinned values: `"product.txt"` in `forge_build.py::ci_rows`, one place. Prose: the phase 2 spec, section 10, history. Greps over `forge/{tools,hooks,tests}`: `budgets\.json|project\.rows\(|ratchets\.table\(|manifest_fault|digest_of\(|parts_of\(`, 79 lines in 18 files, read; `merge-file` over `forge/`, 2 files, both records, so no second caller of it. The Lead's readers list is answered by the rows above; `test_journal_dispatch.py` reads the data file the start writes, unchanged; `PAGES.md` and `ci-jobs.json` name the build's command, unchanged.

Who else writes the same: a person edits any page, never `forge/delivered/` or the manifest (discipline; detector: the digest check of the next run); `forge/project/project.json` is the person's, the start's and now this tool's, for missing keys and part keys alone; `.gitattributes` and `.gitignore` below the marker are the person's after the join.

## 12. Nodes

One at a time, in this order; `main` is green after each. Every node: `tier: builder`, `axis 1: covered`, complexity 19 or below, no id of this repository and no path a project may lack in a shipped file. DoD of each, in both shells: the eight commands of the phase 2 spec, section 10, and `python -B forge/tools/lint_ratchet.py`: exit 0; `python -B -m pytest <the node's test files> -q`: green.
Every node also owns `forge/mechanisms.json` (its rows below) and the baselines its change turns.

| Node | Code | Tests |
| --- | --- | --- |
| N1 manifest | 70 (50 of them moved) | 40 |
| N2 pages by lines | 120 | 90 |
| N2b the JSON pages | 137 | 110 |
| N3a the plan | 150 | 90 |
| N3b the writing | 110 | 60 |
| N4 joins, parts, keys | 130 | 90 |
| N5 the project's checks | 75 | 70 |
| N6 proof and page | 60, one page | 20 |
| **the phase** | **852, printed texts counted** | **570** |

**N1. One reader of the manifest.** owns: `forge/tools/{release_manifest,start_project,forge_build}.py`, `forge/forge-build.json`, `forge/tests/{test_start_project,test_forge_build}.py`.
`release_manifest.py`: `fault(doc)`, `read(raw)`, `digest_of(rows)`, `rendered(head, rows)`, `mark_exec(root, paths)`. `order` and `kept_name` come with their first caller, in N3a. `mark_exec` moves here from `start_project.py`, where phase 2's N6 puts it; `start_project.py` calls it where it calls `runnable` today, before its writes, with the hooks found in their folder (a copy made by hand has no manifest). The judge gains: the form of `sha256`, a path twice or twice but for case, `by`, `from`, `until`. A path of `lines` must be a chosen text file, UTF-8, LF, not cut at a marker, with no `~`: else exit 2. DoD also: a build shows every row equal but for the files this node changes. Gives N3a the reader. Otherwise: a caller of a moved name outside the owned files -> to the Lead.

**N2. Three texts of a page.** owns: `forge/tools/page_merge.py`, `forge/tests/test_page_merge.py`. given: M1, M3.
Section 4. Pure but for one git call in a temporary folder. Gives N3a `merge`, `lost`, `counts`. Otherwise: a git without `--diff3` or `--marker-size` -> `Cannot`, with its version.
The node is accepted on its branch and lands in one pull request with N3a, its first caller: alone, the row `vulture` is red on `merge`.

**N2b. The JSON pages by key and hook.** owns: `forge/tools/{page_merge,install}.py`, `forge/tests/{test_page_merge,test_install}.py`. After N3a, in its pull request. Replaces `json_fault` and `_hooks`, whose rule failed two critic rounds (t-11435ZSB, t-11439ZSB): a line is the wrong unit of these pages.
`merge_json` and `hooks(raw)` in `page_merge.py`. In `install.py`: `join` calls it for `JSON_PAGES` with its own count line and notes, without `said.pages` and `check_join`; `check_join` loses its JSON half, `moved_notes` the skip over `said.pages`; `clash_lines` prints a line number only when it is not 0; `hook_lines` reads `hooks(raw)`; beside it a function compares the keys and the items of the three lists in `before` and `after` of each row of `JSON_PAGES`. DoD also: `test_install.py` shows one stop, then `--keep-mine`, and each line of "Shown". Otherwise: a case the table does not name -> a clash; a shape -> `Cannot`.
Decided by the Lead, until the owner's word: the join by structure, not the critic's patch; the rights by item; a key or a right that comes is named.

**N3a. The plan.** owns: `forge/tools/{install,release_manifest}.py`, `forge/tests/test_install.py`. given: N2's branch.
Steps 1 to 6 and 8 of section 2, sections 3 and 6, `order`, `kept_name`. The tool prints the plan and its code; `--write` is not there yet. Until N4 every F12 whose bytes differ and every missing key is refused by name, `--part` is not there, and a new project gets the core. Read, judge, rows and print are functions apart. DoD also: the plan of an install into an empty repository and of an update, on Windows, output in the report. Otherwise: a case none of F1 to F15 names -> the file stays the project's, is shown and reported.

**N3b. The writing.** owns: `forge/tools/install.py`, `forge/tests/test_install.py`.
Steps 7 and 9, the writer, the closing check, section 8, and the paragraph Start of section 5. DoD also: an install into an empty repository, an update of it, and an update cut at a file held open, undone by the printed lines, on Windows, output in the report. Also two lines of the plan N3a left out (critic t-11447ZSB): the byte rows of section 7, `The ceiling`, and `let the sessions open here finish first` of section 2. The refusals of section 8 and the place checks of step 7 stand already in N3a. A row of the tests that needs no repository of its own takes none (they took 52 s for 74 rows). Otherwise: a refusal section 8 does not name -> nothing is written, the line says what was met.

**N4. First meeting, parts, keys.** owns: `forge/tools/{install_joins,install}.py`, `forge/hooks/session_start.py`, `forge/tests/{test_install_joins,test_install,test_hooks}.py`. given: M2.
Section 5 without the paragraph Start, which N3b built. DoD also: a scratch repository with its own `CLAUDE.md`, `.gitignore`, `.gitattributes`, `.claude/settings.json` with one hook and `ci.yml`: after the install all its lines stand, and `git status` shows only the joined files changed. Otherwise: a kind the table does not name -> it stays the project's.

**N5. The project's checks.** owns: `forge/tools/{project,ratchets,rule_cuts,size_ratchet,ci,refs,words}.py`, `forge/tests/{test_project,test_budgets,test_rule_cuts,test_ratchets,test_refs,test_words,test_code_key}.py`. May run beside N2: no shared file but `forge/mechanisms.json`.
Section 7. DoD also: on this repository the output of `rule_cuts.py`, `size_ratchet.py` and `ci.py check` with one base is equal before and after. Otherwise: a fifth check red on an update's commit -> the same rule; no split table in it: to the Lead.

**N6. The proof and the page.** owns: `forge/tools/forge_build.py`, `forge/tests/{test_forge_build,test_home}.py`, `forge/docs/{README,install}.md`, `forge/forge-docs.json`, `forge/project/{first-page.md,mechanisms.json}`, `forge/CHANGELOG.md`.
`prove` as in section 10. `forge/docs/install.md`, at most 80 lines, linked from the overview: install, update, a stop and its answer, what stays yours, undo, parts, the ceiling. DoD also: the three `release-tree*` rows green on the pull request; the phase's measure shown on a scratch project. Otherwise: a row red on the update's commit alone -> N5's rule is mended.

After N6 another vendor's review is owed (the plan, Price).

**Cost rows** for `forge/mechanisms.json`, `origin` of each: L-705ZSB, phase 3 of 28.12.2026.

| id, under `forge/tools/` | protects | cost | pays | detector | skip |
| --- | --- | --- | --- | --- | --- |
| `release_manifest.py` | one form of the manifest for build, start and update | 70 lines | who changes the form | `test_forge_build.py` | its readers refuse without it |
| `page_merge.py` | an update neither loses a project's rule nor drops a new one | 120 lines, 15 git calls per update | who updates | `test_page_merge.py`; its count of lines on every run | a page copied by hand: shown as edited |
| `install.py` | nothing of a project is overwritten unseen | 260 lines, seconds per run | who updates | `test_install.py`; CI `release-tree` | files copied by hand: shown as edited |
| `install_joins.py` | a project's own files and hooks survive an install | 150 lines | who installs | `test_install_joins.py` | the same |

`forge/delivered/` (15 files, under 240 KB) is no item of `size_ratchet.py::FORGE_MECH`. The rows of the changed tools get their new cost in place.

## 13. Forks

- **Q1. Where a project whose own rules stand in `CLAUDE.md` gets room.** (a) `ceilings` in its twin, each raise with its owner's word -- recommended: one door, every reader sees it, 10 lines. (b) Count the forge's lines alone: no door, but nobody sees how much a worker reads. (c) The install writes the ceiling itself: silent.
- **Q2. The answer to a line both changed.** (a) The page holds the text, the word `--keep-mine` on the dry run shows every clash beside the plan code -- recommended: no new file, no second code. (b) Conflict marks written into the page, as git does: a stopped run has then written into rules that sessions read, against ruling 5. (c) A file of answers: a second place for one decision.
- **Q3. Line ends in a project with files of its own.** (a) `* -text` for the forge's folders alone -- recommended. (b) For the whole project: simpler, but on Windows every file of it may show as changed.

With no answer the Lead builds by (a).

**Small choices closed:** own lines above the forge's; LF; a plan code, no plan file; no lock; a tool's difference holds both sides' changes, its delivered text is not kept (ruling 3).
**Left out:** a matcher for L10; an uninstall; choosing files inside a part.

## 14. Reading trail

- Whole: the brief, the phase 2 spec, the plan, both recon digests, `start_project.py`, `forge_build.py`, `forge-build.json`, `project.py`, `rule_cuts.py`, `size_ratchet.py`, `pre-push`, `pre-commit`, `session_start.py`, `budgets.json`, `rule-cuts.json`, `ci-jobs.json`, `siblings.md`, `.gitignore`, `.gitattributes`, `.claude/settings.json`.
- In part: `ratchets.py` (`base_of` to `judge_raises`, `table`), `factory_build.py` (`place_of`, `staged`, `host_name`), `journal.py` (`git_text`, `linked_worktree`, `door`), `words.py` (`refusal_text`, `EXEMPT_DIRS`, `create_empty`), `ci.py` (`jobs`, `check`), `refs.py` (`shipped`, `base_findings`), `refs.json` (`scan`), `landing.py` (docstring).
- By Grep: the paths of the built manifest of today; schema checks of the two stores (`words.py::parse_bytes` and `worklist.py::parse_store` name only the expected schema, so step 4 reads the file's own word itself); the tests of `test_start_project.py`; four mechanism rows; `.codex/hooks.json` (its form is that of `hook_entries`).
- Not read: the bodies of the tests, `TESTING.md`, `cloud_start.sh`, `forge-docs.json`, `first-page.md`.

similar: two copies of the manifest's shape (start and build): N1 makes them one.
friction: a project that edits a page with rules over several lines joins it by hand at each release.
