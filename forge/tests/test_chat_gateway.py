# card: C0-4 (the chat gateway behind the launcher, draft t-9249)
# expected from: draft t-9249 section 3 (3.1-3.6, 3.8) and its edges; the live API is never called.
import hashlib
import http.client
import json
import socket
import struct
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import chat_gateway as cg

KEY = "TESTKEY-abc123456"  # 17 characters: key_refusal floors a key at 16
MODEL = "test-model-1"


class Fake(ThreadingHTTPServer):
    daemon_threads = True


class FakeHandler(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def do_POST(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        self.server.seen.append({"path": self.path, "h": {k.lower(): v for k, v in self.headers.items()},
                                 "body": json.loads(body)})
        item = self.server.queue.pop(0) if self.server.queue else {}
        time.sleep(item.get("delay", 0))
        self.send_response(item.get("status", 200))
        for k, v in item.get("headers", {}).items():
            self.send_header(k, v)
        data = item["raw"] if "raw" in item else json.dumps(item.get("body", ok())).encode()
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


def ok(content="hi", model=MODEL, **over):
    msg = {"role": "assistant", "content": content}
    msg.update(over.pop("msg", {}))
    r = {"id": "c1", "model": model, "choices": [{"message": msg, "finish_reason": over.pop("finish", "stop")}],
         "usage": {"prompt_tokens": 10, "completion_tokens": 3}}
    r.update(over)
    return r


def call(name, arguments="{}", cid="call_1"):
    return {"id": cid, "type": "function", "function": {"name": name, "arguments": arguments}}


@pytest.fixture(scope="module")
def world(tmp_path_factory):
    fake = Fake(("127.0.0.1", 0), FakeHandler)
    fake.seen, fake.queue = [], []
    threading.Thread(target=fake.serve_forever, daemon=True).start()
    url = "http://127.0.0.1:%d/v1" % fake.server_port
    logp = tmp_path_factory.mktemp("gw") / "gw.jsonl"
    gw = cg.make_server(0, url, KEY, str(logp), 1, 60, "X-Test-Session")
    gw.retry = False
    threading.Thread(target=gw.serve_forever, daemon=True).start()
    yield type("W", (), {"fake": fake, "gw": gw, "url": url, "log": logp, "port": gw.server_port})
    gw.shutdown()
    fake.shutdown()
    gw.server_close()
    fake.server_close()


@pytest.fixture(autouse=True)
def reset(world):
    world.fake.seen.clear()
    world.fake.queue.clear()
    world.gw.latched.clear()


def post(world, body, path="/v1/messages", headers=None, host=None):
    h = {"Content-Type": "application/json", "Host": host or "127.0.0.1:%d" % world.port}
    h.update(headers or {})
    c = http.client.HTTPConnection("127.0.0.1", world.port, timeout=10)
    c.request("POST", path, body=json.dumps(body) if not isinstance(body, bytes) else body, headers=h)
    r = c.getresponse()
    return r.status, r.read().decode()


def msg(**over):
    b = {"model": MODEL, "max_tokens": 50, "messages": [{"role": "user", "content": "hi"}]}
    b.update(over)
    return b


def events(text):
    return [(e.split("\n")[0][7:], json.loads(e.split("\n")[1][6:])) for e in text.strip().split("\n\n")]


def log_lines(world):
    return [json.loads(x) for x in world.log.read_text().split("\n")[:-1]]


def log_line(world, want=bool):
    """The last /v1/messages line once `want` holds for it: the gateway writes the log after the reply (F8)."""
    end = time.monotonic() + 5
    while True:
        rows = [r for r in log_lines(world) if r.get("path") == "/v1/messages"]
        if rows and want(rows[-1]) or time.monotonic() > end:
            return rows[-1]
        time.sleep(0.02)


@pytest.fixture
def gate(tmp_path):
    made = []

    def make(upstream, key=KEY):
        gw = cg.make_server(0, upstream, key, str(tmp_path / ("g%d.log" % len(made))), 1, 60, None)
        gw.retry = False
        threading.Thread(target=gw.serve_forever, daemon=True).start()
        made.append(gw)
        return type("W", (), {"port": gw.server_port, "log": tmp_path / ("g%d.log" % (len(made) - 1))})
    yield make
    for gw in made:
        gw.shutdown()
        gw.server_close()


def test_credentials_never_forwarded_or_logged(world):
    world.fake.queue.append({"status": 400, "body": {"error": "bad key " + KEY}})
    hdr = {"Authorization": "Bearer OWNER-T1", "x-api-key": "OWNER-T2", "X-Test-Session": "s1",
           "anthropic-beta": "oauth-2025-04-20"}
    status, text = post(world, msg(), headers=hdr)
    h = world.fake.seen[0]["h"]
    assert h["authorization"] == "Bearer " + KEY
    assert not [k for k in h if k in ("x-api-key", "x-test-session") or k.startswith("anthropic")]
    assert (status, KEY in text, "<key>" in text) == (400, False, True)
    last = log_line(world, lambda r: r["session"] == "s1")
    assert last["session"] == "s1" and "OWNER" not in world.log.read_text() and KEY not in world.log.read_text()


@pytest.mark.parametrize("pad", [484, 170])  # key starts at reply-body offset 495 (cut 500) and log-message offset 195 (cut 200)
def test_key_cut_by_a_truncation_is_still_scrubbed(gate, world, pad):
    gw = gate(world.url)
    world.fake.queue.append({"status": 400, "body": {"error": " " * pad + KEY}})
    status, text = post(gw, msg())
    log_line(gw)
    assert status == 400 and KEY[:5] not in text and KEY[:5] not in gw.log.read_text()


def test_key_straddling_the_error_read_is_scrubbed(gate, world):
    # 480 four-byte characters, then the key: it starts at byte 1931 and crosses byte 2000 (F11, t-9259)
    key = "SECRET-" + "x" * 193
    gw = gate(world.url, key)
    world.fake.queue.append({"status": 401, "raw": json.dumps({"error": "\U0001F600" * 480 + key},
                                                                  ensure_ascii=False).encode()})
    status, text = post(gw, msg())
    log_line(gw)
    assert status == 401 and "SECRET" not in text and "SECRET" not in gw.log.read_text()


def test_tool_turn_round_trip_stream(world):
    world.fake.queue.append({"body": ok(None, msg={"tool_calls": [call("Glob", '{"p": "*.py"}')]}, finish="tool_calls")})
    body = msg(stream=True, system=[{"type": "text", "text": "A"}, {"type": "text", "text": "B"}],
               tools=[{"name": "Glob", "description": "d", "input_schema": {"type": "object"}},
                      {"name": "Read", "input_schema": {}}], thinking={"type": "enabled"}, context_management={},
               output_config={}, metadata={}, temperature=0.5, top_p=0.9)
    status, text = post(world, body)
    sent = world.fake.seen[0]["body"]
    assert sent["messages"][0] == {"role": "system", "content": "A\n\nB"}
    assert [t["function"]["name"] for t in sent["tools"]] == ["Glob", "Read"]
    assert sent["stream"] is True and sent["model"] == MODEL and sent["stream_options"] == {"include_usage": True}
    assert not {"thinking", "context_management", "output_config", "metadata", "temperature", "top_p"} & set(sent)
    ev = events(text)
    assert [e[0] for e in ev] == ["message_start", "content_block_start", "content_block_delta",
                                  "content_block_stop", "message_delta", "message_stop"]
    assert ev[1][1]["content_block"] == {"type": "tool_use", "id": "call_1", "name": "Glob", "input": {}}
    assert sent["tools"][0] == {"type": "function", "function": {"name": "Glob", "description": "d",
                                                                 "parameters": {"type": "object"}}}
    assert json.loads(ev[2][1]["delta"]["partial_json"]) == {"p": "*.py"}
    assert ev[4][1]["delta"]["stop_reason"] == "tool_use" and ev[0][1]["message"]["model"] == MODEL


def test_second_turn_mapping_and_usage(world):
    world.fake.queue.append({"body": ok("ans", msg={"reasoning": "secret thoughts"}, usage={
        "prompt_tokens": 100, "completion_tokens": 7, "prompt_tokens_details": {"cached_tokens": 40}})})
    turn = [{"role": "user", "content": "go"},
            {"role": "assistant", "content": [{"type": "thinking", "thinking": "secret plan"},
                                              {"type": "text", "text": "t"}, {"type": "tool_use", "id": "tu1",
                                                                                "name": "Read", "input": {"a": 1}}]},
            {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "tu1",
                                          "content": [{"type": "text", "text": "r"}]}, {"type": "text", "text": "u"}]}]
    status, text = post(world, msg(messages=turn))
    m = world.fake.seen[0]["body"]["messages"]
    assert [x["role"] for x in m] == ["user", "assistant", "tool", "user"]
    assert m[1]["tool_calls"][0] == {"id": "tu1", "type": "function", "function": {"name": "Read", "arguments": '{"a": 1}'}}
    assert (m[1]["content"], m[2]["tool_call_id"], m[2]["content"], m[3]["content"]) == ("t", "tu1", "r", "u")
    out = json.loads(text)
    assert [b["text"] for b in out["content"]] == ["ans"] and "secret" not in text and out["stop_reason"] == "end_turn"
    assert out["usage"] == {"input_tokens": 60, "output_tokens": 7, "cache_read_input_tokens": 40}
    post(world, msg(messages=turn[:2] + [{"role": "user", "content": [turn[2]["content"][0]]}]))
    after = world.fake.seen[1]["body"]["messages"]
    assert after[-1]["role"] == "tool" and "secret" not in json.dumps([m, after])
    assert "cache_read_input_tokens" not in json.loads(post(world, msg())[1])["usage"]


