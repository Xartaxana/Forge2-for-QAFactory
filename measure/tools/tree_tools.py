# card: L-130 (C1)
"""A stdlib MCP server over stdio with three read-only tools, Read, Glob and Grep, that see one folder and nothing else.

tree_tools.py --root <folder> --log <new file>      one JSON message a line, until stdin ends
Every tools/call is logged and runs in a child of the same python, so a pathological pattern or a huge file is cut by
TOOL_CAP, or ends the child alone, instead of holding the server.
"""
import argparse
import hashlib
import json
import os
import re
import subprocess
import sys

TOOL_CAP, MAX_LINES, MAX_BYTES, MAX_FILES, MAX_ENTRIES = 30, 2000, 100_000, 1000, 250
DEVICE = re.compile(r"(con|prn|aux|nul|com\d|lpt\d|conin\$|conout\$)\s*(\..*)?", re.IGNORECASE)
WILD = {"**/": "(?:.*/)?", "**": ".*", "*": "[^/]*", "?": "[^/]"}
MODES = ["files_with_matches", "content", "count"]
TOOLS = {"Read": ("file_path", {"file_path": "string", "offset": "integer", "limit": "integer"}),
         "Glob": ("pattern", {"pattern": "string", "path": "string"}),
         "Grep": ("pattern", {"pattern": "string", "path": "string", "glob": "string", "output_mode": "string", "-i": "boolean",
                              "-n": "boolean", "-A": "integer", "-B": "integer", "-C": "integer", "head_limit": "integer"})}


class Denied(Exception):
    def __init__(self):
        super().__init__("outside the project folder")


def inside(root, real):
    top, got = os.path.normcase(root), os.path.normcase(real)
    return got == top or got.startswith(top.rstrip(os.sep) + os.sep)


def resolve(root, path):
    """The one path rule: the real file or folder `path` names under the real `root`, else Denied."""
    drive, rest = os.path.splitdrive(path)
    if (path.startswith(("\\\\", "//")) or ":" in rest
            or drive and drive.lower() != os.path.splitdrive(root)[0].lower()
            or any(DEVICE.fullmatch(part) for part in re.split(r"[\\/]", rest))):
        raise Denied()
    real = os.path.realpath(os.path.join(root, path))
    if not inside(root, real):
        raise Denied()
    if not (os.path.isfile(real) or os.path.isdir(real)):
        raise OSError("no such file or folder: %s" % path)
    return real


def lines_of(path):
    """(lines, whether bytes that are not UTF-8 were replaced)."""
    with open(path, "rb") as f:
        data = f.read()
    text = data.decode("utf-8", "replace")
    lines = [line.rstrip("\r") for line in text.split("\n")]
    return lines[:-1] if lines[-1] == "" else lines, text.encode("utf-8") != data


def clip(rows, max_rows):
    """(the leading rows within `max_rows` and MAX_BYTES of UTF-8, newlines counted; whether the only one is cut in part)."""
    out, size = [], 0
    for row in rows[:max_rows]:
        size += len(row.encode("utf-8")) + 1
        if size > MAX_BYTES:
            if not out:
                return [row.encode("utf-8")[:MAX_BYTES].decode("utf-8", "ignore")], True
            break
        out.append(row)
    return out, False


def read(root, file_path, offset=None, limit=None):
    lines, replaced = lines_of(resolve(root, file_path))
    start = max(int(offset or 1), 1) - 1
    want = min(int(limit), MAX_LINES) if limit and int(limit) > 0 else MAX_LINES
    out, clipped = clip(["%d\t%s" % pair for pair in enumerate(lines[start:start + want], start + 1)], None)
    if not out:
        out = ["(the file is empty)" if not lines else "(no line %d: the file has %d lines)" % (start + 1, len(lines))]
    elif clipped or start + len(out) < len(lines):
        out.append("(cut: lines %d-%d of %d shown%s)" % (start + 1, start + len(out), len(lines), ", the last one in part" * clipped))
    if replaced:
        out.append("(bytes that are not UTF-8 were replaced)")
    return "\n".join(out)


