# card: L-730SKE
"""The texts of past conversations in the owner's private repository (forge/specs/20261230-talk-texts-share-spec.md).

talk_share.py send [--dry]          mask this machine's own texts, send them to the branch forge-talks; on a computer, take the others'
talk_share.py find <memory.py find flags>      memory.py find; with no archive here, or on a cloud host, over the fetched branch
Both take --root D and --memory D.

A computer sends only with "talks": true in `~/.forge/spend/setting.json`, a cloud host only when the branch is already there.
The repository and the test that it is private are the counts' (spend_share.py); the clone `talks/`, its lock and its branch are
this tool's own. Every text is masked before it is written into the clone and scanned before the commit: the scan proves that the
mask ran, not that no secret is left. No line on screen holds a value or the address.
Exit 0: done, or not switched on; 3: nothing sent, the line says why. `find` exits as memory.py does.
"""
import argparse
import glob
import os
import re
import sys
import time

TOOLS = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [TOOLS, os.path.join(os.path.dirname(TOOLS), "hooks")]
import memory
import secret_scan
import spend_counts
import spend_share
from hio import io as HIO

KEY, PASSES, LONG = "<key>", 10, 16
SECRET_NAME = re.compile(r"KEY|TOKEN|SECRET|PASSWORD|CREDENTIAL", re.I)
OWN_PATTERNS = [re.compile(x) for x in (
    r"(?:(?<![A-Za-z0-9])|(?<=\\[nrt]))sk-[A-Za-z0-9_-]{20,}",  # the second border: a line end written as two characters
    r"AIza[A-Za-z0-9_-]{35,}",
    r"[A-Za-z][A-Za-z0-9+.-]{0,30}://[^\s/?#:\"<>]*:[^\s/?#\"<>]+@")]  # scheme://name:password@
# between the name, the sign and the value: quotes, the marks of Markdown, the backslash of JSON inside JSON
NAMED = re.compile(r"(?i)(?:API[_-]?KEY|SECRET|TOKEN|PASSWORD|PASSWD|CREDENTIAL)[\w-]{0,60}[\"'`*\\]{0,4}[\t ]*(?::=|=>|==?|:)[\t \"'`*\\]{0,8}"
                   r"([A-Za-z0-9_./+=-]{16,})")
AUTH = re.compile(r"(?i)Authorization[\"'`*\\]{0,4}[\t ]*[:=][\t \"'`*\\]{0,8}(?:Basic|Bearer|Token)[\t ]+([A-Za-z0-9_.~/+=-]{8,})")
KEY_HEAD = re.compile(r"-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----")  # every kind, an encrypted one too
HEADER = re.compile("^%s$" % memory.BLOCK.pattern, re.M)
KEY_END = re.compile(r"-----END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----")
SID = re.compile(r"[A-Za-z0-9_-]+")
HELD = re.compile(r"text/[A-Za-z0-9_-]+\.txt|cloud/[A-Za-z0-9_-]+")
OFF = "not shared: talks are not switched on"
NOT_OURS = "the branch forge-talks of %s holds other files: nothing was sent. Name another repository in %s"


class Off(Exception):
    pass


def secrets_of(environ):
    """The values of this process's secret-named variables that are long enough to look for."""
    return [v.strip() for k, v in environ.items() if SECRET_NAME.search(k) and len(v.strip()) >= LONG]


def table(root):
    try:
        return secret_scan.load_table(root)
    except secret_scan.Cannot as exc:
        raise memory.Refuse("the pattern table cannot be read: nothing was sent (%s)" % exc)


def key_end(text, found):
    """Where a private key ends: its END line, else the end of its message."""
    head = HEADER.search(text, found.end())
    stop = head.start() if head else len(text)
    end = KEY_END.search(text, found.end(), stop)
    return end.end() if end else stop


def places(text, values, rows):
    """[[start, end]] of every source's matches in `text` as it came; those that touch or overlap are one."""
    got = []
    for value in values:
        at = text.find(value)
        while at >= 0:
            got.append((at, at + len(value)))
            at = text.find(value, at + 1)
    for row in rows:
        if row["kind"] == "token_regex":
            got += [m.span() for m in row["rx"].finditer(text)]
    got += [(m.start(), key_end(text, m)) for m in KEY_HEAD.finditer(text)]
    got += [m.span(1) for m in AUTH.finditer(text)]
    got += [m.span() for rx in OWN_PATTERNS for m in rx.finditer(text)]
    got += [m.span(1) for m in NAMED.finditer(text) if re.search("[A-Za-z]", m[1]) and re.search("[0-9]", m[1])]
    merged = []
    for start, end in sorted(got):
        if merged and start <= merged[-1][1]:
            merged[-1][1] = max(merged[-1][1], end)
        else:
            merged.append([start, end])
    return merged


