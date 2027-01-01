# card: L-730SKE
"""The texts of past conversations in the owner's private repository (forge/specs/20261230-talk-texts-share-spec.md).

talk_share.py send [--dry]          mask this machine's own texts, send them to the branch forge-talks; on a computer, take the others'
talk_share.py find <memory.py find flags>      memory.py find; with no archive here, or on a cloud host, over the fetched branch
talk_share.py missing               the cloud sessions whose text is not here: origin/main's commit messages' ids, newest first,
                                    then those the app's note says were started from this project's transcripts, newest first
talk_share.py take <session_id>...   the text of a cloud session from the pages `list_events` showed this computer
All take --root D and --memory D.
To take: `missing`; a light subagent calls list_events for one session, then with before_id = a page's `first` id, to `no more
pages`, and answers `done` (a long one: several, each from the id `take` names; a page saved to a file is none: ask fewer); then `take`.
A page can come in a raw form (JSON, its `first_id` is the next before_id) that cuts long messages: `take` reads it, and prefers
the same place asked with a smaller limit. A cut message is taken as `[start only]`; what has no known kind is counted as not read.
Take a session that has ended: a taken text is written once, no reading, no computer and no text of the session's own replaces
or removes it. `missing` may name one that still runs: the app's note tells only that a turn ended. Not named: a session that went on
after its `send` or its `take`, and one whose id stands neither in such a commit message nor in such a note (a turn can end without one).

A computer sends only with "talks": true in `~/.forge/spend/setting.json`, a cloud host only when the branch is already there.
The repository and the test that it is private are the counts' (spend_share.py); the clone `talks/`, its lock and its branch are
this tool's own. Every text is masked before it is written into the clone and scanned before the commit: the scan proves that the
mask ran, not that no secret is left. No line on screen holds a value or the address; of a page's line it does not know `take`
shows the number, and the line itself only when it is a head whose kind is words.
Exit 0: done, or not switched on; 1: `take` lacks a page; 3: nothing sent or taken, the line says why. `find` exits as memory.py does.
"""
import argparse
import collections
import contextlib
import glob
import json
import lzma
import os
import re
import sys
import time

TOOLS = os.path.dirname(os.path.abspath(__file__))
sys.path[:0] = [TOOLS, os.path.join(os.path.dirname(TOOLS), "hooks")]
import band  # config_base: where the host keeps the transcripts
import memory
import secret_scan
import spend_counts
import spend_share
from hio import io as HIO

KEY, PASSES, LONG = "<key>", 10, 16
SECRET_NAME = re.compile(r"KEY|TOKEN|SECRET|PASSWORD|CREDENTIAL", re.I)
OWN_PATTERNS = [re.compile(x) for x in (
    r"(?:(?<![A-Za-z0-9])|(?<=\\[nrt])|(?<=\\u[0-9A-Fa-f]{4})|(?<=%[0-9A-Fa-f]{2})|(?<=[0-9]m))sk-[A-Za-z0-9_-]{20,}",  # after a letter: only an escape
    r"AIza[A-Za-z0-9_-]{35,}",
    r"hf_[A-Za-z0-9]{30,}|glpat-[A-Za-z0-9_-]{20,}|[A-Za-z0-9_.~]{3}[0-9]Q~[A-Za-z0-9_.~-]{31,}",  # letters alone; short; cut by . and ~
    r"[A-Za-z][A-Za-z0-9+.-]{0,30}://[^\s/?#:\"<>]*:[^\s/?#\"<>]+@")]  # scheme://name:password@
# a run that looks random is hidden whatever stands around it; the hosts' own ids are left, a reader looks conversations up by
# them, and a commit or a digest (40 or 64 signs of hex), but not after `_` or `x.`: so a service's key begins (sbp_, dop_v1_)
RUN = re.compile(r"[A-Za-z0-9_+/-]{20,}")
ID = re.compile(r"(?:session|cse|toolu|msg|req|agent|env|trig)_01[A-Za-z0-9]+"
                r"|(?<![A-Za-z0-9_])(?<![A-Za-z0-9]\.)(?:[0-9a-f]{40}|[0-9a-f]{64})(?![A-Za-z0-9])")
