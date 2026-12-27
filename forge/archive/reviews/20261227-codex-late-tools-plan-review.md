# Plan review: Codex adapter, tools that arrive in two records (t-11166VTL, L-690YTF)

Reviewed: `forge/specs/20261227-codex-adapter-late-tools-spec.md` at b0f8a349. Plan gate, no code exists.

**Verdict: blocker** (3 blocking findings: F1, F2, F3). failure_class: spec. The decision itself is right on two conditions (F1, F4).

## Verdict per edge

1. premise: fit_with_fixes -- every count reproduces (955; 929, 16, 5, 2, 2, 1; 16 of 16). Three sentences built on them do not hold (F5, F6).
2. decision: blocker -- both claims survive, but a harness fault can become a scored miss (F1), and the result hides the late form (F4).
3. `sent_why`: blocker -- the two-record form passes with no call of our tools, or with one before they were sent (F1).
4. `kinds_why`: fit_with_fixes -- every position gets an answer, but the unseen form let pass on purpose is judged wrong (F7).
5. error direction: blocker -- F1 and F7 are doubts that pass; the form without the message is not named (F7).
6. rows: blocker -- one expected value is wrong (F3); rows are missing for F1 and for the last record; the table is over the test budget (F8).
7. stand-in: blocker -- written as section 5 says, the good session exits 19 (F2). `test_other_vendor.py` is safe: it runs scenarios `ok` and `exit1` only.
8. acceptance: fit_with_fixes -- it shows the two gates change, not that an answer comes back (F9).
9. readers: fit_with_fixes -- no missed production caller; the count, one caller and one consequence are missing (F10).
10. G14: fit -- it says nothing the new spec does not. It must follow F1 and F4 when they are taken.

## Edge 2, my own reasoning

**Tools claim.** It is about what the examinee could use. The union of the two records is the same six tools, so nothing foreign was in reach. Holds.

**Isolation claim.** It is about text. The one added message has a kind the harness names, the same trust the adapter gives the other harness kinds. Holds.

**A third claim is not discussed: I5, an unknown never becomes a scored miss.** The one-record form guarantees that the examinee had its tools from the first request, so zero calls is its own choice. In the late form it is not. This is live, not theory: the session of 25.12.2026 22:59:29 (18 records, `functions` alone, `task_complete`) ended about 17 s after its start without our tools ever arriving. It is the exam row lead/T4 rep 2, exit 17. Had the second record arrived just before its last answer, the new rule would score that answer.

**Raise or lower.** I see no way the late form raises a score: no tool or text is added. It can lower one, and unevenly. Late sessions cluster: 15 of the 305 sessions started 25.12 21:37 to 23:21 (4.9 %), 1 of the other 650. In the exam rows, exit 17 stands 9 times for Luna, 5 for Terra, 0 for Sol. So the handicap falls on particular models and steps, and the result must say so (F4).

**Refusing is cheaper for the exam than section 2 says.** `seeded.py` reruns an unmeasured run once. The loss without a rerun is `other_vendor.py`'s.

## Findings

**F1 (blocks) section 3, `sent_why` case 2.** Input: the live two-record form, then a final answer with no call of ours; call log `start`, `listed`. Output by the spec's rule: `tools_why` returns None (0 calls = 0 logged), exit 0, `measured`, a miss caused by the harness. Second input: a call of `mcp__files` before the second record also passes, although section 2 argues from "ours are sent before any call of them", which no code checks. Replace case 2 with:

> 2. new: there are exactly two `additional_tools` records, the first equal to `SENT[:1]`, the second to `SENT[1:]`, and the session file holds at least one call of namespace `mcp__files`, the first of them after the second record. When only the calls fail this, the sentence is "our tools came late and were not used after that" (exit 17): with no such call nobody can tell the examinee's choice from the harness's fault.

In the section 3 lead, "no new sentence on stderr" becomes "one new sentence on stderr".

