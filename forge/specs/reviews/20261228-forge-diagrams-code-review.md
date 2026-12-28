# Review of forge/tools/diagrams.py (t-11423ZSB, card L-719ZSB)

Reviewed: `a202b7c95..d9fad0a41` of C:/QAFactory/forge2-wt/t-11420ZSB. All runs were in clones, Windows 11, Edge, library 11.17.2 with the pinned digest.

forge/tools/diagrams.py: blocker -- two ordinary ways of writing a page give exit 0 over a broken diagram that was never judged (F1, F2)
forge/tools/child.py: fit -- moved as it stood; codex_arm.py keeps the name `run_child` its tests patch
forge/tests/test_diagrams.py: fit_with_fixes -- the text limit has no row (a mutant survived)

failure_class: capability (the dispatch asked "never a green line"; the reader breaks it)

The patch at the end fixes F1 to F8. With it the verdict would be fit; accepting it is the Lead's.

## Findings

**F1, blocks. A fence of another language on a list marker's line hides the next diagram.** diagrams.py `blocks_of`. Input:

~~~
- ```bash
  run
  ```

```mermaid
flowchart TD
 A -->
```
~~~

Output: `no diagram in what was named (1 pages)`, exit 0. The `- ```bash` line is not seen as a fence, so its closing line opens one, and the diagram is read as that fence's content. `UNREAD` looks only for the word mermaid. Fix: list markers and quote marks before a fence are read.

**F2, blocks. ` ```Mermaid ` is passed over.** Same function: the word is compared by case, though `UNREAD` ignores case. A broken diagram under it gives `no diagram`, exit 0; so does ` ```{mermaid} `. Whether GitHub draws these: not established. Fix: one pattern, any case.

**F3, fix before merge. A forgotten closing fence hides a diagram.** ` ```text `, no closing, then a whole broken ` ```mermaid ` block: exit 0, no diagram. A page shows such a diagram as code, so it is a page defect. Fix: a mermaid fence that opens inside a fence it cannot be an example of (same mark, as long or longer) is refused with both line numbers.

**F4, fix before merge. mermaid's own error picture passes as drawn.** The text `error` gives `all drawn`, exit 0; the picture is the bomb with "Syntax error in text". Fix: `render` returns `diagramType`; `error` is broken.

**F5, fix before merge. One wide diagram costs every picture.** `draw` with 400 participants (80050 px), a 490-node `LR` chain (152011 px), a 490-node fan or 1500 messages: `the browser made no picture`, exit 2, nothing written, while `check` calls them drawn. A side of 65535 px is the canvas limit. Fix: such a diagram is drawn smaller; 400 participants now give a 65535 x 177 PNG.

**F6, fix before merge. An answer already given can be thrown away.** Edge printed the page at 1.1 and 1.5 s and left only at 46.8 and 57.9 s; one run took 75.1 s. The same command took 2 s at other times. The cause is not found: a shorter time budget did not help (31.7 s), and the flags tried in one round each prove nothing. At 120 s the tool says "cannot judge" with the answer in hand. Fix: a whole answer counts when the cap ended the browser. The wait itself stays; ending the browser at the answer needs a reader thread in child.py, which I did not add because of size.

**F7, fix before merge. Way out of `fetch`.** Wrong bytes answer "run `diagrams.py fetch`", the command that just failed; a 404 or no network names neither the address nor the place. Fix: `fetch` prints both before it starts, and the advice stands only where the library is read.

**F8, fix before merge, sibling (axis 1).** product_docs.py `FENCE` has the F1 defect: after `- ```sh` a generated block is not found and the page is red with "a fence opened and never closed". It fails loudly, never green. One pattern fixes both readers. The file is outside the builder's diff: the Lead widens the round or drops that hunk; the F1 fix in diagrams.py does not need it.

## Edges