def test_served_id_latch(world):
    world.fake.queue.append({"body": ok(model="other-id")})
    status, text = post(world, msg())
    assert status == 502 and "other-id" in text and MODEL in text
    assert post(world, msg())[0] == 502 and len(world.fake.seen) == 1
    world.gw.latched.clear()
    world.fake.queue.append({"body": {k: v for k, v in ok().items() if k != "model"}})
    assert post(world, msg())[0] == 502


@pytest.mark.parametrize("item, want", [
    ({"status": 429, "body": {}}, (429, "rate_limit_error")),
    ({"status": 500, "body": {}}, (500, "api_error")),
    ({"status": 302, "headers": {"Location": "/other"}}, (502, "api_error")),
    ({"delay": 2}, (504, "api_error")),
    ({"body": ok(msg={"tool_calls": [call("X", "{bad")]})}, (502, "api_error")),
    ({"body": ok(usage={})}, (502, "api_error")),
    ({"body": ok(finish="weird")}, (502, "api_error")),
    ({"body": ok(choices=["x"])}, (502, "api_error")),
    ({"body": ok(msg={"tool_calls": 5})}, (502, "api_error")),
    ({"body": ok(finish=[])}, (502, "api_error")),
])
def test_error_table(world, item, want):
    world.fake.queue.append(item)
    status, text = post(world, msg())
    assert (status, json.loads(text)["error"]["type"]) == want
    assert len(world.fake.seen) == 1


