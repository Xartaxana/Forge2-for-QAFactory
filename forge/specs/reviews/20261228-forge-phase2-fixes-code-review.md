# Code review of the phase 2 fixes, nodes A and B (t-11421ZSB)

Reviewed: b7843922f against 7605a034f, the files the dispatch names. Critic: claude-opus-5-6, 28.12.2026.

node A (journal, lock file): fit_with_fixes -- what it was asked is done; edge 2, an older fault, holds and is mended in the patch (F1)
node B (gateway, launcher, page): fit_with_fixes -- the model ids, `ready`, the attributes and the heading hold; a broken address is refused in part (F2), the tree still differs from the blobs at links, and some roots that `git archive` served now end in exit 3 (F3)

edge 1 journal: fit -- five events refused with exit 2 before the witness runs; hooks write none of the five
edge 2 stored witness: fit_with_fixes -- F1
edge 3 gateway: fit_with_fixes -- F2, F4
edge 4 launcher: fit_with_fixes -- F3
edge 5 heading: fit -- `## Part p | served: m` is found again by the next part named `p`
edge 6 page: fit_with_fixes -- F5
edge 7 the rest: fit_with_fixes -- the exit 3 of F3 is the one change found
class completeness: walked: the other fields of an accept (note, command); the other events (F6); the gateway's `stop` beside `ready`; links, submodules, hash form, shallow and partial roots; the two other `git archive` calls of the repository

No finding blocks the merge. All of F1 to F5 are to be fixed before it; the patch does that.

## Findings

**F1. A secret printed by `accept --run` is stored, and the journal cannot be committed (medium, fix before merge; older than the diff).** `forge/tools/journal.py::witness`.
Input: a `--run` that prints a value shaped like a GitHub token. Outcome: exit 0, the value stands in `witness.tail` and on the screen, and the staged scan refuses the journal: `row github-token`. The same with a private key's header, with the value in the command and with it in the note. Two forms are worse: a quoted password assignment and an `Authorization` line are stored and the scan passes them, because JSON escapes the quotes and moves the line's start.
Fix: the rows of the one table are read through `secret_scan.load_table`. A note or a command that matches is refused, exit 2, before the command runs. Output that matches is withheld whole, since a key's body stands under the header that matches; the accept goes on.
The person sees `the run printed what row github-token of the secret table matches: its output is not stored, the accept goes on`. The stored tail is `[withheld: the output matches row github-token of the secret table]`; command, exit, tree and head stay. With an unreadable table the output is withheld too and the accept goes on, with a line that says so.
Residual: `read_lines` cuts a line at 200 characters, so a value cut there may not match.

**F2. Broken addresses are still accepted (medium, fix before merge).** `forge/tools/chat_gateway.py::serve_refusal`.
Input: `https://host:abc/v1`, `https://host:99999/v1`, `https://`, `https://a b/v1`, `http://127.0.0.1:abc/`. Outcome: `serve_refusal` returns None, so the gateway starts on an address no call can reach. The unclosed bracket is refused, but with "upstream must be https", which it is. Fix: host, port and blanks are judged in the same `try`, with a text of their own.

**F3. The critic's tree is not always the commit's blobs, and fewer roots can be reviewed (medium, fix before merge).** `forge/tools/other_vendor.py::build`. Measured on this Windows machine, where links cannot be made:

| Input | Outcome at b7843922f |
|---|---|
| a link to a file | the file holds the target's bytes, not the link's text |
| a link to a folder | an empty folder |
| a link to nothing | absent, exit 0, nothing said |
| a link out of the tree, or absolute | exit 3: such a commit cannot be reviewed |
| shallow root, commit held only by a remote branch, or by no ref | exit 3, `not a tree object` |
| partial root, blobs not fetched | exit 3, `invalid object` |

The link rows are older than the diff (`tarfile` did the same before). The last two rows are new (`git archive` in the same roots: exit 0): `git clone --shared` ignores `--shared` for a shallow source and copies branches only, and a clone of a partial root has nowhere to fetch from.
Does the shallow case block a real project? Not the usual use: `--commit HEAD` of a shallow or a checked-out partial root works. It blocks a review of a fetched branch in a shallow root.
Fix: a repository of our own reads the root's objects through `alternates`; `read-tree` and `checkout-index` write the files, a link as a file with its text. It replaces the clone, the tar and `tarfile`. A partial root fetches the missing blobs one by one, which is slow for a large tree.

