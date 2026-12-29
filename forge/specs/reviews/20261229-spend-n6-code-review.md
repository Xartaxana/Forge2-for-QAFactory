# Code review: N6, a cloud session sends its counts (t-11604ZSB)

Tree: `w/cloud-send..1457513d2`, spec: section 8 of forge/specs/20261229-spend-all-devices-draft.md. Critic, 29.12.2026.

N6 code (spend_share.py): blocker -- `gh` is not told which host to ask, so with `GH_HOST` set another repository of the same path answers for the named one (1)
N6 tests: fit_with_fixes -- three of three mutants survived (2)
N6 pages and skill: fit_with_fixes -- no way to stop or correct the cloud's sending, one unclear sentence (3, 4)
Section 8 itself: fit_with_fixes -- the call without a host is its own text; no live acceptance is asked (1, 5, 6)
failure_class: spec
class completeness: axis 1 walked (all readers of the setting, of `visible` and of the device's identity); surface of 1 walked: what else in the environment changes the answer of `gh`

With the patch below the code, tests and page are fit. It applies to 1457513d2 by `git apply`.

## Findings

1. **The visibility of another repository can be taken for the named one's.** spend_share.py:114. Blocks the merge.
   - The address is held to `github.com`, but the call is `gh api repos/<path>`. By `gh`'s own help, `GH_HOST` names the host "for commands where a hostname has not been provided", and the whole environment is passed on.
   - Scenario: a company's cloud environment, or a computer with the variable set by hand (the spec's own edge), has `GH_HOST` of its own GitHub server. The setting names `https://github.com/you/repo`, which is public; the server holds a private `you/repo`. `gh` says `private`, git pushes to the public one. Folder names with the user's name are out and cannot be taken back.
   - Rare: it needs the same path on both hosts. It blocks because the named edge is absolute, and the page promises "only a repository on `github.com` that `gh` calls `private`". The commoner effect is a false refusal.
   - Traced from the code and the help text; not run, since no live call of `gh` is allowed.
   - Fix: `--hostname github.com`. Without `GH_HOST` that is the documented default, so the call measured in the third session should stay the same (estimate, not verified on a cloud host).

2. **Three promises of section 8 have no killing row.** test_spend_share.py:329-344. Fix before merge.
   - "Exit 0 and the one word": the mutant without `if code == 0` survives. The row of exit 1 carries a 403 text, which is unknown by its words alone. Fix: exit 1 with the word `private`.
   - Test (b) asks that "both conversations stand in the branch"; the story looks at `s-one` only. The mutant `break` for `continue` in `copy_own` survives: every conversation after the one left alone is silently not sent, exit 0. Fix: one assertion.
   - Item 3, "On a computer nothing changes": the mutant without `cloud and` survives. A computer's corrected, smaller count would then never reach the others. Fix: a short scene in the same story.

3. **The page does not say how to stop or correct the cloud's sending.** spend-devices.md:103 and the section "Cloud sessions". Fix before merge.
   - "To stop, delete `setting.json`: nothing is sent any more." A person who does so in a cloud session sends again from the next one: the setup script writes the file. The refusals that say `write another "device" in <path>` lead to the same file.
   - Fix: two sentences.

4. **"A page made before the send does not show it in the repository."** spend-devices.md:75. Fix before merge. The page is not in the repository, and "it" has no clear noun. Fix: "does not show that session".

5. **The way out is said where it is not one.** spend_share.py:46, spec item 5. Fix before merge.
   - For an address on another host, no `gh`, a time-out, or a repository already attached, the line still orders "attach it with the add_repo tool ... then run again". The skill attaches first, so at a close the order is usually already carried out.
   - Fix: "if this session has not attached it: add_repo tool, access push, then run again".

