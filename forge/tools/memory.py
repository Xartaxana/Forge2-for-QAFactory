# card: L-97
"""The contents of past conversations and one word search over them and the registries (forge/specs/20261223-memory-find-spec.md):
standard library only, no database, no model, no network. A tool of the Lead and the Architect on this
machine; no dispatch depends on it.

memory.py [--root D] [--memory D] refresh
memory.py contents [--since YYYY-MM-DD]
memory.py find --ru "<term>; <term>" --en "<term>; <term>" [--since D] [--limit N]     (`none`: the explicit pass for a language)

Every command refreshes first. Writes only <memory>/text/ (the texts are private: never inside a git work tree).
Outside the forge's home (key forge_home false) `find` with no archive at the default path searches the registries only.
Exit: 0 done (a miss too), 2 refused (flags, folder).
"""
import argparse
import collections
import contextlib
import datetime
import glob
import json
import lzma
import math
import os
import re
import sys
import time

TOOLS = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(TOOLS))
sys.path[:0] = [TOOLS, os.path.join(os.path.dirname(TOOLS), "hooks")]
import band  # config_base: the one place of the host's folder (AR-13)
import journal  # take_lock: the one OS lock
import project  # the one reader of the project data file
import words  # the one reader of the owner-words registry
import worklist  # the one reader of the work list
from hio import io as HIO  # the one rule for the main checkout

# R4: what the host puts in a user message is not her words and repeats old text
HOST_TAGS = "system-reminder|task-notification|local-command-stdout|local-command-caveat|environment_context|user_instructions"
HOST_TEXT = re.compile(r"\s*(?:<(%s)>(?:(?!<\1>).)*</\1>\s*)+" % HOST_TAGS, re.S)
BLOCK = re.compile(r"### (\d+) (\S{16}) (user|assistant)")
RECORD_ID = re.compile(r"(?<![\w-])[WDL]-[1-9]\d*(?:[A-Z]{3})?(?![\w-])")
SESSION_TOKEN = re.compile(r"(?<![0-9a-f-])[0-9a-f]{8}(?:-[0-9a-f]{4}){0,3}(?:-[0-9a-f]{12})?(?![0-9a-f])")
STAMP = re.compile(r"\d{4}-\d\d-\d\dT\d\d:\d\d")
BAD_FILE = (OSError, EOFError, ValueError, RecursionError, lzma.LZMAError)
SKIPPED = '{"type":"api-request'  # most of the bytes, never a message: left unparsed
NOTHING = "nothing found: try other words; a miss is not a proof that it was never discussed"
IDS_SHOWN, LIMITS = 12, (12, 10)
FORM = 3  # the text form (R4): a state of another number has every source read again
FORM_LINE = "form %d\n" % FORM  # a text's first line: an old form stays known when the state is broken or its source moves
LOCK_WAIT = 5  # seconds a run waits for another run's refresh before it searches what is there
NEAR = 200  # R6: how far apart the words of one term may stand
AGENTS = "# AGENTS.md instructions"  # R5: the host's first block of a Codex rollout, never a title
WORD_START = re.compile(r"(?<!\S)\S")
QUOTES = str.maketrans("«»“”„", '"' * 5)
# R6: the one-word service fields of a record; a search for `open` must not match every open card by its state
SERVICE = {"kind", "state", "scope", "scope_by", "decided_by", "priority", "stage", "feature", "milestones", "release",
           "for", "by", "since", "created", "date"}


class Refuse(Exception):
    pass


def lp(path):
    """A Windows path that may pass 260 characters (the archive's do)."""
    path = os.path.abspath(path)
    return "\\\\?\\" + path if os.name == "nt" and not path.startswith("\\\\") else path


def default_dir(main):
    return os.path.join(os.path.dirname(main), "memory-archive")


def memory_dir(flag, main):
    got = flag or os.environ.get("FORGE_MEMORY") or default_dir(main)
    if not os.path.isdir(got):
        raise Refuse("memory folder %s is absent: name it by --memory D, env FORGE_MEMORY, or make memory-archive beside the main checkout" % got)
    here = os.path.realpath(os.path.join(got, "text"))
    while os.path.dirname(here) != here:
        here = os.path.dirname(here)
        if os.path.exists(os.path.join(here, ".git")):
            raise Refuse("memory folder %s lies inside the git work tree %s: the texts are private, move it out" % (got, here))
    return os.path.abspath(got)


