# Review of the build: no words registry in the release (t-11524ZSB)

Reviewed: w/t-11516ZSB at 645658a505791cea4ba3279ebccaf2e22daffbe3; closely N4 (`1c9c1fda0..645658a50`), as a sample N1 to N3 (merges 1566c47bb, 1c9c1fda0).
Decisions below are proposals; the fork in F2 is the Lead's.

node N4: blocker -- two edges of the dispatch are not met as written: a citation right after `\n` in a string passes both gates (F1), and a home whose git does not answer is green (F2)
nodes N1 to N3, sample: fit_with_fixes -- no id lost; one origin line under a wrong heading, one dated origin missing (F4), three dated words left in shipped tests (F5)
failure_class: spec (F1: the spec took `CITE_RE` as "every token of the id form"; F2: its state table orders `listed` where the dispatch says never green)

No release is wrong today: a fresh build holds 0 citations outside `forge/tests`, and F1 has no instance in the tree. Patches A to D mend all findings, applied together and run (see Trail).

## Findings

**F1. An id after an escape, or inside underscores, is not seen. Blocks.** `forge/tools/words.py::CITE_RE`; edge 2 ("whatever its form").
`(?<![\w-])` looks at raw text, so in a string literal of a tool or a JSON file the `n` of `\n` is a letter before the id, and `_` counts as a letter on both sides.
Witness, in a clone: `\nW-95` put into a printed string of `forge/tools/trail.py` and into `forge/batteries.json`: `words.py check` said `general files: 172 read, 0 citations`; `forge_build.py build` ended with a release of 177 files, and both lines stand in it. By the pure function `_W-390_` (markdown emphasis) and `W-390_x` are missed too.
Surface: the token's left and right border. Neighbours walked: brackets, tags, bold, slash, list, a hyphen after, NUL, CR, Latin-1, UTF-16 with a BOM are seen. Not seen and left: `w-390`, a non-breaking hyphen, `see-W-390` (a row of test_words asks for that: `FH-D-...` is no citation), UTF-16 without a BOM and UTF-32 (`text_lines` says so), an id in a file's name. No file of the tree holds one of these outside tests (searched case-insensitively over the built release; control: the same pattern hits `d-2122i` in `usage_line.py`).
Patch A. With it the home check stays at 2792 citations and 0 in general files, so no old text turns red.

**F2. Git does not answer at the home: exit 0. Blocks, by the dispatch's edge 6.** `forge/tools/words.py::held_back`.
Witness: live W-95 put into `CLAUDE.md` and into the evidence skill of a home clone; with git the check gives 2 red lines, with `ratchets.tracked` answering None it prints `listed: general files: git cannot list them, what they cite is not judged` and returns 0. None is also what a `git ls-files` over 30 s gives (`journal.git_text`), so a loaded machine reaches it.
The spec's state table (section 5) and N4 edge 8 order this; the dispatch says "cannot judge, never green". Patch A follows the dispatch: exit 2 where `.git` stands; a folder with no `.git` keeps the spec's `listed` line, since the old judges' rows live there. If the Lead holds to the spec, drop that hunk and its test lines.
The other states hold: before the first `git add` exit 2, `0 read`; an unreadable registry exit 2 in both gates; an absent one is said, and the check turns red on what rested on it.

**F3. The build's refusal names a file that is not the one to mend. Fix in the round, does not block.** `forge/tools/forge_build.py::uncited`.
A citation in `forge/project/page.md`, which `add` ships as `README.md`, is refused as `README.md:2`; the home has another `README.md` of its own, with no id on line 2. Patch B names the source, and the data file for the manifest.

**F4. Two origins. Fix in the round, does not block.** `forge/rule-origins.md`; edge 7.
The note of D-157CWD stands under `The eight steps and their documents`; its rule stands under the skill's first heading. The date 24.11.2026 that left the rule "Write only your dispatch's owns" of CLAUDE.md has no line, though the spec sends such a date there. Patch C.

