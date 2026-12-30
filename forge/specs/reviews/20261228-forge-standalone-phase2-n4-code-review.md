phase 2 N4: fit_with_fixes -- the moves are whole, the core lives without the part, CI is green; `forge/api.md` says two false things and leaves out a step, row 8 hides an unread data file, one behaviour has no test
N3 seams A1, A3 at c33611479: fit -- the texts are the reviewed ones

Subject: `c33611479..95a606079`, w/t-11386ZSB, PR 367. Reviewer: critic, t-11387ZSB. No blocker. F1 to F7 before the merge; D1 to D3: the Lead decides.

## Findings

**F1. `forge/api.md`, "The log holds no body": false.** A stub refused a call with 400 and quoted the request. The log then held the task's text: `"error": "upstream 400: ... PROMPT-TEXT of the session"`. `chat_gateway.py::send_error_json` keeps 200 characters of the upstream's answer, `call_retrying` 120. EXAMS.md 10.3 says the same.

**F2. `forge/api.md`: the key cannot be set by the page.** It says "set `UPSTREAM_KEY`" and "never write it into a command", and gives no way. Set without `export`, `serve` answers "unset or empty". And `budget.py::tampers` refuses every worker's shell command that names the log's folder.

**F3. `forge/api.md`, "`serve` ends with exit 2 when it cannot start": false on Windows for a taken port.** Two `serve` on 8787 both printed `listening`, two processes in netstat; `stop` ended one at a time.

**F4. `forge/api.md`, "Measured: whole sessions": wider than the measurement.** `arms.yaml::launch.command` gave the sessions `Read,Glob,Grep` alone.

**F5. `forge/tools/calibration.py::git_part`, row 8: an unknown passes as a count.** One general and one project mechanism commit: sound data file 2; broken `product_rules` 1, with row 2 counted as usual; cut file 1. `dispatch.mechanism_paths` returns "(project keys not read)" and `commit` drops it. The fix prints the words, the count stays. On the same line, a file with a Cyrillic name is never counted (git quotes it): 3 of 4 large commits. The fix adds `core.quotepath=false`.

**F6. A `ratchet` row naming one file has no test.** The mutant survives (Trail). One assertion added; its kill was not run.

**F7. Texts.** `forge/tests/test_chat_gateway.py:536` names a review file no release holds: drop the bracket. `forge/mechanisms.json:4`, the gateway's `skip`: a session without it "uses no other model" is untrue of one pointed elsewhere by hand. `forge/project/mechanisms.json`, `ci:release-tree-core`: the time is known now.

**For the Lead**
- **D1.** `allow_reuse_address = os.name != "nt"` beside `daemon_threads` makes the second bind fail (measured: error 10048). It changes the gateway, which this node excludes, and may need a vulture row (estimate). Taken: F3's sentence goes. Analog: `forge/board/serve.py`, whose "second click" branch waits for the same error.
- **D2.** A moved file reaches `calibration.py::commit` as `{measure => forge}/tools/calibration.py` and counts in neither row, this node's own commit too. Old behaviour; a fix changes the numbers between readings.
- **D3.** `forge/CHANGELOG.md` lists what a project gets and not the part. Text: "- An optional part, `api`: a session on another model, paid by an API key."

## Verdict per edge

1. Node N4: fit. The seven `ratchet-raise:` lines name D-170ZSB, values unchanged. `api.md` in `ALWAYS` is right.
2. calibration.py: fit_with_fixes -- F5, F6. One file, a like-named folder: right. A slash at the end, `.`, `./x`, no file, a cut one, no `code` key: `row 2: unmeasured:` and the reason.
3. Readers: fit. No old path outside records and history (control: the same grep finds over 100 lines there). `test_seeded.py`: 412 passed in my clones at the base and at the head: the three reds are not this diff's.
4. api.md: fit_with_fixes -- F1 to F4. The rest is true, nothing private.
5. First page, README: fit, with the part and without.
6. `prove --without api`: fit. The core names the part by path in one row of `forge/mechanisms.json`, which section 2 allows, and `api.md` in the pages, conditionally. CI: 142 files, `parts: none, the core alone`, 2914 passed; the full release 145 files, 2984 passed.
7. Moved rows: fit_with_fixes -- F7. 253 and 669 lines are exact (`grep -c .`). L-585NRG and L-133 resolve in no release, like the ids of most rows there.
8. Seams: fit. The CI log shows the last line of each green step. `test_forge_build.py`: 62 passed.

