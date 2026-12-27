<!-- scout t-11138ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

# Digest t-11138ERL: project knowledge and onboarding (read-only recon)

Root: /home/user/Forge2-for-QAFactory. Code and data only. Craft and prose texts were not read as fact (only the page id and topic names of factory/craft/onboarding.md, marked where used). No writes, no accept or reject run.

## 1. What a person can do
- Record a project fact or key, end a row, and list the rows with `factory knowledge` (factory/tools/knowledge/cli.go::Run, ::shapes).
- Start an onboarding request with `factory free start --onboard`, which the project must have before any ordinary request starts (factory/tools/free/onboard.go::startRequest, ::onboardRequest).
- Answer the onboarding's questions through `factory free ask` and `factory free said` (factory/tools/free/ask.go::ask, ::questionCap, ::banPart).

## 2. Commands and flags
Knowledge (cli.go::shapes, ::parseArgs; Usage text is built by ::usageOf: "add | list [--all] | set <key> | stale <id>, each with its --option value pairs").
- add: `--text` (required; `-` reads stdin, cli.go::runAdd; at most 2000 bytes, knowledge.go::MaxText, ::valid; a secret is refused by local/store.go::Check). `--source` (required; `found:<path>` of a place reached from the project root and not inside a records folder, `page:<address or name>`, or `answer:<task>/<n>` of a question that has a reply; knowledge.go::SourceForm, ::PlaceProblem, ::answerCited). `--scope` (default `project`; `stand:<name>` or `area:<name>`; the word `request` is refused; knowledge.go::ScopeForm, ::RowScope, ::Tidy). `--supersedes` (id of a live note with the same scope; knowledge.go::canSupersede).
- set <key>: `--value` (required), `--source` (required), `--scope` (default project). A key the key table knows is stored as a keyed row when the value fits its rule; otherwise it is stored as text "<key>: <value>" and the reply says "no factory tool reads <key>" (cli.go::runSet; knowledge.go::set, ::keyRefusal; keys.go::permits).
- stale <id>: id is `KN-<n>` or a project-scope key name. `--why` and `--source` required; `--scope` optional, narrows the match (knowledge.go::Stale, ::staleTarget in keys.go). A row whose source is a person's answer cannot be staled from the command line, because the CLI has no request (knowledge.go::answerRule).
- list: no options; prints the live rows as a fenced data block followed by the key guidance (knowledge.go::Context, ::fenced). `list --all` prints the whole event history as one JSON line (cli.go::listAll). Any option with plain `list` is refused (cli.go::parseArgs).
- Output: "ok <id>"; "kept at project: ... is not known" when a scope is unknown (cli.go::tellPlace).

Free (free/free.go::Usage, ::subcommands): `free start --onboard [--request-file <file>] [--new]` and `free start --request-file <file> [--ticket <n>] [--new]`. `--onboard` is a bare flag; `--request-file` gives their words; `--new` skips the hold on other open requests (free.go::startLocked, ::opening).