def test_unreachable_and_bad_requests(world, gate):
    # Why a name, not a closed port: a refused connect on Windows takes ~2 s and would read as a timeout.
    assert post(gate("https://no-such-host.invalid"), msg())[0] == 502
    assert post(world, msg(messages=[{"role": "user", "content": [{"type": "weird"}]}]))[0] == 400
    assert post(world, msg(tools=[{"name": "t"}]))[0] == 400
    assert post(world, msg(tools=5))[0] == 400
    assert post(world, msg(system=[{"type": "image"}]))[0] == 400
    assert post(world, b"[1]")[0] == 400 and world.fake.seen == []


def listener(reply):
    """A socket server answering every connection with fixed bytes (a non-HTTP upstream)."""
    s = socket.socket()
    s.bind(("127.0.0.1", 0))
    s.listen(5)

    def run():
        while True:
            try:
                c, _ = s.accept()
            except OSError:
                return
            c.recv(65536)
            c.sendall(reply)
            c.close()
    threading.Thread(target=run, daemon=True).start()
    return s


def test_non_http_peer_and_odd_wire_input(world, gate):
    s = listener(b"garbage\r\n\r\n")
    url = "http://127.0.0.1:%d" % s.getsockname()[1]
    assert post(gate(url), msg())[0] == 502
    assert cg.hello(url + "/api/hello", 2) == (None, None)
    assert cg.main(["stop", "--port", str(s.getsockname()[1])]) == 1
    s.close()
    c = socket.create_connection(("127.0.0.1", world.port))
    c.sendall(b"POST /v1/messages HTTP/1.1\r\nHost: 127.0.0.1:%d\r\nContent-Type: application/json\r\n"
              b"Content-Length: \xb2\r\n\r\n{}" % world.port)
    assert c.recv(100).startswith(b"HTTP/1.0 411")
    c.close()


def test_idless_replies_get_distinct_ids(world):
    def turn(n):
        r = ok(None, msg={"tool_calls": [{"type": "function", "function": {"name": "T", "arguments": '{"n": %d}' % n}}]},
               finish="tool_calls")
        del r["id"]
        world.fake.queue.append({"body": r})
        out = json.loads(post(world, msg())[1])
        return out["id"], out["content"][0]["id"]
    assert turn(1)[0] != turn(2)[0] and turn(1)[1] != turn(2)[1]


def test_head_on_unknown_path_has_no_body(world):
    c = socket.create_connection(("127.0.0.1", world.port))
    c.sendall(b"HEAD /nope HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n")
    assert c.makefile("rb").read().endswith(b"\r\n\r\n")  # HTTP/1.0 server closes; any body would follow the headers
    c.close()


def test_sse_injection_stays_text(world):
    text = "a\n\nevent: message_stop\ndata: {}"
    world.fake.queue.append({"body": ok(text)})
    ev = events(post(world, msg(stream=True))[1])
    assert [e[0] for e in ev].count("message_stop") == 1
    assert ev[2][1]["delta"]["text"] == text


def test_hello_and_routes(world):
    sha = hashlib.sha256(Path(cg.__file__).read_bytes()).hexdigest()
    c = http.client.HTTPConnection("127.0.0.1", world.port, timeout=5)
    c.request("HEAD", "/api/hello")
    r = c.getresponse()
    assert (r.status, r.getheader("X-Gateway-Sha"), r.getheader("X-Gateway-Upstream"),
            r.getheader("X-Gateway-Timeout")) == (200, sha, world.url, "1")
    assert cg.hello("http://127.0.0.1:%d/api/hello" % world.port, 5) == (
        200, {"sha": sha, "upstream": world.url, "timeout": "1"})
    assert post(world, msg(), headers={"Content-Type": "text/plain"})[0] == 403
    assert post(world, msg(), host="localhost:%d" % world.port)[0] == 403
    assert post(world, {}, path="/__gateway/stop", headers={"Content-Type": "text/plain"})[0] == 403
    assert cg.hello("http://127.0.0.1:%d/api/hello" % world.port, 5)[0] == 200 and world.fake.seen == []
    c.request("GET", "/v1/models")
    assert c.getresponse().status == 404
    assert post(world, msg(), path="/v1/messages?beta=true")[0] == 200
    assert json.loads(post(world, msg(stream=False))[1])["type"] == "message"