**F4. `stop` says "stopped" of another program (low, fix before merge).** `forge/tools/chat_gateway.py::cmd_stop`, the neighbour of the mended `ready`. Input: a web server that answers 200 to a POST. Outcome: `stopped`, exit 0, and a request was posted to it. Fix: ask for the gateway's header first.

**F5. The page is not named where a newcomer looks, and one check misleads (low, fix before merge).** `forge/docs/README.md` (Optional parts) and `forge/project/first-page.md` name `api.md` and not its twin. In `forge/other-vendor.md` the second check prints `None` for a folder that does not exist, measured, which reads as "ready"; the launcher then refuses such a home with exit 2. Fix: three texts.

**F6. The notes of the other events take a secret too (low, the Lead decides; not in the patch).** `reject --note` with the same value: exit 0, stored. I left it because edge 1 asks that hooks and replay write as before, and they write through the same call. `vet_secret` can serve those events; its owner is the Lead.

## Seam and class notes

- Q1, Q2 spec and silent points: fit_with_fixes -- F2, F3. A task issued in another clone is refused with "pull its journal first"; an unread line is named after `not read:`.
- Q3 seams: fit -- additive; `judge` and `write` keep their order.
- Q4 class: fit_with_fixes -- `git archive` also stands in `measure/tools/seeded.py::export` and `forge/tools/carry.py::late_since`. Both read the forge's own commits, and this repository's `.gitattributes` holds no `export-` line today. No change proposed.
- Q5 tests: fit -- three mutants, each ended in an assertion; no duplicate row found; 50 test lines added against 51 code lines (`git diff --numstat`, both nodes, `forge` and `measure` code). My rows: 6 red on the reviewed code before the patch, and the `stop` row red as well.
- DUPLICATION AND CONSISTENCY (Q6): none found: `archive`, `secret_scan`, `X-Gateway-Sha` and `## Part` grepped; git goes through `journal.git_text`.
- CODE QUALITY (Q7): none found in the diff: no new function over 60 lines, no dead branch.
- Q8 line ends: fit -- `git diff --check` prints nothing for the tools, tests, page and skill.
- Q9 ratchets: not judged -- `gh run list` shows no CI run for this commit; a pull request must start one.
- Q10 architecture, VARIETY: fit -- a stream with no id in any chunk is refused as before; no factory frame is touched.
- Q11 judgment in code: fit -- shape and presence only.
- Q12 one road: fit -- axis 1: `forge/api.md` and `forge/other-vendor.md` are twins, one git runner.
- Factory lines of forge/project/ROLES.md: no `factory/` file is in the diff, not applicable.
- `docs: none` of node A promises a cut in `journal.md` by the Lead at integration; it is not in this diff.
- `similar:` and `friction:`: the builders' reports were not given to me; only the commit messages were read.
- replacement texts: F1, F2, F3, F4, F5 re-read; not re-read: none. Traced by runs: clean and matching output, a matching note and command, an unreadable table; 18 addresses; 8 kinds of root and 5 kinds of link.

## Spot-checks

- "18 such rejects": reproduced, all with a stray CR. There is a 19th unissued line, a `defect_found` of t-1996. Condition: the journal of the main checkout as it stood today, 14560 lines read, none unparsable. All 5858 other lines of the five events follow a prepare or dispatch of their task.
- Models in a stream: 13 sequences. Another id first, in the middle or last, a number or a list: 502 and latched. A chunk with none, null or an empty id: accepted if another names the right one.
- An older gateway of ours: `X-Gateway-Sha` came in the commit that added the file, so `ready` still knows it.
- Page: the version, the exits 12, 13 and 23, the pause after two failures in a row and `claude` on `PATH` agree with `codex_arm.py`. No session was run and no login tried, so whether a fresh login leaves only admitted files is not established here. Nor is Linux: the adapter admits the temporary folder `tmp/arg0-windows` only.
- Cost of the clone: the whole build took 73 s on this repository at b7843922f and 61 s with the patch's first cut (one run each, other tests running beside them). Nothing is left in the temporary folder, checked on a shallow root.
- Releases with both parts, without each, and the core alone build with exit 0; the page is there only with its part.

## Trail

