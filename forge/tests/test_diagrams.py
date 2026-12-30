# card: L-719ZSB
"""diagrams.py against a stand-in browser; the expected lines, exits and edges are those of the dispatch of L-719ZSB."""
import hashlib
import http.server
import os
import subprocess
import sys
import threading
import time
from pathlib import Path

import pytest

TOOLS = str(Path(__file__).parent.parent / "tools")
sys.path.insert(0, TOOLS)
import diagrams

WORD = "".join(map(chr, (0x0441, 0x0445, 0x0435, 0x043C, 0x0430)))
LIB = b"the library"
STAND = r'''import base64, html, json, os, subprocess, sys, time, urllib.request
work = os.path.dirname(urllib.request.url2pathname(sys.argv[-1][len("file:"):]))
data = json.loads(open(os.path.join(work, "data.js")).read()[len("window.IN = "):-1])
mode = os.environ.get("STAND")
if mode == "hang":
    tick = "import time\nwhile True:\n open(%r, 'a').write('.'); time.sleep(0.1)" % os.environ["TICKS"]
    subprocess.Popen([sys.executable, "-c", tick])
    time.sleep(60)
if mode == "die":
    sys.exit(3)
if mode != "mute":
    open(os.environ["SEEN"], "w", encoding="utf-8").write(json.dumps(data["texts"]))
    rows = [{"ok": False, "error": "Parse error\nExpecting <x>"} if "BROKEN" in t else
            {"ok": True, "png": "" if "NOPIC" in t else "data:image/png;base64," + base64.b64encode(b"\x89PNG").decode()}
            for t in data["texts"]]
    print('<body><pre id="out">%s</pre></body>' % html.escape(json.dumps(rows), quote=False), flush=True)
if mode == "linger":
    time.sleep(60)
'''


def page(path, *blocks, end="\n"):
    text = "".join("```mermaid\n%s\n```\n" % b for b in blocks) or "words\n"
    Path(path).write_bytes(text.replace("\n", end).encode("utf-8"))


@pytest.fixture
def world(tmp_path, monkeypatch):
    monkeypatch.chdir(tmp_path)
    monkeypatch.setattr(diagrams, "SHA256", hashlib.sha256(LIB).hexdigest())
    monkeypatch.setenv("SEEN", str(tmp_path / "seen"))
    Path("lib.js").write_bytes(LIB)
    Path("stand.py").write_text(STAND, encoding="utf-8")
    nt = os.name == "nt"
    browser = tmp_path / ("browser.cmd" if nt else "browser")
    browser.write_text(('@"%s" -B "%s" %%*\n' if nt else '#!/bin/sh\nexec "%s" -B "%s" "$@"\n')
                       % (sys.executable, tmp_path / "stand.py"))
    browser.chmod(0o755)
    return ["--library", "lib.js", "--browser", str(browser)]


def test_each_block_is_read_and_judged(world, capsys):
    hard = 'A["</script> \\ \' %s"]' % WORD
    page("a.md", hard, end="\r\n")
    Path("b.md").write_text("````md\n```mermaid\nexample\n```\n````\n  ~~~~ mermaid\n  one\n    two\n  ~~~\n  ~~~~\n"
                            "\n````mermaid\nBROKEN\n```\n````\n", encoding="utf-8")
    page("c.md")
    Path("d.md").write_text("- ```sh\n  run\n  ```\n1. ```Mermaid\n   in a list\n   ```\n"
                            "> ```mermaid\n> in a quote\n>   > two\n```mermaid\nafter\n```\n",
                            encoding="utf-8")
    assert diagrams.main(["check", "a.md", "b.md", "c.md", "d.md", *world]) == 1
    assert capsys.readouterr().out.splitlines() == [
        "a.md: 1 diagram, all drawn", "b.md: 2 diagrams, 1 broken", "b.md:12: Parse error / Expecting <x>", "c.md: 0 diagrams",
        "d.md: 3 diagrams, all drawn"]
    assert diagrams.json.loads(Path("seen").read_text("utf-8")) == [hard, "one\n  two\n~~~", "BROKEN\n```",
                                                                      "in a list", "in a quote\n  > two", "after"]


def test_draw_writes_its_names_in_out_alone(world, monkeypatch):
    monkeypatch.setenv("STAND", "linger")  # the browser answers and does not leave: its answer counts
    monkeypatch.setattr(diagrams, "CAP_S", 5)
    Path("pages/sub").mkdir(parents=True)
    Path("out").mkdir()
    page("pages/a.md", "one", "BROKEN", "three")
    for name in ("a-1.png", "kept.png"):
        Path("out", name).write_text("old")
    assert diagrams.main(["draw", "pages", "--out", "out", *world]) == 1
    assert {p.name: p.read_bytes() for p in Path("out").iterdir()} == {
        "a-1.png": b"\x89PNG", "a-3.png": b"\x89PNG", "kept.png": b"old"}
    page("pages/sub/A.md", "one")
    assert diagrams.main(["draw", "pages", "--out", "two", *world]) == 2 and not Path("two").exists()