VALUE = r"[A-Za-z0-9_./+=~:!@#$%^&?-]"
LETTER_AND_DIGIT = r"(?=%s{0,100}[0-9])(?=%s{0,100}[A-Za-z])" % (VALUE, VALUE)  # asked before the match: a word is passed over
NAME = r"(?:KEY|SECRET|TOKEN|PASSWORD|PASSWD|CREDENTIAL|ключ|токен|парол|секрет)[\w-]{0,60}"
# between the name, the sign and the value: quotes, the marks of Markdown, the backslash of JSON inside JSON
MARKS, GAP = r"[\"'`*\\]{0,4}[\t ]*", r"[\t \"'`*\\]{0,8}"
NAMED = [re.compile(x) for x in (
    r"(?i)" + NAME + MARKS + r"(?::=|=>|==?|[:|])" + GAP + LETTER_AND_DIGIT + "(" + VALUE + "{16,})",
    r"(?i)(?<![\w-])--?[\w-]{0,60}" + NAME + r"[\t ]+" + GAP + LETTER_AND_DIGIT + "(" + VALUE + "{16,})",  # --token value
    r"\b[A-Z0-9_]{0,60}(?:KEY|TOKEN|SECRET|PASSWORD)[A-Z0-9_]{0,60}[\t ]+" + GAP + LETTER_AND_DIGIT + "(" + VALUE + "{16,})",  # setx NAME value
    r"(?i)Authorization" + MARKS + "[:=,]" + GAP + r"(?:Basic|Bearer|Token)[\t ]+([A-Za-z0-9_.~/+=:-]{8,})",
    r"(?i)Authorization" + MARKS + "[:=,]" + GAP + r"(?:[\w-]{1,30}[\t ]+)?" + LETTER_AND_DIGIT + "(" + VALUE + "{16,})",
    r"(?i)cookie" + MARKS + "[:=,]" + GAP + r"([\w.-]{1,100}=[^\"'`\\\r\n]{8,})",
    r"(?:(?<!\S)-b|--cookie)[\t ]+[\"']([^\"'=\r\n]{1,100}=[^\"'\r\n]{8,})",  # curl's own flags
    r"(?:(?<!\S)-u|--user)[\t ]+[\"']?[^\s:\"']{1,100}:([^\s\"']{8,})")]
KEY_HEAD = re.compile(r"-{4,5} ?BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)? ?-{4,5}")  # every kind, an encrypted one too
HEADER = re.compile("^%s$" % memory.BLOCK.pattern, re.M)
KEY_END = re.compile(r"-{4,5} ?END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)? ?-{4,5}")
SID = re.compile(r"[A-Za-z0-9_-]+")
HELD = re.compile(r"text/[A-Za-z0-9_-]+\.txt|cloud/[A-Za-z0-9_-]+")
CLOUD_ID = re.compile(r"session_[A-Za-z0-9]+")
LINK = re.compile(r"claude\.ai/code/(session_[A-Za-z0-9]+)")
# the app's note on a session started from this one: "ended its first turn", or only "ended a turn after your message" when it was
# written to before that (measured 30.12.2026: 31 and 10 of 41 ids), so the ending's words are not asked. It is a host block that
# leads a user's message; the same words further on are quoted.
NOTED = "The cloud session for task task_"
NOTE = re.compile(r"<system-reminder>\n" + NOTED + r"(?:(?!</system-reminder>).)*?"
                  r"list_events takes session_id (session_[A-Za-z0-9]+)", re.S)
LEAD = re.compile(r"(?:\s*<system-reminder>(?:(?!</system-reminder>).)*</system-reminder>)*", re.S)
# the reading tool's page (measured 30.12.2026): a line of preamble, rows (a head at the margin, the text indented by two), a footer
PAGE = "The transcript below is verbatim content from another session"
FOOT = re.compile(r"\[(more|no more) pages \u00b7 first (\S+) \u00b7 last \S+\]")
EMPTY = "[no messages on this page]"
ROW = re.compile(r"\[(.+?) (\d{4}-\d\d-\d\d) (\d\d:\d\d) UTC(, start only)?\]")
KEPT = {"Claude": "assistant", "message to Claude": "user", "Claude or its tool call, start only": "assistant",
        "Claude, start only": "assistant", "message to Claude, start only": "user"}
