# Scout digest t-11120CWD: what the repository holds for the collect skill (26.12.2026)

Saved verbatim by the Architect from the worker's hand-back.

**Digest: collect skill, recon t-11120CWD (read-only, no edits made, so no verification run was due)**

Summary: the code that exists is the collect writers in `factory/tools/collect/`, which save notes the factory produces. No command packs, sends, or reads them together. The pack, send and the C4-9 skill and command are absent. The old forge's `qa-collect` skill did pack, and it is the only complete collector anywhere in the repository. The skill's work item L-379JGZ is `state: in_work`, `for: architect`, `milestones: [release-2.0.0]`, moved back into 2.0.0 on 26.12.2026 by W-843CWD (read from `forge/worklist.yaml::L-379JGZ`).

Root for paths below: C:/QAFactory/forge2-repo (new code), C:/QAFactory/forge-repo (old forge).

**(1) Writers of collect kinds (new factory code)**

| Kind | Writer path::symbol | Folder and file-name pattern under the work root | Fields | Redaction or masking | Who calls it |
|---|---|---|---|---|---|
| finding (`collect finding`) | `factory/tools/collect/collect.go::finding` (CLI via `factory/cmd/factory/main.go::commands`) | `collect/findings/<UTC stamp 20060102T150405Z>-<n>.json`, `n` from 1 (`collect.go::create`) | kind (`broken`, `poor_result`, `no_page`, `missing`, else `other`), text (one sentence), task (ticket id, checked), factory_version, at | `collect.go::clean`: e-mail to `[masked]` (`emailRe`), then `Store.RedactText` (shipped table plus project patterns), then `Store.Check` (refusal) | CLI only; agent told by `factory/START.md` and by `factory/data/craft-pages.yaml::common` command_text item 17 |
| words (`collect words --file`) | `collect.go::words` | `collect/words/<stamp>-<n>-request.txt` (special case in `collect.go::create`) | raw words, no record, no JSON | `Store.RedactText` then `Check`; over 1 MiB refused; non-UTF-8 refused by `collect.go::readInput`; e-mail mask NOT applied on this path | CLI only; `factory/START.md` says optional feedback goes here |
| path line and its step gaps | `collect.go::Path`, called from `factory/tools/free/save.go::(*runner).pathLine` (after `pathSteps`); `journal.PathEnd` records the file name in the journal | `collect/paths/<stamp>-<n>.json` | `steps` [{`action`, `read`[], `gap`}], factory_version, at, story (nullable). No stage, group or kind fields | No masking; `normalize` maps an action to the craft index (an unknown one becomes `other: not in the index` in `save.go::pathSteps`), reads to page ids, and `Check` refuses a secret. Gap set: `no_page`, `partial`, `not_found`, `file_missing`, `fact_missing`, `permission_missing`, `tool`; an off-list gap is kept as one cleaned 40-char line, not refused (`collect.go::word`) | runner's `pathLine` (its own callers not traced); end build via `factory/tools/dashboard/end.go::EndBuild` |
| doubt | `collect.go::Doubt`, called from `save.go::(*runner).doubt` | `collect/doubt/<stamp>-<n>.json` | between, why, request_masked (required non-empty) | `clean()` | runner's `doubt` (callers not traced) |
| gate return | `collect.go::Return`, called from `factory/tools/free/run.go::(*runner).giveBack` | `collect/return/<stamp>-<n>.json` | stage, group, problems[], factory_version, at | `checkAll` on stage and version; `clean()` per problem line | `giveBack`, from the stage gate. The same problems are also written unmasked into the request record as a `gate_return` row (`run.go::giveBack`) |
| other found (record rows, not collect files) | `run.go` `appendRow` / `r.note` (kinds `gate`, `debt`, `knowledge_dropped`, `knowledge_not_written`, `save_note`, `dead_end`, `stopped`, `stage_start` with `cut`) | request record, not under `collect/` | as written by run.go | redaction at these writes not checked | read by `factory/tools/dashboard/factory.go::row` as kept or gap lines; no collect file |

Gap of a step: the `gap` key of a path-line step (row 3). Doubt: row 4. Gate return: row 5.