def test_hello_ignores_the_environment_proxy(world, monkeypatch):
    # No name that is not is_local resolves to 127.0.0.1 here without a 2 s ::1 try, so check the opener hello builds.
    monkeypatch.setenv("HTTP_PROXY", "http://127.0.0.1:1")
    built = []
    real = cg.opener
    def spy(url, direct=False):
        # The local URL is no proxy either way (is_local); the non-local twin is what a reverted direct=True would proxy (F17).
        built.append(real("http://gw.invalid/", direct))
        return real(url, direct)
    monkeypatch.setattr(cg, "opener", spy)
    assert cg.hello("http://127.0.0.1:%d/api/hello" % world.port, 5)[0] == 200
    def proxied(o):  # an opener holds a ProxyHandler only when some proxy is configured
        return any(isinstance(h, cg.urllib.request.ProxyHandler) for h in o.handlers)
    assert not proxied(built[0]) and proxied(real("http://gw.invalid/", False))


@pytest.mark.parametrize("url, local", [
    ("http://127.0.0.1:8787/v1", True), ("http://localhost:1/", False), ("http://x@127.0.0.1:1/", False),
    ("http://127.0.0.1@evil.example/", False), ("http://evil.example\\@127.0.0.1:1/", False)])
def test_is_local(url, local):
    assert cg.is_local(url) is local


def serve(monkeypatch, capsys, upstream="https://example.invalid/v1", key=KEY, extra=()):
    # A removed refusal must fail the row, not hang in serve_forever.
    monkeypatch.setattr(cg.GatewayServer, "serve_forever", lambda self, *a, **k: None)
    monkeypatch.setenv("GW_KEY", key)
    code = cg.main(["serve", "--port", "0", "--upstream", upstream, "--key-env", "GW_KEY", "--log", "gwx.log", *extra])
    out, err = capsys.readouterr()
    return code, out, err


@pytest.mark.parametrize("kw, bad_text", [
    ({"key": ""}, "GW_KEY"),
    ({"key": "PARTA1\nPARTB2xxxxxxxx"}, "GW_KEY"),
    ({"key": "PARTA1 PARTB2xxxxxxxx"}, "GW_KEY"),
    ({"key": 'PARTA1"PARTB2xxxxxxxx'}, "GW_KEY"),
    ({"key": "PARTA1\\PARTB2xxxxxxxx"}, "GW_KEY"),
    ({"key": "PARTA1\u00e9PARTB2xxxxxxxx"}, "GW_KEY"),
    ({"key": "PARTA1" + "x" * 251}, "GW_KEY"),
    ({"key": "PARTA1\x7fPARTB2xxxxxxxx"}, "GW_KEY"),
    ({"key": "PARTA1PARTB2xxx"}, "GW_KEY"),  # 15 characters: under the floor (F20)
    ({"upstream": "http://api.example.test/v1"}, "https"),
    ({"upstream": "http://127.0.0.1@evil.example/"}, "https"),
    ({"upstream": "http://x@127.0.0.1:1/"}, "https"),
    ({"upstream": "http://evil.example\\@127.0.0.1:8787/"}, "https"),
    *(({"upstream": u}, "no address") for u in ("https://[::1", "https://", "https://host:abc/v1", "https://a b/v1")),
    ({"extra": ("--timeout", "601")}, "--timeout must"),
    ({"extra": ("--idle-exit", "3601")}, "--idle-exit must"),
])
def test_serve_refusals(monkeypatch, capsys, tmp_path, kw, bad_text):
    monkeypatch.chdir(tmp_path)
    code, out, err = serve(monkeypatch, capsys, **kw)
    assert code == 2 and bad_text in err
    assert "PARTA1" not in err and "PARTB2" not in err


@pytest.mark.parametrize("key", ["Ab0._-" * 42 + "Ab0.",  # exactly 256 characters
                                 "Ab0._-Ab0._-Ab0.",  # exactly 16
                                 "Ab+/=0Ab+/=0Ab+/=0Ab"])  # +, / and = (F20)
def test_serve_accepts_a_key_in_bounds_and_prints_no_key(monkeypatch, capsys, tmp_path, key):
    monkeypatch.chdir(tmp_path)
    code, out, err = serve(monkeypatch, capsys, key=key)
    assert code == 0 and key not in err and key not in (tmp_path / "gwx.log").read_text()
    assert "listening" in out and key not in out  # stdout: the 3.8 check, against a real print


def test_key_with_plus_slash_equals_is_scrubbed_from_an_error_reply(gate, world):
    key = "Ab+/=0Ab+/=0Ab+/=0Ab"
    gw = gate(world.url, key)
    world.fake.queue.append({"status": 400, "body": {"error": "bad key " + key}})
    status, text = post(gw, msg())
    log_line(gw)
    assert status == 400 and key not in text and "<key>" in text and key not in gw.log.read_text()


@pytest.mark.parametrize("upstream", ["https://host.invalid/v1?k=PARTA1PARTB2xxxx",
                                      "https://host.invalid/v1?k=%50ARTA1PARTB2xxxx"])  # percent-encoded (F19)
def test_serve_refuses_an_upstream_url_holding_the_key(monkeypatch, capsys, tmp_path, upstream):
    monkeypatch.chdir(tmp_path)
    code, out, err = serve(monkeypatch, capsys, key="PARTA1PARTB2xxxx", upstream=upstream)
    assert code == 2 and "GW_KEY" in err and "PARTA1" not in err and "host.invalid" not in err


def test_bound_to_loopback_and_one_server_a_port(world, tmp_path, monkeypatch, capsys):
    assert world.gw.server_address[0] == "127.0.0.1"
    monkeypatch.chdir(tmp_path)
    code, _, err = serve(monkeypatch, capsys, extra=["--port", str(world.port)])  # dispatch edge 1: a second serve on a live port
    assert (code, err) == (2, "port %d in use\n" % world.port)


