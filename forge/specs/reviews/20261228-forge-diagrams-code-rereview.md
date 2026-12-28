# Re-review of the diagram tool's fixes (t-11427ZSB, card L-719ZSB)

Reviewed: `d9fad0a41..2c440ee13` of C:/QAFactory/forge2-wt/t-11420ZSB. Runs in clones: Windows 11, Edge, library 11.17.2 with the pinned digest.

forge/tools/diagrams.py: fit_with_fixes -- R1, R2; no blocker
forge/tools/product_docs.py: fit -- the changed line is right; its test row is R3
forge/tests/test_diagrams.py: fit_with_fixes -- rows for R1 and R2 are missing

The patch below fixes R1 to R3; with it I would call the round fit. Accepting is the Lead's.

## Findings

**R1, fix before merge. A diagram past the area limit still comes out empty (F5 half done).** diagrams.py, `picture`: both sides are rounded up after scaling, so the product passes 2^28. Input: a sequence diagram, 100 participants and 1000 messages. Output of `draw`: `the browser made no picture for big-1.png`, exit 2, nothing written. By arithmetic nearly every diagram scaled by area fails (29412 of 29584 sizes on a grid; 0 with the patch), and 16711 of 134464 widths over 65535 come out at 65536. The mistake came from the first review's patch. Fix: round up first, down after scaling. The same page now gives 11038 x 24318.

**R2, fix before merge. An unclosed fence in a list can still hide a diagram, exit 0.** diagrams.py, `blocks_of`. Input:

~~~~
- ~~~text
  a note

```mermaid
flowchart TD
 A -->
```

~~~text
more
~~~
~~~~

Output: `no diagram in what was named (1 pages)`, exit 0. A Markdown reader ends the fence with its list and shows the broken diagram. Rare: a forgotten closing line and two kinds of marks; no page here has it. Fix: a diagram's fence standing left of the fence it seems to be inside is refused by line.

**R3, fix before merge. The product_docs.py line has no test row.** A row in its table: red on the old pattern, green on the new.

## Edges

1. F1 to F8: fit_with_fixes. F1, F2, F3, F4, F6, F7, F8 are done as the verdict says; F5 is R1.
2. `blocks_of`: fit_with_fixes, R2. The reader was `marked`, taken from the mermaid file. 8101 Markdown pages of the two trees: the same answer on each (34 diagrams). 40000 random pages, half with missing or misplaced closings, on the patch: 11 lose a diagram the reader sees. In 9 the reader itself errs (a quote right after a list). In one the diagram is judged as part of an unclosed one before it. One stays a real loss: a list fence never closed, then a diagram with the other marks deeper in the next item; a note, three oddities at once.
3. product_docs.py: fit. `split` gives the same result with the old and the new pattern on all 8101 pages.
4. Answer after the cap: fit. Whole counts; cut in the rows, without its closing tag, one row of two, three of two, nothing: refused. Another run's answer: pipe, folder and profile are the run's own (by reading).
5. Very large diagram: fit_with_fixes, R1.
6. The rest: fit.

## Notes, no change asked

- Sound pages refused with exit 2, the line named: a quoted or listed diagram shown as an example inside a fence of the same marks; a fence after `- [ ]` or `[^1]:`.
- Tabs under a fence on a list marker's line can lose one level of indent. A mindmap could then be called broken, not the reverse (by reading).

## Standing questions

- Q1 fit_with_fixes (R1, R2). Q2, Q3 fit.
- Q4

class completeness: axis 1 walked: both fence readers; canvas limits by width, height and area; fence ends by mark, quote and list.
- Q5 fit_with_fixes: R1 to R3 add rows. The round's tests fail on the old tool (3 failed).

probe: none -- my three runner calls were refused for the form of `--test` (`outcome: invalid`), which spends the cap. The patch also adds a row for a fence opening on the line that ends a quote, which had none.
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `FENCE` in forge/tools.
- Q7 CODE QUALITY: none found: diff read whole.
- Q8 LF kept. Q9 not judged: no pull request, so no CI run. Q10, Q11, Q12 fit. No `factory/` file: its lines do not apply.

