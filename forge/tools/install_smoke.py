#!/usr/bin/env python3
# card: C1-8
"""Install smoke: build the host factory into a temp dir, then install it into a scratch project the START.md way.

Gap c of t-10521LOQ: nothing ran `factory install --digest` then `--project`. Steps print one line each; the first
failure is named and the exit is 1 (2: cannot judge, no Go). The factory steps run with HOME inside the temp tree
and write neither factory/bin nor ~/.light-factory; the Go build itself uses the host's Go build cache (GOCACHE, under
the real home), which is not redirected.
"""
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

try:  # two roads: pytest imports this as forge.tools.install_smoke; the script run has forge/tools as sys.path[0]
    from forge.tools import factory_build as fb
except ImportError:
    import factory_build as fb

PACKAGE_PARTS = ("START.md", "craft", "data")


class Failed(Exception):
    def __init__(self, step, why):
        super().__init__(step + ": " + why)
        self.step = step


def parse_digest(text):
    """The one 64-digit hex line `install --digest` prints."""
    lines = [x for x in text.split("\n") if x.strip()]
    if len(lines) != 1 or not re.fullmatch(r"[0-9a-f]{64}", lines[0].strip()):
        raise ValueError("expected one 64-digit hex digest, got " + repr(text[:80]))
    return lines[0].strip()


def parse_install(text, version):
    """Line 1 of `install --project`: `install: <state> <version> at <marker>/factory` (C4-14 Delivers 9) -> that path."""
    found = re.match(r"install: (\w+) (.+) at (\S+)$", text.split("\n", 1)[0].strip())
    if not found or found.group(1) != "new" or found.group(2) != version:
        raise ValueError("expected `install: new " + version + " at <path>`, got " + repr(text[:120]))
    return found.group(3)


def clean_env(safe_copy, digest=None):
    # START.md step 2: a clean terminal; no FACTORY_* from this session leaks in, HOME stays inside the temp tree.
    env = {k: v for k, v in os.environ.items() if not k.startswith("FACTORY_")}
    env["HOME"] = env["USERPROFILE"] = safe_copy
    env["FACTORY_SAFE_COPY"] = safe_copy
    if digest:
        env["FACTORY_TRUST_SHA256"] = digest
    return env


def exec_(args, env, cwd):
    done = subprocess.run(args, env=env, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    return done.returncode, done.stdout.decode("utf-8", "replace"), done.stderr.decode("utf-8", "replace")


def smoke(binary, version, package, project, say, runner=exec_):
    """Run the install steps on a staged package; `runner(args, env, cwd)` -> (code, out, err)."""
    def step(name, args, env, cwd):
        try:
            code, out, err = runner(args, env, cwd)
        except OSError as exc:
            raise Failed(name, str(exc)) from exc
        if code != 0:
            raise Failed(name, "exit " + str(code) + " " + (err.strip() or out.strip())[:300])
        return out

    env = clean_env(project)
    got = step("version", [binary, "version"], env, package).strip()
    if got != version:
        raise Failed("version", "built binary says " + repr(got))
    say("ok version: " + got)
    digest = step("digest", [binary, "install", "--digest"], env, package)
    try:
        digest = parse_digest(digest)
    except ValueError as exc:
        raise Failed("digest", str(exc)) from exc
    say("ok digest: " + digest)
    env = clean_env(project, digest)
    text = step("install", [binary, "install", "--project", project, "--trust-sha256", digest], env, package)
    try:
        where = parse_install(text, version)
    except ValueError as exc:
        raise Failed("install", str(exc)) from exc
    say("ok install: " + project)
    installed = Path(project, where, Path(binary).relative_to(package))
    if not installed.is_file():
        raise Failed("installed-binary", "missing " + str(installed))
    again = step("installed-version", [str(installed), "version"], env, project).strip()
    if again != version:
        raise Failed("installed-version", "installed copy says " + repr(again))
    say("ok installed-version: " + again)


def main():
    cfg = json.loads(fb.CONFIG.read_text(encoding="utf-8"))
    try:
        target = fb.host_target()
    except (OSError, subprocess.CalledProcessError) as exc:
        print("cannot judge: no Go: " + fb.detail(exc), file=sys.stderr)
        return 2
    digest = fb.source_hash()
    with tempfile.TemporaryDirectory(prefix="install-smoke-") as tmp:
        # Physical paths: FACTORY_SAFE_COPY must equal the project root as the program resolves it.
        tmp = os.path.realpath(tmp)
        package, project = Path(tmp, "package"), Path(tmp, "project")
        project.mkdir()
        for part in PACKAGE_PARTS:
            src = fb.ROOT / "factory" / part
            if src.is_dir():
                shutil.copytree(src, package / part)
            else:
                package.mkdir(exist_ok=True)
                shutil.copy2(src, package / part)
        binary = package / "bin" / fb.filename(target)
        try:
            fb.build(target, binary, cfg, digest)
        except (OSError, subprocess.CalledProcessError) as exc:
            print("FAIL build: " + fb.detail(exc))
            return 1
        print("ok build: " + target["goos"] + "-" + target["goarch"])
        try:
            smoke(str(binary), fb.version_line(digest), str(package), str(project), print)
        except Failed as exc:
            print("FAIL " + str(exc))
            return 1
    print("install smoke green")
    return 0


if __name__ == "__main__":
    sys.exit(main())