def glob_match(pattern, deep):
    """A test of a `/`-separated relative path; `deep`: the pattern is for the name at any depth (as ripgrep does with no `/`)."""
    out, depth = "", 0
    for token in re.findall(r"\*\*/|\*\*|\[[^\]]+\]|.", pattern, re.DOTALL):
        if token in WILD:
            out += WILD[token]
        elif len(token) > 1:
            out += "[" + re.sub(r"^!", "^", token[1:-1].replace("\\", "\\\\")) + "]"
        elif token == "{":
            out, depth = out + "(?:", depth + 1
        elif token == "}" and depth:
            out, depth = out + ")", depth - 1
        else:
            out += "|" if token == "," and depth else re.escape(token)
    rule = re.compile(out)
    return lambda rel: rule.fullmatch(rel.rsplit("/", 1)[-1] if deep else rel) is not None


def walk(root, base):
    """The files at or under `base` that really lie in the tree; no folder that is a link or a junction is entered."""
    if os.path.isfile(base):
        yield base
    for folder, dirs, names in os.walk(base):
        dirs[:] = sorted(d for d in dirs if d != ".git" and os.path.normcase(os.path.realpath(os.path.join(folder, d)))
                         == os.path.normcase(os.path.join(folder, d)))
        for name in names:
            full = os.path.join(folder, name)
            real = os.path.realpath(full)
            if inside(root, real) and os.path.isfile(real):
                yield full


def relative(root, path):
    return os.path.relpath(path, root).replace(os.sep, "/")


def capped(entries, limit):
    out, partial = clip(entries, limit or None)
    if partial or len(out) < len(entries):
        out.append("(cut: %d of %d shown, %d bytes at most)" % (len(out), len(entries), MAX_BYTES))
    return "\n".join(out) or "no matches"


def glob(root, pattern, path=None):
    base = resolve(root, path or ".")
    wanted = pattern.replace("\\", "/")
    if ".." in re.split(r"[/{},]", wanted):
        raise Denied()
    deep = "/" not in wanted
    if os.path.isabs(pattern):
        full = os.path.normpath(pattern)
        if not inside(root, full):
            raise Denied()
        base, wanted = root, relative(root, full)
    match = glob_match(wanted.removeprefix("./"), deep)
    return capped(sorted(relative(root, f) for f in walk(root, base) if match(relative(base, f))), MAX_FILES)


def hits(rule, lines, before, after):
    """(matching line numbers, line numbers to show with their context), 0-based."""
    found = [i for i, line in enumerate(lines) if rule.search(line)]
    shown = {j for i in found for j in range(max(i - before, 0), min(i + after + 1, len(lines)))}
    return found, sorted(shown)


def entries(rel, lines, found, shown, output_mode, numbered):
    """One matching file's lines of a Grep answer."""
    if output_mode != "content":
        return [rel if output_mode == "files_with_matches" else "%s:%d" % (rel, len(found))]
    marks = ((i, ":" if i in found else "-") for i in shown)
    return [rel + mark + ("%d%s" % (i + 1, mark) if numbered else "") + lines[i] for i, mark in marks]


def context(flags, head_limit):
    """(lines before, lines after) of a Grep; a negative -A, -B, -C or head_limit is refused."""
    if min(int(head_limit), *(int(flags.get(k) or 0) for k in ("-A", "-B", "-C"))) < 0:
        raise ValueError("head_limit, -A, -B and -C must be 0 or more")
    return tuple(int(flags.get(k) or flags.get("-C") or 0) for k in ("-B", "-A"))


def grep(root, pattern, path=None, output_mode="files_with_matches", head_limit=MAX_ENTRIES, **flags):
    unknown = set(flags) - set(TOOLS["Grep"][1])
    if unknown or output_mode not in MODES:
        raise ValueError("unknown argument or output_mode: %s" % (", ".join(sorted(unknown)) or output_mode))
    base = resolve(root, path or ".")
    rule = re.compile(pattern, re.IGNORECASE if flags.get("-i") else 0)
    wanted = flags.get("glob") or "**"
    named = glob_match(wanted, "/" not in wanted)
    before, after = context(flags, head_limit)
    out, lossy, unread = [], False, 0
    for full in sorted(walk(root, base), key=lambda f: relative(root, f)):
        rel = relative(root, full)
        if not named(rel):
            continue
        try:
            lines, replaced = lines_of(full)
        except OSError:
            unread += 1
            continue
        found, shown = hits(rule, lines, before, after)
        if not found:
            continue
        lossy = lossy or replaced
        out += entries(rel, lines, found, shown, output_mode, flags.get("-n", True))
    text = capped(out, int(head_limit))
    if lossy:
        text += "\n(bytes that are not UTF-8 were replaced)"
    return text + "\n(%d files could not be read)" % unread if unread else text


