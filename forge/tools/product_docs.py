#!/usr/bin/env python3
# card: L-686DJU
"""The lists a product's own sources give, and the generated blocks of its pages. All that one product has of its own
stands in the data file; page text and program output are data, printed and never obeyed.

The data file is --data F, else the file the key docs_data of forge/project/project.json names; its keys:
  schema    -- a label, read by nobody
  built     -- true or false: is anything of the product built yet
  pages     -- {files: globs of the pages, language, overview: the overview's path}
  kinds     -- {id: a list: from command (command, cwd, line, sub?, timeout_s?), files (files, item) or role (list, line); named?, nothing_yet?}
  blocks    -- {name: a generated block of a page: page?, and kind, or table with rows and columns}
  texts     -- optional, the live texts: {files, except?, elsewhere?: sentences, records?: [{file, list, id, state, live, doc, match, prefix?}]}
  code      -- {roots ending in /, except?, map: [{paths, pages}], unpaged?: [{paths, why}]}: the page a changed file owes
  questions -- {overview, scout}: lists, or null for the default; the product-docs skill reads them, this tool does not
  release   -- {overview, title, systems, start}: what readme makes a release's first page of

product_docs.py inventory [--root D] [--data F]  -- each kind's list, the lines not read as items, and the live texts
product_docs.py blocks [--write] [--root D] [--data F]  -- the generated blocks of the pages against their sources; --write puts the source's lines into the blocks that differ
product_docs.py complete [--root D] [--data F]   -- the items the prose of the pages names, and those it does not
product_docs.py changes --since S [--ref R] [--root D] [--data F]  -- landings since S whose code has its page edited, or "docs: none -- why" in every commit that touches it
product_docs.py readme --package P --notes N --out F --version V [--root D] [--data F]  -- the first page of a release: the overview of the package P, how to get it, the notes N of version V
Exit: 0 green or counted, 1 a finding, 2 cannot judge.
"""
import argparse
import collections
import datetime
import glob
import itertools
import json
import os
import posixpath
import re
import stat
import subprocess
import sys

import project
import ratchets

MARK = re.compile(r"<!-- (?:generated: (\S.*?)|/generated) -->")
LOOSE = re.compile(r"<!--\s*(?:generated\s*:|/\s*generated\b)", re.I)
FENCE = re.compile(r"\s*(?:(?:[-*+]|\d+[.)])\s+)*(`{3,}(?=[^`]*$)|~{3,})")  # on a list marker's line too
TYPES = {str: "text", int: "whole number", bool: "true or false", list: "list", dict: "object"}
MUST = object()
TIMEOUT_S = 300
NAMED = r"(?<![\w-]){item}(?![\w-])"
NO_MAP = "this project keeps no documentation map (key docs_data is null): not judged, nothing written"
# what inline Markdown in a table cell reads as markup, so a cell shows as its data has it (spec 6.1)
INLINE = re.compile(r"[\\|`*<\[~$]|(?<![^\W_])_|_(?![^\W_])|&(?=#?\w+;)")


class NoList(ratchets.Refuse):
    """The definition is sound and there is no list. The one refusal a mark can make quiet."""


def need(row, key, kind, where, of=str, default=MUST):
    if isinstance(row, dict) and key not in row and default is not MUST:
        return default
    value = row.get(key) if isinstance(row, dict) else None
    if type(value) is not kind or (kind is list and any(type(x) is not of for x in value)):
        raise ratchets.Refuse("%s: key %s is missing or is no %s" % (where, key, TYPES[kind]))
    return value


def rx(pattern, where, groups=None):
    try:
        found = re.compile(pattern.replace("{name}", "x").replace("{item}", "x"))
    except (re.error, OverflowError, RecursionError) as exc:
        raise ratchets.Refuse("%s: pattern %r does not compile (%s)" % (where, pattern, exc))
    if groups is not None and found.groups != groups:
        raise ratchets.Refuse("%s: pattern %r must have %d groups" % (where, pattern, groups))
    return found


def marks(data, kind=None, where="kinds"):
    found = [] if need(data, "built", bool, "top") else ["the product is marked not built"]
    if kind is not None and need(kind, "nothing_yet", bool, where, default=False):
        found.append("the kind is marked nothing yet")
    return found


def check_named(kind, where):
    pattern = need(kind, "named", str, where, default=NAMED)
    if "{item}" not in pattern:
        raise ratchets.Refuse("%s.named: no {item} in %r, so every item would count" % (where, pattern))
    rx(pattern, where + ".named")
    return pattern


def there(root, rel):
    """True when something stands at the path, False only on a confirmed absence: an unreadable list is no empty list."""
    try:
        os.lstat(os.path.join(root, rel))
    except FileNotFoundError:
        return False
    except (OSError, ValueError) as exc:
        raise ratchets.Refuse("%s: %s" % (rel, ratchets.describe(exc)))
    return True


