# Review of two fixes: the board's language, the diagram tool's paths (t-11442ZSB)

Reviewed: `e85335aff` and `c090e4fca` in the tree `1a9246b06`.

t-11434ZSB fixes: fit_with_fixes -- two low faults, mended by the patch below. Nothing blocks.

## Findings

**1. Low, fix before merge. `fetch` makes a stray folder when the repository's name is not UTF-8.** `forge/tools/diagrams.py:147`.
Input: Linux, a repository in `/tmp/caf\xe9` (one Latin-1 byte), `diagrams.py fetch`.
Output (traced): `git_text` has already turned the byte into U+FFFD, so the library goes to a new folder, `/tmp/caf\xef\xbf\xbd/.git/forge/`. Under an ASCII locale the code before `c090e4fca` failed instead; under a UTF-8 locale it already did this.
Same line, Windows with `PYTHONLEGACYWINDOWSFSENCODING=1`: a Cyrillic folder was found before the fix and is not found now (measured).
Fix: re-read the bytes only off Windows; refuse a folder that is not there.

**2. Low, fix before merge. One sentence of `board.md` is no longer exact.** `forge/docs/board.md:47`.
It says the screen is Russian when the data file cannot be read. An open English page now stays English. Fix: "cannot be read when the page opens".

**Note, the Lead's choice.** `en-CA` gives 2026-12-05 in Edge 159, Chromium 158 and Node 26. From memory (estimate, not verified), browsers of about 2023 wrote en-CA month first. `sv-SE` gives the same form in these three.

## Edges

- 1 first verdict's findings: fit -- 1 to 6 are fixed. Four of the five files have the blob ids of that patch; `texts.json` differs from it by the `meta.locale` line alone.
- 2 failed reads: fit -- `en` and `ru`, `project.json` and `worklist.yaml` cut to `{`. An open page changes only its notice. A first load has its words: Russian for a cut `project.json`, else the project's language. Once mended, both pages equal a good one.
- 3 date and search: fit -- "Last calibration 2026-12-23 · next 2026-12-30". Lower-casing under en-CA, en-GB and ru-RU is equal for every single code point (Node 26); 11 search words gave equal card lists under en-CA and en-GB over 763 cards.
- 4 `board.md`: fit_with_fixes -- finding 2; the rest is clear and agrees with `project.py::_language`.
- 5 `diagrams.py`: fit_with_fixes -- finding 1. By the ASCII codec with `surrogateescape`, a Cyrillic path opens and prints its own bytes; a page argument `caf\xe9.md` does too. A path inside an operating system error still prints as `\udc..` escapes. Windows is otherwise unchanged. Only Linux can show that Python picks that codec: CI did, the same test red in run 52357832194 and the suite green in 52360394115.

## Standing questions

- Q1, Q2: fit_with_fixes -- findings 1, 2. Q3, Q4, Q8, Q10, Q11, Q12: fit -- LF kept, `says_russian` still the one reader.
- Q5 tests: fit -- the new rows on `ff3981d08`: 5 failed, 40 passed.
- Q6: none found: grep of `git-common-dir|show-toplevel` over forge's Python files. Q7: none found: both diffs read whole.
- Q9: not judged -- `1a9246b06` has no CI run; run 52360394115 is of `6d6bc5cbe`, with the same `diagrams.py`. Request to the Lead: a run of this branch.
- factory lines: no `factory/` file.

class completeness: a path named by git (Cyrillic, one bad byte, ASCII, legacy codec); a failed read (two files, two languages, before and after data, a save).

probe: `approve.stored` fallback returns the key: killed. The patch's refusal dropped: killed.

replacement texts: 1, 2 re-read; not re-read: none. Traced: the four paths above.

## Trail

- `pytest test_serve.py test_diagrams.py` at `1a9246b06`: `65 passed, 1 skipped in 51.25s`; patched: `66 passed, 1 skipped in 47.72s`.
- Legacy codec: `folder found False`; patched: `True`.
- `git apply --check` on a clean clone: exit 0, no CR.
- Boards on 8792 and 8793 stopped; reviewed tree clean.

## Patch against 1a9246b06

