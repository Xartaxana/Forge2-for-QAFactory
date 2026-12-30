# card: C1-9
"""C1-9 Go quality gates. Exit 0 green, 1 finding, 2 cannot judge."""
import argparse
import collections
import json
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
# The module of the positive controls: a check that finds nothing in it proves nothing elsewhere.
SEEDED = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "tests", "fixtures", "go_control")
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
    # -count=1 (L-669CWD): without it the go command logs every file a test opens and stats them all afterwards for the key of a result
    # cache that a CI runner throws away; on Windows that was 272 and 282 s against 115 s for the same run (run 51835066239). Every
    # test still runs; a cached result is never used either way.
    "windows": ["test", "-count=1", "./..."],
    # the free package's race run is mostly exit sleeps unless its tests switch them off: each race-built child process sleeps 1 s at exit
    # (L-501LOQ: 595.5 s on 17.12.2026, 66 s with GORACE=atexit_sleep_ms=0 set by the tests; L-669CWD: the setting was lost, 171 s on
    # 25.12.2026, 77 s with it back and a test that holds it), so Go's default 10-minute limit stands. A one-thread test of many random
    # inputs gives the detector nothing for their number, so a race build runs fewer (L-671VOP: knowledge's TestRedactedNeverShowsMore
    # and TestPairReadingNeverShowsMore, texts_race_test.go)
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


BUDGETS = "forge/budgets.json"


def budgets_file(data, folder, name="budgets.json"):
    """The joined table as one file: go_metrics takes a path, and neither half holds all of its rows."""
    path = os.path.join(folder, name)
    with open(path, "w", encoding="utf-8") as handle:
        json.dump(data, handle)
    return path


def cognitive_args(root):
    data = ratchets.table(root, BUDGETS)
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
    proc = execute(command, SEEDED)
    if check + ".go" not in proc.stdout + proc.stderr:
        raise ratchets.Refuse("positive control of %s did not fire: %s" % (check, (proc.stdout + proc.stderr).strip()))


def exe(path):
    # One place for the Windows suffix of install and build_metrics (rereview R1).
    return path + (".exe" if os.name == "nt" else "")


def install(package, folder):
    # One install form for analyze and crap4go: outside the product module.
    require_success(["go", "install", package], folder, GOBIN=folder)
    return exe(os.path.join(folder, package.rsplit("/", 1)[1].split("@")[0]))


def build_metrics(helper, folder):
    binary = exe(os.path.join(folder, "metrics"))
    require_success(["go", "build", "-o", binary, "."], helper)
    return binary


# tools/testpkg is the factory's test-support package: its readers are tests of other packages, which
# `deadcode -test ./cmd/factory` does not load (t-10687LOQ: Profile in testpkg/copy.go reported on w/dash-int). The
# prefix ends with its slash so tools/testpkgx/ and tools/x/testpkg_helper.go stay judged; `./...` is no way out, it hides
# product code that only tests call.
DEAD_SKIP = "tools/testpkg/"


def analyze(check, root):
    package, args, names = ANALYZERS[check]
    if check == "cognitive":
        args = cognitive_args(root)
    folders = [(n, os.path.join(root, n)) for n in names]
    for label, where in folders:
        if not os.path.isdir(where):
            raise ratchets.Refuse("%s absent" % label)
    out = []
    with tempfile.TemporaryDirectory() as folder:
        executable = install(package, folder)
        name = os.path.basename(executable)
        control(check, [executable] + args)
        for label, where in folders:
            proc = execute([executable] + args, where)
            lines = (proc.stdout + proc.stderr).splitlines()
            if proc.returncode and not lines:
                raise ratchets.Refuse("%s exited %d without a report in %s" % (name, proc.returncode, label))
            if check == "dead":
                lines = [x for x in lines if not x.replace("\\", "/").startswith(DEAD_SKIP)]  # deadcode prints a native path (t-10688LOQ B1)
            out += ["%s: %s" % (label, x) for x in lines] if len(folders) > 1 else lines
    # deadcode and dupl exit zero even for findings.
    return out, []


def metrics(root, factory):
    helper = os.path.join(root, OWN)
    data = ratchets.table(root, BUDGETS)
    with tempfile.TemporaryDirectory() as folder:
        budgets = budgets_file(data, folder)
        binary = build_metrics(helper, folder)
        # L-446PGG: go_metrics is judged by its own binary with the same budgets; each module has its own profile.
        # `go test` exits 0 with "[no test files]", which would leave the helper unjudged, so that refuses.
        judged = [judge(binary, budgets, factory, os.path.join(folder, "factory.out"), "factory")]
        judged.append(judge(binary, budgets, helper, os.path.join(folder, "helper.out"), OWN))
    # The first line stays the factory's, the one CI and ci.py parse; the helper's lines carry its module path.
    print(judged[0][0] + "".join("%s: %s\n" % (OWN, x) for x in judged[1][0].splitlines()), end="")
    return max(judged[0][1], judged[1][1])


