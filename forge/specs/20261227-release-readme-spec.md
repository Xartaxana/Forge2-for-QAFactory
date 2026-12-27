# Spec: the README of a release is built from the overview (L-686DJU, node N5)

Draft of designer dispatch t-11182JZI, 27.12.2026. "The plan": `forge/specs/20261226-product-docs-plan.md`. "The tool spec": `forge/specs/20261227-product-docs-tool-spec.md`. "Recon": `forge/specs/recon/20261227-t-11180JZI-release-readme-recon.md`. One node, one builder. Revised by the Lead the same day: the forks are ruled (section 12), the link model is cut to one pattern (section 3); the prototype was run. The plan critic's verdict (`forge/specs/reviews/20261227-release-readme-spec-review.md`, F1 to F9) is applied in the text. Revised 27.12.2026 (t-11205DJU): the five findings of the other-vendor review (`forge/specs/reviews/20261227-release-readme-spec-other-vendor-review.md`, F1 to F5): `--version`, the overview taken from the package's list, its empty body and odd fence count, one line ending for every part, merges in step 5. The code of section 3 is the first prototype and predates them; the tool is its carrier.

## 1. Purpose and frame

The page a stranger sees first in the public release repository is written by hand at each release, beside an overview that says the same and is kept true. After this node a command builds that page from the overview inside the package it ships with; a person writes only what changed.

- owns: `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json` (the new key `release`), `forge/mechanisms.json` (two rows, section 9), `forge/specs/20261222-first-release-notes.md` (section 6), `factory/docs/install.md` and `factory/README.md` (section 4)
- waits for: N3, and N4 (the tool spec, 6A.1: it owns `forge/product-docs.json` and the pages). Reason: the same files, nothing else. The command uses no result of either. If it is built before N3, its builder adds `text_of` exactly as the tool spec's section 4 writes it and calls `ratchets.files_of` where `files_of` stands below; N3 then finds `text_of` there.
- non-goals: `release.yml` (not needed: the README is made once per release, by a person, when the notes are written, not at each package build), the release repository, the text of the GitHub release.
- variety: `none -- the command is a forge tool; the two page edits are sentences for a reader and read no value of a project`.
- Invariants of `factory/RULES.md` the page edits touch, each with its check in the DoD: One action, one way (each fact below has one home); Identity and evidence (no claim without a carrier: the table of section 4); Text shown to a person (no internal name).
- `project differs:` the removal text names the host's instructions file and the command file as places the person chose, Claude Code's path as an example; a host with no profile keeps its command file inside `.light-factory/`. The rest `n/a -- package-internal`.
- `free agent:` no worse: text only, nothing a request reads. Outside a flow it tells an agent how to remove the factory.
- Works on a harness no package file names: yes, nothing here depends on one.
- Checks added: link resolution -- data, xref; notes form and title -- data, shape; what the sentences say -- judgment (the person who publishes, the critic of the page edits).

## 2. The command

```
product_docs.py readme --package P --notes N --out F --version V [--root D] [--data F]  -- the first page of a release: the overview of the package P, how to get it, the notes N of version V
```

**Input.** Every path is relative to the root unless absolute, as `--data` is.

- `--package`: the built package folder, as downloaded from the release run. The overview is read from HERE, not from the working tree: the digest covers these bytes, so the page and the package cannot come from two commits, and the links are tried against the files that ship.
- `--notes`: the notes file of the release, from the working tree.
- `--out`: a file that does not exist, beside the package folder. Its folder is then the release tree: `README.md`, `digest.txt`, `package/`.
- `--version`: the version being published, required. The title of the notes must carry the same text, so the notes of another release build no page.
- the key `release` of the data file (section 5). `release.overview` is one of the files the package lists, spelled as listed, and is read only then. CRLF and a lone CR of every part, `release.start` too, become LF before its links are judged.

**Output**, one file in UTF-8 with LF, parts joined by one blank line, one newline at the end:

1. the title line of the notes, with the version;
2. the overview less its own first heading;
3. `release.start`, its `{version}` and `{systems}` filled;
4. the notes without title and rules.

Prints `written: <out> (version <v>)`, exit 0. Everything is computed before the file is opened, and it is opened with mode `"xb"`: a refusal writes nothing, and CRLF is not made on Windows.

