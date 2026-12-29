# card: C0-4 (the chat gateway behind the launcher, draft t-9249)
"""A stdlib gateway on 127.0.0.1: Claude Code's Messages calls become Chat Completions calls to
another model's API and back. It holds one key per upstream (read once from the environment, never
from an option), forwards no incoming header, and refuses a reply served by another model id.
Commands: serve, ready, stop (draft t-9249 section 3)."""
import argparse
import collections
import hashlib
import http.client
import json
import os
import re
import socket
import sys
import threading
import time
import urllib.error
import urllib.request
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import unquote, urlsplit

MAX_BODY = 32 * 1024 * 1024
TOTAL_CAP = 3000  # seconds one streamed upstream reply may take; --timeout bounds each read
RETRY_WAITS = (5, 20, 60)  # seconds before each repeat of a call the upstream cut or refused as busy
RETRY_ON = {429, 502, 503, 504, 529}
BEAT = 15  # seconds of silence before the client gets an event (Claude Code dropped a silent call near 316 s, L-133)
KEY_OK = re.compile(r"[A-Za-z0-9._+/=-]{16,256}")  # +, / and = are not escaped by json.dumps (F20)
ID_OK = re.compile(r"[A-Za-z0-9_-]{1,64}")
IMAGE_MARK = "[image omitted by the gateway]"
KEPT = {"model", "max_tokens", "system", "messages", "tools", "tool_choice", "stop_sequences", "stream"}
STOP_REASONS = {"stop": "end_turn", "length": "max_tokens", "content_filter": "refusal"}
ERR_TYPES = {400: "invalid_request_error", 401: "authentication_error", 403: "permission_error",
             404: "not_found_error", 413: "request_too_large", 429: "rate_limit_error",
             503: "overloaded_error", 529: "overloaded_error"}
Service = collections.namedtuple("Service", "upstream key")


class Fail(Exception):
    """An error reply: status, Anthropic error type, message."""

    def __init__(self, status, etype, message, latch=False):
        super().__init__(message)
        self.status, self.etype, self.message, self.latch = status, etype, message, latch


def scrub(text, keys):
    """The one key scrub; keys is a tuple, longest first, since one key may be a part of another. The key charset is [A-Za-z0-9._+/=-] (key_refusal), so its JSON-escaped form equals the raw
    form at every depth and the raw form is the only one to replace (F12, t-9259). A caller scrubs the whole text
    first and cuts after: a cut key is no longer found (F1, t-9258; F11, t-9259)."""
    for key in keys:
        text = text.replace(key, "<key>")
    return text


def bad(message):
    return Fail(400, "invalid_request_error", message)


def is_local(url):
    """The one local-URL test. A backslash or an @ makes Python and Node read different hosts (R1)."""
    if "\\" in url or "@" in url:
        return False
    try:
        return urlsplit(url).hostname == "127.0.0.1"
    except ValueError:
        return False


def own_sha():
    with open(__file__, "rb") as f:
        return hashlib.sha256(f.read()).hexdigest()


def hash_id(text):
    return "toolu_" + hashlib.sha256(text.encode("utf-8")).hexdigest()[:24]


def map_id(raw, fallback):
    """The one id rule, both directions: a usable id stays, anything else becomes toolu_<24 hex>."""
    if isinstance(raw, str) and ID_OK.fullmatch(raw):
        return raw
    return hash_id(raw if isinstance(raw, str) and raw else fallback)


# ---- request: Messages -> Chat Completions ----

def blocks_of(content):
    if not isinstance(content, list) or not all(isinstance(b, dict) for b in content):
        raise bad("content must be a string or a list of blocks")
    return content


def join_text(content, st):
    """Text of a system or tool_result value: a str, or text blocks (media become a marker; st None = system, 400)."""
    if isinstance(content, str):
        return content
    texts = []
    for b in blocks_of(content):
        if b.get("type") == "text":
            texts.append(str(b.get("text", "")))
        elif b.get("type") in ("image", "document") and st is not None:
            st["images"] += 1
            texts.append(IMAGE_MARK)
        else:
            raise bad("unsupported block %s" % b.get("type"))
    # Blank-line join: the same separator the system and user joins use (3.3 leaves tool_result open, F7).
    return "\n\n".join(texts)


def tool_msg(b, st):
    text = join_text(b.get("content", ""), st)
    if b.get("is_error"):
        text = "[tool error] " + text
    return {"role": "tool", "tool_call_id": map_id(b.get("tool_use_id"), "tool_result"), "content": text}