def judge(binary, budgets, module, profile, name):
    test = execute(["go", "test", "-coverprofile=" + profile, "./..."], module)
    if test.returncode:
        raise ratchets.Refuse("go test in %s failed: %s%s" % (name, test.stdout, test.stderr))
    if name == OWN and "no test files" in test.stdout:
        raise ratchets.Refuse("%s has no test files" % name)
    proc = execute([binary, "-profile", profile, "-budgets", budgets], module)
    if proc.returncode not in (0, 1) or not proc.stdout.startswith("go-crap: "):
        raise ratchets.Refuse("invalid metrics result in %s: %s%s" % (name, proc.stdout, proc.stderr))
    return proc.stdout, proc.returncode


# W-566PGG, W-567PGG: crap4go is a standing cross-check of go_metrics; its own threshold is never the gate.
CRAP4GO = "github.com/unclebob/crap4go/cmd/crap4go@v0.0.0-20260521190544-bee16dbdadb4"
CRAP_TOLERANCE = 0.05  # crap4go prints one decimal; go_metrics prints twelve digits
COVER_TOLERANCE = 0.05  # percentage points: crap4go prints Cov% with one decimal
C4_ROW = re.compile(r"^(\S+)\s+\S+\s+(\d+)\s+([\d.]+)%\s+([\d.]+)$")
GM_ROW = re.compile(r"::(?:\d+:)?(\S+) crap ([\d.]+) > 0 \(complexity (\d+), covered (\d+)/(\d+)\)(?: defaults (\d+))?(?: crap4go-crap ([\d.]+))?")


def scores(rows):
    # Joined by the bare name: go_metrics prints a method as LINE:name with no receiver (measured 15.12.2026),
    # crap4go prints Recv.name; a name in several files or receivers is one multiset of (complexity, CRAP, coverage %).
    table = collections.defaultdict(list)
    for name, *triple in rows:
        table[name.rsplit(".", 1)[-1]].append(tuple(triple))
    # Rereview R3: crap4go rounds CRAP to one decimal, so a tie fell through to coverage in reverse order; at one
    # complexity CRAP falls as coverage rises, so (complexity, coverage, -CRAP) orders both tools alike.
    return {name: sorted(rows, key=lambda t: (t[0], t[2] or 0.0, -t[1])) for name, rows in table.items()}


def gm_triple(m):
    # No statements (0/0): crap4go scores 0 % (coverage.go CoverageForRange), go_metrics 100 % (score()); by the
    # Lead's ruling on rereview R2 such a function is compared on complexity only, so its coverage is None.
    covered, total = int(m[4]), int(m[5])
    if m[6] is None or m[7] is None:
        # AR-28: a line from a run without -defaults would need a guess (n=0), so it cannot be judged.
        raise ratchets.Refuse("go_metrics line lacks 'defaults' or 'crap4go-crap': %s" % m[0])
    # crap4go counts a default clause (switch, type switch, select) as one more complexity, go_metrics does not
    # (measured 15.12.2026 on piece 2: CheckArgs 11 vs 10, compileRow 5 vs 4, runCommand 9 vs 8); go_metrics prints
    # its own score() at c+n, so the formula lives in one place.
    return m[1], int(m[3]) + int(m[6]), float(m[7]), 100.0 * covered / total if total else None


def differs(x, y):
    # y is go_metrics' record; a None coverage (0/0) is judged on complexity alone.
    return x[0] != y[0] or y[2] is not None and (
        abs(x[1] - y[1]) > CRAP_TOLERANCE + 1e-9 or abs(x[2] - y[2]) > COVER_TOLERANCE + 1e-9)


def cross_findings(c4_text, gm_text):
    c4 = scores((m[1], int(m[2]), float(m[4]), float(m[3])) for m in map(C4_ROW.match, map(str.strip, c4_text.splitlines())) if m)
    gm = scores(map(gm_triple, filter(None, map(GM_ROW.search, gm_text.splitlines()))))
    if not c4 or not gm:
        raise ratchets.Refuse("crap4go cross-check parsed %d crap4go and %d go_metrics functions" % (len(c4), len(gm)))
    out = []
    for name in sorted(set(c4) | set(gm)):
        a, b = c4.get(name, []), gm.get(name, [])
        # Measured 15.12.2026 on factory/: crap4go lists every function (31 of 31), so a name in one list only is a finding either way.
        if len(a) != len(b) or any(map(differs, a, b)):
            out.append("%s: crap4go %s, go_metrics %s (complexity, CRAP, coverage %%)" % (name, a or "absent", b or "absent"))
    return out


