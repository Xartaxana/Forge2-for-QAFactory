# Code review: phase 3, N2b and the fix round of N3a and N5 (t-11452ZSB)

Reviewed: `C:/QAFactory/forge2-wt/ph3` at ef2d33dd4. CI run 52381269370 on that head: all rows green, `crap` within its group.

A, t-11449ZSB (the two hook files by key and hook): fit_with_fixes -- it joins nothing wrongly; what it prints of rights and of a changed hook misleads, and it is a quarter longer than it needs to be
failure_class: spec (1 and 2, the printed form); capability (3, 4)
B, adba82639 (the fixes of t-11440ZSB and t-11441ZSB): fit_with_fixes -- the four fixes hold; the patch brought one small fault, a refusal that no longer names its file
failure_class: capability

Nothing blocks. The patch below mends 1 to 6; 7 is the Lead's.
class completeness: hooks lost, doubled, moved, given back; rights the same; keys by kind of value; bytes; failed open against failed read; line against id. Neighbours walked: `install.py::json_lines`, `join`, `release_cuts`, `_ceilings`

## Edges

1 the table: fit -- every row, each stop also with keep_mine, passes; on 40,000 pages of my own generator (seeds 500000 and 7000000 on; the second set against the patched code) code and model agree on stop, number of clashes, places of each hook and keys. The condition: which copy of a doubled hook stays, and the order, are not compared there
2 silent wrong joins: fit -- 30,000 further pages (seeds 3000000 on), read by a check that does not use the model: a hook or right refused here and back, an own one lost, one where neither side has it, a release's change missing with no stop: 0 of each. Known and named by the spec: a hook the release rewords and moves at once comes back to a project that had deleted it; the plan shows it as added
3 keep_mine against the lines: fit_with_fixes -- 1. For hooks and keys what stands is the `yours` side
4 the four fixes: fit_with_fixes -- 5, 6. The commit equals the patch handed over, line ends aside. Eleven states of a rule cut (copied to a page of the project's own, moved by either side, page dropped, page renamed, two copies): right in all
5 the project's bytes: fit -- release equal to base, 40,000 pages: the same bytes; a second run changes none
6 size: fit_with_fixes -- 3
7 tests: fit_with_fixes -- 4, 6. The JSON rows take about 1 s

## Findings

1. **Medium, fix before merge. `page_merge.py:274` `_clashed`, `install.py:240`.** A clash over rights shows each whole list. Base [w v x], project [w v x1 o], release [w x2 y] with `--keep-mine` prints `does not come: permissions.allow: ["w", "x2", "y"]`, though w stands. In a list of forty the one word that differs is not to be found.
   **The builder's question: item by item.** Each side shows, a line each, what the three pages do not all say: yours `"v"`, `"x1"`, `"o"`; delivered `"v"`, `"x"`; the release's `"x2"`, `"y"`. An emptied list prints `[]`. The same function then prints clashes, `comes` and `goes`.
2. **Low, fix before merge. `install.py:634`.** A hook is named by its command alone. The release changes a timeout: two equal lines, one `added`, one `gone` (seen on the forge's own `.claude/settings.json` and `.codex/hooks.json`). Fix: added and gone show the whole hook, `as before` the command.
3. **Medium, fix before merge. The size**, below.
4. **Low, fix before merge.** Two mutants survive: the drop before the additions (a reworded group loses its position, step 5); a right both sides put in alike held for a clash (step 2, "by both alike, that"). The code is right; two rows added.
5. **Low, fix before merge, B. `install.py:62` `read_file`.** The patch took its handler out. A failed `open` names its file, a failed read does not: with `forge/t` locked the plan says `[Errno 13] Permission denied; door: make it readable`, and not what. No row held the door. Fix: three lines and one row.
6. **Low, fix before merge, B. `rule_cuts.py:339`.** The new condition on ids can go and `test_an_update` stays green: only the line of the moved rule was checked. The code is right; the row now carries the id too.
7. **Low, the Lead's.** adba82639 changes code and has no `docs:` line; the reason of its neighbours holds (the page is N6's). Say it in the merge.

Noted, no fix proposed: a page nested about 900 objects deep on both sides ends in a RecursionError traceback; 450 passes. Nothing is written.

## The size

`page_merge.py` 450 -> 384 lines; its JSON half 268 -> 202 (176 not blank). The 137 of the plan left out the printed lines, the count and the read-back.

Written twice, cut: four functions that asked who changed a value (`_key`, `_unit`, `_clashed`, `_changed`) are one short function and one branch; add and drop each counted what goes where, now one pass keeps what is wanted and what is left comes; the page was read again to compare it; `_at` stood in for a default; the lines of a clash were built apart from those of `comes`.
The price: `_keys` and `_waiting` have complexity 20 and 22 (before: 15 at most in this half). `crap` was not run here, no `coverage` on this machine; every line runs in the tests, so the figure is the complexity.

Against the old code on 30,000 pages, both answers: stops, counts and places equal. Two differences: of a hook that stands twice at one place the first copy stays, not the last; a clash over an object is shown key by key.

What the table costs, for the Lead (lines rounded by eye):
- The count `come` and `yours` of these pages: `_moves` and the tally, about 22 lines, for one printed line; every hook, key and right is named already. **I propose to drop it and print the number that waits.** A change of the spec, so not in the patch.
- A reworded group keeps its position, and an empty group of the project stays (G1): 3 lines. That order matters to a host is not verified.
- H15 and H21, stops where a person sees no clash, cost no line of their own. H11 and H19, the grouping, cost 8 and are what keeps an old hook until its new wording comes: keep.

## Questions

Q1 fit_with_fixes -- 1, 2. Q2 fit -- a broken page, an unknown shape and a text that does not read back all stop
Q3 fit -- `hooks`, `merge_json` and `place_name` keep name, arguments and result. Q4 fit_with_fixes -- 5
Tests (Q5): fit_with_fixes -- three mutants, three survived, each has its row now. New rows on the old code: 4 red (rights shown, not readable, two of the printed hook); the rows of 4 and the id of 6 are green there, that they catch their mutant is by trace, not by a fourth run. No row twice. Net lines on the branch with the patch: 1068 of tests, 1346 of code
DUPLICATION (Q6): fit_with_fixes -- 3; the shape has one judge, `ratchets.hook_entries`; the clone ratchet passes
CODE QUALITY (Q7): fit_with_fixes -- 3; no function over 60 lines
Q8 fit -- LF in the patch. Q9 fit -- no ratchet row raised. Q10, Q11 fit -- no `factory/` file, no role's judgment moved. Q12 fit
The builder's `similar:` and `friction:` lines were not handed over: not checked.

**The spec's sentences that follow the patch.** Section 4, Shown: "one line for each key, right, or hook and place; of keys and rights only what the three pages do not all say". Section 2, the printed plan: "hooks the host will run: <event, matcher, command>, as before; one added or gone with its whole object".
replacement texts: the patch and the two sentences, re-read; the code run on the kinds of page above, a locked file, the forge's two hook files; not re-read: none

## Trail

- Read: page_merge.py, install.py, model.py, table.py, rand.py, the JSON tests, the earlier verdict whole; rule_cuts.py from 225, project.py from 365; spec sections 2, 4 (JSON), 6, 7, part of 8 and the N2b card.
- Control, clean clone at ef2d33dd4: test_page_merge 73 passed.
- `mutate_once.py`, three: `_add`/`_drop` swapped -> `outcome: survived`; `ts - bs - ms` to `ts - bs` -> `outcome: survived`; the condition of `ids` out -> `outcome: survived`. Tree clean after.
- With the patch, after the last edit: test_page_merge, test_install, test_rule_cuts: 240 passed in 74 s; lint, vulture, clone, size exit 0. test_budgets and test_project not run: their code is untouched.
- `git apply --check` on ef2d33dd4: ok. ph3 untouched: status empty, head the same.
- Not judged: Linux and macOS, how a host treats two hooks alike, the writer.

## Patch

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 7e356cad0..571863bca 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -89,8 +89,8 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "256 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "604 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
-{"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "371 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "607 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "329 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
 {"id": "forge/secret-patterns.yaml", "protects": "no secret is committed", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "read at each commit", "pays": "whoever commits", "detector": "the commit hook refuses when it is absent", "skip": "the key `secret_patterns` names another"}
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index c6fb4928f..9fdbea2cd 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -372,6 +372,16 @@ def test_refused(tmp_path, monkeypatch, template, act, code, said):
         assert refusals and out.rstrip().endswith(refusals[-1]), out
 
 
+# expected from: t-11447ZSB finding 5; a locked file has no world on every system, so `open` is stood in for
+def test_not_readable(tmp_path, monkeypatch):
+    def locked(path, mode):
+        raise OSError(13, "Permission denied")
+    put(str(tmp_path), rm.MANIFEST, b"{}")
+    monkeypatch.setattr(install, "open", locked, raising=False)
+    code, out = run(tmp_path, tmp_path)
+    assert code == 2 and "Permission denied" in out and "manifest.json" in out and "; door: make it readable" in out, out
+
+
 # expected from: section 4, "Shown", and card N2b: one stop, then --keep-mine; a comes and a goes on a page nobody changed
 # too (test_notes) and on a new one
 def test_hook_files(tmp_path):
@@ -395,7 +405,7 @@ def test_hook_files(tmp_path):
                  "written anew, line breaks and escapes may change: " + ours, "comes: %s: fresh: 2" % ours,
                  "goes: %s: gone: 1" % ours, 'comes: %s: model: "d"' % codex,
                  "hooks the host will run: %s: Stop, ring.py, as before" % ours,
-                 "hooks the host will run: %s: Stop, tick.py, added" % codex):
+                 'hooks the host will run: %s: Stop, {"command": "tick.py"}, added' % codex):
         assert said + "\n" in out, out
 
 
