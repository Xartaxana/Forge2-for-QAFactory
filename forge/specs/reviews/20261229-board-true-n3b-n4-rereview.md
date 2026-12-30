N3b: fit_with_fixes -- the state and the line follow rules 1 to 4 on 300,000 random histories; two wrong `done` are left, one when git fails at the accept, one for two verdicts in one second (1, 2)
N4: fit_with_fixes -- F1 to F8 are fixed as the patch says; one sentence of `board.md` is false on the joined code (3)

# Re-review of N3b and N4 on the joined branch (t-11543ZSB), ac123d7cd

No finding blocks the merge. 1 to 3 are fixed in this round by the diff at the end. 4 to 6 are gaps of the rules, for the Lead.

## Findings

1. **A `head` is written when git could not say what the tip is. Fault of the code; does not block, fix in the round.** `journal.py::own_tip`: `branch_in_main` answers None on a failure, and None is read as "not in main"; a failed `cut_point` is read as "not the cut point".
   Input: `w/t-1` was moved to a commit of `origin/main` that is not its cut point, `merge-base` against `origin/main` times out, `--done L-1`. Out: `head` = that commit of main, card **done** with nothing of the task in main. Should: no `head`, in work with the line. The same for an empty branch cut from a sibling's piece when the reflog read fails: it lands with the sibling (by reading). Rare: it needs a failing git at that moment.
2. **"Newest verdict" is taken by the second, not by the order of the lines. Fault of the code; does not block, fix in the round.** `cardfacts.py::task_of`, `accepted`: an accept and a reject of one task in one second read as accepted.
   Input: t-1 accepted `done` 4, landed, rejected 4; a critic accepts `done` 5. Out: **done**. Should: in work, for the card has no accepted builder task. Hardly reachable: two commands in one second.
3. **Pages. `board.md`: "A line `done: L-<n>` ... closes a card too" is false when accepted work is not in main.** The Lead's own changed row shows it. "That work is in the main version" also says less than rule 2, which asks all accepted work of the card. And no page tells that an accept after a reject prints the cards taken back. Does not block; texts in the diff.
4. **Gap of the rules: a critic's accept with `done`, then its reject.** The rules give **done**: the accept stays evidence, the reject is nothing. The code follows them. This is a wrong `done` by the text, and section 2 says of a reject that it "took their word back". Not seen: by the Lead's count no critic's task was rejected after its accept; by mine none of the 23 critics' and scouts' tasks tied to a card has a `done`.
5. **Gap of the rules: a critic's reject changes the line.** Builder accepted `left` "review" 3; critic rejected 5, relaunched, accepted bare 7. The rules give "Accepted. What is left was not said" in place of "Left: review", for "a reject of its task" does not leave a critic's out; a "not found in main" is hidden the same way. The state is right. Of 1,325 tasks of critics and scouts 2 were accepted after a reject, neither tied to a card.
6. **Gap of the rules: the window of main.** Section 3 reads main since the creation day of the oldest live card. A card made the day after the accepted commit, and named in `--done`: the list says **done**, the same card judged alone (`set`, `take_all`) says in work, "not found in main"; once the older cards close, the list says so too. The error is on the safe side. Today 0 of 71 live cards differ.

## The two reviews, one by one

Plan review t-11542ZSB:
- F1 fixed: a line does not excuse unlanded work (`F1`, the walk).
- F2 fixed: the floor asks round, reject and the head's accept (`F2`; probe 2).
- F3 fixed: a critic lands with the builders (`F3`, `F3 alone`).
- F4 fixed: a designer's reject is a doubt with a line.
- F5 fixed: every task whose newest verdict is an accept, whenever given; see finding 2.
- F6 fixed for the three cases it names; finding 5 is beside it.
- F7 fixed: both checks read one computed list; the cards taken back are printed.
- F8 fixed: the rows change as listed, `old head` is gone.
- F9 fixed: both columns.

Page review t-11541ZSB: F1 to F6 and F8 fixed, the code equal to its patch by reading; F7 fixed: the table of `serve.worded` is gone, the rows for F1, F2, F4 and for a kept `main_unread` are there. Its later additions (`now.not_landed`, three pages) are right but for finding 3.

## Edges

1. Rules: my own reading of section 3 against `judge`, 300,000 histories of up to 9 events (builder, designer, critic, a task of another card, bare accepts, no head, states set by hand): 0 differ when no two events share a second. With shared seconds 166 differ, some of them to `done` (finding 2); with the diff 43, none to a `done` the rules do not give.
2. The word at the accept, by the command line: first accept bare refused; after `--done` bare passes; after a reject bare refused, `--done` passes. A card with a live task is never done by the facts, so the accept of a live task always has a legal answer.
3. A list that cannot be read: bare and `--done` refused, the second with the file and line; `--left` passes. A slow git: one wait of 30 s at the reading (log or show), then the stored states stand: bare refused, `--done` passes.
4. No branch, no reflog: right. Git fails: finding 1.
5. The walk: 59,040 cases in 1.4 s; it goes red without the head's time in the floor. It cannot see "a round is a doubt": there a round is live or followed by a verdict that decides by itself. Row `M5` holds that.
6. Finding 3. `journal.md` and `session.md` are true.
7. Findings 4 and 6.

