# card: L-690YTF
"""The pure proofs of two versions of the adapter over every session file of a Codex home (read only).

differential.py <home> <folder of the old codex_arm.py> <folder of the new codex_arm.py>
Prints the files whose verdict differs, and for the two-record files the new verdict of each proof."""
import collections
import glob
import importlib.util
import os
import sys


def load(folder, name):
    sys.path.append(folder)  # the adapter imports its neighbours (arm, price) by name, some at call time: the
    spec = importlib.util.spec_from_file_location(name, os.path.join(folder, "codex_arm.py"))  # first folder's serve both
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def verdict(c, records):
    efforts = [p.get("effort") for kind, p in records if kind == "turn_context"]
    level = efforts[0] if efforts else "medium"
    return (c.sent_why(records), c.tool_records(records)[1], c.kinds_why(records), c.effort_why(records, level),
            c.served_why(records))


def main(home, old_folder, new_folder):
    old, new = load(old_folder, "codex_arm_old"), load(new_folder, "codex_arm_new")
    names = ("sent_why", "tool_records", "kinds_why", "effort_why", "served_why")
    files = changed = 0
    late = collections.Counter()
    for path in sorted(glob.glob(os.path.join(home, "sessions", "*", "*", "*", "rollout-*.jsonl"))):
        files += 1
        try:
            records = old.records_of(path)
        except (OSError, ValueError, RecursionError) as error:
            print("unreadable", os.path.basename(path), type(error).__name__)
            continue
        tools = sum((kind, p.get("type")) == ("response_item", "additional_tools") for kind, p in records)
        done = any(kind == "event_msg" and p.get("type") == "task_complete" for kind, p in records)
        before, after = verdict(old, records), verdict(new, records)
        if before != after:
            changed += 1
            print("changed", os.path.basename(path)[8:27], "tools records", tools, "done", done)
            for name, b, a in zip(names, before, after):
                if b != a:
                    print("   %s: %s -> %s" % (name, b, a))
        if tools == 2:
            late[(done, tuple(name for name, a in zip(names, after) if a))] += 1
    print("files: %d, changed: %d" % (files, changed))
    for (done, refused), count in sorted(late.items(), key=str):
        print("two-record files, task_complete %s, new proofs that refuse %s: %d" % (done, list(refused) or "none", count))


if __name__ == "__main__":
    main(*sys.argv[1:4])