**F2 (blocks) section 5, stand-in order.** The spec lists the `list_mcp_resources` call and its output with no usage record. Traced on the stand-in's own records: `served_why` returns "a call group without its usage record", exit 19, so row 1 cannot be exit 0. Live, a `token_usage_record` stands between them. Also, the stand-in's only assistant message today is the final answer, so "after the first assistant message" has no place. Replace from "after the first assistant message" to "then the session as today" with:

> directly before the first call of our tools: an assistant message of kinds `["unknown"]` with no `phase`; a `function_call` of `list_mcp_resources` with no namespace; a `token_usage_record` of the same model with a response id of its own; the `function_call_output`; the developer message of kinds `["tools.incremental_update"]`, with a text of the builder's own (the vendor's sentence is not copied); the `mcp__files` record; then the session as today.

**F3 (blocks) section 4, last row.** "`--probe isolation-off` | exit 0" is wrong: `main` returns 3 for every probe, and part 6 of the adapter spec says so. A builder asserting 0 fails; one who changes the code breaks the rule that keeps a probe argv from scoring. The row also adds no behaviour. Delete it.

**F4 (fix before build) section 2, "no new field is added".** The reason given does not hold: `responses` and `usage` do not tell a late session from one with one more request. Only the session file does, and it lives in the exam home, outside the repository. The adapter spec already marks an accepted deviation (`serving`). Replace the sentence "The session's price holds that answer ... no new field is added to the result" with:

> The result says it: `harness` gains `"tools_late"`, true for the two-record form, else false. The Codex exam's result.md gives, per model and step, the number of measured rows whose raw.txt holds `"tools_late":true`. `other_vendor.py` copies named keys only and is unchanged.

Section 3 then drops "no new field"; section 7 takes EXAMS.md out of "unchanged" and adds the counting line to its "Running with it" step 4; row 1 asserts the field.

**F5 (fix before build) section 2, an earlier decision is not named.** `measure/runs/forge-roles/main-codex-20261225/README.md`, attempt 3: "dropped knowingly by the Architect, 25.12.2026: no record, no adapter work ... a looser one would be more code in the check". The spec reverses it silently. That README also names most of the runs section 1's carrier calls "not established": 13 of the 14 exit-17 rows in the three exams' runs.jsonl match a completed two-record file by start time; the 14th is the `functions`-only session. Replace "What the refusal costs" with:

> What the refusal costs: 14 finished sessions of 955 gave no result. In the exam `seeded.py` reran each; the other-vendor command has no rerun, and there the paid answer was lost. This replaces the Architect's decision of 25.12.2026 to leave the check strict (`measure/runs/forge-roles/main-codex-20261225/README.md`, attempt 3), on the owner's word W-864VTL.

This also removes "16 times" (two never finished) and "more under load" (the run record calls load a guess).

**F6 (fix before build) run record README, item 2.** "From it on the session reads files with our tools", said of all 16, is printed by no script and is false for one: 25.12 21:37:30 has 21 records with the second tools record at index 19, so one record follows. The spec's "The work itself is done with the tools" rests on it; F1 makes it a checked fact. Correct the README to "in the one file whose kinds are printed past it". `split.txt` is also not the script's output: the rerun prints two more lines, the kind lists.

**F7 (fix before build) section 4, "Decided, not a doubt".** Judged wrong. No live file has two full records, so refusing costs nothing, and the section's first sentence says an unseen form is not proven. `sent_why` judges the later record's tools, not the message's text. The same looseness passes a message before the first record. Replace the `kinds_why` condition "when the next record ... `additional_tools`" with "when the next record of the session file is `response_item` `additional_tools` and equals `SENT[1:]`", and the "Decided" paragraph with:

> Decided: the same message before any other tools record, a full one included, is exit 20: not seen live. The two-record form without the message passes: the tools are proven by `sent_why`, and an absent message brings no text to the examinee.

**F8 (fix before build) section 4, rows and budget.** The exit table asserts the number only, and exit 17 has several causes, so a scenario must trip one check alone. Add:

> | the two-record form, no call of ours after it, and a call log with no call | exit 17 |
> | the two-record form with the first call of ours moved, not added, before the second record | exit 17 |

