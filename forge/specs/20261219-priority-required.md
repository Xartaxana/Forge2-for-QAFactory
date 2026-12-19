# Priority required on every live queue card -- spec (t-10353MQX)

designer: t-10353MQX, draft for Lead acceptance. Base read: the working tree at HEAD 2e80440 (the Lead's `facts:`).
Nodes: **B** (builder: worklist.py, its tests, mechanisms.json, README.md, register.tsx) and **L** (Lead: rule texts,
calibration row). The spec runs on the recommendations of section 7; each fork names the node it changes.

## 0. Owner's words (verbatim, carrier `forge/owner-words.yaml`)

- W-574MQX: "Надо что бы агенты ставили приоритеты. Все карточки должны быть с приоритетами."
- W-575MQX: "Нет, приоритет это не срочность, а важность. То есть не до какого момента надо сделать, а насколько важно это сделать"
- W-576MQX (`asked` holds the questions, accepted by "Да, подходят, запускай раздачу приоритетов"): P1 -- without it the
  goal is not reached; P2 -- noticeably better (quality, predictability, time or cost) but the factory works without it;
  P3 -- desirable; a deadline or milestone does not change priority. Its `open`: "add refuses a card without a priority,
  check red on a live card without one".
- W-577MQX: the 169 priorities written (commit 2e80440); `open` repeats the tool rule and the COORDINATOR line.
- The chat line the brief quotes ("Я не говорила что у всех карточек один приоритет. Он разный. Но он должен быть у всех")
  is not a record in owner-words.yaml (Grep `один приоритет` over forge/owner-words.yaml: 0 hits; control: Grep `важность`
  same file: 1 hit, W-575MQX). Cited here as the brief's quote, not as a record.

## 1. Frame

**Goal.** No write road of `forge/tools/worklist.py` creates a live queue-kind card without a priority, and `check` is red
on any that exists anyway. The meaning of priority (importance, W-575MQX) and the owner's precedence over an agent's value
(owner-set, `owner_source`) do not change.

**Rule (one judge).** A record is IN THE RULE when `is_queued(rec, rows)` (the kind row's `queue` key, default true) and
`rec["state"] not in words.CLOSED` (done, dropped). A record in the rule needs `priority` in P1|P2|P3. Every road reads
this through one function, `worklist.py::priority_gap` (section 3); no road names a kind or a state of its own.

**variety: none** -- a forge tool rule; no project, language or harness varies. The one varying input is the kind table,
read by its capability key `queue` (AR-1), never by a kind's name. Not a factory node: `project differs:` and `free
agent:` do not apply (factory/RULES.md Universality across projects covers `factory/` nodes; nothing here writes `factory/`).

**Invariants touched (forge, no `factory/`):**
- I1 one road: add, set, owner-set (`--word` and `--by pane`), repeat and check judge with `priority_gap` only.
- I2 refusal writes nothing: a refused call leaves forge/worklist.yaml byte-identical (existing: refuse before save).
- I3 her precedence: `agent_fields`' refusal of an agent write over `owner_source` is unchanged; `base_problems`
  unchanged.
- I4 only CREATION is refused: a write that does not itself remove a priority or reopen a closed card is never refused
  for a priority missing before the call (that card is check's; direction of error below).
- I5 reseal judges form only: `record_problems` gets NO priority line, so `reseal` can never deadlock (a hand-edited store
  lacking a priority would refuse reseal, `writable` refuses every set before a reseal, and a hand-added priority is
  refused by reseal's "changed by hand": no exit). The existing row `test_record_problems_arms` `({}, [])` (GOOD is a live
  task with no priority -> no problem) already pins it.
- I6 out of the rule: `queue: false` kinds (20 live milestones) and closed records (177 without priority) are never
  judged; a closed card may still take or drop a priority by set / owner-set.

**Owners and classes of the checks added:**
- add refusal, set/owner-set/repeat refusals, check red line: owner = intent (the person, W-574MQX); class = presence
  (data).
- The VALUE chosen (is P2 the right importance?): owner = judgment (the agent's role; the tier above is the owner, who
  overrides by owner-set); class = judgment (P27). Code does not judge it; its detector is calibration row PR1 (node L).

**Direction of error.** `is_queued` moves from ranking and views to a gate. It errs strict: an unknown kind is queued
(True), so a record of an unknown kind is in the rule (and already red as `kind not in kinds`); a non-bool `queue` is
refused by `rows_of_bytes`; an unreadable rows file refuses every call (`load_rows`, exit 2), never a silent pass. The
write roads err lenient only by I4 (an old card without a priority, e.g. landed by an old branch, does not block an
unrelated set); check catches it on the next push under `all-green`.

**Adversarial inputs (`--priority`, outside input from a CLI):** empty `""`, `None`, `NONE`, `p1`, ` P1`, `P1,P2`, a
500-character value -> `field_value` refuses ("--priority takes P1|P2|P3|none"), unchanged, existing rows (the S2/R1 rows
of the L-458WAS refusal tables). `none` is the one legal value that removes: handled by the rule. A repeated flag
(`--priority P1 --priority none`): argparse keeps the last, so it is `none` and judged as such. `--kind` unknown: refused
by `check_kind_topic` and named by the rule too (every problem at once, L-458WAS).

## 2. Decided behaviour (edges)

Notation: live = state open | in_work | held; queue kind = row `queue` not false.

| # | edge | behaviour | invariant |
|---|---|---|---|
| E1 | `add` queue kind, no `--priority` | exit 2, the add refusal list holds the rule line (section 3, door `--priority P1|P2|P3`); nothing written | I1, I2 |
| E2 | `add` queue kind, `--priority none` | exit 2, the same line | I1 |
| E3 | `add` milestone (`queue: false`), no priority | exit 0, unchanged | I6 |
| E4 | a kind added later to worklist-rows.yaml without a `queue` key | in the rule (default true, `is_queued`); with `"queue": false` out of it. No kind name in code | I1, AR-1 |
| E5 | `add --discovered-from L-n` without `--priority` | exit 2 (E1); with `--priority P3` the card stores P3 whatever the origin's value: priority is never inherited (W-573WAS: provenance only) | I1 |
| E6 | `set L-n --priority none` (agent) on a live queue card | exit 2, rule line; priority unchanged. On a closed card: exit 0, unchanged behaviour | I1, I6 |
| E7 | `owner-set L-n --priority none` (`--word` or `--by pane`) on a live queue card | exit 2, rule line (door `--priority P1|P2|P3`); her value unchanged. On a closed card: exit 0 | I1, I3 |
| E8 | `owner-set --priority P1|P2|P3` over an agent's value; agent `set` over hers | unchanged: hers wins; agent refused "set by the owner" | I3 |
| E9 | `set --state open|in_work|held` on a closed queue card with no priority | exit 2, rule line, unless the same call carries `--priority P1|P2|P3` (then exit 0: state and priority in one write) | I1 |
| E10 | `repeat L-n` on a closed queue card with no priority | exit 2, rule line with door `worklist.py set L-n --priority P1|P2|P3, then the repeat`; nothing written (no repeat entry, state stays) | I1, I2 |
| E11 | E9/E10 on a closed card whose priority was removed by HER `none` (`owner_source.priority`, no value) | exit 2, door names her road: `her value stands (<source>): the Lead asks her, then worklist.py owner-set L-n --priority P1|P2|P3 --word W-<n>` | I3 |
| E12 | `repeat` on a live card, or on a closed card WITH a priority | exit 0, unchanged | I4 |
| E13 | `set` with no priority change on a live card that lacks one (`--note`, `--for`, `--state done/dropped`) | exit 0 (I4); closing it takes it out of the rule | I4 |
| E14 | `check` (no `--base`) | exit 1 when any record is in the rule without a priority, one `red:` line per such card: `L-n: <rule line>` with door `worklist.py set L-n --priority P1|P2|P3` (or E11's door); milestones and closed records: no line | I1, I6 |
| E15 | `check --base REF` | the same head-only rule; a base record without a priority excuses nothing at head; a base record that is closed or a milestone gives nothing; `base_problems`, `merge_losses` unchanged; a born store (no list at base) is judged the same | I1 |
| E16 | a card held `in_work` by a dead session, no priority | check names it (E14); `set --priority` by another session is refused by `hold_refused` (existing door `--take-over --reason`); with `--take-over --reason R --priority P2`: exit 0 | I3 (hold rule unchanged) |
| E17 | board pane write road (serve.py `owner_set` -> `owner-set ... --by pane`) | unchanged; P1/P2/P3 pass; `none` on a live card is refused and the refusal text passes through as today (serve.py raises ValueError with it; board.js shows it) | I1 |
| E18 | the merge driver (`driver` -> `merge3`) | writes no priority rule of its own; a merged store with a card in the rule without priority is red in check and fixed by `set` | I1 |
| E19 | `reseal` | never judges the rule (I5) | I5 |
| E20 | `view`, `line`, `list`, `per_priority` counts | unchanged; `unset` stays a counted band (0 while check is green) | -- |

## 3. Node B -- builder card

```
task: <issued by dispatch.py new>
role: builder
owns: /home/user/Forge2-for-QAFactory/forge/tools/worklist.py
      /home/user/Forge2-for-QAFactory/forge/tests/test_worklist.py
      /home/user/Forge2-for-QAFactory/forge/mechanisms.json
      /home/user/Forge2-for-QAFactory/README.md
      /home/user/Forge2-for-QAFactory/forge/mods/worklist/hooks/register.tsx
given: this spec; forge/tools/worklist.py; forge/tests/test_worklist.py; forge/worklist-rows.yaml; forge/TESTING.md
non-goals: no change to the meaning of priority, to owner-set precedence, to queue order (`queue_key`), to `record_problems`
  or `reseal`; no priority by deadline or milestone; no store write by hand; no COORDINATOR or skill text (node L)
designer: <this file, once accepted>
test: python -m pytest forge/tests/test_worklist.py -q
estimate: about 35 nonblank code lines in worklist.py
```

### B1. `forge/tools/worklist.py`

1. Constants beside `BY_DOOR` (exact text; the tests read it from the module):
   ```python
   PRIORITY_RULE = ("a live %s card needs a priority (W-574MQX); door: %s, by importance, never urgency or a milestone (W-575MQX): "
                    "P1 -- without it the goal is not reached; P2 -- noticeably better, the factory works without it; P3 -- desirable "
                    "(W-576MQX); cannot judge: give your best and tell the Lead, who asks the owner")
   PRIORITY_FLAG = "--priority P1|P2|P3"
   HER_PRIORITY = "her value stands (%s): the Lead asks her, then worklist.py owner-set %s --priority P1|P2|P3 --word W-<n>"
   ```
   The line holds no newline (one line in a refusal list and in check).
2. New `priority_gap(rec, rows, prio, door, owner=False)`, placed after `is_queued`:
   ```python
   def priority_gap(rec, rows, prio, door, owner=False):
       """The one priority rule (W-574MQX): its line when rec is in the rule (is_queued, state not closed) and prio is None.
       An agent's door becomes her road when her source holds the field (E11); owner=True keeps the door."""
       if prio is not None or not is_queued(rec, rows) or rec["state"] in words.CLOSED:
           return None
       hers = rec.get("owner_source", {}).get("priority")
       return PRIORITY_RULE % (rec["kind"], HER_PRIORITY % (hers, rec["id"]) if hers and not owner else door)
   ```
   Invariant of its position: it is called by the five roads below and by nothing in `record_problems` (I5).
3. `add_checks`: after `owner_field_problems`, append the gap of
   `{"id": None, "kind": a.kind, "state": "open"}` with `prio = None if a.priority in (None, "none") else a.priority`,
   door `PRIORITY_FLAG`. A `--priority ""` or `P9` keeps only `field_value`'s problem (prio is not None).
4. `cmd_add`: no change. (Its `any(getattr(a, f) ...)` guard still writes the agent's value; with E1/E2 refused, every
   queue-kind add reaches `agent_fields` with a priority.)
5. `set_checks`: after `owner_field_problems`, when `a.state in (None,) + STATES` (an illegal state is `state_fields`'
   problem alone):
   `after = dict(rec, state=a.state or rec["state"])`; `prio = rec.get("priority") if a.priority is None else (None if a.priority == "none" else a.priority)`;
   `creates = a.priority == "none" or (rec["state"] in words.CLOSED and after["state"] not in words.CLOSED)`;
   if `creates`, append `priority_gap(after, rows, prio, PRIORITY_FLAG)` when not None. I4: no gap when `creates` is false.
6. `owner_checks(root, rows, data, rec, a, ts)` (signature gains `rows`; one caller, `cmd_owner_set`, passes it): when
   `a.priority == "none"`, append `priority_gap(rec, rows, None, PRIORITY_FLAG, owner=True)` when not None.
7. `cmd_repeat`: collect `bad = [source_problem(...)]` (when not None) plus, when `rec["state"] in words.CLOSED`, the gap
   of `dict(rec, state="open")` with `rec.get("priority")` and door
   `"worklist.py set %s --priority P1|P2|P3, then the repeat" % rec["id"]`; `refuse_all(bad)` before any change (I2).
   The source problem keeps its text; with one problem the refusal text is the problem as today (`words.refusal_text`).
8. `cmd_check`: inside the records loop, beside `record_problems`:
   `gap = priority_gap(r, rows, r.get("priority"), "worklist.py set %s --priority P1|P2|P3" % r["id"])`;
   `red += ["%s: %s" % (r["id"], gap)] if gap else []`. A stored illegal value (`P9`) gives no gap line (prio is not None):
   `field_problems` already names it -- one line per card.
9. Module docstring: line `[--priority P] [--release R] ...` of `add` becomes `--priority P1|P2|P3 (required for a queue
   kind) [--release R] ...`; the card line `Card B11 (amended by B12, B14, B15, B21)` adds `W-574MQX`.

### B2. `forge/tests/test_worklist.py`

Fixture (`box`): `cli` adds `["--priority", "P2"]` to an `add` call when `"--priority"` is not among its args and
`cli.noprio` is false (beside the `--title-ru` default; `cli.nosess = cli.notitle = cli.noprio = False`). Expected from:
this spec (the box's default priority).

Rows whose expected value changes only by that default or by E7 (update the expectation, `expected from:` this spec):
- `test_owner_value_closed_to_agents`: `owner-set --priority none --word W-1` on a live card becomes
  `owner-set --priority P1 --word W-1` (exit 0); the agent's `set --priority P3` stays refused "set by the owner (W-1)"
  and `priority` stays `P1`; `owner_source == {"priority": "W-1"}` (K12 + E7, E8).
- `test_list_queue_with_milestone_headers`: the `-` priority column of the three task lines becomes `P2`.
- `test_discovery_is_not_a_blocker_or_a_release_mark`: `card["priority"] is None` becomes `== "P2"` (the child's own
  value, never the origin's P1: E5).
- Any other row the run shows changed ONLY by the default: same treatment, each named in the report; a row that changes
  for another reason is a stop and a question.

New table, one behaviour, `test_priority_required(box, setup, args, code, said, stored)`, rows written top-down
(strongest first) until test lines reach code lines (TESTING.md rule 5); `{id}` in args is the setup's record id; a
code-2 row also asserts the store bytes unchanged (I2); `stored` (when not `...`) is the record's `priority` after.
Setups (a helper of a few lines; hand states through `edit(box, fn)` with a fresh seal):
`none` (no record), `live` (add `--priority P1`), `bare` (live, then `priority` and `agent_source.priority` popped),
`done-bare` (bare, then state done + commit `abc1234`), `done-hers` (done-bare plus `owner_source.priority = PANE` and a
history entry `{"field": "priority"}`), `held-dead` (bare, then state in_work, `by: "dead-1"`, `since`), `new-kind` /
`off-kind` (the box rows file gains kind `chore` without `queue` / kind `note` with `"queue": false`).
`R` = `PRIORITY_RULE % (kind, door)` built in the test from the module constants (expected from: this spec, B1.1).

| row | setup | args | code | said | stored |
|---|---|---|---|---|---|
| T1 | none, noprio | add --kind task ... | 2 | R % ("task", PRIORITY_FLAG) | no record |
| T2 | bare | check | 1 | `red: {id}: ` + R % ("task", "worklist.py set {id} --priority P1|P2|P3"), and exactly one `red:` line | -- |
| T3 | done-bare + a milestone added without priority | check | 0 | no `red:` line (I6: BEYOND the rule) | -- |
| T4 | live | set {id} --priority none (session s) | 2 | R % ("task", PRIORITY_FLAG) | P1 |
| T5 | live | owner-set {id} --priority none --by pane | 2 | R % ("task", PRIORITY_FLAG) | P1 |
| T6 | done-bare | owner-set {id} --priority none --by pane | 0 | `owner-set {id}` | None |
| T7 | done-bare | set {id} --state open (session s) | 2 | R % ("task", PRIORITY_FLAG) | None (state done) |
| T8 | done-bare | set {id} --state open --priority P2 (session s) | 0 | `set {id}` | P2 (state open) |
| T9 | done-bare | repeat {id} --source session:s2 | 2 | R % ("task", "worklist.py set {id} --priority P1|P2|P3, then the repeat") | None, no repeat entry |
| T10 | done-hers | repeat {id} --source session:s2 | 2 | `her value stands (pane ` and `owner-set {id}` | None |
| T11 | none, noprio | add --kind task --priority none ... | 2 | R % ("task", PRIORITY_FLAG) | no record |
| T12 | none, noprio | add --kind milestone --topic milestones --key m ... | 0 | the id | None |
| T13 | new-kind, noprio | add --kind chore ... | 2 | R % ("chore", PRIORITY_FLAG) | no record |
| T14 | off-kind, noprio | add --kind note ... | 0 | the id | None |
| T15 | live (origin P1), noprio | add ... --discovered-from {id} | 2 | R % ("bug-forge", PRIORITY_FLAG) | no new record |
| T16 | live (origin P1) | add ... --discovered-from {id} --priority P3 | 0 | the id | new card P3 |
| T17 | bare | set {id} --note x (session s) | 0 | `set {id}` | None (I4) |
| T18 | bare, then repo(box) | check --base HEAD | 1 | the T2 line (the base excuses nothing) | -- |
| T19 | held-dead | set {id} --priority P2 (session s) | 2 | `held in_work by dead-1` | None |
| T20 | held-dead | set {id} --priority P2 --take-over --reason gone (session s) | 0 | `set {id}` | P2 |
| T21 | done-bare | set {id} --priority none (session s) | 0 | `set {id}` | None (closed: BEYOND) |

AT / BEYOND map: the rule's limit is (queue kind) x (live state) x (priority present). AT: T1, T2, T4, T5, T7, T11, T13,
T15, T19 (in the rule, missing). BEYOND: T3, T6, T12, T14, T21 (out of the rule), T8, T16, T20 (present), T17 (no
creation). Value limits (`""`, `P9`) stay the existing L-458WAS rows; the pane's P1/P3 road stays the existing rows of
`test_check_sources_and_owner_change` and `test_queue_milestone_then_number`.

### B3. `forge/mechanisms.json` (amend two existing rows; a new id would name no item and be "ignored" by
`size_ratchet.py::owed`, so no new row)

Row `forge/tools/worklist.py` -- append to each key (keep the existing text first; the detector keeps its leading
`none -- ...` because the PR1 row reads only the priority part):
- protects: `; every live queue-kind card carries a priority (W-574MQX): add, set, owner-set and repeat refuse to create one without, check is red on one that exists (priority_gap, the one judge)`
- origin: `; W-574MQX, W-575MQX, W-576MQX, W-577MQX (19.12.2026: 190 live queue cards given P1 44, P2 80, P3 66; commit 2e80440), spec forge/specs/20261219-priority-required.md`
- cost: `; the priority rule: about 35 lines and one test table (estimate); per use, one --priority argument on add and a priority before a reopen`
- pays: `; the agent that adds or reopens a card judges its importance (P1-P3) at that moment`
- detector: `; the priority rule: calibration row PR1 (forge/calibration.md), the owner's moves of agents' priorities`
- skip: `; the priority rule sits in add_checks, set_checks, owner_checks, cmd_repeat and cmd_check: every write road and the worklist job`

Row `ci:worklist` -- protects: append `; and that no live queue-kind card is without a priority (W-574MQX)`.

### B4. `README.md` (Russian, forge text) -- the example command gains the flag:
`python -B forge/tools/worklist.py add --kind bug-forge --topic T --text X --source S --title-ru T --priority P2 --discovered-from L-10`.
The next line ("Связь указывает происхождение, а не блокировку, приоритет ...") stays: it is about the link, still true.

### B5. `forge/mods/worklist/hooks/register.tsx` -- drop the `—` button (`key={`${r.id}-none`}`, owner-set `--priority
none`): the pane lists only live queue cards (`view` -> `visible_records`), where E7 always refuses it (fork Q6).

### B DoD
1. `python -m pytest forge/tests/test_worklist.py -q` green; T1-T21 written top-down to the line budget, the rest named
   in the report as not written.
2. `python -B forge/tools/worklist.py check --base origin/main` exit 0 on the live store (the premise: 0 live queue cards
   without priority, W-577MQX); its pre-existing `commit not found locally` info lines are not this change's.
3. `python -B forge/tools/size_ratchet.py --base origin/main` prints no new `mechanism::forge/tools/worklist.py` finding.
4. Commit text carries the axis block (section 5) and has no Cyrillic.

## 4. Node L -- Lead card (rule texts; the Lead writes, a critic reads)

owns: forge/COORDINATOR.md, .claude/skills/evidence/SKILL.md, .claude/skills/idea-goal/SKILL.md, forge/calibration.md.
Lands after or with node B (the texts name the tool behaviour of B).

L1. `forge/COORDINATOR.md`, Owner's words and questions, the bullet "Purely technical decisions ..." -- new wording
(replaces the whole bullet):

> - Purely technical decisions are taken and executed without a question, each highlighted in the answer ("decided myself: ...") so that the owner can stop or roll it back. Only what the owner alone knows goes to her as a decision: product and process risks, money, outward communications, business context and team agreements. Priorities are the agents' judgment: every card gets P1, P2 or P3 by importance, never by urgency or a milestone (P1 -- without it the goal is not reached; P2 -- noticeably better, the factory works without it; P3 -- desirable); the owner's own priority wins over an agent's and moves only by her word or her pane; she is asked only when the agent cannot judge, and the card carries the agent's best judgment meanwhile. (tool: `worklist.py` add, set, owner-set, repeat, check) (case: old rule 2074; W-574MQX, W-575MQX, W-576MQX)

L2. `.claude/skills/evidence/SKILL.md`, At an unresolved fork, item 1: "A product preference, a priority, a release ..."
becomes "A product preference, a priority the agent cannot judge by importance (W-576MQX's questions), a release ...".
Sibling of L1 (same meaning: a priority is the owner's); left as is it contradicts L1.

L3. `.claude/skills/idea-goal/SKILL.md`, rule 14: "(risk, priority, money, outside communication)" becomes "(risk, a
priority the agent cannot judge, money, outside communication)". Same sibling.

L4. `forge/calibration.md`, a row after K17 (id PR1; Grep `^\| PR1 ` first, 0 hits expected):
`| PR1 | owner's words W-574MQX, W-575MQX, W-576MQX (19.12.2026); none caught yet | an agent's priority does not match the owner's judgment of importance (the tool demands a priority, not a right one) | weekly reading: the window's history entries with field priority whose note names her word or the pane, on a record whose earlier priority entry was an agent's: the count, the share of the window's agent priorities, and the moves (P3->P1 ...); a share above 1 in 5, or a move across two steps, is a finding against the W-576MQX questions (tool: none yet) |`

L DoD: `python -B forge/tools/rule_cuts.py --base origin/main` green, or the commit carries the line it names (expected:
`rule-reworded: "priorities, money" -- "Priorities are the agents' judgment"` for L1, and the same form for L2, L3);
`python -B forge/tools/size_ratchet.py --base origin/main` within `rules_coordinator` (ceiling 62209 bytes over
COORDINATOR.md + BOOT.md; L1 adds about 430 bytes: estimate, not verified -- `wc -c forge/COORDINATOR.md forge/BOOT.md`);
over the ceiling, the raise waits for the owner (COORDINATOR Owner's words and questions) and L1 is shortened by moving
the P1-P3 parenthesis to a pointer `(W-576MQX)`; `python -B forge/tools/words.py check` green (the W- ids cited are scope
forge, in forge paths).

## 5. Mechanism answers and siblings

mechanisms.json: section B3 (id `forge/tools/worklist.py` and `ci:worklist`, all seven keys answered).

Axes of `forge/siblings.md` (one axis today):
- axis 1: covered -- every road that can leave a live queue card without a priority (add, set, owner-set by `--word` and by
  `--by pane`, repeat) and the check read one judge, `priority_gap`, and one kind key, `is_queued`; the merge driver
  writes no rule of its own and check judges its result (E18); the two panes reach the store only through owner-set (E17).

Store-writing siblings of worklist.py:
- `forge/tools/words.py`: class n/a -- it writes owner-words records (word, decision), which have no queue, kind row or
  priority; it only reads forge/worklist.yaml (citations, words.py `WORKLIST`).
- `forge/tools/journal.py`: class n/a -- it writes journal events, none of which is a card or carries a priority.

Similar (reported, not widened): `title_ru` is required at add (`add_checks`) but only an info count in check ("open
records without title_ru: N"); the same presence pair as priority, judged the other way. A Lead's call whether to make it
red; not in this spec's scope (no owner word for it).

## 6. Readers

Every live reader of the changed files (the Lead's list from `dispatch.py context --all --owns ...`), one line each:

forge/tools/worklist.py:
- .claude/skills/boot-diet/SKILL.md -- unchanged: names a `--for owner` record, no command form.
- .claude/skills/evidence/SKILL.md -- line on `add ... --discovered-from` unchanged (the `...` stands for the required
  flags; "sets no priority" stays true, E5); item 1 of the fork section changes in node L (L2).
- CLAUDE.md -- unchanged: names worklist.py as a tool, no add form.
- forge/FACTORY.md -- unchanged: Grep `worklist\.py add|--priority` 0 hits (control: the same Grep on
  forge/tools/worklist.py, 9 hits).
- forge/baselines/suppress.json, forge/baselines/vulture.json -- unchanged: B adds no `noqa` and no unused name.
- forge/board/board.js -- unchanged: its select keeps "Не задан" (the pane lists closed cards too, where `none` is legal);
  on a live card the refusal text shows (E17; fork Q6).
- forge/board/serve.py -- unchanged: `owner_set` passes a refusal through; its legal list keeps `none`.
- forge/board/check_coverage.py (reads `is_queued`; not on the Lead's list, found by Grep `is_queued\(`) -- unchanged.
- forge/carriers.json, forge/ci-jobs.json -- unchanged: the `worklist` job runs the same command, now stricter.
- forge/hooks/foreign_write.py -- unchanged: it judges who runs `owner-set --by pane`, not the values.
- forge/hooks/session_start.py -- unchanged: the work list line shows P1/P2/P3 counts; `unset` stays 0.
- forge/mods/worklist/hooks/register.tsx -- changes in node B (B5).
- forge/tests/test_dispatch_paths.py, test_hooks.py, test_refs.py, test_serve.py, test_start_tools.py, test_words.py --
  unchanged: they hold worklist.py command strings, stubs or a fake subprocess; none runs `add` on a store.
- forge/tools/carry.py, refs.py, words.py -- unchanged: readers of the rows or the store. retro.py -- unchanged: it counts
  `refuse (worklist.py)`; the new refusals count there as intended.
- forge/worklist-rows.yaml -- unchanged: its `queue` key is the rule's capability key.
- README.md (not on the Lead's list: a root text outside READER_ROOTS) -- changes in node B (B4).

forge/tests/test_worklist.py: no reader outside itself.

forge/COORDINATOR.md (one bullet reworded, no heading changed): .claude/agents/*.md, AGENTS.md, CLAUDE.md,
factory/RULES.md, forge/FACTORY.md, forge/PRINCIPLES.md, forge/refs.json, forge/hooks/session_start.py,
forge/tools/dispatch.py, journal.py, words.py -- unchanged (they cite sections by name). forge/budgets.json,
forge/hooks/budget.py -- unchanged files; the measured bytes grow (L DoD). forge/rule-cuts.json,
forge/tests/test_rule_cuts.py -- unchanged; the commit line of L DoD. forge/calibration.md -- changes in node L (L4).
forge/tests/test_seeded.py -- unchanged (no test pins the bullet: Grep `priorities, money` over the tree less archive and
logs: 1 live hit, COORDINATOR.md itself; the others are specs, reviews and measure/seeded keys, records).

forge/mechanisms.json: .claude/agents/builder.md, factory/RULES.md, forge/tests/test_budgets.py,
forge/tools/size_ratchet.py -- unchanged (two rows' text grows; ids and keys unchanged).

Blind spots of the readers search (critic.md, Review form and plan gate):
- Grep over READER_ROOTS less RECORDS (glob excluding forge/specs, owner-words.yaml, worklist.yaml, logs, archive), pattern
  `--priority|owner-set|worklist\.py"?\s+add`: 92 hits in 12 files (evidence SKILL 2, README.md 2, serve.py 3,
  foreign_write.py 4, mechanisms.json 1, register.tsx 5, test_hooks.py 1, test_serve.py 4, test_start_tools.py 4,
  test_worklist.py 43, worklist.py 22, measure/runs/20261215-calibration-2/git_reading.out 1 -- a run record). Every file is
  answered above.
- transitive readers: serve.py -> board.js and register.tsx (answered); session_start.py -> the start text (unchanged).
- a built path or name: serve.py builds `owner-set ... --by pane`; register.tsx builds `owner-set id flag value --by pane`.
- a pinned VALUE changed: none -- the legal values `P1|P2|P3|none` stay; `none` is refused by state, not removed.
- short stem: `priority` common; the stem `priorit` over .claude, AGENTS.md, CLAUDE.md, BOOT.md, PRINCIPLES.md,
  FACTORY.md, factory/RULES.md found the two skill siblings (L2, L3) and BOOT.md's `state:` pointer (unchanged).
- prose out of scope: forge/specs and reviews cite the old COORDINATOR wording (records, unchanged).
- stale base: base 2e80440 is origin/main: estimate, not verified (no shell; `git rev-parse --short origin/main`).

## 7. Forks (questions, each with the recommendation the spec runs on)

- Q1 (E7) `owner-set --priority none` on a live queue card. (a) refuse with the rule line -- recommended: her own words
  say every card has one (W-574MQX, "он должен быть у всех"); precedence is untouched, only an empty value is not taken;
  (b) accept, check goes red and blocks every push until an agent sets one over her source (it cannot: agent_fields
  refuses) -- a deadlock only she can break; (c) read `none` as "hand back to the agents" (drop her source, keep the
  value) -- a new meaning of owner-set, a non-goal. Node B.
- Q2 (E6) `set --priority none` by an agent on a live queue card. (a) refuse -- recommended (the agent's own road to the
  violation); (b) accept and leave it to check -- the red lands on the next pusher, not the agent. Node B.
- Q3 (E10) `repeat` on a closed card without a priority. (a) refuse with the door `set L-n --priority ..., then the
  repeat` -- recommended: no new flag, repeat keeps needing no session; (b) give `repeat` its own `--priority` (one call,
  but repeat then needs a session for an owned field, a new interface); (c) reopen and leave it to check. Node B.
- Q4 (E9) `set --state <live>` on a closed card without a priority. (a) refuse unless `--priority` rides in the same
  call -- recommended; (b) accept and leave it to check. Node B.
- Q5 detector. (a) calibration row PR1 (node L, L4) reading her moves of agents' priorities -- recommended: the failure
  that matters is a wrong value, which no code check sees; (b) `none -- ...` in the detector key (a wish by COORDINATOR,
  Cost of a mechanism). Node L.
- Q6 the panes' `none` control. (a) drop register.tsx's `—` button (live cards only: always refused) and keep board.js's
  select (it serves closed cards too) -- recommended; (b) leave both and let the refusal show; (c) also filter board.js's
  option for live cards (a UI branch with no test surface). Node B (B5).
- Q7 E11, a closed card whose priority SHE removed. (a) the door names her road (the Lead asks her) -- recommended:
  precedence unchanged; (b) let an agent's reopen override her `none` -- changes precedence, a non-goal. How many closed
  records carry `owner_source.priority` with no value: estimate, not verified -- the Lead runs
  `python -B -c "import json;d=json.load(open('forge/worklist.yaml',encoding='utf-8'));print(sum(1 for r in d['records'] if r.get('owner_source',{}).get('priority') and 'priority' not in r))"`.
- Q8 node L's two skill lines (L2, L3). (a) reword in the same landing -- recommended (Fix the class: same meaning as
  the COORDINATOR line); (b) leave them -- the skills would send priority questions to her that L1 gives to agents.

## 8. Small choices closed by the designer

- The rule line is one constant with a door slot; the door differs per road (flag, set, set-then-repeat, her road).
- `add --priority none` on a `queue: false` kind keeps today's behaviour (an agent source with no value; harmless, out of
  the rule).
- `set` with an illegal `--state` computes no gap (the state's own problem is enough).
- The check line repeats the id (`L-n: ... set L-n ...`) so the door is copyable.
- The owner-set refusal keeps the tail "cannot judge: ... the Lead" (one text for all roads; she may ignore it).
- Box default priority is P2 (the middle value: no test reads a default as "important").

## 9. Facts and trail

Facts (the Lead's, 19.12.2026, HEAD 2e80440, cited with their commands in the brief): 190 live queue cards (P1 44, P2 80,
P3 66, none 0); 20 live milestones without priority; 177 closed records without priority; `OWNER_FIELDS` at worklist.py;
`field_value` legal `("P1","P2","P3","none")`; check exit 0 with pre-existing info lines; add called only by worklist.py
and a SKILL text; 78 tests.

Facts added by this draft (read from carriers with Read/Grep; no shell):
- `record_problems` is reseal's judge too (`cmd_reseal` refuses on any problem) and `writable` refuses an unsealed store:
  read worklist.py `cmd_reseal`, `writable` -> I5.
- `size_ratchet.py::owed` prints "ignored: mechanism row `x` names no item" for an id that is no item -> B3 amends rows.
- register.tsx calls `owner-set ... --priority none --by pane` (Grep, 5 hits) and its pane reads `view` (live cards only:
  `visible_records`) -> B5.
- board.js select holds `none:"Не задан"`; serve.py `snapshot` lists every queue-kind record, closed included -> E17.
- README.md:38 holds a runnable `add` example without `--priority` -> B4.
- Skill siblings: evidence SKILL "a priority ... is the owner's", idea-goal SKILL "(risk, priority, money, ...)" -> L2, L3.
- `test_record_problems_arms` row `({}, [])` with GOOD = live task, no priority -> pins I5 with no new line.
- budgets.json `rules_coordinator` ceiling 62209 over COORDINATOR.md + BOOT.md; current size: estimate, not verified.

Trail (read): worklist.py (docstring, constants, refuse_all, attempt, read_store, sealed_store, writable, is_queued,
queue_rank, change_field, field_value, agent_fields, add_checks, owner_field_problems, cmd_add, cmd_repeat, state rules,
hold_refused, take_over, set_state, set_checks, cmd_set, owner_road, owner_checks, cmd_owner_set, visible_records,
view_counts, line_of, field_legal, field_problems, record_problems, base_problems, base_check, cmd_check, cmd_reseal);
test_worklist.py (fixture, owner rows, record arms table, discovery row, title row); worklist-rows.yaml;
owner-words.yaml W-574MQX..W-577MQX; COORDINATOR.md (Owner's words and questions, Cost of a mechanism, Dispatch form);
mechanisms.json (rows mechanisms, ci:worklist, worklist.py, worklist-rows, worklist.yaml); siblings.md; size_ratchet.py
(items, gaps, owed); serve.py (snapshot, owner_set, change); board.js (priorities, select); register.tsx (ownerSet,
buttons); session_start.py (work list line); TESTING.md; evidence SKILL.md; idea-goal SKILL.md; README.md; calibration.md
(row ids); budgets.json (rules_coordinator); words.py (refusal_text, CLOSED); rule_cuts.py (docstring); dispatch.py
(READER_ROOTS, RECORDS); critic.md (readers lines).