## Seam and class notes

class completeness: walked path forms in a code row, data file states, the page against the code, release rows, pages naming parts. Left: D1, D2, D3.
one road (Q12), judgment (Q11): fit.
duplication and consistency (Q6): none found: grepped `"ratchet"` over the tools and hooks.
code quality (Q7): none found: one new short function, no dead branch.
tests (Q5): fit_with_fixes -- F6. The deleted test went with its constant.
CI row `ties`: no `boundary:` line, `project_files` unchanged. No `narrowed:` line.
not checked: a real `claude -p` session (forbidden); the page's log path (the hook refused it; another was used); the builder's 273 lines.

## Replacement texts

```diff
diff --git a/forge/api.md b/forge/api.md
index fc310bb51..7cfea1318 100644
--- a/forge/api.md
+++ b/forge/api.md
@@ -8,5 +8,12 @@ you give, with your API key, and refuses a reply served by another model id than
 
-The commands are for `sh` (Git Bash on Windows). Set `UPSTREAM_URL` to the address before `/chat/completions`
-(`https`; plain `http` only on 127.0.0.1) and `UPSTREAM_KEY` to your key, 16 to 256 letters, digits or `._+/=-`.
-The key stays in the environment: never write it into a command or a file. Terminal 1, the gateway stays in it:
+The commands are for `bash` (Git Bash on Windows), in two terminals open in your project's folder. Type them yourself:
+the forge refuses a worker's command that names `logs/budget`. Set `UPSTREAM_URL` to the address before
+`/chat/completions` (`https`; plain `http` only on 127.0.0.1). The key, 16 to 256 letters, digits or `._+/=-`, never
+stands in a command or a file. Terminal 1, this line alone: it waits, you paste the key and press Enter.
+
+```sh
+read -rs UPSTREAM_KEY && export UPSTREAM_KEY
+```
+
+Then, in the same terminal, the gateway, which stays in it:
 
@@ -29,5 +36,6 @@ header of the session and sends only its own key.
 
-`serve` ends with exit 2 and a line when it cannot start; with no key it names the variable. It also ends by itself
-after an hour with no call. `serve --help` lists the other options. The log holds no body, no header value and no
-key, and git leaves it out.
+`serve` ends with exit 2 and a line when it cannot start; with no key it names the variable. On Windows a second
+`serve` on the same port is not refused: stop the first one before you start another. It also ends by itself after an
+hour with no call. `serve --help` lists the other options. The log holds no header value and no key. When the upstream
+refuses a call, up to 200 characters of its answer stand there, and they may quote your task. Git leaves the log out.
 
@@ -36,3 +44,3 @@ key, and git leaves it out.
 - Measured: whole sessions run with `claude -p` went through the gateway, with `ANTHROPIC_BASE_URL` on 127.0.0.1 and
-  the model named by its exact id.
+  the model named by its exact id and the tools `Read`, `Glob` and `Grep` alone: no file written, no command run.
 - Not measured: whether the model names in the role files (`opus`, `haiku` and the like) reach the upstream. A role
diff --git a/forge/tests/test_calibration.py b/forge/tests/test_calibration.py
index 19a084146..3c1b6f29e 100644
--- a/forge/tests/test_calibration.py
+++ b/forge/tests/test_calibration.py
@@ -184,2 +184,4 @@ def test_git_part_names_the_mechanism_and_the_large_commits(tmp_path, capsys):
     assert "over 100 non-test code lines: 1 | message names a task, card, review or PR: 1" in out
+    data_file(tmp_path, "kitchenette/big.py", "ratchet")  # a row that names one file
+    assert "over 100 non-test code lines: 1 |" in run(tmp_path, capsys, "git")
     data_file(tmp_path, "kitchen", "tests")
@@ -187,3 +189,4 @@ def test_git_part_names_the_mechanism_and_the_large_commits(tmp_path, capsys):
     os.remove(tmp_path / "forge" / "project" / "project.json")
-    assert "row 2: unmeasured: forge/project/project.json: absent" in run(tmp_path, capsys, "git")
+    out = run(tmp_path, capsys, "git")
+    assert "no tier line: 1 (project keys not read)\n" in out and "row 2: unmeasured: forge/project/project.json: absent" in out
 
diff --git a/forge/tools/calibration.py b/forge/tools/calibration.py
index e6d4a564c..b300ed5e6 100644
--- a/forge/tools/calibration.py
+++ b/forge/tools/calibration.py
@@ -211,3 +211,3 @@ def commit(w, folders, chunk):
 def git_part(w):
-    run = subprocess.run(["git", "-C", w.root, "log", "--no-show-signature", "origin/main", "--since=" + w.since, "--no-merges", "--numstat",
+    run = subprocess.run(["git", "-C", w.root, "-c", "core.quotepath=false", "log", "--no-show-signature", "origin/main", "--since=" + w.since, "--no-merges", "--numstat",
                           "--format=%x01%h%x02%ad%x02%B%x03", "--date=short"], capture_output=True, text=True, encoding="utf-8")
@@ -220,4 +220,4 @@ def git_part(w):
     out = ["non-merge commits on origin/main since %s: %d" % (w.since, len(all_)),
-           "row 8: on mechanism paths: %d | no axis line: %d | no tier line: %d" % (
-               len(mech), sum(not c[4] for c in mech), sum(not c[5] for c in mech))]
+           "row 8: on mechanism paths: %d | no axis line: %d | no tier line: %d%s" % (
+               len(mech), sum(not c[4] for c in mech), sum(not c[5] for c in mech), dispatch.mechanism_lists(w.root, None)[2])]
     out += ["   %s %s axis:%s tier:%s %s" % (c[0], c[1], "y" if c[4] else "-", "y" if c[5] else "-", c[2])
```

