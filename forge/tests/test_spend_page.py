# card: L-739ZSB
"""The devices of the token spend page. expected from: forge/specs/20261229-spend-all-devices-draft.md, section 4, its label table and edges."""
import json
import os
import shutil
import subprocess

import pytest

from test_spend import DOM, TOOLS, put

pytestmark = pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
DEVICE = {"at": None, "own": False, "unread": 0}


def shown(tmp_path, then, devices, rows=(), top=(), last="2026-02-10", counted=True):  # a row: day, tokens, money, device
    with open(os.path.join(TOOLS, "spend.html"), encoding="utf-8") as page, open(os.path.join(TOOLS, "spend-texts.json"), encoding="utf-8") as labels:
        script, texts = page.read().split("<script>")[1].split("</script>")[0], json.load(labels)["en"]
    data = {"days": ["2026-01-01", "2026-02-01"], "last": last, "models": ["m"], "agents": ["main"], "sources": ["Claude Code"], "projects": [], "currency": "USD",
            "rows": [[d, 0, 0, 0, n, 0, 0, 0, 1, money, None, device] for d, n, money, device in rows], "top": list(top), "devices": devices,
            "sessions": {}, "posts": [], "generated": "G", "lang": "en", "texts": texts, "cats": [], "outs": [], "buckets": [], "misses": [], "launches": [], "cloud": {"sessions": [], "blank": [], "counted": counted}}
    put(tmp_path / "page.js", DOM % json.dumps(data) + script + then)
    return json.loads(subprocess.run(["node", str(tmp_path / "page.js")], capture_output=True, check=True, timeout=30).stdout.decode("utf-8"))


def test_a_bar_per_device_with_its_tokens_money_and_date(tmp_path):
    three = [dict(DEVICE, name="laptop", own=True), dict(DEVICE, name="tower", at="2026-02-09 18:00"), dict(DEVICE, name="<b>", unread=2)]
    said = "console.log(JSON.stringify([all.devices.hidden, all['devices-list'].innerHTML]))"
    hidden, html = shown(tmp_path, said, three, [(1, 1000, 5, 0), (1, 3000, None, 1), (1, 500, 2, None)])
    bars = [b.split('<div class="bar">')[0].replace('</span><span class="val">', "|") for b in html.split('<span class="name">')[1:]]
    assert not hidden and [b.split("<small>")[:-1] for b in bars] == [
        ["laptop", "$5.00 · this computer, counted now</small>|1K"], ["tower", "counted 2026-02-09 18:00</small>|3K"],
        ["&lt;b&gt;", "the time of its count is unknown</small>|0"], ["cloud", "$2.00</small>|500"]]
    assert "&lt;b&gt;: files not counted: 2. They are damaged" in html and "<b>" not in html
    assert shown(tmp_path, said, three[:1])[0] and not shown(tmp_path, said, [dict(DEVICE, name="laptop", own=True, unread=1)])[0]
    assert "NaN" not in shown(tmp_path, said, three)[1]


@pytest.mark.parametrize("counted", [True, False])
def test_uncounted_cloud_sessions_are_told_of(tmp_path, counted):
    said = "console.log(JSON.stringify([all.cloud.hidden, all.cloud.innerHTML]))"
    hidden, html = shown(tmp_path, said, [dict(DEVICE, name="laptop", own=True)], counted=counted)
    assert (hidden, "New cloud sessions are not counted here" in html) == (counted, not counted)


def test_a_session_of_another_device_and_the_foot(tmp_path):
    top = [[title, "2026-02-08", "2026-02-09", n, 0, 1, n, 0, dev] for title, n, dev in (("", 30, 1), ("", 20, 0), ("mine", 10, 1))]
    html, foot = shown(tmp_path, "location.hash = '#where'; render(); console.log(JSON.stringify([all['w-top'].innerHTML, all.foot.textContent]))",
                       [dict(DEVICE, name="laptop", own=True), dict(DEVICE, name="<b>")], top=top)
    assert [row.split("</td>")[0] for row in html.split("<tr><td>")[1:]] == ["&lt;b&gt;, Feb 9", "untitled", "mine"]
    assert foot.startswith("Collected G from the counts of several computers: 2. Claude Code")


@pytest.mark.parametrize("period,days,tokens", [("month", "days: 31", "1"), ("all", "days: 32", "11")])
def test_a_row_dated_tomorrow_shows_in_all_and_leaves_the_month_whole(tmp_path, period, days, tokens):
    then = "state.period = '%s'; render(); console.log(JSON.stringify([all['days-note'].textContent, all.tiles.innerHTML]))" % period
    note, tiles = shown(tmp_path, then, [], [(0, 1, None, 0), (1, 10, None, 0)], last="2026-01-31")
    assert note == days and 'class="v">%s<' % tokens in tiles