1. No browser, no library, wrong bytes: fit_with_fixes -- exit 2, nothing judged, the way out is named; F7 for `fetch`.
2. Broken among good, each kind, own refusal: fit_with_fixes -- F4. 35 blocks in one start and 14 more kinds: broken ones named with their line, a good one after them drawn. `zenuml` is not in this library file and is broken. `info` has no size, so `draw` refuses it by name (exit 2); left so, it shows only a version number.
3. Fences: blocker -- F1, F2, F3. Indents, lists, `~~~`, CRLF, a longer fence round an example: right. A diagram in an HTML comment is judged; kept, since the `-->` of an arrow ends the comment anyway. A four-space block is judged too: it cannot be told from a list's content without reading lists whole. A page with a BOM is refused by the repo's one reader.
4. Text as data: fit -- 16 hostile texts (script, iframe, object, meta, link, video, `click`, `themeCSS` with `@import`, `fontFamily`, `securityLevel: loose`, `secure: []`, addresses as a name and as a number): 0 requests reached my server, the control request did. A label's picture stays empty and the diagram counts as drawn; a node that is a picture by address is broken. Both now stand in the docstring.
5. Hangs, dies, another run: fit_with_fixes -- F6. An endless page was ended at 6.7 s; the main process of our own browser killed in the middle gave "ended with code 1". After both, 0 of our processes and no folder. This answers the builder's open point on the children, on Windows. Ending the tool itself from outside left an 11 MB folder; nothing in the tool can prevent that.
6. `draw`: fit_with_fixes -- F5. Two pages of one name: refused before the browser starts, nothing written.
7. `fetch`: fit_with_fixes -- F7. 404, cut body, wrong bytes, refused connection, unknown host: exit 2, no file, an old one kept. Redirect, old bytes replaced, proxy from the environment: right. The real address was not tried.
8. Release and other systems: fit by reading -- child.py, journal.py, product_docs.py and ratchets.py are in no optional part of forge-build.json. Linux: root needs a no-sandbox flag, so Chrome is expected to end with a code and give exit 2; a snap Chromium may not see /tmp and would give "no answer". Neither is ever green. Not run.
9. Length: fit -- see below.

## The builder's choices

- A quote or list fence stops the whole run: no longer needed, the patch reads them. What still refuses is a fence with no end; it names page and line and is a page defect, so I keep it.
- Past the text limit is broken: right, mermaid draws a refusal there. A block over the limit only through its comments is broken too.
- The old picture of a broken diagram stays: right. Exit 1 names the line, and deleting in a person's folder is worse.

## Length

266 nonblank lines now, 265 with the patch, which also adds the fixes. What went: the sizes only one test read, the reader's error wrapper (the error names the file already), the `UNREAD` refusal, a second library refusal. I found nothing more that goes without an edge: about 60 lines are the page and script, 25 the browser's places and flags. 140 was too low for these edges.

## Standing questions

- Q1 fit to the spec: blocker, F1, F2. Q2 silent points: fit, above. Q3 seams: fit, codex_arm.py loses only what moved.
- Q4

class completeness: axis 1 walked: product_docs.py (F8), codex_arm.py (clean). dispatch.py and rule_cuts.py have fence patterns of their own that I saw by grep and did not probe.
- Q5 tests: fit_with_fixes. Probes: the picture-name check dropped, killed; the digest check dropped, killed; the text limit dropped, **survived** (control green), so the patch adds it to the live test. The live test is skipped where no library is installed, so on such a CI the JavaScript is untested; where one is, F6's wait makes it take 20 to over 100 s. No row to cut.
- Q6 DUPLICATION AND CONSISTENCY: fit. Grepped `urlopen`, `os.replace|mkstemp`, `git-common-dir`, `isprintable`. tlc.py:81 also downloads by digest, but into a temporary folder from a pin in its own file; joining them saves about 4 lines, not worth it. No shared writer of a whole file exists to reuse.
- Q7 CODE QUALITY: none found: no function over 40 lines, nesting 3 at most, read whole.
- Q8 line ends: LF, as the files are.
- Q9 ratchets: not judged. No CI run or pull request exists for the branch, and `size` is known red.
- Q10, Q11: fit, no role's judgment moved into code. Q12 one road: fit after F8. No `factory/` file: the factory lines do not apply.

