# Probe: two testers' factory folders merged by git (26.12.2026)

For the plan `forge/specs/20261226-team-factory-plan.md`, phase 0. Question: which stores of the factory collide today when two testers work on one project and their factory folders meet in git. No model is called; the factory's own commands write the stores. Package of the main checkout at commit e861ff79, digest of its release copy 68fe054051081746a94a9c9ba1389cbb3774dde76f9440a267c6e93d6aea0df3.

## Commands

```
python -B forge/tools/factory_build.py package <scratch>/pkg
bash measure/runs/20261226-team-merge-probe/probe.sh <scratch>
```

Each tester, in a clone of one project that tracks `.light-factory/`: installs the package, starts one request (`free start --onboard`), adds two facts and one key value to project knowledge, records one factory finding, sets one ceiling. Then both commit every file git does not ignore, and B is merged into A.

## Result

| what | number |
|---|---|
| stores both testers wrote in one file | 3: `knowledge.yaml`, `requests/journal.jsonl`, `ceilings.jsonl` |
| of them in conflict at the merge | 3 of 3 |
| knowledge numbers | KN-1, KN-2, KN-3 on both sides, with different texts |
| local ticket numbers | LOCAL-1 on both sides, for two different requests |
| request ids | different (random) |
| collect file names | different only by the second of the clock: `...27Z-1.json` and `...29Z-1.json` |
| files one tester commits for one started request | 42, 3826 lines; the request folder holds 38 files, 33 of them copies of craft pages |
| the ceiling one tester set | recorded as "the person's word for this project": 90 by A, 70 by B |
| onboarding | each tester starts its own: the mark lives in the knowledge file, which has not travelled yet |

Not measured: the story stores (they are not in this package), a merge after a finished onboarding, three or more testers, a `union` merge driver.

## Output, verbatim

```
== tester A
When the ticket line names a request <id>: if it continues an open task or one the person named, run factory journal ref
ok KN-1
ok KN-2
stored as entry KN-3: no factory tool reads commands
steps handed out: at most 90 (the person's word for this project)
== tester B
When the ticket line names a request <id>: if it continues an open task or one the person named, run factory journal ref
ok KN-1
ok KN-2
stored as entry KN-3: no factory tool reads commands
steps handed out: at most 70 (the person's word for this project)
A: committed 42 files,  42 files changed, 3826 insertions(+)
B: committed 42 files,  42 files changed, 3826 insertions(+)
== files of one request folder: 38, of them craft page copies: 33
== merge of B into A
conflicts: 3
conflicted: .light-factory/ceilings.jsonl
conflicted: .light-factory/knowledge.yaml
conflicted: .light-factory/requests/journal.jsonl
== numbers on each side
A knowledge: KN-1 KN-2 KN-3 
A tickets and requests: LOCAL-1 r-accbc3db 
A collect: 20261226T220727Z-1.json 
B knowledge: KN-1 KN-2 KN-3 
B tickets and requests: LOCAL-1 r-a08dc19b 
B collect: 20261226T220729Z-1.json
```

## Second probe: two claims of one stand at the same moment

Question: with no server, can a claim (who holds the team's stand) be made so that of two testers claiming at once exactly one wins? Command: `bash measure/runs/20261226-team-merge-probe/race.sh <scratch>`. Both testers commit a claim file before either sends it; both push to one shared git place.

Result: the first push lands, the second is refused by git, the shared place holds the first claim. Output, verbatim:

```
A push exit: 0
B push exit: 1
holder on the shared place: {"stand":"stage","holder":"A","epoch":1}
```

Not measured: a refresh of the claim over time, a holder that disappears, a slow or unreachable shared place.

## Third probe: the shared part on a branch of its own in the project's repository

Question: can the shared part of two testers live in the project's own repository without entering the product's branches, and do two testers who each append only to a file of their own ever conflict? Command: `bash measure/runs/20261226-team-merge-probe/shared-branch.sh <scratch>`. The shared folder is a second working copy of the same remote on the branch `factory-shared`, placed inside the factory folder and hidden from the product's git by the factory folder's ignore file.

Output, verbatim:

```
A first push of the shared branch, exit: 0
B takes the shared branch, exit: 0
A second push, exit: 0
B push before taking A's, exit: 1
B takes A's and merges, exit: 0
conflicted files at B: 0
B push after the merge, exit: 0
records A sees: 3 (expected 3)
product status lines at A: 0 (expected 0)
product status lines at B: 1
files of the shared branch in the product's main: 0
branches on the project's remote: factory-shared main
```

Reading: two writers at once, each in the own file, merge with 0 conflicted files; the late pusher is refused once, takes and pushes again; the product's working tree stays clean (the one line at B is the shared folder listed as ignored, the command there asks for ignored paths too); the product's main holds no file of the shared part.

Not measured: a remote that forbids new branches or protects them, a real host's permissions, three or more testers, a shared folder that grows large.

## Fourth probe: a stand claim on a ref of its own, sent on a condition

Question (the critic's findings F4 (a), (b), review forge/specs/reviews/20261226-team-factory-plan-design.md): a claim sent through the common exchange step leaves the loser with a merge conflict, and any unrelated record refuses it. Does a claim kept apart, one ref per stand holding one parentless commit and sent with "replace only if it is still what I saw" (`git push --force-with-lease=<ref>:<seen>`), behave? Command: `bash measure/runs/20261226-team-merge-probe/claim-ref.sh <scratch>`.

Output, verbatim:

```
1. two claims at once, both saw no claim
  A sends: 0
  B sends: 1
  B looks again, no merge: {"stand":"stage","holder":"A","number":1}
  conflicted files at B: 0
2. an unrelated shared record does not refuse a claim on another stand
  A sends a knowledge row: 0
  B claims another stand right after: 0
3. a life signal replaces the claim and adds no history
  A sends the signal, having seen its own claim: 0
  commits reachable from the claim on the remote: 1
4. a takeover that rests on a stale look is refused
  B sends, having seen A's first claim only: 1
  the claim on the remote: {"stand":"stage","holder":"A","number":2}
5. release
  A removes its claim: 0
  claims left on the remote: refs/factory/claims/stage2
```

Not measured: a real host (whether it accepts refs outside branches and tags, and a conditional replace on them); a holder that disappears; clocks of two machines.