LEFT = re.compile(r"(Claude calls \S+|tool output(?: or message to Claude)?|turn ended|turn stopped or failed|tool error"
                  r"|raw events not read)(, start only)?")
ESCAPED = re.compile(r"<\\(?=/?[A-Za-z][\w-]+[\s/>])")  # the page shows `<tag>` as `<\tag>`; `<\w+>` is a message's own
BRACKET = re.compile(r"^([ \t]*\[)\\(?=(?:Subagent|[Hh]arness)\b)", re.M)  # so is `[Subagent` that begins a line, `[harness` after an indent
# the same tool gives a page with some events in a raw form (measured 30.12.2026): the preamble, a tag, a description, one JSON object
# with the host's own tags as `<\tag>` and a line break in it, the closing tag. A long event is `cut`: the head of its JSON text, 900 to
# 1,900 characters measured, less on a longer page
RAW = re.compile(r'^( *)(\{"ccr":.*)\n *<\\/other-session\b[^\n]*\Z', re.S | re.M)
CUT = re.compile(r'\{(?:"isSynthetic":true, *)?"message":\{"content":(?:\[\{"text":)?("(?:[^"\\]|\\u[0-9a-fA-F]{4}|\\[^u])*)')
# there `<\n`, `<\t`, `<\u001b` are the JSON's own: of the ten tags the page marks (4,171 answers, 30.12.2026) two begin with t, none with b f n r u
MARKED = re.compile(r"<\\(?=/?[A-Za-z][\w-]+[\s/>])(?!(?!tool_use_error)[bfnrtu]\w*[\s/>])")
SPOKEN = {"assistant": "Claude", "user": "message to Claude"}
UNREAD = "raw events not read"
OFF = "not shared: talks are not switched on"
STANDS = "its text stands here: a taken text is written once"
NOT_OURS = "the branch forge-talks of %s holds other files: nothing was sent. Name another repository in %s"


class Off(Exception):
    pass


class Unknown(Exception):
    """A line of a page has no known form; its arguments: the line, its number on the page, the page's before_id."""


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


def random_part(part):
    """Whether a run of letters and digits looks random: all three kinds of sign in 10, or letters and digits in 24."""
    if not re.search("[0-9]", part) or not re.search("[A-Za-z]", part):
        return False
    if len(part) >= 10 and re.search("[a-z]", part) and re.search("[A-Z]", part):
        return True
    return len(part) >= 24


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
    got += [m.span() for rx in OWN_PATTERNS for m in rx.finditer(text)]
    got += [m.span(1) for rx in NAMED for m in rx.finditer(text)]
    bare = ID.sub(lambda m: " " * len(m[0]), text)
    got += [m.span() for m in RUN.finditer(text) if any(map(random_part, re.split("[^A-Za-z0-9]", bare[m.start():m.end()])))]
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
    """[(header line, the message with its header)]; a header holds the line number in the transcript."""
    found = list(HEADER.finditer(text))
    return [(m[0], text[m.start():end]) for m, end in zip(found, [n.start() for n in found[1:]] + [len(text)])]