Read: the diffs whole; `journal.py` (head, load, states, witness to write), `secret_scan.py`, `other_vendor.py`, `chat_gateway.py` (conversion, stream, serve, ready, stop), `codex_arm.py` (to the stream reader, exits, marks), the changed tests, `forge/api.md`, the review of phase 2 with its marks.

Runs, on clones in the scratch folder `t-11421ZSB-1`:

```
control, b7843922f: test_other_vendor.py test_chat_gateway.py            128 passed in 36.76s
control, b7843922f: test_token_tools.py test_forge_build.py              4 failed, 321 passed in 343.50s
patch: test_other_vendor.py (final cut)                                  54 passed in 82.31s
patch: test_other_vendor.py test_chat_gateway.py                         132 passed in 55.80s
patch: test_token_tools.py test_home.py test_replay*.py                  4 failed, 296 passed, 1 skipped, 15 errors in 348.77s
patch, first cut: test_forge_build.py test_start_project.py test_project.py   201 passed in 286.79s
control, b7843922f: test_home.py -k test_refused_only                    15 errors (UnicodeDecodeError in the fixture)
```

The 4 failed are the same rows with and without the patch: `test_journal_first_issue` (3) and `test_journal_write` with a session name of 128 letters. Cause, by reading: my scratch path holds `t-11421`, which the first three take for an issued number (they gave t-11422), and with that name the fourth path passes 260 characters. They are not on the dispatch's list of known reds; a run under a short path should be green, not tried.
After the full runs only two doc sentences, one docstring and two unused attributes changed; the final cut was run again on test_other_vendor.py, the tree probes and the build of both releases (the build before the last code change).

Probes, `mutate_once.py --root <clone>`, clean tree before and after:

1. `vet_issued` before the witness dropped: `outcome: killed` (test_journal_refuses_a_task_never_issued).
2. the kept wrong model dropped: assertion `200 != 502` in test_every_model_a_stream_names_is_the_requested_one; my filter cut the outcome line off.
3. `as_committed` of the scratch folder dropped: `outcome: killed` (test_the_tree_holds_the_commit_bytes_whatever_gitattributes_says).

## Patch against b7843922f

`git apply --check` passes on a fresh clone; LF.

```diff
diff --git a/forge/docs/README.md b/forge/docs/README.md
index f51c263d2..279c5ccb6 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -145,7 +145,8 @@ These three are rules; the programs only help with them.
 A release may leave out a part; the forge works without it. The part `api` runs a session on another model, paid by
 an API key. A copy that has it holds the page `api.md` in its `forge` folder. The part `other-vendor` is the program
 that runs the critic of another vendor, Codex; without it the session writes down that the step was skipped. It accepts
-one version of Codex, the one it was tried on, and refuses any other.
+one version of Codex, the one it was tried on, and refuses any other. A copy that has it holds the page
+`other-vendor.md` in its `forge` folder.
 
 ## What it does not do
 
diff --git a/forge/other-vendor.md b/forge/other-vendor.md
index 68a7f46f7..fc8ae6407 100644
--- a/forge/other-vendor.md
+++ b/forge/other-vendor.md
@@ -28,7 +28,8 @@ python -B -c "import sys; sys.path.insert(0, 'forge/tools'); import codex_arm; p
 ```
 
 The first checks the program, not the home: it prints one line, or nothing with exit 13. It needs `claude` on your
-`PATH`. The second prints `None`, or what in the home is refused. Neither checks that you are signed in.
+`PATH`. The second prints `None`, or what in the home is refused; for a folder that does not exist it prints `None` too.
+Neither checks that you are signed in.
 
 ## Run one review
 