@@ -434,7 +444,7 @@ def test_notes(tmp_path):
                  "leaves CLAUDE.md; the release has it in forge/t, which stays yours: put it there by hand if you want it: c",
                  "forge/start/ci.yml, " + beside, "in a part that is not here: forge/moved", "not here: api (a thing)",
                  "not in your commits, change that line or git add -f: forge/fresh",
-                 "hooks the host will run: .claude/settings.json: PreCompact, bake.py, added",
+                 'hooks the host will run: .claude/settings.json: PreCompact, {"command": "bake.py"}, added',
                  'comes: .claude/settings.json: model: "m"'):
         assert said in out, out
     assert "workflows/ci.yml" not in out  # the project's own workflow is not named
diff --git a/forge/tests/test_page_merge.py b/forge/tests/test_page_merge.py
index 8dec5b4d5..681fe0051 100644
--- a/forge/tests/test_page_merge.py
+++ b/forge/tests/test_page_merge.py
@@ -209,10 +209,12 @@ TABLE_ROWS = {
     "H20": ("Bash[a]", "Edit[a]", "Agent[a] Bash[t]", "Edit[a] Bash[t]", "a"),
     "H21": ("Bash[a b]", "Bash[b own]", "Bash[b]", "Bash[b own]", ""),
     "removal-alone": ("Bash[a] Edit[b]", "Bash[a] Edit[b]", "Bash[a]", "Bash[a]"),
+    "place-kept": ("Bash[a] Edit[b]", "Bash[a] Edit[b own]", "Bash[a2] Edit[b]", "Bash[a2] Edit[b own]"),  # step 5
     "G3-moved": (noted(1, "a"), doc("Edit[a]"), noted(2, "a"), doc("Edit[a]"), "a"),
     "K1": ({"model": "a"}, {"model": "b"}, {"model": "c"}, {"model": "b"}, "c"),
     "K2": (allow("x"), allow("x", "own"), allow("x2"), allow("own", "x2")),
     "K2a": (allow("x"), allow("x1"), allow("x2"), allow("x1"), "x2"),
+    "K2-by-hand": (allow("x"), allow("x2"), allow("x2"), allow("x2")),
     "K2b": (allow("x"), allow(), allow("x", "y"), allow("y")),
     "K2c": ({"permissions": {}}, allow("p"), allow("r", "p"), allow("p", "r")),
     "K2d": (allow("x"), allow(), allow("x2"), allow(), "x2"),
@@ -256,6 +258,13 @@ def test_json_bytes():
     assert got.text == '{\n\t"z": "\u0436",\n\t"l": [\n\t\t1,\n\t\t2\n\t],\n\t"new": 1\n}\n'.encode()
 
 
+# expected from: section 4, "Shown", one line for each right: what the three pages do not all say
+def test_json_rights_shown():
+    clash, = pm.merge_json(raw(allow("w", "x1")), raw(allow("w", "x")), raw(allow("w", "x2", "y")), False)[0].clashes
+    said = [[line.split(": ")[1] for line in side] for side in clash[1:]]
+    assert clash.line == 0 and said == [['"x1"'], ['"x"'], ['"x2"', '"y"']]
+
+
 GOOD = raw("Bash[a]")
 BAD = {"twice": b'{"a": 1, "a": 2}', "no-json": b"{", "empty": b"", "not-utf8": b'{"a": "\xff"}', "nan": b'{"a": NaN}',
        "surrogate": b'{"a": "\\ud800"}', "list": b"[]", "shape": b'{"hooks": {"Stop": [{"hooks": ["x"]}]}}'}
diff --git a/forge/tests/test_rule_cuts.py b/forge/tests/test_rule_cuts.py
index 0d849c523..770bb7f96 100644
--- a/forge/tests/test_rule_cuts.py
+++ b/forge/tests/test_rule_cuts.py
@@ -318,8 +318,8 @@ FORGED = dict(release("1.0.0", PAGE2, NOTE1, 0.6))
     ({}, {**UP, "forge/project/rule-cuts.json": '{"not_confirming": ["W-2"]}'}, 1, ["not_confirming key changed", "!::keep"]),
     ({}, {**UP, "CLAUDE.md": None}, 1, ['cut "- Velvet', 'cut "- Marble', "!Lantern", "!KT-1"]),  # deleted: the kept texts speak
     ({}, {**UP, "forge/BOOT.md": NOTE2 + MINE}, 1, ['cut "- Copper walrus', "!Lantern"]),  # a page the project edited
-    ({"CLAUDE.md": PAGE2 + MINE, "forge/BOOT.md": NOTE1 + "- Lantern quokka rules every zephyr.\n"}, UP, 1,
-     ['cut "- Lantern quokka', "!Marble"]),  # a rule the project had moved to a page of its own, and cut there with the update
+    ({"CLAUDE.md": PAGE2 + MINE, "forge/BOOT.md": NOTE1 + "\ncarry: KT-1\n- Lantern quokka rules every zephyr.\n"}, UP, 1,
+     ['cut "- Lantern quokka', "rule-cut: KT-1", "!Marble"]),  # a rule the project had moved to a page of its own, and cut there with the update
     ({}, {**UP, KEPT: PAGE2 + MINE}, 1, ['cut "- Lantern', "!Copper"]),  # a kept text that is not the listed one
     ({}, {"forge/BOOT.md": NOTE2}, 1, ['cut "- Copper walrus', "!by the release"]),
     ({}, FORGED, 1, ['cut "- Lantern', "!by the release"]),  # page, kept text and digest edited, one version
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 42dffe74f..ec103a6da 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -64,8 +64,11 @@ def read_file(root, rel):
     path = os.path.join(root, rel)
     if not os.path.isfile(path):
         return None
-    with open(path, "rb") as fh:
-        return fh.read()
+    try:
+        with open(path, "rb") as fh:
+            return fh.read()
+    except OSError as exc:  # a failed read, unlike a failed open, does not name its file
+        raise OSError(exc.errno, exc.strerror, path)
 
 
 def release_of(folder):
@@ -615,8 +618,8 @@ def clash_lines(clashes):
 
 
 def json_lines(rows):
-    """Of each hook file: every hook the host will run, each added, gone or as before; each key, right and ban that comes or
-    goes."""
+    """Of each hook file: every hook the host will run, by its command as before, whole where it is added or gone (a new timeout
+    is both); each key, right and ban that comes or goes."""
     lines = []
     for row in rows:
         if row.path not in page_merge.JSON_PAGES:
@@ -632,7 +635,7 @@ def json_lines(rows):
             more = after[place, hook] - before[place, hook]
             state = "added" if more > 0 else "gone" if more < 0 else "as before"
             lines.append("hooks the host will run: %s: %s, %s, %s" % (
-                row.path, page_merge.place_name(place), json.loads(hook).get("command", hook), state))
+                row.path, page_merge.place_name(place), hook if more else json.loads(hook).get("command", hook), state))
         held, come = page_merge.stated(old), page_merge.stated(new)
         lines += ["goes: %s: %s" % (row.path, line) for line in held if line not in come]
         lines += ["comes: %s: %s" % (row.path, line) for line in come if line not in held]