**F5. Dated words of the owner in shipped tests. Fix in the round, does not block.** `forge/tests/test_words.py`, `test_hooks.py`, `test_journal_dispatch.py`: "owner's word 30.11.2026", "owner 08.12", "the owner's word of 24.12.2026". The head of `rule-origins.md` says a general file leans on none. Also in `test_words.py` a row's source still says `FH-D-12` where its data became `FH-D-1200`. Patch D. (`test_rule_cuts.py` holds one as made-up data of a rule page: stays.)

## Edges

| Edge | Verdict | Witness |
|---|---|---|
| 1 fresh release | fit | build of 177 files: 0 ids outside tests, no registry; `forge-words` is named only by tools that also serve the home, by `.gitattributes` and by `words.py --help`; the pages under `forge/docs`, the role files and the skills: 0 hits. The `promote` texts are N5's |
| 2 citation in a general file | not met: F1 | plain forms red in the check and refused by the build |
| 3 made-up and real ids in tests | fit | the row's list; the one-digit gap is said in `cites_record` and in the head of `rule-origins.md`. One-digit ids left in general tests are data |
| 4 a project with the release | fit | fresh install: check 0, add, show, resolve (live, superseded, unknown), a second supersession refused, search over two records; the board on port 8791 answered `/api/board`, took an answer to a question and wrote it as W-3KOB; an old registry kept by hand reads: `show W-85`, `superseded by W-887GCL` |
| 5 update from a release with the file | fit | built at 1c9c1fda0, installed, updated to a build of the head with its version raised in my clone: the delivered file `gone`, a changed one `yours now` and kept; `words`, `refs`, `worklist`, `ties`, `size`, `ci.py check`, `project` exit 0 in both. Under one version number the installer refuses, by its own rule |
| 6 states | not met: F2 | the other states above |
| 7 lost reasons | fit but F4 | below |
| 8 readers | fit | `VERBATIM`: 0 readers left; `general_files` of ties.py: one caller, changed; `general_cites`: two callers, both changed; `id_cause`: text by presence, both sides have a row; `serve.py`, `memory.py`, `journal.py`, `refs.py`, `install.py`, `landing.py` run or read with the file absent |

Edge 7, counted: 133 pairs (file, id) left the general files outside tests in the three diffs; every one has its id in a line of `rule-origins.md` keyed to that file (exact for ids of the form `W-n`/`D-n` with an optional three-letter tag). Opened as the sample of twenty: `mechanisms.json` W-575MQX, D-46HOU, W-574MQX, W-880CWD, W-852DJU; `words.py` D-46HOU; other-vendor W-798CWD; `COORDINATOR.md` W-210, D-36; `PRINCIPLES.md` W-431HOU; `worklist.py` W-576MQX, W-477JGZ; `refs.py` W-390; `memory.py` W-713VHO; `calibration.md` W-880CWD, W-853YTF, W-573WAS; `journal.py` W-390; `dispatch.py` D-4, W-779IMT. 40 new or changed notes: the first words of 39 stand under the heading they name, the fortieth is F4.

## Standing questions

