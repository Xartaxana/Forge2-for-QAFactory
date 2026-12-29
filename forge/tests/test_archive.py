# card: L-76
"""Tool tests of archive.py (forge/specs/20261223-memory-archive-spec.md); the rows up to `R2` are taken over from the
01.12 tests of the old script. Temporary folders only: no real home, no real manifest, no real archiver is started."""
import hashlib
import importlib
import json
import lzma
import os
import shutil
import subprocess
import sys
import time

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
archive = importlib.import_module("archive")


def j(**kw):
    return json.dumps(kw).encode() + b"\n"


def sha(data, n=8):
    return hashlib.sha256(data).hexdigest()[:n]


class World:
    """An archive folder and two stores: `other` unfiltered, `claude-projects` filtered."""

    def __init__(self, tmp):
        self.tmp, self.arch = tmp, str(tmp / "arch")
        self.cp, self.ot = str(tmp / "cp"), str(tmp / "ot")
        for d in (self.arch, self.cp, self.ot):
            os.makedirs(d)
        self.stores = {"claude-projects": [self.cp], "other": [self.ot]}
        self.t = 1_700_000_000

    def put(self, rel, data, root=None):
        path = os.path.join(root or self.ot, rel)
        os.makedirs(archive.lp(os.path.dirname(path)), exist_ok=True)
        with open(archive.lp(path), "wb") as h:
            h.write(data)
        self.t += 10
        os.utime(archive.lp(path), (self.t, self.t))

    def run(self):
        return archive.run_archive(self.arch, self.stores, workers=0)

    def check(self, coverage=False):
        return archive.check(self.arch, self.stores, coverage)

    def xz(self, name, store="other"):
        return os.path.join(self.arch, store, name)

    def names(self, store="other"):
        return sorted(n for _, _, fs in os.walk(os.path.join(self.arch, store)) for n in fs)

    def stored(self, name, store="other"):
        with lzma.open(archive.lp(self.xz(name, store)), "rb") as h:
            return h.read()

    def rows(self):
        return archive.last_of(archive.read_manifest(self.arch)[0])

    def edit(self, fn):
        rows = archive.read_manifest(self.arch)[0]
        fn(rows)
        with open(archive.manifest_path(self.arch), "w", encoding="utf-8") as h:
            h.writelines(json.dumps(r) + "\n" for r in rows)


@pytest.fixture
def w(tmp_path):
    yield World(tmp_path)
    shutil.rmtree(archive.lp(str(tmp_path)), ignore_errors=True)  # the long-path row needs the prefix


# transcript battery: the four service kinds go; a quoted name, another attachment, a broken or cut line, a list and a
# nested type stay (in doubt the line is kept)
@pytest.mark.parametrize("line,kind", [
    (j(type="api-request"), "api-request"), (j(type="api-request-blob"), "api-request-blob"),
    (j(type="api-request-shape"), "api-request-shape"),
    (j(type="attachment", attachment={"type": "prompt_snapshot"}), "attachment:prompt_snapshot"),
    (j(type="attachment", attachment={"type": "instructions"}), "attachment:instructions"),
    (j(type="user", text='"api-request"'), None), (j(type="attachment", attachment={"type": "hook"}), None),
    (b'garbage "api-request\n', None), (b'{"type":"api-request","x":', None),
    (j(type="user", m={"type": "api-request"}), None), (b'[{"type":"api-request"}]\n', None),
])
def test_drop_kind(line, kind):
    assert archive.drop_kind(line) == kind


def test_round_trip(w):
    data = bytes(range(256)) * 50
    keep = [j(type="user", t="a"), b"not json\n"]
    deep = "/".join(["d" * 40] * 7 + ["f.txt"])  # past 260 characters
    w.put("папка/тест.bin", data)
    w.put(deep, b"long")
    w.put("p/a.jsonl", keep[0] + j(type="api-request") + keep[1], w.cp)
    w.stores["gone"] = [str(w.tmp / "nope")]
    assert w.run().done == 3
    assert (w.stored("папка/тест.bin.xz"), w.stored(deep + ".xz")) == (data, b"long")
    assert w.stored("p/a.jsonl.xz", "claude-projects") == b"".join(keep)
    row = w.rows()["claude-projects/p/a.jsonl"]
    assert (row["lines"], row["dropped"]) == (3, {"api-request": [1, len(j(type="api-request"))]})
    assert w.run().done == 0 and w.check(coverage=True) == 0  # E2 and R1: a second run finds nothing to do