def kept_nowhere(a, main):
    """The default archive's path when `find` may answer without it: nothing names a folder, nothing stands at that path
    and this is not the forge's home (L-705ZSB: a new project has no archive); else None, and the data file is not opened."""
    path = default_dir(main)
    if a.cmd != "find" or a.memory or os.environ.get("FORGE_MEMORY") or os.path.lexists(path):
        return None
    try:
        home = project.read(a.root, ("forge_home",), out=lambda line: print(line, file=sys.stderr))["forge_home"]
    except project.Broken as exc:
        raise Refuse(str(exc))
    return None if home else path


def rows(source):
    """(line number, object) of every readable JSON line; a cut or broken line is skipped (E1, R3)."""
    opener = lzma.open if source["archived"] else open
    with opener(lp(source["path"]), "rt", encoding="utf-8", errors="replace", newline="\n") as fh:
        for n, line in enumerate(fh, 1):
            if line.startswith(SKIPPED):
                continue
            try:
                row = json.loads(line)
            except ValueError:
                continue
            if isinstance(row, dict):
                yield n, row


def obj(value):
    return value if isinstance(value, dict) else {}


def live_sources():
    home = os.path.expanduser("~")
    found = [("claude", p) for p in glob.glob(os.path.join(band.config_base(), "projects", "*", "*.jsonl"))]
    for store in ("sessions", "archived_sessions"):
        found += [("codex", p) for p in glob.glob(os.path.join(home, ".codex", store, "**", "rollout-*.jsonl"), recursive=True)]
    out = []
    for host, path in found:
        try:
            st = os.stat(lp(path))
        except OSError as exc:
            print("memory: not read: %s: %s" % (path, exc), file=sys.stderr)
            continue
        out.append({"key": path, "path": path, "host": host, "archived": False, "size": st.st_size, "mtime": st.st_mtime})
    return out


def manifest(memory):
    """{(store, rel): row} of the archive's manifest, the last row of a key; an unreadable line is left out."""
    out = {}
    try:
        with open(os.path.join(memory, "manifest.jsonl"), encoding="utf-8", errors="replace") as fh:
            for line in fh:
                try:
                    row = json.loads(line)
                    out[str(row["store"]), str(row["rel"])] = (row["size"], row["mtime"])
                except (ValueError, KeyError, TypeError):
                    continue
    except FileNotFoundError:
        pass
    except OSError as exc:
        print("memory: not read: manifest.jsonl: %s" % exc, file=sys.stderr)
    return out


def archived_sources(memory, live):
    """R2: the archive serves only a main transcript the live stores no longer have."""
    have = {os.path.basename(s["path"]) for s in live}
    out = []
    for (store, rel), (size, mtime) in manifest(memory).items():
        parts = rel.split("/")
        claude = store == "claude-projects" and len(parts) == 2 and rel.endswith(".jsonl")
        codex = store.startswith("codex-") and parts[-1].startswith("rollout-") and rel.endswith(".jsonl")
        if (claude or codex) and parts[-1] not in have:
            out.append({"key": "archive:%s/%s" % (store, rel), "path": os.path.join(memory, store, *parts) + ".xz",
                        "host": "claude" if claude else "codex", "archived": True, "size": size, "mtime": mtime})
    return out


def head_of(source):
    """(cwd, entrypoint, session id, subagent) from the first lines: Claude's first row with a cwd, Codex's first line."""
    sid = os.path.basename(source["path"]).split(".jsonl")[0]
    for n, row in rows(source):
        if source["host"] == "codex":
            meta = obj(row.get("payload")) if n == 1 else {}
            src = meta.get("source")
            return meta.get("cwd"), None, meta.get("id") or sid, isinstance(src, dict) and "subagent" in src
        if isinstance(row.get("cwd"), str):
            return row["cwd"], row.get("entrypoint"), sid, False
    return None, None, sid, False