The Lead's change of the row hides nothing: it still shows that a move of main alone renews the page (`left` becomes "not found"), and adds that the work must land.

## Standing questions

- Tests (Q5): fit -- expected values come from the spec; the walk never calls `task_landed`. The diff adds one row and one test of two rows.
- DUPLICATION AND CONSISTENCY (Q6): none found: grep of `only_moved|closed_state|newest_word|done_by` and `read_now|judge_all` over `forge`; one judge, one landing test.
- CODE QUALITY (Q7): none found beyond 1 and 2; no added function over 60 lines.
- Architecture (Q10): no frame spec. VARIETY: finding 1, an unknown passed. One road (Q12): fit.
- class completeness: walked: order, equal seconds, role, no head, failing git, unreadable list, one record against the list; readers `list`, `set`, `take_all`, `check --base`, `dispatch.py new`, start hook, page, digest.

## Probe

`mutate_once.py`, clean clone; control 75 passed:

| break | test | outcome |
|---|---|---|
| a round is no doubt | the walk | survived; `M5` goes red (checked in memory, not by the runner) |
| the floor without the head's time | the walk | killed |
| a word once said is never owed again | the accept table | killed, 2 rows |

## Trail

Read: the six given files; `cardfacts.py` whole; `journal.py`, `worklist.py`, `board.md`, `journal.md` in part; ac123d7cd. Taken from the Lead, not rerun: `ci.py --local`.
Live list and journals read only. Scripts in `scratchpad/t-11543-1`: `oracle.py`, `tie.py`, `resid.py`, `e2e.py`, `live.py`.
The diff: its three new cases fail on ac123d7cd by assertion and pass with it; `test_cardfacts.py`, `test_serve.py`, `test_board_digest.py` 123 passed; of `test_journal_dispatch.py` the accept table, 36 passed, and the rows for `cut` and `cannot_say`; the rest of that file was not run with it. The 71 live cards read as before.

replacement texts: 1 to 3 re-read; not re-read: none. Traced through the diff: a tip of its own, the cut point, a commit of main, no branch, no `origin/main` (by reading), each git failure; accept and reject in both orders.

## The diff, against ac123d7cd

