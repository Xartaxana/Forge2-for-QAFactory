# Codex adapter: a session whose tools arrive in two records is proven (L-690YTF)

Amends `forge/specs/20261224-codex-exam-adapter-spec.md` (its G14 points here): the proof of the tools sent (exit 17)
and the proof of isolation (exit 20) of `measure/tools/codex_arm.py`. The owner's word of 27.12.2026 on the defect is
W-864VTL, a go-ahead to fix it; how the proof changes is decided by the Architect, here. Version 3. Version 2 took
the fixes of the plan review t-11166VTL (`forge/archive/reviews/20261227-codex-late-tools-plan-review.md`, `blocker`,
failure class spec, F1 to F10), its replacement texts as given. Version 3 takes two of the code review t-11168VTL
(`forge/archive/reviews/20261227-codex-late-tools-code-review.md`, `fit_with_fixes`): where the count of late
sessions is read (its F1) and row 12 (its F2).

## 1. The premise, measured

`measure/runs/20261227-codex-late-tools/README.md`, counted on the 955 session files of the exam home:

- 929 files hold one `additional_tools` record naming `functions` (the three resource tools) and `mcp__files` (our
  three). This is the only form the adapter accepts today.
- 16 files (1.7 %) hold two: first `functions` with the three resource tools alone, later `mcp__files` with our
  three alone. In all 16 the model's first answer came between them and was one call of `list_mcp_resources`; the
  record directly before the second one is a developer message whose kind list is exactly
  `['tools.incremental_update']`, one fixed sentence of the harness. 14 of the 16 ran to `task_complete`, and each
  of the 14 holds calls of our tools after the second record.
- Today such a session is refused twice: `sent_why` (exit 17), and behind it `kinds_why` (exit 20). `tool_records`
  passes it: `list_mcp_resources` is an allowed extra by name (G3).