diff --git a/forge/tools/page_merge.py b/forge/tools/page_merge.py
index 242b8b873..813fc070d 100644
--- a/forge/tools/page_merge.py
+++ b/forge/tools/page_merge.py
@@ -20,7 +20,7 @@ SIZE = 60
 MARKER = re.compile("|".join(re.escape(sign) * SIZE for sign in "<|=>"))
 NAMES = ("mine", "base", "theirs")
 JSON_PAGES = (".claude/settings.json", ".codex/hooks.json")  # joined by merge_json, never by lines
-RIGHTS = ("allow", "deny", "ask")  # the lists of `permissions` joined by item
+HOOKS, RIGHTS = ("hooks",), {("permissions", name) for name in ("allow", "deny", "ask")}  # joined by hook; by item
 
 Merged = collections.namedtuple("Merged", "text clashes")  # text: bytes with LF ends; None where a clash stops
 Clash = collections.namedtuple("Clash", "line mine base theirs")  # line: 1-based, in the project's page; the rest: lines
@@ -185,236 +185,171 @@ def _canon(value):
     return json.dumps(value, sort_keys=True, ensure_ascii=False)
 
 
-def _place(event, group):
-    """Where a hook stands: its event, and what its group says beside `hooks`."""
-    return event, _canon({key: value for key, value in group.items() if key != "hooks"})
-
-
 def place_name(place):
     return place[0] if place[1] == "{}" else "%s %s" % place
 
 