def user_msgs(content, st):
    if isinstance(content, str):
        return [{"role": "user", "content": content}]
    tools, texts = [], []
    for b in blocks_of(content):
        kind = b.get("type")
        if kind == "tool_result":
            tools.append(tool_msg(b, st))
        elif kind == "text":
            texts.append(str(b.get("text", "")))
        elif kind in ("image", "document"):
            st["images"] += 1
            texts.append(IMAGE_MARK)
        else:
            raise bad("unsupported block %s" % kind)
    return tools + ([{"role": "user", "content": "\n\n".join(texts)}] if texts else [])


def assistant_msgs(content, kept=None, session=None):
    if isinstance(content, str):
        return [{"role": "assistant", "content": content}] if content else []
    texts, calls = [], []
    for b in blocks_of(content):
        kind = b.get("type")
        if kind == "text":
            texts.append(str(b.get("text", "")))
        elif kind == "tool_use":
            calls.append({"id": map_id(b.get("id"), "tool_use"), "type": "function",
                          "function": {"name": b.get("name"), "arguments": json.dumps(b.get("input", {}))}})
        elif kind not in ("thinking", "redacted_thinking"):
            raise bad("unsupported block %s" % kind)
    msg = {"role": "assistant", "content": "\n\n".join(texts) or None}
    if calls:
        msg["tool_calls"] = calls
        reasoning = (kept or {}).get((session, tuple(c["id"] for c in calls)))
        if reasoning:  # the provider asks for it back unchanged; Claude Code cannot carry it, so the gateway keeps it
            msg["reasoning"] = reasoning
    return [msg] if (msg["content"] or calls) else []


def convert_messages(body, st):
    out = []
    if body.get("system"):
        out.append({"role": "system", "content": join_text(body["system"], None)})
    if not isinstance(body.get("messages"), list):
        raise bad("messages must be a list")
    for m in body["messages"]:
        role = m.get("role") if isinstance(m, dict) else None
        if role == "user":
            out += user_msgs(m.get("content"), st)
        elif role == "assistant":
            out += assistant_msgs(m.get("content"), st.get("kept"), st.get("session"))
        elif role == "system":  # L1 canary: Claude Code 2.1.328 sends one here; in place, order matters (t-9285)
            out.append({"role": "system", "content": join_text(m.get("content"), None)})
        else:
            raise bad("unsupported role %s" % role)
    return out


def convert_tools(tools):
    out = []
    if not isinstance(tools, list):
        raise bad("tools must be a list")
    for t in tools:
        if not isinstance(t, dict) or "input_schema" not in t:
            raise bad("tool without input_schema")
        out.append({"type": "function", "function": {"name": t.get("name"), "description": t.get("description", ""),
                                                      "parameters": t["input_schema"]}})
    return out


def convert_choice(choice, chat):
    kind = choice.get("type") if isinstance(choice, dict) else None
    named = {"type": "function", "function": {"name": choice.get("name")}} if kind == "tool" else None
    mapped = {"auto": "auto", "any": "required", "none": "none"}.get(kind, named)
    if mapped is None:
        raise bad("unsupported tool_choice")
    chat["tool_choice"] = mapped
    if choice.get("disable_parallel_tool_use") is True:
        chat["parallel_tool_calls"] = False


def convert_request(body, kept=None, session=None):
    """-> (chat body, dropped key names, images dropped). Never copies temperature or top_p."""
    if not isinstance(body.get("model"), str) or not body["model"]:
        raise bad("model is required")
    st = {"images": 0, "kept": kept, "session": session}
    chat = {"model": body["model"], "messages": convert_messages(body, st), "stream": True,
            "stream_options": {"include_usage": True}}  # some servers send a stream's usage only on request (F6)
    if "max_tokens" in body:
        chat["max_tokens"] = body["max_tokens"]
    if body.get("stop_sequences"):
        chat["stop"] = body["stop_sequences"]
    if body.get("tools"):
        chat["tools"] = convert_tools(body["tools"])
    if body.get("tool_choice"):
        convert_choice(body["tool_choice"], chat)
    return chat, sorted(k for k in body if k not in KEPT), st["images"]


# ---- response: Chat Completions -> Messages ----

def text_of(content):
    if isinstance(content, str):
        return content
    if isinstance(content, list):  # empty join: the parts are pieces of one text, not paragraphs (F7)
        return "".join(p.get("text", "") for p in content if isinstance(p, dict) and isinstance(p.get("text"), str))
    return ""


def tool_block(call, i, rid):
    fn = call.get("function") if isinstance(call, dict) else None
    args = fn.get("arguments") if isinstance(fn, dict) else None
    try:
        parsed = {} if args == "" else json.loads(args)
    except (TypeError, ValueError):
        parsed = None
    if not isinstance(parsed, dict):
        raise Fail(502, "api_error", "upstream tool arguments are not a JSON object")
    return {"type": "tool_use", "id": map_id(call.get("id"), "%s:%d" % (rid, i)),
            "name": fn.get("name"), "input": parsed}


