# t-10750IMT: inventory of the release safety nodes against factory/ (scout, 21.12.2026)

The scout's final message, verbatim. Accepted by its trail; the acceptor's checks are in the journal accept line.

Recon of the seven plan drafts against factory/ (checkout C:/QAFactory/forge2-repo, branch main). Read-only, no edits, no journal calls, so no verification run was due.

Legend: H1 = 20261219-free-road-safety-hook-draft.md; H2 = ...-hook-n1b-draft.md; H3 = ...-hook-profile-draft.md; H4 = ...-hook-profile-b-draft.md; A = ...-release-addresses-outgoing-draft.md; F = ...-free-road-safety-draft.md; S = ...-hook-seams.md (rulings only, no node cards, so 0 rows).
Status rule: built = the card's new names and files all present; partly = some new names present, some absent; not built = no new name present. Pre-existing names the card only edits are listed as evidence and do not count.

| node | file | status | evidence (path::symbol, or pattern with hit count and control) | card code estimate |
|---|---|---|---|---|
| N2 | H1 | not built | factory/tools/opened/ absent (Glob opened/** = 0; control paths/** = 3). Allows, Match, Resolve, Same absent (def-grep control: Find, Canon, Rel hit in paths/paths.go). `--ban`: 0 in factory *.go (control `--option` hits in knowledge::cli). | 240 |
| N1b | H1 | not built | pointer; its cards are N1b-1, N1b-2 in H2 | pointer |
| N3 | H1 | not built | register.go, registration-answer.json absent; readPersonRecord absent; `--option`/`--place` 0 in host_adapter (control as above). host_adapter/adapter.go::register present with --print, --replace, and still --write (the card drops it). hook_registration still in data/knowledge-keys.yaml. hook command_root absent in hosts/claude-code.yaml. | 280 |
| N4 | H1 | not built | Guarded, roadOpen absent (def-grep); free/road.go absent; Store field Real: `\bReal\b` 0 in tools/local (control `\bInLaunch\b` 3 there). `/proc` 0 in factory *.go (control FACTORY_KIND 26). probe sets Dir to probe/<stamp> (host_adapter::probe), not the project root. Pre-existing: host_adapter::probe, ::Status, free::startLocked. | 380 |
| N1b-1 | H2 | not built | factory/tools/hook/ absent (Glob hook/** = 0). HookRules, Dialect absent; data/hook-points.yaml has no `dialects` (rows: outward_write, secrets, observe, launch, usage, restrict_tools). | 250 |
| N1b-2 | H2 | not built | hook/ absent; cmd/factory/main.go has no "hook" row (control "free" hit). Event absent; journal::openRequest is lowercase only (OpenRequest absent). hook-points.yaml has no performer_writes, person_only. hosts/claude-code.yaml has no hook object. | 400 |
| PF1 | H3 | not built | profile verb absent (host_adapter::adapter verb cases: probe, grant, register, list, probe_state). decodeProfile, loadSample, sessionVar absent; launch_env_drop absent. FACTORY_HOST_PROFILE still read (host_adapter::adapter envProfile, errBadSessionProfile; START.md). | 250 |
| PF1c | H3 | not built | launchWords, denyWords, DenyForm absent; deny_form absent in claude-code.yaml; launch_deny absent in hook-points.yaml. Pre-existing: Launch.DenyArgv. | 90 |
| PF2 | H3 | not built | probe_session, proved_for, host_hello, deny_floor, session_var absent. launches.yaml has performer rows only (no probe kind). Hello, HelloWallS and hello_wall_s still present (launch.go, claude-code.yaml). Pre-existing: probeLaunch. | 300 |
| PF3 | H3 | partly | present: host_adapter/transcript.go::Transcripts, printedCommands map with "r-" and "e-" only; host_adapter/testdata/transcripts/shape.jsonl exists. absent: `printed:h-` / `"h-"` 0 in host_adapter; probe_session 0; --seen 0; probe/session-<key>.json writer absent. | 110 |
| E2 | H4 | built (artifact) | measure/runs/phase4/free-path/safety/e2-profile.md present; Grep `\((1[4-9]|2[0-3]|22b)\)` = 11 hits. Rows not read. | none |
| PF4 | H4 | not built | hook/hook.go absent; CopyRoot absent (tools/local); hook_forms, pending_forms, promoteForms absent; verdict_forms, payload_forms, drafted_kinds, verdict_default absent. | 225 |
| PF5 | H4 | not built | HarnessCheck, harnessVersion, prepareRoad, harnessGate, RoadCommand absent (def-grep); harness_check, auto_wall_s absent (factory 0). | 215 |
| PF6 | H4 | not built | host_profile row absent in data/assignments.yaml (factory 0). START.md has no profile-set or harness-check text (case-insensitive grep); only host_adapter probe and FACTORY_HOST_PROFILE (2 lines). | text 32 lines, tests 30 (text, excluded from total) |
| PF-Q1 | H4 | not built | ancestry, procReader absent (def-grep); /proc 0 in factory. | 75 |
| E3 | A | not built | measure/.../safety/e3-targets.md absent (Glob; control: same dir lists e0-hooks.md, e2-profile.md). | none |
| M1 | A | not built | measure/.../safety/m1-live-sources.md absent (same control). | none |
| AB1 | A | not built | forge/batteries.json read whole: kinds generic, os-error-text, record-file, transcript, money, cli-args, git-child, child-output, local-server. No url-reader, no host-token. | none |
| T1 | A | not built | targets/ absent; tools/free/targets.go absent; Find, Known, Allowed, VerifiedTargets, KnownHosts absent. live_targets 0 in factory (control verified_targets count 1 in knowledge-keys.yaml, same form). verified_targets and mock_base exist (pre-existing, to edit). free ask: no --ban, --live flags. | 380 |
| T2 | A | not built | hook/target.go absent; outward_target 0 (factory); Event absent; claude-code.yaml has no Edit `old` key (control tools_flag hit). | 150 |
| T3 | A | not built | refuse_send, allow_local_send, refuse_url_write, probe_send absent (factory 0); Guarded absent. Pre-existing: host_adapter::probe. | 100 |
| T4 | A | not built | proposed only; outward_target.web absent. | none |
| L1 | A | not built | proposed; depends on M1 file (absent). | none |
| O2 | A | not built | hook/body.go absent; Words absent; senders absent (factory 0). | 110 |
| O1 | A | not built | SecretDoor absent (factory 0). free/collect/collect.go::CheckArgs area still returns the doorless "redacted words still contain sensitive data" (the card removes it) and prints "A secret was removed" (the card's control). | 30 |
| E0 | F | built (artifact) | measure/.../safety/e0-hooks.md present. | none |
| N2 | F | not built | same evidence as H1 N2. | none stated |
| N1 | F | not built | hook/ absent; protected_state absent; no hook row in main.go. | none stated |
| N3 | F | not built | same as H1 N3. | none stated |
| N4 | F | not built | same as H1 N4. | none stated |
| N5 | F | not built | free/floor.go, floor_test.go absent (Glob free/*.go: 25 files, no floor); no floor or generated: names in free. | none stated |
| N6 | F | built | knowledge::DataLabel (dataFrom + ": not instructions"), knowledge::fenced, local::ModelView (drops bidi U+200E/200F, U+202A-202E, U+2066-2069, tags U+E0000-E007F; keeps U+200C/200D). knowledge_test escape test; DataLabel call sites in free ask.go, brief.go, state.go. | none stated |

Order-line-only names (no card in the seven files):
- N1a: not found as a card (heading grep `^#{1,6}\s*N1a` in forge/specs: 0; `\bN1a\b` in forge/: 7 files, the given drafts plus forge/worklist.yaml, which says "N6 and N1a (secret join) as own narrow cards"). Names present: knowledge::SecretPatterns (patterns.go), cmd/factory project.go projectPatterns with secretrows.LoadWithPatterns. Built by names only.
- N1c: no card heading; described in forge/specs/reviews/20261219-t-10618LOQ-view-gate-review.md and its rereview; worklist records L-521LOQ as delivered. Names present: local::Store.Check on local::ModelView (joined form). Built by names only.
- N2b: card in forge/specs/20261219-dashboard-free-cut-draft-b.md ("N2b LAUNCH TOKENS"); name ResultUsage present in host_adapter/launch.go. Not assessed.
- NH: card in forge/specs/20261219-knowledge-nh-draft.md. Not assessed.
- NM: row in forge/specs/20261219-dashboard-free-cut-draft-b.md ("NM one money road"), no own heading. Not assessed.
- Correction to the dispatch: N5 and N6 do have cards, in F (headings "N5 Stage-end floor", "N6 Outside text fenced"). They are rows above.
- Draft-b N1 (transcript reader, named by PF3's order line) is not in the given files; not checked.

Totals: code estimates for rows with status not built: 240 + 280 + 380 + 250 + 400 + 250 + 90 + 300 + 225 + 215 + 75 + 380 + 150 + 100 + 110 + 30 = 3475 (16 rows). Partly row PF3 (110) is excluded. PF6 text (32 lines) is excluded. H1 and F repeat N2, N3, N4 with no estimate in F.

Trail
Globs: factory/tools/paths/*.go; factory/tools/host_adapter/*.go; factory/tools/hook/**; factory/tools/opened/**; factory/tools/targets/**; factory/tools/paths/**; factory/tools/free/*.go; factory/tools/collect/*.go; factory/tools/host_adapter/testdata/**; measure/runs/phase4/free-path/safety/*; forge/batteries.json; factory/data/{launches,free-stages,hook-points}.yaml; forge/specs/*knowledge-nh*. The first Glob, factory/tools/*, returned nothing for a directory pattern; it was not used as evidence.
Greps (factory/*.go unless named): def-regex `func (recv )?(Resolve|Same|Rel|Canon|Find|Allows|Match|Known|Allowed|VerifiedTargets|LiveTargets|KnownHosts|Mode|Guarded|roadOpen|harnessGate|HarnessCheck|harnessVersion|prepareRoad|promoteForms|CopyRoot|ancestry|procReader|probeLaunch|probe|Transcripts|readRegistration|readPersonRecord|launchWords|denyWords|decodeProfile|sessionVar|drops|stageArgv|grantAsk|Hello|Subagents|Confirmed|Session|Status|refuse|judge|bind|Event|HookRules|HookTable|Positions|Words|readBounded|SecretDoor|fenced|index|setParts|loadSample|CheckArgs|active|check|OpenRequest|Redact|Check)\(`; name-list `-o` over factory (probe_session, hook_forms, ..., host_profile, auto_wall_s, registration-answer, spare.places, FACTORY_HOST_PROFILE, FACTORY_SAFE_COPY, opened.jsonl, answer.md, etc.); `-o` of identifier list over tools/host_adapter, cmd/factory and data/*.yaml; `/proc`; `\bReal\b` in tools/local; `\bInLaunch\b` in tools/local (control); FACTORY_KIND (control); `"hook"|"free"` in main.go; `--option|--ban|--place|--live` (count); `case "[a-z_-]+":` and flags in host_adapter/adapter.go; `not instructions|still contain sensitive|A secret was removed|SecretDoor|202E|E0000|option\.json|--live-none|--ban|outward_target|\bspare\b` (-i); `floor|generated:|DataLabel`; `harness check|profile set|host_profile|FACTORY_HOST_PROFILE` in START.md; `printed|Transcripts\(` and `printed:(h|r|e)-`, `"h-"|probe_session|--seen` in host_adapter; `"r-"` in transcript.go; `verified_targets`, `live_targets` (count); `SecretPatterns|LoadWithPatterns|secret_patterns|ModelView`; `\bN1a\b`, `\bN1c\b`, `\b(N1a|N1c|N2b)\b` in forge/ and forge/specs and forge/worklist.yaml; `^#{1,6}\s*(N1a|N1c|N2b|NM|NH|N5|N6)\b` in forge/specs; `url-reader|host-token` in batteries.json.
Files read: the seven given files, whole; factory/tools/local/store.go (Check and ModelView regions); factory/tools/host_adapter/transcript.go (the printed-id region); forge/batteries.json (whole); factory/data/hook-points.yaml and launches.yaml (Grep over them).

Not done
- E2, E0 and the N1 card's stated limits were checked only by file presence and marker counts; their contents were not read.
- Not traced: the brief-side fences beyond the DataLabel call sites (N6); journal and free behaviour beyond the names above; full list of factory/tools packages (only the four named were re-checked).
- No cards outside the seven files were assessed (NH, NM, N2b, draft-b N1).
- Looser reading: if pre-existing names the cards edit are counted, N3, N4 and T1 would read as partly. I kept them not built under the stated rule.
- CLAUDE.md sets a 2,000-character cap on final messages; the dispatch asks for under 2,000 words and a 32-row table. I followed the dispatch and kept the cells short.
- No design verdict given; the status column is a code fact, not a recommendation.
