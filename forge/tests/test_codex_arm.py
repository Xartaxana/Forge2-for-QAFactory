# card: L-130 (C2)
"""The Codex adapter of the exam; expected values: spec 20261224-codex-exam-adapter parts 1 to 7 with revision r3, card C2.

Not shown here: that Codex behaves like fixtures/fake_codex.py. The served model is not proven (branch B, the mark);
isolation, tools and effort rest on probes P5 to P8 and on the per-run proofs."""
import argparse
import contextlib
import hashlib
import io
import json
import os
import re
import shutil
import subprocess
import sys
import time
from pathlib import Path

import pytest

TOOLS = Path(__file__).resolve().parents[2] / "measure" / "tools"
FAKE = str(Path(__file__).parent / "fixtures" / "fake_codex.py")
sys.path.insert(0, str(TOOLS))
import arm
import codex_arm

ROLE = ".claude/agents/builder.md"
# spec G3: the fake's bundled catalog with every entry in direct tool mode, by json.dumps with default separators, no extra key
DIRECT = json.dumps({"models": [{"slug": "m-1", "tool_mode": "direct", "supports_search_tool": False, "apply_patch_tool_type": None,
                                 "multi_agent_version": None, "experimental_supported_tools": []}]})
SHA = hashlib.sha256(DIRECT.encode("ascii")).hexdigest()
# the real-process row: the pin of the stand-in's catalog, the one value a child cannot take by patch
WRAP = "import sys; sys.path.insert(0, %r); import codex_arm; codex_arm.CATALOG_SHA256 = %r; sys.exit(codex_arm.main(sys.argv[1:]))" % (
    str(TOOLS), SHA)


