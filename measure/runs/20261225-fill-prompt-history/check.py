# card: L-641CWD
"""Did a measured run take its prompt from the fill_prompt that cut the template by five equal signs anywhere?

Walks git history up to the fix (all refs, so the clone must not be shallow) and reads the working tree of measure/runs and
measure/free-path. Writes nothing but stdout: python -B measure/runs/20261225-fill-prompt-history/check.py
"""
import collections
import hashlib
import os
import posixpath
import re
import subprocess
import sys
import tempfile
import types

import yaml

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", ".."))
SELF = "measure/runs/20261225-fill-prompt-history"  # holds the old shas itself, so never searched
KEPT = ("measure/runs", "measure/free-path")
ARM = "measure/tools/arm.py"
BROKEN = 'text.split("=====")'
UNTIL = "--until=2026-12-24T23:38:49+01:00"  # the date of the fix, 653aee09: later commits cannot change what a past run read
ROW = re.compile(r'\\?"prompt\\?"\s*:\s*\\?"([0-9a-f]{64})')  # plain, or quoted inside a JSON string


def git(*args):
    return subprocess.run(["git", "-C", ROOT] + list(args), capture_output=True, check=True).stdout.decode("utf-8")


def blob_text(blob, cache={}):
    if blob not in cache:  # universal newlines, as the text-mode open() of fill_prompt reads a checkout
        cache[blob] = git("cat-file", "blob", blob).replace("\r\n", "\n").replace("\r", "\n")
    return cache[blob]


def filled(text, values, old):
    if old:
        parts = text.split("=====")
        text = parts[1] if len(parts) >= 3 else text
    else:
        marks = list(re.finditer(r"^===== *$", text, re.M))
        text = text[marks[0].end():marks[1].start()] if len(marks) >= 2 else text
    for k, v in values:
        text = text.replace(k, v)
    return text


def digest(text):
    return hashlib.sha256(text.encode("utf-8")).hexdigest()


def trees():
    """{path: blob} of measure/ for every commit that touched it."""
    for commit in git("log", "--all", UNTIL, "--format=%H", "--", "measure").split():
        yield {line.split("\t")[1]: line.split()[2] for line in git("ls-tree", "-r", commit, "--", "measure").splitlines()}


def history():
    """named: {(template, blob): {(card path, card blob, values)}}; every template version a card saw."""
    named, templates, seen_cards = collections.defaultdict(set), set(), {}
    for tree in trees():
        for path, blob in tree.items():
            name = posixpath.basename(path)
            if not (name == "project.yaml" or (name.startswith("card") and name.endswith(".yaml"))):
                continue
            if blob not in seen_cards:
                try:
                    seen_cards[blob] = yaml.safe_load(blob_text(blob))
                except yaml.YAMLError:
                    print("unreadable card, not judged: %s %s" % (path, blob[:10]))
                    seen_cards[blob] = None
            card = seen_cards[blob]
            if not (isinstance(card, dict) and card.get("prompt_template")):
                continue
            template = posixpath.normpath(posixpath.join(posixpath.dirname(path), card["prompt_template"]))
            templates.add(template)
            if template in tree:
                values = tuple((k, str(v)) for k, v in (card.get("prompt_values") or {}).items())
                named[template, tree[template]].add((path, blob, values))
    return named, sorted(templates)


def versions(template):
    """{blob: ["commit date", ...]} of every commit of the template on any ref."""
    out = collections.defaultdict(list)
    for line in git("log", "--all", UNTIL, "--reverse", "--format=%h %ad", "--date=short", "--", template).splitlines():
        found = git("ls-tree", line.split()[0], "--", template).split()
        if found:  # a deleting commit holds no version
            out[found[2]].append(line)
    return out


def broken_loaders():
    """The load_card of every arm.py version that still cut by the marker anywhere."""
    loaders = {}
    sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))  # an old arm.py imports its neighbours by name
    sys.dont_write_bytecode = True
    for commit in git("log", "--all", UNTIL, "--format=%h", "--", ARM).split():
        found = git("ls-tree", commit, "--", ARM).split()
        if not found or found[2] in loaders or BROKEN not in blob_text(found[2]):
            continue
        module = types.ModuleType("arm_" + found[2][:10])
        module.__file__ = os.path.join(ROOT, ARM)
        exec(compile(blob_text(found[2]), module.__file__, "exec"), module.__dict__)
        loaders[found[2]] = module.load_card
    return loaders