@pytest.mark.parametrize("first,second,kept", [
    (b"aaaa\n", b"aaaa\nbbbb\n", False),  # a pure append replaces (E1)
    (b"aaaa\n", b"bbbb\n", True), (b"aaaa\n", b"zzzzzzzzzz\n", True), (b"abcdef\n", b"abc\n", True),
])
def test_keep_old(w, first, second, kept):
    w.put("f.txt", first)
    w.run()
    w.put("f.txt", second)
    w.run()
    old = "f.txt." + sha(first) + ".xz"
    assert w.names() == sorted(["f.txt.xz"] + ([old] if kept else [])) and w.stored("f.txt.xz") == second
    assert not kept or w.stored(old) == first
    assert w.check() == 0


def test_grown_while_read_and_taken_names(w):
    first = b"x" * 150
    w.put("f.txt", first)
    w.run()
    w.edit(lambda rows: rows[-1].update(stat_size=100))  # the file grew while it was read
    with open(w.xz("f.txt." + sha(first) + ".xz"), "wb") as h:
        h.write(b"other bytes")
    w.put("f.txt", b"y" * 120)
    w.run()
    with open(w.xz("f.txt." + sha(first) + ".xz"), "rb") as h:
        assert h.read() == b"other bytes"  # a taken name is never overwritten
    assert w.stored("f.txt." + sha(first, 16) + ".xz") == first


def test_name_taken_by_equal_bytes(w):
    w.put("f.txt", b"aaaa\n")
    w.run()
    copy = w.xz("f.txt." + sha(b"aaaa\n") + ".xz")
    shutil.copy(w.xz("f.txt.xz"), copy)
    os.utime(copy, (1, 1))
    w.put("f.txt", b"bbbb\n")
    w.run()
    assert os.stat(copy).st_mtime == 1 and len(w.names()) == 2 and w.stored("f.txt.xz") == b"bbbb\n"


def test_filter_change_and_completed_cut_line(w, monkeypatch):
    first = j(type="user", t="a") + b'{"type":"api-request","body":"xxxx'  # read mid-write, kept in doubt
    w.put("a.jsonl", first, w.cp)
    w.run()
    w.put("a.jsonl", first + b'yyyy"}\n' + j(type="user", t="b" * 80), w.cp)
    w.run()
    old = "a.jsonl." + sha(first) + ".xz"
    assert w.stored(old, "claude-projects") == first and w.check() == 0
    monkeypatch.setattr(archive, "FILTER", "A2")
    w.run()
    assert len([n for n in w.names("claude-projects") if n.startswith("a.jsonl.A1.")]) == 1


# E2: killed after the replace and before the manifest append; the source as it was, or grown since
@pytest.mark.parametrize("grown,extra", [(b"", 1), (b"cccc\n", 0)])
def test_killed_run(w, grown, extra):
    w.put("f.txt", b"aaaa\n")
    w.run()
    w.put("f.txt", b"aaaa\nbbbb\n" if grown else b"bbbb\n")
    w.run()
    w.edit(lambda rows: rows.pop())
    if grown:
        w.put("f.txt", b"aaaa\nbbbb\n" + grown)
    w.run()
    assert w.check() == 0 and len(w.names()) == 1 + extra


@pytest.mark.parametrize("stray,new", [(b"stray bytes", b"new"), (lzma.compress(b"stray bytes"), b"a longer new source")])
def test_unrecorded_bytes_are_kept(w, stray, new):
    w.put("f.txt", new)
    os.makedirs(os.path.join(w.arch, "other"))
    with open(w.xz("f.txt.xz"), "wb") as h:
        h.write(stray)
    w.run()
    assert w.stored("f.txt.xz") == new
    assert w.names() == sorted(["f.txt.xz", "f.txt.unrecorded." + sha(b"stray bytes") + ".xz"])
    assert w.check() == 1  # the kept stray file is an orphan


def test_vanished_source(w, monkeypatch, capsys):
    w.put("f.txt", b"abc")
    real = archive.plan

    def plan_then_delete(*a):
        result = real(*a)
        os.remove(os.path.join(w.ot, "f.txt"))
        return result

    monkeypatch.setattr(archive, "plan", plan_then_delete)
    got = w.run()
    assert (got.vanished, got.failed) == (1, 0) and "vanished: 1" in capsys.readouterr().out


def damage(w):
    with open(w.xz("f.txt.xz"), "wb") as h:
        h.write(b"damaged")


def orphan(w):
    shutil.copy(w.xz("f.txt.xz"), w.xz("stray.xz"))


