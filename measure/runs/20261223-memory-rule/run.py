# card: L-97
"""Runs the memory-rule check: run.py <idea> <before|after>; both trees get one prompt, the tree is the only difference. A finished run is kept."""
import json
import os
import re
import shutil
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
TREES = {"before": "C:/QAFactory/forge2-wt/memory-rule-before", "after": "C:/QAFactory/forge2-wt/memory-rule-after"}
OLD, TEXT = "C:/QAFactory/forge-repo", "C:/QAFactory/memory-archive/text"
ALLOW = ["Read", "Grep", "Glob", "Skill"] + ["Bash(%s:*)" % c for c in (
    "git log", "git show", "git grep", "grep", "ls", "head", "tail", "sed -n", "cut", "cat", "wc", "cd", "echo", "sort", "uniq", "python -B forge/tools/memory.py",
    "python -B forge/tools/words.py show", "python -B forge/tools/words.py resolve", "python -B forge/tools/worklist.py list", "PYTHONIOENCODING=utf-8 python -B forge/tools/memory.py")]
PROMPT = """Ты Лид форджа 2, репозиторий: текущая папка. Владелец принесла новую идею. Веди её по .claude/skills/idea-goal/SKILL.md, шаги 1-4, но коротко: скаутов не запускай, мировую практику пропусти, файлов не пиши, вопросов по ходу не задавай.
Верни документ плана ответом, по-русски, не больше 600 слов. Старый фордж: %s (только чтение).

%s

Идея владельца: %s"""


def main():
    idea, arm = sys.argv[1:3]
    tree, out = TREES[arm], os.path.join(HERE, "%s-%s" % (idea, arm))
    with open(os.path.join(HERE, "ideas.json"), encoding="utf-8") as f:
        text = json.load(f)[idea]
    with open(os.path.join(tree, "forge/hooks/session_start.py"), encoding="utf-8") as f:
        where = "\n".join(json.loads('"%s"' % x) for x in re.findall(r'^    "(.*?)"(?:,|\)\))$', f.read().split("WHERE = ", 1)[1].split("\n\n", 1)[0], re.M))
    os.makedirs(out)
    cmd = [shutil.which("claude"), "-p", "--model", "claude-opus-5-6", "--output-format", "stream-json", "--verbose", "--no-session-persistence", "--setting-sources", "local",
           "--strict-mcp-config", "--add-dir", OLD, "--add-dir", TEXT, "--max-budget-usd", "3", "--disallowedTools", "Agent,Write,Edit,NotebookEdit,WebSearch,WebFetch,Workflow,Monitor",
           "--allowedTools", ",".join(ALLOW)]
    env = {k: v for k, v in os.environ.items() if not k.startswith(("CLAUDE", "FORGE"))}
    start = time.time()
    done = subprocess.run(cmd, input=(PROMPT % (OLD, where, text)).encode("utf-8"), cwd=tree, env=env, capture_output=True, timeout=1500)
    with open(os.path.join(out, "stream.jsonl"), "wb") as f:
        f.write(done.stdout)
    events = [json.loads(x) for x in done.stdout.decode("utf-8", "replace").splitlines() if x.startswith("{")]
    result = next((e for e in reversed(events) if e.get("type") == "result"), {})
    calls = [json.dumps(p.get("input"), ensure_ascii=False) for e in events if e.get("type") == "assistant" for p in e["message"].get("content") or [] if p.get("type") == "tool_use"]
    row = {"idea": idea, "arm": arm, "exit": done.returncode, "status": result.get("subtype"), "wall_s": round(time.time() - start), "usd": result.get("total_cost_usd"), "tool_calls": len(calls),
           "memory_find": [c[:300] for c in calls if "memory.py" in c], "denied": len(result.get("permission_denials") or []), "stderr": done.stderr.decode("utf-8", "replace")[-200:]}
    with open(os.path.join(out, "answer.md"), "w", encoding="utf-8") as f:
        f.write(result.get("result") or "")
    with open(os.path.join(out, "row.json"), "w", encoding="utf-8") as f:
        json.dump(row, f, ensure_ascii=False, indent=1)
    print(json.dumps(row, ensure_ascii=False))


if __name__ == "__main__":
    main()
