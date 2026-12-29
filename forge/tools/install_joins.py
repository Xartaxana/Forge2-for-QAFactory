# card: L-705ZSB
"""The first meeting of two files no delivered text stands between, the parts' keys in the data file, and the project's own
git hooks: phase 3 spec, section 5. Pure but for own_hooks' one git call.

The kept text and the row of a joined file are the release's alone, so every line of the project is its addition from the first
day and the next update needs no rule of its own."""
import json
import os
import re

import journal
import page_merge
import project
import start_project
import ties

ATTRIBUTES = ".gitattributes"
# the forge hashes and counts its working files, so these are LF in git and on the disk of every system, and so are the
# project's own files beside them: git folds a new CR LF, one the commits hold already stays. A file with a zero byte keeps its bytes
OWN_LINES = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/journal/**")
# a line of the project's that keeps a CR LF; not one of git LFS, which commits a text of its own
KEEPS = re.compile(r"\s*[^#\s](?!.*\sfilter=lfs(?!\S)).*\s(-text|-crlf|binary|eol=crlf)(?!\S)")
BOM = b"\xef\xbb\xbf"


def _ended(raw):
    """CR LF folded, a last line end where there is a line."""
    raw = raw.replace(b"\r\n", b"\n")
    return raw if raw.endswith(b"\n") or not raw else raw + b"\n"


def _left_open(raw):
    """Whether a page ends inside a code fence or a comment."""
    fence = b""
    for line in raw.split(b"\n"):
        found = re.match(rb" {0,3}(`{3,}|~{3,})(.*)", line)
        if found and not fence:
            fence = found[1]
        elif found and found[1].startswith(fence) and not found[2].strip():
            fence = b""
    return bool(fence) or raw.rfind(b"<!--") > raw.rfind(b"-->")


def _above(path, mine, theirs):
    """A rule page: the project's text, an empty line, the forge's; releases add at the end. A page that holds the forge's text
    whole, as a copy made by hand does, stays as it is."""
    if b"\n" + theirs in b"\n" + _ended(mine):
        return mine, []
    after = _ended(mine) + b"\n" + theirs if mine else theirs
    try:
        twice = page_merge.lost(mine, b"", theirs, after).twice  # it also refuses a page that is no text
    except page_merge.Cannot as exc:
        raise page_merge.Cannot("%s: %s" % (path, exc))
    notes = ["your text of %s ends inside a code fence or a comment, the forge's rules below it may not be read as rules: close it"
             % path] if _left_open(_ended(mine)) else []
    return after, notes + ["stands twice: %s: %s" % (path, line) for line, _ in twice]


def _own_lines(path, mine):
    """The project's lines of a git file, to stand below the forge's head."""
    mine = _ended(mine[len(BOM):] if mine.startswith(BOM) else mine)  # git skips the mark at the start of a file only
    if ties.HEAD_LINE.encode() in mine.split(b"\n"):
        raise page_merge.Cannot("%s holds the line '%s' already: whose lines stand below it cannot be told; door: take the line "
                                "out, commit, run again" % (path, ties.HEAD_LINE))
    return mine


def _below(path, mine, theirs):
    """.gitignore: the last match wins, so the project's exceptions hold below the forge's head."""
    return theirs + _own_lines(path, mine), []


def _attributes(path, mine, theirs):
    """.gitattributes: the head's `* -text` alone would show every file of a Windows checkout as changed. mine None: none there."""
    kept = _own_lines(path, mine or b"")
    held = [line.strip() for line in kept.decode("utf-8", "replace").split("\n") if KEEPS.match(line)]
    notes = ["your lines of %s give way to the forge's in forge/, .claude/, .codex/ and logs/journal/, where git turns a CR "
             "LF into LF: %s; for a file of yours there that needs it: after the write put the line again at the end of %s, with the "
             "file's path" % (path, "; ".join(held), path)] if held else []
    return theirs + b"* !text\n" + kept + "".join("%s text=auto eol=lf\n" % name for name in OWN_LINES).encode(), notes


def _by_key(path, mine, theirs):
    """A hook file: all of the project stays, the keys and hooks it lacks come; what both have otherwise stays the project's."""
    got = page_merge.merge_json(mine, b"{}", theirs, True, path)
    notes = ["stays yours: %s: %s" % (path, line) for clash in got.clashes for line in clash.mine]
    notes += ["does not come: %s: %s" % (path, line) for clash in got.clashes for line in clash.theirs if line not in clash.mine]
    doc = page_merge.hooks(mine)[0]
    if "disableAllHooks" in doc:
        notes.append("stays yours: %s: disableAllHooks: %s" % (path, json.dumps(doc["disableAllHooks"])))
    if got.text != mine:
        notes.append("written anew, line breaks and escapes may change: %s" % path)
    return got.text, notes


# the kinds two files of which are joined; any other file of the project stays its own
KINDS = {"CLAUDE.md": _above, "AGENTS.md": _above, ".gitignore": _below, ATTRIBUTES: _attributes,
         **{path: _by_key for path in page_merge.JSON_PAGES}}


def unknown_parts(parts, asked):
    """The refusals of the words of --part that name no part of the release."""
    known = [part["id"] for part in parts]
    return ["%s is no part of this release; the parts: %s; door: name one of them or leave --part out"
            % (word, ", ".join(known) or "none") for word in sorted(set(asked) - set(known))]


def _edited(raw, doc, new):
    """The data file's bytes with the changes of new and nothing else: a value changed in place, a new key before the brace."""
    added = []
    for key, value in new.items():
        if key not in doc:
            added.append('  %s: %s' % (json.dumps(key), json.dumps(value)))
        elif doc[key] != value:
            form = rb'("%s"\s*:\s*)(null|"(?:\\.|[^"\\])*")' % key.encode()
            raw = re.sub(form, lambda found: found[1] + json.dumps(value).encode(), raw, count=1)
    if added:
        eol = "\r\n" if b"\r\n" in raw else "\n"
        at = raw.rindex(b"}")
        lines = ("," if doc else "") + eol + ("," + eol).join(added) + eol
        raw = raw[:at].rstrip() + lines.encode() + raw[at:]
    return raw


def data_file(raw, set_keys, gone, absent):
    """(new bytes, refusals, notes) of the data file. set_keys: of the parts asked for; gone: the files of a part the
    release no longer has; absent: files the project deleted."""
    doc = json.loads(raw.decode("utf-8"))
    new, refused, notes = dict(doc), [], []
    for key, (_, nullable, means) in project.KEYS.items():
        if key in doc:
            continue
        if nullable:
            new[key] = [] if nullable == project.LIST else None
            notes.append("new in %s: %s: %s, %s" % (project.REL, key, json.dumps(new[key]), means))
        else:
            refused.append('%s lacks the key %s (%s); door: add the line "%s": %s, commit, run again'
                           % (project.REL, key, means, key, json.dumps(start_project.VALUES.get(key, "<value>"))))
    for key, value in set_keys.items():
        if key in new and new[key] is None:
            new[key] = value
            notes.append("set in %s: %s: %s" % (project.REL, key, json.dumps(value)))
    for key, value in list(new.items()):
        if not isinstance(value, str) or key not in project.KEYS:
            continue
        if value in gone and project.KEYS[key][1] is True:
            new[key] = None
            notes.append("set in %s: %s: null, was %s: the release has no such part now" % (project.REL, key, value))
        elif value in absent:
            notes.append("key %s of %s names %s, which is not there: %s" % (
                key, project.REL, value, "set it to null" if project.KEYS[key][1] is True else "bring it back or name another"))
    after = _edited(raw, doc, new)
    try:
        read = project._parse(after)
    except project.Broken:
        read = None
    if read != new:
        changes = ", ".join('"%s": %s' % (k, json.dumps(v)) for k, v in new.items() if k not in doc or doc[k] != v)
        refused.append("%s cannot be changed in place; door: put these lines in by hand: %s; commit, run again"
                       % (project.REL, changes))
        after = raw
    return after, refused, notes


def own_hooks(root, timeout=30):
    """(the names of the hooks of the project's own in .git/hooks, "") or (None, why). A sample has a dot in its name."""
    common, why = journal.git_text(root, ["rev-parse", "--git-common-dir"], timeout)
    if common is None:
        return None, why
    folder = os.path.join(root, common.strip(), "hooks")
    try:
        names = os.listdir(folder) if os.path.isdir(folder) else []
    except OSError as exc:
        return None, str(exc)
    return sorted(n for n in names if "." not in n and os.path.isfile(os.path.join(folder, n))), ""


def _forge_folder(root, folder):
    """Whether core.hooksPath names the forge's hooks: of this checkout, or of the main one, as a linked worktree has it."""
    main = journal.git_text(root, ["worktree", "list", "--porcelain"])[0] or ""
    tops = [root, *main.split("\n")[0].split(" ", 1)[1:]]
    real = lambda path: os.path.normcase(os.path.realpath(path))
    return real(os.path.join(root, folder)) in {real(os.path.join(top, start_project.HOOKS)) for top in tops}


def hook_notes(root, command):
    """The plan's line where the forge's two git hooks do not run: hooks of the project's own keep core.hooksPath unset, or it
    names a folder of the project's own, or one that is gone. command(root, act): a git command to print."""
    said = journal.git_text(root, ["config", "--show-scope", "--type=path", "--get", "core.hooksPath"], ok=(0, 1))[0]
    if said:
        scope, folder = said.rstrip("\n").split("\t", 1)
        if _forge_folder(root, folder):
            return []
        if not os.path.isdir(os.path.join(root, folder)):  # the move off the old kit: no check ran and no line said how
            return ["core.hooksPath is %s, and no folder stands there: git runs no hook now; take the setting out: %s; after the "
                    "write a session start sets the forge's, where .git/hooks holds no hook of yours"
                    % (folder, command(root, "config --%s --unset-all core.hooksPath" % scope))]
        where = "core.hooksPath is %s, a folder of your own" % folder
    else:
        names = own_hooks(root)[0] if said == "" else None
        if not names:
            return []
        where = "your own hooks stand in .git/hooks: %s" % ", ".join(names)
    return [where + '; the forge\'s commit and push checks do not run there, CI alone judges, until '
            'yours call them: forge/hooks/git/pre-commit "$@" || exit 1; in pre-push, which must give the same input to both: '
            'refs=$(cat); printf "${refs:+%s\\n}" "$refs" | forge/hooks/git/pre-push "$@" || exit 1; '
            'printf "${refs:+%s\\n}" "$refs" | <your own command>']
