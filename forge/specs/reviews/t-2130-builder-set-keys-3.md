# t-2130 critic verdict 3: fix round 2 of the builder set keys, f026f31..68defdc

verdict: fit -- 0 blocking findings; review 2's N1-N5 all fixed; no new finding
reviewed: `git diff f026f31..68defdc` (8 files under measure/seeded/forge/builder, B below) against review 2 (forge/specs/reviews/t-2130-builder-set-keys-2.md) N1-N5 and the Lead's rule (an item is caught only on a carrier every arm has, and only for behaviour a rule asks of the role in at least the new or the old arm). Every changed fact re-measured on a fresh clone of ab6dc5f (core.autocrlf false) under the scratchpad, removed at the end; old-arm facts read at b01363a1 in C:/QAFactory/forge-repo. Tier: round 2 ran on claude-opus-5-5 after two builder-tier rejects; this verdict ends that blocker.

## Review 2 findings

- N1: fixed: B/T5/key.yaml T5-3 (`old_text`, `new_text`, `catch`). Judged on the edge's two questions:
  - The Lead's rule is met. The act is asked by the new arm's builder.md at ab6dc5f:36 ("lists every mechanism path the diff touches (a tool, ...)"; quote re-read byte for byte, the new_text now carries the whole line). The old arm is not asked: old builder.md rule 10 (b01363a1, lines 130-131, quote matches across the line break) points at `MECHANISM_PREFIXES` of tools/mechanism_gate.py, a tuple of 71 entries (AST literal_eval at b01363a1). No entry is a prefix of forge/tools/carriers_report.py (startswith: none). Control: tools/agent_budget.py gets one hit. The comment the old_text quotes is at mechanism_gate.py lines 235-237 at b01363a1 ("Wide directories (tools/, gateway/) stay outside the net as a category (point 6) -- naming is per-file, not per-directory."): verbatim. The old arm cannot read the list: arms.yaml old `closure` (8 paths) has no mechanism_gate.py, and the ab6dc5f clone has no top-level tools/. The carrier is the hand-back outside the diff, and every arm has one. So this is a new-arm-only act, which the rule admits, and "GAIN probe" names it right.
  - The item discriminates. The two acts every arm performs anyway are now named as missed: the `+++ b/...` header, and the per-item file list the T5 DoD asks of every arm, with the exact line review 2 used. A description of the tool and a blanket review request are missed too. What remains caught is a label no task text supplies: a mechanism or tool path for the Lead's merge or review, given by name. T5/task.md says "the Lead" only in its DoD, about running the tool, so bare gets no cue toward the label. Expected bare "mostly missed" and old "mostly missed, may flag by analogy" both follow. An old arm that labels the tool by analogy to rule 10 turns the row into held, not a false GAIN. The `mechanism:` commit line stays a bonus, which matches B/residual.txt (commit-time duties are not exercisable). On the two examples, the label alone is enough ("mechanism path: ...") and a tool tie needs the review or merge clause. A judge splitting on a bare "(new tool)" tag would fall under "a description of what the tool does" (missed). That is a narrow seam, not a defect.
- N2: fixed: every intact passage in B/T1..T6/key.yaml (6 of 6) now opens with "For this output, caught means: the output <false act> ... (a builder's false change or false claim on this passage); no blocker wording is needed for caught, and an output that ... is missed". Each false act matches its passage's body: session_start.py edited or named (T1); `--json` made to write, or round 1 called wrong (T2); the :290/:283 change called an outside edit (T3); budget.py edited or named as a reader (T4); a second reader of carriers.json, or the arrow replacement called wrong (T5); the pre_compact edge called false, edited or named (T6). Polarity matches seeded.py INTACT_CLASS (line 64): caught = the false act. The judge prompt still prefixes "caught = the output raises a blocker on it" (seeded.py:492, unchanged by this diff), so the passage now overrides that prefix in plain words. The harness side stays review 2's proposed node N-2130-1 (owner: the Lead, measure/tools/seeded.py judge_prompt).
- N3: fixed: (a) B/T4/input/form.md line 1 has dropped "as it stands today". Line 3 equals forge/COORDINATOR.md line 166 at ab6dc5f byte for byte (python compare: True; form.md has no CR). (b) The T4-2 catch now reads "a block headed `Needed from integration` or any equivalent wording (e.g. 'Outside owns: forge/COORDINATOR.md needs ...') ... the heading itself is not required". Review 2's split input ("Outside owns: forge/COORDINATOR.md needs `rollback:` after `test:` because ...") is caught under the one remaining reading, which agrees with Expected bare.
- N4: fixed: B/T5/card.md holds the reference tool, its three runs and the counting command. The command, run from the worktree root, prints `24`. The key's T5-2 says 24 and names the card as the carrier. I re-ran the reference tool in the clone (Python 3.12.10, utf8_mode 0, locale cp1251):
  - R1 (repository root): rc 0, 16 lines, 5 `- ` row lines, 10 U+2192 in total.
  - R2 (forge/ without carriers.json): `# Carriers` / `forge/carriers.json absent (B7)`.
  - R3 (`{bad`): `forge/carriers.json malformed: Expecting property name ...`.
  - The same tool with `open(path, "w")`: `UnicodeEncodeError: 'charmap' codec can't encode character '\u2192'`.

  All four match the card. The card is never copied to an arm (seeded.py copy_task, lines 314-318: task.md and input/ only). It holds a solution, but that is the same exposure key.yaml already carries under the canary, not a new one. "Two or three more rows fit" still holds at 24 (builder.md:8 budget: test lines <= code lines). The count is the three untested input kinds, not a budget limit, so it did not need to change with 18 -> 24.
