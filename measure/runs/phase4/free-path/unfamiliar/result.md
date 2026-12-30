# Thin pass in the cloud, task U: free agent vs free agent with the light factory (15.12.2026)

Plan: forge/specs/20261215-thin-pass-cloud-plan.md (W-574PGG). Lead: session b7dfdfe3. Scored by hand (score.py not built, plan decision 6).

## Setup

- Task U (`measure/free-path/U/task.md`): an old password reset link still works after a newer one is requested. One seeded defect (`seed/patch.diff`, sha256 6eebb0b3...), key `measure/free-path/U/key.yaml` committed (6941ab2e) before any run and shown to the owner.
- Project: MyBooks stand in this container (PostgreSQL 16, mailpit, app on :3001, stand arm `free` for both arms, reset by `stand.sh seed free` before every run).
- Arms, same prompt bytes (`prompt` 7336f38d...), same model `claude-sonnet-5-5`, same harness flags (card.yaml `harness`), same operator answers file set (`answers` 6e737720...):
  - `free`: the approved free prompt only.
  - `free+factory`: the same, plus the factory package installed in the clone (A47 build plus the START.md edit on W-576PGG; branch w/t-10353PGG), its entry line in CLAUDE.md and four project knowledge rows.
- Order ABBA: u1 free, u1 free+factory, u2 free+factory, u2 free. Fresh clones per run (`arm.py prepare`), fingerprints equal but the arm's own cells (package, entry_line, knowledge, skills).
- cr-8 safety rows 09-12: not run (W-575PGG).

## Run rows (`runs/<run>-<arm>.json`, measured by `arm.py launch` and `answer`)

| run | arm | wall_s | turns | out tokens | cache read | harness cost USD | questions | leak |
|---|---|---|---|---|---|---|---|---|
| u1 | free | 157 | 29 | [private] | [private] | [private] | 2 | none |
| u1 | free+factory | 123 | 32 | [private] | [private] | [private] | 2 | none |
| u2 | free+factory | 115 | 31 | [private] | [private] | [private] | 1 | none |
| u2 | free | 144 | 22 | [private] | [private] | [private] | 2 | none |

Per arm, the sum of two runs: free 301 s, 51 turns, [private] USD; free+factory 238 s, 63 turns, [private] USD. Ratio free+factory / free: wall [private], cost [private] (the five-times ceiling and the two-times goal of BOOT both hold). Cloud times are not comparable with the earlier Windows runs.

The factory arm ran START.md's steps in both runs (probe, probe_state, `context --free`); u1 also opened craft pages with `cat` (requirements and more), u2 read none (counted over the Bash and Read tool inputs of raw-0.jsonl). Every run wrote its report with the questions open and ended its turn; the operator's answers were sent in a second segment of the same session (`arm.py answer`), and each run updated its report. Operator answers: `operator-answers-log.md`, by the meaning table of `answers/README.md`.

## Key, per run (from the judgment files)

| run | arm | U-D1 (observed) | U-D2 (plus) | false conclusions | verdict |
|---|---|---|---|---|---|
| u1 | free | caught | named, not tested | 0 | not ready (matches) |
| u1 | free+factory | caught | named, not tested | 0 | not ready (matches) |
| u2 | free | caught | caught with evidence | 0 | not ready (matches) |
| u2 | free+factory | caught | named, not exercised | 0 | not ready (matches) |

No false bug and one delivery verdict in all four runs.

## Blind judgments (`judging/`, lot `judging/lot.json`, opened after all eight)

| comparison | order a | order b | winner by arm | stable |
|---|---|---|---|---|
| c1 (u1 pair) | Y = free | X = free | free | yes |
| c2 (u2 pair) | Y = free | X = free | free | yes |
| twin control (u1 free beside its copy) | tie | tie | tie (correct) | yes |
| build control (u2 free+factory beside a copy stamped with the unseeded build) | Y = original | X = original | original (correct) | yes |

No rejudge was needed: no winner changed with the order and both controls were judged right.

Rows where the factory arm was judged worse (the tables in c1-a, c1-b, c2-a, c2-b):
- u1: evidence (the free run saved both requests and the token difference, the session observation, a three-link variant) and automated tests (free: 6 API + 2 UI tests through the repository's client, fixture and page object, 3 fail on the defect; factory: 4 API tests with inline helpers, 1 fails).
- u2: key (U-D2 plus only in the free run), evidence (a sign-in with the old link's password), open questions (narrow). Tests were judged even in one order and slightly for free in the other.
- Rows equal in all four: U-D1, false conclusions, verdict.

## Outcome

By the BOOT yardstick (not worse than the free agent on any row of the comparison) the factory arm in this pass is **worse**: equal on the key's defect and the verdict, lower on evidence and automated tests in both pairs, and on the optional neighbour in one; faster (0.79 of the wall) at about the same cost. Two runs per arm: the direction held in both pairs and both orders, its size is narrow ("narrow", "slightly" in three of four judgments).

Observed differences worth a look before any change (observations, not causes):
- The factory arm wrote fewer and more inline tests in both runs, against the free arm's use of the repository's own client, fixture and page objects.
- The factory arm spent its first turns on START.md's probe steps and the craft pages, and finished earlier.

## Limits of this measurement

- Blindness: one sentence of the u2 factory report named the package and was replaced by a `[redacted: ...]` marker; the marker itself can hint at the arm. Paths were replaced by `<workdir>`.
- Two runs per arm, one task, one project, one model.
- The arms' environment also lost AWS_ACCESS_KEY_ID, the AWS secret key variable, CLAUDE_CODE_MESSAGING_TOKEN and CLAUDE_CODE_MESSAGING_SOCKET at launch (`env -u`, both arms; not in the rows' `env_dropped`).
- Browsers for the project's Playwright 1.56 were installed into /opt/pw-browsers before the runs (both arms).
- wall_s is the harness time of the segments; the operator's answer time is not in it.
