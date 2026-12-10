# Fix notes: walk t-10049PKP findings 1-3 applied (t-10050PKP, designer)

Base: the working tree as read on 10.12 (no shell: no commit hash measured). Source: `forge/specs/reviews/20261210-walk-w215-goal.md`, Findings 1-3, rows 10-15.

## Facts checked before editing (Read of the carrier)
- C3-2 keys end at K14: holds (keys line of C3-2 in part3 ends with "K14 TRAVEL ... none -> no block."; no goal key).
- C4-6 keys end at K6: holds (keys line ends "K6 findings per `lower_layer` ...").
- `launch` holds a bare `turns`, C4-13 field list holds no unit: holds (frame 2f Event list; C4-13 THE PROFILE STEP item 2 "plus `names`, ..."). Grep `turn[_ ]?unit|turn_cap_arg` (-i) over the repo less reviews: only C4-6's two "turn units" lines and `turn_cap_arg` (C4-5, A1); positive control: the same Grep finds the two C4-6 lines.

## What changed where
1. C3-2 (part3)
   - bullet "Start of the actual agent prompt": the unconfirmed-intent line given one home (a `context.py` constant) and a pointer `(K15)`.
   - keys: K15 GOAL HEADER appended after K14 ("K15 GOAL HEADER (walk t-10049PKP F1): a `tests` context ...").
   - test: row item "goal header {...} (K15) | walk t-10049PKP F1, C3-2 goal delivery" before the battery item.
2. C4-6 (part3b)
   - Delivers: "beside `turns` the same parse writes the profile's `turn_unit` whole (frame 2f, C4-13)".
   - By agent bullet: "Count a launch once: a launch is its `launch` event ...; Mark partial totals: a total missing a launch's figure (`unmeasured`) says partial and names that launch (K7)".
   - new bullet "TURN UNIT (frame 2f INVARIANT ...)": every `turns` figure grouped by `turn_unit`; unknown and absent are values of their own; error direction toward separating (K8).
   - witness: "compare the `turn_unit` values".
   - keys: K7 BY AGENT, K8 TURN UNIT.
   - edges: absent `turn_unit` -> `unknown: not recorded`.
   - test: rows "By agent {...} (K7)" and "turns by `turn_unit` {...} (K8)".
   - project differs: "what a turn is -> the host profile's `turn_unit` ...".
3. C4-13 (part3b)
   - item 2 ASSEMBLE: `turn_unit` in the field list; a profile written before the field loads `unknown: not in profile` (an exception to C4-5's missing-field edge, which C4-13's `amends:` already covers); `profile set` of a new draft still names it missing (K6).
   - owns: host_adapter clause list + "the `turn_unit` load and its copy beside the usage parse's `turns`" (the producer of the event field has an owning node).
   - keys: K11 TURN UNIT. test: load `unknown` set + `turn_unit` row item (K11). project differs: "what one turn is -> the harness's, in `turn_unit`".
4. frame 2f (spec.md), Event: `turn_unit` after `turns`, copied from the active profile (C4-13), absent -> `unknown: not recorded`, and the INVARIANT named: "turn numbers of two harnesses counting different things are never added as one -- `turns` are summed only within one `turn_unit` value, C4-6".

Invariant touched: frame 2f Event field list (one home of the launch event fields); RULES Measurement and money ("An unknown is never reported as a fact"; "a measurement change ships with a case that fails without it"); RULES Universality ("a story in flight is never refused because an earlier artifact lacks a new field": the reason for the absent -> unknown reads). Change check: K8 and K11, each with its row item.

## Readers of the changed names
- `launch` event fields (frame 2f home):
  - C4-6 Delivers "`launch` (frame 2f event fields ...)": pointer, unchanged (copy sentence added in C4-6).
  - C4-1 Delivers "written on its `launch` event, frame 2f": pointer, unchanged.
  - A29 (part8) "the `launch` event (C4-1) names the host child (its fields: C4-6)": pointer, unchanged.
  - A27 (part7) thin view `launches` counts `launch` events: counts launches, no turns -- unchanged.
  - C0-4 (part2) run row `run, ..., wall_s, turns, tokens ...`: restates a bare `turns` per run -- NOT changed (outside owns): Q3.
  - C2-8 (part2b) spike file `wall_s`, `turns`, `tokens`: one harness, a past spike -- unchanged, listed.
  - `forge/specs/20261201-c04-collect-draft.md` "`turns` ... stay owed by C0-4's full node": a draft, follows Q3.
