# card: C1-5
"""The ONE secret scanner (cards C1-5, B8): secret_scan.py [--root D] --staged | --range <a>..<b> | --range <sha>

Every pattern is a row of the table the key secret_patterns of forge/project/project.json names (JSON syntax, valid YAML);
no hook holds a pattern of its own.
--staged scans the index; --range scans every blob added or changed in the commits of `git rev-list <spec>` (a bare sha =
that commit's whole history). The matched value is never printed. Exit 0 clean, 1 found, 2 cannot judge (that key, or the
table absent or malformed, git failing).
"""
import argparse
import errno
import fnmatch
import functools
import json
import os
import re
import subprocess
import sys
import tempfile

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from hio import io as HIO  # noqa: E402

# the git hooks' doors of a Cannot by its kind: one text per kind, chosen by the kind and never by the words of the refusal
KIND_DOORS = {
    "table": "restore the table the key secret_patterns names from git, or correct that key in forge/project/project.json",
    "key": "repair the key named above in forge/project/project.json, or restore that file from git; a branch older than the "
           "file: git checkout main -- forge/project/project.json, commit, then git merge main"}
KEYS = {"id", "kind", "pattern", "what"}
SCHEMA = "secret-patterns/2"  # /2 adds the optional row field `ref` (L-449PGG); the /1 reader refused any extra key
KINDS = ("path_glob", "token_regex")  # block_regex: the Go reader accepts it (C4-11); this hook refuses it until the OB-2 switch moves the hook to the one parser
LIMITS = {"percent_rounds": 3, "unescape_rounds": 8}  # the Go reader's decode bounds (secret_rows.go LoadWithPatterns)
# What Go's strings.TrimSpace trims: Python's str.strip() less \x1c-\x1f, measured over every code point (t-10490LOQ F13)
GO_SPACE = "".join(chr(c) for c in range(0x3001) if chr(c).isspace() and not 0x1c <= c <= 0x1f)
KEEP = ("GIT_INDEX_FILE", "GIT_DIR", "GIT_WORK_TREE")  # the repository git is committing (t-1983 F1); no other GIT_*
RAW = ("--raw", "-z", "--no-renames", "--no-abbrev", "--diff-filter=ACMRT")


class Cannot(Exception):
    """The scan cannot be judged; the message is the whole refusal text, kind (git, key or table) picks a hook's door."""

    def __init__(self, text, kind="git"):
        super().__init__(text)
        self.kind = kind


def git(root, *args, feed=None):
    try:
        r = subprocess.run(["git", "-C", root] + list(args), capture_output=True, env=HIO.genv(KEEP), input=feed)
    except (OSError, subprocess.SubprocessError) as exc:
        raise Cannot("git failed: %s" % exc)
    if r.returncode:
        raise Cannot("git %s failed: %s" % (args[0], r.stderr.decode("utf-8", "replace").strip() or r.returncode))
    return r.stdout


def toplevel(cwd="."):
    return git(cwd, "rev-parse", "--show-toplevel").decode("utf-8", "replace").strip()


def bad(path, why, row=None):
    """A fault of the table: path and key stand first, so accept's 300 characters keep them and may cut the cause."""
    raise Cannot("restore %s from git, or correct the key secret_patterns in forge/project/project.json: %s%s" % (
        HIO.clip(path, 120), "row %s: " % row if row else "", why), "table")


def check_row(r, seen, bad):
    """One table row: its shape, a unique id, a known kind, a compiling pattern (r gets `rx`); else Cannot."""
    rid = r.get("id") if isinstance(r, dict) else None
    if not isinstance(r, dict) or set(r) not in (KEYS, KEYS | {"ref"}) or not all(isinstance(r[k], str) and r[k] for k in r):
        bad("a row needs the non-empty text fields id, kind, pattern, what (and optionally ref)", rid if isinstance(rid, str) else None)
    if r["id"] in seen or r["kind"] not in KINDS:
        bad("duplicate id or kind outside path_glob|token_regex", r["id"])
    seen.add(r["id"])
    if "ref" in r and r["kind"] != "token_regex":
        bad("ref belongs to a token_regex row", r["id"])
    if r["kind"] == "token_regex":
        # re.ASCII: \b is RE2's ASCII \b, and the table writes RE2's \s as [\t\n\f\r ] (Python's ASCII \s adds \v) (t-10490LOQ
        # F3, F10). Residual, narrower in Python: RE2's (?i) folds U+212A to k and U+017F to s, re.ASCII does not.
        try:
            r["rx"] = re.compile(r["pattern"], re.ASCII)
            r["rf"] = re.compile(r["ref"], re.ASCII) if "ref" in r else None
        except re.error as exc:
            bad("pattern or ref does not compile: %s" % exc, r["id"])
        if r["rx"].search("") or r["rf"] is not None and "secret" in r["rx"].groupindex:  # the Go reader refuses both
            bad("pattern matches the empty string, or ref beside a `secret` group", r["id"])


