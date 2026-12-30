# card: L-469LOQ
"""landing.py on one temp git world: the ccr-31bbe3ed-ng613n shape (a merge of main with -s ours drops main's files)."""
import os
import subprocess
import sys

import pytest

TOOL = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools", "landing.py")


def g(d, *a):
    r = subprocess.run(["git", "-C", d, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"] + list(a),
                       check=True, capture_output=True, text=True)
    return r.stdout.strip()


def put(d, name):
    p = os.path.join(d, name)
    os.makedirs(os.path.dirname(p), exist_ok=True)
    with open(p, "w") as fh:
        fh.write(name * 20)  # long body so a rename is detected as one
    g(d, "add", "-A")
    g(d, "commit", "-qm", "c " + name)


def run(d, head, base="main", env=None):
    cmd = [sys.executable, "-B", TOOL, "--root", d, "--head", head] + (["--base", base] if base else [])
    r = subprocess.run(cmd, capture_output=True, text=True, env=dict(os.environ, **(env or {})))
    return r.returncode, r.stdout


@pytest.fixture(scope="module")
def w(tmp_path_factory):
    d = str(tmp_path_factory.mktemp("w"))
    g(d, "init", "-q", "-b", "main")
    put(d, "a.txt")
    g(d, "branch", "own")
    g(d, "branch", "ours")
    put(d, "f/new1.txt")
    g(d, "checkout", "-q", "own")
    g(d, "rm", "-q", "a.txt")
    g(d, "commit", "-qm", "del a")
    put(d, "b.txt")
    g(d, "mv", "b.txt", "c.txt")
    g(d, "commit", "-qm", "rename b")
    g(d, "checkout", "-q", "ours")
    put(d, "own.txt")
    g(d, "merge", "-q", "main", "-m", "merge main normally")
    first = g(d, "rev-parse", "HEAD")
    g(d, "checkout", "-q", "main")
    put(d, "f/new2.txt")
    g(d, "checkout", "-q", "ours")
    g(d, "merge", "-q", "-s", "ours", "main", "-m", "merge main ours")
    bad = g(d, "rev-parse", "HEAD")
    g(d, "checkout", "-qb", "hop2", first)
    put(d, "h.txt")
    g(d, "merge", "-q", "ours", "-m", "take ours")
    g(d, "checkout", "-qb", "door", "ours")
    g(d, "checkout", "main", "--", "f/new2.txt")
    g(d, "commit", "-qm", "restore")
    g(d, "rm", "-q", "f/new2.txt")
    g(d, "commit", "-qm", "delete on purpose")
    return d, first[:8], bad[:8]


@pytest.mark.parametrize("head", ["ours", "hop2"])
def test_ours_merge_named_in_both_hops(w, head):
    d, first, bad = w
    code, out = run(d, head)
    assert code == 1 and "f/new2.txt" in out and "f/new1.txt" not in out
    assert "merge " + bad in out and first not in out and "door:" in out


@pytest.mark.parametrize("head", ["own", "main", "door"])
def test_own_delete_rename_plain_and_the_door_are_green(w, head):
    assert run(w[0], head)[0] == 0


def test_bad_refs_are_named_and_forge_base_is_honoured(w):
    d = w[0]
    assert "nope" in run(d, "ours", base="nope")[1] and run(d, "ours", base="nope")[0] == 2
    code, out = run(d, "nope")
    assert code == 2 and "nope" in out
    assert run(d, "ours", base=None, env={"FORGE_BASE": "main"})[0] == 1


def test_default_base_follows_the_named_head(w, tmp_path):  # expected from: L-654BVV spec T4: a checkout older than the merge that lost a file
    g(w[0], "clone", "-q", "-b", "main", w[0], str(tmp_path))
    g(str(tmp_path), "update-ref", "refs/remotes/origin/main", "origin/ours")
    code, out = run(str(tmp_path), "origin/hop2", base=None, env={"GITHUB_ACTIONS": "", "FORGE_BASE": ""})
    assert code == 0, out


# expected from: dispatch t-10843IMT item 2 (a changed file's line beginning with seven `<` or `>` and a space is named with its
# line number; indented, mid-line, `=` alone, binary, deleted and unchanged files are not); review t-10849IMT F3, F5 (a bare
# marker and the diff3 base line count; a failing git grep is "cannot judge"); markers are built from pieces
def test_conflict_marker_in_a_changed_file_is_red(tmp_path):
    d = str(tmp_path)
    ours, theirs, mid = "<" * 7 + " HEAD", ">" * 7 + " main", "=" * 7

    def commit(files, rm=()):
        for name, text in files.items():
            (tmp_path / name).parent.mkdir(exist_ok=True)
            (tmp_path / name).write_bytes(text.encode())
        for name in rm:
            (tmp_path / name).unlink()
        g(d, "add", "-A")
        g(d, "commit", "-qm", "c")

    g(d, "init", "-q", "-b", "main")
    commit({"old.md": ours + "\n", "gone.md": theirs + "\n"})
    g(d, "checkout", "-qb", "legal")
    commit({"ok.md": "  %s\nsee %s\n%s\n%sx\n" % (ours, theirs, mid, "<" * 7), "bin": "\0\n" + ours + "\n"}, rm=["gone.md"])
    code, out = run(d, "legal")
    assert code == 0 and "no conflict marker" in out, out
    commit({"a b/\u0444.md": "one\n%s\ntwo\n%s\n%s\n" % (ours, mid, theirs)})
    code, out = run(d, "legal")
    assert code == 1 and [x.strip() for x in out.splitlines()[1:-1]] == ["a b/\u0444.md:2", "a b/\u0444.md:5"] and "resolve the merge" in out, out
    commit({"a b/\u0444.md": "%s\r\n%s\n%sx\n" % ("<" * 7, "|" * 7, "|" * 8)})
    code, out = run(d, "legal")
    assert code == 1 and [x.strip() for x in out.splitlines()[1:-1]] == ["a b/\u0444.md:1", "a b/\u0444.md:2"] and "is indented" in out, out
    g(d, "config", "grep.threads", "x")
    code, out = run(d, "legal")
    assert code == 2 and "git grep" in out, out


# expected from: forge/specs/20261224-landing-kept-side-spec.md, rules 2-6 and its test rows 1-9 in that order (`both` is row 6's
# guard of rule 1: an attribute moves git's merge only where both parents edit the file)
def write(d, msg, *changed, mark="new", name="k.txt"):
    with open(os.path.join(d, name), "w") as fh:
        fh.write("".join("line %d %s\n" % (n, mark if n in changed else "") for n in range(10)))
    g(d, "add", "-A")
    g(d, "commit", "-qm", msg)
    return g(d, "rev-parse", "HEAD")


def write_text(d, name, text):
    with open(os.path.join(d, name), "w", newline="\n") as fh:  # a commit object written by hand takes no CRLF (Windows)
        fh.write(text)


def signed_commit(d, tree, parent):
    """A commit written by hand: no signing tool is needed for log.showSignature to print about it."""
    who = "t <t@t> 2000000000 +0000"
    sig = "gpgsig -----BEGIN SSH SIGNATURE-----\n abc\n -----END SSH SIGNATURE-----"
    write_text(d, ".git/signed", "tree %s\nparent %s\nauthor %s\ncommitter %s\n%s\n\nsigned\n" % (tree, parent, who, who, sig))
    return g(d, "hash-object", "-t", "commit", "-w", ".git/signed")


@pytest.fixture(scope="module")
def kw(tmp_path_factory):
    d = str(tmp_path_factory.mktemp("k"))
    g(d, "init", "-q", "-b", "main")
    base = write(d, "base")
    m1 = write(d, "main edits k", 1)

    def branch(name, start):
        g(d, "checkout", "-qb", name, start)
        put(d, name + ".own")

    def ours(*others):
        g(d, "merge", "-q", "-s", "ours", *others, "-m", "ours")
        return g(d, "rev-parse", "HEAD")

    branch("b", base)
    x = ours(m1)
    mirror = g(d, "commit-tree", x + "^{tree}", "-p", m1, "-p", x + "^1", "-m", "mirror")
    branch("both", base)
    write(d, "own edit", 9)
    both = ours(m1)
    g(d, "checkout", "-q", "main")
    put(d, "n.txt")
    write(d, "main edits k again", 1, 5)
    branch("later", "b")
    g(d, "merge", "-q", "main", "-m", "merge main")
    branch("incidental", "b")
    write(d, "another line", 9)
    for name, msg in (("declared", "keep\n\nkept: k.txt"), ("mentioned", "not kept: k.txt")):
        g(d, "checkout", "-qb", name, "b")
        g(d, "commit", "-q", "--allow-empty", "-m", msg)
    branch("restored", "b")
    write(d, "restore", 1)
    g(d, "checkout", "-qb", "driver", "b")
    write_text(d, ".gitattributes", "k.txt merge=mydriver\n")
    put(d, "driver.own")
    for name, line in (("c1", 3), ("c2", 7)):
        g(d, "checkout", "-qb", name, base)
        write(d, name, line)
    branch("oct", base)
    octo = ours("c1", "c2")
    branch("half", "oct")
    write(d, "restore c1 only", 3)
    branch("clash", base)
    write(d, "same line", 1, mark="mine")
    ours(m1)
    branch("hand", base)
    g(d, "merge", "-q", "--no-commit", m1)
    write(d, "hand edit in the merge", 1, 8)
    g(d, "checkout", "-qb", "chmod", base)
    os.chmod(os.path.join(d, "k.txt"), 0o755)
    g(d, "add", "--chmod=+x", "k.txt")
    g(d, "commit", "-qm", "executable")
    branch("mode", base)
    mode = ours("chmod")
    # signed commits: one over `b`'s tree, one deleting k.txt from base
    signed = signed_commit(d, g(d, "rev-parse", "b^{tree}"), x)
    write_text(d, ".git/empty", "")  # os.devnull is no file git can hash on Windows
    gone = signed_commit(d, g(d, "hash-object", "-t", "tree", "-w", ".git/empty"), base)  # base holds k.txt alone
    g(d, "checkout", "-qb", "other", base)
    write_text(d, ".gitattributes", "k.txt -merge\n")
    put(d, "other.own")
    return d, {"signed": signed, "gone": gone, "mirror": mirror, "x8": x[:8], "mirror8": mirror[:8], "both8": both[:8], "oct8": octo[:8], "mode8": mode[:8]}


ROW = "k.txt  (merge {%s} kept its parent %d's text)"


@pytest.mark.parametrize("head,code,said", [
    ("b", 1, ROW % ("x8", 1)), ("mirror", 1, ROW % ("mirror8", 2)),
    ("later", 1, ROW % ("x8", 1)),
    ("incidental", 1, ROW % ("x8", 1)),
    ("declared", 0, "no merge kept one side"), ("mentioned", 1, ROW % ("x8", 1)),
    ("restored", 0, "no merge kept one side"),
    ("driver", 0, "landing: note, k.txt kept one side at merge {x8}, not judged here: merge driver mydriver"),
    ("both", 1, ROW % ("both8", 1)),
    ("oct", 1, ROW % ("oct8", 1)), ("half", 1, ROW % ("oct8", 1)),
    ("clash", 0, "no merge kept one side"),
    ("hand", 0, "no merge kept one side"),
    ("mode", 1, ROW % ("mode8", 1))])
def test_a_merge_that_kept_one_side(kw, head, code, said):
    d, ids = kw
    got, out = run(d, ids.get(head, head))
    assert got == code and said.format(**ids) in out, out


# expected from: review t-10962HJZ F1 and F3 (forge/specs/reviews/20261224-t-10962HJZ-kept-side-code.md), their test rows;
# `gone`: re-review finding N1, the spec's "Local git config": a signed commit's deletion stays a deletion
@pytest.mark.parametrize("head,key,value,code,said", [
    ("signed", "log.showSignature", "true", 1, [ROW % ("x8", 1)]),
    ("gone", "log.showSignature", "true", 0, ["no path lost silently"]),
    ("b", "merge.verbosity", "x", 2, ["cannot judge: git merge-tree", "2.43.0"])])
def test_local_config_cannot_break_the_kept_side_judgment(kw, head, key, value, code, said):
    d, ids = kw
    got, out = run(d, ids.get(head, head), env={"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": key, "GIT_CONFIG_VALUE_0": value})
    assert got == code and all(part.format(**ids) in out for part in said), out
