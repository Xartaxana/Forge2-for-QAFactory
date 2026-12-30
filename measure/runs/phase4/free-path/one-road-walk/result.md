# Version 1.1.0 walked in two harnesses, set up by the chat's agent (23.12.2026)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

- Package: branch head 8bccb31e, digest `4c132ee4...`. Project and request: those of `../release-walk/result.md` (a small Python library, 5 rules, three seeded defects the agents were not told of), one fresh copy per harness.
- The person's first message, the same in both: install the factory from this folder, set it up, the digest I trust is this one, tell me how I call it. Then in a new chat the request by the factory's command, and one-line answers.
- Claude Code 2.1.322 on claude-sonnet-5-6, print mode; Codex CLI (desktop build 26.1215) with the person's own settings, `codex exec`, workspace-write sandbox. In both nobody could press "allow".

| | Claude Code | Codex |
|---|---|---|
| installed and set up by the agent | yes; the command file was put by hand | yes, all of it |
| time of the setup | 66 s | 966 s |
| stages by separate subagents | all | all |
| seeded defects found | 3 of 3 | 3 of 3 |
| false defects | 0 | 0 |
| verdict | do not release | do not release |
| tests added, tests run, red ones | 19, 21, 4 | 6, 8, 3 |
| turns of the person after the request | 3 | 2 |
| wall time of the request with onboarding, the agent's turns only | about 850 s | 2093 s |
| list price of the request's session | private | not measured: no reader of its transcript |

- Red tests were run again by the Lead in both projects: the same failures, all of the three seeded defects.
- The computer was loaded by another program all the while, so the times are upper bounds.

## Stumbles

| Where | What | Outcome |
|---|---|---|
| Codex, setup | its sandbox could not read the release copy in the system's temporary folder; the agent looked for another copy, found one and checked its digest | a line in the release notes: unpack where the harness may read |
| Codex, every request | the factory's git call dropped `GIT_CONFIG_*`, by which Codex tells git the project is safe: no baseline, so no list of changed files | fixed (cda5087f), a test proves it both ways |
| Claude Code, setup | writing the command file asks for the person's permission | the harness's own rule; a line in the release notes |
| both | a question showed the person the factory's command, and under each option a price line that said the same | fixed (cda5087f) |
| both | permission to write tests asked at onboarding in other words and again in the request | stays: the owner's rule is her own answer per place and branch (W-648LOQ); once given it holds for later requests |
| both | the page shows 0 stages, `spend: unknown`: their writer left with the runner | node t-10829IMT |
| Claude Code | no price: no rate for the model | rate rows added (cda5087f) |
| Codex | one knowledge row not written: it named an area the project does not have | the refusal is named to the person; nothing lost |

## Second walk, on the merged code (23.12.2026, 03:07 to 04:00)

- Package: d2464034 (the code of PR 141), digest `8f458ecc...`; fresh clones of the same project. The request now asks for two things "both matter equally": basket pricing and the README instructions. Same harnesses and models.

| | Claude Code | Codex |
|---|---|---|
| set up by the agent | yes; the command file was put by hand (print mode cannot press "allow") | yes, no stumble |
| two main targets in one plan | taken, not sent back | taken, not sent back |
| subagents for the checkers | 2 for 5 pages | 2 for 6 pages |
| seeded defects found | 3 of 3 | 3 of 3 |
| false defects | 0 | 0 |
| verdict | do not release | do not release |
| tests added, tests run | 20, 22 | 7, 9 |
| red ones, all of the seeded defects | 3 tests | 6 subtests in 4 tests |
| turns of the person after the request | 3 | 2 |
| wall time of the request with onboarding, the agent's turns only | about 1560 s | about 2460 s |
| list price of the request's session | 0.79 times the first walk | not measured |

- The red tests were run again by the Lead in both projects.
- Price by stage in Claude Code (the factory's own page): the check is the largest stage, 2.6 times the work stage; the sum of the stages agrees with the harness's figure (the page was built before the last turn).
- The first walk's stumbles are gone: a question shows only the question and the words to answer with, the page shows every stage and its price, Codex has its git baseline, the person's words go through `.light-factory/reply.md`.
- One walk of each kind: the lower price is one measurement, not a proven saving.

| Where | What | Outcome |
|---|---|---|
| Codex, both walks | a knowledge row named an area the project does not have; the store refused it and the fact was lost | the brief now says: only a name the project knowledge already has, or `project` |
| Claude Code | the onboarding answer allowed changes under `tests/`, then the same file was asked about twice (keep the change, allow the place) | the owner's rule (W-648LOQ), a question for her |
| both | `request.md` and `reply.md` were visible to the project's git | fixed: the installer's `.gitignore` names them |

Not walked: these last two fixes; tests hold them.

## Third walk, before publishing 1.1.0 (23.12.2026)

The same project and request; what is new in it is the permission to write tests, asked while the project is got to know (W-711IMT). Claude Code on package rc3, Codex on package rc5 (25b2ef81, digest `e912d6c8...`). The published build is later: it adds three limits on that question and its wording (06864233, f968dced). Those were not walked live; tests hold them.

| | Claude Code | Codex |
|---|---|---|
| permission for `tests/**` asked | once, at onboarding | once, at onboarding |
| asked again in the request, on another branch | no | no |
| `tests/` in the list of changed files | no | no |
| seeded defects found | 3 of 3 | 3 of 3 |
| verdict | do not release | do not release |
| tests added, tests run, red | 23, 25, 6 | 13, 15, 5 tests (6 with subtests) |
| debts at the end | 0 | 0 |
| price of the request | private | not measured |
| time of the request | not kept | 1831 s |

- The Lead ran the red tests again in the Codex project: 15 run, the same 6 failures, all from the seeded defects.
- Codex in walk 13 put four numbered questions into the file of the permission question, so one word would have lost four answers. The factory now refuses such a file; in the Codex walk above the two came apart.
- Codex also reported two README remarks (test discovery from another folder, Python's safe-path mode). They are remarks on the instructions, not counted as defects found.