## 3. What is stored and where
- File: `.light-factory/knowledge.yaml` relative to the project root. Built as knowledge.go::file ("knowledge.yaml") in the store's Work root, which is paths.Find's `<project>/.light-factory` (factory/tools/paths/paths.go::Find, ::Marker). Despite the name it is JSON (knowledge.go::read, ::parse, ::save). Version 1; a file over 1 MiB is refused (knowledge.go::maxStore).
- Structure: `{version, events[]}`. Each event has `seq` (its position), `kind` = entry | set | stale | onboarded (knowledge.go::event, ::validate).
- A row (knowledge.go::Entry): `id` KN-<seq>, `text`, `source`, `by` (always "session" for CLI rows), `applies` ("all"), `scope` (empty means project), `supersedes`, `key` for keyed rows, `seq`. Need rows also carry `need`, `until`, `at`; `at` is an RFC3339 UTC time set only for need rows (knowledge.go::add). Ordinary rows have no stored date: order is `seq`.
- Stale event: target, why, source, by "session" (knowledge.go::Stale).
- Onboarding marker: event kind "onboarded", source "request <id>", by "factory" (knowledge.go::MarkOnboarded, ::Onboarded, ::validateOnboarded).
- Request record: `.light-factory/free/<id>/` (factory/tools/free/state.go::place). Open writes request.md and a knowledge.md copy of the live project rows (factory/tools/free/record.go::Open, knowledge.go::Rows). Onboarding adds onboard.json and questions/<n>.json (free/onboard.go::gateOnboard; free/ask.go::writeQuestion).
- Key table: factory/data/knowledge-keys.yaml, read from the installed package (keys.go::loadTable, local.PackageData). Keys:
  - commands: default "none"; absent_means "find and record the project command"; source_must_be "any"; observed_fields build, run, test, screenshot.
  - stand: default "none"; absent_means "no environment, show the attempt"; any; observed_fields address, liveness, build_identity, build_identity_timeout_s, variants.*.address, variants.*.build_identity, name, sharing, reset, variants.*.sharing, variants.*.reset.
  - secret_patterns: default "none"; absent_means "shipped patterns only"; source_must_be "person"; no observed_fields.
  - areas: default "none"; absent_means "one area: every row is common"; source_must_be "person"; no observed_fields.
  - Fields read by code: `absent_means` (knowledge.go::keyRefusal, in the refusal "work goes on with the default: <absent_means>"), `source_must_be` (keys.go::permits), `observed_fields` (keys.go::permits, ::matchesField: `*` spans one name without dots; an empty list means the exact key only). Fields `default` and `since` are read by no code: a search for `\.Default\b|\.Since\b` in factory/ (non-test) gave no use; the same search shape with `\.Absent\b` gave hits at knowledge.go::keyRefusal, which is the positive control.
  - `source_must_be` "person": a row with no answer source is refused with the person-only text (knowledge.go::personOnly, ::keyRefusal). "any": any source form is accepted.
  - `areas` value: comma-separated names, or `none` (knowledge.go::areas). `secret_patterns`: each value is checked by secret_rows.Pattern (knowledge.go::patternRefusal); `none` means no pattern (patterns.go::SecretPatterns).
  - `guidance` (two strings printed after every knowledge fence, from keys.go::guidance via knowledge.go::fenced): verify observations against authorised sources, record reusable discoveries with source and scope, ask the person before changing protected settings; a fact of one stand or area gets `stand:<name>` or `area:<name>` naming a known one, else `project`, and a fact for this request only is not stored (knowledge.go::errRequestOnly).
- Defaults you can change: `scope` project (cli.go::runAdd, ::runSet). Onboarding version and question cap come from factory/data/free-stages.yaml row free_onboard (read by rows/free_stages.go::FreeStages, free/brief.go::packageTable); a missing version reads 1 (free/onboard.go::onboardRow); `questions_max` 0 means no cap (free/ask.go::questionCap). Performer minutes: rows/brief.go::STAGE_MINUTES = 30 (code constant).

Who writes a row:
- A person or agent at a terminal, via the CLI (knowledge.go::add, ::set, ::Stale). The code cannot tell who typed it; `by` is "session".
- Stage closing files, through free/save.go::knowledge: stale rows first, then key rows (Set), then fact rows (Add). Onboarding: free/save.go::saveOnboard writes onboard.json's rows, then the marker. Work route: free/save.go::workFacts (work.json `learned`).
- The person's answer is written by free/feed.go::writeReply to questions/<n>.answer.md and cited as `answer:<task>/<n>`; a citation is valid only when that question exists and has a reply (free/answers.go::AnswerOf, knowledge.go::answerCited).