**Refusals**, all exit 2 through `ratchets.Refuse`, `cannot judge: ...`:

| Case | Message holds |
|---|---|
| `release` or a key of it missing, of a wrong type; a title pattern that does not compile or has not one group | the texts of `need` and `rx` |
| `--out` not in the folder that holds the package folder | `<out>: name a file beside the package folder` |
| `--out` exists (a file, a folder, a link) | `<out> exists; door: name a file that does not exist` |
| the write fails | `<out>: not written whole: <error>`; the person deletes it |
| `--version` not given | the refusal of `argparse` |
| `release.overview` is no file of the package's list (another path, another case, absent) | `<overview>: release.overview is no file of the package <package>` |
| the overview or the notes not UTF-8 or with a BOM, the notes absent | the path and the reason (`text_of`) |
| nothing but blank lines under the overview's title | `<overview>: nothing stands under its title` |
| an odd number of lines of the overview that start with three backticks or three tildes | `<overview>: an odd number of code fence lines` |
| the title of the notes carries another version | `<notes>: the notes are of version <v>, --version is <v>` |
| the overview's first nonblank line is no `# ` heading | `<overview>: its first line is no title` |
| the notes: no title line, or two | `<notes>: <n> title lines, the notes have one` |
| the notes: no closing rule, more than one, one right under a line of text, text above the title that no rule closes, nothing between title and rule | `<notes>: the notes run from the title to one line ---` ... |
| a placeholder in `release.start` with no value (`{verison}`; `{systems}` when the folder holds none) | `release.start: {verison} has no value` |
| a relative link to what the package does not hold | `<text>: the package holds no <path>: <the line>` |
| a link form the model does not know | `<text>: a link form the tool does not know: <the line>` |

A refusal names the line by its text (first 160 characters), not by a number: the parts are cut before they are read.

## 3. The model of links

The language is GitHub's Markdown; the tool does not own it. **Invariant:** every link of the output that GitHub would make and that is relative resolves, letter case included, to a file or folder of the release tree. **Allowed error:** a text that is fine is refused; a link shown as code (a span, a fence, a diagram, an indented block) is treated as a live one, so it is resolved and rewritten too. **Never:** a relative link copied without being resolved.

Because code is treated as live, the tool keeps no model of code spans and fences at all: there is no state in which it takes live text for code. The whole text of a part is read at once, after CRLF and a lone CR became LF:

1. **Known links:** `](target)`, for links and pictures, where the target has no space, parenthesis, angle bracket or backslash.
   - `#...`, `http://`, `https://`, `mailto:`: untouched. An anchor is not checked.
   - any other: relative. It is joined to the folder of its text (`package/` for the overview, the release's root for the other two parts), normalised, looked up among the names of the package, and written from the release's root; its `#...` is kept. `%`, `&`, `?` in it are refused: they are spellings of another path.
2. **Refused wherever it stands, code included:** any other `](`: a title, angle brackets, a space, a target on the next line; `]:`, a definition, and with it every reference link, since without a definition `[a][b]` is plain text; `href=`, `src=`, `srcset=`, the HTML forms; `click <node> "..."` with or without `href`, the link of a Mermaid diagram.
3. Bare addresses and `<https://...>` are absolute, untouched.

Measured by the Lead, 27.12.2026: over the overview, `START.md`, the eight pages and the four notes files the pattern finds 36 known links and refuses nothing.

The names come from a listing of the package, not from asking the system whether a path exists: Windows and macOS answer yes to `Docs/A.md`, GitHub does not. The visible text of a link is never changed.

The code; the Lead ran it as a prototype (section 11). Names and structure may change, the model may not:

```python
RULE = re.compile(r" {0,3}([-*_])[ \t]*(?:\1[ \t]*){2,}")
LINK = re.compile(r"""\]\((?:((?:https?://|mailto:)[^\s()<>\\]+|[^\s()<>\\%&?]+)\))?|\]:|\b(?:href|src|srcset)\s*=|\bclick[ \t]+\S+[ \t]+(?:href[ \t]+)?["']|^[ \t]*links?[ \t][^\n"'@{]*["'@{]""", re.I | re.M)


def relink(text, what, base, names):
    def target(hit):
        line = text[text.rfind("\n", 0, hit.start()) + 1:].partition("\n")[0].strip()[:160]
        if not hit.group(1):
            raise ratchets.Refuse("%s: a link form the tool does not know: %s" % (what, line))
        path, mark, part = hit.group(1).partition("#")
        if not path or re.match("https?://|mailto:", path):
            return hit.group(0)
        full = posixpath.normpath(posixpath.join(base, path))
        if full not in names:
            raise ratchets.Refuse("%s: the package holds no %s: %s" % (what, full, line))
        return "](%s)" % (full + mark + part)

    return LINK.sub(target, text).strip("\n")


def notes_of(text, what, title):
    """(title line, version, the notes): from the one title to the one rule after it."""
    lines = text.split("\n")
    heads = [at for at, line in enumerate(lines) if title.search(line)]
    if len(heads) != 1:
        raise ratchets.Refuse("%s: %d title lines, the notes have one" % (what, len(heads)))
    head = heads[0]
    ends = [at for at, line in enumerate(lines) if at > head and RULE.fullmatch(line)]
    above = [line for line in lines[:head] if line.strip()]
    body = "\n".join(lines[head + 1:ends[0]]).strip("\n") if ends else ""
    if len(ends) != 1 or not body.strip() or lines[ends[0] - 1].strip() or (above and not RULE.fullmatch(above[-1])):
        raise ratchets.Refuse("%s: the notes run from the title to one line ---, with a blank line before it; above the title stands nothing, or a text closed by a line ---" % what)
    return lines[head], title.search(lines[head]).group(1), body


def markdown(root, rel):
    return re.sub(r"\r\n?", "\n", text_of(root, rel))


def readme(root, data, args):
    row = need(data, "release", dict, "top")
    overview, systems = need(row, "overview", str, "release"), need(row, "systems", str, "release")
    start = "\n".join(need(row, "start", list, "release"))
    title = rx(need(row, "title", str, "release"), "release.title", 1)
    package, out = (os.path.abspath(os.path.join(root, path)) for path in (args.package, args.out))
    if os.path.normcase(os.path.dirname(package)) != os.path.normcase(os.path.dirname(out)):
        raise ratchets.Refuse("%s: name a file beside the package folder" % out)
    folder, files = os.path.basename(package), [path.split("/") for path in files_of(package, ["**"])]
    names = {"/".join([folder, *parts[:end]]) for parts in files for end in range(1, len(parts) + 1)}
    first, _, body = markdown(root, os.path.join(package, overview)).lstrip("\n").partition("\n")
    if not first.startswith("# "):
        raise ratchets.Refuse("%s: its first line is no title" % overview)
    head, version, notes = notes_of(markdown(root, args.notes), args.notes, title)
    values = {"version": version, "systems": ", ".join(sorted({p[1] for p in files if p[0] == systems and len(p) > 2}))}

    def value(hit):
        if not values.get(hit.group(1)):
            raise ratchets.Refuse("release.start: %s has no value" % hit.group(0))
        return values[hit.group(1)]

    parts = [head, relink(body, overview, posixpath.join(folder, posixpath.dirname(overview)), names),
             relink(re.sub(r"\{(\w*)\}", value, start), "release.start", "", names), relink(notes, args.notes, "", names)]
    try:
        with open(out, "xb") as handle:
            handle.write(("\n\n".join(parts) + "\n").encode("utf-8"))
    except FileExistsError:
        raise ratchets.Refuse("%s exists; door: name a file that does not exist" % out)
    except OSError as exc:
        raise ratchets.Refuse("%s: not written whole: %s" % (out, ratchets.describe(exc)))
    print("written: %s (version %s)" % (out, version))
    return []
```

In `run`: `readme` joins the tuple of commands; `--package`, `--notes`, `--out` are required.  The code names no product (DoD row 3).

## 4. The home of each fact (fork F1)

"Data" is `release.start` of `forge/product-docs.json`. The rule of the split: true only at the release's address -> data; true of the package wherever it lies and of use to a reader who has it -> a page ("not signed" and "which ones we ran" serve the one who is still getting it: data); true of one version only -> its notes.

| Fact of the old README | True today, carrier | Home |
|---|---|---|
| getting it: `git clone --branch v<version> <address>` | yes: the `Published` lines of the 1.1.0 to 1.3.0 notes name the tags | data, `{version}` |
| compare the digest with `digest.txt` and with the release text | yes: publishing steps; `release.yml` writes `digest.txt`. The separate run of `install --digest` is dropped: `install` compares by itself and refuses (`install.md`, "What an install refuses") | data |
| the systems | yes: `forge/factory-build.json::targets`, six | not typed: `{systems}` is the list of folders under `bin/` of the package read. `install.md` keeps its form without a list |
| not signed | yes: no signing step (Grep `codesign\|signtool\|cosign\|sigstore\|notar\|gpg\|setup-go` over `.github`, `forge/tools/*.py`, `factory-build.json`, `ci-jobs.json`: only the control `setup-go`, twice, and a commit setting). Worded "carry no publisher's signature": Go's linker puts an ad-hoc one on macOS arm64 (`estimate, not verified`) | data |
| which ones we ran | yes, Windows and Linux amd64: rows `install-smoke` (`ubuntu-latest`) and `install-smoke-windows` of `forge/ci-jobs.json` run the built program; no macOS or arm64 runner in `.github` or `ci-jobs.json`. That the two runners are amd64: `estimate, not verified`, command: the `install_smoke.py` log | data; the publisher rereads it (section 6, step 6) |
| "You need: git in the project ... and a coding agent" | yes: the overview, "That look needs git"; `START.md` | none; no second copy |
| "Nothing else is installed" | in the main yes, but the page says it: `install.md`, "downloads nothing" and "The files it keeps" | none; no second copy |
| removal | yes: the program's own files stand under `.light-factory/` (the overview's table; Grep of file-creating calls in the non-test Go files of `factory/tools`: all in the packages that keep that folder, each path not traced); the entry line and the command file are placed by the person (`install.md`) | `factory/docs/install.md` |
| who it is for, small requests | yes: W-696IMT, "the factory is needed only on fairly large projects", with "the release notes say who the factory is for" still open there | `factory/README.md` (fork F2) |
| "17 to 23 minutes", "30 to 45 times" | **left out.** `measure/runs/phase4/free-path/release-walk/result.md` holds 32, 38 and 42 times and 998 to 1368 s, on packages before 1.0.0 and one 18-line project; no run on today's package | none |
| "Codex can run in the background ... not measured yet" | **left out**: false since 1.1.0, no stage is started by the program | none |
| "answer the launch question once" | **left out**: gone since 1.1.0 | none |
| "Unpack into a folder your harness may read" (1.1.0 notes, not in recon Q3) | **left out**: no carrier here shows it on today's Codex | none |

