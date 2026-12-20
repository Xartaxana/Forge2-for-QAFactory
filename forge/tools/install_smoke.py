#!/usr/bin/env python3
# card: C1-8
"""Install smoke: assemble the package with `factory_build.py package`, then install it into a scratch project the START.md way.

Gap c of t-10521LOQ: nothing ran `factory install --digest` then `--project`. Steps print one line each; the first
failure is named and the exit is 1 (2: cannot judge, no Go). The factory steps run with HOME inside the temp tree
and write neither factory/bin nor ~/.light-factory; the Go build itself uses the host's Go build cache (GOCACHE, under
the real home), which is not redirected.
"""
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

try:  # two roads: pytest imports this as forge.tools.install_smoke; the script run has forge/tools as sys.path[0]
    from forge.tools import factory_build as fb
except ImportError:
    import factory_build as fb

class Failed(Exception):
    def __init__(self, step, why):
        super().__init__(step + ": " + why)
        self.step = step


def parse_install(text, version):
    """Line 1 of `install --project`: `install: <state> <version> at <marker>/factory` (C4-14 Delivers 9) -> that path."""
    found = re.match(r"install: (\w+) (.+) at (\S+)$", text.split("\n", 1)[0].strip())
    if not found or found.group(1) != "new" or found.group(2) != version:
        raise ValueError("expected `install: new " + version + " at <path>`, got " + repr(text[:120]))
    return found.group(3)


def clean_env(safe_copy, digest=None):
    # START.md step 2: a clean terminal; no FACTORY_* from this session leaks in, HOME stays inside the temp tree.
    env = fb.factory_env()
    env["HOME"] = env["USERPROFILE"] = safe_copy
    env["FACTORY_SAFE_COPY"] = safe_copy
    if digest:
        env["FACTORY_TRUST_SHA256"] = digest
    return env


def exec_(args, env, cwd):
    done = subprocess.run(args, env=env, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    return done.returncode, done.stdout.decode("utf-8", "replace"), done.stderr.decode("utf-8", "replace")


def smoke(binary, version, package, project, say, runner=exec_, expect=None):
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
        digest = fb.parse_digest(digest)
    except ValueError as exc:
        raise Failed("digest", str(exc)) from exc
    if expect is not None and digest != expect:
        raise Failed("digest", "install --digest printed " + digest + ", the assembler printed " + expect)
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
        row = fb.host_row(cfg)
    except (OSError, subprocess.CalledProcessError) as exc:
        print("cannot judge: no Go: " + fb.detail(exc), file=sys.stderr)
        return 2
    if row is None:
        print("cannot judge: this host has no row in forge/factory-build.json targets", file=sys.stderr)
        return 2
    with tempfile.TemporaryDirectory(prefix="install-smoke-") as tmp:
        # Physical paths: FACTORY_SAFE_COPY must equal the project root as the program resolves it.
        tmp = os.path.realpath(tmp)
        package, project = Path(tmp, "package"), Path(tmp, "project")
        project.mkdir()
        try:
            digest = fb.package(cfg, package)
        except fb.PackageRefused as exc:
            print("FAIL package: " + exc.text)
            return exc.code
        print("ok build: " + row["goos"] + "-" + row["goarch"])
        binary = package / "bin" / fb.filename(row)
        try:
            smoke(str(binary), fb.version_line(fb.source_hash()), str(package), str(project), print, exec_, expect=digest)
        except Failed as exc:
            print("FAIL " + str(exc))
            return 1
    print("install smoke green")
    return 0


if __name__ == "__main__":
    # L-538LOQ: this copy's package is smoked whatever the cwd; a cwd in another checkout is refused. The script road only:
    # forge/tools is sys.path[0] here, and ratchets (it imports ci and words) is not importable as forge.tools.ratchets.
    import ratchets
    ratchets.checked_root(str(fb.ROOT), False)
    sys.exit(main())
