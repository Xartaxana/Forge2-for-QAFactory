# card: C1-9
"""C1-9 Go quality gates. Exit 0 green, 1 finding, 2 cannot judge."""
import argparse
import os
import re
import shutil
import subprocess
import sys
import tempfile

import ratchets

# Third column: the folders the check judges. The forge's own Go tool is its own module and
# escaped every gate but cognitive (g5 F5, rereview R2); dead stays factory only, its arg is ./cmd/factory.
OWN = "forge/tools/go_metrics"
ANALYZERS = {
    "dead": ("golang.org/x/tools/cmd/deadcode@v0.54.0", ["-test", "./cmd/factory"], ("factory",)),
    "staticcheck": ("honnef.co/go/tools/cmd/staticcheck@v0.8.2", ["./..."], ("factory", OWN)),
    "errcheck": ("github.com/kisielk/errcheck@v1.30.0", ["-blank", "./..."], ("factory", OWN)),
    "clone": ("github.com/mibk/dupl@v1.1.0", ["-plumbing", "-t", "100", "."], ("factory", OWN)),
    "cognitive": ("github.com/uudashr/gocognit/cmd/gocognit@v1.3.0", [], ("factory", OWN)),
}
GO = {
    "vet": ["vet", "./..."],
    "test": ["test", "-cover", "./..."],
    "windows": ["test", "./..."],
    "race": ["test", "-race", "./..."],
    "fuzz": ["test", "-run", "^$", "-fuzz", "^FuzzRenderPage$", "-fuzztime", "10s", "./tools/pages_check"],
}


def module_findings(root):
    mod = ratchets.text_file(root, "factory/go.mod")
    findings = ["factory/go.mod: forbidden directive " + line.strip() for line in mod.splitlines()
                if re.match(r"^\s*(require|replace|exclude)(?:\s|\()", line)]
    if os.path.exists(os.path.join(root, "factory", "go.sum")):
        findings.append("factory/go.sum: remove third-party dependencies")
    return findings


def go_env(**extra):
    # An inherited GOFLAGS such as -run=^NONE$ turns failing tests green (critic F1); GOENV=off closes the
    # same door through the go env file (rereview R1); one builder, no env=None.
    return dict(os.environ, GOFLAGS="", GOENV="off", GOWORK="off", **extra)


def execute(command, factory, **extra):
    try:
        return subprocess.run(command, cwd=factory, capture_output=True, text=True, errors="replace", env=go_env(**extra))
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


def require_success(command, folder, **extra):
    proc = execute(command, folder, **extra)
    if proc.returncode:
        raise ratchets.Refuse("%s failed: %s" % (" ".join(command), proc.stdout + proc.stderr))
    return proc.stdout


def cognitive_args(root):
    rel = "forge/budgets.json"
    data = ratchets.read_json(os.path.join(root, rel), rel)
    try:
        row = data["rows"]["go_cognitive"]
        limit = row["ceiling"]
        if row["unit"] == "limit" and type(limit) is int and limit >= 0:
            return ["-test=false", "-exact-recursion", "-over", str(limit), "."]
    except (KeyError, TypeError):
        pass
    raise ratchets.Refuse("go_cognitive requires an integer limit >= 0")


def control(check, command):
    # Critic F10: the same executable and args must go red on a seeded defect, or "0 findings" proves nothing.
    seeded = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "tests", "fixtures", "go_control")
    proc = execute(command, seeded)
    if check + ".go" not in proc.stdout + proc.stderr:
        raise ratchets.Refuse("positive control of %s did not fire: %s" % (check, (proc.stdout + proc.stderr).strip()))


def analyze(check, root, factory):
    package, args, names = ANALYZERS[check]
    if check == "cognitive":
        args = cognitive_args(root)
    folders = [(n, os.path.join(root, n)) for n in names]
    for label, where in folders:
        if not os.path.isdir(where):
            raise ratchets.Refuse("%s absent" % label)
    out = []
    with tempfile.TemporaryDirectory() as folder:
        # Install outside the product module and retain the actual tool's exit status.
        require_success(["go", "install", package], folder, GOBIN=folder)
        name = package.rsplit("/", 1)[1].split("@")[0]
        executable = os.path.join(folder, name + (".exe" if os.name == "nt" else ""))
        control(check, [executable] + args)
        for label, where in folders:
            proc = execute([executable] + args, where)
            lines = (proc.stdout + proc.stderr).splitlines()
            if proc.returncode and not lines:
                raise ratchets.Refuse("%s exited %d without a report in %s" % (name, proc.returncode, label))
            out += ["%s: %s" % (label, x) for x in lines] if len(folders) > 1 else lines
    # deadcode and dupl exit zero even for findings.
    return out, []


def metrics(root, factory):
    helper = os.path.join(root, "forge", "tools", "go_metrics")
    budgets = os.path.join(root, "forge", "budgets.json")
    ratchets.read_json(budgets, "forge/budgets.json")
    with tempfile.TemporaryDirectory() as folder:
        profile = os.path.join(folder, "cover.out")
        binary = os.path.join(folder, "metrics.exe" if os.name == "nt" else "metrics")
        require_success(["go", "test", "."], helper)
        require_success(["go", "build", "-o", binary, "."], helper)
        require_success(["go", "test", "-coverprofile=" + profile, "./..."], factory)
        proc = execute([binary, "-profile", profile, "-budgets", budgets], factory)
    if proc.returncode not in (0, 1) or not proc.stdout.startswith("go-crap: "):
        raise ratchets.Refuse("invalid metrics result: " + proc.stdout + proc.stderr)
    print(proc.stdout, end="")
    return proc.returncode


def tool_result(check, factory):
    if check == "windows" and sys.platform != "win32":
        raise ratchets.Refuse("native Windows required")
    if check == "fuzz":
        names = require_success(["go", "test", "-list", "^FuzzRenderPage$", "./tools/pages_check"], factory)
        if "FuzzRenderPage" not in names.splitlines():
            raise ratchets.Refuse("FuzzRenderPage missing")
    command = ["go"] + GO[check]
    proc = execute(command, factory)
    lines = (proc.stdout + proc.stderr).splitlines()
    if proc.returncode:
        return lines or ["%s failed (exit %d)" % (" ".join(command), proc.returncode)], []
    return [], lines


def findings_for(check, root, factory):
    if check == "mod":
        return module_findings(root), []
    if check == "fmt":
        return format_findings(root, factory), []
    if check in ANALYZERS:
        return analyze(check, root, factory)
    return tool_result(check, factory)


def run(argv):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("check", choices=("fmt", "mod", "crap", *GO, *ANALYZERS))
    ap.add_argument("--root", default=ratchets.ROOT)
    a = ap.parse_args(argv)
    root = os.path.abspath(a.root)
    factory = os.path.join(root, "factory")
    if not os.path.isfile(os.path.join(factory, "go.mod")):
        raise ratchets.Refuse("factory/go.mod absent")
    if not shutil.which("go"):
        raise ratchets.Refuse("go absent; install the Go toolchain")
    if a.check == "crap":
        return metrics(root, factory)
    findings, coverage = findings_for(a.check, root, factory)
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