def replaced(text, spans):
    """(text with each span as <key>, their number); a block header inside a span stays on its line."""
    headers = [m.span() for m in HEADER.finditer(text)]
    out, last, count = [], 0, 0
    for start, end in spans:
        inner = [x for a, b in headers if a < end and b > start for x in (max(a, start), min(b, end))]
        cuts = [start] + inner + [end]
        for a, b in zip(cuts[::2], cuts[1::2]):
            part = text[a:b]
            core = part.strip("\n")
            if core:
                a += len(part) - len(part.lstrip("\n"))
                out += [text[last:a], KEY]
                last, count = a + len(core), count + 1
    return "".join(out) + text[last:], count


def mask(text, values, rows):
    """(text, number of places): passes over the result until nothing changes."""
    count = 0
    for _ in range(PASSES):
        new, found = replaced(text, places(text, values, rows))
        if new == text:
            return text, count
        text, count = new, count + found
    raise memory.Refuse("the mask did not settle in %d passes: nothing was sent" % PASSES)


def version(text):
    """(text form, number of messages): never the length, which a new pattern makes shorter."""
    form = re.match(r"form (\d+)\n", text)
    return int(form[1]) if form else 0, sum(1 for _ in memory.blocks_in(text))


def beats(new, old, tie):
    """Whether `new` replaces `old` (None: there is none); `tie`: at one form and number `new` stands."""
    return old is None or new != old and (version(new) > version(old) or tie and version(new) == version(old))


def messages(text):
    """[(header line, the message with its header)]; a header holds the line number in the transcript, so it is met once."""
    found = list(HEADER.finditer(text))
    return [(m[0], text[m.start():end]) for m, end in zip(found, [n.start() for n in found[1:]] + [len(text)])]


def carried(new, old):
    """`new`, but a message that hides more places in `old` (the branch's text, masked again) stands as it is there: this
    process may not know a value that an earlier run hid."""
    there, own = dict(messages(old)), messages(new)
    kept = [there[head] if there.get(head, "").count(KEY) > whole.count(KEY) else whole for head, whole in own]
    return new[:len(new) - sum(len(whole) for _, whole in own)] + "".join(kept)


def read(path):
    with open(memory.lp(path), encoding="utf-8", newline="\n") as fh:
        return fh.read()


def skip(why):
    print("talks: a text is skipped: %s" % why, file=sys.stderr)


class Talks(spend_share.Clone):
    """The clone `talks/`: text/<sid>.txt and cloud/<session id>."""
    ref, folder = "refs/heads/forge-talks", "talks"
    values, rows, dry, found = (), (), False, False

    def check_held(self, held):
        if not all(HELD.fullmatch(name) for name in held):
            raise memory.Refuse(NOT_OURS % (self.url, spend_share.setting_file()))

    def take(self):
        self.found = super().take()
        return self.found

    def texts(self):
        try:
            return {os.path.basename(p)[:-4]: read(p) for p in glob.glob(os.path.join(glob.escape(self.shared), "text", "*.txt"))}
        except UnicodeDecodeError:
            raise memory.Refuse("a text of the branch is not UTF-8: nothing was sent")

    def write(self, rel, text):
        path = os.path.join(self.shared, *rel.split("/"))
        os.makedirs(os.path.dirname(path), exist_ok=True)
        if not memory.write_atomic(path, text):
            raise spend_share.Fault("%s is not written" % rel)

    def send(self, own, mark):
        """((own texts sent, places per masked text, whether a standing text was masked, the branch's texts), None or git's
        words on a refused push). own: {sid: (masked text, its places, has a source here)}; mark: (session id, uuid) or None."""
        if not self.found and spend_share.on_cloud():
            raise Off()
        sent, counts, old, branch = 0, [], False, {}
        for sid, text in self.texts().items():
            branch[sid], found = mask(text, self.values, self.rows)
            if branch[sid] != text:
                old = True
                counts.append(found)
                self.write("text/%s.txt" % sid, branch[sid])
        for sid, (text, found, source) in own.items():
            there = branch.get(sid)
            if there:
                text = mask(carried(text, there), self.values, self.rows)[0]
            if beats(text, there, source):
                if there and text.count(KEY) < there.count(KEY):
                    skip("%s hides less here than in the branch: the branch's text stands" % sid)
                    continue
                self.write("text/%s.txt" % sid, text)
                branch[sid], sent = text, sent + 1
                counts.append(found)
        if mark and mark[1] in branch:
            self.write("cloud/" + mark[0], mark[1] + "\n")
        if any(places(text, self.values, self.rows) for text in branch.values()):
            raise memory.Refuse("the scan still finds a match: nothing was sent")
        got = sent, [n for n in counts if n], old, branch
        self.must("add", "-A", "-f")
        if self.dry or not self.must("diff", "--cached", "--quiet", ok=(0, 1))[0]:
            return got, None
        self.must("commit", "-q", "-m", "texts")
        rc, _, why = self.git("push", "-q", self.url, "HEAD:" + self.ref, network=True)
        return got, None if rc is not None else why


