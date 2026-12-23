# card: L-97
"""The contents of past conversations and one word search over them and the registries (forge/specs/20261223-memory-find-spec.md):
standard library only, no database, no model, no network (owner's word W-713VHO). A tool of the Lead and the Architect on this
machine (W-290); no dispatch depends on it.

memory.py [--root D] [--memory D] refresh
memory.py contents [--since YYYY-MM-DD]
memory.py find --ru "<term>; <term>" --en "<term>; <term>" [--since D] [--limit N]     (`none`: the explicit pass for a language)

Every command refreshes first. Writes only <memory>/text/ (the texts are private, W-265: never inside a git work tree).
Exit: 0 done (a miss too), 2 refused (flags, folder).
"""
import argparse
import collections
import datetime
import glob
import json
import lzma
import os
import re
import sys
import time

TOOLS = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(TOOLS))
sys.path[:0] = [TOOLS, os.path.join(os.path.dirname(TOOLS), "hooks")]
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


class Refuse(Exception):
    pass


def lp(path):
    """A Windows path that may pass 260 characters (the archive's do)."""
    path = os.path.abspath(path)
    return "\\\\?\\" + path if os.name == "nt" and not path.startswith("\\\\") else path


def memory_dir(flag, main):
    got = flag or os.environ.get("FORGE_MEMORY") or os.path.join(os.path.dirname(main), "memory-archive")
    if not os.path.isdir(got):
        raise Refuse("memory folder %s is absent: name it by --memory D, env FORGE_MEMORY, or make memory-archive beside the main checkout" % got)
    here = os.path.realpath(os.path.join(got, "text"))
    while os.path.dirname(here) != here:
        here = os.path.dirname(here)
        if os.path.exists(os.path.join(here, ".git")):
            raise Refuse("memory folder %s lies inside the git work tree %s: the texts are private, move it out" % (got, here))
    return os.path.abspath(got)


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


def live_sources(home):
    found = [("claude", p) for p in glob.glob(os.path.join(home, ".claude", "projects", "*", "*.jsonl"))]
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
    return sorted(out, key=lambda s: s["size"])  # of two sources of one session the larger writes the text last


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


def inside(cwd, parent):
    """R2: the cwd is `parent`, or lies in a git repository that stands directly in it."""
    cwd, parent = (os.path.normcase(os.path.normpath(p)) for p in (cwd, parent))
    if cwd == parent:
        return True
    if not cwd.startswith(os.path.join(parent, "")):
        return False
    return os.path.exists(os.path.join(parent, cwd[len(os.path.join(parent, "")):].split(os.sep)[0], ".git"))


def why_out(head, parent):
    cwd, entry, sid, sub = head
    if sub:
        return "subagent"
    if not isinstance(cwd, str) or not cwd:
        return "no cwd"
    if entry == "sdk-cli":
        return "sdk-cli"
    if not isinstance(sid, str) or not re.fullmatch(r"[A-Za-z0-9_-]+", sid):
        return "bad session id"
    return None if inside(cwd, parent) else "outside"


def spoken(content):
    """The text of a message's content without tool calls, tool output and whole host blocks."""
    parts = [content] if isinstance(content, str) else [
        p.get("text") for p in (content if isinstance(content, list) else [])
        if isinstance(p, dict) and p.get("type") in ("text", "input_text", "output_text")]
    return "\n".join(t for t in parts if isinstance(t, str) and t.strip() and not HOST_TEXT.fullmatch(t))


def message(row, host):
    """(role, text, queued) of one row, or None. A message she types while the agent works stands only in a `queued_command`
    attachment (measured 23.12: 61 of 85 such prompts have no user row), so it is read there."""
    if row.get("isMeta") or row.get("isCompactSummary") or row.get("isSidechain"):
        return None
    queued = False
    if host == "codex":
        msg = obj(row.get("payload"))
    elif row.get("type") in ("user", "assistant"):
        msg = obj(row.get("message"))
    else:
        att = obj(row.get("attachment"))
        queued = att.get("type") == "queued_command" and obj(att.get("origin")).get("kind") == "human" and not att.get("isMeta")
        msg = {"role": "user", "content": att.get("prompt")} if queued else {}
    if msg.get("role") not in ("user", "assistant"):
        return None
    text = spoken(msg.get("content")).replace("\r\n", "\n").replace("\r", "\n")
    return (msg["role"], text, queued) if text.strip() else None


def convert(source):
    """(text file body, the conversation's facts) of one transcript; the body is empty when no message is left (E2)."""
    blocks, ids, dates, title, first = [], collections.Counter(), [], None, None
    pending = {True: collections.Counter(), False: collections.Counter()}  # one typed message seen both ways is one block
    for n, row in rows(source):
        if row.get("type") == "custom-title" and isinstance(row.get("customTitle"), str):
            title = row["customTitle"]
        got = message(row, source["host"])
        if got is None:
            continue
        role, text, queued = got
        if role == "user":
            key = text.strip()
            if pending[not queued][key]:
                pending[not queued][key] -= 1
                continue
            pending[queued][key] += 1
            first = first or key.split("\n")[0]
        stamp = STAMP.match(str(row.get("timestamp")))
        stamp = stamp.group(0) if stamp else "0000-00-00T00:00"
        dates.append(stamp[:10])
        ids.update(RECORD_ID.findall(text))
        body = "\n".join(" " + x if BLOCK.fullmatch(x) else x for x in text.split("\n"))  # a quoted header opens no block
        blocks.append("### %d %s %s\n%s\n\n" % (n, stamp, role, body))
    if not blocks:
        return "", {}
    return "".join(blocks), {"title": " ".join((title or first or "").split())[:80], "n": len(blocks), "first": min(dates),
                             "last": max(dates), "ids": [i for i, _ in ids.most_common()]}


