# card: L-705ZSB
"""This project's own words of a dispatch: the Go duty, the toolchain words of a cloud host, the go-test line.

dispatch.py loads this file from --root by the key dispatch_module and calls duty() and facts(); a fault here is one line of `new`."""
import os
import re

from dispatch import NEW, TICKS, read_text

# retro sweep F8: Go complexity over the limit was seen only on CI
GO_CLAUSE = ("; run python -B forge/tools/go_checks.py cyclomatic after your last Go edit (no test run; go-crap on CI "
             "adds coverage: c * c * (1 - covered)^3 + c above 20 is red, c the complexity); run go test always with -count=1 (forge/project/PAGES.md)")
GO_DIRS = ("factory/tools", "factory/cmd")
CLOUD_GO = "; GOTOOLCHAIN=%s stands before factory_build.py package, go_checks.py runs without it"
GO_TEST = re.compile(r"\bgo(?:\s+-C\s+\S+)?\s+test\b([^;&|`]*)")
QUOTED = re.compile(r"'[^']*'|\"[^\"]*\"")  # a `|` of a -run pattern ends no command inside quotes; a quoted target stays a target
CMD_TESTS = re.compile(r"\./cmd/(?:factory(?![\w-])|\.\.\.)|(?<![\w./])\./\.\.\.")  # a target that runs the command's own tests
CMD_TESTS_LINE = ("go test: the command's own tests in ./cmd/factory run the changed packages too and stand in no named target "
                  "-- name ./cmd/factory in the DoD's go test (./... is the full set, CI runs it; a fact, nothing is refused)")


def go_owns(path):
    """An owned .go file, or a folder (a name with no suffix) of the factory's Go trees."""
    q = NEW.sub("", path).replace("\\", "/").rstrip("/")
    return q.endswith(".go") or not os.path.splitext(q)[1] and any("/%s/" % d in "/%s/" % q for d in GO_DIRS)


def go_toolchain(root):
    """The `toolchain` line of factory/go.mod, or None when there is not exactly one. factory_build.py::toolchain reads the same
    line but cannot be asked for it: it runs `go` and reads its own checkout."""
    got = re.findall(r"(?m)^toolchain[ \t]+(\S+)", read_text(root, "factory/go.mod")[0] or "")
    return got[0] if len(got) == 1 else None


def duty(role, root, rels, cloud):
    """The text that joins the `duties:` line after the cloud words: on a cloud host the toolchain, any role; a builder's Go duty."""
    if not any(go_owns(q) for q in rels):
        return ""
    pin = go_toolchain(root) if cloud else None
    return (CLOUD_GO % pin if pin else "") + (GO_CLAUSE if role == "builder" else "")


def facts(role, root, dod, rels):  # retro bd3b7f8f: two tests of ./cmd/factory failed on CI after a narrow run
    owned = [NEW.sub("", r) + "/" for r in rels]  # a test file or its data reaches no other package's tests
    if role != "builder" or not any(q.startswith("factory/tools/") and not q.endswith("_test.go/") and "/testdata/" not in q for q in owned):
        return []
    runs = GO_TEST.findall(QUOTED.sub(lambda m: re.sub(r"[;&|`]", " ", m[0]), " ".join(TICKS.findall(dod or ""))))
    return [CMD_TESTS_LINE] if runs and not any(CMD_TESTS.search(r) for r in runs) else []
