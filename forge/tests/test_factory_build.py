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
        (self.root / "factory/go.mod").write_text("module fixture")
        (self.root / "factory/cmd/factory/main.go").write_text("source")
        go = self.root / "bin/go"
        go.write_text("#!/usr/bin/env python3\nimport pathlib, sys\nif sys.argv[1:3] == ['env', 'GOVERSION']: print('go1')\nelif sys.argv[1:3] == ['env', 'GOOS']: print('linux amd64')\nelse:\n p=pathlib.Path(sys.argv[sys.argv.index('-o')+1]); h=sys.argv[sys.argv.index('-ldflags')+1].split('main.source=')[1]; p.write_text('#!/bin/sh\\necho factory source '+h+'\\n'); p.chmod(0o755)\n")
        go.chmod(0o755)
        self.env = os.environ.copy()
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

    def test_release_and_host_story(self):
        # expected from: C1-8 K1-K5, K8-K10 and its test line.
        self.assertIn("not a release", self.call("check").stdout)
        self.assertIn("built", self.call("host").stdout)
        self.assertIn("fresh", self.call("host").stdout)
        (self.root / "factory/cmd/factory/main.go").write_text("changed")
        self.assertIn("built", self.call("host").stdout)
        config = self.root / "forge/factory-build.json"
        config.write_text(config.read_text() + " ")
        self.assertIn("built", self.call("host").stdout)
        binary = self.root / "factory/bin/linux-amd64/factory"
        binary.write_text("#!/bin/sh\necho factory source unknown\n")
        binary.chmod(0o755)
        self.assertIn("built", self.call("host").stdout)
        self.git("add", "-f", "factory/bin")
        self.assertIn("tracked off release", self.call("check").stdout)
        self.git("add", "factory/cmd/factory/main.go", "forge/factory-build.json")
        self.git("commit", "-qm", "release fixture")
        self.git("tag", "v1")
        self.assertIn("same", self.call("check").stdout)
        binary.write_bytes(binary.read_bytes() + b"x")
        self.git("add", "-f", str(binary.relative_to(self.root)))
        self.assertIn("different", self.call("check").stdout)
        self.git("update-index", "--chmod=-x", str(binary.relative_to(self.root)))
        self.assertIn("git update-index --chmod=+x", self.call("check").stdout)
        self.git("rm", "--cached", "-f", "-q", str(binary.relative_to(self.root)))
        self.assertIn("missing", self.call("check").stdout)
        stray = self.root / "factory/bin/stray"
        stray.write_text("stray")
        self.git("add", "-f", str(stray.relative_to(self.root)))
        self.assertIn("no target row", self.call("check").stdout)
        self.git("tag", "-d", "v1")
        self.assertIn("tracked off release", self.call("check").stdout)
        self.git("branch", "release")
        self.assertIn("missing", self.call("check").stdout)
        (self.root / "bin/go").unlink()
        no_go = dict(self.env, PATH=str(self.root / "bin"))
        # Preserve git while ensuring the toolchain itself cannot execute.
        shutil.copy(shutil.which("git"), self.root / "bin/git")
        self.assertEqual(self.call("check", no_go).returncode, 2)
        self.assertEqual(self.call("host", no_go).returncode, 2)


if __name__ == "__main__":
    unittest.main()
