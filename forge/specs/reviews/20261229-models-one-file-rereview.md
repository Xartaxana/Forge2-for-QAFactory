# Re-review: the fixes to the models file, and the release 1.0.0 (t-11565ZSB)

Branch `w/t-11555ZSB` at 1beb4edb8; the fix diff is 772849808..1beb4edb8. Pull request 399: `all-green` SUCCESS on this commit.

branch: fit_with_fixes -- six small defects of the fixes or beside them, one patch. **None blocks the release 1.0.0.** N2 is better in 1.0.0: the update that makes `models.json` writes the wrong value once and no later update mends it.

## Verdict lines

- fixes of the first review (F1, F2, F3): fit -- all three in
- fixes of the outside verdict: fit_with_fixes -- N1 to N5
- pages (`forge/api.md`, `forge/docs/install.md`, `forge/CHANGELOG.md`): fit_with_fixes -- N6
- tests: fit -- see Q5

class completeness: axes walked: model line quoted, null, absent, key-shaped, dropped by the release; JSON and Markdown joins; first, second and repeated run; file with and without a manifest row; names of 15 and 16 letters; read-only file; unreadable file. Neighbours: `install.py::write_rows` beside `models.py::_write`, `start_project.py` beside `install.py`. Left out: see "Stays".

## A line per fix

First review:
- F1, Codex files join `lines`: fixed, `install.py::stayed`. Run on real builds: 1.0.0-alpha.1 with own models, this head, then a next release with new words in `scout.toml`: `1 lines come`, own model stays.
- F2, the door of a page with no model: fixed, `models.py::_broken_line`.
- F3, the lost subject: fixed, `forge/api.md`.

Outside verdict, part 1:
- 1, key in the default's note: fixed, `install.py::note_default`; the planted value is not in the output.
- 2, key as a field name: fixed, `models.py::LONG` in `parse`; 15 letters are printed, 16 are not. Neighbour open: N5.
- 3, file beside and mode: fixed, `models.py::_write`, `install.py::write_rows`. On Windows a residue: N4.
- 4, YAML words: the writing is fixed, `models.py::swapped`; the reading is not: N2.
- 5, a changed word beside the model: fixed, `install.py::judge_file`; it brought N1.
- 6, the default told again: fixed for a file with a manifest row, not for a page of the project's own: N3.
- 7, silent null: fixed in the update and the start, but for a file the start cannot read: N4.
- 8: no fix, rightly.

Outside verdict, part 2:
- 1, key to another service: fixed, `chat_gateway.py::fetch_reply`.
- 2, heartbeat: fixed, `Handler.beat`.
- 3: fixed with point 2. 5: as point 7.
- 6: fixed on the page.
- 4, 7: no fix, rightly.

## Marks of the Lead that I hold wrong

- Part 1, mark 6 ("told only while the release's version is another one"): not so for a page the project had before the forge. N3.
- Part 1, mark 4 ("real, fixed"): half. N2.
- The others hold. Part 1, 1 (the diff of a kept file): the run asks for a clean tree, so the value is in a commit already. Part 1, 8: `HEAD_MODEL` needs `---` as the first line and no closing line. Part 2, 4: `check` stays red and names both. Part 2, 7: the page says "put its own name there" and "in the main checkout".

## New findings

**N1. Does not block. A release that drops a model line takes the project's own model away, silently.** `install.py::judge_file`, the line that carries the project's model into both sides. Delivered `model: a`, project `model: x`, release with no model line: both sides now say `x`, so the join reads the drop as the release's change alone. Output: exit 0, `1 lines come, 0 are yours, 0 wait`, and the line is gone; `.claude/settings.json` does the same. At 772849808 the same input waited. No release drops a line today, but the changelog says that an update changes no model that the project names.

**N2. Does not block; better in 1.0.0. A page with `model: null` becomes the text `"null"` in `models.json`.** `models.py::_head`. YAML reads that line as no model. The update from alpha.1 wrote `"critic": "null"`, gave no note, and `check` said green, `0 left as they are`. After a turn to `api` and back, `apply` writes `model: "null"`, a model of that name (read from the code, not run). With the patch: `null`, the note, `1 left as they are`.