replacement texts: R1, R2, R3 re-read; not re-read: none.

## Trail

Read: the diff, diagrams.py and test_diagrams.py whole; child.py, product_docs.py `split`, ratchets.py `text_file`.

```
2c440ee13  test_diagrams.py                         19 passed, 1 skipped in 34.63s
2c440ee13  test_product_docs.py -k (fences, blocks) 12 passed, 65 deselected
live 1     2c440ee13, draw the R1 page              exit 2, no picture, 27.0 s
live 2     patched, the same, a wide, a small one   exit 0; 11038x24318, 65535x139, 650x259; 59.2 s
live 3     patched, the live test                   1 passed in 51.37s
patch's diagram tests on 2c440ee13's tool           1 failed (R2), 19 passed, 1 skipped
final patch, fresh clone  test_diagrams.py          20 passed, 1 skipped in 28.12s
final patch, fresh clone  test_product_docs.py -k   13 passed, 65 deselected
```

Not established: Linux, macOS, Chrome; test_product_docs.py whole.

## Patch against 2c440ee13

`git apply --check` passes.

~~~~~~~~diff
diff --git a/forge/tests/test_diagrams.py b/forge/tests/test_diagrams.py
index 0dd6ce4ec..8fff79fd7 100644
--- a/forge/tests/test_diagrams.py
+++ b/forge/tests/test_diagrams.py
@@ -65,14 +65,14 @@ def test_each_block_is_read_and_judged(world, capsys):
                             "\n````mermaid\nBROKEN\n```\n````\n", encoding="utf-8")
     page("c.md")
     Path("d.md").write_text("- ```sh\n  run\n  ```\n1. ```Mermaid\n   in a list\n   ```\n"
-                            "> ```mermaid\n> in a quote\n>   > two\n",
+                            "> ```mermaid\n> in a quote\n>   > two\n```mermaid\nafter\n```\n",
                             encoding="utf-8")
     assert diagrams.main(["check", "a.md", "b.md", "c.md", "d.md", *world]) == 1
     assert capsys.readouterr().out.splitlines() == [
         "a.md: 1 diagram, all drawn", "b.md: 2 diagrams, 1 broken", "b.md:12: Parse error / Expecting <x>", "c.md: 0 diagrams",
-        "d.md: 2 diagrams, all drawn"]
+        "d.md: 3 diagrams, all drawn"]
     assert diagrams.json.loads(Path("seen").read_text("utf-8")) == [hard, "one\n  two\n~~~", "BROKEN\n```",
-                                                                      "in a list", "in a quote\n  > two"]
+                                                                      "in a list", "in a quote\n  > two", "after"]
 
 
 def test_draw_writes_its_names_in_out_alone(world, monkeypatch):
@@ -97,6 +97,7 @@ def test_draw_writes_its_names_in_out_alone(world, monkeypatch):
     (["missing.md"], "", "one", "missing.md"),
     ([], "", "one\n```\n````text\nopen", "never closed"),
     ([], "", "one\n```\n```text\n```mermaid\ntwo", "a.md:5: a diagram opens inside the fence of line 4"),
+    ([], "", "one\n```\n- ~~~text\n  open\n```mermaid\ntwo\n```\n~~~", "a.md:6: a diagram opens inside the fence of line 4"),
     ([], "die", "one", "code 3"),
     ([], "mute", "one", "no answer"),
     ([], "hang", "one", "was ended"),
@@ -186,6 +187,7 @@ def test_live_browser_and_library(tmp_path, monkeypatch, server):
     texts = ['flowchart TD\n A["<img src=\'%s\' onerror=\'fetch(1)\'> </script>"] --> B' % url, "flowchart TD\n A -->",
              "error", "flowchart TD\n%%" + "x" * 50000,
              "sequenceDiagram\n" + "".join(" participant P%d\n" % i for i in range(400))]
