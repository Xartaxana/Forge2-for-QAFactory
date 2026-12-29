fit_with_fixes -- F1 and F3 to F8 are mended, F2 for one order of roles only; three fixes R1 to R3 before the merge, none blocks
failure_class: capability

# Verdict t-11510ZSB: re-review of the card at launch and accept (node N2, t-11495ZSB)

Reviewed: `bce547ce8` against `42823d4d1` (the given diff is byte-equal to `git diff`), played at `7081dba59`. The branch head moved during the review to `055fa6a9a` (spec, report, verdict only); the patch below applies there.

## Findings

All three are fixed in this round by the one patch at the end.

**R1, before merge. A reviewer's `none` still frees the builder when the reviewer came first.** `dispatch.py::earlier_work`, the "else of any role" branch. Input: critic `new --work "none -- a review"`, then builder `--task` with no flag. Output: exit 0, the builder's line gets `none -- a review`, and his accept then asks for nothing. Expected: `missing: work` with ready flags. The same with critic L-1, critic `none`, builder. 8 of 734 tasks with a builder since 1 December were prepared for another role first (main checkout's journals, `prepare` lines by `ts`). It follows the letter of section 2, so the patch adds a sentence to the spec: the Lead's decision.

**R2, before merge. The fix breaks a reviewer's launch after the builder changed cards.** Same function, "same role first". Input: builder L-1, critic with no flag, builder `--work L-2`, critic with no flag. Now the critic's line gets the old L-1; with L-1 closed the launch is refused (`the task's earlier value ... the card is done`). At 42823d4d1 the newest line, L-2, was taken (read from its code). Patch: only a role whose accept owes a word is treated apart; every other role takes the newest value, as section 2 says.

**R3, before merge. `--left` is stored where nobody will read it.** `journal.py::word_problems`.
(a) Own card done or dropped, `--left "ы"`: exit 0, stored. Section 3 judges and shows only cards that are not closed, so what is left is lost in silence.
(b) Builder `none -- b`, critic L-1, `--left`: exit 0, though by section 3 (the builder's line first) the task has no card.
The cause of (b) is a second rule for "the task's card", with the roles typed out beside `journal.ROLES`. Patch: `task_card` itself is the rule of section 3, so N3 can call it as its spec already says; (a) and (b) are refused with a door.

## F1 to F8

- F1: mended -- own card done or dropped: no flag, exit 0; `--done` on it: `leave it out`. Remainder: R3 (a).
- F2: not wholly -- builder L-1, critic `none`, builder: L-1. Other order: R1; side effect: R2.
- F3: mended -- flags one a line below the refusal, with one fault and with two.
- F4: mended for both inputs named; neighbours: R3.
- F5: mended -- on the live list `held_by_word` is true for L-252JGZ and false for the five other held cards, whose notes name no owner.
- F6: mended -- "the task's earlier value" and three doors.
- F7: mended -- `queue_rank`; no rows file is needed when nothing is live.
- F8: mended -- the three mutants that survived are killed.

## The edges of the dispatch

1. Above.
2. R1, R2. Reviewer with a card, then builder: the card is kept.
3. Accept with no flag: closed or dropped, passes; held, asked, `--done` and `--left` both pass; absent, no list, broken list: asked, `--done` refused with its reason, `--left` passes. No fix there: an older checkout may lack a new card, and asking is the safe side.
4. One fault, two, and a soft one (`--owns ""`): flags last, one a line. Refusal not about the card, or a bad `--work`: no flags printed.
5. Callers: `form_problems` has two, `new` and `refusal`, both print `a.flags`; `refusal` is called by one test, green. The other changed functions are called in their own module only (Grep over py, json, yml, which found the definitions too).
6. R2. Nothing else found.

## Verdict lines

- Q1 fit to the spec: fit_with_fixes -- R1, R3.
- Q2 silent points: fit_with_fixes -- R1; the absent card goes the safe way.
- Q3 seams: fit -- the merge of main touches none of the node's files.
- Q4 class: fit_with_fixes -- both doors walked; R1 is F2's other order, R3 is F4's neighbour.
- Q5 tests: fit_with_fixes -- no row for R1 to R3; the patch adds them. With it the node adds 129 test lines and 174 code lines (`git diff --numstat` from 89b94ef09). No duplicate row.
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- R3, the card rule and the role list; no other second implementation found by the same Grep.
- Q7 CODE QUALITY: fit -- short functions, no dead branch.
- Q8 hygiene: fit -- no CR in the patch.
- Q9 ratchets: not judged -- `gh` lists no run and no pull request of the branch. Request: a draft pull request after the patch.
- Q10 invariants: n/a. VARIETY: fit_with_fixes -- R2 stops a launch, with doors.
- Q11 judgment in code: fit -- code asks, never decides.
- Q12 one road: fit -- no language, project or host by name.
- factory node, Go: n/a. otherwise: fit_with_fixes -- R1 to R3.
- docs: fit -- node N4 holds the pages.

class completeness: axis 1, both doors, crossed with role order, card state (open, held, done, dropped, absent), list (none, broken) and number of faults.

replacement texts: R1 to R3 and the two spec sentences re-read; not re-read: none

## Probe

`mutate_once.py`, clean clone of 7081dba59; control before it: 37 passed, 234 deselected in 131.17s; tree clean after.

| mutant | outcome |
|---|---|
| `task_card`: any role counts | killed (`critic after`) |
| `missing_work`: `shown = live` | killed |
| `earlier_work`: oldest value | killed |

## Trail

- Read: the diff, the first verdict, the spec; the changed functions with their callers; `queue_rank`, `read_store`, `refusal_text`.
- Scenarios in throwaway repositories, on the fixed tree and the patched one: 9 launch orders, which differ only as R1 and R2 say, and 55 accepts, which differ only as R3 says. 6 refusals on the fixed tree; 3 of them on the patched one, the same.
- Patched tree: the card rows of both test files and the `refusal` row of `test_dispatch_line.py`, 40 passed, 296 deselected in 171.64s; on 055fa6a9a with the final patch, `-k "reviewers_none or closed"`: 6 passed, 267 deselected in 12.14s.
- Not run: the whole test files, `test_writers_model.py`, `test_token_tools.py`. The patch changes `journal.py` and `dispatch.py`, so the Lead's runs of the last two are owed again after it.

## The patch (R1, R2, R3)

`git apply` on 055fa6a9a.

```diff
diff --git a/forge/specs/20261229-board-true-by-itself-spec.md b/forge/specs/20261229-board-true-by-itself-spec.md
index 30b9920e3..73386734a 100644
--- a/forge/specs/20261229-board-true-by-itself-spec.md
+++ b/forge/specs/20261229-board-true-by-itself-spec.md
@@ -59,7 +59,7 @@ the branch still exists, on the machine, or on who pressed the button. A branch
 **`dispatch.py new` with no card is refused**, only where the list exists and holds a live queued card:
 
 - `--work L-n` names the card. `--work "none -- <why>"` is legal for work that moves no card (a calibration, a retro).
-- With `--task <id>` and no `--work`, the value of that task's newest `prepare` line is taken.
+- With `--task <id>` and no `--work`, the value of that task's newest `prepare` line is taken. A builder takes its own newest value, else a card another role named: another role's `none` is no answer for the builder.
 - The refusal prints at most five cards in work, by queue order, each as a ready flag:
   `--work L-705ZSB   Forge как отдельный фреймворк`.
 - The flag is not `--card`: that one names a row of the carry ledgers (`carry_line`), another store.
@@ -72,7 +72,7 @@ the branch still exists, on the machine, or on who pressed the button. A branch
 - `--done L-n[,L-n]`: nothing of these cards is left once this work is in main. It may name cards other than the task's own: one branch often finishes several.
 - `--left "<what is left>"`: of the task's own card, at most 200 characters, in the chat language.
 
-A builder's accept is refused unless `--done` names the task's card or `--left` is given. Both are legal together, except when `--done` names that card. An absent, closed or question card in `--done` is refused. The refusal says: "the merge is not something left: code sees it". A task whose own card is already done or dropped owes no word (critic t-11503ZSB, confirmed by the Lead). The field `done` is a list. The word on a card is the newest accept that names it in `done`, or that says `left` for a task whose `work` it is.
+A builder's accept is refused unless `--done` names the task's card or `--left` is given. Both are legal together, except when `--done` names that card. An absent, closed or question card in `--done` is refused. The refusal says: "the merge is not something left: code sees it". A task whose own card is already done or dropped owes no word (critic t-11503ZSB, confirmed by the Lead). `--left` on such a card is refused, with the door `worklist.py set <id> --state open`: the page shows no line on a closed card. The field `done` is a list. The word on a card is the newest accept that names it in `done`, or that says `left` for a task whose `work` it is.
 
 For other roles both flags are optional. This is the one judgment code cannot make. It is asked where a verdict is given anyway, by a refusal, so
 nobody has to remember it. One accept of a many-node card says `--left`; the last says `--done`.
diff --git a/forge/tests/test_dispatch_checks.py b/forge/tests/test_dispatch_checks.py
index 7e18b8425..a8d09ab91 100644
--- a/forge/tests/test_dispatch_checks.py
+++ b/forge/tests/test_dispatch_checks.py
@@ -472,6 +472,14 @@ def test_a_second_prepare_keeps_the_card(tpl, tmp_path, capsys):  # expected fro
         assert (got, lines[-1].get("work")) == (0, want), (role, flag, out)
 
 
+def test_a_reviewers_none_is_no_word_for_the_builder(tpl, tmp_path, capsys):  # expected from: N2 edges; --task takes the newest value
+    root = listed(tpl, tmp_path / "r")
+    task = launched(root, capsys, ["--work", "none -- a review"], role="critic")[2][0]["task"]
+    for role, flag, code, want in [("builder", [], 2, "none -- a review"), ("builder", ["--work", "L-1"], 0, "L-1"), ("critic", [], 0, "L-1")]:
+        got, out, lines = launched(root, capsys, ["--task", task, *flag], role=role)
+        assert (got, lines[-1].get("work"), "missing: work" in out) == (code, want, bool(code)), (role, flag, out)
+
+
 def test_the_ready_flags_stand_one_a_line_beside_another_fault(tpl, tmp_path, capsys):  # expected from: section 2: at most five, in work
     records = [{"id": "L-%d" % n, "kind": "task", "topic": "t", "text": "x", "title_ru": "title", "source": "s", "created": "2026-11-01",
                 "state": "open" if n == 1 else "in_work"} for n in range(1, 8)]
diff --git a/forge/tests/test_journal_dispatch.py b/forge/tests/test_journal_dispatch.py
index 0e2fe7faf..c7d02668f 100644
--- a/forge/tests/test_journal_dispatch.py
+++ b/forge/tests/test_journal_dispatch.py
@@ -456,6 +456,7 @@ LEFT = "ы" * 200  # the list's chat language is Russian; 200 is the spec's limi
     ("before this node", [], 0, ""),
     ("closed card", [], 0, ""),
     ("closed card", ["--done", "L-3"], 2, "leave it out"),
+    ("closed card", ["--left", "ы"], 2, "the card is done"),
     ("critic after", [], 2, "needs --done L-1"),
     ("scout", ["--done", "L-1", "--left", "ы"], 2, "drop one"),
     ("none -- x", ["--left", "ы"], 2, "t-1 has none"),
diff --git a/forge/tools/dispatch.py b/forge/tools/dispatch.py
index 5d3825170..6e1f09284 100644
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -523,11 +523,13 @@ def held_by(entries, task, owns, root):
 
 
 def earlier_work(root, task, role):
-    """The `work` of the task's newest prepare line of this role that holds one (a critic's `none` is no word on the builder's
-    card), else of any role, else None."""
+    """The `work` of the task's newest prepare line that holds one, else None. A role whose accept owes a word (journal.ASKED) takes
+    its own newest value, else a card another role named: the `none` of a reviewer is no word on the builder's card."""
     got = [(o.get("role"), str(o["work"])) for o in (e[4] or {} for e in journal.load(root)[0])
            if o.get("task") == task and o.get("event") == "prepare" and o.get("work")]
-    return ([w for r, w in got if r == role] or [w for _, w in got] or [None])[-1]
+    if role in journal.ASKED:
+        got = [x for x in got if x[0] in journal.ASKED] or [x for x in got if x[1].split(" ")[0] != "none"]
+    return got[-1][1] if got else None
 
 
 def held_by_word(rec):
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index a4b68e47b..b4d68c3cb 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -964,20 +964,22 @@ def judge(a, loaded, held, issued):
     return a.task or "", extra, repeat_line(a, entries)
 
 
-def task_card(entries, task, roles=ASKED):
-    """The card of the task's newest prepare line of these roles; "" with none, `none -- <why>`, or a line from before `work`."""
-    works = [o.get("work") for o in (e[4] or {} for e in entries)
-             if o.get("task") == task and o.get("event") == "prepare" and o.get("role") in roles]
-    card = str(works[-1] or "") if works else ""
+def task_card(entries, task, owed=False):
+    """The card of the task: the `work` of its newest builder prepare, else of its newest prepare of another role (with `owed`,
+    the builder's alone: its accept owes a word); "" with none or `none -- <why>`. A line from before `work` is passed over."""
+    works = [(o.get("role") in ASKED, str(o["work"])) for o in (e[4] or {} for e in entries)
+             if o.get("task") == task and o.get("event") == "prepare" and o.get("work")]
+    works = [w for asked, w in works if asked] or [w for _, w in works if not owed]
+    card = works[-1] if works else ""
     return card if re.fullmatch(id_form("L"), card) else ""
 
 
-def closed_card(root, card):
-    """True when the list says the card is done or dropped: no word on it is owed, and --done would be refused."""
+def closed_state(root, card):
+    """`done` or `dropped` when the list says so of the card, else "": no word on a closed card is owed, and none is taken."""
     import words  # late: words.py imports this module
     import worklist  # late: worklist.py imports this module
     data = worklist.read_store(root)[0] or {}
-    return any(r["id"] == card and r["state"] in words.CLOSED for r in data.get("records", []))
+    return next((r["state"] for r in data.get("records", []) if r["id"] == card and r["state"] in words.CLOSED), "")
 
 
 def done_problems(root, ids):
@@ -1014,15 +1016,18 @@ def left_problems(root, left):
 
 def word_problems(a, entries, done):
     """The rule between the two flags and the task's own card; a second accept, and one on a closed card, is asked for nothing."""
-    card = task_card(entries, a.task)
     if a.left is not None:
-        own = card or task_card(entries, a.task, ("scout", "critic", "designer"))
+        own = task_card(entries, a.task)
         if not own:
             return ["--left is about the task's own card and %s has none: leave it out" % a.task]
-        return ["--left speaks of %s and --done says nothing of it is left: drop one" % own] if own in done else []
+        if own in done:
+            return ["--left speaks of %s and --done says nothing of it is left: drop one" % own]
+        state = closed_state(a.root, own)
+        return ["--left speaks of %s and the card is %s: leave it out, or worklist.py set %s --state open first" % (own, state, own)] if state else []
+    card = task_card(entries, a.task, owed=True)
     if not card or card in done or any(e[4] and e[4].get("task") == a.task and e[4].get("event") == "accept" for e in entries):
         return []
-    if closed_card(a.root, card):
+    if closed_state(a.root, card):
         return []
     return ["accept of %s needs --done %s or --left \"<what is left of %s>\" (the merge is not something left: code sees it)" % (a.task, card, card)]
 
```