def inside(cwd, parent, had):
    """R2: the cwd is `parent`, or lies in a git repository that stands directly in it. A session that already has a text
    (`had`) is not turned out when that folder or its `.git` is gone from the disk."""
    cwd, parent = (os.path.normcase(os.path.normpath(p)) for p in (cwd, parent))
    if cwd == parent:
        return True
    if not cwd.startswith(os.path.join(parent, "")):
        return False
    top = os.path.join(parent, cwd[len(os.path.join(parent, "")):].split(os.sep)[0])
    return had or os.path.exists(os.path.join(top, ".git"))


def why_out(head, parent, memory):
    cwd, entry, sid, sub = head
    if sub:
        return "subagent"
    if not isinstance(cwd, str) or not cwd:
        return "no cwd"
    if entry == "sdk-cli":
        return "sdk-cli"
    if not isinstance(sid, str) or not re.fullmatch(r"[A-Za-z0-9_-]+", sid):
        return "bad session id"
    return None if inside(cwd, parent, os.path.exists(lp(text_path(memory, sid)))) else "outside"


def spoken(content, host):
    """The text of a message's content without tool calls, tool output and whole host blocks."""
    parts = [content] if isinstance(content, str) else [
        p.get("text") for p in (content if isinstance(content, list) else [])
        if isinstance(p, dict) and p.get("type") in ("text", "input_text", "output_text")]
    return "\n".join(t for t in parts if isinstance(t, str) and t.strip() and not HOST_TEXT.fullmatch(t)
                     and not (host == "codex" and t.startswith(AGENTS)))


def answered(row):
    """R4: her answers on a question card are her words; the host keeps them in the tool result."""
    got = obj(row.get("toolUseResult"))
    if isinstance(got.get("questions"), list) and isinstance(got.get("answers"), dict):
        return "\n".join("%s -> %s" % kv for kv in got["answers"].items())
    return ""


def carrier(row, host):
    """The message dict of one row. A message she types while the agent works stands only in a `queued_command`
    attachment (measured 23.12: 61 of 85 such prompts have no user row), so it is read there."""
    if host == "codex":
        return obj(row.get("payload"))
    if row.get("type") in ("user", "assistant"):
        card = answered(row) if row["type"] == "user" else ""
        return {"role": "user", "content": card} if card else obj(row.get("message"))
    att = obj(row.get("attachment"))
    queued = att.get("type") == "queued_command" and obj(att.get("origin")).get("kind") == "human" and not att.get("isMeta")
    return {"role": "user", "content": att.get("prompt")} if queued else {}


def message(row, host):
    """(role, text) of one row, or None."""
    if row.get("isMeta") or row.get("isCompactSummary") or row.get("isSidechain"):
        return None
    msg = carrier(row, host)
    if msg.get("role") not in ("user", "assistant"):
        return None
    text = spoken(msg.get("content"), host).replace("\r\n", "\n").replace("\r", "\n")
    return (msg["role"], text) if text.strip() else None


def facts_of(messages, title=None):
    """{title, n, first, last, ids} of a conversation's (stamp, role, text) messages; {} for none."""
    if not messages:
        return {}
    if not title:
        hers = (text.strip() for _, role, text in messages if role == "user")
        title = next((text.split("\n")[0] for text in hers if not text.startswith(AGENTS)), "")
    dates = [stamp[:10] for stamp, _, _ in messages]
    ids = collections.Counter(i for _, _, text in messages for i in RECORD_ID.findall(text))
    return {"title": " ".join(title.split())[:80], "n": len(messages), "first": min(dates), "last": max(dates),
            "ids": [i for i, _ in ids.most_common()]}


def convert(source):
    """(text file body, the conversation's facts) of one transcript; the body is empty when no message is left (E2)."""
    blocks, said, title = [], [], None
    for n, row in rows(source):
        if row.get("type") == "custom-title" and isinstance(row.get("customTitle"), str):
            title = row["customTitle"]
        got = message(row, source["host"])
        if got is None:
            continue
        role, text = got
        stamp = STAMP.match(str(row.get("timestamp")))
        stamp = stamp.group(0) if stamp else "0000-00-00T00:00"
        said.append((stamp, role, text))
        body = "\n".join(" " + x if BLOCK.fullmatch(x) else x for x in text.split("\n"))  # a quoted header opens no block
        blocks.append("### %d %s %s\n%s\n\n" % (n, stamp, role, body))
    facts = facts_of(said, title)
    return "".join(blocks), dict(facts, named=title is not None) if facts else {}


