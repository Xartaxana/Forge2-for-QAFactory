# card: L-130 (C2)
"""Stand-in for codex.exe: fake_codex.py <scenario> --version | debug models --bundled | exec ... -c k=v ... -

P3's trimmed stream and session file under CODEX_HOME, records in the live order (P5-live.txt: call, usage, output a
request). The tool server of the `-c` words is started and called for `ok`, `count` and `no-server`; else the call log it
would write is written here. A scenario is one deviation. Each exec is written to $FAKE_LOG (argv, env names, prompt). It shows nothing about how Codex behaves.
"""
import json
import os
import subprocess
import sys
import time
import uuid

BEAT = "import sys, time\nwhile True:\n    open(sys.argv[1], 'a').write('.'); time.sleep(0.05)\n"


# The bundled catalog as a program in code mode would give it, with no vendor text.
BUNDLED = {"models": [{"slug": "m-1", "tool_mode": "code_mode_only", "supports_search_tool": True, "apply_patch_tool_type": "freeform",
                       "multi_agent_version": "v2", "experimental_supported_tools": ["x"]}]}
OURS, EXTRA = ["Read", "Glob", "Grep"], ["list_mcp_resources", "list_mcp_resource_templates", "read_mcp_resource"]


def write_log(conf, read):
    path = json.loads(conf["mcp_servers.files.args"])[-1]
    events = [{"event": "start"}, {"event": "listed", "tools": OURS}]
    events += [{"event": "call", "tool": "Read", "input": {"file_path": p}, "denied": p == "../x"} for p in read]
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w") as fh:
        fh.writelines(json.dumps(e) + "\n" for e in events)


def call_server(conf):
    argv = [json.loads(conf["mcp_servers.files.command"]), *json.loads(conf["mcp_servers.files.args"])]
    reads = [("tools/list", {})] + [("tools/call", {"name": "Read", "arguments": {"file_path": p}}) for p in ("task.md", "../x")]
    lines = "".join(json.dumps({"id": n, "method": m, "params": p}) + "\n" for n, (m, p) in enumerate(reads))
    subprocess.run(argv, input=lines.encode("ascii"), capture_output=True, check=True)


def message(role, kinds, **more):
    meta = {"content_item_kinds": kinds}
    return ("response_item", {"type": "message", "role": role, "internal_chat_message_metadata_passthrough": meta, **more})


def tools_sent(s, *spaces):
    spaces = spaces or ([("functions", ["exec", "wait"])] if s == "code-mode" else [("functions", EXTRA), ("mcp__files", OURS)])
    tools = [{"type": "namespace", "name": n, "tools": [{"name": t} for t in names]} for n, names in spaces]
    return ("response_item", {"type": "additional_tools", "role": "developer", "tools": tools})


def late(s, rows, call, model):
    """The two-record session in the live order (late-tools spec part 5); `s` names its one deviation."""
    first, last = [("functions", EXTRA)], [("mcp__files", OURS + ["Write"] * (s == "late-tool"))]
    if s == "late-order":
        first, last = last, first
    second = tools_sent(s, *last)
    note = message("developer", ["tools.incremental_update"] + ["x"] * (s == "late-kinds"), content="stand-in: tools added")
    added = [message("assistant", ["unknown"]), ("response_item", {"type": "function_call", "name": "list_mcp_resources"}),
             ("token_usage_record", {"model": model, "response_id": "r0"}), ("response_item", {"type": "function_call_output"}),
             *[note] * (s not in ("late-bare", "late-tool", "late-order")),
             *[message("user", ["user.text"])] * (s == "late-user"), second]
    rows[3], at = tools_sent(s, *first), rows.index(call) + 3 * (s == "late-early")  # early: a call, its usage and output first
    rows[at:at] = added
    return [r for r in rows if s != "late-unused" or r != call] + [second] * (s == "late-third")


def limit_record(s):
    passed = s in ("stale", "stale-other")
    full = passed or s in ("limit", "full-window")
    window = {"used_percent": 100 if full else 3, "resets_at": int(time.time()) + (-3600 if passed else 3600)}
    limits = {"primary": window, "rate_limit_reached_type": "primary" if passed or s in ("limit", "reached") else None}
    if s == "stale-other":
        limits["secondary"] = {"used_percent": 3, "resets_at": int(time.time()) + 3600}
    return ("event_msg", {"type": "token_count", "rate_limits": limits})