def computer_texts(main, flag):
    """(memory folder, {sid: (text, has a source)}, the sids with a source here) after a refresh."""
    folder = memory.memory_dir(flag, main)
    memory.refresh(folder, os.path.dirname(os.path.abspath(main)))
    state = memory.read_state(os.path.join(folder, "text", "state.json"))
    sources = {e["sid"] for k, e in state.items() if not k.startswith("text:")}
    got = {}
    for path in sorted(glob.glob(os.path.join(glob.escape(folder), "text", "*.txt"))):
        sid = os.path.basename(path)[:-4]
        if not SID.fullmatch(sid):
            skip("its name is no session id")
            continue
        try:
            got[sid] = read(path), sid in sources
        except (OSError, UnicodeDecodeError):
            skip("%s cannot be read as UTF-8" % sid)
    return folder, got, sources


def cloud_texts(*roots):
    """{uuid: (text, True)} of the container's main transcripts of these checkouts, whatever their entrypoint."""
    here = tuple(os.path.join(os.path.normcase(os.path.realpath(root)), "") for root in roots)
    got = {}
    for source in memory.live_sources():
        if source["host"] != "claude":
            continue
        try:
            cwd, _, sid, _ = memory.head_of(source)
            if not cwd or not os.path.join(os.path.normcase(os.path.realpath(cwd)), "").startswith(here):
                continue
            body = memory.convert(source)[0] if SID.fullmatch(sid) else None
        except memory.BAD_FILE:
            skip("a transcript cannot be read")
            continue
        if body:
            body = body.encode("utf-8", "replace").decode("utf-8")  # half a surrogate pair is written as "?": the same next time
            got[sid] = memory.FORM_LINE + body, True
        else:
            skip("its name is no session id" if body is None else "%s has no message" % sid)
    return got


def cloud_mark(own):
    """((session id, uuid) or None, the line that says which form the host's session id has)."""
    got = os.environ.get("CLAUDE_CODE_REMOTE_SESSION_ID", "")
    if re.fullmatch(r"session_[A-Za-z0-9]+", got):
        mine = os.environ.get("CLAUDE_CODE_SESSION_ID") or (next(iter(own)) if len(own) == 1 else None)
        if mine in own:
            return (got, mine), "cloud session id: the form session_"
        why = "%d transcripts hold messages, which one is this session's is not known" % len(own)
    else:
        why = "the session id has the form cse_" if got.startswith("cse_") else "no session_ id (absent, or another form)"
    return None, "no cloud/ file: %s: do not take this session" % why


def consent(free):
    """(address, its path) of the setting; Off when nothing is to be sent. `free`: the key talks is not asked."""
    file = spend_share.setting_file()
    if not os.path.exists(file):
        raise Off()
    got = spend_counts.load(file)
    if not free and isinstance(got, dict) and got.get("talks") is not True:
        raise Off()
    return spend_share.read_setting(file)[:2]


def take_back(folder, branch, sources):
    """The number of the branch's texts copied into the memory folder."""
    taken = 0
    for sid, text in branch.items():
        path = memory.text_path(folder, sid)
        had = memory.kept(path)
        if had is not None and (not had or sid not in sources and beats(text, had, True)):
            taken += memory.write_atomic(path, text)
    return taken


def main_of(root):
    main, why = HIO.main_checkout(root)
    if main is None:
        raise memory.Refuse("main checkout of %s not found: %s" % (root, why))
    return main


def locked(home, wait):
    held = spend_counts.lock(home, "talks.lock", wait)
    if held is None:
        raise memory.Refuse("another run holds %s" % os.path.join(home, "talks.lock"))
    return held