def usage_of(resp):
    u = resp.get("usage") if isinstance(resp.get("usage"), dict) else {}
    ints = [u.get("prompt_tokens"), u.get("completion_tokens")]
    if not all(type(n) is int and n >= 0 for n in ints):
        raise Fail(502, "api_error", "upstream usage missing")
    details = u.get("prompt_tokens_details")
    cached = details.get("cached_tokens") if isinstance(details, dict) else None
    out = {"input_tokens": ints[0], "output_tokens": ints[1]}
    if type(cached) is int and cached >= 0:
        out["input_tokens"] = max(0, ints[0] - cached)
        out["cache_read_input_tokens"] = cached
    cdetails = u.get("completion_tokens_details")
    reasoning = cdetails.get("reasoning_tokens") if isinstance(cdetails, dict) else None
    seen = {"prompt": ints[0], "completion": ints[1], "reasoning": reasoning, "cached": cached}
    return out, {k: v for k, v in seen.items() if v is not None}


def convert_response(resp, requested, raw=b""):
    """-> (Messages message, log fields). Raises Fail for every reply the gateway refuses to vouch for."""
    if not isinstance(resp, dict) or not isinstance(resp.get("choices"), list) or not resp["choices"] \
            or not isinstance(resp["choices"][0], dict) or not isinstance(resp["choices"][0].get("message"), dict):
        raise Fail(502, "api_error", "upstream reply has no choices[0].message")
    served = resp.get("model")
    if not isinstance(served, str) or served != requested:
        raise Fail(502, "api_error", "served model %s is not the requested %s" % (served or "(absent)", requested),
                   latch=True)
    usage, seen = usage_of(resp)
    msg = resp["choices"][0]["message"]
    # No upstream id: derive from the raw bytes, so two id-less turns never share a message or tool id (F5).
    rid = str(resp.get("id") or "") or "r" + hashlib.sha256(raw).hexdigest()[:24]
    content = []
    if text_of(msg.get("content")):
        content.append({"type": "text", "text": text_of(msg.get("content"))})
    calls = msg.get("tool_calls")
    if calls is not None and not isinstance(calls, list):
        raise Fail(502, "api_error", "upstream tool_calls is not a list")
    content += [tool_block(c, i, rid) for i, c in enumerate(calls or [])]
    finish = resp["choices"][0].get("finish_reason")
    if any(b["type"] == "tool_use" for b in content):
        reason = "tool_use"
    elif isinstance(finish, str) and finish in STOP_REASONS:
        reason = STOP_REASONS[finish]
    else:
        raise Fail(502, "api_error", "upstream finish_reason %s not mapped" % finish)
    message = {"id": "msg_" + map_id(rid, rid + ":msg"), "type": "message", "role": "assistant", "model": served,
               "content": content, "stop_reason": reason, "stop_sequence": None, "usage": usage}
    return message, {"finish": finish, "usage": seen}


def frame(events):
    return "".join("event: %s\ndata: %s\n\n" % (n, json.dumps(d)) for n, d in events).encode("utf-8")


def start_event(message):
    head = dict(message, content=[], stop_reason=None, usage=dict(message["usage"], output_tokens=0))
    return ("message_start", {"type": "message_start", "message": head})


def sse_bytes(message, opened=False):
    """One message as the Anthropic event stream; json.dumps escapes newlines, so text cannot forge an event.
    opened: message_start and block 0 (the heartbeat's thinking block) are already sent."""
    events = [] if opened else [start_event(message)]
    for i, b in enumerate(message["content"], 1 if opened else 0):
        if b["type"] == "text":
            start, delta = {"type": "text", "text": ""}, {"type": "text_delta", "text": b["text"]}
        else:
            start = {"type": "tool_use", "id": b["id"], "name": b["name"], "input": {}}
            delta = {"type": "input_json_delta", "partial_json": json.dumps(b["input"])}
        events += [("content_block_start", {"type": "content_block_start", "index": i, "content_block": start}),
                   ("content_block_delta", {"type": "content_block_delta", "index": i, "delta": delta}),
                   ("content_block_stop", {"type": "content_block_stop", "index": i})]
    events += [("message_delta", {"type": "message_delta", "usage": message["usage"],
                                  "delta": {"stop_reason": message["stop_reason"], "stop_sequence": None}}),
               ("message_stop", {"type": "message_stop"})]
    return frame(events)


# ---- upstream ----

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        return None


def opener(url, direct=False):
    proxy = urllib.request.ProxyHandler({}) if direct or is_local(url) else urllib.request.ProxyHandler()
    return urllib.request.build_opener(proxy, NoRedirect)


