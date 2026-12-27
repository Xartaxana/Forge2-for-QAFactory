#!/usr/bin/env python3
# card: L-686DJU
"""The lists a product's own sources give, and the generated blocks of its pages. All that one product has of its own
stands in the data file; page text and program output are data, printed and never obeyed.

product_docs.py inventory [--root D] [--data F]  -- each kind's list, and the lines not read as items
product_docs.py blocks [--root D] [--data F]     -- the generated blocks of the pages against their sources
Exit: 0 green or counted, 1 a finding, 2 cannot judge.
"""
import argparse
import itertools
import os
import re
import subprocess
import sys

import ratchets

MARK = re.compile(r"<!-- (?:generated: (\S.*?)|/generated) -->")
LOOSE = re.compile(r"<!--\s*(?:generated\s*:|/\s*generated\b)", re.I)
FENCE = re.compile(r"\s*(`{3,}(?=[^`]*$)|~{3,})")
TYPES = {str: "text", int: "whole number", bool: "true or false", list: "list", dict: "object"}
MUST = object()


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
    pattern = need(kind, "named", str, where, default="{item}")
    if "{item}" not in pattern:
        raise ratchets.Refuse("%s.named: no {item} in %r, so every item would count" % (where, pattern))
    rx(pattern, where + ".named")


def output(root, kind, where):
    command = need(kind, "command", list, where)
    cwd = need(kind, "cwd", str, where)
    limit = need(kind, "timeout_s", int, where, default=300)
    if not command or limit < 1:
        raise ratchets.Refuse("%s: command is empty or timeout_s is below 1" % where)
    try:
        done = subprocess.run(command, cwd=os.path.join(root, cwd), stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                              stderr=subprocess.PIPE, timeout=limit)
    except (ValueError, OverflowError) as exc:
        raise ratchets.Refuse("%s: command cannot be started (%s)" % (where, exc))
    except (OSError, subprocess.TimeoutExpired) as exc:
        raise NoList("%s: %s" % (" ".join(command), exc))
    return [line for raw in (done.stdout, done.stderr) for line in raw.decode("utf-8", "replace").splitlines()]


def from_command(root, kind, where):
    sub = need(kind, "sub", str, where, default=None)
    line = rx(need(kind, "line", str, where), where + ".line", 1 if sub is None else 2)
    if sub is not None:
        rx(sub, where + ".sub", 1)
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


def from_files(root, kind, where):
    item = rx(need(kind, "item", str, where), where + ".item", 1)
    found, missed = matched(item, ratchets.files_of(root, need(kind, "files", list, where)))
    if missed:
        raise ratchets.Refuse("%s.item: does not match the path %s" % (where, missed[0]))
    return found, found, []


def from_role(root, kind, where):
    line = rx(need(kind, "line", str, where), where + ".line", 1)
    rel = need(kind, "list", str, where)
    if not os.path.isfile(os.path.join(root, rel)):
        raise NoList("a role lists it at %s: no such file" % rel)
    found, unread = matched(line, ratchets.text_file(root, rel).splitlines())
    return found, found, unread


def items_of(root, kind, where):
    """(items, source lines, lines not read). Every key is read before a program starts or a file opens."""
    source = need(kind, "from", str, where, default=None)
    reader = {"command": from_command, "files": from_files, "role": from_role}.get(source)
    if reader is None:
        raise ratchets.Refuse("from %s: the tool knows command, files, role" % source)
    found, lines, unread = reader(root, kind, where)
    items = list(dict.fromkeys(found))
    if not items:
        raise NoList("the list is empty, %d lines not read as items" % len(unread))
    return items, lines if source == "command" else items, unread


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
    return [page for page in ratchets.files_of(root, files) if os.path.normpath(page) not in lists]


