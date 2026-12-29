# Re-review of the build: no words registry in the release (t-11529ZSB)

Reviewed: the fix diff `645658a50..d69094058` of w/t-11516ZSB, nothing else. Decisions below are proposals.

fix diff: fit_with_fixes -- F1 to F5 closed as they were reported; four new findings (R1 to R4), none blocks, all four mended by patches E, F, G
blocking: 0

## F1 to F5

- F1: closed -- `\nW-95` in a comment of `forge/tools/trail.py`: `words.py check` red at line 165, `forge_build.py build` refuses; `_W-390_` and `W-390_x` are read. Other escapes: R1.
- F2: closed -- with `.git` a file that points nowhere, and with no git on PATH: exit 2, `cannot judge: general files: git cannot list them`. A home folder with no `.git` at all still ends 0 with a `listed:` line, as the first review's patch meant. If the ruling "never green" covers that folder too, this part is open and the Lead's to say.
- F3: closed for an added page -- `forge/project/first-page.md:39`, `forge/project/LICENSE:22`; for a plain file its own path and line. The manifest: R2.
- F4: closed -- the note stands under the skill's first heading, where its rule stands (line 8 of the skill, before the first `##`); the line for "Write only your dispatch's owns" stands under `CLAUDE.md::Worker duties`.
- F5: closed -- the three dated words and `FH-D-12` are gone; a search of `forge/tests/*.py` for an owner's word with a day of 11 or 12.2026 leaves the made-up data of `test_rule_cuts.py` and an input row of `test_hooks.py`.

## New findings

**R1. Only three escapes are seen. Fix in the round, does not block (no instance in the tree).** `forge/tools/words.py:102`, `CITE_RE`.
The comment above says "an id after an escape of a string"; the pattern knows `\n`, `\r`, `\t`. Witness: `r"\bW-95\b"` and `"\u201cW-95"` appended to `forge/tools/trail.py`: check says `172 read, 0 citations`, the build ends with a release of 177 files. `\b` before an id is the usual form of a search pattern. Also missed: `\f \v \a \0 \x1b`. Patch E.
Surface: the left border of the token. Left and named: a colour code (`\033[1mW-95`), `%20W-95`, an id glued to a letter or a digit.

**R2. A citation in the manifest is refused at a line that is not the data file's. Fix in the round, does not block.** `forge/tools/forge_build.py:377`.
The manifest's own line number is printed under the data file's name. Witnesses: an id in the `gives` of the part `other-vendor`, which stands on line 9 of `forge/forge-build.json`, is refused as `forge/forge-build.json:1`; a file named `forge/docs/W-95.md` is refused as `forge/forge-build.json:53`, a file with nothing to mend. No row covered the manifest. Patch F names both causes and no line.

**R3. The exit text claims more than the code does. Fix in the round, does not block.** `forge/tools/words.py:20`: "or at the home git lists no general file" is exit 2 only where a `.git` stands. In patch E.

**R4. A sentence made false by the fix. Fix in the round, does not block.** `forge/tools/worklist.py:1894`, `whole_id`: "words.CITE_RE's guard on both sides"; `CITE_RE` now reads an id inside underscores, `whole_id` does not. Its behaviour should stay: a card's id in a file name such as `L-70_x` is no mention. Patch G, the sentence only.

## Edges

1. The id pattern: fit but R1. Old against new over all 11696 tracked files: 12 new matches, 0 lost; 8 in reviews and archive, 1 in a spec, 3 in the made-up rows of the two tests. Each is a real token of the id form, none a text that was no citation. Beside a hyphen on the left, a letter (Latin, Cyrillic, accented) or a digit: no match, as before; a hyphen on the right: a match, as before; both ends of a line: matched.
2. The readers: fit. `line_findings`, `exist_findings`, `boot_line`, `cites_in`, `named_ids`, all in `words.py`, call `CITE_RE`; no other file does. The home check stays at 2792 citations, 0 in general files.
3. The states: fit. Linked worktree (`.git` a file): exit 0, 172 read. An inherited `GIT_DIR` that points nowhere: exit 0, 172 read. `promote --cited` keeps its own exit 2.
4. The build's refusal: fit but R2.

## Standing questions

Q1 spec: fit but R1, R2. Q2 silent points: fit, exit 2 is the safe way. Q3 seams: fit, additive.
Q4 class completeness: left border of the token walked (R1); neighbour patterns: `whole_id` (R4), `memory.py` `RECORD_ID` (counts ids of a transcript, judges nothing) and `refs.py` `LIST_ID` (L ids, outside this rule): unchanged.
Q5 tests: fit -- all three mutants die by the row's assertion; no new row is a duplicate. Patches E and F change two rows and add two lines; both rows are red on the reviewed code by their assertions.
Q6 DUPLICATION AND CONSISTENCY: none found: grepped `CITE_RE`, `(?<!` over the tools and hooks.
Q7 CODE QUALITY: none found: three small hunks read, no function over 60 lines or 3 levels touched.
Q8 hygiene: fit, no carriage return in the patches. Q9 ratchets: no raise in the diff.
Q10 VARIETY: an unknown (git silent) is no longer read as a pass. Q11: fit, code judges form only.
Q12 one road: fit, nothing of factory/ touched, no project or language named in a shared mechanism.
otherwise: the new choice is the list of escapes; the case it does not name is R1.