def run_tool(root, name, args):
    """(ok, denied, text) of one tool in this process."""
    try:
        return True, False, {"Read": read, "Glob": glob, "Grep": grep}[name](root, **args)
    except Denied as exc:
        return False, True, str(exc)
    except KeyError:
        return False, False, "unknown tool: %s" % name
    except (OSError, ValueError, TypeError, re.error, RecursionError) as exc:
        return False, False, "error: %s" % exc


def call(root, name, args, cap):
    """run_tool in a child of this python that is killed at `cap` seconds."""
    try:
        child = subprocess.run([sys.executable, "-B", os.path.abspath(__file__), "--tool"], capture_output=True, timeout=cap,
                               input=json.dumps({"root": root, "name": name, "args": args}).encode("ascii"))
        return tuple(json.loads(child.stdout))
    except subprocess.TimeoutExpired:
        return False, False, "error: the call was stopped after %s s; use a simpler pattern or a narrower path" % cap
    except (OSError, ValueError) as exc:
        return False, False, "error: the tool process failed: %s" % exc


def described(name):
    required, props = TOOLS[name]
    shapes = {k: {"type": v, "enum": MODES} if k == "output_mode" else {"type": v} for k, v in props.items()}
    return {"name": name, "description": "%s inside the project folder" % name, "annotations": {"readOnlyHint": True},
            "inputSchema": {"type": "object", "required": [required], "additionalProperties": False,
                            "properties": shapes}}


def answer(root, message, log, cap):
    """The reply to one parsed message, None for a notification."""
    if not isinstance(message, dict) or not isinstance(message.get("method"), str):
        return {"id": None, "error": {"code": -32600, "message": "invalid request"}}
    if "id" not in message:
        return None
    method, params, key = message["method"], message.get("params") or {}, message["id"]
    fixed = {"server/discover": {},  # the harness sends it first; an error there and it may drop the server
             "initialize": {"protocolVersion": "2025-06-18", "capabilities": {"tools": {}, "resources": {}},
                            "serverInfo": {"name": "files", "version": "1"}},
             "ping": {}, "resources/list": {"resources": []}, "resources/templates/list": {"resourceTemplates": []}}
    if method in fixed:
        return {"id": key, "result": fixed[method]}
    if method == "resources/read":
        return {"id": key, "error": {"code": -32002, "message": "resource not found"}}
    if method == "tools/list":
        log({"event": "listed", "tools": list(TOOLS)})
        return {"id": key, "result": {"tools": [described(name) for name in TOOLS]}}
    if method != "tools/call":
        return {"id": key, "error": {"code": -32601, "message": "method not found"}}
    if not isinstance(params, dict) or not isinstance(params.get("name"), str) or not isinstance(params.get("arguments", {}), dict):
        return {"id": key, "error": {"code": -32602, "message": "invalid params"}}
    name, args = params["name"], params.get("arguments", {})
    ok, denied, text = call(root, name, args, cap)
    log({"event": "call", "tool": name, "input": args, "ok": ok, "denied": denied})
    return {"id": key, "result": {"content": [{"type": "text", "text": text}], "isError": not ok}}


def main(argv):
    if argv == ["--tool"]:
        json.dump(run_tool(**json.load(sys.stdin.buffer)), sys.stdout)
        return 0
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--root", required=True)
    parser.add_argument("--log", required=True)
    args = parser.parse_args(argv)
    root = os.path.realpath(args.root)
    if not os.path.isdir(root):
        parser.error("--root is not a folder")
    try:
        out = open(args.log, "x", encoding="ascii")
    except OSError as exc:
        parser.error("the log must be a new file: %s" % exc)

    def log(event):
        out.write(json.dumps(event) + "\n")
        out.flush()

    with out, open(__file__, "rb") as own:
        log({"event": "start", "root": root, "sha": hashlib.sha256(own.read()).hexdigest()})
        for line in sys.stdin.buffer:
            if not line.strip():
                continue
            try:
                reply = answer(root, json.loads(line), log, TOOL_CAP)
            except (ValueError, RecursionError):
                reply = {"id": None, "error": {"code": -32700, "message": "parse error"}}
            if reply is not None:
                sys.stdout.write(json.dumps({"jsonrpc": "2.0", **reply}) + "\n")
                sys.stdout.flush()
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
