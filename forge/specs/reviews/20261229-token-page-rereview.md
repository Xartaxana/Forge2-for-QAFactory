fit_with_fixes
failure_class: capability

# Re-review of the fix: the token spend page (t-11505ZSB)

Reviewed: 97e6258b6 at head f8f8f0838, `w/t-11497ZSB`. No later commit touches the page, its tests or its doc. The commit equals the first critic's two patches.

forge/tools/spend.html: fit -- F1 is mended; every changed column is read at its right index
forge/tools/spend.py: fit_with_fixes -- G1, G2
forge/tests/test_spend.py: fit_with_fixes -- G3
forge/docs/spend.md, spend-texts.json, project.py: fit

Blocking: none. G1 to G3 go in before the merge.

## F1 to F11

- F1: mended. Seven period cases, table below. No test holds it: G3.
- F2: mended in part. A module that raises an ordinary error is held; one that answers wrongly is not: G1.
- F3: mended in both readers, Claude Code and Codex. The Codex half has no test: G3.
- F4: mended for deeper folders. For a file beside the sessions the count got worse: G2.
- F5: mended as the Lead ruled. 125 large old sessions and a small one today: today's is listed.
- F6: mended. The row expects one miss of 60,000, so it goes red with the comparison flipped (by reading, not run).
- F7: mended, each new sentence read against the code. "Says why" becomes fully true with G1.
- F8: mended: `de` gives `lang` `en`.
- F9: mended, all four. The bar, an empty first reply and a key with no `/` were run; the locale was read.
- F10: mended.
- F11: mended.

## Findings

**G1. A price module that answers wrongly still loses the run, or shows a false price. Before merge.** `spend.py:202-203, 479-486`. `round` and the currency stand outside the `try`; the bucket's answer is not looked at.

| the module's answer | result at f8f8f0838 |
|---|---|
| `price` a text, with `rate_rows` | traceback, no page |
| `price` a `Decimal` | traceback, no page |
| `SystemExit` from `compute` or `bucket` | exit 1, no page |
| `bucket` gives a list | traceback, no page |
| `price` NaN | page written, its script stops, empty |
| `currency` None | tile `50.00 null`; at 6bc0e9ad1 a dash. The commit message says this case has no price |
| `bucket` or `price` None | a dash, but no reason printed |

Patch: anything but a finite number with a named currency is no price, and the reason is said. A `Decimal` is taken as a number.

**G2. Each worker's file beside the sessions is now a session of its own. Before merge.** `spend.py:244`. One session and four such files: "Sessions 5" and four untitled rows; at 6bc0e9ad1 it was 2, the truth is 1. Token sums are right. The patch takes the session from `sessionId` of the file's first line, else the file name as now. That old hosts wrote this field is an estimate, not verified; the spec found no such file on this computer.

**G3. The blocker of the first review has no test, nor has the Codex half of F3. Before merge.** `spend.html:355`, `spend.py:454`. No row runs the page's script, so `money = 0` would pass the tests. Patch: one row of three periods run by node, as `test_serve.py` does; a Codex event with no time; the answers of G1; a file beside its session.

replacement texts: G1, G2, G3 re-read; not re-read: none. Traced by running: all inputs of the tables, plus sound input.

## Edges

| edge | result |
|---|---|
| 1 findings | above |
| 2 periods | nothing priced: dash, "no price for these tokens"; some: the sum, the rest apart; cloud alone: `local —, cloud $800`; cloud unpriced: dash; empty period: dash |
| 3 columns | `cats` 3, `buckets` 3 and 4, `top` 5 to 7 right; `rows`, `misses`, `outs`, `launches` unchanged |
| 4 price module | raises, returns nothing, has no `at`: page written, reason once; the rest G1 |
| 5 no `projects` in the path | no group, session by file name, no fault, for both kinds of slash (path texts, run on Windows only) |
| 6 what broke | 17 blocks in 3 periods on 12 invented sessions, old against new: one differs, the F1 zero that is now a dash. Broken: `currency` None (G1), files beside sessions (G2) |

## Standing questions

