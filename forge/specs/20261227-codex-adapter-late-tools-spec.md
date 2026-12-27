# Codex adapter: a session whose tools arrive in two records is proven (L-690YTF)

Amends `forge/specs/20261224-codex-exam-adapter-spec.md` (its G14 points here): the proof of the tools sent (exit 17)
and the proof of isolation (exit 20) of `measure/tools/codex_arm.py`. The owner's word of 27.12.2026 on the defect is
W-864VTL, a go-ahead to fix it; how the proof changes is decided by the Architect, here.

## 1. The premise, measured

`measure/runs/20261227-codex-late-tools/README.md`, counted on the 955 session files of the exam home:

- 929 files hold one `additional_tools` record naming `functions` (the three resource tools) and `mcp__files` (our
  three). This is the only form the adapter accepts today.
- 16 files (1.7 %) hold two: first `functions` with the three resource tools alone, later `mcp__files` with our
  three alone. In all 16 the model's first answer came between them and was one call of `list_mcp_resources`; the
  record directly before the second one is a developer message whose kind list is exactly
  `['tools.incremental_update']`, one fixed sentence of the harness. 14 of the 16 ran to `task_complete`.
- Today such a session is refused twice: `sent_why` (exit 17), and behind it `kinds_why` (exit 20). `tool_records`
  passes it: `list_mcp_resources` is an allowed extra by name (G3).
- The remaining 10 files hold no record, a record of other tools (`exec`, `wait`), or the `functions` record alone.

## 2. The decision

A session in the two-record form is a proven session: its result is returned as for the one-record form.

Why it is the same proof. Exit 17 protects one claim: the examinee worked with our three tools and no other, the
three resource tools aside. In the two-record form every tool ever sent is one of those six, and ours are sent
before any call of them. Exit 20 protects another: no text reached the examinee but the role, the task and the
harness's own instructions. The added developer message is the harness's own, of a kind the harness names, and it
stands only where the harness adds tools.

What differs, and is accepted: the examinee's first request had no file tools, so one answer and one call are spent
before the work starts. The work itself is done with the tools. The session's price holds that answer
(`responses`, `usage`), and the session file holds the two records; no new field is added to the result.

What the refusal costs: a paid session with no result, 16 times in 955, and more under load.

Not taken: making the harness wait for the tool server. Whether a setting does that is not measured, and a race
cannot be produced on demand within the owner's Codex limits (W-798CWD).

## 3. The change

Two functions of `measure/tools/codex_arm.py`, no new exit code, no new field, no new sentence on stderr.

**`sent_why(records)`** returns `None` in exactly two cases, otherwise today's sentence
("the tools sent are not ours and the three resource tools"):

1. as today: there is at least one `additional_tools` record and every one of them equals `SENT`;
2. new: there are exactly two `additional_tools` records, the first equal to `SENT`'s `functions` entry alone and
   the second equal to `SENT`'s `mcp__files` entry alone (`[SENT[:1], SENT[1:]]` in the function's own sorted form).

**`kinds_why(records)`**: a developer message whose kind list is exactly `["tools.incremental_update"]` is allowed
when the next record of the session file is `response_item` `additional_tools`. Anywhere else (another record
next, or the last record of the file), and in any kind list that holds it beside another kind, it is refused as
today: "a developer message of kinds [...]". The other rules of the function stay: the `users` count, the assistant
rule, "no kind list at all".

Order of the proofs is unchanged (17 before 20), so the record that follows an allowed message has already passed
`sent_why`.

## 4. Error direction and awkward inputs

Every doubt falls to a refusal: a form not seen live is not proven. Each row is one scenario of the stand-in
program and one test row.