**(2) Any command, skill or page that packs or sends?** No.
- Search: `archive/zip|archive/tar|compress/gzip|net/http|http\.(Post|Get|NewRequest)|exec\.Command|upload|\bpack(ed|s)?\b|sendTo|send_to|mailto|smtp` over `factory/` non-test. Hits: `exec.Command` in `factory/tools/dashboard/end.go::EndBuild` (runs `dashboard page --end`) and `factory/tools/changes/changes.go` (git); `upload` only in craft pages prose; zero for pack, zip, http, smtp. Positive control: the same pattern hits `exec.Command`.
- The collect CLI verbs are `words` and `finding` only (`collect.go::Usage`, `CheckArgs`). Nothing sends anything.
- `dashboard page` writes `<work>/dashboard/index.html` (`factory/tools/dashboard/cmd.go::page`). It holds the findings block but is a local page, not a pack. The dashboard `Usage` has no `--out` flag (`cmd.go::Usage`).
- No `factory/**/collect.py`, `factory/skills/`, or `factory/tests/test_collect.py` exists (Glob `factory/**/*`).

**(3) How a command page or skill reaches a host today**

| Carrier | What it carries |
|---|---|
| `factory/data/craft-pages.yaml::common` | `command_name`: "qa-factory"; `command_about`; `command_text` (7 items: write the request, go-between rules, `free start`, question handling, `collect finding` in item 17, and more); `command_default` {place `<work>/%(name)s.md`, head [], call `%(name)s: <request>`}; `entry_line` with `<call>` and `<command place>` slots |
| `factory/data/hosts/claude-code.yaml::command` | place `.claude/skills/%(name)s/SKILL.md`; head (front matter: name, description); call `/%(name)s <request>`; status "measured: n7-6e, 17.12.2026" |
| `factory/data/hosts/codex.yaml` | no command key, so the default form applies (grep of the file: only transcript-place lines) |
| `factory/tools/host_adapter/adapter.go::register` | prints (does not write) the entry line, command place, command call, form and command file block. `--name` (validID) defaults to `command_name`. No file write found in `register` |
| `factory/tools/host_adapter/testdata/register-claude-code.golden` | fixture of the printed block |
| Other skills | none in `factory/`: Glob `**/skills/**` finds only `.claude/skills/` (evidence, idea-goal, boot-diet, session-handoff, session-retro), the forge's own skills; no factory code references them |

The person or agent writes the files from the printed text. No factory code writes them.

**(4) What C4-9 and the archive draft ask for that is not in the code**

"Absent" means no writer, reader or file found. Searches are in the trail.

C4-9, Delivers and keys (`forge/specs/20261125-forge2-light-factory-spec-part3b.md`):

| Key | Asked | Status in code |
|---|---|---|
| Delivers (1) | `ask.py ask --scope project --form collect`, two free questions | absent; no `collect` form in `factory/tools/free/ask.go` |
| Delivers (2) | answers byte-equal as `<stamp>-problems.txt` and `-suggestions.txt` | absent; words writes only `-request.txt` |
| Delivers (3) | ONE command `collect.py pack` | absent; CLI has `words` and `finding` only |
| Delivers (4) | summary as printed, real path | absent |
| Delivers (5) | `collect.py words` reads stdin, byte-equal, secret as `<secret>`, a `secret_removed` row in questions.yaml | partial: `collect words --file` (file, not stdin); name `<stamp>-<n>-request.txt`; secret masked, one line printed; no `secret_removed` row (grep: none); non-UTF-8 refused (`readInput`), where K4 keeps it as a file |
| Delivers (6) | `collect.py path` reads stdin JSON, adds stage, group, kind from launch env | partial: written only by `save.go::pathLine`, no verb; no stage, group or kind; off-list gap kept, not refused; unknown action becomes `other:` not refused on the free route; END BUILD present (`end.go::EndBuild`, `dashboard.yaml` `end_build_cap_s`) |
| Delivers (7) | `collect.py` loads `collect-sets.yaml`, `collect-loops.yaml`, `collect-redaction.yaml`, secret table via `load` | absent (no `collect-*` data file in `factory/data/`) |
| K1 | `factory_problems` view row in `dashboard.yaml` | absent as a row (grep of `dashboard.yaml`: no `factory_problems`); the findings block is hard code in `dashboard/blocks.go::findingsBlock` |
| K2 to K13 (pack, manifest, zip, read-back, `--since`, last newline, own output skipped, transcripts, loops, never-content, K7 index, K8 money grep, K10 refuse on broken table, K11 `project_id`, K12 `floor_unproven`, K13 `template_missing`) | packing and its tests | absent (grep: `floor_unproven`, `template_missing`, `project_id`, `no_move`, `case_id_form`, `secret_removed`: none) |
| K14 | path-line tests: three steps, two in one second, unknown action refused, no steps refused, a gap off its list refused | partial: two files in one second (`collect.go::create` counts `n`), no steps refused (`normalize`); unknown action refused only inside `Path`, and the free route converts it first; off-list gap kept; no `test_collect.py` |