**`factory/docs/install.md`.** New section before "## What you decide":

```markdown
## Removing the factory

No command does this. Delete by hand:

- the folder `.light-factory/` of your project. The answers and evidence saved in the records of your requests go with it, and so do bug reports for which nobody named another place; [the overview](../README.md#what-it-stores-in-your-project-and-where) says what else it holds;
- each command file placed outside that folder, such as `.claude/skills/<name>/SKILL.md` for Claude Code;
- each entry line added to the instructions file of your host; it ends with `(light-factory entry)`.

What your requests made elsewhere in the project, such as tests, stays.
```

and the bullet "It has no command to uninstall." becomes `It has no command to uninstall; [what to delete](#removing-the-factory) is above.`

**`factory/README.md`**, one paragraph at the end of "What it is for" (F2):

```markdown
It is meant for fairly large projects. In our measured runs the tokens of a finished request cost several times those of one agent given the same request; on a project of 18 lines of code, about 30 to 40 times. For something small, ask your agent directly.
```

Carriers. "Fairly large projects": W-696IMT. "Several times", finished requests with the program: 2.97 (`measure/runs/20261225-traps-1/README.md`), 3.51 to 4.53, 3.63, 5.5 (the `story-thin` runs under `measure/runs/`), 4.5 to 6.2 (`two-roads/result.md`). The tiny project: 28 to 42 (`release-walk/result.md`). Left out: 1.08 and 1.22 of the first file, requests that stopped after planning, so not finished; 2.2 to 2.7 of `road/notes.md`, a hand-run prototype of the stages.

### Sentences of the overview read at the release's root (F-b)