def no_repeat(pairs):
    """A repeated key is refused, as the Go reader's local.DecodeJSON refuses it (t-10490LOQ F12): one answer."""
    if len(dict(pairs)) != len(pairs):
        raise ValueError("a repeated key")
    return dict(pairs)


def check_decode(lim, bad):
    """`decode` as the Go reader takes it (secret_rows.go LoadWithPatterns): absent or null is its defaults, a field absent
    or null is 0, each an integer within its limit (t-10490LOQ F12); the forge scanner itself decodes nothing."""
    if lim is not None and not (isinstance(lim, dict) and all(
            k in LIMITS and (v is None or type(v) is int and 0 <= v <= LIMITS[k]) for k, v in lim.items())):
        bad("decode is not {%s} within %s" % (", ".join(LIMITS), LIMITS))


def load_table(root, say=None):
    """Return the rows (dicts, token rows with a compiled `rx`); anything else is Cannot naming the file, the row, the door.
    say: takes the one line about faults of other keys of the data file; it never comes before a refusal of the key."""
    values, faults, note = HIO.project_keys(root, ("secret_patterns",))
    if faults:
        raise Cannot("%s: %s" % (HIO.key_door("secret_patterns"), faults["secret_patterns"]), "key")
    if note and say:
        say(note)
    fail = functools.partial(bad, values["secret_patterns"])
    p = os.path.join(root, *values["secret_patterns"].split("/"))
    if not os.path.isfile(p):
        fail("absent")
    try:
        with open(p, encoding="utf-8") as fh:
            doc = json.loads(fh.read(), object_pairs_hook=no_repeat)
    except (OSError, ValueError) as exc:
        fail("unreadable or not JSON syntax (a block-style edit is refused, write JSON): %s" % exc)
    rows = doc.get("rows") if isinstance(doc, dict) else None
    if not isinstance(doc, dict) or set(doc) - {"schema", "rows", "decode"} or doc.get("schema") != SCHEMA or \
            not isinstance(rows, list) or not rows:
        fail('not {"schema": "%s", "rows": [non-empty list], optional "decode"}' % SCHEMA)
    check_decode(doc.get("decode"), fail)
    seen = set()
    for r in rows:
        check_row(r, seen, fail)
    return rows


def blob_answer(p, err, sha):
    """Ask the running `cat-file --batch` for one blob; anything but the whole blob is Cannot."""
    try:
        p.stdin.write(sha.encode("ascii") + b"\n")
        p.stdin.flush()
    except OSError as exc:  # git ended before it read the id (t-11067XHI): the refusal is its own words, below
        if not isinstance(exc, BrokenPipeError) and exc.errno != errno.EINVAL:  # EINVAL: Windows' broken pipe (subprocess._stdin_write)
            raise
    head = p.stdout.readline().split()  # <sha> blob <size>, else `<sha> missing` or nothing
    size = int(head[2]) if len(head) == 3 and head[1] == b"blob" else -1
    data = p.stdout.read(size + 1) if size >= 0 else b""
    if size < 0 or len(data) != size + 1:
        p.communicate()  # ends git, so its words are whole, and closes the input: the exit of `with` cannot raise over this
        err.seek(0)
        why = err.read().decode("utf-8", "replace").strip() or b" ".join(head).decode("utf-8", "replace")
        raise Cannot("git cat-file failed: %s" % (why or "no answer for %s" % sha))
    return data[:size]


def blobs(root, shas, env=None):
    """Yield each sha's blob bytes, in order, from one `git cat-file --batch` (a process per blob ran a clean push past 300 s).
    One request is answered whole before the next is written: neither pipe can fill, and one blob at a time is held.
    rule_cuts.py::batch is not used: it holds every object in memory and reads a missing one as empty."""
    try:  # stderr is a file, not a pipe nobody reads while the answers flow
        with tempfile.TemporaryFile() as err, subprocess.Popen(["git", "-C", root, "cat-file", "--batch"], stdin=subprocess.PIPE,
                                                              stdout=subprocess.PIPE, stderr=err, env=HIO.genv(KEEP) if env is None else env) as p:
            for sha in shas:
                yield blob_answer(p, err, sha)
    except (OSError, subprocess.SubprocessError) as exc:
        raise Cannot("git failed: %s" % exc)