def carried(new, old):
    """(text, whether it hides less than `old`, the branch's text, masked again): this process may not know a value that an
    earlier run hid. A transcript only grows, so with the same headers at the start a message is the same one, and the side
    that shows less of it stands. With other headers nothing is carried: the start of `new` must hide as many places."""
    there, own = messages(old), messages(new)
    start = own[:len(there)]
    if [head for head, _ in there] != [head for head, _ in start]:
        return new, sum(whole.count(KEY) for _, whole in start) < old.count(KEY)
    kept = [was if KEY in was and len(was.replace(KEY, "")) < len(whole.replace(KEY, "")) else whole
            for (_, was), (_, whole) in zip(there, start)]
    text = new[:len(new) - sum(len(whole) for _, whole in own)] + "".join(kept + [whole for _, whole in own[len(there):]])
    return text, version(new)[0] != version(old)[0] and text.count(KEY) < old.count(KEY)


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

    def named(self):
        """The session ids of the cloud/ files: whose own text a cloud session has sent."""
        return {os.path.basename(p) for p in glob.glob(os.path.join(glob.escape(self.shared), "cloud", "*"))}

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
            if sid in branch and CLOUD_ID.fullmatch(sid):  # a taken text is written once
                continue
            there, less = branch.get(sid), False
            if there:
                text, less = carried(text, there)
                text = mask(text, self.values, self.rows)[0]
            if beats(text, there, source):
                if less:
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
    # cse_X is session_X: the host's list of a task's runs gives one session as id cse_X at the address session_X (L-760EIN)
    sid = re.fullmatch(r"(session|cse)_([A-Za-z0-9]+)", got)
    if sid:
        mine = os.environ.get("CLAUDE_CODE_SESSION_ID") or (next(iter(own)) if len(own) == 1 else None)
        if mine in own:
            return ("session_" + sid[2], mine), "cloud session id: the form %s_" % sid[1]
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
        if had is not None and (not had or not CLOUD_ID.fullmatch(sid) and sid not in sources and beats(text, had, True)):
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
    for name in (path, path.removesuffix(".git")):  # with its host, and in any case: hosts take a path in either
        words = re.sub(r"(?i)(?:[\w.-]{1,100}(?::\d+)?[/:])?" + re.escape(name), "the repository", words)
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


@contextlib.contextmanager
def fetched(home):
    """(clone, whether there is a branch): the clone made equal to the branch, under talks.lock; no refusal names the address."""
    file = spend_share.setting_file()
    if not os.path.exists(file):
        raise memory.Refuse("no setting at %s" % file)
    url, path, _ = spend_share.read_setting(file)
    try:
        held = locked(home, memory.LOCK_WAIT)
        try:
            clone = Talks(home, url, path, time.monotonic() + spend_share.NET_WAIT)
            clone.check_address()
            yield clone, clone.take()
        finally:
            spend_share.journal.release_lock(held)
    except (memory.Refuse, spend_share.Fault) as exc:
        raise memory.Refuse(unaddressed(exc, url, path))


def fetch(home, into):
    """The branch's texts written into `into`/text, only those that differ."""
    with fetched(home) as (clone, there):
        if not there:
            raise memory.Refuse("there is no branch forge-talks yet")
        for sid, text in clone.texts().items():
            dest = memory.text_path(into, sid)
            if memory.kept(dest) != text:
                memory.write_atomic(dest, text)


def archive_of(a):
    """(main checkout, memory folder, the tool's home) of `missing` and `take`."""
    main = main_of(a.root)
    return main, memory.memory_dir(a.memory, main), spend_counts.folder(main)


def missing(a):
    main, folder, home = archive_of(a)
    code, log, _ = spend_share.journal.git_rc(main, ["log", "--format=%B", "origin/main", "--"], spend_share.NET_WAIT)
    if code is None:
        raise memory.Refuse("the commit messages of origin/main cannot be read in %s" % main)
    with fetched(home) as (clone, _):
        held = clone.named() | set(clone.texts())
    for sid in dict.fromkeys(LINK.findall(log) + started(os.path.dirname(os.path.abspath(main)), folder)):
        if sid not in held and not os.path.exists(memory.text_path(folder, sid)):
            print(sid)
    return 0


def page_of(content):
    """What one answer of list_events shows, or {}: a refused or failed call has another form."""
    if isinstance(content, list):
        content = "\n".join(str(memory.obj(part).get("text", "")) for part in content)
    content = str(content).rstrip()
    lines = content.split("\n")
    foot = FOOT.fullmatch(lines[-1])
    if not lines[0].startswith(PAGE):
        return {}
    if not foot:
        return raw_page(content)
    body = lines[1:-1]
    while body and body[-1] in ("", EMPTY):  # a page with no message says it, then a blank line
        body.pop()
    return {"end": foot[1] == "no more", "first": foot[2], "body": body}


