# card: C1-4
import json
import os
import sys

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))


def test_dispatch_note_names_a_role_every_reader_counts(tmp_path, capsys):
    import dispatch
    import journal
    f = tmp_path / "logs" / "journal" / "s1.jsonl"
    f.parent.mkdir(parents=True)
    f.write_text('{"ts": "2000-01-01T00:00:00Z", "task": "t-4", "event": "dispatch", "by": "lead", "note": "designer: old"}\n'
                 '{"ts": "2000-01-01T00:00:00Z", "task": "t-5", "event": "prepare", "by": "lead", "note": "n", "role": "builder"}\n')
    old = f.read_bytes()
    notes = ["role:builder handle:ab12 node: wl-8", "designer: draft X node: L-1", "node: OB-2; designer fix round r1", "builder: " + "x" * 288, "role:lead x"]
    out = [(journal.main(["--root", str(tmp_path), "--event", "dispatch", "--task", "t-5", "--session", "s1", "--note=" + n]), capsys.readouterr().out) for n in notes]
    entries = journal.load(str(tmp_path))[0]
    got, s = [e[4] for e in entries[2:]], journal.scan(entries)
    assert [r for r, _ in out] == [0, 0, 2, 2, 2] and f.read_bytes().startswith(old) and journal.ROLES == dispatch.ROLES  # expected from: N1 Behaviour, I5; I2; ruling Q2
    assert [o["note"] for o in got] == [notes[0], "role:designer draft X node: L-1"] and list(got[1]) == ["ts", "task", "event", "by", "note"]  # expected from: N1 Behaviour, item 3; I4
    assert [w for w in ("role:<role> ", "scout|builder|critic|designer", "nothing written") if w not in out[2][1]] == [] and "over 300" in out[3][1]  # expected from: N1 ROLE_DOOR; section 3 BEYOND
    assert (s["t-5"]["cur"], s["t-4"]["cur"], journal.NODE_RE.search(got[1]["note"]).group(1)) == ("designer", "?", "L-1")  # expected from: N1 Behaviour; I2; 1.6 Part B


def cut_repo(tmp_path, base=True):
    """main with x; piece branch P adds piece.py; w/t-1 cut from P adds fix.py; the prepare line records P's head (base) or not."""
    import subprocess
    r = tmp_path / "r"
    r.mkdir()

    def git(*a):
        return subprocess.run(["git", "-C", str(r), "-c", "user.email=a@b", "-c", "user.name=n"] + list(a), check=True, capture_output=True, text=True).stdout.strip()
    git("init", "-q", "-b", "main")
    for br, f in (("main", "x"), ("piece", "piece.py"), ("w/t-1", "fix.py")):
        br == "main" or git("checkout", "-q", "-b", br)
        (r / f).write_text("1")
        git("add", "-A", ".")
        git("commit", "-q", "-m", f)
    git("update-ref", "refs/remotes/origin/main", "main")
    sha = git("rev-parse", "piece")
    (r / "logs" / "journal").mkdir(parents=True)
    line = {"ts": "2026-11-25T10:00:00Z", "task": "t-1", "event": "prepare", "note": "p", "role": "builder", "owns": ["fix.py"]}
    (r / "logs" / "journal" / "o.jsonl").write_text(json.dumps({**line, **({"base": sha} if base else {})}) + "\n")
    return str(r)


# expected from: L-445PGG (accept diffs the task branch against the commit it was cut from; an older prepare keeps origin/main and says so)
def test_owns_check_uses_the_cut_base(tmp_path):
    import journal
    root = cut_repo(tmp_path)
    got = journal.owns_line(root, "t-1")
    assert got == "owns check against its cut base %s: nothing beyond the owns" % journal.load(root)[0][0][4]["base"][:9] and journal.base_line(root, "t-1") == ""
    assert "piece.py" not in journal.mechanism_line(root, "t-1")


def test_owns_check_without_base_falls_back_and_says_so(tmp_path):
    import journal
    root = cut_repo(tmp_path, base=False)
    assert "records no base" in journal.base_line(root, "t-1") and "piece.py" in journal.owns_line(root, "t-1") and "origin/main" in journal.owns_line(root, "t-1")


# expected from: L-464WAS (a role-less 301-character note names its length and its role in one refusal, one line each)
def test_note_vet_names_every_problem_at_once(tmp_path, capsys):
    import journal
    code = journal.main(["--root", str(tmp_path), "--event", "dispatch", "--task", "t-5", "--session", "s1", "--note=" + "x" * 301])
    out = capsys.readouterr().out.splitlines()
    assert code == 2 and len(out) == 2 and "over 300" in out[0] and "role:<role>" in out[1]