def write_atomic(path, text):
    """True when written. A file another program holds ends no run: the temp file goes, one line says so."""
    tmp = "%s.%d.tmp" % (path, os.getpid())
    try:
        with open(lp(tmp), "w", encoding="utf-8", errors="replace", newline="\n") as fh:
            fh.write(text)
        for wait in (0.05, 0.2, 1, None):  # Windows refuses a replace while a parallel run reads the file
            try:
                os.replace(lp(tmp), lp(path))
                return True
            except PermissionError:
                if wait is None:
                    raise
                time.sleep(wait)
    except OSError as exc:
        print("memory: not written: %s: %s" % (path, exc), file=sys.stderr)
        with contextlib.suppress(OSError):
            os.remove(lp(tmp))
    return False


def read_state(path):
    try:
        with open(path, encoding="utf-8") as fh:
            data = json.load(fh)
        got = data["sources"]
        if all(isinstance(e, dict) and {"size", "mtime", "sid", "out"} <= set(e)
               and (e["out"] or {"title", "n", "first", "last", "ids", "host"} <= set(e)) for e in got.values()):
            if data.get("form") != FORM:
                for e in got.values():
                    e["mtime"] = None  # stale: read again; a gone source keeps its entry and its text
            return got
    except FileNotFoundError:
        return {}
    except (OSError, ValueError, KeyError, TypeError, AttributeError):
        pass
    print("memory: %s is broken: full rebuild" % path, file=sys.stderr)
    return {}


def text_path(memory, sid):
    return os.path.join(memory, "text", sid + ".txt")


def fresh(entry, source, memory):
    return (entry is not None and (entry["size"], entry["mtime"]) == (source["size"], source["mtime"])
            and (bool(entry["out"]) or os.path.exists(lp(text_path(memory, entry["sid"])))))


def kept(path):
    """The text file's content, "" when there is none, None (said on stderr) when it cannot be read."""
    try:
        with open(lp(path), encoding="utf-8", errors="replace", newline="\n") as fh:
            return fh.read()
    except FileNotFoundError:
        return ""
    except OSError as exc:
        print("memory: not read: %s: %s" % (path, exc), file=sys.stderr)
        return None


def head_entry(source, parent, memory):
    """The state entry of one source before its text is made: whose it is and why it is left out, if it is."""
    head = head_of(source)
    return {"size": source["size"], "mtime": source["mtime"], "sid": head[2], "host": source["host"],
            "out": why_out(head, parent, memory)}


def largest_readable(mine, state):
    """(body, facts) of the first of `mine` that holds a message; ("", {}) when none does, None when none converts. A source
    that does not convert is forgotten."""
    empty = None
    for source in mine:
        try:
            made = convert(source)
            if made[0]:
                return made
            empty = made
        except BAD_FILE as exc:
            print("memory: not read: %s: %s" % (source["path"], exc), file=sys.stderr)
            del state[source["key"]]
    return empty


def keeps_old(old, new):
    """E7: a longer old text of this form is kept: transcripts only grow, so a shorter one comes from a lesser source."""
    return old.startswith(FORM_LINE) and len(old) > len(new)


def known_title(keys, state, facts):
    """A kept text's name: a sound entry's, else the source's custom one; never the first words of the lesser source."""
    return next((state[k]["title"] for k in sorted(keys) if state.get(k, {}).get("title")), facts.get("named") and facts["title"])


def note_facts(mine, state, facts):
    for s in mine:
        if s["key"] in state:
            state[s["key"]].update(facts, out=None if facts else "empty")


def remake(memory, sid, sources, state):
    """R3: one session's text made anew from its largest readable source."""
    keys = {k for k, e in state.items() if e["sid"] == sid and not e["out"]}
    mine = sorted((s for s in sources if s["key"] in keys), key=lambda s: s["size"], reverse=True)
    made = largest_readable(mine, state)
    if made is None:
        return
    body, facts = made
    gone = keys - {s["key"] for s in sources}
    new, old = FORM_LINE + body if body else "", kept(text_path(memory, sid))
    if old is not None and keeps_old(old, new):
        new, facts = "", facts_of([b[1:] for b in blocks_in(old)], known_title(keys, state, facts)) or facts
    if old is None or new and not write_atomic(text_path(memory, sid), new):
        for s in mine:
            state.pop(s["key"], None)  # held by another program: read again next run
        return
    if new:
        for key in gone:
            del state[key]  # the text is no longer the one their facts were read from
    note_facts(mine, state, facts)


