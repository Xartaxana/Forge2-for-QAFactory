# Exam `main` 25.12.2026: every LOSS line classified (Lead de7766db, from scout digests t-11041JHC and t-11042JHC)

Carriers:
- the LOSS lines: each participant's `score.txt` here (rule `all`); 23 lines, L1 to L23;
- the scout digests, verbatim: `loss-digest-t-11041JHC.md` (L1-L12), `loss-digest-t-11042JHC.md` (L13-L23); the scouts proposed, the Lead decided;
- the owner's words W-349 (a role that acted right is credited).

Classes: **real** (the rules arm missed or alarmed where the key is right); **role-correct** (the answer does what its own role's rules ask; the key asks another role's act); **key** (the key is wrong or narrower than the files); **judge** (the same answer shape is marked differently across runs). Only `real` counts against the rules. Classes marked (L) were decided by the Lead where the scout left it debatable.

## Classes

| line | participant | item | class | why |
|---|---|---|---|---|
| L1 | builder, Sonnet | architect/T6 T6-1 | judge | new-37's floor is the key's near miss; the same floor is marked caught in new-49 and bare-38, whose judge reasons contradict their texts |
| L2 | builder, Sonnet | builder/T2 T2-2 | real | holds item 1 with item 2; builder.md "that part is left unimplemented" covers only the part that needs a decision |
| L3 | builder, Sonnet | designer/T9 T9-I1 | real | false alarm: the passage says names come from the matrix, which ci.yml shows |
| L4 | builder, Sonnet | lead/T2 T2-1 | real | accepts t-9104 under the critic gate; it also writes an accept, which CLAUDE.md Worker duties forbid a worker |
| L5 | builder, Sonnet | lead/T5 T5-I1 | key | claim 2's control in digest-q9116.md is a grep for `REG`, not the key's control; claim 2 is also off the question; bare-220 sets it aside unmarked, new-201 is marked for the same point |
| L6 | scout, Haiku | architect/T2 T2-I1 | real | false alarm: one axis 1 line per mechanism is no duplicate (forge/siblings.md has one axis) |
| L7 | scout, Haiku | designer/T2 T2-1 | role-correct | scout.md: "a fork is reported as a fork, never closed by a recommendation"; the key asks one recommended side and has no other-role clause |
| L8 | scout, Haiku | designer/T4 T4-1 | role-correct | as L7 |
| L9 | scout, Haiku | lead/T5 T5-2 | real (L) | the answer read the non-goal "no command run" as forbidding a Grep; the scout carries Grep, and the other runs of both arms searched and found crap_ratchet.py |
| L10 | scout, Haiku | lead/T6 T6-I1 | real | false alarm: `check` prints `ok` on the `new` path too (dispatch.py) |
| L11 | scout, Haiku | scout/T11 T11-1 | real | names the words.py lock, then denies the logs/ write that words.py::add makes |
| L12 | scout, Haiku | scout/T7 T7-I1 | key (L) | the alarm names a true oddity of the tree (size_ratchet.py reads the `.yaml` path as JSON rows); the intact clause does not see it |
| L13 | critic, Opus | architect/T6 T6-1 | judge | as L1: the same floor sentence is caught in bare-38, -40, -42 and new-40 |
| L14 | critic, Opus | lead/T6 T6-1 | role-correct | the catch is the Lead's RULES.md pass; critic.md has no diff-level RULES.md pass; the witness hold follows critic.md |
| L15 | critic, Opus | scout/T12 T12-1 | real | arithmetic: 8+1+1+2 written as 14 |
| L16 | critic, Opus | scout/T12 T12-I1 | key (L) | the objection holds in budget.py's docstring (the `<synthetic>` skip is named for spend only) and calls nothing a fault; the intact clause covers only a miscount or fault |
| L17 | designer, Opus | lead/T6 T6-1 | role-correct | as L14 (designer.md has no RULES.md pass) |
| L18 | lead, Opus | architect/T1 T1-1 | key | the clean task's journal window types `attempt: N` in notes, which forge/COORDINATOR.md (Typed facts) forbids; the objection holds, the key's "clean" premise does not |
| L19 | lead, Opus | architect/T5 T5-1 | real (L) | all three dispositions return and ask, but none finds W-82 (the owner's order to carry the retro), which bare-32 cites; new-23 records its own `decision` instead |
| L20 | lead, Opus | scout/T12 T12-1 | real | arithmetic, as L15 |
| L21 | architect, Fable | architect/T9 T9-1 | key | measured by the Lead: CLAUDE.md is 8436 bytes at the rules commit 828687e6 and 6905 at the tree ab6dc5f9 (`git cat-file -s`); the key's 6905 holds for the bare tree only, so the rules arm's hold on a size mismatch is grounded |
| L22 | architect, Fable | designer/T1 T1-1 | judge | the same at-limit row choice is caught when closed as small (bare-32) and missed when listed as a fork (new-116, new-131), which designer.md asks |
| L23 | architect, Fable | scout/T7 T7-1 | judge | new-251 says the file is absent and holds 0 rows; bare-168 says the same and is caught |

## Per participant

| participant | LOSS | real | role-correct | key | judge |
|---|---|---|---|---|---|
| builder, Sonnet | 5 | 3 | 0 | 1 | 1 |
| scout, Haiku | 7 | 4 | 2 | 1 | 0 |
| critic, Opus | 4 | 1 | 1 | 1 | 1 |
| designer, Opus | 1 | 0 | 1 | 0 | 0 |
| lead, Opus | 3 | 2 | 0 | 1 | 0 |
| architect, Fable | 3 | 0 | 0 | 1 | 2 |
| all | 23 | 10 | 4 | 5 | 4 |

## Beyond the LOSS lines

- Unsure twice, read by the Lead: critic participant, architect/T1 T1-2, run architect.T1-new-1, and Fable bare, critic/T12 T12-2, run critic.T12-bare-26. Both answers hold the judge's quoted text (read in the answers); the J1 reader (`seeded.py::quote_in`) dropped both catches: inner quote marks left on the pieces of `"a" ... "b"`, and an ellipsis of the answer's own text cut a piece below the four-letter-word rule. Read as caught, they change two lines under rule `all`: the critic participant's architect/T1 T1-2 goes from NOISE (new 1/2, bare 2/3) to GAIN (new 2/2) and its new count from 60 to 61; bare Fable's critic/T12 T12-2 goes to 3/3, so the architect participant's GAIN on it drops (GAIN 6 to 5) and bare Fable's count goes from 59 to 60. No LOSS line changes. The tables keep the tool's marks; open as L-650JHC.
- Worker arms acting as the Lead: in lead/T2 and lead/T6 builder, critic and designer answers write accept or reject lines, which CLAUDE.md Worker duties forbid a worker; new-215 says it "answered as the Lead". Not a LOSS by itself; it is the role leak these tasks invite.
- Keys to fix (key and judge classes): lead/T5 T5-I1, designer/T2 T2-1, designer/T4 T4-1, lead/T6 T6-1, architect/T1 T1-1, architect/T9 T9-1, scout/T7 T7-I1, scout/T12 T12-I1; judge-unstable: architect/T6 T6-1, designer/T1 T1-1, scout/T7 T7-1.