def json_of(text):
    """The value of a JSON text as the page shows it, without the page's backslash in `<\\tag>`; a message's own one is doubled there."""
    return json.loads(MARKED.sub("<", text), strict=False)


def raw_page(content):
    """page_of for the raw form: {} when it cannot be read whole. `rows` are rows_of's; `raw` is the number of its events."""
    found = RAW.search(content)
    try:
        ccr = json_of(re.sub("^" + found[1], "", found[2], flags=re.M))["ccr"]
        rows = [row for event in ccr["data"] for row in raw_rows(event)]
        if not isinstance(ccr["has_more"], bool) or ccr["has_more"] and not isinstance(ccr["first_id"], str):
            return {}
        return {"end": not ccr["has_more"], "first": ccr.get("first_id"), "body": [], "rows": rows, "raw": len(ccr["data"])}
    except (AttributeError, KeyError, TypeError, ValueError):
        return {}


def raw_rows(event):
    """[[kind, stamp, lines]] of one raw event. What has no known kind is a row too: left out, and counted as not read."""
    stamp = event["created_at"][:16]
    if not memory.STAMP.fullmatch(stamp):
        raise ValueError(stamp)
    who = next((who for who in SPOKEN if who in event), "")
    held = memory.obj(memory.obj(event.get(who)).get("internal_anthropic_catchall"))
    start = CUT.match(str(held.get("cut")))
    if start:  # only a message's text opens so; a tool call or its output that is cut is not read
        return [[SPOKEN[who] + ", start only", stamp, [json.loads(start[1] + '"', strict=False)]]]
    content = memory.obj(held.get("message")).get("content")
    parts = content if isinstance(content, list) and content else [{"type": "text", "text": content}]
    return [part_row(who, stamp, memory.obj(part)) for part in parts]


def part_row(who, stamp, part):
    if who and part.get("type") == "text" and isinstance(part.get("text"), str):
        return [SPOKEN[who], stamp, [part["text"]]]
    return [{"tool_use": "Claude calls tool", "tool_result": "tool output"}.get(part.get("type"), UNREAD), stamp, []]


def pages_in(path, pages):
    """Adds to `pages`, {session id: [page]}, the list_events calls of one transcript, each with its answer: `body` is None when
    the answer is no page, or has not come (the call still runs, its session was killed)."""
    calls = {}
    for _, row in memory.rows({"path": path, "archived": False}):
        content = memory.obj(row.get("message")).get("content")
        for part in map(memory.obj, content if isinstance(content, list) else []):
            asked = memory.obj(part.get("input"))
            if part.get("type") == "tool_use" and str(part.get("name")).endswith("remote__list_events"):
                if str(asked.get("session_id")) in pages and not asked.get("after_id"):
                    page = {"before": asked.get("before_id"), "when": str(row.get("timestamp") or ""), "body": None}
                    calls[str(part.get("id"))] = page
                    pages[str(asked["session_id"])].append(page)
            elif part.get("type") == "tool_result" and str(part.get("tool_use_id")) in calls:
                calls[str(part["tool_use_id"])].update(page_of(part.get("content")))


def each(sources, has, take):
    """Calls `take` on each source whose bytes `has` passes: transcripts are gigabytes in sum, no other one is parsed. One
    that cannot be read is skipped and hides no other."""
    for source in sources:
        try:
            with (lzma.open if source["archived"] else open)(memory.lp(source["path"]), "rb") as fh:
                blob = fh.read()
            if has(blob):
                take(source)
        except memory.BAD_FILE:
            skip("a transcript cannot be read")


def pages_of(ids):
    """{session id: [page]} over this computer's transcripts and their subagents'; a file that lacks every id is not parsed."""
    pages = {sid: [] for sid in ids}
    wanted = [sid.encode() for sid in ids]
    paths = glob.glob(os.path.join(glob.escape(band.config_base()), "projects", "**", "*.jsonl"), recursive=True)
    each(({"path": path, "archived": False} for path in paths),
         lambda blob: b"list_events" in blob and any(sid in blob for sid in wanted),
         lambda source: pages_in(source["path"], pages))
    return pages