# record-file battery, the manifest: (what is done to a good archive, --check's exit, with --coverage)
@pytest.mark.parametrize("spoil,code,covered", [
    (lambda w: None, 0, 0), (damage, 1, 1), (lambda w: os.remove(w.xz("f.txt.xz")), 1, 1), (orphan, 1, 1),
    (lambda w: w.edit(lambda rows: rows[-1].update(kept_sha256="0" * 64)), 1, 1),
    (lambda w: w.put("new.txt", b"n"), 0, 1),
    (lambda w: open(archive.manifest_path(w.arch), "w").close(), 2, 2),
    (lambda w: os.remove(archive.manifest_path(w.arch)), 2, 2),
])
def test_check(w, spoil, code, covered):
    w.put("f.txt", b"aaaa\n")
    w.run()
    spoil(w)
    assert (w.check(), w.check(coverage=True)) == (code, covered)


def test_cut_manifest_line(w, capsys):
    w.put("a.txt", b"a")
    w.run()
    with open(archive.manifest_path(w.arch), "a") as h:
        h.write('{"store": "oth')  # a killed write, no newline
    assert list(archive.memory.manifest(w.arch)) == [("other", "a.txt")]  # E4: memory.py reads past it
    assert w.check() == 1
    w.put("b.txt", b"b")
    w.run()
    rows, bad = archive.read_manifest(w.arch)
    assert (len(rows), bad) == (2, 1) and "manifest: 1 unreadable lines" in capsys.readouterr().out


@pytest.fixture
def home(tmp_path, monkeypatch):
    """A made-up home, config folder and memory folder for the rows that go through main()."""
    for name in ("HOME", "USERPROFILE"):
        monkeypatch.setenv(name, str(tmp_path / "home"))
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "cfg"))
    monkeypatch.delenv("FORGE_MEMORY", raising=False)
    (tmp_path / "arch").mkdir()
    return tmp_path


def test_store_roots(home, capsys):  # R2: every app folder is read, keys relative to each; the newer of one key wins
    w = World(home / "s")
    apps = [str(home / "home" / "AppData" / "Local" / "Claude-Data" / a / "claude-code-sessions") for a in ("a1", "a2")]
    for root, data in zip(apps, (b"older", b"newer")):
        w.put("u/local.json", data, root)
    w.put("p/a.jsonl", j(type="user"), str(home / "cfg" / "projects"))
    stores = archive.store_roots()
    assert stores["claude-app-sessions"] == apps and stores["claude-projects"] == [str(home / "cfg" / "projects")]
    assert archive.main(["--memory", w.arch, "--workers", "1"]) == 0
    assert w.stored("u/local.json.xz", "claude-app-sessions") == b"newer"
    assert sorted(w.rows()) == ["claude-app-sessions/u/local.json", "claude-projects/p/a.jsonl"]
    capsys.readouterr()
    assert [archive.main(["--memory", w.arch, "--check"] + c) for c in ([], ["--coverage"])] == [0, 1]  # F5: the loser
    assert os.path.join("a1", "claude-code-sessions", "u", "local.json") in capsys.readouterr().out
    assert "1 file(s) not archived" in archive.status_line(w.arch, time.time())
    w.put("u/two.json", b"first", apps[0])
    archive.main(["--memory", w.arch, "--workers", "1"])
    w.put("u/two.json", b"second", apps[1])  # review r3, D1: the first one's bytes stand in the archive already
    w.put("u/local.json", b"newer", apps[0])  # equal bytes: nothing is lost, nothing is said
    archive.main(["--memory", w.arch, "--workers", "1"])
    assert archive.main(["--memory", w.arch, "--check", "--coverage"]) == 0 and archive.status_line(w.arch, time.time()) == ""


# cli-args battery and the folder refusal (R2, exit codes); {arch} is the made-up memory folder
@pytest.mark.parametrize("argv,code", [
    (["--memory", "{arch}", "--check"], 2), (["--memory", "{arch}/absent"], 2), (["--memory", "{arch}/absent", "--auto"], 0),
    (["--coverage"], "usage"), (["--check", "--auto"], "usage"), (["--workers", "x"], "usage"),
])
def test_cli(home, argv, code):
    argv = [a.format(arch=home / "arch") for a in argv]
    if code == "usage":
        with pytest.raises(SystemExit):
            archive.main(argv)
    else:
        assert archive.main(argv) == code
    assert os.listdir(home / "arch") == []  # nothing written


def held(*a, **k):
    raise PermissionError(13, "held", "the-held-file")


