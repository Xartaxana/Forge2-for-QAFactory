# record: L-681YTF
"""One critic session of another vendor, through the exam's Codex adapter (measure/tools/codex_arm.py), for the measurement
of L-681YTF. Not an exam: no seeded.py, no judge, one session a call.

python -B run_codex_critic.py <tree> <model> <out folder>

<tree> is a clean git folder (the reviewed commit's export plus task.md and input/, committed there) holding CLAUDE.md and
.claude/agents/critic.md: the adapter sends CLAUDE.md, the role file's body and task.md, and gives the session Read, Glob
and Grep over the tree, nothing else. Written into <out folder>: adapter.json (the adapter's one line), review.md (the
answer), price.json (wall seconds, tokens, responses, tool calls, the subscription windows after the run), calls.jsonl
(the adapter's own log of the tool calls: the trail of what was read), stderr.txt. The vendor's session file stays in the
home: its prompt texts never enter git.
"""
import json
import os
import shutil
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
ADAPTER = os.path.normpath(os.path.join(HERE, "..", "..", "tools", "codex_arm.py"))
EXE = "C:/QAFactory/codex-exam/0.179.0/codex.exe"
HOME = "C:/QAFactory/codex-exam-home"
CAP = 2000  # the adapter ends its child at 1800 s; this is the net above it


def main(argv):
    tree, model, out = argv
    os.makedirs(out)
    role = os.path.join(tree, ".claude", "agents", "critic.md")
    start = time.time()
    done = subprocess.run([sys.executable, "-B", ADAPTER, "session", "--exe", EXE, "--home", HOME, "--model", model,
                           "--effort", "medium", "--role-file", role], cwd=tree, stdin=subprocess.DEVNULL,
                          capture_output=True, timeout=CAP)
    wall = round(time.time() - start, 1)
    with open(os.path.join(out, "adapter.json"), "wb") as fh:
        fh.write(done.stdout)
    with open(os.path.join(out, "stderr.txt"), "wb") as fh:
        fh.write(done.stderr)
    price = {"exit": done.returncode, "wall_s": wall, "model_asked": model}
    try:
        doc = json.loads(done.stdout.decode("utf-8"))
    except ValueError:
        doc = {}
    harness = doc.get("harness") or {}
    if "result" in doc:
        with open(os.path.join(out, "review.md"), "w", encoding="utf-8", newline="\n") as fh:
            fh.write(str(doc["result"]).rstrip("\n") + "\n")
        price.update({k: harness.get(k) for k in ("serving", "responses", "calls", "effort", "usage", "limits")})
        price["models_recorded"] = sorted(doc.get("modelUsage") or {})
        price["denials"] = len(doc.get("permission_denials") or [])
        if harness.get("log") and os.path.isfile(harness["log"]):
            shutil.copyfile(harness["log"], os.path.join(out, "calls.jsonl"))
    else:
        price["error"] = doc.get("error")
    with open(os.path.join(out, "price.json"), "w", encoding="utf-8", newline="\n") as fh:
        json.dump(price, fh, indent=1)
        fh.write("\n")
    print(json.dumps(price))
    return done.returncode


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