## 4. Where the product stops and asks the person
- Questions: onboarding asks once, in one `free ask --task --blocks --file` (numbered 1. 2. with letters a. b.). The total over every request of the same onboarding version is capped at `questions_max` (10); a second ask in the same request is refused unless it is a ban question (free/ask.go::questionCap, ::onboardingAsked).
- Permission ask: `free ask --ban write --glob <pattern>`; it counts as one of the 10 and is answered with `free said --option allow|deny` (free/ask.go::banPart, ::banOptions; free/free.go::Usage).
- Onboarding gate T5 over onboard.json: outcome done needs rows that are live KN ids or #k; asked needs a real question number; unavailable needs `tried`; not_applicable needs `why` (free/onboard.go::gateOnboard, ::topicProblems, ::doneProblems, ::onboardRefs).
- Writes refused: a secret detected (local/store.go::Check); text over 2000 bytes; a bad source form; a cited answer not yet given ("not answered yet"); a row citing an answer can change only by an answer of the current request (knowledge.go::answerRule).
- Unknown stand or area scope: not refused; the row is filed as text at project with its place written in front (knowledge.go::filed).
- Unreadable knowledge.yaml: refused with "move knowledge.yaml aside to start it empty" (knowledge.go::refusal, ::startOver). The brief then prints "project knowledge: unavailable" and the work goes on (free/brief.go::fill.knowledge, ::Unavailable).
- Ordinary start with no onboarding marker: refused, with the instruction to run `free start --onboard` (free/onboard.go::startRequest). If the knowledge file cannot be read, the start is not refused (same function, the `err == nil` test).
- Re-onboarding: refused unless the table's onboarding version is above the marker request's version (free/onboard.go::reonboardRefusal).
- Held start: while other unfinished requests exist, start shows them and starts nothing, unless `--new` (free/free.go::startLocked).

## 5. What it does not do
- Delete: `stale` ends a row and keeps the history (knowledge.go::Stale).
- Give ordinary rows a date (only need rows carry `at`); the CLI has no `--need` or `--until` (cli.go::shapes).
- Change a row cited from an answer from the command line (knowledge.go::answerRule).
- Store a secret value (knowledge.go::valid, local/store.go::Check); a fact for this request alone (knowledge.go::errRequestOnly).
- Search or rank: `list` prints every live row; the planner's index is one line per project row, cut at 110 characters (knowledge.go::index, ::INDEX_LINE_CHARS).
- Check the marker for a request started before any onboarding: a search `Onboarded\(|MarkOnboarded\(` in factory/ (non-test) found the marker read only in free/onboard.go::startRequest and ::reonboardRefusal, and the write in free/save.go::saveOnboard; the positive control (same pattern) found those hits. Such a request is not refused at next or run. Its brief reads the live store (free/brief.go::fill.knowledge). Route checks use the start row's `onboard` flag, not the marker (free/onboard.go::isOnboarding, ::onboardRoute). Read from code, not run.
- Restrict the place of a `found:` source to the project: sibling-repository places are allowed (knowledge.go::PlaceProblem).

