#!/usr/bin/env python3
# card: C1-8
"""Build factory executables and judge release binaries (C1-8)."""
import hashlib
import importlib.machinery
import importlib.util
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import time

ROOT = Path(__file__).resolve().parents[2]
CONFIG = ROOT / "forge/factory-build.json"


def run(args, cwd=None, env=None):
    return subprocess.run(args, cwd=cwd or ROOT, env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=True)


def detail(exc):
    if isinstance(exc, subprocess.CalledProcessError) and exc.stderr:
        return exc.stderr.decode("utf-8", "replace").strip()
    return str(exc)


def flat(exc):
    # A multi-line stderr would split a one-line refusal (t-10600LOQ review F2).
    return " ".join(detail(exc).split())


def shown(path):
    # A typed path with a newline split the one-line refusal (t-10600LOQ rereview G1); escaped, never flattened, so it still names the path.
    return "".join(c if c.isprintable() else repr(c)[1:-1] for c in str(path))


def source_hash():
    paths = [ROOT / "factory/go.mod", CONFIG]
    paths += [p for p in (ROOT / "factory").rglob("*.go") if not p.name.endswith("_test.go")]
    digest = hashlib.sha256()
    for path in sorted(paths, key=lambda p: p.relative_to(ROOT).as_posix()):
        digest.update(path.relative_to(ROOT).as_posix().encode("utf-8"))
        digest.update(bytes([0]))
        digest.update(path.read_bytes())
    return digest.hexdigest()


NO_ROW = "this host has no row in forge/factory-build.json targets; door: run on a host with a row in forge/factory-build.json"


class PackageRefused(Exception):
    """code 1 = refused, 2 = cannot build here; text ends with `; door: <act>` (AR-9)."""

    def __init__(self, code, text):
        super().__init__(text)
        self.code, self.text = code, text


def factory_env():
    # install refuses inside a launch (FACTORY_*): a story's env must not reach the digest run.
    return {key: value for key, value in os.environ.items() if not key.startswith("FACTORY_")}


def parse_digest(text):
    """The one 64-digit hex line `install --digest` prints."""
    lines = [x for x in text.split("\n") if x.strip()]
    if len(lines) != 1 or not re.fullmatch(r"[0-9a-f]{64}", lines[0].strip()):
        raise ValueError("expected one 64-digit hex digest, got " + repr(text[:80]))
    return lines[0].strip()


def host_name(part):
    # Win32 folds case and drops a trailing dot or space: 'Bin', 'bin.' name factory/bin there; '.' and '..' fold to '' (rereview F4, G3).
    return part.lower().rstrip(". ")


def package_parts(cfg):
    parts, why = cfg.get("package"), None
    if not isinstance(parts, list) or not parts:
        why = "is missing, not a list or empty"
    elif any(not isinstance(p, str) or host_name(p) in ("", ".git", "bin") or "/" in p or chr(92) in p for p in parts):
        why = "holds a bad entry (a part is one name under factory/, never bin)"
    elif len({host_name(p) for p in parts}) != len(parts):
        why = "holds a duplicate"
    if why:
        raise PackageRefused(2, "forge/factory-build.json package " + why + "; door: fix key package in forge/factory-build.json")
    return parts


def filename(target):
    return target["goos"] + "-" + target["goarch"] + "/factory" + target.get("suffix", "")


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
        raise ValueError(f"expected {versions[0]}, found {actual}; GOTOOLCHAIN={versions[0]} before the command makes go fetch it")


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


def tracked(out, cwd=None, env=None):
    data = run(["git", "ls-files", "-s", "-z", "--", out], cwd, env).stdout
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
    print("binaries not judged here: not a release commit (a tag or branch that pre-push's RELEASE_REF holds)")
    return 0


def host_target():
    values = go(["env", "GOHOSTOS", "GOHOSTARCH"]).stdout.decode().split()
    return {"goos": values[0], "goarch": values[1]}


def version_line(digest):
    return "factory source " + digest


def host_row(cfg):
    pair = host_target()
    return next((t for t in cfg["targets"] if (t["goos"], t["goarch"]) == (pair["goos"], pair["goarch"])), None)


def host(cfg, digest):
    target = host_row(cfg)
    if target is None:
        print("cannot build here: " + NO_ROW, file=sys.stderr)
        return 2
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
    if target.get("exec_bit", True) and mode != "100755":
        problems.append("wrong mode; git update-index --chmod=+x " + path)
    if hashlib.sha256(dest.read_bytes()).digest() != hashlib.sha256(run(["git", "cat-file", "blob", blob]).stdout).digest():
        problems.append("different")
    return problems


def build_all(action, cfg, digest, files, bins=None, say=lambda line: print(line, flush=True)):
    out = cfg["out"]
    failed = False
    with tempfile.TemporaryDirectory() as tmp:
        expected = set()
        for target in cfg["targets"]:
            name = filename(target)
            path = out + "/" + name
            expected.add(path)
            dest = (bins if bins is not None else ROOT / out if action == "build" else Path(tmp)) / name
            problems = []
            try:
                build(target, dest, cfg, digest)
            except (OSError, subprocess.CalledProcessError) as exc:
                problems.append("build failed: " + detail(exc))
            else:
                if action == "check":
                    problems.extend(compare(target, path, dest, files))
            say(name + ": " + ("; ".join(problems) if problems else ("same" if action == "check" else "built")))
            failed |= bool(problems)
        if action == "check":
            for path in sorted(set(files) - expected):
                print(path + ": no target row")
                failed = True
    if failed and action == "check":
        print("door: rebuild with the release job and commit package/bin/ of its factory-package artifact as factory/bin/ (Go toolchain of factory/go.mod)")
    return int(failed)