-    good, bad, refusal, long, wide = diagrams.judge(texts, browser, source, True)
-    assert all(row["ok"] and row["png"].startswith("data:image/png") for row in (good, wide)) and handler.hits == []
+    texts.append(texts[-1] + " P1->>P2: a\n" * 200)  # past the canvas by its area, not by a side alone
+    good, bad, refusal, long, wide, vast = diagrams.judge(texts, browser, source, True)
+    assert all(row["ok"] and row["png"].startswith("data:image/png") for row in (good, wide, vast)) and handler.hits == []
     assert not bad["ok"] and "Parse error" in bad["error"] and not refusal["ok"] and not long["ok"]
diff --git a/forge/tests/test_product_docs.py b/forge/tests/test_product_docs.py
index afdf9e34f..48660ff29 100644
--- a/forge/tests/test_product_docs.py
+++ b/forge/tests/test_product_docs.py
@@ -84,6 +84,8 @@ ROWS = [
     ("not built yet", data(page="docs/a.md", built=False), {"docs/a.md": "text\n"}, "blocks", 0, ["not placed yet: cli"], ["missing"]),
     ("fenced and foreign", data(), {"docs/a.md": "~~~~\n" + BLOCK + "~~~~\n<!-- generated by a tool -->\n"}, "blocks", 0,
      ["not placed yet: cli (2 lines ready)", "0 compared"], ["new:"]),
+    ("after a fence on a list marker's line", data(), {"docs/a.md": "- ```sh\n  run\n  ```\n" + BLOCK}, "blocks", 0,
+     ["same: docs/a.md cli"], []),
     ("what is ignored", data(), {"docs/a.md": BLOCK.replace("```text", "\n```sh").replace("\n", "  \r\n")}, "blocks", 0, ["same: docs/a.md cli"], []),
     ("timeout is no limit", data(a={**CLI, "timeout_s": "300"}, b={**CLI, "timeout_s": 0}, built=False), {}, "inventory", 2, ["kinds.a: key timeout_s", "kinds.b: command"], []),
     ("source breaks a block", data(ROLE), {"screens.md": "-  ```\n"}, "blocks", 2, ["would break the block"], []),
diff --git a/forge/tools/diagrams.py b/forge/tools/diagrams.py
index 42dd41556..bfee0f145 100644
--- a/forge/tools/diagrams.py
+++ b/forge/tools/diagrams.py
@@ -54,10 +54,11 @@ SCRIPT = """(async function () {
     holder.innerHTML = svg;
     const root = holder.querySelector("svg"), box = root.viewBox.baseVal;
     // a canvas past 65535 a side or 2^28 in all comes out empty: a larger diagram is drawn smaller
-    const scale = Math.min(1, 65535 / box.width, 65535 / box.height, 16384 / Math.sqrt(box.width * box.height));
+    const wide = Math.ceil(box.width), high = Math.ceil(box.height);
+    const scale = Math.min(1, 65535 / wide, 65535 / high, 16384 / Math.sqrt(wide * high));
     const image = new Image(), canvas = document.createElement("canvas");
-    canvas.width = Math.ceil(box.width * scale);
-    canvas.height = Math.ceil(box.height * scale);
+    canvas.width = Math.floor(wide * scale);
+    canvas.height = Math.floor(high * scale);
     root.setAttribute("width", canvas.width);
     root.setAttribute("height", canvas.height);
     image.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(new XMLSerializer().serializeToString(root));
@@ -122,11 +123,11 @@ def blocks_of(page):
             mark, quotes, indent, mermaid = fence
             held = re.match(r"(?:\s*>){%d}" % quotes, line)  # None: the quote ended, and its fence with it
             rest = line[held.end():] if held else ""
-            inner = fence_of(rest)
-            if inner and inner[3] and inner[0].startswith(mark):
+            inner, gap = fence_of(rest), len(rest) - len(rest.lstrip())
+            if inner and inner[3] and (inner[0].startswith(mark) or gap < indent):  # left of the fence: its list has ended
                 raise ratchets.Refuse("%s:%d: a diagram opens inside the fence of line %d" % (page, at, start))
             if held and not (set(rest.strip()) == {mark[0]} and len(rest.strip()) >= len(mark)):
-                body.append(rest[min(indent, len(rest) - len(rest.lstrip())):])
+                body.append(rest[min(indent, gap):])
                 continue
             if mermaid:
                 found.append((start, "\n".join(body)))
~~~~~~~~