-def _entries(doc):
-    """(place, group, hook) of each hook of a judged document, in file order."""
+def _groups(doc):
+    """(place, group, its hooks) of each group of a judged document, in file order. A place: the event, and what the group says
+    beside `hooks`."""
     for event, groups in (doc.get("hooks") or {}).items():
         for group in groups:
-            for hook in group.get("hooks") or []:
-                yield _place(event, group), group, hook
+            yield (event, _canon({key: value for key, value in group.items() if key != "hooks"})), group, group.get("hooks") or []
 
 
 def hooks(raw):
     """(document, {hook's text: Counter of its places}) of a JSON page; None, an absent page, holds nothing."""
-    if raw is None:
-        return {}, {}
     try:
-        doc = json.loads(raw.decode("utf-8-sig"), object_pairs_hook=ratchets.one_object, parse_constant=ratchets.no_constant)
+        doc = json.loads((b"{}" if raw is None else raw).decode("utf-8-sig"), object_pairs_hook=ratchets.one_object,
+                         parse_constant=ratchets.no_constant)
         ratchets.hook_entries(doc)  # the one judge of the shape
         json.dumps(doc, ensure_ascii=False).encode("utf-8")  # a lone surrogate parses, and then no write takes it
     except (ValueError, TypeError, AttributeError, RecursionError) as exc:  # AttributeError: the document is no object
         raise Cannot(str(exc))