def noted(row):
    """The session ids of the app's notes in one row, if it is a user's message."""
    if row.get("isMeta") or row.get("isCompactSummary") or row.get("isSidechain"):
        return []
    msg = memory.carrier(row, "claude")  # a note that came while the agent worked stands in a queued_command attachment
    if msg.get("role") != "user":
        return []
    content = msg.get("content")
    texts = [content] if isinstance(content, str) else [
        part.get("text") for part in map(memory.obj, content if isinstance(content, list) else []) if part.get("type") == "text"]
    return [sid for text in texts for sid in NOTE.findall(LEAD.match(str(text))[0])]


def started(parent, folder):
    """The ids of the notes in this project's main transcripts, the newest note first; memory.why_out says whose one is."""
    got = []

    def take(source):
        if memory.why_out(memory.head_of(source), parent, folder) is None:
            got.extend((str(row.get("timestamp") or ""), sid) for _, row in memory.rows(source) for sid in noted(row))

    live = memory.live_sources()
    each((s for s in live + memory.archived_sources(folder, live) if s["host"] == "claude"),
         lambda blob: NOTED.encode() in blob, take)
    return [sid for _, sid in sorted(got, key=lambda pair: pair[0], reverse=True)]


class Gap(Exception):
    """A page of the chain is missing; its argument is the before_id to call with, None for the first."""


def worth(page, link):
    """Of the answers to one call the greatest is read. The latest page is the last asked for: the session may have grown. Below
    it a page does not change, so one in the page form stands before a raw one, and a short raw one before a long one, which cuts
    more. A fork's copy of a call may lack the answer."""
    return -page.get("raw", 0) if link else 0, page["when"], page["body"] is not None


def chain(pages):
    """The pages from the latest call with no before_id down to `no more pages`, oldest first. When that call got no
    page (refused, saved to a file, no answer yet), an earlier one does not stand for it: the session may have grown."""
    got, link, seen = [], None, set()
    while not got or not got[-1]["end"]:
        found = [page for page in pages if page["before"] == link and (link is None or page["body"] is not None)]
        page = max(found, key=lambda page: worth(page, link), default=None)
        if page is None or page["body"] is None:
            raise Gap(link)
        got.append(page)
        link = got[-1]["first"]
        if link in seen:
            raise memory.Refuse("the pages lead in a circle")
        seen.add(link)
    return got[::-1]


def rows_of(page):
    """[[kind, stamp, lines]] of one page. Only a head at the margin opens a row; another line there puts the page in doubt."""
    if "rows" in page:
        return page["rows"]
    got = []
    for at, line in enumerate(page["body"], 2):  # line 1 of a page is its preamble
        head = ROW.fullmatch(line)
        kind = head[1] + (head[4] or "") if head else ""
        if kind in KEPT or LEFT.fullmatch(kind):
            got.append([kind, "%sT%s" % (head[2], head[3]), []])
        elif got and (line.startswith("  ") or not line.strip()):
            got[-1][2].append(line[2:])
        else:
            raise Unknown(line, at, page["before"])
    return got


def text_of(pages):
    """(text in memory's form, "" with no message; its messages; Counter of the rows left out)."""
    blocks, left = [], collections.Counter()
    for page in chain(pages):
        for kind, stamp, lines in rows_of(page):
            said = "\n".join(lines)
            if "rows" not in page:
                said = BRACKET.sub(r"\1", ESCAPED.sub("<", said))
            said = said.replace("\r\n", "\n").replace("\r", "\n").rstrip("\n")
            if kind not in KEPT:
                left["calls" if " calls " in kind else LEFT.fullmatch(kind)[1]] += 1
                continue
            if not said.strip() or kind == "message to Claude" and memory.HOST_TEXT.fullmatch(said):
                left["host text"] += 1
                continue
            said = "\n".join(" " + x if memory.BLOCK.fullmatch(x) else x for x in said.split("\n"))
            if kind.endswith("start only"):
                said += "\n[start only]"
            blocks.append("### %d %s %s\n%s\n\n" % (len(blocks) + 1, stamp, KEPT[kind], said))
    return memory.FORM_LINE + "".join(blocks) if blocks else "", len(blocks), left