# E3, R4: (the held step, the source changed before it, what last-run.json says)
@pytest.mark.parametrize("step,changed,said", [
    (None, False, {"archived": 1, "failed": 0, "unreadable": 0}),
    ("write_tmp", False, {"archived": 0, "failed": 1, "unreadable": 0}),
    ("prefix_scan", True, {"archived": 0, "failed": 0, "unreadable": 1}),
    ("open_manifest", False, {"archived": 0, "failed": 0, "unreadable": 0, "reason": "PermissionError: [Errno 13] held: 'the-held-file'"}),
])
def test_auto_record(w, monkeypatch, capsys, step, changed, said):
    w.put("f.txt", b"aaaa\n")
    if changed:
        w.run()
        w.put("f.txt", b"bbbb\n")
    capsys.readouterr()
    if step:
        monkeypatch.setattr(archive, step, held)
    archive.auto_run(w.arch, w.stores, workers=0)
    record, at = archive.last_run(w.arch)
    assert record == dict(said, missing=[], losers=0, time=record["time"]) and abs(at - time.time()) < 60 and capsys.readouterr().out == ""


def test_held_source_is_named_and_exit_1(w, monkeypatch, capsys):
    w.put("f.txt", b"aaaa\n")
    w.run()
    w.put("f.txt", b"bbbb\n")
    w.put("g.txt", b"g")
    monkeypatch.setattr(archive, "prefix_scan", held)
    monkeypatch.setattr(archive, "store_roots", lambda: w.stores)
    assert archive.main(["--memory", w.arch]) == 1
    out = capsys.readouterr().out
    assert "not read: the-held-file PermissionError" in out and "archived 1," in out  # the run went on


def record(w, age_s=0, **got):
    at = time.strftime(archive.STAMP, time.gmtime(time.time() - age_s))
    with open(os.path.join(w.arch, "last-run.json"), "w", encoding="utf-8") as h:
        h.write(got.pop("raw", None) or json.dumps(dict(got, time=at)))


# record-file battery, last-run.json: (the record, archive.lock is there, --auto runs, what R6 prints); 20 hours and 3 days
# are the spec's; with no record the line needs the lock a run left (review F3)
@pytest.mark.parametrize("rec,lock,runs,line", [
    (None, False, True, ""), (None, True, True, "no finished run is recorded"),
    ({"raw": "{broken"}, True, True, "no finished run"), ({"raw": "[1]"}, True, True, "no finished run"),
    ({"age_s": 19 * 3600}, True, False, ""), ({"age_s": 21 * 3600}, True, True, ""),
    ({"age_s": 4 * 86400}, True, True, "no run has finished for 4 days; one was just started"),
    ({"failed": 2}, True, False, "failed on 2 file(s)"), ({"unreadable": 1}, True, False, "could not read 1"),
    ({"failed": 1, "missing": ["codex-sessions"]}, True, False, "could not read 0; no folder for codex-sessions"),
    ({"reason": "OSError: x"}, True, False, "the last run failed (OSError: x)"),
])
def test_record_read(w, rec, lock, runs, line):
    if rec is not None:
        record(w, **rec)
    if lock:
        open(os.path.join(w.arch, "archive.lock"), "w").close()
    said = archive.status_line(w.arch, time.time())
    assert (line in said and said.startswith("archive: ")) if line else said == ""
    w.put("f.txt", b"a")
    archive.auto_run(w.arch, w.stores, workers=0)
    assert bool(w.names()) == runs


@pytest.mark.parametrize("names,code", [(("last-run.json",), 0), (("last-run.json", "last-run-2.json"), 1)])
def test_held_record(w, monkeypatch, names, code):  # review r2, N1: a held record does not hide a failed run
    record(w, age_s=60)
    real = archive.memory.write_atomic
    monkeypatch.setattr(archive.memory, "write_atomic", lambda p, t: os.path.basename(p) not in names and real(p, t))
    monkeypatch.setattr(archive, "store_roots", lambda: w.stores)
    assert archive.main(["--memory", w.arch]) == code
    monkeypatch.setattr(archive, "run_archive", held)
    with pytest.raises(PermissionError):
        archive.main(["--memory", w.arch])
    assert ("the last run failed" in archive.status_line(w.arch, time.time())) == (code == 0)


# F2: a run by hand is a finished run: it clears the failure line, and one that raises leaves its reason
def test_run_by_hand_records(w, monkeypatch):
    w.put("f.txt", b"a")
    record(w, failed=1)
    monkeypatch.setattr(archive, "store_roots", lambda: w.stores)
    assert archive.main(["--memory", w.arch]) == 0 and archive.status_line(w.arch, time.time()) == ""
    monkeypatch.setattr(archive, "open_manifest", held)
    with pytest.raises(PermissionError):
        archive.main(["--memory", w.arch])
    assert "the last run failed (PermissionError" in archive.status_line(w.arch, time.time())


