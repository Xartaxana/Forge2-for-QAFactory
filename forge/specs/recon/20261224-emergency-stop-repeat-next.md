# Probe: repeated `factory free next` while a stage is out (spec F4, L-589NRG)

card: t-10957XKW. Measured 24.12.2026 on commit c6b645a (branch w/t-10957XKW, cut from main), Go 1.27.5, linux.

## Road

A temporary test `factory/tools/free/zz_probe_test.go` (deleted after the run, never committed; full text at the end) using the package's helpers
`host`, `setup`, `say`, `reply` and the stub subagent `testdata/stub/happy.json`. It leads a request (mode `live`) until `next` has just handed stage X,
copies the project folder (`os.CopyFS`, to the scratch folder), and calls `free next` on the copy only, writing nothing between calls.
The onboarding request is started by `free start --onboard`; its world is not a git repository, hence the "cannot be shown which files" debt there.
The road is `free.Run`, not the built program: `cmd/factory` is not exercised, so the column `exit` is `nil` or `error` (the returned error), not a process code.

Commands (the test file copied into `factory/tools/free/` first):

```
cd factory
PROBE_OUT=<scratch>/run2 go test -count=1 -run '^TestZZProbe$' ./tools/free
```

Output: `<scratch>/run2/result.md`, pasted below (long text fields cut to 80 characters with `...`; `(state )` written out as `running, no state row`).
"Call 1" is the first `free next` AFTER the call that handed the stage. After each call every file under `.light-factory/` was also compared by sha256.
Stages: `plan`, `execute`, `checker` (checker 1, page 1, no reply given), `checker-replied` (extra: the same with the reply recorded and no check file),
`final`, `onboard`.

## stage: plan

| call | exit | rows appended (kinds) | brief files new | first print line |
|---|---|---|---|---|
| 1 | nil | stage_start | 2-free_plan.md | This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person. |
| 2 | nil | gate_return, stage_start | 3-free_plan.md | This step goes on from work of the stage "planning" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself. |
| 3 | nil | gate, dead_end | none | state: dead_end |
| 4 | error | none | none |  |
| 5 | error | none | none |  |

```
rows before call 1: 2; last row:
    {"at":"2026-12-24T21:34:28.547256104Z","attempt":1,"brief":"briefs/1-free_plan.md","group":0,"kind":"stage_start","page":1,"stage":"free_plan"}
call 1:
    {"at":"2026-12-24T21:34:28.552455624Z","attempt":2,"brief":"briefs/2-free_plan.md","cut":true,"group":0,"kind":"stage_start","page":1,"stage":"free_plan"}
    print1: This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person.
    print2: This step goes on from work of the stage "planning" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    files changed under .light-factory: free/r-041076e0/briefs/2-free_plan.md, free/r-041076e0/stages.jsonl
call 2:
    {"at":"2026-12-24T21:34:28.555630148Z","group":0,"kind":"gate_return","problems":["`.light-factory/free/r-041076e0/plan.json` is missing"],"stage":"free_plan"}
    {"at":"2026-12-24T21:34:28.558659128Z","attempt":3,"brief":"briefs/3-free_plan.md","group":0,"kind":"stage_start","page":1,"returned":true,"stage":"free_plan"}
    print1: This step goes on from work of the stage "planning" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    print2: Brief: .light-factory/free/r-041076e0/briefs/3-free_plan.md
    files changed under .light-factory: collect/return/20261224T213428Z-1.json, free/r-041076e0/briefs/3-free_plan.md, free/r-041076e0/stages.jsonl
call 3:
    {"at":"2026-12-24T21:34:28.570029253Z","group":0,"kind":"gate","problems":["`.light-factory/free/r-041076e0/plan.json` is missing"],"stage":"free_plan"}
    {"at":"2026-12-24T21:34:28.57242131Z","kind":"dead_end","question":"The step \"planning\" stopped, so the request waits for your choice. Why: its plan...","stage":"free_plan","why":"its plan still failed the form check after one return: `.light-factory/free/r-04..."}
    print1: state: dead_end
    print2: The step "planning" stopped, so the request waits for your choice. Why: its plan still failed the form check after one return: `.light-factory/free/r-041076e0/plan.json` is missing.
    files changed under .light-factory: free/r-041076e0/stages.jsonl
call 4:
    returned error: free: the request waits for your choice at a dead end; answer it: factory free resume --task r-041076e0 --choice <retry|stop>
    print1: 
    files changed under .light-factory: 