Q1 spec: not fit -- F1, F2; the rest of section 5 and N4 as written; the CHANGELOG line dropped by the Lead's word.
Q2 silent points: fit -- the build names the first citation only, `design_findings` skipped when already read; both safe.
Q3 seams: fit -- additive; `project_files` gains one entry (CI row `ties`: `boundary: project_files + forge/forge-words.yaml`, the spec's own move).
Q4 class: axes and neighbours are under F1 and in the state list of F2.
class completeness: axis 1 walked -- check and build share `cites_in` and `decoded`, so patch A mends both; states walked: git silent, nothing added, registry absent, cut, file gone.
Q5 tests: fit -- the reports' red-before is a red of rows; expected values come from the spec; no duplicate row; 52 test lines to 105 of code. Patches add 5 lines to an existing row.
Q6 DUPLICATION AND CONSISTENCY: none found -- grep `parse_bytes(` over the tools gives `install.py` (disk bytes) and `forge_build.py::recorded` (a commit); one parser, no second reader of a commit's registry.
Q7 CODE QUALITY: none found -- the changed functions are under 60 lines and 3 levels; the ratchets are green on CI.
Q8 hygiene: fit -- LF kept, no carriage return in the patches.
Q9 ratchets: no `narrowed:` line and no raise.
Q10 architecture, VARIETY: F2 is an unknown read as a pass; no other touched reader is starved.
Q11 judgment in code: fit -- code judges the form and the presence of an id.
Q12 one road: fit -- nothing of factory/ touched, no name of a language or project in a shared mechanism.
otherwise: an unnamed file kind (a page brought by `add`, the manifest) is judged by form; the case tried is F3.
docs: `forge/docs/README.md` and `memory.md` read against the diff: true.
similar, friction of the report: hold.

probe: 3 runs in a clean clone at the head, control `test_words.py` 187 passed. 1) `\d\d` to `\d` in `cites_record`: the row fails by its assertion (4 citations for 3). 2) invalid, my old text did not match. 3) an unreadable registry let through in `recorded`: the row of the build fails by its assertion. My filter cut the `outcome:` lines of 1 and 3; the FAIL texts and the clean status after them are what I read.

## Patches

Independent of each other, each passes `git apply --check` at the reviewed head; the row in A and the row in B change with their code.

A (F1, F2):

```diff
diff --git a/forge/tools/words.py b/forge/tools/words.py
index ab7964f5..eb0424e8 100644
--- a/forge/tools/words.py
+++ b/forge/tools/words.py
@@ -17,7 +17,7 @@ history, at its home; only this module joins them. At the home a general file ci
 ship: a release carries neither.
 
 Exit: check 0 green (`listed:` lines are for the owner, never red), 1 red, 2 cannot judge (registry unreadable or absent,
-or a BOOT `plan` line whose page, plan_page of the data file, cannot be read);
+or a BOOT `plan` line whose page, plan_page of the data file, cannot be read, or at the home git lists no general file);
 add 0 written, 1 registry busy, 2 refused;
 promote 0 done, dry run or nothing to move, 1 busy, 2 refused or cannot judge. Importable: resolve_id(root, id) (B20), plan_key_ok(root, key, page) (B13: the one
 resolver of `plan <h>[.<n>]` keys). Two residuals, known: a paraphrase entered as words is not detectable by code (the
@@ -98,7 +98,8 @@ def refusal_text(problems):
 
 
 # N1: an id-like token is judged by journal.id_form; a malformed one (a two-letter tag) is red, never skipped unseen
-CITE_RE = re.compile(r"(?<![\w-])([WD])-([1-9][A-Za-z0-9]*)\b")
+# an id after an escape of a string (the n of a line feed) or inside underscores is an id too
+CITE_RE = re.compile(r"(?:(?<![^\W_])(?<!-)|(?<=\\[nrt]))([WD])-([1-9][A-Za-z0-9]*)(?![^\W_])")
 CASE_W_RE = re.compile(r"\(case:\s*(W-[^)]*)\)")
 # N9 (K-h): the one state line is a pointer to the work list; its text is the Architect's, an edit of it needs a new STATE_LINE
 STATE_LINE = "state: order, milestones and priority of work -- forge/worklist.yaml"
@@ -783,6 +784,8 @@ def held_back(root, halves, cfg):
         return set(), [], []
     got = general_cites(root, cfg, set(by_id(joined(halves))))
     if got is None:
+        if os.path.lexists(os.path.join(root, ".git")):  # a repository whose git does not answer: its files are not judged
+            raise CannotJudge("general files: git cannot list them (door: run git ls-files here and mend what it says)")
         return set(), [], ["general files: git cannot list them, what they cite is not judged"]
     read, cites = got
     if not read:  # git lists nothing where nothing is added yet: no file judged is no green
diff --git a/forge/tests/test_words.py b/forge/tests/test_words.py
index 90772f3b..1e83321f 100644
--- a/forge/tests/test_words.py
+++ b/forge/tests/test_words.py
@@ -812,12 +812,17 @@ def test_add_numbers_over_both_files_and_writes_the_projects(tmp_path):  # expec
 
 
 def test_a_general_file_citing_a_record(tmp_path):  # expected from: the no-words-registry spec, section 5 and N4 edges 1 to 9
-    files = {"CLAUDE.md": "W-402KQZ", ".claude/skills/s/SKILL.md": "W-1", "forge/tests/t.py": "W-1 W-401KQZ W-402KQZ",
+    files = {"CLAUDE.md": "W-402KQZ", ".claude/skills/s/SKILL.md": "_W-1_", "forge/tests/t.py": "W-1 '\\nW-401KQZ' W-402KQZ",
              "forge/project/ROLES.md": "W-402KQZ"}
     root = two(tmp_path, [FORGE, rec(401, id="W-401KQZ")], [], files)
     old = "CLAUDE.md:1: W-402KQZ no such record"
     code, out = run(root, "check")
     assert code == 1 and "git cannot list them" in out and old in out, out
+    with open(os.path.join(root, ".git"), "w") as fh:  # a repository git cannot read
+        fh.write("x")
+    code, out = run(root, "check")
+    assert code == 2 and "cannot judge: general files: git cannot list them" in out, out
+    os.remove(os.path.join(root, ".git"))
     _git(root, "init", "-q")
     code, out = run(root, "check")
     assert code == 2 and "cannot judge: general files: 0 read" in out, out
```