```diff
diff --git a/forge/docs/board.md b/forge/docs/board.md
index 581261afd..6b155c5e8 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -17,10 +17,10 @@ The states are open, in work, held, done and dropped. Held means waiting for a n
 looks at the journal and at the commits of the main version (`main`):
 
 - a builder or a designer launched for the card puts it in work. A critic or a scout does not: the card only says who is at it;
-- a card is done when the session, accepting a builder's work, said that nothing of the card is left, that work is in the
-  main version, no worker is at the card, and nothing newer speaks against it: a launch, a rejection, or an accept that
-  says what is left. A line `done: L-<n>` in a commit message of the main version closes a card
-  too, which is how work done without a worker is closed;
+- a card is done when the session, accepting a builder's work, said that nothing of the card is left, all the work accepted
+  for it is in the main version, no worker is at the card, and nothing newer speaks against it: a launch, a rejection, or
+  an accept that says what is left. A line `done: L-<n>` in a commit message of the main version stands for that word of
+  the session, which is how work done without a worker is closed;
 - a held or dropped card stays as it is, whatever the work does. A state a session or you set is moved only by what happens after it.
 
 The usual paths of a card:
diff --git a/forge/docs/journal.md b/forge/docs/journal.md
index 2f8726efd..484677db3 100644
--- a/forge/docs/journal.md
+++ b/forge/docs/journal.md
@@ -53,7 +53,8 @@ python -B forge/tools/journal.py --session <session> --event accept --by lead --
 When the task was issued for a card of the work list, the command also takes `--done <card>` if nothing of the card is left,
 or `--left "<what is left>"`, in the chat language and up to 200 characters. A builder's accept without one of the two
 is refused while the card is unfinished, unless an earlier accept of the task said it and no rejection or new launch
-came since.
+came since. A rejection also takes back what an earlier `--done` said of other cards: the next accept prints those that
+are unfinished and not named again.
 
 The accept does not close the card by itself: after `--done` the card is done once the work is in the main version, and
 the [board](board.md) says until then that the work was not found there.
diff --git a/forge/tests/test_cardfacts.py b/forge/tests/test_cardfacts.py
index 2189280ad..1fdb1e735 100644
--- a/forge/tests/test_cardfacts.py
+++ b/forge/tests/test_cardfacts.py
@@ -95,6 +95,7 @@ ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of
     "F2": (RUN + [E(4, "t-1", "reject"), A(5, head="")], [C("bbb", 3, "x (t-1)", CODE)], {}, "in_work", {}, ["not_landed"]),
     "F3": (RUN + [A(3, done=(), left="review")] + CRITIC, [C()], {}, "done", {"commit": "aaa"}, []),
     "F3 alone": (CRITIC, [C()], {}, "in_work", {"since": T % 5}, ["not_landed"]),
+    "F3 rejected": (SAID + [E(4, "t-1", "reject")] + CRITIC, [C()], {}, "in_work", {}, ["not_landed"]),  # in the second of its accept
     "F4": (SAID + [P("t-2", role="designer"), D(3, "t-2", role="designer"), E(5, "t-2", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
     "F5": (RUN + [A(3, done=(), left="more", head="zzz"), P("t-2"), D(7, "t-2"), A(9, "t-2")], [C(h=8)], {"history": OPENED}, "in_work", {},
            ["not_landed"]),
diff --git a/forge/tests/test_journal_dispatch.py b/forge/tests/test_journal_dispatch.py
index a9c54f940..4d42bce2a 100644
--- a/forge/tests/test_journal_dispatch.py
+++ b/forge/tests/test_journal_dispatch.py
@@ -432,6 +432,17 @@ def test_a_return_on_a_text_says_how_to_accept_it(tmp_path, capsys, owns, text,
     assert '"event": "return"' in (tmp_path / "logs" / "journal" / "s1.jsonl").read_text()
 
 
+# expected from: spec 20261229 board-true-by-itself, section 7: a wrong `done` hides work, so an unknown gives no head
+@pytest.mark.parametrize("fails", ["merge-base", "reflog"])
+def test_no_head_when_git_cannot_say(tmp_path, monkeypatch, fails):
+    import journal
+    root, _, git = cut_repo(tmp_path)
+    real = journal.git_rc
+    assert journal.own_tip(root, "t-1") == git("rev-parse", "w/t-1")
+    monkeypatch.setattr(journal, "git_rc", lambda r, args, *a, **k: (None, None, "slow") if args[0] == fails else real(r, args, *a, **k))
+    assert journal.own_tip(root, "t-1") == ""
+
+
 LEFT = "ы" * 200  # the list's chat language is Russian; 200 is the spec's limit
 WORD = ("accept", {"note": "first", "done": ["L-1", "L-2"]})
 BEFORE = {  # shape: what the journal holds of t-1 after its prepare, an hour apart
diff --git a/forge/tools/cardfacts.py b/forge/tools/cardfacts.py
index 9331b9b20..0106e2f81 100644
--- a/forge/tools/cardfacts.py
+++ b/forge/tools/cardfacts.py
@@ -57,7 +57,7 @@ def take_accept(t, ts, by, o):
 def task_of(task, lines, state=""):
     """One task from its own journal lines. floor: a commit that names the task holds its accepted work only when it is younger."""
     t = {"id": task, "card": journal.task_card(lines, task), "live": state if state in ("open", "pending") else "", "owns": [],
-         "launches": [], "rounds": [], "rejects": [], "accepts": [], "head": "", "head_at": "", "returned": ""}
+         "launches": [], "rounds": [], "rejects": [], "accepts": [], "accepted": False, "head": "", "head_at": "", "returned": ""}
     roles = set()
     for e in lines:
         o, by = e[4], e[1][:-6]
@@ -75,11 +75,12 @@ def task_of(task, lines, state=""):
             t["returned"] = ts
         elif event == "reject":
             t["rejects"].append(ts)
+            t["accepted"] = False
         elif event == "accept":
             take_accept(t, ts, by, o)
+            t["accepted"] = True
     t["builder"] = "builder" in roles
     t["work"] = not roles or not roles <= set(ASIDE)  # a task of unknown role has work of its own to land
-    t["accepted"] = bool(t["accepts"]) and t["accepts"][-1]["at"] >= max(t["rejects"], default="")
     t["floor"] = max(t["rounds"] + t["rejects"] + [t["head_at"]])
     return t
 
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index f6aa9c3c2..7c0dbd12d 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -654,11 +654,17 @@ def cut_point(root, task):
 
 def own_tip(root, task):
     """The tip of w/<task> as the `head` of an accept, "" with no branch and for a tip that holds nothing to land: the cut point, or
-    a commit already in main (a branch that was only moved there; one that landed is found by its commits, cardfacts.task_landed)."""
+    a commit already in main (a branch that was only moved there; one that landed is found by its commits, cardfacts.task_landed).
+    "" too when git cannot say which it is: a commit of main taken for a head would read as landed work."""
     tip = (git_text(root, ["rev-parse", "--verify", "-q", "refs/heads/w/" + task])[0] or "").strip()
-    if not tip or tip == cut_point(root, task)[0]:
+    cut, why = cut_point(root, task) if tip else (None, "")
+    if not tip or tip == cut or why.startswith("cannot say"):
         return ""
-    return "" if any(branch_in_main(root, tip, main=ref)[0] for ref in ("refs/remotes/origin/main", "refs/heads/main")) else tip
+    for ref in ("refs/remotes/origin/main", "refs/heads/main"):
+        absent = git_rc(root, ["rev-parse", "--verify", "-q", ref], ok=(0, 1))[0] == 1
+        if not absent and branch_in_main(root, tip, main=ref)[0] is not False:
+            return ""
+    return tip
 
 
 def pick_base(root, task):
```