def write_atomic(path, text):
    tmp = "%s.%d.tmp" % (path, os.getpid())
    with open(lp(tmp), "w", encoding="utf-8", errors="replace", newline="\n") as fh:
        fh.write(text)
    for wait in (0.05, 0.2, 1, None):  # Windows refuses a replace while a parallel run reads the file
        try:
            return os.replace(lp(tmp), lp(path))
        except PermissionError:
            if wait is None:
                raise
            time.sleep(wait)


def read_state(path):
    try:
        with open(path, encoding="utf-8") as fh:
            got = json.load(fh)["sources"]
        if all(isinstance(e, dict) and {"size", "mtime", "sid", "out"} <= set(e)
               and (e["out"] or {"title", "n", "first", "last", "ids", "host"} <= set(e)) for e in got.values()):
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


def one(source, parent, memory):
    """The state entry of one source; its text is written when the conversation is in (R2) and holds a message."""
    head = head_of(source)
    sid, out = head[2], why_out(head, parent)
    body, facts = ("", {}) if out else convert(source)
    if body:
        write_atomic(text_path(memory, sid), body)
    return dict(facts, size=source["size"], mtime=source["mtime"], sid=sid, host=source["host"], out=out or (None if body else "empty"))


def conversations(state):
    """{session id: entry}: one per session, the largest source when two hold it (a session resumed from another folder)."""
    got = {}
    for e in sorted((e for e in state.values() if not e["out"]), key=lambda e: e["size"]):
        got[e["sid"]] = e
    return got


def refresh(memory, parent):
    """(conversations, counts of this run) after R3: only a changed source is read, a gone source's text is kept."""
    os.makedirs(os.path.join(memory, "text"), exist_ok=True)
    path = os.path.join(memory, "text", "state.json")
    state = read_state(path)
    home = os.path.expanduser("~")
    live = live_sources(home)
    read = 0
    for source in live + archived_sources(memory, live):
        if fresh(state.get(source["key"]), source, memory):
            continue
        name = os.path.basename(source["path"])[:-3 if source["archived"] else None]  # `.xz` off; a codex name is no session id
        if source["archived"] and any(not e["out"] and os.path.basename(k) == name for k, e in state.items()):
            continue  # the text of the gone live file is at least as long as the archive's copy
        try:
            state[source["key"]] = one(source, parent, memory)
            read += 1
        except BAD_FILE as exc:
            print("memory: not read: %s: %s" % (source["path"], exc), file=sys.stderr)
    convs = conversations(state)
    if read or not os.path.exists(path):
        write_atomic(path, json.dumps({"sources": state}, ensure_ascii=False))
        write_atomic(os.path.join(memory, "text", "contents.md"), "".join(x + "\n" for x in table(convs, None)))
    return convs, dict(collections.Counter(e["out"] for e in state.values() if e["out"]), read=read)


def short(sid, every):
    """E8: the first 8 characters, longer where two sessions share them."""
    n = 8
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


def terms_of(flags):
    """[(term, [pattern])] of one language's flags, or [] (E3: blanks and `;` are no term)."""
    out = []
    for term in ";".join(flags or []).split(";"):
        found = [word_re(fold(q or w), bool(q)) for q, w in re.findall(r'"([^"]*)"|(\S+)', term) if q or w]
        if found:
            out.append((term.strip(), found))
    return out


def all_terms(ru, en):
    """R6, W-715VHO: both languages, or `none` said for one."""
    passed = {name for name, flags in (("--ru", ru), ("--en", en)) if [f.strip().lower() for f in flags or []] == ["none"]}
    got = {name: [] if name in passed else terms_of(flags) for name, flags in (("--ru", ru), ("--en", en))}
    missing = [name for name in got if not got[name] and name not in passed]
    if missing or len(passed) == 2:
        raise Refuse("both languages are required: missing %s (`none` is the explicit pass for one of them)" % " and ".join(missing or sorted(passed)))
    return list(dict(got["--ru"] + got["--en"]).items())


def matched(terms, folded):
    """{term: position of its first word} for the terms whose every word is in the unit."""
    out = {}
    for name, patterns in terms:
        hits = [p.search(folded) for p in patterns]
        if all(hits):
            out[name] = min(h.start() for h in hits)
    return out