Move the message of row 9 to the end of the file: it then also covers "the last record", where reading the next record without a bound gives exit 1.

Budget (forge/TESTING.md item 5; no branch cut, so nothing added yet; estimates): code about 15 lines, tests about 28 (stand-in 18, test file 10). Over. Cut, weakest first: isolation-off (F3); "another namespace" (same equality as the fourth tool); the moved call; the other order. Rows still over budget are reported as not written.

**F9 (fix before build) section 6.** Exit 19 stands behind 17 and 20 and is not run on the real files. With F1, "all 16 change" is also no longer certain. Replace the "Expected" sentence with:

> `effort_why` and `served_why` run too. Expected: of the 955 files only two-record ones change verdict, and each of the 14 that reached `task_complete` passes all five proofs; one that does not is named with its reason. The unfinished two may stay refused.

**F10 (fix before build) sections 7 and 8.**
- The adapter's digest is in the version line, hence in every row's `fingerprint.harness`. All Codex exam results so far carry `adapter 722bf4aa2261`, the digest of today's files. After the change `arm.compare` differs: no earlier Codex run is reused or resumed, and new rows do not share a snapshot with old ones. Add to section 7: "The change alters the adapter digest: earlier Codex runs are not reused or resumed, and no exam is in progress when it lands (checked by the Lead)."
- The grep gives 10 files, not 9: `forge/owner-words.yaml` is missing. `split_proofs.py` calls both functions; its `proofs.txt` stays as the before-state.
- The readers' blind spots (built names, pinned values, stale base) have no line.

## Standing questions

- Q4 class: covered by F1, F7. Q6 duplication: `sent_why` and `kinds_why` both need the sorted form of a tools record; one helper, not two copies.
- Q12 one road: fit -- a vendor's rule stays in that vendor's adapter; `seeded.py`, `arm.py`, `other_vendor.py` get no branch.
- Q10 VARIETY: fit -- an unknown form ends in a named exit; the exam reruns it.
- otherwise: tried a third record, a message at the end, a user-role message, two messages, no message, no calls; only those in F1 and F7 pass wrongly or unnamed.
- siblings: the changed proof asks nothing of the code of `seeded.py` or `other_vendor.py`; it asks the digest line (F10) and the count (F4). The Claude arm has no such record.

class completeness: walked record order, number, content, message position, kind, role, call position, call count, probe mode, later exits (19, 21), both callers.

replacement texts: F1, F2, F4, F5, F7, F8, F9, F10 re-read; not re-read: none. The F1 and F7 rules were traced in memory on 18 forms: the one-record and live late forms still pass, zero calls and an early call give 17, a message before a full or the first record gives 20.

probe: none -- plan gate, no code.

## Not checked

Whether the tool descriptions in a late `mcp__files` record equal those of the usual one, and whether each of the 14 finished sessions called our tools after it: the dispatch allows only the three scripts on the home. F9 answers the second.

## Trail

- Read: the spec; the run record with its scripts and outputs; `codex_arm.py`, `fake_codex.py`, `test_codex_arm.py` whole; the adapter spec parts 0, 4 to 7, G1 to G14 by grep and range; `test_other_vendor.py` 1-140; `other_vendor.py` 1-175 and its result lines; `arm.py` fingerprint, compare, outcome; EXAMS.md 10.2; TESTING.md; exam READMEs by range or grep.
- `sent_records.py`: tail equal to `shapes.txt`. `split_records.py`: `split files: 16`, two lines more than `split.txt`. `split_proofs.py`: equal to `proofs.txt`.
- In-memory trace (inline python, no file): `usage record 0 served_why: a call group without its usage record`; `usage record 1 served_why: None`; `zero calls, tools_why with a log of start+listed: None`.
- runs.jsonl of the three exams, adapter rows, judges left out: exit 17 Luna 9, Terra 5, Sol 0.
- `grep -rn "sent_why\|kinds_why" ... -l`: 10 files (positive control: `codex_arm.py` among them). `dispatch.py context` per owned file: 10, 3, 2, 1 readers, as section 8 says once its own owns are left out.
