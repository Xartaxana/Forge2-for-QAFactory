#!/usr/bin/env python3
# card: L-467LOQ (a one-off probe of the free-request road spike)
"""Puts the road mock (road.py) into a prepared work clone of the experiment; spike code, see road.py.

install.py --work <clone> --repo <forge repo root> --card <project card> [--settings-out <file>] [--no-fold]
  <clone>/.road/: road (the mock), pages/ (factory/craft/*.md), index.json (actions and pages of
  factory/data/craft-pages.yaml), cards.json (the action lines of forge/specs/20261215-road-cards-draft.md),
  knowledge.json (the card's knowledge rows); <clone>/CLAUDE.md gets the entry line; the additions are folded into
  the clone's HEAD commit as arm.py prepare folds a package, and .road/state/ is excluded from git locally.
  --settings-out writes a host settings file whose end-of-turn hook calls `.road/road done --hook`.
"""
import argparse
import json
import os
import re
import shutil
import subprocess
import sys

ENTRY = ("# QA road\n\nTesting work in this folder goes by the QA road. Before any testing action on a request, run "
         "`.road/road start` once and follow what it prints; its last step, `.road/road done`, comes before your final "
         "message and before you end a turn. (road entry)\n")
ITEM = re.compile(r"^- ([a-z-]+)#(\d+) \| (.+)$", re.M)
HOOK = {"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "python3 \"$CLAUDE_PROJECT_DIR/.road/road\" done --hook"}]}]}}
CHECK_HOOK = {"hooks": {
    "Stop": [{"hooks": [{"type": "command", "timeout": 600, "command": "ROAD_CHECK=1 python3 \"$CLAUDE_PROJECT_DIR/.road/road\" done --hook"}]}],
    "UserPromptSubmit": [{"hooks": [{"type": "command", "command": "python3 \"$CLAUDE_PROJECT_DIR/.road/road\" prompt"}]}]}}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--work", required=True)
    ap.add_argument("--repo", required=True)
    ap.add_argument("--card", required=True)
    ap.add_argument("--settings-out")
    ap.add_argument("--no-fold", action="store_true")
    ap.add_argument("--steps", action="store_true", help="version 3: the judging lines come per action, at its step")
    ap.add_argument("--check", action="store_true", help="version 2: the hook also runs the independent check and keeps the person's words")
    a = ap.parse_args()
    import yaml
    road = os.path.join(a.work, ".road")
    if os.path.exists(road) or os.path.exists(os.path.join(a.work, "CLAUDE.md")):
        print("install: %s already holds .road or CLAUDE.md" % a.work, file=sys.stderr)
        return 2
    with open(os.path.join(a.repo, "factory", "data", "craft-pages.yaml"), encoding="utf-8") as fh:
        index = json.load(fh)
    with open(os.path.join(a.repo, "forge", "specs", "20261215-road-cards-draft.md"), encoding="utf-8") as fh:
        draft = fh.read()
    with open(a.card, encoding="utf-8") as fh:
        card = yaml.safe_load(fh)
    cards = {}
    for page, n, text in ITEM.findall(draft):
        cards.setdefault(page, []).append(text.strip())
        assert len(cards[page]) == int(n), "item numbers of %s are not 1..n in order" % page
    pages = [{"id": p["id"], "read_when": p["read_when"]} for p in index["pages"]]
    assert sorted(cards) == sorted(p["id"] for p in pages), "cards and pages differ"
    os.makedirs(os.path.join(road, "pages"))
    for p in index["pages"]:
        shutil.copyfile(os.path.join(a.repo, p["file"]), os.path.join(road, "pages", p["id"] + ".md"))
    shutil.copyfile(os.path.join(os.path.dirname(os.path.abspath(__file__)), "road.py"), os.path.join(road, "road"))
    if a.steps:
        with open(os.path.join(road, "mode"), "w", encoding="utf-8") as fh:
            fh.write("steps\n")
    os.chmod(os.path.join(road, "road"), 0o755)
    for name, value in (("index.json", {"actions": index["actions"], "pages": pages}), ("cards.json", cards),
                        ("knowledge.json", card.get("knowledge") or [])):
        with open(os.path.join(road, name), "w", encoding="utf-8") as fh:
            json.dump(value, fh, indent=1)
    with open(os.path.join(a.work, "CLAUDE.md"), "w", encoding="utf-8") as fh:
        fh.write(ENTRY)
    if not a.no_fold:
        with open(os.path.join(a.work, ".git", "info", "exclude"), "a", encoding="utf-8") as fh:
            fh.write(".road/state/\n")
        subprocess.run(["git", "add", "-A"], cwd=a.work, check=True)
        subprocess.run(["git", "commit", "--amend", "--no-edit", "-q"], cwd=a.work, check=True)
    if a.settings_out:
        with open(a.settings_out, "w", encoding="utf-8") as fh:
            json.dump(CHECK_HOOK if a.check else HOOK, fh, indent=1)
    print(json.dumps({"installed": road, "pages": len(pages), "items": sum(len(v) for v in cards.values()),
                      "knowledge": len(card.get("knowledge") or []), "settings": a.settings_out}))
    return 0


if __name__ == "__main__":
    sys.exit(main())