- Q1: spec fit: G1, an unknown price shown as a figure.
- Q2: silent points: a module's odd answer, G1.
- Q3: seams: only the build's own files touched.
- Q4: class completeness: axis 1 walked, Claude Code and Codex readers, local and cloud money; the price module's answers walked by type, value and exit.
- Q5: tests: fit_with_fixes, G3. New rows are hand counts, no duplicate.
- Q6: DUPLICATION AND CONSISTENCY: none found: read `band.py` for a second path or price reader; `place` replaced one.
- Q7: CODE QUALITY: none found: changed functions read, none over 60 lines or 3 levels.
- Q8: hygiene: clone clean before and after.
- Q9: ratchets: not judged. `gh pr list` shows no pull request for the branch, so no CI run exists; a draft one is needed.
- Q10: VARIETY: G1 stops the run on an unknown answer.
- Q11: n/a, no role's judgment in the diff.
- Q12: one road: fit, both hosts go through one pricing.

probe: none -- my three calls of the runner were refused as `outcome: invalid` (a test with no `::name`, twice, and a `.html` target), which uses up the three allowed; nothing was mutated.

## Trail

- Read: the fix diff, the first verdict, the spec, `spend.py` from `Totals` on, the script of `spend.html`, `test_spend.py`, `spend.md`, parts of `band.py` and `memory.py`.
- Control at f8f8f0838: `11 passed in 27.44s`, with other work running; a new file's limit in CI is 10 s, so read the CI time.
- With the patches on a fresh clone: `17 passed in 16.66s`. The new test file on f8f8f0838: `5 failed, 12 passed`. The dash rows on the page of 6bc0e9ad1: red, `$0.00` for the dash.
- Headless Edge on an invented page: both views fill.
- `spend.py` ran on invented transcripts only, home variables in my folder. Not done: `ci.py --local`; the switches in a real browser.

## Patches

On f8f8f0838, in this order. G3 needs G1 and G2.

G1:

```diff
diff --git a/forge/tools/spend.py b/forge/tools/spend.py
index 075ab74f0..1dabd49e7 100644
--- a/forge/tools/spend.py
+++ b/forge/tools/spend.py
@@ -13,6 +13,7 @@ import contextlib
 import datetime
 import fnmatch
 import json
+import math
 import os
 import re
 import sys
@@ -199,8 +200,11 @@ class Totals:
             if pair not in self.flat:
                 short, long = (band.bucket_name(self.prices, model, speed, size) for size in (0, 10**12))
                 self.flat[pair] = short if short == long else None
-            return self.flat[pair] or band.bucket_name(self.prices, model, speed, prompt)
-        except Exception as exc:
+            name = self.flat[pair] or band.bucket_name(self.prices, model, speed, prompt)
+            if not isinstance(name, str):
+                raise TypeError("bucket gave %r" % (name,))
+            return name
+        except (Exception, SystemExit) as exc:
             self.unpriced("price module: %r" % exc)
             return None
 
@@ -470,6 +480,16 @@ def collect(root, base, prices, groups):
     return total
 
 
+def price_of(got):
+    """(price, currency) of what band.money gave, (None, None) for none; raises on a price that is no number or has no currency."""
+    if "price" not in got:
+        return None, None
+    price, currency = round(float(got["price"]), 4), got["currency"]
+    if not math.isfinite(price) or not text_of(currency):
+        raise ValueError("no finite price, or no currency: %r" % (currency,))
+    return price, currency
+
+
 def priced(total, prices):
     """(rows, currency): a row is [day, model, agent, source, input, output, cache write, cache read, replies, dollars or None,
     group]; each is priced by its own bucket at its own day, so an unknown one hides no other's price."""
@@ -477,13 +497,12 @@ def priced(total, prices):
     for (day, model, agent, source, bucket, group), t in sorted(total.rows.items(), key=lambda item: str(item[0])):
         try:
             got = {} if bucket is None else band.money({bucket: t}, prices, at=day)
-        except Exception as exc:  # the project's own module: its fault is said, the run of minutes is kept
-            got = {"no_rates": "price module: %r" % exc}
+            dollars, unit = price_of(got)
+        except (Exception, SystemExit) as exc:  # the project's own module: its fault is said, the run of minutes is kept
+            got, dollars, unit = {"no_rates": "price module: %r" % exc}, None, None
         total.unpriced(got.get("no_rates"))
-        dollars = got.get("price")
-        if dollars is not None:
-            currency = currency or got["currency"]
-            dollars = round(dollars, 4) if got["currency"] == currency else None
+        currency = currency or unit
+        dollars = dollars if unit == currency else None
         rows.append([day, model, agent, source, t["in"], t["out"], t["cache_write_5m"] + t["cache_write_1h"], t["cache_read"],
                      t["n"], dollars, group])
     return rows, currency
```

