# card: L-739ZSB
"""The sums of runs leave for the private repository: here a bare repository in tmp_path and made-up numbers.

expected from: forge/specs/20261230-exam-prices-private-spec.md, section 1, section 4 (states, I1 I5 I6) and N1."""
import hashlib
import json
import os
import pathlib
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import run_share
import spend_share
from test_spend_share import bare, git

ROW = '{"run": "a", "price": 1.25, "tokens": {"m": {"in": 10}}, "wall_s": 3}\n'
CUT = '{"run": "a", "wall_s": 3, "figures": "private"}\n'
FILES = {"measure/runs/x/runs.jsonl": ROW, "measure/runs/x/notes.md": "cost 4.50 USD, 2 turns\r\n"}


def put(at, text):
    at.parent.mkdir(parents=True, exist_ok=True)
    at.write_bytes(text.encode("utf-8") if isinstance(text, str) else text)


@pytest.fixture
def world(tmp_path, monkeypatch):
    """(root, address of an empty private repository, the setting file); a file address stands for the https one."""
    monkeypatch.setattr(spend_share, "ADDRESS", r"(.+)")
    monkeypatch.setattr(spend_share, "PAUSE", (0, 0))
    monkeypatch.setattr(spend_share, "ROUNDS", 1)
    monkeypatch.setattr(spend_share, "visible", lambda url, *a: ("private", ""))
    monkeypatch.delenv("CLAUDE_CODE_REMOTE", raising=False)
    root, url = tmp_path / "root", bare(tmp_path / "private.git")
    subprocess.run(["git", "init", "-q", str(root)], check=True)
    for rel, text in FILES.items():
        put(root / rel, text)
    setting = spend_share.setting_file()
    assert os.path.realpath(setting).startswith(os.path.realpath(tmp_path.parent))  # conftest: not the real home
    os.makedirs(os.path.dirname(setting))
    with open(setting, "w", encoding="utf-8") as fh:
        json.dump({"repository": url}, fh)
    return root, url, setting


def run(root, *args):
    return run_share.main(list(args) + ["--root", str(root)])


def tree(root):
    return {p.relative_to(root).as_posix(): p.read_bytes() for p in (root / "measure").rglob("*") if p.is_file()}


def theirs(tmp_path, url, rel, text):
    """A commit of another computer on the branch, holding `text` at `rel`."""
    work = tmp_path / "other"
    subprocess.run(["git", "init", "-q", str(work)], check=True)
    at = ["--work-tree=%s" % work]
    if git(url, "for-each-ref", "refs/heads/forge-runs"):
        git(work / ".git", *at, "fetch", "-q", url, "forge-runs")
        git(work / ".git", *at, "reset", "-q", "--hard", "FETCH_HEAD")
    put(work / rel, text)
    git(work / ".git", *at, "add", "-A")
    git(work / ".git", *at, "commit", "-q", "-m", "theirs")
    git(work / ".git", "push", "-q", url, "HEAD:refs/heads/forge-runs")


def test_no_byte_is_cut_unless_the_private_copy_stands(tmp_path, monkeypatch, capsys, world):
    root, url, setting = world
    before, reads, real = tree(root), [], run_share.Runs.take

    def spoiled(clone):  # the second fetch of a call is the read-back
        got = real(clone)
        reads.append(got)
        if len(reads) == 2:
            put(tmp_path / clone.shared / "measure/runs/x/runs.jsonl", "other\n")
        return got

    def stays():
        assert run(root, "strip", "measure") == 3 and tree(root) == before
        assert url not in "".join(capsys.readouterr())

    put(root / "measure/key.md", "AKIA" + "Q7" * 8 + " 2 USD\n")  # a text of a secret's form
    before = tree(root)
    stays()
    os.remove(root / "measure/key.md")
    before = tree(root)
    with monkeypatch.context() as m:
        m.setattr(run_share.Runs, "take", spoiled)
        stays()  # the copy read back differs
    put(root / "measure/late.md", "cost 2 USD\r\n")
    before = tree(root)
    put(pathlib.Path(os.environ["HOME"], ".config/git/attributes"), "* text=auto\n")
    with monkeypatch.context() as m:
        m.setattr(run_share.Runs, "git", spend_share.Clone.git)
        stays()  # the folder holds the bytes, the branch holds others
    git(url, "config", "receive.hideRefs", "refs/heads/forge-runs")
    stays()  # the push is refused
    os.remove(setting)
    stays()  # no setting


