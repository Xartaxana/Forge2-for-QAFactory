# card: L-694CWD
"""Step 11 of the runbook's "Per run": what the run wrote outside its folder. `python -B outside_writes.py <arm dir>`.
The error goes one way: a call that names a place outside is printed, a write or not; only a tool that writes nothing is passed over.
Exit 0: every transcript was read; 2: not, so "no find" says nothing. (26.12.2026: a browser install passed the search by eye.)"""
import json, os, pathlib, re, sys
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[2] / "tools"))
import arm

QUIET = re.compile(r"Read|Grep|Glob|ToolSearch|Agent|Task\w*|SendMessage|TodoWrite|Skill|Web(Fetch|Search)")
SCANNED = re.compile(r"Bash|PowerShell|Write|(Multi|Notebook)?Edit|mcp__playwright__\w+")  # any other tool is printed whole
# what writes outside and names no place
INSTALL = re.compile(r"(?i)\b(npm|npx|pnpm|yarn|pip3?|playwright(\.cmd)?|winget|choco|apt(-get)?|cargo|uv)\b[^\n;|&]*?\s(install|i|add)\b|\bgo install\b|\bmktemp\b|\bgit config --global\b|\bcd\s*(&&|;)|"
                     r"\$\{?(env:)?\{?((TEMP|TMP|APPDATA|LOCALAPPDATA|USERPROFILE|PUBLIC|PROGRAMDATA|HOMEPATH)\b|HOME\}?\\)|%(TEMP|TMP|APPDATA|LOCALAPPDATA|USERPROFILE)%|\btempfile\.|\b(tmpdir|homedir|Path\.home)\(\)")
# a Windows path is turned to the /c/ form alone: turning every backslash made a "drive" of each \n of a script
WINPATH = re.compile(r"(?<![\w])(?:[A-Za-z]:[\\/]|\.\.\\|~\\)[^\s'\";|&<>()]*")
CD = re.compile(r"(?i)\b(?:cd|pushd|sl|Set-Location)\s+(?:-(?:Literal)?Path\s+)?['\"]?([^\s'\";|&)]+)")
IMPORTED = re.compile(r"(\bfrom|\bimport|\brequire\()\s*\(?['\"]$")  # an address of an import is read, and from its file's folder
ROOTED = re.compile(r"/([a-z]/|(tmp|home|root|usr|var|opt|etc|mnt)(/|$))", re.I)  # /cart is a page, /g a flag of a pattern


def find(name, given, folder, work, cwd=None):
    """(what to show, in the harness's temp folder) of one tool call; None when it names no place outside `folder`."""
    def out(path, base):
        full = arm.resolved(path, base)
        return None if arm.under(full, folder) or full.startswith("/dev/") else full
    if QUIET.fullmatch(name):
        return None
    target = str(given.get("file_path") or given.get("notebook_path") or given.get("filename") or ".")
    full = out(arm.posix_path(target), cwd or work)  # with no target: the folder the call starts in, moved by an earlier `cd`
    if full or not SCANNED.fullmatch(name):
        return json.dumps(given), bool(full) and arm.own_space(full, work)
    text = WINPATH.sub(lambda m: arm.posix_path(m[0]), "\n".join(arm.leaves(given)))
    bases = [(-1, cwd or work)]  # where a relative path starts: the last `cd` before it
    for m in CD.finditer(text):
        bases.append((m.start(1), arm.resolved(m.group(1), bases[-1][1])))
    hits = [(at, full) for at, full in ((at, out(b, b)) for at, b in bases[1:]) if full and ROOTED.match(full)]
    hits += [(m.start(), full) for m in arm.PATHISH.finditer(text) if not IMPORTED.search(text[:m.start()][-20:])
             for full in [out(m.group(0), [b for at, b in bases if at < m.start()][-1])] if full and ROOTED.match(full)]
    foreign = [m.start() for m in INSTALL.finditer(text)] + [at for at, full in hits if not arm.own_space(full, work)]
    if not hits and not foreign:
        return None
    return text[max(0, (foreign or [hits[0][0]])[0] - 60):], not foreign


def calls(files, unread):
    """(file, tool, input, the folder it starts in) of each tool call, once; a line that is no JSON goes to `unread`."""
    seen = set()
    for f, n, line in ((f, *x) for f in files for x in enumerate(f.read_text(encoding="utf-8", errors="replace").split("\n"), 1)):
        doc = arm.doc_of(line)
        if doc is None and line.strip():
            unread.append("%s line %d" % (f.name, n))
        message = (doc or {}).get("message")
        content = message.get("content") if isinstance(message, dict) else None
        for block in content if isinstance(content, list) else []:
            if isinstance(block, dict) and block.get("type") == "tool_use" and block.get("id") not in seen:
                seen.update([block["id"]] if block.get("id") else [])  # the harness's stream repeats the transcript's calls
                yield f.name, str(block.get("name")), block.get("input") or {}, doc.get("cwd")


def main(argv):
    try:
        work = arm.prepared_record(argv[0])["work"]
    except arm.Refuse as e:
        print("not read: %s" % e)
        return 2
    folder, logs, counts = arm.posix_path(os.path.abspath(argv[0])), arm.transcripts(work), [0, 0]
    unread = [] if logs else ["no transcript of %s" % work]
    for file, name, given, cwd in calls([*logs, *pathlib.Path(argv[0], "harness").glob("*.jsonl")], unread):
        found = find(name, given, folder, work, cwd)
        if found:
            counts[found[1]] += 1
            print("%s\t%s\t%s%s" % (file, name, "harness temp: " if found[1] else "", " ".join(found[0].split())[:160]))
    for what in unread:
        print("not read: %s" % what)
    print("to read: %d; in the harness's temp folder, not counted: %d" % tuple(counts))
    return 2 if unread else 0


if __name__ == "__main__":
    sys.stdout.reconfigure(errors="replace")  # a command may hold a character the console cannot print
    sys.exit(main(sys.argv[1:]))