`forge/mechanisms.json`, gateway row, end of `skip`: `the gateway is started by hand, on discipline alone; a session pointed at another address without it has neither check.`
`forge/project/mechanisms.json`, `ci:release-tree-core`, `cost`: `one CI job of its own; 69 s on Linux, 54 s of it the command (run 52304773869)`
EXAMS.md 10.3, for "The log holds no body, no header value, no key.": `The log holds no key, of the headers only the value of --session-header, and of the bodies only up to 200 characters of an upstream's refusal, which may quote the request.`
EXAMS.md L2, for the bracket "(a restart while the gateway lives ends in ...)": `(on Windows a restart while the gateway lives is not refused: two then stand on one port, and stop ends one at a time)`

replacement texts: F1 to F7 re-read, the diff and both table rows run in a clone; not re-read: none. Inputs traced: a sound, broken, cut, absent data file; a folder row, a file row.

## Trail

- Probe, control green, clean tree: `mutate_once.py --root <clone>`, `(f[2] + "/").startswith(folders)` -> `f[2].startswith(folders)`, `test_git_part_names_the_mechanism_and_the_large_commits`: `1 passed`, `outcome: survived`. Two earlier calls: `outcome: invalid` (no test name). No kill.
- Page commands in a built release with a started project, local stub: no folder `exit 2`; no key `exit 2`; `ready`; another served id 502; `stop`; `serve exit 0`. Upstream saw no session header.
- After the last edit: the three moved test files `80 passed`, `refs.py check`, `ties.py --home` exit 0. Before the page's last wording: `words`, `project`, `size`, `vulture`, `clone`, `lint` exit 0, `prove --no-tests --without api` green.
- `calibration.py --since 2026-12-20 git` here, before and after the patch: equal, 50 lines.
- `git apply --check` on 95a606079: passes. CI run 52304773869: `all-green` passed.
- Read: the diff, `calibration.py`, `chat_gateway.py`, `ties.py` whole; EXAMS.md 10.3; spec, sections 1-11.
- Reviewed worktree clean; gateways and stub stopped; clones left in scratch.