def parse_raw(out, named=None):
    """Raw -z diff output -> [(commit, path, blob sha)], the commit from the id line `diff-tree --stdin` puts before its
    entries ("" without one), each id line also added to `named`; submodule entries have no blob here and are skipped."""
    t, res, i, commit = out.split(b"\0"), [], 0, ""
    while i < len(t) - 1:
        f = t[i].split()
        if t[i].startswith(b":") and len(f) >= 5:
            if f[1] != b"160000":
                res.append((commit, t[i + 1].decode("utf-8", "replace"), f[3].decode("ascii")))
            i += 2
        else:
            commit = f[0].decode("ascii", "replace") if f else commit  # a path is consumed with its entry, never read here
            if named is not None and f:
                named.add(commit)
            i += 1
    return res


def staged(root):
    return [(p, s) for _, p, s in parse_raw(git(root, "diff", "--cached", *RAW))]


def walk(root, revs):
    """Return (commits newest first, [(commit, path, sha)]) of the blobs each commit adds or changes (merges per parent)."""
    if any(r.startswith("-") and r not in ("--not", "--remotes") and not r.startswith("--remotes=") for r in revs):
        raise Cannot("not a revision: %s" % " ".join(revs))
    commits = git(root, "rev-list", *revs, "--").decode("ascii", "replace").split()
    feed = "".join(c + "\n" for c in commits).encode("ascii")
    named = set()  # diff-tree --stdin passes an absent commit over with exit 0: --always names each one it read
    ents = parse_raw(git(root, "diff-tree", "--stdin", "--always", "-r", "-m", "--root", *RAW, feed=feed), named) if commits else []
    if named != set(commits):
        raise Cannot("git diff-tree named %d commits of the %d asked for" % (len(named), len(commits)))
    return commits, ents


def is_ref(r, line):
    """A row with `ref` spares a match whose value (the text after the first : or =, to the line end) is only a variable reference."""
    m = r["rx"].search(line)
    if not m or r["rf"] is None:
        return False
    cut = re.search("[:=]", m.group(0))
    return bool(cut) and bool(r["rf"].match(line[m.start() + cut.end():].strip(GO_SPACE)))


def scan(root, rows, ents):
    """ents: (label, path, sha). Return finding lines; one per row and file, the value is never in them."""
    out, seen = [], set()
    texts = blobs(root, list(dict.fromkeys(sha for _, _, sha in ents)))  # no entry: never started, no process
    for label, path, sha in ents:
        hits = [(r, 0) for r in rows if r["kind"] == "path_glob" and fnmatch.fnmatchcase(
            (path if "/" in r["pattern"] else path.rsplit("/", 1)[-1]).lower(), r["pattern"].lower())]
        if sha not in seen:  # a blob is read once, at the newest commit that carries it
            seen.add(sha)
            todo = [r for r in rows if r["kind"] == "token_regex"]
            text = next(texts).decode("utf-8", "replace")
            for n, line in enumerate(text.split("\n"), 1):
                for r in [r for r in todo if r["rx"].search(line) and not is_ref(r, line)]:
                    todo.remove(r)
                    hits.append((r, n))
                if not todo:
                    break
        out += ["secret: %s %s:%d row %s (%s)" % (label, path, n, r["id"], r["what"]) for r, n in hits]
    return out


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    g = ap.add_mutually_exclusive_group(required=True)
    g.add_argument("--staged", action="store_true")
    g.add_argument("--range", dest="rng")
    # L-526LOQ: with --range, skip commits already on a remote ref (pre-push judged them; a rebased branch re-lists them)
    ap.add_argument("--unpushed", action="store_true")
    ap.add_argument("--root")
    a = ap.parse_args(argv)
    notes = []  # printed after the verdict's text: accept shows only the first 300 characters of stderr
    try:
        root = a.root or toplevel()
        rows = load_table(root, notes.append)
        ents = [("staged", p, s) for p, s in staged(root)] if a.staged else \
            [(c[:12], p, s) for c, p, s in walk(root, [a.rng] + (["--not", "--remotes"] if a.unpushed else []))[1]]
        found = scan(root, rows, ents)
    except Cannot as exc:
        print("\n".join(["secret_scan: cannot judge: %s" % exc] + notes), file=sys.stderr)
        return 2
    if found:
        print("\n".join(found))
    for line in notes:
        print(line, file=sys.stderr)
    return 1 if found else 0


if __name__ == "__main__":
    sys.exit(HIO.guard(lambda v, n: main(), "refuse", "none", code=2))