- profile fields (`turn_unit`):
  - C4-5 Delivers "the fields other cards read, each defined there: `usage_stream`, ..." and the shipped `factory/data/hosts/claude-code.yaml`: NOT changed (outside owns): Q1. Until then the shipped profile loads `turn_unit` as `unknown: not in profile` (C4-13 load rule), safe direction.
  - A1 (part4) axis 8 line "profile rows `usage_stream`, `context_tokens`, `turn_cap_arg`, ..." and A1's `turns` cap in `launches.yaml`: NOT changed: Q2.
  - A36 (part4-3) reader map "host profile -> `host_adapter.py`, hooks, `run_stage.py` (`context_tokens`)": unchanged -- `dashboard.py` reads the unit from the event, not the profile; `host_adapter.py` is already listed.
  - frame axis 8 (spec.md section 1): names no field list -- unchanged.
- Code readers: Grep `\bturns\b|turn_unit` over `factory/**`, `measure/tools/**` -> 2 files, neither a reader (RULES "turns a requirement", chat_gateway "id-less turns"); no `dashboard.py` / `journal.py` / `host_adapter.py` exists yet. Positive control: the same Grep on part3b gives 2.
- `forge/siblings.md`: no dashboard/profile entry (Grep `dashboard|host profile|journal\.py` 0; control `factory|forge` 1).

## Forks (questions; none decided)
- Q1 C4-5 profile shape list and shipped claude-code profile. Options: (a) one clause in C4-5's "fields other cards read" list: "`turn_unit` (C4-13)", the shipped value filled from Claude Code's documentation or `unknown: <tried>`; (b) leave C4-5, C4-13 the only list. Recommend (a): one list of fields read by other cards, else the shipped profile always reports unknown.
- Q2 A1 turn cap. A1's `turns` cap in `launches.yaml` and the watchdog through `turn_cap_arg` count in the active harness's unit; a cap measured on one harness means another thing on another. Options: (a) A1 says its `turns` cap is in the active profile's `turn_unit` and its default per unit; (b) note as residual. Recommend (a), A1's own round.
- Q3 C0-4 run row `turns` (forge measure). Options: (a) add `turn_unit` to the run row, copied from the launch events, a run spanning two values printing one figure per value; (b) leave: arms run on one harness until phase 9. Recommend (a) before phase 9's second-harness comparison.
- Q4 residual of grouping by the written value: two profiles whose `unknown: <tried>` texts are byte-equal group together. Options: (a) accept, named; (b) add the active profile id to the `launch` event and group unknowns by it. Recommend (a) now; (b) if phase 9 shows it.

## Small choices closed by the designer
- Grouping key = the `turn_unit` value written whole (free text, no vocabulary table): open variety, errs toward separating.
- Absent field reads: event -> `unknown: not recorded` (the brief's edge); older profile -> `unknown: not in profile`, a new draft still refused as missing (C4-13 K6). Same reason as the brief's event edge and RULES Universality.
- Unconfirmed-intent line: one `context.py` constant, so K15 can check it byte-equal, as the other context lines.
- Partial total = a total missing a launch's figure (`unmeasured`), naming that launch.
- Turn-unit key placed in C4-6 (K8) and C4-13 (K11) as well as K7: a rule with no key is the class findings 1 and 2 name.

similar: Q1-Q3 (C4-5 list, A1 cap, C0-4 run row) restate a turn figure or the profile list without the unit; no other card restates the goal header or the By agent view.
friction: lines are very long; Edit needed unique anchors inside one-line bullets; refs.py, words.py and size_ratchet.py could not be run (no shell).

## Trail
- Read: walk review (whole); C3-2 (part3 card, read by card); C4-5, C4-6, C4-13 (part3b); frame 2f, 2g head, axis 8 line; factory/RULES.md Measurement and money, Writing factory code, Universality, One action; refs.py head (id and plan-key patterns), words.py and size_ratchet.py heads; budgets.json `specs` row (`plan_spec` ceiling null).
- Greps: card headings; `turns`/`turn unit`/`turn_cap_arg` over the repo; `launch` event pointers over specs; `registration_form|context_tokens`; `\bturns\b` over factory and measure tools; headings of part2, part2b, part4, part4-3, part7, part8.
- Needed beyond the manifest: none written; read part2, part2b, part4, part4-3, part7, part8, forge/siblings.md, forge/tools/refs.py, words.py, size_ratchet.py, forge/budgets.json.
- Verification: no shell -- the Lead runs `python -B forge/tools/refs.py check && python -B forge/tools/words.py check && python -B forge/tools/size_ratchet.py`. Refs written: card ids (C0-4, C3-2, C4-1, C4-3, C4-5, C4-6, C4-13, A1), no L- id, no plan key, no file:line.