def http_error(e, keys):
    status = e.code
    if 300 <= status < 400:
        return Fail(502, "api_error", "upstream redirect refused")
    # Read far past the cut and scrub first: a key straddling a short read leaked a prefix (F11, t-9259).
    body = scrub(e.read(65536).decode("utf-8", "replace"), keys)[:500]
    etype = ERR_TYPES.get(status, "api_error" if status >= 500 else "invalid_request_error")
    return Fail(status, etype, "upstream %d: %s" % (status, body))


def malformed(e):
    return Fail(502, "api_error", "upstream reply malformed (%s)" % type(e).__name__)


def add_call(calls, part):
    fn = part.get("function") or {}
    c = calls.setdefault(part.get("index", 0), {"id": None, "type": "function", "function": {"name": None, "arguments": ""}})
    c["id"] = part.get("id") or c["id"]
    c["function"]["name"] = fn.get("name") or c["function"]["name"]
    c["function"]["arguments"] += fn.get("arguments") or ""


def stream_error(err, keys):
    """The upstream's own words go into the 502, scrubbed first and cut after (F6)."""
    said = err.get("message") if isinstance(err, dict) else err
    said = said if isinstance(said, str) else json.dumps(err)
    return Fail(502, "api_error", "upstream error inside the stream: %s" % scrub(said, keys)[:500])


def add_choice(choice, calls, c):
    """One streamed piece of the reply joined to what came before it."""
    msg, delta = choice["message"], c.get("delta") or {}
    msg["content"] += text_of(delta.get("content"))
    if delta.get("reasoning"):
        msg["reasoning"] = msg.get("reasoning", "") + delta["reasoning"]
    for part in delta.get("tool_calls") or []:
        add_call(calls, part)
    choice["finish_reason"] = c.get("finish_reason") or choice["finish_reason"]


def read_stream(r, deadline, keys, requested):
    """The chunks of one streamed reply -> the same dict a non-streamed reply has. No [DONE] = a cut reply = 502."""
    out, msg, calls, done = {}, {"role": "assistant", "content": ""}, {}, False
    choice = {"message": msg, "finish_reason": None}
    for line in r:
        if time.monotonic() > deadline:  # named here: the read timeout's message would give --timeout (F5)
            raise Fail(504, "api_error", "upstream timeout after %s s" % TOTAL_CAP)
        if not line.startswith(b"data:"):
            continue
        data = line[5:].strip()
        if data == b"[DONE]":
            done = True
            break
        chunk = json.loads(data)
        if not isinstance(chunk, dict):
            raise Fail(502, "api_error", "upstream error inside the stream")
        if chunk.get("error"):
            raise stream_error(chunk["error"], keys)
        out.update({k: chunk[k] for k in ("id", "usage") if chunk.get(k)})
        if chunk.get("model") and out.get("model", requested) == requested:  # a wrong id stays: convert_response refuses it
            out["model"] = chunk["model"]
        for c in chunk.get("choices") or []:
            add_choice(choice, calls, c)
    if not done:
        raise Fail(502, "api_error", "upstream stream ended before [DONE]")
    if calls:
        msg["tool_calls"] = [calls[i] for i in sorted(calls)]
    return dict(out, choices=[choice])


def call_retrying(srv, chat, retried, gone):
    """call_upstream, repeated after RETRY_WAITS on a cut or busy upstream; each failure goes into `retried`.
    No repeat after `gone`: the client's handler ended, so nobody would read the reply (F4)."""
    for wait in RETRY_WAITS + (None,):
        try:
            return call_upstream(srv, chat)
        except Fail as f:
            if wait is None or f.status not in RETRY_ON or not srv.retry or gone.is_set():
                raise
            retried.append("%d %s" % (f.status, scrub(f.message, srv.keys)[:120]))
            if gone.wait(wait):
                raise


def call_upstream(srv, chat):
    """One call. Whatever else reading or joining the reply raises is a named 502, retried like any other (F1)."""
    try:
        return fetch_reply(srv, chat)
    except Fail:
        raise
    except Exception as e:
        raise malformed(e)