@@ -39,7 +40,9 @@ The task file is your request to the critic, and holds the spec's path. The comm
 python -B forge/tools/other_vendor.py --commit HEAD --spec forge/specs/your-spec.md --task "$TASK_FILE" --slug your-step --scratch "$SCRATCH" --exe "$CODEX" --home "$CODEX_HOME_DIR"
 ```
 
-The model comes from `.codex/agents/critic.toml`; `--model` names another. `--input` adds a file.
+The model comes from `.codex/agents/critic.toml`; `--model` names another. `--input` adds a file. The critic gets each
+file as the commit holds it, whatever `.gitattributes` says; a symbolic link is a file with the link's text, and a submodule an
+empty folder.
 
 ## What a refusal means
 
diff --git a/forge/project/first-page.md b/forge/project/first-page.md
index 8744e5a17..42c08729f 100644
--- a/forge/project/first-page.md
+++ b/forge/project/first-page.md
@@ -48,8 +48,9 @@ Everything is the core but for two parts, which a release may leave out:
 
 - `api`: a session on another model, paid by an API key. A copy that has it holds the page `api.md` in its `forge`
   folder.
-- `other-vendor`: a second critic by another vendor's program, Codex. A copy without it has no such program, and the
-  session writes down that the step was skipped.
+- `other-vendor`: a second critic by another vendor's program, Codex. A copy that has it holds the page
+  `other-vendor.md` in its `forge` folder. A copy without it has no such program, and the session writes down that the
+  step was skipped.
 
 ## Read further
 
diff --git a/forge/tests/test_chat_gateway.py b/forge/tests/test_chat_gateway.py
index f9a3d6067..6d9276999 100644
--- a/forge/tests/test_chat_gateway.py
+++ b/forge/tests/test_chat_gateway.py
@@ -370,7 +370,7 @@ def serve(monkeypatch, capsys, upstream="https://example.invalid/v1", key=KEY, e
     ({"upstream": "http://127.0.0.1@evil.example/"}, "https"),
     ({"upstream": "http://x@127.0.0.1:1/"}, "https"),
     ({"upstream": "http://evil.example\\@127.0.0.1:8787/"}, "https"),
-    ({"upstream": "https://[::1"}, "https"),
+    *(({"upstream": u}, "no address") for u in ("https://[::1", "https://", "https://host:abc/v1", "https://a b/v1")),
     ({"extra": ("--timeout", "601")}, "--timeout must"),
     ({"extra": ("--idle-exit", "3601")}, "--idle-exit must"),
 ])
@@ -422,7 +422,7 @@ def own(tmp_path, idle=60):
     return gw, t
 
 
-def test_ready_stop_idle(tmp_path, capsys):
+def test_ready_stop_idle(world, tmp_path, capsys):
     gw, t = own(tmp_path)
     assert cg.main(["ready", "--port", str(gw.server_port)]) == 0
     assert cg.main(["stop", "--port", str(gw.server_port)]) == 0
@@ -436,6 +436,7 @@ def test_ready_stop_idle(tmp_path, capsys):
     assert cg.main(["ready", "--port", str(closed), "--wait", "1"]) == 1
     other = listener(b"HTTP/1.1 200 OK\r\nContent-Length: 0\r\n\r\n").getsockname()[1]
     assert cg.main(["ready", "--port", str(other)]) == 1 and "another program" in capsys.readouterr().out
+    assert cg.main(["stop", "--port", str(world.fake.server_port)]) == 1 and world.fake.seen == []  # nothing is posted to it
     gw, t = own(tmp_path, idle=1)
     t.join(5)
     gw.server_close()
diff --git a/forge/tests/test_other_vendor.py b/forge/tests/test_other_vendor.py
index 749ed07d3..a0fc381c3 100644
--- a/forge/tests/test_other_vendor.py
+++ b/forge/tests/test_other_vendor.py
@@ -240,6 +240,14 @@ def test_the_tree_holds_the_commit_bytes_whatever_gitattributes_says(world):
     assert all((world.scratch / n).read_bytes() == t.encode() for n, t in {**files, SPEC: "SPEC é\n"}.items())
 
 
+def test_a_shallow_root_gives_any_commit_it_holds_and_a_link_as_its_text(world):
+    git(world.root, "update-index", "--add", "--cacheinfo", "120000,%s,link" % git(world.root, "rev-parse", "HEAD:CLAUDE.md"))
+    sha = git(world.root, "commit-tree", git(world.root, "write-tree"), "-m", "no branch names it")
+    put(world.root / ".git/shallow", sha.encode() + b"\n")
+    world.stand_in()
+    assert world.run(commit=sha) == 0 and (world.scratch / "link").read_bytes() == b"RULES\n" and not (world.scratch / "link").is_symlink()
+
+
 def test_a_part_names_the_other_models_the_record_served(world):
     world.no_tree()
     world.stand_in()
diff --git a/forge/tests/test_token_tools.py b/forge/tests/test_token_tools.py
index 1079bdc41..47916d579 100644
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -943,6 +943,22 @@ def test_accept_witness(tmp_path, evs, run_, code, words):
         assert os.path.samefile(w["tree"], root)  # no worktree of w/t-5: --root
 
 
+def test_an_accept_stores_no_secret(tmp_path):  # expected from: dispatch t-11421ZSB edge 2 (pre-commit refuses the journal that holds one)
+    root, key = tmp_path / "r", "AKIA" + "Q" * 16
+    repo(root)
+    rows(root, ("dispatch", B))
+    for note, run_ in (("see " + key, "echo x > ran"), ("n", "echo x > ran && echo " + key)):
+        got, out = jw(root, "accept", note, "t-5", more=["--run", run_])
+        assert got == 2 and "row fixture-key" in out and key not in out and not (root / "ran").exists()
+    show = PY + " -c \"print('AKIA' + 'Q' * 16); print('body' + chr(10) * 30)\""  # its line has left the last 20
+    got, out = jw(root, "accept", "n", "t-5", more=["--run", show])
+    assert got == 0 and "its output is not stored" in out and key not in out and "body" not in json.loads(
+        (root / "logs/journal/s1.jsonl").read_text())["witness"]["tail"]
+    (root / "bakery/s.yaml").write_text("{")
+    got, out = jw(root, "accept", "n", "t-5", more=["--run", "echo a"])
+    assert got == 0 and "not judged for a secret" in out and "[withheld: the secret table cannot be read]" in out
+
+
 def owns_repo(tmp_path, owns, branch, base=None, ahead=None, prep=True):
     root = tmp_path / "r"  # main and origin/main at `base`; w/t-1 with `branch` files (None deletes); origin/main moved on by `ahead`
     repo(root)
diff --git a/forge/tools/chat_gateway.py b/forge/tools/chat_gateway.py
index 83ecfe41c..1104676c8 100644
--- a/forge/tools/chat_gateway.py
+++ b/forge/tools/chat_gateway.py
@@ -698,9 +698,12 @@ def serve_refusal(args):
     if not 1 <= args.idle_exit <= 3600:
         return "--idle-exit must be 1..3600"
     try:
-        scheme = urlsplit(args.upstream).scheme
-    except ValueError:  # an unclosed IPv6 bracket
-        scheme = None
+        parts = urlsplit(args.upstream)
+        scheme, whole = parts.scheme, parts.hostname and parts.port != 0 and not re.search("[\x00-\x20\x7f]", args.upstream)
+    except ValueError:  # an unclosed IPv6 bracket, a port that is no number
+        scheme = whole = None
+    if not whole:
+        return "upstream is no address: https://host/path is wanted, with a readable host and port"
     if scheme != "https" and not (scheme == "http" and is_local(args.upstream)):
         return "upstream must be https (http only for 127.0.0.1)"
     try:
@@ -758,6 +761,9 @@ def cmd_ready(args):
 
 def cmd_stop(args):
     url = "http://127.0.0.1:%d/__gateway/stop" % args.port
+    if not (hello("http://127.0.0.1:%d/api/hello" % args.port, 5)[1] or {}).get("sha"):  # none, or another program's port
+        print("no gateway on port %d" % args.port)
+        return 1
     req = urllib.request.Request(url, data=b"{}", method="POST", headers={"Content-Type": "application/json"})
     try:
         with opener(url).open(req, timeout=5):
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index 6f37504b9..9f895b46b 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -7,6 +7,7 @@ journal.py [--root D] open
 journal.py [--root D] rejects <task>                                              every reject of the task: cause, role of the closed dispatch
 B18: `--event accept --run "<cmd>"` runs cmd in the task's tree before the lock and stores the witness (required when a builder or
 unread-role dispatch is in the window since the last accept); `--event reject --cause spec|capability|recon|tooling` is required.
+A secret (a row of the secret table) in an accept's note or command refuses it; one in the run's output is not stored.
 An accept also prints one `owns check ...` line: the paths of branch w/<task> beyond the owns of its prepare lines, against the
 commit the branch was cut from (its reflog's creation entry), else against origin/main with the reason in that line (a warning only).
 An accept (beside that line) and a return (after its line) also print one `trail ...` line per critic or scout dispatch of the task:
@@ -534,9 +535,10 @@ def task_tree(root, task):
     return root
 
 
-def witness(a, loaded):
+def witness(a, loaded, table):
     """B18 WITNESS: run a.run in the task's tree BEFORE the journal lock; return the witness dict, or None when no run is given
-    and none is needed, or raise Refused. The run is the acceptor's own, never a retelling (H6, H27)."""
+    and none is needed, or raise Refused. The run is the acceptor's own, never a retelling (H6, H27). A tail that a row of `table`
+    (secret_rows) matches is withheld whole: a key's lines stand under the one that matches."""
     entries, bad, _ = loaded
     s = scan(entries).get(a.task, {"win": [], "dod": None})
     if not a.run:  # (the empty string is no run either)
@@ -553,12 +555,17 @@ def witness(a, loaded):
     if head is None:
         raise Refused("cannot find the task's tree: %s" % why)
     proc = subprocess.Popen(a.run, shell=True, cwd=tree, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)  # t-9118 F12
-    tail = [ln.rstrip("\r") for ln in trim.trim_lines(trim.read_lines(proc.stdout, 200), 20)]  # a Windows run ends lines with CR
+    tail = [ln.rstrip("\r") for ln in trim.trim_lines(trim.read_lines(proc.stdout, 200), 20, [r["pattern"] for r in table or []])]  # a Windows run ends lines with CR
     code = proc.wait()
     if code:
         hint = os.name == "nt" and re.search(r"""(?:^|[\s"'=>])/[a-zA-Z]/""", a.run)  # Git Bash's form of a drive path
         raise Refused("refused: the run exited %d; a red run is no witness -- reject with a cause, or fix and rerun%s" % (
             code, "; if a path is the cause: the command shell here is cmd.exe and wants C:\\..., not /c/..." if hint else ""))
+    row = secret_hit(table, tail)
+    if row:
+        print("the run printed what row %s of the secret table matches: its output is not stored, the accept goes on" % row)
+    if row or table is None:
+        tail = ["[withheld: %s]" % ("the output matches row %s of the secret table" % row if row else "the secret table cannot be read")]
     want = dod_command(s["dod"])
     if not want:
         print("no dispatched DoD to compare")
@@ -667,6 +674,37 @@ def secret_gate(root, task):
     raise Refused("secret scan not judged (exit %s): %s; nothing written" % (r.returncode, (r.stderr.strip() or r.stdout.strip() or "no reason")[:300]))
 
 
+def secret_rows(root):
+    """The token rows of the one secret table, for the texts an accept stores: pre-commit refuses the journal that holds one, and
+    its lines are never rewritten. None, with a line printed, when the table cannot be read: a run's output is not stored then."""
+    hooks = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks")
+    if hooks not in sys.path:
+        sys.path.append(hooks)
+    import secret_scan  # late: a hook that loads journal.py alone is not bound to it
+    try:
+        return [r for r in secret_scan.load_table(root) if r["kind"] == "token_regex"]
+    except secret_scan.Cannot as exc:
+        print("--note and --run not judged for a secret, a run's output not stored: %s" % exc)
+        return None
+
+
+def secret_hit(rows, texts):
+    """The id of the first row a text matches, as it is or as a journal line writes it, else None; the value is never told."""
+    import secret_scan
+    forms = [f for t in texts for f in (t, json.dumps(t, ensure_ascii=False))]
+    return next((r["id"] for r in rows or [] for f in forms if r["rx"].search(f) and not secret_scan.is_ref(r, f)), None)
+
+
+def vet_secret(a):
+    """The secret_rows an accept is judged by; raises Refused when its note or command matches one, before the command runs."""
+    table = secret_rows(a.root)
+    row = secret_hit(table, [a.note, a.run or ""])
+    if row:
+        raise Refused("accept refused, nothing run or written: --note or --run matches row %s of the secret table; take the value "
+                      "out (a command reads it from the environment)" % row)
+    return table
+
+
 def beyond(entries, task, diff):
     """COORDINATOR Acceptance, the owns check: the paths w/<task> changed since its cut point (changed(): origin/main when the reflog
     cannot say) that lie outside the union of the owns of the task's prepare lines. A warning line, never a refusal."""
@@ -920,7 +958,7 @@ def write(a, held=False, issued=None):
         if a.event == "accept":  # the one event that reads the journal here: no other event pays a load (re-review t-10501LOQ N2)
             loaded = load(a.root)  # once: the witness and the owns line read this one journal (critic t-10493LOQ F4)
             vet_issued(a, loaded)  # before the witness: no command runs and no check is told for a task nobody issued
-            proof = witness(a, loaded)  # before the lock: a long run holds no one
+            proof = witness(a, loaded, vet_secret(a))  # before the lock: a long run holds no one
             secret_gate(a.root, a.task)  # L-526LOQ: once per accept, after the witness; a refusal writes no line
             diff = changed(a.root, a.task)  # one changed() per accept (its two ancestry runs), shared by both lines below
             print(owns_line(a.root, a.task, loaded, diff))  # a warning after a passing witness; never changes the exit code or the line
diff --git a/forge/tools/other_vendor.py b/forge/tools/other_vendor.py
index fa51c2523..1b281aa0d 100644
--- a/forge/tools/other_vendor.py
+++ b/forge/tools/other_vendor.py
@@ -16,7 +16,6 @@ import re
 import shutil
 import subprocess
 import sys
-import tarfile
 import tempfile
 import time
 import tomllib
@@ -129,7 +128,7 @@ def taken(folder):
 
 def check_places(a):
     if not os.path.exists(os.path.join(a.root, ".git")):
-        refuse("--root", "not the top folder of a checkout")  # git archive in a subfolder packs that subfolder alone
+        refuse("--root", "not the top folder of a checkout")  # the scratch folder is judged against the whole tree
     if taken(a.scratch):
         refuse("--scratch", "exists and is not an empty folder")
     if inside(a.scratch, a.root):
@@ -194,18 +193,26 @@ def as_committed(git_dir):
     """info/attributes outranks a commit's .gitattributes: with these, git hands out and takes in the blobs' own bytes."""
     Path(git_dir, "info").mkdir(exist_ok=True)
     Path(git_dir, "info", "attributes").write_bytes(
-        b"* -export-ignore -export-subst -text -filter -ident -working-tree-encoding\n")
+        b"* -text -filter -ident -working-tree-encoding\n")
+
+
+def write_tree(a, sha):
+    """The commit's files, each as its blob, into the scratch folder: by a repository of our own that reads the root's objects,
+    so any commit the root holds will do (a clone of a shallow root lacks one no branch names)."""
+    git_or_stop(a.root, "ls-tree", "-r", "-l", sha)  # asks each size: a partial root fetches here the blobs it lacks
+    objects, form = git_or_stop(a.root, "rev-parse", "--path-format=absolute", "--git-path", "objects", "--show-object-format").splitlines()
+    with tempfile.TemporaryDirectory() as tmp:
+        git_or_stop(tmp, "init", "-q", "--template=", "--object-format=" + form)
+        Path(tmp, ".git", "objects", "info", "alternates").write_bytes(objects.encode("utf-8") + b"\n")
+        as_committed(os.path.join(tmp, ".git"))
+        # a link becomes a file that holds its text, on every system: followed, it would show another file's bytes or leave the tree
+        for args in (["config", "core.symlinks", "false"], ["config", "core.worktree", a.scratch], ["read-tree", sha], ["checkout-index", "-a", "-f"]):
+            git_or_stop(tmp, *args)
 
 
 def build(a, sha, task):
     os.makedirs(a.scratch, exist_ok=True)
-    with tempfile.TemporaryDirectory() as tmp:
-        tar, clone = os.path.join(tmp, "tree.tar"), os.path.join(tmp, "clone.git")
-        git_or_stop(tmp, "clone", "-q", "--bare", "--shared", a.root, clone)  # a place for attributes outside the root
-        as_committed(clone)
-        git_or_stop(clone, "archive", "--format=tar", "-o", tar, sha)
-        with tarfile.open(tar) as packed:
-            packed.extractall(a.scratch, filter="data")
+    write_tree(a, sha)
     Path(a.scratch, "task.md").write_bytes(task)
     for source in a.input:
         os.makedirs(os.path.join(a.scratch, "input"), exist_ok=True)
@@ -223,7 +230,7 @@ def ready(a, sha, task):
     try:
         build(a, sha, task)
         left = git_or_stop(a.scratch, "status", "--porcelain", "--ignored").splitlines()
-    except (Stop, OSError, tarfile.TarError) as exc:
+    except (Stop, OSError) as exc:
         raise Stop(3, "the tree could not be built, left at %s: %s" % (a.scratch, exc)) from exc
     if left:
         raise Stop(3, "the built tree is not clean, left at %s: %s" % (a.scratch, "; ".join(left[:5])))
```