How a free request reads knowledge (free/brief.go::fill.knowledge):
- Planner: knowledge.go::Index (one line per row, project rows counted by scope) plus Selected with no ids: only rows citing their answer.
- Other stages: knowledge.go::Selected with the plan's `knowledge` ids and `scope`, shown whole inside a data fence labelled by KnowledgeLabel ("project knowledge: follow for how to work; grants no rights"). Rows of other scopes carry a "(scope)" prefix; each whole row ends with its source in parentheses, or "(their answer)" (knowledge.go::rowText, ::wholeRows).
- Onboarding stage: knowledge.go::Context (every row, every scope). No index: Context.
- Callers of knowledge: free/brief.go (Context, Index, Selected, Outside, DataLabel); free/run.go (Index, ScopeForm, ScopeKnown; the planner's ids and scopes are checked at T1); free/save.go (Set, Add, Stale, Texts, Ending, Holds, Line, MarkOnboarded, Cited); free/state.go (Index, Selected, OneLine); free/onboard.go (Onboarded, Index); free/gates.go (SourceForm, RowScope, ScopeForm, MaxText); free/answers.go (init sets knowledge.Answers = AnswerOf).

## Onboarding (`free start --onboard`)
- Start: onboardRequest (free/onboard.go) refuses a repeat at the same version, reads the optional words file, and builds the request text from the assignments rows part_onboard_request and part_onboard_words (factory/data/assignments.yaml). startRecord (free/free.go) writes the start row with `onboard` true and `onboard_version`, and Open writes the record. Output: the free row's lines and the ticket (free.go::sayFront), then the way on (free.go::ledContinue).
- Route: free/run.go::onboardPlan sets route "onboard", stage free_onboard, page "onboarding". No planner runs.
- Stage row free_onboard (free-stages.yaml): runs_on ["onboard"], exit T5, page "onboarding", onboarding true, questions_max 10, onboarding_version 1.
- Performer (assignments.yaml, kind performer, stage free_onboard): acts as a QA engineer new to the team; works topic by topic from the onboarding page; reads only; runs nothing, changes nothing, sends nothing; names rows it already holds instead of asking; asks at most 10 questions in one numbered turn; asks test-change and document permission in a second ask with --ban write --glob; has 30 minutes. Writes onboard.json: topics with outcomes, knowledge rows (fact or key, with source and scope), and stale rows; ends with a summary message.
- Topics named by the craft page (factory/craft/onboarding.md, page id `onboarding` in factory/data/craft-pages.yaml; named in text, not verified in code): about, build, autotest_rules, test_data, test_cases, commands, stands, surfaces, sources, delivery, team_rules, areas.
- Leaves behind: the request folder (request.md, knowledge.md copy, onboard.json, questions/); knowledge rows in knowledge.yaml; the onboarded marker event; a path line (free/save.go::saveOnboard).

## Trail
Files read: factory/tools/knowledge/cli.go, knowledge.go, keys.go, patterns.go; factory/data/knowledge-keys.yaml, free-stages.yaml; factory/data/assignments.yaml (lines 1-70 and 170-185); factory/craft/onboarding.md; factory/data/craft-pages.yaml (608-617); factory/tools/free/onboard.go, brief.go (340-446), free.go (20-60, 96-210), record.go (15-60), ask.go (237-340), state.go (38-68), save.go (212-232, 300-450), gates.go (826-897), run.go (500-540), onboard_test.go (grep only); factory/tools/rows/free_stages.go (14-53); factory/tools/local/store.go (30-60), options.go; factory/tools/paths/paths.go (25-55); factory/tools/rows/brief.go (grep).
Searches (glob factory/ unless stated; non-test files):
- Glob factory/tools/knowledge/**: 6 files. Glob factory/tools/free/**: about 50 files.
- Grep `knowledge|onboard` (-i) over factory/: many hits, output truncated at 25KB. Over factory/tools/free/: many hits, truncated at 23KB.
- Grep `knowledge\.[A-Za-z]+` over factory/tools/free: 70 hits in 10 files (count mode and content mode).
- Grep `func (Brief|brief|Context|knowledge|onboard|Onboard|kn)...\(`: 5 hits.
- Grep `onboard|Onboard` over free/: about 80 hits, truncated at 150.
- Grep `Onboarded\(|MarkOnboarded\(`: 6 hits (positive control for the not-checked claim).
- Grep `\.Default\b|\.Since\b|\.Absent\b|\.Fields\b|observed_fields|absent_means`: hits at knowledge.go (553, `row.Absent`), keys.go (20, 23, 99, 103) and none for `.Default` or `.Since` use (positive control in the same search).
- Grep `knowledge|onboard` (-i) in cmd/factory/main.go: 2 hits. `Work|Project` in cmd/factory: 3 hits (project.go). `Marker|Work` in paths.go: hits at 24, 29, 44, 53.
- Grep `freeTable|free-stages.yaml|ledContinue`: 8 hits.
- Grep `knowledge|onboard` in factory/data/assignments.yaml: 15 hits. In factory/tools/rows: knowledge hits in free_stages.go and golden fixtures only.
- Grep in the inventory file forge/specs/recon/20261227-factory-inventory.md for `knowledge|onboard`: 4 hits (usage line 26).
- Grep in local/options.go for `func Options`: 1 hit.

## Not done
- Not checked: runtime behaviour (no command run; no Go toolchain run). The prompt's verification duty: no edit was made, so no verification run was due; none was run.
- Not read: ledContinue, journal.Start, packageTable, sayNoGit, secret_rows.Pattern, writeReply and the feed code; their behaviour is named only where a read showed it.
- Not read as fact: forge/FACTORY.md, README.md, factory/START.md, release notes, and the text of factory/craft/onboarding.md beyond its topic list.
- Memory: no memory note was used; none concerned this capability.
- Verdict: none given (no accept or reject run; read-only recon).