def file_there(root, rel):
    """True when a file stands at the path. A folder or a link to nothing is none; a target that cannot be asked is a refusal."""
    if not there(root, rel):
        return False
    try:
        return stat.S_ISREG(os.stat(os.path.join(root, rel)).st_mode)
    except FileNotFoundError:
        return False
    except OSError as exc:
        raise ratchets.Refuse("%s: %s" % (rel, ratchets.describe(exc)))


def text_of(root, rel):
    try:
        return ratchets.text_file(root, rel)
    except (OSError, ValueError) as exc:
        raise ratchets.Refuse("%s: %s" % (rel, ratchets.describe(exc)))


def files_of(root, patterns):
    """ratchets.files_of drops what it cannot reach, so each folder a glob reaches is listed and each find opened to a stat."""
    def refuse(exc):
        if not isinstance(exc, FileNotFoundError) or os.path.lexists(exc.filename):
            raise ratchets.Refuse("%s: %s" % (os.path.relpath(exc.filename, root), ratchets.describe(exc)))

    try:
        project.no_loop(root, patterns)
    except project.Loop as exc:
        raise ratchets.Refuse(str(exc))
    for pattern in patterns:
        parts, walked = pattern.split("/"), set()
        first = next((at for at, part in enumerate(parts) if set(part) & set("*?[")), len(parts) - 1)
        top, below = os.path.join(root, *parts[:first]), len(parts) - first - 1
        for folder, names, _ in os.walk(top, onerror=refuse, followlinks=True):
            depth = 0 if folder == top else os.path.relpath(folder, top).count(os.sep) + 1
            if "**" not in parts and depth >= below:
                names.clear()
            there(root, os.path.join(os.path.relpath(folder, root), os.curdir))  # a folder may list its names and not be entered
            if "**" in parts:  # each real folder once: this walk starts above the `**` part, where the glob meets no loop
                at = os.stat(folder)
                if (at.st_dev, at.st_ino) in walked:
                    names.clear()
                walked.add((at.st_dev, at.st_ino))
        found = glob.glob(pattern, root_dir=root, recursive=True, include_hidden=True) if set(pattern) & set("*?[") else [pattern]
        for path in (os.path.join(root, rel) for rel in found if there(root, rel)):
            try:
                os.stat(path)
            except OSError as exc:
                refuse(exc)
    return ratchets.files_of(root, patterns)


def fits(path, entries):
    """The one path language of the map, `unpaged` and `match`."""
    import dispatch  # late: only records and changes need it
    return any(dispatch.hit(path, entry, False) for entry in entries)


def skip_of(row, where):
    """The test "the row's optional `except` is found in this path"; no key: never."""
    pattern = need(row, "except", str, where, default=None)
    skip = None if pattern is None else rx(pattern, where + ".except")
    return lambda path: skip is not None and skip.search(path) is not None


def output(root, kind, where):
    command, cwd, limit = kind["command"], kind["cwd"], kind.get("timeout_s", TIMEOUT_S)
    try:
        done = subprocess.run(command, cwd=os.path.join(root, cwd), stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                              stderr=subprocess.PIPE, timeout=limit)
    except (ValueError, OverflowError) as exc:
        raise ratchets.Refuse("%s: command cannot be started (%s)" % (where, exc))
    except (OSError, subprocess.TimeoutExpired) as exc:
        raise NoList("%s: %s" % (" ".join(command), exc))
    return [line for raw in (done.stdout, done.stderr) for line in raw.decode("utf-8", "replace").splitlines()]


def from_command(root, kind, where, line):
    sub = kind.get("sub")
    printed = output(root, kind, where)
    found, lines, unread = [], [], []
    for text in printed:
        hit = line.search(text)
        if not hit or not hit.group(1):
            unread += [text] if text.strip() else []
            continue
        name = hit.group(1)
        lines.append(text.rstrip())
        finds = [] if sub is None else rx(sub.replace("{name}", re.escape(name)), where + ".sub", 1).finditer(hit.group(2) or "")
        found += ["%s %s" % (name, find.group(1)) for find in finds] or [name]
    if not lines:
        raise NoList("%s printed no known line: %s" % (" ".join(kind["command"]), "\n".join(printed)[-300:]))
    return found, lines, unread


def matched(pattern, texts):
    """(group 1 of each text the pattern finds, the nonblank texts it does not)."""
    found, unread = [], []
    for text in texts:
        hit = pattern.search(text)
        if hit and hit.group(1):
            found.append(hit.group(1))
        elif text.strip():
            unread.append(text)
    return found, unread


def from_files(root, kind, where, item):
    found, missed = matched(item, files_of(root, kind["files"]))
    if missed:
        raise ratchets.Refuse("%s.item: does not match the path %s" % (where, missed[0]))
    return found, found, []


def from_role(root, kind, where, line):
    rel = kind["list"]
    if not there(root, rel):
        raise NoList("a role lists it at %s: no such file" % rel)
    found, unread = matched(line, text_of(root, rel).splitlines())
    return found, found, unread


