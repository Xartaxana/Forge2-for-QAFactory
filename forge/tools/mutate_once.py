# card: C1-9
"""Run one manual Go mutant in the critic's clean review tree (L-154)."""

import argparse
import hashlib
import json
import os
import re
import subprocess
from pathlib import Path


def git(root, *args):
    return subprocess.check_output(
        ["git", "--no-optional-locks", "-C", root, *args], timeout=5
    ).decode(errors="replace").rstrip("\r\n")


def go_test(package, test, phase):
    selector = "/".join(f"^{re.escape(part)}$" for part in test.split("/"))
    result = subprocess.run(
        ["go", "test", "-json", "-count=1", "-timeout=90s", "-run", selector, "."],
        cwd=package,
        env=dict(os.environ, GOWORK="off", GOFLAGS="", GOENV="off"),
        capture_output=True,
        text=True,
        errors="replace",
        timeout=120,
        check=False,
    )
    print(f"{phase}: {test}")
    if result.stderr:
        print(result.stderr, end="\n")
    actions = set()
    for line in result.stdout.splitlines():
        event = json.loads(line)
        if "Output" in event:
            print(event["Output"], end="")
        if event.get("Test") == test:
            actions.add(event["Action"])
    if result.returncode == 0 and {"run", "pass"} <= actions:
        return "pass"
    if result.returncode == 1 and {"run", "fail"} <= actions:
        return "fail"
    return "invalid"


def inside(base, path):
    relative = Path(path)
    resolved = (base / relative).resolve(strict=True)
    if relative.is_absolute() or not resolved.is_relative_to(base):
        raise ValueError(f"{path}: expected a relative path inside {base}")
    return resolved


def review_paths(args):
    root = args.root.resolve(strict=True)
    if Path(git(root, "rev-parse", "--show-toplevel")).resolve() != root:
        raise ValueError("--root must name the Git worktree root")
    if git(root, "status", "--porcelain", "--untracked-files=all"):
        raise ValueError("the review tree must be clean")
    module = inside(root, "factory")
    if not (module / "go.mod").is_file():
        raise ValueError("factory/go.mod is required")
    package = inside(module, args.package)
    target = inside(root, args.target)
    if not package.is_dir() or not target.is_file() or target.suffix != ".go":
        raise ValueError("expected one Go package directory and one Go source file")
    if not target.is_relative_to(module) or target.name.endswith("_test.go"):
        raise ValueError("--target must name production Go source in factory/")
    git(root, "--literal-pathspecs", "ls-files", "--error-unmatch", "--", target.relative_to(root))
    if not re.fullmatch(r"Test\w+(?:/[^/\r\n]+)*", args.test):
        raise ValueError("--test must name one Go test or subtest")
    return root, target, package


def probe(args):
    root, target, package = review_paths(args)
    original = target.read_bytes()
    old, new = args.old.encode(), args.new.encode()
    position = original.find(old)
    if not old or old == new or position < 0 or original.find(old, position + 1) >= 0:
        raise ValueError("--old must occur exactly once and differ from --new")
    if go_test(package, args.test, "control") != "pass":
        raise ValueError("the selected control test must pass")
    if git(root, "status", "--porcelain", "--untracked-files=all") or target.read_bytes() != original:
        raise ValueError("the review tree changed during control")

    digest = hashlib.sha256(original).digest()
    try:
        target.write_bytes(original.replace(old, new, 1))
        verdict = go_test(package, args.test, "mutant")
    finally:
        try:
            target.write_bytes(original)
            restored = hashlib.sha256(target.read_bytes()).digest() == digest
        except OSError as error:
            print(f"restore: {error}")
            restored = False
        if not restored:
            print(f"restore: {target}")
            print("outcome: restore-mismatch")
            raise SystemExit(2)
    return {"pass": "survived", "fail": "killed", "invalid": "invalid"}[verdict]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--target", required=True, help="production Go source, relative to root")
    parser.add_argument("--old", required=True, help="unique source text to replace")
    parser.add_argument("--new", required=True, help="replacement source text")
    parser.add_argument("--package", required=True, help="one package directory, relative to factory/")
    parser.add_argument("--test", required=True, help="exact Go test name, optionally with /subtest")
    args = parser.parse_args()
    try:
        outcome = probe(args)
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        print(f"probe: {error}")
        outcome = "invalid"
    print(f"outcome: {outcome}")
    return 2 if outcome == "invalid" else 0


if __name__ == "__main__":
    raise SystemExit(main())
