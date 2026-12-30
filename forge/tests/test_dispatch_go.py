# card: L-705ZSB
"""dispatch_go.py through dispatch.main. expected from: retro sweep F8, F10-F12, bd3b7f8f, forge/CLOUD.md, factory/go.mod's `toolchain`."""
import pytest

from test_token_tools import BASE, keyed, put, seeded
import dispatch  # on sys.path through test_token_tools

REL, PIN = "forge/tools/dispatch_go.py", "go 1.26.0\n\ntoolchain go9.9.9 // pin\n"


def new(root, capsys, role, path, dod="python -B x.py"):
    seeded(root)
    keyed(root, dispatch_module=REL)
    put(root, REL, b"from dispatch_go import duty, facts")  # the tool of this tree, so its coverage is counted
    args = [*BASE, "--unknowns", "none -- t", "--memory", "not searched: t", "--owns", path + " (new)"]
    args[2], args[args.index("--dod") + 1] = role, "`%s`" % dod
    assert dispatch.main(["--root", str(root)] + args) == 0
    return capsys.readouterr().out


@pytest.mark.parametrize("role,path,remote,mod,go,pin", [
    ("designer", "x.go", "", PIN, 0, 0), ("critic", "x.go", "true", PIN, 0, 1), ("scout", "x.py", " TRUE", PIN, 0, 0), ("builder", "x.go", "true", PIN, 1, 1),
    ("builder", "factory/tools/p", "", PIN, 1, 0), ("builder", "bakery/x.py", "", PIN, 0, 0), ("builder", "x.py", "true", PIN, 0, 0),
    ("builder", "x.go", "true", "go 1.26.0\n", 1, 0), ("builder", "x.go", "true", None, 1, 0), ("builder", "x.go", "true", PIN + "toolchain go8\n", 1, 0)])
def test_go_duty_and_toolchain_words(tmp_path, capsys, monkeypatch, role, path, remote, mod, go, pin):
    monkeypatch.setenv("CLAUDE_CODE_REMOTE", remote)
    mod and put(tmp_path, "factory/go.mod", mod.encode())
    out = new(tmp_path, capsys, role, path)
    line = next(r for r in out.splitlines() if r.startswith("duties: "))
    assert line.count("cyclomatic after your last Go edit") == go and line.count("GOTOOLCHAIN=go9.9.9 stands before factory_build.py") == pin == out.count("GOTOOLCHAIN"), out
    at = [i for w in ("; cloud host: ", "; GOTOOLCHAIN=", "; run python -B forge/tools/go_checks.py") if (i := line.find(w)) >= 0]
    assert not remote or at == sorted(at), line  # the module's words follow the cloud words


@pytest.mark.parametrize("path,dod,n", [("factory/tools/a.go", "go -C factory test ./tools/x", 1), ("factory/tools/a.go", "go test ./cmd/factory ./tools/x", 0),
    ("factory/tools/a.go", "go test ./...", 0), ("factory/tools/a.go", "go test -run 'A|B' './cmd/...'", 0), ("factory/tools/a_test.go", "go test ./tools/x", 0), ("bakery/own.go", "go test ./tools/x", 0)])
def test_go_test_line(tmp_path, capsys, path, dod, n):
    assert new(tmp_path, capsys, "builder", path, dod).count("run the changed packages too") == n
