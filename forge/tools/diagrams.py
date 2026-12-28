#!/usr/bin/env python3
# card: L-719ZSB
"""The Mermaid diagrams of Markdown pages, rendered by mermaid in a browser already on the machine. Diagram text is data.

diagrams.py check <page or folder>... [--browser P] [--library F]  -- every ```mermaid block, in one browser start
diagrams.py draw <page or folder>... --out D [...]  -- the same, and <page name>-<n>.png in D for each drawn diagram
diagrams.py fetch  -- the one pinned library file into <git common dir>/forge/, kept only when its sha256 is the pinned one
Exit: 0 all drawn (or no diagram), 1 a diagram is broken, 2 cannot judge (nothing was judged).
Nothing is loaded from an address: a label's picture stays empty, a node that is such a picture makes the diagram broken.
"""
import argparse
import base64
import hashlib
import html
import json
import os
import re
import shutil
import sys
import tempfile
import urllib.request
from pathlib import Path

import child
import journal
import product_docs
import ratchets

VERSION = "11.17.2"
SHA256 = "581ed7d74bd9048d0e3a91363927d72ef22942d7722546b27f7cc29e35390eb8"
URL = "https://cdn.jsdelivr.net/npm/mermaid@%s/dist/mermaid.min.js" % VERSION
CAP_S = 120
# what may stand before a fence on its line: quote marks and list markers
HELD = re.compile(r"(?:\s*(?:>|(?:[-*+]|\d+[.)])(?=\s)))*")
MERMAID = re.compile(r"\s*\{?\.?mermaid\b", re.I)
NAMES = ("msedge", "microsoft-edge", "google-chrome", "chrome", "chromium", "chromium-browser")
WINDOWS = ("Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe", "Chromium/Application/chrome.exe")
MAC = tuple("/Applications/%s.app/Contents/MacOS/%s" % (n, n) for n in ("Microsoft Edge", "Google Chrome", "Chromium"))
# the resolver rule is what keeps the run off the network; it holds for addresses written as numbers too
FLAGS = ("--headless=new", "--disable-gpu", "--no-first-run", "--no-default-browser-check", "--disable-extensions",
         "--disable-background-networking", "--disable-component-update", "--disable-sync",
         "--host-resolver-rules=MAP * ~NOTFOUND", "--virtual-time-budget=60000", "--dump-dom")
PAGE = """<!doctype html><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy"
 content="default-src 'none'; script-src file:; style-src 'unsafe-inline'; img-src data:; font-src data:">
<body><script src="mermaid.js"></script><script src="data.js"></script><script src="run.js"></script>
"""
# mermaid draws its refusal of a long text, and the text `error`, as a picture and reports success: both are refused here
SCRIPT = """(async function () {
  mermaid.initialize({startOnLoad: false, securityLevel: "strict", suppressErrorRendering: true});
  const limit = mermaid.mermaidAPI.getConfig().maxTextSize;
  async function picture(svg) {
    const holder = document.createElement("div");
    holder.innerHTML = svg;
    const root = holder.querySelector("svg"), box = root.viewBox.baseVal;
    // a canvas past 65535 a side or 2^28 in all comes out empty: a larger diagram is drawn smaller
    const wide = Math.ceil(box.width), high = Math.ceil(box.height);
    const scale = Math.min(1, 65535 / wide, 65535 / high, 16384 / Math.sqrt(wide * high));
    const image = new Image(), canvas = document.createElement("canvas");
    canvas.width = Math.floor(wide * scale);
    canvas.height = Math.floor(high * scale);
    root.setAttribute("width", canvas.width);
    root.setAttribute("height", canvas.height);
    image.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(new XMLSerializer().serializeToString(root));
    await image.decode();
    const pen = canvas.getContext("2d");
    pen.fillStyle = "white";
    pen.fillRect(0, 0, canvas.width, canvas.height);
    pen.drawImage(image, 0, 0);
    return canvas.toDataURL("image/png");
  }
  const found = [];
  for (const text of IN.texts) {
    let made;
    try {
      if (text.length > limit) throw new Error("Maximum text size in diagram exceeded (" + limit + ")");
      made = await mermaid.render("d" + found.length, text);
      if (made.diagramType === "error") throw new Error("mermaid draws its own error picture for this text");
    } catch (e) {
      found.push({ok: false, error: String((e && (e.message || e.str)) || e)});
      continue;
    }
    found.push({ok: true, png: IN.draw ? await picture(made.svg).catch(() => "") : ""});
  }
  const out = document.createElement("pre");
  out.id = "out";
  out.textContent = JSON.stringify(found);
  document.body.replaceChildren(out);
})();
"""


