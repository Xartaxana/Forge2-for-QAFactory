# t-11224ZSB: the second project's results, own rules and history (scout digest)

Saved verbatim from the hand-back by the Architect, session 3ddd721b, 27.12.2026, for the idea L-705ZSB
(goal document `forge/specs/20261227-forge-standalone-plan.md`). The Architect's check of it stands in the goal document.

Read-only map of second-project. No edits, nothing run, journal.py not run, no accept/reject verdict. No edits were made, so no verification run was due. Paths are relative to second-project/. Headings are the keys.

## A. Results by kind

Main results are text, not code: markdown wiki and output pages, plus HTML and PNG carousel slides. Counts by Glob: vault/wiki/**/*.md = 894 (incl. indexes); vault/output holds about 117 .md files, 28 slide .html and 28 .png. Code is about 121 .py files (tools/ about 90 by hand count, gateway/ 18, skill scripts 10, top-level telegram scripts 3) plus 3 .js in command-center.

kind | where stored (count) | made by | checked or accepted (per the project's files)
- Wiki pages (source summaries, entity/concept/topic pages) | vault/wiki/<school folder>/: 10 school folders, 894 .md | /ingest (.claude/commands/ingest.md, 10 steps) under AGENTS.md §4.1; /sync-telegram drives it; skills school-ingest, audio-video-ingest, watch feed it | /lint (commands/lint.md; AGENTS.md §4.3, 10 items). Ingest step 2 asks the user first; step 10 writes a log entry. No per-page acceptance record shown.
- Indexes | vault/wiki/_master-index.md + 10 per-folder _index.md | ingest steps 8-9; AGENTS.md §5.4 | lint item 8 ("Index drift")
- Wiki operation log | vault/wiki/log.md (1615 lines, 142 "## [" entries) | ingest, query, lint, sync-telegram, digest append here | not shown; audio-video-ingest reads its tail on resume
- Query answers | vault/output/query-results/: 8 files (6 answers, 2 .notes.md) | /query (commands/query.md step 7 "output" branch); skill dog-behavior-consultant for case questions | user chooses save, wiki page, or chat only; no check shown
- Lint reports | vault/output/lint-reports/: 9 files | /lint (commands/lint.md) | findings grouped by severity; fixes run only after user approval
- Weekly digests and cumulative finding list | vault/output/digests/: 10 digest-*.md + _svodka-nahodok.md; each digest logged as "digest" in wiki log | a weekly scheduled task outside this folder; docs/SIBLING_MAP.md names "weekly-dog-behavior-digest" (Claude scheduled task); the task is not in the clone | _svodka-nahodok.md: each finding is a "- [ ]" box the operator ticks; no other check shown
- Daily Telegram digests | vault/output/telegram-digests/: 83 files, 2026-06-19 to 2026-09-25, no 2026-08-12 (Glob) | telegram_daily_digest.py (top level), run by run_telegram_digest.bat; docstring says it writes digest-YYYY-MM-DD.md | not shown
- Instagram carousels | vault/output/instagram-posts/: 4 folders, each with caption.md, 7 slide-N.html, 7 slide-N.png, template copies (68 files) | skill instagram-carousel (8 steps); text from dog-carousel-copy; step 3 is proofreader-ru then humanizer-ru-ilyautov | the skill's own steps only; step 8 prints a source map to the dialogue; no operator acceptance record shown
- Sync queue and batch state | vault/output/pending-ingest.json, batch-progress.md, focus-todo.md, failed-links.json; top level telegram_wiki_sync_state.json | telegram_wiki_sync.py (top level); audio-video-ingest keeps batch-progress.md; /sync-telegram step 2 reads the queue | not shown
- Transcripts (temporary) | tmp/, gitignored; no tmp/ in the clone | skill audio-video-ingest: scripts/transcribe.py, merge_transcript.py, transcript_guards.py; only cleaned text promoted, rest deleted | guard logic in transcript_guards.py; tests tools/test_transcript_guards.py, tools/test_transcribe_cli.py
- Dashboard screenshot | temporary cc-screenshot.png, deleted after showing; not in clone | /screenshot (commands/screenshot.md) | not shown
- Raw sources (input, not a result) | vault/raw/: only .gitkeep here; raw files gitignored | owner drops files in; /ingest reads them | not applicable

## B. Skills and routing files

Skill rows (18 folders, each with SKILL.md). Kit set = the seven named in the dispatch; the other eleven are not in that set and carry project-specific text. The two humanizer skills also carry license: MIT in frontmatter.

skill | kit or own | what it does
- audio-video-ingest | own | Transcribes lecture audio, runs wiki ingest, cleans temp files
- boot-diet | kit | Reacts to a boot-budget breach: archives boot files, checks trims
- critic-exam-gen | kit | Builds a seeded-diff critic exam for this repo
- dog-behavior-consultant | own | Consultation mode for dog-behaviour cases asked via /query
- dog-carousel-copy | own | Writes Instagram slide text in the author's fixed voice
- editor-ru | own | Structural Russian editor: cuts padding, fixes logic
- humanizer-ru-ilyautov | own | Removes AI-generation markers from Russian text; metric scripts
- humanizer-ru | own | Removes AI traces from Russian blog and social-post text
- infostyle | own | Edits Russian text by infostyle rules, with reference files
- instagram-carousel | own | Builds a 7-slide Instagram carousel from the wiki, renders PNG
- next-task | kit | Takes the top-priority task through the routing policy
- onboarding | kit | First-run setup: contour, adoption ledger, role binding, exams
- permission-audit | kit | Finds causes of permission-prompt waves and fixes them
- proofreader-ru | own | Fixes only mechanical Russian errors, keeps the voice
- school-ingest | own | Adds a whole behaviour school to the wiki, in stages
- scout-exam-gen | kit | Builds a scout golden set from the repo's own failures
- session-handoff | kit | Pre-close check: commits, journal, CURRENT_CONTEXT, boot budget
- watch | own | Watches a video by link: subtitles plus scene-change frames

Other .claude items: agents/ = builder, critic, designer, judge, scout (kit). commands/ = ingest, lint, query, screenshot, sync-telegram (own; they cite AGENTS.md and project paths). settings.json.kit-v0.8.1-merged.json is a kit merge copy from v0.8.1.

CLAUDE.md: own text is the part before the BEGIN marker: "# AI-Wiki — Claude Code Instructions", "Layer ownership (strict)", "Schema & workflows" (imports AGENTS.md via @AGENTS.md), "Slash commands", "Coding guidelines (command-center, scripts)", "Environment (Windows host)". About 58 lines.
Kit routing policy sits between the comment markers "BEGIN supervised-delegation policy (do not hand-edit below this line; ...)" and "END supervised-delegation policy". Headings inside: "# CLAUDE.md — Operating System for LLMs", "Tiers", "Routing rules", "Machine enforcement — which rules now have code on the path", "Routing log — logs/routing-log.jsonl", "Role ≠ tier", "Lead degradation", "Command hygiene (permission hygiene)". About 880 lines.
The block is marked off, but its content is not purely kit: it carries host-specific text (model names "Opus 5", references to the owner's decisions D-0017, D-0018, D-0019). A whole-block replacement, which the marker describes as the re-sync method, would replace that text.

AGENTS.md: wholly the project's own wiki schema, about 654 lines, no BEGIN/END markers. Headings: 1 Overview, 2 Directory Structure, 3 Page Format, 4 Workflows (4.1 ingest, 4.2 query, 4.3 lint), 5 Conventions (5.4.1 holds a wiki "delegation marker", a wiki convention, not a kit block), 6 Tone & Style, 7 Example Pages, 8 Troubleshooting, 9 Changelog.

Top-level map (every item has a row):
- ADOPTION_LEDGER.template.md | C | kit template
- AGENTS.md | B | own
- BOOT.md | B | kit; not read
- CLAUDE.md | B | own part plus kit block
- CURRENT_CONTEXT.md | C | live state
- DECISIONS.md | C | decisions
- DELEGATION_TABLE.md | B | kit; not read
- INSTALL.md | B | kit; not read
- LICENSE | B | not read; holder not checked
- README.md | B | own; first 30 lines read; describes an AI-Wiki in Obsidian
- SETUP.md | B | not read; matched the digest grep
- SYSTEM_PROMPT.md | B | kit; not read
- delegation.config.yaml | B | kit config; contour: subscription
- list_telegram_channels.py | A | script; not read
- requirements.txt | A | dependency list; not read
- run_telegram_digest.bat | A | runner for the daily digest
- telegram_config.example.json | A | template; real config absent (Glob)
- telegram_daily_digest.py | A | daily digest writer
- telegram_wiki_sync.py | A | sync; writes the queue
- telegram_wiki_sync_state.json | C | sync state
- .gitignore | B | own; read whole
- .claude/ | B | see above
- .githooks/ | B | kit hooks; not read
- .git/ | C | git history; not read, no git command run
- .obsidian/ | A | Obsidian vault settings
- PROCESS/ | B | kit; 14 files, not read
- command-center/ | A | dashboard: server.js, vault.js, screenshot.js, public/index.html, package files
- docs/ | C | history; mixed, includes kit maps (SIBLING_MAP*, RELATED_WORK, TWO_VOCABULARIES) not read
- gateway/ | B and D | kit; 27 files; see D
- logs/ | C | routing journal
- tools/ | B | kit gates and tests, about 90 .py
- vault/ | A | wiki, outputs, empty raw

## C. Own history

file | size | last dated entry | kind of entries
- DECISIONS.md | 30 lines | D-0022, dated 2026-08-16 in its text | 22 one-line operative decisions, D-0001 to D-0022, not in numeric order
- CURRENT_CONTEXT.md | 432 lines | latest date mention in August 2026; no September-or-later date | live queue and environment notes; header says "This file holds LIVE state only."
- logs/routing-log.jsonl | 155 lines | 2026-09-01T13:36:04 | JSON-lines routing journal: delegated, accepted, rejected events
- vault/wiki/log.md | 1615 lines, 142 "## [" entries | last heading 2026-09-01 (sync-telegram) | wiki operation log: ingest, query, lint, digest, sync-telegram
- docs/FINDINGS.md | 83 lines | 2026-08-18 (instantiated that day) | F-n observations from own sessions, each with a status
- docs/ADOPTION_LEDGER.md | 914 lines | "Last sync 2026-08-26", kit v0.9.0 | per-item ledger of kit adoption and deviations; kit-snapshot revision table at top
- docs/OUTBOUND_TO_KIT.md | 427 lines | 2026-08-16 | items for the kit upstream, plus a "Return direction" section
- docs/task_reports/ | 4 files, 866 lines (133, 393, 127, 213) | file names 2026-07-28, 2026-08-13, 2026-08-16, 2026-09-01 | per-session reports

Other own state: vault/output/batch-progress.md (recovery anchor for batch runs) and telegram_wiki_sync_state.json. Git history is in .git/, not read.

## D. Gateway (gateway/)

Conclusion: NOT USED, judged from the files in this folder. Host disk state is not visible here.
- Filled config beside template: absent. Only gateway/config.template.yaml and gateway/budgets.template.yaml exist. Positive control: same Glob form on gateway/*.yaml returned those two templates.
- Log or database written: absent in this folder. Glob **/*.{db,sqlite,sqlite3,sqlite-journal,jsonl} returned only jsonl files (positive control: it found logs/routing-log.jsonl). CURRENT_CONTEXT.md, Environment Notes, says a 0-byte gateway/requests.db from a probe is untracked on the host disk; not in this clone.
- Contour: subscription. delegation.config.yaml has contour: subscription and lists subscription | api-keys | both. api_key_env entries are blank names; no values quoted.
- Mentions: CURRENT_CONTEXT.md (queue): "gateway/** is files-only — synced but inert, gated by absent API keys". CURRENT_CONTEXT.md, Environment Notes: gateway is "OUT OF SCOPE here, not missing". docs/task_reports/2026-08-13_kit-upgrade-v0.8.1.md: gateway/ files-only, synced. docs/task_reports/2026-07-28_session-closures.md: economic tooling defaults --db to gateway/requests.db, absent. docs/ADOPTION_LEDGER.md: gateway adopted "files-only". logs/routing-log.jsonl: an early record shows gateway absent, "expected per subscription contour". DECISIONS.md: no gateway mention (positive control: same search form hits the Lead term in this set).

## Trail

Glob (root second-project unless noted): * (100 of 1357, mostly .git); .* (4); .claude/skills/*/SKILL.md (18); *.* (100 shown); [a-z]* (100 of 1275 shown); [A-Z]* (complete); *.{md,yaml,yml,json,txt,toml,cfg,ini,sh,ps1,py,lock,gitignore,jsonl} (100 shown); *.{py,bat,cmd,ps1,sh,js,html,png,jpg,pdf,db,sqlite,sqlite3,log,txt,csv,env,toml,ini,cfg,xml,srt,mp3,mp4,docx}; *.{yaml,yml,json,jsonl,md,toml}; **/*.{db,sqlite,sqlite3,sqlite-journal,jsonl}; */ (0); logs/** (1); vault/** (100 of 1248 shown); vault/wiki/**/*.md (894); vault/wiki/**/* (895); vault/wiki/*/_index.md (10); vault/wiki/*.md (2); vault/raw/** (1); vault/output/query-results/* (8); vault/output/instagram-posts/*/caption.md (4); vault/output/*.md (2); vault/output/telegram-digests/* (83); gateway/* (27, complete); gateway/*.yaml (2); tools/*.py (about 90, hand count); {telegram_config.json,telegram_wiki_sync_state.json,vault/wiki/log.md,vault/output/failed-links.json,.env,*.session} (3 hits; config absent); {tmp,scripts,.github,.vscode,.kiro,aidlc-docs,command-center/node_modules,.claude/dod_track} (0).

Grep (counts/content): ^ line counts on CURRENT_CONTEXT (432), DECISIONS (30), CLAUDE (942), AGENTS (654), FINDINGS (83), ADOPTION_LEDGER (914), OUTBOUND (427), routing-log (155), delegation.config.yaml (94), README (106), BOOT (32), vault/wiki/log.md (1615), task_reports (866 total); ^## \[ on vault/wiki/log.md (142); ^#{1,3} on CLAUDE and AGENTS; BEGIN|END|kit|KIT|Kit on CLAUDE; supervised|delegation|gateway|BEGIN|END on AGENTS (2 hits, positive control); D-00xx|opus-5|Opus 5|subscription on CLAUDE (12 shown); query-results|vault/output|vault/wiki/log|log\.md|lint-reports|instagram-posts|tmp/ on .claude/skills (25 shown); ^#{2,3} on instagram-carousel SKILL; digest|svodka|svodk over project excl. vault (40 shown); output/digests|digests/|_svodka|digest- on py, bat, md, yaml, json; contour|api_key|provider|gateway on delegation.config.yaml; Lead count over 11 history files (154 hits, positive control); 2026-(09|10|11|12)-[0-9]{2} count over 7 files (0 in CURRENT_CONTEXT, FINDINGS, ADOPTION, OUTBOUND; 8 routing-log; 5 wiki log; 4 task_reports); 2026-0[78]-[0-9]{2} content on FINDINGS and OUTBOUND; ^## \[2026-0[89] on wiki log (16); gateway|api-keys|api_keys|gemini|groq|openrouter|deepseek|OPENAI_API|ANTHROPIC_API on history set and routing-log; GATEWAY|Gateway|gateway on docs/task_reports (2 hits).
Correction: my first "gateway" count used the parent folder L-705ZSB-2 as its path, so its "no matches" was void; the re-run with the correct root found the two task-report hits in D.

Files read whole: DECISIONS.md, .gitignore. In part: CLAUDE.md (lines 1-64, plus grep windows); AGENTS.md (grep only); README.md (1-30); CURRENT_CONTEXT.md (1-30, 103-106, 388-432); FINDINGS.md (1-12, 70-83); ADOPTION_LEDGER.md (1-14, 895-914); OUTBOUND_TO_KIT.md (410-427); vault/wiki/log.md (1600-1615); vault/output/digests/_svodka-nahodok.md (1-8); logs/routing-log.jsonl (150-155, plus grep of lines 10-11); task_reports 2026-07-28 (80-81) and 2026-08-13 (24-26); frontmatter (first 8 lines) of all 18 SKILL.md; commands ingest (1-25), lint (1-21), query (1-21), screenshot (1-13), sync-telegram (1-30).

## Not done

- No wiki or output page was read, not even the 40-line samples the dispatch allowed. Page format comes from AGENTS.md headings only.
- Kit files named but not read: BOOT.md, DELEGATION_TABLE.md, INSTALL.md, SYSTEM_PROMPT.md, PROCESS/*, tools/* (only counted), .githooks/*, docs/SIBLING_MAP*, RELATED_WORK, TWO_VOCABULARIES, SHADOW_EVALUATION_LOG.
- Not read: LICENSE, SETUP.md, requirements.txt, list_telegram_channels.py, telegram scripts beyond one grep hit each, command-center files, gateway code, vault/output/telegram-digests content.
- The weekly digest scheduled task and the telegram daily task live outside the folder; whether they run on the host is not checked.
- Live state (hooks, sync, the 0-byte gateway/requests.db on the host) is not measured; statements above are what the files say.
- .git history not read; no git command run.
- Token usage not measured.
- No edits, so no verification run was due; no verdict issued; journal.py not run.