-    places = {}
-    for place, _, hook in _entries(doc):
-        places.setdefault(_canon(hook), collections.Counter())[place] += 1
+    places = collections.defaultdict(collections.Counter)
+    for place, _, held in _groups(doc):
+        for hook in held:
+            places[_canon(hook)][place] += 1
     return doc, places
 
 
-def _at(places, hook):
-    return places.get(hook) or collections.Counter()
-
-
-def _said(path, value):
-    return "%s: %s" % (".".join(path), json.dumps(value, ensure_ascii=False))
-
-
 def stated(doc, path=()):
     """One line for each key of a document and for each right and ban, `hooks` aside."""
     lines = []
     for key, value in doc.items():
         at = (*path, key)
-        if at == ("hooks",):
+        if at == HOOKS:
             continue
         if isinstance(value, dict) and value:
             lines += stated(value, at)
-        elif path == ("permissions",) and key in RIGHTS and isinstance(value, list):
-            lines += [_said(at, item) for item in value]
         else:
-            lines.append(_said(at, value))
+            items = value if at in RIGHTS and isinstance(value, list) and value else [value]
+            lines += ["%s: %s" % (".".join(at), _canon(item)) for item in items]
     return lines
 
 
-def _changed(side, other, base):
-    """How many items of a right's list this side alone took out or added, the larger of the two."""
-    return max(len(base & other - side), len(side - base - other))
-
-
 def _items(mine, base, theirs, tally):
     """A list of rights joined by item; None where the release's change of it must wait."""
     m, b, t = ([_canon(x) for x in side] for side in (mine, base, theirs))
-    ms, bs, ts = set(m), set(b), set(t)
-    if bs - ms - ts and ts - bs - ms:  # both took one out, and the release put in one the project lacks
+    gone, come = set(b) - set(t), set(t) - set(b) - set(m)
+    if gone - set(m) and come:  # both took one out, and the release put in one the project lacks
         return None