**N3. Does not block. The default's note is told on every run for a page of the project's own, and for a default that did not change.** `install.py::judge_file`: `since` is None for a file with no manifest row, so it always differs from the version. Own `.claude/agents/critic.md`, install, commit, run again: `the release's default model in ... is opus, yours stays ...`, then `the same version, nothing changed`. Second input: the update from alpha.1 told `gpt-6-luna` for the Codex scout, which alpha.1 had too; the page promises the note for a new default.

**N4. Does not block. Two leftovers of the error roads in `models.py`.** `_write` copies the read-only mark to its temporary file, and Windows then refuses to remove it: `apply` on a read-only `scout.md` stops rightly but leaves `.claude/agents/.forge-new-...`. `files_of` gives an unreadable or over-long file as "not there", so the start writes `null` with no word.

**N5. Does not block; older than the fixes. A key in capitals and digits pasted as `key_env` passes `check`, and `serve` prints it** in `key variable ... is unset or empty` (`models.py::_key_env`). The address of a service is left alone on purpose: a legal one may hold an account id of 32 letters.

**N6. Does not block. Two sentences and a count.** `forge/api.md` never says that a service name has at most 15 letters; a person who writes one of 16 meets only a pattern. "Where a key stands" claims too much: the gateway knows the keys it was started with alone. The count of `install.py` in `forge/mechanisms.json` says 797, `grep -c .` says 856.

### Patch for N1 to N6

```diff
diff --git a/forge/api.md b/forge/api.md
index 561172f62..4c0046580 100644
--- a/forge/api.md
+++ b/forge/api.md
@@ -61,7 +61,7 @@ log out.
 }
 ```
 
-What stands before the first slash names the service. The rest is the exact id that the service puts in its replies:
+What stands before the first slash names the service: at most 15 small letters, digits and `-`, a letter first. The rest is the exact id that the service puts in its replies:
 the gateway refuses a reply that names another. A service must speak Chat Completions. One service is fine too.
 The gateway serves the services that `api` names; another row of `services` waits unused. A role that is `null` in `claude` is `null` in `api` too.
 
@@ -90,7 +90,7 @@ ANTHROPIC_BASE_URL=http://127.0.0.1:8787 ANTHROPIC_AUTH_TOKEN=gateway-local clau
 The session takes the Lead's model from its settings; for an Architect session add `--model` with the Architect's id.
 The `export` line gives Claude Code's own small calls, if it makes any, to the scout's model. An id with no service in the
 file gets an error that names the services, and is sent nowhere. Each key goes to its own service alone: where
-a key stands in the text of a session, the gateway sends `<key>` in its place.
+one of these keys stands in the text of a session, the gateway sends `<key>` in its place.
 
 Before a session without the gateway, write `claude` for `in_use`, run `apply` and open a new terminal.
 
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 36e07d076..9628e2fae 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -90,7 +90,7 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "257 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "797 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "863 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "159 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
@@ -98,6 +98,6 @@
 {"id": "forge/secret-patterns.yaml", "protects": "no secret is committed", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "read at each commit", "pays": "whoever commits", "detector": "the commit hook refuses when it is absent", "skip": "the key `secret_patterns` names another"},
 {"id": "forge/tools/spend.py", "protects": "the owner's view of where tokens go", "origin": "an analysis of the transcripts that found a large fixed part in every request", "cost": "one full pass over the transcripts on request", "pays": "whoever asks for the page", "detector": "`test_spend.py` for the counting; nothing tells a wrong figure on real transcripts", "skip": "nothing owes its run"},
 {"id": "forge/project/models.json", "protects": "the model of every role stands in one file of the project.", "origin": "the same fact stood in twelve files of two hosts, and two could differ unseen; 29.12.2026.", "cost": "8 lines of data.", "pays": "the person who changes a model.", "detector": "the CI row `models`.", "skip": "the row is red when the file is gone or unsound."},