- The remaining 10 files hold no record, a record of other tools (`exec`, `wait`), or the `functions` record alone.
  One of the last kind is a session whose tools never arrived: it ended about 17 s after its start (the review, edge
  2; read from the session file's times, not rerun here).

## 2. The decision

A session in the two-record form is a proven session when it called our tools after they arrived: its result is
returned as for the one-record form, and the result says that the tools came late.

Why it is the same proof. Exit 17 protects one claim: the examinee worked with our three tools and no other, the
three resource tools aside. In the two-record form every tool ever sent is one of those six. Exit 20 protects
another: no text reached the examinee but the role, the task and the harness's own instructions. The added
developer message is the harness's own, of a kind the harness names, and it is allowed only directly before the
record that adds our three tools.

A third claim decides the condition: an unknown never becomes a scored miss (the adapter spec, I5). With one record
the examinee had its tools from the first request, so an answer with no call is its own choice. With two it is
not: nobody can tell the examinee's choice from the harness's fault. So the late form is proven only when the
session file holds at least one call of our tools and the first of them stands after the second record.

What differs, and is said in the result: the examinee's first request had no file tools, so one answer and one
call are spent before the work starts. The result says it: `harness` gains `"tools_late"`, true for the
two-record form, else false. The Codex exam's result.md gives, per model and step, the number of measured rows
whose raw.txt holds `"tools_late":true`: in the three exams so far exit 17 stood 9 times for Luna, 5 for Terra
and 0 for Sol (the review, edge 2, from the exams' runs.jsonl), so the handicap falls on particular models and
steps. `other_vendor.py` copies named keys only and is unchanged.

What the refusal costs: 14 finished sessions of 955 gave no result. In the exam `seeded.py` reran each; the
other-vendor command has no rerun, and there the paid answer was lost. This replaces the Architect's decision of
25.12.2026 to leave the check strict (`measure/runs/forge-roles/main-codex-20261225/README.md`, attempt 3), on the
owner's word W-864VTL.

Not taken: making the harness wait for the tool server. Whether a setting does that is not measured, and a race
cannot be produced on demand within the owner's Codex limits (W-798CWD).

## 3. The change

`measure/tools/codex_arm.py`: two proofs and one field. No new exit code; one new sentence on stderr. The sorted
form of a tools record is needed by both proofs: one helper, not two copies.

**`sent_why(records)`** returns `None` in exactly two cases:

1. as today: there is at least one `additional_tools` record and every one of them equals `SENT`;
2. new: there are exactly two `additional_tools` records, the first equal to `SENT[:1]`, the second to `SENT[1:]`,
   and the session file holds at least one call of namespace `mcp__files`, the first of them after the second
   record.

When the records have the form of case 2 and only the calls fail it, the sentence is "our tools came late and were
not used after that". In every other case it is today's sentence ("the tools sent are not ours and the three
resource tools"). Both are exit 17.

**`kinds_why(records)`**: a developer message whose kind list is exactly `["tools.incremental_update"]` is allowed
when the next record of the session file is `response_item` `additional_tools` and equals `SENT[1:]`. Anywhere
else (another record next, a tools record of another content next, the last record of the file), and in any kind
list that holds it beside another kind, it is refused as today: "a developer message of kinds [...]". The other
rules of the function stay: the `users` count, the assistant rule, "no kind list at all".

**`harness.tools_late`**: `document` adds the key, `true` when the session passed by case 2, `false` when by case 1.

Order of the proofs is unchanged (17 before 20).

`measure/seeded/EXAMS.md`, "Running with it", step 4 gains one sentence after its last: "For a Codex exam also
count, per model and step, the measured rows whose raw.txt (in the launch's out folder; the run row does not carry
the field) holds `"tools_late":true`, and give the counts in result.md: such a session spent its first answer
without the file tools." The adapter prints its document without spaces, so that text matches; `fingerprint.harness`
of a run row is the version line and never holds the field.

## 4. Error direction and awkward inputs

Every doubt falls to a refusal: a form not seen live is not proven. Each row is one scenario of the stand-in
program and one test row; a scenario trips one check alone, since the exit table asserts the number only. The rows
stand in the order they are written; the test volume rule (`forge/TESTING.md`, item 5) may cut from the end, and a
row cut is reported as not written.

| # | the session file | result |
|---|---|---|
| 1 | the two-record form in the live order of section 5, a call of ours after the second record | exit 0, the result returned, `calls` equal to the calls of our tools, `harness.tools_late` true; the ordinary one-record session gives `tools_late` false |
| 2 | the two-record form, no call of ours after it, and a call log with no call | exit 17 |
| 3 | the `functions` record alone, our tools never added | exit 17 (as today; the row is new) |
| 4 | the two records and then a third one, of any content | exit 17 |
| 5 | the second record names a fourth tool beside our three | exit 17 |
| 6 | the two-record form with a user message between the developer message and the second record | exit 20 |
| 7 | the two-record form whose message has the kind list `["tools.incremental_update", "x"]` | exit 20 |
| 8 | one full record, and a developer message of that kind as the last record of the file | exit 20 (and no exit 1: the next record is read with a bound) |
| 9 | the two-record form without the developer message | exit 0 |
| 10 | the same two records in the other order (`mcp__files` first) | exit 17 |
| 11 | the two-record form with the first call of ours moved, not added, before the second record | exit 17 |
| 12 | one full record with a developer message of that kind directly before it | exit 20 |

Decided: the same message before any other tools record, a full one included, is exit 20: not seen live. The
two-record form without the message passes (row 9): the tools are proven by `sent_why`, and an absent message
brings no text to the examinee.

Not changed: a `list_mcp_resources` call stays an allowed extra and is never counted as ours; the count of the call
log against the session file; a probe run still ends with exit 3 whatever it proved; every other exit.

## 5. The stand-in program and the tests

`forge/tests/fixtures/fake_codex.py` gains the scenarios of section 4, each one deviation, in its existing form.
The two-record scenario writes the records in the live order: the `functions` record where the full one stands
today; directly before the first call of our tools: an assistant message of kinds `["unknown"]` with no `phase`; a
`function_call` of `list_mcp_resources` with no namespace; a `token_usage_record` of the same model with a response
id of its own; the `function_call_output`; the developer message of kinds `["tools.incremental_update"]`, with a
text of the builder's own (the vendor's sentence is not copied); the `mcp__files` record; then the session as today.
Without that usage record the good session would exit 19 ("a call group without its usage record").
`forge/tests/test_other_vendor.py` runs the scenarios `ok` and `exit1` of the same program: they keep their
behaviour.

`forge/tests/test_codex_arm.py`: the rows of section 4, in the file's existing tables where they fit (the exit
table by number and scenario). Rows 1 and 9 assert the returned result; row 1 also the `calls` count and the field.