def test_whole_files_leave_then_the_tree_is_cut_once(tmp_path, world, capsys):
    root, url, setting = world
    theirs(tmp_path, url, "measure/runs/x/runs.jsonl", "other\n")  # another computer's bytes at the same path
    git(root / ".git", "--work-tree=%s" % root, "add", "-A")  # `check` reads the tracked files
    first = tree(root)
    put(pathlib.Path(os.environ["HOME"], ".config/git/attributes"), "* text=auto\n")  # a person's setting that changes line ends
    assert run(root, "check") == 1
    out = capsys.readouterr().out
    assert "measure/runs/x/runs.jsonl:1: field" in out and "door: " in out and "1.25" not in out and "4.50" not in out
    assert run(root, "strip", "measure") == 0 and run(root, "check") == 0
    cut = tree(root)
    assert cut == {"measure/runs/x/runs.jsonl": CUT.encode(), "measure/runs/x/notes.md": b"cost [private] USD, 2 turns\r\n"}
    assert run(root, "strip", "measure") == 0 and tree(root) == cut
    capsys.readouterr()
    spend_share.drop(os.path.join(os.path.dirname(setting), "runs"))  # a new computer: every file comes from the branch
    assert run(root, "fetch") == 0
    copy = capsys.readouterr().out.strip()
    held = git(url, "ls-tree", "-r", "--name-only", "forge-runs").split("\n")
    notes, other, mine = held
    stored = git(url, "rev-parse", "forge-runs:" + notes)
    assert stored == hashlib.sha1(b"blob %d\0" % len(first[notes]) + first[notes]).hexdigest()  # the branch's own bytes
    assert git(url, "show", "forge-runs:" + other) == "other" and mine.startswith(other + ".")  # both stand
    assert [run_share.read(os.path.join(copy, n)) for n in (notes, mine)] == [first[notes], first[other]]


def test_the_branch_holds_files_of_the_named_folders_alone(tmp_path, world):  # expected from: row F33, node N5
    root, url, _ = world
    page = root / "forge/specs/a.md"
    put(page, "cost 2 USD\n")
    assert [run(root, "send", str(page), "--as", rel) for rel in ("forge/specs/a.md", "logs/a.md")] == [0, 3]
    assert git(url, "ls-tree", "-r", "--name-only", "forge-runs") == "forge/specs/a.md"
    theirs(tmp_path, url, "logs/a.md", "other")
    assert run(root, "strip", "measure") == 3


def test_what_the_tool_does_not_know_is_left(world, capsys, monkeypatch):
    root, _, _ = world
    late = root / "measure/runs/x/notes.md"
    monkeypatch.setattr(run_share, "deliver", lambda *_: put(late, "9 USD\n"))  # the sending is the two tests above
    left = {"measure/runs/x/s.py": "price = 7\n", "measure/runs/x/torn.jsonl": ROW + '{"run": \n',
            "measure/runs/x/new.json": '{"price": 2, "context_size": 5}'}
    for rel, text in left.items():
        put(root / rel, text)
    assert run(root, "strip", "measure") == 1
    assert {rel: tree(root)[rel] for rel in left} == {rel: text.encode() for rel, text in left.items()}
    assert tree(root)["measure/runs/x/runs.jsonl"] == CUT.encode()
    assert late.read_bytes() == b"9 USD\n"  # changed since it was sent
    assert run(root, "strip", "measure/none") == 1 and run(root, "strip", "logs") == 3
    assert run(root, "send", str(root / "none"), "--as", "measure/a") == 1
    assert run(root, "send", str(root / "measure/runs/x/s.py"), "--as", "measure/../a") == 3
    out = capsys.readouterr().out
    assert all(line in out for line in ("s.py:1: amount, left", "torn.jsonl:2: torn row, left",
                                        "new.json:1: unknown key, left"))