-{"id": "forge/tools/models.py", "protects": "a changed model reaches every file a host reads, and no other byte of it changes.", "origin": "the same.", "cost": "315 nonblank lines (grep -c .), 13 file reads per run.", "pays": "who runs it.", "detector": "`test_models.py`, in the CI job `tests`.", "skip": "a file changed by hand: the CI row `models` names it."},
+{"id": "forge/tools/models.py", "protects": "a changed model reaches every file a host reads, and no other byte of it changes.", "origin": "the same.", "cost": "318 nonblank lines (grep -c .), 13 file reads per run.", "pays": "who runs it.", "detector": "`test_models.py`, in the CI job `tests`.", "skip": "a file changed by hand: the CI row `models` names it."},
 {"id": "ci:models", "protects": "a role that runs on another model than the file says is named before the push.", "origin": "the same.", "cost": "CI time.", "pays": "who changes a model.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."}
 ]}
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 3bbfa9e91..9997ee538 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -761,6 +761,23 @@ def test_a_model_beside_a_changed_word(tmp_path):
     assert "sk-planted" not in out, out
 
 
+# expected from: forge/docs/install.md: a line both changed waits, a dropped model line too; the default is told while a release comes in
+def test_a_dropped_model_and_a_page_of_the_project(tmp_path):
+    project, new = str(tmp_path / "p"), str(tmp_path / "n")
+    scout, critic = (".claude/agents/%s.md" % name for name in ("scout", "critic"))
+    installed(project, {scout: role("a"), TOOL: GREEN}, lines=(scout,))
+    put(project, scout, role("x"))
+    put(project, critic, role("own"))
+    commit(project)
+    release(new, {scout: role(None), critic: role("b"), TOOL: GREEN}, "1.1.0", lines=(scout, critic))
+    code, out = run(project, new)
+    assert code == 1 and "waits: %s" % scout in out, out
+    code, out = write(project, new, "--keep-mine")
+    assert code == 0 and work(project)[scout] == role("x") and out.count("yours stays own") == 1, out
+    commit(project)
+    assert "default model" not in run(project, new)[1]
+
+
 # expected from: the models plan, section 5.1: a file joins `lines` under a project's own edit; the delivered text is this release's
 def test_an_edited_file_joins_lines(tmp_path):
     project, new, last = (str(tmp_path / name) for name in "pnl")
@@ -771,7 +788,7 @@ def test_an_edited_file_joins_lines(tmp_path):
     for folder, version, line in ((new, "1.1.0", "one"), (last, "1.2.0", "two")):
         release(folder, {config: toml("a", 'x = "%s"' % line), TOOL: GREEN}, version, lines=(config,))
         code, out = write(project, folder)
-        assert code == 0 and work(project)[config] == toml("own", 'x = "%s"' % line), out
+        assert code == 0 and work(project)[config] == toml("own", 'x = "%s"' % line) and "default model" not in out, out
         commit(project)
 
 
diff --git a/forge/tests/test_models.py b/forge/tests/test_models.py
index 36281f559..8ff3acc23 100644
--- a/forge/tests/test_models.py
+++ b/forge/tests/test_models.py
@@ -84,6 +84,7 @@ SK = "sk-planted"
     (put("services", SK, value={}), "looks like a key", SK),
     (put("claude", RUN, value="a"), "a long name, not printed", RUN),
     (put("services", "first", "key_env", value="abc-planted"), "first: key_env: must be a variable name", "abc-planted"),
+    (put("services", "first", "key_env", value="A" + RUN.upper()), "first: key_env: must be a variable name", RUN.upper()),
     (put("services", "Up", value={}), "a service name must be", None),
     (put("services", "first", "upstream", value="http://planted.example/v1"), "first: upstream must be https", "planted"),
     (put("services", "first", "upstream", value="https://u:planted@h/"), "first: upstream must be https", "planted"),
@@ -211,6 +212,8 @@ def test_files_of_reads_the_disk(tree):
     files = models.files_of(str(tree))
     assert json.loads(models.made(files))["claude"] == {**dict.fromkeys(models.ROLES, "old"), "scout": None}
     assert models.nulls(files) == []  # a file that is not there needs no word
+    write(tree, PAGE, " " * (project.LIMIT + 1))
+    assert len(models.nulls(models.files_of(str(tree)))) == 1
 
 
 @pytest.mark.parametrize("path, text, word", [
@@ -218,6 +221,7 @@ def test_files_of_reads_the_disk(tree):
     (models.REL, " " * (project.LIMIT + 1), "over %d bytes; door: mend that line" % project.LIMIT),
     (PAGE, None, "scout.md: is not there; door: bring it back from git, or write null for scout in the table claude"),
     (PAGE, "---\nname: s\n---\n", "scout.md: holds no model; door: write a model into it by hand, or write null for scout"),
+    (PAGE, "---\nmodel: null # why\n---\n", "scout.md: holds no model"),  # YAML's null
     (PAGE, "---\nmodel: a\nmodel: b\n---\n", "holds two model lines"),
     (PAGE, FORMS[".md"] % "sk-planted", "has (looks like a key, not printed)"),
 ])
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 8ba2976a4..70e3d176d 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -308,10 +308,22 @@ def replaced(path, act, mine, after):
     return "recorded" if after == mine else act, after
 
 