| Sentence | Verdict |
|---|---|
| `# The light test factory` | replaced by the title with the version |
| the ten links `[docs/x.md](docs/x.md)` | targets rewritten; the visible text keeps `docs/x.md`, a name inside the package. Nobody is misled: the click works |
| "`START.md`, the instructions for setting it up" | keep: an item of what the product consists of; `release.start` links `package/START.md` |
| "the shipped table `.light-factory/factory/data/free-stages.yaml`" and the storage table | keep: the paths of an installed copy, introduced as "relative to the project root" |
| "`factory install --project <folder> ...`" and every bare `factory` | keep; `release.start` says which file `factory` is |
| "Installing is a copy of a release package into the project" | keep: true there too |
| the marks `<!-- generated: commands -->` | keep: not shown by GitHub |

Nothing in the overview is changed for the release's sake.

## 5. The key `release` of the data file

```json
"release": {
  "overview": "README.md",
  "title": "^# Light test factory (\\d+\\.\\d+\\.\\d+)$",
  "systems": "bin",
  "start": [
    "## Get it and install it",
    "",
    "1. Get this version: `git clone --branch v{version} https://github.com/Xartaxana/AIQAFactory`. The factory is the folder `package/` in it.",
    "2. Find the program for your system: `package/bin/<os>-<arch>/factory` (`factory.exe` on Windows). This release holds {systems}; `darwin` is macOS. The programs carry no publisher's signature. We have run the Windows and Linux ones for `amd64`; the others are built and not run by us.",
    "3. Take the digest from the text of this release, https://github.com/Xartaxana/AIQAFactory/releases/tag/v{version}, and see that `digest.txt` holds the same one.",
    "4. Install with that digest as the page [Install and setup](package/docs/install.md#installing-and-updating) says. It also tells how to update and how to remove the factory.",
    "5. Go on with [START.md](package/START.md), which then also stands in your project as `.light-factory/factory/START.md`.",
    "",
    "## What version {version} changes"
  ]
}
```

`overview` and `systems` are paths inside the package. The last line of `start` is the heading the notes' opening sentence stands under; the notes' own `## What is new` follow it. No English stands in the code.

## 6. The publishing steps (`forge/specs/20261222-first-release-notes.md`)

Steps 1 to 4, the state paragraph and the paragraph after the steps stay as they are. At the end of the file's opening paragraph add: `Since node N5 of L-686DJU the README of a later release is built, not written: steps 5 to 7.` Step 5 is replaced by:

```markdown
5. The notes, `forge/specs/<date>-<version>-release-notes.md`: the title `# Light test factory <version>`, a blank line, what changed, `## After you update` when the person must do something, a blank line, a line `---`; below it the publishing state. Links to pages are written `package/docs/<page>.md`. What changed is written by a person from the `docs:` lines of the merged changes. `<built from>` is the commit the last notes file names as `built from`; `<commit>` is what the release run of step 2 built (`gh run view <id> --json headSha`), so the notes tell of nothing the package lacks:
   `git log --format='== %h %s%n%b' <built from>..<commit> -- factory forge/factory-build.json | grep -iE '^(==|docs:)'`
   Every commit that changed the package is a `==` line. Under it stands its `docs:` line; `docs: none -- why` is a change a user does not see. No line under it: read the commit. Merges are not filtered out: with the path limit git shows a merge only when it differs from each of its parents on those paths, so a merge's own edit of the package is listed.
6. The README, beside the downloaded `package/` and `digest.txt`, with absolute paths:
   `python -B forge/tools/product_docs.py readme --package <artifact>/package --notes forge/specs/<date>-<version>-release-notes.md --out <artifact>/README.md --version <version>`
   `<version>` is the one step 7 tags; notes of another version are refused.
   A refusal names the line. A line of the overview is mended in `factory/README.md`, which makes a new package: steps 1 to 4 again. A line of the notes or of `release` in `forge/product-docs.json` is mended there and the command repeated. After a mend of something already written, delete `<artifact>/README.md` first. Read the result once, whole: is it still true which programs we have run (rows `install-smoke*` of `forge/ci-jobs.json`)? The README is never edited by hand.