replacement texts: F1-F8 re-read; not re-read: none. Inputs traced by run: the 16 fence pages, the 13 real diagrams, 14 kinds, 6 large diagrams, hostile texts, answer with a lingering browser.

## Trail

Read whole: diagrams.py, child.py, test_diagrams.py, the codex_arm.py diff. In part: product_docs.py `split`, ratchets.py readers, journal.py `git_text`, tlc.py `jar_path`, forge-build.json, SKILL.md of product-docs.

```
as given   pytest test_diagrams.py              19 passed, 1 skipped in 16.30s
as given   draw docs-pages/forge/docs           13 pictures, exit 0, 56.7 s
patched    the same                             13 pictures, exit 0, each byte-equal to the first run's
patched    pytest test_diagrams.py, library in  20 passed in 38.89s
patched    fresh clone, no library              19 passed, 1 skipped in 30.88s
new tests on the old tool (without the live one) 3 failed, 16 passed
fences of 22 real pages, old against new        same
mutate_once: limit survived; names killed; digest killed
patched    pytest test_product_docs.py          77 passed in 183.62s
patched, final  the live test alone             1 passed in 61.48s; a run before it was cut by my own 100 s limit
```

The 38.89 s run came before two test lines were wrapped and the F8 hunk added; the fresh clone, the real pages, test_product_docs.py and the last line ran on the final patch.

Pictures looked at: road, checks, C4, a formula, the `error` bomb, a label with a blocked picture, a class diagram from the patched tool. All readable. The patch passes `git apply --check` on d9fad0a41 and was run in a fresh clone.

Not established: Linux, macOS, Chrome, the real address, why Edge is slow to leave.

## Patch against d9fad0a41

~~~~~~~~diff
diff --git a/forge/tests/test_diagrams.py b/forge/tests/test_diagrams.py
index 5d20a3cd5..0dd6ce4ec 100644
--- a/forge/tests/test_diagrams.py
+++ b/forge/tests/test_diagrams.py
@@ -32,7 +32,9 @@ if mode != "mute":
     rows = [{"ok": False, "error": "Parse error\nExpecting <x>"} if "BROKEN" in t else
             {"ok": True, "png": "" if "NOPIC" in t else "data:image/png;base64," + base64.b64encode(b"\x89PNG").decode()}
             for t in data["texts"]]