Archive draft `forge/archive/20261130-collector-card-draft.md`, rows by key:
- Q1, Q2, Q4, Q5 (questions, price line, answers not split, `not_asked`): absent.
- Q3 (verbatim, new file per run): partial. `collect.go::create` never overwrites (exclusive create, `n` increments) and words are not split.
- Q7, Q8, Q9, Q10, Q11, Q12 (one command, `--extra`, `--since`, last-newline rule, `project_id`, passport): absent.
- Q13, Q15, Q16 (run progress, adaptations, records): absent; the collect reader reads none of them.
- Q18 (`dashboard --out`): absent; no such flag.
- Q19, Q20, Q21 (transcripts, loop and stall rules, never-content list): absent; `factory/tools/host_adapter/transcript.go` reads transcripts for cost only.
- Q22 (every byte through the redactor, classes R1-R21): partial. Secret rows only (shipped table and project patterns via `factory/tools/knowledge/patterns.go::SecretPatterns` and `factory/tools/secret_rows/secret_rows.go::LoadWithPatterns`), plus e-mail masking. Tokens `<project>`, `<home>`, `<user>`, `<machine>`, `<email>`, `host-<hash8>`: none in `factory/` (grep count 0; the `<secret>` positive control hit is `factory/tools/local/store.go::Mask`). Path, host, user and machine classes absent.
- Q23 to Q33 (read-back, git-ignore, manifest, caps, unknown-file row, summary, exit codes, `--json`, excerpt, broken-table refusal): absent.
- R1 to R21: the secret classes live in `factory/data/secret-patterns.yaml` (not read in this recon); R13 and R14 partially; R15 to R20 absent; R21 absent.
- Trigger phrases and the skill file (Q30): absent in `factory/`.

Other keys: `factory_findings` as a record kind is named in `factory/RULES.md` (refusals and doors) and in a comment of `collect.go`; there is no `factory-problem-kinds.yaml`. Kind words are hard-coded in `collect.go::finding`.

**(5) What reads `collect.Findings` and the gate-return rows**
- `collect.Findings` (`collect.go::Findings`): read by `factory/tools/dashboard/factory.go::factoryPage` (the all-requests tab and the per-request tab), which passes it to `dashboard/blocks.go::findingsBlock`, through `faults` and `faultTable`. Block id `findings`; section strings in `factory/data/dashboard.yaml` (e.g. `block_findings`).
- gate-return rows (kind `gate_return` in the request record): read by `dashboard/factory.go::found` (returns and handins) and `dashboard/factory.go::row` (kind returned, texts = problems), feeding the quality block and `reason()`. Also read by the writer for idempotency: `factory/tools/free/run.go::returnKept`.
- No reader found for `collect/paths`, `collect/words`, `collect/doubt` or `collect/return` in `factory/` (grep of those folder names: only the writers and the `collect/words/` format string).

