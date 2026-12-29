# Review t-11489ZSB: the session count and the key journal_tokens

Reviewed: branch `w/t-11481ZSB` at 2fe2edda1 against `origin/main`, without the hook's own review (t-11490ZSB).

## Verdict

- N1 scripts: fit_with_fixes -- byte copies, but one of them writes counts into a tracked folder (F2)
- N2 band.rows and retro: fit_with_fixes -- the count is right; the retro reads every transcript twice (F5)
- N3 tokens in the journal: fit -- equal to the independent count, every edge as the spec says
- N7 pages: fit_with_fixes -- the page does not say why a public project sets the key false (F4)
- key journal_tokens: fit_with_fixes -- it closes every coded road into the journal; its own text claims more (F4), a role text asks for tokens in a tracked file (F3)
- tests: fit -- three mutants killed
- whole: fit_with_fixes, no blocker in the diff. F1 is outside the diff and stands before the next push of `main`.

## Findings

**F1. Sums already in reach, outside this diff.** The later commits that cut sums from the review files changed the newest text only; the older versions are still in git history. This file goes to a public repository, so the places are named only in the final message to the Lead. The reviewed branch does not contain those commits. Owner's decision.

**F2. `window.py --record` writes a sum beside itself** (`measure/runs/20261228-token-usage/window.py:97-105`, fix before merge). `readings.jsonl` lands in the script's folder, which is tracked, and `git check-ignore` finds no rule for it. `drill.py <out.json>` run in that folder does the same. The scripts must stay byte copies, so the fix is two ignore lines.

**F3. The retro skill asks for tokens** (`.claude/skills/session-retro/SKILL.md:19`, fix before merge). "every item carries a NUMBER where one exists (turns, tokens, ...)" is an order to write them into `logs/retro/`, which is tracked. 16 tracked retro files word a token number; most are a worker's context in use, some are a worker's whole use. The key does not reach a role's hand. The patch adds the key's meaning at that line. A note typed by hand with `journal.py --note` is the same road and no code holds it; whether forge/COORDINATOR.md says so too is the Lead's decision.

**F4. The key's text says more than the code** (`forge/tools/project.py:264`, fix before merge). "false: they stay out of it" is untrue for a cap warning. The same text is what `install_joins.py` prints to an old project next to the door `"journal_tokens": true`, so it must also say that the journal is in git. The patch changes the text and adds one sentence to `forge/docs/journal.md`.

**F5. Two passes over the transcripts** (`forge/tools/retro.py:671-680`, fix before merge). `session_counts_tx` parses every file, then `asked` parses all of them again. With the patch six sessions gave equal counters in 0.32 to 0.51 of the time; the largest went from 17.5 s to 5.8 s. `asked` stays for the journal.

## The owner's rule

- **A cap warning's context in use may stay: right.** It is the size of one conversation at one moment, bounded by the limit beside it. Use is the sum over all replies, and it cannot be got from this number without the number of replies and the size at each.
- **The retro's `requests by role and model`** is a count of requests, not of tokens, so it is inside the rule as worded. Multiplied by a known mean it gives an estimate. The owner may want to know that.
- **Old journal lines.** 57 journal files and 109 snapshots on `origin/main` hold a `spend <n>` note from before the key. The key stops new ones only. Keep or cut: the owner's decision. Until the branch lands, sessions on the old hook write more.
- **Measuring runs.** `measure/tools/arm.py` and `seeded.py` write tokens per run into tracked files of `measure/runs/`. They are results of experiments and the key does not cover them. Whether the rule does is the owner's decision.

## The nine edges

