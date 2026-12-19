# Scout t-10457LOQ: question form, knowledge fields, onboarding card, free start (final message, verbatim)

Saved by the Lead, session 81af7cf6, 18.12.2026. Spot checks by the Lead: ask.go::writeQuestion marshals exactly id, stage, blocks, text, at (read); knowledge.go::errAnswer "answer cannot be authenticated; name a verified source" (read); trail line `func (writeReply|...)` search found in the worker transcript (6 hits of writeReply).

Recon t-10457LOQ, read-only. Full answers to Q1-Q7 follow; the digest stands whole here.

Q1. Question form (factory/tools/free/ask.go)
- ask.go::ask takes --task, --blocks (required: what rests on the answer) and --file (a question file inside the request folder, ask.go::questionFile).
- ask.go::writeQuestion writes questions/<n>.json with exactly id, stage, blocks, text, at. No options, no about, no speaker, no answer-key field.
- The answer file questions/<n>.answer.md is written only by feed.go::writeReply, called from next.go::said (--question n, her words on stdin via next.go::readReply). No identity check. "The person answered" is not proven by code: consumed() in ask.go only checks the stage_start answer list followed by a stage_session. START.md relies on agent discipline ("Never start a request or answer the grant on your own").
- Tie to a knowledge key: none. Positive control: (?i)\babout\b over factory/tools/free non-test gives 0 hits; (?i)\bblocks\b over the same path gives hits, so the shape works. The closed about tag list (knowledge, plan, onboard) lives only in factory/tools/record/fields.go::validation.about, for story-record findings.

Q2. Knowledge store (factory/tools/knowledge/)
- File: knowledge.go const file = "knowledge.yaml", but content is JSON (save uses json.MarshalIndent): document{Version, Events}.
- knowledge.go::Entry fields: ID, Text, Source, By, Applies, Scope, Link, Area, Supersedes, Seq (Key is json:"-").
- On-disk event rows: kind (entry | set | stale), key, value, target, why, source, by, area, supersedes, seq.
- Scope and Applies: only "project" and "all". Checked in knowledge.go::validateNew (free path) and validateEntry (file load). cli.go::runSet hard-codes both.
- By must be "session" (cli.go::runAdd, runSet, runStale). knowledge.go::sessionObservation refuses any source starting "answer:" (errAnswer: "answer cannot be authenticated").
- Area: no membership check on the write path. validateNew runs only valid() (non-empty, UTF-8, secret check). Positive control: knowledge.Areas is called only from free/save.go::knowledge; factReason is the only place refusing an unknown area ("areas are made at onboarding with the person"). So factory knowledge add --area X accepts any X today.
- Stand/environment: no Entry field. knowledge-keys.yaml key "stand" has observed_fields: address, liveness, build_identity, build_identity_timeout_s, variants.*.address, variants.*.build_identity, name, sharing, reset, variants.*.sharing, variants.*.reset. keys.go::matchesField makes * one non-empty variant name, so a variant name lives inside a key field.

Q3. Onboarding card C4-12
Carrier: forge/specs/20261125-forge2-light-factory-spec-part3b.md (C4-12 section: Delivers, topics table, Start, owns, deps). forge/specs/20261212-knowledge-area-spec.md (o1-o8, k1-k14) is a story-flow amendment.
1. LOOK: trusted local inspection only, no execution or network. Each topic written via knowledge.py as a key, or as an entry with link.
2. ASK once, one message. questions_max 10: one reserved for the access screen; the rest by widest need first. Preamble = what the factory decided by itself.
3. ANSWER: holds rows (stage held); the answer relaunches the performer; written as --source answer:<qid>; rules in the answer are written as knowledge.
4. AGAIN: a second onboarding reads knowledge.py list and asks nothing known.
- Gate OB.1 (gate-rules.yaml), predicate knowledge_outcome over findings, prefix onboard.
- Areas topic (when two or more areas found): options right / not right / one area.
- Topics table (part3b): rules (always: "Are there other rules or policies the factory must keep?", origin W-313), test_base, commands, test_places, conventions, results, sources, risk, stand, test_data, users, harness, doc_language, areas.
- Story-flow-only machinery named in the card: run_stage.py start --story onboarding-<n> --route onboarding; ask.py ask --batch; record.py findings about onboard:<topic>; rows.py walk; exit_check.py; factory/data/onboarding-topics.yaml; factory/craft/onboarding.md; questions.yaml not_onboarded; routes.yaml onboarding; a stages.yaml row onboard.
- Absent from factory/: onboarding-topics.yaml, craft/onboarding.md, stages.yaml onboard row. Positive control: (?i)onboard over factory gives hits in assignments.yaml, gate-rules.yaml, craft-pages.yaml, save.go, record/fields.go. Glob factory/**/onboard* gives 0 files.
- The OB-1 message is named in part2b and part3 (onboard row, questions_max 10). Its text was not read.