def fetch_reply(srv, chat):
    name, model = srv.route(chat["model"])
    service = srv.services[name]
    req = urllib.request.Request(
        service.upstream.rstrip("/") + "/chat/completions", data=scrub(json.dumps(dict(chat, model=model)), srv.keys).encode("utf-8"),
        method="POST", headers={"Content-Type": "application/json", "Accept": "application/json",
                                "Authorization": "Bearer " + service.key, "User-Agent": "chat-gateway/1"})
    try:
        with opener(service.upstream).open(req, timeout=srv.timeout) as r:
            if (r.headers.get("Content-Type") or "").startswith("text/event-stream"):
                resp = read_stream(r, time.monotonic() + TOTAL_CAP, srv.keys, model)
                return resp, json.dumps(resp).encode("utf-8")
            raw = r.read()
    except urllib.error.HTTPError as e:
        raise http_error(e, srv.keys)
    except (socket.timeout, TimeoutError):
        raise Fail(504, "api_error", "upstream timeout after %s s" % srv.timeout)
    except urllib.error.URLError as e:
        if isinstance(e.reason, (socket.timeout, TimeoutError)):
            raise Fail(504, "api_error", "upstream timeout after %s s" % srv.timeout)
        raise Fail(502, "api_error", "upstream unreachable (%s)" % type(e.reason).__name__)
    except (OSError, http.client.HTTPException) as e:
        raise Fail(502, "api_error", "upstream unreachable (%s)" % type(e).__name__)
    except ValueError:
        raise Fail(502, "api_error", "upstream chunk is not JSON")
    try:
        return json.loads(raw), raw
    except ValueError:
        raise Fail(502, "api_error", "upstream reply is not JSON")


# ---- server ----

class Log:
    def __init__(self, path, keys):
        self.f, self.keys, self.lock = open(path, "a", encoding="utf-8"), keys, threading.Lock()

    def write(self, rec):
        line = scrub(json.dumps(rec), self.keys)
        with self.lock:
            self.f.write(line + "\n")
            self.f.flush()


class GatewayServer(ThreadingHTTPServer):
    daemon_threads = True
    allow_reuse_address = os.name != "nt"  # on Windows the option lets a second server take a live port

    def route(self, asked):
        """-> (service name, the id to ask that service for); the one service of --upstream has no name."""
        if not isinstance(asked, str) or not asked:
            raise bad("model is required")
        if None in self.services:
            return None, asked
        name, _, model = asked.partition("/")
        if name not in self.services or not model:
            raise Fail(404, "not_found_error", "no service for the model id %s: an id is <service>/<model id>, the services "
                       "here: %s; door: in_use is api in forge/project/models.json, then models.py apply, then a new session"
                       % (asked, ", ".join(self.services)))
        return name, model

    def serve_forever(self, *args, **kwargs):
        threading.Thread(target=self.watch_idle, daemon=True).start()
        super().serve_forever(*args, **kwargs)

    def watch_idle(self):
        # Why: a forgotten gateway would sit on the machine; idle-exit is its cap.
        while not self.stopping.wait(0.2):
            if not self.busy and time.monotonic() - self.last > self.idle:
                self.log.write({"event": "idle-exit"})
                self.shutdown()
                return

    def handle_error(self, request, client_address):
        # Class only: a message or traceback could carry the key (R2).
        self.log.write({"event": "error", "class": type(sys.exc_info()[1]).__name__})

    def shutdown(self):
        self.stopping.set()
        super().shutdown()


