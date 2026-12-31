# card: C1-8
"""C1-8: release identity, tracked bytes, mode, and local freshness."""
import json
import contextlib
import io
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from types import SimpleNamespace
from unittest import mock

from helpers import symlink_to
from forge.tools import factory_build

SOURCE = Path(__file__).resolve().parents[2]
FIXTURE_GO = r"""#!/usr/bin/env python3
import os
from pathlib import Path
import sys

if os.environ.get("GOFLAGS"):
    sys.exit("inherited GOFLAGS")
args = sys.argv[1:]
if args == ["env", "GOVERSION"] and os.environ.get("FIXTURE_GO_FAIL"):
    sys.exit("go: a\ngo: b")
elif args == ["env", "GOVERSION"]:
    print(os.environ["FIXTURE_GO_VERSION"])
elif args == ["env", "GOHOSTOS", "GOHOSTARCH"]:
    print(os.environ.get("FIXTURE_HOST", "linux amd64").replace(" ", "\n"))
elif args == ["env", "GOOS", "GOARCH"]:
    print(os.environ.get("GOOS", "linux"), os.environ.get("GOARCH", "amd64"))
elif args[0] == "build":
    if os.environ.get("FIXTURE_NO_OUTPUT"):
        sys.exit(0)
    binary = Path(args[args.index("-o") + 1])
    digest = args[args.index("-ldflags") + 1].split("main.source=")[1]
    ok = '[ -f START.md ] && [ -z "$FACTORY_STORY$FIXTURE_DIGEST_FAIL" ] && [ -z "$(find . -type l)" ]'
    link = "package unreadable: craft/link: symbolic links and special files are refused; install another approved release (x)"
    binary.write_text('#!/bin/sh\nif [ "$1" = install ]; then\n  [ -z "$FIXTURE_DIGEST_JUNK" ] || { echo not-a-digest; exit 0; }\n'
                      '  [ -z "$(find . -type l)" ] || { echo install: >&2; echo "' + link + '" >&2; exit 1; }\n  ' + ok + ' && echo ' + "a" * 64 + ' && exit 0\n  exit 3\nfi\n'
                      "echo factory source " + digest + "\n")
    binary.chmod(0o755)
else:
    sys.exit("unexpected go command")
"""


LINUX = {"goos": "linux", "goarch": "amd64"}
WIN = {"goos": "windows", "goarch": "amd64", "suffix": ".exe", "exec_bit": False}