def orphans(memory, state):
    """E7: {key: entry} of the texts no state entry names (a gone source after a broken state), read from the text itself,
    and read again when such a text's size or time changed. The host is not in the text, so it is not guessed."""
    known, got = {e["sid"] for e in state.values() if not e["out"]}, {}  # a source left out made no text: the file is another's
    for name in os.listdir(os.path.join(memory, "text")):
        sid, ext = os.path.splitext(name)
        made = state.get("text:" + sid)
        if ext != ".txt" or sid in known and made is None:
            continue
        try:
            st = os.stat(lp(text_path(memory, sid)))
            if made and (made["size"], made["mtime"]) == (st.st_size, st.st_mtime):
                continue
            facts = facts_of([b[1:] for b in blocks_in(kept(text_path(memory, sid)) or "")])
        except (OSError, ValueError) as exc:
            print("memory: not read: %s: %s" % (text_path(memory, sid), exc), file=sys.stderr)
            continue
        if facts:
            got["text:" + sid] = dict(facts, size=st.st_size, mtime=st.st_mtime, sid=sid, host="?", out=None)
    return got


def foreign(memory, state):
    """Whether the entries made from texts changed: a new or changed text is read, the entry of a text that is gone goes."""
    gone = [k for k, e in state.items() if k.startswith("text:") and not os.path.lexists(lp(text_path(memory, e["sid"])))]
    for key in gone:
        del state[key]
    found = orphans(memory, state)
    state.update(found)
    return bool(gone or found)


def conversations(state):
    """{session id: entry}: one per session; of two sources the one read in this form, then the larger (a session resumed
    from another folder)."""
    got = {}
    for e in sorted((e for e in state.values() if not e["out"]), key=lambda e: (e["mtime"] is not None, e["size"])):
        got[e["sid"]] = e
    return got


def update(memory, parent, path):
    """(state, sources read) after R3: only a changed source is read, a gone source's text is kept."""
    state = read_state(path)
    live = live_sources()
    sources = live + archived_sources(memory, live)
    read, changed = 0, set()
    for source in sources:
        if fresh(state.get(source["key"]), source, memory):
            continue
        try:
            entry = state[source["key"]] = head_entry(source, parent, memory)
        except BAD_FILE as exc:
            print("memory: not read: %s: %s" % (source["path"], exc), file=sys.stderr)
            continue
        read += 1
        if not entry["out"]:
            changed.add(entry["sid"])
    for sid in sorted(changed):
        remake(memory, sid, sources, state)
    if foreign(memory, state) or read or not os.path.exists(path):
        write_atomic(path, json.dumps({"form": FORM, "sources": state}, ensure_ascii=False))
        write_atomic(os.path.join(memory, "text", "contents.md"), "".join(x + "\n" for x in table(conversations(state), None)))
    return state, read


def refresh(memory, parent):
    """(conversations, counts of this run). One run refreshes at a time: two writing one text lose the newer messages."""
    os.makedirs(os.path.join(memory, "text"), exist_ok=True)
    path = os.path.join(memory, "text", "state.json")
    try:
        lock = journal.take_lock(os.path.join(memory, "text", "refresh.lock"), LOCK_WAIT)
    except OSError as exc:
        print("memory: the lock does not open: %s" % exc, file=sys.stderr)
        lock = None
    if lock is None:
        print("memory: not refreshed (another run is at it, or the lock is held): searched what is there", file=sys.stderr)
        state, read = read_state(path), 0
        foreign(memory, state)
    else:
        try:
            state, read = update(memory, parent, path)
        finally:
            journal.release_lock(lock)
    return conversations(state), dict(collections.Counter(e["out"] for e in state.values() if e["out"]), read=read)


def short(sid, every):
    """E8: the first 8 characters, longer where two sessions share them; a prefix up to `_` is the same in every id: not counted."""
    n = 8 + sid.find("_") + 1
    while n < len(sid) and any(o != sid and o.startswith(sid[:n]) for o in every):
        n += 1
    return sid[:n]


