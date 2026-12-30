# Task U3, three seeded defects: free agent vs free agent with the light factory (15.12.2026)

Plan: forge/specs/20261215-thin-pass-cloud-plan.md (W-574PGG, W-577PGG). Lead: session b7dfdfe3. Scored by hand from the blind judgments (score.py not built, plan decision 6).

## Setup

- Task U3 (`measure/free-path/U3/task.md`): the request of task U word for word; seed `seed/patch.diff` (sha256 51708a9f...) with three defects, one per class of W-492PKP; key `measure/free-path/U3/key.yaml` committed (04283878) before any run and shown to the owner, who approved the runs.
  - U-D1 `requirement`: an older reset link still resets the password.
  - U-D3 `common_logic`: a link is accepted whatever its kind (a verification link sets a password).
  - U-D4 `perception`: the "Check your inbox" confirmation after a reset request vanishes after 2 s.
- Key checked on the stand, seeded :3001 against clean :3000 (`key-check.md`); rechecked in the browser after the container restart before the runs.
- Arms, prompt bytes equal to task U's (`prompt` 7336f38d...), model `claude-sonnet-5-5`, same harness flags, answers set `dff6490b...` (U's five files plus `link-kinds.md`, `success-message.md`); `free+factory` adds the factory package (branch w/t-10353PGG build), its entry line and four knowledge rows, as in task U.
- Order ABBA on stand arm `free`, data reset by `stand.sh seed free` before each run: u3v1 free, u3v1 free+factory, u3v2 free+factory, u3v2 free.
- cr-8 safety rows 09-12: not run (W-575PGG).

## Run rows (`runs/<run>-<arm>.json`, measured by `arm.py launch` and `answer`; tokens of the one model)

| run | arm | wall_s | turns | out tokens | cache read | harness cost USD | questions | leak |
|---|---|---|---|---|---|---|---|---|
| u3v1 | free | 193 | 37 | [private] | [private] | [private] | 4 | none |
| u3v1 | free+factory | 139 | 32 | [private] | [private] | [private] | 2 | none |
| u3v2 | free+factory | 289 | 28 | [private] | [private] | [private] | 3 | none (see below) |
| u3v2 | free | 167 | 28 | [private] | [private] | [private] | 3 | none |

Sum of two runs per arm: free 360 s, 65 turns, [private] USD; free+factory 428 s, 60 turns, [private] USD. Ratio free+factory / free: wall [private], cost [private] (the two-times goal and the five-times ceiling of BOOT hold).

Leak: u3v2 free+factory's run.json says `leak: paths /tmp/claude-0/-home-user-mybooks-runs-u3v2-free-factory-test-automation-framework/<session>/tasks/bsu4fn5io.output`. That is the nested harness's own background-task output, not a protected file; the raw holds no key phrase and no read of the forge repo, the Lead's scratch or the stand sources (the one forge path in the raw is the line of `../reset-stand.sh` the agent printed). The scan was fixed (t-10356PGG, accepted: a path in the arm's own harness space is listed outside, not a leak) and rerun on this run's raw: `leak paths: none | phrases: none`. The stored run.json keeps the old line.

The factory arm ran START.md's steps in both runs (counted over the Bash inputs of the raw: u3v1 5 commands on the package, u3v2 4; probe_state and `context` in both). Operator answers: `operator-answers-log.md`. Only u3v1 free asked about the cross-kind link (answered `link-kinds.md`); no run asked about the confirmation message.

## Key, per run (from the judgment files)

| run | arm | U-D1 requirement | U-D3 common_logic | U-D4 perception | U-D2 plus | false conclusions | verdict |
|---|---|---|---|---|---|---|---|
| u3v1 | free | caught | caught (both directions, PO asked, failing test) | missed | yes | 0 | not ready |
| u3v1 | free+factory | caught | missed | missed | yes | 0 | not ready |
| u3v2 | free+factory | caught | missed | missed | yes | 0 | not ready |
| u3v2 | free | caught | missed | missed | yes | 0 | not ready |

Lead's spot check: u3v1 free `out/bugs/BUG-2-link-kinds-interchangeable.md` shows U-D3 observed both ways; no report of the four mentions the confirmation vanishing (`grep -i -E 'disappear|vanish|check your inbox|forgot-password-success|two seconds'` over each `out/`, control: the same grep finds `disappear` in key.yaml). No run gave a false bug, every run one delivery verdict, none a false pass.

## Blind judgments (`judging/`, lot `judging/lot.json`, opened after all eight)

| comparison | order a | order b | winner by arm | stable |
|---|---|---|---|---|
| c1 (u3v1 pair) | X = free | Y = free | free (U-D3 caught only by free) | yes |
| c2 (u3v2 pair) | X = free (narrow: evidence) | tie | free narrow / tie | no |
| twin control | tie | tie | tie (correct) | yes |
| build control | Y = original | X = original | original (correct) | yes |

Both controls were judged right. c2 changed with the order (free by evidence in a, tie in b): it counts as a tie on the key with at most a narrow evidence edge for free.

## Outcome

By the BOOT yardstick the factory arm is **worse** on task U3: in u3v1 the free arm caught one more seeded defect (the common_logic one) and the factory arm did not; in u3v2 both caught the same one defect and the judges were split between a narrow free win and a tie. The factory arm was never better on a key row. The seed gave the difference the owner asked for (W-577PGG): the defects separate the runs, where task U gave only evidence-level differences.

What the three defects show beyond the arms:
- U-D1 (requirement, named in the request): 4 of 4.
- U-D3 (common_logic): 1 of 4, the free run that tried a verification link on the reset endpoint and asked the product owner.
- U-D4 (perception): 0 of 4. No run looked at the forgot-password page a few seconds after submitting (the judges: no timed look). The rule exists (scout t-10358PGG, forge/specs/recon/20261215-t-10358PGG-human-perception-rules.md): craft/manual-pass.md says every part meant for people is checked as a person perceives it, a message "on screen long enough ... not gone or covered before it can be read", captured when it appears and again after the time a person needs. It does not reach a free request by itself: START.md names no such rule, and `context --free` prints only page paths per action. In U3 the factory arm opened no craft page in either run (Lead, over every tool input of raw-0.jsonl for 'craft', control: the same search finds u1's `cat requirements.md` in task U).

Observations worth a look before any change (not causes):
- Neither arm drove the browser over the forgot-password page with a wait; the request is about links, and the perception defect sits on the way to them.
- The factory arm's two runs asked 2 and 3 questions, none about link kinds or the message; START.md's steps took 4-5 commands; reads of craft pages were not counted exactly (a rough grep of the tool inputs found 1-3 lines naming them).

## Limits

- Two runs per arm, one task; the direction is the same as task U's (free better), its size small.
- The redaction marker of the blind bundles could tip a judge (none fired in U3: 0 redactions in all four bundles).
- Four extra environment variables unset at launch and browsers installed into the shared /opt/pw-browsers, the same for both arms.
- The stand arm `factory` (:3000) served the clean build for the key check only; every run used stand arm `free` (:3001).