def loads(card_blob, loaders):
    """How many of the broken arm.py versions accept this card."""
    with tempfile.TemporaryDirectory() as tmp:
        path = os.path.join(tmp, "card.yaml")
        with open(path, "w", encoding="utf-8", newline="\n") as fh:
            fh.write(blob_text(card_blob))
        count = 0
        for load in loaders.values():
            try:
                load(path)
                count += 1
            except Exception as e:  # only the tool's own refusal means "could not load"
                if type(e).__name__ != "Refuse":
                    raise
        return count


def kept_files():
    for top in KEPT:
        for folder, _, names in os.walk(os.path.join(ROOT, top)):
            rel = os.path.relpath(folder, ROOT).replace(os.sep, "/")
            if rel == SELF or rel.startswith(SELF + "/"):
                continue
            for name in names:
                with open(os.path.join(folder, name), "rb") as fh:
                    yield rel + "/" + name, fh.read().decode("utf-8", "replace")


def main():
    named, templates = history()
    loaders = broken_loaders()
    files = sorted(kept_files())
    rows = [(path, sha) for path, text in files for sha in ROW.findall(text)]
    if not (loaders and rows):
        sys.exit("no verdict: %d broken arm.py versions, %d kept rows" % (len(loaders), len(rows)))
    old_only, sound, differing = {}, set(), []
    for template in templates:
        for blob, commits in versions(template).items():
            cards = named.get((template, blob), set())
            fills = {values for _, _, values in cards} or {()}
            olds = {digest(filled(blob_text(blob), v, True)) for v in fills}
            news = {digest(filled(blob_text(blob), v, False)) for v in fills}
            sound |= news
            if any(filled(blob_text(blob), v, True) != filled(blob_text(blob), v, False) for v in fills):
                differing.append((template, blob, commits, cards, olds, news))
                old_only.update({sha: template for sha in olds})
    print("broken arm.py versions whose load_card is asked: %d" % len(loaders))
    print("templates any card ever named: %d\n" % len(templates))
    print("| template | version | commits (date) | cards that named it | broken load_card accepts | old reading | new reading | kept files with the old sha |")
    print("|---|---|---|---|---|---|---|---|")
    for template, blob, commits, cards, olds, news in sorted(differing, key=lambda d: (d[0], d[2][0].split()[1])):
        accepts = sorted({"%s: %d of %d" % (posixpath.basename(p), loads(b, loaders), len(loaders)) for p, b, _ in cards})
        hits = sorted({path for path, text in files if any(sha[:12] in text for sha in olds)})
        cells = [template, blob[:10], ", ".join(commits), ", ".join(sorted({p for p, _, _ in cards})) or "none",
                 ", ".join(accepts) or "no card", " ".join(sorted(s[:12] for s in olds)),
                 " ".join(sorted(s[:12] for s in news)), ", ".join(hits) or "none"]
        print("| %s |" % " | ".join(cells))
    bad = [(p, s) for p, s in rows if s in old_only and s not in sound]
    unmatched = [(p, s) for p, s in rows if s not in old_only and s not in sound]
    print("\nkept run rows (a `prompt` sha256 under %s): %d in %d files" % (" and ".join(KEPT), len(rows), len({p for p, _ in rows})))
    print("  equal to a new reading: %d" % (len(rows) - len(bad) - len(unmatched)))
    print("  equal to an old reading only: %d" % len(bad))
    print("  not matched (neither reading; not clean): %d" % len(unmatched))
    for path, sha in sorted(bad + unmatched):
        print("    %s %s" % (path, sha))
    control = rows[0][1][:12]
    print("positive control of the sha search: %s (a kept row's sha) found in %d files" % (control, sum(control in t for _, t in files)))
    any_card = [b for cards in named.values() for _, b, _ in cards]
    print("positive control of load_card: %d of %d card versions are accepted by some broken version\n"
          % (sum(loads(b, loaders) > 0 for b in set(any_card)), len(set(any_card))))
    if bad:
        print("verdict: kept run rows carry a prompt of the old reading: %s" % ", ".join(sorted({p for p, _ in bad})))
    else:
        tail = "; %d rows match neither reading and are not judged" % len(unmatched) if unmatched else ""
        print("verdict: no kept run row carries a prompt of the old reading (%d rows checked, %d template versions differ)%s"
              % (len(rows), len(differing), tail))


if __name__ == "__main__":
    main()
