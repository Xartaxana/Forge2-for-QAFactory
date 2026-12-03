# card: C0-4 (the chat gateway behind the launcher, draft t-9249)
# expected from: draft t-9249 section 3 (3.1-3.6, 3.8) and its edges; the live API is never called.
import hashlib
import http.client
import json
import socket
import sys
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "measure" / "tools"))
import chat_gateway as cg  # noqa: E402

KEY = "TESTKEY-abc123456"  # 17 characters: key_refusal floors a key at 16 (W-357)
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
    return [json.loads(x) for x in world.log.read_text().splitlines()]


@pytest.fixture
def gate(tmp_path):
    made = []

    def make(upstream, key=KEY):
        gw = cg.make_server(0, upstream, key, str(tmp_path / ("g%d.log" % len(made))), 1, 60, None)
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
    last = [r for r in log_lines(world) if r.get("path") == "/v1/messages"][-1]
    assert last["session"] == "s1" and "OWNER" not in world.log.read_text() and KEY not in world.log.read_text()


@pytest.mark.parametrize("pad", [484, 170])  # key starts at reply-body offset 495 (cut 500) and log-message offset 195 (cut 200)
def test_key_cut_by_a_truncation_is_still_scrubbed(world, pad):
    world.fake.queue.append({"status": 400, "body": {"error": " " * pad + KEY}})
    status, text = post(world, msg())
    assert status == 400 and KEY[:5] not in text and KEY[:5] not in world.log.read_text()


def test_key_straddling_the_error_read_is_scrubbed(gate, world):
    # 480 four-byte characters, then the key: it starts at byte 1931 and crosses byte 2000 (F11, t-9259)
    key = "SECRET-" + "x" * 193
    gw = gate(world.url, key)
    world.fake.queue.append({"status": 401, "raw": json.dumps({"error": "\U0001F600" * 480 + key},
                                                                  ensure_ascii=False).encode()})
    status, text = post(gw, msg())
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
    assert sent["stream"] is False and sent["model"] == MODEL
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
    ({"upstream": "http://api.subq.ai/v1"}, "https"),
    ({"upstream": "http://127.0.0.1@evil.example/"}, "https"),
    ({"upstream": "http://x@127.0.0.1:1/"}, "https"),
    ({"upstream": "http://evil.example\\@127.0.0.1:8787/"}, "https"),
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
    assert status == 400 and key not in text and "<key>" in text and key not in gw.log.read_text()


@pytest.mark.parametrize("upstream", ["https://host.invalid/v1?k=PARTA1PARTB2xxxx",
                                      "https://host.invalid/v1?k=%50ARTA1PARTB2xxxx"])  # percent-encoded (F19)
def test_serve_refuses_an_upstream_url_holding_the_key(monkeypatch, capsys, tmp_path, upstream):
    monkeypatch.chdir(tmp_path)
    code, out, err = serve(monkeypatch, capsys, key="PARTA1PARTB2xxxx", upstream=upstream)
    assert code == 2 and "GW_KEY" in err and "PARTA1" not in err and "host.invalid" not in err


def test_bound_to_loopback(world):
    assert world.gw.server_address[0] == "127.0.0.1"


def own(tmp_path, idle=60):
    gw = cg.make_server(0, "http://127.0.0.1:1", KEY, str(tmp_path / "o.log"), 1, idle, None)
    t = threading.Thread(target=gw.serve_forever, daemon=True)
    t.start()
    return gw, t


def test_ready_stop_idle(tmp_path, capsys):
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