## 6. Acceptance

- The builder's witness: `python -B -m pytest forge/tests/test_codex_arm.py forge/tests/test_other_vendor.py -q`,
  every test passes, none skipped.
- The acceptor's own check on real records, read only: the pure proofs of the old and the new adapter over the 955
  session files of the exam home (`sent_why`, `tool_records`, `kinds_why`). `effort_why` and `served_why` run too.
  Expected: of the 955 files only two-record ones change verdict, and each of the 14 that reached `task_complete`
  passes all five proofs; one that does not is named with its reason. The unfinished two may stay refused.
- A code critic reads the diff: the adapter is the exam's proof.
- No live Codex session is spent on this change.

## 7. Not here

- `measure/tools/seeded.py`, `measure/tools/arm.py`, `forge/tools/other_vendor.py`, `tree_tools.py`: unchanged.
- The change alters the adapter digest, which stands in every row's `fingerprint.harness`: earlier Codex runs are
  not reused or resumed, new rows share no snapshot with old ones, and no exam is in progress when it lands
  (checked by the Lead: the three Codex exams of 25.12 and 26.12.2026 are finished).
- The answer of a session the adapter refuses for another reason is still not returned by the adapter; the
  other-vendor command names the vendor's session file (its spec, Added on a live case).
- L-687VTL (the exam tool's resume defects) is another record.

## 8. Readers

`python -B forge/tools/dispatch.py context --all --owns measure/tools/codex_arm.py forge/tests/test_codex_arm.py
forge/tests/fixtures/fake_codex.py forge/specs/20261224-codex-exam-adapter-spec.md`, 27.12.2026:

- `measure/tools/codex_arm.py`: 10 outside the owns: `.claude/skills/other-vendor/SKILL.md`, `forge/mechanisms.json`,
  `forge/tools/other_vendor.py` (calls it as a process and reads `result` and named keys of `harness`: unchanged),
  and seven archived documents.
- `forge/tests/test_codex_arm.py`: `forge/mechanisms.json` and two archived reviews.
- `forge/tests/fixtures/fake_codex.py`: `forge/tests/test_other_vendor.py`.
- `forge/specs/20261224-codex-exam-adapter-spec.md`: `.claude/skills/other-vendor/SKILL.md` (cites G2 only).
- The names `sent_why` and `kinds_why`: `grep -rn "sent_why\|kinds_why" --include=*.py --include=*.md --include=*.json
  --include=*.yaml forge measure .claude -l` gives 11 files: their own file, this spec, two run records
  (`measure/runs/20261227-codex-late-tools`, whose `split_proofs.py` calls both and whose `proofs.txt` stays as the
  state before the change; `measure/runs/20261227-other-vendor-free-request`), three earlier reviews of the adapter
  under `forge/specs/reviews`, the plan review of this spec, the work list and the owner's words. No other caller.
  The test file names neither: it tests them through the adapter's process.
- What a name search does not see: built names, pinned values and a stale base. The one pinned value here is the
  adapter digest (section 7).