def own(tmp_path, idle=60):
    gw = cg.make_server(0, "http://127.0.0.1:1", KEY, str(tmp_path / "o.log"), 1, idle, None)
    t = threading.Thread(target=gw.serve_forever, daemon=True)
    t.start()
    return gw, t


def test_ready_stop_idle(world, tmp_path, capsys):
    gw, t = own(tmp_path)
    assert cg.main(["ready", "--port", str(gw.server_port)]) == 0
    assert cg.main(["stop", "--port", str(gw.server_port)]) == 0
    t.join(5)
    assert not t.is_alive()
    gw.server_close()
    s = socket.socket()  # a port that was bound and is now closed
    s.bind(("127.0.0.1", 0))
    closed = s.getsockname()[1]
    s.close()
    assert cg.main(["ready", "--port", str(closed), "--wait", "1"]) == 1
    other = listener(b"HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n").getsockname()[1]
    assert cg.main(["ready", "--port", str(other)]) == 1 and "another program" in capsys.readouterr().out
    assert cg.main(["stop", "--port", str(world.fake.server_port)]) == 1 and world.fake.seen == []  # nothing is posted to it
    gw, t = own(tmp_path, idle=1)
    t.join(5)
    gw.server_close()
    assert not t.is_alive() and {"event": "idle-exit"} in [json.loads(x) for x in (tmp_path / "o.log").read_text().splitlines()]


# expected from: draft t-9249 section 3.3 (tool_choice mapping); reached through convert_request. The crap job of PR 65 saw convert_choice at coverage 0.
@pytest.mark.parametrize("choice,want", [
    ({"type": "auto"}, {"tool_choice": "auto"}),
    ({"type": "any"}, {"tool_choice": "required"}),
    ({"type": "none"}, {"tool_choice": "none"}),
    ({"type": "tool", "name": "f"}, {"tool_choice": {"type": "function", "function": {"name": "f"}}}),
    ({"type": "auto", "disable_parallel_tool_use": True}, {"tool_choice": "auto", "parallel_tool_calls": False}),
    ({"type": "bogus"}, 400),
    ("auto", 400),
])
def test_tool_choice_conversion(choice, want):
    body = {"model": MODEL, "messages": [{"role": "user", "content": "hi"}], "tool_choice": choice}
    if want == 400:
        with pytest.raises(cg.Fail) as e:
            cg.convert_request(body)
        assert (e.value.status, e.value.message) == (400, "unsupported tool_choice")
        return
    chat = cg.convert_request(body)[0]
    assert {k: chat[k] for k in ("tool_choice", "parallel_tool_calls") if k in chat} == want


# expected from: the L1 canary capture (Claude Code 2.1.328: messages = user, system with cache_control); t-9285 dispatch.
@pytest.mark.parametrize("sys_content,want", [
    ([{"type": "text", "text": "S", "cache_control": {"type": "ephemeral"}}], "S"),
    ("S", "S"),
    ([{"type": "image", "source": {}}], 400),
    ([{"type": "tool_result", "tool_use_id": "t"}], 400),
])
def test_system_role_inside_messages(sys_content, want):
    users = [{"type": "text", "text": "a"}, {"type": "text", "text": "b"}]
    body = {"model": MODEL, "system": "top", "messages": [{"role": "user", "content": users}, {"role": "system", "content": sys_content}]}
    if want == 400:
        with pytest.raises(cg.Fail) as e:
            cg.convert_messages(body, {"images": 0})
        assert e.value.status == 400 and "unsupported block" in e.value.message
        return
    assert cg.convert_messages(body, {"images": 0}) == [
        {"role": "system", "content": "top"}, {"role": "user", "content": "a\n\nb"}, {"role": "system", "content": want}]


def chunks(*deltas, finish="tool_calls", done=True, model=MODEL):
    rows = [{"id": "c9", "model": model, "choices": [{"index": 0, "delta": d, "finish_reason": None}]} for d in deltas]
    rows += [{"id": "c9", "model": model, "choices": [{"index": 0, "delta": {}, "finish_reason": finish}]},
             {"id": "c9", "model": model, "choices": [], "usage": {"prompt_tokens": 9, "completion_tokens": 4}}]
    text = "".join("data: %s\n\n" % json.dumps(x) for x in rows) + ("data: [DONE]\n\n" if done else "")
    return {"raw": text.encode(), "headers": {"Content-Type": "text/event-stream"}}


STREAMED = ({"reasoning": None}, {"reasoning": "rt1.SECRET"}, {"content": "a"}, {"content": "b"},
            {"tool_calls": [{"index": 0, "id": "call_a", "type": "function", "function": {"name": "Glob"}}]},
            {"tool_calls": [{"index": 0, "function": {"arguments": '{"p": '}}]},
            {"tool_calls": [{"index": 0, "function": {"arguments": '"x"}'}}]},
            {"tool_calls": [{"index": 1, "id": "call_b", "type": "function", "function": {"name": "Read", "arguments": "{}"}}]})