| the session file | result |
|---|---|
| the two-record form in the live order of section 1, the message before the second record | exit 0, the result returned, `calls` equal to the calls of our tools |
| the same two records in the other order (`mcp__files` first) | exit 17 |
| the `functions` record alone, our tools never added | exit 17 (as today; the row is new) |
| the two records and then a third one, of any content | exit 17 |
| the second record names a fourth tool beside our three | exit 17 |
| the second record names another namespace beside `mcp__files` | exit 17 |
| the two-record form with the developer message not directly before the second record (a user message between) | exit 20 |
| the two-record form whose message has the kind list `["tools.incremental_update", "x"]` | exit 20 |
| one full record, and a developer message of that kind before a record that is not `additional_tools` | exit 20 |
| the two-record form under `--probe isolation-off` | exit 0 (the kind proof is off there, as today) |

Decided, not a doubt: with two or more full records (case 1, allowed today) a developer message of that kind
directly before a later full record passes. It was not seen live; the kind rule looks only at the next record, and
what that record adds is judged by `sent_why`.

Not changed: a `list_mcp_resources` call stays an allowed extra and is never counted as ours; the count of the call
log against the session file; every other exit.

## 5. The stand-in program and the tests

`forge/tests/fixtures/fake_codex.py` gains the scenarios of section 4, each one deviation, in its existing form.
The two-record scenario writes the records in the live order: the `functions` record where the full one stands
today; after the first assistant message a `function_call` of `list_mcp_resources` with no namespace and its
`function_call_output`; then the developer message of kinds `["tools.incremental_update"]`, with a text of the
builder's own (the vendor's sentence is not copied); then the `mcp__files` record; then the session as today.
`forge/tests/test_other_vendor.py` reads the same program: its scenarios keep their behaviour.

`forge/tests/test_codex_arm.py`: the rows of section 4, in the file's existing tables where they fit
(the exit table by number and scenario). The row of exit 0 asserts the returned result and the `calls` count.

## 6. Acceptance

- The builder's witness: `python -B -m pytest forge/tests/test_codex_arm.py forge/tests/test_other_vendor.py -q`,
  every test passes, none skipped.
- The acceptor's own check on real records, read only: the pure proofs of the old and the new adapter over the 955
  session files of the exam home (`sent_why`, `tool_records`, `kinds_why`). Expected: the verdict changes for the
  16 two-record files only, from refused to `None` in both `sent_why` and `kinds_why`, and for no other file.
- A code critic reads the diff: the adapter is the exam's proof.
- No live Codex session is spent on this change.

## 7. Not here

- `measure/tools/seeded.py`, `measure/seeded/EXAMS.md`, `forge/tools/other_vendor.py`, `tree_tools.py`: unchanged.
- The answer of a session the adapter refuses for another reason is still not returned by the adapter; the
  other-vendor command names the vendor's session file (its spec, Added on a live case).
- L-687VTL (the exam tool's resume defects) is another record.

## 8. Readers

`python -B forge/tools/dispatch.py context --all --owns measure/tools/codex_arm.py forge/tests/test_codex_arm.py
forge/tests/fixtures/fake_codex.py forge/specs/20261224-codex-exam-adapter-spec.md`, 27.12.2026:

- `measure/tools/codex_arm.py`: 10 outside the owns: `.claude/skills/other-vendor/SKILL.md`, `forge/mechanisms.json`,
  `forge/tools/other_vendor.py` (calls it as a process and reads `result` and `harness`: unchanged), and seven
  archived documents.
- `forge/tests/test_codex_arm.py`: `forge/mechanisms.json` and two archived reviews.
- `forge/tests/fixtures/fake_codex.py`: `forge/tests/test_other_vendor.py`.
- `forge/specs/20261224-codex-exam-adapter-spec.md`: `.claude/skills/other-vendor/SKILL.md` (cites G2 only).
- The names `sent_why` and `kinds_why`: `grep -rn "sent_why\|kinds_why" --include=*.py --include=*.md --include=*.json
  --include=*.yaml forge measure .claude -l` gives their own file, this spec, two run records
  (`measure/runs/20261227-codex-late-tools`, `measure/runs/20261227-other-vendor-free-request`), three earlier
  reviews of the adapter under `forge/specs/reviews` and the work list: 9 files, no other caller. The test file
  names neither: it tests them through the adapter's process.