@pytest.mark.parametrize("rel,text,public,left", [
    ("measure/a.json", '{"agree": "yes", "from": 1, "currency": "X", "money": {"v": 2}, "finding": "1 and 2"}',
     '{"agree": "yes", "figures": "private"}', 0),
    ("measure/a.json", '{"limits": {"used_percent": 4}, "unpriced": 2, "peak_context": 9}',
     '{"unpriced": 2, "figures": "private"}', 0),
    ("measure/a.jsonl", '{"price": "unmeasured: no rate 1", "tokens": "unmeasured: x"}', None, 0),
    ("measure/gateway.jsonl", '{"ms": 3, "usage": {"cached": 7}}', '{"ms": 3, "figures": "private"}', 0),
    ("measure/a.md", "| run | price | times |\n|---|---|---|\n| a1 | 2.5 | 3.5 |", "| run | price | times |\n|---|---|---|\n| a1 | [private] | 3.5 |", 0),
    ("measure/a.md", "1.5, 2.50 and 3 USD; 4.55 times, 12.34 s, v1.2.33", "1.5, [private] and [private] USD; 4.55 times, 12.34 s, v1.2.33", 0),
    ("measure/a.txt", "input 999, output 1000 and 5-6 tokens", "input 999, output [private] and [private] tokens", 0),
    ("measure/a.log", 'a 9h weekly 45 % (resets 10:00Z)', 'a 9h weekly [private] % (resets [private])', 0),
    ("measure/a.txt", '\ufeffrow {"run": "a", "price": 2}', '\ufeffrow {"run": "a", "figures": "private"}', 0),
    ("measure/a.txt", 'wall_s=9.125 price=2 tokens={"m":{"in":5}}', 'wall_s=9.125 price=[private] tokens={"m":{"in":[private]}}', 0),
    ("measure/a.txt", "1.0 to 1.2 USD, 0,12 $, 1200 output tokens (1100 cached)",
     "[private] USD, [private] $, [private] output tokens ([private] cached)", 0),
    ("measure/a.md", "| run | cache read | times: price |\n|---|---|---|\n| a | 1,234,567 | 4.5 |\n| price, USD | 3.21 | 7 |",
     "| run | cache read | times: price |\n|---|---|---|\n| a | [private] | 4.5 |\n| price, USD | [private] | [private] |", 0),
    ("measure/a.md", "| price, USD | ratio | context | 5 h, weekly |\n|---|---|---|---|\n| 3.21 | 1.23 | 7K and 9K | 11 %, 12 % |",
     "| price, USD | ratio | context | 5 h, weekly |\n|---|---|---|---|\n| [private] | 1.23 | [private] and [private] | [private] %, [private] % |", 0),
    ("measure/a.txt", "01:02:03.456 in=1234 out=5 {'prompt': 4321}", "01:02:03.456 in=[private] out=[private] {'prompt': [private]}", 0),
    ("measure/a.jsonl", '{"note": "cost 3 USD", "reason": "2 tokens", "cache_read": 5}', None, 2),
    ("measure/a.sh", 'cp "$1" "$2"', None, 0),
    ("measure/runs/r/x.out", '"total_cost_usd": 2', None, 1),
    ("measure/runs/r/repeats/x.out", '{"price": 12}', None, 0),
    ("measure/ao3-wrapper/runbook.md", "`money.price` over 20 USD, paid 3 USD", "`money.price` over 20 USD, paid [private] USD", 0),
])
def test_cut(rel, text, public, left):
    got, hits = run_share.cut(rel, text)
    assert got == (text if public is None else public) and sum(stays for *_, stays in hits) == left
    assert run_share.cut(rel, got)[0] == got


def test_a_file_that_is_not_utf8_is_searched_and_never_written():
    assert run_share.judge("measure/a.log", b"\xff no sum") == (None, [])
    assert run_share.judge("measure/a.log", b"\xff 3 USD") == (None, [(1, "amount", True)])


def test_prices_of_the_full_rows(tmp_path):
    put(tmp_path / "forge-roles/s/1/runs.jsonl", '{"run": "a", "price": 1}\n{"run": "b", "price": "unmeasured: x"}\ntorn\n')
    put(tmp_path / "forge-roles/s/2/runs.jsonl", '{"run": "c", "price": 2.5}\n')
    assert run_share.prices(str(tmp_path), "s") == {"a": 1, "c": 2.5}