-    tally[0] += _changed(ts, ms, bs)
-    tally[1] += _changed(ms, ts, bs)
-    return ([x for x, text in zip(mine, m) if text not in bs - ts]
-            + [x for x, text in zip(theirs, t) if text not in bs and text not in ms])
-
-
-def _unit(m, b, t, path, clashes, tally):
-    """(is it there, value) of a value taken whole: the one side's that changed it. Where both did, a clash, the project's."""
-    key = path[-1]
-    x, y, z = (_canon(side[key]) if key in side else None for side in (m, b, t))
-    if x != z and x != y and z != y:
-        return _clashed(m, b, t, path, clashes)
-    side = t if x == y else m
-    if x != z:
-        tally[0 if x == y else 1] += 1
-    return key in side, side.get(key)
-
-
-def _clashed(m, b, t, path, clashes):
-    key = path[-1]
-    clashes.append(Clash(0, *((_said(path, side[key]),) if key in side else () for side in (m, b, t))))
-    return key in m, m.get(key)
-
-
-def _key(m, b, t, path, clashes, tally):
-    """(is it there, value) of one key that is in the project's object or the release's: objects key by key, the lists of
-    rights item by item, anything else whole."""
-    key = path[-1]
-    mine, base, theirs = m.get(key), b.get(key), t.get(key)
-    if isinstance(mine, dict) and isinstance(theirs, dict):
-        return True, _keys(mine, base if isinstance(base, dict) else {}, theirs, path, clashes, tally)
-    if path[:-1] == ("permissions",) and key in RIGHTS and isinstance(mine, list) and isinstance(theirs, list):
-        joined = _items(mine, base if isinstance(base, list) else [], theirs, tally)
-        return (True, joined) if joined is not None else _clashed(m, b, t, path, clashes)
-    return _unit(m, b, t, path, clashes, tally)
+    tally[0] += max(len(gone & set(m)), len(come))
+    tally[1] += max(len(set(b) & set(t) - set(m)), len(set(m) - set(b) - set(t)))
+    return [x for x, text in zip(mine, m) if text not in gone] + [x for x, text in zip(theirs, t) if text in come]
+
+
+def _whole(x, y, z, tally):
+    """The side that alone changed a value; None where both did, each otherwise."""
+    m, b, t = map(_canon, (x, y, z))
+    if m != t:
+        if b not in (m, t):
+            return None
+        tally[m != b] += 1
+    return z if m == b else x
 
 
 def _keys(m, b, t, path, clashes, tally):
-    """Two objects joined key by key, the project's order kept and new keys last. tally: [come, yours]."""
+    """Two objects joined key by key, the project's order kept and new keys last: objects key by key, the lists of rights by
+    item, anything else whole; `hooks` stays as it is. tally: [come, yours]."""
     out = {}
     for key in [*m, *(k for k in t if k not in m)]:
         at = (*path, key)
-        there, value = (key in m, m.get(key)) if at == ("hooks",) else _key(m, b, t, at, clashes, tally)
-        if there:
-            out[key] = value
+        x, y, z = sides = [{key: side[key]} if key in side else {} for side in (m, b, t)]
+        mine, base, theirs = (side.get(key) for side in sides)
+        if at == HOOKS:
+            got = x
+        elif isinstance(mine, dict) and isinstance(theirs, dict):
+            got = {key: _keys(mine, base if isinstance(base, dict) else {}, theirs, at, clashes, tally)}
+        elif at in RIGHTS and isinstance(mine, list) and isinstance(theirs, list):
+            items = _items(mine, base if isinstance(base, list) else [], theirs, tally)
+            got = None if items is None else {key: items}
+        else:
+            got = _whole(x, y, z, tally)
+        if got is None:  # a clash: what the three sides do not all say, and the project's stands
+            got, lines = x, [stated(side, path) for side in sides]
+            clashes.append(Clash(0, *(tuple(line for line in side if not all(line in s for s in lines)) for side in lines)))
+        out.update(got)
     return out
 
 
-def _changes(b, t, every):
-    """{place: (the hooks the release took out there, those it added)}; a moved hook is neither."""
-    changes = collections.defaultdict(lambda: (set(), set()))
-    for h in every:
-        was, now = _at(b, h), _at(t, h)
-        if sum(now.values()) < sum(was.values()):
-            for place in was - now:
-                changes[place][0].add(h)
-        elif sum(now.values()) > sum(was.values()):
-            for place in now - was:
-                changes[place][1].add(h)
-    return changes
-
-
 def _waiting(m, b, t):
     """The groups of hooks whose change waits, each {hooks}: phase 3 spec section 4 step 3."""