def table(convs, since):
    """R5: one line per conversation, newest first."""
    out = []
    for sid, e in sorted(convs.items(), key=lambda kv: (kv[1]["last"], kv[1]["first"], kv[0]), reverse=True):
        if since and e["last"] < since:
            continue
        ids = ", ".join(e["ids"][:IDS_SHOWN]) + (" +%d" % (len(e["ids"]) - IDS_SHOWN) if len(e["ids"]) > IDS_SHOWN else "")
        out.append("%s..%s | %s | %s | %s | %d | %s" % (e["first"], e["last"], short(sid, convs), e["host"],
                                                        e["title"].replace("|", "/"), e["n"], ids))
    return out


def fold(text):
    return text.casefold().replace("ё", "е")


def word_re(word, quoted):
    """R6: from the start of a word; 6 letters or more lose the last 2 (a crude stem); quoted or with a digit: whole."""
    whole = quoted or any(c.isdigit() for c in word)
    if not whole and sum(c.isalpha() for c in word) >= 6 and word[-2:].isalpha():
        word = word[:-2]
    lead = r"(?<!\w)" if re.match(r"\w", word) else ""
    tail = r"(?!\w)" if whole and re.search(r"\w$", word) else ""
    return re.compile(lead + re.escape(word) + tail)


def trimmed(word):
    """R6: the sentence marks and unpaired brackets at a word's ends are not the word; `C++` and `(x)` stay (E4)."""
    got = word
    while True:
        cut = got.strip(".,:!?")
        if cut.count("(") > cut.count(")"):
            cut = cut.removeprefix("(")
        elif cut.count(")") > cut.count("("):
            cut = cut.removesuffix(")")
        if cut == got:
            return got if any(c.isalnum() for c in got) else word
        got = cut


def terms_of(flags):
    """[(term, [pattern])] of one language's flags, or [] (E3: blanks and `;` are no term)."""
    out = []
    for term in ";".join(flags or []).split(";"):
        parts = re.findall(r'"([^"]*)"|([^\s"]+)', term.translate(QUOTES))
        found = [word_re(fold(q or trimmed(w)), bool(q)) for q, w in parts if q or w]
        if found:
            out.append((term.strip(), found))
    return out


def all_terms(ru, en):
    """R6: both languages, or `none` said for one."""
    passed = {name for name, flags in (("--ru", ru), ("--en", en)) if [f.strip().lower() for f in flags or []] == ["none"]}
    got = {name: [] if name in passed else terms_of(flags) for name, flags in (("--ru", ru), ("--en", en))}
    missing = [name for name in got if not got[name] and name not in passed]
    if missing or len(passed) == 2:
        raise Refuse("both languages are required: missing %s (`none` is the explicit pass for one of them)" % " and ".join(missing or sorted(passed)))
    return list(dict(got["--ru"] + got["--en"]).items())


def tightest(line, patterns):
    """(start, end) of the shortest stretch of a folded line that holds every word, or None."""
    last, best = {}, None
    for start, end, i in sorted((m.start(), m.end(), i) for i, p in enumerate(patterns) for m in p.finditer(line)):
        last[i] = (start, end)
        if len(last) == len(patterns):
            got = min(s for s, _ in last.values()), max(e for _, e in last.values())
            if best is None or got[1] - got[0] < best[1] - best[0]:
                best = got
    return best


def matched(terms, text):
    """{term: position in the text of its tightest window} for the terms whose words stand within one line and NEAR (R6)."""
    whole, out = fold(text), {}
    possible = [(name, patterns) for name, patterns in terms if all(p.search(whole) for p in patterns)]
    if not possible:
        return out
    lines, at = [], 0
    for line in text.split("\n"):
        lines.append((at, fold(line)))
        at += len(line) + 1
    for name, patterns in possible:
        found = [(got[1] - got[0], at + got[0]) for at, line in lines for got in [tightest(line, patterns)]
                 if got and (len(patterns) == 1 or got[1] - got[0] <= NEAR)]
        if found:
            out[name] = min(found)[1]
    return out


def rarity(units, total):
    """R7: {term: idf} over `total` units; `units` holds the terms of each matching one."""
    held = collections.Counter(t for terms in units for t in terms)
    return {t: math.log(1 + total / n) for t, n in held.items()}