def sound(kind, where):
    """The static part of a kind: its source word and compiled pattern. No program is started and no file opened, so an
    absent list hides no fault of the definition."""
    source = need(kind, "from", str, where, default=None)
    if source == "command":
        if not need(kind, "command", list, where) or need(kind, "timeout_s", int, where, default=TIMEOUT_S) < 1:
            raise ratchets.Refuse("%s: command is empty or timeout_s is below 1" % where)
        need(kind, "cwd", str, where)
        sub = need(kind, "sub", str, where, default=None)
        if sub is not None:
            rx(sub, where + ".sub", 1)
        return source, rx(need(kind, "line", str, where), where + ".line", 1 if sub is None else 2)
    if source == "files":
        need(kind, "files", list, where)
        return source, rx(need(kind, "item", str, where), where + ".item", 1)
    if source == "role":
        need(kind, "list", str, where)
        return source, rx(need(kind, "line", str, where), where + ".line", 1)
    raise ratchets.Refuse("from %s: the tool knows command, files, role" % source)


def items_of(root, kind, where):
    """(items, source lines, lines not read)."""
    source, pattern = sound(kind, where)
    reader = {"command": from_command, "files": from_files, "role": from_role}[source]
    found, lines, unread = reader(root, kind, where, pattern)
    items = list(dict.fromkeys(found))
    if not items:
        raise NoList("the list is empty, %d lines not read as items" % len(unread))
    return items, lines if source == "command" else items, unread


def shared(lists, root, kind, where):
    """One list per kind per call: two blocks of one kind start the program once and show one snapshot."""
    if where not in lists:
        try:
            lists[where] = items_of(root, kind, where)
        except ratchets.Refuse as exc:
            lists[where] = exc
    if isinstance(lists[where], ratchets.Refuse):
        raise lists[where]
    return lists[where]


def survey(root, data):
    kinds = need(data, "kinds", dict, "top")
    built = need(data, "built", bool, "top")
    if built and not kinds:
        raise ratchets.Refuse("kinds: empty, and the product is marked built")
    found, codes = {}, []
    for name, kind in kinds.items():
        where, quiet = "kinds." + name, []
        try:
            check_named(kind, where)
            quiet = marks(data, kind, where)
            found[name] = items_of(root, kind, where)
        except ratchets.Refuse as exc:
            if isinstance(exc, NoList) and quiet:
                print("%s: nothing yet (%s)" % (name, exc))
            else:
                print("cannot judge: kind %s: %s" % (name, exc))
                codes.append(2)
            continue
        items, _, unread = found[name]
        print("%s: %d items, %d lines not read as items" % (name, len(items), len(unread)))
        if quiet:
            why = " and ".join(quiet)
            print(ratchets.finding("kind::" + name, "holds %d items, but %s: take the mark off" % (len(items), why)))
            codes.append(1)
    if not built and not found:
        print("not built yet")
    return found, codes


def pages(root, data):
    files = need(need(data, "pages", dict, "top"), "files", list, "pages")
    lists = {os.path.normpath(need(kind, "list", str, "kinds." + name)) for name, kind in need(data, "kinds", dict, "top").items()
             if need(kind, "from", str, "kinds." + name, default=None) == "role"}
    return [page for page in files_of(root, files) if os.path.normpath(page) not in lists]


def split(text):
    """(blocks as (name, opening line index, closing), bad marks as (line number, why), the prose outside blocks)."""
    blocks, bad, prose, block, fence = [], [], [], None, None
    for at, line in enumerate(text.split("\n")):
        bare = line.strip()
        if fence:
            prose.append(line)
            if set(bare) == {fence[0]} and len(bare) >= fence[1]:
                fence = None
            continue
        mark = MARK.fullmatch(bare)
        if not mark:
            if LOOSE.search(line):
                bad.append((at + 1, "not a mark in the one form, alone on its line"))
            if block is None:
                prose.append(line)
                opening = FENCE.match(line)
                fence = (opening.group(1)[0], len(opening.group(1)), at + 1) if opening else None
        elif mark.group(1) and block:
            bad.append((at + 1, "opened inside block %s" % block[0]))
        elif mark.group(1):
            block = (mark.group(1), at)
        elif block:
            blocks.append((block[0], block[1], at))
            block = None
        else:
            bad.append((at + 1, "closed with no open block"))
    if block:
        bad.append((block[1] + 1, "opened and never closed"))
    if fence:
        bad.append((fence[2], "a fence opened and never closed"))
    return blocks, bad, " ".join(" ".join(prose).split())


def plain(lines):
    lines = [line.rstrip() for line in lines]
    while lines and not lines[0]:
        del lines[0]
    while lines and not lines[-1]:
        del lines[-1]
    if lines:
        lines[0] = re.sub(r"^```[^`]*$", "```", lines[0])  # a longer run is another fence: it differs
    return lines


