# card: L-694CWD
"""Step 11 of the runbook's "Per run": what the run wrote outside its folder. `python -B outside_writes.py <arm dir>`.
The error goes one way: a doubtful find is printed. Exit 0: every transcript was read; 2: not, so "no find" says nothing.
(26.12.2026: a browser install outside the folder passed the operator's search by eye.)"""
import json, os, pathlib, re, sys
sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[2] / "tools"))
import arm

QUIET = re.compile(r"Read|Grep|Glob|ToolSearch|Agent|Task\w*|SendMessage|TodoWrite|Skill|Web(Fetch|Search)|mcp__playwright__browser_\w+")
NOWHERE = re.compile(r"(?i)(\d?>>?|-o|--output)\s*(/dev/null\b|\$null\b|nul\b)|\d?>&\d")
INSTALL = re.compile(r"(?i)\b(npm|npx|pnpm|yarn|pip3?|playwright(\.cmd)?|winget|choco|apt(-get)?)\b[^\n;|&]*?\s(install|i|add)\b|\bgo install\b|\bmktemp\b")
WRITES = re.compile(r"(?i)(?<![-=<])>|\b(mkdir|touch|tee|cp|mv|rm|ln|unzip|tar|wget|Copy-Item|Move-Item|Remove-Item|New-Item|Out-File|(Set|Add)-Content|"
                    r"Expand-Archive|sed\s+-i|git\s+(clone|init|worktree\s+add)|urlretrieve|writeFile\w*|appendFile\w*|mkdirSync|write_(text|bytes))\b|"
                    r"\bcurl\b[^\n;|&]*\s(-\w*[oO]\b|--output|--remote-name)|-OutFile\b|open\([^)]*['\"][wax]b?['\"]|\bpath\s*:")
VARIABLE = re.compile(r"(?i)\$(env:)?\{?(TEMP|TMP|APPDATA|LOCALAPPDATA|USERPROFILE)\b|%(TEMP|TMP|APPDATA|LOCALAPPDATA|USERPROFILE)%|\btempfile\.|\btmpdir\(\)")
# a Windows path is turned to the /c/ form alone: turning every backslash made a "drive" of each \n of a script
WINPATH = re.compile(r"(?<![\w])(?:[A-Za-z]:[\\/]|\.\.\\|~\\)[^\s'\";|&<>()]*")
CD = re.compile(r"\bcd\s+['\"]?([^\s'\";|&)]+)")
IMPORTED = re.compile(r"(\bfrom|\bimport|\brequire\()\s*\(?['\"]$")  # an address of an import is read, and from its file's folder
ROOTED = re.compile(r"/([a-z]/|(tmp|home|root|usr|var|opt|etc)(/|$))", re.I)  # /cart is a page, /g a flag of a pattern


def find(name, given, folder, work):
    """(what to show, in the harness's temp folder) of one tool call; None when it shows no write outside `folder`."""
    def out(path, base=work):
        full = arm.resolved(arm.posix_path(path), base)
        return None if arm.under(full, folder) or full.startswith("/dev/") else full
    target = given.get("file_path") or given.get("notebook_path") or given.get("filename")
    if name in ("Write", "Edit", "MultiEdit", "NotebookEdit") or (target and name.startswith("mcp__")):
        full = out(str(target))
        return full and (str(target), arm.own_space(full, work))
    code = given.get("command") if name in ("Bash", "PowerShell") else given.get("code") if name.startswith("mcp__playwright__") else None
    if code is None:
        return None if QUIET.fullmatch(name) else (json.dumps(given), False)
    text = WINPATH.sub(lambda m: arm.posix_path(m[0]), NOWHERE.sub(" ", code))
    install = INSTALL.search(text)
    bases = [(-1, work)]  # where a relative path starts: the last `cd` before it
    for m in CD.finditer(text):
        bases.append((m.start(1), arm.resolved(m.group(1), bases[-1][1])))
    hits = [(m.start(), full) for m in arm.PATHISH.finditer(text) if not IMPORTED.search(text[:m.start()][-20:])
            for full in [out(m.group(0), [b for at, b in bases if at < m.start()][-1])] if full and ROOTED.match(full)]
    hits += [(m.start(), "") for m in VARIABLE.finditer(text)]
    if not install and not (hits and WRITES.search(text)):
        return None
    foreign = [at for at, full in hits if not arm.own_space(full, work)]
    at = install.start() if install else (foreign or [hits[0][0]])[0]
    return text[max(0, at - 60):], not install and not foreign


def main(argv):
    try:
        work = arm.prepared_record(argv[0])["work"]
    except arm.Refuse as e:
        print("not read: %s" % e)
        return 2
    folder = arm.posix_path(os.path.abspath(argv[0]))
    logs = arm.transcripts(work)
    unread, seen, counts = [] if logs else ["no transcript of %s" % work], set(), [0, 0]
    for f in [*logs, *pathlib.Path(argv[0], "harness").glob("*.jsonl")]:
        for n, line in enumerate(f.read_text(encoding="utf-8", errors="replace").split("\n"), 1):
            doc = arm.doc_of(line)
            if doc is None and line.strip():
                unread.append("%s line %d" % (f.name, n))
            message = (doc or {}).get("message")
            content = message.get("content") if isinstance(message, dict) else None
            for block in content if isinstance(content, list) else []:
                if not isinstance(block, dict) or block.get("type") != "tool_use" or block.get("id") in seen:
                    continue
                seen.update([block["id"]] if block.get("id") else [])  # the harness's stream repeats the transcript's calls
                found = find(str(block.get("name")), block.get("input") or {}, folder, work)
                if found:
                    counts[found[1]] += 1
                    shown = " ".join(found[0].split())[:160]
                    print("%s\t%s\t%s%s" % (f.name, block.get("name"), "harness temp: " if found[1] else "", shown))
    for what in unread:
        print("not read: %s" % what)
    print("to read: %d; in the harness's temp folder, not counted: %d" % tuple(counts))
    return 2 if unread else 0


if __name__ == "__main__":
    sys.stdout.reconfigure(errors="replace")  # a command may hold a character the console cannot print
    sys.exit(main(sys.argv[1:]))