def copy_parts(parts, stage):
    for part in parts:
        src = ROOT / "factory" / part
        if not os.path.lexists(src):
            raise PackageRefused(1, "factory/" + shown(part) + " is missing; door: restore it or drop its row from forge/factory-build.json package")
        try:
            if src.is_dir() and not src.is_symlink():
                shutil.copytree(src, stage / part, symlinks=True)
            else:
                shutil.copy2(src, stage / part, follow_symlinks=False)
        except OSError as exc:  # shutil.Error (a FIFO, an unreadable file) is an OSError
            raise PackageRefused(1, "cannot copy factory/" + shown(part) + ": " + str(exc)[:300] + "; door: remove or repair the path named") from exc


def place_of(out, root):
    """The absolute `out`, refused unless it is a new name in a folder outside `root`."""
    out = Path(os.path.abspath(out))
    if os.path.lexists(out):
        raise PackageRefused(1, shown(out) + " exists; door: name a folder that does not exist")
    if not out.parent.is_dir():
        raise PackageRefused(1, shown(out.parent) + " is not a folder; door: create " + shown(out.parent))
    here = Path(os.path.realpath(out.parent))
    if here == root or root in here.parents:
        raise PackageRefused(1, shown(out) + " is inside " + shown(root) + "; door: name a folder outside " + shown(root))
    return out


def move_in(stage, out):
    # WinError 5 at this rename: CI install-smoke-windows red twice, green on a rerun. That a scanner still
    # holds the fresh folder is an estimate, not verified.
    for wait in (0.2, 0.4, 0.8, 1.6):
        try:
            return os.rename(stage, out)
        except PermissionError:
            time.sleep(wait)
    os.rename(stage, out)


def staged(out, fill):
    """`fill(stage)` in a hidden folder beside `out`, renamed to `out` when it returns: `out` is never half-made."""
    try:
        stage = Path(tempfile.mkdtemp(prefix="." + out.name + ".incoming-", dir=out.parent))
    except OSError as exc:
        raise PackageRefused(1, "cannot create a folder in " + shown(out.parent) + ": " + str(exc) + "; door: name a writable folder") from exc
    try:
        result = fill(stage)
        try:
            move_in(stage, out)
        except OSError as exc:
            raise PackageRefused(1, "cannot move the package to " + shown(out) + ": " + str(exc) + "; door: name a folder that does not exist") from exc
        return result
    finally:
        shutil.rmtree(stage, ignore_errors=True)


def package(cfg, out):
    """The tree a person gets, built fresh beside `out` and renamed in; returns the digest its own executable prints (C1-8)."""
    parts = package_parts(cfg)
    out = place_of(out, ROOT.resolve())
    try:
        toolchain()
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        raise PackageRefused(2, "Go is not the toolchain of factory/go.mod (" + flat(exc) + "); door: install the Go toolchain of factory/go.mod") from exc
    row = host_row(cfg)
    if row is None:
        raise PackageRefused(2, NO_ROW)

    def fill(stage):
        copy_parts(parts, stage)
        if build_all("build", cfg, source_hash(), {}, bins=stage / "bin", say=lambda line: print(line, file=sys.stderr, flush=True)):
            raise PackageRefused(1, "build failed for a target named above; door: fix the build error above, then rerun")
        try:
            return parse_digest(run([str(stage / "bin" / filename(row)), "install", "--digest"], cwd=stage, env=factory_env()).stdout.decode())
        except (OSError, ValueError, subprocess.CalledProcessError) as exc:
            # Two Go texts matched here (rereview G6): the door cut is factory/tools/local/refusal.go PackageDefect, the link test
            # factory/tools/install/tree.go node; a rewording there drops to the generic door, still one door and exit 1.
            text = flat(exc).split("; install another approved release")[0][:300]  # install's own door is a person's, not the assembler user's
            door = "replace the link in factory/<part> by a file" if "symbolic links and special files are refused" in text else "fix what install names, then rerun"
            raise PackageRefused(1, text + "; door: " + door) from exc

    return staged(out, fill)


def main():
    if len(sys.argv) == 3 and sys.argv[1] == "package":
        try:
            print(package(json.loads(CONFIG.read_text(encoding="utf-8")), sys.argv[2]))
        except PackageRefused as exc:
            print(("refused: " if exc.code == 1 else "cannot build here: ") + exc.text, file=sys.stderr)
            return exc.code
        return 0
    if len(sys.argv) != 2 or sys.argv[1] not in ("build", "host", "check"):
        print("usage: factory_build.py build|host|check | package <out>", file=sys.stderr)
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
    sys.stdout.reconfigure(newline="\n")  # one stdout byte form on every system (a CRLF digest line breaks cmp on Windows)
    if sys.argv[1:2] in (["build"], ["host"], ["check"]):  # L-538LOQ: they judge or build this copy's ROOT, whatever the cwd
        import ratchets  # the script road only: under `from forge.tools import factory_build` ratchets cannot import ci and words
        ratchets.checked_root(str(ROOT), False)
    try:
        sys.exit(main())
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        print("cannot judge: " + str(exc), file=sys.stderr)
        sys.exit(2)