B (F3):

```diff
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index 09d1477c..199cebf5 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -255,7 +255,7 @@ def test_a_record_cited_in_the_release(home, tmp_path, capsys):
     for files, code, names in (
             ({words.FORGE_REG: words.render([{"id": "W-401KQZ"}])}, 1, "forge/tests/test_bread.py:1: W-401KQZ: a general file"),
             ({words.FORGE_REG: "{"}, 2, words.FORGE_REG + ":1: broken syntax"),
-            ({words.FORGE_REG: None, "forge/project/page.md": "\nW-402KQZ\n"}, 1, "README.md:2: W-402KQZ: a general file")):
+            ({words.FORGE_REG: None, "forge/project/page.md": "\nW-402KQZ\n"}, 1, "forge/project/page.md:2: W-402KQZ: a general file")):
         commit(home, files)
         got, out, err = build(capsys, home, tmp_path / "out")
         assert (got, out) == (code, "") and names in err and "; door: " in err and not (tmp_path / "out").exists(), err
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index 2006f4a4..74c4d37d 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -233,11 +233,12 @@ def recorded(root, commit, tree):
     return known
 
 
-def uncited(files, known):
-    """No file of a release cites a record: it ships none. Judged over what is written, since `add` brings project files in."""
+def uncited(files, known, sources):
+    """No file of a release cites a record: it ships none. Judged over what is written, since `add` brings project files in;
+    sources: {path: the file at the home it is made from}, the one to mend."""
     for path, _, raw, _ in files:
         for _, line, rid in [] if ratchets.is_binary(path) else words.cites_in(path, words.decoded(raw), known):
-            raise refuse("%s:%d: %s: a general file cites no record" % (fb.shown(path), line, rid), words.CITE_DOOR)
+            raise refuse("%s:%d: %s: a general file cites no record" % (fb.shown(sources.get(path, path)), line, rid), words.CITE_DOOR)
 
 
 def shaped(path, raw):
@@ -373,7 +374,7 @@ def build(root, out, without=(), checkout=None, publishing=True):
     parts = [{key: part[key] for key in ("id", "gives", "keys")} for part in data["parts"] if part["id"] not in without]
     top = {"schema": release_manifest.SCHEMA, "version": version, "source": commit, "digest": digest, "parts": parts}
     files.append((release_manifest.MANIFEST, False, release_manifest.rendered(top, listing), "core"))
-    uncited(files, recorded(root, commit, tree))
+    uncited(files, recorded(root, commit, tree), {release_manifest.MANIFEST: DATA, **{add["to"]: add["from"] for add in data["add"]}})
     said = ["version %s, commit %s, %d files, parts: %s"
             % (version, commit[:12], len(files), ", ".join(part["id"] for part in parts) or "none, the core alone")]
     dirty = left_out(root, commit, own, {DATA, project.REL, *(add["from"] for add in data["add"])})
```

