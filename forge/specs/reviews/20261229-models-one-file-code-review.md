# Code review: one file names the model of every role (t-11562ZSB)

Branch `w/t-11555ZSB` at 772849808, diff from d9901b863. Pull request 399, CI run 52514387044: `all-green` SUCCESS on this commit.

branch: fit_with_fixes -- three small fixes, one patch; none blocks the release. F1 has to go in before 1.0.0 all the same: later it can no longer be mended by an update.

## Verdict lines

- node 1, models.py and its check: fit_with_fixes -- F2
- node 2, the gateway: fit_with_fixes -- F3, a sentence of the page; the code is fit
- node 3, install, update, start: fit_with_fixes -- F1
- the Lead's additions: fit -- the UTF-8 mark (test row, read for reading only), the counts in `forge/mechanisms.json` (752, 298 and 8 by `grep -c .`), the lines on the real run (they match `result.txt`). The lines on Anthropic's address rest on the plan review's reading of its page; I did not read that page again.
- tests: fit -- see Q5

class completeness: axes walked: the twelve places in JSON, TOML and role page; act of the update (new, replace, recorded, join, yours, absent); project of 1.0.0-alpha.1 untouched, with own Claude Code models, with own Codex models; a new repository, empty and with own files; one service and several; pages that say how a model is set. Neighbours left out: none known.

## Findings

**F1. Does not block the release; put it in before 1.0.0. A project that set its Codex models under 1.0.0-alpha.1 never gets a new text of those files again.** `forge/tools/install.py:195`, `stayed`. The page of alpha.1 (`forge/docs/roles.md`, lines 29 and 30) told a person to edit `model` in `.codex/config.toml` and `.codex/agents/<role>.toml`. Those files were not in `lines` then. The update to this head keeps them as `yours` and leaves the word `by` out of their manifest rows, so no kept text is written and no later update can join them.
Reproduction: a release built from 75ed862ee, installed; `model` changed in `.codex/agents/scout.toml` and `.codex/config.toml`; updated to this head; then a next release with a new `description` in `scout.toml`:

```text
yours, the new version is not in: .codex/agents/scout.toml (yours since 1.0.0)
```

The base is known at this very update: the six files are byte for byte the same in 75ed862ee and here (`git diff` prints nothing), so the delivered text is the release's own. With the patch the same road gives `by lines: .codex/agents/scout.toml: 1 lines come, 1 are yours, 0 wait`, and the person's model stays. Condition: 1.0.0 ships these six files as alpha.1 did. The accepted plan said "stays `yours`, as today"; taking the patch changes that line, which is the Lead's to decide. Without it the page is true as it stands.

**F2. Does not block. The door for a page with no model sends a person to git, which holds none.** `forge/tools/models.py:261`. Reproduction: a repository whose own `.claude/agents/critic.md` has no `model:` line takes the forge; the made file says `null`; the person writes `opus` for the critic and runs `apply`:

```text
.claude/agents/critic.md: holds no model; door: bring it back from git, or write null for critic in the table claude
```

`apply` adds no line by design, so the first door has to be: write it by hand. In the patch, with the test row.

**F3. Does not block. A sentence of `forge/api.md` lost its subject.** Line 100: "With the variables set, the session and a worker each asked for the id of its own name". The section that named those variables is gone; the page now names one, for the scout, and a reader takes the sentence for that one. The run (`measure/runs/20261229-gateway-model-per-role`) set the names for Opus, Sonnet and Haiku. In the patch.

### Patch for F1 to F3

