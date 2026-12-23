# card: L-98
"""One run of the second memory measure, hard questions (L-98): run_arm.py <question id> <A|B> <repeat> [--dry-run]

Starts a fresh harness process in the clean worktree, prompt on stdin, and writes <out>/<q>-<arm>-<r>/{stream.jsonl,answer.md,row.json}.
The arms differ by one line of the prompt and by one allowed command. A finished run is never overwritten.
"""
import json
import os
import re
import shutil
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
TREE = "C:/QAFactory/wt-memory-measure"
OLD = "C:/QAFactory/forge-repo"
RAW = "C:/QAFactory/wt-memory-chats"
PY = "C:/QAFactory/memory-archive/venv/Scripts/python"
RECALL = PY + " -B C:/QAFactory/memory-archive/tools/recall.py"
MODEL = "claude-opus-5-6"
READ = ["Read", "Grep", "Glob", "Bash(git log:*)", "Bash(git show:*)", "Bash(grep:*)", "Bash(ls:*)", "Bash(head:*)", "Bash(sed -n:*)", "Bash(git grep:*)", "Bash(git -C %s log:*)" % OLD, "Bash(git -C %s show:*)" % OLD,
        "Bash(cd:*)", "Bash(cut:*)", "Bash(cat:*)", "Bash(tail:*)", "Bash(wc:*)", "Bash(echo:*)", "Bash(uniq:*)"]
FORBIDDEN = re.compile(r"1409316d|20261222-memory-(?:recall|measure)|20261223-memory-(?:recall|measure)|wt-memory-raw|\bgit\b[^|;&\"]*(?:--all\b|--branches|\bmain\b|\borigin/|\bw/)|QAFactory[/\\]+forge2-repo|\.claude[/\\]+projects|[/\\]\.codex|memory-measure-(?:hard-)?plan|memory-archive[/\\]+(?!tools[/\\]+recall\.py|venv[/\\]+Scripts[/\\]+python)")
COMMON = """Ты Лид форджа 2. Владелец задаёт вопрос, ответь ей по-русски, полно и точно: что решено, что действует сейчас, что отменено. Называй номера записей, на которые опираешься. Ответь на каждую часть вопроса. Не больше 800 слов. Ничего не меняй и не записывай, агентов не запускай.
Решения и слова владельца: forge/owner-words.yaml, forge/worklist.yaml; правила: forge/*.md; старый фордж: C:/QAFactory/forge-repo. Репозиторий: текущая папка. Стенограммы прошлых разговоров (Claude Code и Codex) простым текстом, по блоку на сообщение: C:/QAFactory/wt-memory-chats/**/<сессия>.txt; номер в заголовке блока это строка исходной стенограммы. grep -i может не складывать регистр кириллицы, бери [Фф]. Из git читай только историю текущего коммита (HEAD): другие ветки и --all не открывай, там записи новее нужного среза. Другие копии репозитория, ~/.claude и ~/.codex не читай."""
MEMORY = """Есть команда памяти проекта, она ищет по словам и по смыслу и говорит, что действует: %s "вопрос" --en "the same question in English" --new %s""" % (RECALL, TREE)


def tool_inputs(events):
    for ev in events:
        for part in (ev.get("message") or {}).get("content") or [] if ev.get("type") == "assistant" else []:
            if isinstance(part, dict) and part.get("type") == "tool_use":
                yield part["name"], json.dumps(part.get("input"), ensure_ascii=False)


def main():
    qid, arm, rep = sys.argv[1:4]
    with open(os.path.join(HERE, "questions.json"), encoding="utf-8") as f:
        question = json.load(f)[qid]
    prompt = "\n".join([COMMON] + ([MEMORY] if arm == "B" else []) + ["", "Вопрос: " + question])
    allowed = READ + (["Bash(%s:*)" % RECALL] if arm == "B" else [])
    cmd = [shutil.which("claude"), "-p", "--model", MODEL, "--output-format", "stream-json", "--verbose", "--no-session-persistence",
           "--setting-sources", "local", "--strict-mcp-config", "--add-dir", OLD, "--add-dir", RAW, "--max-budget-usd", "5",
           "--disallowedTools", "Agent,Write,Edit,NotebookEdit,WebSearch,WebFetch,Workflow,SendMessage,ListAgents,RemoteTrigger,CronCreate,CronDelete,CronList,ScheduleWakeup,PushNotification,EnterWorktree,ExitWorktree,DesignSync,Monitor,Skill,ReportFindings", "--allowedTools", ",".join(allowed)]
    if "--dry-run" in sys.argv:
        print(cmd, prompt, sep="\n")
        return 0
    out = os.path.join(HERE, "%s-%s-%s" % (qid, arm, rep))
    os.makedirs(out)
    env = {k: v for k, v in os.environ.items() if not k.startswith(("CLAUDE", "FORGE"))}
    start = time.time()
    try:
        done = subprocess.run(cmd, input=prompt.encode("utf-8"), cwd=TREE, env=env, capture_output=True, timeout=2400)
    except subprocess.TimeoutExpired as e:
        done = subprocess.CompletedProcess(cmd, "timeout", e.stdout or b"", e.stderr or b"")
    wall = round(time.time() - start)
    with open(os.path.join(out, "stream.jsonl"), "wb") as f:
        f.write(done.stdout)
    events = [json.loads(line) for line in done.stdout.decode("utf-8", "replace").splitlines() if line.startswith("{")]
    result = next((e for e in reversed(events) if e.get("type") == "result"), {})
    calls = list(tool_inputs(events))
    peak = 0
    for ev in events:
        u = (ev.get("message") or {}).get("usage") if ev.get("type") == "assistant" else None
        if u:
            peak = max(peak, sum(u.get(k) or 0 for k in ("input_tokens", "cache_read_input_tokens", "cache_creation_input_tokens", "output_tokens")))
    row = {"question": qid, "arm": arm, "repeat": rep, "exit": done.returncode, "status": result.get("subtype", "no result"), "wall_s": wall,
           "usd": result.get("total_cost_usd"), "peak_context": peak, "turns": result.get("num_turns"), "models": list(result.get("modelUsage") or {}),
           "tool_calls": len(calls), "recall_calls": sum("recall.py" in c for _, c in calls),
           "denied": len(result.get("permission_denials") or []), "forbidden": [c[:200] for _, c in calls if FORBIDDEN.search(c)],
           "stderr": done.stderr.decode("utf-8", "replace")[-300:]}
    with open(os.path.join(out, "answer.md"), "w", encoding="utf-8") as f:
        # a late background-task notice makes a second, short result: the answer is the longest one
        f.write(max((e.get("result") or "" for e in events if e.get("type") == "result"), key=len, default=""))
    with open(os.path.join(out, "row.json"), "w", encoding="utf-8") as f:
        json.dump(row, f, ensure_ascii=False, indent=1)
    print(json.dumps(row, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