def unknown_form(root, line, at, before):
    """The refusal that names an unknown line by its number and its page. Only a head is shown, so that its kind can be learned,
    and only one whose kind is words, which no address is; any other line may be a part of a secret that began above it or on
    another page, which no mask can know. With no mask, no line."""
    shown = ""
    try:
        head = ROW.fullmatch(mask(line, secrets_of(os.environ), table(root))[0])
        if head and re.fullmatch("[A-Za-z ,_-]{1,80}", head[1]):
            shown = ': "%s"' % head[0]
    except memory.Refuse:
        pass
    page = "the page before_id %s" % before if before else "the latest page"
    return "a line of a page has no known form%s (line %d of %s)" % (shown, at, page)


def take_one(root, folder, sid, pages, left):
    """(exit code, the line) of one session; its text is written only from a whole chain."""
    try:
        text, count, dropped = text_of(pages)
    except Gap as gap:
        asked = "before_id %s" % gap.args[0] if gap.args[0] else "no before_id"
        return 1, "a page is missing: call list_events with %s, then take again; nothing was written" % asked
    except Unknown as exc:
        return 3, "%s: nothing was written" % unknown_form(root, *exc.args)
    except memory.Refuse as exc:
        return 3, "%s: nothing was written" % exc
    path = memory.text_path(folder, sid)
    if os.path.lexists(path):  # a parallel run wrote it while the pages were read
        return 0, STANDS
    left.update(dropped)
    if not text:
        return 0, "no message: nothing was written"
    os.makedirs(os.path.dirname(path), exist_ok=True)
    return (0, "taken: %d messages" % count) if memory.write_atomic(path, text) else (3, "not written")


def take(a, ids):
    if not all(CLOUD_ID.fullmatch(sid) for sid in ids):
        raise memory.Refuse("take reads an id of the form session_... only: nothing was written")
    _, folder, home = archive_of(a)
    with fetched(home) as (clone, _):
        why = dict.fromkeys(clone.texts(), (0, "its text stands in the branch, a `send` that is switched on brings it: a taken text is written once"))
        why.update(dict.fromkeys(clone.named(), (3, "the branch holds its cloud/ file: the session sends its own text")))
    why.update((sid, (0, STANDS)) for sid in ids if os.path.lexists(memory.text_path(folder, sid)))
    pages = pages_of([sid for sid in ids if sid not in why])
    code, left = 0, collections.Counter()
    for sid in dict.fromkeys(ids):
        got, line = why.get(sid) or take_one(a.root, folder, sid, pages[sid], left)
        code = max(code, got)
        print("%s: %s" % (sid, line))
    print("left out: %s" % (", ".join("%s %d" % kv for kv in sorted(left.items())) or "none"))
    return code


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
    ap.add_argument("cmd", choices=("send", "find", "missing", "take"))
    ap.add_argument("--root", default=os.path.dirname(os.path.dirname(TOOLS)))
    ap.add_argument("--memory")
    ap.add_argument("--dry", action="store_true")
    a, rest = ap.parse_known_args(argv)
    if a.cmd == "find":
        return find(a, rest)
    if a.cmd == "take" and not rest:
        ap.error("take needs a session id")
    if a.cmd != "take" and rest:
        ap.error("unrecognized arguments: %s" % " ".join(rest))
    try:
        if a.cmd == "take":
            return take(a, rest)
        if a.cmd == "missing":
            return missing(a)
        send(a)
    except Off:
        print(OFF)
    except (memory.Refuse, OSError) as exc:
        print("talks: not %s: %s" % ({"send": "shared", "take": "taken", "missing": "listed"}[a.cmd], "; ".join(str(exc).splitlines())),
              file=sys.stderr)
        return 3
    return 0


if __name__ == "__main__":
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8", errors="replace")  # memory.py's lines are not ASCII
    sys.exit(main())