```diff
diff --git a/forge/api.md b/forge/api.md
index f6dc5b8bd..9d9abc0fa 100644
--- a/forge/api.md
+++ b/forge/api.md
@@ -97,7 +97,7 @@ Before a session without the gateway, write `claude` for `in_use`, run `apply` a
 - Measured: whole sessions run with `claude -p` went through the gateway, with `ANTHROPIC_BASE_URL` on 127.0.0.1 and
   the model named by its exact id and the tools `Read`, `Glob` and `Grep` alone.
 - Measured on a stand-in service on 127.0.0.1: a worker whose role file names `haiku` asks your service for Anthropic's
-  `claude-haiku-5-5`, whatever `--model` the session has. With the variables set, the session and a worker each asked for the id of its own name (`opus`, `sonnet`, `haiku`);
+  `claude-haiku-5-5`, whatever `--model` the session has. With `ANTHROPIC_DEFAULT_OPUS_MODEL`, `..._SONNET_MODEL` and `..._HAIKU_MODEL` set, the session and a worker each asked for the id of its own name;
   with an exact id in its role file, `vendor-x/small-1`, the worker asked for that id.
 - Measured on a real service, with the forge's own role files and `forge/project/models.json`: a `claude -p` session and its builder used one
   model and its scout another, each under a service name of its own. The scout read a file, the builder wrote one. Both names stood for one address.
diff --git a/forge/docs/install.md b/forge/docs/install.md
index f37a673f7..609d4d102 100644
--- a/forge/docs/install.md
+++ b/forge/docs/install.md
@@ -68,7 +68,7 @@ python -B new-release/forge/tools/install.py my-project --write CODE
 A rule page (`CLAUDE.md`, the role pages, the coordinator rules) is updated line by line: your lines stay and the
 release's changes come in. The two hook files, `.claude/settings.json` and
 `.codex/hooks.json`, are joined by key and hook. The Codex role files and `.codex/config.toml` are updated line by line
-too; one that you had changed before they were stays yours. A model name never stops an update: the names in your `forge/project/models.json` stay, and the plan says when the
+too. If you changed one of them under 1.0.0-alpha.1, take 1.0.0 before any later version: a later one may leave that file as yours. A model name never stops an update: the names in your `forge/project/models.json` stay, and the plan says when the
 release has a new default. A file that the release no longer has goes if you never changed it. An
 older release than yours is refused.
 
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index e2840d2f7..f69ade3bf 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -745,6 +745,20 @@ def test_models_stand(tmp_path, held):
     assert code == 0 and "the same version, nothing changed" in out and "default model" not in out, out
 
 
+# expected from: the models plan, section 5.1: a file joins `lines` under a project's own edit; the delivered text is this release's
+def test_an_edited_file_joins_lines(tmp_path):
+    project, new, last = (str(tmp_path / name) for name in "pnl")
+    config = ".codex/config.toml"
+    installed(project, {config: toml("a", 'x = "one"'), TOOL: GREEN}, lines=())
+    put(project, config, toml("own", 'x = "one"'))
+    commit(project)
+    for folder, version, line in ((new, "1.1.0", "one"), (last, "1.2.0", "two")):
+        release(folder, {config: toml("a", 'x = "%s"' % line), TOOL: GREEN}, version, lines=(config,))
+        code, out = write(project, folder)
+        assert code == 0 and work(project)[config] == toml("own", 'x = "%s"' % line), out
+        commit(project)
+
+
 # expected from: section 5 (a new project gets the core alone) and section 2 step 8 (the files the start will make, in the code)
 def test_install(tmp_path, template):
     project, new = str(tmp_path / "p"), str(template / "n")
diff --git a/forge/tests/test_models.py b/forge/tests/test_models.py
index 292c969fa..ffc4f63fe 100644
--- a/forge/tests/test_models.py
+++ b/forge/tests/test_models.py
@@ -201,7 +201,7 @@ def test_text_of_reads_the_disk(tree):
     (models.REL, None, "absent; door: restore it from git"),
     (models.REL, " " * (project.LIMIT + 1), "over %d bytes; door: mend that line" % project.LIMIT),
     (PAGE, None, "scout.md: is not there; door: bring it back from git, or write null for scout in the table claude"),
-    (PAGE, "---\nname: s\n---\n", "scout.md: holds no model"),
+    (PAGE, "---\nname: s\n---\n", "scout.md: holds no model; door: write a model into it by hand, or write null for scout"),
     (PAGE, "---\nmodel: a\nmodel: b\n---\n", "holds two model lines"),
     (PAGE, FORMS[".md"] % "sk-planted", "has (looks like a key, not printed)"),
 ])
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 54d97a238..c058605e9 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -193,10 +193,10 @@ def head_of(raw):
 
 
 def stayed(old, new, since):
-    """The row of a file that did not take the release's bytes: the old delivered text, or the new one where it is the same.
-    The part is the release's: a key of a part names a file of that part."""
+    """The row of a file that did not take the release's bytes: the old delivered text, or the new one where it is the same:
+    a file that joins `lines` then gets its kept text from this release. The part is the release's: a key of a part names a file of that part."""
     if old["sha256"] == new["sha256"]:
-        return {key: value for key, value in new.items() if key != "by" or "by" in old}
+        return dict(new)
     return dict(old, part=new["part"], **{"from": old.get("from") or since})
 
 
diff --git a/forge/tools/models.py b/forge/tools/models.py
index 7f4c4ab90..a323f471a 100644
--- a/forge/tools/models.py
+++ b/forge/tools/models.py
@@ -258,7 +258,7 @@ def _shown(value):
 
 
 def _broken_line(p, fault):
-    mend = "bring it back from git" if fault in ("is not there", "holds no model") else "mend it"
+    mend = {"is not there": "bring it back from git", "holds no model": "write a model into it by hand"}.get(fault, "mend it")
     return "%s: %s; door: %s, or write null for %s in the table %s" % (p.path, fault, mend, p.role, p.table)
 
 
```

