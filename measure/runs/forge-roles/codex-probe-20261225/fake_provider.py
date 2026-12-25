# card: L-130 (C0a)
"""Probe stand-in for the model service, and a stub MCP server; measures, proves nothing about the real service.

fake_provider.py serve <port> <capture_dir>   Responses-API SSE on 127.0.0.1. The URL names the session:
      /<mode>/v1/responses, mode = a | b | c | d | t (see reply()). Each request goes to <capture_dir> as
      <mode>-<n>.json (method, path, header NAMES, body); header values are never read into it.
fake_provider.py mcp <log>                    MCP over stdio with Read, Glob, Grep declared read-only; each
      message received is appended to <log>.
"""
import itertools
import json
import os
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

# mode -> (model in the opening event, in the output item, in the closing event, openai-model header)
NAMES = {
    "a": ("probe-served-1", "probe-served-1", "probe-served-1", None),
    "b": (None, None, None, None),
    "c": ("probe-open-1", None, "probe-close-1", None),
    "d": ("probe-served-1", "probe-served-1", "probe-served-1", "probe-header-1"),
    "t": ("probe-served-1", "probe-served-1", "probe-served-1", None),
}
# mode t: what the stand-in model asks for, turn by turn; set from the environment so one server serves any form
CALLS = os.environ.get("PROBE_CALLS", "[]")
COUNT = itertools.count(1)


def named(obj, model):
    return dict(obj, model=model) if model else obj


def reply(mode, body, rid):
    """The events of one response: a message, or in mode t the next scripted call."""
    opened, inner, closed, _ = NAMES[mode]
    done = sum(1 for i in body.get("input", []) if str(i.get("type", "")).endswith("call_output"))
    calls = json.loads(CALLS) if mode == "t" else []
    if done < len(calls):
        item = named(dict(calls[done], id="fc_%s" % rid, call_id="call_%s" % rid, status="completed"), inner)
    else:
        text = named({"type": "output_text", "text": "OK", "annotations": []}, inner)
        item = named({"type": "message", "id": "msg_%s" % rid, "role": "assistant", "status": "completed",
                      "phase": "final_answer", "content": [text]}, inner)
    base = {"id": "resp_%s" % rid, "object": "response", "created_at": 1800000000}
    usage = {"input_tokens": 10, "input_tokens_details": {"cached_tokens": 0}, "output_tokens": 2,
             "output_tokens_details": {"reasoning_tokens": 0}, "total_tokens": 12}
    return [
        {"type": "response.created", "response": named(dict(base, status="in_progress", output=[]), opened)},
        {"type": "response.output_item.added", "output_index": 0, "item": dict(item, status="in_progress")},
        {"type": "response.output_item.done", "output_index": 0, "item": item},
        {"type": "response.completed",
         "response": named(dict(base, status="completed", output=[item], usage=usage), closed)},
    ]


class Handler(BaseHTTPRequestHandler):
    capture = "."

    def log_message(self, *args):
        pass

    def keep(self, mode, body):
        n = next(COUNT)
        record = {"n": n, "method": self.command, "path": self.path,
                  "header_names": sorted(k.lower() for k in self.headers.keys()), "body": body}
        with open(os.path.join(self.capture, "%s-%03d.json" % (mode, n)), "w", encoding="utf-8") as out:
            json.dump(record, out, indent=1)
        return n

    def do_GET(self):
        self.keep(self.path.split("/")[1] or "root", None)
        self.send_error(404)

    def do_POST(self):
        mode = self.path.split("/")[1]
        raw = self.rfile.read(int(self.headers.get("content-length", 0)))
        try:
            body = json.loads(raw)
        except ValueError:
            body = {"unreadable_bytes": len(raw)}
        n = self.keep(mode, body)
        if mode not in NAMES or not self.path.endswith("/responses") or "input" not in body:
            self.send_error(404)
            return
        events = reply(mode, body, "%s%03d" % (mode, n))
        self.send_response(200)
        self.send_header("content-type", "text/event-stream")
        if NAMES[mode][3]:
            self.send_header("openai-model", NAMES[mode][3])
        self.send_header("connection", "close")
        self.end_headers()
        sent = "".join("event: %s\ndata: %s\n\n" % (e["type"], json.dumps(e)) for e in events)
        self.wfile.write(sent.encode("utf-8"))
        with open(os.path.join(self.capture, "%s-%03d.sse" % (mode, n)), "w", encoding="utf-8") as out:
            out.write(sent)


def mcp(log):
    tool = lambda name, arg: {"name": name, "description": "probe stub " + name,
                              "inputSchema": {"type": "object", "properties": {arg: {"type": "string"}},
                                              "required": [arg]},
                              "annotations": {"readOnlyHint": True}}
    tools = [tool("Read", "file_path"), tool("Glob", "pattern"), tool("Grep", "pattern")]
    for line in sys.stdin.buffer:
        with open(log, "ab") as out:
            out.write(line)
        msg = json.loads(line)
        if "id" not in msg:
            continue
        method = msg.get("method")
        if method == "initialize":
            result = {"protocolVersion": msg["params"]["protocolVersion"], "capabilities": {"tools": {}},
                      "serverInfo": {"name": "stub", "version": "0"}}
        elif method == "tools/list":
            result = {"tools": tools}
        elif method == "tools/call":
            result = {"content": [{"type": "text", "text": "STUB-CALLED " + msg["params"]["name"]}]}
        else:
            result = {}
        sys.stdout.write(json.dumps({"jsonrpc": "2.0", "id": msg["id"], "result": result}) + "\n")
        sys.stdout.flush()


if __name__ == "__main__":
    if sys.argv[1] == "mcp":
        mcp(sys.argv[2])
    else:
        Handler.capture = sys.argv[3]
        ThreadingHTTPServer(("127.0.0.1", int(sys.argv[2])), Handler).serve_forever()