6. **Spec text to bring in line** (the Lead's file, not in the patch). Fix before merge.
   - Item 1: `gh api --hostname github.com repos/<path> -q .visibility`. Item 5: the words of finding 5.
   - Section 5, "What a person sees", row "public": it still holds "answers without a login, so it is public". The code says `<url> is public: nothing was sent. Make it private, or name another in <path>`.
   - Section 8 names no live acceptance, though section 5 does. Not measured by anyone: (a) whether the host's git config rewrites the address (`insteadOf`): `check_address` runs before the visibility question and would refuse every send; (b) `gh` for a repository that is not attached; (c) whether `setting.json` written by the setup script is there in a later session; (d) the whole command at a close. Each fails to the safe side, so this does not block the merge. Add: "Lead's acceptance: one live close of a cloud session with the setting; the record stays open until then."

## Standing questions

- Q1 fit to the spec: items 2, 3, 4, 7 and 8 as written; 6 word for word in meaning; 1 as written, and the text itself is short (finding 1). No unknown word, exit or cap becomes a pass.
- Q2 silent points: another case of the host name, a port, a trailing slash go to "unknown" or to `gh`'s answer: safe. A cloud setting with no `device` takes the machine's name; the page says to keep the line: accepted. An unreadable setting on a cloud host is silent at the start and told at the close: within item 4.
- Q3 seams: additive; session_start.py, child.py and spend_counts.py are untouched. The unloadable hook falls to git, which on the host says public or cannot open: nothing is sent.
- Q4 class: finding 1's neighbours: `GH_REPO` fills only commands that work on a local repository; `GH_DEBUG` or a warning on the joined stderr adds words, so unknown; the cap and a missing `gh` are unknown. Finding 3's neighbours: the sections "The setting" and "When it says no" are true for the cloud.
- Q5 tests: expected values come from section 8; no duplicate row; one world per story. The exact added lines, by `git diff --numstat` against w/cloud-send: 39 test and 43 code now, 45 and 45 with the patch.
- Q6 DUPLICATION AND CONSISTENCY: none to change. `on_cloud` repeats the wrapper of `cloud()` (forge/hooks/budget.py:629) and of `on_cloud()` (forge/tools/dispatch.py:675); the rule itself is one, `session_start.cloud_text`, and section 8 orders the function here. Grepped `cloud_text|CLAUDE_CODE_REMOTE|on_cloud` over forge and .claude (py, sh, md; specs left out). The `gh` call goes through `child.run_child`, the text of git through `git_rc`: reused.
- Q7 CODE QUALITY: none found: no new function over 15 lines or 2 levels; no unread result.
- Q8: LF in the four files checked with `ls-files --eol`; no CR in the patch.
- Q9: no baseline row in the diff.
- Q10, Q12: one road: the start line, the button (serve.py starts `spend_share.py --page`) and the close all pass `share` -> `check` -> `visible`; the identity is read only in `send`. Unknown refuses one send, blocks nothing else and is said.
- Q11: no judgment of a role in code; the skill's sentence names a tool, a right and what to do when refused.
- Pages: the four of the `docs:` lines read against the whole diff; close.md row 5, board.md and README.md stay true. The mechanisms row stays true.
- Builder's `similar:` holds; `friction:` honest (not measured). The two sentences the Lead mended are true.

## Spot-checks

- Never less, when the part of a transcript begins in a later month: it goes into another month's folder, and both files stand; `spend_counts.choose` counts the one with the most tokens. No double count.
- Two cloud sessions closing together: `copy_own` runs again after each `take`, so the comparison is made against the newest branch.
- A computer named `cloud`: its 16 digits never equal the word; refused both ways.
- Cost at the start of a computer with the setting: `on_cloud` took 0.011 s in one run here; stdout is not replaced by the import.
- Journal rows of a cloud session are not added again once its counts are fetched: `total.local` holds the fetched ids (spend.py, `pour`).

## Patch

Applied in a copy and run there: `50 passed in 24.38s`; pyflakes silent; `refs: green`; size_ratchet exit 0; `git apply --check` on a second clean clone of 1457513d2 passes.

```diff
diff --git a/forge/docs/spend-devices.md b/forge/docs/spend-devices.md
index c7a6285fa..97e626293 100644
--- a/forge/docs/spend-devices.md
+++ b/forge/docs/spend-devices.md
@@ -72,7 +72,9 @@ echo '{"repository": "https://github.com/you/your-private-repository", "device":
 
 - All cloud sessions are one device, `cloud`. Keep the `device` line, and give that name to no computer.
 - A session sends at its close: the agent opens the repository to the session and runs the command. A session that ends
-  without a close is not sent. A page made before the send does not show it in the repository.
+  without a close is not sent. A page made before the send does not show that session.
+- To correct the setting, change these lines in the setup script: a `setting.json` changed inside a session serves that
+  session alone.
 - The Claude GitHub App must be allowed to open the private repository.
 - Whoever may use or edit the environment can read the address in its setup script.
 - The host signs every request there, so a question with no login proves nothing. The tool asks `gh` for the visibility of
@@ -101,7 +103,7 @@ The line begins `spend: not shared:`, and the command ends with exit code 3 (2 w
 ## Stopping, and dropping a computer
 
 To stop, delete `setting.json`: nothing is sent any more, and the page shows this computer alone. The counts stay in
-your home folder.
+your home folder. To stop [cloud sessions](#cloud-sessions), remove the two lines from the setup script.
 
 To drop a computer from the others' page, delete its `setting.json` first, then delete its folder in the branch
 `forge-spend` of the repository. To start over, delete the branch.
diff --git a/forge/tests/test_spend_share.py b/forge/tests/test_spend_share.py
index 7f75553da..c92141eeb 100644
--- a/forge/tests/test_spend_share.py
+++ b/forge/tests/test_spend_share.py
@@ -321,17 +321,17 @@ def no_cloud(monkeypatch):
 def cloud(monkeypatch, code=0, out=b"private\n", capped=False):  # a cloud host whose gh answers so; the calls made of it
     calls = []
     monkeypatch.setenv("CLAUDE_CODE_REMOTE", "true")
-    monkeypatch.setattr(child, "run_child", lambda argv, *a, **k: calls.append(argv[1:3]) or (code, out, capped))
+    monkeypatch.setattr(child, "run_child", lambda argv, *a, **k: calls.append(" ".join(argv[1:5])) or (code, out, capped))
     return calls
 
 
 @pytest.mark.parametrize("gh,verdict", [  # section 8, item 1; the last row's address is not on github.com
     ((0, b"private\n"), "private"), ((0, b"public\n"), "public"), ((0, b"internal\n"), "public"),
-    ((0, b"true\nprivate\n"), "unknown"), ((1, b"HTTP 403\n"), "unknown"), ((None, b""), "unknown"),
+    ((0, b"true\nprivate\n"), "unknown"), ((1, b"private\n"), "unknown"), ((None, b""), "unknown"),
     ((0, b"private\n", True), "unknown"), ((0, b"private\n", False, HTTPS), "unknown")])
 def test_a_cloud_host_asks_gh_what_is_private(monkeypatch, gh, verdict):
     calls, url = cloud(monkeypatch, *gh[:3]), (gh[3:] or ["https://github.com/you/repo.git"])[0]
-    assert VISIBLE(url)[0] == verdict and calls == ([] if url == HTTPS else [["api", "repos/you/repo"]])
+    assert VISIBLE(url)[0] == verdict and calls == ["api --hostname github.com repos/you/repo"] * (url != HTTPS)
 
 
 def test_cloud_sessions_are_one_device_that_never_sends_less(tmp_path, monkeypatch, capsys, world):
@@ -341,9 +341,15 @@ def test_cloud_sessions_are_one_device_that_never_sends_less(tmp_path, monkeypat
         session(joins(tmp_path, monkeypatch, name, url, "cloud"), "s-one", reply("m-one", input_tokens=tokens))
         assert send(root) == 0, capsys.readouterr().err
         assert json.loads(git(url, "show", "forge-spend:cloud/2026-02/s-one.json"))["rows"][0][5] == stands
+        assert "cloud/2026-02/s-%s.json" % name in held(url)  # the file after the one left alone is still sent
+    with monkeypatch.context() as pc:  # the same folder sent by a computer: its own count is the truth, a smaller one too
+        pc.setattr(spend_share, "on_cloud", lambda: False)
+        pc.setattr(spend_share, "computer", lambda home: "cloud")
+        session(joins(tmp_path, monkeypatch, "pc", url, "cloud"), "s-one", reply("m-one", input_tokens=2))
+        assert send(root) == 0 and json.loads(git(url, "show", "forge-spend:cloud/2026-02/s-one.json"))["rows"][0][5] == 2
     joins(tmp_path, monkeypatch, "new", url, "cloud")
     monkeypatch.setattr(spend_share, "visible", VISIBLE)  # gh is not asked of a file address: unknown
-    assert send(root) == 3 and "; attach it with the add_repo tool, access push, then run again\n" in capsys.readouterr().err
+    assert send(root) == 3 and "; if this session has not attached it: add_repo tool, access push" in capsys.readouterr().err
     assert spend_share.at_session_start(root) == ""  # never sent, and silent there
     monkeypatch.setitem(sys.modules, "session_start", None)  # a hook that cannot be loaded: a computer, which asks git
     assert VISIBLE(url)[0] == "public" and calls == []
diff --git a/forge/tools/spend_share.py b/forge/tools/spend_share.py
index 56515da30..ff3899eea 100644
--- a/forge/tools/spend_share.py
+++ b/forge/tools/spend_share.py
@@ -43,7 +43,8 @@ ELSEWHERE = ("your git settings send %s to another address: nothing was sent. Lo
              "remote.*.url and remote.*.pushurl in git config --global --list")
 PUBLIC = "%s is public: nothing was sent. Make it private, or name another in %s"
 UNKNOWN = "cannot tell whether %s is private: nothing was sent (%s); %s"
-AGAIN, ATTACH = "the next run tries again", "attach it with the add_repo tool, access push, then run again"  # ATTACH: cloud
+AGAIN = "the next run tries again"
+ATTACH = "if this session has not attached it: add_repo tool, access push, then run again"  # on a cloud host
 SHUT = "git cannot open %s: it does not exist, or this computer has no login for it. Run once by hand: git ls-remote %s"
 NOT_OURS = "the branch forge-spend of %s holds other files: nothing was sent. Name another repository in %s"
 TAKEN = 'the name %s is taken by another computer, or by this one before %s was removed: write another "device" in %s'
@@ -111,7 +112,8 @@ def host_says(url, timeout):
     found = re.fullmatch(r"https://github\.com/(.+)", url)
     if not found:
         return "unknown", "only a repository on github.com can be asked about here"
-    argv = ["gh", "api", "repos/" + found.group(1).removesuffix(".git"), "-q", ".visibility"]
+    # the host is named: GH_HOST would ask another one about a repository of the same path
+    argv = ["gh", "api", "--hostname", "github.com", "repos/" + found.group(1).removesuffix(".git"), "-q", ".visibility"]
     code, out, capped = child.run_child(argv, dict(os.environ), "", timeout, err=subprocess.STDOUT)
     if capped or code is None:
         return "unknown", "gh gave no answer in time" if capped else "gh cannot be started"
```

replacement texts: 1 to 6 re-read; not re-read: none. Inputs traced through the patched code: `private`, `public`, `internal`, two words, exit 1, no `gh`, the cap, another host (all by the table); a file address on a cloud host (the refusal's line); a greater, a smaller and a computer's smaller count (the story).
Not verified: how long an environment already kept goes on writing the old setting after the script is changed; the page's new sentence claims nothing about it.

## Trail

Read: the diff; spend_share.py, spend_counts.py, child.py, test_spend_share.py whole; the spec's sections 5, 7 to 14; the facts; the build report; spend-devices.md, SKILL.md, CLOUD.md; parts of session_start.py (`cloud_text`, `tool_note`, `run`), dispatch.py, budget.py, spend.py (from `saved` to `counts`), serve.py (by grep), journal.py (`git_rc`), mechanisms.json, spend.md, session.md, TESTING.md. Mechanical layer taken from the dispatch, not run again.

Probe, in a clone of the branch at 1457513d2 (the worktree itself was not touched), status empty before and after each:

```text
control: pytest forge/tests/test_spend_share.py -k "cloud or less"          9 passed, 41 deselected in 5.03s
mutant 1: copy_own, `continue` of the never-less rule -> `break`            outcome: survived  (story)
mutant 2: host_says, `if code == 0 else None` dropped                       outcome: survived  (gh table)
mutant 3: copy_own, `if cloud and spend_counts.tokens(` -> without `cloud`  outcome: survived  (story)
```

The limit of three runs is used up: that the patched rows kill these three is traced, not run. Mutant 1: `s-two` is absent, the new assertion fails. Mutant 2: exit 1 with `private` gives private, the row wants unknown. Mutant 3: 11 stays, the scene wants 2. Worth one run each by the Lead after the patch.

```text
gh api --help             --hostname string   The GitHub hostname for the request (default "github.com")
gh help environment       GH_HOST: specify the GitHub hostname for commands where a hostname has not been provided, or
                          cannot be inferred from the context of a local Git repository.
```