**(6) The old forge's collector (`C:/QAFactory/forge-repo/ai-packages/qa-factory/`)**
- Skill: `skills/qa-collect/SKILL.md`, plugin version 0.10.0. Flow: asks two questions in one message; writes the answers word for word to `qa-factory/state/words/collect-problems-<stamp>.txt` and `collect-suggestions-<stamp>.txt` (never overwritten; one unsplit text gets the `answers-not-split` flag); runs ONE command `collect_pack.py --root . --problems-file … --suggestions-file …` (options `--extra`, `--since install`, `--not-asked`, `--answers-not-split`); shows the summary as printed; then "The person sends the file named in the summary to the QA factory developers themselves; nothing is sent from here."
- Gathered (`references/collect-sets.json`): sets A passport, B run progress (events, driver state, journals, dispatch denials), C money, D adaptations (decisions, knowledge, stand identity), E records (answers, bugs, report text, coverage map), F retro, G dashboard data (metrics, history snapshots), H transcripts (stalled or looping stories only, own file). Modes: copy, tail, new, sum, index (evidence: path, bytes, sha256 only), snapshot, skip. The never-content list includes `state/collect/**` (the packer's own output) and `**/evidence/**`.
- Form: `state/collect/` (or a temp folder if git does not ignore it: `collect_pack.py` checks `git check-ignore`); archive `qa-collect-<hash>-partN.zip`, transcripts `<archive>-transcripts.zip`, a manifest first; file cap 16,777,216 B, part cap 25,000,000 B (`collect-sets.json::limits`).
- Redaction: `scripts/collect_pack.py::_redactor`, classes in `references/collect-redaction.json` (not read in this recon; the archive draft's table R describes them). Read-back check and a whole-collect refusal if a table is broken.
- Transport: none in code (zero network-term hits in `collect_pack.py`; positive control: same regex plus `zipfile` hits 5 times). The person sends the file.
- Other files: `scripts/collect_stall.py`, `references/collect-loops.json`, `references/collect-redaction.json`; 15 files match `**/*collect*`.

**(7) Every place of `forge/FACTORY.md` that names collect**
- Section "## 2. Кто выбирает путь и кто ведёт флоу" (Who picks the route and who runs the flow): two places.
  - The paragraph on how a free request finds the factory: the path line is written at the end of the path, and "these lines are collected by the `collect` skill".
  - The sentence that the path line gaps show which craft pages are missing ("Пробелы в ремесле видны по строке пути для collect").
- Section "## 8. Что доступно агенту" (What the agent may use): one place, on data and spending: before anything goes to the model, to the report, the journal or collect, the allowed fields and the recipient are checked.

**Trail**

Files opened (Read):
- `factory/tools/collect/collect.go` (whole); `factory/tools/collect/collect_test.go` (first 60 lines)
- `factory/tools/dashboard/blocks.go` (lines 110–230); `factory/tools/dashboard/factory.go` (lines 100–245); `factory/tools/dashboard/cmd.go` (lines 1–60)
- `factory/tools/free/save.go` (525–618); `factory/tools/free/run.go` (600–650)
- `factory/cmd/factory/main.go` (25–65); `factory/tools/local/store.go` (20–60); `factory/tools/knowledge/patterns.go` (1–60)
- `factory/tools/host_adapter/adapter.go` (150–180, 328–377)
- `factory/data/craft-pages.yaml` (1–25); `factory/data/hosts/claude-code.yaml` (whole)
- `factory/RULES.md` (10–16); `factory/START.md` (line 37 via grep)
- `forge/specs/20261125-forge2-light-factory-spec-part3b.md` (C4-9 to C4-11, the card region)
- `forge/archive/20261130-collector-card-draft.md` (whole)
- `forge/FACTORY.md` (line 39)
- `forge/worklist.yaml` (L-379JGZ entry)
- `C:/QAFactory/forge-repo/ai-packages/qa-factory/references/collect-sets.json` (whole)
- `C:/QAFactory/forge-repo/ai-packages/qa-factory/skills/qa-collect/SKILL.md` (whole)

Searches (pattern; scope; hits):
1. Glob `factory/**/*` in forge2-repo: about 230 entries; `collect.go` and `collect_test.go` present; no `skills/`, no `collect.py`.
2. Grep `C4-9` in `forge/specs`, content: output truncated; the card heading is in part3b.
3. Grep heading pattern `^#+.*C4-9\b|…` in `forge/specs`: 3 hits (part3b heading and two other spec files).
4. Grep `C4-9` count in part3b: 32.
5. Grep `L-379JGZ` in forge2-repo, files: 13 files.
6. Grep `L-379JGZ` in `forge/worklist.yaml`, content: 2 lines.
7. Grep `collect` -i count in `factory/`: 136 across 35 files.
8. Grep `collect\.|"collect|collect/` in `factory/` non-test: about 11 hits.
9. Grep `gate_return|findingsBlock|collect\.Findings|factory_findings|collect/return|collect/findings|collect/doubt|collect/paths|collect/words` in `factory/` non-test: about 25 hits.
10. Grep `collect (finding|words|path)|collect finding|collect words|collect\.py|collect pack|\bpack\b.*collect|qa-factory` in forge2-repo non-jsonl: many hits (truncated); the decisive one is `factory/START.md` line 37.
11. Grep `Redact|func \(s Store\)|…` in `factory/tools/local`: about 15 hits.
12. Grep `Redact:|Redact\s*=|Work:|…|\.light-factory` in `factory/` non-test: about 40 hits; `knowledge/patterns.go::JoinSecretPatterns` sets Redact.
13. Grep network and pack terms (list in (2)) in `factory/` non-test: 2 code hits (`exec.Command` in `dashboard/end.go` and `changes/changes.go`), about 5 prose `upload` hits in craft pages; positive control `exec.Command` hits.
14. Grep `skills?/|SKILL\.md|command_name|…` in `factory/` non-test: about 16 hits in 7 files.
15. Glob `**/skills/**` in forge2-repo: 5 SKILL.md under `.claude/skills/` (also confirms the glob works).
16. Grep `place|call|command|head` in `factory/data/hosts/codex.yaml`: 5 hits, none a command key.
17. Grep `collect` in `factory/craft/`: 6 hits, none names the skill.
18. Grep `collect|findings|gate_return|factory_problems|returned` in `factory/data/dashboard.yaml`: 9 hits, all text labels; no `factory_problems`.
19. Grep absent-token list (`secret_removed|answers_not_split|not_asked|template_missing|person_words|factory-problem-kinds|collect-sets|collect-loops|collect-redaction|end_build_cap|path_line|floor_unproven|no_move|case_id_form|factory_findings|SKILL\.md|collect\.py|collect/paths|collect/words`) in `factory/` non-test: `end_build_cap` 2 (dashboard.yaml, cmd.go), `factory_findings` 3 (RULES.md, collect.go comment), `collect/words` 1 (collect.go), others 0.
20. Grep `passport|project_id|install_id|\bpack\b|\bsend\b|transcript` count in `factory/tools/` non-test: 42 across 9 files; the collect hits are send messages only.
21. Grep `^func Test` in `collect_test.go`: 17 tests (`TestPath`, `TestWords`, `TestDoubt`, `TestReturn`, `TestFinding`, and others); none for pack.
22. Grep `<machine>|<home>|<user>|<email>|<project>|<tmp>|host-[0-9a-f]{4}` in `factory/` non-test: 0. Positive control, same grep with `<secret>` added: 1 hit (`local/store.go`).
23. Grep `const Mask|Mask\s*=|…` in `factory/tools`: `local/store.go` `Mask = "<secret>"`; `dashboard/cmd.go` and `page.go` write `index.html`.
24. Grep `Load|LoadWithPatterns` in `factory/tools/secret_rows`: 3 hits.
25. Grep `"out"|--out|func Run\(|EndBuild` in `factory/tools/dashboard`: `Run` in `cmd.go`, `EndBuild` in `end.go`; no `--out` flag.
26. Grep `w/story-flow` in `.git/packed-refs`: 1 hit; Glob `story-flow*` in `.git/refs`: 1 (`refs/remotes/origin/w/story-flow`). The ref exists on origin only; not read (see Not done).
27. Glob `**/*collect*` in `C:/QAFactory/forge-repo/ai-packages/qa-factory`: 15 files. Glob `**/SKILL.md`: 4 (qa-doctor, qa-onboarding, qa-collect, qa-story).
28. Grep `collect` in old `collect_pack.py`: 73 hits. Network-term grep in the same file: 0; positive control (same plus `zipfile`): 5. Grep `zipfile|ZipFile|out_folder|temp_folder|check-ignore|tempfile|…`: about 10 hits.
29. Grep `collect` -i in `forge/FACTORY.md`: 3 lines (39, 43, 278). Grep `^#{1,6} ` in `forge/FACTORY.md`: about 40 headings.

**Not done**
- Branch `origin/w/story-flow` not read. The task's edge says a writer on that branch cannot be read from this checkout. The remote-tracking ref exists, so an Architect could read it with `git show origin/w/story-flow:<path>`.
- `factory/tools/free/ask.go`, `gates.go`, `journal/journal.go` (`PathEnd`), `run.go::appendRow` and `r.note`: checked by grep only. Redaction of record rows is not checked.
- Callers of `pathLine` and `doubt` were not traced; the callers of `giveBack` were read only from a comment.
- Old `collect-redaction.json`, `collect-loops.json`, `collect_stall.py`, and the body of `collect_pack.py` were not read; the old redaction classes are described only from the archive draft.
- `forge/specs/20261226-collect-skill-plan.md` (named in L-379JGZ's history) was not read.
- `measure/mybooks`, `C:/QAFactory/mybooks-seeds` and `mybooks-traps` were not opened, per the non-goals.
- Length: this digest is longer than the 2,000-character final-message cap in CLAUDE.md Worker duties. The seven DoD tables do not fit that cap. Fork for the Architect: accept a longer digest, or split it into parts.
- Verdict: no accept or reject was run by this scout; the recon verdict is this digest.
