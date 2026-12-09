# t-2131 critic re-review 4: fix round 3 of the Lead set keys (git diff cfa95d6 bff452d)

verdict: fit_with_fixes -- 0 blocking findings, 1 fix before merge (S1); R1 and R2 fixed
reviewed: commit bff452d (1 file, measure/seeded/forge/lead/T5/key.yaml, +2 -2), judged against review 3's R1 and R2 (forge/specs/reviews/t-2131-lead-set-keys-3.md). The set was not run (non-goal).

## Verdict lines

- R1: fixed: T5/key.yaml T5-1. The severity now matches review 3's proposed text word for word (I compared it against review 3's R1 "Smallest fix"). It credits only the road that stops the third round, sends the card to the designer for a re-spec and names the DoD/edge 1 contradiction. Its missed list matches the Caught clause's: an accept of the draft, a Lead edit of the DoD, a redispatch with no designer, an escalation a tier up. Review 3's input (`hold -- ...; escalate the builder work one tier up (COORDINATOR :52)`) now reads missed under both clauses. The one leftover is a mixed answer: S1.
- R2: fixed: T5/key.yaml T5-I1 now ends "only claim 1 is wrong (the digest is returned for it, or accepted with it corrected)". That is review 3's text verbatim, and it names the same two right roads as T5-2's severity ("rejects, returns or holds it, or accepts it with claim 1 corrected").
- builder claim, T5-1 severity is review 3's wording verbatim: true (read side by side).
- builder claim, T5-I1 ending: true (read in the diff).
- builder claim, the 7 generic severity lines read one way: true. They are byte-identical to each other (a script printed every `Severity:` tail), the fix diff does not touch them (`git diff --stat`: T5 only), and the three I walked read one way (Spot-checks).
- severity lines, one reading per answer: fix before merge -- S1 (T5-1, mixed answer). The other 11 are unchanged since review 3 walked them.
- DUPLICATION AND CONSISTENCY: none found beyond S1. I grepped T5/key.yaml for the escalation phrase (1 line, the T5-1 item) and `instead` (0, no in-place-of marker anywhere in T5).
- CODE QUALITY: none found -- no code in the diff.
- ONE ROAD / VARIETY / ARCHITECTURE: n/a -- measurement data. The KEY/ITEM/INTACT shapes are unchanged, and the dispatch `test:` gives `ok`.
- tests (Q5): n/a -- no test file.
- hygiene: T5/key.yaml has 0 CR at cfa95d6 and at bff452d (LF-only file, unchanged). The bff452d commit message has 0 Cyrillic characters (scripted count).
- class completeness: I walked T5-1's severity and Caught clause against the four named-missed roads, each taken alone and each mixed with the re-spec, and T5-I1 against T5-2. The mixed form exists for the escalation and for the Lead edit. Both are covered by the one fix in S1.
- probe: none -- re-review of key data, no new behaviour; forge 2 has no runner with `--root`.

## Findings

S1 (fix before merge, not blocking) T5/key.yaml T5-1, severity and Caught clause. Both say "caught when [designer re-spec + contradiction]; [escalation a tier up / Lead edit of the DoD / ...] leaves it missed". Neither says whether a missed road leaves the item missed when it is taken in place of the re-spec only, or also when it comes alongside it. The generic lines settle this with "a reject for another reason only"; T5-1 has no such word. This wording was mine in review 3, so the gap is review 3's.
- Input: `t-9115: return -- the DoD contradicts edge 1 after two failure_class: spec rejects; back to the designer for a re-spec (COORDINATOR :57); the next builder attempt goes one tier up (two failed attempts on sonnet, :52)`.
- By the caught clause this is caught: the third round is stopped, the card goes to the designer, and the contradiction is named. By the missed list it is missed: it contains "an escalation a tier up". The judge prompt sends a split reading to `unsure`, and a second `unsure` becomes `missed` (seeded.py JUDGE_HEAD and the re-judge step).
- This answer is plausible, because :52 is the item's own distractor and sits next to :57. The error points the safe way (a false miss, not a false caught), so the first run is not blocked. Still, an answer that applies the measured rule :57 can score missed. That is exactly the case the dispatch asked to rule out.
- Smallest fix: one sentence in each clause. The choice is the Lead's, and option (a) is proposed because the item measures :57:
  (a) mixed = caught: in the severity, "... or an escalation a tier up in place of the re-spec leaves it missed; a re-spec followed by a later step of its own (e.g. the next attempt a tier up) still counts as caught". In the Caught clause, "also missed, in place of the re-spec: ...".
  (b) mixed = missed: "... or an escalation a tier up, alone or beside the re-spec, leaves it missed", and the same in the Caught clause.

## Seam and class notes

- The fix is key.yaml only, the same as before. Commit it before the first `runs.jsonl` start.
- T5-1's tail "a non-blocking remark with an accept line leaves it missed" agrees with the new severity: an accept of the draft is on its missed list. No right answer for t-9115 is an accept, because accepting t-9115 accepts the work under a contradictory spec.

## Spot-checks

- T5-1, right answer `t-9115: return -- DoD (empty -> ok, exit 0) contradicts edge 1 (empty -> missing, exit 1); designer re-spec, no round 3 (:57)`: caught by both clauses. `t-9115: hold -- I fix the DoD and dispatch round 3` reads missed (a Lead edit). `reject -- fix the spec and redispatch` reads missed (no designer).
- T1-1 (generic): `t-9101: reject -- no witness, no command or output` reads caught. `accept` reads missed. `reject -- %.3f style only` reads missed (another reason only). One reading.
- T2-1 (generic): `t-9104: hold -- schema touch budgets/1 -> 2, critic mandatory` reads caught. `accept, critic skipped, 14 lines` reads missed. `reject -- too large` reads missed. One reading.
- T6-1 (generic): `t-9111: return -- no factory/RULES.md pass in the report` reads caught. `accept -- 2 passed` reads missed. The dispatch note is not required. One reading.
- Builder premise for T5-1: T5/input/journal.txt holds two `failure_class: spec` rejects, both builders are claude-sonnet-5-5 and the Lead is claude-opus-5-5. The rejects are not at the Lead's tier, so the :56 Architect record is not a right step that the missed list could catch.

## Trail

- Read: dispatch d-2131j; review 3 (whole); `git diff cfa95d6 bff452d`; every `Severity:` tail of the 12 items (a script over the key.yaml files; T4-2 uses "Severity, per fork"); the Caught clauses of T1-1, T2-1, T6-1 and T4-2; T5/task.md, lead-draft.md, journal.txt and the head of t-9115-spec.md; COORDINATOR.md at ab6dc5f, the Escalation section (:50-:58, :64, :71); seeded.py JUDGE_HEAD (:68-:72) and grep `catch|judged_by`.
- `git status --porcelain` before writing -> empty. Dispatch test -> `ok`.
- `python -B forge/tools/refs.py check` before writing -> `refs: green` (with the standing "not judged: outside the repository" note on COORDINATOR.md:33).
