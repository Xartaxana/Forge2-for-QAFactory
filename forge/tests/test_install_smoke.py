# card: C1-8
import sys
from pathlib import Path

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import install_smoke as s  # noqa: E402

DIGEST = "ab" * 32


def stub(table):
    """A runner keyed on the verb after the binary: ('version'|'install --digest'|'install --project') -> (code, out, err)."""
    def runner(args, env, cwd):
        key = " ".join(args[1:3]) if args[1] == "install" else args[1]
        return table[key[:len("install --project")] if "--project" in args else key]
    return runner


GOOD = {"version": (0, "factory source x\n", ""), "install --digest": (0, DIGEST + "\n", ""),
        "install --project": (0, "", "")}


def run(table, tmp_path):
    bin_dir = tmp_path / "pkg" / "bin" / "t"
    bin_dir.mkdir(parents=True)
    exe = bin_dir / "factory"
    exe.write_text("x")
    inst = tmp_path / "proj" / ".light-factory" / "factory" / "bin" / "t"
    inst.mkdir(parents=True)
    (inst / "factory").write_text("x")
    lines = []
    s.smoke(str(exe), "factory source x", str(tmp_path / "pkg"), str(tmp_path / "proj"), lines.append, stub(table))
    return lines


def test_green_prints_one_line_per_step(tmp_path):
    assert [x.split(":")[0] for x in run(GOOD, tmp_path)] == ["ok version", "ok digest", "ok install", "ok installed-version"]


@pytest.mark.parametrize("step,row", [("digest", {"install --digest": (0, "not a digest\n", "")}),
                                       ("install", {"install --project": (1, "", "digest differs")}),
                                       ("version", {"version": (0, "other\n", "")})])
def test_failure_names_the_step(tmp_path, step, row):
    with pytest.raises(s.Failed) as exc:
        run({**GOOD, **row}, tmp_path)
    assert exc.value.step == step


def test_env_is_clean_and_home_is_inside():
    env = s.clean_env("/p", DIGEST)
    assert env["FACTORY_SAFE_COPY"] == "/p" and env["FACTORY_TRUST_SHA256"] == DIGEST and env["HOME"] == "/p"
