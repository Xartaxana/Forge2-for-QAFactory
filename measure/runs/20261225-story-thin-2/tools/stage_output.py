# card: A27
# The repeated thin pass, operator script (run from the repository root): what a stage's model output is spent on.
# Per subagent conversation: characters the model wrote, by where they went (tool inputs by tool, plain text, thinking).
import collections
import importlib
import json
import re
import sys

sys.path.insert(0, "measure/tools")
sys.path.insert(0, "measure/mybooks/seeded")
arm = importlib.import_module("arm")
sc = importlib.import_module("stage_cost")


def label(name, inp):
    if name != "Bash":
        return name.replace("mcp__playwright__", "pw:")
    cmd = str(inp.get("command", ""))
    found = re.findall(r"(?:\$\{?F\}?|factory(?:\.exe)?)[\"']?\s+(record|free|exit|bugs)\s+([a-z_]+)", cmd)
    if found:
        return "factory %s %s" % found[0]
    return "shell"


for run in sys.argv[1:]:
    work = arm.prepared_record("C:/QAFactory/mybooks-runs/%s/free+factory" % run)["work"]
    print("=====", run)
    for path in arm.transcripts(work):
        if "subagents" not in path.parts:
            continue
        stage = "+".join(sorted(set(sc.BRIEF.findall(sc.user_text(path).replace("\\", "/"))))) or "?"
        sizes, calls = collections.Counter(), collections.Counter()
        for line in path.read_text(encoding="utf-8", errors="replace").split("\n"):
            message = (arm.doc_of(line) or {}).get("message")
            if not isinstance(message, dict) or message.get("role") != "assistant":
                continue
            for block in message.get("content") if isinstance(message.get("content"), list) else []:
                if not isinstance(block, dict):
                    continue
                if block.get("type") == "tool_use":
                    name = label(block.get("name", "?"), block.get("input") or {})
                    sizes[name] += len(json.dumps(block.get("input"), ensure_ascii=False))
                    calls[name] += 1
                elif block.get("type") == "text":
                    sizes["(text)"] += len(block.get("text", ""))
                elif block.get("type") == "thinking":
                    sizes["(thinking)"] += len(block.get("thinking", ""))
        total = sum(sizes.values())
        print("%-8s wrote %4dK chars: %s" % (stage, total // 1000, ", ".join("%s %dK in %d" % (k, v // 1000, calls[k]) for k, v in sizes.most_common(9))))