call 5:
    returned error: free: the request waits for your choice at a dead end; answer it: factory free resume --task r-041076e0 --choice <retry|stop>
    print1: 
    files changed under .light-factory: 
```

ends: call 4 writes nothing (state dead_end)
briefs: 2 written, stage_start rows: 2

## stage: execute

| call | exit | rows appended (kinds) | brief files new | first print line |
|---|---|---|---|---|
| 1 | nil | stage_start | 3-free_execute.md | This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person. |
| 2 | nil | gate_return, stage_start | 4-free_execute.md | This step goes on from work of the stage "doing the work" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself. |
| 3 | nil | gate, debt, stage_start | 5-free_check.md | Give this brief file to a subagent with a fresh context; do not do this step yourself. |
| 4 | error | none | none |  |
| 5 | error | none | none |  |

```
rows before call 1: 5; last row:
    {"at":"2026-12-24T21:34:28.934644146Z","attempt":1,"brief":"briefs/2-free_execute.md","group":0,"kind":"stage_start","page":1,"stage":"free_execute"}
call 1:
    {"at":"2026-12-24T21:34:28.940842096Z","attempt":2,"brief":"briefs/3-free_execute.md","cut":true,"group":0,"kind":"stage_start","page":1,"stage":"free_execute"}
    print1: This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person.
    print2: This step goes on from work of the stage "doing the work" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    files changed under .light-factory: free/r-757bbb73/briefs/3-free_execute.md, free/r-757bbb73/stages.jsonl
call 2:
    {"at":"2026-12-24T21:34:28.945620752Z","group":0,"kind":"gate_return","problems":["`.light-factory/free/r-757bbb73/work.json` is missing"],"stage":"free_execute"}
    {"at":"2026-12-24T21:34:28.948112867Z","attempt":3,"brief":"briefs/4-free_execute.md","group":0,"kind":"stage_start","page":1,"returned":true,"stage":"free_execute"}
    print1: This step goes on from work of the stage "doing the work" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    print2: Brief: .light-factory/free/r-757bbb73/briefs/4-free_execute.md
    files changed under .light-factory: collect/return/20261224T213428Z-1.json, free/r-757bbb73/briefs/4-free_execute.md, free/r-757bbb73/stages.jsonl
call 3:
    {"at":"2026-12-24T21:34:28.961953101Z","group":0,"kind":"gate","problems":["`.light-factory/free/r-757bbb73/work.json` is missing"],"stage":"free_execute"}
    {"at":"2026-12-24T21:34:28.962513086Z","group":0,"kind":"debt","line":"doing the work: `.light-factory/free/r-757bbb73/work.json` is missing","problem":"`.light-factory/free/r-757bbb73/work.json` is missing","stage":"free_execute"}
    {"at":"2026-12-24T21:34:28.964792804Z","attempt":1,"brief":"briefs/5-free_check.md","group":1,"kind":"stage_start","page":1,"stage":"free_check"}
    print1: Give this brief file to a subagent with a fresh context; do not do this step yourself.
    print2: Brief: .light-factory/free/r-757bbb73/briefs/5-free_check.md
    files changed under .light-factory: free/r-757bbb73/briefs/5-free_check.md, free/r-757bbb73/stages.jsonl
call 4:
    returned error: free: checker 1 page 1 has no reply yet; give it: factory free said --task r-757bbb73 --checker 1 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-757bbb73 names its brief and what to do
    print1: 
    files changed under .light-factory: 
call 5:
    returned error: free: checker 1 page 1 has no reply yet; give it: factory free said --task r-757bbb73 --checker 1 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-757bbb73 names its brief and what to do
    print1: 
    files changed under .light-factory: 
```

ends: call 4 writes nothing (state running, no state row)
briefs: 3 written, stage_start rows: 3

## stage: checker

| call | exit | rows appended (kinds) | brief files new | first print line |
|---|---|---|---|---|
| 1 | error | none | none |  |
| 2 | error | none | none |  |
| 3 | error | none | none |  |
| 4 | error | none | none |  |
| 5 | error | none | none |  |

```
rows before call 1: 7; last row:
    {"at":"2026-12-24T21:34:29.344965553Z","attempt":1,"brief":"briefs/3-free_check.md","group":1,"kind":"stage_start","page":1,"stage":"free_check"}
