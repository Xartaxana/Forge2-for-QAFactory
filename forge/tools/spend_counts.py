# card: L-739ZSB
"""The store of the token counts, one folder per computer, `~/.forge/spend`: a file of counts per conversation (`own/` of this
computer, `shared/<device>/` as fetched from the others), what this computer has read (`state.json`) and its setting. It reads
no transcript. A counts file holds numbers, days, a session id and the names of models, agents and transcript folders: no word
of a conversation. Of the copies of one conversation exactly one is counted, whole."""
import collections
import contextlib
import datetime
import glob
import hashlib
import json
import os
import platform
import re
import sys

TOOLS = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [TOOLS, os.path.join(os.path.dirname(TOOLS), "hooks")]
import journal  # take_lock: the one OS lock
import memory  # the rule of a private folder and its writer
from usage_line import natural

FORM = 1
HOSTS = ("claude", "codex")
# the columns of each table of a counts file: d a day, t a text, o a text or null, and whole numbers from 0: n a count,
# s the side (0 main, 1 workers), z the size of the context (the five of spend.SIZES)
TABLES = {"rows": "dttoonnnnnn", "cats": "dstn", "outs": "dstn", "buckets": "dsznn", "misses": "dsnn", "launches": "dtn"}
MOST = {"n": 10**15, "s": 1, "z": 4}  # a greater number is no count: it would stop the sums or the page
AGENT = re.compile(r"[\w:.-]{1,64}")
MODEL = re.compile(r"[\w:.@/\[\]-]{1,100}")
SESSION = re.compile(r"[\w-]{1,80}")
DEVICE = re.compile(r"[\w-]{1,40}")
DAY = re.compile(r"\d{4}-\d\d-\d\d")
TEXT_MOST, FIRST_DAY = 260, "1970-01-01"
RESERVED = re.compile(r"con|prn|aux|nul|(com|lpt)[1-9]")  # names Windows gives to devices: no folder can hold them


def home():
    return os.path.join(os.path.expanduser("~"), ".forge", "spend")


def folder(main):
    """The home folder, made; memory.Refuse when it cannot be written or lies inside a git work tree."""
    path = home()
    try:
        os.makedirs(path, exist_ok=True)
        memory.memory_dir(path, main)
    except (memory.Refuse, OSError) as exc:
        raise memory.Refuse("%s cannot be used (%s)" % (path, exc))
    return path


def lock(path, name, wait):
    """The descriptor of a lock in the home folder, None when another run holds it past `wait` seconds."""
    try:
        return journal.take_lock(os.path.join(path, name), wait)
    except OSError as exc:
        raise memory.Refuse("%s cannot be used (%s)" % (path, exc))


def session_name(sid):
    """A conversation's name in the store: a name from a transcript is never a path."""
    return sid if SESSION.fullmatch(sid) else "x-" + hashlib.sha256(sid.encode("utf-8", "replace")).hexdigest()[:16]


def agent_name(name):
    return name if AGENT.fullmatch(name) else "subagent"


def model_name(name):
    return name if MODEL.fullmatch(name) else "unknown"


def load(path):
    """The JSON of a file that may be replaced while it is read: tried twice, then None."""
    for _ in range(2):
        try:
            with open(memory.lp(path), encoding="utf-8") as fh:
                return json.load(fh)
        except (OSError, ValueError, RecursionError):
            pass
    return None


def setting(path):
    """(whether setting.json stands, the device name it asks for or None)."""
    file = os.path.join(path, "setting.json")
    if not os.path.exists(file):
        return False, None
    got = load(file)
    asked = got.get("device") if isinstance(got, dict) else None
    if isinstance(got, dict) and (asked is None or isinstance(asked, str) and DEVICE.fullmatch(asked)):
        return True, asked
    print("spend: %s cannot be read as a setting: this computer goes by its own name" % file, file=sys.stderr)
    return True, None


def device_name(asked):
    """This computer's folder among the devices, lower-cased: on Windows two names that differ by case are one folder."""
    name = re.sub(r"[^\w-]", "-", (asked or platform.node()).lower())[:40] or "computer"
    return name + "-pc" if RESERVED.fullmatch(name) else name


def tomorrow():
    """The last day a counts file may name on the reading computer."""
    return (datetime.date.today() + datetime.timedelta(days=1)).isoformat()


def day_ok(text, latest):
    if not DAY.fullmatch(text) or not FIRST_DAY <= text <= latest:
        return False
    try:
        datetime.date.fromisoformat(text)
    except ValueError:
        return False
    return True


def cell_ok(kind, value, latest):
    if kind in MOST:
        return natural(value) and value <= MOST[kind]
    if value is None:
        return kind == "o"
    return isinstance(value, str) and len(value) <= TEXT_MOST and (kind != "d" or day_ok(value, latest))


def sound(data, session, latest):
    """Whether `data` is a counts file of this form, named `session`: a row of tokens for each day it names, no day after `latest`."""
    if not isinstance(data, dict) or not natural(data.get("form")) or data["form"] != FORM:
        return False
    if data.get("session") != session or data.get("host") not in HOSTS:
        return False
    if not cell_ok("n", data.get("peak"), latest) or not cell_ok("n", data.get("compactions"), latest):
        return False
    for name, kinds in TABLES.items():
        table = data.get(name)
        if not isinstance(table, list):
            return False
        for row in table:
            if not (isinstance(row, list) and len(row) == len(kinds) and all(cell_ok(k, v, latest) for k, v in zip(kinds, row))):
                return False
    days = {row[0] for row in data["rows"]}
    return bool(days) and all(row[0] in days for name in TABLES for row in data[name])


