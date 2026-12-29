# card: L-677NVY
"""The writers model tied to the tools: the traces replayed on the real tools and git, the red a missing protection gives,
the replayer's refusals."""
import glob
import importlib.util
import json
import os

import pytest

FORGE = os.path.dirname(os.path.dirname(__file__))
SPEC = importlib.util.spec_from_file_location("replay", os.path.join(FORGE, "tools", "replay.py"))
replay = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(replay)

FOLDER = os.path.join(FORGE, "models", "writers", "traces")
NAMES = sorted(os.path.basename(p)[:-5] for p in glob.glob(os.path.join(FOLDER, "*.json")))
# expected from: section 5 of forge/specs/20261226-writers-protocol-spec-ties.md, the column "without the protection"
UNPROTECTED = [("hold-nolock", "lock", "step 1"), ("life-nolock", "lock", "step 1"), ("notag", "tag", "step 3")]


def call(do, session, **more):
    return dict({"do": do, "root": "a", "session": session, "text": do + " " + session}, **more)


def made(name, steps):
    return {"schema": "trace/1", "name": name, "says": "s", "off": "none", "roots": ["a", "b"], "steps": steps}


# expected from: section 6 of the spec, row T4; a held record refuses every write that is no take-over (worklist.py, B14)
WRONG = [
    ("take-of-held", [call("take", "s1", exit=0), call("take", "s2", exit=0)], "step 2 "),
    ("note-that-passes", [call("note", "s1", exit=2)], "step 1 "),
    ("all-refused", [call("take", "s1", exit=0), {"do": "together", "how": "at_once", "ok_min": 2,
                     "calls": [call("note", "s2"), call("note", "s3")]}], "step 2 (together): 0 calls exited 0, at least 2 expected"),
    ("record-differs", [call("take", "s1", exit=0), {"do": "record", "root": "a", "holds": {"state": "open"}}], "step 2 "),
    ("entry-missing", [call("take", "s1", exit=0), {"do": "entries", "root": "a", "match": {"to": "in_work"}, "count": 2}], "step 2 "),
    ("word-forbidden", [call("take", "s1", exit=0), call("take", "s2", exit=2, lacks=["is held"])], "step 2 "),
    ("word-absent", [call("take", "s1", exit=0), call("take", "s2", exit=2, says=["no such word"])], "step 2 "),
    ("one-base-not-two", [call("note", "s1", exit=0), call("note", "s2", root="b", exit=0),
                          {"do": "merge", "root": "a", "from": "b", "bases": 2, "exit": 0}], "step 3 "),
    ("note-never-merged", [call("note", "s1", exit=0), call("note", "s2", root="b", exit=0),
                           {"do": "kept", "root": "a", "from": ["a", "b"]}], "step 3 "),
    ("same-text-never-merged", [call("note", "s1", text="free", exit=0), call("note", "s2", root="b", text="free", exit=0),
                                {"do": "kept", "root": "a", "from": ["b"]}], "step 3 "),
    ("text-by-reference", [call("note", "s2", root="b", text="see s2", exit=0, **{"as": "n"}),
                           call("note", "s2", root="b", text="$n.session", exit=0),
                           {"do": "merge", "root": "a", "from": "$n.commit", "bases": 1, "exit": 0},
                           {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
    ("take-hides-note", [call("take", "s2", root="b", text="s2", exit=0, **{"as": "n"}),
                         {"do": "merge", "root": "a", "from": "$n.commit", "bases": 1, "exit": 0},
                         call("note", "s2", root="b", text="$n.session", exit=0), {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
    ("tool-entry-hides-note", [call("add", "s2", root="b", exit=0, **{"as": "r"}),
                               {"do": "merge", "root": "a", "from": "$r.commit", "bases": 1, "exit": 0},
                               call("note", "s2", root="b", text="number by s2", id="$r.id", exit=0),
                               {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
    ("add-of-one-id", [call("add", "s1", text="one", exit=0), call("add", "s2", root="b", text="one", exit=0),
                       {"do": "kept", "root": "a", "from": ["b"]}], "step 3 "),
    ("held-already", [call("note", "s1", exit=0), {"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 0}], "step 2 "),
    ("nothing-to-keep", [call("note", "s1", exit=0), {"do": "kept", "root": "a", "from": ["b"]}], "step 2 "),
    ("no-line-to-read", [{"do": "read_order", "root": "a", "task": "t-8"}], "step 1 "),
]
WRONG_OFF = {"add-of-one-id": "tag"}  # adds of two sessions meet in one id only with the tag out


def loaded(path):
    trace, problems = replay.load_trace(str(path))
    assert problems == []
    return trace


@pytest.fixture(scope="module")
def played(tmp_path_factory):
    """{(name, off): (verdict, text)}: one template and one pool for every replay of this file."""
    folder = tmp_path_factory.mktemp("traces")
    jobs = [(loaded(os.path.join(FOLDER, name + ".json")), "none") for name in NAMES]
    jobs += [(loaded(os.path.join(FOLDER, name + ".json")), off) for name, off, _ in UNPROTECTED]
    for name, steps, _ in WRONG:
        path = folder / (name + ".json")
        path.write_text(json.dumps(made(name, steps)), encoding="utf-8")
        jobs.append((loaded(path), WRONG_OFF.get(name, "none")))
    return {(name, off): (verdict, text) for (name, verdict, text), (_, off) in zip(replay.replay_all(jobs, 4), jobs)}


def judged(played, name, off):
    """(verdict, text); a machine too busy to start two calls in one second judged nothing: a skip there, a red row on CI."""
    verdict, text = played[name, off]
    if verdict == "not judged" and "did not land in one second" in text and not os.environ.get("CI"):
        pytest.skip(text)
    return verdict, text


@pytest.mark.parametrize("name", NAMES)
def test_traces(played, name):
    verdict, text = judged(played, name, "none")
    assert verdict == "ok", text


@pytest.mark.parametrize("name,off,step", UNPROTECTED)
def test_a_missing_protection_shows(played, name, off, step):
    verdict, text = judged(played, name, off)
    # `step 1.2 (take): a traceback`: two unlocked saves met on the one temporary file (about 1 run in 15)
    assert verdict == "RED" and text.startswith((step + " ", step + ".")), text


@pytest.mark.parametrize("name,steps,red", WRONG)
def test_red_names_the_step(played, name, steps, red):
    verdict, text = judged(played, name, WRONG_OFF.get(name, "none"))
    assert verdict == "RED" and text.startswith(red), text


TAKE = call("take", "s1", exit=0)


# expected from: section 3.3 of the spec; the rows of its section 6, T5
@pytest.mark.parametrize("roots,steps,word", [
    (["a"], [TAKE], None),
    (["a"], [{"do": "steal", "root": "a"}], "steal"),
    (["a"], [dict(TAKE, force=True)], "force"),
    (["a"], [call("take", "s1")], "exit"),
    (["a"], [dict(TAKE, id="$x.id")], "$x.id"),
    (["a", "b"], [TAKE, dict(TAKE, root="b")], "session s1"),
    (["a"], [call("take", "s1", exit=0, **{"as": "n"}), call("note", "$n.session", exit=0)], "is a reference"),
    (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 3, "exit": 0}], "`bases` 3"),
    (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 1}], "`says`"),
    (["a"], [TAKE, call("note", "s1", text="s1", exit=0), {"do": "kept", "root": "a", "from": ["a"]}], "inside another"),
    (["a"], [{"do": "distinct", "of": ["x"]}], "`of`"),
    (["a"], [{"do": "record", "root": "a", "holds": {}}], "`holds`"),
    (["a"], [{"do": "entries", "root": "a", "match": {}, "count": 2}], "`match`"),
    (["a"], [{"do": "together", "how": "at_once", "ok_min": 0, "calls": [call("note", "s1"), call("note", "s2")]}], "below 1"),
])
def test_trace_problems(roots, steps, word):
    bad = replay.trace_problems(dict(made("t", steps), roots=roots), "t")
    assert any(word in p for p in bad) if word else bad == []


def test_refused_trace_runs_nothing(tmp_path, monkeypatch, capsys):
    """expected from: section 3.3: one problem in one trace of a call and no repository is built."""
    bad = tmp_path / "bad.json"
    bad.write_text("not JSON", encoding="utf-8")
    monkeypatch.setattr(replay, "template", lambda *a: pytest.fail("a repository was built"))
    assert replay.main([os.path.join(FOLDER, "take-note.json"), str(bad)]) == 2
    assert "bad.json" in capsys.readouterr().out


def test_never_one_second_is_not_judged_and_leaves_nothing(tmp_path, monkeypatch, capsys):
    """expected from: section 4.3 (never landed is not judged) and 4.2 step 1 (the run's folder is removed)."""
    assert replay.landed([5.1, 5.9]) and not any(replay.landed(m) for m in ([5.1, 6.0], [5.1, 5.97], [5.1, None]))
    monkeypatch.setenv("TMPDIR", str(tmp_path))  # a call that drops the run's own folder leaves its lock file here
    monkeypatch.setattr(replay, "TRIES", 1)
    monkeypatch.setattr(replay, "landed", lambda marks: False)
    monkeypatch.setattr(replay.tempfile, "tempdir", str(tmp_path))
    assert replay.main([os.path.join(FOLDER, "nosession.json")]) == 2
    assert "not judged" in capsys.readouterr().out
    assert os.listdir(tmp_path) == []


def test_a_trace_not_judged_is_replayed_alone_once(monkeypatch):
    """expected from: edges E1 to E4 of dispatch t-11184YTF, the fix at the landing of L-677NVY: only a `not judged` job gets a
    second run, that result stands whatever it is, and the list keeps its order."""
    first = {"late": "not judged", "red": "RED", "never": "not judged", "fine": "ok"}
    runs = dict.fromkeys(first, 0)

    def one(bench, trace, off):
        runs[trace] += 1
        if runs[trace] == 1:
            return trace, first[trace], "first"
        return trace, "ok" if trace == "late" else "not judged", "second"

    monkeypatch.setattr(replay, "template", lambda *a: None)
    monkeypatch.setattr(replay, "replay_one", one)
    assert replay.replay_all([(name, "none") for name in first], 4) == [
        ("late", "ok", "second"), ("red", "RED", "first"), ("never", "not judged", "second"), ("fine", "ok", "first")]
    assert runs == {"late": 2, "red": 1, "never": 2, "fine": 1}


def renamed(rows, row, key, value):
    return [dict(r, **{key: value}) if r is row else r for r in rows]


def test_joint_file():
    """expected from: section 2.3 and row T3 of section 6: the file as it stands has no problem, and one fault in a copy is
    named. The faults are the positive controls of the empty answer."""
    root = os.path.dirname(FORGE)
    with open(os.path.join(FORGE, "models", "writers", "joint.json"), encoding="utf-8") as fh:
        joint = json.load(fh)
    assert replay.joint_problems(joint, root) == []
    actions, invariants, controls, traces = (joint[k] for k in ("actions", "invariants", "controls", "traces"))
    last, first = invariants[-1], actions[0]
    faults = {
        "no_such_symbol": dict(joint, actions=renamed(actions, first, "code", ["forge/tools/journal.py::no_such_symbol"])),
        "no_such_test": dict(joint, invariants=renamed(invariants, last, "tests", ["forge/tests/test_worklist.py::no_such_test"])),
        "RecordKept": dict(joint, invariants=invariants[:-1]),
        "Invented": dict(joint, invariants=invariants + [dict(last, invariant="Invented")]),
        "nosession": dict(joint, controls=controls[:-1]),
        "`controls` is": dict(joint, invariants=renamed(invariants, last, "controls", [])),
        "wrong type": dict(joint, invariants=renamed(invariants, last, "controls", [{}])),
        "nowait.json": dict(joint, traces=traces[:-1]),
        "not an object": dict(joint, traces=traces + ["row"]),
        "`says` has the wrong type": dict(joint, actions=renamed(actions, first, "says", [])),
        "exactly one of": dict(joint, controls=[dict(controls[0], trace="nowait.json", test="a::b")] + controls[1:]),
        "repeated": dict(joint, traces=traces + traces[:1]),
    }
    for name, faulty in faults.items():
        assert any(name in p for p in replay.joint_problems(faulty, root)), name


def test_joint_command_line(tmp_path, capsys):
    """expected from: sections 4.1 (exit 0 no problem, 1 a problem) and 2.3 (an absent or broken file is a problem text)."""
    assert replay.main(["--joint"]) == 0
    assert capsys.readouterr().out == ""
    path = tmp_path / "forge" / "models" / "writers" / "joint.json"
    assert replay.main(["--joint", "--tree", str(tmp_path)]) == 1
    assert str(path) in capsys.readouterr().out
    path.parent.mkdir(parents=True)
    path.write_text("not JSON", encoding="utf-8")
    assert replay.main(["--joint", "--tree", str(tmp_path)]) == 1
    assert "not JSON" in capsys.readouterr().out


def test_tree_without_the_tools_is_not_judged(tmp_path, monkeypatch, capsys):
    """expected from: section 4.1 (`--tree` without the tools: exit 2) and 4.2 step 1 (the run's folder is removed)."""
    tree, temp = tmp_path / "tree", tmp_path / "temp"
    tree.mkdir()
    temp.mkdir()
    monkeypatch.setattr(replay.tempfile, "tempdir", str(temp))
    assert replay.main(["--tree", str(tree), os.path.join(FOLDER, "take-note.json")]) == 2
    assert capsys.readouterr().out.startswith("not judged")
    assert os.listdir(temp) == []