C (F4):

```diff
diff --git a/forge/rule-origins.md b/forge/rule-origins.md
index 71689fdf..72d958a7 100644
--- a/forge/rule-origins.md
+++ b/forge/rule-origins.md
@@ -30,6 +30,7 @@ carry: FR-59, FR-66, FR-68, FR-70, FR-71, FR-76, FR-79, FR-84, FR-86, FR-87, FR-
 - "Session start prints now, last" (case: FH-1007, FH-4151)
 - "For work on the product, read" (case: plan 8)
 - "An optional hand-back line `snag" (case: plan record 25.11.2026 22:20; B11)
+- "Write only your dispatch's owns" (case: owner 24.11.2026)
 - "A task that does not" (case: S9, dev1.jsonl:5031)
 - "A writing or parallel dispatch" (case: FR-239, FR-243)
 - "Read the repo freely beyond" (case: FR-242)
@@ -415,7 +416,7 @@ carry: FS-37, FS-38, FS-39, FS-45, FS-48
 
 - "A product preference, a priority" (case: W-576MQX)
 
-## .claude/skills/idea-goal/SKILL.md::The eight steps and their documents
+## .claude/skills/idea-goal/SKILL.md::idea-goal: the goal document of a new idea (steps 1-4)
 
 - "The deliverable is ONE file," (case: D-157CWD)
 
```

D (F5):

```diff
diff --git a/forge/tests/test_words.py b/forge/tests/test_words.py
index 90772f3b..1e83321f 100644
--- a/forge/tests/test_words.py
+++ b/forge/tests/test_words.py
@@ -133,7 +133,7 @@ CHECK = [  # (records, files, exit, fragments in the output, expected from)
     (b'{"schema": "words/2",\n"records": []}\n\xff', {}, 2, ["owner-words.yaml:3: not UTF-8"], "card B3 edge: non-UTF-8 names the line"),
     (b"[]", {}, 2, ["not a words/2 registry"], "card B3 edge: schema"),
     (b'{"schema": "words/1", "records": []}\n', {}, 2, ["not a words/2 registry"], "t-2010 M3: a wrong schema on a dict"),
-    ([FORGE], {"CLAUDE.md": "(case: W-1, see FH-D-1200)"}, 0, ["1 citations"], "t-2010 B3-1: FH-D-12 is no citation"),
+    ([FORGE], {"CLAUDE.md": "(case: W-1, see FH-D-1200)"}, 0, ["1 citations"], "t-2010 B3-1: FH-D-1200 is no citation"),
     ([FORGE], {"CLAUDE.md": "(case: W-1)", "forge/delivered/CLAUDE.md.txt": "(case: W-9996XYZ)"}, 0, ["1 citations"],
      "phase 3 spec, section 7: a kept text repeats a judged page"),
     ([FORGE], {"CLAUDE.md": "(case: W-1; old D-0056)"}, 0, ["1 citations"], "t-2010 B3-1: D-0056 is no citation"),
@@ -204,7 +204,7 @@ BAD = [  # (mutation of a valid word record, fragment of the refusal, expected f
     ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "boss", "rests_on": [], "words": None},
      "decided_by 'boss' is not one of owner, lead, architect", "card B3 decision fields"),
     ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "architect", "rests_on": ["W-1"], "words": None,