1. **Independent count: within 5 percent, yes.** Three finished sessions (the largest here, a middle one, a small one), `journal.py` against `window.py` on a home with that session alone. Input, output, cache write, cache read and requests per model: every ratio 1.0000. By role there is no second counter: checked by hand on made-up transcripts. The count is exact when (a) all lines of one reply carry the same usage: the first line is taken, and a made-up reply with a growing output was counted by its first line; (b) every line has a timestamp and a sound usage; (c) the session was not begun as a copy, else copied replies are in both sessions and sessions must not be added up; (d) replies after the close are not expected.
2. No transcript: field absent, exit 0, silent. Torn line, in the middle or last: passed over. No model: not counted. Two models: two rows. A copy in another session: this session's count is unchanged. A reply copied into a worker's file: counted once, for the coordinator.
3. A second close holds the larger total (the builder's test). A mark after the close leaves the neighbour closed and owes no retro (mutant 2).
4. True, false, missing, wrong value, broken file: only true lets `tokens` or ` spend ` in, over `session_end`, `session_spend`, `cap_warning` and `cut`. The snapshot copies journal lines, so it follows them. The start print goes to the screen, not to a file. The retro's block holds no tokens.
5. Roads found: F1, F2, F3, old lines, measuring runs. No other in `forge/tools` and `forge/hooks`.
6. New project: true. Old one without the key: the update is refused with a door, and until then nothing is counted. Safe direction.
7. No path, user name or sum of this machine in the two scripts; `cmp` equal to their sources. The percents in the docstring are an example.
8. **The close took about 29 s on the largest local session**, 1.4 s and 0.7 s on the others. The spec expected up to 4.8 s. By hand this is bearable. A hook's journal call is stopped at 30 s, so on a cloud session of that size the mark would be lost; the spec's section 3 accepts that loss.
9. What can go: the second pass (F5). Nothing else.

## Standing questions

- Q1 spec: fit. Q2 silent points: fit, a fault reads as false and is said.
- Q3 seams: fit, additive; the change to `EVENTS` is at its end.
- Q4 class completeness: journal, retro, calibration, close, snapshot, start print, measuring scripts and role texts walked; left over: the owner's decisions above.
- Q5 tests: fit. Expected values come from the spec by hand count; no duplicate row; test lines under code lines.
- Q6 DUPLICATION AND CONSISTENCY: `keeps_tokens` stands in `journal.py` and `budget.py`, each through its side's existing road to the data file (`project.read`, `HIO.project_keys`); not a finding. No other: grep for `usage_tokens|output_tokens` over `forge/tools` and `forge/hooks`.
- Q7 CODE QUALITY: F5 only.
- Q8 line endings: LF in the files the patch touches, kept.
- Q9 ratchets: two new `allow` rows in `forge/project/refs.json`, `drill.py` and `window.py`, token `card line`, reason: a byte copy. Accepted as reasoned. No CI run exists: the branch is not pushed and has no pull request. **Request to the Lead: a draft pull request before the landing.**
- Q10 architecture: one reader of usage (`usage_line.message_use`) kept. VARIETY: an unknown value blocks nothing.
- Q11 role judgment: none moved into code.
- Q12 one road: fit; the key is a data row read alike everywhere. `factory/`: nothing here.
- `similar:` and `friction:` match the diff.

replacement texts: F2, F3, F4, F5 re-read; not re-read: none. F5 was run on six real sessions and `test_calibration.py`.

## Patch

`git apply --check` passes on 2fe2edda1; `refs.py check` green; `test_calibration.py` and `test_project.py` 104 passed.

```diff
diff --git a/.claude/skills/session-retro/SKILL.md b/.claude/skills/session-retro/SKILL.md
--- a/.claude/skills/session-retro/SKILL.md
+++ b/.claude/skills/session-retro/SKILL.md
@@ -16,7 +16,7 @@ nodes are opened only after the weekly reduction has merged the repeats and chos
 
 ## 2. Reasons and answers
 
-- A reason per non-zero counter and an answer per question of the file (Q1-Q5); every item carries a NUMBER where one exists (turns, tokens, repeats -- from step 1, or `not measured`), the CARRIER (file and line, hook, tool, dispatch id) and where the fix belongs: code / rule text / spec / tool / nothing. An empty answer is `nothing: <why>`, not left out. (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "Before `session_end`" line)
+- A reason per non-zero counter and an answer per question of the file (Q1-Q5); every item carries a NUMBER where one exists (turns, tokens, repeats -- from step 1, or `not measured`; with `journal_tokens` of `forge/project/project.json` false, a share in place of a sum of tokens used), the CARRIER (file and line, hook, tool, dispatch id) and where the fix belongs: code / rule text / spec / tool / nothing. An empty answer is `nothing: <why>`, not left out. (partner: forge/COORDINATOR.md, Journal, sessions and retro, the "Before `session_end`" line)
 - The reason of `destructive commands` says, per detail line or per group of like lines, what was discarded and where it still exists (a commit, a branch, a copy) or why it was throwaway;
   work that was lost is an item of its own; a line that destroyed nothing is named `false finding: <form>`; lines past the `[cut` marker are named by their number and what the session knows
   of them.
diff --git a/.gitignore b/.gitignore
--- a/.gitignore
+++ b/.gitignore
@@ -3,4 +3,7 @@ __pycache__/
 logs/journal/headers/
 logs/journal/.lock
 # project lines
+# token counts the measuring scripts write; the owner keeps them out of git
+measure/runs/20261228-token-usage/*.json
+measure/runs/20261228-token-usage/*.jsonl
 factory/bin/
diff --git a/forge/docs/journal.md b/forge/docs/journal.md
--- a/forge/docs/journal.md
+++ b/forge/docs/journal.md
@@ -16,7 +16,8 @@ On a cloud host a hook also writes which model the session and each worker ran o
 `forge/project/project.json` true, the hook also writes the tokens used so far from time to time, and the
 `session_end` line holds them by role and model where the computer holds the conversation (the last such line is the
 session's total up to it). With the key false or unreadable, neither is written and a cap warning or cut leaves out its
-spend, though it still says how much of the limit is used.
+spend, though it still says how much of the limit is used. The journal is in git, so set the key false where others can
+read the repository and you keep your token use to yourself.
 
 `dispatch.py new` writes the line that issues a task. In Claude Code a hook writes the line for a launch. By rule
 the session records the return, the acceptance and the rejection with `journal.py`. By rule it also records, for
diff --git a/forge/tools/project.py b/forge/tools/project.py
--- a/forge/tools/project.py
+++ b/forge/tools/project.py
@@ -261,7 +261,7 @@ KEYS = {
     "results": (_list(_row(kind=_text, path=_path, page=_path)), LIST, "the kinds of results that are texts, and their pages"),
     "chat_language": (_language, False, "the language of the chat with the owner, for example en"),
     "first_task": (_number, True, "the number of the first task of a new project"),
-    "journal_tokens": (_bool, False, "true: the journal holds token counts; false: they stay out of it"),
+    "journal_tokens": (_bool, False, "true: the journal, which git keeps, holds token counts; false: only the context in use in a cap warning or a cut"),
 }
 
 
diff --git a/forge/tools/retro.py b/forge/tools/retro.py
--- a/forge/tools/retro.py
+++ b/forge/tools/retro.py
@@ -668,16 +668,17 @@ def session_counts_tx(paths, win, handles):
     txreq:<role>/<model> requests, txturn:<role> turns with tools, txone:<role> those with one call, txprose:<lines> dispatches,
     txbare:calls Agent calls with no header.
     paths[0] is the main transcript (band.transcripts). A request is one message id: its blocks are spread over lines."""
-    c, calls, prose = Counter(), Counter(), {}
+    c, calls, prose, said = Counter(), Counter(), {}, []
     for k, path in enumerate(paths):
         for role, inside, blocks, m, i in role_messages(path, None if k else "coordinator", win, handles):
             if not inside:
                 continue
             key = (role, m.get("id") or "%d:%d" % (k, i))
             calls[key] += sum(1 for b in blocks if b.get("type") == "tool_use")
+            said.append((role, {f: m.get(f) for f in ("id", "model", "usage")}))  # what band.rows reads: no second pass
             if not k:
                 prose.update(dispatch_prose(blocks))
-    c.update({"txreq:" + clean(k): v["requests"] for k, v in band.rows(asked(paths, win, handles)).items()})
+    c.update({"txreq:" + clean(k): v["requests"] for k, v in band.rows(said).items()})
     c.update("txturn:" + role for (role, _id), n in calls.items() if n)
     c.update("txone:" + role for (role, _id), n in calls.items() if n == 1)
     c.update("txbare:calls" if n is None else "txprose:%d" % n for n in prose.values())
```

## Trail

- Read: the spec, both build reports, the scoped diff with its tests, `band.py`, `usage_line.py`; in part `retro.py` (transcript readers, counts), `journal.py` (`extra_fields` to `write`), `budget.py` (`keeps_tokens` to `cut_once`, the marks), `_io.py` (`project_keys`), `project.py` (`read`), `install_joins.py` (`data_file`), `snapshot.py`, the retro skill.
- Real sessions: a script printing ratios only, `journal.py --root <scratch>` with the key true; 13 made-up sessions for edge 2.
- Control before the probe, in a scratch clone at 2fe2edda1 (the worktree is shared with another critic): `test_token_tools.py -k "journal_session_tokens or journal_tokens_key"` 6 passed; the same after the patch, 6 passed. The rows of mutants 2 and 3 were run green on the unchanged worktree after the probe, not before it: 2 passed.
- Probe, `mutate_once.py --root <clone>`:
  1. `journal.py::write` without `keeps_tokens`, `test_journal_tokens_key`: 4 failed, `outcome: killed`
  2. `retro.py::missing_list` back to `git_refusal`, `test_git_refusal_is_no_sign_of_life`: `outcome: killed`
  3. `band.rows` without the seen id, `test_rows_by_role_and_model`: `outcome: killed`
- Not checked: a real cloud host, a real update of an installed project, the time of the hook.
- The scratch folder is deleted, its transcript links and test journals with it; the worktree's status is empty.