call 1:
    returned error: free: checker 1 page 1 has no reply yet; give it: factory free said --task r-a211e441 --checker 1 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-a211e441 names its brief and what to do
    print1: 
    files changed under .light-factory: 
call 2:
    returned error: free: checker 1 page 1 has no reply yet; give it: factory free said --task r-a211e441 --checker 1 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-a211e441 names its brief and what to do
    print1: 
    files changed under .light-factory: 
call 3:
    returned error: free: checker 1 page 1 has no reply yet; give it: factory free said --task r-a211e441 --checker 1 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-a211e441 names its brief and what to do
    print1: 
    files changed under .light-factory: 
call 4:
    returned error: free: checker 1 page 1 has no reply yet; give it: factory free said --task r-a211e441 --checker 1 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-a211e441 names its brief and what to do
    print1: 
    files changed under .light-factory: 
call 5:
    returned error: free: checker 1 page 1 has no reply yet; give it: factory free said --task r-a211e441 --checker 1 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-a211e441 names its brief and what to do
    print1: 
    files changed under .light-factory: 
```

ends: call 1 writes nothing (state running, no state row)
briefs: 0 written, stage_start rows: 0

## stage: checker-replied

| call | exit | rows appended (kinds) | brief files new | first print line |
|---|---|---|---|---|
| 1 | nil | stage_start | 4-free_check.md | This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person. |
| 2 | nil | gate_return, stage_start | 5-free_check.md | This step goes on from work of the stage "checking" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself. |
| 3 | nil | gate, debt, stage_start | 6-free_check.md | Give this brief file to a subagent with a fresh context; do not do this step yourself. |
| 4 | error | none | none |  |
| 5 | error | none | none |  |

```
rows before call 1: 7; last row:
    {"at":"2026-12-24T21:34:29.741725257Z","attempt":1,"brief":"briefs/3-free_check.md","group":1,"kind":"stage_start","page":1,"stage":"free_check"}
call 1:
    {"at":"2026-12-24T21:34:29.751561888Z","attempt":2,"brief":"briefs/4-free_check.md","cut":true,"group":1,"kind":"stage_start","page":1,"stage":"free_check"}
    print1: This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person.
    print2: This step goes on from work of the stage "checking" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    files changed under .light-factory: free/r-16c3fbb0/briefs/4-free_check.md, free/r-16c3fbb0/stages.jsonl
call 2:
    {"at":"2026-12-24T21:34:29.756897507Z","group":1,"kind":"gate_return","problems":["`.light-factory/free/r-16c3fbb0/checks/1.md` is missing"],"stage":"free_check"}
    {"at":"2026-12-24T21:34:29.758707616Z","attempt":3,"brief":"briefs/5-free_check.md","group":1,"kind":"stage_start","page":1,"returned":true,"stage":"free_check"}
    print1: This step goes on from work of the stage "checking" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    print2: Brief: .light-factory/free/r-16c3fbb0/briefs/5-free_check.md
    files changed under .light-factory: collect/return/20261224T213429Z-1.json, free/r-16c3fbb0/briefs/5-free_check.md, free/r-16c3fbb0/stages.jsonl
call 3:
    {"at":"2026-12-24T21:34:29.774008094Z","group":1,"kind":"gate","problems":["`.light-factory/free/r-16c3fbb0/checks/1.md` is missing"],"stage":"free_check"}
    {"at":"2026-12-24T21:34:29.774437238Z","group":1,"kind":"debt","line":"checking: `.light-factory/free/r-16c3fbb0/checks/1.md` is missing","problem":"`.light-factory/free/r-16c3fbb0/checks/1.md` is missing","stage":"free_check"}
    {"at":"2026-12-24T21:34:29.776934582Z","attempt":1,"brief":"briefs/6-free_check.md","group":2,"kind":"stage_start","page":1,"stage":"free_check"}
    print1: Give this brief file to a subagent with a fresh context; do not do this step yourself.
    print2: Brief: .light-factory/free/r-16c3fbb0/briefs/6-free_check.md
    files changed under .light-factory: free/r-16c3fbb0/briefs/6-free_check.md, free/r-16c3fbb0/stages.jsonl
call 4:
    returned error: free: checker 2 page 1 has no reply yet; give it: factory free said --task r-16c3fbb0 --checker 2 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-16c3fbb0 names its brief and what to do
    print1: 
    files changed under .light-factory: 