@pytest.mark.parametrize("args, mode, text, said", [
    (["--library", "none.js"], "", "one", "diagrams.py fetch"),
    (["--library", "stand.py"], "", "one", "sha256"),
    (["--browser", "no-such-browser"], "", "one", "could not start"),
    (["missing.md"], "", "one", "missing.md"),
    ([], "", "one\n```\n````text\nopen", "never closed"),
    ([], "", "one\n```\n```text\n```mermaid\ntwo", "a.md:5: a diagram opens inside the fence of line 4"),
    ([], "", "one\n```\n- ~~~text\n  open\n```mermaid\ntwo\n```\n~~~", "a.md:6: a diagram opens inside the fence of line 4"),
    ([], "die", "one", "code 3"),
    ([], "mute", "one", "no answer"),
    ([], "hang", "one", "was ended"),
    (["--out", "out"], "", "NOPIC", "no picture"),
])
def test_what_cannot_be_judged(world, capsys, monkeypatch, args, mode, text, said):
    monkeypatch.setenv("STAND", mode)
    monkeypatch.setenv("TICKS", os.path.abspath("ticks"))
    monkeypatch.setattr(diagrams, "CAP_S", 5)
    page("a.md", text)
    assert diagrams.main(["draw" if "--out" in args else "check", *world, "a.md", *args]) == 2
    got = capsys.readouterr()
    assert got.out == "" and said in got.err and not Path("out").exists()
    if mode == "hang":  # the browser's child stopped writing: it was ended with its parent
        size = os.path.getsize("ticks")
        time.sleep(0.5)
        assert os.path.getsize("ticks") == size


def test_no_browser_and_no_diagram(world, capsys, monkeypatch):
    for name in ("MAC", "NAMES", "WINDOWS"):
        monkeypatch.setattr(diagrams, name, ())
    page("a.md", "one")
    assert diagrams.main(["check", "a.md", "--library", "lib.js"]) == 2
    assert "--browser" in capsys.readouterr().err
    Path("empty").mkdir()
    page("b.md")
    assert diagrams.main(["check", "empty", "b.md"]) == 0
    assert capsys.readouterr().out == "no diagram in what was named (1 pages)\n"


@pytest.fixture
def server():
    class Handler(http.server.BaseHTTPRequestHandler):
        status, body, length, hits = 200, LIB, len(LIB), []

        def do_GET(self):
            self.hits.append(self.path)
            self.send_response(self.status)
            self.send_header("Content-Length", str(self.length))
            self.end_headers()
            self.wfile.write(self.body)

        def log_message(self, *args):
            pass

    with http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler) as httpd:
        threading.Thread(target=httpd.serve_forever, daemon=True).start()
        yield Handler, "http://127.0.0.1:%d/lib" % httpd.server_address[1]
        httpd.shutdown()


@pytest.mark.parametrize("answers, kept", [
    ({}, True), ({"status": 404}, False), ({"status": 203, "body": b""}, False),
    ({"length": len(LIB) + 5}, False), ({"body": b"other bytes"}, False)])
def test_fetch_keeps_the_pinned_bytes_alone(world, server, answers, kept):
    handler, url = server
    for key, value in answers.items():
        setattr(handler, key, value)
    try:
        diagrams.fetch(url, os.path.abspath("got/m.js"))
    except Exception:
        assert not kept
    assert [p.read_bytes() for p in Path("got").glob("*")] == ([LIB] if kept else [])


def test_non_latin_path_under_an_ascii_locale(world):
    root = Path(WORD)
    subprocess.run(["git", "init", "-q", WORD], check=True)
    (root / ".git" / "forge").mkdir()
    (root / ".git" / "forge" / ("mermaid-%s.min.js" % diagrams.VERSION)).write_bytes(LIB)
    page(root / (WORD + ".md"), "one")
    code = "import sys; sys.path.insert(0, %r); import diagrams; diagrams.SHA256 = %r; sys.exit(diagrams.main())"
    env = {**os.environ, "LC_ALL": "C", "PYTHONUTF8": "0", "PYTHONIOENCODING": "ascii"}
    got = subprocess.run([sys.executable, "-B", "-c", code % (TOOLS, diagrams.SHA256), "check", WORD + ".md", *world[2:]],
                         cwd=root, env=env, capture_output=True)
    assert (got.returncode, got.stdout.decode("utf-8").strip()) == (0, WORD + ".md: 1 diagram, all drawn"), got.stderr


def test_a_repository_folder_that_is_not_there_is_not_made(world, capsys, monkeypatch):
    lost = os.path.abspath("caf" + chr(0xFFFD))  # what git_text makes of a name that is not UTF-8
    monkeypatch.setattr(diagrams.journal, "git_text", lambda *args: (lost + "\n", ""))
    monkeypatch.setattr(diagrams, "fetch", lambda url, dest: os.makedirs(dest))
    assert (diagrams.main(["fetch"]), os.path.exists(lost)) == (2, False)
    assert "--library" in capsys.readouterr().err


def test_live_browser_and_library(tmp_path, monkeypatch, server):
    monkeypatch.chdir(Path(__file__).parent)
    try:
        source, browser = diagrams.library(None), diagrams.browser_of(None)
    except diagrams.ratchets.Refuse as absent:
        pytest.skip(str(absent))
    handler, url = server
    texts = ['flowchart TD\n A["<img src=\'%s\' onerror=\'fetch(1)\'> </script>"] --> B' % url, "flowchart TD\n A -->",
             "error", "flowchart TD\n%%" + "x" * 50000,
             "sequenceDiagram\n" + "".join(" participant P%d\n" % i for i in range(400))]
    texts.append(texts[-1] + " P1->>P2: a\n" * 200)  # past the canvas by its area, not by a side alone
    good, bad, refusal, long, wide, vast = diagrams.judge(texts, browser, source, True)
    assert all(row["ok"] and row["png"].startswith("data:image/png") for row in (good, wide, vast)) and handler.hits == []
    assert not bad["ok"] and "Parse error" in bad["error"] and not refusal["ok"] and not long["ok"]