The sentence in `forge/docs/install.md` belongs to F1 alone: leave it as it is if F1 is not taken.

replacement texts: F1, F2, F3 re-read; not re-read: none. Run with the patch: `test_install.py` with `test_install_joins.py` 142 passed, 1 skipped (before the new test was added); `test_models.py` with the new test 50 passed; the new test is red without the change of `stayed`; `ci.py --local` in a scratch clone: every row run is ok, `crap` not judged there. Inputs traced or run for `stayed`: a Codex file edited with the same delivered text (joins), one the project deleted (stays gone), a rule page that had `by` already (same row as before), a file of no `lines` (same row as before).

## Standing questions

- Q1, fit to the spec: fit -- I1 to I5 hold in the runs below. The builders' deviations are sound: a key pasted as a name is not printed, `serve` refusals are split.
- Q2, silent points: fit -- an unknown service, an unreadable place and an unset variable all end in a refusal. Two spellings of one host with one key value are refused: the safe side.
- Q3, seams: fit -- 1 to 2: `models.load` alone reads the file, imported late, and the gateway copied alone into an empty folder still starts with one service. 1 to 3: `made`, `stands`, `swapped`. 2 to 3: `--part api` added to an updated project, then `serve --models` ran there.
- Q4, class: fit_with_fixes -- F1. Readers of the places: `spend.py` mended, `budget.py` strips quotes already, `rule_cuts.py` mended.
- Q5, tests: fit -- 418 test lines added, 541 code lines (`git diff --numstat`). Each behaviour has a row, expected values are written by hand. No row to cut. One mutant survived, equivalent on all inputs tried (Probe).
- Q6, duplication: none found: grepped `os.replace(`, `partition("/")`, `^model:` over `forge/tools` and `forge/hooks` through the builders' lists and the diff; the clone row is ok.
- Q7, code quality: fit -- none found over 60 lines or 3 levels; the `size` row is ok.
- Q8, line ends: fit -- CR LF rows in `test_swapped`; the patch applies clean.
- Q9, ratchets: none raised; no baseline file is in the diff.
- Q10, VARIETY and invariants: fit -- no language, product or project kind is read; a model id nobody knows passes as a name and is refused only where no service stands for it.
- Q11, judgment in code: fit -- shape and equality alone.
- Q12, one road: fit -- one table for both hosts, one `route` for one service and several.
- a factory node: n/a -- nothing under `factory/`.
- otherwise: fit -- tried: a role page with no model (F2), an id with no service (404 with the names, nothing sent), the word `inherit` (kept), a project that never uses `apply` (check green).