-    every = list(dict.fromkeys([*m, *b, *t]))
-    seeds = [({h}, True) for h in every
-             if _at(m, h) != _at(b, h) and _at(t, h) != _at(b, h) and _at(m, h) != _at(t, h)]
-    for place, (out, new) in _changes(b, t, every).items():
-        took = any(_at(m, h)[place] < _at(b, h)[place] for h in out)
-        lacks = any(_at(m, h)[place] < _at(t, h)[place] for h in new)
-        own = any(_at(m, h)[place] > _at(b, h)[place] for h in every)
-        seeds.append((out | new, took and (lacks if new else own)))
+    every = {*m, *b, *t}
+    fewer, more = ({h for h in every if sign * (sum(t[h].values()) - sum(b[h].values())) > 0} for sign in (-1, 1))  # no moved one
+    seeds = [({h}, True) for h in every if m[h] != b[h] and t[h] != b[h] and m[h] != t[h]]
+    for place in {place for side in (b, t) for at in side.values() for place in at}:  # the release's change at one place
+        out, new = {h for h in fewer if t[h][place] < b[h][place]}, {h for h in more if t[h][place] > b[h][place]}
+        lacks = any(m[h][place] < t[h][place] for h in new) if new else any(m[h][place] > b[h][place] for h in every)
+        seeds.append((out | new, lacks and any(m[h][place] < b[h][place] for h in out)))
     groups = []  # changes that share a hook are one: an old hook never goes while its new wording waits
     for held, stops in seeds:
         for group in [g for g in groups if g[0] & held]:
             groups.remove(group)
             held, stops = held | group[0], stops or group[1]
         groups.append((held, stops))
-    return [held for held, stops in groups if stops]
+    return sorted(sorted(held) for held, stops in groups if stops)
 
 
 def _moves(side, other, base, held):
     """The count of one side's own hook changes outside a clash: a place counts the larger of out and in, a move one."""
     moved, out, new = 0, collections.Counter(), collections.Counter()
     for h in {*side, *base} - held:
-        was, now = _at(base, h), _at(side, h)
-        if _at(other, h) != was:  # not this side's alone
-            continue
-        if sum(was.values()) == sum(now.values()):
-            moved += was != now
-        else:
-            out.update(was - now)
-            new.update(now - was)
+        if other[h] == base[h]:  # this side's alone
+            gone, come = base[h] - side[h], side[h] - base[h]
+            if sum(gone.values()) == sum(come.values()):
+                moved += bool(gone)
+            else:
+                out += gone
+                new += come
     return moved + sum((out | new).values())
 
 
-def _take(counter, key):
-    if counter[key] <= 0:
-        return False
-    counter[key] -= 1
-    return True
-
-
-def _add(doc, theirs, missing):
-    """The hooks that come, in the release's order: into the first group of their place, else a new one."""
-    for place, group, hook in _entries(theirs):
-        if not _take(missing, (_canon(hook), place)):
-            continue
-        doc["hooks"] = doc.get("hooks") or {}
-        groups = doc["hooks"].setdefault(place[0], [])
-        there = next((g for g in groups if _place(place[0], g) == place), None)
-        if there is None:
-            there = dict(group, hooks=[])
-            groups.append(there)
-        there["hooks"] = (there.get("hooks") or []) + [hook]
-
-
-def _empties(event, group, gone):
-    """The group's hooks that go are taken out; True where that leaves it empty."""
-    entries = group.get("hooks") or []
-    kept = [hook for hook in entries if not _take(gone, (_canon(hook), _place(event, group)))]
-    if len(kept) == len(entries):
-        return False
-    group["hooks"] = kept
-    return not kept
-
-
-def _drop(events, gone):
-    """The hooks that go; a group or an event this empties goes, one the project had empty stays."""
-    for event, groups in list(events.items()):
-        left = [group for group in groups if not _empties(event, group, gone)]
-        if left or not groups:
-            events[event] = left
-        else:
-            del events[event]
-
-
-def _bare(doc):
-    return {key: value for key, value in doc.items() if key != "hooks"}
-
-
-def _written(mine, theirs, joined, have, want):
-    """The project's document with the hooks brought to `want`, as bytes; its own bytes where nothing comes and goes."""
-    before = _canon(hooks(mine)[0])
-    _add(joined, theirs, collections.Counter((h, p) for h in want for p in (want[h] - _at(have, h)).elements()))
-    _drop(joined.get("hooks") or {}, collections.Counter((h, p) for h in have for p in (have[h] - _at(want, h)).elements()))
-    if _canon(joined) == before:
-        return mine
+def _settle(doc, theirs, left):
+    """The project's document changed in place to hold the hooks of left, {(place, hook): how many}: its own that are in it stay
+    and the others go; what is left then comes in the release's order, into the first group of its place, else a new one. A
+    group or an event this empties goes, one the project had empty stays."""
+    def taken(place, held):
+        kept = []
+        for hook in held:
+            if left[place, _canon(hook)] > 0:
+                left[place, _canon(hook)] -= 1
+                kept.append(hook)
+        return kept
+    first, emptied = {}, []
+    for place, group, held in _groups(doc):
+        first.setdefault(place, group)
+        kept = taken(place, held)
+        if kept != held:
+            group["hooks"] = kept
+            emptied += [] if kept else [id(group)]
+    for place, group, held in _groups(theirs):
+        come = taken(place, held)
+        if come and place not in first:
+            doc["hooks"] = doc.get("hooks") or {}
+            first[place] = dict(group, hooks=[])
+            doc["hooks"].setdefault(place[0], []).append(first[place])
+        if come:
+            first[place]["hooks"] = (first[place].get("hooks") or []) + come
+    for event, groups in list((doc.get("hooks") or {}).items()):
+        doc["hooks"][event] = [group for group in groups if group.get("hooks") or id(group) not in emptied]
+        if groups and not doc["hooks"][event]:
+            del doc["hooks"][event]
+
+
+def _written(mine, joined, want, page):
+    """The joined document as bytes in the project's indent. git's part has `lost`; here the text is read back, and must hold
+    each hook at its place and each key and item."""
     indent = re.search(rb"(?m)^([ \t]+)\S", mine)
