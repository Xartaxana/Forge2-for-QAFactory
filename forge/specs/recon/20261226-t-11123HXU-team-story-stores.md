# Scout digest t-11123HXU: what the story-flow branch adds to the factory's stores (26.12.2026)

The scout's final message, verbatim, taken from its transcript by a script. Run as general-purpose for git read commands. The Architect's spot check stands at the end.

DIGEST t-11123HXU (scout, read-only). Facts only.

Refs: branch `origin/w/story-flow` = a78d4e38 (all "branch" facts are what its files say). Compared with local `main` = b47774a7. Three-dot diffs use the merge base 609e9c9a. `W` = `<project>/.light-factory/`.

**Headline:** the branch adds one new persistent file per request (`free/<id>/record.yaml`), two new lock names, new keys in three existing stores, a new row kind in `knowledge.yaml`, and a new use of `W/request.md`. No new write call lands outside `W`. The ignore lines are identical to main's.

## 1. New store: the story record `W/free/<id>/record.yaml` (JSON text despite the name)
what is said | file and function on the branch | fact
- path, writer | tools/record/storage.go::openFile, storyFile.write | `s.Write("free/"+id+"/record.yaml")`, whole-file atomic replace, cap 8 MiB, secret check before the write
- created by | tools/free/free.go::makeRecord → record.Init | `factory free start` with `--flow`, before the `start` row. A free request has no record.
- mirrored into | tools/free/story_rows.go::mirror → record.AddTool | from tools/free/story.go::openStory (`next`), ask.go (`ask`), run.go (after a story stage's gate row). Copies questions, replies and stage exits from the request's files into the record.
- performer writes | cmd/factory/record_cli.go → record/edit.go::Add, Revise, Stale | `factory record add`, `revise`, `stale`. `record load` and `exit check` showed no write call.
- header fields | record/story.go::Story, storage.go::saved | request, ticket, schema, route, entry, seq, approved_plan_seq, rows, content_sha256
- row fields | record/story.go::Item, Draft | id, seq, stage, by, group, state, obtained_by, supersedes, why, section, empty, from, fields
- sections and their field names | data/record-schema.yaml | see the list below
- person or machine | record/edit.go::author | `by` is only "local:performer" or "factory"; `obtained_by` is "agent_word" or "tool". No OS account and no host name.
- clock time | record/story.go | neither header nor Item has a time field
- cost or tokens | data/record-schema.yaml | no cost or token field among the section fields
- permission or approval | record/story.go, storage.go::checkHeader | `approved_plan_seq` is declared and range-checked; no non-test code assigns it (grep hits: struct field, that check, and tests). The code comments say rows grant no rights and the digest is not authentication.
- person's words | tools/free/story_rows.go::mirrorRows | question text, options, replies and `why` go into `questions` rows; verdict, problems, returns, rounds, critic and text go into `exits` rows
- absolute paths | record/files.go::spelled, fields.go::checkPath | fields of type `path` refuse absolute paths on write. Free-text fields (command, stand, build, build_from, where, text and so on): I saw no path check, only the secret filter; I did not read every validator.
- file digests | record/files.go::attachDigest; proof.go::measure | `sha256` (and `bytes` for runs and evidence) are computed by code from project files and refused if the caller sends them
- ids | record/history.go::nextID | `<SECTION PREFIX>-<count of that section's rows + 1>`, per request; row `seq` = header seq + 1. Sequence, no random, no clock.
- lock | record/storage.go::locked, storyLock | `W/free-<id>-record.lock` (Store.Locked). `Load` takes no lock.
- ignored by git | tools/install/swap.go::createIgnore | NO, `free/` is not in the ignore lines

Sections → fields:
- sources: text, kind, path, where, outcome, tried
- understanding: text, goal, depth, checking, affected, area, title
- requirements: text, source, placement, found_while, why_not
- questions: n, form, blocks, text, holds, options, answers, reply, option, why
- findings: about, text, outcome, why, attempts, question, returns, lower_layer, kind, gate, mark, probe, method
- assumptions: about, text, kind, reason
- unknowns: text, reason
- exits: problems, verdict, returns, rounds, critic, text
- delivery: doc, path
- runs: command, run, exit_said, ended, stand, build, build_from, purpose, checks, why, sha256, bytes
- evidence: path, shows, run, stand, build, build_from, real, substituted, answers_from, absent, sha256, bytes
- expectations: requirement, kind, source, readiness
- checks: requirement, level, scale, mode, variant, executable_where, then, breaks, impact, technique, check_group, why
- diff_hunks: path, text, requirement, out_of_scope
- cases: checks, path, place, form, sha256, origin, supplied_by, original, where, action, how, lost
- tests: what, test, files, requirement, checks, origin, where, action, how, lost, real, substituted, answers_from, absent
- links: obligation, test, check, evidence
- results: obligation, result, run, evidence, reason, variant, why, attempts, question, where, quote
- reds: cause, root_cause, run, bug, text, evidence, acts, tests, change, ground, how
- bugs: title, steps, expectation, source, fact, repro, evidence, linked, duplicates, severity, scale, severity_why, file, found_by, confirmed, impact, origin, build, red_test, looked_around, manifestations

## 2. New lock names
- `W/free-<id>-record.lock` | record/storage.go::locked | per request
- `W/free-<id>-mirror.lock` | free/story_rows.go::mirror | per request; serialises parallel `ask` mirrors
- not hidden by the ignore lines; lock code unchanged apart from the names (the store.go diff does not touch Locked)

## 3. Changed: `W/free/<id>/stages.jsonl` (writer state.go::writeRow and lock `free-<id>-rows.lock` unchanged)
- `start` row | free.go::makeRecord | new key `flow`
- `stage_start` row | next.go::startExtra, delivered | new keys on the branch include `bug_answer`, `seq`, `group_name`, `knowledge` (ids of knowledge rows put into the brief), `critic`, `fix`
- `gate` row | run.go, story gate code | new keys `went_on`, `critic` (silent / independent / not_independent), `rounds`
- `group` | run.go, free.go | also set on `resumed` and `stopped` rows for story stages
- person, machine, time | state.go::writeRow | `at` clock time as on main; no new person or machine key seen

## 4. Changed: `W/free/<id>/questions/<n>.json`
- new key `bug` (true) | ask.go::bugPart, flag `ask --bug`, story requests only | `doc["bug"]` absent in main's ask.go (control: `doc["list"]` hits on main). Id issuing (O_EXCL n) unchanged. Not hidden from git.

## 5. Changed: `W/knowledge.yaml`
- late answer row | free/late.go::saidLate → knowledge/late.go::AddLate | `free said` on an ENDED request (`--question <n>` or new `--asked <file>`) writes one entry: Text "asked: …\nanswered by the person after request <id> had ended: …" (secrets masked), Source `late-answer:<request id>`, Scope project, internal unsaved flag `late`
- content | same | holds the person's words and a request id; question and answer are each capped at MaxText
- ids, lock | knowledge.go::Add/save | unchanged (KN-<seq>, `knowledge.yaml.lock`)
- `Theirs()` | knowledge.go | late rows are treated as the person's own words, like in-request answers
- ignored by git | NO, as on main

## 6. New use of `W/request.md`
- tools/paths/paths.go::AskedFile; free/late.go::lateDoor, lateQuestion | the leading agent (no Go writer seen) writes there the words of a question that has no number, for `free said --asked`; the command reads it. Ignored by git (`/request.md` is already listed).

## 7. Host-agent files the record points at
- runs.run, evidence.path | record/proof.go::launchShape | must be inside the request's folder (refusal says copy to `free/<id>/evidence/`); written by the host agent, not Go
- `free/<id>/evidence/` | data/assignments.yaml | the `{task}/evidence/` form is in this file on main too (5 matching lines) and on the branch (9), now also used for row packets
- cases.path, sources.path, delivery.path, bugs.file | schema | may name other project files; no Go writer for them
- `save.json` | free/story_gate.go | the story gate reads it; existing store

## 8. Ignore lines
- branch and main are identical | install/swap.go::createIgnore (line text the same; tools/install not in the diff) | `/factory/`, `/factory.*/`, `/install.json*`, `/request.md`, `/reply.md`, `/stopped.json*`. So `record.yaml`, the new locks and the new knowledge rows are not hidden.
- `W/dashboard/.gitignore` | tools/dashboard not in the diff | unchanged

## Main stores the branch leaves unchanged (digest row numbers; "writer unchanged" = no diff or no new write call)
- 1 requests/journal.jsonl: unchanged (tools/journal non-test not in the diff)
- 2 requests/journal.lock: unchanged
- 3 free-start.lock: unchanged
- 4 request folder files at Open: same file list
- 6 baseline.json: same write call (changes.go logic changed; record fields not compared)
- 7 briefs/<n>-<stage>.md: same write call, content changed
- 9 questions/<n>.answer.md: unchanged
- 10 checks/<k>.said.md: unchanged
- 11 host-written stage files: same names
- 12 runs.jsonl: no writer, unchanged
- 13 ceilings.jsonl: same row (only call-site code changed)
- 14 opened.jsonl: unchanged
- 16-18 collect/*: unchanged
- 19-25 dashboard/*: unchanged
- 26 stopped.json: unchanged
- 27-29 install.json, factory/, factory.incoming/: unchanged
- 30 .gitignore: unchanged
- 31 reply.md: same, no Go writer
- 32-33 W folder and scratch names: unchanged
- Home reads: host_adapter/transcript.go gains only profile validation (CheckProfile). No new user.Current or Hostname hit; the only user.Current is stop.go.

## Trail
Commands, all read-only, in C:/QAFactory/forge2-repo:
- `git rev-parse`, `git merge-base`
- `git diff --stat` / `-U0` of main...branch over factory/, tools/free, record, knowledge, local, paths, data, craft, host_adapter
- `git grep` for write calls, record writers and callers, ids, env and identity reads, ignore lines, ApprovedPlanSeq, `doc["bug"]`
- `git show` piped through sed/grep/head (and a python parse of record-schema.yaml)
- `git status --porcelain -uno`

Files read through git show (ranges or grep, not all whole): record/{storage,record,story,edit,trace,history,fields,proof,files}.go; free/{state,story,story_rows,story_brief,story_gate,story_critic,late,next,run,record,ceiling,ask}.go; knowledge/late.go; cmd/factory/record_cli.go; data/{record-schema,assignments,stages}.yaml. Read tool: forge/specs/recon/20261226-t-11116HXU-team-code-stores.md.

Verification (last check): branch rev-parse = a78d4e3878847a828998a6a95d8ef4f93107fe24; `doc["bug"]` 1 hit on branch and 0 on main, `doc["list"]` 1 hit on both. `git status -uno` shows one modified file, logs/journal/2cf7c849-abf9-491c-b669-b44280ed83f7.jsonl; I made no edits and did not write it.

## Not done
- No factory code or tests run; no fetch; journal.py not run.
- Did not read whole: record/{edit,fields,history,proof,contract}.go, free/{run,next,brief,gates,entry,lead,changes,onboard,story_gate,story_brief}.go, exit_check/*, pages_check/due.go, rows/*, craft pages, RULES.md, START.md.
- baseline.json and plan.json fields not compared between main and branch.
- `stage_start`/`gate` key lists come from diff and grep of assignment sites, not from a full read of every row builder.
- The fields of a knowledge Entry beyond text, source and scope were not re-read (author values as in the main digest).
- Branch changes against main's commits made after the merge base were not examined.

## The Architect's spot check (26.12.2026)

Read on the ref `origin/w/story-flow` with `git grep` and `git diff`:

- the ignore lines: `git diff --stat main origin/w/story-flow -- factory/tools/install/swap.go` prints nothing, so the branch hides from the project's git exactly what main hides, and `free/<id>/record.yaml` is not hidden.
- the record's author: `factory/tools/record/edit.go` holds `author{"local:performer", "agent_word"}`; no person's name.
- identity reads, the negative claim: a case-insensitive search for `user.Current` and `os.Hostname` over the non-test Go files of the branch hits only `factory/tools/stop/stop.go` (that hit is the positive control of the same search).
- no clock time in the record's rows, the negative claim: a search for a field named At, Time, When or Seq in `factory/tools/record/story.go` hits only `Seq`, twice (the control).
- row ids: `nextID(section)` stands in `factory/tools/record/history.go` and is called from `edit.go` with `Seq: v.doc.Seq + 1`; its body was not re-read.
- the late answer: `factory/tools/knowledge/late.go` holds `const lateFrom = "late-answer:"`.

Not re-read: the field lists of the sections, the new keys of the stage rows, the question file's `bug` key.
