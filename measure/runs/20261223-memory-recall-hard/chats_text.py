# card: L-98
"""The transcripts of C:/QAFactory/wt-memory-raw as plain text for both arms: one block per message, tool calls and tool output left out."""
import glob, json, os, sys
RAW, OUT = "C:/QAFactory/wt-memory-raw/", "C:/QAFactory/wt-memory-chats/"


def texts(content):
    if isinstance(content, str):
        return [content]
    return [p.get("text") or "" for p in content or [] if isinstance(p, dict) and p.get("type") in ("text", "input_text", "output_text")]


files = msgs = 0
for path in glob.glob(RAW + "**/*.jsonl", recursive=True):
    out = OUT + os.path.relpath(path, RAW)[:-6] + ".txt"
    os.makedirs(os.path.dirname(out), exist_ok=True)
    files += 1
    with open(path, encoding="utf-8", errors="replace") as f, open(out, "w", encoding="utf-8", newline="\n") as g:
        for n, line in enumerate(f, 1):
            try:
                row = json.loads(line)
            except ValueError:
                continue
            m = row.get("message") if row.get("type") in ("user", "assistant") else row.get("payload")
            if not isinstance(m, dict) or m.get("role") not in ("user", "assistant"):
                continue
            t = "\n".join(x for x in texts(m.get("content")) if x.strip())
            if t.strip():
                msgs += 1
                g.write("### line %d %s %s\n%s\n\n" % (n, str(row.get("timestamp"))[:16], m["role"], t))
print(files, "files", msgs, "messages", file=sys.stderr)