-    text = json.dumps(joined, indent=indent[1].decode() if indent else "  ", ensure_ascii=False)
-    return (text + "\n").encode("utf-8")
-
-
-def _read_back(text, keys, want, page):
-    """git's part has `lost`; here the written text must hold each hook at its place and each key and item."""
+    text = (json.dumps(joined, indent=indent[1].decode() if indent else "  ", ensure_ascii=False) + "\n").encode("utf-8")
     try:
         doc, places = hooks(text)
-    except Cannot as exc:
-        doc, places = {}, str(exc)
-    if places != {h: p for h, p in want.items() if p} or _canon(_bare(doc)) != _canon(keys):
+    except Cannot:
+        doc, places = None, None
+    if places != want or _canon(doc) != _canon(joined):
         raise Cannot("cannot join %s: the written text does not read back as joined; door: put your text into the release's "
                      "file, commit, run again" % page)
+    return text
 
 
 # the door of a broken page, by the side that holds it
@@ -432,19 +367,18 @@ def merge_json(mine, base, theirs, keep_mine, page="the page"):
         except Cannot as exc:
             raise Cannot("%s, %s is no hook file: %s; door: %s" % (page, name, exc, door))
     (m, have), (b, was), (t, new) = read
-    clashes, tally = [], [0, 0]
+    clashes, tally, before = [], [0, 0], _canon(m)
     joined = _keys(m, b, t, (), clashes, tally)
     held = set()
     for group in _waiting(have, was, new):
-        held |= group
-        clashes.append(Clash(0, *(tuple("%s: %s" % (place_name(p), h) for h in sorted(group)
-                                        for p in sorted(_at(side, h).elements())) for side in (have, was, new))))
-    tally[0] += _moves(new, have, was, held)
-    tally[1] += _moves(have, new, was, held)
-    count = Counts(*tally, len(clashes))
+        held.update(group)
+        clashes.append(Clash(0, *(tuple("%s: %s" % (place_name(p), h) for h in group for p in sorted(side[h].elements()))
+                                  for side in (have, was, new))))
+    count = Counts(tally[0] + _moves(new, have, was, held), tally[1] + _moves(have, new, was, held), len(clashes))
     if clashes and not keep_mine:
         return Merged(None, tuple(clashes)), count
-    want = {h: _at(have if h in held or _at(new, h) == _at(was, h) else new, h) for h in {*have, *was, *new}}
-    text = _written(mine, t, joined, have, want)
-    _read_back(text, _bare(joined), want, page)
+    want = {h: have[h] if h in held or new[h] == was[h] else new[h] for h in {*have, *was, *new}}
+    want = {h: at for h, at in want.items() if at}
+    _settle(joined, t, collections.Counter((p, h) for h, at in want.items() for p in at.elements()))
+    text = mine if _canon(joined) == before else _written(mine, joined, want, page)
     return Merged(text, tuple(clashes)), count
```