def pages_of(names):
    """The named files, and every .md under a named folder."""
    def refuse(exc):
        raise exc

    pages = []
    for name in names:
        if not os.path.isdir(name):
            pages.append(name)
            continue
        for folder, inner, files in os.walk(name, onerror=refuse):
            inner.sort()
            pages += [os.path.join(folder, f) for f in sorted(files) if f.lower().endswith(".md")]
    return list(dict.fromkeys(pages))


def fence_of(line):
    """(its marks, the quote marks before it, its column after them, whether it holds a diagram); None: no fence opens here."""
    lead = HELD.match(line).end()
    opening = product_docs.FENCE.match(line, lead)
    return opening and (opening.group(1), line.count(">", 0, lead), opening.start(1) - line.rfind(">", 0, lead) - 1,
                        bool(MERMAID.match(line, opening.end())))


def blocks_of(page):
    """[(line of the fence, its text)] of the page's mermaid fences, in a list or a quote too."""
    found, fence, start, body = [], None, 0, []
    for at, line in enumerate(ratchets.text_file(os.getcwd(), page).split("\n"), 1):
        line = line.rstrip("\r")
        if fence:
            mark, quotes, indent, mermaid = fence
            held = re.match(r"(?:\s*>){%d}" % quotes, line)  # None: the quote ended, and its fence with it
            rest = line[held.end():] if held else ""
            inner, gap = fence_of(rest), len(rest) - len(rest.lstrip())
            if inner and inner[3] and (inner[0].startswith(mark) or gap < indent):  # left of the fence: its list has ended
                raise ratchets.Refuse("%s:%d: a diagram opens inside the fence of line %d" % (page, at, start))
            if held and not (set(rest.strip()) == {mark[0]} and len(rest.strip()) >= len(mark)):
                body.append(rest[min(indent, gap):])
                continue
            if mermaid:
                found.append((start, "\n".join(body)))
            fence = None
            if held:
                continue
        fence, start, body = fence_of(line), at, []
    if fence:
        raise ratchets.Refuse("%s:%d: a fence opened and never closed" % (page, start))
    return found


def place():
    out, why = journal.git_text(os.getcwd(), ["rev-parse", "--path-format=absolute", "--git-common-dir"])
    if out is None:
        raise ratchets.Refuse("git names no repository here (%s): name the library with --library" % why)
    folder = out.strip()
    if os.name != "nt":  # git names it in UTF-8, an ASCII locale opens the same bytes escaped
        folder = os.fsdecode(folder.encode("utf-8"))
    if not os.path.isdir(folder):  # git_text marks a byte that is not UTF-8, and fetch would make the folder so named
        raise ratchets.Refuse("git names the folder %s and it is not there: name the library with --library" % folder)
    return os.path.join(folder, "forge", "mermaid-%s.min.js" % VERSION)


def pinned(data, where):
    if hashlib.sha256(data).hexdigest() != SHA256:
        raise ratchets.Refuse("%s is not mermaid %s: its sha256 is not the pinned one" % (where, VERSION))
    return data


def library(named):
    path = named or place()
    try:
        return pinned(Path(path).read_bytes(), path)
    except (OSError, ratchets.Refuse) as exc:
        raise ratchets.Refuse("no library (%s): run `diagrams.py fetch`, or name a copy with --library" % exc)


def put(path, data):
    """The file in place whole or not at all; a link standing at the name is replaced, not written through."""
    handle, part = tempfile.mkstemp(dir=os.path.dirname(path) or ".")
    try:
        with os.fdopen(handle, "wb") as out:
            out.write(data)
        os.chmod(part, 0o644)
        os.replace(part, path)
    finally:
        if os.path.exists(part):
            os.remove(part)


def fetch(url, dest):
    with urllib.request.urlopen(url, timeout=60) as got:
        data = pinned(got.read(), url)
    os.makedirs(os.path.dirname(dest), exist_ok=True)
    put(dest, data)


def browser_of(named):
    if named:
        return named
    bases = [os.environ.get(k) for k in ("PROGRAMFILES(X86)", "PROGRAMFILES", "LOCALAPPDATA")]
    places = [os.path.join(base, tail) for tail in WINDOWS for base in bases if base] + list(MAC)
    for found in [p for p in places if os.path.isfile(p)] + [shutil.which(n) for n in NAMES]:
        if found:
            return found
    raise ratchets.Refuse("no Edge, Chrome or Chromium found: name one with --browser")