def around(text, pos, width):
    start = max(0, pos - width // 3)
    return " ".join(text[start:start + width].split())


def registries(root):
    """(records with their superseding id, the `not judged` lines) of owner-words.yaml and worklist.yaml (E6)."""
    found, broken = [], []
    for name, read in (("owner-words.yaml", words.read_registry), ("worklist.yaml", worklist.read_store)):
        try:
            data, err = read(root)
            records = (data.get("records", []) if isinstance(data, dict) else data) or []
            newer = {r["supersedes"]: r.get("id") for r in records if isinstance(r.get("supersedes"), str)}
            found += [(r, newer.get(r.get("id"))) for r in records]
        except Exception as exc:  # a registry of a wrong shape is said, the search goes on
            data, err = None, "%s: %r" % (name, exc)
        if err:
            broken.append("not judged: %s" % err)
    return found, broken


def record_hits(root, terms, since):
    found, broken = registries(root)
    hits = []
    for rec, newer in found:
        text = "\n".join(t for _, t in sorted(words.judged_texts(rec), key=lambda kv: kv[0] not in ("words", "text")))
        date = str(rec.get("date") or rec.get("created") or "")[:10]
        got = matched(terms, fold(text))
        if got and not (since and date < since):
            hits.append((newer, got, date, rec, text))
    hits.sort(key=lambda h: h[2], reverse=True)
    hits.sort(key=lambda h: (h[0] is not None, -len(h[1])))  # live ones first
    return hits, broken


def file_of(rec, memory, convs):
    for token in SESSION_TOKEN.findall(str(rec.get("carrier") or rec.get("source") or "")):
        for sid in sorted(convs, key=lambda s: s != token):
            if sid.startswith(token):
                return text_path(memory, sid).replace("\\", "/")
    return "conversation not on this machine"


def record_line(hit, memory, convs):
    newer, got, date, rec, text = hit
    return "%s | %s | %s | %s%s | %s" % (rec.get("id"), date, rec.get("state") or rec.get("kind"), around(text, min(got.values()), 160),
                                         " | replaced by %s" % newer if newer else "", file_of(rec, memory, convs))


def blocks_of(path):
    """(header line number, date, role, body) of a text file; lines as Read counts them."""
    with open(lp(path), encoding="utf-8", newline="\n") as fh:
        lines = fh.read().split("\n")
    starts = [(i, m) for i, m in ((i, BLOCK.fullmatch(x)) for i, x in enumerate(lines)) if m]
    for (i, m), (j, _) in zip(starts, starts[1:] + [(len(lines), None)]):
        yield i + 1, m.group(2)[:10], m.group(3), "\n".join(lines[i + 1:j])


def talk_hits(memory, convs, terms, since):
    """[(terms matched, matching messages, session, best messages)], ranked (R7)."""
    out = []
    for sid, entry in convs.items():
        if since and entry["last"] < since:
            continue
        found = []
        try:
            for line, date, role, body in blocks_of(text_path(memory, sid)):
                got = matched(terms, fold(body)) if not (since and date < since) else {}
                if got:
                    pos = min(got.values())
                    found.append((set(got), date, line + 1 + body.count("\n", 0, pos), role, around(body, pos, 120)))
        except (OSError, ValueError) as exc:
            print("memory: not read: %s: %s" % (text_path(memory, sid), exc), file=sys.stderr)
        if found:
            found.sort(key=lambda f: (len(f[0]), f[1]), reverse=True)
            out.append((set().union(*(f[0] for f in found)), len(found), sid, found[:2]))
    out.sort(key=lambda h: (len(h[0]), h[1], convs[h[2]]["last"]), reverse=True)
    return out


def talk_lines(hit, memory, convs, terms):
    got, _, sid, best = hit
    e, path = convs[sid], text_path(memory, sid).replace("\\", "/")
    head = "%s..%s | %s | %s | %d messages, terms: %s" % (e["first"], e["last"], short(sid, convs), e["title"], e["n"],
                                                          "; ".join(t for t, _ in terms if t in got))
    return [head] + ["  %s:%d %s %s: %s" % (path, line, date, role, text) for _, date, line, role, text in best]


def find(a, memory, convs):
    terms = a.terms
    records, broken = record_hits(a.root, terms, a.since)
    talks = talk_hits(memory, convs, terms, a.since)
    caps = (a.limit, a.limit) if a.limit else LIMITS
    print("\n".join(["== records"] + broken + [record_line(h, memory, convs) for h in records[:caps[0]]]))
    print("\n".join(["== conversations"] + [x for h in talks[:caps[1]] for x in talk_lines(h, memory, convs, terms)]))
    hit = set().union(*(h[1] for h in records), *(h[0] for h in talks))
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
        memory = memory_dir(a.memory, main_root)
        convs, counts = refresh(memory, os.path.dirname(os.path.abspath(main_root)))
    except Refuse as exc:
        print("refused: %s" % exc)
        return 2
    if a.cmd == "find":
        find(a, memory, convs)
    elif a.cmd == "contents":
        print("\n".join(table(convs, a.since)) or "no conversations")
    else:
        print("%d conversations; sources read now: %d; left out: %s" % (
            len(convs), counts.pop("read"), ", ".join("%s %d" % kv for kv in sorted(counts.items())) or "none"))
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
    sys.exit(main())