def split(text):
    """(blocks as (name, opening line index, closing), bad marks as (line number, why))."""
    blocks, bad, block, fence = [], [], None, None
    for at, line in enumerate(text.split("\n")):
        bare = line.strip()
        if fence:
            if set(bare) == {fence[0]} and len(bare) >= fence[1]:
                fence = None
            continue
        mark = MARK.fullmatch(bare)
        if not mark:
            if LOOSE.search(line):
                bad.append((at + 1, "not a mark in the one form, alone on its line"))
            if block is None:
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
    return blocks, bad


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
    """The kind row a block shows, and its place."""
    where = "blocks." + name
    kind = need(need(need(data, "blocks", dict, "top"), name, dict, "blocks"), "kind", str, where, default=None)
    if kind is None:
        raise ratchets.Refuse("%s: no known source key" % where)
    kinds = need(data, "kinds", dict, "top")
    if kind not in kinds:
        raise ratchets.Refuse("%s: unknown kind %s" % (where, kind))
    return kinds[kind], "kinds." + kind


def wanted(root, data, name):
    _, lines, _ = items_of(root, *source_of(data, name))
    for line in lines:
        if line.lstrip().startswith("```") or LOOSE.search(line):
            raise ratchets.Refuse("source line would break the block: %s" % line)
    return ["```text", *lines, "```"]


def compare(page, text, ready, data, data_file):
    found, bad = split(text)
    lines, compared, different, codes = text.split("\n"), 0, 0, []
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
            pairs = itertools.zip_longest(got, want, fillvalue="")
            has, source = next(pair for pair in pairs if pair[0] != pair[1])
            print(ratchets.finding(identity, 'differs: page has "%s", source has "%s"' % (has, source)))
            different += 1
            codes.append(1)
    return compared, different, codes


def blocks(root, data, args):
    table = need(data, "blocks", dict, "top")
    texts = {page: ratchets.text_file(root, page) for page in pages(root, data)}
    standing = {}
    for page, text in texts.items():
        for name, _, _ in split(text)[0]:
            standing.setdefault(name, set()).add(page)
    ready, placed, codes = {}, {}, []
    for name, row in table.items():
        try:
            quiet = marks(data, *source_of(data, name))
            placed[name] = quiet, need(row, "page", str, "blocks." + name, default=None)
            if not quiet or name in standing:
                ready[name] = wanted(root, data, name)
        except ratchets.Refuse as exc:
            print("cannot judge: block %s: %s" % (name, exc))
            codes.append(2)
    compared = different = 0
    for page, text in texts.items():
        seen, changed, found = compare(page, text, ready, data, args.data)
        compared, different, codes = compared + seen, different + changed, codes + found
    for name, (quiet, page) in placed.items():
        if not quiet and page and page not in standing.get(name, ()):
            print(ratchets.finding("%s::%s" % (page, name), "missing: the data file places it here"))
            codes.append(1)
        elif name not in standing and quiet:
            print("not placed yet: %s" % name)
        elif name not in standing and name in ready:
            print("not placed yet: %s (%d lines ready)" % (name, len(ready[name]) - 2))
    print("blocks: %d compared, %d different" % (compared, different))
    return codes


def inventory(root, data, args):
    found, codes = survey(root, data)
    for items, _, unread in found.values():
        for item in items:
            print("  " + item)
        for line in unread:
            print("  not read: " + line[:160])
    return codes


def run(argv):
    common = argparse.ArgumentParser(add_help=False)
    common.add_argument("--root")
    common.add_argument("--data", default="forge/product-docs.json")
    ap = argparse.ArgumentParser(description="The lists and generated blocks of a product's documentation.")
    subs = ap.add_subparsers(required=True)
    for command in (inventory, blocks):
        subs.add_parser(command.__name__, parents=[common]).set_defaults(command=command)
    args = ap.parse_args(argv)
    root = ratchets.root_of(args)
    data = ratchets.read_json(os.path.join(root, args.data), args.data)
    return ratchets.verdict(args.command(root, data, args))


def main(argv=None):
    return ratchets.guarded(run, argv)


if __name__ == "__main__":
    sys.exit(main())
