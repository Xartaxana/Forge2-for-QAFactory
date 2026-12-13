# card: C1-9
"""Go quality checks: fmt, vet, test, mod; exit 0 green, 1 finding, 2 cannot judge."""
import argparse
import os
import re
import shutil
import subprocess
import sys

import ratchets


def module_findings(root):
    mod = ratchets.text_file(root, "factory/go.mod")
    findings = ["factory/go.mod: forbidden directive " + line.strip() for line in mod.splitlines()
                if re.match(r"^\s*(require|replace|exclude)(?:\s|\()", line)]
    if os.path.exists(os.path.join(root, "factory", "go.sum")):
        findings.append("factory/go.sum: remove third-party dependencies")
    return findings


def execute(command, factory):
    try:
        return subprocess.run(command, cwd=factory, capture_output=True, text=True, errors="replace")
    except OSError as exc:
        raise ratchets.Refuse("cannot run %s: %s" % (command[0], exc))


def format_findings(root, factory):
    files = [os.path.relpath(os.path.join(root, f), factory) for f in ratchets.files_of(root, ("factory/**/*.go",))]
    if not files:
        return []
    proc = execute(["gofmt", "-l"] + files, factory)
    lines = (proc.stdout + proc.stderr).splitlines()
    if proc.returncode:
        raise ratchets.Refuse("gofmt failed: " + " ".join(lines))
    return ["factory/%s: run gofmt -w factory/%s" % (line, line) for line in lines]


def tool_result(check, factory):
    command = ["go", check] + (["-cover"] if check == "test" else []) + ["./..."]
    proc = execute(command, factory)
    lines = (proc.stdout + proc.stderr).splitlines()
    if proc.returncode:
        return lines or ["%s failed (exit %d)" % (" ".join(command), proc.returncode)], []
    return [], lines if check == "test" else []


def run(argv):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("check", choices=("fmt", "vet", "test", "mod"))
    ap.add_argument("--root", default=ratchets.ROOT)
    a = ap.parse_args(argv)
    root = os.path.abspath(a.root)
    factory = os.path.join(root, "factory")
    if not os.path.isfile(os.path.join(factory, "go.mod")):
        raise ratchets.Refuse("factory/go.mod absent")
    if not shutil.which("go"):
        raise ratchets.Refuse("go absent; install the Go toolchain")
    if a.check == "mod":
        findings, coverage = module_findings(root), []
    elif a.check == "fmt":
        findings, coverage = format_findings(root, factory), []
    else:
        findings, coverage = tool_result(a.check, factory)
    print("%s: %d findings" % (a.check, len(findings)))
    for line in coverage:
        print(line)
    for index, finding in enumerate(findings, 1):
        print(ratchets.finding("go-%s::%d" % (a.check, index), finding))
    return bool(findings)


def main(argv):
    return ratchets.guarded(run, argv)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