probe: 3 runs of `mutate_once.py` in a clean clone at the head, control of both rows `2 passed`. 1) the escape branch dropped from `CITE_RE`: `outcome: killed`. 2) the `.git` test in `held_back` made false: `outcome: killed`. 3) `sources.get(path, path)` back to `path`: `outcome: killed`. Status printed nothing after each.

## Patches

Independent of each other; each applies at d69094058.

E (R1, R3):

```diff
diff --git a/forge/tests/test_words.py b/forge/tests/test_words.py
index 1e83321f9..033f2f5ab 100644
--- a/forge/tests/test_words.py
+++ b/forge/tests/test_words.py
@@ -812,8 +812,8 @@ def test_add_numbers_over_both_files_and_writes_the_projects(tmp_path):  # expec
 
 
 def test_a_general_file_citing_a_record(tmp_path):  # expected from: the no-words-registry spec, section 5 and N4 edges 1 to 9
-    files = {"CLAUDE.md": "W-402KQZ", ".claude/skills/s/SKILL.md": "_W-1_", "forge/tests/t.py": "W-1 '\\nW-401KQZ' W-402KQZ",
-             "forge/project/ROLES.md": "W-402KQZ"}
+    files = {"CLAUDE.md": "\\bW-402KQZ\\b", ".claude/skills/s/SKILL.md": "_W-1_", "forge/tests/t.py": "W-1 '\\nW-401KQZ' W-402KQZ",
+             "forge/project/ROLES.md": "\\u2014W-402KQZ"}
     root = two(tmp_path, [FORGE, rec(401, id="W-401KQZ")], [], files)
     old = "CLAUDE.md:1: W-402KQZ no such record"
     code, out = run(root, "check")
diff --git a/forge/tools/words.py b/forge/tools/words.py
index eb0424e8d..ec8cc036e 100644
--- a/forge/tools/words.py
+++ b/forge/tools/words.py
@@ -17,7 +17,7 @@ history, at its home; only this module joins them. At the home a general file ci
 ship: a release carries neither.
 
 Exit: check 0 green (`listed:` lines are for the owner, never red), 1 red, 2 cannot judge (registry unreadable or absent,
-or a BOOT `plan` line whose page, plan_page of the data file, cannot be read, or at the home git lists no general file);
+or a BOOT `plan` line whose page, plan_page of the data file, cannot be read, or at the home, with a .git, git lists no general file);
 add 0 written, 1 registry busy, 2 refused;
 promote 0 done, dry run or nothing to move, 1 busy, 2 refused or cannot judge. Importable: resolve_id(root, id) (B20), plan_key_ok(root, key, page) (B13: the one
 resolver of `plan <h>[.<n>]` keys). Two residuals, known: a paraphrase entered as words is not detectable by code (the
@@ -98,8 +98,8 @@ def refusal_text(problems):
 
 
 # N1: an id-like token is judged by journal.id_form; a malformed one (a two-letter tag) is red, never skipped unseen
-# an id after an escape of a string (the n of a line feed) or inside underscores is an id too
-CITE_RE = re.compile(r"(?:(?<![^\W_])(?<!-)|(?<=\\[nrt]))([WD])-([1-9][A-Za-z0-9]*)(?![^\W_])")
+# an id after an escape of a string or a pattern (one letter or 0, x and 2 hex digits, u and 4) or inside underscores is an id too
+CITE_RE = re.compile(r"(?:(?<![^\W_])(?<!-)|(?<=\\[A-Za-z0])|(?<=\\x[0-9A-Fa-f]{2})|(?<=\\u[0-9A-Fa-f]{4}))([WD])-([1-9][A-Za-z0-9]*)(?![^\W_])")
 CASE_W_RE = re.compile(r"\(case:\s*(W-[^)]*)\)")
 # N9 (K-h): the one state line is a pointer to the work list; its text is the Architect's, an edit of it needs a new STATE_LINE
 STATE_LINE = "state: order, milestones and priority of work -- forge/worklist.yaml"
```

F (R2):