```diff
diff --git a/forge/docs/board.md b/forge/docs/board.md
index f053a4371..f3afaa17f 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -45,7 +45,7 @@ If the port is taken, it prints that and stops; choose another with `--port`. Wi
 ## What is on the screen
 
 The screen follows `chat_language` in `forge/project/project.json`: Russian for `ru`, and also when that file
-does not say, cannot be read or holds a value the forge refuses: a language is two or three lower-case letters, so
+does not say, cannot be read when the page opens, or holds a value the forge refuses: a language is two or three lower-case letters, so
 `en` and not `en-US`. Another language, such as `en` or `de`, gives English. The texts stand in
 `forge/board/texts.json`, a column per language; another column, named by its code, adds a language: copy `en` whole
 and translate it, for a text the column lacks shows as its key. Your cards, epics and milestones are shown as written. A new project shows your product's name as the heading, and on the left:
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 8bb685f15..b553f8e4f 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -3,7 +3,7 @@
 {"id": "forge/tools/calibration.py", "protects": "the weekly reading's counts come from one kept tool that both hosts run the same way, instead of scripts of one reading", "origin": "L-585NRG: the scripts of one reading ran again unchanged and one printed 1 session for 9.", "cost": "264 nonblank lines (grep -c .); one run at the weekly calibration.", "pays": "the role that reads the calibration.", "detector": "calibration check K10 (the reading itself is run) and the comparison of the tool's numbers with the last reading's.", "skip": "run by hand at the weekly reading; on discipline alone, forge/tests/test_calibration.py holds its counts."},
 {"id": "forge/tools/chat_gateway.py", "protects": "another model's API under the same harness: the served model id is checked against the requested one, and the upstream key lives in the gateway process only, so a session on that model is not read under another model's label.", "origin": "L-133, draft t-9249 (N1).", "cost": "687 nonblank lines (grep -c .); one process per session on another model, started by hand.", "pays": "who starts a session on another model.", "detector": "the gateway's log: `served` equals the requested id, and a count of the key value in the log is 0.", "skip": "the gateway is started by hand, on discipline alone; a session pointed at another address without it has neither check."},
 {"id": "forge/tools/child.py", "protects": "a program we start is read whole, ends at its cap with its children, and leaves nothing running.", "origin": "moved out of codex_arm.py on 28.12.2026 (L-719ZSB): a file of the core needed it.", "cost": "27 nonblank lines.", "pays": "diagrams.py and codex_arm.py.", "detector": "forge/tests/test_codex_arm.py, forge/tests/test_diagrams.py", "skip": "none: both callers start a child by it alone."},
-{"id": "forge/tools/diagrams.py", "protects": "a diagram that cannot be drawn is named before a merge; a case it cannot judge is never green.", "origin": "L-719ZSB: a page whose diagram did not parse shows the reader an error.", "cost": "267 nonblank lines; one browser start per run, seconds to two minutes.", "pays": "the author of a page.", "detector": "forge/tests/test_diagrams.py", "skip": "no CI row: discipline; the critic of a page draws its diagrams."},
+{"id": "forge/tools/diagrams.py", "protects": "a diagram that cannot be drawn is named before a merge; a case it cannot judge is never green.", "origin": "L-719ZSB: a page whose diagram did not parse shows the reader an error.", "cost": "271 nonblank lines; one browser start per run, seconds to two minutes.", "pays": "the author of a page.", "detector": "forge/tests/test_diagrams.py", "skip": "no CI row: discipline; the critic of a page draws its diagrams."},
 {"id": "forge/tools/tree_tools.py", "protects": "the other vendor's session reads, lists and searches inside its own folder and nothing else, and every call is logged for the session's proofs; the log holds the tool inputs of the session only.", "origin": "L-130, card C1: probes show Codex reads files through its shell, so reading with no shell needs a tool of ours.", "cost": "247 nonblank lines (grep -c .); one python process per session and one child per tool call.", "pays": "who runs a session of another vendor.", "detector": "the adapter's per-run proofs (the call log's start, listed and call lines against the session file); forge/tests/test_tree_tools.py in the CI `tests` job.", "skip": "only codex_arm.py starts it."},
 {"id": "forge/tools/codex_arm.py", "protects": "a Codex session gives a result only when its rules and task alone reached it and it read only its tree through our three tools at the asked effort; anything else is a non-zero exit, so it gives no result. The models its records name stand in the result; it does not compare them with the asked one.", "origin": "L-130, card C2: the owner asked for a session on the Codex subscription.", "cost": "593 nonblank lines (grep -c .); per session one python process, three `--version` calls at most, one `debug models --bundled` (about 1 MB written to a temporary folder) and two `git status`.", "pays": "who runs a Codex session.", "detector": "forge/tests/test_codex_arm.py in the CI `tests` job (against a stand-in program); at a session, its exit number and the `error` it prints. None for a change of Codex's own behaviour at an unchanged version.", "skip": "only `other_vendor.py` through the key `other_vendor_adapter`, or a person, starts it; with the key null nothing does."},
 {"id": "ci:clone", "protects": "a copied block of logic in the judged code turns CI red unless it is an accepted offender, and the accepted list only shrinks (card C1-3).", "origin": "card C1-3, plan 3.6 and 4.2: three ratchets at zero; no run or case named in the commit message (commit dbf2d39).", "cost": "one row of the `quick-a` matrix entry per run (forge/ci-jobs.json::clone group); `python -B forge/tools/clone_ratchet.py` (read: forge/ci-jobs.json::clone).", "pays": "CI time, and the builder who copies logic and must extract it (read: forge/ci-jobs.json::clone).", "detector": "none -- no calibration row reads clone findings; the job's own red is its enforcement, not a detector of its being weakened.", "skip": "the matrix of .github/workflows/ci.yml runs every row of forge/ci-jobs.json on every pull request and every push to main, release or a v* tag under the required `all-green` (read: .github/workflows/ci.yml::matrix)."},
diff --git a/forge/tests/test_diagrams.py b/forge/tests/test_diagrams.py
index 8fff79fd7..5526c6fd2 100644
--- a/forge/tests/test_diagrams.py
+++ b/forge/tests/test_diagrams.py
@@ -177,6 +177,14 @@ def test_non_latin_path_under_an_ascii_locale(world):
     assert (got.returncode, got.stdout.decode("utf-8").strip()) == (0, WORD + ".md: 1 diagram, all drawn"), got.stderr
 
 
+def test_a_repository_folder_that_is_not_there_is_not_made(world, capsys, monkeypatch):
+    lost = os.path.abspath("caf" + chr(0xFFFD))  # what git_text makes of a name that is not UTF-8
+    monkeypatch.setattr(diagrams.journal, "git_text", lambda *args: (lost + "\n", ""))
+    monkeypatch.setattr(diagrams, "fetch", lambda url, dest: os.makedirs(dest))
+    assert (diagrams.main(["fetch"]), os.path.exists(lost)) == (2, False)
+    assert "--library" in capsys.readouterr().err
+
+
 def test_live_browser_and_library(tmp_path, monkeypatch, server):
     monkeypatch.chdir(Path(__file__).parent)
     try:
diff --git a/forge/tools/diagrams.py b/forge/tools/diagrams.py
index 0070da7b9..35eccdd89 100644
--- a/forge/tools/diagrams.py
+++ b/forge/tools/diagrams.py
@@ -144,7 +144,11 @@ def place():
     out, why = journal.git_text(os.getcwd(), ["rev-parse", "--path-format=absolute", "--git-common-dir"])
     if out is None:
         raise ratchets.Refuse("git names no repository here (%s): name the library with --library" % why)
-    folder = os.fsdecode(out.strip().encode("utf-8"))  # git names it in UTF-8, an ASCII locale opens the same bytes escaped
+    folder = out.strip()
+    if os.name != "nt":  # git names it in UTF-8, an ASCII locale opens the same bytes escaped
+        folder = os.fsdecode(folder.encode("utf-8"))
+    if not os.path.isdir(folder):  # git_text marks a byte that is not UTF-8, and fetch would make the folder so named
+        raise ratchets.Refuse("git names the folder %s and it is not there: name the library with --library" % folder)
     return os.path.join(folder, "forge", "mermaid-%s.min.js" % VERSION)
 
 
```
