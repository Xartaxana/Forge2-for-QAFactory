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

from forge.tools import factory_build

SOURCE = Path(__file__).resolve().parents[2]
FIXTURE_GO = r"""#!/usr/bin/env python3
import os
from pathlib import Path
import sys

if os.environ.get("GOFLAGS"):
    sys.exit("inherited GOFLAGS")
args = sys.argv[1:]
if args == ["env", "GOVERSION"]:
    print(os.environ["FIXTURE_GO_VERSION"])
elif args == ["env", "GOHOSTOS", "GOHOSTARCH"]:
    print("linux\namd64")
elif args == ["env", "GOOS", "GOARCH"]:
    print(os.environ.get("GOOS", "linux"), os.environ.get("GOARCH", "amd64"))
elif args[0] == "build":
    if os.environ.get("FIXTURE_NO_OUTPUT"):
        sys.exit(0)
    binary = Path(args[args.index("-o") + 1])
    digest = args[args.index("-ldflags") + 1].split("main.source=")[1]
    binary.write_text("#!/bin/sh\necho factory source " + digest + "\n")
    binary.chmod(0o755)
else:
    sys.exit("unexpected go command")
"""


class BuildStory(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
        for path in ("forge/tools", "factory/cmd/factory", "bin"):
            (self.root / path).mkdir(parents=True)
        shutil.copytree(SOURCE / "forge/hooks", self.root / "forge/hooks")
        shutil.copy(SOURCE / "forge/tools/factory_build.py", self.root / "forge/tools")
        cfg = json.loads((SOURCE / "forge/factory-build.json").read_text())
        cfg["targets"] = [{"goos": "linux", "goarch": "amd64"}]
        (self.root / "forge/factory-build.json").write_text(json.dumps(cfg))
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

    def call(self, action, env=None):
        output = io.StringIO()
        loader = factory_build.importlib.machinery.SourceFileLoader
        with mock.patch.object(factory_build, "ROOT", self.root), \
             mock.patch.object(factory_build, "CONFIG", self.root / "forge/factory-build.json"), \
             mock.patch.object(factory_build.importlib.machinery, "SourceFileLoader",
                               side_effect=lambda name, path: loader(name, str(SOURCE / "forge/hooks/git/pre-push"))), \
             mock.patch.object(sys, "argv", ["factory_build.py", action]), \
             mock.patch.dict(os.environ, env or self.env, clear=True), \
             contextlib.redirect_stdout(output), contextlib.redirect_stderr(output):
            code = factory_build.main()
        return SimpleNamespace(returncode=code, stdout=output.getvalue())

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


if __name__ == "__main__":
    unittest.main()
