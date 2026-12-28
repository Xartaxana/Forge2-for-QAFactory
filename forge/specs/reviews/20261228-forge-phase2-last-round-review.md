# Review: the last round of phase 2 (t-11432ZSB)

Reviewed: `d4b8882f2..9ceb3a486`. Critic: claude-opus-5-6, 28.12.2026. The decision is the coordinator's.

**Verdict: fit_with_fixes**, nothing blocks. One new test row can never fail; one comment says too much.

## Verdict lines

- edge 1, the gateway split: fit -- 20,000 generated streams through the old and the new reader: 0 differ in result or error
- edge 2, the journal: fit -- all 12 events of BY_HAND refuse, exit 2, 0 bytes written, the value not shown; no hook and no call of `dispatch.py` writes one of them; ordinary notes pass (`accept`: in its test)
- edge 3, line by line: fit_with_fixes -- the code is right, its test is empty (finding 1)
- edge 4, the count sentence: fit -- one reading: the exemption stands inside the bracket about test code, so moved lines of other code still count; "only" keeps a changed check counted; no duty lost; TESTING.md item 5 names this sentence as the count, critic.md and designer.md rest on item 5; 49,994 of 50,000 bytes
- edge 5, CLOUD.md: fit -- a rule taken out of it is red (exit 1, 4 cuts); the same cut with the old list is green
- Q1, Q2, Q3, Q8, Q10, Q11, Q12: fit
- Q4 class: fit -- journal, commit scan and push scan read one table, line by line
- Q5 tests: fit_with_fixes -- two mutants killed, one survived (finding 1)
- Q6 DUPLICATION AND CONSISTENCY: none found: `add_choice`, `BY_HAND`, `is_ref`, `numstat` grepped
- Q7 CODE QUALITY: fit_with_fixes -- finding 2; complexity 15 and 6, limit 20
- Q9 ratchets: fit -- green on the runner; `rule-cuts.json files` is raised on W-917ZSB, the owner's word, and it widens the check
- factory lines of ROLES.md: not applicable, no `factory/` file in the diff
- class completeness: walked: the 12 events and the 6 others; reference and real value in the first, middle and last line, CRLF, tab, a key split over two lines (spared, as the scan does)

## Findings

1. fix before merge -- `forge/tests/test_token_tools.py::test_an_accept_stores_no_secret`, the row with `$TOKEN` (960-961). The test's table holds one row, `fixture-key`, and no header row, so nothing can match this note. With the old code of `secret_hit` put back the test stays green. Fix: a header row with a `ref` in the table, and a real value beside the reference.
2. fix before merge, low -- `forge/tools/journal.py`, the comment over BY_HAND (67): "the rest a hook or dispatch.py writes". `dispatch` is typed by hand too when its hook fails (`dispatch_line.py`, HAND_DOOR). Such a line with a secret is stored, measured. The behaviour is right by edge 2; only the comment changes.

For the Lead: W-917ZSB still says "Not done"; both edits are done.

## Replacement texts

replacement texts: 1, 2 re-read in place and run; not re-read: none. Traced: the reference exit 0, the value exit 2, the broken table after them as before. `git apply --check` passes, LF. The patched commit has had no run on the runner.

## Trail

Read: the diff whole, the verdict of t-11426ZSB; in part `journal.py`, `secret_scan.py`, `chat_gateway.py`, `ratchets.py`, `rule_cuts.py`, `dispatch_line.py`, builder.md, critic.md, designer.md, TESTING.md. Scripts and clones: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11432ZSB-1`.

```text
control at 9ceb3a486, clean clone
test_ratchets.py -k list_rules                                      13 passed
test_token_tools.py -k "stores_no_secret or accept_witness"         21 passed
test_chat_gateway.py -k "stream or tool_turn or malformed or reasoning"   11 passed

mutate_once.py
journal.py write: ON_ISSUED in place of BY_HAND                     outcome: killed
journal.py secret_hit: the whole text in place of its lines         outcome: survived
  the same with the patch                                           outcome: killed
ratchets.py: `lost` ignored (survived in t-11426ZSB)                outcome: killed

diffgw.py  streams 20000 outcomes ok 16119, Fail 2861, AttributeError 801, TypeError 219; differ 0
           control, a joiner that does nothing: differs True
jr.py      12 events with a secret: exit 2, bytes 0; 11 plain notes: exit 0
           cap_warning, cut, hook_failed, refuse, dispatch with a secret: exit 0, written
rule_cuts.py  a rule cut from CLOUD.md: exit 1; the old list: exit 0; the branch against origin/main: exit 0
with the patch: test_an_accept_stores_no_secret 1 passed; journal.py 935 nonblank lines, as its row says
```

Run 52352336724 (pull request 373, head 9ceb3a486): all 17 jobs green.

## Patch against 9ceb3a486

```diff
diff --git a/forge/tests/test_token_tools.py b/forge/tests/test_token_tools.py
index 1214e3f5a..019bff833 100644
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -957,8 +957,11 @@ def test_an_accept_stores_no_secret(tmp_path):  # expected from: dispatch t-1142
     got, out = jw(root, "accept", "n", "t-5", more=["--run", show])
     assert got == 0 and "its output is not stored" in out and key not in out and "body" not in json.loads(
         (root / "logs/journal/s1.jsonl").read_text())["witness"]["tail"]
-    got, out = jw(root, "return", "a\nAuthorization: Bearer $TOKEN\nb", "t-5")  # a reference, spared as the scan spares it
-    assert got == 0, out
+    (root / "bakery/s.yaml").write_text(json.dumps({"schema": "secret-patterns/2", "rows": [{
+        "id": "header", "kind": "token_regex", "pattern": "(?m)^Authorization: .+", "what": "w", "ref": "^Bearer [$][A-Z]+$"}]}))
+    for value, want in (("$TOKEN", 0), ("Qq", 2)):  # a reference is spared as the scan spares it, a value in one line is not
+        got, out = jw(root, "return", "a\nAuthorization: Bearer %s\nb" % value, "t-5")
+        assert got == want, out
     (root / "bakery/s.yaml").write_text("{")
     got, out = jw(root, "accept", "n", "t-5", more=["--run", "echo a"])
     assert got == 0 and "not judged for a secret" in out and "[withheld: the secret table cannot be read]" in out
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index c4bb88527..04477e75d 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -64,7 +64,7 @@ AGENT_NOTE_RE = re.compile(r"[a-z][a-z0-9-]*: ")
 CLOSING = ("accept", "reject")
 # a line of these moved the next number with a task nobody issued (t-901 gave t-906; 18 rejects with a stray CR in the number)
 ON_ISSUED = ("accept", "reject", "return", "escalated", "defect_found")
-# the events a person or an agent types; the rest a hook or dispatch.py writes, and such a line is never lost
+# the events only a person or an agent types; the rest a hook or dispatch.py writes (`dispatch` by hand when its hook failed): never lost
 BY_HAND = ON_ISSUED + ("session_end", "ask_owner", "decomposable", "dispatch_skipped", "lead_degraded", "lead_restored", "calibrated")
 NOTE_MAX = 300
 LOCK_WAIT_S = 10
```