def source_of(data, name):
    """(the block row, the kind it shows or None for a table, the place of the source)."""
    where = "blocks." + name
    row = need(need(data, "blocks", dict, "top"), name, dict, "blocks")
    kind = need(row, "kind", str, where, default=None)
    if (kind is None) == (need(row, "table", str, where, default=None) is None):
        raise ratchets.Refuse("%s: needs one known source key, kind or table" % where)
    if kind is None:
        need(row, "rows", str, where)
        columns = need(row, "columns", dict, where)
        for field in columns:
            need(columns, field, str, where + ".columns")
        if not columns:
            raise ratchets.Refuse("%s: no columns" % where)
        return row, None, where
    kinds = need(data, "kinds", dict, "top")
    if kind not in kinds:
        raise ratchets.Refuse("%s: unknown kind %s" % (where, kind))
    sound(kinds[kind], "kinds." + kind)
    return row, kinds[kind], "kinds." + kind


def cell(value):
    if isinstance(value, list):
        return ", ".join(map(cell, value))
    if value is None:
        return ""
    return value if isinstance(value, str) else json.dumps(value, ensure_ascii=False)


def table_row(values):
    return "| %s |" % " | ".join(INLINE.sub(r"\\\g<0>", " ".join(cell(value).split())) for value in values)


def table_lines(root, row, where):
    """A Markdown table of a data file, with the blank line it needs on each side inside the marks."""
    path, key, columns = row["table"], row["rows"], row["columns"]
    rows = need(ratchets.read_json(os.path.join(root, path), path), key, list, path, of=dict)
    if not rows:
        raise ratchets.Refuse("%s: no rows under %s of %s" % (where, key, path))
    for field in columns:
        if not any(field in item for item in rows):
            raise ratchets.Refuse("%s: column %s is in no row" % (path, field))
    body = [table_row(item.get(field) for field in columns) for item in rows]
    return ["", table_row(columns.values()), table_row(["---"] * len(columns)), *body, ""]


def wanted(root, data, name, lists):
    row, kind, where = source_of(data, name)
    if kind is None:
        lines = table_lines(root, row, where)
    else:
        lines = ["```text", *shared(lists, root, kind, where)[1], "```"]
    for line in lines[1:-1]:
        if line.lstrip().startswith("```") or LOOSE.search(line):
            raise ratchets.Refuse("source line would break the block: %s" % line)
    return lines


def compare(page, text, ready, data, data_file, fix):
    """(copies compared, different, codes, stale). With fix, a page with sound marks hands its differing copies back as
    (name, opening line, closing line) to be written, in place of their findings."""
    found, bad, _ = split(text)
    lines, compared, different, codes, stale = text.split("\n"), 0, 0, [], []
    for number, why in bad:
        print(ratchets.finding("%s::line-%d" % (page, number), why))
        codes.append(1)
    for name, start, end in found:
        identity = "%s::%s" % (page, name)
        if name not in data["blocks"]:
            print(ratchets.finding(identity, "no such block in %s" % data_file))
            codes.append(1)
        elif name in ready:
            got, want = plain(lines[start + 1:end]), plain(ready[name])
            compared += 1
            if got == want:
                print("same: %s %s" % (page, name))
                continue
            if fix and not bad:
                stale.append((name, start, end))
                continue
            pairs = itertools.zip_longest(got, want, fillvalue="")
            has, source = next(pair for pair in pairs if pair[0] != pair[1])
            door = "" if bad else "; door: product_docs.py blocks --write"
            print(ratchets.finding(identity, 'differs: page has "%s", source has "%s"%s' % (has, source, door)))
            different += 1
            codes.append(1)
    return compared, different, codes, stale


def rewritten(text, stale, ready):
    """The page with the wanted lines between the marks of each stale copy, each with the ending of its opening mark; every
    other byte stays. From the last copy to the first, so the indexes hold."""
    lines = text.split("\n")
    for name, start, end in reversed(stale):
        ending = "\r" if lines[start].endswith("\r") else ""
        lines[start + 1:end] = [line + ending for line in ready[name]]
    return "\n".join(lines)


def write_pages(root, texts, stale, ready):
    """Every page is built in memory before the first is opened; bytes, since text mode doubles a CR on Windows."""
    page, made = None, {}
    try:
        for page, copies in stale.items():
            made[page] = rewritten(texts[page], copies, ready).encode("utf-8")
        for page, raw in made.items():
            with open(os.path.join(root, page), "wb") as handle:
                handle.write(raw)
            for name, _, _ in stale[page]:
                print("written: %s %s" % (page, name))
    except (OSError, ValueError) as exc:
        raise ratchets.Refuse("%s: not written (%s)" % (page, ratchets.describe(exc)))


def ready_blocks(root, data, standing):
    """The wanted lines of every block that is not quiet or stands on a page, each block's marks and `page`, the codes."""
    ready, placed, codes, lists = {}, {}, [], {}
    for name, row in data["blocks"].items():
        try:
            quiet = marks(data, *source_of(data, name)[1:])
            placed[name] = quiet, need(row, "page", str, "blocks." + name, default=None)
            if not quiet or name in standing:
                ready[name] = wanted(root, data, name, lists)
        except ratchets.Refuse as exc:
            print("cannot judge: block %s: %s" % (name, exc))
            codes.append(2)
    return ready, placed, codes


