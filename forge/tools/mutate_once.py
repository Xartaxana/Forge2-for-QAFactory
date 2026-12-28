# card: C1-9
"""Run one manual Go or Python mutant in the critic's clean review tree (L-154, L-116)."""

import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
from pathlib import Path

import project
import ratchets

# One test run, in seconds: it only stops a mutant that never ends. The process around it gets 30 s more for Go, so that
# go's own -timeout reports first (F20: 90 and 120 cut slow runs that were fine).
TEST_LIMIT_S = 300


def git(root, *args):
    return subprocess.check_output(
        ["git", "--no-optional-locks", "-C", root, *args], timeout=5
    ).decode(errors="replace").rstrip("\r\n")


def go_test(package, test, phase):
    selector = "/".join(f"^{re.escape(part)}$" for part in test.split("/"))
    result = subprocess.run(
        ["go", "test", "-json", "-count=1", f"-timeout={TEST_LIMIT_S}s", "-run", selector, "."],
        cwd=package,
        env=dict(os.environ, GOWORK="off", GOFLAGS="", GOENV="off"),
        capture_output=True,
        text=True,
        errors="replace",
        timeout=TEST_LIMIT_S + 30,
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


KIND = {"mutate-go": ("Go", "holds go.mod"), "mutate-python": ("Python", "holds the tools")}


def roots_with(root, word):
    """The folders of the code rows with the word, in the review tree; refused by name when no row has it."""
    found = project.paths(project.read(str(root), ("code",))["code"], word)
    if not found:
        raise ValueError("no %s root: no code row of %s has the word %s, nothing was probed (door: add the word to the row of "
                         "the folder that %s)" % (KIND[word][0], project.REL, word, KIND[word][1]))
    return found


def py_test(root, test, phase):
    result = subprocess.run(
        [sys.executable, "-B", "-m", "pytest", test, "-q", "-p", "no:cacheprovider"],
        cwd=root,
        capture_output=True,
        text=True,
        errors="replace",
        timeout=TEST_LIMIT_S + 30,
        check=False,
    )
    print(f"{phase}: {test}")
    print(result.stdout + result.stderr, end="\n")
    # Only pytest's final summary line counts: nested prose in the output once held "1 failed".
    lines = [line for line in result.stdout.splitlines() if line.strip()]
    summary = lines[-1] if lines else ""
    # `21 subtests passed` is part of the summary of a test that uses subTest (t-10603LOQ review snag).
    if not re.fullmatch(r"(?:\d+ (?:subtests )?\w+(?:, )?)+ in [\d.]+s(?: \(.*\))?", summary):
        return "invalid"
    counts = {}
    for n, word in re.findall(r"(\d+) (?:subtests )?(\w+)", summary.split(" in ")[0]):
        counts[word] = counts.get(word, 0) + int(n)
    if result.returncode == 0 and counts.get("passed", 0) >= 1 and not counts.get("failed"):
        return "pass"
    if result.returncode == 1 and counts.get("failed", 0) >= 1:
        return "fail"
    return "invalid"


def go_paths(args, root):
    roots = roots_with(root, "mutate-go")
    target = inside(root, args.target)
    holders = [m for m in roots if target.is_relative_to(root / m)]
    outside = "--target must name production Go source in %s" % ", ".join(m + "/" for m in roots)
    if not holders:
        raise ValueError(outside)
    name = max(holders, key=len)  # the innermost: a module inside a module is its own
    module = inside(root, name)
    if not (module / "go.mod").is_file():
        raise ValueError("%s/go.mod is required" % name)
    if not args.package:
        raise ValueError("--package is required for a Go target")
    package = inside(module, args.package)
    if not package.is_dir() or not target.is_file() or target.suffix != ".go":
        raise ValueError("expected one Go package directory and one Go source file")
    if target.name.endswith("_test.go"):
        raise ValueError(outside)
    if not re.fullmatch(r"Test\w+(?:/[^/\r\n]+)*", args.test):
        raise ValueError("--test must name one Go test or subtest")
    return target, lambda phase: go_test(package, args.test, phase)


def py_paths(args, root):
    if args.package:
        raise ValueError("--package is refused for a Python target")
    target = inside(root, args.target)
    rel = target.relative_to(root).as_posix()
    name = target.name
    dirs = roots_with(root, "mutate-python")
    if target.suffix != ".py" or not target.is_file() or not project.covers([d + "/**" for d in dirs], rel):
        raise ValueError(f"--target must be a .py file under {', '.join(dirs)}")
    if name.startswith("test_") or name.endswith("_test.py") or name == "conftest.py":
        raise ValueError("--target must not be a test file")
    path, sep, func = args.test.partition("::")
    if not sep or not func or not inside(root, path).is_file():
        raise ValueError("--test must be path::name of a file inside the root")
    return target, lambda phase: py_test(root, args.test, phase)


def review_paths(args):
    root = args.root.resolve(strict=True)
    if Path(git(root, "rev-parse", "--show-toplevel")).resolve() != root:
        raise ValueError("--root must name the Git worktree root")
    if git(root, "status", "--porcelain", "--untracked-files=all"):
        raise ValueError("the review tree must be clean")
    kind = go_paths if args.target.endswith(".go") else py_paths
    target, run = kind(args, root)
    git(root, "--literal-pathspecs", "ls-files", "--error-unmatch", "--", target.relative_to(root))
    return root, target, run


def probe(args):
    root, target, run = review_paths(args)
    original = target.read_bytes()
    old, new = args.old.encode(), args.new.encode()
    position = original.find(old)
    if not old or old == new or position < 0 or original.find(old, position + 1) >= 0:
        raise ValueError("--old must occur exactly once and differ from --new")
    if run("control") != "pass":
        raise ValueError("the selected control test must pass")
    if git(root, "status", "--porcelain", "--untracked-files=all") or target.read_bytes() != original:
        raise ValueError("the review tree changed during control")

    digest = hashlib.sha256(original).digest()
    try:
        target.write_bytes(original.replace(old, new, 1))
        verdict = run("mutant")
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
    parser.add_argument("--target", required=True, help="production Go source or Python tool, relative to root")
    parser.add_argument("--old", required=True, help="unique source text to replace")
    parser.add_argument("--new", required=True, help="replacement source text")
    parser.add_argument("--package", help="Go only: one package directory, relative to the Go module's folder")
    parser.add_argument("--test", required=True, help="Go: test name, optionally /subtest; Python: path::name")
    args = parser.parse_args()
    try:
        outcome = probe(args)
    except (OSError, ValueError, subprocess.SubprocessError, project.Broken) as error:
        print(f"probe: {error}")
        outcome = "invalid"
    print(f"outcome: {outcome}")
    return 2 if outcome == "invalid" else 0


if __name__ == "__main__":
    raise SystemExit(ratchets.guarded(main))  # a name the console cannot show never ends the run
