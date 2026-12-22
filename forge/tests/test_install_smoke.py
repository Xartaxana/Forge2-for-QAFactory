# card: C1-8

import pytest

from forge.tools import install_smoke as s

DIGEST = "ab" * 32
V = "factory source x"
OUT = "install: new " + V + " at .light-factory/factory\nignore: x\n"
GOOD = {"version": (0, V + "\n", ""), "install --digest": (0, DIGEST + "\n", ""), "install --project": (0, OUT, ""),
        "installed": (0, V + "\n", ""), "installed journal": (0, "", "")}


def run(table, tmp_path, write=True):
    """The runner is keyed on the verb; a call whose binary lies under the project is the installed copy's."""
    expect = table.get("expect", DIGEST)
    pkg, proj = tmp_path / "pkg", tmp_path / "proj"
    exe = pkg / "bin" / "t" / "factory"
    exe.parent.mkdir(parents=True)
    exe.write_text("x")

    def runner(args, env, cwd):
        if args[0].startswith(str(proj)):
            key = "installed journal" if args[1] == "journal" else "installed"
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
    s.smoke(str(exe), V, str(pkg), str(proj), lines.append, runner, expect=expect)
    return lines


def test_green_prints_one_line_per_step(tmp_path):
    assert [x.split(":")[0] for x in run(GOOD, tmp_path)] == ["ok version", "ok digest", "ok install", "ok installed-version", "ok installed-store"]


@pytest.mark.parametrize("step,row", [("digest", {"install --digest": (0, "not a digest\n", "")}),
                                       ("install", {"install --project": (1, "", "digest differs")}),
                                       ("install", {"install --project": (0, "install: replaced " + V + " at a\n", "")}),
                                       ("install", {"install --project": (0, "install: new other-version at a\n", "")}),
                                       ("digest", {"expect": "cd" * 32}),
                                       ("version", {"version": (0, "other\n", "")}),
                                       ("installed-version", {"installed": (0, "other\n", "")}),
                                       ("installed-version", {"installed": PermissionError("not executable")}),
                                       ("installed-store", {"installed journal": (1, "", "no valid installation receipt")})])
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
    env = s.clean_env("/p")
    assert "FACTORY_STORY" not in env and env["USERPROFILE"] == env["HOME"] == "/p"
    assert not [k for k in env if k.startswith("FACTORY_")]


def boom(exc):
    def raiser(*a, **k):
        raise exc
    return raiser


@pytest.mark.parametrize("hit,code,first", [
    ("host_row", 2, "cannot judge: no Go"),
    ("none", 2, "this host has no row"),
    ("refused1", 1, "FAIL package: x"),
    ("refused2", 2, "FAIL package: y"),
    ("smoke", 1, "FAIL digest: "),
    ("windows", 0, "install smoke green"),
    (None, 0, "install smoke green")])
def test_main_exit_codes(monkeypatch, tmp_path, capsys, hit, code, first):
    """main() is driven from outside: the assembler and the smoke steps are replaced; the fake package checks its contract."""
    cfg = tmp_path / "cfg.json"
    cfg.write_text("{}")
    row = {"goos": "linux", "goarch": "amd64"}
    if hit == "windows":
        row = {"goos": "windows", "goarch": "amd64", "suffix": ".exe"}
    calls, seen = [], []

    def package(c, out):
        assert not out.exists()
        exe = out / "bin" / s.fb.filename(row)
        exe.parent.mkdir(parents=True)
        (out / "START.md").write_text("s")
        exe.write_text("x")
        calls.append(out)
        if hit == "refused1":
            raise s.fb.PackageRefused(1, "x")
        if hit == "refused2":
            raise s.fb.PackageRefused(2, "y")
        return DIGEST

    def smoke(binary, version, pkg, proj, say, runner=None, expect=None):
        seen.append((binary, expect))
        if hit == "smoke":
            raise s.Failed("digest", "bad")
    monkeypatch.setattr(s.fb, "CONFIG", cfg)
    monkeypatch.setattr(s.fb, "source_hash", lambda: DIGEST)
    monkeypatch.setattr(s.fb, "version_line", lambda d: V)
    monkeypatch.setattr(s.fb, "host_row", boom(OSError("no go")) if hit == "host_row" else lambda c: None if hit == "none" else row)
    monkeypatch.setattr(s.fb, "package", package)
    monkeypatch.setattr(s, "smoke", smoke)
    assert s.main() == code
    out = capsys.readouterr()
    assert first in (out.err if hit in ("host_row", "none") else out.out)
    if hit in (None, "windows", "smoke"):
        assert len(calls) == 1 and seen[0][1] == DIGEST
    if hit == "windows":
        assert seen[0][0].replace("\\", "/").endswith("bin/windows-amd64/factory.exe")