def judge(texts, browser, source, draw):
    """One browser start over all the texts, in a folder and profile of the run's own: the page's answer."""
    work = Path(tempfile.mkdtemp(prefix="forge-diagrams-"))
    try:
        (work / "mermaid.js").write_bytes(source)
        (work / "data.js").write_text("window.IN = %s;" % json.dumps({"texts": texts, "draw": draw}), encoding="ascii")
        (work / "run.js").write_text(SCRIPT, encoding="ascii")
        (work / "page.html").write_text(PAGE, encoding="ascii")
        argv = [browser, *FLAGS, "--user-data-dir=%s" % (work / "profile"), (work / "page.html").as_uri()]
        code, out, capped = child.run_child(argv, dict(os.environ), "", CAP_S)
    finally:
        shutil.rmtree(work, ignore_errors=True)
    if code is None:
        raise ratchets.Refuse("the browser %s could not start" % browser)
    rows = answer(out, len(texts))
    if rows is None or code != 0 and not capped:  # Edge can answer in 2 s and take a minute to leave: its answer counts
        raise ratchets.Refuse("the browser ran past %s s and was ended" % CAP_S if capped else
                              "the browser ended with code %s" % code if code else
                              "the browser gave no answer for the %d diagrams" % len(texts))
    return rows


def answer(out, count):
    """The page's rows, one for each text, or None."""
    found = re.search(r'<pre id="out">(.*?)</pre>', out.decode("utf-8", "replace"), re.S)
    try:
        rows = json.loads(html.unescape(found.group(1))) if found else None
    except ValueError:
        return None
    sound = isinstance(rows, list) and len(rows) == count and all(
        isinstance(r, dict) and (r.get("ok") is True or isinstance(r.get("error"), str)) for r in rows)
    return rows if sound else None


def names_of(pages):
    names = ["%s-%d.png" % (Path(page).stem, n) for page, blocks in pages for n in range(1, len(blocks) + 1)]
    if len({n.casefold() for n in names}) != len(names):
        raise ratchets.Refuse("two of the pages share a file name, so their pictures would share one: draw them apart")
    return names


def save(folder, names, rows):
    """Every picture is read before the first is written."""
    pictures = [(name, base64.b64decode(str(row.get("png")).partition(",")[2]))
                for name, row in zip(names, rows) if row.get("ok") is True]
    empty = [name for name, data in pictures if not data.startswith(b"\x89PNG")]
    if empty:
        raise ratchets.Refuse("the browser made no picture for %s" % ", ".join(empty))
    os.makedirs(folder, exist_ok=True)
    for name, data in pictures:
        put(os.path.join(folder, name), data)


def shown(text):
    return "".join(c if c.isprintable() else " " for c in text)


def report(pages, rows):
    left, broken = iter(rows), 0
    for page, blocks in pages:
        bad = [(line, row["error"]) for (line, _), row in zip(blocks, left) if row.get("ok") is not True]
        tail = ", %d broken" % len(bad) if bad else ", all drawn" if blocks else ""
        print("%s: %d diagram%s%s" % (page, len(blocks), "" if len(blocks) == 1 else "s", tail))
        for line, error in bad:
            print("%s:%d: %s" % (page, line, shown(" / ".join(error.splitlines()))))
        broken += len(bad)
    return 1 if broken else 0


def run(a):
    if a.command == "fetch":
        dest = place()
        print("fetching %s to %s" % (URL, dest), flush=True)
        fetch(URL, dest)
        print("done, its sha256 is the pinned one")
        return 0
    pages = [(page, blocks_of(page)) for page in pages_of(a.paths)]
    texts = [text for _, blocks in pages for _, text in blocks]
    if not texts:
        print("no diagram in what was named (%d pages)" % len(pages))
        return 0
    draw = a.command == "draw"
    names = names_of(pages) if draw else []
    rows = judge(texts, browser_of(a.browser), library(a.library), draw)
    if draw:
        save(a.out, names, rows)
    return report(pages, rows)


def main(argv=None):
    top = argparse.ArgumentParser(prog="diagrams.py")
    commands = top.add_subparsers(dest="command", required=True)
    commands.add_parser("fetch")
    for name in ("check", "draw"):
        one = commands.add_parser(name)
        one.add_argument("paths", nargs="+")
        one.add_argument("--browser")
        one.add_argument("--library")
        if name == "draw":
            one.add_argument("--out", required=True)
    a = top.parse_args(argv)
    for stream in (sys.stdout, sys.stderr):
        stream.reconfigure(encoding="utf-8", errors="replace" if os.name == "nt" else "surrogateescape")  # a name's own bytes
    try:
        return run(a)
    except Exception as exc:  # exit 1 says a diagram is broken, so no other failure may leave by it
        print("diagrams: cannot judge: %s" % exc, file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
