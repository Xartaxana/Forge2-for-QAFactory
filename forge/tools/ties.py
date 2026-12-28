# card: L-705ZSB
"""Ties check: a general file that names its project is red; the baseline of names held before is closed.

Judged at the forge's home only. Run: ties.py [--home] [--base R] [--root D] [--update [--record ID]] [--basis] [--list].
Exit 0 green or not judged here, 1 red, 2 cannot judge."""
import json
import os
import re
import sys

import project
import ratchets
import suppress_ratchet

GENERAL = ("CLAUDE.md", "AGENTS.md", ".gitattributes", ".gitignore", ".claude/**", ".codex/**", ".github/**", "forge/**")
BLOCKED = (".gitattributes", ".gitignore")  # read down to the head of the project's own lines
HEAD_LINE = "# project lines"
VERBATIM = "forge/forge-words.yaml"
KEYS = ("forge_home", "names", "project_files")
SPEC = ratchets.Spec("forge/baselines/ties.json", scope=GENERAL)
SETTINGS = {}  # the values of KEYS: basis() is called with no argument, so main loads them first


def basis():
    return {"tool": "ties/1", "roots": list(GENERAL), "names": SETTINGS["names"]}


def pattern_of(name):
    if name["kind"] == "regex":
        return re.compile(name["value"])
    folder = re.escape(name["value"])  # the folder as a path, or as a whole quoted string ("x", "tools")
    return re.compile(r"""(?<![\w.-])%s[/\\]|(["'])%s\1""" % (folder, folder), re.IGNORECASE)


def sites_of(patterns, rel, text):
    """One site per name the file holds, with the lines that hold it."""
    lines = text.split("\n")
    if rel in BLOCKED:
        lines = lines[:next((i for i, line in enumerate(lines) if line.rstrip("\r") == HEAD_LINE), len(lines))]
    sites = []
    for name, pattern in patterns:
        hits = [number for number, line in enumerate(lines, 1) if pattern.search(line)]
        if not hits:
            continue
        detail = "%s:%d: %s" % (rel, hits[0], name)
        if hits[1:]:
            detail += ", also lines " + ", ".join(map(str, hits[1:6])) + (" +%d" % (len(hits) - 6) if hits[6:] else "")
        sites.append((ratchets.encode("%s::%s" % (rel, name)), detail))
    return sites


def general_files(root):
    """(files to judge, binary ones, whether the verbatim records are tracked)."""
    listed = ratchets.tracked(root)
    if listed is None:
        raise ratchets.Refuse("git cannot list the files")
    ours = [rel for rel in listed
            if project.covers(GENERAL, rel) and not project.covers(SETTINGS["project_files"], rel)
            and os.path.isfile(os.path.join(root, rel))]
    binary = [rel for rel in ours if ratchets.is_binary(rel)]
    files = [rel for rel in ours if rel != VERBATIM and rel not in binary]
    if not files:
        raise ratchets.Refuse("no general file")
    return files, binary, VERBATIM in ours


def scan(root, args, data):
    files, binary, verbatim = general_files(root)
    patterns = [(name["id"], pattern_of(name)) for name in SETTINGS["names"]]
    found, broken, count = ratchets.parse_all(root, files, lambda rel, text: sites_of(patterns, rel, text),
                                              read=ratchets.utf8_of)
    green = ["listed: " + ratchets.listed_row(binary)] if binary else []
    green += ["not judged: %s (verbatim records)" % VERBATIM] if verbatim else []
    return ratchets.Scan([site for group in found for site in group], broken, len(files), count, green=green)


def shown(entry):
    return entry if isinstance(entry, str) else json.dumps(entry, ensure_ascii=False, sort_keys=True)


def boundary(root, base):
    """Print what joined or left the two keys that draw the boundary, against the base; never a verdict."""
    try:
        old = project.read(root, ("names", "project_files"), rev=base)
    except project.Broken as exc:
        print("boundary not compared: %s" % exc)
        return
    if old is None:
        print("born: %s holds no %s" % (base[:12], project.REL))
        return
    for key in ("project_files", "names"):
        had, has = [[shown(entry) for entry in values[key]] for values in (old, SETTINGS)]
        for sign, entries, other in (("+", has, had), ("-", had, has)):
            for entry in entries:
                if entry not in other:
                    print("boundary: %s %s %s" % (key, sign, entry))


def run(argv):
    own = ratchets.parser(__doc__.split("\n")[0])
    own.add_argument("--home", action="store_true")
    args, rest = own.parse_known_args(argv)
    root = ratchets.root_of(args)
    try:
        SETTINGS.update(project.read(root, KEYS))
    except project.Broken as exc:
        raise ratchets.Refuse(str(exc))
    if not SETTINGS["forge_home"]:
        if args.home:
            print(ratchets.finding(project.REL + "::forge_home", "is not true: the home's own check cannot be switched off"))
            return 1
        print("ties: not judged here: forge_home is false")
        return 0
    if not SETTINGS["names"]:
        raise ratchets.Refuse("no names")
    base = ratchets.base_of(root, args.base)
    if base and "--basis" not in rest:
        boundary(root, base)
    if base and "--update" not in rest and os.path.lexists(os.path.join(root, SPEC.rel)):
        if ratchets.base_doc(root, base, SPEC.rel, lambda line: None) is None:
            print(ratchets.finding(SPEC.rel, "the baseline is closed, none is born again (door: remove it; say the line without the name)"))
            return 1
    handed = ["--root", root] + (["--base", base] if base else []) + rest
    mod = sys.modules[__name__]
    done = suppress_ratchet.update_with_record(mod, handed)  # only this road writes new rows of a baseline
    return ratchets.entry(mod, handed) if done is None else done


def main(argv):
    try:
        return ratchets.guarded(run, argv)
    except Exception as exc:
        print("cannot judge: %s" % ratchets.describe(exc))
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
