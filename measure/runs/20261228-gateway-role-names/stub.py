# card: L-705ZSB
"""A stand-in upstream on 127.0.0.1: writes the model id of every call, first answers with one Agent call, then with text."""
import json, sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
LOG = sys.argv[2]
class H(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def do_POST(self):
        b = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        names = [t["function"]["name"] for t in b.get("tools") or []]
        text = json.dumps(b["messages"])
        done = any(m["role"] == "tool" for m in b["messages"])
        spawn = [n for n in names if n in ("Agent", "Task")]
        call = bool(spawn) and not done and "GO-SPAWN" in text and "I-AM-WORKER" not in text
        with open(LOG, "a") as f: f.write(json.dumps({"model": b["model"], "worker": "I-AM-WORKER" in text and not done, "spawn": call, "tools": len(names)}) + "\n")
        if call:
            args = json.dumps({"description": "scout: look", "subagent_type": "scout", "prompt": "I-AM-WORKER say ok", "run_in_background": False})
            delta = {"role": "assistant", "tool_calls": [{"index": 0, "id": "call_1", "type": "function", "function": {"name": spawn[0], "arguments": args}}]}; end = "tool_calls"
        else:
            delta, end = {"role": "assistant", "content": "ok"}, "stop"
        self.send_response(200); self.send_header("Content-Type", "text/event-stream"); self.end_headers()
        for c in ({"choices": [{"index": 0, "delta": delta, "finish_reason": None}]}, {"choices": [{"index": 0, "delta": {}, "finish_reason": end}]},
                  {"choices": [], "usage": {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}}):
            self.wfile.write(b"data: " + json.dumps(dict(c, id="x1", object="chat.completion.chunk", model=b["model"])).encode() + b"\n\n")
        self.wfile.write(b"data: [DONE]\n\n")
ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), H).serve_forever()