Q4. Free request start (factory/tools/free/)
- Start: free.go::start. Order: readRequestFile (size, empty), s.Check (secret), record.ModeWord, local.SessionTicket, rows.ReadAssignments; then free.go::startLocked under the lock: entry.go::openOthers, journal.Start, record.go::Open, the start row (kind, mode, ticket only), sayFront (free row's three lines), hostadapter.Confirmed, then agentStart or launched.
- launched spawns run.go::runStages. run.go::newRunner calls rows.TiedPagesProblem before the planner runs. So TiedPagesProblem is not in start; it sits in the spawned runner.
- A "no onboarding yet" check would sit in free.go::startLocked (before journal.Start) or in run.go::newRunner. No marker exists today: knowledge.go::read returns an empty store when the file is absent; the start row has no onboarding field. Positive control: no onboard match in factory/tools/free or knowledge-keys.yaml.

Q5. save.go
- save.go::knowledge gets facts from saveFacts (save.json knowledge rows: text, source, area) or workFacts (work route: work.json learned rows, source "executor report, task <id>", area empty).
- save.go::writeFact calls knowledge.Add with By session, Source "found:"+source, Applies all, Scope project, Area.
- save.go::factReason filters: no text, no source, over 2000 bytes, secret or invalid, unknown area, duplicate live text. No filter for lasting versus per-request facts.

Q6. Text in factory/ naming onboarding questions
- factory/data/assignments.yaml row stage onboard (line 36): "ask the person only what the project cannot show, within this stage's questions".
- factory/data/craft-pages.yaml reason "onboarding: card C4-12".
- factory/craft/questions-to-person.md (Whether to ask): "known since onboarding".
- factory/tools/record/fields.go::validation.about tag list.
- factory/tools/free/save.go::factReason message.
- Not in factory/: W-304 six-question start set, W-313 "other project rules" text. Positive control: (?i)W-304|W-313|other project rules|six questions over factory gives 0 hits; the W-313 question is in forge/specs part3b (rules row). forge/specs/recon/20261210-ob1a-old-start-set.md matched onboard and is the likely carrier of the six-question set; not read.

Q7. Commands a free agent can call
- factory/cmd/factory/main.go registers knowledge (knowledge.Run, knowledge.CheckArgs).
- Forms (cli.go::shapes): add (--text --source --by --applies --scope --link --area --supersedes); set <key> (--value --source --by --area); get <key> [--area]; stale <id> (--why --source --by --area); list [--all]; applicable (falls through to Context).
- Refused: person-source keys (personOnly text), any by other than session, any answer: source.
- Whether the free brief names it: no command name. assignments.yaml part_knowledge names only knowledge.md. Fence guidance in knowledge-keys.yaml says "write it with --area <name>" without the command. The only prompt naming "factory knowledge applicable" is free/state.go (after a free request writes knowledge).

Not done
- Not read: full OB-1 text (part2b/part3); forge/specs/recon/20261210-ob1a-old-start-set.md; factory/craft/ beyond grep; factory/cmd/factory/ beyond registration; the free-stages plan; knowledge_test files. Binary not run; all claims from code and data reads.

Trail
- Read: forge/specs/recon/20261218-t-10455LOQ-project-knowledge-map.md; factory/tools/knowledge/knowledge.go, cli.go, keys.go; factory/data/knowledge-keys.yaml; factory/tools/free/ask.go, save.go, free.go, run.go, next.go (250-320), feed.go (170-200), brief.go (334-405), testdata/stub/question.json; factory/tools/record/fields.go (50-80); factory/data/assignments.yaml (20-60); factory/craft/questions-to-person.md; factory/START.md; factory/data/gate-rules.yaml (18-32); forge/specs/20261125-forge2-light-factory-spec-part3b.md (212-244); forge/specs/20261125-forge2-light-factory-spec-part4-2.md and forge/specs/20261212-knowledge-area-spec.md (grep only).
- Searches: (?i)knowledge|onboard|area over factory and forge/specs; func (writeReply|readReply|said|writeSaid)\b over factory/tools/free; (?i)onboard|онборд|онбординг|десять|ten questions|at most ten|six questions|шесть|W-304|W-313 over factory non-test; (?i)onboard|онборд over forge/specs; Glob factory/cmd/factory/**; (?i)knowledge|знани over factory/cmd/factory non-test; func .*(permits|lookup|placeValue|Areas) over factory/tools/knowledge; knowledge\.(Areas|Add|Index|Context|Selected|Rows)\( over factory non-test; (?i)factory knowledge|knowledge applicable over free/state.go; (?i)\babout\b|\bblocks\b over factory/tools/free (positive control); (?i)onboarding-topics|questions_max|onboard:|"onboard"|not_onboarded|knowledge_outcome over factory non-test; Glob factory/**/onboard*; OB-1\b|OB\.1|OB-2 over forge/specs/20261125-*.md.