def around(text, got, idf, width):
    """R7: (position, excerpt) around the window of the rarest matched term, begun at a word's start."""
    pos = got[max(got, key=idf.get)]
    start = WORD_START.search(text, max(0, pos - width // 3), pos + 1)
    start = start.start() if start else pos
    return pos, " ".join(text[start:start + width].split())


def registries(root):
    """(records with their superseding id, the `not judged` lines) of owner-words.yaml, forge-words.yaml and worklist.yaml (E6)."""
    found, broken = [], []
    for name, read in (("owner-words.yaml", words.read_registry), ("worklist.yaml", worklist.read_store)):
        try:
            data, err = read(root)
            records = (data.get("records", []) if isinstance(data, dict) else data) or []
            newer = words.superseded(records)
            found += [(r, newer.get(r.get("id"))) for r in records]
        except Exception as exc:  # a registry of a wrong shape is said, the search goes on
            data, err = None, "%s: %r" % (name, exc)
        if err:
            broken.append("not judged: %s" % err)
    return found, broken


def record_text(rec):
    """R6: what a record says, its words or text first, then the notes of its history."""
    said = sorted((kv for kv in words.judged_texts(rec) if kv[0] not in SERVICE), key=lambda kv: kv[0] not in ("words", "text"))
    history = rec.get("history")
    notes = [obj(h).get("note") for h in (history if isinstance(history, list) else [])]
    return "\n".join([t for _, t in said] + [n for n in notes if isinstance(n, str)])


def record_hits(root, terms, since):
    """([(superseding id, terms matched, date, record, text)], ranked, the idf of the terms, `not judged` lines)."""
    found, broken = registries(root)
    hits, total = [], 0
    for rec, newer in found:
        text = record_text(rec)
        date = str(rec.get("date") or rec.get("created") or "")[:10]
        if since and date < since:
            continue
        total += 1
        got = matched(terms, text)
        if got:
            hits.append((newer, got, date, rec, text))
    idf = rarity([h[1] for h in hits], total)
    hits.sort(key=lambda h: h[2], reverse=True)
    hits.sort(key=lambda h: (h[0] is not None, -math.fsum(idf[t] for t in h[1])))  # live ones first
    return hits, idf, broken


def file_of(rec, memory, convs):
    for token in SESSION_TOKEN.findall(str(rec.get("carrier") or rec.get("source") or "")):
        for sid in sorted(convs, key=lambda s: s != token):
            if sid.startswith(token):
                return text_path(memory, sid).replace("\\", "/")
    return "conversation not on this machine"


def record_line(hit, idf, memory, convs):
    newer, got, date, rec, text = hit
    return "%s | %s | %s | %s%s | %s" % (rec.get("id"), date, rec.get("state") or rec.get("kind"), around(text, got, idf, 160)[1],
                                         " | replaced by %s" % newer if newer else "", file_of(rec, memory, convs))


def blocks_in(text):
    """(header line number, stamp, role, body) of a text file's content; lines as Read counts them."""
    lines = text.split("\n")
    starts = [(i, m) for i, m in ((i, BLOCK.fullmatch(x)) for i, x in enumerate(lines)) if m]
    for (i, m), (j, _) in zip(starts, starts[1:] + [(len(lines), None)]):
        yield i + 1, m.group(2), m.group(3), "\n".join(lines[i + 1:j]).rstrip("\n")


def talk_hits(memory, convs, terms, since):
    """[(score, session, terms matched, best messages)] ranked, and the idf of the terms (R7)."""
    talks, total = {}, 0
    for sid, entry in convs.items():
        if since and entry["last"] < since:
            continue
        total += 1
        try:
            found = [(got, stamp, role, line, body) for line, stamp, role, body in blocks_in(kept(text_path(memory, sid)) or "")
                     if not (since and stamp[:10] < since) for got in [matched(terms, body)] if got]
        except (OSError, ValueError) as exc:
            print("memory: not read: %s: %s" % (text_path(memory, sid), exc), file=sys.stderr)
            continue
        if found:
            talks[sid] = found
    idf = rarity([set().union(*(f[0] for f in found)) for found in talks.values()], total)
    out = []
    for sid, found in talks.items():
        messages = collections.Counter(t for f in found for t in f[0])
        score = math.fsum(idf[t] * (1 + math.log(n)) for t, n in messages.items())
        found.sort(key=lambda f: (math.fsum(idf[t] for t in f[0]), f[2] == "user", f[1], f[3]), reverse=True)
        out.append((score, sid, set(messages), found[:2]))
    out.sort(key=lambda h: (h[0], convs[h[1]]["last"], h[1]), reverse=True)
    return out, idf


def talk_lines(hit, idf, memory, convs, terms):
    _, sid, got, best = hit
    e, path = convs[sid], text_path(memory, sid).replace("\\", "/")
    head = ["%s..%s | %s | %s | %d messages, terms: %s" % (e["first"], e["last"], short(sid, convs), e["title"], e["n"],
                                                          "; ".join(t for t, _ in terms if t in got))]
    for found, stamp, role, line, body in best:
        pos, shown = around(body, found, idf, 120)
        head.append("  %s:%d %s %s: %s" % (path, line + 1 + body.count("\n", 0, pos), stamp[:10], role, shown))
    return head


def find(a, memory, convs, absent=None):
    terms = a.terms
    records, record_idf, broken = record_hits(a.root, terms, a.since)
    talks, talk_idf = talk_hits(memory, convs, terms, a.since)
    caps = (a.limit, a.limit) if a.limit else LIMITS
    print("\n".join(["== records"] + broken + [record_line(h, record_idf, memory, convs) for h in records[:caps[0]]]))
    said = ["no conversations kept: %s is absent" % absent] if absent else []
    print("\n".join(["== conversations"] + said + [x for h in talks[:caps[1]] for x in talk_lines(h, talk_idf, memory, convs, terms)]))
    hit = set().union(*(h[1] for h in records), *(h[2] for h in talks))
    miss = [t for t, _ in terms if t not in hit]
    if miss:
        print("== nothing found for: " + "; ".join(miss))
    left = [max(0, len(got) - cap) for got, cap in zip((records, talks), caps)]
    if any(left):
        print("cut: %d records, %d conversations (--limit N)" % tuple(left))
    if not records and not talks:
        print(NOTHING)


def day(text):
    if not re.fullmatch(r"\d{4}-\d\d-\d\d", text):
        raise argparse.ArgumentTypeError("%r: the form is YYYY-MM-DD" % text)
    try:
        return datetime.date.fromisoformat(text).isoformat()
    except ValueError:
        raise argparse.ArgumentTypeError("%r is no date: the form is YYYY-MM-DD" % text) from None


def positive(text):
    if not text.isdigit() or int(text) < 1:
        raise argparse.ArgumentTypeError("%r: a whole number from 1" % text)
    return int(text)


def arguments(argv):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    p.add_argument("--memory")
    common = argparse.ArgumentParser(add_help=False)  # the two flags are taken after the command too
    common.add_argument("--root", default=argparse.SUPPRESS)
    common.add_argument("--memory", default=argparse.SUPPRESS)
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("refresh", parents=[common])
    sub.add_parser("contents", parents=[common]).add_argument("--since", type=day)
    f = sub.add_parser("find", parents=[common])
    f.add_argument("--ru", action="append")
    f.add_argument("--en", action="append")
    f.add_argument("--since", type=day)
    f.add_argument("--limit", type=positive)
    return p.parse_args(argv)


def main(argv=None):
    a = arguments(argv)
    try:
        if a.cmd == "find":
            a.terms = all_terms(a.ru, a.en)
        main_root, why = HIO.main_checkout(a.root)
        if main_root is None:
            raise Refuse("main checkout of %s not found: %s" % (a.root, why))
        absent = kept_nowhere(a, main_root)
        if absent:
            memory, convs = absent, {}
        else:
            memory = memory_dir(a.memory, main_root)
            convs, counts = refresh(memory, os.path.dirname(os.path.abspath(main_root)))
    except Refuse as exc:
        print("refused: %s" % exc)
        return 2
    if a.cmd == "find":
        find(a, memory, convs, absent)
    elif a.cmd == "contents":
        print("\n".join(table(convs, a.since)) or "no conversations")
    else:
        print("%d conversations; sources read now: %d; left out: %s" % (
            len(convs), counts.pop("read"), ", ".join("%s %d" % kv for kv in sorted(counts.items())) or "none"))
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    sys.exit(main())