call 5:
    returned error: free: checker 2 page 1 has no reply yet; give it: factory free said --task r-16c3fbb0 --checker 2 --page 1 --file .light-factory/reply.md (first write the checker's reply word for word to that file with your file-writing tool); if that checker is gone and gave no reply (its chat or its run was cut), factory free status --task r-16c3fbb0 names its brief and what to do
    print1: 
    files changed under .light-factory: 
```

ends: call 4 writes nothing (state running, no state row)
briefs: 3 written, stage_start rows: 3

## stage: final

| call | exit | rows appended (kinds) | brief files new | first print line |
|---|---|---|---|---|
| 1 | nil | stage_start | 6-free_final.md | This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person. |
| 2 | nil | gate_return, stage_start | 7-free_final.md | This step goes on from work of the stage "the final answer" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself. |
| 3 | nil | gate, debt, save_note, knowledge_written, saved, done | none | state: done |
| 4 | error | none | none |  |
| 5 | error | none | none |  |

```
rows before call 1: 11; last row:
    {"at":"2026-12-24T21:34:30.217051119Z","attempt":1,"brief":"briefs/5-free_final.md","group":0,"kind":"stage_start","page":1,"stage":"free_final"}
call 1:
    {"at":"2026-12-24T21:34:30.224297642Z","attempt":2,"brief":"briefs/6-free_final.md","cut":true,"group":0,"kind":"stage_start","page":1,"stage":"free_final"}
    print1: This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person.
    print2: This step goes on from work of the stage "the final answer" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    files changed under .light-factory: free/r-9fda97f7/briefs/6-free_final.md, free/r-9fda97f7/stages.jsonl
call 2:
    {"at":"2026-12-24T21:34:30.231306851Z","group":0,"kind":"gate_return","problems":["`.light-factory/free/r-9fda97f7/save.json` is missing"],"stage":"free_final"}
    {"at":"2026-12-24T21:34:30.235765118Z","attempt":3,"brief":"briefs/7-free_final.md","group":0,"kind":"stage_start","page":1,"returned":true,"stage":"free_final"}
    print1: This step goes on from work of the stage "the final answer" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    print2: Brief: .light-factory/free/r-9fda97f7/briefs/7-free_final.md
    files changed under .light-factory: collect/return/20261224T213430Z-1.json, free/r-9fda97f7/briefs/7-free_final.md, free/r-9fda97f7/stages.jsonl
call 3:
    {"at":"2026-12-24T21:34:30.251789922Z","group":0,"kind":"gate","problems":["`.light-factory/free/r-9fda97f7/save.json` is missing"],"stage":"free_final"}
    {"at":"2026-12-24T21:34:30.252562035Z","group":0,"kind":"debt","line":"the final answer: `.light-factory/free/r-9fda97f7/save.json` is missing","problem":"`.light-factory/free/r-9fda97f7/save.json` is missing","stage":"free_final"}
    {"at":"2026-12-24T21:34:30.253795142Z","kind":"save_note","reason":"save.json cannot be read after its gate, so nothing of it was saved: `.light-fac...","what":"save"}
    {"at":"2026-12-24T21:34:30.25739408Z","id":"KN-1","kind":"knowledge_written"}
    {"at":"2026-12-24T21:34:30.258090375Z","kind":"saved"}
    {"at":"2026-12-24T21:34:30.258693964Z","debts":1,"kind":"done"}
    print1: state: done
    print2: record: .light-factory/free/r-9fda97f7
    files changed under .light-factory: free/r-9fda97f7/stages.jsonl, knowledge.yaml
call 4:
    returned error: free: the request has ended (done); see factory free status --task r-9fda97f7; a new one: factory free start --request-file <file>
    print1: 
    files changed under .light-factory: 
call 5:
    returned error: free: the request has ended (done); see factory free status --task r-9fda97f7; a new one: factory free start --request-file <file>
    print1: 
    files changed under .light-factory: 
```

ends: call 4 writes nothing (state done)
briefs: 2 written, stage_start rows: 2

## stage: onboard

| call | exit | rows appended (kinds) | brief files new | first print line |
|---|---|---|---|---|
| 1 | nil | stage_start | 2-free_onboard.md | This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person. |
| 2 | nil | gate_return, stage_start | 3-free_onboard.md | This step goes on from work of the stage "getting to know the project" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself. |
| 3 | nil | debt, gate, debt, save_note, saved, done | none | state: done |
| 4 | error | none | none |  |
| 5 | error | none | none |  |

```
rows before call 1: 2; last row:
    {"at":"2026-12-24T21:34:30.290594395Z","attempt":1,"brief":"briefs/1-free_onboard.md","group":0,"kind":"stage_start","page":1,"stage":"free_onboard"}
call 1:
    {"at":"2026-12-24T21:34:30.296283931Z","attempt":2,"brief":"briefs/2-free_onboard.md","cut":true,"group":0,"kind":"stage_start","page":1,"stage":"free_onboard"}
    print1: This step left no record file, so it is handed out once more. The factory cannot see whether its worker still works. If it may (a subagent of yours that has not ended, or another chat), do not start a second one: let it finish and run the last line below, or ask the person.
    print2: This step goes on from work of the stage "getting to know the project" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    files changed under .light-factory: free/r-5d88c605/briefs/2-free_onboard.md, free/r-5d88c605/stages.jsonl
call 2:
    {"at":"2026-12-24T21:34:30.301119653Z","group":0,"kind":"gate_return","problems":["`.light-factory/free/r-5d88c605/onboard.json` is missing"],"stage":"free_onboard"}
    {"at":"2026-12-24T21:34:30.304109411Z","attempt":3,"brief":"briefs/3-free_onboard.md","group":0,"kind":"stage_start","page":1,"returned":true,"stage":"free_onboard"}
    print1: This step goes on from work of the stage "getting to know the project" that was done before. If you can still send a message to the subagent that did that stage last, send it this brief file: it reads only what stands at the file's end that it has not seen, and goes on. Otherwise give the file to a subagent with a fresh context; do not do this step yourself.
    print2: Brief: .light-factory/free/r-5d88c605/briefs/3-free_onboard.md
    files changed under .light-factory: collect/return/20261224T213430Z-1.json, free/r-5d88c605/briefs/3-free_onboard.md, free/r-5d88c605/stages.jsonl
call 3:
    {"at":"2026-12-24T21:34:30.308461868Z","group":0,"kind":"debt","line":"getting to know the project: It cannot be shown which files this request changed...","problem":"It cannot be shown which files this request changed, because there is no startin...","stage":"free_onboard"}
    {"at":"2026-12-24T21:34:30.309132061Z","group":0,"kind":"gate","problems":["`.light-factory/free/r-5d88c605/onboard.json` is missing"],"stage":"free_onboard"}
    {"at":"2026-12-24T21:34:30.309895195Z","group":0,"kind":"debt","line":"getting to know the project: `.light-factory/free/r-5d88c605/onboard.json` is mi...","problem":"`.light-factory/free/r-5d88c605/onboard.json` is missing","stage":"free_onboard"}
    {"at":"2026-12-24T21:34:30.311434136Z","kind":"save_note","reason":"onboard.json cannot be read after its gate, so nothing of it was saved: `.light-...","what":"onboard"}
    {"at":"2026-12-24T21:34:30.334932958Z","kind":"saved"}
    {"at":"2026-12-24T21:34:30.335526106Z","debts":2,"kind":"done"}
    print1: state: done
    print2: record: .light-factory/free/r-5d88c605
    files changed under .light-factory: free/r-5d88c605/stages.jsonl
call 4:
    returned error: free: the request has ended (done); see factory free status --task r-5d88c605; a new one: factory free start --request-file <file>
    print1: 
    files changed under .light-factory: 
call 5:
    returned error: free: the request has ended (done); see factory free status --task r-5d88c605; a new one: factory free start --request-file <file>
    print1: 
    files changed under .light-factory: 
```

ends: call 4 writes nothing (state done)
briefs: 2 written, stage_start rows: 2

## Against F4

(a) the calls are finite: some call writes no row and every later call (through call 5) writes none.

- plan: holds (from call 4: the dead end's refusal).
- execute: holds (from call 4: checker 1 has no reply).
- checker: holds (from call 1: refusal, no row, no file).
- checker-replied: holds (from call 4: checker 2 has no reply).
- final: holds (from call 4: the request is `done`).
- onboard: holds (from call 4: the request is `done`).

(b) every brief file a call writes comes with exactly one `stage_start` row (checked call by call in the tables).

- plan: holds. execute: holds. checker: holds (no brief written, so nothing to count). checker-replied: holds. final: holds. onboard: holds.

What the run contradicts in the spec's F4 text:

- "at the planning stage: the second call writes a return and hands a second brief, the third writes a dead end with the person's question, the
  fourth and fifth are refused and write nothing." Today it does not. Counting as F4 does (the first call is the one that hands the plan brief),
  the second call hands the SAME step once more (`stage_start` with `cut: true`, no `gate_return`), the third writes the return and a third brief,
  the fourth writes the gate and the dead end, the fifth is the first refused. At planning 3 briefs and 3 `stage_start` rows, not 2.
  The code is `next.go::handCut` (W-732IMT); the 1.1.0 output of 23.12.2026 shows no such hand-out.
- "At later stages ... a missing work record gives one return, then a debt" -- it gives one hand-out with `cut: true` first, then the one return,
  then the debt. Seen at execute, checker-replied and final (onboard the same, with its own record file). The rest of that sentence holds as run.
- "Either way the calls are finite, and every brief handed is a `stage_start` the steps ceiling counts" holds. So one silent stage now costs up to
  3 counted steps, not 2.

The spec's section 5 Limits (3), "A loop of calls that hands nothing out is finite (F4)", was not contradicted by any stage above.

Not probed: a record file that is present but fails its check; page 2 or later of a multi-page checker; after `resume --choice retry`; modes
`comparison` and `night`; a runner-led request; the built program.

## The temporary test (as run)

```go
// card: t-10957XKW (temporary probe, never committed)
package free

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"factory/tools/local"
	"factory/tools/testpkg"
)