def blocks(root, data, args):
    need(data, "blocks", dict, "top")
    texts = {page: text_of(root, page) for page in pages(root, data)}
    standing = {}
    for page, text in texts.items():
        for name, _, _ in split(text)[0]:
            standing.setdefault(name, set()).add(page)
    ready, placed, codes = ready_blocks(root, data, standing)
    fix = args.write and not codes  # a block that cannot be judged: no page is opened
    compared, different, stale = 0, 0, {}
    for page, text in texts.items():
        seen, changed, found, copies = compare(page, text, ready, data, args.data, fix)
        compared, different, codes = compared + seen, different + changed, codes + found
        if copies:
            stale[page] = copies
    for name, (quiet, page) in placed.items():
        if not quiet and page and page not in standing.get(name, ()):
            print(ratchets.finding("%s::%s" % (page, name), "missing: the data file places it here"))
            codes.append(1)
        elif name not in standing and quiet:
            print("not placed yet: %s" % name)
        elif name not in standing and name in ready:
            print("not placed yet: %s (%d lines ready)" % (name, len(ready[name]) - 2))  # less two fences or blanks
    write_pages(root, texts, stale, ready)
    written = ", %d written" % sum(map(len, stale.values())) if fix else ""
    print("blocks: %d compared, %d different%s" % (compared, different, written))
    return codes


def record_texts(root, row):
    """The documents the live records of one file name. A live record with none that fits is counted, never dropped."""
    where = "the row of %s" % (row.get("file"))
    file, key, ident, state, doc, match = [need(row, name, str, where) for name in ("file", "list", "id", "state", "doc", "match")]
    live, prefix = need(row, "live", list, where), need(row, "prefix", str, where, default="")
    records = need(ratchets.read_json(os.path.join(root, file), file), key, list, file, of=dict)
    documents, count, none = {}, 0, 0
    for record in records:
        if record.get(state) not in live:
            continue
        count += 1
        path = record.get(doc)
        if isinstance(path, str) and fits(prefix + path, [match]):
            documents.setdefault(prefix + path, []).append(cell(record.get(ident)) or "no id")
        else:
            none += 1
    answers = [(path, "yes" if file_there(root, path) else "no") for path in sorted(documents)]  # all asked before a line stands
    print("records of %s: %d live of %d, %d documents, %d live name none that fits %s"
          % (file, count, len(records), len(documents), none, match))
    for path, answer in answers:
        print("  %s: %s (%s)" % (path, answer, ", ".join(documents[path])))


def live_texts(root, data):
    """Where the texts a role keeps true stand. A text that is not there is a line, never a finding."""
    if "texts" not in data:
        print("texts: none named in the data file")
        return []
    texts = need(data, "texts", dict, "top")
    entries, skip = need(texts, "files", list, "texts"), skip_of(texts, "texts")
    sentences = need(texts, "elsewhere", list, "texts", default=[])
    rows = need(texts, "records", list, "texts", of=dict, default=[])
    listed, codes = set(), []
    for entry in entries:
        files = files_of(root, [entry])
        kept = [path for path in files if not skip(path)]
        print("text: %s: %s, %d files" % (entry, "yes" if files else "no", len(kept)))
        listed.update(kept)
    print("texts: %d files" % len(listed))
    for path in sorted(listed):
        print("  " + path)
    for sentence in sentences:
        print("a role reads: " + sentence)
    for row in rows:
        try:
            record_texts(root, row)
        except ratchets.Refuse as exc:
            print("cannot judge: texts.records: %s" % exc)
            codes.append(2)
    return codes


def inventory(root, data, args):
    found, codes = survey(root, data)
    for items, _, unread in found.values():
        for item in items:
            print("  " + item)
        for line in unread:
            print("  not read: " + line[:160])
    return codes + live_texts(root, data)


def complete(root, data, args):
    found, codes = survey(root, data)
    if not data["built"] and not found:
        return codes
    prose = []
    for page in pages(root, data):
        _, bad, text = split(text_of(root, page))
        if bad:
            raise ratchets.Refuse("%s line %d: %s; run blocks first" % (page, *bad[0]))
        prose.append(text)
    named = total = 0
    for name, (items, _, _) in found.items():
        where = "kinds." + name
        pattern = check_named(data["kinds"][name], where)
        unnamed = []
        for item in items:
            find = rx(pattern.replace("{item}", re.escape(" ".join(item.split()))), where + ".named")
            if not any(find.search(text) for text in prose):
                unnamed.append(item)
        print("%s: named %d of %d" % (name, len(items) - len(unnamed), len(items)))
        for item in unnamed:
            print("  unnamed: " + item)
        named, total = named + len(items) - len(unnamed), total + len(items)
    skipped = ", ".join(name for name in data["kinds"] if name not in found)
    print("complete: named %d of %d%s" % (named, total, " (kinds not judged: %s)" % skipped if skipped else ""))
    return codes