-    print('<body><pre id="out">%s</pre></body>' % html.escape(json.dumps(rows), quote=False))
+    print('<body><pre id="out">%s</pre></body>' % html.escape(json.dumps(rows), quote=False), flush=True)
+if mode == "linger":
+    time.sleep(60)
 '''
 
 
@@ -62,13 +64,20 @@ def test_each_block_is_read_and_judged(world, capsys):
     Path("b.md").write_text("````md\n```mermaid\nexample\n```\n````\n  ~~~~ mermaid\n  one\n    two\n  ~~~\n  ~~~~\n"
                             "\n````mermaid\nBROKEN\n```\n````\n", encoding="utf-8")
     page("c.md")
-    assert diagrams.main(["check", "a.md", "b.md", "c.md", *world]) == 1
+    Path("d.md").write_text("- ```sh\n  run\n  ```\n1. ```Mermaid\n   in a list\n   ```\n"
+                            "> ```mermaid\n> in a quote\n>   > two\n",
+                            encoding="utf-8")
+    assert diagrams.main(["check", "a.md", "b.md", "c.md", "d.md", *world]) == 1
     assert capsys.readouterr().out.splitlines() == [
-        "a.md: 1 diagram, all drawn", "b.md: 2 diagrams, 1 broken", "b.md:12: Parse error / Expecting <x>", "c.md: 0 diagrams"]
-    assert diagrams.json.loads(Path("seen").read_text("utf-8")) == [hard, "one\n  two\n~~~", "BROKEN\n```"]
+        "a.md: 1 diagram, all drawn", "b.md: 2 diagrams, 1 broken", "b.md:12: Parse error / Expecting <x>", "c.md: 0 diagrams",
+        "d.md: 2 diagrams, all drawn"]
+    assert diagrams.json.loads(Path("seen").read_text("utf-8")) == [hard, "one\n  two\n~~~", "BROKEN\n```",
+                                                                      "in a list", "in a quote\n  > two"]
 
 
-def test_draw_writes_its_names_in_out_alone(world):
+def test_draw_writes_its_names_in_out_alone(world, monkeypatch):
+    monkeypatch.setenv("STAND", "linger")  # the browser answers and does not leave: its answer counts
+    monkeypatch.setattr(diagrams, "CAP_S", 5)
     Path("pages/sub").mkdir(parents=True)
     Path("out").mkdir()
     page("pages/a.md", "one", "BROKEN", "three")
@@ -87,7 +96,7 @@ def test_draw_writes_its_names_in_out_alone(world):
     (["--browser", "no-such-browser"], "", "one", "could not start"),
     (["missing.md"], "", "one", "missing.md"),
     ([], "", "one\n```\n````text\nopen", "never closed"),
-    ([], "", "one\n```\n> ```mermaid", "not read"),
+    ([], "", "one\n```\n```text\n```mermaid\ntwo", "a.md:5: a diagram opens inside the fence of line 4"),
     ([], "die", "one", "code 3"),
     ([], "mute", "one", "no answer"),
     ([], "hang", "one", "was ended"),
@@ -174,7 +183,9 @@ def test_live_browser_and_library(tmp_path, monkeypatch, server):
     except diagrams.ratchets.Refuse as absent:
         pytest.skip(str(absent))
     handler, url = server
-    texts = ['flowchart TD\n A["<img src=\'%s\' onerror=\'fetch(1)\'> </script>"] --> B' % url, "flowchart TD\n A -->"]
-    good, bad = diagrams.judge(texts, browser, source, True)
-    assert good["ok"] and good["png"].startswith("data:image/png") and good["width"] > 0 and good["height"] > 0
-    assert not bad["ok"] and "Parse error" in bad["error"] and handler.hits == []
+    texts = ['flowchart TD\n A["<img src=\'%s\' onerror=\'fetch(1)\'> </script>"] --> B' % url, "flowchart TD\n A -->",
+             "error", "flowchart TD\n%%" + "x" * 50000,
+             "sequenceDiagram\n" + "".join(" participant P%d\n" % i for i in range(400))]
+    good, bad, refusal, long, wide = diagrams.judge(texts, browser, source, True)
+    assert all(row["ok"] and row["png"].startswith("data:image/png") for row in (good, wide)) and handler.hits == []
+    assert not bad["ok"] and "Parse error" in bad["error"] and not refusal["ok"] and not long["ok"]
diff --git a/forge/tools/diagrams.py b/forge/tools/diagrams.py
index 9fad2827e..42dd41556 100644
--- a/forge/tools/diagrams.py
+++ b/forge/tools/diagrams.py
@@ -6,6 +6,7 @@ diagrams.py check <page or folder>... [--browser P] [--library F]  -- every ```m
 diagrams.py draw <page or folder>... --out D [...]  -- the same, and <page name>-<n>.png in D for each drawn diagram
 diagrams.py fetch  -- the one pinned library file into <git common dir>/forge/, kept only when its sha256 is the pinned one
 Exit: 0 all drawn (or no diagram), 1 a diagram is broken, 2 cannot judge (nothing was judged).
+Nothing is loaded from an address: a label's picture stays empty, a node that is such a picture makes the diagram broken.
 """
 import argparse
 import base64
@@ -29,8 +30,9 @@ VERSION = "11.17.2"
 SHA256 = "581ed7d74bd9048d0e3a91363927d72ef22942d7722546b27f7cc29e35390eb8"
 URL = "https://cdn.jsdelivr.net/npm/mermaid@%s/dist/mermaid.min.js" % VERSION
 CAP_S = 120
-# a diagram fence inside a quote or on a list marker's line: not read here, so never silently passed over
-UNREAD = re.compile(r"\s*(?:(?:>|[-*+]|\d+[.)])\s*)+(?:`{3,}|~{3,})\s*mermaid", re.I)
+# what may stand before a fence on its line: quote marks and list markers
+HELD = re.compile(r"(?:\s*(?:>|(?:[-*+]|\d+[.)])(?=\s)))*")
+MERMAID = re.compile(r"\s*\{?\.?mermaid\b", re.I)
 NAMES = ("msedge", "microsoft-edge", "google-chrome", "chrome", "chromium", "chromium-browser")
 WINDOWS = ("Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe", "Chromium/Application/chrome.exe")
 MAC = tuple("/Applications/%s.app/Contents/MacOS/%s" % (n, n) for n in ("Microsoft Edge", "Google Chrome", "Chromium"))
@@ -43,7 +45,7 @@ PAGE = """<!doctype html><meta charset="utf-8">
  content="default-src 'none'; script-src file:; style-src 'unsafe-inline'; img-src data:; font-src data:">
 <body><script src="mermaid.js"></script><script src="data.js"></script><script src="run.js"></script>
 """
-# maxTextSize is checked here: past it mermaid draws a picture of its refusal and reports success
+# mermaid draws its refusal of a long text, and the text `error`, as a picture and reports success: both are refused here
 SCRIPT = """(async function () {
   mermaid.initialize({startOnLoad: false, securityLevel: "strict", suppressErrorRendering: true});
   const limit = mermaid.mermaidAPI.getConfig().maxTextSize;
@@ -51,37 +53,33 @@ SCRIPT = """(async function () {
     const holder = document.createElement("div");
     holder.innerHTML = svg;
     const root = holder.querySelector("svg"), box = root.viewBox.baseVal;
-    const size = {width: Math.ceil(box.width), height: Math.ceil(box.height), png: ""};
-    if (!IN.draw) return size;
-    root.setAttribute("width", size.width);
-    root.setAttribute("height", size.height);
+    // a canvas past 65535 a side or 2^28 in all comes out empty: a larger diagram is drawn smaller
+    const scale = Math.min(1, 65535 / box.width, 65535 / box.height, 16384 / Math.sqrt(box.width * box.height));
     const image = new Image(), canvas = document.createElement("canvas");
+    canvas.width = Math.ceil(box.width * scale);
+    canvas.height = Math.ceil(box.height * scale);
+    root.setAttribute("width", canvas.width);
+    root.setAttribute("height", canvas.height);
     image.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(new XMLSerializer().serializeToString(root));
     await image.decode();
-    canvas.width = size.width;
-    canvas.height = size.height;
     const pen = canvas.getContext("2d");
     pen.fillStyle = "white";
-    pen.fillRect(0, 0, size.width, size.height);
-    pen.drawImage(image, 0, 0, size.width, size.height);
-    size.png = canvas.toDataURL("image/png");
-    return size;
+    pen.fillRect(0, 0, canvas.width, canvas.height);
+    pen.drawImage(image, 0, 0);
+    return canvas.toDataURL("image/png");
   }
   const found = [];
-  for (let i = 0; i < IN.texts.length; i++) {
-    let svg;
+  for (const text of IN.texts) {
+    let made;
     try {
-      if (IN.texts[i].length > limit) throw new Error("Maximum text size in diagram exceeded (" + limit + ")");
-      svg = (await mermaid.render("d" + i, IN.texts[i])).svg;
+      if (text.length > limit) throw new Error("Maximum text size in diagram exceeded (" + limit + ")");
+      made = await mermaid.render("d" + found.length, text);
+      if (made.diagramType === "error") throw new Error("mermaid draws its own error picture for this text");
     } catch (e) {
       found.push({ok: false, error: String((e && (e.message || e.str)) || e)});
       continue;
     }
-    try {
-      found.push(Object.assign({ok: true}, await picture(svg)));
-    } catch (e) {
-      found.push({ok: true, png: ""});
-    }
+    found.push({ok: true, png: IN.draw ? await picture(made.svg).catch(() => "") : ""});
   }
   const out = document.createElement("pre");
   out.id = "out";
@@ -107,33 +105,37 @@ def pages_of(names):
     return list(dict.fromkeys(pages))
 
 
+def fence_of(line):
+    """(its marks, the quote marks before it, its column after them, whether it holds a diagram); None: no fence opens here."""
+    lead = HELD.match(line).end()
+    opening = product_docs.FENCE.match(line, lead)
+    return opening and (opening.group(1), line.count(">", 0, lead), opening.start(1) - line.rfind(">", 0, lead) - 1,
+                        bool(MERMAID.match(line, opening.end())))
+
+
 def blocks_of(page):
-    """[(line of the fence, its text)] of the page's mermaid fences."""
-    try:
-        text = ratchets.text_file(os.getcwd(), page)
-    except (OSError, ValueError) as exc:
-        raise ratchets.Refuse("%s: %s" % (page, ratchets.describe(exc)))
-    found, fence = [], None
-    for at, line in enumerate(text.split("\n"), 1):
+    """[(line of the fence, its text)] of the page's mermaid fences, in a list or a quote too."""
+    found, fence, start, body = [], None, 0, []
+    for at, line in enumerate(ratchets.text_file(os.getcwd(), page).split("\n"), 1):
         line = line.rstrip("\r")
-        bare = line.strip()
-        if fence is None:
-            opening = product_docs.FENCE.match(line)
-            if opening:
-                mermaid = line[opening.end():].split()[:1] == ["mermaid"]
-                fence = (opening.group(1), len(line) - len(line.lstrip()), at, [] if mermaid else None)
-            elif UNREAD.match(line):
-                raise ratchets.Refuse("%s:%d: a diagram in a quote or on a list marker's line is not read" % (page, at))
-            continue
-        mark, indent, start, body = fence
-        if set(bare) == {mark[0]} and len(bare) >= len(mark):
-            if body is not None:
+        if fence:
+            mark, quotes, indent, mermaid = fence
+            held = re.match(r"(?:\s*>){%d}" % quotes, line)  # None: the quote ended, and its fence with it
+            rest = line[held.end():] if held else ""
+            inner = fence_of(rest)
+            if inner and inner[3] and inner[0].startswith(mark):
+                raise ratchets.Refuse("%s:%d: a diagram opens inside the fence of line %d" % (page, at, start))
+            if held and not (set(rest.strip()) == {mark[0]} and len(rest.strip()) >= len(mark)):
+                body.append(rest[min(indent, len(rest) - len(rest.lstrip())):])
+                continue
+            if mermaid:
                 found.append((start, "\n".join(body)))
             fence = None
-        elif body is not None:
-            body.append(line[min(indent, len(line) - len(line.lstrip())):])
+            if held:
+                continue
+        fence, start, body = fence_of(line), at, []
     if fence:
-        raise ratchets.Refuse("%s:%d: a fence opened and never closed" % (page, fence[2]))
+        raise ratchets.Refuse("%s:%d: a fence opened and never closed" % (page, start))
     return found
 
 
@@ -146,18 +148,16 @@ def place():
 
 def pinned(data, where):
     if hashlib.sha256(data).hexdigest() != SHA256:
-        raise ratchets.Refuse("%s is not mermaid %s (its sha256 is not the pinned one): run `diagrams.py fetch`, or name "
-                              "a copy with --library" % (where, VERSION))
+        raise ratchets.Refuse("%s is not mermaid %s: its sha256 is not the pinned one" % (where, VERSION))
     return data
 
 
 def library(named):
     path = named or place()
     try:
-        data = Path(path).read_bytes()
-    except OSError as exc:
+        return pinned(Path(path).read_bytes(), path)
+    except (OSError, ratchets.Refuse) as exc:
         raise ratchets.Refuse("no library (%s): run `diagrams.py fetch`, or name a copy with --library" % exc)
-    return pinned(data, path)
 
 
 def put(path, data):
@@ -175,8 +175,7 @@ def put(path, data):
 
 def fetch(url, dest):
     with urllib.request.urlopen(url, timeout=60) as got:
-        data = got.read()
-    pinned(data, url)
+        data = pinned(got.read(), url)
     os.makedirs(os.path.dirname(dest), exist_ok=True)
     put(dest, data)
 
@@ -206,23 +205,24 @@ def judge(texts, browser, source, draw):
         shutil.rmtree(work, ignore_errors=True)
     if code is None:
         raise ratchets.Refuse("the browser %s could not start" % browser)
-    if capped:
-        raise ratchets.Refuse("the browser ran past %s s and was ended" % CAP_S)
-    if code != 0:
-        raise ratchets.Refuse("the browser ended with code %s" % code)
-    return answer(out, len(texts))
+    rows = answer(out, len(texts))
+    if rows is None or code != 0 and not capped:  # Edge can answer in 2 s and take a minute to leave: its answer counts
+        raise ratchets.Refuse("the browser ran past %s s and was ended" % CAP_S if capped else
+                              "the browser ended with code %s" % code if code else
+                              "the browser gave no answer for the %d diagrams" % len(texts))
+    return rows
 
 
 def answer(out, count):
+    """The page's rows, one for each text, or None."""
     found = re.search(r'<pre id="out">(.*?)</pre>', out.decode("utf-8", "replace"), re.S)
     try:
         rows = json.loads(html.unescape(found.group(1))) if found else None
     except ValueError:
-        rows = None
-    if not isinstance(rows, list) or len(rows) != count or not all(
-            isinstance(r, dict) and (r.get("ok") is True or isinstance(r.get("error"), str)) for r in rows):
-        raise ratchets.Refuse("the browser gave no answer for the %d diagrams" % count)
-    return rows
+        return None
+    sound = isinstance(rows, list) and len(rows) == count and all(
+        isinstance(r, dict) and (r.get("ok") is True or isinstance(r.get("error"), str)) for r in rows)
+    return rows if sound else None
 
 
 def names_of(pages):
@@ -263,8 +263,9 @@ def report(pages, rows):
 def run(a):
     if a.command == "fetch":
         dest = place()
+        print("fetching %s to %s" % (URL, dest), flush=True)
         fetch(URL, dest)
-        print("mermaid %s is in %s" % (VERSION, dest))
+        print("done, its sha256 is the pinned one")
         return 0
     pages = [(page, blocks_of(page)) for page in pages_of(a.paths)]
     texts = [text for _, blocks in pages for _, text in blocks]
diff --git a/forge/tools/product_docs.py b/forge/tools/product_docs.py
index ec9a689fe..59f7fcd44 100644
--- a/forge/tools/product_docs.py
+++ b/forge/tools/product_docs.py
@@ -38,7 +38,7 @@ import ratchets
 
 MARK = re.compile(r"<!-- (?:generated: (\S.*?)|/generated) -->")
 LOOSE = re.compile(r"<!--\s*(?:generated\s*:|/\s*generated\b)", re.I)
-FENCE = re.compile(r"\s*(`{3,}(?=[^`]*$)|~{3,})")
+FENCE = re.compile(r"\s*(?:(?:[-*+]|\d+[.)])\s+)*(`{3,}(?=[^`]*$)|~{3,})")  # on a list marker's line too
 TYPES = {str: "text", int: "whole number", bool: "true or false", list: "list", dict: "object"}
 MUST = object()
 TIMEOUT_S = 300
~~~~~~~~
