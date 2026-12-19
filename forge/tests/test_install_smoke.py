# card: C1-8
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import install_smoke as s  # noqa: E402

DIGEST = "ab" * 32
V = "factory source x"
OUT = "install: new " + V + " at .light-factory/factory\nignore: x\n"
GOOD = {"version": (0, V + "\n", ""), "install --digest": (0, DIGEST + "\n", ""), "install --project": (0, OUT, ""),
        "installed": (0, V + "\n", "")}


def run(table, tmp_path, write=True):
    """The runner is keyed on the verb; a call whose binary lies under the project is the installed copy's."""
    pkg, proj = tmp_path / "pkg", tmp_path / "proj"
    exe = pkg / "bin" / "t" / "factory"
    exe.parent.mkdir(parents=True)
    exe.write_text("x")

    def runner(args, env, cwd):
        if args[0].startswith(str(proj)):
            key = "installed"
        else:
            key = " ".join(args[1:3]) if args[1] == "install" else args[1]
            key = "install --project" if "--project" in args else key
        if key == "install --project" and write:
            (proj / ".light-factory" / "factory" / "bin" / "t").mkdir(parents=True)
            (proj / ".light-factory" / "factory" / "bin" / "t" / "factory").write_text("x")
        row = table[key]
        if isinstance(row, Exception):
            raise row
        return row
    lines = []
    s.smoke(str(exe), V, str(pkg), str(proj), lines.append, runner)
    return lines


def test_green_prints_one_line_per_step(tmp_path):
    assert [x.split(":")[0] for x in run(GOOD, tmp_path)] == ["ok version", "ok digest", "ok install", "ok installed-version"]


@pytest.mark.parametrize("step,row", [("digest", {"install --digest": (0, "not a digest\n", "")}),
                                       ("install", {"install --project": (1, "", "digest differs")}),
                                       ("install", {"install --project": (0, "install: replaced " + V + " at a\n", "")}),
                                       ("install", {"install --project": (0, "install: new other-version at a\n", "")}),
                                       ("version", {"version": (0, "other\n", "")}),
                                       ("installed-version", {"installed": (0, "other\n", "")}),
                                       ("installed-version", {"installed": PermissionError("not executable")})])
def test_failure_names_the_step(tmp_path, step, row):
    with pytest.raises(s.Failed) as exc:
        run({**GOOD, **row}, tmp_path)
    assert exc.value.step == step


def test_missing_installed_binary_is_named(tmp_path):
    with pytest.raises(s.Failed) as exc:
        run(GOOD, tmp_path, write=False)
    assert exc.value.step == "installed-binary"


def test_session_factory_env_is_dropped_and_home_is_inside(monkeypatch):
    monkeypatch.setenv("FACTORY_STORY", "1")
    env = s.clean_env("/p", DIGEST)
    assert "FACTORY_STORY" not in env and env["USERPROFILE"] == env["HOME"] == "/p"
    assert env["FACTORY_SAFE_COPY"] == "/p" and s.clean_env("/p", DIGEST)["FACTORY_TRUST_SHA256"] == DIGEST