def zeroed_budgets(root):
    # A budgets.json that cannot be read as the two rows is "cannot judge" with the key named, as cognitive_args does.
    data = ratchets.table(root, BUDGETS)
    for key in ("crap_limit", "go_cyclomatic"):
        try:
            row = data["rows"][key]
            ok = type(row["ceiling"]) is int
        except (KeyError, TypeError):
            ok = False
        if not ok:
            raise ratchets.Refuse("%s or its twin in forge/project: rows.%s.ceiling must be an integer" % (BUDGETS, key))
        row["ceiling"] = 0  # every function is listed as a finding with its scores
    return data


def cyclomatic_report(binary, budgets, module):
    proc = execute([binary, "-cyclomatic", "-budgets", budgets], module)
    if proc.returncode not in (0, 1) or not proc.stdout.startswith("go-cyclomatic: "):
        raise ratchets.Refuse("invalid cyclomatic result in %s: %s%s" % (module, proc.stdout, proc.stderr))
    return proc.returncode, proc.stdout.splitlines()


def cyclomatic(root, factory):
    """The go_cyclomatic limit of the full run with no test run, so it can be asked on a builder's machine."""
    helper = os.path.join(root, OWN)
    data = ratchets.table(root, BUDGETS)
    rows = zeroed_budgets(root)  # no control function is over the real limit: it runs at 0
    findings, heads = [], []
    with tempfile.TemporaryDirectory() as folder:
        binary = build_metrics(helper, folder)
        budgets = budgets_file(data, folder)
        if cyclomatic_report(binary, budgets_file(rows, folder, "budgets0.json"), SEEDED)[0] != 1:
            raise ratchets.Refuse("positive control of cyclomatic did not fire")
        for label, where in (("factory", factory), (OWN, helper)):
            head, *lines = cyclomatic_report(binary, budgets, where)[1]
            heads.append("%s: %s" % (label, head))
            findings += ["%s: %s" % (label, x.removeprefix("new: ")) for x in lines]
    return findings, heads


def crap4go_findings(root, factory):
    helper = os.path.join(root, OWN)
    rows = zeroed_budgets(root)
    with tempfile.TemporaryDirectory() as folder:
        work = os.path.join(folder, "factory")  # crap4go writes target/coverage into its working folder
        shutil.copytree(factory, work)
        zero = budgets_file(rows, folder)
        crap4go = install(CRAP4GO, folder)
        binary = build_metrics(helper, folder)
        c4 = execute([crap4go], work)
        if c4.returncode:
            raise ratchets.Refuse("crap4go exited %d: %s" % (c4.returncode, c4.stdout + c4.stderr))
        gm = execute([binary, "-profile", os.path.join(work, "target", "coverage", "coverage.out"), "-budgets", zero, "-defaults"], work)
    if gm.returncode not in (0, 1):
        raise ratchets.Refuse("go_metrics exited %d: %s" % (gm.returncode, gm.stdout + gm.stderr))
    return cross_findings(c4.stdout, gm.stdout)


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
    if check == "cyclomatic":
        return cyclomatic(root, factory)
    if check in ANALYZERS:
        return analyze(check, root)
    return tool_result(check, factory)


def report(check, findings, coverage):
    print("%s: %d findings" % (check, len(findings)))
    for line in coverage:
        print(line)
    for index, finding in enumerate(findings, 1):
        print(ratchets.finding("go-%s::%d" % (check, index), finding))
    return bool(findings)


def run(argv):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("check", choices=("fmt", "mod", "crap", "crap4go", "cyclomatic", *GO, *ANALYZERS))
    ap.add_argument("--root")
    a = ap.parse_args(argv)
    root = os.path.abspath(ratchets.root_of(a))
    factory = os.path.join(root, "factory")
    if not os.path.isfile(os.path.join(factory, "go.mod")):
        raise ratchets.Refuse("factory/go.mod absent")
    if not shutil.which("go"):
        raise ratchets.Refuse("go absent; install the Go toolchain")
    if a.check == "crap":
        return metrics(root, factory)
    if a.check == "crap4go":
        return report("crap4go", crap4go_findings(root, factory), [])
    findings, coverage = findings_for(a.check, root, factory)
    return report(a.check, findings, coverage)


def main(argv):
    return ratchets.guarded(run, argv)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