def read_counts(path, latest):
    """(session, the record of a sound counts file or None)."""
    session = os.path.basename(path)[:-len(".json")]
    data = load(path)
    return session, data if sound(data, session, latest) else None


def tokens(record):
    return sum(sum(row[5:10]) for row in record["rows"]) if record else 0


def joined(old, more):
    """The counts of a conversation with those of its new replies added; `more` is None when there are none."""
    if not more:
        return old
    got = dict(old, peak=max(old["peak"], more["peak"]), compactions=max(old["compactions"], more["compactions"]))
    for name, kinds in TABLES.items():
        table, named = collections.defaultdict(list), kinds.index("n")  # the counts stand last in each row
        for row in old[name] + more[name]:
            table[tuple(row[:named])].append(row[named:])
        got[name] = [list(key) + [sum(column) for column in zip(*counts)] for key, counts in table.items()]
    return got


def choose(candidates):
    """The one copy of a conversation that is counted, of (record, from own/, time of its send or None, device): the most
    tokens; then own; then the later send; then the device's name."""
    return min(candidates, key=lambda c: (-tokens(c[0]), not c[1], c[2] is None, -c[2].timestamp() if c[2] else 0, c[3]))


def own_files(path, latest):
    """({session: its files}, {(host, session): record}, the sessions whose files hold nothing sound) of own/."""
    files, records = {}, {}
    for file in sorted(glob.glob(os.path.join(glob.escape(path), "own", "*", "*.json"))):
        session, record = read_counts(file, latest)
        files.setdefault(session, []).append(file)
        key = record and (record["host"], session)
        if record and tokens(record) >= tokens(records.get(key)):
            records[key] = record
    return files, records, set(files) - {session for _, session in records}


def save(path, session, record, files):
    """The counts file of a conversation written, or none for a record of None; any other file of it goes. False when it
    could not be written."""
    kept = None
    if record:
        kept = os.path.join(path, "own", min(row[0] for row in record["rows"])[:7], session + ".json")
        with contextlib.suppress(OSError):  # write_atomic says what cannot be written
            os.makedirs(os.path.dirname(kept), exist_ok=True)
        if not memory.write_atomic(kept, json.dumps(record, ensure_ascii=False, separators=(",", ":"))):
            return False
    for file in files.get(session, []):
        if file != kept:
            with contextlib.suppress(OSError):
                os.remove(file)
    return True


def entry_ok(e):
    return (isinstance(e, dict) and all(isinstance(e.get(k), t) for k, t in (("sig", list), ("ids", list), ("title", str),
                                                                               ("tag", str), ("empty", bool)))
            and natural(e.get("damaged")) and natural(e.get("tokens")) and all(isinstance(i, str) for i in e["ids"])
            and all(isinstance(s, list) and len(s) == 3 and isinstance(s[0], str) for s in e["sig"]))


def read_state(path):
    """{(host, session): entry} of state.json; {} when absent, and with one line when it cannot be read."""
    file = os.path.join(path, "state.json")
    if not os.path.exists(file):
        return {}
    data = load(file)
    got = data.get("conversations") if isinstance(data, dict) and data.get("form") == FORM else None
    if isinstance(got, dict) and all(":" in key and entry_ok(e) for key, e in got.items()):
        return {tuple(key.split(":", 1)): e for key, e in got.items()}
    print("spend: %s cannot be read: every transcript is read again" % file, file=sys.stderr)
    return {}


def write_state(path, state):
    """False when it could not be written."""
    got = {"%s:%s" % key: e for key, e in state.items()}
    return memory.write_atomic(os.path.join(path, "state.json"), json.dumps({"form": FORM, "conversations": got}))


def rates_tag(rates, module):
    """One tag for the bytes of the rates table and of the price module, so two checkouts with one table have one tag."""
    found = hashlib.sha256()
    for path in (rates, module):
        data = b""
        with contextlib.suppress(OSError):
            with open(path, "rb") as fh:
                data = fh.read()
        found.update(b"%d:" % len(data) + data)
    return found.hexdigest()


def sent_at(path):
    """The time of a device's last send on this computer's clock, or None."""
    data = load(path)
    try:
        return datetime.datetime.fromisoformat(data["at"].replace("Z", "+00:00")).astimezone()
    except (TypeError, KeyError, AttributeError, ValueError, OverflowError, OSError):
        return None


def shared(path, own, mine, latest):
    """({(host, session): candidates}, {device: files not counted}, {device: time of its send}) of shared/; a conversation of
    `mine` is not looked up in the copy of this computer's own folder `own`."""
    found, unread, sent = {}, {}, {}
    top, entries = os.path.join(path, "shared"), []
    with contextlib.suppress(OSError):  # absent, or removed by a neighbour's reset
        entries = sorted(os.listdir(top))
    for entry in entries:
        here = os.path.join(top, entry)
        if not DEVICE.fullmatch(entry) or not os.path.isdir(here):
            continue
        name = entry.lower()
        sent[name] = sent_at(os.path.join(here, "device.json"))
        for file in sorted(glob.glob(os.path.join(glob.escape(here), "*", "*.json"))):
            session, record = read_counts(file, latest)
            if record is None:
                unread[name] = unread.get(name, 0) + 1
                continue
            key = (record["host"], session)
            if name != own or key not in mine:
                found.setdefault(key, []).append((record, False, sent[name], name))
    return found, unread, sent
