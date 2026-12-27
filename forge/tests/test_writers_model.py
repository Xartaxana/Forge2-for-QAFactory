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
UNPROTECTED = [("hold-nolock", "lock", "step 1 "), ("life-nolock", "lock", "step 1 "), ("notag", "tag", "step 3 ")]


def call(do, session, **more):
    return dict({"do": do, "root": "a", "session": session, "text": do + " " + session}, **more)


def made(name, steps):
    return {"schema": "trace/1", "name": name, "says": "s", "off": "none", "roots": ["a"], "steps": steps}


# expected from: section 6 of the spec, row T4; a held record refuses every write that is no take-over (worklist.py, B14)
WRONG = [
    ("take-of-held", [call("take", "s1", exit=0), call("take", "s2", exit=0)], "step 2 "),
    ("note-that-passes", [call("note", "s1", exit=2)], "step 1 "),
    ("all-refused", [call("take", "s1", exit=0), {"do": "together", "how": "at_once", "ok_min": 2,
                     "calls": [call("note", "s2"), call("note", "s3")]}], "step 2 (together): 0 calls exited 0, at least 2 expected"),
]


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
        jobs.append((loaded(path), "none"))
    return {(name, off): (verdict, text) for (name, verdict, text), (_, off) in zip(replay.replay_all(jobs, 4), jobs)}


@pytest.mark.parametrize("name", NAMES)
def test_traces(played, name):
    verdict, text = played[name, "none"]
    assert verdict == "ok", text


@pytest.mark.parametrize("name,off,step", UNPROTECTED)
def test_a_missing_protection_shows(played, name, off, step):
    verdict, text = played[name, off]
    assert verdict == "RED" and text.startswith(step), text
