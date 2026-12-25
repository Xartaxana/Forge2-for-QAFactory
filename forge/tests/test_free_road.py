# card: L-653CWD
"""The road launchers start the harness prepare recorded.
expected from: dispatch t-11047JHC fix round, edge (b): argv[0] is the recorded path; an old record keeps its argv; a gone path refuses."""
import importlib
import io
import json
import pathlib
import subprocess
import sys
import types

import pytest

ROOT = pathlib.Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "measure" / "free-path" / "road"))
lens, stages = map(importlib.import_module, ("lens", "stages"))


@pytest.mark.parametrize("recorded", [True, False, "gone"])
@pytest.mark.parametrize("site", ["run", "lead", "lens"])
def test_a_road_launch_starts_the_recorded_harness(tmp_path, monkeypatch, capsys, site, recorded):
    exe, started, out = tmp_path / "\u00e9 \u2192" / "claude.cmd", [], tmp_path / "to"
    exe.parent.mkdir(), exe.write_text(""), (tmp_path / "prompt.md").write_text("go")
    prep = {"work": "w", "harness": ["claude", "-p"], "mcp_config": "c", **({"harness_exe": str(exe)} if recorded else {})}
    (tmp_path / "prepare.json").write_text(json.dumps(prep, ensure_ascii=False), encoding="utf-8")
    if recorded == "gone":
        exe.unlink()
    monkeypatch.setattr(subprocess, "run", lambda argv, **kw: started.append(argv) or subprocess.CompletedProcess(argv, 0))
    monkeypatch.setattr(subprocess, "Popen", lambda argv, **kw: started.append(argv) or types.SimpleNamespace(stdin=io.BytesIO()))
    monkeypatch.setattr(sys, "argv", ["x", "--repo", str(ROOT)] + (["--from", str(tmp_path), "--to", str(out), "--pages", "manual-pass", "--model", "m"]
                                                                 if site == "lens" else ["--arm", str(tmp_path), "--knowledge", "k"]))
    if recorded == "gone":
        assert (lens if site == "lens" else stages).main() == 2 and "recorded by prepare and gone" in capsys.readouterr().out
        assert not started and not out.exists() and not (tmp_path / "stages").exists()
        return
    if site == "lens":
        assert lens.main() == 0
    elif site == "run":
        stages.Runner(str(tmp_path), prep, "m").run("s", "t")
    else:
        stages.AgentRunner(str(tmp_path), prep, "m", "r").launch()
    assert started[-1] == [str(exe) if recorded else "claude", "-p", "--model", "m", "--mcp-config", "c"]