# F4: a store the archive holds rows of and whose folder is gone; `gone`, which never had a row, stays silent
def test_lost_store(w):
    w.put("f.txt", b"a")
    w.run()
    w.stores = {"other": [str(w.tmp / "moved")], "gone": [str(w.tmp / "nope")]}
    archive.auto_run(w.arch, w.stores, workers=0)
    assert archive.last_run(w.arch)[0]["missing"] == ["other"]
    said = archive.status_line(w.arch, time.time())
    assert "no folder for other" in said and "gone" not in said
    assert (w.check(), w.check(coverage=True)) == (0, 1)


# F1: the lock is the parent's, so a killed run's workers must end with it; each holds an OS lock of its own while it lives
SLOW = """import os, time, journal
def pack(job):
    journal.take_lock(os.path.join(os.path.dirname(os.path.abspath(__file__)), "worker-%d" % os.getpid()), 0)
    time.sleep(20)
"""


def test_killed_run_leaves_no_worker(w):
    for n in range(16):  # two chunks of pmap, so two workers
        w.put("f%d.txt" % n, b"a")
    (w.tmp / "slow.py").write_text(SLOW, encoding="utf-8")
    code = "import sys; sys.path[:0] = [%r, %r]; import archive, slow; archive.pack = slow.pack; " % (archive.TOOLS, str(w.tmp))
    parent = subprocess.Popen([sys.executable, "-B", "-c", code + "archive.run_archive(%r, %r, 2)" % (w.arch, w.stores)],
                              stdout=subprocess.DEVNULL)
    end, held_by = time.time() + 15, []
    while len(held_by) < 2 and time.time() < end:
        time.sleep(0.1)
        held_by = [str(p) for p in w.tmp.glob("worker-*")]
    parent.kill()
    parent.wait()
    assert len(held_by) == 2
    for path in held_by:
        fd = archive.journal.take_lock(path, 8)  # free only when the worker is gone
        assert fd is not None
        archive.journal.release_lock(fd)


def test_one_run_at_a_time(w, monkeypatch, capsys):  # R3, E5
    w.put("f.txt", b"a")
    monkeypatch.setattr(archive, "store_roots", lambda: w.stores)
    with archive.one_run(w.arch) as mine:
        assert mine and archive.main(["--memory", w.arch]) == 0 and archive.auto_run(w.arch, w.stores, workers=0) == 0
        assert archive.status_line(w.arch, time.time()) == ""  # N2: the first run is at work
    assert "holds the lock" in capsys.readouterr().out and w.names() == [] and archive.last_run(w.arch) == (None, None)


def test_session_start_call(home, monkeypatch):  # R5: no folder, nothing; else --auto detached and not waited for
    calls = []
    monkeypatch.setattr(archive.subprocess, "Popen", lambda cmd, **kw: calls.append((cmd, kw)))
    root = str(home / "main")
    assert archive.at_session_start(root) == "" and calls == []
    monkeypatch.setenv("FORGE_MEMORY", str(home / "arch"))
    open(home / "arch" / "archive.lock", "w").close()  # a run that never finished
    assert archive.at_session_start(root).startswith("archive: ")
    cmd, kw = calls[0]
    assert cmd[-3:] == ["--root", root, "--auto"] and kw["close_fds"]
    assert [kw[k] for k in ("stdin", "stdout", "stderr")] == [subprocess.DEVNULL] * 3
    if os.name == "nt":
        flags = subprocess.CREATE_NO_WINDOW | subprocess.CREATE_NEW_PROCESS_GROUP | subprocess.BELOW_NORMAL_PRIORITY_CLASS
        assert kw["creationflags"] == flags
    else:
        assert kw["start_new_session"]


def test_spawned_child_holds_no_pipe_and_outlives_its_parent(tmp_path):  # E6, with a sleeper in the archiver's place
    done = tmp_path / "done"
    (tmp_path / "sleeper.py").write_text("import time\ntime.sleep(2)\nopen(%r, 'w').close()\n" % str(done), encoding="utf-8")
    code = "import sys; sys.path.insert(0, %r); import archive; archive.spawn_auto('r', %r)" % (
        archive.TOOLS, str(tmp_path / "sleeper.py"))
    subprocess.run([sys.executable, "-B", "-c", code], capture_output=True, check=True)
    assert not done.exists()  # the pipe closed while the child was still asleep
    end = time.time() + 120  # the child runs below normal priority: a loaded machine holds it for long
    while not done.exists() and time.time() < end:
        time.sleep(0.1)
    assert done.exists()
