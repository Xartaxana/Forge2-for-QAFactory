# card: L-739ZSB
"""The sums of real measuring runs leave this repository for the owner's private one (spec 20261230-exam-prices-private-spec.md).

run_share.py strip <path>... [--dry]    send whole, read back, then cut in place; paths under measure/, from the root
run_share.py send <file> --as <rel>     send one file, from anywhere, to stand at <rel> (HELD); nothing is cut
run_share.py fetch                      refresh the private copy; print its folder on this computer
run_share.py check                      no network: every tracked file under measure/ is clean
All take --root D. Exit 0 done; 1 a sum is left or a file was named and left; 3 not sent, nothing cut, one line says why.
The repository and the test that it is private are the token counts' (spend_share.py). A hit is named by file, line and kind,
never by its value, and no line holds the address.
"""
import argparse
import collections
import glob
import hashlib
import json
import os
import re
import sys
import time

TOOLS = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(TOOLS))
sys.path[:0] = [TOOLS, os.path.join(REPO, "forge", "tools"), os.path.join(REPO, "forge", "hooks")]
import arm
import memory
import spend_counts
import spend_share
import talk_share
import tree_tools  # the one glob with `**`

# path pattern (`*` one part, `**` any) -> why the file is not read
KEEP = (
    ("measure/rates.yaml", "the public price list"),
    ("measure/tests/**", "made-up numbers"),
    ("measure/tools/**", "code and made-up numbers"),
    ("measure/seeded/forge/**", "task bytes and keys: an edit would end the reuse of every run"),
    ("measure/runs/*/repeats/**", "the tested shop's own prices"),
    ("measure/runs/**/*.ts", "the tested shop's own prices"),
    ("measure/**/outcome-*/**", "the tested shop's own prices"),
    ("measure/**/out/evidence/**", "the tested shop's own prices"),
    ("measure/mybooks/answers/**", "the tested shop's prices"),
    ("measure/runs/*/answers/**", "the tested shop's prices"),
    ("measure/runs/*/questions.md", "the tested shop's prices"),
    ("measure/runs/*/repeats*.md", "the tested shop's prices"),
    ("measure/critic-signs/project/**", "a made-up project"),
    ("measure/runs/*/trace-*.txt", "the tested shop's prices"),
    ("measure/runs/*/tests-*/*.xml", "stack traces of the tested product: `$1` there is Kotlin's name of a lambda"),
    ("measure/runs/20261229-live-check/out/**", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/questions/**", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/plan-2.txt", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/record.txt", "the tested shop's prices"),
    ("measure/runs/20261229-live-check/stop-2.md", "the tested shop's prices"),
    ("measure/runs/forge-roles/**/judges/**", "quotes of a task's made-up numbers"),
    ("measure/runs/forge-roles/critic/20261126/set/**", "quotes of a task's made-up numbers"),
    ("measure/runs/forge-roles/codex-probe-20261225/fake_provider.py", "a stand-in with made-up usage"),
    ("measure/runs/20261223-memory-recall-hard/drive.py", "a stop somebody set"),
    ("measure/runs/20261225-story-thin-2/tools/stage_tokens.py", "code: counters that start at 0"),
    ("measure/runs/20261228-token-usage/drill.py", "code: counters and bounds"),
    ("measure/runs/20261228-gateway-role-names/stub.py", "a stand-in with made-up usage"),
    ("measure/runs/20261229-gateway-model-per-role/stub.py", "a stand-in with made-up usage"),
)
# path -> fragments that are not read, the rest of their line is: each is a stop somebody set, not the price of a run
STOPS = {
    "measure/ao3-wrapper/depth-runbook.md": ("20 USD at most each", "`money.price` over 20 USD", "limit of the story to 30 USD",
                                             "The price stop is 30 USD", "30 USD at most"),
    "measure/ao3-wrapper/runbook.md": ("`money.price` over 20 USD",),
    "measure/mybooks/seeded/runbook.md": ("cost over 20 USD", "a price over 20 USD", "The price stop is 20 USD a story"),
    "measure/mybooks/traps/runbook.md": ("over 46 USD in a phase",),
    "measure/runs/20261211-l10-tests-stage-prompt/prompt.md": ("context 300000 tokens",),
    "measure/runs/20261212-l10-tests-stage-prompt-r2/prompt.md": ("context 300000 tokens",),
    "measure/runs/20261227-docs-line-live/README.md": ("--max-budget-usd 6",),
    "measure/runs/20261228-critic-signs/README.md": ("stop at 5 USD",),
    "measure/runs/20261228-story-thin-5/README.md": ("is 20 USD a story",),
}
KINDS = {".jsonl": "rows", ".json": "objects", ".md": "text", ".txt": "text", ".log": "text", ".tsv": "text"}
GONE = ("tokens", "usage", "limits", "finding", "peak_context", "reset", "money")  # and every money key of arm.MONEY
COUNTS = ("unpriced", "unpriced_arm")  # counts of runs that arm.MONEY matches
COUNTED = re.compile(r"token|context|usage|percent|reset|cache|^(?:in|out|input|output|prompt|completion)$", re.I)  # a number under another such name: named, never guessed
MARK = "[private]"
HELD = ("measure/", "forge/specs/", "forge/archive/", "logs/retro/")  # what the branch may hold; `strip` and `check` read measure/ alone
DOOR = ("door: python -B measure/tools/run_share.py strip <folder or file>; a file it still names: `send <file> --as <its path>` by the same tool, then "
        "`[private]` by hand for each sum; a stop or a made-up number, no sum of a run: a row in STOPS or KEEP of run_share.py. This check reads the files "
        "as they stand here, never the commits: commit the cut, and rebuild the branch so that none of its commits holds the sums, before the push")

NUM = r"(?<![\w.,])\d+(?:[ \u00a0\u202f]\d{3}(?!\d))*(?:[.,]\d+)*"
SIZE = r"(?:\s?(?:[kKMкМ](?![^\W\d_])|thousand|million|тыс\w*\.?|млн\.?|миллион\w*))?"
KEY = r"(?:[\w.]*(?:cost|usd|price|tokens|usage|peak_context)\w*|cache_read|cache_write(?:_1h)?|(?<=[\"'])(?:in|out|input|output|prompt|completion|cached|reasoning)|(?<![\w.$-])(?:in|out)(?==\d))"
SPAN = r"(?:\s?(?:[-–]|to\b|до\b|against\b|против\b)\s?" + NUM + SIZE + r")?"  # `A-B tokens`, `A to B USD`: both ends go
SORT = r"(?:(?:input|output|cached?|prompt|completion|reasoning|read|write|estimated)[ -]){0,3}"  # `N output tokens`
AMOUNTS = [re.compile(x, re.I) for x in (
    r"(" + NUM + SIZE + SPAN + r")(?=\s?(?:USD|EUR|\$(?![\w{(\"'@*#?!$-])|доллар|" + SORT + r"tokens?\b|токен))",
    r"(?<![\w])(?:USD|EUR)\s?(" + NUM + SPAN + r")",
    r"(\$" + NUM.replace(r"(?<![\w.,])", "") + SIZE + SPAN + r")",
    r"(?<![\w.,])(\d(?:[ ,.\u00a0]?\d){3,})(?=\s(?:input|output|cached|prompt|completion|reasoning)\b)",
    r"(?<![\w])" + KEY + r"\\?[\"']?\s*[:=]\s*\\?[\"']?\$?(" + NUM + r")",
    r"\b(?:input|output|cached|cache[ _](?:read|write))\b[\s:=]*(?!\d{4}-\d\d-)(\d(?:[ ,.\u00a0]?\d){3,}" + SPAN + r")")]
DECIMAL = re.compile(r"(?<![\w.,])(?<![A-Za-z]-)(?<!\d:)(?<!wall_s[= ])(?<!\"wall_s\": )\d+[.,]\d{2,}(?![.,]?\d)(?!\s?(?:s\b|%|times\b|x\b|раз))")
UNIT = re.compile(r"USD|EUR|\$(?!\w)|доллар|tokens|токен", re.I)  # in a row's first cell it names the whole row
HEADING = re.compile(UNIT.pattern + r"|price|cost|input|output|cache|context", re.I)
RATIO = re.compile(r"\btimes\b|\bratio\b", re.I)  # `times the free run: price, time` stays
LIMIT = re.compile(r"weekly|five-hour|5-hour|\b5h\b|used_percent|used share|\bresets\b", re.I)
TIME = (r"(?:\d{4}-\d\d-\d\d(?:[T ]\d\d:\d\d(?::\d\d(?:\.\d+)?)?Z?)?|\d\d?:\d\d(?::\d\d)?Z?(?:\s+\d\d\.\d\d(?:\.\d{4})?)?"
        r"|\d\d\.\d\d(?:\.\d{4})?(?:\s+\d\d?:\d\d)?|\d{9,})")
READINGS = [re.compile(x, re.I) for x in (
    r"(" + NUM + r")(?=\s?%)",
    r"(?:used_percent|resets_at)\\?[\"']?\s*[:=]?\s*\\?[\"']?(" + NUM + r")",
    r"\bresets?(?:\s+at)?\s*[:=]?\s*(" + TIME + r")")]
ROW = re.compile(r"(\ufeff?\s*(?:[^\s{]+\s*)?)(\{.*\})(\s*)")  # one JSON object, a byte order mark or one word before it
KEPT = [tree_tools.glob_match(one, False) for one, _ in KEEP]


def kept(rel):
    return any(one(rel) for one in KEPT)


def kind_of(rel):
    return "kept" if kept(rel) else KINDS.get(os.path.splitext(rel)[1].lower(), "named")


def figure(value):
    """Whether a value holds a number; a text `unmeasured: <why>` holds none."""
    if isinstance(value, dict):
        value = list(value.values())
    if isinstance(value, list):
        return any(map(figure, value))
    if isinstance(value, str):
        return not value.startswith("unmeasured") and bool(re.search(r"\d", value))
    return isinstance(value, (int, float)) and not isinstance(value, bool)


def private_key(key, beside):
    """Whether a field of the object `beside` goes by its name."""
    if key in ("from", "to", "currency") and "agree" in beside:
        return True
    return key in GONE or bool(arm.MONEY.search(key)) and key not in COUNTS


def walk(value, found):
    """`value` less every field that goes; adds (key, kind) to `found`, kind `field` (cut) or `unknown key` (left)."""
    if isinstance(value, list):
        return [walk(one, found) for one in value]
    if isinstance(value, str) and any(spans(one, []) for one in value.split("\n")):
        found.append(("", "text in a field"))
    if not isinstance(value, dict):
        return value
    out = {}
    for key, inner in value.items():
        goes = private_key(key, value)
        if goes and (key == "currency" or figure(inner)):
            found.append((key, "field"))
            continue
        if not goes and COUNTED.search(key) and figure(inner) and not isinstance(inner, (str, dict, list)):
            found.append((key, "unknown key"))
        out[key] = inner if key == "reason" else walk(inner, found)  # a judge's words on a task stay
    return out


def row(value):
    """(public value, found) of one row or document; a dict from which a number was cut says so."""
    if isinstance(value, list):
        pairs = [row(one) for one in value]
        return [out for out, _ in pairs], [hit for _, found in pairs for hit in found]
    found = []
    out = walk(value, found)
    if any(kind == "field" for _, kind in found) and out != value:
        out["figures"] = "private"
    return out, found


def dumped(value, like, indent=None):
    """`value` in the form of the text it was read from."""
    compact = indent is None and '": ' not in like and '":' in like
    return json.dumps(value, indent=indent, ensure_ascii=like.isascii(), separators=(",", ":") if compact else None)


def json_line(line, number, hits):
    """A line that is one JSON object, cut as a row; None when it is none."""
    got = ROW.fullmatch(line)
    if not got or re.search(KEY + r"\W*$", got[1], re.I):  # `tokens={...}`: its numbers are the text rules'
        return None
    try:
        value = arm.strict_loads(got[2])
    except (ValueError, RecursionError):
        return None
    out, found = row(value)
    hits += [(number, kind, kind != "field") for _, kind in found]
    return line if out == value else got[1] + dumped(out, got[2]) + got[3]


def cells_of(line, heads):
    """(spans of a table row's amounts and limit readings, spans of its cells under a heading of ratios)."""
    cells = list(re.finditer(r"(?<=\|)(?:\\\||[^|])*", line)) if line.lstrip().startswith("|") else []
    named = bool(cells and UNIT.search(cells[0][0]))
    got, ratios = [], []
    for at, cell in enumerate(cells):
        head = heads[at] if at < len(heads) else ""
        goes = named or bool(UNIT.search(head)) or bool(HEADING.search(head)) and not RATIO.search(head)
        if RATIO.search(head) and not goes:
            ratios.append(cell.span())
        if LIMIT.search(head):
            got += [(cell.start() + m.start(1), cell.start() + m.end(1), "limit") for m in READINGS[0].finditer(cell[0])]
        if goes and not re.search(r"[^\W\d_]", re.sub(r"USD|EUR|\band\b|" + NUM + SIZE, "", cell[0], flags=re.I)):
            got += [(cell.start() + m.start(), cell.start() + m.end(), "amount") for m in re.finditer(NUM + SIZE, cell[0])]
    return got, ratios


def spans(line, heads):
    """[(start, end, kind)] of the amounts and limit readings of one line of text; `heads`: its table's column headings."""
    if not re.search(r"\d", line):  # most lines
        return []
    got = [(*m.span(1), "amount") for rx in AMOUNTS for m in rx.finditer(line)]
    if LIMIT.search(line):
        got += [(*m.span(1), "limit") for rx in READINGS for m in rx.finditer(line)]
    more, ratios = cells_of(line, heads)
    got += more
    if got:
        got += [(*m.span(), "amount") for m in DECIMAL.finditer(line) if not any(a <= m.start() < b for a, b in ratios)]
    return got


def text_line(rel, line, heads, number, hits):
    if "context window" in line.lower() and not re.search(r"USD|EUR|\$|доллар", line, re.I):  # a model's property
        return line
    stops = [(m.start(), m.end()) for one in STOPS.get(rel, ()) for m in re.finditer(re.escape(one), line)]
    merged = []
    for start, end, kind in sorted(spans(line, heads)):
        if any(a < end and start < b for a, b in stops):
            continue
        if ".sh" in os.path.basename(rel) and re.fullmatch(r"\$\d", line[start:end]):  # an argument of a shell script
            continue
        if merged and start < merged[-1][1]:
            merged[-1][1] = max(merged[-1][1], end)
        else:
            merged.append([start, end, kind])
    for start, end, kind in reversed(merged):
        line = line[:start] + MARK + line[end:]
        hits.append((number, kind, False))
    return line


def cut_lines(rel, text, kind, hits):
    out, heads, previous = [], [], ""
    for number, whole in enumerate(text.split("\n"), 1):
        line, end = (whole[:-1], "\r") if whole.endswith("\r") else (whole, "")
        if kind == "rows":
            got = json_line(line, number, hits) if line.strip() else line
            if got is None or line.strip() and line.lstrip("\ufeff \t")[0] != "{":
                hits.append((number, "torn row", True))
        else:
            if not line.lstrip().startswith("|"):
                heads = []
            elif re.fullmatch(r"[\s|:-]*-[\s|:-]*", line) and previous.lstrip().startswith("|"):
                heads = re.split(r"(?<!\\)\|", previous.strip())[1:]
            got = json_line(line, number, hits) if kind == "text" else None
            got = text_line(rel, line, heads, number, hits) if got is None else got
        out.append((line if got is None else got) + end)
        previous = line
    return "\n".join(out)


def cut_object(text, hits):
    bom = "\ufeff" if text.startswith("\ufeff") else ""
    body = text[len(bom):]
    try:
        value = arm.strict_loads(body)
    except (ValueError, RecursionError):
        hits.append((1, "torn row", True))
        return text
    out, found = row(value)
    for key, kind in found:
        number = body[:max(0, body.find(json.dumps(key)))].count("\n") + 1
        hits.append((number, kind, kind != "field"))
    if out == value:
        return text
    indent = re.search(r"\n([ \t]+)\S", body)
    new = dumped(out, body, indent[1] if indent else None)
    if "\r\n" in body:
        new = new.replace("\n", "\r\n")
    return bom + new + body[len(body.rstrip()):]


def cut(rel, text):
    """(public text, hits [(line, kind, left)]). With a left hit the text is returned as it came: such a file is not written."""
    if kept(rel):
        return text, []
    hits, kind = [], kind_of(rel)
    out = cut_object(text, hits) if kind == "objects" else cut_lines(rel, text, kind, hits)
    if kind == "named":
        hits = [(number, what, True) for number, what, _ in hits]
    return (text if any(left for *_, left in hits) else out), hits


def judge(rel, data):
    """(new bytes or None when nothing is to be written, hits) of a file's bytes."""
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:  # searched only, never written
        hits = []
        if not kept(rel):
            cut_lines(rel, data.decode("utf-8", "replace"), "named", hits)
        return None, [(number, what, True) for number, what, _ in hits]
    new, hits = cut(rel, text)
    return (None if new == text else new.encode("utf-8")), hits


def prices(copies_root, set_):
    """{run id: price} of the full rows the exam's steps left on this computer; a run with no figure is absent."""
    got = {}
    for path in sorted(glob.glob(os.path.join(glob.escape(copies_root), "forge-roles", glob.escape(set_), "*", "runs.jsonl"))):
        with open(path, encoding="utf-8", errors="replace") as fh:
            for line in fh:
                try:
                    one = json.loads(line)
                    run, price = one["run"], one["price"]
                except (ValueError, KeyError, TypeError):
                    continue
                if isinstance(price, (int, float)) and not isinstance(price, bool):
                    got[run] = price
    return got


def read(path):
    with open(memory.lp(path), "rb") as fh:
        return fh.read()


class Runs(spend_share.Clone):
    """The clone `runs/`: each file at its own repository path, so it reads as a folder of results. It only grows."""
    ref, folder = "refs/heads/forge-runs", "runs"

    def check_held(self, held):
        if not all(name.startswith(HELD) for name in held):
            raise memory.Refuse("the branch forge-runs of %s holds other files: nothing was sent" % self.url)

    def place(self, rel, data):
        """(path in the clone where `data` stands or is to stand, whether it stands): beside other bytes, never over them."""
        for name in (rel, "%s.%s" % (rel, hashlib.sha256(data).hexdigest()[:12])):
            path = os.path.join(self.shared, *name.split("/"))
            if not os.path.lexists(memory.lp(path)):
                return path, False
            if read(path) == data:
                return path, True
        raise memory.Refuse("the private copy holds other bytes at both names of %s: nothing was sent" % rel)

    def git(self, *args, **how):  # the person's attributes would change line ends, on the way in and on the way out
        return super().git("-c", "core.attributesFile=", *args, **how)

    def stands(self, files):
        """Whether the branch just fetched holds every file's bytes, by git's own ids: the folder only shows what was written here."""
        held = {one.split()[2] for one in self.must("ls-tree", "-r", "-z", "FETCH_HEAD")[1].split("\0") if one}
        return all(hashlib.sha1(b"blob %d\0" % len(data) + data).hexdigest() in held for data in files.values())

    def send(self, files, _):
        for rel, data in files.items():
            path, there = self.place(rel, data)
            if not there:
                os.makedirs(memory.lp(os.path.dirname(path)), exist_ok=True)
                with open(memory.lp(path), "wb") as fh:
                    fh.write(data)
        self.must("add", "-A", "-f")
        if self.must("diff", "--cached", "--quiet", ok=(0, 1))[0]:
            self.must("commit", "-q", "-m", "runs")
        rc, _, why = self.git("push", "-q", self.url, "HEAD:" + self.ref, network=True)
        return len(files), None if rc is not None else why


def private(root, work):
    """work(clone) under runs.lock; every refusal comes out without the address."""
    file = spend_share.setting_file()
    if not os.path.exists(file):
        raise memory.Refuse("no setting at %s" % file)
    url, path, _ = spend_share.read_setting(file)
    try:
        home = spend_counts.folder(root)
        held = spend_counts.lock(home, "runs.lock", spend_share.WAIT)
        if held is None:
            raise memory.Refuse("another run holds %s" % os.path.join(home, "runs.lock"))
        try:
            return work(Runs(home, url, path, time.monotonic() + spend_share.WAIT))
        finally:
            spend_share.journal.release_lock(held)
    except (memory.Refuse, spend_share.Fault, OSError) as exc:
        raise memory.Refuse(talk_share.unaddressed(exc, url, path))


def deliver(root, files):
    """Sends {rel: bytes} in one commit, fetches the branch anew and compares; memory.Refuse unless every byte stands."""
    rows = talk_share.table(REPO)
    for rel, data in files.items():
        text = data.decode("utf-8", "replace")
        if any(one["kind"] == "token_regex" and one["rx"].search(text) for one in rows):
            raise memory.Refuse("%s holds a text of a secret's form: nothing was sent" % rel)

    def work(clone):
        spend_share.rounds(clone, files, None)
        if not clone.take() or not clone.stands(files) or not all(clone.place(rel, data)[1] for rel, data in files.items()):
            raise memory.Refuse("the copy read back differs from what was sent")

    private(root, work)


def listed(root, paths, others):
    """The files git knows under `paths`, with `others` the untracked ones too."""
    flags = ["ls-files", "-z", "-c"] + (["-o", "--exclude-standard"] if others else [])
    code, out, why = spend_share.journal.git_rc(root, flags + ["--"] + paths, spend_share.NET_WAIT)
    if code is None:
        raise memory.Refuse("git cannot list the files (%s)" % spend_share.said(why))
    return sorted(set(out.split("\0")) - {""})


def scan(root, names):
    """(changed {rel: (old bytes, new bytes)}, left set, {kind: Counter}) of the files; each hit printed, never its value."""
    changed, left, counts = {}, set(), collections.defaultdict(collections.Counter)
    for rel in names:
        kind = kind_of(rel)
        counts[kind]["read"] += kind != "kept"
        counts[kind]["kept"] += kind == "kept"
        try:
            data = read(os.path.join(root, rel)) if kind != "kept" else b""
        except OSError:
            print("%s: absent" % rel)
            left.add(rel)
            counts[kind]["left"] += 1
            continue
        new, hits = judge(rel, data)
        first, many = {}, collections.Counter()
        for number, what, stays in hits:
            first.setdefault((what, stays), number)
            many[(what, stays)] += 1
        for (what, stays), number in first.items():
            print("%s:%d: %s%s (%d)" % (rel, number, what, ", left" if stays else "", many[(what, stays)]))
        if any(stays for *_, stays in hits):
            left.add(rel)
            counts[kind]["left"] += 1
        elif new is not None:
            changed[rel] = data, new
            counts[kind]["cut"] += 1
    return changed, left, counts


def report(counts):
    for kind, got in sorted(counts.items()):
        print("%s: read %d, cut %d, left %d, kept %d" % (kind, got["read"], got["cut"], got["left"], got["kept"]))


def write(root, changed):
    """Writes each cut form over the bytes that were sent; the files changed meanwhile, named and left."""
    left = []
    for rel, (old, new) in changed.items():
        path = os.path.join(root, rel)
        try:
            same = read(path) == old
        except OSError:  # gone, or held by another program: the others go on
            same = False
        if not same or not memory.write_atomic(path, new.decode("utf-8")):
            print("%s: changed or not writable since it was sent: left" % rel)
            left.append(rel)
    return left


def strip(root, paths, dry):
    rels = [os.path.relpath(os.path.join(root, one), root).replace("\\", "/") for one in paths]
    if not all(one == "measure" or one.startswith("measure/") for one in rels):
        raise memory.Refuse("strip reads paths under measure/ only")
    names, left = [], set()
    for rel in rels:
        got = listed(root, [rel], True)
        if not got or os.path.isfile(os.path.join(root, rel)) and not os.path.getsize(os.path.join(root, rel)):
            print("%s: absent or empty" % rel)
            left.add(rel)
        names += got
    changed, more, counts = scan(root, sorted(set(names)))
    left |= more
    if changed and not dry:
        deliver(root, {rel: old for rel, (old, _) in changed.items()})
        for rel in write(root, changed):
            left.add(rel)
            counts[kind_of(rel)].update(cut=-1, left=1)
    report(counts)
    if dry:
        print("dry: nothing was sent or written")
    if not changed:
        print("nothing to cut")
    return 1 if left else 0


def send(root, file, rel):
    if not rel or not rel.startswith(HELD) or ".." in rel.split("/") or "\\" in rel:
        raise memory.Refuse("send needs --as <a path under %s>" % ", ".join(HELD))
    data = read(file) if os.path.isfile(file) else b""
    if not data:
        print("%s: absent or empty" % file)
        return 1
    deliver(root, {rel: data})
    print("sent: 1 file")
    return 0


def fetch(root):
    def work(clone):
        clone.check_address()
        if not clone.take():
            raise memory.Refuse("there is no branch forge-runs yet")
        print(clone.shared)

    private(root, work)
    return 0


def main(argv=None):
    ap = argparse.ArgumentParser(prog="run_share.py", description="Keep the sums of real runs out of the repository.",
                                 allow_abbrev=False)
    ap.add_argument("cmd", choices=("strip", "send", "fetch", "check"))
    ap.add_argument("paths", nargs="*")
    ap.add_argument("--as", dest="rel")
    ap.add_argument("--dry", action="store_true")
    ap.add_argument("--root", default=REPO)
    a = ap.parse_args(argv)
    wanted = {"strip": len(a.paths) > 0, "send": len(a.paths) == 1, "fetch": not a.paths, "check": not a.paths}
    if not wanted[a.cmd]:
        ap.error("%s: wrong number of paths" % a.cmd)
    try:
        if a.cmd == "strip":
            return strip(a.root, a.paths, a.dry)
        if a.cmd == "send":
            return send(a.root, a.paths[0], a.rel)
        if a.cmd == "fetch":
            return fetch(a.root)
        changed, left, counts = scan(a.root, listed(a.root, ["measure"], False))
        report(counts)
        if changed or left:
            print(DOOR)
        return 1 if changed or left else 0
    except (memory.Refuse, OSError) as exc:
        print("runs: nothing was cut: %s" % "; ".join(str(exc).splitlines()), file=sys.stderr)
        return 3


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(errors="backslashreplace")
    sys.exit(main())