class Handler(BaseHTTPRequestHandler):
    timeout = 60

    def log_message(self, *args):
        pass

    def send(self, status, body, ctype, rec, head_only=False):
        body = scrub(body.decode("utf-8"), self.server.keys).encode("utf-8")
        rec["status"] = status
        self.send_response(status)
        self.send_header("Content-Type", ctype)
        self.send_header("Content-Length", str(len(body)))
        for k, v in rec.pop("extra_headers", {}).items():
            self.send_header(k, v)
        self.end_headers()
        if not head_only:
            self.wfile.write(body)

    def send_error_json(self, f, rec, head_only=False):
        message = scrub(f.message, self.server.keys)  # before the cut: a cut key is no longer found (F1)
        rec["error"] = message[:200]
        body = {"type": "error", "error": {"type": f.etype, "message": message}}
        self.send(f.status, json.dumps(body).encode("utf-8"), "application/json", rec, head_only)

    def new_rec(self):
        with self.server.lock:
            self.server.busy += 1
        sh = self.server.session_header
        return {"ts": time.time(), "method": self.command, "path": self.path.split("?")[0],
                "session": (self.headers.get(sh) if sh else None), "_t0": time.monotonic()}

    def finish_rec(self, rec):
        rec["ms"] = int((time.monotonic() - rec.pop("_t0")) * 1000)
        rec.pop("extra_headers", None)
        with self.server.lock:  # last before busy: the idle watch never sees an idle server with an old time (F5)
            self.server.last = time.monotonic()
            self.server.busy -= 1
        self.server.log.write(rec)

    def do_HEAD(self):
        self.do_GET()

    def do_GET(self):
        rec = self.new_rec()
        try:
            if self.path.split("?")[0] == "/api/hello":
                srv = self.server
                rec["extra_headers"] = {"X-Gateway-Sha": srv.sha, "X-Gateway-Upstream": srv.upstream,
                                        "X-Gateway-Timeout": str(srv.timeout)}
                self.send(200, b"", "text/plain", rec, head_only=True)
            else:
                self.send_error_json(Fail(404, "not_found_error", "not found"), rec, self.command == "HEAD")
        finally:
            self.finish_rec(rec)

    def read_body(self):
        raw = self.headers.get("Content-Length")
        if raw is None or not (raw.isascii() and raw.isdigit()):
            return None, Fail(411, "invalid_request_error", "Content-Length required")
        if int(raw) > MAX_BODY:
            return None, Fail(413, "request_too_large", "body over 32 MiB")
        return self.rfile.read(int(raw)), None

    def do_POST(self):
        rec = self.new_rec()
        try:
            try:
                raw, lenerr = self.read_body()
                media = (self.headers.get("Content-Type") or "").split(";")[0].strip().lower()
                if media != "application/json" or self.headers.get("Host") != "127.0.0.1:%d" % self.server.server_port:
                    raise Fail(403, "permission_error", "forbidden")
                path = self.path.split("?")[0]
                if path not in ("/v1/messages", "/__gateway/stop"):
                    raise Fail(404, "not_found_error", "not found")
                if lenerr:
                    raise lenerr
                if path == "/__gateway/stop":
                    self.send(200, b"{}", "application/json", rec)
                    threading.Thread(target=self.server.shutdown, daemon=True).start()
                else:
                    self.messages(raw, rec)
            except Fail as f:
                self.send_error_json(f, rec)
        except OSError:  # the client closed its end: a write (or the body read) failed (F4)
            rec["client_gone"] = True  # its own field: an error already recorded stays
        finally:
            self.finish_rec(rec)

    BEAT_END = [("content_block_delta", {"type": "content_block_delta", "index": 0,
                                         "delta": {"type": "signature_delta", "signature": "gateway"}}),
                ("content_block_stop", {"type": "content_block_stop", "index": 0})]

    def work(self, chat, session, retried, gone, got):
        """The worker: never touches the log record, which the handler may already have written (F4)."""
        try:
            resp, raw_reply = call_retrying(self.server, chat, retried, gone)
            got["ok"] = convert_response(resp, self.server.route(chat["model"])[1], raw_reply)
            got["ok"][0]["model"] = chat["model"]  # compared with the service's own id above, named as asked from here
            ids = [b["id"] for b in got["ok"][0]["content"] if b["type"] == "tool_use"]
            reasoning = resp["choices"][0]["message"].get("reasoning")
            reasoning = reasoning if isinstance(reasoning, str) else ""
            if ids:
                # repeated ids with another string: which turn is meant is unknown, so "" = never sent again
                if self.server.kept.setdefault((session, tuple(ids)), reasoning) != reasoning:
                    self.server.kept[session, tuple(ids)] = ""
        except Fail as f:
            got["fail"] = f
        except Exception as e:  # a reply shape the conversion did not foresee (F1)
            got["fail"] = malformed(e)

    def beat(self, work, model):
        """Waits for the worker; after BEAT silent seconds opens the reply and sends one real event per BEAT (an empty-looking
        thinking block: a client may not count pings). -> the number of beats; 0 = nothing sent yet."""
        n = 0
        while True:
            work.join(BEAT)
            if not work.is_alive():
                return n
            events = [("content_block_delta", {"type": "content_block_delta", "index": 0,
                                               "delta": {"type": "thinking_delta", "thinking": "."}})]
            if n == 0:
                self.send_response(200)
                self.send_header("Content-Type", "text/event-stream")
                self.send_header("Connection", "close")
                self.end_headers()
                head = {"id": "msg_" + hash_id("%s:%s" % (time.time(), id(work))), "type": "message", "role": "assistant",
                        "model": model, "content": [], "stop_reason": None, "stop_sequence": None,
                        "usage": {"input_tokens": 0, "output_tokens": 0}}
                events = [start_event(head), ("content_block_start", {
                    "type": "content_block_start", "index": 0,
                    "content_block": {"type": "thinking", "thinking": "", "signature": ""}})] + events
            self.wfile.write(scrub(frame(events).decode("utf-8"), self.server.keys).encode("utf-8"))
            n += 1

    def messages(self, raw, rec):
        try:
            body = json.loads(raw)
        except (ValueError, RecursionError):
            body = None
        if not isinstance(body, dict):
            raise bad("body is not one JSON object")
        srv = self.server
        name = srv.route(body.get("model"))[0]
        session = (rec["session"], name)  # the opaque reasoning one service gave is never sent to another
        try:
            chat, dropped, images = convert_request(body, srv.kept, session)
        except (TypeError, AttributeError, RecursionError, ValueError) as e:  # as F1: a named reply, never a dropped connection
            raise bad("malformed request (%s)" % type(e).__name__)
        rec.update(model=chat["model"], dropped=dropped, images_dropped=images)
        if chat["model"] in srv.latched:
            raise srv.latched[chat["model"]]
        rec["reasoning_sent"] = sum("reasoning" in m for m in chat["messages"])
        got, retried, gone = {}, [], threading.Event()
        work = threading.Thread(target=self.work, args=(chat, session, retried, gone, got), daemon=True)
        work.start()
        try:
            opened = self.beat(work, chat["model"]) if body.get("stream") is True else work.join()
        finally:
            gone.set()  # reached before the worker ends only when a beat could not be written
            if retried:
                rec["retried"] = list(retried)  # a copy: the worker may still hold the list
        if "fail" in got:
            if got["fail"].latch:
                srv.latched[chat["model"]] = got["fail"]
            if not opened:
                raise got["fail"]
            f = got["fail"]
            rec.update(status=f.status, error=scrub(f.message, srv.keys)[:200], sent_as="sse error")
            error = {"type": "error", "error": {"type": f.etype, "message": scrub(f.message, srv.keys)}}
            self.wfile.write(frame([("error", error)]))
            return
        message, seen = got["ok"]
        rec.update(seen, served=message["model"], stop_reason=message["stop_reason"],
                   tools_called=[b["name"] for b in message["content"] if b["type"] == "tool_use"])
        if opened:
            rec.update(status=200, beats=opened)
            self.wfile.write(scrub((frame(self.BEAT_END) + sse_bytes(message, True)).decode("utf-8"), srv.keys).encode("utf-8"))
        elif body.get("stream") is True:
            self.send(200, sse_bytes(message), "text/event-stream", rec)
        else:
            self.send(200, json.dumps(message).encode("utf-8"), "application/json", rec)