class BuildStory(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
        for path in ("forge/tools", "factory/cmd/factory", "bin"):
            (self.root / path).mkdir(parents=True)
        shutil.copytree(SOURCE / "forge/hooks", self.root / "forge/hooks", ignore=shutil.ignore_patterns("__pycache__"))
        shutil.copy(SOURCE / "forge/tools/factory_build.py", self.root / "forge/tools")
        shutil.copy(SOURCE / "forge/factory-build.json", self.root / "forge")
        self.configure(targets=[LINUX], package=["START.md", "craft", "data", ".gitattributes"])
        for part in ("START.md", "craft/a.md", "craft/b.md", "data/x.yaml", ".gitattributes", "RULES.md"):
            (self.root / "factory" / part).parent.mkdir(exist_ok=True)
            (self.root / "factory" / part).write_text(part)
        (self.root / "factory/go.mod").write_text("module fixture\n\ngo 1.26.0\n\ntoolchain go1.26.12\n")
        (self.root / "factory/cmd/factory/main.go").write_text("source")
        go = self.root / "bin/go"
        go.write_text(FIXTURE_GO)
        go.chmod(0o755)
        self.env = os.environ.copy()
        for key in ("GOFLAGS", "GOOS", "GOARCH", "FIXTURE_NO_OUTPUT"):
            self.env.pop(key, None)
        self.env["FIXTURE_GO_VERSION"] = "go1.26.12"
        self.env["PATH"] = str(self.root / "bin") + os.pathsep + self.env["PATH"]
        self.git("init", "-q")
        self.git("config", "user.name", "Fixture")
        self.git("config", "user.email", "fixture@example.test")
        self.git("add", ".")
        self.git("commit", "-qm", "fixture")

    def tearDown(self):
        self.tmp.cleanup()

    def git(self, *args):
        return subprocess.run(["git", *args], cwd=self.root, check=True, stdout=subprocess.PIPE, stderr=subprocess.PIPE)

    def configure(self, **keys):
        path = self.root / "forge/factory-build.json"
        cfg = {**json.loads(path.read_text()), **keys}
        path.write_text(json.dumps({k: v for k, v in cfg.items() if v is not None}))

    def call(self, action, env=None):
        output, error = io.StringIO(), io.StringIO()
        loader = factory_build.importlib.machinery.SourceFileLoader
        with mock.patch.object(factory_build, "ROOT", self.root), \
             mock.patch.object(factory_build, "CONFIG", self.root / "forge/factory-build.json"), \
             mock.patch.object(factory_build.importlib.machinery, "SourceFileLoader",
                               side_effect=lambda name, path: loader(name, str(SOURCE / "forge/hooks/git/pre-push"))), \
             mock.patch.object(sys, "argv", ["factory_build.py", *(action if isinstance(action, list) else [action])]), \
             mock.patch.dict(os.environ, env or self.env, clear=True), \
             contextlib.redirect_stdout(output), contextlib.redirect_stderr(error):
            code = factory_build.main()
        return SimpleNamespace(returncode=code, out=output.getvalue(), err=error.getvalue(), stdout=output.getvalue() + error.getvalue())

    def expect(self, action, code, message, env=None):
        result = self.call(action, env)
        self.assertEqual(result.returncode, code, result.stdout)
        self.assertIn(message, result.stdout)

    def test_build_requires_new_output(self):
        # Expected from C1-8 K1, K2, K10: only an actual rebuild can prove freshness.
        self.expect("host", 0, "built")
        binary = self.root / "factory/bin/linux-amd64/factory"
        previous = binary.read_bytes()
        self.git("add", "-f", "factory/bin")
        self.git("commit", "-qm", "previous build")
        self.git("tag", "v1")
        (self.root / "factory/cmd/factory/main.go").write_text("new source")
        for action, code in (("host", 2), ("build", 1), ("check", 1)):
            with self.subTest(action=action):
                result = self.call(action, dict(self.env, FIXTURE_NO_OUTPUT="1"))
                self.assertEqual(result.returncode, code, result.stdout)
                self.assertNotIn("same", result.stdout)
                self.assertNotIn("built", result.stdout)
                self.assertEqual(binary.read_bytes(), previous)

    def test_host_ignores_external_build_settings(self):
        # Expected from C1-8: one flag set and a local executable for the actual host.
        cross = dict(self.env, GOOS="windows", GOARCH="arm64")
        self.expect("host", 0, "built", cross)
        self.assertTrue((self.root / "factory/bin/linux-amd64/factory").is_file())
        self.expect("host", 0, "fresh")

    def test_inherited_goflags(self):
        # Expected from C1-8 K1, K10: ambient dry-run flags cannot affect any Go invocation.
        env = dict(self.env, GOFLAGS="-n")
        self.expect("build", 0, "built", env)
        self.expect("host", 0, "fresh", env)
        self.git("add", "-f", "factory/bin")
        self.git("commit", "-qm", "known build")
        self.git("tag", "v1")
        self.expect("check", 0, "same", env)

    def test_release_and_host_story(self):
        # expected from: C1-8 K1-K5, K8-K10 and its test line.
        self.expect("check", 0, "not a release")
        self.expect("host", 0, "built")
        self.expect("host", 0, "fresh")
        (self.root / "factory/cmd/factory/main.go").write_text("changed")
        self.expect("host", 0, "built")
        config = self.root / "forge/factory-build.json"
        cfg = json.loads(config.read_text())
        cfg["flags"]["build"].append("-a")
        config.write_text(json.dumps(cfg))
        self.expect("host", 0, "built")
        self.expect("host", 0, "fresh")
        binary = self.root / "factory/bin/linux-amd64/factory"
        binary.write_text("#!/bin/sh\necho factory source unknown\n")
        binary.chmod(0o755)
        self.expect("host", 0, "built")
        self.git("add", "-f", "factory/bin")
        self.expect("check", 1, "tracked off release")
        self.git("add", "factory/cmd/factory/main.go", "forge/factory-build.json")
        self.git("commit", "-qm", "release fixture")
        self.git("tag", "v1")
        self.expect("check", 0, "linux-amd64/factory: same")
        binary.write_bytes(binary.read_bytes() + b"x")
        self.git("add", "-f", str(binary.relative_to(self.root)))
        self.expect("check", 1, "linux-amd64/factory: different")
        self.git("update-index", "--chmod=-x", str(binary.relative_to(self.root)))
        self.expect("check", 1, "git update-index --chmod=+x")
        self.git("rm", "--cached", "-f", "-q", str(binary.relative_to(self.root)))
        self.expect("check", 1, "linux-amd64/factory: missing")
        stray = self.root / "factory/bin/stray"
        stray.write_text("stray")
        self.git("add", "-f", str(stray.relative_to(self.root)))
        self.expect("check", 1, "stray: no target row")
        self.git("tag", "-d", "v1")
        self.expect("check", 1, "tracked off release")
        self.git("update-ref", "refs/remotes/origin/release", "HEAD")
        self.expect("check", 1, "linux-amd64/factory: missing")
        self.git("update-ref", "-d", "refs/remotes/origin/release")
        self.expect("check", 1, "tracked off release")
        self.git("branch", "release")
        self.expect("check", 1, "linux-amd64/factory: missing")
        (self.root / "bin/go").unlink()
        no_go = dict(self.env, PATH=str(self.root / "bin"))
        # Preserve git while ensuring the toolchain itself cannot execute.
        shutil.copy(shutil.which("git"), self.root / "bin/git")
        for action, message in (("check", "cannot judge"), ("host", "cannot build here")):
            result = self.call(action, no_go)
            self.assertEqual(result.returncode, 2)
            self.assertIn(message, result.stdout)

    def test_wrong_go_version(self):
        # expected from: C1-8 K5 and the toolchain named in the fixture module.
        self.git("tag", "v1")
        wrong = dict(self.env, FIXTURE_GO_VERSION="go1.27.0")
        for action in ("host", "build", "check"):
            with self.subTest(action=action):
                result = self.call(action, wrong)
                self.assertEqual(result.returncode, 2, result.stdout)
                self.assertIn("go1.26.12", result.stdout)
                self.assertFalse((self.root / "factory/bin").exists())
        (self.root / "factory/go.mod").write_text("module fixture\n\ngo 1.26.0\n")
        missing = self.call("build")
        self.assertEqual(missing.returncode, 2, missing.stdout)
        self.assertIn("toolchain", missing.stdout)
        self.assertFalse((self.root / "factory/bin").exists())

    def second(self):
        folder = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, folder, True)
        return folder

    @staticmethod
    def files(root):
        return sorted(p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file())

    def test_package_story(self):
        # Expected from the package assembler draft N1 T1: one digest line, the listed parts and the host binary, a fresh folder each time.
        second = self.second()
        out = second / "out dir \u00e4/pkg"
        out.parent.mkdir()
        result = self.call(["package", str(out)], dict(self.env, FACTORY_STORY="1"))
        self.assertEqual((result.returncode, result.out), (0, "a" * 64 + "\n"), result.err)
        self.assertEqual(self.files(out), [".gitattributes", "START.md", "bin/linux-amd64/factory", "craft/a.md", "craft/b.md", "data/x.yaml"])
        self.assertFalse((self.root / "factory/bin").exists())
        (self.root / "factory/craft/a.md").unlink()
        relative = self.call(["package", os.path.relpath(second / "pkg2")]).returncode
        self.assertEqual((relative, (second / "pkg2/craft/a.md").exists(), (second / "pkg2/START.md").is_file()), (0, False, True))
        again = self.call(["package", str(out)])
        self.assertEqual((again.returncode, "exists" in again.err), (1, True))
        self.assertEqual((out / "START.md").read_text(), "START.md")

    def test_package_refusals(self):
        # Expected from the draft section 3: every refusal leaves no folder and names its door; exit 2 uses the `cannot build here` form.
        second = self.second()
        (second / "file").write_text("")
        bad = [None, [], ["bin"], ["."], [".."], [".git"], ["../x"], ["a/b"], ["a\\b"], ["data", "data"], "data", ["Bin"], [".GIT"], ["bin."], ["bin "]]
        fifo = [({}, lambda: os.mkfifo(self.root / "factory/data/f"), {}, 1, "data/f")] if hasattr(os, "mkfifo") else []
        rows = [({}, lambda: shutil.rmtree(self.root / "factory/data"), {}, 1, "factory/data"),
                ({}, lambda: symlink_to(self.root / "factory/craft/link", "a.md", skip=self.skipTest), {}, 1, "replace the link in factory/<part> by a file"),
                ({}, None, {"FIXTURE_NO_OUTPUT": "1"}, 1, "build failed"),
                ({}, None, {"FIXTURE_DIGEST_FAIL": "1"}, 1, "fix what install names"),
                ({}, None, {"FIXTURE_DIGEST_JUNK": "1"}, 1, "expected one 64-digit hex digest"),
                ({}, None, {"FIXTURE_GO_FAIL": "1"}, 2, "go: a go: b"),
                ({"targets": [WIN]}, None, {}, 2, "no row"),
                ({}, None, {"FIXTURE_GO_VERSION": "go1.27.0"}, 2, "GOTOOLCHAIN=go1.26.12"),
                ({"package": ["data", "Data"]}, None, {}, 2, "holds a duplicate")] + fifo
        rows += [({"package": value}, None, {}, 2, "fix key package") for value in bad]
        outs = ["{s}/pkg"] * len(rows) + ["{r}/inside", "{s}/none/pkg", "{s}/file/pkg", "{s}/n\nl/pkg"]
        rows += [({}, None, {}, 1, "name a folder outside"), ({}, None, {}, 1, "create"), ({}, None, {}, 1, "create"), ({}, None, {}, 1, "n\\nl is not a folder")]
        for (keys, prepare, env, code, text), out in zip(rows, outs):
            with self.subTest(text=text, keys=keys, out=out):
                self.tearDown()
                self.setUp()
                self.configure(**keys)
                prepare and prepare()
                out = Path(out.format(s=second, r=self.root))
                result = self.call(["package", str(out)], dict(self.env, **env))
                self.assertEqual(result.returncode, code, result.err)
                self.assertTrue(result.err.splitlines()[-1].startswith("refused: " if code == 1 else "cannot build here: "), result.err)
                # install's own door is cut at the install-failure site (rereview G2): never a second door.
                self.assertTrue(text in result.err and result.err.count("door: ") == 1 and "another approved release" not in result.err, result.err)
                self.assertFalse(out.exists())
                self.assertEqual(list(out.parent.glob(".*.incoming-*")), [])
        with mock.patch("tempfile.mkdtemp", side_effect=PermissionError("denied")):
            result = self.call(["package", str(second / "pkg")])
        self.assertEqual((result.returncode, "name a writable folder" in result.err), (1, True), result.err)
        self.assertEqual(self.call(["package"]).returncode, 2)

    def test_staged_retries_only_a_held_rename(self):
        # expected from: dispatch t-11786THK edges: 5 tries on PermissionError alone, sleeps 0.2 0.4 0.8 1.6, then today's refusal.
        held = PermissionError("held")
        for errors, waits in (([held, held, mock.DEFAULT], [0.2, 0.4]), ([held] * 5, [0.2, 0.4, 0.8, 1.6]), ([OSError("other")], [])):
            out, fill, text = self.second() / "pkg", mock.Mock(), None
            with mock.patch("os.rename", wraps=os.rename, side_effect=errors) as rename, mock.patch("time.sleep") as sleep:
                try:
                    factory_build.staged(out, fill)
                except factory_build.PackageRefused as exc:
                    text = (exc.code, exc.text)
            want = None if errors[-1] is mock.DEFAULT else (1, f"cannot move the package to {out}: {errors[-1]}; door: name a folder that does not exist")
            self.assertEqual((text, rename.call_count, [c.args[0] for c in sleep.call_args_list], fill.call_count, list(out.parent.iterdir())), (want, len(errors), waits, 1, [] if want else [out]))

    def test_package_text_is_lf(self):
        # Expected from the draft N1 T3: a Windows checkout cannot turn a shipped text file into CRLF (one git carrier).
        parts = [str(Path("factory") / part) for part in factory_build.package_parts(json.loads((SOURCE / "forge/factory-build.json").read_text()))]
        listed = subprocess.run(["git", "ls-files", "-z", "--", *parts], cwd=SOURCE, stdout=subprocess.PIPE, check=True).stdout
        attrs = subprocess.run(["git", "check-attr", "--stdin", "-z", "eol", "text"], cwd=SOURCE, input=listed, stdout=subprocess.PIPE, check=True).stdout
        found = attrs.decode().split(chr(0))[:-1]
        seen = {(found[i], found[i + 1]): found[i + 2] for i in range(0, len(found), 3)}
        self.assertTrue(all(seen[(p, "eol")] == "lf" or seen[(p, "text")] == "unset" for p in listed.decode().split(chr(0))[:-1]), seen)

    def test_windows_names_from_row_keys(self):
        # Expected from the draft N1 T4 and F7 (a): a Windows target is named by its row's keys, a host without a row is refused.
        self.assertEqual((factory_build.filename(WIN), factory_build.filename(dict(WIN, suffix=""))), ("windows-amd64/factory.exe", "windows-amd64/factory"))
        self.configure(targets=[WIN])
        self.expect("build", 0, "factory.exe: built")
        self.git("add", "-f", "factory/bin")
        self.git("update-index", "--chmod=-x", "factory/bin/windows-amd64/factory.exe")
        self.git("commit", "-qm", "release fixture")
        self.git("tag", "v1")
        self.expect("check", 0, "factory.exe: same")
        self.configure(targets=[LINUX, WIN])
        for host, code in (("windows amd64", 0), ("plan9 amd64", 2)):
            env = dict(self.env, FIXTURE_HOST=host)
            second = self.second()
            packed, hosted = self.call(["package", str(second / "p")], env), self.call("host", env)
            self.assertEqual((packed.returncode, hosted.returncode), (code, code), packed.err + hosted.err)
            self.assertEqual(code == 2, "no row in forge/factory-build.json targets" in packed.err + hosted.err)
            if not code:
                self.assertEqual([f for f in self.files(second / "p/bin") if "windows" in f], ["windows-amd64/factory.exe"])


if __name__ == "__main__":
    unittest.main()