func probeWork(t *testing.T, s local.Store, rec Record, out string) {
	rs := testpkg.Ok(readRows(s, rec))(t)
	row := rs[lastKind(rs, "stage_start")]
	brief := testpkg.Ok(os.ReadFile(filepath.Join(rec.Dir, str(row["brief"]))))(t)
	st := stubOf(t, s)
	cmd := exec.Command(os.Args[0])
	cmd.Dir, cmd.Stdin = s.Project, bytes.NewReader(brief)
	cmd.Env = append(append(os.Environ(), st.env...), "FREE_STUB="+st.script, fmt.Sprintf("FREE_ATTEMPT=%s/%d/%v", row["stage"], num(row, "group"), row["attempt"]), "FREE_STAGE="+str(row["stage"]))
	said := testpkg.Ok(cmd.Output())(t)
	var last struct{ Result string }
	lines := strings.Split(strings.TrimSpace(string(said)), "\n")
	_ = json.Unmarshal([]byte(lines[len(lines)-1]), &last)
	if m := saidDoor.FindStringSubmatch(out); m != nil {
		k := testpkg.Ok(strconv.Atoi(m[1]))(t)
		p := testpkg.Ok(strconv.Atoi(m[2]))(t)
		testpkg.Must(t, reply(t, s, rec, k, p, last.Result))
	}
}