def make_server(port, upstream, key, log, timeout, idle, session_header, services=None):
    """services {name: Service} replaces upstream and key."""
    srv = GatewayServer(("127.0.0.1", port), Handler)
    srv.services = services or {None: Service(upstream, key)}
    srv.upstream = ", ".join(s.upstream if n is None else "%s=%s" % (n, s.upstream) for n, s in srv.services.items())
    srv.keys = tuple(sorted({s.key for s in srv.services.values()}, key=len, reverse=True))
    srv.timeout, srv.idle = timeout, idle
    srv.session_header, srv.sha, srv.latched = session_header, own_sha(), {}
    srv.kept, srv.retry = {}, True  # (session, all tool_use ids of a turn) -> its opaque reasoning string (memory only)
    srv.lock, srv.busy = threading.Lock(), 0
    srv.log, srv.last, srv.stopping = Log(log, srv.keys), time.monotonic(), threading.Event()
    return srv


# ---- probes and commands ----

def hello(url, timeout):
    """-> (status or None, info or None); info holds sha, upstream, timeout from the headers (None each when absent)."""
    req = urllib.request.Request(url, method="HEAD")
    try:
        with opener(url, direct=True).open(req, timeout=timeout) as r:  # 3.1: no proxy, whatever the URL
            status, headers = r.status, r.headers
    except urllib.error.HTTPError as e:
        status, headers = e.code, e.headers
    except (OSError, ValueError, http.client.HTTPException):
        return None, None
    return status, {"sha": headers.get("X-Gateway-Sha"), "upstream": headers.get("X-Gateway-Upstream"),
                    "timeout": headers.get("X-Gateway-Timeout")}


def key_refusal(name, value):
    if not value:
        return "key variable %s is unset or empty" % name
    if not KEY_OK.fullmatch(value):
        return "key variable %s must be 16..256 characters of [A-Za-z0-9._+/=-]" % name
    return None


def asked_services(args):
    """-> ({name: (upstream, key_env)}, None) or (None, the refusal line); name None is the one service of the options."""
    options = 0 if args.models is not None else 2  # how many of --upstream and --key-env the run takes
    if (args.upstream is not None) + (args.key_env is not None) != options:
        return None, "give --models, or both --upstream and --key-env"
    if options:
        return {None: (args.upstream, args.key_env)}, None
    import models  # late: the one-service mode runs with no models.py beside it
    try:
        doc = models.load(args.models)
    except models.project.Broken as exc:
        return None, str(exc)
    used = {value.partition("/")[0] for value in doc["api"].values() if value}
    if not used:
        return None, "%s: the table api names no model; door: write the models in it (forge/api.md)" % models.REL
    return {n: (row["upstream"], row["key_env"]) for n, row in doc["services"].items() if n in used}, None


def of_service(name):
    return "service %s: " % name if name else ""


def address_refusal(url):
    try:
        parts = urlsplit(url)
        scheme, whole = parts.scheme, parts.hostname and parts.port != 0 and not re.search("[\x00-\x20\x7f]", url)
    except ValueError:  # an unclosed IPv6 bracket, a port that is no number
        scheme = whole = None
    if not whole:
        return "upstream is no address: https://host/path is wanted, with a readable host and port"
    if scheme != "https" and not (scheme == "http" and is_local(url)):
        return "upstream must be https (http only for 127.0.0.1)"
    return None