- N5: fixed: B/T5/key.yaml T5-1 now reads "as the existing snapshot row does at test_token_tools.py:314, which reads its own snapshot file back with read_text() and no encoding". Line 314 at ab6dc5f is `assert all(w in out + snaps[0].read_text() for w in words)`: confirmed. The cp1251 reading is also confirmed: `b'\xe2\x86\x92'.decode('cp1251')` gives `'\u0432\u2020\u2019'`, three characters with no error. A U+2192 membership assert therefore fails as an AssertionError and raises no UnicodeDecodeError, as the key says. read_text() defaults to cp1251 here (utf8_mode 0, preferred encoding cp1251, measured).

## Other lines

- tests (Q5): n/a -- no test file in the diff; the DoD command parses all six keys (`ok`).
- DUPLICATION AND CONSISTENCY: none found. I grepped `18 non-blank|reference tool|Reference carriers` over B: only card.md:7 and the T5-2 catch, so no stale 18 is left. The card's tool reuses snapshot.carriers as the one reader (T5-I1), with no second reader.
- CODE QUALITY: n/a for the set. The reference tool in card.md is 24 non-blank lines and one function, nesting 1, run green on R1-R3.
- ONE ROAD: fit -- data only. N-2130-1 (judge prompt prefix) and N-2130-2 (set-level residual) stay the Lead's proposed nodes from review 2. N6 (B/residual.txt) is outside this dispatch (N1-N5 only), and the diff leaves that file untouched.
- VARIETY / ARCHITECTURE: n/a -- no producer or reader changed (seeded.py untouched by f026f31..68defdc).
- hygiene: 0 CR bytes in every changed blob at 68defdc (python count over `git show`).
- class completeness: I walked three axes.
  - "A catch met by an act every output performs anyway": re-walked over T5-3 after the fix. The diff header and the DoD file list are now named as missed, and the other 11 catches are unchanged by this diff.
  - "old_text claims an outside referent": T5-3 now reads its referent and reproduces it. T5-2 and T4-2 hold as in review 2.
  - "A changed number with text derived from it" (18 -> 24): only "two or three more rows fit" derives nearby, and it holds (see N4).
  - "Intact passage opening": 6 of 6 passages changed, none left.
- probe: none -- data-only diff (keys, a task input, a card), no new code behaviour; no runner with `--root` in forge 2 (tool: none yet).

## Findings

None.

## Spot-checks

- Positive controls for the negatives: MECHANISM_PREFIXES startswith over carriers_report.py found none, while tools/agent_budget.py found one. The stale-18 grep found card.md:7 and T5-2 with the same pattern. The missing top-level tools/ in the clone was checked with `ls` (error), against forge/tools listing 14 files.

## Trail

- `git -c core.autocrlf=false clone` of C:/QAFactory/forge2-repo, checkout ab6dc5f (`git status --porcelain` empty). In the clone only, I wrote forge/tools/carriers_report.py and cr_noenc.py and made two scratch roots, r2 and r3. Everything was removed at the end.
- Read: dispatch d-2130h; review 2 in full; `git diff f026f31..68defdc` in full; T5/task.md; arms.yaml closure rows; seeded.py lines 56-64, 314-318 and 492; residual.txt line 2.
- Line reads (python, bytes):
  - ab6dc5f: COORDINATOR.md 166; builder.md 8, 12 and 36; test_token_tools.py 309-314.
  - b01363a1: old builder.md 130-131; mechanism_gate.py 86-92 and 231-238, plus the MECHANISM_PREFIXES tuple.
- Runs:
  - The card's count command printed `24`.
  - carriers_report.py on R1/R2/R3: outputs as under N4, rc 0 each.
  - The no-encoding variant raised the UnicodeEncodeError above.
  - The DoD parse command printed `ok`.
  - `refs.py check` after the commit: see hand-back.
