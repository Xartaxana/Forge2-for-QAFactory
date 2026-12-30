# card: L-130 (C2)
"""The rows of the Codex adapter that need the exam's launcher arm.py; the rest is forge/tests/test_codex_arm.py."""
import argparse
import contextlib
import io
import json
import re
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "measure" / "tools"))
sys.path.insert(1, str(ROOT / "forge" / "tests"))
import arm
import test_codex_arm  # puts forge/tools on the path
import codex_arm

world, template = test_codex_arm.world, test_codex_arm.template  # the adapter's own world, by assignment
TOOLS = ROOT / "measure" / "tools"


def spec(world, scenario):
    command = [sys.executable, "-B", "-c", test_codex_arm.WRAP,
               *world.argv(scenario, "{model}", "{effort}", "{role_file}")]
    shapes = json.loads((TOOLS.parent / "seeded" / "arms.yaml").read_text(encoding="utf-8"))["shapes"]
    spec = {"command": command, "version_command": [sys.executable, "-c", "print('v')"], "text_key": "result",
            "models_key": "modelUsage", "model": "m-1", "role": "builder", "run": "r", "arm": "bare", "tree": "t",
            "task": "k", "rules_bundle": "b", "effort": "medium", "shape": shapes["modelUsage"]}
    path = world.log.parent / "spec.json"
    path.write_text(json.dumps(spec))
    return str(path)


@pytest.mark.parametrize("scenario,reported", [("ok", None), ("other", "other-model"), ("two", "m-1, other-model"),
                                               ("reroute", "m-1, other-model")])
def test_launch_scores_only_the_ids_of_the_records_and_the_reroute(world, capsys, scenario, reported):
    path, out = spec(world, scenario), str(world.log.parent / "out")
    argv = ["launch", "--task", str(world.tree), "--spec", path, "--out", out]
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
        assert arm.collect(argparse.Namespace(spec=path, out=out)) == 0
        row = json.loads(capsys.readouterr().out)
        assert str(row["tokens"]["m-1"]).startswith("unmeasured") and row["price"].startswith("unmeasured")