def records(s, thread, model):
    used = "other-model" if s == "other" else model
    usage = [("token_usage_record", {"model": "other-model" if s == "two" and n == 3 else used, "response_id": "r%d" % n})
             for n in (1, 2, 3)]
    call = ("response_item", {"type": "function_call", "namespace": "mcp__files", "name": "Read"})
    output = ("response_item", {"type": "function_call_output"})
    count = limit_record(s)
    developer = ["permissions.instructions"] + ["tools.deferred_namespaces"] * (s == "deferred")
    answer = ["model.base_instructions"] if s == "assistant-kind" else ["unknown"]
    rows = [("session_meta", {"id": thread, "session_id": thread}),
            message("developer", ["model.base_instructions"]), message("developer", developer), tools_sent(s),
            message("user", ["environments.environment_context"]),
            message("user", ["user.text"] + ["agents_md.instructions"] * (s == "kind")),
            ("turn_context", {"effort": "high" if s == "effort" else "medium"}),
            call, usage[0], output, count, call, usage[1], output, count,
            message("assistant", answer, phase="final_answer"), usage[2], count]
    drop = {"no-last-usage": usage[2], "no-group-usage": usage[0], "count": call, "no-sent": tools_sent(s)}.get(s)
    if drop:
        rows.remove(drop)
    if s.startswith("late"):
        rows = late(s, rows, call, model)
    if s == "functions":
        rows[3] = tools_sent(s, ("functions", EXTRA))
    rows[3:3] = [message("developer", ["tools.incremental_update"])] * (s == "full-message")
    rows += [message("developer", ["tools.incremental_update"])] * (s == "end-message")
    if s == "no-kinds":
        del rows[1][1]["internal_chat_message_metadata_passthrough"]
    extra = {"type": ("response_item", {"type": "custom_tool_call"}),
             "foreign": ("response_item", {"type": "function_call", "namespace": "functions", "name": "exec"})}.get(s)
    return rows + [extra] * bool(extra)


def write_session(s, thread, model):
    for day in ("25", "26") if s == "doubled" else ("25",):
        folder = os.path.join(os.environ["CODEX_HOME"], "sessions", "2026", "12", day)
        os.makedirs(folder, exist_ok=True)
        threads = [(thread, records(s, thread, model))]
        if s == "subagent":
            threads.append((str(uuid.uuid4()), [("session_meta", {"session_id": thread})]))
        if s == "broken-new":
            with open(os.path.join(folder, "rollout-%020d-%s.jsonl" % (time.time_ns(), uuid.uuid4())), "w") as fh:
                fh.write('{"type": "session_meta", "payl')
        for name, rows in threads:
            with open(os.path.join(folder, "rollout-%020d-%s.jsonl" % (time.time_ns(), name)), "w") as fh:
                fh.writelines(json.dumps({"type": kind, "payload": p}) + "\n" for kind, p in rows)


def stream(s, thread, model):
    def item(kind, **more):
        return {"type": "item.completed", "item": {"type": kind, **more}}

    notices = {"reroute": "model rerouted: %s -> other-model (HighRiskCyberActivity)" % model,
               "bad-reroute": "model rerouted: %s ->" % model, "error-item": "stream lost"}
    lines = [{"type": "thread.started", "thread_id": thread}, {"type": "turn.started"}]
    lines += [item("error", message=notices[s])] if s in notices else []
    lines += [item("mcp_tool_call"), item("agent_message", text=" " if s == "blank" else "OK", phase="final_answer")]
    end = {"type": "turn.failed"} if s == "failed" else {"type": "turn.completed", "usage": {"input_tokens": 1}}
    lines += [] if s in ("limit", "reached", "full-window", "stale", "stale-other", "silent") else [end]
    text = "".join(json.dumps(x) + "\n" for x in lines)
    return "" if s == "empty" else text + "not json\n" * (s == "garbage")


def main(s, args):
    ran = os.environ["FAKE_LOG"] + ".ran"
    if args == ["--version"]:
        print("codex-cli 9.9.9" if s == "version" or s == "version-after" and os.path.exists(ran) else "codex-cli 0.179.0")
        return 0
    if args == ["debug", "models", "--bundled"]:
        if os.listdir(os.environ["CODEX_HOME"]):  # only a fresh empty home is answered
            return 1
        print(json.dumps({"models": []} if s == "catalog" else BUNDLED))
        return 0
    conf = dict(args[i + 1].split("=", 1) for i, a in enumerate(args) if a == "-c")
    model = args[args.index("-m") + 1]
    with open(os.environ["FAKE_LOG"], "a") as fh:
        fh.write(json.dumps({"argv": args, "env": sorted(os.environ), "prompt": sys.stdin.buffer.read().decode("utf-8")}) + "\n")
    open(ran, "w").close()
    if s == "hang":
        subprocess.Popen([sys.executable, "-c", BEAT, os.environ["FAKE_LOG"] + ".beat"])
        time.sleep(30)
    if s == "dirty":
        open("new.txt", "w").close()
    if s == "no-server":
        open(json.loads(conf["mcp_servers.files.args"])[-1], "w").close()
    elif s in ("ok", "count"):
        call_server(conf)
    else:
        write_log(conf, () if s == "late-unused" else ("task.md", "../x"))
    thread = str(uuid.uuid4())
    if s not in ("no-session", "silent"):
        write_session(s, thread, model)
    sys.stdout.write(stream(s, thread, model))
    return 1 if s in ("exit1", "limit", "reached", "full-window", "stale", "stale-other", "silent") else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1], sys.argv[2:]))