def test_streamed_reply_is_joined_and_reasoning_goes_back(world):
    world.fake.queue += [chunks(*STREAMED), {}]
    got = json.loads(post(world, msg())[1])
    assert [(b["type"], b.get("text") or (b["id"], b["name"], b["input"])) for b in got["content"]] == [
        ("text", "ab"), ("tool_use", ("call_a", "Glob", {"p": "x"})), ("tool_use", ("call_b", "Read", {}))]
    assert got["usage"]["input_tokens"] == 9
    post(world, msg(messages=[{"role": "user", "content": "hi"}, {"role": "assistant", "content": got["content"]},
                              {"role": "user", "content": [{"type": "tool_result", "tool_use_id": "call_a", "content": "r"}]}]))
    assert [m.get("reasoning") for m in world.fake.seen[1]["body"]["messages"]] == [None, "rt1.SECRET", None]
    log_line(world, lambda r: r.get("reasoning_sent") == 1)
    assert "rt1.SECRET" not in world.log.read_text()


def test_a_cut_stream_is_502_and_retried(world, monkeypatch):
    world.fake.queue.append(chunks({"content": "a"}, finish="stop", done=False))
    assert post(world, msg())[0] == 502
    monkeypatch.setattr(cg, "RETRY_WAITS", (0,))
    monkeypatch.setattr(world.gw, "retry", True)
    world.fake.queue += [chunks({"content": "a"}, finish="stop", done=False), chunks({"content": "whole"}, finish="stop")]
    status, text = post(world, msg())
    assert status == 200 and json.loads(text)["content"][0]["text"] == "whole"
    assert len(log_line(world, lambda r: "retried" in r)["retried"]) == 1
    world.fake.seen.clear()  # F7: a status outside RETRY_ON reaches the client after one call
    world.fake.queue.append({"status": 400, "body": {}})
    assert post(world, msg())[0] == 400 and len(world.fake.seen) == 1


def test_a_slow_turn_sends_events_before_the_reply(world, monkeypatch):
    monkeypatch.setattr(cg, "BEAT", 0.1)
    world.fake.queue += [{"delay": 0.35}, {"delay": 0.35, "status": 500, "body": {"e": 1}}]
    ev = events(post(world, msg(stream=True))[1])
    kinds = [n for n, _ in ev]
    assert kinds[:3] == ["message_start", "content_block_start", "content_block_delta"] and kinds[-1] == "message_stop"
    assert [d["index"] for n, d in ev if n == "content_block_stop"] == [0, 1]
    assert [d["usage"]["input_tokens"] for n, d in ev if n == "message_delta"] == [10]
    assert events(post(world, msg(stream=True))[1])[-1][0] == "error"


def sse(data):
    return {"raw": b"data: %s\n\n" % data.encode(), "headers": {"Content-Type": "text/event-stream"}}


# expected from: Lead rulings t-10821PUV on critic findings F1 and F6
def test_a_malformed_reply_is_a_named_error(world, monkeypatch):
    world.fake.queue.append(sse('{"choices": [null]}'))
    status, text = post(world, msg())
    assert (status, json.loads(text)["error"]["message"]) == (502, "upstream reply malformed (AttributeError)")
    world.fake.queue.append(sse('{"error": {"message": "context length exceeded %s"}}' % KEY))
    assert "context length exceeded <key>" in post(world, msg())[1]
    assert post(world, msg(tool_choice={"type": []}))[0] == 400  # the same class on the request side
    lone = [{"role": "assistant", "content": [{"type": "tool_use", "id": chr(0xD800), "name": "f", "input": {}}]}]
    status, text = post(world, msg(messages=lone))
    assert (status, json.loads(text)["error"]["message"]) == (400, "malformed request (UnicodeEncodeError)")
    monkeypatch.setattr(cg, "BEAT", 0.1)
    world.fake.queue.append(dict(sse('{"choices": [null]}'), delay=0.35))
    assert events(post(world, msg(stream=True))[1])[-1][0] == "error"


@pytest.mark.parametrize("named, status", [(("other-id", None, MODEL), 502), ((MODEL, "other-id", MODEL), 502),
                                           ((MODEL, None, "other-id"), 502), ((MODEL, None, None), 200)])
def test_every_model_a_stream_names_is_the_requested_one(world, named, status):
    rows = [{"model": m, "choices": [{"delta": {"content": "a"}, "finish_reason": "stop"}],
             "usage": {"prompt_tokens": 9, "completion_tokens": 4}} for m in named]
    world.fake.queue.append(sse("\n\ndata: ".join([*map(json.dumps, rows), "[DONE]"])))
    got, text = post(world, msg())
    assert (got, "served model other-id is not the requested" in text) == (status, status == 502)


# expected from: ruling F3 (the store is keyed by session and all tool ids of the turn)
def test_reasoning_is_kept_per_session(world):
    used = [{"tool_calls": [{"index": 0, "id": "call_0", "function": {"name": "Glob", "arguments": "{}"}}]}]
    world.fake.queue += [chunks({"reasoning": "of-A"}, *used), chunks({"reasoning": "of-B"}, *used)]
    turns = {s: json.loads(post(world, msg(), headers={"X-Test-Session": s})[1])["content"] for s in ("A", "B")}
    for s, content in turns.items():
        post(world, msg(messages=[{"role": "assistant", "content": content}]), headers={"X-Test-Session": s})
    assert [x["body"]["messages"][0].get("reasoning") for x in world.fake.seen[2:]] == ["of-A", "of-B"]
    for said, want in (("of-A", "of-A"), (None, None), ("of-A", None)):  # N2: same ids, same session; a turn without a string counts as another
        world.fake.queue.append(chunks({"reasoning": said}, *used))
        turn = {"role": "assistant", "content": json.loads(post(world, msg(), headers={"X-Test-Session": "A"})[1])["content"]}
        post(world, msg(messages=[turn, turn]), headers={"X-Test-Session": "A"})
        assert [m.get("reasoning") for m in world.fake.seen[-1]["body"]["messages"]] == [want, want]