## Spot-checks

- **Update from 75ed862ee to this head**, both built in scratch, the version raised to 1.0.0 in the scratch clone alone, since both say 1.0.0-alpha.1.
  - Untouched project: exit 0, `models.json` made with the release's twelve models, `check` green, no line of `.claude` or `.codex` changed.
  - Own models in `builder.md`, `settings.json`, `scout.toml`, `config.toml`: exit 0, all four stand, the made file names them, `check` green. A second run: `the same version, nothing changed`.
- **The api page followed in that project**: part added, table filled in, `apply` changed one line in each of seven files, `check` green, committed; `ci.py --local --head HEAD` exit 0, `rule-cuts` 0 cut.
- **Keys**: two stand-in services on 127.0.0.1; three ids reached their own service, each with its own key; `haiku` got 404 and reached none; the log lines hold addresses and names, no key. A variable taken away: `service first: key variable FIRST_API_KEY is unset or empty`, exit 2.
- **Start**: an empty repository: the twelve defaults, green. A repository with own `scout.md` (`inherit`), `critic.md` with no model, own settings (`sonnet`) and own `config.toml` with no model: all kept, two `null`, green.
- **A next release with new defaults** (`sonnet-9`, `gpt-7`): the plan names each and says what stays; no clash.
- "Another model of that service refused every call": `measure/runs/20261229-gateway-real-service`, `result-1.txt`, 400.

## Probe

Tree C:/QAFactory/forge2-wt/t-11555ZSB, clean before and after; control: `test_models.py` with `test_chat_gateway.py` 140 passed, the three targets again after the probes 14 passed. Runner `forge/tools/mutate_once.py`, three runs, the cap.

| Node | Mutant | Test | outcome |
|---|---|---|---|
| 1 | `swapped` compares the model alone, not the whole document | `test_models.py::test_swapped` | survived |
| 2 | the request carries the longest key, not the service's own | `test_chat_gateway.py::test_each_id_reaches_its_own_service_with_its_own_key` | killed |
| 3 | the join takes the release's text with its own default | `test_install.py::test_models_stand` | killed, 3 rows |

The survivor is no finding: over every TOML of up to five lines from twelve hard fragments (strings that open and close on a `model` line, tables, inline tables), 12702 candidate swaps, the two comparisons never differ. In JSON and in a page's head one match is one value.
**Not done:** the DoD asks one red test per node. Node 1 has none from me, since a fourth run is over the cap. A command for the Lead: `python -B forge/tools/mutate_once.py --root C:/QAFactory/forge2-wt/t-11555ZSB --target forge/tools/models.py --old "if _doc(path, new) == want:" --new "if True:" --test forge/tests/test_models.py::test_swapped` (expected red on the hook row; not run).

Also not done: a request to a real service; an interactive session; Linux by hand (CI ran it).

## Trail

- Whole: the draft, the plan review, the three reports, `models.py`, `test_models.py`, `chat_gateway.py`, `start_project.py`, `api.md`, `roles.md`, `install.md`, the diff of every file outside the records, the run of 29.12.2026. Part: `install.py` (60 to 420 and the diff), `project.py`, `budget.py::astray`, four READMEs of `measure/runs`.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11562ZSB-1 (`old`, `new`, `fix`: clones; `rel-*`: releases; `p-old`, `p-own`, `p-own2`, `p-empty`, `p-used`: projects; `eq.py`; `fix.patch`).
