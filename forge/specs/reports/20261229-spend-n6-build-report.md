# Build report: t-11599ZSB, node N6 (a cloud session sends its counts), builder

Branch `w/t-11599ZSB`, commit `010a63b1b`, not pushed. Tree clean.

## Plan items (section 8)

| Item | State | Where |
|---|---|---|
| 1 what is private | DONE | `forge/tools/spend_share.py`: `on_cloud`, `host_says`, `visible` |
| 2 one device | DONE | `computer` |
| 3 never less | DONE | `copy_own` |
| 4 silent start | DONE | `at_session_start` |
| 5 the way out | DONE | `Clone.check`, `ATTACH` |
| 6 skill sentence | DONE | `.claude/skills/session-handoff/SKILL.md` section 5 |
| 7 page | DONE | `forge/docs/spend-devices.md` ("Cloud sessions", the table row), `forge/docs/spend.md` |
| 8 setup script text | DONE | `forge/docs/spend-devices.md` |

## dispatch check: clean

1. Claims hold: `session_start.CLOUD_HOSTS` and `cloud_text` (session_start.py), `child.run_child(err=)` (child.py), the mechanisms row, the built sections (serve.py and session_start.py call `spend_share`).
2. Fit. Silent edges, none needing a decision (safe side or an existing reader):
   - `GitHub.com` or a port: treated as another host, unknown.
   - A cloud setting with no `device`: the machine's name, as `spend_counts.device_name` does. The page says to keep the line.
   - A path with a trailing slash: whatever `gh` says, else unknown.
   - An unsound counts file in the branch: overwritten, as before.
   - On a cloud host the `public` refusal still says "answers without a login", though the verdict came from `gh`. Section 8 changes only the unknown line. See snag.
3. Outside owns: see Needed from integration.
4. Mechanism: dispatch `not printed`. Mine: `forge/tools/spend_share.py` (MECHANISM, MECH), `.claude/skills/session-handoff/SKILL.md` (MECHANISM), both in `010a63b1b`.

## Effect claimed, least check, unproven

- Effect: on a cloud host counts go only when `gh` says `private`; off it behaviour is unchanged.
- Least check: `python -B -m pytest -q forge/tests/test_spend_share.py -k cloud`.
- Unproven (no live call): what `gh` says for an unattached repository; `gh` after `add_repo`; whether the setup script's `setting.json` is kept; a real push from a cloud session.

## Tests

- 9 tests, 38 added lines against 42 added code lines (`git diff --numstat origin/main...HEAD`).
- Red before: the final form of the tests against the old `spend_share.py`: 8 failed, 1 passed (the other-host row, a negative case). The file was restored by byte copy (`cmp` equal).
- (c) is one assert in a story, not a row of the start-line table. (d) checks the words through a file address (verdict unknown); 403 to unknown is a row of (a).
- The existing tests are unchanged; an autouse fixture removes `CLAUDE_CODE_REMOTE`. Not run with the variable set on the machine.
- tests not written: none of (a) to (d).
- The test file takes 282 s here, most of it in old tests (69 s, 34 s, 32 s); the new story 20 s.

## Verification (after the last edit, at 010a63b1b)

```
pytest forge/tests/test_spend_share.py : 50 passed in 281.97s, exit 0
size_ratchet.py                        : exit 0
refs.py check                          : refs: green, exit 0
ci.py --local --head HEAD              : exit 0, not built: 0 (CI-only rows "not run here")
rule_cuts.py (before the commit)       : cuts: 0 fragments, 0 ids gone
```

## Complexity (`crap_ratchet.py --local --list`, limit 20)

`on_cloud` 2, `host_says` 8, `visible` 4, `Clone.check` 4, `copy_own` 7, `computer` 4, `at_session_start` 7.

## Confession

The first red run (old code) let `git ls-remote` reach `github.com/you/repo` and `example.invalid` with no login (`forge/tests/test_spend_share.py`, the first form of the cloud table). That is against the non-goal "no live call of a host". Only the made-up address was sent. The second red run used a dead proxy.

## similar

- `grep -rnE 'CLOUD_HOSTS|CLAUDE_CODE_REMOTE|cloud_text' forge/tools forge/hooks forge/board` -> `dispatch.py` `on_cloud`, `budget.py` `cloud`, `session_start.py`, `cloud_start.sh`. All three Python callers reuse `cloud_text`. The try wrapper differs: section 8 puts `on_cloud` in `spend_share.py`; the others are in modules it should not import.
- `gh` call and visibility: grep for `"gh"` argv and `visibility` in forge/tools, forge/hooks -> only the new code (control: the same greps find it).
- `copy_own`, `computer`: no reader outside `spend_share.py` and its test.

## friction

not measured: the close on a cloud host now takes `add_repo` plus the command; no live cloud session.

## Needed from integration

`forge/docs/session.md`, the sentence on the token counts (line 19): now false on a cloud host. Exact text:

"If you have [named a repository for your token counts](spend-devices.md), the start in your main checkout also says when they were never sent or were last sent over a day ago; a cloud session says nothing and sends at its close."

## Deviations, snags, reading

- Deviations: none in behaviour.
- snag: the public refusal's words are false on a cloud host -> a person reads that a login was not needed -> a cloud form of `PUBLIC` ("gh says it is not private"), a section 8 sentence first.
- carry: L-739ZSB -> none (dispatch: none).
- New config keys: none.
- Read beyond given: `session_start.py`, `child.py` callers, `dispatch.py` and `budget.py` (the cloud test), `session-handoff` SKILL (owned).
- axis 1: covered.
- Nothing of mine is left running.