# expected from: ruling F4 (no upstream call after the handler ended; the log says `client gone`)
def test_a_client_that_left_costs_no_repeat(world, monkeypatch):
    monkeypatch.setattr(cg, "BEAT", 0.05)
    monkeypatch.setattr(cg, "RETRY_WAITS", (0, 0, 0))
    monkeypatch.setattr(world.gw, "retry", True)
    world.fake.queue += [{"delay": 0.5, "status": 503}] * 4
    c = http.client.HTTPConnection("127.0.0.1", world.port, timeout=10)
    c.request("POST", "/v1/messages", body=json.dumps(msg(stream=True)), headers={"Content-Type": "application/json"})
    r = c.getresponse()
    r.read(1)
    r.close()
    assert log_line(world, lambda x: x.get("client_gone")).get("client_gone") is True
    time.sleep(1)
    assert len(world.fake.seen) == 1
    world.fake.seen.clear()  # N4: the upstream's own error and a dead client socket in one record
    world.fake.queue[:] = [{"delay": 0.5, "status": 400, "body": {}}]
    c = http.client.HTTPConnection("127.0.0.1", world.port, timeout=10)
    c.request("POST", "/v1/messages", body=json.dumps(msg()), headers={"Content-Type": "application/json"})
    end = time.monotonic() + 5
    while not world.fake.seen and time.monotonic() < end:  # the gateway has read the body once upstream holds it
        time.sleep(0.01)
    linger = struct.pack("hh" if sys.platform == "win32" else "ii", 1, 0)  # close sends a reset: the write must fail
    c.sock.setsockopt(socket.SOL_SOCKET, socket.SO_LINGER, linger)
    c.close()
    line = log_line(world, lambda x: x.get("status") == 400 and ("client_gone" in x or x.get("error") == "client gone"))
    assert (line.get("client_gone"), line.get("error")) == (True, "upstream 400: {}")


# expected from: ruling F5 (no idle-exit with a request in flight; idle time counts from its end)
def test_idle_exit_waits_for_the_request_in_flight(world, tmp_path):
    gw = cg.make_server(0, world.url, KEY, str(tmp_path / "i.log"), 5, 1, None)
    t = threading.Thread(target=gw.serve_forever, daemon=True)
    t.start()
    world.fake.queue.append({"delay": 2})
    status = post(type("W", (), {"port": gw.server_port}), msg())[0]
    time.sleep(0.5)  # N5: the idle watch ticks every 0.2 s; idle=1 has not passed since the reply
    assert status == 200 and not gw.stopping.is_set()
    t.join(5)
    gw.server_close()
    assert not t.is_alive()


# expected from: draft forge/specs/20261229-models-one-file-draft.md, sections 2 and 4 (several services in one gateway).
KA = "KEY-of-service-a"
KB = KA + "-and-b"  # one key is the beginning of the other


@pytest.fixture
def duo(tmp_path):
    made = []

    def start(server):  # served at once: shutdown() of a server that never served waits for ever
        threading.Thread(target=server.serve_forever, daemon=True).start()
        made.append(server)

    def make(ka="KEY-aaaaaaaaaaaaa", kb="KEY-bbbbbbbbbbbbb"):
        for _ in "ab":
            fake = Fake(("127.0.0.1", 0), FakeHandler)
            fake.seen, fake.queue = [], []
            start(fake)
        a, b = made[-2:]
        services = {n: cg.Service("http://127.0.0.1:%d/v1" % f.server_port, k) for n, f, k in (("a", a, ka), ("b", b, kb))}
        gw = cg.make_server(0, None, None, str(tmp_path / "duo.log"), 1, 60, "X-Test-Session", services)
        gw.retry = False
        start(gw)
        return type("W", (), {"port": gw.server_port, "log": tmp_path / "duo.log", "fake": {"a": a, "b": b},
                              "key": {"a": ka, "b": kb}})
    yield make
    for server in made:
        server.shutdown()
        server.server_close()


def test_each_id_reaches_its_own_service_with_its_own_key(duo):
    w = duo()
    for stream in (False, True):
        for asked, name, sent in (("a/m-1", "a", "m-1"), ("b/v/m-2:x@1", "b", "v/m-2:x@1")):
            w.fake[name].queue.append({"body": ok(model=sent)})
            status, text = post(w, msg(model=asked, stream=stream))
            named = events(text)[0][1]["message"]["model"] if stream else json.loads(text)["model"]
            got = w.fake[name].seen[-1]
            assert (status, named, got["body"]["model"], got["h"]["authorization"]) == (200, asked, sent, "Bearer " + w.key[name])
    for name, other in (("a", "b"), ("b", "a")):
        assert len(w.fake[name].seen) == 2 and w.key[other] not in json.dumps(w.fake[name].seen)