-def note_default(path, mine, kept, theirs, incoming, said):
-    """Said once, while the release is coming in; the project's value passed no judge, so it may be a key."""
+def sides(path, mine, kept, theirs):
+    """(kept, theirs) for a join, both with the project's model; a release that drops the model line changes it, so that line waits."""
+    if model_in(path, theirs) is None:
+        return kept, theirs
+    return carried(path, kept, mine), carried(path, carried(path, theirs, kept), mine)
+
+
+def incoming(old, new, release, proj):
+    """This run brings another text of the file than the one the project was given."""
+    return (proj.doc or {}).get("version") != release.doc["version"] and (old or {}).get("sha256") != (new or {}).get("sha256")
+
+
+def note_default(path, mine, kept, theirs, comes, said):
+    """Said once, while another text of the release is coming in; the project's value passed no judge, so it may be a key."""
     was, now, stays = (model_in(path, raw) for raw in (mine if kept is None else kept, theirs, mine))
-    if incoming and stays and now and now not in (was, stays):
+    if comes and stays and now and now not in (was, stays):
         said.notes.append("the release's default model in %s is %s, yours stays %s" % (path, now, models.shown(stays)))
 
 
@@ -324,14 +336,13 @@ def judge_file(path, old, new, release, proj, keep_mine, said):
         mine, tail = head_of(mine)
     act, after, row = verdict(old, new, mine, theirs)
     since = old and proj.doc["version"]
-    note_default(path, mine, kept, theirs, since != release.doc["version"], said)
+    note_default(path, mine, kept, theirs, incoming(old, new, release, proj), said)
     act, after = replaced(path, act, mine, after)
     if first_meeting(path, old, act, proj):
         mine, tail = whole, b""
         act, after, row = meet(path, whole, theirs, new, said)
     elif act == "edited" and old["sha256"] != new["sha256"] and old.get("by") and new.get("by") and kept is not None:
-        kept, theirs = (carried(path, raw, mine) for raw in (kept, carried(path, theirs, kept)))  # both sides name the project's model
-        act, after = join(path, mine, kept, theirs, keep_mine, said)
+        act, after = join(path, mine, *sides(path, mine, kept, theirs), keep_mine, said)
     elif act == "edited":
         act, row = "yours" if old["sha256"] != new["sha256"] else "edited", stayed(old, new, since)
     elif act == "absent":
diff --git a/forge/tools/models.py b/forge/tools/models.py
index 97efca330..a330b75ef 100644
--- a/forge/tools/models.py
+++ b/forge/tools/models.py
@@ -48,7 +48,7 @@ def _id(v):
 
 
 def _key_env(v):
-    if isinstance(v, str) and KEY_ENV.fullmatch(v):
+    if isinstance(v, str) and KEY_ENV.fullmatch(v) and not KEY.search(v):  # serve prints the name
         return ""
     return "must be a variable name of the form %s; the value is not printed" % KEY_ENV.pattern
 
@@ -149,6 +149,8 @@ def _head(raw):
         if not word:
             raise project.Broken("its model line is not one word")
         doc["model"] = word.group(1).strip("'\"")
+        if word.group(1).lower() in ("null", "~"):  # YAML's null, with no quotes, is no model
+            del doc["model"]
     return doc
 
 
@@ -234,13 +236,13 @@ def nulls(files):
 
 
 def files_of(root):
-    """{path: bytes or None} of the places on the disk."""
+    """{path: bytes or None} of the places on the disk; one that cannot be read is there and names no model."""
     files = {}
     for path in PLACES:
         try:
             files[path] = _read(root, path)
         except project.Broken:
-            files[path] = None
+            files[path] = b""
     return files
 
 
@@ -334,6 +336,7 @@ def _write(root, path, raw):
         shutil.copymode(target, part)
         os.replace(part, target)
     except OSError:
+        os.chmod(part, 0o600)  # Windows removes no read-only file
         os.remove(part)
         raise
 
```

replacement texts: N1 to N6 re-read; not re-read: none. A first form put `judge_file` over the complexity limit; this one does not. Run with the patch in a scratch clone: `test_models.py`, `test_install.py`, `test_install_joins.py` 202 passed, 2 skipped; `test_start_project.py` and `test_chat_gateway.py` passed with the first form, whose behaviour is the same; `ci.py --local --head HEAD` names no failed row, `crap` is not judged there for want of `coverage`. The five new or changed rows are red on the tools of this head. Inputs run: a join with a plain, an absent and a dropped model line, JSON too; an update from alpha.1 and its repeat.

## Standing questions

- Q1, fit to the spec: fit_with_fixes -- N1, N3.
- Q2, silent points: fit -- a refused name is masked, not guessed; a name that YAML could misread is quoted.
- Q3, seams: fit -- `standing`, `shown`, `files_of`, `nulls` have their readers; no caller of the old names is left (grep of `text_of(`, `_standing`, `models._shown` over tools, hooks and tests; the same grep finds the new `models.shown`).
- Q4, class: fit_with_fixes -- N2, N4, N5.
- Q5, tests: fit -- 64 test lines added for 53 code lines (`git diff --numstat`); each fix has a row, no duplicate; the POSIX mode row runs on CI. No row to cut.
- Q6, DUPLICATION AND CONSISTENCY: none found: the null note now has one author, `models.nulls`; `scrub` is reused.
- Q7, CODE QUALITY: none found: no function over 60 lines or 3 levels in the diff.
- Q8, line ends: fit -- no CR in the pages or `models.py`.
- Q9, ratchets: none raised; no baseline in the diff.
- Q10, VARIETY and invariants: fit -- no language, product or vendor is read.
- Q11, judgment in code: fit -- shape alone.
- Q12, one road: fit -- install and start share `models.nulls` and `models.made`.
- a factory node: n/a -- nothing under `factory/`.
- otherwise: fit -- an unknown model word passes as a name.

## Spot-checks

- **YAML**: 96,910 random legal ids of at most 7 characters, with the listed words, dates and numbers, written by `swapped` and read by PyYAML 6.0.3: every one came back as the same text.
- **The scrub**: a key holds only `[A-Za-z0-9._+/=-]`, so it cannot span a JSON quote, comma or brace. It changes a text wrongly only where a chosen key equals an ordinary word of 16 letters or more; not guarded, and I do not ask for it.
- **The pages for a person with the release alone**: the alpha.1 sentence of `install.md` matches the run; every file and command named in the new text exists in the built release.

## Stays, named

- A person's quotes, `model: "x" # old`, beside a release that changes the comment of that same line still wait. No role file of the forge has a comment on its model line.
- A bare number as a model in a person's page is read as its text and left as it stands.

## Probe

Tree C:/QAFactory/forge2-wt/t-11555ZSB, clean before and after; control: `test_models.py` with `test_chat_gateway.py` 147 passed, 1 skipped. No control run of `test_install.py` in that tree before mutant 3; it is green in the clone and on CI. Runner `forge/tools/mutate_once.py`, three runs.

| Mutant | Test | outcome |
|---|---|---|
| node 1, named in the first review: `if _doc(path, new) == want:` to `if True:` | `test_models.py::test_swapped` | killed, 3 rows |
| the request is sent unscrubbed | `test_chat_gateway.py::test_a_key_in_a_session_text_or_a_model_id_goes_nowhere` | killed |
| the delivered side does not carry the project's model | `test_install.py::test_a_model_beside_a_changed_word` | killed |

Not done: a real service, an interactive session, Linux by hand (CI ran it).

## Trail

- Whole: both verdicts, the fix diff, `models.py`, `api.md`, `install.md`, `roles.md`, `move-from-old-kit.md`. Part: `install.py`, `start_project.py`, `chat_gateway.py`, `rule_cuts.py`, `project.py`, `CHANGELOG.md`.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11565ZSB-1 (`head`, `base`, `bld`: clones; `rel-*`: releases; `p`, `q`, `e`: projects; `fix2.patch`: the patch above). The alpha.1 build is `rel-old` of t-11562ZSB-1.