7. On the owner's word, the release repository gets the folder `<artifact>` as it stands: `package/` (deletions mirrored, executable bits set for Linux and macOS), `digest.txt`, `README.md`; tag `v<version>` and a GitHub release with the notes (from the title to the line `---`; each link `package/...` written as `https://github.com/Xartaxana/AIQAFactory/blob/v<version>/package/...`, since the release's own page stands at another address) and the digest. The digest is counted last, on a fresh clone of the tag.
```

Run by the critic of this spec on 056748d1..cf768857: 67 commits, the same with `--full-history`. That GitHub leaves a relative link of a release text as it is: `estimate, not verified`; the full address is right either way.

## 7. Cases and edges

| Case | Answer | Invariant |
|---|---|---|
| the working tree stands on another commit than the package | the overview is the package's; `release.start` and the notes are the working tree's, their links tried on the package | the page never describes another build |
| a page added to `factory/docs`, linked or not | the output follows, no edit of the tool | the overview is the one text |
| a page renamed, its link in the overview, `start` or the notes not | refusal naming the line; for the first two CI is red before (test 2) | every relative link resolves |
| `#a`; `https://x?y=1` | byte for byte as it was | not the tool's to change |
| a relative link in a fence, a span or a diagram | resolved and rewritten like any other, or refused | code is never told from live text, so live text is never taken for code |
| `./docs/a.md`; `../package/docs/a.md` in the overview | written `package/docs/a.md` | normalised, then looked up |
| `../RULES.md` in the overview | refusal | true in the project, false in the release |
| the package folder named otherwise than `package` | refusal: `start` links `package/...` | the tree built is the tree published |
| notes of 1.1.0 to 1.3.0 (title on line 1, one rule) | read | |
| notes of 1.0.0 (a text and a rule above, a rule below) | read; two pairs or a third rule: refusal | the publisher's state never reaches the page |
| notes with no "After you update", other sections, none | read as they stand (F3) | sections are the author's |
| CRLF in any input | LF out, the same bytes on both hosts | |
| output exists | refusal, its bytes untouched | nothing is overwritten |
| run twice on the same input into two trees | equal bytes: no clock, no host name, sorted lists | |
| a rule or a title inside a fence | counted, so a second one is a refusal | the same |

**`otherwise:`**

| Choice | A case it does not name | What happens |
|---|---|---|
| link form | any other | refusal naming the line, never a silent copy |
| address scheme | `ftp:`, `file:`, `HTTPS:` | taken for a relative path, refused |
| placeholder | another word in braces | refusal; other braces are text |
| notes section | any heading | copied |
| version form | `2.0.0-rc1`, a new product name | no title line: refusal; the pattern is a data row |
| a system's folder name | any | listed as it stands |

## 8. Tests, strongest first

`expected from:` sections 2, 3 and 7. All through `product_docs.main`. The existing table takes a command with options: `[*command.split(), "--root", ...]`, and `mkdir` gets `parents=True`. Fixture: `rel/package/` with `README.md`, `docs/a.md`, `bin/x-1/p`, `bin/y-2/p`; `n.md`; `RELEASE` data whose `start` holds both placeholders and a link.

1. test (own function): the overview in CRLF with a title, a link to `docs/a.md#t`, the same link in a fence (rewritten too), `#t`, `https://x.y/?a=1&b`, a mark alone on its line; the notes with a text and a rule above, state below. First with `[a](docs/a.md)` in the notes -> 2, no file; then `package/docs/a.md` -> 0 and the whole file equal to a literal byte string (no CR, `x-1, y-2`, no state); then again -> 2, the bytes the same
2. test (own function, data joint): the real `release`, a copy of the real `factory/README.md`, `START.md`, `docs/` with one folder under `bin/`, and `forge/specs/20261225-1.3.0-release-notes.md` -> 0. It turns CI red when a page is renamed or the overview gets a link form the tool does not know, not on the day of a release
3. test (one parametrised function, a line put into the notes) -> 2, the line shown, no file: `[a](package/Docs/a.md)`; `[a](<docs/a.md>)`; `[a](package/docs/a.md "t")`; `[a]: docs/a.md`; `<a href="docs/a.md">a</a>`; a target on the next line; an `<img` whose `src` and `=` stand on two lines; `[a](docs/a.md?x)`; a Mermaid block with `click A "docs/a.md"`. Each row names the piece of the message it expects: `a link form` for the unknown forms, `holds no` for `package/Docs/a.md`
4. test (rows of the same function, whole notes, each with its piece of the message) -> 2: no title; two titles; no rule; two rules after the title; the rule right under a line of text; a text above the title with no rule; nothing between title and rule
5. test (rows of the table) -> 2: `--out` in another folder; `{verison}` in `start`; an overview with no title line; no key `release`; notes of another version than `--version`; `release.overview` outside the package or of another case; an overview of a title only; a fence not closed. Test 1 carries the rest: CRLF in `start` leaves no CR, two fence lines pass

