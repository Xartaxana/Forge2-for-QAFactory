# Version 1.1.0 walked in two harnesses, set up by the chat's agent (23.12.2026)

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
| list price of the request's session | 3.57 USD | not measured: no reader of its transcript |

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

Not walked: the fixes above on a fresh package.