```diff
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index 199cebf50..59489d1ef 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -255,7 +255,9 @@ def test_a_record_cited_in_the_release(home, tmp_path, capsys):
     for files, code, names in (
             ({words.FORGE_REG: words.render([{"id": "W-401KQZ"}])}, 1, "forge/tests/test_bread.py:1: W-401KQZ: a general file"),
             ({words.FORGE_REG: "{"}, 2, words.FORGE_REG + ":1: broken syntax"),
-            ({words.FORGE_REG: None, "forge/project/page.md": "\nW-402KQZ\n"}, 1, "forge/project/page.md:2: W-402KQZ: a general file")):
+            ({words.FORGE_REG: None, "forge/docs/W-402KQZ.md": "x"}, 1,
+             "refused: a part in forge/forge-build.json or the name of a file: W-402KQZ: a general file"),
+            ({"forge/project/page.md": "\nW-402KQZ\n"}, 1, "forge/project/page.md:2: W-402KQZ: a general file")):
         commit(home, files)
         got, out, err = build(capsys, home, tmp_path / "out")
         assert (got, out) == (code, "") and names in err and "; door: " in err and not (tmp_path / "out").exists(), err
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index 74c4d37d7..59a0f24e0 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -235,10 +235,13 @@ def recorded(root, commit, tree):
 
 def uncited(files, known, sources):
     """No file of a release cites a record: it ships none. Judged over what is written, since `add` brings project files in;
-    sources: {path: the file at the home it is made from}, the one to mend."""
+    sources: {path: the file at the home it is made from}, the one to mend. The manifest repeats the parts and every file's name."""
     for path, _, raw, _ in files:
         for _, line, rid in [] if ratchets.is_binary(path) else words.cites_in(path, words.decoded(raw), known):
-            raise refuse("%s:%d: %s: a general file cites no record" % (fb.shown(sources.get(path, path)), line, rid), words.CITE_DOOR)
+            where = "%s:%d" % (fb.shown(sources.get(path, path)), line)
+            if path == release_manifest.MANIFEST:  # its line numbers are of no file at the home
+                where = "a part in %s or the name of a file" % DATA
+            raise refuse("%s: %s: a general file cites no record" % (where, rid), words.CITE_DOOR)
 
 
 def shaped(path, raw):
@@ -374,7 +377,7 @@ def build(root, out, without=(), checkout=None, publishing=True):
     parts = [{key: part[key] for key in ("id", "gives", "keys")} for part in data["parts"] if part["id"] not in without]
     top = {"schema": release_manifest.SCHEMA, "version": version, "source": commit, "digest": digest, "parts": parts}
     files.append((release_manifest.MANIFEST, False, release_manifest.rendered(top, listing), "core"))
-    uncited(files, recorded(root, commit, tree), {release_manifest.MANIFEST: DATA, **{add["to"]: add["from"] for add in data["add"]}})
+    uncited(files, recorded(root, commit, tree), {add["to"]: add["from"] for add in data["add"]})
     said = ["version %s, commit %s, %d files, parts: %s"
             % (version, commit[:12], len(files), ", ".join(part["id"] for part in parts) or "none, the core alone")]
     dirty = left_out(root, commit, own, {DATA, project.REL, *(add["from"] for add in data["add"])})
```

G (R4):

```diff
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index e6d4f75b3..53d3548a2 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -1891,7 +1891,7 @@ def flat(value):
 
 
 def whole_id(rid, text):
-    """words.CITE_RE's guard on both sides, a slash too: L-70 is not in L-701, t-L-70 or a/L-70/b."""
+    """Whole on both sides, an underscore and a slash guard too: L-70 is not in L-701, t-L-70, L-70_x or a/L-70/b."""
     return re.search(r"(?<![\w/-])%s(?![\w/-])" % re.escape(rid), text) is not None
 
 
```

replacement texts: E, F, G re-read; not re-read: none. Traced by a run: an id after `\b`, `\n`, `\u201c`, in underscores; a part's text, a file's name, an added page, a plain file; the unpatched head builds, and so does the patched one. By the pure pattern: E against the reviewed `CITE_RE` over 11696 tracked files gives 0 differences, so no old text turns red.

## Trail

- Read: the first review, `words.py` whole, the fix diff, `forge_build.py` from `general_of` to `build` in parts, `ratchets.tracked`, `worklist.py` around `whole_id`, the two changed tests.
- Verification after the last edit, E, F and G together: `test_words.py` and the citation row of `test_forge_build.py`: `188 passed in 37.37s`; the same with the rows of `test_forge_build.py` picked by `-k "test_words or cited or refused or lines or build"`: `273 passed in 292.80s`; `words.py check`: `general files: 172 read, 0 citations`.
- `size_ratchet` over the patches: I read its last 4 lines only, no red in them; `lint_ratchet --base` said it has no baseline there: not judged.
- Mechanical layer: `244 passed` and `ci.py --local --head HEAD` with no FAIL row are the dispatch's words; I did not rerun them.
- Not run: the whole suite, `prove`, Linux and macOS. The clones are removed.