## 9. Readers, mechanism rows

- `factory/docs/install.md` (given): `factory/README.md`, `factory/docs/collect.md`, `factory/docs/craft-pages.md` link the page, no anchor of it: unchanged; the archive file: history. New reader: `release.start` (link and anchor `#installing-and-updating`), this node.
- `factory/README.md`: `verbs_test.go` reads it whole: the new paragraph names no command, unchanged; `product_docs.py blocks` compares its block `commands`: untouched; `factory_build.py` copies it: unchanged. New reader: this command, from the package.
- `forge/product-docs.json` (given): `forge/mechanisms.json` changes here; `test_product_docs.py` changes here; `product_docs.py` changes here, the other commands do not read `release`.
- `forge/specs/20261222-first-release-notes.md` (given): none by name. By place: `.claude/skills/other-vendor/SKILL.md` puts the review step of a release into its notes file: unchanged, the step goes below the rule. `texts.elsewhere` names the published README: still a text a role reads, unchanged.
- `product_docs.py`: the CI row runs `blocks`: unchanged; `test_ratchets.py` names the file for its Go set-up: unchanged.
- Blind spots. Transitive: `ci.py` runs the row, unchanged. Built path: none, `--data` defaults to the one name. Pinned value: `424` and `51 nonblank lines` in `mechanisms.json`, one place each, changed here. Prose: the plan's phase 2 row, history. Names: Grep `product_docs|product-docs` over `.claude`, `.github`, `CLAUDE.md`, `forge/*.md`, `forge/*.json`, `forge/tools`, `forge/hooks`, `forge/tests`, `factory`, `measure/tools`: 21 hits in 6 files, all named above or `ci-jobs.json`. Stale base: the brief's lists are at b94ef4f4.

`size_ratchet.py` asks for no new row (its items are files, hooks, CI ids; no file is born). The texts of two rows change. Row `forge/tools/product_docs.py`: to the end of `protects`, before its full stop, add `; the first page of a release is the overview of the package it ships with, and each relative link of it resolves there`; in `skip` add `readme` to the list of commands on discipline alone; `cost`: the measured number. Row `forge/product-docs.json`: `cost`: the measured number; to `skip` add `; the key release is read by one test and by the person who publishes`.

`docs:` line of the commit: `docs: README.md, install.md -- who it is for; how to remove it`.

## 10. The output for 1.3.0, by headings

A sketch: the published 1.3.0 package holds neither `README.md` nor `docs/`, so the command would refuse it. The first release built this way is the next one.

```
# Light test factory 1.3.0
## What it is for                                     (overview, from here)
## How a request goes
### Diagram: stages and routes
## What it consists of
### Diagram: parts of the product
## Where it stops and asks you
### Diagram: where you stand
## What it stores in your project, and where
## What it does not do and does not guard
## Commands                                           (with the eight page links, package/docs/...)
## Get it and install it                              (release.start, from here)
## What version 1.3.0 changes
   The dashboard shows what the testing gave, ...     (the notes, from here)
## What is new
## What is better
## After you update
```

## 11. Size and DoD

Estimate, nonblank lines: code **about 80** (constants 2, `relink` 15, `notes_of` 13, `readme` 35, `markdown`, parser, docstring, import 9, and a tenth); tests **about 55**; JSON and Markdown not counted. The plan's 60 with tests named neither the link model nor the reading of the notes. Complexity: `readme` about 10, the others below, by hand count.

Measured by the Lead, 27.12.2026, the prototype of section 3 on a package built from this tree with the 1.3.0 notes: written, 179 nonblank lines; pandoc finds 13 links in it, each relative one resolves in the release tree; a second run is refused; 16 wrong notes files (the rows of tests 3 and 4 and `../x.md`, `ftp://x/y`, `/package/docs/safety.md`) are refused and leave no file; notes in CRLF come out with no CR.

