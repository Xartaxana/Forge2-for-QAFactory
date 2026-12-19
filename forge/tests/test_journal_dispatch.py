# card: C1-4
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


def test_help_names_the_note_limit(capsys):  # J1, retro aff20e1d: -h hid the limit a refusal later named
    import journal
    try:
        journal.main(["-h"])
    except SystemExit:
        pass
    out = " ".join(capsys.readouterr().out.split())
    assert "at most %d characters" % journal.NOTE_MAX in out