func cut(v any) any {
	switch x := v.(type) {
	case string:
		if r := []rune(x); len(r) > 80 {
			return string(r[:80]) + "..."
		}
	case []any:
		for i := range x {
			x[i] = cut(x[i])
		}
	case map[string]any:
		for k := range x {
			x[k] = cut(x[k])
		}
	}
	return v
}

func tree(dir string) map[string]string {
	m := map[string]string{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(dir, p)
			m[filepath.ToSlash(rel)] = fmt.Sprintf("%x", sha256.Sum256(b))
		}
		return nil
	})
	return m
}

func probe(t *testing.T, label string, s local.Store, rec Record, b *strings.Builder) {
	dst := filepath.Join(os.Getenv("PROBE_OUT"), label)
	testpkg.Must(t, os.CopyFS(dst, os.DirFS(s.Project)))
	c := s
	c.Project, c.Work = dst, filepath.Join(dst, ".light-factory")
	crec := testpkg.Ok(lookup(c, rec.ID))(t)
	pre := testpkg.Ok(readRows(c, crec))(t)
	starts, briefs, quiet, limit := 0, 0, 0, 5
	var table, verb strings.Builder
	fmt.Fprintf(&verb, "rows before call 1: %d; last row:\n", len(pre))
	j, _ := json.Marshal(cut(map[string]any(pre[len(pre)-1])))
	fmt.Fprintf(&verb, "    %s\n", j)
	states := []string{}
	for n := 1; n <= limit; n++ {
		before, files := testpkg.Ok(readRows(c, crec))(t), tree(c.Work)
		out, err := say(t, c, "next", "--task", rec.ID)
		after := testpkg.Ok(readRows(c, crec))(t)
		now := tree(c.Work)
		kinds, newB, changed := []string{}, []string{}, []string{}
		fmt.Fprintf(&verb, "call %d:\n", n)
		for _, r := range after[len(before):] {
			kinds = append(kinds, kindOf(r))
			if kindOf(r) == "stage_start" {
				starts++
			}
			j, _ := json.Marshal(cut(map[string]any(r)))
			fmt.Fprintf(&verb, "    %s\n", j)
		}
		for p, h := range now {
			if files[p] != h {
				changed = append(changed, p)
				if files[p] == "" && strings.Contains(p, "/briefs/") {
					newB = append(newB, filepath.Base(p))
				}
			}
		}
		for p := range files {
			if now[p] == "" {
				changed = append(changed, "removed "+p)
			}
		}
		slices.Sort(changed)
		slices.Sort(newB)
		briefs += len(newB)
		exit := "nil"
		if err != nil {
			exit = "error"
			fmt.Fprintf(&verb, "    returned error: %s\n", err)
		}
		lines := strings.Split(out, "\n")
		first := lines[0]
		for i := 0; i < len(lines) && i < 2; i++ {
			fmt.Fprintf(&verb, "    print%d: %s\n", i+1, lines[i])
		}
		fmt.Fprintf(&verb, "    files changed under .light-factory: %s\n", strings.Join(changed, ", "))
		fmt.Fprintf(&table, "| %d | %s | %s | %s | %s |\n", n, exit, orNone(kinds), orNone(newB), strings.ReplaceAll(first, "|", "\\|"))
		if len(kinds) == 0 {
			if quiet == 0 {
				quiet = n
			}
		} else {
			quiet = 0
			if n == 5 {
				limit = 12
			}
		}
		states = append(states, lastState(after))
	}
	ends := "ends: not within 12 calls"
	if quiet > 0 {
		ends = fmt.Sprintf("ends: call %d writes nothing (state %s)", quiet, states[quiet-1])
	}
	fmt.Fprintf(b, "## stage: %s\n\n| call | exit | rows appended (kinds) | brief files new | first print line |\n|---|---|---|---|---|\n%s\n```\n%s```\n\n%s\nbriefs: %d written, stage_start rows: %d\n\n", label, table.String(), verb.String(), ends, briefs, starts)
}