1. `python -B -m pytest forge/tests/test_product_docs.py -q -p no:cacheprovider`: green, under 10 s.
2. After the commit `size_ratchet.py`, `refs.py check`, `lint_ratchet.py`, `crap_ratchet.py`, `clone_ratchet.py`: green; `product_docs.py blocks`: exit 0.
3. `grep -c -i factory forge/tools/product_docs.py` prints `0`; control: on `forge/product-docs.json` more.
4. The model against its owner: the output of tests 1 and 2 through `pandoc -f gfm -t json` (by the coordinator when the builder has no pandoc): each link pandoc makes was rewritten, untouched by rule, or refused.
5. By the Lead, on a package built from main: the command of step 6 with the 1.3.0 notes, the output read whole; the same bytes on Windows and Linux.
6. The walk of `factory/RULES.md` for the two page edits, the three headings of section 1 with one line of fact each; the critic judges each new sentence of a page and of `release.start` against its carrier in section 4.
7. `grep -c '[^[:space:]]'` on the tool and its test before and after.

## 12. Forks, ruled by the Lead, 27.12.2026

F1 (a), F2 (a) with the text of section 4, F3 (a), F4 (a) as recommended; F5: neither, the model of section 3, about 135 lines with tests.

- **F1, homes** (brief F-a). (a) As section 4: the address's facts in data, removal on `install.md`. (b) All on `install.md`: one place, but a clone command and "which ones we ran" would ship inside the package, where the reader already has it, and a stranger would have to open a page to get the package. (c) In each notes file: nothing goes stale unseen, but the same five lines are typed at every release, which this node is to end. **Recommended: (a).** Its price: one sentence, which programs we have run, is typed by hand and reread at step 6.
- **F2, who it is for** (brief F-a, "the price of a small request"). (a) The paragraph of section 4 in the overview. (b) In `release.start`: a second description of the product, against ruling 2. (c) Leave it out: a reader with a small question pays several times for it, and W-696IMT stays open. **Recommended: (a).** It is the one edit of the overview; without it the reader is misled by silence. The old numbers do not come back without a run on today's package.
- **F3, the notes file** (brief F-c). The notes run from the title to the one rule after it. (a) The command judges no section. (b) It demands "After you update": 1.0.0 had none and a release may need none; a section would be written to please the tool. **Recommended: (a).**
- **F4, an address in the data** (ruling 1: the tool "knows no address of a repository it could write to"). (a) The clone line in `release.start` holds the public address as text; the code neither reads nor opens it. (b) `<the address of this page>` in its place: the letter of the ruling kept in the data too, a worse line for a stranger. **Recommended: (a)**, reading the ruling as one about the code.
- **F5, the size.** (a) The first draft's model of code spans and fences, about 185 lines with tests. (b) About 60: replace `](docs/` by `](package/docs/` and check those targets alone; any other relative link passes silently, against ruling 3. **Recommended: (a).**

## 13. Small choices closed by the designer

- Existing output refused, not overwritten: as `factory_build.py package` does; a mistyped `--out` costs nothing.
- `--out` beside the package: the prefix of the links and the tree they are tried on are then one fact, not an option.
- Any thematic break counts as a rule (`***`, `- - -`), so a closing line of another form cannot let the publisher's state through.
- The install part stands after the overview, as ruling 2 orders and as the old README had it; GitHub shows the outline.
- The package's digest is not compared here: step 3 did, and `install` does.

## 14. Reading trail

Whole: the `given:` files (the tool spec before and during its amendment r2; r2's sections 4, 6.4, 6A), `forge/factory-build.json`, `.github/workflows/release.yml`, the 1.1.0 and 1.2.0 notes, the reader probe, `test_product_docs.py`, `forge/TESTING.md`, `builder.md`, `forge/siblings.md`, `night-decisions.md` of 22.12.2026, `release-walk/result.md`, `factory/tools/install/tree.go`. In part: `ratchets.py`, `verbs_test.go`, `COORDINATOR.md` (Dispatch form, Release), `mechanisms.json` (last rows), `two-roads/result.md`, `traps-1/README.md`, `other-vendor/SKILL.md`, `install_smoke.py`, W-696IMT.

Axis one road: `product_docs.py` becomes the one builder of the text about the product at the release's root; `factory_build.py` copies the overview into the package and is unchanged.

Not measured: everything marked `estimate`, and the anchor `#installing-and-updating` on GitHub itself (pandoc makes the same one).
