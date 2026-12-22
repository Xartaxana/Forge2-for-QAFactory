# Brief: the launched road leaves the factory (the Lead, 22.12.2026)

The owner's word W-699IMT, decision D-89IMT (read both in forge/owner-words.yaml). Measured: `measure/runs/phase4/free-path/two-roads/result.md`.

## Intent

One road for every harness: the agent in the chat runs `factory free next`, gives each brief to a subagent with a fresh context, passes replies and answers back. Code prints the brief, checks the stage at its gate, keeps the record. Code starts no harness process anywhere. Less code is the aim: what served only the launched road goes, with its tests, data, texts; nothing is kept "for later" (git history has it).

## What a person must see after it

- Setup gets shorter: pick the profile, place the command. No launch question, no test launch, no probe that starts anything.
- The same free request, the same gates, checkers, questions, record, answer, as on the led road of 1.0.0. The led road's behaviour does not change; a difference is named and argued.
- The price and time page still works for new requests and still shows requests recorded by 1.0.0.

## Edges the draft must rule, each with the invariant it protects

1. A project of 1.0.0 upgraded to the new package: a grant file, a probe receipt with a launch, a request that was led by the runner (waiting, running with a dead runner, dead end), a runner still alive during the upgrade. Such a request goes on by `free next` from its record or is refused with one plain way out; nothing recorded is lost.
2. The idle story flow stays (D-88IMT item 3): what it shares with the launch code (`data/launches.yaml`, `rows/launches.go`, `exit_check`, `record`, `assignments`) stays compiling and tested; name what is left unreachable, do not delete it silently.
3. `local/caller.go` and the launch variables (`FACTORY_*`): which still have a writer.
4. Verbs that change or vanish: `free run`, `free wait`, `free resume`, `free start`, `host_adapter probe|grant|register|list`. An agent or a person who calls a vanished verb gets one line naming what to do now.
5. A choice of profile must survive without the test launch: what `probe` becomes (a plain choice), where it is kept, what reads it (session id, transcript, command form). Can the choice step go too, the profile being found by the harness's own session variable? Measure in the code who needs the chosen profile and rule it; the less setup the better.
6. "Unattended" handling: which part served only the runner.
7. A harness with no subagents or `subagents: unknown`: the owner's rule W-698IMT, the factory limits nothing that works in the harness. A scout (t-10815IMT) lists such limits; its result goes in after this draft and is not yours. Do not add new ones.
8. Texts: START.md, briefs, craft pages, command texts, RULES.md, `forge/BOOT.md` and `forge/FACTORY.md` (provisions 1 and 9 change by the decision), release notes of the next version.
9. Readers outside `factory/`: `measure/tools/arm.py` (`launch_grant`, the two cards of U3), `forge/mechanisms.json`, `forge/universality-names.json`, CI jobs.

## Form

Nodes sized for a Sonnet builder, disjoint files, an order; per node: files and symbols, what goes, what stays, tests that go and tests that prove the led road unchanged, red-before where behaviour changes, an estimate of lines removed and added. Say which node may break the build alone and must land with another. Forks come back as questions with a recommendation.