NONE = re.compile(r"^docs:[ \t]*none\b[^\w\n]*(\w.*)$", re.I | re.M)
DOCS = re.compile(r"^docs:[ \t]*(.*)$", re.I | re.M)
DASH = re.compile(r"\s(?:--?|[\N{EN DASH}\N{EM DASH}])(?:\s|$)")
CUT = re.compile(r"[\s,;()\[\]<>`\"'*#]+")


def git(root, *args, timeout=30):
    import journal  # late, as in ratchets.tracked: the one runner that drops GIT_*
    out, why = journal.git_text(root, list(args), timeout)
    if out is None:
        raise ratchets.Refuse("git %s: %s" % (args[0], why))
    return out


def since_range(root, since, ref):
    """(the range git log reads, the range as printed). A date means what was merged since, by first parent."""
    tip = ratchets.ci.commit_of(ref, root)
    if not tip:
        raise ratchets.Refuse("ref %s is no commit" % ref)
    try:
        day = datetime.date.fromisoformat(since)
    except ValueError:
        day, start = None, ratchets.ci.commit_of(since, root)
        if not start:
            raise ratchets.Refuse("since %s is neither a date nor a commit" % since)
    if git(root, "rev-parse", "--is-shallow-repository").strip() == "true":
        raise ratchets.Refuse("the clone is shallow")
    if day:
        start = git(root, "rev-list", "-1", "--first-parent", "--before=%sT00:00:00Z" % day.isoformat(), tip).strip()
    return (start + ".." + tip, start[:8] + ".." + ref) if start else (tip, ref)


def history(root, before, form, span):
    """(sha, parents, message, files) per commit. The options pin what a config or .gitmodules would change; `before`
    stands before `log`."""
    out = git(root, *before, "log", "-z", "--no-renames", "--no-show-signature", "--no-relative", "--root",
              "--ignore-submodules=none", "--encoding=UTF-8", "--name-only", "--format=%x01%H%x02%P%x02%B%x03", *form, *span, "--",
              timeout=300)
    parts = re.split(r"\x01([0-9a-f]{40,64})\x02", out)
    for sha, rest in zip(parts[1::2], parts[2::2]):
        parents, _, rest = rest.partition("\x02")
        body, _, names = rest.rpartition("\x03")
        yield sha, parents.split(), body, [name for name in names.lstrip("\0").removeprefix("\n").split("\0") if name]


def landings(root, span):
    """(landing, the commits it brought) per first-parent commit of span, oldest first. A landing's files are its diff
    against its first parent; a brought commit's are its own, a merge's only what it changed beyond git's own merge."""
    heads = list(history(root, [], ["--first-parent", "--diff-merges=first-parent"], [span]))[::-1]
    if not heads:
        return []
    import landing  # late: its pinned merge settings and its git runner, which takes a stdin
    pins = landing.MERGE_TREE[:landing.MERGE_TREE.index("merge-tree")]
    empty = landing.git(root, "hash-object", "-t", "tree", "--stdin", feed="").strip()  # feed: never the caller's stdin
    # the second log merges again: no merge driver of the tree or of the person may run in it
    before = ["--attr-source=" + empty, *pins, "-c", "core.attributesFile=" + os.devnull]
    rest = [span.split("..")[-1], *("^" + parent for parent in heads[0][1][:1])]
    try:
        brought = {commit[0]: commit for commit in history(root, before, ["--diff-merges=remerge"], rest)}
    except ratchets.Refuse as exc:
        raise ratchets.Refuse("%s (a merge's own edits need git 2.43 or newer)" % exc)
    dealt = []
    for head in heads:  # an older landing has taken what M^1 reaches, so what is left to take is M^1..M
        own, ahead = [], [head[0]]
        while ahead:
            commit = brought.pop(ahead.pop(), None)
            if commit:
                own.append(commit)
                ahead += commit[1]
        dealt.append((head, own))
    return dealt


def code_of(data):
    """(roots, skipped, map rows, unpaged rows): every key of `code`, read and compiled before git starts. The one reader
    of these keys: dispatch.py's docs fact line calls it too (L-702ZSW)."""
    code = need(data, "code", dict, "top")
    rows = [(need(row, "paths", list, "code.map"), need(row, "pages", list, "code.map"))
            for row in need(code, "map", list, "code", of=dict)]
    if not all(owes for _, owes in rows):
        raise ratchets.Refuse("code.map: a row names no page; code that owes none stands in code.unpaged")
    unpaged = [(need(row, "paths", list, "code.unpaged"), need(row, "why", str, "code.unpaged"))
               for row in need(code, "unpaged", list, "code", of=dict, default=[])]
    return tuple(need(code, "roots", list, "code")), skip_of(code, "code"), rows, unpaged


def on_code(path, code):
    """Is this path product code? code: what code_of gives."""
    return path.startswith(code[0]) and not code[1](path)


def owed(files, code):
    """Per code path of files the pages of the map rows it touches; a path no row covers owes none."""
    return {path: [page for paths, owes in code[2] if fits(path, paths) for page in owes]
            for path in files if on_code(path, code)}