G2:

```diff
diff --git a/forge/tools/spend.py b/forge/tools/spend.py
index 075ab74f0..1dabd49e7 100644
--- a/forge/tools/spend.py
+++ b/forge/tools/spend.py
@@ -233,6 +237,11 @@ def agent_of_file(path):
         return ""
 
 
+def session_of_file(path):
+    """The session that the first line of a worker's file names, or an empty text."""
+    return text_of((next(band.objects(path, KINDS_READ), None) or {}).get("sessionId"))
+
+
 class Reader:
     """One transcript: the context by kind, the tool calls by id, the fixed part, the reply being read."""
 
@@ -241,7 +250,8 @@ class Reader:
         self.total, self.group = total, group_of(path, total.groups)
         self.worker = name.startswith("agent-")
         under = place(path)  # a worker's file stands at any depth under its session's folder; an old host kept it beside the session
-        self.sid = under[1] if self.worker and len(under) > 2 else name[:-len(".jsonl")]
+        self.sid = (under[1] if len(under) > 2 else session_of_file(path)) if self.worker else ""
+        self.sid = self.sid or name[:-len(".jsonl")]
         self.file_agent = agent_of_file(path) if self.worker else ""
         total.local.add(self.sid)
         self.facts = total.facts.setdefault(self.sid, {"title": "", "main": 0, "sub": 0, "replies": 0, "peak": 0,
```

G3:

```diff
diff --git a/forge/tests/test_spend.py b/forge/tests/test_spend.py
index f4329034d..049fb287a 100644
--- a/forge/tests/test_spend.py
+++ b/forge/tests/test_spend.py
@@ -5,6 +5,7 @@ expected from: the node draft forge/specs/20261228-token-page-spec.md, nodes N3
 import json
 import os
 import re
+import shutil
 import subprocess
 import sys
 
@@ -147,26 +148,56 @@ def test_the_second_view_by_a_hand_count(tmp_path):
             reply("m2", cache_creation_input_tokens=60_000, output_tokens=2, output_tokens_details={"thinking_tokens": 2}),
             reply("m3", cache_read_input_tokens=61_000), dict(reply("m4", input_tokens=9), timestamp="no time"))
     put(tmp_path / "claude" / "projects" / "c--bakery" / "s-1" / "subagents" / "workflows" / "w-1" / "agent-1.jsonl", reply("w1", input_tokens=50))
+    session(tmp_path, "agent-2", dict(reply("w2", input_tokens=30), sessionId="s-1"))  # beside its session, as an old host kept it
     total, _ = totals(tmp_path, repo(tmp_path))
     day = "2026-02-10"
     assert dict(total.misses) == {(day, 0): [60_000, 1]} and total.damaged == 1
-    assert dict(total.buckets) == {(day, 0, 0): [40_008, 1], (day, 0, 1): [121_002, 2], (day, 1, 0): [50, 1]}
+    assert dict(total.buckets) == {(day, 0, 0): [40_008, 1], (day, 0, 1): [121_002, 2], (day, 1, 0): [80, 2]}
     assert {k[2]: v for k, v in total.outs.items() if v} == {"text": 8, "thinking": 2}
-    assert {sid: (f["main"], f["sub"], f["peak"]) for sid, f in total.facts.items()} == {"s-1": (161_010, 50, 61_000)}
+    assert {sid: (f["main"], f["sub"], f["peak"]) for sid, f in total.facts.items()} == {"s-1": (161_010, 80, 61_000)}
 
 
-@pytest.mark.parametrize("sound", ["    return model +", "    total = 0"])
-def test_a_fault_of_the_price_module_costs_the_price_not_the_page(tmp_path, capsys, sound):
+@pytest.mark.parametrize("sound,odd,said", [
+    ("    return model +", "    raise KeyError('odd')\n    return model +", "KeyError('odd')"),
+    ("    return model +", "    return [model]\n    return model +", "TypeError("),
+    ("    total = 0", "    raise SystemExit('odd')", "SystemExit('odd')"),
+    ('"price": total', '"price": "later"', "ValueError("), ('"USD"', "None", "ValueError(")])
+def test_a_fault_of_the_price_module_costs_the_price_not_the_page(tmp_path, capsys, sound, odd, said):
     root = repo(tmp_path)
-    put(os.path.join(root, "p", "price.py"), PRICE.replace(sound, "    raise KeyError('odd')\n" + sound))
+    put(os.path.join(root, "p", "price.py"), PRICE.replace(sound, odd))
     session(tmp_path, "s-1", reply("m1", input_tokens=1, speed="fast"), reply("m2", input_tokens=2))
     (tmp_path / "private").mkdir()
     assert run(root, tmp_path / "private") == 0
-    assert capsys.readouterr().err.count("spend: no price: price module: KeyError('odd')") == 1
+    assert capsys.readouterr().err.count("spend: no price: price module: " + said) == 1
     data = json.loads((tmp_path / "private" / "spend.html").read_text(encoding="utf-8"))
     assert [row[9] for row in data["rows"]] == [None] * len(data["rows"]) and data["currency"] is None
 
 
+# the page's script on a stand-in for the browser's document; prints the tile of the money
+DOM = """
+const GIVEN = %s, all = {}, make = id => ({ textContent: id === "usage-data" ? JSON.stringify(GIVEN) : "", dataset: {}, style: {}, children: [],
+  setAttribute() {}, removeAttribute() {}, addEventListener() {} });
+const document = { getElementById: id => all[id] ||= make(id), documentElement: {}, querySelectorAll: () => [], addEventListener() {} };
+const location = { hash: "" }, getComputedStyle = () => ({ getPropertyValue: () => "" }), addEventListener = () => {};
+"""
+
+
+@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
+@pytest.mark.parametrize("sources,shown", [([], "—|note"), (["here", "old"], "—|none"), (["here", "cloud"], "$5.00|— + $5.00")])
+def test_a_period_with_no_price_shows_a_dash(tmp_path, sources, shown):
+    """"old" is priced and outside the period, "here" has no price, "cloud" is priced."""
+    with open(os.path.join(TOOLS, "spend.html"), encoding="utf-8") as fh:
+        script = fh.read().split("<script>")[1].split("</script>")[0]
+    known = {"here": [1, 0, 0, 0, 9, 0, 0, 0, 1, None, 0], "old": [0, 0, 0, 0, 9, 0, 0, 0, 1, 7, 0], "cloud": [1, 0, 0, 1, 9, 0, 0, 0, 1, 5, 0]}
+    data = {"days": ["2026-01-01", "2026-03-01"], "last": "2026-03-01", "models": ["m"], "agents": ["main"], "sources": ["Claude Code", "cloud"],
+            "projects": [None], "rows": [known[s] for s in sources], "currency": "USD", "sessions": {}, "posts": [], "generated": "", "lang": "en",
+            "cloud": {"sessions": [], "blank": [], "journaled": True},
+            "texts": {"t.usd.notable": "none", "t.tile.usd.note": "note", "t.tile.split": "{local} + {cloud}"}}
+    put(tmp_path / "page.js", DOM % json.dumps(data) + script + "console.log(all.tiles.innerHTML);")
+    out = subprocess.run(["node", str(tmp_path / "page.js")], capture_output=True, check=True, timeout=30).stdout.decode("utf-8")
+    assert "|".join(re.findall('class="[vn]">([^<]*)<', out)[2:4]) == shown
+
+
 def test_groups_and_codex(tmp_path):
     groups = [{"name": "bread", "folders": ["*BAKE*"]}, {"name": "all", "folders": ["*"]}]
     assert spend.group_of("/c/projects/c--Bakery/s.jsonl", groups) == "bread"
@@ -179,9 +210,9 @@ def test_groups_and_codex(tmp_path):
 
     path = tmp_path / "home" / ".codex" / "sessions" / "2026" / "rollout-1.jsonl"
     put(path, {"type": "turn_context", "payload": {"model": "model-c"}}, total_of(100, 40, 5), total_of(100, 40, 5),
-        total_of(130, 50, 9), {"type": "event_msg", "payload": "odd"})
+        total_of(130, 50, 9), {"type": "event_msg", "payload": "odd"}, dict(total_of(140, 50, 9), timestamp="no time"))
     total, (rows, currency) = totals(tmp_path, repo(tmp_path, price_module=None))
-    assert rows == [["2026-02-10", "model-c", "Codex", "Codex", 60 + 20, 9, 0, 50, 2, None, None]] and currency is None
+    assert rows == [["2026-02-10", "model-c", "Codex", "Codex", 60 + 20, 9, 0, 50, 2, None, None]] and currency is None and total.damaged == 1
 
 
 def test_a_computer_with_no_transcript_gets_a_page(tmp_path):
```