-      "scope_by": "architect"}, None, "card B3: the Architect decides and names the scope (owner's word 30.11.2026)"),
+      "scope_by": "architect"}, None, "card B3: the Architect decides and names the scope"),
     ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "lead", "rests_on": ["W-1"], "words": None,
       "open": "x", "scope_by": "lead"}, None, "card B3: a decision resting on an existing word is accepted"),
     ({"id": "D-2", "kind": "decision", "text": "t", "decided_by": "lead", "rests_on": [], "words": None}, "rests_on is empty and basis",
diff --git a/forge/tests/test_hooks.py b/forge/tests/test_hooks.py
index c69783f2..1fe1ff6a 100644
--- a/forge/tests/test_hooks.py
+++ b/forge/tests/test_hooks.py
@@ -1496,7 +1496,7 @@ def test_cut_markers_count_and_command():
     assert "on 2 cards" in out and "view --for owner" in out and all(len(x) <= 120 for x in out.splitlines() if "[cut" in x)
 
 
-# t-9658 (owner 08.12): the `where to look` block stands on every source, never cut, <= 10 lines and 1000 B; the emitted text stays
+# t-9658: the `where to look` block stands on every source, never cut, <= 10 lines and 1000 B; the emitted text stays
 # under CAP 9500 (margin under the harness's 10,000-character stdout cap); a cut list keeps its count-and-command marker
 def test_where_to_look_block_never_cut(tmp_path):
     root = mkroot(tmp_path, ci=False)
diff --git a/forge/tests/test_journal_dispatch.py b/forge/tests/test_journal_dispatch.py
index c7d02668..e697a6be 100644
--- a/forge/tests/test_journal_dispatch.py
+++ b/forge/tests/test_journal_dispatch.py
@@ -178,7 +178,7 @@ def test_second_reject_needs_a_mark(tmp_path, capsys, prior, cause, note, code):
     assert code == 0 or [m in out for m in both] == [len(prior) < 2 or prior[1] == TOOL] * len(both)
 
 
-# expected from: the owner's word of 24.12.2026 on L-634EVD (the journal counts the attempt); tooling rejects are no attempt, and the
+# expected from: L-634EVD, the journal counts the attempt; tooling rejects are no attempt, and the
 # ceiling of COORDINATOR.md, Escalation, counts a task's rejects over an accept or an escalation too
 @pytest.mark.parametrize("prior, cause, want", [([], "spec", 1), ([SPEC], "capability", 2), ([TOOL], "spec", 1), ([SPEC], "tooling", None),
                                                 ([SPEC, ("escalated", None), SPEC], "spec", 3)])
```

replacement texts: A, B, C, D re-read; not re-read: none. Inputs traced by a run: an id after `\n`, `\t`, in underscores, plain, `FH-D-1200`, `D-0056`; no `.git`, a broken `.git`, nothing added, added; an `add` page, a test file, a cut registry.

## Trail

- Read whole: the spec, the N4 report, `words.py`; `forge_build.py` lines 1 to 460; the N4 diff; the N1 to N3 diffs of the named general files; heads and touched sections of `rule-origins.md`.
- Mechanical layer: attached; CI of pull request 391 at the reviewed head: all rows SUCCESS, `all-green` with them.
- Verification after the last edit, all four patches on the head: `test_words.py` and the build's citation row `188 passed in 41.92s`; `words.py check` `general files: 172 read, 0 citations`. Before a last edit of one docstring line: 245 passed over `test_words.py` and the refusal, citation and prove rows of `test_forge_build.py`; `lint_ratchet`, `ties --home`, `size_ratchet`, `rule_cuts`, `refs` exit 0.
- In the fresh project: `test_words.py`, `test_ties.py` 208 passed.
- Not run: the whole suite, `prove`, a browser on the board, Linux and macOS.
- Not checked: whether each new reason says what its record says (the spec's review judged it).