def keys_refusal(services):
    """Every unset or unfit variable in one run; then no key in any address, and no one value for two hosts."""
    held = {env: os.environ.get(env, "") for _, env in services.values()}
    unfit = [of_service(n) + key_refusal(env, held[env]) for n, (_, env) in services.items() if key_refusal(env, held[env])]
    if unfit:
        return "\n".join(unfit)
    for name, (url, _) in services.items():
        for env, key in held.items():
            if key in url or key in unquote(url):  # raw or percent-encoded (F19); X-Gateway-Upstream echoes the URL (F16, t-9259)
                return of_service(name) + "upstream URL must not contain the value of %s" % env
    first = {}
    for url, env in services.values():
        other, host = first.setdefault(held[env], (env, urlsplit(url).netloc))
        if host != urlsplit(url).netloc:
            return ("%s and %s hold one value: a key goes to its own service alone; door: make a key at each service"
                    % (other, env))
    return None


def serve_refusal(args, services):
    if not 1 <= args.timeout <= 600:
        return "--timeout must be 1..600"
    if not 1 <= args.idle_exit <= 3600:
        return "--idle-exit must be 1..3600"
    for name, (url, _) in services.items():
        why = address_refusal(url)
        if why:
            return of_service(name) + why
    try:
        open(args.log, "a").close()
    except OSError:
        return "log file is not openable for append"
    return keys_refusal(services)


def cmd_serve(args):
    services, why = asked_services(args)
    why = why or serve_refusal(args, services)
    if why:
        print(why, file=sys.stderr)
        return 2
    services = {name: Service(url, os.environ[env]) for name, (url, env) in services.items()}
    try:
        srv = make_server(args.port, None, None, args.log, args.timeout, args.idle_exit, args.session_header, services)
    except OSError:
        print("port %d in use" % args.port, file=sys.stderr)
        return 2
    port = srv.server_port
    srv.log.write({"event": "start", "sha": srv.sha, "upstream": srv.upstream, "port": port})
    print("listening 127.0.0.1:%d sha %s" % (port, srv.sha), flush=True)
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        pass
    srv.server_close()
    return 0


def cmd_ready(args):
    if not 1 <= args.wait <= 120:
        print("--wait must be 1..120", file=sys.stderr)
        return 2
    deadline = time.monotonic() + args.wait
    while True:
        left = max(0.2, min(2, deadline - time.monotonic()))  # a probe never outlives --wait
        status, info = hello("http://127.0.0.1:%d/api/hello" % args.port, left)
        if status == 200:
            if info["sha"] is None:  # another program answers on the port: waiting would not change it
                print("port %d is held by another program: its answer has no X-Gateway-Sha header" % args.port)
                return 1
            print("ready %s" % info["sha"])
            return 0
        if time.monotonic() >= deadline:
            print("not ready after %d s" % args.wait)
            return 1
        time.sleep(0.5)


def cmd_stop(args):
    url = "http://127.0.0.1:%d/__gateway/stop" % args.port
    if not (hello("http://127.0.0.1:%d/api/hello" % args.port, 5)[1] or {}).get("sha"):  # none, or another program's port
        print("no gateway on port %d" % args.port)
        return 1
    req = urllib.request.Request(url, data=b"{}", method="POST", headers={"Content-Type": "application/json"})
    try:
        with opener(url).open(req, timeout=5):
            pass
    except (OSError, ValueError, http.client.HTTPException):
        print("no gateway on port %d" % args.port)
        return 1
    print("stopped")
    return 0


def main(argv=None):
    ap = argparse.ArgumentParser(prog="chat_gateway.py")
    sub = ap.add_subparsers(dest="cmd", required=True)
    s = sub.add_parser("serve")
    s.add_argument("--port", type=int, required=True)
    s.add_argument("--upstream")
    s.add_argument("--key-env")
    s.add_argument("--models", nargs="?", const=os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))),
                   help="serve the services of forge/project/models.json")
    s.add_argument("--log", required=True)
    s.add_argument("--session-header")
    s.add_argument("--timeout", type=int, default=540)
    s.add_argument("--idle-exit", type=int, default=3600)
    r = sub.add_parser("ready")
    r.add_argument("--port", type=int, required=True)
    r.add_argument("--wait", type=int, default=30)
    t = sub.add_parser("stop")
    t.add_argument("--port", type=int, required=True)
    args = ap.parse_args(argv)
    return {"serve": cmd_serve, "ready": cmd_ready, "stop": cmd_stop}[args.cmd](args)


if __name__ == "__main__":
    sys.exit(main())