@pytest.fixture(scope="module")
def template(tmp_path_factory):
    tree = tmp_path_factory.mktemp("template")
    (tree / ".claude" / "agents").mkdir(parents=True)
    (tree / ROLE).write_text("---\nmodel: x\neffort: high\n---\nROLE BODY\n")
    (tree / "CLAUDE.md").write_text("RULES\n")
    (tree / "task.md").write_text("TASK\n")
    for args in (["init", "-q"], ["add", "-A"], ["-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "t"]):
        subprocess.run(["git", *args], cwd=tree, check=True, capture_output=True)
    return tree


def direct_catalog(exe, folder):
    path = Path(folder, "catalog.json")
    path.write_text(DIRECT)
    return path.as_posix(), SHA


class World:
    def __init__(self, template, base, patch):
        self.tree, self.home, self.log = base / "tree", base / "home", base / "fake.log"
        shutil.copytree(template, self.tree)
        self.home.mkdir()
        (base / "bin").mkdir()
        claude = base / "bin" / ("claude.bat" if os.name == "nt" else "claude")
        claude.write_text("@echo 9.9.9\n" if os.name == "nt" else "#!/bin/sh\necho 9.9.9\n")
        claude.chmod(0o755)
        patch.setenv("PATH", str(claude.parent) + os.pathsep + os.environ["PATH"])
        patch.setenv("FAKE_LOG", str(self.log))
        patch.setattr(codex_arm, "SETTLE", 0.02)
        patch.setattr(codex_arm, "CATALOG_SHA256", SHA)
        self.real_version_of = codex_arm.version_of  # the two version reads a session are a process each
        patch.setattr(codex_arm, "version_of", lambda argv, env: codex_arm.PROVEN_VERSION)
        self.real_catalog = codex_arm.catalog  # a process a session too
        patch.setattr(codex_arm, "catalog", direct_catalog)
        patch.chdir(self.tree)
        self.patch = patch

    def argv(self, scenario, model="m-1", effort="medium", role=None):
        return ["session", "--exe", sys.executable, "--exe", FAKE, "--exe", scenario, "--home", str(self.home),
                "--model", model, "--effort", effort, "--role-file", str(role or self.tree / ROLE)]

    def run(self, scenario, *more, **named):
        """(exit code, the printed document)."""
        with contextlib.redirect_stdout(io.StringIO()) as out:
            code = codex_arm.main(self.argv(scenario, **named) + list(more))
        return code, json.loads(out.getvalue())

    def requests(self):
        return [json.loads(x) for x in self.log.read_text().splitlines()] if self.log.exists() else []

    def spec(self, scenario):
        command = [sys.executable, "-B", "-c", WRAP,
                   *self.argv(scenario, "{model}", "{effort}", "{role_file}")]
        shapes = json.loads((TOOLS.parent / "seeded" / "arms.yaml").read_text(encoding="utf-8"))["shapes"]
        spec = {"command": command, "version_command": [sys.executable, "-c", "print('v')"], "text_key": "result",
                "models_key": "modelUsage", "model": "m-1", "role": "builder", "run": "r", "arm": "bare", "tree": "t",
                "task": "k", "rules_bundle": "b", "effort": "medium", "shape": shapes["modelUsage"]}
        path = self.log.parent / "spec.json"
        path.write_text(json.dumps(spec))
        return str(path)


@pytest.fixture
def world(template, tmp_path, monkeypatch):
    return World(template, tmp_path, monkeypatch)


def status(code, doc):
    spec = {"model": "m-1", "text_key": "result", "models_key": "modelUsage"}
    return arm.outcome(spec, code, json.dumps(doc))[0]


@pytest.mark.parametrize("scenario,reported", [("ok", None), ("other", "other-model"), ("two", "m-1, other-model"),
                                               ("reroute", "m-1, other-model")])
def test_launch_scores_only_the_ids_of_the_records_and_the_reroute(world, capsys, scenario, reported):
    spec, out = world.spec(scenario), str(world.log.parent / "out")
    argv = ["launch", "--task", str(world.tree), "--spec", spec, "--out", out]
    if scenario == "ok":  # one row through real processes and the real tool server, the settle wait included
        row = json.loads(subprocess.run([sys.executable, "-B", str(TOOLS / "arm.py"), *argv], capture_output=True,
                                        check=True).stdout)
    else:
        def here(command, cwd, env=None):
            if "session" not in command:
                return 0, "v"
            with contextlib.redirect_stdout(io.StringIO()) as printed:
                return codex_arm.main(command[command.index("session"):]), printed.getvalue()
        world.patch.setattr(arm, "run_cmd", here)
        arm.main(argv)
        row = json.loads(capsys.readouterr().out)
    want = "measured" if reported is None else "unmeasured: model (row m-1, reported %s)" % reported
    assert row["status"] == want
    if scenario == "ok":  # section 7: the success line, then `collect` on it
        line = (Path(out) / "raw.txt").read_text()
        assert line.isascii() and line.count("\n") == 1 and re.search(r'"permission_denials":\[\{', line)
        assert arm.strict_loads(line)["harness"]["serving"] == "requested, not reported"
        capsys.readouterr()
        assert arm.collect(argparse.Namespace(spec=spec, out=out)) == 0
        row = json.loads(capsys.readouterr().out)
        assert str(row["tokens"]["m-1"]).startswith("unmeasured") and row["price"].startswith("unmeasured")


def test_a_session_whose_tools_came_late_is_proven_and_says_so(world):  # late-tools spec part 4, rows 1 and 9
    for scenario, late in (("late", True), ("plain", False), ("late-bare", True)):
        code, doc = world.run(scenario)
        assert (code, doc["result"], doc["harness"]["calls"], doc["harness"]["tools_late"]) == (0, "OK", 2, late), doc


def nothing(world):
    pass


@pytest.mark.parametrize("number,scenario,setup", [
    (10, "ok", lambda w: (w.tree / "task.md").unlink()),
    (10, "ok", lambda w: (w.tree / "task.md").write_text(" \n")),
    (10, "ok", lambda w: (w.home / "paused.json").write_text("{")),
    (12, "ok", lambda w: (w.home / "config.toml").write_text("[a]\nb = 1\n")),
    (12, "ok", lambda w: (w.home / ".tmp").mkdir()),
    (12, "ok", lambda w: (w.home / "AGENTS.md").write_text("x")),
    (13, "version", nothing), (13, "version-after", nothing), (13, "catalog", nothing),
    (15, "exit1", nothing), (15, "failed", nothing), (15, "error-item", nothing),
    (16, "garbage", nothing), (16, "empty", nothing), (16, "bad-reroute", nothing),
    (17, "type", nothing), (17, "foreign", nothing), (17, "count", nothing), (17, "no-server", nothing),
    (17, "subagent", nothing), (17, "broken-new", nothing), (17, "code-mode", nothing), (17, "no-sent", nothing),
    (18, "no-session", nothing), (18, "doubled", nothing),
    (19, "no-last-usage", nothing), (19, "no-group-usage", nothing),
    (15, "stale", nothing),  # a full window whose reset has passed is no limit
    (15, "stale-other", nothing),  # .. nor with the limit type set and another window, not full, still ahead
    (23, "full-window", nothing), (23, "reached", nothing),
    (20, "kind", nothing), (20, "no-kinds", nothing), (20, "assistant-kind", nothing), (20, "deferred", nothing),
    (21, "effort", nothing), (22, "blank", nothing),
    (24, "dirty", nothing), (24, "plain", lambda w: (w.tree / "left.txt").write_text("x")),
    (17, "late-unused", nothing), (17, "functions", nothing), (17, "late-third", nothing), (17, "late-tool", nothing),
    (20, "late-user", nothing), (20, "late-kinds", nothing), (20, "end-message", nothing),
    (17, "late-order", nothing), (17, "late-early", nothing), (20, "full-message", nothing),
])
def test_each_failure_has_its_exit_and_never_scores(world, number, scenario, setup):
    setup(world)
    if number == 13:
        world.patch.setattr(codex_arm, "version_of", world.real_version_of)
        world.patch.setattr(codex_arm, "catalog", world.real_catalog)
    code, doc = world.run(scenario)
    assert (code, doc["error"]["exit"]) == (number, number), doc
    assert status(code, doc) != "measured"


def test_bad_argv_and_unproved_effort(world):
    assert world.run("ok", effort="high")[0] == 11
    assert world.run("ok", "--no-such-flag")[0] == 10
    assert world.requests() == []


def test_prompt_and_environment(world):
    world.patch.setattr(codex_arm, "catalog", world.real_catalog)  # G3's placement, and a second session in a used home
    for name in ("CLAUDE_X", "forge_x", "Codex_X", "OPENAI_X"):
        world.patch.setenv(name, "1")
    assert world.run("plain")[0] == 0
    (world.tree / "CLAUDE.md").unlink()
    subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qam", "bare"], check=True)
    assert world.run("plain")[0] == 0  # a second session in the same home
    full, bare = world.requests()
    assert full["prompt"] == "RULES\n---\nROLE BODY\n---\nTASK\n"
    assert bare["prompt"] == "ROLE BODY\n---\nTASK\n"
    assert not any("TASK" in word for word in full["argv"])
    prefixed = [n for n in full["env"] if n.upper().startswith(("CLAUDE", "FORGE", "CODEX", "OPENAI"))]
    assert prefixed == ["CODEX_HOME"]
    # G3: the generated catalog lies outside the tree and the home, and is gone after the run
    models = Path(next(json.loads(w.split("=", 1)[1]) for w in full["argv"] if w.startswith("model_catalog_json=")))
    assert not models.exists() and world.tree not in models.parents and world.home not in models.parents


def test_leftovers_of_a_killed_run_do_not_stop_the_next(world):
    sessions = world.home / "sessions" / "2026" / "12" / "24"
    sessions.mkdir(parents=True)
    (sessions / "rollout-1-killed.jsonl").write_text('{"type": "session_meta", "payl')
    for name in ("goals_1.sqlite-wal", "memories_1.sqlite-shm", ".sqlite-maintenance.lock"):
        (world.home / name).write_text("")
    assert world.run("plain")[0] == 0
    (world.home / ".sqlite-maintenance.lock").write_text("x")
    assert world.run("plain")[1]["error"] == {"exit": 12, "why": "the home holds a non-empty .sqlite-maintenance.lock"}
    (world.home / ".sqlite-maintenance.lock").write_text("")
    stat, lock = os.stat, str(world.home / ".sqlite-maintenance.lock")  # a size nobody can read: a path under a file raises OSError
    world.patch.setattr(codex_arm.os, "stat", lambda p, *a, **k: stat(lock + "/x" if str(p) == lock else p, *a, **k))
    assert world.run("plain")[1]["error"] == {"exit": 12, "why": "the home holds a non-empty .sqlite-maintenance.lock"}


def test_only_an_empty_thread_lock_of_a_running_session_passes(world):
    lock = world.home / "thread-writer-locks" / "01a2aeec-4419-7670-8a31-ccd82402cb9f.lock"
    lock.parent.mkdir()
    lock.write_text("")
    assert world.run("plain")[0] == 0
    lock.write_text("x")
    assert world.run("plain")[1]["error"] == {"exit": 12, "why": "the home holds a non-empty thread-writer-locks/" + lock.name}
    lock.write_text("")  # an empty one: only its name can refuse it
    for name in (lock.stem.upper() + ".lock", "01a2aeec.lock", lock.name + ".bak"):
        lock = lock.replace(lock.with_name(name))
        assert world.run("plain")[1]["error"] == {"exit": 12, "why": "the home holds thread-writer-locks/" + name}


@pytest.mark.parametrize("head,rest,want", [  # a parallel session's file, then (exit, waits for its first line)
    ('{"type": "session_meta", "payload": {}}\n{"ty', "", (0, 0)), ('{"type": "session_meta", ', '"payload": {}}\n', (0, 1)),
    ('{"type": "session_meta", ', "", (17, 1)), ('{"type": "x", "payload": {}}\n', "", (17, 0))])
def test_a_parallel_sessions_file_is_read_to_its_first_line(world, head, rest, want):
    other, waits = world.home / "sessions" / "2026" / "12" / "25" / "rollout-9-parallel.jsonl", []
    run, check, patch = codex_arm.run_child, codex_arm.sub_agent, world.patch.setattr
    def armed(*a):  # the file's writer goes on during the check's own wait
        patch(codex_arm.time, "sleep", lambda seconds: waits.append(other.write_text(head + rest)))
        return check(*a)
    patch(codex_arm, "run_child", lambda *a: (run(*a), other.write_text(head))[0])
    patch(codex_arm, "sub_agent", armed)
    assert (world.run("plain")[0], len(waits)) == want


@pytest.mark.parametrize("owner,call,name,text,becomes,want", [  # at our call a neighbour removes the file, or ends writing it
    (codex_arm.os, "stat", ".sqlite-maintenance.lock", "", None, 0), (codex_arm.os, "remove", "refused.json", "", None, 0),
    (codex_arm.Path, "read_bytes", "paused.json", '{"reset": 1}', None, 0),
    (codex_arm.time, "sleep", "paused.json", "", '{"reset": "unknown"}', 23)])
def test_a_file_a_neighbour_changes_under_us_is_no_failure(world, owner, call, name, text, becomes, want):
    path, real = world.home / name, getattr(owner, call)
    path.write_text(text)
    def neighbour(p, *a, **k):
        if becomes:
            path.write_text(becomes)
        elif str(p) == str(path) and os.path.lexists(path):
            os.unlink(p)
        return real(p, *a, **k)
    world.patch.setattr(owner, call, neighbour)
    assert world.run("plain")[0] == want


@pytest.mark.parametrize("line,why", [
    ({"item": {"type": "x_new"}}, "item type 'x_new'"),
    ({"item": {"type": "x" * 200}}, "item type '%s..." % ("x" * 56)),  # arm.shown: 60 characters of the text, not the value
    ({"item": {"type": chr(0x200b) * 61}}, "item type '%s%su..." % ((chr(92) + "u200b") * 9, chr(92))),
    ({"item": {"type": {"k": "v"}}}, "item type a dict"),
    ({"item": {"type": 7}}, "item type a int"),
    ({"item": {}}, "item type none"),
    ({"type": "x_line"}, "line type 'x_line'"),
])
def test_an_unknown_type_is_named_in_the_refusal(world, line, why):
    real = codex_arm.run_child
    added = json.dumps({"type": "item.completed", **line}).encode("ascii") + b"\n"
    world.patch.setattr(codex_arm, "run_child", lambda *a: (lambda code, out, capped: (code, out + added, capped))(*real(*a)))
    assert world.run("plain") == (16, {"error": {"exit": 16, "why": "unknown " + why}})


def test_version_line(world, capsys, tmp_path):
    world.patch.setattr(codex_arm, "version_of", world.real_version_of)
    world.patch.setattr(codex_arm, "catalog", world.real_catalog)
    argv = ["version", *world.argv("ok")[1:9]]

    def line(args=argv):
        code = codex_arm.main(args)
        return code, capsys.readouterr().out

    code, first = line()
    assert code == 0 and re.fullmatch(r"codex-cli 0\.179\.0 \| 9\.9\.9 \| adapter [0-9a-f]{12} \| catalog %s \| home none\n" % SHA[:12], first)
    changed = tmp_path / "tree_tools.py"
    changed.write_bytes((TOOLS / "tree_tools.py").read_bytes() + b"\n")
    world.patch.setattr(codex_arm, "TREE_TOOLS", str(changed))
    assert line()[1] != first
    for scenario in ("version", "catalog"):
        assert line(["version", *world.argv(scenario)[1:9]]) == (13, "")
    world.patch.setenv("PATH", str(tmp_path / "nowhere"))
    assert line() == (13, "")


def test_cap_ends_the_process_tree(world):
    world.patch.setattr(codex_arm, "CAP", 2)
    assert world.run("hang")[0] == 14
    beat = Path(str(world.log) + ".beat")
    size = beat.stat().st_size
    time.sleep(0.3)
    assert size and beat.stat().st_size == size


def test_probe_always_exits_3(world):
    code, doc = world.run("kind", "--probe", "isolation-off")
    assert (code, doc["result"]) == (3, "OK")
    assert not any("project_doc_max_bytes" in w for w in world.requests()[0]["argv"])
    (world.tree / "left.txt").write_text("x")
    assert world.run("ok", "--probe", "reach")[1]["result"] == "OK"
    code, doc = world.run("kind", "--probe", "reach")
    assert (code, doc["error"]["exit"]) == (3, 20)


def test_limit_pauses_and_two_refusals_pause(world):
    paused, refused = world.home / "paused.json", world.home / "refused.json"
    assert world.run("limit")[0] == 23
    mark = json.loads(paused.read_text())
    assert mark["model"] == "m-1" and mark["reset"] > time.time()
    assert world.run("plain")[0] == 23 and len(world.requests()) == 1
    paused.write_text(json.dumps({**mark, "reset": 1}))
    assert world.run("silent")[0] == 23  # no session of its own: the earlier session file shows the limit
    paused.write_text(json.dumps({**mark, "reset": 1}))
    assert world.run("plain")[0] == 0 and not paused.exists()  # the relaunched run removes it
    assert world.run("exit1")[0] == 15 and refused.exists() and not paused.exists()
    assert world.run("plain")[0] == 0 and not refused.exists()
    assert world.run("exit1")[0] == 15
    assert world.run("plain", effort="high")[0] == 11 and refused.exists()  # no child ran: the first refusal stands
    assert world.run("exit1")[0] == 15 and not refused.exists()
    assert json.loads(paused.read_text())["reset"] == "unknown"
    sent = len(world.requests())
    assert world.run("plain")[0] == 23 and len(world.requests()) == sent
