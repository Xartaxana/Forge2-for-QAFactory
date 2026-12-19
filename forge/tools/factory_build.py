#!/usr/bin/env python3
# card: C1-8
"""Build factory executables and judge release binaries (C1-8)."""
import hashlib
import importlib.machinery
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parents[2]
CONFIG = ROOT / "forge/factory-build.json"


def run(args, cwd=None, env=None):
    return subprocess.run(args, cwd=cwd or ROOT, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=True)


def detail(exc):
    if isinstance(exc, subprocess.CalledProcessError) and exc.stderr:
        return exc.stderr.decode("utf-8", "replace").strip()
    return str(exc)


def source_hash():
    paths = [ROOT / "factory/go.mod", CONFIG]
    paths += [p for p in (ROOT / "factory").rglob("*.go") if not p.name.endswith("_test.go")]
    digest = hashlib.sha256()
    for path in sorted(paths, key=lambda p: p.relative_to(ROOT).as_posix()):
        digest.update(path.relative_to(ROOT).as_posix().encode("utf-8"))
        digest.update(bytes([0]))
        digest.update(path.read_bytes())
    return digest.hexdigest()


def filename(target):
    return target["goos"] + "-" + target["goarch"] + "/factory" + (".exe" if target["goos"] == "windows" else "")


def go(args, **settings):
    env = dict(os.environ, GOFLAGS="", GOENV="off", GOWORK="off", **settings)
    return run(["go", *args], ROOT / "factory", env)


def toolchain():
    # Go treats the module's toolchain as a minimum when a newer Go is installed.
    module = ROOT / "factory"
    lines = (module / "go.mod").read_text(encoding="utf-8").splitlines()
    pins = [line.partition("//")[0].split() for line in lines]
    versions = [parts[1] for parts in pins if len(parts) == 2 and parts[0] == "toolchain"]
    if len(versions) != 1:
        raise ValueError("expected one toolchain directive in factory/go.mod")
    actual = go(["env", "GOVERSION"]).stdout.decode().strip()
    if actual != versions[0]:
        raise ValueError(f"expected {versions[0]}, found {actual}")


def build(target, destination, cfg, digest):
    destination.parent.mkdir(parents=True, exist_ok=True)
    flags = cfg["flags"]
    # A prior binary cannot stand in for the output of this invocation.
    with tempfile.TemporaryDirectory(dir=destination.parent) as tmp:
        output = Path(tmp) / destination.name
        go(["build", *flags["build"], "-ldflags", flags["ldflags"] + " -X main.source=" + digest,
            "-o", str(output), "./cmd/factory"], CGO_ENABLED=flags["CGO_ENABLED"],
           GOOS=target["goos"], GOARCH=target["goarch"])
        if not output.is_file() or not output.stat().st_size:
            raise OSError("Go produced no executable")
        output.replace(destination)


def is_release():
    # Ask the pre-push rule itself; its release ref pattern has one carrier.
    path = ROOT / "forge/hooks/git/pre-push"
    loader = importlib.machinery.SourceFileLoader("factory_release_hook", str(path))
    spec = importlib.util.spec_from_loader(loader.name, loader)
    module = importlib.util.module_from_spec(spec)
    loader.exec_module(module)
    refs = run(["git", "for-each-ref", "--points-at", "HEAD", "--format=%(refname)"]).stdout.decode().splitlines()
    for ref in refs:
        if ref.startswith("refs/remotes/origin/"):
            ref = "refs/heads/" + ref[len("refs/remotes/origin/"):]
        if module.RELEASE_REF.fullmatch(ref):
            return True
    return False


def tracked(out):
    data = run(["git", "ls-files", "-s", "-z", "--", out]).stdout
    result = {}
    for row in data.split(bytes([0])):
        if row:
            metadata, path = row.split(bytes([9]), 1)
            mode, blob, stage = metadata.decode().split()
            result[path.decode()] = (mode, blob, stage)
    return result


def off_release(files, out):
    if files:
        for path in files:
            print("tracked off release: " + path)
        print("door: git rm -r --cached " + out + "/")
        return 1
    print("binaries not judged here: not a release commit (v* tag or branch release)")
    return 0


def host_target():
    values = go(["env", "GOHOSTOS", "GOHOSTARCH"]).stdout.decode().split()
    return {"goos": values[0], "goarch": values[1]}


def version_line(digest):
    return "factory source " + digest


def host(cfg, digest):
    target = host_target()
    dest = ROOT / cfg["out"] / filename(target)
    try:
        if run([str(dest), "version"]).stdout.decode().strip() == version_line(digest):
            print("fresh")
            return 0
    except (OSError, subprocess.CalledProcessError, UnicodeError):
        pass
    try:
        build(target, dest, cfg, digest)
    except (OSError, subprocess.CalledProcessError) as exc:
        print("cannot build here: " + detail(exc), file=sys.stderr)
        return 2
    print("built")
    return 0


def compare(target, path, dest, files):
    if path not in files:
        return ["missing"]
    problems = []
    mode, blob, stage = files[path]
    if stage != "0":
        problems.append("unmerged")
    if target["goos"] != "windows" and mode != "100755":
        problems.append("wrong mode; git update-index --chmod=+x " + path)
    if hashlib.sha256(dest.read_bytes()).digest() != hashlib.sha256(run(["git", "cat-file", "blob", blob]).stdout).digest():
        problems.append("different")
    return problems


def build_all(action, cfg, digest, files):
    out = cfg["out"]
    failed = False
    with tempfile.TemporaryDirectory() as tmp:
        expected = set()
        for target in cfg["targets"]:
            name = filename(target)
            path = out + "/" + name
            expected.add(path)
            dest = (ROOT / out if action == "build" else Path(tmp)) / name
            problems = []
            try:
                build(target, dest, cfg, digest)
            except (OSError, subprocess.CalledProcessError) as exc:
                problems.append("build failed: " + detail(exc))
            else:
                if action == "check":
                    problems.extend(compare(target, path, dest, files))
            print(name + ": " + ("; ".join(problems) if problems else ("same" if action == "check" else "built")), flush=True)
            failed |= bool(problems)
        if action == "check":
            for path in sorted(set(files) - expected):
                print(path + ": no target row")
                failed = True
    if failed and action == "check":
        print("door: rebuild by the release job and commit its artifact using the Go toolchain of factory/go.mod")
    return int(failed)


def main():
    if len(sys.argv) != 2 or sys.argv[1] not in ("build", "host", "check"):
        print("usage: factory_build.py build|host|check", file=sys.stderr)
        return 2
    action = sys.argv[1]
    cfg = json.loads(CONFIG.read_text(encoding="utf-8"))
    files = tracked(cfg["out"]) if action == "check" else {}
    if action == "check" and not is_release():
        return off_release(files, cfg["out"])
    try:
        toolchain()
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        print(("cannot judge" if action == "check" else "cannot build here") + ": install the Go toolchain of factory/go.mod")
        print(detail(exc), file=sys.stderr)
        return 2
    digest = source_hash()
    if action == "host":
        return host(cfg, digest)
    return build_all(action, cfg, digest, files)


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        print("cannot judge: " + str(exc), file=sys.stderr)
        sys.exit(2)