def named_miss(own, edited, known):
    """Why a `docs:` line of any of the commits misses: a bare name of several pages, or a page the landing did not edit."""
    for _, _, body, _ in own:
        for text in DOCS.findall(body):
            for word in CUT.split(DASH.split(text, maxsplit=1)[0]):
                word = word.rstrip(".:!?")
                fit = [word] if word in known else [page for page in known if word in (
                    os.path.basename(page), os.path.splitext(os.path.basename(page))[0])]
                if len(fit) > 1:
                    return "docs: %s fits %s; write the path" % (word, ", ".join(fit))
                if fit and fit[0] not in edited:
                    return "docs: names %s, not edited" % fit[0]
    return None


def miss_of(own, touching, due, edited, known):
    """Why a landing that owes one of the due pages missed, or None when it did not. touching: its commits whose own
    files touch mapped code; none of them never makes a good."""
    why = named_miss(own, edited, known)
    if why or edited.intersection(due) or (touching and all(NONE.search(commit[2]) for commit in touching)):
        return why
    return "no page edited: " + ", ".join(due)


def lacking(touching):
    """One line per commit that touches mapped code and lacks the `docs: none -- why` line."""
    for sha, _, body, _ in touching:
        if not NONE.search(body):
            empty = any(re.match(r"none\b", text, re.I) for text in DOCS.findall(body))
            what = '"docs: none" gives no reason' if empty else 'no "docs: none -- why"'
            print("  %s: %s %s" % (what, sha[:8], body.split("\n")[0]))


def changes(root, data, args):
    for key in [key for key in os.environ if key.startswith("GIT_")]:
        del os.environ[key]  # a git hook's GIT_DIR would let ci.commit_of answer for another tree (t-2134)
    os.environ["GIT_NO_REPLACE_OBJECTS"] = "1"  # its git reads the real object, as a clone does (t-11383ZSB)
    code = code_of(data)
    span, shown = since_range(root, args.since, args.ref)
    known = sorted(set(pages(root, data)).union(*(owes for _, owes in code[2])))
    good = counted = 0
    unowed = collections.Counter()  # (folder, why it owes no page or ""), once per landing
    for head, own in landings(root, span):
        hits = owed(head[3], code)
        unowed.update({(os.path.dirname(path), next((why for paths, why in code[3] if fits(path, paths)), ""))
                     for path, owes in hits.items() if not owes})
        due = list(dict.fromkeys(page for owes in hits.values() for page in owes))
        if not due:
            continue
        counted += 1
        touching = [commit for commit in own if any(owed(commit[3], code).values())]
        edited = {page for page in head[3] if page in known and there(root, page)}  # a deleted page is no edit
        why = miss_of(own, touching, due, edited, known)
        if why:
            print("miss: %s %s: %s" % (head[0][:8], head[2].split("\n")[0], why))
            lacking(touching)
        else:
            good += 1
    for (folder, why), number in sorted(unowed.items()):
        tag, end = ("no page owed", ": " + why) if why else ("not in the map", "")
        print("%s: %s/ (%d landings)%s" % (tag, folder, number, end))
    print("changes: good %d of %d (%s)" % (good, counted, shown))
    return []


RULE = re.compile(r" {0,3}([-*_])[ \t]*(?:\1[ \t]*){2,}")
# The one known link form, then every form that is refused wherever it stands: code spans and fences are read as live text, so
# live text is never taken for code. A scheme counts in lower case only; any other spelling is a relative path, so it is refused.
LINK = re.compile(r"""\]\((?:((?:https?://|mailto:)[^\s()<>\\]+|[^\s()<>\\%&?]+)\))?|\]:|\b(?:href|src|srcset)\s*=|\bclick[ \t]+\S+[ \t]+(?:href[ \t]+)?["']|^[ \t]*links?[ \t][^\n"'@{]*["'@{]""", re.I | re.M)


def relink(text, what, base, names):
    """The text with each relative link, taken from the folder base, written from the release's root; names: what ships."""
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
        if "#" in full or not LINK.fullmatch("](%s)" % full):  # the overview's own folder joins the path here
            raise ratchets.Refuse("%s: %s cannot be written as a link; door: rename the folder or the file: %s" % (what, full, line))
        return "](%s)" % (full + mark + part)

    return LINK.sub(target, text).strip("\n")


def notes_of(text, what, title):
    """(title line, version, the notes): from the one title to the one rule after it. Below that rule stands the
    publisher's state, which must not reach the page."""
    lines = text.split("\n")
    heads = [at for at, line in enumerate(lines) if title.search(line)]
    if len(heads) != 1:
        raise ratchets.Refuse("%s: %d title lines, the notes have one" % (what, len(heads)))
    head = heads[0]
    ends = [at for at, line in enumerate(lines) if at > head and RULE.fullmatch(line)]
    above = [line for line in lines[:head] if line.strip()]
    body = "\n".join(lines[head + 1:ends[0]]).strip("\n") if ends else ""
    if len(ends) != 1 or not body.strip() or lines[ends[0] - 1].strip() or (above and not RULE.fullmatch(above[-1])):
        raise ratchets.Refuse("%s: the notes run from the title to one line ---, with a blank line before it; above the title "
                              "stands nothing, or a text closed by a line ---" % what)
    return lines[head], title.search(lines[head]).group(1), body