def unaddressed(exc, url, path):
    """A refusal of the counts' clone, on one line and without the address it names. git's words are cut at 200 characters and
    a host names its pages, so any address goes, a part of one too."""
    words = re.sub(r"(?:[A-Za-z][\w+.-]*://|[\w.-]+@)[^\s'\")]+", "the repository", str(exc).replace(url, "the repository"))
    for name in (path, path.removesuffix(".git")):
        words = words.replace(name, "the repository")
    return "; ".join(words.splitlines())


def send(a):
    cloud = spend_share.on_cloud()
    url, path = consent(cloud or a.dry)
    try:
        main = main_of(a.root)
        home = spend_counts.folder(main)
        rows, values = table(a.root), secrets_of(os.environ)
        if cloud:
            folder, raw, sources = None, cloud_texts(a.root, main), set()
            mark, line = cloud_mark(raw)
        else:
            folder, raw, sources = computer_texts(main, a.memory)
            mark, line = None, None
        own = {sid: (*mask(text, values, rows), source) for sid, (text, source) in raw.items()}
        held = locked(home, spend_share.WAIT)
        try:
            clone = Talks(home, url, path, time.monotonic() + spend_share.WAIT)
            clone.values, clone.rows, clone.dry = values, rows, a.dry
            sent, counts, old, branch = spend_share.rounds(clone, own, mark)
            taken = 0 if cloud or a.dry else take_back(folder, branch, sources)
        finally:
            spend_share.journal.release_lock(held)
    except memory.Refuse as exc:
        raise memory.Refuse(unaddressed(exc, url, path))
    if line:
        print(line)
    if old and not a.dry:
        print("a text that stood in the branch is masked now: the branch's history still holds the old one")
    print("%s: %d texts; taken: %d; masked: %d places in %d texts" % (
        "would send" if a.dry else "sent", sent, taken, sum(counts), len(counts)))


def fetch(home, into):
    """The branch's texts written into `into`/text, only those that differ."""
    file = spend_share.setting_file()
    if not os.path.exists(file):
        raise memory.Refuse("no setting at %s" % file)
    url, path, _ = spend_share.read_setting(file)
    try:
        held = locked(home, memory.LOCK_WAIT)
        try:
            clone = Talks(home, url, path, time.monotonic() + spend_share.NET_WAIT)
            clone.check_address()
            if not clone.take():
                raise memory.Refuse("there is no branch forge-talks yet")
            for sid, text in clone.texts().items():
                dest = memory.text_path(into, sid)
                if memory.kept(dest) != text:
                    memory.write_atomic(dest, text)
        finally:
            spend_share.journal.release_lock(held)
    except (memory.Refuse, spend_share.Fault) as exc:
        raise memory.Refuse(unaddressed(exc, url, path))


def find(a, rest):
    main = HIO.main_checkout(a.root)[0]
    flags = ["--memory", a.memory] if a.memory else []
    archive = main and (a.memory or os.environ.get("FORGE_MEMORY") or os.path.lexists(memory.default_dir(main)))
    if main and (spend_share.on_cloud() or not archive):
        into = os.path.join(spend_counts.home(), "talks-read")
        flags = ["--memory", into]
        try:
            home = spend_counts.folder(main)  # refuses a home inside a git work tree before anything is made in it
            os.makedirs(os.path.join(into, "text"), exist_ok=True)
            fetch(home, into)
        except (memory.Refuse, OSError) as exc:
            print("talks: the branch was not read: %s" % "; ".join(str(exc).splitlines()), file=sys.stderr)
    return memory.main(["--root", a.root] + flags + ["find"] + rest)


def main(argv=None):
    ap = argparse.ArgumentParser(prog="talk_share.py", description=__doc__, allow_abbrev=False,
                                 formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("cmd", choices=("send", "find"))
    ap.add_argument("--root", default=os.path.dirname(os.path.dirname(TOOLS)))
    ap.add_argument("--memory")
    ap.add_argument("--dry", action="store_true")
    a, rest = ap.parse_known_args(argv)
    if a.cmd == "find":
        return find(a, rest)
    if rest:
        ap.error("unrecognized arguments: %s" % " ".join(rest))
    try:
        send(a)
    except Off:
        print(OFF)
    except memory.Refuse as exc:
        print("talks: not shared: %s" % "; ".join(str(exc).splitlines()), file=sys.stderr)
        return 3
    return 0


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8", errors="replace")  # memory.py's lines are not ASCII
    sys.exit(main())