func orNone(x []string) string {
	if len(x) == 0 {
		return "none"
	}
	return strings.Join(x, ", ")
}

func TestZZProbe(t *testing.T) {
	var b strings.Builder
	for _, c := range []struct{ label, stage string }{{"plan", "free_plan"}, {"execute", "free_execute"}, {"checker", "free_check"}, {"checker-replied", "free_check"}, {"final", "free_final"}} {
		s, _ := host(t, "happy")
		rec := setup(t, s, "live")
		for i := 0; ; i++ {
			out := testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
			rs := testpkg.Ok(readRows(s, rec))(t)
			if str(rs[lastKind(rs, "stage_start")]["stage"]) == c.stage {
				break
			}
			if i > 10 || !strings.Contains(out, "Brief: ") {
				t.Fatalf("%s not reached: %s", c.stage, out)
			}
			probeWork(t, s, rec, out)
		}
		if c.label == "checker-replied" {
			testpkg.Must(t, reply(t, s, rec, 1, 1, "checked 1"))
		}
		probe(t, c.label, s, rec, &b)
	}
	s, _ := host(t, "happy")
	out := testpkg.Ok(say(t, s, "start", "--onboard", "--request-file", wordsFile(t, "check the login page"), "--ticket", "QA-1"))(t)
	fmt.Println("ONBOARD START:", out)
	dirs := testpkg.Ok(filepath.Glob(filepath.Join(s.Work, "free", "*")))(t)
	rec := testpkg.Ok(lookup(s, filepath.Base(dirs[0])))(t)
	o := testpkg.Ok(say(t, s, "next", "--task", rec.ID))(t)
	rs := testpkg.Ok(readRows(s, rec))(t)
	fmt.Println("ONBOARD NEXT:", o, rs[lastKind(rs, "stage_start")]["stage"])
	probe(t, "onboard", s, rec, &b)
	testpkg.Must(t, os.WriteFile(filepath.Join(os.Getenv("PROBE_OUT"), "result.md"), []byte(b.String()), 0o600))
}
```