def folded(text):
    return re.sub(r"\r\n?", "\n", text)


def markdown(root, rel):
    return folded(text_of(root, rel))


def filled(text, values):
    """release.start with each {word} replaced; a word with no value is a refusal, never an empty place on the page."""
    def value(hit):
        if not values.get(hit.group(1)):
            raise ratchets.Refuse("release.start: %s has no value" % hit.group(0))
        return values[hit.group(1)]

    return re.sub(r"\{(\w*)\}", value, text)


def write_new(out, text):
    """"xb": what stands is never overwritten, and no CR is made on Windows."""
    raw = text.encode("utf-8")
    try:
        with open(out, "xb") as handle:
            handle.write(raw)
    except FileExistsError:
        raise ratchets.Refuse("%s exists; door: name a file that does not exist" % out)
    except OSError as exc:
        raise ratchets.Refuse("%s: not written whole: %s" % (out, ratchets.describe(exc)))


def overview_of(root, package, name, listed):
    """The overview's text under its title. Only a file the package lists, spelled as listed: another path or case can
    open here and is not what ships."""
    if name not in listed:
        raise ratchets.Refuse("%s: release.overview is no file of the package %s" % (name, package))
    text = re.sub(r"\A(?:[ \t]*\n)+", "", markdown(root, os.path.join(package, name)))
    first, _, body = text.partition("\n")
    if not first.startswith("# "):
        raise ratchets.Refuse("%s: its first line is no title" % name)
    if not body.strip():
        raise ratchets.Refuse("%s: nothing stands under its title" % name)
    # a fence left open would swallow the install steps and the notes into code; counted, not parsed
    if sum(line.startswith(("```", "~~~")) for line in text.split("\n")) % 2:
        raise ratchets.Refuse("%s: an odd number of code fence lines" % name)
    return body


def readme(root, data, args):
    row = need(data, "release", dict, "top")
    overview, systems = need(row, "overview", str, "release"), need(row, "systems", str, "release")
    start = folded("\n".join(need(row, "start", list, "release")))  # JSON can spell a CR the two files have lost
    title = rx(need(row, "title", str, "release"), "release.title", 1)
    package, out = (os.path.abspath(os.path.join(root, path)) for path in (args.package, args.out))
    if os.path.normcase(os.path.dirname(package)) != os.path.normcase(os.path.dirname(out)):
        raise ratchets.Refuse("%s: name a file beside the package folder" % out)
    # the names as listed, not as the system answers for them: Windows and macOS find Docs/A.md, GitHub does not
    folder, files = os.path.basename(package), [path.split("/") for path in files_of(package, ["**"])]
    names = {"/".join([folder, *parts[:end]]) for parts in files for end in range(1, len(parts) + 1)}
    body = overview_of(root, package, overview, ["/".join(parts) for parts in files])
    head, version, notes = notes_of(markdown(root, args.notes), args.notes, title)
    if version != args.version:
        raise ratchets.Refuse("%s: the notes are of version %s, --version is %s" % (args.notes, version, args.version))
    under = systems.strip("/").split("/")
    shipped = {p[len(under)] for p in files if p[:len(under)] == under and len(p) > len(under) + 1}
    values = {"version": version, "systems": ", ".join(sorted(shipped))}
    parts = [relink(head, args.notes, "", names), relink(body, overview, posixpath.join(folder, posixpath.dirname(overview)), names),
             relink(filled(start, values), "release.start", "", names), relink(notes, args.notes, "", names)]
    write_new(out, "\n\n".join(parts) + "\n")
    print("written: %s (version %s)" % (out, version))
    return []


def run(argv):
    common = argparse.ArgumentParser(add_help=False)
    common.add_argument("--root")
    common.add_argument("--data")
    ap = argparse.ArgumentParser(description="The lists and generated blocks of a product's documentation.")
    subs = ap.add_subparsers(required=True)
    made = {}
    for command in (inventory, blocks, complete, changes, readme):
        made[command] = subs.add_parser(command.__name__, parents=[common])
        made[command].set_defaults(command=command)
    made[blocks].add_argument("--write", action="store_true")
    made[changes].add_argument("--since", required=True)
    made[changes].add_argument("--ref", default=ratchets.ci.DEFAULT_REF)
    for flag in ("--package", "--notes", "--out", "--version"):
        made[readme].add_argument(flag, required=True)
    args = ap.parse_args(argv)
    root = ratchets.root_of(args)
    if args.data is None:
        try:
            args.data = project.read(root, ("docs_data",))["docs_data"]
        except project.Broken as exc:
            raise ratchets.Refuse(str(exc))
        if args.data is None:
            print(NO_MAP)
            return 0
    data = ratchets.read_json(os.path.join(root, args.data), args.data)
    return ratchets.verdict(args.command(root, data, args))


def main(argv=None):
    return ratchets.guarded(run, argv)


if __name__ == "__main__":
    sys.exit(main())