def test_no_key_of_any_service_is_in_a_reply_or_the_log(duo):
    w = duo(KA, KB)
    w.fake["a"].queue.append({"status": 400, "body": {"error": "keys %s and %s" % (KB, KA)}})
    status, text = post(w, msg(model="a/m-1"))
    log_line(w)
    assert status == 400 and "keys <key> and <key>" in text and KA not in text + w.log.read_text()


def test_a_key_in_a_session_text_or_a_model_id_goes_nowhere(duo, monkeypatch):
    monkeypatch.setattr(cg, "BEAT", 0.1)
    w = duo(KA, KB)
    w.fake["a"].queue.append({"body": ok(model=KB), "delay": 0.35})
    status, text = post(w, msg(model="a/" + KB, stream=True, messages=[{"role": "user", "content": "it is " + KB}]))
    log_line(w)
    sent = w.fake["a"].seen[0]["body"]
    assert status == 200 and sent["messages"][-1]["content"] == "it is <key>" and KB not in json.dumps(sent) + text + w.log.read_text()


def test_an_id_with_no_service_is_sent_nowhere_and_another_model_is_latched(duo):
    w = duo()
    for asked in ("claude-haiku-5-5", "c/m", "a/"):
        status, text = post(w, msg(model=asked))
        assert (status, "the services here: a, b;" in text) == (404, True)
    assert post(w, msg(model=["a/m"]))[0] == 400 and w.fake["a"].seen + w.fake["b"].seen == []
    w.fake["a"].queue.append({"body": ok(model="a/m-1")})  # the asked id is not the id the service was asked for
    assert [post(w, msg(model="a/m-1"))[0] for _ in "12"] == [502, 502] and len(w.fake["a"].seen) == 1
    rows = [{"model": m, "choices": [{"delta": {"content": "x"}, "finish_reason": "stop"}],
             "usage": {"prompt_tokens": 9, "completion_tokens": 4}} for m in ("m-2", "other-id")]
    w.fake["a"].queue.append(sse("\n\ndata: ".join([*map(json.dumps, rows), "[DONE]"])))
    assert post(w, msg(model="a/m-2"))[0] == 502  # a stream that changes its model half way
    w.fake["b"].queue.append({"body": ok(model="m-1")})
    assert post(w, msg(model="b/m-1"))[0] == 200


def table(value, **over):
    return dict({r: value for r in ("lead", "architect", "critic", "designer", "builder", "scout")}, **over)


MODELS = ["serve", "--models", "."]
A, B = "https://a.invalid/v1", "https://b.invalid/v1"


@pytest.mark.parametrize("argv, urls, keys, code, said", [
    (MODELS, (A, B), (KA, KB), 0, ("listening",)),
    (MODELS, (A, A + "/two"), (KA, KA), 0, ("listening",)),  # one value for one host
    (MODELS, (A, B), (KA, KA), 2, ("A_KEY and B_KEY hold one value",)),
    (MODELS, (A, B), ("", ""), 2, ("service a: key variable A_KEY", "service b: key variable B_KEY")),
    (MODELS, (A + "/" + KB, B), (KA + "-other", KB), 2, ("service a: upstream URL must not contain the value of B_KEY",)),
    (MODELS + ["--upstream", A], (A, B), (KA, KB), 2, ("give --models, or both",)),
    (["serve"], (A, B), (KA, KB), 2, ("give --models, or both",)),
    (MODELS, None, (KA, KB), 2, ("forge/project/models.json: absent",)),
    (MODELS, (), (KA, KB), 2, ("the table api names no model",)),
])
def test_serve_from_the_models_file(monkeypatch, capsys, tmp_path, argv, urls, keys, code, said):
    monkeypatch.chdir(tmp_path)
    monkeypatch.setattr(cg.GatewayServer, "serve_forever", lambda self, *a, **k: None)
    for name, key in zip(("A_KEY", "B_KEY"), keys):
        monkeypatch.setenv(name, key)
    if urls is not None:
        services = {n: {"upstream": u, "key_env": n.upper() + "_KEY"} for n, u in zip("ab", urls)}
        (tmp_path / "forge" / "project").mkdir(parents=True)
        (tmp_path / "forge" / "project" / "models.json").write_text(json.dumps({
            "schema": "models/1", "in_use": "claude", "claude": table("opus"), "codex": table(None),
            "api": table("a/m", scout="b/m") if urls else {}, "services": services}))
    got = cg.main([*argv, "--port", "0", "--log", "g.log"])
    out, err = capsys.readouterr()
    assert got == code and all(s in (err if code else out) for s in said)
    assert not [k for k in keys if k and k in out + err]
    if not code:
        assert json.loads((tmp_path / "g.log").read_text())["upstream"] == "a=%s, b=%s" % urls


def test_reasoning_of_one_service_is_not_sent_to_another(duo):
    w = duo()
    used = [{"tool_calls": [{"index": 0, "id": "call_0", "function": {"name": "Glob", "arguments": "{}"}}]}]
    w.fake["a"].queue.append(chunks({"reasoning": "of-a"}, *used, model="m"))
    turn = {"role": "assistant", "content": json.loads(post(w, msg(model="a/m"))[1])["content"]}
    for name in "ab":
        w.fake[name].queue.append({"body": ok(model="m")})
        post(w, msg(model=name + "/m", messages=[turn]))
    assert [w.fake[n].seen[-1]["body"]["messages"][0].get("reasoning") for n in "ab"] == ["of-a", None]
